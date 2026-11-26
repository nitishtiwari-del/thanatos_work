//! A minimal HTTP/1.1 client used to check the resource links.

use std::io::{BufReader, ErrorKind, Read, Write};
use std::net::{TcpStream, ToSocketAddrs};
use std::time::Duration;

use crate::links::{LinkError, USER_AGENT};
use crate::url::{urlsplit, ValueError};

/// How long a single link check may take.
const TIMEOUT: Duration = Duration::from_secs(15);
/// How many redirects a link check follows.
const MAX_REDIRECTS: usize = 10;
/// How long a single response line may be.
const MAX_LINE: usize = 65536;
/// How many header lines a response may carry.
const MAX_HEADERS: usize = 100;

/// A transport failure together with the reason to report.
pub(crate) type TransportError = (LinkError, String);

/// The part of a response the link check looks at.
struct Response {
    status: u16,
    location: Option<String>,
}

/// Request `url` with `method` and return the status code of the final response.
pub(crate) fn fetch_status(url: &str, method: &str) -> Result<u16, TransportError> {
    let mut target = url.to_string();
    for _ in 0..MAX_REDIRECTS {
        let response = request(&target, method)?;
        match redirect_target(&response, &target)? {
            Some(next) => target = next,
            None => return Ok(response.status),
        }
    }
    Ok(request(&target, method)?.status)
}

/// The URL a redirect response points at, if the response redirects at all.
fn redirect_target(response: &Response, base: &str) -> Result<Option<String>, TransportError> {
    if !matches!(response.status, 301 | 302 | 303 | 307 | 308) {
        return Ok(None);
    }
    match response.location.as_deref() {
        Some(location) => join(base, location).map(Some),
        None => Ok(None),
    }
}

/// Resolve a `Location` header against the URL it was served from.
fn join(base: &str, location: &str) -> Result<String, TransportError> {
    let parts = urlsplit(base).map_err(unreachable_url)?;
    if urlsplit(location).map_err(unreachable_url)?.scheme.is_empty() {
        if location.starts_with("//") {
            return Ok(format!("{}:{}", parts.scheme, location));
        }
        let authority = format!("{}://{}", parts.scheme, parts.netloc);
        if location.starts_with('/') {
            return Ok(format!("{authority}{location}"));
        }
        let directory = match parts.path.rfind('/') {
            Some(index) => &parts.path[..=index],
            None => "/",
        };
        return Ok(format!("{authority}{directory}{location}"));
    }
    Ok(location.to_string())
}

/// Send a single request and read the response head.
fn request(url: &str, method: &str) -> Result<Response, TransportError> {
    let parts = urlsplit(url).map_err(unreachable_url)?;
    match parts.scheme.as_str() {
        "http" => {}
        "https" => {
            return Err((
                LinkError::Tls,
                "TLS is not supported by this validator".to_string(),
            ))
        }
        scheme => return Err((LinkError::Other, format!("unknown url type: {scheme}"))),
    }
    let Some(host) = parts.host() else {
        return Err((LinkError::Other, "no host given".to_string()));
    };
    let port = parts.port().map_err(unreachable_url)?.unwrap_or(80) as u16;
    let address = (host, port)
        .to_socket_addrs()
        .map_err(|error| (LinkError::Dns, error.to_string()))?
        .next()
        .ok_or_else(|| (LinkError::Dns, format!("no address found for {host}")))?;

    let mut stream = TcpStream::connect_timeout(&address, TIMEOUT).map_err(classify_io)?;
    stream.set_read_timeout(Some(TIMEOUT)).map_err(classify_io)?;
    stream.set_write_timeout(Some(TIMEOUT)).map_err(classify_io)?;

    let mut target = if parts.path.is_empty() {
        "/".to_string()
    } else {
        parts.path.clone()
    };
    if !parts.query.is_empty() {
        target.push('?');
        target.push_str(&parts.query);
    }
    let authority = if port == 80 {
        host.to_string()
    } else {
        format!("{host}:{port}")
    };
    let head = format!(
        "{method} {target} HTTP/1.1\r\n\
         Host: {authority}\r\n\
         User-Agent: {USER_AGENT}\r\n\
         Accept-Encoding: identity\r\n\
         Connection: close\r\n\r\n"
    );
    stream.write_all(head.as_bytes()).map_err(classify_io)?;
    stream.flush().map_err(classify_io)?;

    read_response(&mut BufReader::new(stream))
}

/// Read response heads until an informational response is followed by a final one.
fn read_response(reader: &mut BufReader<TcpStream>) -> Result<Response, TransportError> {
    loop {
        let status_line = read_line(reader)?;
        if status_line.is_empty() {
            return Err((
                LinkError::Http,
                "Remote end closed connection without response".to_string(),
            ));
        }
        let status = parse_status(&status_line)?;
        let mut location = None;
        for _ in 0..MAX_HEADERS {
            let line = read_line(reader)?;
            let header = line.trim_end_matches(['\r', '\n']);
            if header.is_empty() {
                break;
            }
            if let Some((name, value)) = header.split_once(':') {
                if location.is_none() && name.eq_ignore_ascii_case("location") {
                    location = Some(value.trim().to_string());
                }
            }
        }
        if status >= 200 {
            return Ok(Response { status, location });
        }
    }
}

/// Read one line, returning the empty string at the end of the response.
fn read_line(reader: &mut BufReader<TcpStream>) -> Result<String, TransportError> {
    let mut line = Vec::new();
    let read = read_until_newline(reader, &mut line)?;
    if read > MAX_LINE {
        return Err((
            LinkError::Http,
            format!("got more than {MAX_LINE} bytes when reading header line"),
        ));
    }
    Ok(String::from_utf8_lossy(&line).into_owned())
}

fn read_until_newline(
    reader: &mut BufReader<TcpStream>,
    line: &mut Vec<u8>,
) -> Result<usize, TransportError> {
    let mut byte = [0u8; 1];
    while line.len() <= MAX_LINE {
        if reader.read(&mut byte).map_err(classify_io)? == 0 {
            break;
        }
        line.push(byte[0]);
        if byte[0] == b'\n' {
            break;
        }
    }
    Ok(line.len())
}

/// Parse the status code out of a status line.
fn parse_status(status_line: &str) -> Result<u16, TransportError> {
    let line = status_line.trim_end_matches(['\r', '\n']);
    let mut fields = line.splitn(3, ' ');
    let version = fields.next().unwrap_or_default();
    let status = fields.next().unwrap_or_default().parse::<u16>();
    match status {
        Ok(status) if version.starts_with("HTTP/") && (100..1000).contains(&status) => Ok(status),
        _ => Err((LinkError::Http, line.to_string())),
    }
}

fn classify_io(error: std::io::Error) -> TransportError {
    let kind = match error.kind() {
        ErrorKind::TimedOut | ErrorKind::WouldBlock => LinkError::Timeout,
        _ => LinkError::Other,
    };
    (kind, error.to_string())
}

fn unreachable_url(error: ValueError) -> TransportError {
    (LinkError::Other, error.to_string())
}
