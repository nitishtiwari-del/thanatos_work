//! String helpers with Python 3 semantics.

/// `str.capitalize()`: title-case the first character, lower-case the rest.
pub fn capitalize(text: &str) -> String {
    let mut chars = text.chars();
    match chars.next() {
        None => String::new(),
        Some(first) => {
            let mut out: String = first.to_uppercase().collect();
            out.extend(chars.flat_map(|c| c.to_lowercase()));
            out
        }
    }
}

/// `str.title()`: upper-case the first letter of every run of letters.
pub fn title(text: &str) -> String {
    let mut out = String::with_capacity(text.len());
    let mut previous_is_cased = false;
    for c in text.chars() {
        if previous_is_cased {
            out.extend(c.to_lowercase());
        } else {
            out.extend(c.to_uppercase());
        }
        previous_is_cased = c.is_alphabetic();
    }
    out
}

/// `str.strip()`: remove leading and trailing Python whitespace.
pub fn strip(text: &str) -> &str {
    text.trim_matches(is_py_space)
}

/// True for the characters Python's `str.strip()` removes by default.
pub fn is_py_space(c: char) -> bool {
    c.is_whitespace() || c == '\u{0b}' || c == '\u{0c}' || c == '\u{1c}' || c == '\u{1d}'
}

/// `str.splitlines()`: split on Python's line boundaries, dropping them.
pub fn splitlines(text: &str) -> Vec<String> {
    let mut out = Vec::new();
    let mut current = String::new();
    let mut chars = text.chars().peekable();
    while let Some(c) = chars.next() {
        match c {
            '\n' | '\u{0b}' | '\u{0c}' | '\u{1c}' | '\u{1d}' | '\u{1e}' | '\u{85}' | '\u{2028}'
            | '\u{2029}' => {
                out.push(std::mem::take(&mut current));
            }
            '\r' => {
                if chars.peek() == Some(&'\n') {
                    chars.next();
                }
                out.push(std::mem::take(&mut current));
            }
            other => current.push(other),
        }
    }
    if !current.is_empty() {
        out.push(current);
    }
    out
}

/// `file.readlines()`: split after every `\n`, keeping the terminators.
pub fn splitlines_keepends(text: &str) -> Vec<String> {
    let mut out = Vec::new();
    let mut current = String::new();
    for c in text.chars() {
        current.push(c);
        if c == '\n' {
            out.push(std::mem::take(&mut current));
        }
    }
    if !current.is_empty() {
        out.push(current);
    }
    out
}

/// Pads `text` on the right to `width` characters, like `f"{text:<width}"`.
pub fn ljust(text: &str, width: usize) -> String {
    let len = text.chars().count();
    if len >= width {
        text.to_string()
    } else {
        format!("{}{}", text, " ".repeat(width - len))
    }
}

/// Pads `text` on the left to `width` characters, like `f"{text:>width}"`.
pub fn rjust(text: &str, width: usize) -> String {
    let len = text.chars().count();
    if len >= width {
        text.to_string()
    } else {
        format!("{}{}", " ".repeat(width - len), text)
    }
}

/// Collapses every run of whitespace into a single space, like
/// `textwrap`'s whitespace matcher used by `argparse`.
pub fn collapse_whitespace(text: &str) -> String {
    let mut out = String::with_capacity(text.len());
    for c in text.chars() {
        if c.is_whitespace() {
            out.push(' ');
        } else {
            out.push(c);
        }
    }
    out
}

/// A simplified `textwrap.wrap` matching the greedy algorithm `argparse` uses
/// on whitespace-collapsed, stripped text.
pub fn wrap(text: &str, width: usize) -> Vec<String> {
    let mut lines = Vec::new();
    let mut current = String::new();
    for word in text.split(' ').filter(|w| !w.is_empty()) {
        if current.is_empty() {
            current.push_str(word);
        } else if current.chars().count() + 1 + word.chars().count() <= width {
            current.push(' ');
            current.push_str(word);
        } else {
            lines.push(std::mem::take(&mut current));
            current.push_str(word);
        }
    }
    if !current.is_empty() {
        lines.push(current);
    }
    lines
}

/// Python's `repr()` of a `str`, used by `argparse` error messages.
pub fn repr(text: &str) -> String {
    let quote = if text.contains('\'') && !text.contains('"') {
        '"'
    } else {
        '\''
    };
    let mut out = String::new();
    out.push(quote);
    for c in text.chars() {
        match c {
            '\\' => out.push_str("\\\\"),
            '\n' => out.push_str("\\n"),
            '\r' => out.push_str("\\r"),
            '\t' => out.push_str("\\t"),
            c if c == quote => {
                out.push('\\');
                out.push(c);
            }
            c if (c as u32) < 0x20 || c as u32 == 0x7f => {
                out.push_str(&format!("\\x{:02x}", c as u32));
            }
            c => out.push(c),
        }
    }
    out.push(quote);
    out
}

/// `str.isascii()`.
pub fn is_ascii(text: &str) -> bool {
    text.is_ascii()
}

/// Python's `repr()` of a list of strings, as `subprocess` errors show it.
pub fn repr_list(items: &[String]) -> String {
    let rendered: Vec<String> = items.iter().map(|item| repr(item)).collect();
    format!("[{}]", rendered.join(", "))
}
