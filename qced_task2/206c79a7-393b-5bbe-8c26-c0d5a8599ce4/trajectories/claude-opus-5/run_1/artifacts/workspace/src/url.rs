//! URL splitting and normalisation following `urllib.parse`.

use std::fmt;

/// The error raised by [`normalize_url`] for URLs that cannot be parsed.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct ValueError(pub String);

impl fmt::Display for ValueError {
    fn fmt(&self, formatter: &mut fmt::Formatter<'_>) -> fmt::Result {
        formatter.write_str(&self.0)
    }
}

impl std::error::Error for ValueError {}

/// Schemes that keep an empty authority when a URL is reassembled.
const USES_NETLOC: [&str; 26] = [
    "",
    "ftp",
    "gopher",
    "nntp",
    "telnet",
    "imap",
    "wais",
    "file",
    "mms",
    "http",
    "https",
    "shttp",
    "snews",
    "prospero",
    "rtsp",
    "rtspu",
    "rsync",
    "svn",
    "svn+ssh",
    "sftp",
    "nfs",
    "git",
    "git+ssh",
    "ws",
    "wss",
    "itms-services",
];

/// The components of a split URL, without the fragment the validator discards.
pub(crate) struct SplitUrl {
    pub(crate) scheme: String,
    pub(crate) netloc: String,
    pub(crate) path: String,
    pub(crate) query: String,
}

impl SplitUrl {
    /// The host and the port of the authority, with user info and brackets removed.
    fn host_and_port(&self) -> (&str, Option<&str>) {
        let hostinfo = match self.netloc.rfind('@') {
            Some(index) => &self.netloc[index + 1..],
            None => self.netloc.as_str(),
        };
        let (host, port) = match hostinfo.find('[') {
            Some(index) => {
                let (host, after) = partition(&hostinfo[index + 1..], ']');
                (host, partition(after, ':').1)
            }
            None => partition(hostinfo, ':'),
        };
        (host, if port.is_empty() { None } else { Some(port) })
    }

    /// The host of the authority, or `None` when the URL carries no host.
    pub(crate) fn host(&self) -> Option<&str> {
        let (host, _) = self.host_and_port();
        if host.is_empty() {
            None
        } else {
            Some(host)
        }
    }

    /// The port of the authority, or `None` when the URL carries no port.
    pub(crate) fn port(&self) -> Result<Option<u32>, ValueError> {
        let (_, port) = self.host_and_port();
        let Some(port) = port else {
            return Ok(None);
        };
        if !port.chars().all(|character| character.is_ascii_digit()) {
            return Err(ValueError(format!(
                "Port could not be cast to integer value as {}",
                py_repr(port)
            )));
        }
        let digits = port.trim_start_matches('0');
        let number = if digits.is_empty() {
            0
        } else {
            digits.parse::<u32>().unwrap_or(u32::MAX)
        };
        if number > 65535 {
            return Err(ValueError("Port out of range 0-65535".to_string()));
        }
        Ok(Some(number))
    }
}

/// Split a URL into scheme, authority, path and query, dropping the fragment.
pub(crate) fn urlsplit(url: &str) -> Result<SplitUrl, ValueError> {
    let stripped = url.trim_start_matches(|character| character <= '\u{20}');
    let mut rest: String = stripped
        .chars()
        .filter(|character| !matches!(character, '\t' | '\r' | '\n'))
        .collect();

    let mut scheme = String::new();
    if let Some(index) = rest.find(':') {
        let candidate = &rest[..index];
        let starts_with_letter = candidate
            .chars()
            .next()
            .is_some_and(|character| character.is_ascii_alphabetic());
        if starts_with_letter && candidate.chars().all(is_scheme_character) {
            scheme = candidate.to_lowercase();
            rest = rest[index + 1..].to_string();
        }
    }

    let mut netloc = String::new();
    if rest.starts_with("//") {
        let delimiter = rest[2..]
            .find(['/', '?', '#'])
            .map_or(rest.len(), |index| index + 2);
        netloc = rest[2..delimiter].to_string();
        rest = rest[delimiter..].to_string();
        check_bracketed_netloc(&netloc)?;
    }

    if let Some(index) = rest.find('#') {
        rest.truncate(index);
    }
    let mut query = String::new();
    if let Some(index) = rest.find('?') {
        query = rest[index + 1..].to_string();
        rest.truncate(index);
    }

    Ok(SplitUrl {
        scheme,
        netloc,
        path: rest,
        query,
    })
}

/// Reject authorities whose bracketed host is not delimited properly.
fn check_bracketed_netloc(netloc: &str) -> Result<(), ValueError> {
    let invalid = ValueError("Invalid IPv6 URL".to_string());
    let hostinfo = match netloc.rfind('@') {
        Some(index) => &netloc[index + 1..],
        None => netloc,
    };
    match hostinfo.find('[') {
        Some(index) => {
            if index > 0 || !hostinfo.contains(']') {
                return Err(invalid);
            }
            let (_, after) = partition(&hostinfo[index + 1..], ']');
            if !after.is_empty() && !after.starts_with(':') {
                return Err(invalid);
            }
            Ok(())
        }
        None if hostinfo.contains(']') => Err(invalid),
        None => Ok(()),
    }
}

/// Reassemble a URL from its components, leaving out the fragment.
fn urlunsplit(scheme: &str, netloc: &str, path: &str, query: &str) -> String {
    let mut url = path.to_string();
    if !netloc.is_empty()
        || (!scheme.is_empty() && USES_NETLOC.contains(&scheme) && !url.starts_with("//"))
    {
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
    url
}

/// Reduce a URL to a comparable form by lowercasing the scheme and the host,
/// dropping user info, the default HTTPS port, trailing slashes and the fragment.
pub fn normalize_url(url: &str) -> Result<String, ValueError> {
    let parts = urlsplit(url)?;
    let mut hostname = parts.host().unwrap_or_default().to_lowercase();
    if let Some(port) = parts.port()? {
        if port != 0 && !(parts.scheme == "https" && port == 443) {
            hostname = format!("{hostname}:{port}");
        }
    }
    let path = parts.path.trim_end_matches('/');
    let path = if path.is_empty() { "/" } else { path };
    Ok(urlunsplit(&parts.scheme, &hostname, path, &parts.query))
}

/// Split `text` at the first `separator`, returning the empty string for a missing tail.
fn partition(text: &str, separator: char) -> (&str, &str) {
    match text.find(separator) {
        Some(index) => (&text[..index], &text[index + separator.len_utf8()..]),
        None => (text, ""),
    }
}

fn is_scheme_character(character: char) -> bool {
    character.is_ascii_alphanumeric() || matches!(character, '+' | '-' | '.')
}

/// Render `value` the way Python's `repr` renders a string.
fn py_repr(value: &str) -> String {
    let quote = if value.contains('\'') && !value.contains('"') {
        '"'
    } else {
        '\''
    };
    let mut repr = String::with_capacity(value.len() + 2);
    repr.push(quote);
    for character in value.chars() {
        match character {
            '\\' => repr.push_str("\\\\"),
            '\n' => repr.push_str("\\n"),
            '\r' => repr.push_str("\\r"),
            '\t' => repr.push_str("\\t"),
            character if character == quote => {
                repr.push('\\');
                repr.push(character);
            }
            character if (character as u32) < 0x20 || character as u32 == 0x7f => {
                repr.push_str(&format!("\\x{:02x}", character as u32));
            }
            character => repr.push(character),
        }
    }
    repr.push(quote);
    repr
}
