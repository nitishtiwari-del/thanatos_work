// Copyright (c) 2009-2015, Kevin Decker <kpdecker@gmail.com>
// All rights reserved. BSD-3-Clause; see LICENSE.

//! Applying patches.

use super::line_endings::{is_unix, is_win, unix_to_win, win_to_unix};
use super::Patch;
use crate::js::error::{JsError, JsResult};
use crate::js::number::{is_integer, to_number};
use crate::js::string::JsStr;
use crate::js::value::Value;
use crate::options::Options;
use crate::util::distance_iterator::DistanceIterator;
use crate::util::string::{has_only_unix_line_endings, has_only_win_line_endings};

/// What applying a patch gives: the patched text, or `false` when a hunk did not fit.
pub type PatchResult = Option<JsStr>;

/// Attempts to apply a unified diff patch.
///
/// Hunks are applied first to last. `applyPatch` first tries to apply the first hunk at the line
/// number specified in the hunk header, and with all context lines matching exactly. If that
/// fails, it tries scanning backwards and forwards, one line at a time, to find a place to apply
/// the hunk where the context lines match exactly. If that still fails, and `fuzzFactor` is
/// greater than zero, it increments the maximum number of mismatches that there can be between
/// the hunk context and a region where we are trying to apply the patch such that the hunk will
/// still be considered to match.
pub fn apply_patch(source: &JsStr, patches: &[Patch], options: &Options) -> JsResult<PatchResult> {
    if patches.len() > 1 {
        return Err(JsError::error("applyPatch only works with a single input."));
    }

    apply_structured_patch(source, patches.first(), options)
}

fn apply_structured_patch(
    source: &JsStr,
    patch: Option<&Patch>,
    options: &Options,
) -> JsResult<PatchResult> {
    // Without a patch, the first property read of it throws; which property that is depends on
    // the source's line endings, but the message is the same either way.
    let Some(patch) = patch else {
        return Err(JsError::undefined_property("hunks"));
    };

    let auto_convert = options.get("autoConvertLineEndings");
    let converted;
    let mut patch = patch;
    if auto_convert.is_truthy() || auto_convert.is_nullish() {
        if has_only_win_line_endings(source) && is_unix(&[patch]) {
            converted = unix_to_win(patch);
            patch = &converted;
        } else if has_only_unix_line_endings(source) && is_win(&[patch]) {
            converted = win_to_unix(patch);
            patch = &converted;
        }
    }

    // Apply the diff to the input
    let mut lines = split_on_newlines(source);
    let hunks = patch.hunks();
    let fuzz_value = {
        let raw = options.get("fuzzFactor");
        if raw.is_truthy() {
            raw.clone()
        } else {
            Value::Number(0.0)
        }
    };
    let fuzz_factor = to_number(&fuzz_value)?;
    let mut min_line = 0.0f64;

    if fuzz_factor < 0.0 || !matches!(fuzz_value, Value::Number(number) if is_integer(number)) {
        return Err(JsError::error("fuzzFactor must be a non-negative integer"));
    }

    // Special case for empty patch.
    let Some(last_hunk) = hunks.last() else {
        return Ok(Some(source.clone()));
    };

    // Before anything else, handle EOFNL insertion/removal. If the patch tells us to make a change
    // to the EOFNL that is redundant/impossible - i.e. to remove a newline that's not there, or
    // add a newline that already exists - then we either return false and fail to apply the patch
    // (if fuzzFactor is 0) or simply ignore the problem and do nothing (if fuzzFactor is >0).
    // If we do need to remove/add a newline at EOF, this will always be in the final hunk:
    let mut previous_line = JsStr::new();
    let mut remove_eofnl = false;
    let mut add_eofnl = false;
    for line in &last_hunk.lines {
        if line.unit_is(0, '\\') {
            if previous_line.unit_is(0, '+') {
                remove_eofnl = true;
            } else if previous_line.unit_is(0, '-') {
                add_eofnl = true;
            }
        }
        previous_line = line.clone();
    }
    let last_line_empty = lines.last().is_some_and(|line| line.is_empty());
    if remove_eofnl {
        if add_eofnl {
            // This means the final line gets changed but doesn't have a trailing newline in
            // either the original or patched version. In that case, we do nothing if fuzzFactor >
            // 0, and if fuzzFactor is 0, we simply validate that the source file has no trailing
            // newline.
            if fuzz_factor == 0.0 && last_line_empty {
                return Ok(None);
            }
        } else if last_line_empty {
            lines.pop();
        } else if fuzz_factor == 0.0 {
            return Ok(None);
        }
    } else if add_eofnl {
        if !last_line_empty {
            lines.push(JsStr::new());
        } else if fuzz_factor == 0.0 {
            return Ok(None);
        }
    }

    let mut result_lines: Vec<JsStr> = Vec::new();

    // Search best fit offsets for each hunk based on the previous ones
    let mut prev_hunk_offset = 0.0f64;
    for hunk in hunks {
        let max_line = lines.len() as f64 - hunk.old_lines + fuzz_factor;
        let mut hunk_result = None;
        let mut applied_at = f64::NAN;
        let mut max_errors = 0.0f64;
        while max_errors <= fuzz_factor {
            let start = hunk.old_start + prev_hunk_offset - 1.0;
            let mut to_pos = Some(start);
            let mut iterator = DistanceIterator::new(start, min_line, max_line);
            while let Some(position) = to_pos {
                let mut patched_lines = Vec::new();
                hunk_result = apply_hunk(
                    &lines,
                    &hunk.lines,
                    position,
                    max_errors,
                    0,
                    true,
                    &mut patched_lines,
                    0,
                )
                .map(|old_line_last_i| HunkResult {
                    patched_lines,
                    old_line_last_i,
                });
                if hunk_result.is_some() {
                    applied_at = position;
                    break;
                }
                to_pos = iterator.next();
            }
            if hunk_result.is_some() {
                break;
            }
            max_errors += 1.0;
        }

        let Some(hunk_result) = hunk_result else {
            return Ok(None);
        };

        // Copy everything from the end of where we applied the last hunk to the start of this hunk
        let mut index = min_line;
        while index < applied_at {
            result_lines.push(get_line(&lines, index).cloned().unwrap_or_default());
            index += 1.0;
        }

        // Add the lines produced by applying the hunk:
        for line in hunk_result.patched_lines {
            result_lines.push(line);
        }

        // Set lower text limit to end of the current hunk, so next ones don't try to fit over
        // already patched text
        min_line = hunk_result.old_line_last_i + 1.0;

        // Note the offset between where the patch said the hunk should've applied and where we
        // applied it, so we can adjust future hunks accordingly:
        prev_hunk_offset = applied_at + 1.0 - hunk.old_start;
    }

    // Copy over the rest of the lines from the old text
    let mut index = min_line;
    while index < lines.len() as f64 {
        result_lines.push(get_line(&lines, index).cloned().unwrap_or_default());
        index += 1.0;
    }

    Ok(Some(join_with_newlines(&result_lines)))
}

struct HunkResult {
    patched_lines: Vec<JsStr>,
    old_line_last_i: f64,
}

/// `lines[position]`, which is `undefined` unless the position is a whole number inside the array.
fn get_line(lines: &[JsStr], position: f64) -> Option<&JsStr> {
    if !is_integer(position) || position < 0.0 {
        return None;
    }
    lines.get(position as usize)
}

/// `patchedLines[index] = line`, where an `undefined` line is one past the end of the file; such
/// a line is always dropped again before the result is used.
fn set_patched_line(patched_lines: &mut Vec<JsStr>, index: usize, line: Option<&JsStr>) {
    let line = line.cloned().unwrap_or_default();
    while patched_lines.len() < index {
        patched_lines.push(JsStr::new());
    }
    if index < patched_lines.len() {
        patched_lines[index] = line;
    } else {
        patched_lines.push(line);
    }
}

/// Checks if the hunk can be made to fit at the provided location with at most `maxErrors`
/// insertions, substitutions, or deletions, while ensuring also that:
/// - lines deleted in the hunk match exactly, and
/// - wherever an insertion operation or block of insertion operations appears in the hunk, the
///   immediately preceding and following lines of context match exactly
///
/// `toPos` should be set such that `lines[toPos]` is meant to match `hunkLines[0]`.
///
/// If the hunk can be applied, returns `oldLineLastI` and leaves the lines it produced in
/// `patchedLines`. Otherwise, returns `None`.
#[allow(clippy::too_many_arguments)]
fn apply_hunk(
    lines: &[JsStr],
    hunk_lines: &[JsStr],
    to_pos: f64,
    max_errors: f64,
    hunk_lines_i: usize,
    last_context_line_matched: bool,
    patched_lines: &mut Vec<JsStr>,
    patched_lines_length: usize,
) -> Option<f64> {
    let mut to_pos = to_pos;
    let mut hunk_lines_i = hunk_lines_i;
    let mut last_context_line_matched = last_context_line_matched;
    let mut patched_lines_length = patched_lines_length;
    let mut n_consecutive_old_context_lines = 0usize;
    let mut next_context_line_must_match = false;

    while hunk_lines_i < hunk_lines.len() {
        let hunk_line = &hunk_lines[hunk_lines_i];
        let operation = if hunk_line.is_empty() {
            ' ' as u16
        } else {
            hunk_line.at(0).unwrap_or(0)
        };
        let content = if hunk_line.is_empty() {
            hunk_line.clone()
        } else {
            hunk_line.from_index(1)
        };

        if operation == '-' as u16 {
            if get_line(lines, to_pos) == Some(&content) {
                to_pos += 1.0;
                n_consecutive_old_context_lines = 0;
            } else {
                let current = get_line(lines, to_pos);
                if max_errors == 0.0 || current.is_none() {
                    return None;
                }
                set_patched_line(patched_lines, patched_lines_length, current);
                return apply_hunk(
                    lines,
                    hunk_lines,
                    to_pos + 1.0,
                    max_errors - 1.0,
                    hunk_lines_i,
                    false,
                    patched_lines,
                    patched_lines_length + 1,
                );
            }
        }

        if operation == '+' as u16 {
            if !last_context_line_matched {
                return None;
            }
            set_patched_line(patched_lines, patched_lines_length, Some(&content));
            patched_lines_length += 1;
            n_consecutive_old_context_lines = 0;
            next_context_line_must_match = true;
        }

        if operation == ' ' as u16 {
            n_consecutive_old_context_lines += 1;
            let current = get_line(lines, to_pos).cloned();
            set_patched_line(patched_lines, patched_lines_length, current.as_ref());
            if current.as_ref() == Some(&content) {
                patched_lines_length += 1;
                last_context_line_matched = true;
                next_context_line_must_match = false;
                to_pos += 1.0;
            } else {
                if next_context_line_must_match || max_errors == 0.0 {
                    return None;
                }

                // Consider 3 possibilities in sequence:
                // 1. lines contains a *substitution* not included in the patch context, or
                // 2. lines contains an *insertion* not included in the patch context, or
                // 3. lines contains a *deletion* not included in the patch context
                // The first two options are of course only possible if the line from lines is
                // non-null - i.e. only option 3 is possible if we've overrun the end of the old
                // file.
                let from_present_line = if current.as_ref().is_some_and(|line| !line.is_empty()) {
                    apply_hunk(
                        lines,
                        hunk_lines,
                        to_pos + 1.0,
                        max_errors - 1.0,
                        hunk_lines_i + 1,
                        false,
                        patched_lines,
                        patched_lines_length + 1,
                    )
                    .or_else(|| {
                        apply_hunk(
                            lines,
                            hunk_lines,
                            to_pos + 1.0,
                            max_errors - 1.0,
                            hunk_lines_i,
                            false,
                            patched_lines,
                            patched_lines_length + 1,
                        )
                    })
                } else {
                    None
                };
                return from_present_line.or_else(|| {
                    apply_hunk(
                        lines,
                        hunk_lines,
                        to_pos,
                        max_errors - 1.0,
                        hunk_lines_i + 1,
                        false,
                        patched_lines,
                        patched_lines_length,
                    )
                });
            }
        }

        hunk_lines_i += 1;
    }

    // Before returning, trim any unmodified context lines off the end of patchedLines and reduce
    // toPos (and thus oldLineLastI) accordingly. This allows later hunks to be applied to a region
    // that starts in this hunk's trailing context.
    patched_lines_length -= n_consecutive_old_context_lines.min(patched_lines_length);
    to_pos -= n_consecutive_old_context_lines as f64;
    patched_lines.truncate(patched_lines_length);
    Some(to_pos - 1.0)
}

/// `source.split('\n')`.
fn split_on_newlines(text: &JsStr) -> Vec<JsStr> {
    let mut lines = Vec::new();
    let mut start = 0;
    for (index, &unit) in text.units().iter().enumerate() {
        if unit == 0x0a {
            lines.push(text.slice(start, index));
            start = index + 1;
        }
    }
    lines.push(text.from_index(start));
    lines
}

fn join_with_newlines(lines: &[JsStr]) -> JsStr {
    let mut out = JsStr::new();
    for (index, line) in lines.iter().enumerate() {
        if index > 0 {
            out.push_str("\n");
        }
        out.push(line);
    }
    out
}

/// What `applyPatches` needs from its caller: the file to patch, and where to put the result.
pub trait PatchesHandler {
    /// `loadFile(index, callback)`: the content of the file the patch applies to, or the error to
    /// finish with.
    fn load_file(&mut self, index: &Patch) -> Result<JsStr, JsError>;
    /// `patched(index, content, callback)`: the result of applying one patch.
    fn patched(&mut self, index: &Patch, content: &PatchResult) -> Result<(), JsError>;
    /// `complete(err)`.
    fn complete(&mut self, error: Option<JsError>);
}

/// Applies one or more patches.
///
/// This method iterates over the contents of the patch and applies to data provided through the
/// handler. Once all patches have been applied or an error occurs, `complete` is called.
pub fn apply_patches<H: PatchesHandler>(
    patches: &[Patch],
    handler: &mut H,
    options: &Options,
) -> JsResult<()> {
    for index in patches {
        let data = match handler.load_file(index) {
            Ok(data) => data,
            Err(error) => {
                handler.complete(Some(error));
                return Ok(());
            }
        };
        let updated_content = apply_patch(&data, std::slice::from_ref(index), options)?;
        if let Err(error) = handler.patched(index, &updated_content) {
            handler.complete(Some(error));
            return Ok(());
        }
    }
    handler.complete(None);
    Ok(())
}
