// Copyright (c) 2009-2015, Kevin Decker <kpdecker@gmail.com>
// All rights reserved. BSD-3-Clause; see ./LICENSE.
//
//! Creates structured patches and unified diff text, and formats structured patches
//! back to unified diff text.

use super::{Header, Hunk, Patch, PatchKey};
use crate::diff::line::diff_lines;
use crate::diff::Options;
use crate::js::{js_min, number_to_string, to_number, utf8_encode, JsError, JsString, JsValue};

/// How a unified diff patch's headers are emitted.
#[derive(Clone, Copy, Debug)]
pub struct HeaderOptions {
    pub include_index: bool,
    pub include_underline: bool,
    pub include_file_headers: bool,
}

/// `INCLUDE_HEADERS`.
pub const INCLUDE_HEADERS: HeaderOptions = HeaderOptions {
    include_index: true,
    include_underline: true,
    include_file_headers: true,
};

/// `FILE_HEADERS_ONLY`.
pub const FILE_HEADERS_ONLY: HeaderOptions = HeaderOptions {
    include_index: false,
    include_underline: false,
    include_file_headers: true,
};

/// `OMIT_HEADERS`.
pub const OMIT_HEADERS: HeaderOptions = HeaderOptions {
    include_index: false,
    include_underline: false,
    include_file_headers: false,
};

/// Returns true if the filename contains characters that require C-style quoting (as
/// used by Git and GNU diffutils in diff output).
fn needs_quoting(s: &JsString) -> bool {
    s.as_units()
        .iter()
        .any(|&unit| !(0x20..=0x7e).contains(&unit) || unit == 0x22 || unit == 0x5C)
}

/// C-style quotes a filename, encoding special characters as escape sequences and
/// non-ASCII bytes as octal escapes. This is the inverse of `parse_quoted_file_name`
/// in `parse`.
///
/// Non-ASCII bytes are encoded as UTF-8 before being emitted as octal escapes. This
/// matches the behaviour of both Git and GNU diffutils, which always emit UTF-8 octal
/// escapes regardless of the underlying filesystem encoding (e.g. Git for Windows
/// converts from NTFS's UTF-16 to UTF-8 internally).
///
/// If the filename doesn't need quoting, returns it as-is.
fn quote_file_name_if_needed(s: &JsString) -> JsString {
    if !needs_quoting(s) {
        return s.clone();
    }

    let mut result = JsString::from("\"");
    let bytes = utf8_encode(s);
    for b in bytes {
        // See https://en.wikipedia.org/wiki/Escape_sequences_in_C#Escape_sequences
        match b {
            0x07 => result.push(&JsString::from("\\a")),
            0x08 => result.push(&JsString::from("\\b")),
            0x09 => result.push(&JsString::from("\\t")),
            0x0A => result.push(&JsString::from("\\n")),
            0x0B => result.push(&JsString::from("\\v")),
            0x0C => result.push(&JsString::from("\\f")),
            0x0D => result.push(&JsString::from("\\r")),
            0x22 => result.push(&JsString::from("\\\"")),
            0x5C => result.push(&JsString::from("\\\\")),
            0x20..=0x7E => {
                // Just a printable ASCII character that is neither a double quote nor a
                // backslash; no need to escape it.
                result.push_unit(b as u16);
            }
            _ => {
                // Either part of a non-ASCII character or a control character without a
                // special escape sequence; needs escaping as a 3-digit octal escape.
                let octal = format!("\\{:03o}", b);
                result.push(&JsString::from(octal));
            }
        }
    }
    result.push(&JsString::from("\""));
    result
}

/// The options of the patch creation functions: the line diff options they pass on,
/// `context`, and how the headers are emitted.
#[derive(Clone, Copy, Debug)]
pub struct CreatePatchOptions<'a> {
    /// The options the caller passed, which the line diff reads.
    pub diff_options: Options<'a>,
    /// How many lines of context should be included. `None` is an absent `context`
    /// member, which defaults to 4.
    pub context: Option<&'a JsValue>,
    /// How the headers are emitted; `None` is `INCLUDE_HEADERS`.
    pub header_options: Option<HeaderOptions>,
}

impl<'a> CreatePatchOptions<'a> {
    /// `context`, with the default of 4 applied.
    pub fn context(&self) -> f64 {
        match self.context {
            Some(value) if !matches!(value, JsValue::Undefined) => to_number(value),
            _ => 4.0,
        }
    }
}

/// Returns an object with an array of hunk objects.
///
/// This method is similar to `create_two_files_patch`, but returns a data structure
/// suitable for further processing.
///
/// `None` is the `undefined` the original returns when the line diff gives up on
/// `maxEditLength`.
pub fn structured_patch(
    old_file_name: Option<&JsString>,
    new_file_name: Option<&JsString>,
    old_str: &JsString,
    new_str: &JsString,
    old_header: Header,
    new_header: Header,
    options: &CreatePatchOptions,
) -> Result<Option<Patch>, JsError> {
    if options.diff_options.truthy("newlineIsToken") {
        return Err(JsError::error(
            "newlineIsToken may not be used with patch-generation functions, only with diffing functions",
        ));
    }
    let context = options.context();
    let diff = match diff_lines(old_str, new_str, &options.diff_options)? {
        Some(diff) => diff,
        None => return Ok(None),
    };

    // STEP 1: Build up the patch with no "\ No newline at end of file" lines and with
    //         the arrays of lines containing trailing newline characters. We'll tidy up
    //         later...
    //
    // `diff.push({value: '', lines: []})`: append an empty value to make cleanup
    // easier. Its `lines` is `[]`, which is falsy, so it is read as one empty line.
    let mut diff: Vec<LineEntry> = diff
        .into_iter()
        .map(|change| LineEntry {
            added: change.added,
            removed: change.removed,
            value: change.value,
            lines: None,
        })
        .collect();
    diff.push(LineEntry {
        added: false,
        removed: false,
        value: JsString::new(),
        lines: Some(Vec::new()),
    });

    let mut hunks: Vec<Hunk> = Vec::new();
    let mut old_range_start = 0f64;
    let mut new_range_start = 0f64;
    let mut cur_range: Vec<JsString> = Vec::new();
    let mut old_line = 1f64;
    let mut new_line = 1f64;
    for i in 0..diff.len() {
        // `current.lines || splitLines(current.value)`, then `current.lines = lines`.
        let (added, removed, lines): (bool, bool, Vec<JsString>) = {
            let current = &mut diff[i];
            // `current.lines || splitLines(current.value)`: an array, however empty, is
            // truthy in JavaScript.
            let lines: Vec<JsString> = match &current.lines {
                Some(lines) => lines.clone(),
                None => split_lines(&current.value),
            };
            current.lines = Some(lines.clone());
            (current.added, current.removed, lines)
        };

        if added || removed {
            // If we have previous context, start with that
            if !number_is_truthy(old_range_start) {
                old_range_start = old_line;
                new_range_start = new_line;

                if i > 0 {
                    let prev = &diff[i - 1];
                    let prev_lines = prev.lines.clone().expect("the previous entry's lines");
                    cur_range = if context > 0.0 {
                        context_lines(&slice_from_end(&prev_lines, -context))
                    } else {
                        Vec::new()
                    };
                    old_range_start -= cur_range.len() as f64;
                    new_range_start -= cur_range.len() as f64;
                }
            }

            // Output our changes
            for line in &lines {
                let mut prefixed = JsString::from(if added { "+" } else { "-" });
                prefixed.push(line);
                cur_range.push(prefixed);
            }

            // Track the updated file position
            if added {
                new_line += lines.len() as f64;
            } else {
                old_line += lines.len() as f64;
            }
        } else {
            // Identical context lines. Track line changes
            if number_is_truthy(old_range_start) {
                // Close out any changes that have been output (or join overlapping)
                if (lines.len() as f64) <= context * 2.0 && i + 2 < diff.len() {
                    // Overlapping
                    cur_range.extend(context_lines(&lines));
                } else {
                    // end the range and output
                    let context_size = js_min(lines.len() as f64, context);
                    cur_range.extend(context_lines(&slice_from_start(&lines, 0.0, context_size)));

                    hunks.push(Hunk::new(
                        old_range_start,
                        old_line - old_range_start + context_size,
                        new_range_start,
                        new_line - new_range_start + context_size,
                        cur_range.clone(),
                    ));

                    old_range_start = 0.0;
                    new_range_start = 0.0;
                    cur_range = Vec::new();
                }
            }
            old_line += lines.len() as f64;
            new_line += lines.len() as f64;
        }
    }

    // Step 2: eliminate the trailing `\n` from each line of each hunk, and, where
    //         needed, add "\ No newline at end of file".
    for hunk in &mut hunks {
        let mut i = 0;
        while i < hunk.lines.len() {
            if hunk.lines[i].ends_with(&JsString::from("\n")) {
                hunk.lines[i] = hunk.lines[i].slice(0, hunk.lines[i].len() - 1);
            } else {
                hunk.lines
                    .insert(i + 1, JsString::from("\\ No newline at end of file"));
                i += 1; // Skip the line we just added, then continue iterating
            }
            i += 1;
        }
    }

    let mut patch = Patch::new();
    patch.old_file_name = old_file_name.cloned();
    patch.new_file_name = new_file_name.cloned();
    patch.old_header = old_header;
    patch.new_header = new_header;
    patch.hunks = hunks;
    patch.order = vec![
        PatchKey::OldFileName,
        PatchKey::NewFileName,
        PatchKey::OldHeader,
        PatchKey::NewHeader,
        PatchKey::Hunks,
    ];
    Ok(Some(patch))
}

/// One entry of the line diff while the patch is being built: the lines it covers,
/// which `structuredPatch` computes and remembers for the entries around it.
struct LineEntry {
    added: bool,
    removed: bool,
    value: JsString,
    lines: Option<Vec<JsString>>,
}

/// JavaScript's truthiness for a number, as `if (!oldRangeStart)` applies it.
fn number_is_truthy(value: f64) -> bool {
    value != 0.0 && !value.is_nan()
}

/// `lines.map(entry => ' ' + entry)`.
fn context_lines(lines: &[JsString]) -> Vec<JsString> {
    lines
        .iter()
        .map(|line| {
            let mut prefixed = JsString::from(" ");
            prefixed.push(line);
            prefixed
        })
        .collect()
}

/// `lines.slice(-context)`: the last `context` lines, as `Array.prototype.slice`
/// converts its arguments.
fn slice_from_end(lines: &[JsString], start: f64) -> Vec<JsString> {
    slice_range(lines, start, lines.len() as f64)
}

/// `lines.slice(0, end)`.
fn slice_from_start(lines: &[JsString], start: f64, end: f64) -> Vec<JsString> {
    slice_range(lines, start, end)
}

/// `Array.prototype.slice` on the two arguments, converting them as JavaScript does
/// and clamping into range.
fn slice_range(lines: &[JsString], start: f64, end: f64) -> Vec<JsString> {
    let len = lines.len();
    let from = slice_index(start, len);
    let to = slice_index(end, len);
    if from >= to {
        return Vec::new();
    }
    lines[from..to].to_vec()
}

/// The index `slice` starts at for one argument: NaN and -0 become 0, the value is
/// truncated toward zero before negatives count from the end, and out-of-range values
/// clamp.
fn slice_index(value: f64, len: usize) -> usize {
    // `ToIntegerOrInfinity`: NaN becomes 0, fractions truncate toward zero.
    let integer = if value.is_nan() { 0.0 } else { value.trunc() };
    let len = len as f64;
    if integer.is_infinite() {
        return if integer > 0.0 { len as usize } else { 0 };
    }
    // -0 is not negative, so a value between -1 and 0 selects from the start.
    let index = if integer < 0.0 {
        len + integer
    } else {
        integer
    };
    if index <= 0.0 {
        0
    } else {
        index.min(len) as usize
    }
}

/// Split `text` into an array of lines, including the trailing newline character
/// (where present).
fn split_lines(text: &JsString) -> Vec<JsString> {
    let parts = text.split_on_char(0x0A);
    let mut result: Vec<JsString> = parts
        .into_iter()
        .map(|line| {
            let mut with_newline = line;
            with_newline.push(&JsString::from("\n"));
            with_newline
        })
        .collect();
    if text.ends_with(&JsString::from("\n")) {
        result.pop();
    } else {
        let last = result.pop().expect("splitting gives at least one part");
        result.push(last.slice(0, last.len().saturating_sub(1)));
    }
    result
}

/// Creates a unified diff patch by first computing a diff with `diffLines` and then
/// serializing it to unified diff format.
///
/// `None` is the `undefined` the original returns when the line diff gives up on
/// `maxEditLength`.
pub fn create_two_files_patch(
    old_file_name: Option<&JsString>,
    new_file_name: Option<&JsString>,
    old_str: &JsString,
    new_str: &JsString,
    old_header: Header,
    new_header: Header,
    options: &CreatePatchOptions,
) -> Result<Option<JsString>, JsError> {
    let patch_obj = structured_patch(
        old_file_name,
        new_file_name,
        old_str,
        new_str,
        old_header,
        new_header,
        options,
    )?;
    match patch_obj {
        Some(patch_obj) => Ok(Some(format_patch(
            &PatchOrPatches::Patch(&patch_obj),
            options.header_options,
        )?)),
        None => Ok(None),
    }
}

/// Creates a unified diff patch.
///
/// Just like `create_two_files_patch`, but with oldFileName being equal to
/// newFileName.
pub fn create_patch(
    file_name: Option<&JsString>,
    old_str: &JsString,
    new_str: &JsString,
    old_header: Header,
    new_header: Header,
    options: &CreatePatchOptions,
) -> Result<Option<JsString>, JsError> {
    create_two_files_patch(
        file_name, file_name, old_str, new_str, old_header, new_header, options,
    )
}

/// Creates a unified diff patch.
///
/// `patch` is either a single structured patch object (as returned by
/// `structured_patch`) or an array of them (as returned by `parse_patch`).
/// `header_options` behaves the same as the `headerOptions` option of
/// `create_two_files_patch`. Ignored for patches where `isGit` is `true`.
///
/// When a patch has `isGit: true`, the output is changed to more closely match Git's
/// output: it emits a `diff --git` header, emits Git extended headers as appropriate
/// based on properties like `isRename`, `isCreate`, `newMode`, etc, and will omit
/// `---`/`+++` file headers for patches with no hunks (e.g. renames without content
/// changes).
pub fn format_patch(
    patch: &PatchOrPatches,
    header_options: Option<HeaderOptions>,
) -> Result<JsString, JsError> {
    let header_options = header_options.unwrap_or(INCLUDE_HEADERS);
    if let PatchOrPatches::Patches(patches) = patch {
        if patches.len() > 1
            && !header_options.include_file_headers
            && !patches.iter().all(|p| p.is_git.unwrap_or(false))
        {
            return Err(JsError::error(
                "Cannot omit file headers on a multi-file patch. \
                 (The result would be unparseable; how would a tool trying to apply \
                 the patch know which changes are to which file?)",
            ));
        }
        let mut out = JsString::new();
        for (i, p) in patches.iter().enumerate() {
            if i > 0 {
                out.push(&JsString::from("\n"));
            }
            out.push(&format_patch(
                &PatchOrPatches::Patch(p),
                Some(header_options),
            )?);
        }
        return Ok(out);
    }
    let patch = match patch {
        PatchOrPatches::Patch(patch) => patch,
        PatchOrPatches::Patches(_) => unreachable!("handled above"),
    };

    let mut ret: Vec<JsString> = Vec::new();

    // Git patches have a fixed header format (diff --git, extended headers, and
    // ---/+++ when hunks are present), so headerOptions is ignored.
    let header_options = if patch.is_git.unwrap_or(false) {
        INCLUDE_HEADERS
    } else {
        header_options
    };
    if patch.is_git.unwrap_or(false) {
        // Emit Git-style diff --git header and extended headers.
        // Git never puts /dev/null in the "diff --git" line; for file
        // creations/deletions it uses the real filename on both sides.
        let old_file_name = match &patch.old_file_name {
            Some(name) if name.is_truthy() => name.clone(),
            _ => {
                return Err(JsError::error(
                    "oldFileName must be specified for Git patches",
                ));
            }
        };
        let new_file_name = match &patch.new_file_name {
            Some(name) if name.is_truthy() => name.clone(),
            _ => {
                return Err(JsError::error(
                    "newFileName must be specified for Git patches",
                ));
            }
        };
        let mut git_old_name = old_file_name;
        let mut git_new_name = new_file_name;
        if patch.is_create.unwrap_or(false) && git_old_name == "/dev/null" {
            git_old_name = replace_prefix(&git_new_name, "b/", "a/");
        } else if patch.is_delete.unwrap_or(false) && git_new_name == "/dev/null" {
            git_new_name = replace_prefix(&git_old_name, "a/", "b/");
        }
        ret.push(concat_str(&[
            &JsString::from("diff --git "),
            &quote_file_name_if_needed(&git_old_name),
            &JsString::from(" "),
            &quote_file_name_if_needed(&git_new_name),
        ]));
        if patch.is_delete.unwrap_or(false) {
            let mode = patch.old_mode.clone().unwrap_or(JsString::from("100644"));
            ret.push(concat_str(&[&JsString::from("deleted file mode "), &mode]));
        }
        if patch.is_create.unwrap_or(false) {
            let mode = patch.new_mode.clone().unwrap_or(JsString::from("100644"));
            ret.push(concat_str(&[&JsString::from("new file mode "), &mode]));
        }
        if let (Some(old_mode), Some(new_mode)) = (&patch.old_mode, &patch.new_mode) {
            if !patch.is_delete.unwrap_or(false) && !patch.is_create.unwrap_or(false) {
                ret.push(concat_str(&[&JsString::from("old mode "), old_mode]));
                ret.push(concat_str(&[&JsString::from("new mode "), new_mode]));
            }
        }
        if patch.is_rename.unwrap_or(false) {
            let old = replace_start(&patch.old_file_name.clone().unwrap_or_default(), "a/", "");
            let new = replace_start(&patch.new_file_name.clone().unwrap_or_default(), "b/", "");
            ret.push(concat_str(&[
                &JsString::from("rename from "),
                &quote_file_name_if_needed(&old),
            ]));
            ret.push(concat_str(&[
                &JsString::from("rename to "),
                &quote_file_name_if_needed(&new),
            ]));
        }
        if patch.is_copy.unwrap_or(false) {
            let old = replace_start(&patch.old_file_name.clone().unwrap_or_default(), "a/", "");
            let new = replace_start(&patch.new_file_name.clone().unwrap_or_default(), "b/", "");
            ret.push(concat_str(&[
                &JsString::from("copy from "),
                &quote_file_name_if_needed(&old),
            ]));
            ret.push(concat_str(&[
                &JsString::from("copy to "),
                &quote_file_name_if_needed(&new),
            ]));
        }
    } else {
        if header_options.include_index
            && patch.old_file_name == patch.new_file_name
            && patch.old_file_name.is_some()
        {
            ret.push(concat_str(&[
                &JsString::from("Index: "),
                &patch.old_file_name.clone().expect("checked to be present"),
            ]));
        }
        if header_options.include_underline {
            ret.push(JsString::from(
                "===================================================================",
            ));
        }
    }

    // Emit --- / +++ file headers. For Git patches with no hunks (e.g. pure renames,
    // mode-only changes), Git omits these, so we do too.
    let has_hunks = !patch.hunks.is_empty();
    if header_options.include_file_headers
        && patch.old_file_name.is_some()
        && patch.new_file_name.is_some()
        && (!patch.is_git.unwrap_or(false) || has_hunks)
    {
        let mut old = JsString::from("--- ");
        old.push(&quote_file_name_if_needed(
            &patch.old_file_name.clone().expect("checked to be present"),
        ));
        if patch.old_header.is_truthy() {
            if let Header::Text(old_header) = &patch.old_header {
                old.push(&JsString::from("\t"));
                old.push(old_header);
            }
        }
        ret.push(old);

        let mut new = JsString::from("+++ ");
        new.push(&quote_file_name_if_needed(
            &patch.new_file_name.clone().expect("checked to be present"),
        ));
        if patch.new_header.is_truthy() {
            if let Header::Text(new_header) = &patch.new_header {
                new.push(&JsString::from("\t"));
                new.push(new_header);
            }
        }
        ret.push(new);
    }

    for hunk in &patch.hunks {
        // Unified Diff Format quirk: If the chunk size is 0,
        // the first number is one lower than one would expect.
        // https://www.artima.com/weblogs/viewpost.jsp?thread=164293
        let old_start = if hunk.old_lines == 0.0 {
            hunk.old_start - 1.0
        } else {
            hunk.old_start
        };
        let new_start = if hunk.new_lines == 0.0 {
            hunk.new_start - 1.0
        } else {
            hunk.new_start
        };
        let mut header = JsString::from("@@ -");
        header.push(&number_to_string(old_start));
        header.push(&JsString::from(","));
        header.push(&number_to_string(hunk.old_lines));
        header.push(&JsString::from(" +"));
        header.push(&number_to_string(new_start));
        header.push(&JsString::from(","));
        header.push(&number_to_string(hunk.new_lines));
        header.push(&JsString::from(" @@"));
        ret.push(header);
        for line in &hunk.lines {
            ret.push(line.clone());
        }
    }

    let mut out = JsString::new();
    for (i, line) in ret.iter().enumerate() {
        if i > 0 {
            out.push(&JsString::from("\n"));
        }
        out.push(line);
    }
    out.push(&JsString::from("\n"));
    Ok(out)
}

/// A structured patch, or an array of them.
pub enum PatchOrPatches<'a> {
    Patch(&'a Patch),
    Patches(&'a [Patch]),
}

/// `s.replace(/^a\//, '')`.
fn replace_start(s: &JsString, from: &str, to: &str) -> JsString {
    if s.starts_with(&JsString::from(from)) {
        let mut out = JsString::from(to);
        out.push(&s.slice(from.len(), s.len()));
        out
    } else {
        s.clone()
    }
}

/// `s.replace(/^b\//, 'a/')` and its variants.
pub fn replace_prefix(s: &JsString, from: &str, to: &str) -> JsString {
    replace_start(s, from, to)
}

fn concat_str(parts: &[&JsString]) -> JsString {
    let mut out = JsString::new();
    for part in parts {
        out.push(part);
    }
    out
}
