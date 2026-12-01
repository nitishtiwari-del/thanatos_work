// Copyright (c) 2009-2015, Kevin Decker <kpdecker@gmail.com>
// All rights reserved. BSD-3-Clause; see LICENSE.

//! String helpers used by the word diff and by patch application.

use crate::js::error::{JsError, JsResult};
use crate::js::json::quote;
use crate::js::string::{is_js_whitespace, JsStr};

pub fn longest_common_prefix(first: &JsStr, second: &JsStr) -> JsStr {
    let mut i = 0;
    while i < first.len() && i < second.len() {
        if first.at(i) != second.at(i) {
            return first.slice(0, i);
        }
        i += 1;
    }
    first.slice(0, i)
}

pub fn longest_common_suffix(first: &JsStr, second: &JsStr) -> JsStr {
    // Unlike longestCommonPrefix, we need a special case to handle all scenarios where we return
    // the empty string since str1.slice(-0) will return the entire string.
    if first.is_empty()
        || second.is_empty()
        || first.at(first.len() - 1) != second.at(second.len() - 1)
    {
        return JsStr::new();
    }

    let mut i = 0;
    while i < first.len() && i < second.len() {
        if first.at(first.len() - (i + 1)) != second.at(second.len() - (i + 1)) {
            return first.last(i);
        }
        i += 1;
    }
    first.last(i)
}

pub fn replace_prefix(text: &JsStr, old_prefix: &JsStr, new_prefix: &JsStr) -> JsResult<JsStr> {
    if text.slice(0, old_prefix.len()) != *old_prefix {
        return Err(bug_error(text, "start with prefix", old_prefix));
    }
    Ok(new_prefix.concat(&text.from_index(old_prefix.len())))
}

pub fn replace_suffix(text: &JsStr, old_suffix: &JsStr, new_suffix: &JsStr) -> JsResult<JsStr> {
    if old_suffix.is_empty() {
        return Ok(text.concat(new_suffix));
    }
    if text.last(old_suffix.len()) != *old_suffix {
        return Err(bug_error(text, "end with suffix", old_suffix));
    }
    Ok(text.without_last(old_suffix.len()).concat(new_suffix))
}

fn bug_error(text: &JsStr, what: &str, fix: &JsStr) -> JsError {
    let mut message = JsStr::from("string ");
    message.push(&quote(text));
    message.push_str(&format!(" doesn't {what} "));
    message.push(&quote(fix));
    message.push_str("; this is a bug");
    JsError::error(message)
}

pub fn remove_prefix(text: &JsStr, old_prefix: &JsStr) -> JsResult<JsStr> {
    replace_prefix(text, old_prefix, &JsStr::new())
}

pub fn remove_suffix(text: &JsStr, old_suffix: &JsStr) -> JsResult<JsStr> {
    replace_suffix(text, old_suffix, &JsStr::new())
}

pub fn maximum_overlap(first: &JsStr, second: &JsStr) -> JsStr {
    second.slice(0, overlap_count(first, second))
}

// Nicked from https://stackoverflow.com/a/60422853/1709587
fn overlap_count(a: &JsStr, b: &JsStr) -> usize {
    // Deal with cases where the strings differ in length
    let mut start_a = 0;
    if a.len() > b.len() {
        start_a = a.len() - b.len();
    }
    let mut end_b = b.len();
    if a.len() < b.len() {
        end_b = a.len();
    }
    // Create a back-reference for each index that should be followed in case of a mismatch. We
    // only need B to make these references:
    let mut map = vec![0usize; end_b.max(1)];
    let mut k = 0; // Index that lags behind j
    map[0] = 0;
    for j in 1..end_b {
        if b.at(j) == b.at(k) {
            map[j] = map[k]; // skip over the same character (optional optimisation)
        } else {
            map[j] = k;
        }
        while k > 0 && b.at(j) != b.at(k) {
            k = map[k];
        }
        if b.at(j) == b.at(k) {
            k += 1;
        }
    }
    // Phase 2: use these references while iterating over A
    k = 0;
    for i in start_a..a.len() {
        while k > 0 && a.at(i) != b.at(k) {
            k = map[k];
        }
        if a.at(i) == b.at(k) {
            k += 1;
        }
    }
    k
}

/// Returns true if the string consistently uses Windows line endings.
pub fn has_only_win_line_endings(text: &JsStr) -> bool {
    if !text.includes_str("\r\n") || text.starts_with_str("\n") {
        return false;
    }
    // `!string.match(/[^\r]\n/)`: no newline that is preceded by anything but a carriage return.
    let units = text.units();
    !units
        .iter()
        .enumerate()
        .skip(1)
        .any(|(index, &unit)| unit == 0x0a && units[index - 1] != 0x0d)
}

/// Returns true if the string consistently uses Unix line endings.
pub fn has_only_unix_line_endings(text: &JsStr) -> bool {
    !text.includes_str("\r\n") && text.includes_str("\n")
}

/// `string.match(/\s*$/)[0]`: the white space at the end of the string.
pub fn trailing_ws(text: &JsStr) -> JsStr {
    let mut i = text.len();
    while i > 0 && is_js_whitespace(text.units()[i - 1]) {
        i -= 1;
    }
    text.from_index(i)
}

/// `string.match(/^\s*/)[0]`: the white space at the start of the string.
pub fn leading_ws(text: &JsStr) -> JsStr {
    let mut i = 0;
    while i < text.len() && is_js_whitespace(text.units()[i]) {
        i += 1;
    }
    text.slice(0, i)
}

pub fn leading_and_trailing_ws(text: &JsStr) -> (JsStr, JsStr) {
    (leading_ws(text), trailing_ws(text))
}
