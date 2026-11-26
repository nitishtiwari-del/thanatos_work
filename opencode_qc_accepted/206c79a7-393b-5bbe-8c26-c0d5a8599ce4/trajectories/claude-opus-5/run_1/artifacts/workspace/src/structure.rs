//! Structural validation of the curated README.

use std::collections::HashMap;
use std::sync::OnceLock;

use regex::Regex;

use crate::url::normalize_url;

/// A single resource entry of the curated list.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Resource {
    pub line: usize,
    pub section: String,
    pub category: String,
    pub title: String,
    pub url: String,
    pub description: String,
}

/// The outcome of a structural validation run.
#[derive(Debug, Clone)]
pub struct Validation {
    pub resources: Vec<Resource>,
    pub errors: Vec<String>,
    pub warnings: Vec<String>,
}

/// A level-three category together with the resources counted below it.
struct CategoryTally {
    section: String,
    category: String,
    line: usize,
    count: usize,
}

fn resource_pattern() -> &'static Regex {
    static PATTERN: OnceLock<Regex> = OnceLock::new();
    PATTERN.get_or_init(|| {
        Regex::new(r"^- \[([^\]]+)\]\((https://[^)\s]+)\): (.+)$").expect("valid resource pattern")
    })
}

/// Validate the structure of a README document.
pub fn validate_text(text: &str) -> Validation {
    let mut resources: Vec<Resource> = Vec::new();
    let mut errors: Vec<String> = Vec::new();
    let mut section = String::new();
    let mut categories: Vec<CategoryTally> = Vec::new();
    let mut category_indexes: HashMap<(String, String), usize> = HashMap::new();
    let mut open_category: Option<usize> = None;

    for (offset, line) in split_lines(text).into_iter().enumerate() {
        let line_number = offset + 1;
        if let Some(name) = line.strip_prefix("## ") {
            section = name.trim().to_string();
            open_category = None;
            continue;
        }
        if let Some(name) = line.strip_prefix("### ") {
            let category = name.trim().to_string();
            let key = (section.clone(), category.clone());
            let index = match category_indexes.get(&key) {
                Some(&index) => index,
                None => {
                    category_indexes.insert(key, categories.len());
                    categories.push(CategoryTally {
                        section: section.clone(),
                        category,
                        line: line_number,
                        count: 0,
                    });
                    categories.len() - 1
                }
            };
            categories[index].line = line_number;
            categories[index].count = 0;
            open_category = Some(index);
            continue;
        }
        if !line.starts_with("- [") {
            continue;
        }
        let Some(entry) = resource_pattern().captures(line) else {
            errors.push(format!("line {line_number}: malformed resource entry"));
            continue;
        };
        let index = match open_category {
            Some(index) if !categories[index].category.is_empty() => index,
            _ => {
                errors.push(format!(
                    "line {line_number}: resource is outside a level-three category"
                ));
                continue;
            }
        };
        let title = &entry[1];
        let url = &entry[2];
        let description = &entry[3];
        if !description.ends_with('.') {
            errors.push(format!(
                "line {line_number}: description must end with a period"
            ));
        }
        resources.push(Resource {
            line: line_number,
            section: section.clone(),
            category: categories[index].category.clone(),
            title: title.trim().to_string(),
            url: url.to_string(),
            description: description.trim().to_string(),
        });
        categories[index].count += 1;
    }

    for tally in &categories {
        if tally.count == 0 {
            let location = if tally.section.is_empty() {
                String::new()
            } else {
                format!(" in section '{}'", tally.section)
            };
            errors.push(format!(
                "line {}: category '{}'{} has no resources",
                tally.line, tally.category, location
            ));
        }
    }

    let mut seen_titles: HashMap<String, usize> = HashMap::new();
    let mut seen_urls: HashMap<String, usize> = HashMap::new();
    for resource in &resources {
        match seen_titles.get(&casefold(&resource.title)) {
            Some(first) => errors.push(format!(
                "line {}: duplicate title '{}' (first used on line {first})",
                resource.line, resource.title
            )),
            None => {
                seen_titles.insert(casefold(&resource.title), resource.line);
            }
        }

        let url_key = match normalize_url(&resource.url) {
            Ok(url_key) => url_key,
            Err(error) => {
                errors.push(format!(
                    "line {}: invalid URL '{}' ({error})",
                    resource.line, resource.url
                ));
                continue;
            }
        };
        match seen_urls.get(&url_key) {
            Some(first) => errors.push(format!(
                "line {}: duplicate URL '{}' (first used on line {first})",
                resource.line, resource.url
            )),
            None => {
                seen_urls.insert(url_key, resource.line);
            }
        }
    }

    Validation {
        resources,
        errors,
        warnings: Vec::new(),
    }
}

/// Fold a heading or title for case-insensitive comparison.
pub(crate) fn casefold(text: &str) -> String {
    text.to_lowercase()
}

/// Split text on every boundary Python's `str.splitlines` recognises.
fn split_lines(text: &str) -> Vec<&str> {
    let mut lines = Vec::new();
    let mut start = 0;
    let mut characters = text.char_indices();
    while let Some((index, character)) = characters.next() {
        if !is_line_boundary(character) {
            continue;
        }
        lines.push(&text[start..index]);
        start = index + character.len_utf8();
        if character == '\r' && text[start..].starts_with('\n') {
            characters.next();
            start += 1;
        }
    }
    if start < text.len() {
        lines.push(&text[start..]);
    }
    lines
}

fn is_line_boundary(character: char) -> bool {
    matches!(
        character,
        '\n' | '\r'
            | '\u{0b}'
            | '\u{0c}'
            | '\u{1c}'
            | '\u{1d}'
            | '\u{1e}'
            | '\u{85}'
            | '\u{2028}'
            | '\u{2029}'
    )
}
