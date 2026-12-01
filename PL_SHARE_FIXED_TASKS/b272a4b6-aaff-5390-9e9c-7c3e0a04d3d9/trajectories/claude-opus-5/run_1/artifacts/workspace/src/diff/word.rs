// Copyright (c) 2009-2015, Kevin Decker <kpdecker@gmail.com>
// All rights reserved. BSD-3-Clause; see LICENSE.

//! Word diffs, with and without white space.

use super::base::{diff, Change, DiffAlgorithm};
use super::strings::{join_strings, remove_empty_strings};
use crate::js::error::JsResult;
use crate::js::string::{is_js_whitespace, JsStr};
use crate::options::Options;
use crate::util::string::{
    leading_and_trailing_ws, leading_ws, longest_common_prefix, longest_common_suffix,
    maximum_overlap, remove_prefix, remove_suffix, replace_prefix, replace_suffix, trailing_ws,
};

// Based on https://en.wikipedia.org/wiki/Latin_script_in_Unicode
//
// Chars/ranges counted as "word" characters by the original's regex are as follows:
//
// + U+00AD  Soft hyphen
// + 00C0–00FF (letters with diacritics from the Latin-1 Supplement), except:
//   - U+00D7  × Multiplication sign
//   - U+00F7  ÷ Division sign
// + Latin Extended-A, 0100–017F
// + Latin Extended-B, 0180–024F
// + IPA Extensions, 0250–02AF
// + Spacing Modifier Letters, 02B0–02FF, except:
//   - U+02C7  ˇ Caron
//   - U+02D8  ˘ Breve
//   - U+02D9  ˙ Dot Above
//   - U+02DA  ˚ Ring Above
//   - U+02DB  ˛ Ogonek
//   - U+02DC  ˜ Small Tilde
//   - U+02DD  ˝ Double Acute Accent
// + Latin Extended Additional, 1E00–1EFF
fn is_extended_word_char(code_point: u32) -> bool {
    matches!(code_point,
        0x30..=0x39 | 0x41..=0x5a | 0x5f | 0x61..=0x7a | 0xad
        | 0xc0..=0xd6 | 0xd8..=0xf6 | 0xf8..=0x2c6 | 0x2c8..=0x2d7 | 0x2de..=0x2ff
        | 0x1e00..=0x1eff)
}

fn is_whitespace_code_point(code_point: u32) -> bool {
    code_point <= 0xffff && is_js_whitespace(code_point as u16)
}

/// Whether the string contains white space, i.e. `(/\s/).test(string)`.
fn has_whitespace(text: &JsStr) -> bool {
    text.units().iter().copied().any(is_js_whitespace)
}

/// What the tokenizers' character classes a code point belongs to.
#[derive(PartialEq, Eq, Clone, Copy)]
enum CharClass {
    /// `[word]`
    Word,
    /// `\s`
    Space,
    /// `[^word]`, which the tokenizers match one code point at a time.
    Other,
}

fn classify(code_point: u32) -> CharClass {
    if is_extended_word_char(code_point) {
        CharClass::Word
    } else if is_whitespace_code_point(code_point) {
        CharClass::Space
    } else {
        CharClass::Other
    }
}

/// `value.match(/[word]+|\s+|[^word]/ug)`: runs of word characters, runs of white space, and
/// single other code points.
fn match_word_parts(value: &JsStr) -> Vec<JsStr> {
    let points = value.code_points();
    let mut parts = Vec::new();
    let mut i = 0;
    while i < points.len() {
        let class = classify(points[i].value);
        let start = points[i].index;
        let mut end = start + points[i].units;
        i += 1;
        if class != CharClass::Other {
            while i < points.len() && classify(points[i].value) == class {
                end = points[i].index + points[i].units;
                i += 1;
            }
        }
        parts.push(value.slice(start, end));
    }
    parts
}

/// `value.match(/(\r?\n)|[word]+|[^\S\n\r]+|[^word]/ug)`: like the tokenizer above, but each
/// newline is its own token rather than being merged into the surrounding white space.
fn match_words_with_space_parts(value: &JsStr) -> Vec<JsStr> {
    let points = value.code_points();
    let mut parts = Vec::new();
    let mut i = 0;
    while i < points.len() {
        let point = points[i];
        let start = point.index;
        if point.value == 0x0d && points.get(i + 1).is_some_and(|next| next.value == 0x0a) {
            parts.push(value.slice(start, start + 2));
            i += 2;
            continue;
        }
        if point.value == 0x0a {
            parts.push(value.slice(start, start + 1));
            i += 1;
            continue;
        }
        // A lone carriage return is not matched by `[^\S\n\r]`, so it is a token of its own.
        let class = match classify(point.value) {
            CharClass::Space if point.value == 0x0d => CharClass::Other,
            class => class,
        };
        let mut end = start + point.units;
        i += 1;
        if class != CharClass::Other {
            while i < points.len() {
                let next = points[i];
                let next_class = classify(next.value);
                let continues = next_class == class
                    && (class == CharClass::Word || (next.value != 0x0a && next.value != 0x0d));
                if !continues {
                    break;
                }
                end = next.index + next.units;
                i += 1;
            }
        }
        parts.push(value.slice(start, end));
    }
    parts
}

pub struct WordDiff;

impl DiffAlgorithm for WordDiff {
    type Token = JsStr;
    type Value = JsStr;

    // Each token is one of the following:
    // - A punctuation mark plus the surrounding whitespace
    // - A word plus the surrounding whitespace
    // - Pure whitespace (but only in the special case where the entire text is just whitespace)
    //
    // We have to include surrounding whitespace in the tokens because the two alternative
    // approaches produce horribly broken results: discarding the whitespace makes the original
    // text impossible to reproduce, and giving whitespace its own tokens often results in the
    // optimal diff preserving the spaces between words while deleting and reinserting actual
    // common words.
    fn tokenize(&self, value: &JsStr, _options: &Options) -> JsResult<Vec<JsStr>> {
        let parts = match_word_parts(value);
        let mut tokens: Vec<JsStr> = Vec::new();
        let mut previous_part: Option<JsStr> = None;
        for part in parts {
            if has_whitespace(&part) {
                match previous_part {
                    None => tokens.push(part.clone()),
                    Some(_) => {
                        let last = tokens.pop().unwrap_or_default();
                        tokens.push(last.concat(&part));
                    }
                }
            } else if previous_part.as_ref().is_some_and(has_whitespace) {
                let previous = previous_part.clone().unwrap_or_default();
                if tokens.last().is_some_and(|last| *last == previous) {
                    let last = tokens.pop().unwrap_or_default();
                    tokens.push(last.concat(&part));
                } else {
                    tokens.push(previous.concat(&part));
                }
            } else {
                tokens.push(part.clone());
            }
            previous_part = Some(part);
        }
        Ok(tokens)
    }

    fn equals(&self, left: &JsStr, right: &JsStr, options: &Options) -> JsResult<bool> {
        let (left, right) = if options.truthy("ignoreCase") {
            (left.to_lower_case(), right.to_lower_case())
        } else {
            (left.clone(), right.clone())
        };
        Ok(left.trim() == right.trim())
    }

    fn remove_empty(&self, tokens: Vec<JsStr>) -> Vec<JsStr> {
        remove_empty_strings(tokens)
    }

    // Tokens being joined here will always have appeared consecutively in the same text, so we can
    // simply strip off the leading whitespace from all the tokens except the first (and except any
    // whitespace-only tokens - but such a token will always be the first and only token anyway).
    fn join(&self, tokens: &[JsStr]) -> JsStr {
        let mut out = JsStr::new();
        for (index, token) in tokens.iter().enumerate() {
            if index == 0 {
                out.push(token);
            } else {
                out.push(&token.from_index(leading_ws(token).len()));
            }
        }
        out
    }

    fn post_process(
        &self,
        mut changes: Vec<Change<JsStr>>,
        options: &Options,
    ) -> JsResult<Vec<Change<JsStr>>> {
        if options.truthy("oneChangePerToken") {
            return Ok(changes);
        }

        let mut last_keep: Option<usize> = None;
        // Change objects representing any insertion or deletion since the last "keep" change
        // object. There can be at most one of each.
        let mut insertion: Option<usize> = None;
        let mut deletion: Option<usize> = None;
        for index in 0..changes.len() {
            if changes[index].added {
                insertion = Some(index);
            } else if changes[index].removed {
                deletion = Some(index);
            } else {
                if insertion.is_some() || deletion.is_some() {
                    // May be false at start of text
                    dedupe_whitespace_in_change_objects(
                        &mut changes,
                        last_keep,
                        deletion,
                        insertion,
                        Some(index),
                    )?;
                }
                last_keep = Some(index);
                insertion = None;
                deletion = None;
            }
        }
        if insertion.is_some() || deletion.is_some() {
            dedupe_whitespace_in_change_objects(
                &mut changes,
                last_keep,
                deletion,
                insertion,
                None,
            )?;
        }
        Ok(changes)
    }
}

pub const WORD_DIFF: WordDiff = WordDiff;

/// Diffs two blocks of text, treating each word and each punctuation mark as a token. Whitespace
/// is ignored when computing the diff (but preserved as far as possible in the final change
/// objects).
pub fn diff_words(
    old_str: &JsStr,
    new_str: &JsStr,
    options: &Options,
) -> JsResult<Option<Vec<Change<JsStr>>>> {
    // This option has never been documented and never will be (it's clearer to just call
    // `diffWordsWithSpace` directly if you need that behavior), but has existed in jsdiff for a
    // long time, so we retain support for it here for the sake of backwards compatibility.
    let ignore_whitespace = options.get("ignoreWhitespace");
    if !ignore_whitespace.is_nullish() && !ignore_whitespace.is_truthy() {
        return diff_words_with_space(old_str, new_str, options);
    }

    diff(&WORD_DIFF, old_str, new_str, options)
}

// Before returning, we tidy up the leading and trailing whitespace of the change objects to
// eliminate cases where trailing whitespace in one object is repeated as leading whitespace in the
// next. Below are examples of the outcomes we want here to explain the code.
// I=insert, K=keep, D=delete
// 1. diffing 'foo bar baz' vs 'foo baz'
//    Prior to cleanup, we have K:'foo ' D:' bar ' K:' baz'
//    After cleanup, we want:   K:'foo ' D:'bar ' K:'baz'
//
// 2. Diffing 'foo bar baz' vs 'foo qux baz'
//    Prior to cleanup, we have K:'foo ' D:' bar ' I:' qux ' K:' baz'
//    After cleanup, we want K:'foo ' D:'bar' I:'qux' K:' baz'
//
// 3. Diffing 'foo\nbar baz' vs 'foo baz'
//    Prior to cleanup, we have K:'foo ' D:'\nbar ' K:' baz'
//    After cleanup, we want K'foo' D:'\nbar' K:' baz'
//
// 4. Diffing 'foo baz' vs 'foo\nbar baz'
//    Prior to cleanup, we have K:'foo\n' I:'\nbar ' K:' baz'
//    After cleanup, we ideally want K'foo' I:'\nbar' K:' baz'
//    but don't actually manage this currently (the pre-cleanup change objects don't contain
//    enough information to make it possible).
//
// 5. Diffing 'foo   bar baz' vs 'foo  baz'
//    Prior to cleanup, we have K:'foo  ' D:'   bar ' K:'  baz'
//    After cleanup, we want K:'foo  ' D:' bar ' K:'baz'
//
// Our handling is unavoidably imperfect in the case where there's a single indel between keeps and
// the whitespace has changed.
fn dedupe_whitespace_in_change_objects(
    changes: &mut [Change<JsStr>],
    start_keep: Option<usize>,
    deletion: Option<usize>,
    insertion: Option<usize>,
    end_keep: Option<usize>,
) -> JsResult<()> {
    // Between two "keep" change objects (or before the first or after the last change object), we
    // can have either a "delete" followed by an "insert", just an "insert", or just a "delete".
    match (deletion, insertion) {
        (Some(deletion), Some(insertion)) => {
            let (old_ws_prefix, old_ws_suffix) = leading_and_trailing_ws(&changes[deletion].value);
            let (new_ws_prefix, new_ws_suffix) = leading_and_trailing_ws(&changes[insertion].value);

            if let Some(start_keep) = start_keep {
                let common_ws_prefix = longest_common_prefix(&old_ws_prefix, &new_ws_prefix);
                changes[start_keep].value = replace_suffix(
                    &changes[start_keep].value,
                    &new_ws_prefix,
                    &common_ws_prefix,
                )?;
                changes[deletion].value =
                    remove_prefix(&changes[deletion].value, &common_ws_prefix)?;
                changes[insertion].value =
                    remove_prefix(&changes[insertion].value, &common_ws_prefix)?;
            }
            if let Some(end_keep) = end_keep {
                let common_ws_suffix = longest_common_suffix(&old_ws_suffix, &new_ws_suffix);
                changes[end_keep].value =
                    replace_prefix(&changes[end_keep].value, &new_ws_suffix, &common_ws_suffix)?;
                changes[deletion].value =
                    remove_suffix(&changes[deletion].value, &common_ws_suffix)?;
                changes[insertion].value =
                    remove_suffix(&changes[insertion].value, &common_ws_suffix)?;
            }
        }
        // The whitespaces all reflect what was in the new text rather than the old, so we
        // essentially have no information about whitespace insertion or deletion. We just want to
        // dedupe the whitespace. We do that by having each change object keep its trailing
        // whitespace and deleting duplicate leading whitespace where present.
        (_, Some(insertion)) => {
            if start_keep.is_some() {
                let ws = leading_ws(&changes[insertion].value);
                changes[insertion].value = changes[insertion].value.from_index(ws.len());
            }
            if let Some(end_keep) = end_keep {
                let ws = leading_ws(&changes[end_keep].value);
                changes[end_keep].value = changes[end_keep].value.from_index(ws.len());
            }
        }
        // otherwise we've got a deletion and no insertion
        (Some(deletion), None) => match (start_keep, end_keep) {
            (Some(start_keep), Some(end_keep)) => {
                let new_ws_full = leading_ws(&changes[end_keep].value);
                let (del_ws_start, del_ws_end) = leading_and_trailing_ws(&changes[deletion].value);

                // Any whitespace that comes straight after startKeep in both the old and new
                // texts, assign to startKeep and remove from the deletion.
                let new_ws_start = longest_common_prefix(&new_ws_full, &del_ws_start);
                changes[deletion].value = remove_prefix(&changes[deletion].value, &new_ws_start)?;

                // Any whitespace that comes straight before endKeep in both the old and new
                // texts, and hasn't already been assigned to startKeep, assign to endKeep and
                // remove from the deletion.
                let new_ws_end = longest_common_suffix(
                    &remove_prefix(&new_ws_full, &new_ws_start)?,
                    &del_ws_end,
                );
                changes[deletion].value = remove_suffix(&changes[deletion].value, &new_ws_end)?;
                changes[end_keep].value =
                    replace_prefix(&changes[end_keep].value, &new_ws_full, &new_ws_end)?;

                // If there's any whitespace from the new text that HASN'T already been assigned,
                // assign it to the start:
                changes[start_keep].value = replace_suffix(
                    &changes[start_keep].value,
                    &new_ws_full,
                    &new_ws_full.without_last(new_ws_end.len()),
                )?;
            }
            // We are at the start of the text. Preserve all the whitespace on endKeep, and just
            // remove whitespace from the end of deletion to the extent that it overlaps with the
            // start of endKeep.
            (_, Some(end_keep)) => {
                let end_keep_ws_prefix = leading_ws(&changes[end_keep].value);
                let deletion_ws_suffix = trailing_ws(&changes[deletion].value);
                let overlap = maximum_overlap(&deletion_ws_suffix, &end_keep_ws_prefix);
                changes[deletion].value = remove_suffix(&changes[deletion].value, &overlap)?;
            }
            // We are at the END of the text. Preserve all the whitespace on startKeep, and just
            // remove whitespace from the start of deletion to the extent that it overlaps with
            // the end of startKeep.
            (Some(start_keep), _) => {
                let start_keep_ws_suffix = trailing_ws(&changes[start_keep].value);
                let deletion_ws_prefix = leading_ws(&changes[deletion].value);
                let overlap = maximum_overlap(&start_keep_ws_suffix, &deletion_ws_prefix);
                changes[deletion].value = remove_prefix(&changes[deletion].value, &overlap)?;
            }
            (None, None) => {}
        },
        (None, None) => {}
    }
    Ok(())
}

pub struct WordsWithSpaceDiff;

impl DiffAlgorithm for WordsWithSpaceDiff {
    type Token = JsStr;
    type Value = JsStr;

    /// Slightly different to the tokenizer used by `diffWords` in that this one treats each
    /// individual newline as a distinct token, rather than merging them into other surrounding
    /// whitespace.
    fn tokenize(&self, value: &JsStr, _options: &Options) -> JsResult<Vec<JsStr>> {
        Ok(match_words_with_space_parts(value))
    }

    fn equals(&self, left: &JsStr, right: &JsStr, options: &Options) -> JsResult<bool> {
        Ok(super::strings::equals_with_ignore_case(
            left, right, options,
        ))
    }

    fn remove_empty(&self, tokens: Vec<JsStr>) -> Vec<JsStr> {
        remove_empty_strings(tokens)
    }

    fn join(&self, tokens: &[JsStr]) -> JsStr {
        join_strings(tokens)
    }
}

pub const WORDS_WITH_SPACE_DIFF: WordsWithSpaceDiff = WordsWithSpaceDiff;

/// Diffs two blocks of text, treating each word, punctuation mark, newline, or run of
/// (non-newline) whitespace as a token.
pub fn diff_words_with_space(
    old_str: &JsStr,
    new_str: &JsStr,
    options: &Options,
) -> JsResult<Option<Vec<Change<JsStr>>>> {
    diff(&WORDS_WITH_SPACE_DIFF, old_str, new_str, options)
}
