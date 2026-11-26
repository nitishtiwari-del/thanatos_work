// Copyright (c) 2009-2015, Kevin Decker <kpdecker@gmail.com>
// All rights reserved. BSD-3-Clause; see ./LICENSE.
//
//! Applies unified diff patches to text, one hunk at a time, first to last.

use super::line_endings::{is_unix, is_win, unix_to_win, win_to_unix};
use super::parse::parse_patch;
use super::Patch;
use crate::diff::Options;
use crate::js::{to_number, JsError, JsString, JsValue};

/// A unified diff patch, as `applyPatch` accepts it: text, one structured patch, or an
/// array of structured patches.
pub enum PatchInput<'a> {
    Text(&'a JsString),
    Patch(&'a Patch),
    Patches(&'a [Patch]),
}

/// The options of `applyPatch` that the command can carry: the fuzz factor and the line
/// ending conversion. `compareLine` is a function, which no JSON request can carry.
#[derive(Clone, Copy, Debug)]
pub struct ApplyPatchOptions<'a> {
    /// The options object the caller passed.
    pub options: Options<'a>,
}

impl<'a> ApplyPatchOptions<'a> {
    /// `fuzzFactor || 0`: the maximum Levenshtein distance between the context shown
    /// in a patch hunk and the lines found in the file. The library checks the value
    /// it has, not the number it converts to: `Number.isInteger` takes no conversion.
    fn fuzz_factor(&self) -> Result<f64, JsError> {
        let fuzz_factor = match self.options.get("fuzzFactor") {
            Some(value) if value.is_truthy() => value.clone(),
            _ => JsValue::Number(0.0),
        };
        let number = to_number(&fuzz_factor);
        let is_integer = match &fuzz_factor {
            JsValue::Number(n) => n.is_finite() && *n == n.trunc(),
            _ => false,
        };
        if number < 0.0 || !is_integer {
            return Err(JsError::error("fuzzFactor must be a non-negative integer"));
        }
        Ok(number)
    }

    /// Whether line endings are converted when the patch and the file use different
    /// ones consistently.
    fn auto_convert_line_endings(&self) -> bool {
        match self.options.get("autoConvertLineEndings") {
            Some(value) => value.is_truthy() || value.is_nullish(),
            None => true,
        }
    }
}

/// Attempts to apply a unified diff patch.
///
/// Hunks are applied first to last. `applyPatch` first tries to apply the first hunk
/// at the line number specified in the hunk header, and with all context lines
/// matching exactly. If that fails, it tries scanning backwards and forwards, one line
/// at a time, to find a place to apply the hunk where the context lines match exactly.
/// If that still fails, and `fuzzFactor` is greater than zero, it increments the
/// maximum number of mismatches (missing, extra, or changed context lines) that there
/// can be between the hunk context and a region where we are trying to apply the patch
/// such that the hunk will still be considered to match. Regardless of `fuzzFactor`,
/// lines to be deleted in the hunk *must* be present for a hunk to match, and the
/// context lines *immediately* before and after an insertion must match exactly.
///
/// Once a hunk is successfully fitted, the process begins again with the next hunk.
/// Regardless of `fuzzFactor`, later hunks must be applied later in the file than
/// earlier hunks.
///
/// If a hunk cannot be successfully fitted *anywhere* with fewer than `fuzzFactor`
/// mismatches, `applyPatch` fails and returns `false`.
///
/// If a hunk is successfully fitted but not at the line number specified by the hunk
/// header, all subsequent hunks have their target line number adjusted accordingly.
/// (e.g. if the first hunk is applied 10 lines below where the hunk header said it
/// should fit, `applyPatch` will *start* looking for somewhere to apply the second
/// hunk 10 lines below where its hunk header says it goes.)
///
/// If the patch was applied successfully, returns a string containing the patched text.
/// If the patch could not be applied (because some hunks in the patch couldn't be
/// fitted to the text in `source`), `applyPatch` returns false.
pub fn apply_patch(
    source: &JsString,
    patch: &PatchInput,
    options: &ApplyPatchOptions,
) -> Result<Option<JsString>, JsError> {
    let patches: Vec<Patch> = match patch {
        PatchInput::Text(text) => parse_patch(text)?,
        PatchInput::Patch(patch) => vec![(*patch).clone()],
        PatchInput::Patches(patches) => patches.to_vec(),
    };
    if patches.len() > 1 {
        return Err(JsError::error("applyPatch only works with a single input."));
    }
    // `patches[0]` is undefined for an empty array; the original reads its `hunks`.
    match patches.into_iter().next() {
        Some(patch) => apply_structured_patch(source, &patch, options),
        None => Err(JsError::cannot_read_properties("undefined", "hunks")),
    }
}

/// Applies one structured patch; the `false` the original returns is `None` here.
fn apply_structured_patch(
    source: &JsString,
    patch: &Patch,
    options: &ApplyPatchOptions,
) -> Result<Option<JsString>, JsError> {
    let mut patch = patch.clone();
    if options.auto_convert_line_endings() {
        if has_only_win_line_endings(source) && is_unix_patch(patch.clone()) {
            patch = unix_to_win(patch);
        } else if has_only_unix_line_endings(source) && is_win_patch(patch.clone()) {
            patch = win_to_unix(patch);
        }
    }

    // Apply the diff to the input
    let mut lines: Vec<JsString> = source.split_on_char(0x0A);
    let hunks = &patch.hunks;
    let fuzz_factor = options.fuzz_factor()?;
    let mut min_line = 0f64;

    if fuzz_factor < 0.0 || fuzz_factor != fuzz_factor.trunc() {
        return Err(JsError::error("fuzzFactor must be a non-negative integer"));
    }

    // Special case for empty patch.
    if hunks.is_empty() {
        return Ok(Some(source.clone()));
    }

    // Before anything else, handle EOFNL insertion/removal. If the patch tells us to
    // make a change to the EOFNL that is redundant/impossible - i.e. to remove a
    // newline that's not there, or add a newline that already exists - then we either
    // return false and fail to apply the patch (if fuzzFactor is 0) or simply ignore
    // the problem and do nothing (if fuzzFactor is >0).
    // If we do need to remove/add a newline at EOF, this will always be in the final
    // hunk:
    let mut prev_line = JsString::new();
    let mut remove_eofnl = false;
    let mut add_eofnl = false;
    let last_hunk_lines = &hunks[hunks.len() - 1].lines;
    for line in last_hunk_lines {
        if line.first_unit() == Some(b'\\' as u16) {
            if prev_line.first_unit() == Some(b'+' as u16) {
                remove_eofnl = true;
            } else if prev_line.first_unit() == Some(b'-' as u16) {
                add_eofnl = true;
            }
        }
        prev_line = line.clone();
    }
    if remove_eofnl {
        if add_eofnl {
            // This means the final line gets changed but doesn't have a trailing
            // newline in either the original or patched version. In that case, we do
            // nothing if fuzzFactor > 0, and if fuzzFactor is 0, we simply validate
            // that the source file has no trailing newline.
            if fuzz_factor == 0.0 && lines.last() == Some(&JsString::new()) {
                return Ok(None);
            }
        } else if lines.last() == Some(&JsString::new()) {
            lines.pop();
        } else if fuzz_factor == 0.0 {
            return Ok(None);
        }
    } else if add_eofnl {
        if lines.last() != Some(&JsString::new()) {
            lines.push(JsString::new());
        } else if fuzz_factor == 0.0 {
            return Ok(None);
        }
    }

    let mut result_lines: Vec<JsString> = Vec::new();

    // Search best fit offsets for each hunk based on the previous ones
    let mut prev_hunk_offset = 0f64;
    for hunk in hunks {
        let max_line = lines.len() as f64 - hunk.old_lines + fuzz_factor;
        let mut hunk_result: Option<HunkApplication> = None;
        let mut to_pos = f64::NAN;
        let mut max_errors = 0f64;
        while max_errors <= fuzz_factor {
            let start = hunk.old_start + prev_hunk_offset - 1.0;
            // The start position itself is tried first; the iterator yields the
            // positions around it afterwards.
            let mut iterator = DistanceIterator::new(start, min_line, max_line);
            to_pos = start;
            loop {
                hunk_result = apply_hunk(&lines, &hunk.lines, to_pos, max_errors);
                if hunk_result.is_some() {
                    break;
                }
                match iterator.next() {
                    Some(pos) => to_pos = pos,
                    None => break,
                }
            }
            if hunk_result.is_some() {
                break;
            }
            max_errors += 1.0;
        }

        let hunk_result = match hunk_result {
            Some(hunk_result) => hunk_result,
            None => return Ok(None),
        };

        // Copy everything from the end of where we applied the last hunk to the start
        // of this hunk
        let mut i = min_line;
        while i < to_pos {
            result_lines.push(line_at(&lines, i));
            i += 1.0;
        }

        // Add the lines produced by applying the hunk:
        for line in &hunk_result.patched_lines {
            result_lines.push(line.clone());
        }

        // Set lower text limit to end of the current hunk, so next ones don't try
        // to fit over already patched text
        min_line = hunk_result.old_line_last_i + 1.0;

        // Note the offset between where the patch said the hunk should've applied and
        // where we applied it, so we can adjust future hunks accordingly:
        prev_hunk_offset = to_pos + 1.0 - hunk.old_start;
    }

    // Copy over the rest of the lines from the old text
    let mut i = min_line;
    while i < lines.len() as f64 {
        result_lines.push(line_at(&lines, i));
        i += 1.0;
    }

    Ok(Some(join(&result_lines, 0x0A)))
}

/// `lines[toPos]`: `None` for the `undefined` an out-of-range index reads.
fn line_at(lines: &[JsString], pos: f64) -> JsString {
    if pos < 0.0 || pos != pos.trunc() || pos >= lines.len() as f64 {
        return JsString::new();
    }
    lines[pos as usize].clone()
}

/// `lines[toPos] == null`.
fn line_is_null(lines: &[JsString], pos: f64) -> bool {
    if pos < 0.0 || pos != pos.trunc() || pos >= lines.len() as f64 {
        return true;
    }
    false
}

/// `lines[toPos]` as a JavaScript value, `undefined` when out of range.
fn line_value(lines: &[JsString], pos: f64) -> JsValue {
    if line_is_null(lines, pos) {
        JsValue::Undefined
    } else {
        JsValue::Str(lines[pos as usize].clone())
    }
}

fn join(lines: &[JsString], separator: u16) -> JsString {
    let mut out = JsString::new();
    for (i, line) in lines.iter().enumerate() {
        if i > 0 {
            out.push_unit(separator);
        }
        out.push(line);
    }
    out
}

/// The result of fitting one hunk.
struct HunkApplication {
    patched_lines: Vec<JsString>,
    old_line_last_i: f64,
}

/// Checks if the hunk can be made to fit at the provided location with at most
/// `max_errors` insertions, substitutions, or deletions, while ensuring also that:
/// - lines deleted in the hunk match exactly, and
/// - wherever an insertion operation or block of insertion operations appears in the
///   hunk, the immediately preceding and following lines of context match exactly
///
/// `to_pos` should be set such that `lines[toPos]` is meant to match `hunk_lines[0]`.
fn apply_hunk(
    lines: &[JsString],
    hunk_lines: &[JsString],
    to_pos: f64,
    max_errors: f64,
) -> Option<HunkApplication> {
    apply_hunk_inner(
        lines,
        hunk_lines,
        to_pos,
        max_errors,
        0,
        true,
        &mut Vec::new(),
        0,
    )
}

#[allow(clippy::too_many_arguments)]
fn apply_hunk_inner(
    lines: &[JsString],
    hunk_lines: &[JsString],
    mut to_pos: f64,
    max_errors: f64,
    mut hunk_lines_i: usize,
    mut last_context_line_matched: bool,
    patched_lines: &mut Vec<JsString>,
    mut patched_lines_length: usize,
) -> Option<HunkApplication> {
    let mut n_consecutive_old_context_lines = 0usize;
    let mut next_context_line_must_match = false;
    while hunk_lines_i < hunk_lines.len() {
        let hunk_line = &hunk_lines[hunk_lines_i];
        let operation = if hunk_line.is_empty() {
            b' ' as u16
        } else {
            hunk_line.first_unit().unwrap_or(0x20)
        };
        let content = if hunk_line.is_empty() {
            hunk_line.clone()
        } else {
            hunk_line.slice(1, hunk_line.len())
        };

        if operation == b'-' as u16 {
            if line_value(lines, to_pos) == JsValue::Str(content.clone()) {
                to_pos += 1.0;
                n_consecutive_old_context_lines = 0;
            } else {
                if max_errors == 0.0 || line_is_null(lines, to_pos) {
                    return None;
                }
                set_at(patched_lines, patched_lines_length, line_at(lines, to_pos));
                return apply_hunk_inner(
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

        if operation == b'+' as u16 {
            if !last_context_line_matched {
                return None;
            }
            set_at(patched_lines, patched_lines_length, content.clone());
            patched_lines_length += 1;
            n_consecutive_old_context_lines = 0;
            next_context_line_must_match = true;
        }

        if operation == b' ' as u16 {
            n_consecutive_old_context_lines += 1;
            set_at(patched_lines, patched_lines_length, line_at(lines, to_pos));
            if line_value(lines, to_pos) == JsValue::Str(content.clone()) {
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
                // The first two options are of course only possible if the line from lines
                // is non-null - i.e. only option 3 is possible if we've overrun the end of
                // the old file.
                if !line_is_null(lines, to_pos) {
                    let mut attempt = patched_lines.clone();
                    if let Some(result) = apply_hunk_inner(
                        lines,
                        hunk_lines,
                        to_pos + 1.0,
                        max_errors - 1.0,
                        hunk_lines_i + 1,
                        false,
                        &mut attempt,
                        patched_lines_length + 1,
                    ) {
                        return Some(result);
                    }
                    let mut attempt = patched_lines.clone();
                    if let Some(result) = apply_hunk_inner(
                        lines,
                        hunk_lines,
                        to_pos + 1.0,
                        max_errors - 1.0,
                        hunk_lines_i,
                        false,
                        &mut attempt,
                        patched_lines_length + 1,
                    ) {
                        return Some(result);
                    }
                }
                let mut attempt = patched_lines.clone();
                return apply_hunk_inner(
                    lines,
                    hunk_lines,
                    to_pos,
                    max_errors - 1.0,
                    hunk_lines_i + 1,
                    false,
                    &mut attempt,
                    patched_lines_length,
                );
            }
        }

        hunk_lines_i += 1;
    }

    // Before returning, trim any unmodified context lines off the end of
    // patched_lines and reduce to_pos (and thus oldLineLastI) accordingly. This allows
    // later hunks to be applied to a region that starts in this hunk's trailing
    // context.
    patched_lines_length -= n_consecutive_old_context_lines;
    to_pos -= n_consecutive_old_context_lines as f64;
    patched_lines.truncate(patched_lines_length);
    Some(HunkApplication {
        patched_lines: patched_lines.clone(),
        old_line_last_i: to_pos - 1.0,
    })
}

/// `array[index] = value`: assigns the element, growing the array when the index is
/// past its end (as JavaScript does; failed search branches leave elements behind that
/// the next attempt overwrites).
fn set_at(array: &mut Vec<JsString>, index: usize, value: JsString) {
    if index < array.len() {
        array[index] = value;
    } else {
        array.push(value);
    }
}

/// Iterator that traverses in the range of [min, max], stepping by distance from a
/// given start position. I.e. for [0, 4], with start of 2, this will iterate 2, 3, 1,
/// 4, 0.
struct DistanceIterator {
    want_forward: bool,
    backward_exhausted: bool,
    forward_exhausted: bool,
    local_offset: f64,
    start: f64,
    min_line: f64,
    max_line: f64,
}

impl DistanceIterator {
    fn new(start: f64, min_line: f64, max_line: f64) -> Self {
        DistanceIterator {
            want_forward: true,
            backward_exhausted: false,
            forward_exhausted: false,
            local_offset: 1.0,
            start,
            min_line,
            max_line,
        }
    }

    fn next(&mut self) -> Option<f64> {
        if self.want_forward && !self.forward_exhausted {
            if self.backward_exhausted {
                self.local_offset += 1.0;
            } else {
                self.want_forward = false;
            }

            // Check if trying to fit beyond text length, and if not, check it fits
            // after offset location (or desired location on first iteration)
            if self.start + self.local_offset <= self.max_line {
                return Some(self.start + self.local_offset);
            }

            self.forward_exhausted = true;
        }

        if !self.backward_exhausted {
            if !self.forward_exhausted {
                self.want_forward = true;
            }

            // Check if trying to fit before text beginning, and if not, check it fits
            // before offset location
            if self.min_line <= self.start - self.local_offset {
                let result = self.start - self.local_offset;
                self.local_offset += 1.0;
                return Some(result);
            }

            self.backward_exhausted = true;
            return self.next();
        }

        // We tried to fit hunk before text beginning and beyond text length, then
        // hunk can't fit on the text. Return undefined
        None
    }
}

/// Returns true if the string consistently uses Windows line endings.
pub fn has_only_win_line_endings(s: &JsString) -> bool {
    if !s.contains(&JsString::from("\r\n")) {
        return false;
    }
    if s.starts_with(&JsString::from("\n")) {
        return false;
    }
    // !string.match(/[^\r]\n/): no \n that is not preceded by a \r.
    let units = s.as_units();
    for i in 1..units.len() {
        if units[i] == 0x0A && units[i - 1] != 0x0D {
            return false;
        }
    }
    true
}

/// Returns true if the string consistently uses Unix line endings.
pub fn has_only_unix_line_endings(s: &JsString) -> bool {
    !s.contains(&JsString::from("\r\n")) && s.contains(&JsString::from("\n"))
}

/// `isUnix(patch)`: true when the patch consistently uses Unix line endings (or only
/// involves one line and has no line endings).
fn is_unix_patch(patch: Patch) -> bool {
    is_unix(&[patch])
}

/// `isWin(patch)`: true when the patch uses Windows line endings and only Windows line
/// endings.
fn is_win_patch(patch: Patch) -> bool {
    is_win(&[patch])
}

/// The result of one `applyPatches` step, as the command collects them.
#[derive(Clone, Debug)]
pub struct PatchedFile {
    pub old_file_name: Option<JsString>,
    pub new_file_name: Option<JsString>,
    /// The patched content, or `false` when the patch did not apply.
    pub content: Option<JsString>,
}

/// The outcome of applying a whole multi-file patch.
#[derive(Clone, Debug, Default)]
pub struct ApplyPatchesOutcome {
    pub results: Vec<PatchedFile>,
    /// The error that stopped the process, if there was one.
    pub error: Option<JsError>,
}

/// Applies one or more patches to the contents the caller provides.
///
/// `patch` may be either an array of structured patch objects, or a string
/// representing a patch in unified diff format (which may patch one or more files).
///
/// For each patch index, the file named by `load` is loaded (an `Err` terminates
/// further patch execution), the patch is applied to it, and the result is reported
/// (which may also terminate the process).
pub fn apply_patches<F, L>(
    patch: &PatchInput,
    options: &ApplyPatchOptions,
    load: &mut F,
) -> Result<ApplyPatchesOutcome, JsError>
where
    L: Into<JsString>,
    F: FnMut(&Patch) -> Result<L, JsError>,
{
    let patches: Vec<Patch> = match patch {
        PatchInput::Text(text) => parse_patch(text)?,
        PatchInput::Patch(patch) => vec![(*patch).clone()],
        PatchInput::Patches(patches) => patches.to_vec(),
    };
    let mut outcome = ApplyPatchesOutcome::default();
    for index in &patches {
        let data = match load(index) {
            Ok(data) => data,
            Err(error) => {
                outcome.error = Some(error);
                return Ok(outcome);
            }
        };
        let data: JsString = data.into();
        let updated_content = apply_patch(&data, &PatchInput::Patch(index), options)?;
        outcome.results.push(PatchedFile {
            old_file_name: index.old_file_name.clone(),
            new_file_name: index.new_file_name.clone(),
            content: updated_content,
        });
    }
    Ok(outcome)
}
