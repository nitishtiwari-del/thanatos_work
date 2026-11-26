//! Python string semantics that differ from Rust's.
//!
//! Python-Markdown relies on `str.strip`, `str.expandtabs`, `str.capitalize` and
//! friends. Their exact definitions are part of the behaviour being reproduced,
//! so they are implemented here instead of using the nearest Rust equivalent.

use crate::data::titlecase::TITLECASE;

/// The characters for which Python's `str.isspace()` is true.
///
/// This is wider than Rust's `char::is_whitespace`: it also contains the four
/// information separators `U+001C`..`U+001F`.
pub fn is_py_space(c: char) -> bool {
    matches!(c, '\u{1c}'..='\u{1f}') || c.is_whitespace()
}

/// `str.strip()` with no argument.
pub fn strip(s: &str) -> &str {
    s.trim_matches(is_py_space)
}

/// `str.lstrip()` with no argument.
pub fn lstrip(s: &str) -> &str {
    s.trim_start_matches(is_py_space)
}

/// `str.rstrip()` with no argument.
pub fn rstrip(s: &str) -> &str {
    s.trim_end_matches(is_py_space)
}

/// `str.strip(chars)`.
pub fn strip_chars<'a>(s: &'a str, chars: &str) -> &'a str {
    s.trim_matches(|c| chars.contains(c))
}

/// `str.lstrip(chars)`.
pub fn lstrip_chars<'a>(s: &'a str, chars: &str) -> &'a str {
    s.trim_start_matches(|c| chars.contains(c))
}

/// `str.rstrip(chars)`.
pub fn rstrip_chars<'a>(s: &'a str, chars: &str) -> &'a str {
    s.trim_end_matches(|c| chars.contains(c))
}

/// `str.split(sep)` for a non-empty separator: never collapses empty fields.
pub fn split<'a>(s: &'a str, sep: &str) -> Vec<&'a str> {
    s.split(sep).collect()
}

/// `str.split()` with no argument: split on runs of whitespace, no empty fields.
pub fn split_whitespace(s: &str) -> Vec<&str> {
    s.split(is_py_space).filter(|p| !p.is_empty()).collect()
}

/// `str.expandtabs(tabsize)`.
///
/// The column counter restarts after `\n` and `\r`; a tab size of zero removes
/// tabs altogether.
pub fn expandtabs(s: &str, tabsize: usize) -> String {
    let mut out = String::with_capacity(s.len());
    let mut col = 0usize;
    for c in s.chars() {
        match c {
            '\t' => {
                if tabsize > 0 {
                    let pad = tabsize - col % tabsize;
                    out.extend(std::iter::repeat(' ').take(pad));
                    col += pad;
                }
            }
            '\n' | '\r' => {
                out.push(c);
                col = 0;
            }
            _ => {
                out.push(c);
                col += 1;
            }
        }
    }
    out
}

/// `str.capitalize()`: title case the first character, lower case the rest.
pub fn capitalize(s: &str) -> String {
    let mut chars = s.chars();
    let Some(first) = chars.next() else {
        return String::new();
    };
    let mut out = String::with_capacity(s.len());
    match TITLECASE.binary_search_by_key(&(first as u32), |e| e.0) {
        Ok(i) => out.push_str(TITLECASE[i].1),
        Err(_) => out.extend(first.to_uppercase()),
    }
    for c in chars {
        out.extend(c.to_lowercase());
    }
    out
}

/// `str.lower()`.
pub fn lower(s: &str) -> String {
    s.to_lowercase()
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn expandtabs_resets_at_newlines() {
        assert_eq!(expandtabs("a\tb\n\tc", 4), "a   b\n    c");
        assert_eq!(expandtabs("\t", 0), "");
    }

    #[test]
    fn capitalize_uses_title_case() {
        assert_eq!(capitalize("note"), "Note");
        assert_eq!(capitalize("\u{df}x"), "Ssx");
        assert_eq!(capitalize(""), "");
    }

    #[test]
    fn information_separators_are_space() {
        assert_eq!(strip("\u{1c}a\u{1f}"), "a");
    }
}
