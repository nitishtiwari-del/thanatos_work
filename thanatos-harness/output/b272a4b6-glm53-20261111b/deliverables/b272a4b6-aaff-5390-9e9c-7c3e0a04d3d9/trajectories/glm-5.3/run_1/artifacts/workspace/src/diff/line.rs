// Copyright (c) 2009-2015, Kevin Decker <kpdecker@gmail.com>
// All rights reserved. BSD-3-Clause; see ./LICENSE.
//
//! Diffs two blocks of text, treating each line as a token.

use super::base::{diff_tokens, DiffKind};
use super::{base_equals, Change, Options};
use crate::js::{JsObject, JsString, JsValue};

/// `tokenize`: splits text into lines, keeping the newline with the line it ends, and
/// treats the newline itself as a token when the option asks for it.
pub fn tokenize(value: &JsString, options: &Options) -> Vec<JsString> {
    let mut value = value.clone();
    if options.truthy("stripTrailingCr") {
        // Remove one \r before \n to match GNU diff's --strip-trailing-cr behavior.
        value = replace_cr_lf_with_lf(&value);
    }

    // `value.split(/(\n|\r\n)/)`: at a \r before a \n both are the separator,
    // otherwise the \n alone is.
    let mut lines_and_newlines: Vec<JsString> = Vec::new();
    let mut start = 0;
    let units = value.as_units();
    let mut i = 0;
    while i < units.len() {
        if units[i] == 0x0A {
            lines_and_newlines.push(value.slice(start, i));
            lines_and_newlines.push(value.slice(i, i + 1));
            i += 1;
            start = i;
        } else if units[i] == 0x0D && i + 1 < units.len() && units[i + 1] == 0x0A {
            lines_and_newlines.push(value.slice(start, i));
            lines_and_newlines.push(value.slice(i, i + 2));
            i += 2;
            start = i;
        } else {
            i += 1;
        }
    }
    lines_and_newlines.push(value.slice(start, units.len()));

    // Ignore the final empty token that occurs if the string ends with a new line.
    if let Some(last) = lines_and_newlines.last() {
        if !last.is_truthy() {
            lines_and_newlines.pop();
        }
    }

    // Merge the content and line separators into single tokens.
    let newline_is_token = options.truthy("newlineIsToken");
    let mut lines: Vec<JsString> = Vec::new();
    for (i, line) in lines_and_newlines.iter().enumerate() {
        if i % 2 == 1 && !newline_is_token {
            let last = lines.len() - 1;
            let mut merged = lines[last].clone();
            merged.push(line);
            lines[last] = merged;
        } else {
            lines.push(line.clone());
        }
    }
    lines
}

/// `value.replace(/\r\n/g, '\n')`.
fn replace_cr_lf_with_lf(value: &JsString) -> JsString {
    let units = value.as_units();
    let mut out = JsString::new();
    let mut i = 0;
    while i < units.len() {
        if i + 1 < units.len() && units[i] == 0x0D && units[i + 1] == 0x0A {
            out.push_unit(0x0A);
            i += 2;
        } else {
            out.push_unit(units[i]);
            i += 1;
        }
    }
    out
}

/// The line diff: lines as tokens, compared with the whitespace options.
struct LineDiff;

impl DiffKind for LineDiff {
    type Token = JsString;
    type Value = JsString;

    fn equals(
        &self,
        left: &JsString,
        right: &JsString,
        options: &Options,
    ) -> Result<bool, crate::js::JsError> {
        // If we are ignoring whitespace, we need to normalize lines by stripping
        // whitespace before checking equality. This has an annoying interaction with
        // newlineIsToken: if newlines get their own token, then we do NOT want to trim
        // the newline tokens down to empty strings, since this would cause us to
        // treat whitespace-only line content as equal to a separator between lines.
        let mut left = left.clone();
        let mut right = right.clone();
        if options.truthy("ignoreWhitespace") {
            if !options.truthy("newlineIsToken") || !left.contains(&JsString::from("\n")) {
                left = left.trim();
            }
            if !options.truthy("newlineIsToken") || !right.contains(&JsString::from("\n")) {
                right = right.trim();
            }
        } else if options.truthy("ignoreNewlineAtEof") && !options.truthy("newlineIsToken") {
            // `left.slice(0, -1)`: everything but the trailing newline.
            if left.ends_with(&JsString::from("\n")) {
                left = left.slice(0, left.len() - 1);
            }
            if right.ends_with(&JsString::from("\n")) {
                right = right.slice(0, right.len() - 1);
            }
        }
        base_equals(&JsValue::Str(left), &JsValue::Str(right), options)
    }

    fn token_len(&self, token: &JsString) -> usize {
        token.len()
    }

    fn join(&self, tokens: &[JsString]) -> Result<JsString, crate::js::JsError> {
        let mut out = JsString::new();
        for token in tokens {
            out.push(token);
        }
        Ok(out)
    }
}

/// Diffs two blocks of text, treating each line as a token.
pub fn diff_lines(
    old: &JsString,
    new: &JsString,
    options: &Options,
) -> Result<Option<Vec<Change<JsString>>>, crate::js::JsError> {
    let old_tokens = super::character::remove_empty(tokenize(old, options));
    let new_tokens = super::character::remove_empty(tokenize(new, options));
    diff_tokens(&LineDiff, old_tokens, new_tokens, options)
}

/// Diffs two blocks of text, comparing lines with their whitespace ignored.
pub fn diff_trimmed_lines(
    old: &JsString,
    new: &JsString,
    options: &Options,
) -> Result<Option<Vec<Change<JsString>>>, crate::js::JsError> {
    // `generateOptions(options, {ignoreWhitespace: true})`: the caller's options over
    // the defaults.
    let mut merged = JsObject::new();
    merged.define("ignoreWhitespace", JsValue::Bool(true));
    if let Some(obj) = options.object() {
        for (key, value) in obj.entries() {
            merged.define_key(key.clone(), value.clone());
        }
    }
    let merged_options = Options::new(Some(&merged));
    diff_lines(old, new, &merged_options)
}
