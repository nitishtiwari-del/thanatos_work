//! Validation of the curated README structure, links and weekly churn.
//!
//! The crate is the Rust successor of `scripts/validate_readme.py` and keeps its
//! behaviour byte for byte: the resource entry grammar, the category bookkeeping,
//! the duplicate detection over `casefold`ed titles and normalized URLs, the
//! HTTP link checks and the churn limits against a git revision. The Python
//! string and URL semantics the old implementation inherited from its standard
//! library are reproduced in [`py_text`] and [`url_parse`].

pub mod http_client;
pub mod py_text;
pub mod unicode_tables;
pub mod url_parse;

use std::collections::HashMap;
use std::sync::atomic::{AtomicUsize, Ordering};
use std::sync::OnceLock;

use py_text::{casefold, splitlines, strip};
use regex::Regex;
use url_parse::{urlsplit, urlunsplit};

/// The resource entry grammar. Python's `\s` covers U+001C-U+001F as well,
/// which the Rust crate omits, so the whitespace class is spelled out.
const RESOURCE_ENTRY: &str = r"^- \[([^\]]+)]\((https://[^)\t\n\x0b\x0c\r\x1c\x1d\x1e\x1f\x20\x85\u{a0}\u{1680}\u{2000}-\u{200a}\u{2028}\u{2029}\u{202f}\u{205f}\u{3000}]+)\): (.+)$";

fn resource_entry() -> &'static Regex {
    static PATTERN: OnceLock<Regex> = OnceLock::new();
    PATTERN.get_or_init(|| Regex::new(RESOURCE_ENTRY).expect("valid resource entry pattern"))
}

fn link_entry() -> &'static Regex {
    static PATTERN: OnceLock<Regex> = OnceLock::new();
    PATTERN.get_or_init(|| Regex::new(r"^- \[").expect("valid link entry pattern"))
}

/// The `User-Agent` header the link checks carry.
pub const USER_AGENT: &str = "awesome-ai-resource-validator/1.0";

/// One resource entry of the curated README, in the order the Python dataclass
/// declared its fields.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Resource {
    pub line: usize,
    pub section: String,
    pub category: String,
    pub title: String,
    pub url: String,
    pub description: String,
}

/// The `(resources, errors, warnings)` tuple `validate_text` returned.
#[derive(Debug, Default)]
pub struct Validation {
    pub resources: Vec<Resource>,
    pub errors: Vec<String>,
    pub warnings: Vec<String>,
}

/// The severity a link problem is reported with.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Severity {
    Error,
    Warning,
}

impl Severity {
    pub fn as_str(self) -> &'static str {
        match self {
            Severity::Error => "error",
            Severity::Warning => "warning",
        }
    }
}

/// The `ValueError` `normalize_url` can raise; `Display` prints only the
/// message, like CPython's `str(ValueError)`.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct ValueError(pub String);

impl std::fmt::Display for ValueError {
    fn fmt(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        formatter.write_str(&self.0)
    }
}

impl std::error::Error for ValueError {}

/// One exception family `classify_exception` tells apart, mirroring
/// `TimeoutError`/`socket.timeout`, `socket.gaierror`, `ssl.SSLError`,
/// `http.client.HTTPException` and any other `OSError`.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum LinkError {
    Timeout,
    Dns,
    Tls,
    Http,
    Other,
}

/// Normalizes a URL for duplicate detection, mirroring `urlsplit`/`urlunsplit`:
/// the scheme and host are lowercased, user information and the fragment are
/// dropped, the query is kept and the port is dropped when it is 0, or 443 on
/// `https`. Trailing slashes are stripped from the path, which defaults to `/`.
pub fn normalize_url(url: &str) -> Result<String, ValueError> {
    let parts = urlsplit(url)?;
    let hostname = parts.hostname().unwrap_or_default();
    let port = parts.port()?;
    let host = match port {
        Some(port) if port != 0 && !(parts.scheme == "https" && port == 443) => {
            format!("{hostname}:{port}")
        }
        _ => hostname,
    };
    // `path.rstrip("/") or "/"`: the trailing slashes are dropped, and an empty
    // result falls back to the root.
    let path = match parts.path.trim_end_matches('/') {
        "" => "/",
        trimmed => trimmed,
    };
    Ok(urlunsplit(&parts.scheme, &host, path, &parts.query, ""))
}

/// Validates the structure of a README document, returning the resources it
/// describes together with the errors and warnings it contains.
pub fn validate_text(text: &str) -> Validation {
    let link_entry = link_entry();
    let resource_entry = resource_entry();

    let mut validation = Validation::default();
    let mut section = String::new();
    let mut category = String::new();
    // Categories keep their insertion order, and a repeated (section, category)
    // pair moves to the new heading with its count reset, exactly like the two
    // Python dicts the old implementation used.
    let mut category_lines: HashMap<(String, String), usize> = HashMap::new();
    let mut category_order: Vec<(String, String)> = Vec::new();
    let mut category_counts: HashMap<(String, String), usize> = HashMap::new();

    for (index, line) in splitlines(text).iter().enumerate() {
        let line_number = index + 1;
        if let Some(heading) = line.strip_prefix("## ") {
            section = strip(heading).to_string();
            category = String::new();
            continue;
        }
        if let Some(heading) = line.strip_prefix("### ") {
            category = strip(heading).to_string();
            let key = (section.clone(), category.clone());
            if !category_lines.contains_key(&key) {
                category_order.push(key.clone());
            }
            category_lines.insert(key.clone(), line_number);
            category_counts.insert(key, 0);
            continue;
        }
        if !link_entry.is_match(line) {
            continue;
        }
        let Some(captures) = resource_entry.captures(line) else {
            validation.errors.push(format!("line {line_number}: malformed resource entry"));
            continue;
        };
        if category.is_empty() {
            validation.errors.push(format!(
                "line {line_number}: resource is outside a level-three category"
            ));
            continue;
        }
        let title = captures.get(1).expect("title capture").as_str();
        let url = captures.get(2).expect("url capture").as_str();
        let description = captures.get(3).expect("description capture").as_str();
        if !description.ends_with('.') {
            validation.errors.push(format!("line {line_number}: description must end with a period"));
        }
        validation.resources.push(Resource {
            line: line_number,
            section: section.clone(),
            category: category.clone(),
            title: strip(title).to_string(),
            url: url.to_string(),
            description: strip(description).to_string(),
        });
        *category_counts
            .get_mut(&(section.clone(), category.clone()))
            .expect("category registered above") += 1;
    }

    for key in &category_order {
        if category_counts[key] == 0 {
            let location = if key.0.is_empty() {
                String::new()
            } else {
                format!(" in section '{}'", key.0)
            };
            validation.errors.push(format!(
                "line {}: category '{}'{} has no resources",
                category_lines[key], key.1, location
            ));
        }
    }

    let mut seen_titles: HashMap<String, Resource> = HashMap::new();
    let mut seen_urls: HashMap<String, Resource> = HashMap::new();
    for resource in &validation.resources {
        let title_key = casefold(&resource.title);
        if let Some(first) = seen_titles.get(&title_key) {
            validation.errors.push(format!(
                "line {}: duplicate title '{}' (first used on line {})",
                resource.line, resource.title, first.line
            ));
        } else {
            seen_titles.insert(title_key, resource.clone());
        }
        match normalize_url(&resource.url) {
            Ok(url_key) => {
                if let Some(first) = seen_urls.get(&url_key) {
                    validation.errors.push(format!(
                        "line {}: duplicate URL '{}' (first used on line {})",
                        resource.line, resource.url, first.line
                    ));
                } else {
                    seen_urls.insert(url_key, resource.clone());
                }
            }
            Err(error) => {
                validation.errors.push(format!(
                    "line {}: invalid URL '{}' ({})",
                    resource.line, resource.url, error
                ));
            }
        }
    }
    validation
}

/// Classifies an HTTP status for a link check.
pub fn classify_status(status: u16, url: &str) -> Option<(Severity, String)> {
    match status {
        404 | 410 => Some((Severity::Error, format!("broken link ({status}): {url}"))),
        401 | 403 | 429 => Some((Severity::Warning, format!("link check blocked ({status}): {url}"))),
        408 => Some((Severity::Warning, format!("link check timed out ({status}): {url}"))),
        500..=599 => Some((Severity::Warning, format!("remote server error ({status}): {url}"))),
        400..=499 => Some((Severity::Error, format!("broken link ({status}): {url}"))),
        _ => None,
    }
}

/// Classifies a transport failure for a link check, mirroring the exception
/// families the Python implementation told apart.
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

/// Checks one resource link: a HEAD request carrying [`USER_AGENT`] with a 15
/// second timeout, retried with GET only for 405 and 501 answers.
pub fn check_link(resource: &Resource) -> Option<(Severity, String)> {
    match http_client::open("HEAD", &resource.url) {
        Ok(status) => {
            if matches!(status, 405 | 501) {
                match http_client::open("GET", &resource.url) {
                    Ok(get_status) => classify_status(get_status, &resource.url),
                    Err(failure) => Some(classify_exception(failure.kind, &resource.url, &failure.reason)),
                }
            } else {
                classify_status(status, &resource.url)
            }
        }
        Err(failure) => Some(classify_exception(failure.kind, &resource.url, &failure.reason)),
    }
}

/// Checks every resource link with at most 8 concurrent workers and returns the
/// errors and the warnings, each list sorted.
pub fn check_links(resources: &[Resource]) -> (Vec<String>, Vec<String>) {
    const WORKERS: usize = 8;
    if resources.is_empty() {
        return (Vec::new(), Vec::new());
    }
    let next = AtomicUsize::new(0);
    let results: Vec<Option<(Severity, String)>> = vec![None; resources.len()];
    let shared = std::sync::Mutex::new(results);
    let worker_count = WORKERS.min(resources.len());
    std::thread::scope(|scope| {
        for _ in 0..worker_count {
            scope.spawn(|| loop {
                let index = next.fetch_add(1, Ordering::SeqCst);
                if index >= resources.len() {
                    break;
                }
                let result = check_link(&resources[index]);
                let mut results = shared.lock().expect("link check results are lockable");
                let slot = results.get_mut(index).expect("every index has a slot");
                *slot = result;
            });
        }
    });
    let mut errors = Vec::new();
    let mut warnings = Vec::new();
    for (severity, message) in shared.into_inner().expect("results lockable").into_iter().flatten() {
        match severity {
            Severity::Error => errors.push(message),
            Severity::Warning => warnings.push(message),
        }
    }
    errors.sort();
    warnings.sort();
    (errors, warnings)
}

/// Enforces the weekly churn limits between two README revisions. Returns the
/// single structural complaint when either revision is invalid, otherwise the
/// limits the changes exceed.
pub fn validate_churn(base_text: &str, current_text: &str) -> Vec<String> {
    let base = validate_text(base_text);
    let current = validate_text(current_text);
    if !base.errors.is_empty() || !current.errors.is_empty() {
        return vec!["cannot calculate churn until both README versions are structurally valid".to_string()];
    }
    let mut base_map: HashMap<String, &Resource> = HashMap::new();
    for resource in &base.resources {
        base_map.insert(casefold(&resource.title), resource);
    }
    let mut current_map: HashMap<String, &Resource> = HashMap::new();
    for resource in &current.resources {
        current_map.insert(casefold(&resource.title), resource);
    }
    let mut changed_titles: Vec<String> = Vec::new();
    for (title, current_resource) in &current_map {
        match base_map.get(title) {
            Some(base_resource) if signature(base_resource) == signature(current_resource) => {}
            _ => changed_titles.push(title.clone()),
        }
    }
    for title in base_map.keys() {
        if !current_map.contains_key(title) {
            changed_titles.push(title.clone());
        }
    }
    let foundational_changes = changed_titles
        .iter()
        .filter(|title| {
            [base_map.get(*title), current_map.get(*title)]
                .into_iter()
                .flatten()
                .any(|resource| casefold(&resource.section) == "learn")
        })
        .count();
    let net_additions = current.resources.len() as i64 - base.resources.len() as i64;

    let mut errors = Vec::new();
    if changed_titles.len() > 6 {
        errors.push(format!(
            "churn limit exceeded: {} resource entries changed (maximum 6)",
            changed_titles.len()
        ));
    }
    if net_additions > 3 {
        errors.push(format!(
            "churn limit exceeded: {net_additions} net entries added (maximum 3)"
        ));
    }
    if foundational_changes > 1 {
        errors.push(format!(
            "churn limit exceeded: {foundational_changes} foundational entries changed (maximum 1)"
        ));
    }
    errors
}

/// The part of a resource that must stay identical between revisions.
fn signature(resource: &Resource) -> (&str, &str, &str, &str) {
    (&resource.section, &resource.category, &resource.url, &resource.description)
}
