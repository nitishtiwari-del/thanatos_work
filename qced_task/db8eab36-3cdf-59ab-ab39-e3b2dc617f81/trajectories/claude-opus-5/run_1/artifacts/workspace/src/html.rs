//! `html.unescape` and `html.escape`.
//!
//! Attribute values of raw HTML pass through `html.unescape`, whose
//! longest-match rule over the HTML5 named references is reproduced here.

use std::sync::OnceLock;

use crate::data::charrefs::{INVALID_CHARREFS, INVALID_CODEPOINTS};
use crate::data::entities::HTML5;
use crate::pyre::Pattern;
use crate::pystr;

fn charref_re() -> &'static Pattern {
    static RE: OnceLock<Pattern> = OnceLock::new();
    RE.get_or_init(|| Pattern::new(r"&(#[0-9]+;?|#[xX][0-9a-fA-F]+;?|[^\t\n\f <&#;]{1,32};?)"))
}

fn named(name: &str) -> Option<&'static str> {
    HTML5
        .binary_search_by_key(&name, |e| e.0)
        .ok()
        .map(|i| HTML5[i].1)
}

fn numeric(digits: &str, radix: u32) -> String {
    let Ok(num) = u32::from_str_radix(digits, radix) else {
        // Python raises only for an empty or malformed body, which the pattern
        // already rules out; an overflowing value is above the Unicode range.
        return "\u{fffd}".to_string();
    };
    if let Ok(i) = INVALID_CHARREFS.binary_search_by_key(&num, |e| e.0) {
        return INVALID_CHARREFS[i].1.to_string();
    }
    if (0xd800..=0xdfff).contains(&num) || num > 0x10ffff {
        return "\u{fffd}".to_string();
    }
    if INVALID_CODEPOINTS.binary_search(&num).is_ok() {
        return String::new();
    }
    char::from_u32(num)
        .map(|c| c.to_string())
        .unwrap_or_default()
}

/// Convert all named and numeric character references to their characters.
pub fn unescape(text: &str) -> String {
    if !text.contains('&') {
        return text.to_string();
    }
    charref_re().replace_all(text, |m| {
        let s = m.group(text, 1).unwrap_or("");
        if let Some(rest) = s.strip_prefix('#') {
            let body = pystr::rstrip_chars(rest, ";");
            return Some(match rest.chars().next() {
                Some('x' | 'X') => numeric(&body[1..], 16),
                _ => numeric(body, 10),
            });
        }
        if let Some(value) = named(s) {
            return Some(value.to_string());
        }
        // Find the longest matching name as defined by the standard.
        let chars: Vec<char> = s.chars().collect();
        for x in (2..chars.len()).rev() {
            let prefix: String = chars[..x].iter().collect();
            if let Some(value) = named(&prefix) {
                let rest: String = chars[x..].iter().collect();
                return Some(format!("{value}{rest}"));
            }
        }
        Some(format!("&{s}"))
    })
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn named_references_use_longest_match() {
        assert_eq!(unescape("&amp;"), "&");
        assert_eq!(unescape("&ampx"), "&x");
        assert_eq!(unescape("&notit;"), "\u{ac}it;");
        assert_eq!(unescape("&nosuchref;"), "&nosuchref;");
    }

    #[test]
    fn numeric_references_are_fixed_up() {
        assert_eq!(unescape("&#38;"), "&");
        assert_eq!(unescape("&#x26;"), "&");
        assert_eq!(unescape("&#153;"), "\u{2122}");
        assert_eq!(unescape("&#0;"), "\u{fffd}");
    }
}
