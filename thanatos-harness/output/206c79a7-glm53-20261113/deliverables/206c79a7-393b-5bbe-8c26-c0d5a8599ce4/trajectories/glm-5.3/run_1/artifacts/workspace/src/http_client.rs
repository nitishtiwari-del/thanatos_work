//! An HTTP/1.1 client reproducing what `urllib.request.urlopen` does for the
//! link checks.
//!
//! The Python implementation sends a HEAD request with a 15 second timeout and
//! retries with GET only for 405 and 501, follows 301/302/303/307/308 redirects
//! the way `HTTPRedirectHandler` does, and maps transport failures onto the
//! exception families `classify_exception` tells apart. This module mirrors that
//! request layout, header set, redirect accounting, `http.client` response
//! parsing and `OSError` reason formatting. Plain `http://` URLs are spoken
//! directly; `https://` cannot be completed without a TLS stack, which is
//! reported as an `unreachable link` rather than a panic or a pass.

use std::io::{ErrorKind, Read, Write};
use std::net::{TcpStream, ToSocketAddrs};
use std::time::Duration;

use crate::py_text::{is_space, parse_int, repr, strip, strip_start};
use crate::url_parse::{quote_header_url, urljoin, urlparse};
use crate::{LinkError, USER_AGENT};

/// The timeout the Python implementation passes to `urlopen`.
const TIMEOUT: Duration = Duration::from_secs(15);
const MAX_LINE: usize = 65536;
const MAX_HEADERS: usize = 100;
const MAX_REPEATED_REDIRECTS: u32 = 4;
const MAX_REDIRECT_TARGETS: usize = 10;
const REDIRECT_STATUSES: [u16; 5] = [301, 302, 303, 307, 308];

/// A transport failure already mapped to a `classify_exception` family.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct TransportFailure {
    pub kind: LinkError,
    pub reason: String,
}

impl TransportFailure {
    fn new(kind: LinkError, reason: impl Into<String>) -> Self {
        Self { kind, reason: reason.into() }
    }
}

/// A response status together with its headers.
#[derive(Debug)]
struct Response {
    status: u16,
    headers: Vec<(String, String)>,
}

/// Performs one request, following redirects, mirroring `urlopen`. Returns the
/// final response status, or the failure that replaced it.
pub fn open(method: &str, url: &str) -> Result<u16, TransportFailure> {
    // `urllib.request.Request` rejects a URL without a scheme right away, and
    // the opener rejects a scheme no handler supports; both happen before any
    // connection is attempted.
    let (scheme, _) = match split_scheme(url) {
        Some(split) => split,
        None => {
            return Err(TransportFailure::new(
                LinkError::Other,
                format!("unknown url type: {}", repr(url)),
            ))
        }
    };
    if !matches!(scheme.as_str(), "http" | "https" | "ftp") {
        return Err(TransportFailure::new(
            LinkError::Other,
            format!("unknown url type: {scheme}"),
        ));
    }

    let mut current_url = url.to_string();
    let mut method = method.to_string();
    let mut visited: Vec<(String, u32)> = Vec::new();
    loop {
        // Every redirect goes through a new `Request` and `open`, so the scheme
        // of the current target decides how the request is issued.
        let (scheme, request_rest) = split_scheme(&current_url).ok_or_else(|| {
            TransportFailure::new(LinkError::Other, format!("unknown url type: {current_url}"))
        })?;
        let (request_host, selector) = split_host(request_rest)
            .ok_or_else(|| TransportFailure::new(LinkError::Other, "no host given"))?;
        if request_host.is_empty() {
            return Err(TransportFailure::new(LinkError::Other, "no host given"));
        }
        if scheme == "ftp" {
            // `FTPHandler.ftp_open` cannot hand the link check a status, so the
            // FTP conversation is reported as a failure in every outcome.
            return ftp_status(&unquote(&request_host));
        }
        let response = send_request(&method, &scheme, &unquote(&request_host), &selector)?;
        match redirect_target(&response, &current_url, &mut visited) {
            Some(Ok(next_url)) => {
                current_url = next_url;
                // Every redirect is re-issued as a GET request, exactly like
                // `HTTPRedirectHandler.redirect_request` builds it.
                method = "GET".to_string();
            }
            // The redirect was refused: the 3xx status itself is the answer.
            Some(Err(())) | None => return Ok(response.status),
        }
    }
}

/// Performs the FTP conversation `FTPHandler.ftp_open` runs before the link
/// check could classify a response: it resolves and connects, reads the
/// greeting and answers it with the `USER`/`PASS` exchange of `ftplib.login`.
/// A link that survives the login never produces a status the link check
/// could classify, because the opener hands over a response without one, so
/// the conversation always ends in a failure.
fn ftp_status(authority: &str) -> Result<u16, TransportFailure> {
    // `_splitport` cuts at the last colon, `_splituser` splits the credentials
    // off and `unquote` is applied to host, user and password.
    let (host, port) = split_host_port(authority)?;
    let (host, credentials) = match host.rsplit_once('@') {
        Some((_, credentials)) => (credentials, Some(credentials)),
        None => (host.as_str(), None),
    };
    let mut user = String::new();
    let mut password = String::new();
    if let Some(credentials) = credentials {
        let (name, secret) = match credentials.split_once(':') {
            Some((name, secret)) => (name, secret),
            None => (credentials, ""),
        };
        user = unquote(name);
        password = unquote(secret);
    }
    let mut stream = connect(host, port)?;
    stream.set_read_timeout(Some(TIMEOUT)).ok();
    stream.set_write_timeout(Some(TIMEOUT)).ok();
    ftp_reply(read_line(&mut stream)?)?;
    let user = if user.is_empty() { "anonymous".to_string() } else { user };
    let reply = ftp_command(&mut stream, &format!("USER {user}"))?;
    if reply == '3' {
        ftp_command(&mut stream, &format!("PASS {password}"))?;
    }
    // The `TYPE`/`PASV`/`RETR` conversation that follows never yields a
    // status, so the link is reported unreachable instead.
    Err(TransportFailure::new(
        LinkError::Other,
        "the FTP protocol is not supported by this link check",
    ))
}

/// Classifies one FTP reply line the way `ftplib.getresp` does: an empty line
/// is the end of the stream, 4xx and 5xx are temporary and permanent errors
/// and any other reply is a protocol error carrying the line itself.
fn ftp_reply(raw: String) -> Result<char, TransportFailure> {
    let line = strip_line_break(&raw).to_string();
    match line.as_bytes().first() {
        None => Err(TransportFailure::new(LinkError::Other, "")),
        Some(b'1') | Some(b'2') | Some(b'3') => Ok(line.as_bytes()[0] as char),
        Some(_) => Err(TransportFailure::new(LinkError::Other, line)),
    }
}

/// Sends one FTP command and reads its reply.
fn ftp_command(stream: &mut TcpStream, command: &str) -> Result<char, TransportFailure> {
    stream
        .write_all(format!("{command}\r\n").as_bytes())
        .map_err(|error| os_failure(&error))?;
    ftp_reply(read_line(stream)?)
}

/// Mirrors `urllib.parse._splittype`: everything before the first colon, if it
/// is neither empty nor holding a slash, lowercased.
fn split_scheme(url: &str) -> Option<(String, &str)> {
    let colon = url.find(':')?;
    let scheme = &url[..colon];
    if scheme.is_empty() || scheme.contains('/') {
        return None;
    }
    Some((crate::py_text::lower(scheme), &url[colon + 1..]))
}

/// Mirrors `urllib.parse._splithost`: the authority up to the first of '/?#'
/// plus the remainder, with the remainder forced to start with a slash.
fn split_host(rest: &str) -> Option<(String, String)> {
    let after_authority = rest.strip_prefix("//")?;
    let end = after_authority.find(['/', '?', '#']).unwrap_or(after_authority.len());
    let authority = after_authority[..end].to_string();
    let mut remainder = after_authority[end..].to_string();
    if !remainder.is_empty() && !remainder.starts_with('/') {
        remainder.insert(0, '/');
    }
    Some((authority, remainder))
}

/// Sends a single request and returns the response status with its headers.
fn send_request(
    method: &str,
    scheme: &str,
    authority: &str,
    selector: &str,
) -> Result<Response, TransportFailure> {
    // `http.client._get_hostport`: the port follows the last colon, an empty
    // port falls back to the scheme default and IPv6 brackets are stripped.
    let (host, port) = split_host_port_with(scheme, authority)?;
    if let Some(bad) = host.chars().find(|ch| is_disallowed_pchar(*ch)) {
        return Err(TransportFailure::new(
            LinkError::Http,
            format!(
                "URL can't contain control characters. {} (found at least {})",
                repr(&host),
                repr(&bad.to_string())
            ),
        ));
    }
    let selector = if selector.is_empty() { "/".to_string() } else { selector.to_string() };
    if let Some(bad) = selector.chars().find(|ch| is_disallowed_pchar(*ch)) {
        return Err(TransportFailure::new(
            LinkError::Http,
            format!(
                "URL can't contain control characters. {} (found at least {})",
                repr(&selector),
                repr(&bad.to_string())
            ),
        ));
    }

    let mut stream = connect(&host, port)?;
    if scheme == "https" {
        // The offline crate cache ships no TLS implementation, so a secure
        // request cannot be completed; report it as an unreachable link.
        return Err(TransportFailure::new(
            LinkError::Tls,
            "TLS support is unavailable in this build",
        ));
    }
    stream.set_read_timeout(Some(TIMEOUT)).ok();
    stream.set_write_timeout(Some(TIMEOUT)).ok();
    let request = format!(
        "{method} {selector} HTTP/1.1\r\n\
         Accept-Encoding: identity\r\n\
         Host: {host_header}\r\n\
         User-Agent: {USER_AGENT}\r\n\
         Connection: close\r\n\
         \r\n",
        host_header = host_header(&host, port, scheme),
    );
    stream.write_all(request.as_bytes()).map_err(|error| os_failure(&error))?;
    read_response(&mut stream)
}

fn default_port(scheme: &str) -> u16 {
    if scheme == "https" {
        443
    } else if scheme == "ftp" {
        21
    } else {
        80
    }
}

/// Splits an authority into its host and port the way `http.client._get_hostport`
/// does for the HTTP family and `ftp_open` does for FTP: the port follows the
/// last colon outside IPv6 brackets, an empty port falls back to the scheme
/// default, and brackets are stripped from the host.
fn split_host_port(authority: &str) -> Result<(String, u16), TransportFailure> {
    split_host_port_with("ftp", authority)
}

fn split_host_port_with(scheme: &str, authority: &str) -> Result<(String, u16), TransportFailure> {
    let colon = authority.rfind(':');
    let bracket = authority.rfind(']');
    let has_port = match (colon, bracket) {
        (Some(colon), Some(bracket)) => colon > bracket,
        (Some(_), None) => true,
        (None, _) => false,
    };
    if !has_port {
        return Ok((strip_brackets(authority), default_port(scheme)));
    }
    let colon = colon.expect("a colon is present above");
    let port_text = &authority[colon + 1..];
    let port = if port_text.is_empty() {
        default_port(scheme)
    } else {
        match parse_int(port_text) {
            // `getaddrinfo` refuses a negative service with EAI_SERVICE before
            // any connection is attempted.
            Some(port) if port < 0 => {
                return Err(TransportFailure::new(
                    LinkError::Dns,
                    "[Errno -8] Servname not supported for ai_socktype",
                ))
            }
            // Out of range ports overflow CPython's socket call; the wrapped
            // value is what the C call would have seen.
            Some(port) => port as u16,
            None => {
                return Err(TransportFailure::new(
                    LinkError::Http,
                    format!("nonnumeric port: {}", repr(port_text)),
                ))
            }
        }
    };
    Ok((strip_brackets(&authority[..colon]), port))
}

fn strip_brackets(host: &str) -> String {
    if host.starts_with('[') && host.ends_with(']') {
        host[1..host.len() - 1].to_string()
    } else {
        host.to_string()
    }
}

/// Mirrors the `Host` header `http.client.putrequest` writes: brackets are put
/// back around IPv6 hosts and the port is dropped for the scheme default.
fn host_header(host: &str, port: u16, scheme: &str) -> String {
    if host.contains(':') {
        format!("[{host}]:{port}")
    } else if port == default_port(scheme) {
        host.to_string()
    } else {
        format!("{host}:{port}")
    }
}

/// Resolves and connects, mapping failures onto the Python exception families.
fn connect(host: &str, port: u16) -> Result<TcpStream, TransportFailure> {
    let addresses = match (host, port).to_socket_addrs() {
        Ok(addresses) => addresses,
        Err(error) => return Err(gaierror(&error.to_string())),
    };
    let mut last_failure: Option<TransportFailure> = None;
    for address in addresses {
        match TcpStream::connect_timeout(&address, TIMEOUT) {
            Ok(stream) => return Ok(stream),
            Err(error) => last_failure = Some(os_failure(&error)),
        }
    }
    Err(last_failure.unwrap_or(TransportFailure::new(
        LinkError::Other,
        "getaddrinfo returns an empty list",
    )))
}

/// Formats an `OSError` reason the way CPython does. Socket timeouts raise
/// `TimeoutError('timed out')`; anything else prints as `[Errno N] <message>`.
fn os_failure(error: &std::io::Error) -> TransportFailure {
    if matches!(error.kind(), ErrorKind::TimedOut | ErrorKind::WouldBlock) {
        return TransportFailure::new(LinkError::Timeout, "timed out");
    }
    let kind = LinkError::Other;
    match error.raw_os_error() {
        Some(code) => TransportFailure::new(kind, format!("[Errno {code}] {}", strerror(error))),
        None => TransportFailure::new(kind, error.to_string()),
    }
}

/// Rust renders `io::Error` as "<message> (os error N)"; CPython keeps the bare
/// `strerror` text, so the suffix is stripped.
fn strerror(error: &std::io::Error) -> String {
    let message = error.to_string();
    match error.raw_os_error() {
        Some(code) => {
            let suffix = format!(" (os error {code})");
            message.strip_suffix(&suffix).unwrap_or(&message).to_string()
        }
        None => message,
    }
}

/// Formats a `socket.gaierror` reason, which carries the negative `EAI_*` code.
fn gaierror(message: &str) -> TransportFailure {
    let reason = message
        .strip_prefix("failed to lookup address information: ")
        .unwrap_or(message);
    let code = match reason {
        "Temporary failure in name resolution" => -3,
        "Servname not supported for ai_socktype" => -8,
        "Address family for hostname not supported" => -9,
        "Address family not supported by protocol" => -5,
        "Non-recoverable failure in name resolution" => -4,
        "Memory allocation failure" => -10,
        _ => -2,
    };
    TransportFailure::new(LinkError::Dns, format!("[Errno {code}] {reason}"))
}

/// Reads a response the way `http.client.HTTPResponse` does and returns its
/// status with its headers, including the `HTTPException` texts for
/// malformed replies.
fn read_response(stream: &mut TcpStream) -> Result<Response, TransportFailure> {
    loop {
        let line = read_line(stream)?;
        if line.len() > MAX_LINE {
            return Err(TransportFailure::new(
                LinkError::Http,
                format!("got more than {MAX_LINE} bytes when reading status line"),
            ));
        }
        if line.is_empty() {
            return Err(TransportFailure::new(
                LinkError::Http,
                "Remote end closed connection without response",
            ));
        }
        let fields = split_fields(&line, 2);
        let version = fields.first().cloned().unwrap_or_default();
        let status_text = fields.get(1).cloned().unwrap_or_default();
        if !version.starts_with("HTTP/") {
            return Err(TransportFailure::new(LinkError::Http, line));
        }
        let status = match parse_int(&status_text) {
            Some(status) if (100..=999).contains(&status) => status as u16,
            _ => return Err(TransportFailure::new(LinkError::Http, line)),
        };
        let headers = read_headers(stream)?;
        if status == 100 {
            continue;
        }
        if version != "HTTP/1.0" && version != "HTTP/0.9" && !version.starts_with("HTTP/1.") {
            return Err(TransportFailure::new(LinkError::Http, version));
        }
        return Ok(Response { status, headers });
    }
}

/// Mirrors `http.client._read_headers` plus the `email.message` view of the
/// result: a header value starts after the colon with its leading whitespace
/// removed, folded continuation lines are appended verbatim together with the
/// line break in front of them, and a line without a colon ends the header
/// block with everything that follows it.
fn read_headers(stream: &mut TcpStream) -> Result<Vec<(String, String)>, TransportFailure> {
    let mut headers: Vec<(String, String)> = Vec::new();
    let mut count = 0;
    // The break that separates the previous line from the next one, which a
    // folded continuation keeps inside the value.
    let mut pending_break = String::new();
    loop {
        let raw = read_line(stream)?;
        if raw.len() > MAX_LINE {
            return Err(TransportFailure::new(
                LinkError::Http,
                format!("got more than {MAX_LINE} bytes when reading header line"),
            ));
        }
        count += 1;
        if count > MAX_HEADERS {
            return Err(TransportFailure::new(
                LinkError::Http,
                format!("got more than {MAX_HEADERS} headers"),
            ));
        }
        let line = strip_line_break(&raw);
        if line.is_empty() {
            return Ok(headers);
        }
        let break_before = std::mem::take(&mut pending_break);
        pending_break = raw[line.len()..].to_string();
        if line.starts_with(' ') || line.starts_with('\t') {
            if let Some(last) = headers.last_mut() {
                last.1.push_str(&break_before);
                last.1.push_str(line);
            }
            continue;
        }
        let Some((name, value)) = line.split_once(':') else {
            // `email.parser` treats a header line without a colon as the start
            // of the body, which the response parsing never looks at.
            return Ok(headers);
        };
        headers.push((name.to_string(), strip_start(value).to_string()));
    }
}

/// Drops the trailing `\r\n`, `\n` or lone `\r` of one header line.
fn strip_line_break(line: &str) -> &str {
    let line = line.strip_suffix('\n').unwrap_or(line);
    line.strip_suffix('\r').unwrap_or(line)
}

/// Reads one CRLF-terminated line, decoded as ISO-8859-1 the way `http.client`
/// decodes status and header lines.
fn read_line(stream: &mut TcpStream) -> Result<String, TransportFailure> {
    let mut line = Vec::new();
    let mut byte = [0u8; 1];
    loop {
        match stream.read(&mut byte) {
            Ok(0) => return Ok(decode_latin1(&line)),
            Ok(_) => {
                line.push(byte[0]);
                if byte[0] == b'\n' {
                    return Ok(decode_latin1(&line));
                }
            }
            Err(error) => return Err(os_failure(&error)),
        }
    }
}

fn decode_latin1(bytes: &[u8]) -> String {
    bytes.iter().map(|&byte| byte as char).collect()
}

/// Splits on runs of Python whitespace, mirroring `str.split(None, maxsplit)`.
fn split_fields(line: &str, maxsplit: usize) -> Vec<String> {
    let mut fields = Vec::new();
    let mut rest = strip(line);
    while !rest.is_empty() {
        let start = rest.find(|ch: char| !is_space(ch)).unwrap_or(rest.len());
        if start == rest.len() {
            break;
        }
        rest = &rest[start..];
        if fields.len() == maxsplit {
            fields.push(rest.to_string());
            return fields;
        }
        let end = rest.find(is_space).unwrap_or(rest.len());
        fields.push(rest[..end].to_string());
        rest = &rest[end..];
    }
    fields
}

/// Matches `_contains_disallowed_url_pchar_re` from `http.client`.
fn is_disallowed_pchar(ch: char) -> bool {
    matches!(ch, '\0'..=' ' | '\u{7f}')
}

/// Mirrors `urllib.parse.unquote`, which `Request._parse` applies to the host.
fn unquote(text: &str) -> String {
    let bytes = text.as_bytes();
    let mut decoded: Vec<u8> = Vec::with_capacity(bytes.len());
    let mut index = 0;
    while index < bytes.len() {
        if bytes[index] == b'%' && index + 3 <= bytes.len() {
            if let Ok(byte) = u8::from_str_radix(&text[index + 1..index + 3], 16) {
                decoded.push(byte);
                index += 3;
                continue;
            }
        }
        decoded.push(bytes[index]);
        index += 1;
    }
    String::from_utf8_lossy(&decoded).into_owned()
}

/// Applies urllib's redirect rules to one response: `Some(Ok(url))` follows the
/// redirect, `Some(Err(()))` reports the 3xx status itself and `None` keeps the
/// status for classification.
fn redirect_target(
    response: &Response,
    current_url: &str,
    visited: &mut Vec<(String, u32)>,
) -> Option<Result<String, ()>> {
    if !REDIRECT_STATUSES.contains(&response.status) {
        return None;
    }
    let location = header_value(&response.headers, "location")
        .or_else(|| header_value(&response.headers, "uri"))?;
    let parts = match urlparse(&location, "") {
        Ok(parts) => parts,
        Err(_) => return Some(Err(())),
    };
    if !matches!(parts.scheme.as_str(), "http" | "https" | "ftp" | "") {
        return Some(Err(()));
    }
    let path = if parts.path.is_empty() && !parts.netloc.is_empty() {
        "/".to_string()
    } else {
        let mut joined = parts.path.clone();
        if !parts.params.is_empty() {
            joined.push(';');
            joined.push_str(&parts.params);
        }
        joined
    };
    let target = crate::url_parse::urlunsplit(&parts.scheme, &parts.netloc, &path, &parts.query, "");
    let target = urljoin(current_url, &quote_header_url(&target));
    let repeats = visited
        .iter()
        .find(|(url, _)| url == &target)
        .map_or(0, |(_, count)| *count);
    if repeats >= MAX_REPEATED_REDIRECTS || visited.len() >= MAX_REDIRECT_TARGETS {
        return Some(Err(()));
    }
    match visited.iter_mut().find(|(url, _)| *url == target) {
        Some(entry) => entry.1 += 1,
        None => visited.push((target.clone(), 1)),
    }
    Some(Ok(target))
}

/// Returns the first value of a header, case-insensitively, like `email.message`.
fn header_value(headers: &[(String, String)], name: &str) -> Option<String> {
    headers
        .iter()
        .find(|(key, _)| key.eq_ignore_ascii_case(name))
        .map(|(_, value)| value.clone())
}
