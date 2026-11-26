//! Link checking and the classification of its results.

use std::sync::atomic::{AtomicUsize, Ordering};
use std::sync::Mutex;
use std::thread;

use crate::http::fetch_status;
use crate::structure::Resource;

/// The user agent the link checks identify themselves with.
pub const USER_AGENT: &str = "awesome-ai-resource-validator/1.0";

/// How many links are checked at the same time.
const MAX_WORKERS: usize = 8;

/// How serious a link check result is.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Severity {
    Error,
    Warning,
}

impl Severity {
    /// The name the severity is reported under.
    pub fn as_str(self) -> &'static str {
        match self {
            Severity::Error => "error",
            Severity::Warning => "warning",
        }
    }
}

/// The transport failures a link check can run into.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum LinkError {
    Timeout,
    Dns,
    Tls,
    Http,
    Other,
}

/// Classify the status code a link answered with.
pub fn classify_status(status: u16, url: &str) -> Option<(Severity, String)> {
    match status {
        404 | 410 => Some((Severity::Error, format!("broken link ({status}): {url}"))),
        401 | 403 | 429 => Some((
            Severity::Warning,
            format!("link check blocked ({status}): {url}"),
        )),
        408 => Some((
            Severity::Warning,
            format!("link check timed out ({status}): {url}"),
        )),
        status if status >= 500 => Some((
            Severity::Warning,
            format!("remote server error ({status}): {url}"),
        )),
        status if status >= 400 => Some((Severity::Error, format!("broken link ({status}): {url}"))),
        _ => None,
    }
}

/// Classify the transport failure a link check ran into.
pub fn classify_exception(kind: LinkError, url: &str, reason: &str) -> (Severity, String) {
    match kind {
        LinkError::Timeout => (
            Severity::Warning,
            format!("link check timed out: {url} ({reason})"),
        ),
        LinkError::Dns | LinkError::Tls | LinkError::Other => (
            Severity::Error,
            format!("unreachable link: {url} ({reason})"),
        ),
        LinkError::Http => (
            Severity::Warning,
            format!("link check interrupted: {url} ({reason})"),
        ),
    }
}

/// Check a single resource link, retrying with `GET` when `HEAD` is not allowed.
pub fn check_link(resource: &Resource) -> Option<(Severity, String)> {
    match fetch_status(&resource.url, "HEAD") {
        Ok(status) if !matches!(status, 405 | 501) => {
            return classify_status(status, &resource.url)
        }
        Ok(_) => {}
        Err((kind, reason)) => return Some(classify_exception(kind, &resource.url, &reason)),
    }
    match fetch_status(&resource.url, "GET") {
        Ok(status) => classify_status(status, &resource.url),
        Err((kind, reason)) => Some(classify_exception(kind, &resource.url, &reason)),
    }
}

/// Check every resource link and return the sorted errors and warnings.
pub fn check_links(resources: &[Resource]) -> (Vec<String>, Vec<String>) {
    let next = AtomicUsize::new(0);
    let results = Mutex::new(Vec::new());
    thread::scope(|scope| {
        for _ in 0..MAX_WORKERS.min(resources.len()) {
            scope.spawn(|| loop {
                let index = next.fetch_add(1, Ordering::Relaxed);
                let Some(resource) = resources.get(index) else {
                    break;
                };
                if let Some(result) = check_link(resource) {
                    results
                        .lock()
                        .expect("link check results are not poisoned")
                        .push(result);
                }
            });
        }
    });

    let mut errors = Vec::new();
    let mut warnings = Vec::new();
    for (severity, message) in results
        .into_inner()
        .expect("link check results are not poisoned")
    {
        match severity {
            Severity::Error => errors.push(message),
            Severity::Warning => warnings.push(message),
        }
    }
    errors.sort();
    warnings.sort();
    (errors, warnings)
}
