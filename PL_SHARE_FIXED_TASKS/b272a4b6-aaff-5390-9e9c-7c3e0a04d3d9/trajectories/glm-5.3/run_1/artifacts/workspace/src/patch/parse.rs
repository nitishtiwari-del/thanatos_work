// Copyright (c) 2009-2015, Kevin Decker <kpdecker@gmail.com>
// All rights reserved. BSD-3-Clause; see ./LICENSE.
//
//! Parses a unified diff format patch into structured patch objects. `parsePatch` has
//! some understanding of Git's particular dialect of unified diff format.

use super::{Hunk, Patch, PatchKey};
use crate::js::{is_js_whitespace, JsError, JsString};

/// `\w` without the u flag: ASCII letters, digits and the underscore.
fn is_word(unit: u16) -> bool {
    matches!(unit, 0x30..=0x39 | 0x41..=0x5A | 0x61..=0x7A | 0x5F)
}

/// `^diff --git `.
fn is_git_diff_header(line: &JsString) -> bool {
    line.starts_with(&JsString::from("diff --git "))
}

/// `^(---|\+\+\+)\s`: the --- and +++ file header lines.
fn is_file_header(line: &JsString) -> bool {
    let units = line.as_units();
    match units.first() {
        Some(&mark) if mark == b'-' as u16 || mark == b'+' as u16 => {
            units.len() >= 4 && units[1] == mark && units[2] == mark && is_js_whitespace(units[3])
        }
        _ => false,
    }
}

/// `^@@\s`: the hunk header lines.
fn is_hunk_header(line: &JsString) -> bool {
    let units = line.as_units();
    units.len() >= 3
        && units[0] == b'@' as u16
        && units[1] == b'@' as u16
        && is_js_whitespace(units[2])
}

/// The length of `(?: -r \w+)+` at the start of the units: the end of every
/// successive group the pattern matches.
fn diff_r_group_ends(units: &[u16]) -> Vec<usize> {
    let mut ends = Vec::new();
    let mut i = 0;
    while i + 4 <= units.len()
        && units[i] == b' ' as u16
        && units[i + 1] == b'-' as u16
        && units[i + 2] == b'r' as u16
        && units[i + 3] == b' ' as u16
    {
        let start = i + 4;
        let mut j = start;
        while j < units.len() && is_word(units[j]) {
            j += 1;
        }
        if j == start {
            break;
        }
        ends.push(j);
        i = j;
    }
    ends
}

/// The end of `(?:Index:|diff(?: -r \w+)+)` at the start of a line, when at least one
/// white space code unit follows it, or None. The `-r` groups match greedily and
/// backtrack until white space follows them, as the regular expression engine does.
fn header_prefix(line: &JsString) -> Option<usize> {
    let units = line.as_units();
    let index = "Index:".encode_utf16().collect::<Vec<u16>>();
    if units.len() > index.len()
        && units[..index.len()] == index[..]
        && is_js_whitespace(units[index.len()])
    {
        return Some(index.len());
    }
    if !line.starts_with(&JsString::from("diff")) {
        return None;
    }
    diff_r_group_ends(&units[4..])
        .into_iter()
        .rev()
        .map(|end| end + 4)
        .find(|end| *end < units.len() && is_js_whitespace(units[*end]))
}

/// The length of `(?:Index:|diff(?: -r \w+)\s+)` at the start of a line: the prefix
/// plus all the white space that follows it, or None.
fn header_match(line: &JsString) -> Option<usize> {
    let units = line.as_units();
    let mut end = header_prefix(line)?;
    while end < units.len() && is_js_whitespace(units[end]) {
        end += 1;
    }
    Some(end)
}

/// Whether a line denotes the start of a new diff's section in a multi-file patch:
/// `diff --git ...`, `Index: ...`, or `diff -r ...`.
fn is_diff_header(line: &JsString) -> bool {
    is_git_diff_header(line) || header_prefix(line).is_some()
}

/// Parses a unified diff format patch into structured patch objects. This parses to the
/// same structure `structuredPatch` returns, except that `oldFileName` and
/// `newFileName` may be absent if the patch doesn't contain enough information to
/// determine them (e.g. a hunk-only patch with no file headers).
pub fn parse_patch(uni_diff: &JsString) -> Result<Vec<Patch>, JsError> {
    let diffstr = uni_diff.split_on_char(0x0A);
    let mut list = Vec::new();
    let mut i = 0usize;
    while i < diffstr.len() {
        parse_index(&diffstr, &mut i, &mut list)?;
    }
    Ok(list)
}

/// Parses one diff's section of the patch, appending it to `list` and leaving `i` at
/// the first line it does not consume.
fn parse_index(diffstr: &[JsString], i: &mut usize, list: &mut Vec<Patch>) -> Result<(), JsError> {
    let mut patch = Patch::new();
    patch.hunks.clear();
    // `index.hunks = []` is the first member of every parsed patch.
    patch.mark(PatchKey::Hunks);

    // Parse diff metadata.
    let mut seen_diff_header = false;
    while *i < diffstr.len() {
        let line = &diffstr[*i];

        if is_file_header(line) || is_hunk_header(line) {
            // File header (---, +++) or hunk header (@@) found; end parsing diff
            // metadata.
            break;
        }

        if is_git_diff_header(line) {
            // A second diff header for this file must belong to the next file.
            if seen_diff_header {
                list.push(patch);
                return Ok(());
            }
            seen_diff_header = true;
            patch.is_git = Some(true);
            patch.mark(PatchKey::IsGit);

            // Parse the old and new filenames from the `diff --git` header and
            // tentatively set oldFileName and newFileName from them. These may be
            // overridden below by `rename from` / `rename to` or `copy from` /
            // `copy to` extended headers, or by --- and +++ lines. But for Git diffs
            // that lack all of those (e.g. mode-only changes, binary file changes
            // without rename), these are the only filenames we get.
            if let Some((old_file_name, new_file_name)) = parse_git_diff_header(line) {
                patch.old_file_name = Some(old_file_name);
                patch.new_file_name = Some(new_file_name);
                patch.mark(PatchKey::OldFileName);
                patch.mark(PatchKey::NewFileName);
            }

            // Consume Git extended headers (`old mode`, `new mode`, `rename from`,
            // `rename to`, `similarity index`, `index`, `Binary files ... differ`,
            // etc).
            *i += 1;
            while *i < diffstr.len() {
                let ext_line = &diffstr[*i];
                if is_file_header(ext_line) || is_hunk_header(ext_line) || is_diff_header(ext_line)
                {
                    break;
                }
                parse_extended_header(ext_line, &mut patch);
                *i += 1;
            }
            continue;
        } else if is_diff_header(line) {
            if seen_diff_header {
                list.push(patch);
                return Ok(());
            }
            seen_diff_header = true;

            // For Mercurial-style headers like
            //     diff -r 9117c6561b0b -r 273ce12ad8f1 .hgignore
            // or Index: headers like
            //     Index: something with multiple words
            // we extract the trailing filename as the index. It seems awkward that we
            // indiscriminately trim off trailing whitespace here, but this behaviour
            // has been around since v2.2.1 in 2015, so we keep it.
            if let Some(prefix) = header_match(line) {
                patch.index = Some(line.slice(prefix, line.len()).trim());
                patch.mark(PatchKey::Index);
            }
        }

        *i += 1;
    }

    // Parse file headers if they are defined. Unified diff requires them, but there's
    // no technical issue to have an isolated hunk without file header.
    parse_file_header(diffstr, i, &mut patch);
    parse_file_header(diffstr, i, &mut patch);

    // If we got one file header but not the other, that's a malformed patch.
    if patch.old_file_name.is_none() != patch.new_file_name.is_none() {
        let missing = if patch.old_file_name.is_some() {
            "\"+++ ...\""
        } else {
            "\"--- ...\""
        };
        let name = patch
            .old_file_name
            .clone()
            .or_else(|| patch.new_file_name.clone());
        return Err(JsError::error(
            JsString::from(format!("Missing {} file header for ", missing))
                .concat(&name.unwrap_or(JsString::from("undefined"))),
        ));
    }

    while *i < diffstr.len() {
        let line = &diffstr[*i];
        if is_diff_header(line)
            || is_file_header(line)
            || line.starts_with(&JsString::from(
                "===================================================================",
            ))
        {
            break;
        } else if is_hunk_header(line) {
            let hunk = parse_hunk(diffstr, i)?;
            patch.hunks.push(hunk);
        } else {
            // Skip blank lines and any other unrecognized content between or after
            // hunks. Real-world examples of such content include:
            //   - `Only in <dir>: <file>` from GNU `diff -r`
            //   - `Property changes on:` sections from `svn diff`
            //   - Trailing prose or commentary in email patches
            // GNU `patch` tolerates all of these, and so do we.
            *i += 1;
        }
    }

    list.push(patch);
    Ok(())
}

/// Parses one Git extended header into the patch.
fn parse_extended_header(ext_line: &JsString, patch: &mut Patch) {
    // Parse `rename from` / `rename to` lines: these give us unambiguous filenames.
    // These lines don't include the a/ and b/ prefixes that appear in the `diff --git`
    // header and --- / +++ lines, so we add them for consistency. Git C-style quotes
    // filenames containing special characters (tabs, newlines, backslashes, double
    // quotes), so we must unquote them when present.
    if let Some(rest) = after_prefix(ext_line, "rename from ") {
        patch.old_file_name = Some(JsString::from("a/").concat(&unquote_if_quoted(&rest)));
        patch.is_rename = Some(true);
        patch.mark(PatchKey::OldFileName);
        patch.mark(PatchKey::IsRename);
    }
    if let Some(rest) = after_prefix(ext_line, "rename to ") {
        patch.new_file_name = Some(JsString::from("b/").concat(&unquote_if_quoted(&rest)));
        patch.is_rename = Some(true);
        patch.mark(PatchKey::NewFileName);
        patch.mark(PatchKey::IsRename);
    }
    // Parse copy from / copy to lines similarly.
    if let Some(rest) = after_prefix(ext_line, "copy from ") {
        patch.old_file_name = Some(JsString::from("a/").concat(&unquote_if_quoted(&rest)));
        patch.is_copy = Some(true);
        patch.mark(PatchKey::OldFileName);
        patch.mark(PatchKey::IsCopy);
    }
    if let Some(rest) = after_prefix(ext_line, "copy to ") {
        patch.new_file_name = Some(JsString::from("b/").concat(&unquote_if_quoted(&rest)));
        patch.is_copy = Some(true);
        patch.mark(PatchKey::NewFileName);
        patch.mark(PatchKey::IsCopy);
    }
    if let Some(rest) = after_prefix(ext_line, "new file mode ") {
        if let Some(mode) = leading_digits(&rest) {
            patch.is_create = Some(true);
            patch.new_mode = Some(mode);
            patch.mark(PatchKey::IsCreate);
            patch.mark(PatchKey::NewMode);
        }
    }
    if let Some(rest) = after_prefix(ext_line, "deleted file mode ") {
        if let Some(mode) = leading_digits(&rest) {
            patch.is_delete = Some(true);
            patch.old_mode = Some(mode);
            patch.mark(PatchKey::IsDelete);
            patch.mark(PatchKey::OldMode);
        }
    }
    if let Some(rest) = after_prefix(ext_line, "old mode ") {
        if let Some(mode) = leading_digits(&rest) {
            patch.old_mode = Some(mode);
            patch.mark(PatchKey::OldMode);
        }
    }
    if let Some(rest) = after_prefix(ext_line, "new mode ") {
        if let Some(mode) = leading_digits(&rest) {
            patch.new_mode = Some(mode);
            patch.mark(PatchKey::NewMode);
        }
    }
    if ext_line.starts_with(&JsString::from("Binary files ")) {
        patch.is_binary = Some(true);
        patch.mark(PatchKey::IsBinary);
    }
}

/// The line after `prefix`, if the line starts with it.
fn after_prefix(line: &JsString, prefix: &str) -> Option<JsString> {
    if line.starts_with(&JsString::from(prefix)) {
        Some(line.slice(prefix.len(), line.len()))
    } else {
        None
    }
}

/// `(\d+)` at the start of a string, which a header line's mode is.
fn leading_digits(s: &JsString) -> Option<JsString> {
    let units = s.as_units();
    let mut i = 0;
    while i < units.len() && (0x30..=0x39).contains(&units[i]) {
        i += 1;
    }
    if i == 0 {
        None
    } else {
        Some(s.slice(0, i))
    }
}

/// Parses the old and new filenames from a `diff --git` header line. The format is:
///
/// ```text
/// diff --git a/<old-path> b/<new-path>
/// ```
///
/// When filenames contain special characters (including newlines, tabs, backslashes,
/// or double quotes), Git quotes them with C-style escaping:
///
/// ```text
/// diff --git "a/file\twith\ttabs.txt" "b/file\twith\tabs.txt"
/// ```
///
/// When filenames don't contain special characters and the old and new names are the
/// same, we can unambiguously split on ` b/` by finding where the two halves
/// (including their a/ and b/ prefixes) yield matching bare names.
///
/// A pathological case exists in which we cannot reliably determine the paths from the
/// `diff --git` header: when the old and new file paths differ, they are both
/// unquoted, and at least one of the underlying file paths includes the substring
/// ` b/`. We thus select a possible interpretation arbitrarily and return that.
///
/// Returns `None` if the header can't be parsed at all: e.g. a quoted filename has an
/// unterminated quote, or the unquoted header doesn't match the expected `a/... b/...`
/// format. The caller then skips setting filenames here; they may still be set from
/// --- / +++ or `rename from` / `rename to` extended headers.
fn parse_git_diff_header(line: &JsString) -> Option<(JsString, JsString)> {
    // Strip the "diff --git " prefix.
    let rest = line.slice("diff --git ".len(), line.len());

    // Handle quoted paths: "a/path" "b/path". Git quotes paths when they contain
    // characters like newlines, tabs, backslashes, or double quotes (but notably not
    // spaces).
    if rest.starts_with(&JsString::from("\"")) {
        let old_path = parse_quoted_file_name(&rest)?;
        let after_old = rest.slice(old_path.1 + 1, rest.len()); // +1 for the space
        if after_old.starts_with(&JsString::from("\"")) {
            let new_path = parse_quoted_file_name(&after_old)?;
            return Some((old_path.0, new_path.0));
        }
        return Some((old_path.0, after_old));
    }

    // Check if the second path is quoted, e.g. diff --git a/simple "b/renamed\nnewline.txt".
    if let Some(quote_idx) = rest.index_of(&JsString::from("\""), 0) {
        if quote_idx > 0 {
            let old_file_name = rest.slice(0, quote_idx - 1);
            let new_path = parse_quoted_file_name(&rest.slice(quote_idx, rest.len()))?;
            return Some((old_file_name, new_path.0));
        }
    }

    // Unquoted paths. Try to find the split point. The format is
    //     a/<old-path> b/<new-path>
    //
    // Strategy: find all occurrences of " b/" and split on the middle one. When old
    // and new names are the same (which is the only case where we can't rely on
    // extended headers later in the patch so HAVE to get this right), this will
    // always be the correct split.
    if rest.starts_with(&JsString::from("a/")) {
        let mut splits = Vec::new();
        let mut idx = 0usize;
        let needle = JsString::from(" b/");
        while let Some(found) = rest.index_of(&needle, idx + 1) {
            splits.push(found);
            idx = found;
        }
        if !splits.is_empty() {
            let mid = splits[splits.len() / 2];
            return Some((rest.slice(0, mid), rest.slice(mid + 1, rest.len())));
        }
    }

    // Fallback: can't parse.
    None
}

/// If `s` starts with a double quote, unquotes it using C-style escape rules (as used
/// by Git). Otherwise returns `s` as-is.
fn unquote_if_quoted(s: &JsString) -> JsString {
    if s.starts_with(&JsString::from("\"")) {
        if let Some((file_name, _)) = parse_quoted_file_name(s) {
            return file_name;
        }
    }
    s.clone()
}

/// Parses a C-style quoted filename as used by Git or GNU `diff -u`: the unescaped
/// filename, and the raw length consumed (including the quotes).
fn parse_quoted_file_name(s: &JsString) -> Option<(JsString, usize)> {
    if !s.starts_with(&JsString::from("\"")) {
        return None;
    }
    let units = s.as_units();
    let mut result = JsString::new();
    let mut j = 1usize; // Skip the opening quote.
    while j < units.len() {
        if units[j] == b'"' as u16 {
            return Some((result, j + 1));
        }
        if units[j] == b'\\' as u16 && j + 1 < units.len() {
            j += 1;
            match units[j] {
                c if c == b'a' as u16 => result.push_unit(0x07),
                c if c == b'b' as u16 => result.push_unit(0x08),
                c if c == b'f' as u16 => result.push_unit(0x0C),
                c if c == b'n' as u16 => result.push_unit(0x0A),
                c if c == b'r' as u16 => result.push_unit(0x0D),
                c if c == b't' as u16 => result.push_unit(0x09),
                c if c == b'v' as u16 => result.push_unit(0x0B),
                c if c == b'\\' as u16 => result.push_unit(0x5C),
                c if c == b'"' as u16 => result.push_unit(0x22),
                c if (0x30..=0x37).contains(&c) => {
                    // C-style octal escapes represent raw bytes. Collect consecutive
                    // octal-escaped bytes and decode them as UTF-8.
                    if j + 2 >= units.len()
                        || !(0x30..=0x37).contains(&units[j + 1])
                        || !(0x30..=0x37).contains(&units[j + 2])
                    {
                        return None;
                    }
                    let mut bytes = vec![octal(units[j], units[j + 1], units[j + 2])];
                    j += 3;
                    while j + 3 < units.len()
                        && units[j] == b'\\' as u16
                        && (0x30..=0x37).contains(&units[j + 1])
                    {
                        if !(0x30..=0x37).contains(&units[j + 2])
                            || !(0x30..=0x37).contains(&units[j + 3])
                        {
                            return None;
                        }
                        bytes.push(octal(units[j + 1], units[j + 2], units[j + 3]));
                        j += 4;
                    }
                    result.push(&crate::js::unicode::utf8_decode(&bytes));
                    continue; // j already points at the next character.
                }
                _ => return None,
            }
        } else {
            result.push_unit(units[j]);
        }
        j += 1;
    }
    // Unterminated quote.
    None
}

/// `parseInt(s.substring(j, j + 3), 8)`.
fn octal(a: u16, b: u16, c: u16) -> u8 {
    ((a - 0x30) as u8) * 64 + ((b - 0x30) as u8) * 8 + ((c - 0x30) as u8)
}

/// Parses the --- and +++ headers, if none are found, no lines are consumed.
fn parse_file_header(diffstr: &[JsString], i: &mut usize, patch: &mut Patch) {
    if *i >= diffstr.len() {
        // `diffstr[i]` is undefined, which matches no header.
        return;
    }
    let line = &diffstr[*i];
    if !is_file_header(line) {
        return;
    }
    // `diffstr[i].substring(3).trim().split('\t', 2)`.
    let data = line.slice(3, line.len()).trim();
    let (name, header) = split_on_tab(&data);
    let header = header.trim();
    let mut file_name = name;
    if file_name.starts_with(&JsString::from("\"")) {
        file_name = unquote_if_quoted(&file_name);
    } else {
        file_name = replace_double_backslash(&file_name);
    }
    if line.first_unit() == Some(b'-' as u16) {
        patch.old_file_name = Some(file_name);
        patch.old_header = crate::patch::Header::Text(header);
        patch.mark(PatchKey::OldFileName);
        patch.mark(PatchKey::OldHeader);
    } else {
        patch.new_file_name = Some(file_name);
        patch.new_header = crate::patch::Header::Text(header);
        patch.mark(PatchKey::NewFileName);
        patch.mark(PatchKey::NewHeader);
    }
    *i += 1;
}

/// `str.split('\t', 2)`: the text before the first tab, and the text between the first
/// and second tabs (the rest is dropped, as the limit does).
fn split_on_tab(data: &JsString) -> (JsString, JsString) {
    match data.index_of(&JsString::from("\t"), 0) {
        Some(tab) => {
            let second = match data.index_of(&JsString::from("\t"), tab + 1) {
                Some(next) => data.slice(tab + 1, next),
                None => data.slice(tab + 1, data.len()),
            };
            (data.slice(0, tab), second)
        }
        None => (data.clone(), JsString::new()),
    }
}

/// `value.replace(/\\\\/g, '\\')`, for unquoted file names.
fn replace_double_backslash(value: &JsString) -> JsString {
    let units = value.as_units();
    let mut out = JsString::new();
    let mut i = 0;
    while i < units.len() {
        if units[i] == 0x5C && i + 1 < units.len() && units[i + 1] == 0x5C {
            out.push_unit(0x5C);
            i += 2;
        } else {
            out.push_unit(units[i]);
            i += 1;
        }
    }
    out
}

/// Parses a hunk. This assumes that we are at the start of a hunk.
fn parse_hunk(diffstr: &[JsString], i: &mut usize) -> Result<Hunk, JsError> {
    let chunk_header_index = *i;
    let chunk_header_line = diffstr[*i].clone();
    *i += 1;

    // `chunkHeaderLine.split(/@@ -(\d+)(?:,(\d+))? \+(\d+)(?:,(\d+))? @@/)`: the
    // numbers before and after the plus, and the counts after their commas. The
    // counts are 1 when the header leaves them out, and every number is NaN when the
    // header does not match at all.
    let (old_start, old_lines, new_start, new_lines) = parse_chunk_header(&chunk_header_line);

    // Unified Diff Format quirk: if the chunk size is 0, the first number is one lower
    // than one would expect. https://www.artima.com/weblogs/viewpost.jsp?thread=164293
    let old_start = if old_lines == 0.0 {
        old_start + 1.0
    } else {
        old_start
    };
    let new_start = if new_lines == 0.0 {
        new_start + 1.0
    } else {
        new_start
    };

    let mut hunk = Hunk::new(old_start, old_lines, new_start, new_lines, Vec::new());
    let mut add_count = 0usize;
    let mut remove_count = 0usize;
    while *i < diffstr.len()
        && (is_less(remove_count, hunk.old_lines)
            || is_less(add_count, hunk.new_lines)
            || diffstr[*i].starts_with(&JsString::from("\\")))
    {
        let line = &diffstr[*i];
        // `(diffstr[i].length == 0 && i != diffstr.length - 1) ? ' ' : diffstr[i][0]`:
        // the first code unit, or ' ' for a blank line that is not the last one, or
        // undefined for the last line of the patch when it is blank.
        let operation = if line.is_empty() {
            if *i != diffstr.len() - 1 {
                Some(b' ' as u16)
            } else {
                None
            }
        } else {
            line.first_unit()
        };
        match operation {
            Some(op)
                if op == b'+' as u16
                    || op == b'-' as u16
                    || op == b' ' as u16
                    || op == b'\\' as u16 =>
            {
                hunk.lines.push(line.clone());
                if op == b'+' as u16 {
                    add_count += 1;
                } else if op == b'-' as u16 {
                    remove_count += 1;
                } else if op == b' ' as u16 {
                    add_count += 1;
                    remove_count += 1;
                }
            }
            _ => {
                return Err(JsError::error(
                    JsString::from(format!(
                        "Hunk at line {} contained invalid line ",
                        chunk_header_index + 1
                    ))
                    .concat(line),
                ));
            }
        }
        *i += 1;
    }

    // Handle the empty block count case.
    if add_count == 0 && hunk.new_lines == 1.0 {
        hunk.new_lines = 0.0;
    }
    if remove_count == 0 && hunk.old_lines == 1.0 {
        hunk.old_lines = 0.0;
    }

    // Perform sanity checking.
    if add_count as f64 != hunk.new_lines {
        return Err(JsError::error(format!(
            "Added line count did not match for hunk at line {}",
            chunk_header_index + 1
        )));
    }
    if remove_count as f64 != hunk.old_lines {
        return Err(JsError::error(format!(
            "Removed line count did not match for hunk at line {}",
            chunk_header_index + 1
        )));
    }

    // Check for extra hunk-body-like lines after the declared line counts were
    // exhausted. If the very next line starts with ' ', '+', or '-', the hunk's line
    // counts were probably wrong: unless it's a file header (--- or +++), which
    // legitimately appears immediately after a hunk in multi-file diffs without Index
    // lines.
    if *i < diffstr.len() {
        let next = &diffstr[*i];
        if !next.is_empty()
            && matches!(next.first_unit(), Some(op) if op == b'+' as u16
                || op == b'-' as u16
                || op == b' ' as u16)
            && !is_file_header(next)
        {
            return Err(JsError::error(format!(
                    "Hunk at line {} has more lines than expected (expected {} old lines and {} new lines)",
                    chunk_header_index + 1,
                    crate::js::number_to_string(hunk.old_lines).to_rust_string(),
                    crate::js::number_to_string(hunk.new_lines).to_rust_string(),
                )));
        }
    }

    Ok(hunk)
}

/// `count < number`, as JavaScript compares them (NaN and Infinity are never less).
fn is_less(count: usize, number: f64) -> bool {
    (count as f64) < number
}

/// The numbers of a hunk header: the capture groups of the first match of
/// `/@@ -(\d+)(?:,(\d+))? \+(\d+)(?:,(\d+))? @@/` anywhere in the line. The counts are
/// 1 when the header leaves them out, and every number is NaN when there is no match
/// at all.
fn parse_chunk_header(line: &JsString) -> (f64, f64, f64, f64) {
    let units = line.as_units();
    // The pattern starts with `@@ -`, so only positions with that can match.
    let mut position = 0usize;
    while let Some(start) = index_of_substring(units, "@@ -", position) {
        if let Some(parsed) = parse_chunk_header_at(units, start + 4) {
            return parsed;
        }
        position = start + 1;
    }
    (f64::NAN, 1.0, f64::NAN, 1.0)
}

/// The numbers after the `@@ -` at `start`, or None when the rest of the pattern does
/// not match there.
fn parse_chunk_header_at(units: &[u16], mut i: usize) -> Option<(f64, f64, f64, f64)> {
    let old_start = digits_after(units, &mut i)?;
    let old_lines = optional_count(units, &mut i)?;
    // ` +`.
    if i + 2 > units.len() || units[i] != b' ' as u16 || units[i + 1] != b'+' as u16 {
        return None;
    }
    i += 2;
    let new_start = digits_after(units, &mut i)?;
    let new_lines = optional_count(units, &mut i)?;
    // ` @@` after the numbers.
    if i + 3 > units.len()
        || units[i] != b' ' as u16
        || units[i + 1] != b'@' as u16
        || units[i + 2] != b'@' as u16
    {
        return None;
    }
    Some((old_start, old_lines, new_start, new_lines))
}

/// The first position at or after `from` where `needle` appears, in code units.
fn index_of_substring(units: &[u16], needle: &str, from: usize) -> Option<usize> {
    let needle = needle.encode_utf16().collect::<Vec<u16>>();
    if needle.len() > units.len() {
        return None;
    }
    (from..=units.len() - needle.len()).find(|&i| units[i..i + needle.len()] == needle[..])
}

/// `(?:,(\d+))?` after a start number: the count, or 1 when the comma is missing. None
/// when what follows matches neither, which makes the whole header invalid.
fn optional_count(units: &[u16], i: &mut usize) -> Option<f64> {
    if *i < units.len() && units[*i] == b',' as u16 {
        *i += 1;
        // `(\d+)`: at least one digit, or the header does not match.
        let start = *i;
        while *i < units.len() && (0x30..=0x39).contains(&units[*i]) {
            *i += 1;
        }
        if *i == start {
            return None;
        }
        Some(number_of_digits(&units[start..*i]))
    } else {
        Some(1.0)
    }
}

/// `(\d+)` at `i`, and where it ends; None when there is no digit there, which makes
/// the whole header invalid.
fn digits_after(units: &[u16], i: &mut usize) -> Option<f64> {
    let start = *i;
    while *i < units.len() && (0x30..=0x39).contains(&units[*i]) {
        *i += 1;
    }
    if *i == start {
        return None;
    }
    Some(number_of_digits(&units[start..*i]))
}

/// `+string`: the number the digits spell. A number beyond the double range is
/// Infinity, as the unary plus makes it.
fn number_of_digits(units: &[u16]) -> f64 {
    let text: String = units
        .iter()
        .map(|&unit| unit as u8 as char)
        .collect::<Vec<char>>()
        .into_iter()
        .collect();
    text.parse::<f64>().unwrap_or(f64::INFINITY)
}
