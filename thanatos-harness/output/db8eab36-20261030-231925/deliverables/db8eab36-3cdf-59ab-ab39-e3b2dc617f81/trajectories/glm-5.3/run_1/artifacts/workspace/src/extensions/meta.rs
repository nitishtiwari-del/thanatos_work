//! The `meta` extension: document meta-data.

use crate::core::Markdown;
use fancy_regex::Regex;
use std::sync::OnceLock;

fn meta_re() -> &'static Regex {
    static RE: OnceLock<Regex> = OnceLock::new();
    RE.get_or_init(|| {
        crate::pytext::py_compile(r"^[ ]{0,3}(?P<key>[A-Za-z0-9_-]+):\s*(?P<value>.*)")
    })
}

fn meta_more_re() -> &'static Regex {
    static RE: OnceLock<Regex> = OnceLock::new();
    RE.get_or_init(|| crate::pytext::py_compile(r"^[ ]{4,}(?P<value>.*)"))
}

fn begin_re() -> &'static Regex {
    static RE: OnceLock<Regex> = OnceLock::new();
    RE.get_or_init(|| crate::pytext::py_compile(r"^-{3}(\s.*)?"))
}

fn end_re() -> &'static Regex {
    static RE: OnceLock<Regex> = OnceLock::new();
    RE.get_or_init(|| crate::pytext::py_compile(r"^(-{3}|\.{3})(\s.*)?"))
}

/// `MetaPreprocessor.run`: parse the meta-data and store it on the instance.
pub fn run(md: &mut Markdown, mut lines: Vec<String>) -> Vec<String> {
    let mut meta: Vec<(String, Vec<String>)> = Vec::new();
    let mut key: Option<String> = None;
    if let Some(first) = lines.first() {
        if begin_re().is_match(first).unwrap_or(false) {
            lines.remove(0);
        }
    }
    let mut lines = lines;
    while !lines.is_empty() {
        let line = lines.remove(0);
        let m1 = meta_re().captures(&line).ok().flatten();
        if line.trim().is_empty() || end_re().is_match(&line).unwrap_or(false) {
            // A blank line or the end of the YAML header: done.
            break;
        }
        if let Some(m1) = m1 {
            let key_name = m1.name("key").map(|g| g.as_str()).unwrap_or_default();
            key = Some(
                key_name
                    .trim()
                    .to_lowercase(),
            );
            let value = m1.name("value").map(|g| g.as_str()).unwrap_or_default().trim();
            let key = key.clone().unwrap_or_default();
            match meta.iter_mut().find(|(k, _)| *k == key) {
                Some((_, values)) => values.push(value.to_string()),
                None => meta.push((key, vec![value.to_string()])),
            }
        } else {
            let m2 = meta_more_re().captures(&line).ok().flatten();
            if let (Some(m2), Some(key)) = (m2, &key) {
                // Add another line to the existing key.
                let value = m2.name("value").map(|g| g.as_str()).unwrap_or_default().trim();
                match meta.iter_mut().find(|(k, _)| k == key) {
                    Some((_, values)) => values.push(value.to_string()),
                    None => meta.push((key.clone(), vec![value.to_string()])),
                }
            } else {
                lines.insert(0, line);
                // No meta-data: done.
                break;
            }
        }
    }
    md.meta = meta;
    lines
}
