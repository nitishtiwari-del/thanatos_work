// SPDX-License-Identifier: MIT
// Copyright (c) 2017-present, Jon Schlinkert.

//! The string helpers the scanner, the parser and the matcher share.

use std::sync::OnceLock;

use crate::js::string::{js, JsString};
use crate::regex::Regex;

/// The characters that have a meaning in a regular expression: the set of
/// `REGEX_SPECIAL_CHARS`.
fn is_regex_special(unit: u16) -> bool {
    matches!(
        unit,
        0x2d | 0x2a
            | 0x2b
            | 0x3f
            | 0x2e
            | 0x5e
            | 0x24
            | 0x7b
            | 0x7d
            | 0x28
            | 0x7c
            | 0x29
            | 0x5b
            | 0x5d
    )
}

pub fn has_regex_chars(input: &JsString) -> bool {
    input.units().iter().copied().any(is_regex_special)
}

pub fn is_regex_char(input: &JsString) -> bool {
    input.len() == 1 && has_regex_chars(input)
}

/// Escapes every regular expression character in `input`.
pub fn escape_regex(input: &JsString) -> JsString {
    let mut out = JsString::new();
    for &unit in input.units() {
        if is_regex_special(unit) {
            out.push(0x5c);
        }
        out.push(unit);
    }
    out
}

/// Replaces every backslash that does not escape a regular expression character
/// with a forward slash: the `REGEX_BACKSLASH` replacement.
pub fn to_posix_slashes(input: &JsString) -> JsString {
    let units = input.units();
    let mut out = JsString::new();
    for (index, &unit) in units.iter().enumerate() {
        let escapes_special = matches!(
            units.get(index + 1),
            Some(0x2a | 0x2b | 0x3f | 0x5e | 0x24 | 0x7b | 0x7d | 0x28 | 0x7c | 0x29 | 0x5b | 0x5d)
        );
        if unit == 0x5c && !escapes_special {
            out.push(0x2f);
        } else {
            out.push(unit);
        }
    }
    out
}

/// Whether this is a platform whose paths use backslashes.
pub fn is_windows() -> bool {
    cfg!(windows)
}

/// Replaces every occurrence of one code unit with a string.
pub fn replace_all_units(input: &JsString, unit: u16, replacement: &str) -> JsString {
    let mut out = JsString::new();
    for &found in input.units() {
        if found == unit {
            out.push_str(replacement);
        } else {
            out.push(found);
        }
    }
    out
}

/// One of the regular expressions the library itself is written with. The
/// sources are literals of this crate, and all of them compile.
pub fn regex(source: &str) -> Regex {
    Regex::new(&js(source), &JsString::new()).expect("the pattern is valid")
}

/// Drops the backslashes that only escape, keeping bracket expressions whole:
/// the `REGEX_REMOVE_BACKSLASH` replacement.
pub fn remove_backslashes(input: &JsString) -> JsString {
    static REGEX: OnceLock<Regex> = OnceLock::new();
    let regex = REGEX.get_or_init(|| regex(r"(?:\[.*?[^\\]\]|\\(?=.))"));
    regex.replace_all(input, |captures| {
        let (start, end) = captures[0].expect("the whole match is always there");
        let matched = input.slice(start, end);
        if matched == "\\" {
            JsString::new()
        } else {
            matched
        }
    })
}

/// Escapes the last `unit` at or before `last_index`, skipping the ones that are
/// escaped already.
pub fn escape_last(input: &JsString, unit: u16, last_index: Option<usize>) -> JsString {
    let index = match input.last_index_of(unit, last_index) {
        None => return input.clone(),
        Some(index) => index,
    };
    if index > 0 && input.at(index - 1) == Some(0x5c) {
        return escape_last(input, unit, Some(index - 1));
    }
    let mut out = input.slice(0, index);
    out += "\\";
    out += &input.slice_from(index);
    out
}

/// Strips a leading `./`, reporting it as the prefix.
pub fn remove_prefix(input: &JsString, prefix: &mut JsString) -> JsString {
    if input.starts_with("./") {
        *prefix = js("./");
        return input.slice_from(2);
    }
    input.clone()
}

/// Wraps the output of a pattern in the anchors the options ask for.
pub fn wrap_output(input: &JsString, negated: bool, contains: bool) -> JsString {
    let prepend = if contains { "" } else { "^" };
    let append = if contains { "" } else { "$" };

    let mut output = js(prepend);
    output += "(?:";
    output += input;
    output += ")";
    output += append;
    if negated {
        let mut negated_output = js("(?:^(?!");
        negated_output += &output;
        negated_output += ").*$)";
        return negated_output;
    }
    output
}

/// The last segment of a path. It is `undefined` for the empty path, which the
/// caller then turns into a string, as the runtime does.
pub fn basename(path: &JsString, windows: bool) -> Option<JsString> {
    let segments = if windows {
        path.split_any(&[0x5c, 0x2f])
    } else {
        path.split(0x2f)
    };
    let last = segments.last().expect("split always answers one part");
    if last.is_empty() {
        return segments.get(segments.len().wrapping_sub(2)).cloned();
    }
    Some(last.clone())
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn escapes_and_unescapes() {
        assert_eq!(escape_regex(&js("a*b")), js("a\\*b"));
        assert_eq!(remove_backslashes(&js("a\\b")), js("ab"));
        assert_eq!(remove_backslashes(&js("[a\\b]c\\d")), js("[a\\b]cd"));
        assert_eq!(to_posix_slashes(&js("a\\b\\*c")), js("a/b\\*c"));
        assert_eq!(escape_last(&js("a[b[c"), 0x5b, None), js("a[b\\[c"));
        assert_eq!(escape_last(&js("a\\[b"), 0x5b, None), js("a\\[b"));
    }

    #[test]
    fn finds_the_basename() {
        assert_eq!(basename(&js("a/b/c.js"), false), Some(js("c.js")));
        assert_eq!(basename(&js("a/b/"), false), Some(js("b")));
        assert_eq!(basename(&js("a\\b"), true), Some(js("b")));
        assert_eq!(basename(&js("a\\b"), false), Some(js("a\\b")));
        assert_eq!(basename(&js(""), false), None);
    }
}
