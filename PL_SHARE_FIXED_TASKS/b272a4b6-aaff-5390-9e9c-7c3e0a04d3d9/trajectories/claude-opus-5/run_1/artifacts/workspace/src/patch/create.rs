// Copyright (c) 2009-2015, Kevin Decker <kpdecker@gmail.com>
// All rights reserved. BSD-3-Clause; see LICENSE.

//! Creating structured patches and formatting them as unified diff text.

use super::{Hunk, Member, Patch, PatchKey};
use crate::diff::base::Change;
use crate::diff::line::diff_lines;
use crate::js::error::{JsError, JsResult};
use crate::js::number::{math_min, number_to_string, to_integer_or_infinity};
use crate::js::string::JsStr;
use crate::js::value::Value;
use crate::options::Options;

/// Returns true if the filename contains characters that require C-style quoting (as used by Git
/// and GNU diffutils in diff output).
fn needs_quoting(text: &JsStr) -> bool {
    text.units()
        .iter()
        .any(|&unit| !(0x20..=0x7e).contains(&unit) || unit == 0x22 || unit == 0x5c)
}

/// C-style quotes a filename, encoding special characters as escape sequences and non-ASCII bytes
/// as octal escapes. This is the inverse of `parseQuotedFileName` in `parse`.
///
/// Non-ASCII bytes are encoded as UTF-8 before being emitted as octal escapes. This matches the
/// behaviour of both Git and GNU diffutils, which always emit UTF-8 octal escapes regardless of
/// the underlying filesystem encoding.
///
/// If the filename doesn't need quoting, returns it as-is.
fn quote_file_name_if_needed(text: &JsStr) -> JsStr {
    if !needs_quoting(text) {
        return text.clone();
    }

    let mut result = JsStr::from("\"");
    // See https://en.wikipedia.org/wiki/Escape_sequences_in_C#Escape_sequences
    for byte in text.to_utf8() {
        match byte {
            0x07 => result.push_str("\\a"),
            0x08 => result.push_str("\\b"),
            0x09 => result.push_str("\\t"),
            0x0a => result.push_str("\\n"),
            0x0b => result.push_str("\\v"),
            0x0c => result.push_str("\\f"),
            0x0d => result.push_str("\\r"),
            0x22 => result.push_str("\\\""),
            0x5c => result.push_str("\\\\"),
            // Just a printable ASCII character that is neither a double quote nor a backslash; no
            // need to escape it.
            0x20..=0x7e => result.push_unit(u16::from(byte)),
            // Either part of a non-ASCII character or a control character without a special
            // escape sequence; needs escaping as a 3-digit octal escape
            byte => result.push_str(&format!("\\{byte:03o}")),
        }
    }
    result.push_str("\"");
    result
}

/// Which headers `formatPatch` writes.
#[derive(Debug, Clone, Copy)]
pub struct HeaderOptions {
    pub include_index: bool,
    pub include_underline: bool,
    pub include_file_headers: bool,
}

pub const INCLUDE_HEADERS: HeaderOptions = HeaderOptions {
    include_index: true,
    include_underline: true,
    include_file_headers: true,
};
pub const FILE_HEADERS_ONLY: HeaderOptions = HeaderOptions {
    include_index: false,
    include_underline: false,
    include_file_headers: true,
};
pub const OMIT_HEADERS: HeaderOptions = HeaderOptions {
    include_index: false,
    include_underline: false,
    include_file_headers: false,
};

/// The header options an option value stands for; a falsy value means all headers, as
/// `formatPatch` defaults them.
pub fn header_options_from_value(value: &Value) -> HeaderOptions {
    match value.as_object() {
        Some(object) if value.is_truthy() => HeaderOptions {
            include_index: object.get("includeIndex").is_truthy(),
            include_underline: object.get("includeUnderline").is_truthy(),
            include_file_headers: object.get("includeFileHeaders").is_truthy(),
        },
        _ => INCLUDE_HEADERS,
    }
}

/// Returns an object with an array of hunk objects.
///
/// This method is similar to `createTwoFilesPatch`, but returns a data structure suitable for
/// further processing.
pub fn structured_patch(
    old_file_name: Option<&JsStr>,
    new_file_name: Option<&JsStr>,
    old_str: &JsStr,
    new_str: &JsStr,
    old_header: &Value,
    new_header: &Value,
    options: &mut Options,
) -> JsResult<Option<Patch>> {
    if options.get("context").is_undefined() {
        options.set("context", Value::Number(4.0));
    }
    let context = options.number("context")?;

    if options.truthy("newlineIsToken") {
        return Err(JsError::error(
            "newlineIsToken may not be used with patch-generation functions, only with diffing functions",
        ));
    }

    let diff = diff_lines(old_str, new_str, options)?;
    Ok(diff_lines_result_to_patch(
        diff,
        context,
        old_file_name,
        new_file_name,
        old_header,
        new_header,
    ))
}

fn member_from_value(value: &Value) -> Member {
    match value {
        Value::String(text) => Member::Str(text.clone()),
        Value::Null => Member::Null,
        _ => Member::Undefined,
    }
}

fn context_lines(lines: &[JsStr]) -> Vec<JsStr> {
    lines
        .iter()
        .map(|line| JsStr::from(" ").concat(line))
        .collect()
}

/// `lines.slice(start)`.
fn slice_from(lines: &[JsStr], start: f64) -> &[JsStr] {
    let length = lines.len() as f64;
    let relative = to_integer_or_infinity(start);
    let begin = if relative < 0.0 {
        (length + relative).max(0.0)
    } else {
        relative.min(length)
    };
    &lines[begin as usize..]
}

/// `lines.slice(0, end)`.
fn slice_to(lines: &[JsStr], end: f64) -> &[JsStr] {
    let length = lines.len() as f64;
    let relative = to_integer_or_infinity(end);
    let stop = if relative < 0.0 {
        (length + relative).max(0.0)
    } else {
        relative.min(length)
    };
    &lines[..stop as usize]
}

fn diff_lines_result_to_patch(
    diff: Option<Vec<Change<JsStr>>>,
    context: f64,
    old_file_name: Option<&JsStr>,
    new_file_name: Option<&JsStr>,
    old_header: &Value,
    new_header: &Value,
) -> Option<Patch> {
    // STEP 1: Build up the patch with no "\ No newline at end of file" lines and with the arrays
    //         of lines containing trailing newline characters. We'll tidy up later...
    let diff = diff?;

    // Append an empty value to make cleanup easier
    let mut entries: Vec<(bool, bool, Vec<JsStr>)> = diff
        .iter()
        .map(|change| (change.added, change.removed, split_lines(&change.value)))
        .collect();
    entries.push((false, false, Vec::new()));

    let mut hunks: Vec<Hunk> = Vec::new();
    let mut old_range_start = 0.0f64;
    let mut new_range_start = 0.0f64;
    let mut cur_range: Vec<JsStr> = Vec::new();
    let mut old_line = 1.0f64;
    let mut new_line = 1.0f64;
    for i in 0..entries.len() {
        let (added, removed, ref lines) = entries[i];
        let line_count = lines.len() as f64;

        if added || removed {
            // If we have previous context, start with that
            if old_range_start == 0.0 {
                old_range_start = old_line;
                new_range_start = new_line;

                if i > 0 {
                    let previous_lines = &entries[i - 1].2;
                    cur_range = if context > 0.0 {
                        context_lines(slice_from(previous_lines, -context))
                    } else {
                        Vec::new()
                    };
                    old_range_start -= cur_range.len() as f64;
                    new_range_start -= cur_range.len() as f64;
                }
            }

            // Output our changes
            for line in lines {
                cur_range.push(JsStr::from(if added { "+" } else { "-" }).concat(line));
            }

            // Track the updated file position
            if added {
                new_line += line_count;
            } else {
                old_line += line_count;
            }
        } else {
            // Identical context lines. Track line changes
            if old_range_start != 0.0 {
                // Close out any changes that have been output (or join overlapping)
                if line_count <= context * 2.0 && i + 2 < entries.len() {
                    // Overlapping
                    for line in context_lines(lines) {
                        cur_range.push(line);
                    }
                } else {
                    // end the range and output
                    let context_size = math_min(line_count, context);
                    for line in context_lines(slice_to(lines, context_size)) {
                        cur_range.push(line);
                    }

                    hunks.push(Hunk::new(
                        old_range_start,
                        old_line - old_range_start + context_size,
                        new_range_start,
                        new_line - new_range_start + context_size,
                        std::mem::take(&mut cur_range),
                    ));

                    old_range_start = 0.0;
                    new_range_start = 0.0;
                }
            }
            old_line += line_count;
            new_line += line_count;
        }
    }

    // Step 2: eliminate the trailing `\n` from each line of each hunk, and, where needed, add
    //         "\ No newline at end of file".
    for hunk in &mut hunks {
        let mut i = 0;
        while i < hunk.lines.len() {
            if hunk.lines[i].ends_with_str("\n") {
                hunk.lines[i] = hunk.lines[i].without_last(1);
            } else {
                hunk.lines
                    .insert(i + 1, JsStr::from("\\ No newline at end of file"));
                i += 1; // Skip the line we just added, then continue iterating
            }
            i += 1;
        }
    }

    let mut patch = Patch::new();
    patch.set(
        PatchKey::OldFileName,
        old_file_name
            .map(|name| Member::Str(name.clone()))
            .unwrap_or(Member::Undefined),
    );
    patch.set(
        PatchKey::NewFileName,
        new_file_name
            .map(|name| Member::Str(name.clone()))
            .unwrap_or(Member::Undefined),
    );
    patch.set(PatchKey::OldHeader, member_from_value(old_header));
    patch.set(PatchKey::NewHeader, member_from_value(new_header));
    patch.set_hunks(hunks);
    Some(patch)
}

/// Formats a structured patch, or an array of them, as unified diff text.
///
/// When a patch has `isGit: true`, the output is changed to more closely match Git's output: it
/// emits a `diff --git` header, emits Git extended headers as appropriate based on properties like
/// `isRename`, `isCreate`, `newMode`, etc, and will omit `---`/`+++` file headers for patches with
/// no hunks (e.g. renames without content changes).
pub fn format_patches(patches: &[Patch], header_options: HeaderOptions) -> JsResult<JsStr> {
    if patches.len() > 1
        && !header_options.include_file_headers
        && !patches.iter().all(|patch| patch.truthy(PatchKey::IsGit))
    {
        return Err(JsError::error(
            "Cannot omit file headers on a multi-file patch. (The result would be unparseable; how would a tool trying to apply the patch know which changes are to which file?)",
        ));
    }
    let formatted: Vec<JsStr> = patches
        .iter()
        .map(|patch| format_patch(patch, header_options))
        .collect::<JsResult<Vec<JsStr>>>()?;
    Ok(join(&formatted, "\n"))
}

/// Formats one structured patch as unified diff text.
pub fn format_patch(patch: &Patch, header_options: HeaderOptions) -> JsResult<JsStr> {
    let mut header_options = header_options;
    let mut ret: Vec<JsStr> = Vec::new();

    // Git patches have a fixed header format (diff --git, extended headers, and ---/+++ when
    // hunks are present), so headerOptions is ignored.
    if patch.truthy(PatchKey::IsGit) {
        header_options = INCLUDE_HEADERS;
        // Emit Git-style diff --git header and extended headers. Git never puts /dev/null in the
        // "diff --git" line; for file creations/deletions it uses the real filename on both sides.
        if !patch.truthy(PatchKey::OldFileName) {
            return Err(JsError::error(
                "oldFileName must be specified for Git patches",
            ));
        }
        if !patch.truthy(PatchKey::NewFileName) {
            return Err(JsError::error(
                "newFileName must be specified for Git patches",
            ));
        }
        let old_name = patch
            .str(PatchKey::OldFileName)
            .cloned()
            .unwrap_or_default();
        let new_name = patch
            .str(PatchKey::NewFileName)
            .cloned()
            .unwrap_or_default();
        let mut git_old_name = old_name.clone();
        let mut git_new_name = new_name.clone();
        if patch.truthy(PatchKey::IsCreate) && git_old_name == "/dev/null" {
            git_old_name = replace_leading(&git_new_name, "b/", "a/");
        } else if patch.truthy(PatchKey::IsDelete) && git_new_name == "/dev/null" {
            git_new_name = replace_leading(&git_old_name, "a/", "b/");
        }
        ret.push(
            JsStr::from("diff --git ")
                .concat(&quote_file_name_if_needed(&git_old_name))
                .concat(&JsStr::from(" "))
                .concat(&quote_file_name_if_needed(&git_new_name)),
        );
        if patch.truthy(PatchKey::IsDelete) {
            ret.push(
                JsStr::from("deleted file mode ").concat(
                    &patch
                        .str(PatchKey::OldMode)
                        .cloned()
                        .unwrap_or_else(|| JsStr::from("100644")),
                ),
            );
        }
        if patch.truthy(PatchKey::IsCreate) {
            ret.push(
                JsStr::from("new file mode ").concat(
                    &patch
                        .str(PatchKey::NewMode)
                        .cloned()
                        .unwrap_or_else(|| JsStr::from("100644")),
                ),
            );
        }
        if patch.truthy(PatchKey::OldMode)
            && patch.truthy(PatchKey::NewMode)
            && !patch.truthy(PatchKey::IsDelete)
            && !patch.truthy(PatchKey::IsCreate)
        {
            ret.push(
                JsStr::from("old mode ")
                    .concat(patch.str(PatchKey::OldMode).unwrap_or(&JsStr::new())),
            );
            ret.push(
                JsStr::from("new mode ")
                    .concat(patch.str(PatchKey::NewMode).unwrap_or(&JsStr::new())),
            );
        }
        if patch.truthy(PatchKey::IsRename) {
            ret.push(
                JsStr::from("rename from ")
                    .concat(&quote_file_name_if_needed(&remove_leading(&old_name, "a/"))),
            );
            ret.push(
                JsStr::from("rename to ")
                    .concat(&quote_file_name_if_needed(&remove_leading(&new_name, "b/"))),
            );
        }
        if patch.truthy(PatchKey::IsCopy) {
            ret.push(
                JsStr::from("copy from ")
                    .concat(&quote_file_name_if_needed(&remove_leading(&old_name, "a/"))),
            );
            ret.push(
                JsStr::from("copy to ")
                    .concat(&quote_file_name_if_needed(&remove_leading(&new_name, "b/"))),
            );
        }
    } else {
        let old_name = patch.str(PatchKey::OldFileName);
        let new_name = patch.str(PatchKey::NewFileName);
        if header_options.include_index && old_name == new_name && old_name.is_some() {
            ret.push(JsStr::from("Index: ").concat(old_name.unwrap_or(&JsStr::new())));
        }
        if header_options.include_underline {
            ret.push(JsStr::from(
                "===================================================================",
            ));
        }
    }

    // Emit --- / +++ file headers. For Git patches with no hunks (e.g. pure renames, mode-only
    // changes), Git omits these, so we do too.
    let has_hunks = !patch.hunks().is_empty();
    if header_options.include_file_headers
        && patch.str(PatchKey::OldFileName).is_some()
        && patch.str(PatchKey::NewFileName).is_some()
        && (!patch.truthy(PatchKey::IsGit) || has_hunks)
    {
        let old_name = patch
            .str(PatchKey::OldFileName)
            .cloned()
            .unwrap_or_default();
        let new_name = patch
            .str(PatchKey::NewFileName)
            .cloned()
            .unwrap_or_default();
        ret.push(
            JsStr::from("--- ")
                .concat(&quote_file_name_if_needed(&old_name))
                .concat(&header_suffix(patch, PatchKey::OldHeader)),
        );
        ret.push(
            JsStr::from("+++ ")
                .concat(&quote_file_name_if_needed(&new_name))
                .concat(&header_suffix(patch, PatchKey::NewHeader)),
        );
    }

    for hunk in patch.hunks() {
        // Unified Diff Format quirk: If the chunk size is 0, the first number is one lower than
        // one would expect. https://www.artima.com/weblogs/viewpost.jsp?thread=164293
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
        ret.push(JsStr::from(format!(
            "@@ -{},{} +{},{} @@",
            number_to_string(old_start),
            number_to_string(hunk.old_lines),
            number_to_string(new_start),
            number_to_string(hunk.new_lines)
        )));
        for line in &hunk.lines {
            ret.push(line.clone());
        }
    }

    Ok(join(&ret, "\n").concat(&JsStr::from("\n")))
}

fn header_suffix(patch: &Patch, key: PatchKey) -> JsStr {
    if patch.truthy(key) {
        JsStr::from("\t").concat(patch.str(key).unwrap_or(&JsStr::new()))
    } else {
        JsStr::new()
    }
}

/// `name.replace(/^<prefix>/, replacement)`.
fn replace_leading(name: &JsStr, prefix: &str, replacement: &str) -> JsStr {
    if name.starts_with_str(prefix) {
        JsStr::from(replacement).concat(&name.from_index(JsStr::from(prefix).len()))
    } else {
        name.clone()
    }
}

fn remove_leading(name: &JsStr, prefix: &str) -> JsStr {
    replace_leading(name, prefix, "")
}

fn join(pieces: &[JsStr], separator: &str) -> JsStr {
    let mut out = JsStr::new();
    for (index, piece) in pieces.iter().enumerate() {
        if index > 0 {
            out.push_str(separator);
        }
        out.push(piece);
    }
    out
}

/// Creates a unified diff patch by first computing a diff with `diffLines` and then serializing
/// it to unified diff format.
#[allow(clippy::too_many_arguments)]
pub fn create_two_files_patch(
    old_file_name: Option<&JsStr>,
    new_file_name: Option<&JsStr>,
    old_str: &JsStr,
    new_str: &JsStr,
    old_header: &Value,
    new_header: &Value,
    options: &mut Options,
) -> JsResult<Option<JsStr>> {
    let header_options = header_options_from_value(options.get("headerOptions"));
    let patch = structured_patch(
        old_file_name,
        new_file_name,
        old_str,
        new_str,
        old_header,
        new_header,
        options,
    )?;
    match patch {
        None => Ok(None),
        Some(patch) => Ok(Some(format_patch(&patch, header_options)?)),
    }
}

/// Just like `createTwoFilesPatch`, but with `oldFileName` being equal to `newFileName`.
pub fn create_patch(
    file_name: Option<&JsStr>,
    old_str: &JsStr,
    new_str: &JsStr,
    old_header: &Value,
    new_header: &Value,
    options: &mut Options,
) -> JsResult<Option<JsStr>> {
    create_two_files_patch(
        file_name, file_name, old_str, new_str, old_header, new_header, options,
    )
}

/// Splits `text` into an array of lines, including the trailing newline character (where present).
fn split_lines(text: &JsStr) -> Vec<JsStr> {
    let has_trailing_nl = text.ends_with_str("\n");
    let mut result: Vec<JsStr> = Vec::new();
    let mut start = 0;
    for (index, &unit) in text.units().iter().enumerate() {
        if unit == 0x0a {
            result.push(text.slice(start, index).concat(&JsStr::from("\n")));
            start = index + 1;
        }
    }
    result.push(text.from_index(start).concat(&JsStr::from("\n")));
    if has_trailing_nl {
        result.pop();
    } else {
        let last = result.pop().unwrap_or_default();
        result.push(last.without_last(1));
    }
    result
}
