// Copyright (c) 2009-2015, Kevin Decker <kpdecker@gmail.com>
// All rights reserved. BSD-3-Clause; see ./LICENSE.
//
//! Diffs two blocks of text, treating each word and each punctuation mark as a token
//! (whitespace ignored, but preserved as far as possible), and the variant that also
//! treats runs of whitespace and newlines as tokens.

use super::base::{diff_tokens, DiffKind};
use super::{base_equals, Change, Options};
use crate::js::{is_js_whitespace, JsError, JsString, JsValue};

/// The characters counted as "word" characters. Based on
/// https://en.wikipedia.org/wiki/Latin_script_in_Unicode.
fn is_extended_word_char(cp: u32) -> bool {
    matches!(
        cp,
        0x61..=0x7A              // a-z
            | 0x41..=0x5A        // A-Z
            | 0x30..=0x39        // 0-9
            | 0x5F               // _
            | 0xAD                // Soft hyphen
            | 0xC0..=0xD6         // Latin-1 Supplement letters
            | 0xD8..=0xF6
            | 0xF8..=0x2C6        // through the Latin Extended and Greek blocks
            | 0x2C8..=0x2D7
            | 0x2DE..=0x2FF
            | 0x1E00..=0x1EFF     // Latin Extended Additional
    )
}

/// Whether a code point is in JavaScript's `\s`.
fn is_whitespace_cp(cp: u32) -> bool {
    if cp > 0xFFFF {
        return false;
    }
    is_js_whitespace(cp as u16)
}

/// `tokenizeIncludingWhitespace.match()`: runs of word characters, runs of whitespace,
/// and single other code points, in the order they appear.
fn match_tokens(value: &JsString) -> Vec<JsString> {
    let mut parts: Vec<JsString> = Vec::new();
    let cps: Vec<u32> = value.code_points().collect();
    let mut i = 0;
    while i < cps.len() {
        let start = i;
        if is_extended_word_char(cps[i]) {
            while i < cps.len() && is_extended_word_char(cps[i]) {
                i += 1;
            }
        } else if is_whitespace_cp(cps[i]) {
            while i < cps.len() && is_whitespace_cp(cps[i]) {
                i += 1;
            }
        } else {
            i += 1;
        }
        parts.push(code_points_to_string(&cps[start..i]));
    }
    parts
}

/// `match()` of the `diffWordsWithSpace` tokenizer: newlines, runs of word
/// characters, runs of whitespace that is not a newline, and single other code
/// points.
fn match_tokens_with_space(value: &JsString) -> Vec<JsString> {
    let mut parts: Vec<JsString> = Vec::new();
    let cps: Vec<u32> = value.code_points().collect();
    let mut i = 0;
    while i < cps.len() {
        let start = i;
        if cps[i] == 0x0D && i + 1 < cps.len() && cps[i + 1] == 0x0A {
            // \r\n
            i += 2;
        } else if is_extended_word_char(cps[i]) {
            while i < cps.len() && is_extended_word_char(cps[i]) {
                i += 1;
            }
        } else if is_whitespace_cp(cps[i]) && cps[i] != 0x0A && cps[i] != 0x0D {
            // [^\S\n\r]
            while i < cps.len() && is_whitespace_cp(cps[i]) && cps[i] != 0x0A && cps[i] != 0x0D {
                i += 1;
            }
        } else {
            i += 1;
        }
        parts.push(code_points_to_string(&cps[start..i]));
    }
    parts
}

fn code_points_to_string(cps: &[u32]) -> JsString {
    let mut s = JsString::new();
    for &cp in cps {
        // A lone surrogate is a code unit that is no code point; the regular
        // expression engine still matches it as one.
        if (0xD800..0xE000).contains(&cp) {
            s.push_unit(cp as u16);
        } else {
            s.push_str(&char::from_u32(cp).expect("a code point").to_string());
        }
    }
    s
}

/// The whitespace stitching of `WordDiff.tokenize`: whitespace runs are glued onto the
/// adjacent tokens, so that a token is a word or punctuation mark plus the whitespace
/// around it.
fn stitch(parts: Vec<JsString>) -> Vec<JsString> {
    let mut tokens: Vec<JsString> = Vec::new();
    let mut prev_part: Option<JsString> = None;
    for part in parts {
        let part_is_ws = part.as_units().iter().any(|&u| is_js_whitespace(u));
        if part_is_ws {
            match prev_part {
                None => tokens.push(part.clone()),
                Some(_) => {
                    let last = tokens.pop().expect("a previous token");
                    let mut merged = last;
                    merged.push(&part);
                    tokens.push(merged);
                }
            }
        } else if let Some(prev) = &prev_part {
            if prev.as_units().iter().any(|&u| is_js_whitespace(u)) {
                let last_matches_prev = tokens.last() == Some(prev);
                if last_matches_prev {
                    let last = tokens.pop().expect("a previous token");
                    let mut merged = last;
                    merged.push(&part);
                    tokens.push(merged);
                } else {
                    let mut merged = prev.clone();
                    merged.push(&part);
                    tokens.push(merged);
                }
            } else {
                tokens.push(part.clone());
            }
        } else {
            tokens.push(part.clone());
        }
        prev_part = Some(part);
    }
    tokens
}

/// The word diff: words and punctuation marks as tokens, with whitespace glued on.
struct WordDiff;

impl DiffKind for WordDiff {
    type Token = JsString;
    type Value = JsString;

    fn equals(
        &self,
        left: &JsString,
        right: &JsString,
        options: &Options,
    ) -> Result<bool, JsError> {
        let mut left = left.clone();
        let mut right = right.clone();
        if options.truthy("ignoreCase") {
            left = left.to_lower_case();
            right = right.to_lower_case();
        }
        Ok(left.trim() == right.trim())
    }

    fn token_len(&self, token: &JsString) -> usize {
        token.len()
    }

    fn join(&self, tokens: &[JsString]) -> Result<JsString, JsError> {
        // The tokens being joined appeared consecutively in the same text, so strip
        // the leading whitespace from all of them but the first, and the whitespace
        // around words and punctuation ends up correct.
        let mut out = JsString::new();
        for (i, token) in tokens.iter().enumerate() {
            if i > 0 {
                out.push(&strip_leading_whitespace(token));
            } else {
                out.push(token);
            }
        }
        Ok(out)
    }

    fn post_process(
        &self,
        changes: Vec<Change<JsString>>,
        options: &Options,
    ) -> Result<Vec<Change<JsString>>, JsError> {
        if options.truthy("oneChangePerToken") {
            return Ok(changes);
        }
        dedupe_whitespace(changes)
    }
}

/// `/^\s+/` stripped from the front of a string.
fn strip_leading_whitespace(s: &JsString) -> JsString {
    let units = s.as_units();
    let start = units
        .iter()
        .position(|&u| !is_js_whitespace(u))
        .unwrap_or(units.len());
    s.slice(start, units.len())
}

/// Diffs two blocks of text, treating each word and each punctuation mark as a token.
/// Whitespace is ignored when computing the diff (but preserved as far as possible in
/// the final change objects).
pub fn diff_words(
    old: &JsString,
    new: &JsString,
    options: &Options,
) -> Result<Option<Vec<Change<JsString>>>, JsError> {
    // This option has never been documented, but has existed in jsdiff for a long
    // time, so we retain support for it for the sake of backwards compatibility.
    if let Some(value) = options.get("ignoreWhitespace") {
        if !value.is_nullish() && !value.is_truthy() {
            return diff_words_with_space(old, new, options);
        }
    }
    let old_tokens = super::character::remove_empty(stitch(match_tokens(old)));
    let new_tokens = super::character::remove_empty(stitch(match_tokens(new)));
    diff_tokens(&WordDiff, old_tokens, new_tokens, options)
}

/// The variant of the word diff that treats whitespace runs as tokens.
struct WordsWithSpaceDiff;

impl DiffKind for WordsWithSpaceDiff {
    type Token = JsString;
    type Value = JsString;

    fn equals(
        &self,
        left: &JsString,
        right: &JsString,
        options: &Options,
    ) -> Result<bool, JsError> {
        base_equals(
            &JsValue::Str(left.clone()),
            &JsValue::Str(right.clone()),
            options,
        )
    }

    fn token_len(&self, token: &JsString) -> usize {
        token.len()
    }

    fn join(&self, tokens: &[JsString]) -> Result<JsString, JsError> {
        let mut out = JsString::new();
        for token in tokens {
            out.push(token);
        }
        Ok(out)
    }
}

/// Diffs two blocks of text, treating each word, punctuation mark, newline, or run of
/// (non-newline) whitespace as a token.
pub fn diff_words_with_space(
    old: &JsString,
    new: &JsString,
    options: &Options,
) -> Result<Option<Vec<Change<JsString>>>, JsError> {
    let old_tokens = super::character::remove_empty(match_tokens_with_space(old));
    let new_tokens = super::character::remove_empty(match_tokens_with_space(new));
    diff_tokens(&WordsWithSpaceDiff, old_tokens, new_tokens, options)
}

/// `postProcess`: tidies up the leading and trailing whitespace of the change objects
/// to eliminate cases where trailing whitespace in one object is repeated as leading
/// whitespace in the next.
///
/// Between two "keep" change objects (or before the first or after the last change
/// object), there can be a "delete" followed by an "insert", just an "insert", or just
/// a "delete"; the three cases are handled separately.
fn dedupe_whitespace(mut changes: Vec<Change<JsString>>) -> Result<Vec<Change<JsString>>, JsError> {
    let mut last_keep: Option<usize> = None;
    let mut insertion: Option<usize> = None;
    let mut deletion: Option<usize> = None;
    for i in 0..changes.len() {
        let added = changes[i].added;
        let removed = changes[i].removed;
        if added {
            insertion = Some(i);
        } else if removed {
            deletion = Some(i);
        } else {
            if insertion.is_some() || deletion.is_some() {
                dedupe_in_change_objects(&mut changes, last_keep, deletion, insertion, Some(i))?;
            }
            last_keep = Some(i);
            insertion = None;
            deletion = None;
        }
    }
    if insertion.is_some() || deletion.is_some() {
        dedupe_in_change_objects(&mut changes, last_keep, deletion, insertion, None)?;
    }
    Ok(changes)
}

fn dedupe_in_change_objects(
    changes: &mut [Change<JsString>],
    start_keep: Option<usize>,
    deletion: Option<usize>,
    insertion: Option<usize>,
    end_keep: Option<usize>,
) -> Result<(), JsError> {
    if let (Some(deletion), Some(insertion)) = (deletion, insertion) {
        let (old_prefix, old_suffix) = leading_and_trailing_ws(&changes[deletion].value);
        let (new_prefix, new_suffix) = leading_and_trailing_ws(&changes[insertion].value);

        if let Some(start_keep) = start_keep {
            let common_prefix = longest_common_prefix(&old_prefix, &new_prefix);
            changes[start_keep].value =
                replace_suffix(&changes[start_keep].value, &new_prefix, &common_prefix)?;
            changes[deletion].value = remove_prefix(&changes[deletion].value, &common_prefix)?;
            changes[insertion].value = remove_prefix(&changes[insertion].value, &common_prefix)?;
        }
        if let Some(end_keep) = end_keep {
            let common_suffix = longest_common_suffix(&old_suffix, &new_suffix);
            changes[end_keep].value =
                replace_prefix(&changes[end_keep].value, &new_suffix, &common_suffix)?;
            changes[deletion].value = remove_suffix(&changes[deletion].value, &common_suffix)?;
            changes[insertion].value = remove_suffix(&changes[insertion].value, &common_suffix)?;
        }
    } else if let Some(insertion) = insertion {
        // The whitespaces all reflect what was in the new text rather than the old, so
        // we essentially have no information about whitespace insertion or deletion.
        // We just want to dedupe the whitespace: each change object keeps its trailing
        // whitespace and duplicate leading whitespace is deleted where present.
        if let Some(_start_keep) = start_keep {
            let ws = leading_ws(&changes[insertion].value);
            changes[insertion].value = remove_prefix(&changes[insertion].value, &ws)?;
        }
        if let Some(end_keep) = end_keep {
            let ws = leading_ws(&changes[end_keep].value);
            changes[end_keep].value = remove_prefix(&changes[end_keep].value, &ws)?;
        }
    } else if let Some(deletion) = deletion {
        if let (Some(start_keep), Some(end_keep)) = (start_keep, end_keep) {
            let new_ws_full = leading_ws(&changes[end_keep].value);
            let (del_ws_start, del_ws_end) = leading_and_trailing_ws(&changes[deletion].value);

            // Any whitespace that comes straight after startKeep in both the old and
            // new texts, assign to startKeep and remove from the deletion.
            let new_ws_start = longest_common_prefix(&new_ws_full, &del_ws_start);
            changes[deletion].value = remove_prefix(&changes[deletion].value, &new_ws_start)?;

            // Any whitespace that comes straight before endKeep in both the old and
            // new texts, and has not already been assigned to startKeep, assign to
            // endKeep and remove from the deletion.
            let new_ws_end =
                longest_common_suffix(&remove_prefix(&new_ws_full, &new_ws_start)?, &del_ws_end);
            changes[deletion].value = remove_suffix(&changes[deletion].value, &new_ws_end)?;
            changes[end_keep].value =
                replace_prefix(&changes[end_keep].value, &new_ws_full, &new_ws_end)?;

            // If there is any whitespace from the new text that has not already been
            // assigned, assign it to the start.
            let remainder =
                new_ws_full.slice(0, new_ws_full.len().saturating_sub(new_ws_end.len()));
            changes[start_keep].value =
                replace_suffix(&changes[start_keep].value, &new_ws_full, &remainder)?;
        } else if let Some(end_keep) = end_keep {
            // We are at the start of the text. Preserve all the whitespace on
            // endKeep, and just remove whitespace from the end of deletion to the
            // extent that it overlaps with the start of endKeep.
            let end_keep_ws_prefix = leading_ws(&changes[end_keep].value);
            let deletion_ws_suffix = trailing_ws(&changes[deletion].value);
            let overlap = maximum_overlap(&deletion_ws_suffix, &end_keep_ws_prefix);
            changes[deletion].value = remove_suffix(&changes[deletion].value, &overlap)?;
        } else if let Some(start_keep) = start_keep {
            // We are at the end of the text. Preserve all the whitespace on
            // startKeep, and just remove whitespace from the start of deletion to the
            // extent that it overlaps with the end of startKeep.
            let start_keep_ws_suffix = trailing_ws(&changes[start_keep].value);
            let deletion_ws_prefix = leading_ws(&changes[deletion].value);
            let overlap = maximum_overlap(&start_keep_ws_suffix, &deletion_ws_prefix);
            changes[deletion].value = remove_prefix(&changes[deletion].value, &overlap)?;
        }
    }
    Ok(())
}

/// `longestCommonPrefix`.
fn longest_common_prefix(a: &JsString, b: &JsString) -> JsString {
    let a = a.as_units();
    let b = b.as_units();
    let mut i = 0;
    while i < a.len() && i < b.len() && a[i] == b[i] {
        i += 1;
    }
    // a[..i] is the prefix; note that this returns a slice of str1.
    prefix_string(a, i)
}

/// `longestCommonSuffix`.
fn longest_common_suffix(a: &JsString, b: &JsString) -> JsString {
    let a = a.as_units();
    let b = b.as_units();
    if a.is_empty() || b.is_empty() || a[a.len() - 1] != b[b.len() - 1] {
        return JsString::new();
    }
    let mut i = 0;
    while i < a.len() && i < b.len() && a[a.len() - 1 - i] == b[b.len() - 1 - i] {
        i += 1;
    }
    suffix_string(a, i)
}

fn prefix_string(units: &[u16], len: usize) -> JsString {
    JsString::from_units(units[..len].to_vec())
}

fn suffix_string(units: &[u16], len: usize) -> JsString {
    JsString::from_units(units[units.len() - len..].to_vec())
}

/// `replacePrefix(string, oldPrefix, newPrefix)`.
fn replace_prefix(
    string: &JsString,
    old_prefix: &JsString,
    new_prefix: &JsString,
) -> Result<JsString, JsError> {
    if !string.starts_with(old_prefix) {
        return Err(JsError::error(format!(
            "string {} doesn't start with prefix {}; this is a bug",
            crate::js::json_stringify(&JsValue::str(string.clone()))
                .unwrap_or_default()
                .to_rust_string(),
            crate::js::json_stringify(&JsValue::str(old_prefix.clone()))
                .unwrap_or_default()
                .to_rust_string()
        )));
    }
    let mut out = new_prefix.clone();
    out.push(&string.slice(old_prefix.len(), string.len()));
    Ok(out)
}

/// `replaceSuffix(string, oldSuffix, newSuffix)`.
fn replace_suffix(
    string: &JsString,
    old_suffix: &JsString,
    new_suffix: &JsString,
) -> Result<JsString, JsError> {
    if old_suffix.is_empty() {
        let mut out = string.clone();
        out.push(new_suffix);
        return Ok(out);
    }
    if !string.ends_with(old_suffix) {
        return Err(JsError::error(format!(
            "string {} doesn't end with suffix {}; this is a bug",
            crate::js::json_stringify(&JsValue::str(string.clone()))
                .unwrap_or_default()
                .to_rust_string(),
            crate::js::json_stringify(&JsValue::str(old_suffix.clone()))
                .unwrap_or_default()
                .to_rust_string()
        )));
    }
    let mut out = string.slice(0, string.len() - old_suffix.len());
    out.push(new_suffix);
    Ok(out)
}

/// `removePrefix(string, oldPrefix)`.
fn remove_prefix(string: &JsString, prefix: &JsString) -> Result<JsString, JsError> {
    replace_prefix(string, prefix, &JsString::new())
}

/// `removeSuffix(string, oldSuffix)`.
fn remove_suffix(string: &JsString, suffix: &JsString) -> Result<JsString, JsError> {
    replace_suffix(string, suffix, &JsString::new())
}

/// `maximumOverlap(string1, string2)`: the longest suffix of `string1` that is a
/// prefix of `string2`.
fn maximum_overlap(string1: &JsString, string2: &JsString) -> JsString {
    let count = overlap_count(string1.as_units(), string2.as_units());
    prefix_string(string2.as_units(), count)
}

/// The length of the overlap, found as in the original's Knuth-Morris-Pratt style
/// scan.
fn overlap_count(a: &[u16], b: &[u16]) -> usize {
    // Deal with cases where the strings differ in length.
    let start_a = a.len().saturating_sub(b.len());
    let end_b = b.len().min(a.len());
    // Create a back-reference for each index that should be followed in case of a
    // mismatch. We only need B to make these references.
    let mut map = vec![0usize; end_b];
    let mut k = 0usize; // Index that lags behind j.
    if end_b > 0 {
        map[0] = 0;
    }
    for j in 1..end_b {
        if b[j] == b[k] {
            map[j] = map[k]; // skip over the same character (optional optimisation)
        } else {
            map[j] = k;
        }
        while k > 0 && b[j] != b[k] {
            k = map[k];
        }
        if b[j] == b[k] {
            k += 1;
        }
    }
    // Phase 2: use these references while iterating over A.
    let mut k = 0usize;
    for unit in &a[start_a..] {
        while k > 0 && *unit != b[k] {
            k = map[k];
        }
        if *unit == b[k] {
            k += 1;
        }
    }
    k
}

/// `trailingWs`: the whitespace at the end of a string (`/\s*$/`).
fn trailing_ws(s: &JsString) -> JsString {
    let units = s.as_units();
    let mut i = units.len() as isize - 1;
    while i >= 0 && is_js_whitespace(units[i as usize]) {
        i -= 1;
    }
    s.slice((i + 1) as usize, units.len())
}

/// `leadingWs`: the whitespace at the start of a string (`/^\s*/`).
fn leading_ws(s: &JsString) -> JsString {
    let units = s.as_units();
    let start = units
        .iter()
        .position(|&u| !is_js_whitespace(u))
        .unwrap_or(units.len());
    s.slice(0, start)
}

/// `leadingAndTrailingWs`: both, as the non-segmenter path returns them.
fn leading_and_trailing_ws(s: &JsString) -> (JsString, JsString) {
    (leading_ws(s), trailing_ws(s))
}
