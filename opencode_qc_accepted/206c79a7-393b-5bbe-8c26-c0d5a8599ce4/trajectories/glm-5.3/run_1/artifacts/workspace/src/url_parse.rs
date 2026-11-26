//! A faithful port of the `urllib.parse` behaviour the validator relies on.
//!
//! `urlsplit`, `urlunsplit`, `urljoin` and the netloc validation errors are
//! reproduced here, including the WHATWG leading-control stripping, the removal
//! of tab/newline/carriage-return bytes, the NFKC netloc check, the bracketed
//! host validation with its `ipaddress` message, the `;params` path component
//! and the `repr()` formatting of `ValueError` texts.

use crate::py_text::{is_ascii_digits, lower, repr, strip};
use crate::unicode_tables::NFKC_DELIMITER_CHARS;
use crate::ValueError;

const SCHEME_CHARS: &str = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789+-.";
const UNSAFE_URL_BYTES: [char; 3] = ['\t', '\r', '\n'];

/// Schemes for which an authority is kept, mirroring `uses_netloc`.
const USES_NETLOC: [&str; 25] = [
    "", "ftp", "http", "gopher", "nntp", "telnet", "imap", "wais", "file", "mms", "https", "shttp",
    "snews", "prospero", "rtsp", "rtspu", "rsync", "svn", "svn+ssh", "sftp", "nfs", "git", "git+ssh",
    "ws", "wss",
];
/// Schemes `urljoin` resolves relative references against, mirroring `uses_relative`.
const USES_RELATIVE: [&str; 19] = [
    "", "ftp", "http", "gopher", "nntp", "imap", "wais", "file", "https", "shttp", "mms", "prospero",
    "rtsp", "rtspu", "sftp", "svn", "svn+ssh", "ws", "wss",
];
/// Schemes whose path carries a `;params` component, mirroring `uses_params`.
const USES_PARAMS: [&str; 15] = [
    "", "ftp", "hdl", "prospero", "http", "imap", "https", "shttp", "rtsp", "rtspu", "sip", "sips",
    "mms", "sftp", "tel",
];

/// The five components of `urllib.parse.urlsplit`.
#[derive(Debug, Clone, Default, PartialEq, Eq)]
pub struct SplitResult {
    pub scheme: String,
    pub netloc: String,
    pub path: String,
    pub query: String,
    pub fragment: String,
}

/// The six components of `urllib.parse.urlparse`.
#[derive(Debug, Clone, Default, PartialEq, Eq)]
pub struct ParseResult {
    pub scheme: String,
    pub netloc: String,
    pub path: String,
    pub params: String,
    pub query: String,
    pub fragment: String,
}

impl SplitResult {
    /// Mirrors `SplitResult.hostname`: the authority without user information,
    /// brackets stripped, the host lowercased and any IPv6 zone identifier
    /// preserved verbatim. `None` for an empty authority.
    pub fn hostname(&self) -> Option<String> {
        let (host, _) = self.hostinfo();
        if host.is_empty() {
            return None;
        }
        match host.split_once('%') {
            Some((name, zone)) => Some(format!("{}%{}", lower(name), zone)),
            None => Some(lower(&host)),
        }
    }

    /// Mirrors `SplitResult.port`, including CPython's `ValueError` texts: the
    /// port has to be ASCII digits, and anything else cannot be cast.
    pub fn port(&self) -> Result<Option<u16>, ValueError> {
        let (_, port) = self.hostinfo();
        let Some(port) = port else { return Ok(None) };
        if !is_ascii_digits(&port) {
            return Err(ValueError(format!(
                "Port could not be cast to integer value as {}",
                repr(&port)
            )));
        }
        match port.parse::<u32>() {
            Ok(number) if (0..=65535).contains(&number) => Ok(Some(number as u16)),
            _ => Err(ValueError("Port out of range 0-65535".to_string())),
        }
    }

    /// Mirrors the `SplitResult._hostinfo` helper: `(host, port)` with the port
    /// still as raw text, or `None` when the authority carries no port.
    fn hostinfo(&self) -> (String, Option<String>) {
        let (_, hostinfo) = self.netloc.rsplit_once('@').unwrap_or(("", &self.netloc));
        match hostinfo.split_once('[') {
            Some((_, bracketed)) => {
                let (host, rest) = bracketed.split_once(']').unwrap_or((bracketed, ""));
                let port = rest.split_once(':').map(|(_, port)| port.to_string());
                (host.to_string(), port.filter(|port| !port.is_empty()))
            }
            None => match hostinfo.split_once(':') {
                Some((host, port)) if !port.is_empty() => (host.to_string(), Some(port.to_string())),
                Some((host, _)) => (host.to_string(), None),
                None => (hostinfo.to_string(), None),
            },
        }
    }
}

/// Mirrors `urllib.parse.urlsplit` with the default scheme left empty.
pub fn urlsplit(url: &str) -> Result<SplitResult, ValueError> {
    urlsplit_with_scheme(url, "")
}

/// Mirrors `urllib.parse.urlsplit(url, scheme)`: the scheme argument supplies
/// the scheme component when the URL itself does not carry one.
pub fn urlsplit_with_scheme(url: &str, default_scheme: &str) -> Result<SplitResult, ValueError> {
    let url = url
        .trim_start_matches(is_c0_control_or_space)
        .chars()
        .filter(|ch| !UNSAFE_URL_BYTES.contains(ch))
        .collect::<String>();
    let scheme = strip(default_scheme)
        .chars()
        .filter(|ch| !UNSAFE_URL_BYTES.contains(ch))
        .collect::<String>();

    let mut split = SplitResult::default();
    split.scheme = scheme;
    let mut rest = url.as_str();
    if let Some(colon) = rest.find(':') {
        let is_scheme = colon > 0
            && rest.starts_with(|ch: char| ch.is_ascii_alphabetic())
            && rest[..colon].chars().all(|ch| SCHEME_CHARS.contains(ch));
        if is_scheme {
            split.scheme = lower(&rest[..colon]);
            rest = &rest[colon + 1..];
        }
    }
    if let Some(authority) = rest.strip_prefix("//") {
        let end = authority.find(['/', '?', '#']).unwrap_or(authority.len());
        split.netloc = authority[..end].to_string();
        rest = &authority[end..];
        let has_open = split.netloc.contains('[');
        let has_close = split.netloc.contains(']');
        if has_open != has_close {
            return Err(ValueError("Invalid IPv6 URL".to_string()));
        }
        if has_open && has_close {
            check_bracketed_netloc(&split.netloc)?;
        }
    }
    if let Some(hash) = rest.find('#') {
        split.fragment = rest[hash + 1..].to_string();
        rest = &rest[..hash];
    }
    if let Some(question) = rest.find('?') {
        split.query = rest[question + 1..].to_string();
        rest = &rest[..question];
    }
    split.path = rest.to_string();
    check_netloc(&split.netloc)?;
    Ok(split)
}

/// Matches the `_WHATWG_C0_CONTROL_OR_SPACE` set used to left-strip URLs.
fn is_c0_control_or_space(ch: char) -> bool {
    ch == ' ' || (ch.is_control() && ch <= '\u{1f}')
}

/// Mirrors `urllib.parse._checknetloc`: rejects authorities whose NFKC form
/// would introduce a URL delimiter.
fn check_netloc(netloc: &str) -> Result<(), ValueError> {
    if netloc.is_empty() || netloc.is_ascii() {
        return Ok(());
    }
    let reduced: String = netloc.chars().filter(|ch| !matches!(ch, '@' | ':' | '#' | '?')).collect();
    // `urlsplit` never leaves a '/', '?', '#' or ':' in the netloc, so a
    // delimiter in the normalised form can only come from a character that
    // expands into one.
    if reduced
        .chars()
        .any(|ch| NFKC_DELIMITER_CHARS.contains(&(ch as u32)))
    {
        return Err(ValueError(format!(
            "netloc '{}' contains invalid characters under NFKC normalization",
            netloc
        )));
    }
    Ok(())
}

/// Mirrors `urllib.parse._check_bracketed_netloc`.
fn check_bracketed_netloc(netloc: &str) -> Result<(), ValueError> {
    let (_, host_and_port) = netloc.rsplit_once('@').unwrap_or(("", netloc));
    if let Some((before_bracket, bracketed)) = host_and_port.split_once('[') {
        if !before_bracket.is_empty() {
            return Err(ValueError("Invalid IPv6 URL".to_string()));
        }
        let (host, port) = bracketed.split_once(']').unwrap_or((bracketed, ""));
        if !port.is_empty() && !port.starts_with(':') {
            return Err(ValueError("Invalid IPv6 URL".to_string()));
        }
        check_bracketed_host(host)
    } else {
        let (host, _) = host_and_port.split_once(':').unwrap_or((host_and_port, ""));
        check_bracketed_host(host)
    }
}

/// Mirrors `urllib.parse._check_bracketed_host`.
fn check_bracketed_host(hostname: &str) -> Result<(), ValueError> {
    if hostname.starts_with('v') {
        static IPV_FUTURE: std::sync::OnceLock<regex::Regex> = std::sync::OnceLock::new();
        let pattern = IPV_FUTURE.get_or_init(|| {
            regex::Regex::new(r"^v[a-fA-F0-9]+\..+$").expect("valid IPvFuture pattern")
        });
        if !pattern.is_match(hostname) {
            return Err(ValueError("IPvFuture address is invalid".to_string()));
        }
        return Ok(());
    }
    match ip_address(hostname) {
        Ok(IpVersion::V4) => Err(ValueError("An IPv4 address cannot be in brackets".to_string())),
        Ok(IpVersion::V6) => Ok(()),
        Err(()) => Err(ValueError(format!(
            "{} does not appear to be an IPv4 or IPv6 address",
            repr(hostname)
        ))),
    }
}

enum IpVersion {
    V4,
    V6,
}

/// Mirrors `ipaddress.ip_address` for a string host: IPv4 is tried first.
fn ip_address(host: &str) -> Result<IpVersion, ()> {
    if is_ipv4(host) {
        return Ok(IpVersion::V4);
    }
    if is_ipv6(host) {
        return Ok(IpVersion::V6);
    }
    Err(())
}

/// Mirrors `ipaddress.IPv4Address` parsing for a string.
fn is_ipv4(host: &str) -> bool {
    if host.is_empty() || host.contains('/') {
        return false;
    }
    let octets: Vec<&str> = host.split('.').collect();
    octets.len() == 4 && octets.iter().all(|octet| parse_octet(octet).is_some())
}

fn parse_octet(octet: &str) -> Option<u32> {
    if !is_ascii_digits(octet) || octet.len() > 3 {
        return None;
    }
    if octet != "0" && octet.starts_with('0') {
        return None;
    }
    let value = octet.parse().ok()?;
    (value <= 255).then_some(value)
}

const HEXTET_COUNT: usize = 8;

/// Mirrors `ipaddress.IPv6Address` parsing for a string: the scope id after a
/// `%` is split off first, then the hextets are validated.
fn is_ipv6(host: &str) -> bool {
    let host = match host.split_once('%') {
        Some((address, scope)) if !scope.is_empty() && !scope.contains('%') => address,
        Some(_) => return false,
        None => host,
    };
    if host.is_empty() || host.contains('/') {
        return false;
    }
    let mut parts: Vec<&str> = host.split(':').collect();
    if parts.len() < 3 {
        return false;
    }
    if parts.last().is_some_and(|last| last.contains('.')) {
        let Some(last) = parts.pop() else { return false };
        if !is_ipv4(last) {
            return false;
        }
        // The IPv4 tail turns into two more hextets; their exact value does not
        // matter for validity, only that they are well formed and counted.
        parts.extend(["0", "0"]);
    }
    if parts.len() > HEXTET_COUNT + 1 {
        return false;
    }
    let mut skip_index: Option<usize> = None;
    for index in 1..parts.len() - 1 {
        if parts[index].is_empty() {
            if skip_index.is_some() {
                return false;
            }
            skip_index = Some(index);
        }
    }
    let (parts_hi, parts_lo) = match skip_index {
        Some(skip) => {
            let mut hi = skip;
            let mut lo = parts.len() - skip - 1;
            if parts[0].is_empty() {
                hi -= 1;
                if hi != 0 {
                    return false;
                }
            }
            if parts[parts.len() - 1].is_empty() {
                lo -= 1;
                if lo != 0 {
                    return false;
                }
            }
            // The '::' must stand for at least one skipped hextet.
            if HEXTET_COUNT <= hi + lo {
                return false;
            }
            (hi, lo)
        }
        None => {
            if parts.len() != HEXTET_COUNT || parts[0].is_empty() || parts[parts.len() - 1].is_empty() {
                return false;
            }
            (parts.len(), 0)
        }
    };
    parts[..parts_hi]
        .iter()
        .chain(parts[parts.len() - parts_lo..].iter())
        .all(|part| !part.is_empty() && part.len() <= 4 && part.bytes().all(|byte| byte.is_ascii_hexdigit()))
}

/// Mirrors `urllib.parse.urlunsplit`.
pub fn urlunsplit(scheme: &str, netloc: &str, path: &str, query: &str, fragment: &str) -> String {
    let mut url = path.to_string();
    if !netloc.is_empty() || (!scheme.is_empty() && USES_NETLOC.contains(&scheme) && !path.starts_with("//")) {
        if !url.is_empty() && !url.starts_with('/') {
            url.insert(0, '/');
        }
        url = format!("//{netloc}{url}");
    }
    if !scheme.is_empty() {
        url = format!("{scheme}:{url}");
    }
    if !query.is_empty() {
        url = format!("{url}?{query}");
    }
    if !fragment.is_empty() {
        url = format!("{url}#{fragment}");
    }
    url
}

/// Mirrors `urllib.parse.urlparse`, including the `;params` split.
pub fn urlparse(url: &str, default_scheme: &str) -> Result<ParseResult, ValueError> {
    let split = urlsplit_with_scheme(url, default_scheme)?;
    let mut parsed = ParseResult {
        scheme: split.scheme,
        netloc: split.netloc,
        path: split.path,
        params: String::new(),
        query: split.query,
        fragment: split.fragment,
    };
    if USES_PARAMS.contains(&parsed.scheme.as_str()) && parsed.path.contains(';') {
        let (path, params) = split_params(&parsed.path);
        parsed.path = path;
        parsed.params = params;
    }
    Ok(parsed)
}

/// Mirrors `urllib.parse._splitparams`.
fn split_params(path: &str) -> (String, String) {
    let index = match path.rfind('/') {
        Some(slash) => path[slash..].find(';').map(|offset| offset + slash),
        None => path.find(';'),
    };
    match index {
        Some(index) => (path[..index].to_string(), path[index + 1..].to_string()),
        None => (path.to_string(), String::new()),
    }
}

/// Mirrors `urllib.parse.urlunparse`.
fn urlunparse(scheme: &str, netloc: &str, path: &str, params: &str, query: &str, fragment: &str) -> String {
    let path = if params.is_empty() { path.to_string() } else { format!("{path};{params}") };
    urlunsplit(scheme, netloc, &path, query, fragment)
}

/// Mirrors `urllib.parse.urljoin`, used to resolve redirect targets. URLs that
/// fail to split (an invalid bracketed host, say) are returned unchanged: the
/// Python implementation has no error path here, and a redirect target that
/// cannot be parsed is simply not followed.
pub fn urljoin(base: &str, url: &str) -> String {
    if base.is_empty() {
        return url.to_string();
    }
    if url.is_empty() {
        return base.to_string();
    }
    let base = match urlparse(base, "") {
        Ok(parsed) => parsed,
        Err(_) => return url.to_string(),
    };
    let target = match urlparse(url, &base.scheme) {
        Ok(parsed) => parsed,
        Err(_) => return url.to_string(),
    };
    if target.scheme != base.scheme || !USES_RELATIVE.contains(&target.scheme.as_str()) {
        return url.to_string();
    }
    let netloc = base.netloc.clone();
    if USES_NETLOC.contains(&target.scheme.as_str()) {
        if !target.netloc.is_empty() {
            return urlunparse(
                &target.scheme,
                &target.netloc,
                &target.path,
                &target.params,
                &target.query,
                &target.fragment,
            );
        }
    }
    if target.path.is_empty() && target.params.is_empty() {
        let path = base.path.clone();
        let params = base.params.clone();
        let query = if target.query.is_empty() { base.query.clone() } else { target.query.clone() };
        return urlunparse(&target.scheme, &netloc, &path, &params, &query, &target.fragment);
    }
    let segments: Vec<&str> = if target.path.starts_with('/') {
        target.path.split('/').collect()
    } else {
        let mut segments: Vec<&str> = base.path.split('/').collect();
        if segments.last().is_some_and(|last| !last.is_empty()) {
            segments.pop();
        }
        segments.extend(target.path.split('/'));
        // Drop the empty middle segments that would double up slashes on re-joining.
        let filtered: Vec<&str> = segments
            .iter()
            .enumerate()
            .filter(|&(index, segment)| {
                index == 0 || index + 1 == segments.len() || !segment.is_empty()
            })
            .map(|(_, segment)| *segment)
            .collect();
        filtered
    };
    let mut resolved: Vec<&str> = Vec::new();
    for segment in &segments {
        match *segment {
            ".." => {
                resolved.pop();
            }
            "." => {}
            _ => resolved.push(segment),
        }
    }
    if segments.last() == Some(&".") || segments.last() == Some(&"..") {
        resolved.push("");
    }
    let joined = resolved.join("/");
    let path = if joined.is_empty() { "/".to_string() } else { joined };
    urlunparse(&target.scheme, &netloc, &path, &target.params, &target.query, &target.fragment)
}

/// Mirrors `urllib.parse.quote` with `safe` set to `string.punctuation`, as the
/// redirect handler applies it to an ISO-8859-1 header value.
pub fn quote_header_url(url: &str) -> String {
    const ALWAYS_SAFE: &str = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789_.-~";
    const PUNCTUATION: &str = "!\"#$%&'()*+,-./:;<=>?@[\\]^_`{|}~";
    let mut quoted = String::with_capacity(url.len());
    for ch in url.chars() {
        if ALWAYS_SAFE.contains(ch) || PUNCTUATION.contains(ch) {
            quoted.push(ch);
        } else {
            for byte in ch.to_string().as_bytes() {
                quoted.push_str(&format!("%{byte:02X}"));
            }
        }
    }
    quoted
}
