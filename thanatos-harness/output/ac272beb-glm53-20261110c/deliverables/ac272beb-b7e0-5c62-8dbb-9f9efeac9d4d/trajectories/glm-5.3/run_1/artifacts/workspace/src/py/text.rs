//! Python `str` methods.
//!
//! Only the behaviours the tools rely on are implemented, and they follow
//! CPython 3.12: Unicode case mapping, the extended whitespace set used by
//! `str.isspace`, `str.splitlines` line boundaries and the split variants.

/// Whether `c` is whitespace by Python's `str.isspace`.
pub fn is_space(c: char) -> bool {
    c.is_whitespace() || matches!(c, '\u{1c}'..='\u{1f}' | '\u{85}')
}

/// Python `str.lower` (full Unicode case mapping).
pub fn lower(s: &str) -> String {
    s.to_lowercase()
}

/// Python `str.upper` (full Unicode case mapping).
pub fn upper(s: &str) -> String {
    s.to_uppercase()
}

/// Python `str.capitalize`: first character upper-cased, rest lower-cased.
pub fn capitalize(s: &str) -> String {
    let mut out = String::with_capacity(s.len());
    let mut chars = s.chars();
    if let Some(c) = chars.next() {
        out.extend(c.to_uppercase());
    }
    out.extend(chars.flat_map(|c| c.to_lowercase()));
    out
}

/// Python `str.title`: each cased character after a non-cased one is
/// upper-cased, the rest lower-cased.
pub fn title(s: &str) -> String {
    let mut out = String::with_capacity(s.len());
    let mut prev_cased = false;
    for c in s.chars() {
        let is_cased = c.is_lowercase() || c.is_uppercase();
        if is_cased {
            if prev_cased {
                out.extend(c.to_lowercase());
            } else {
                out.extend(c.to_uppercase());
            }
        } else {
            out.push(c);
        }
        prev_cased = is_cased;
    }
    out
}

/// Python `str.strip` of Unicode whitespace.
pub fn strip(s: &str) -> &str {
    s.trim_matches(is_space)
}

/// Python `str.lstrip` of Unicode whitespace.
pub fn lstrip(s: &str) -> &str {
    s.trim_start_matches(is_space)
}

/// Python `str.rstrip` of Unicode whitespace.
pub fn rstrip(s: &str) -> &str {
    s.trim_end_matches(is_space)
}

/// Python `str.splitlines` line boundaries.
const LINE_BOUNDARIES: [char; 8] = [
    '\n', '\r', '\u{b}', '\u{c}', '\u{1c}', '\u{1d}', '\u{85}', '\u{2028}',
];

/// Python `str.splitlines` (without the `keepends` variant the tools never
/// use).
pub fn splitlines(s: &str) -> Vec<String> {
    let mut lines = Vec::new();
    let mut current = String::new();
    let mut chars = s.chars().peekable();
    while let Some(c) = chars.next() {
        if c == '\r' && chars.peek() == Some(&'\n') {
            chars.next();
            lines.push(std::mem::take(&mut current));
        } else if LINE_BOUNDARIES.contains(&c) || c == '\u{1e}' || c == '\u{2029}' {
            lines.push(std::mem::take(&mut current));
        } else {
            current.push(c);
        }
    }
    lines.push(current);
    lines
}

/// Python `str.split()` with no separator: splits on runs of whitespace and
/// drops leading and trailing empty fields.
pub fn split_ws(s: &str) -> Vec<String> {
    s.split(is_space).filter(|p| !p.is_empty()).map(String::from).collect()
}

/// Python `str.split(sep)`.
pub fn split(s: &str, sep: &str) -> Vec<String> {
    s.split(sep).map(String::from).collect()
}

/// Python `str.split(sep, maxsplit)`.
pub fn split_max(s: &str, sep: &str, maxsplit: usize) -> Vec<String> {
    s.splitn(maxsplit + 1, sep).map(String::from).collect()
}

/// Python `str.replace`.
pub fn replace(s: &str, from: &str, to: &str) -> String {
    s.replace(from, to)
}

/// Python `str.startswith` for a single prefix.
pub fn starts_with(s: &str, prefix: &str) -> bool {
    s.starts_with(prefix)
}

/// Python `str.join` of an iterator with `sep`.
/// `s[start:end]` over code points, with Python's negative indices and an
/// open end.
pub fn py_slice(s: &str, start: isize, end: Option<isize>) -> String {
    let chars: Vec<char> = s.chars().collect();
    let len = chars.len() as isize;
    let clamp = |i: isize| -> isize { i.clamp(0, len) };
    let from = clamp(if start < 0 { len + start } else { start });
    let to = clamp(match end {
        Some(e) if e < 0 => len + e,
        Some(e) => e,
        None => len,
    });
    if from >= to {
        return String::new();
    }
    chars[from as usize..to as usize].iter().collect()
}

/// `s[start:]` over code points.
pub fn py_slice_from(s: &str, start: isize) -> String {
    py_slice(s, start, None)
}

/// `repr()` of a string: single quotes, unless the string holds a single
/// quote and no double quote.
pub fn py_repr_str(s: &str) -> String {
    let quote = if s.contains('\'') && !s.contains('\"') { '\"' } else { '\'' };
    let mut out = String::with_capacity(s.len() + 2);
    out.push(quote);
    for c in s.chars() {
        match c {
            '\\' => out.push_str("\\\\"),
            '\n' => out.push_str("\\n"),
            '\r' => out.push_str("\\r"),
            '\t' => out.push_str("\\t"),
            _ if c == quote => {
                out.push('\\');
                out.push(c);
            }
            _ => out.push(c),
        }
    }
    out.push(quote);
    out
}

/// `repr()` of a list of strings.
pub fn py_repr_list(items: &[String]) -> String {
    let parts: Vec<String> = items.iter().map(|i| py_repr_str(i)).collect();
    format!("[{}]", parts.join(", "))
}

/// `str.join`: the parts between `sep`, in the order the iterator gives them.
pub fn join<'a, I: Iterator<Item = &'a str>>(sep: &str, parts: I) -> String {
    let mut out = String::new();
    for (i, p) in parts.enumerate() {
        if i > 0 {
            out.push_str(sep);
        }
        out.push_str(p);
    }
    out
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn title_case_matches_python() {
        assert_eq!(title("hebontes_assets"), "Hebontes_Assets");
        assert_eq!(title("it's"), "It'S");
        assert_eq!(title("foo-bar"), "Foo-Bar");
    }

    #[test]
    fn splitlines_handles_all_boundaries() {
        assert_eq!(splitlines("a\r\nb\rc"), vec!["a", "b", "c"]);
        assert_eq!(splitlines("a\x0bb\u{85}c"), vec!["a", "b", "c"]);
        assert_eq!(splitlines(""), vec![""]);
    }
}
