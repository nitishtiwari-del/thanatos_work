//! HTTP the way `urllib.request` and `requests` made it, via `curl`.
//!
//! The offline crate set has no HTTP client, so the toolbox's few web calls are
//! made by starting `curl`, which reads the same `http_proxy`/`https_proxy`
//! variables `urllib` does.  Only the parts the tools inspect are modelled:
//! the status code, the response body and the failure text.

use super::proc::run_capture;

/// A completed HTTP request.
pub struct Response {
    pub status: u16,
    pub body: String,
}

/// Performs a POST with a URL-encoded form body, like
/// `urllib.request.urlopen(Request(url, data=..., method='POST'))`.
///
/// `form` is the `data` mapping passed to `urlencode`, in insertion order.
pub fn post_form(url: &str, form: &[(String, String)], timeout: f64) -> Result<Response, String> {
    let body = urlenc(form);
    let headers = vec![(
        "Content-Type".to_string(),
        "application/x-www-form-urlencoded".to_string(),
    )];
    let args = build_args(url, Some(&body), &headers, timeout);
    finish(args)
}

/// Performs a GET, like `urllib.request.urlopen(Request(url, headers=...))`.
pub fn get(url: &str, headers: &[(String, String)], timeout: f64) -> Result<Response, String> {
    let args = build_args(url, None, headers, timeout);
    finish(args)
}

/// The argument list for `curl`.
///
/// `-f` makes curl fail on HTTP errors the way `urlopen` raises, and
/// `-s -S` keeps its progress meter off while surfacing connection errors.
fn build_args(
    url: &str,
    body: Option<&str>,
    headers: &[(String, String)],
    timeout: f64,
) -> Vec<String> {
    let mut args = vec!["-s".to_string(), "-S".to_string()];
    if body.is_some() {
        args.push("-f".to_string());
    }
    args.push("--max-time".to_string());
    args.push(seconds_arg(timeout));
    if let Some(data) = body {
        args.push("--data-binary".to_string());
        args.push(data.to_string());
    }
    for (name, value) in headers {
        args.push("-H".to_string());
        args.push(format!("{name}: {value}"));
    }
    args.push(url.to_string());
    args
}

/// `urllib.parse.urlencode` for the query/form encoding the tools use.
fn urlenc(form: &[(String, String)]) -> String {
    let mut out = String::new();
    for (i, (k, v)) in form.iter().enumerate() {
        if i > 0 {
            out.push('&');
        }
        out.push_str(&quote(k));
        out.push('=');
        out.push_str(&quote(v));
    }
    out
}

/// `urllib.parse.quote_plus` for the characters these bodies contain.
fn quote(s: &str) -> String {
    let mut out = String::new();
    for b in s.bytes() {
        match b {
            b'A'..=b'Z' | b'a'..=b'z' | b'0'..=b'9' | b'.' | b'-' | b'_' | b'~' => {
                out.push(b as char)
            }
            b' ' => out.push('+'),
            _ => out.push_str(&format!("%{b:02X}")),
        }
    }
    out
}

/// Renders a timeout the way curl takes it.
fn seconds_arg(timeout: f64) -> String {
    format!("{}", timeout)
}

/// Runs curl and maps the outcome onto the Python-facing result.
fn finish(args: Vec<String>) -> Result<Response, String> {
    let refs: Vec<&str> = args.iter().map(String::as_str).collect();
    match run_capture(&refs, None, None, true) {
        Ok(out) => {
            if out.status == 0 {
                Ok(Response { status: 200, body: out.stdout })
            } else {
                Err(format!("curl: ({}), {}", out.status, out.stderr))
            }
        }
        Err(e) => Err(e.to_string()),
    }
}
