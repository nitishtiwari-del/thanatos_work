//! Python-compatible text primitives.
//!
//! The validator must treat input the way the Python implementation did: line
//! handling follows `str.splitlines`, trimming follows `str.strip`,
//! case-insensitive comparison follows `str.casefold`, scheme and host
//! normalisation follows `str.lower` (including the Greek final-sigma rule) and
//! URL error messages embed `repr()` strings. The character data backing these
//! primitives lives in [`crate::unicode_tables`].

use crate::unicode_tables::{casefold_char, decimal_digit, lower_char, Mapping, NON_PRINTABLE_RANGES};

/// Matches `str.isspace()` and the `\s` class of Python's `re` module: the
/// Unicode White_Space set plus the U+001C-U+001F file/group/record/unit
/// separators, which CPython also classifies as whitespace.
pub fn is_space(ch: char) -> bool {
    matches!(
        ch,
        '\t' | '\n' | '\u{0b}' | '\u{0c}' | '\r' | '\u{1c}'..='\u{1f}' | ' ' | '\u{85}' | '\u{a0}' | '\u{1680}'
            | '\u{2000}'..='\u{200a}' | '\u{2028}' | '\u{2029}' | '\u{202f}' | '\u{205f}' | '\u{3000}'
    )
}

/// Matches `str.strip()`.
pub fn strip(text: &str) -> &str {
    text.trim_matches(is_space)
}

/// Matches `str.lstrip()`.
pub fn strip_start(text: &str) -> &str {
    text.trim_start_matches(is_space)
}

/// Matches `str.splitlines()`: `\r\n`, `\r` and `\n` plus the vertical tab, form
/// feed, U+001C-U+001E, NEL, LINE SEPARATOR and PARAGRAPH SEPARATOR each form a
/// single line boundary, and no trailing empty line is produced.
pub fn splitlines(text: &str) -> Vec<&str> {
    let mut lines = Vec::new();
    let mut start = 0;
    let mut chars = text.char_indices().peekable();
    while let Some((index, ch)) = chars.next() {
        let boundary = if ch == '\r' && chars.peek().is_some_and(|&(_, next)| next == '\n') {
            chars.next();
            2
        } else if is_line_break(ch) {
            ch.len_utf8()
        } else {
            0
        };
        if boundary > 0 {
            lines.push(&text[start..index]);
            start = index + boundary;
        }
    }
    if start < text.len() {
        lines.push(&text[start..]);
    }
    lines
}

fn is_line_break(ch: char) -> bool {
    matches!(
        ch,
        '\n' | '\r' | '\u{0b}' | '\u{0c}' | '\u{1c}' | '\u{1d}' | '\u{1e}' | '\u{85}' | '\u{2028}' | '\u{2029}'
    )
}

/// Matches `str.casefold()`.
pub fn casefold(text: &str) -> String {
    let mut folded = String::with_capacity(text.len());
    for ch in text.chars() {
        match casefold_char(ch) {
            Some(Mapping::Char(mapped)) => folded.push(mapped),
            Some(Mapping::Str(expansion)) => folded.push_str(expansion),
            None => folded.push(ch),
        }
    }
    folded
}

/// Matches `str.lower()`, including the Unicode final-sigma rule.
pub fn lower(text: &str) -> String {
    let chars: Vec<char> = text.chars().collect();
    let mut lowered = String::with_capacity(text.len());
    for (index, &ch) in chars.iter().enumerate() {
        if ch == GREEK_CAPITAL_SIGMA && preceded_by_cased(&chars, index) && !followed_by_cased(&chars, index) {
            lowered.push(GREEK_SMALL_FINAL_SIGMA);
        } else {
            match lower_char(ch) {
                Some(Mapping::Char(mapped)) => lowered.push(mapped),
                Some(Mapping::Str(expansion)) => lowered.push_str(expansion),
                None => lowered.push(ch),
            }
        }
    }
    lowered
}

const GREEK_CAPITAL_SIGMA: char = '\u{03a3}';
const GREEK_SMALL_FINAL_SIGMA: char = '\u{03c2}';

fn preceded_by_cased(chars: &[char], index: usize) -> bool {
    chars[..index]
        .iter()
        .rev()
        .find(|&&ch| !is_case_ignorable(ch))
        .is_some_and(|&ch| is_cased(ch))
}

fn followed_by_cased(chars: &[char], index: usize) -> bool {
    chars[index + 1..]
        .iter()
        .find(|&&ch| !is_case_ignorable(ch))
        .is_some_and(|&ch| is_cased(ch))
}

/// Matches `repr()` for a `str` value: single quotes unless the text contains a
/// single quote and no double quote, with backslash, newline, tab and carriage
/// return escapes plus `\xNN`/`\uNNNN`/`\UNNNNNNNN` for the rest.
pub fn repr(text: &str) -> String {
    let quote = if text.contains('\'') && !text.contains('"') { '"' } else { '\'' };
    let mut printed = String::with_capacity(text.len() + 2);
    printed.push(quote);
    for ch in text.chars() {
        if ch == quote || ch == '\\' {
            printed.push('\\');
            printed.push(ch);
        } else if ch == '\n' {
            printed.push_str("\\n");
        } else if ch == '\t' {
            printed.push_str("\\t");
        } else if ch == '\r' {
            printed.push_str("\\r");
        } else if is_printable(ch) {
            printed.push(ch);
        } else {
            let cp = ch as u32;
            if cp <= 0xff {
                printed.push_str(&format!("\\x{cp:02x}"));
            } else if cp <= 0xffff {
                printed.push_str(&format!("\\u{cp:04x}"));
            } else {
                printed.push_str(&format!("\\U{cp:08x}"));
            }
        }
    }
    printed.push(quote);
    printed
}

/// Matches `str.isprintable()` except that unassigned code points count as
/// printable; those never appear in the URLs this crate processes.
fn is_printable(ch: char) -> bool {
    !in_ranges(NON_PRINTABLE_RANGES, ch as u32)
}

fn is_cased(ch: char) -> bool {
    in_ranges(crate::unicode_tables::CASED_RANGES, ch as u32)
}

fn is_case_ignorable(ch: char) -> bool {
    in_ranges(crate::unicode_tables::CASE_IGNORABLE_RANGES, ch as u32)
}

fn in_ranges(ranges: &[(u32, u32)], cp: u32) -> bool {
    ranges
        .partition_point(|&(start, _)| start <= cp)
        .checked_sub(1)
        .is_some_and(|index| cp <= ranges[index].1)
}

/// Matches `str.isdigit()` combined with `str.isascii()`.
pub fn is_ascii_digits(text: &str) -> bool {
    !text.is_empty() && text.bytes().all(|byte| byte.is_ascii_digit())
}

/// Matches `int()` on a decimal string: surrounding Python whitespace is
/// ignored, an optional sign is honoured, Unicode decimal digits are accepted
/// and single underscores may separate digits (PEP 515). `None` replaces
/// CPython's `ValueError`.
pub fn parse_int(text: &str) -> Option<i64> {
    let digits = strip(text);
    let (negative, digits) = match digits.as_bytes().first() {
        Some(b'-') => (true, &digits[1..]),
        Some(b'+') => (false, &digits[1..]),
        _ => (false, digits),
    };
    let mut value: i64 = 0;
    let mut previous_digit = false;
    let mut chars = digits.chars().peekable();
    let mut seen_digit = false;
    while let Some(ch) = chars.next() {
        if ch == '_' {
            // Underscores must sit between two digits.
            if !previous_digit || chars.peek().is_none_or(|next| decimal_digit(*next).is_none()) {
                return None;
            }
            continue;
        }
        let digit = decimal_digit(ch)? as i64;
        value = value.checked_mul(10)?.checked_add(digit)?;
        previous_digit = true;
        seen_digit = true;
    }
    if !seen_digit {
        return None;
    }
    Some(if negative { -value } else { value })
}
