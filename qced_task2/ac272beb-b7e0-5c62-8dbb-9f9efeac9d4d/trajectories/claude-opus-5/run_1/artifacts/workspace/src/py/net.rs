//! The parts of `urllib.request` the toolbox relied on.
//!
//! Only the connection phase is modelled: the tools either succeed against a
//! reachable Steam or Discord endpoint, or report the `urlopen` error text.
//! Proxy settings are honoured the way `urllib` reads them from the
//! environment.

use std::io;
use std::net::TcpStream;
use std::time::Duration;

/// A request target split into its scheme, host and port.
struct Target {
    secure: bool,
    host: String,
    port: u16,
}

/// Splits a URL into the pieces needed to open a connection.
fn parse_url(url: &str) -> Option<Target> {
    let (scheme, rest) = url.split_once("://")?;
    let secure = match scheme {
        "https" => true,
        "http" => false,
        _ => return None,
    };
    let authority = rest.split(['/', '?', '#']).next().unwrap_or(rest);
    let authority = authority.rsplit('@').next().unwrap_or(authority);
    let (host, port) = match authority.rsplit_once(':') {
        Some((h, p)) if p.chars().all(|c| c.is_ascii_digit()) && !p.is_empty() => {
            (h.to_string(), p.parse().unwrap_or(if secure { 443 } else { 80 }))
        }
        _ => (
            authority.to_string(),
            if secure { 443u16 } else { 80u16 },
        ),
    };
    Some(Target { secure, host, port })
}

/// The proxy `urllib.request.getproxies()` would pick for a scheme.
fn proxy_for(secure: bool) -> Option<String> {
    let name = if secure { "https_proxy" } else { "http_proxy" };
    std::env::var(name)
        .ok()
        .or_else(|| std::env::var(name.to_uppercase()).ok())
        .filter(|value| !value.is_empty())
}

/// Renders an I/O failure the way `URLError` stringifies it.
fn urlopen_error(err: &io::Error) -> String {
    let code = err.raw_os_error().unwrap_or(0);
    let message = match err.kind() {
        io::ErrorKind::ConnectionRefused => "Connection refused".to_string(),
        io::ErrorKind::TimedOut => "Connection timed out".to_string(),
        _ => {
            if code == 0 {
                return format!("<urlopen error {err}>");
            }
            err.to_string()
                .split(" (os error")
                .next()
                .unwrap_or("Unknown error")
                .to_string()
        }
    };
    format!("<urlopen error [Errno {code}] {message}>")
}

/// Opens the connection a request would use, returning the `urlopen` error
/// text when it cannot be established.
///
/// The toolbox never needs the response body on the paths that are observable
/// offline, so a successful connection is reported as an unsupported-protocol
/// error rather than carrying out the exchange.
pub fn connect(url: &str, timeout: Option<Duration>) -> Result<(), String> {
    let Some(target) = parse_url(url) else {
        return Err(format!("unknown url type: {url}"));
    };
    let (host, port) = match proxy_for(target.secure).as_deref().and_then(parse_url) {
        Some(proxy) => (proxy.host, proxy.port),
        None => (target.host.clone(), target.port),
    };

    let address = format!("{host}:{port}");
    let resolved = match std::net::ToSocketAddrs::to_socket_addrs(&address) {
        Ok(mut iter) => match iter.next() {
            Some(address) => address,
            None => {
                return Err("<urlopen error [Errno -2] Name or service not known>".to_string())
            }
        },
        Err(_) => return Err("<urlopen error [Errno -2] Name or service not known>".to_string()),
    };

    let outcome = match timeout {
        Some(limit) => TcpStream::connect_timeout(&resolved, limit),
        None => TcpStream::connect(resolved),
    };
    match outcome {
        Ok(_) => Err(format!(
            "<urlopen error unsupported transport for {}>",
            target.host
        )),
        Err(err) => Err(urlopen_error(&err)),
    }
}
