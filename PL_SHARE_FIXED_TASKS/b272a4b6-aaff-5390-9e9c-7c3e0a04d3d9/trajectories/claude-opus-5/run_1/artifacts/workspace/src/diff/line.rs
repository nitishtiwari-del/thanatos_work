// Copyright (c) 2009-2015, Kevin Decker <kpdecker@gmail.com>
// All rights reserved. BSD-3-Clause; see LICENSE.

//! Line diffs.

use super::base::{diff_tokens, Change, DiffAlgorithm};
use super::strings::{equals_with_ignore_case, join_strings, remove_empty_strings};
use crate::js::error::{JsError, JsResult};
use crate::js::string::JsStr;
use crate::js::value::Value;
use crate::options::Options;

pub struct LineDiff;

impl DiffAlgorithm for LineDiff {
    type Token = JsStr;
    type Value = JsStr;

    fn tokenize(&self, value: &JsStr, options: &Options) -> JsResult<Vec<JsStr>> {
        Ok(tokenize(value, options))
    }

    // If we're ignoring whitespace, we need to normalise lines by stripping whitespace before
    // checking equality. (This has an annoying interaction with newlineIsToken that requires
    // special handling: if newlines get their own token, then we DON'T want to trim the *newline*
    // tokens down to empty strings, since this would cause us to treat whitespace-only line
    // content as equal to a separator between lines, which would be weird and inconsistent with
    // the documented behavior of the options.)
    fn equals(&self, left: &JsStr, right: &JsStr, options: &Options) -> JsResult<bool> {
        let mut left = left.clone();
        let mut right = right.clone();
        if options.truthy("ignoreWhitespace") {
            if !options.truthy("newlineIsToken") || !left.includes_str("\n") {
                left = left.trim();
            }
            if !options.truthy("newlineIsToken") || !right.includes_str("\n") {
                right = right.trim();
            }
        } else if options.truthy("ignoreNewlineAtEof") && !options.truthy("newlineIsToken") {
            if left.ends_with_str("\n") {
                left = left.without_last(1);
            }
            if right.ends_with_str("\n") {
                right = right.without_last(1);
            }
        }
        Ok(equals_with_ignore_case(&left, &right, options))
    }

    fn remove_empty(&self, tokens: Vec<JsStr>) -> Vec<JsStr> {
        remove_empty_strings(tokens)
    }

    fn join(&self, tokens: &[JsStr]) -> JsStr {
        join_strings(tokens)
    }
}

pub const LINE_DIFF: LineDiff = LineDiff;

/// Diffs two blocks of text, treating each line as a token.
pub fn diff_lines(
    old_str: &JsStr,
    new_str: &JsStr,
    options: &Options,
) -> JsResult<Option<Vec<Change<JsStr>>>> {
    let old_tokens = LINE_DIFF.remove_empty(tokenize(old_str, options));
    let new_tokens = LINE_DIFF.remove_empty(tokenize(new_str, options));
    diff_tokens(&LINE_DIFF, &old_tokens, &new_tokens, options)
}

/// Kept for backwards compatibility: `diffLines` with `ignoreWhitespace: true`.
pub fn diff_trimmed_lines(
    old_str: &JsStr,
    new_str: &JsStr,
    options: &Options,
) -> JsResult<Option<Vec<Change<JsStr>>>> {
    let options = options.with_defaults(&[("ignoreWhitespace", Value::Bool(true))]);
    diff_lines(old_str, new_str, &options)
}

/// Splits text into line tokens; exported standalone so it can be used from the JSON diff too.
pub fn tokenize(value: &JsStr, options: &Options) -> Vec<JsStr> {
    let value = if options.truthy("stripTrailingCr") {
        // remove one \r before \n to match GNU diff's --strip-trailing-cr behavior
        replace_crlf_with_lf(value)
    } else {
        value.clone()
    };

    let lines_and_newlines = split_keeping_newlines(&value);
    let newline_is_token = options.truthy("newlineIsToken");
    let mut ret_lines: Vec<JsStr> = Vec::new();

    // Merge the content and line separators into single tokens
    for (index, line) in lines_and_newlines.iter().enumerate() {
        if index % 2 == 1 && !newline_is_token {
            if let Some(last) = ret_lines.last_mut() {
                last.push(line);
            }
        } else {
            ret_lines.push(line.clone());
        }
    }

    ret_lines
}

/// `value.replace(/\r\n/g, '\n')`.
fn replace_crlf_with_lf(value: &JsStr) -> JsStr {
    let units = value.units();
    let mut out = JsStr::new();
    let mut i = 0;
    while i < units.len() {
        if units[i] == 0x0d && units.get(i + 1) == Some(&0x0a) {
            out.push_unit(0x0a);
            i += 2;
        } else {
            out.push_unit(units[i]);
            i += 1;
        }
    }
    out
}

/// `value.split(/(\n|\r\n)/)` with the final empty token dropped, i.e. the lines at the even
/// positions and the separators that follow them at the odd ones.
fn split_keeping_newlines(value: &JsStr) -> Vec<JsStr> {
    let units = value.units();
    let mut pieces = Vec::new();
    let mut piece_start = 0;
    let mut i = 0;
    while i < units.len() {
        let separator = if units[i] == 0x0a {
            Some(1)
        } else if units[i] == 0x0d && units.get(i + 1) == Some(&0x0a) {
            Some(2)
        } else {
            None
        };
        match separator {
            Some(length) => {
                pieces.push(value.slice(piece_start, i));
                pieces.push(value.slice(i, i + length));
                i += length;
                piece_start = i;
            }
            None => i += 1,
        }
    }
    pieces.push(value.from_index(piece_start));

    // Ignore the final empty token that occurs if the string ends with a new line
    if pieces.last().is_some_and(|last| last.is_empty()) {
        pieces.pop();
    }
    pieces
}

/// The `TypeError` the line tokenizer throws when it is handed `undefined`, which happens when
/// `diffJson` is given a value that serializes to nothing.
pub fn tokenize_undefined_error(options: &Options) -> JsError {
    if options.truthy("stripTrailingCr") {
        JsError::undefined_property("replace")
    } else {
        JsError::undefined_property("split")
    }
}
