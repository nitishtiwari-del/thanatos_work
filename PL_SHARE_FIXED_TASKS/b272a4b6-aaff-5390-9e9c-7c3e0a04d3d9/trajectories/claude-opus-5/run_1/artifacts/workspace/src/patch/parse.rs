// Copyright (c) 2009-2015, Kevin Decker <kpdecker@gmail.com>
// All rights reserved. BSD-3-Clause; see LICENSE.

//! Parsing unified diff format, including Git's dialect of it.

use super::{Hunk, Patch, PatchKey};
use crate::js::error::{JsError, JsResult};
use crate::js::number::{number_to_string, string_to_number};
use crate::js::string::{is_js_whitespace, is_line_terminator, JsStr};

/// Parses a unified diff format patch into a structured patch object.
///
/// `parsePatch` has some understanding of Git's particular dialect of unified diff format. When
/// parsing a Git patch, each index in the result may contain additional fields (`isRename`,
/// `isBinary`, etc) not included in the data structure returned by `structuredPatch`.
pub fn parse_patch(uni_diff: &JsStr) -> JsResult<Vec<Patch>> {
    let mut parser = Parser {
        diffstr: split_on_newlines(uni_diff),
        i: 0,
    };
    let mut list = Vec::new();
    while parser.i < parser.diffstr.len() {
        list.push(parser.parse_index()?);
    }
    Ok(list)
}

/// `uniDiff.split(/\n/)`.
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

// These helper functions identify line types that can appear between files in a multi-file patch.
// Keeping them in one place avoids subtle inconsistencies from having the same regexes duplicated
// in multiple places.

/// Matches `diff --git ...` lines specifically.
fn is_git_diff_header(line: &JsStr) -> bool {
    line.starts_with_str("diff --git ")
}

/// Matches lines that denote the start of a new diff's section in a multi-file patch:
/// `diff --git ...`, `Index: ...`, or `diff -r ...`.
fn is_diff_header(line: &JsStr) -> bool {
    is_git_diff_header(line) || is_index_header(line) || mercurial_header_length(line).is_some()
}

/// `(/^Index:\s/).test(line)`.
fn is_index_header(line: &JsStr) -> bool {
    line.starts_with_str("Index:") && line.at(6).is_some_and(is_js_whitespace)
}

/// The ends of the `(?: -r \w+)+` groups of `/^diff(?: -r \w+)+\s/`, longest match first.
fn mercurial_group_ends(line: &JsStr) -> Vec<usize> {
    let mut ends = Vec::new();
    if !line.starts_with_str("diff") {
        return ends;
    }
    let mut position = 4;
    loop {
        if line.slice(position, position + 4) != " -r " {
            break;
        }
        let mut end = position + 4;
        while line.at(end).is_some_and(is_word_char) {
            end += 1;
        }
        if end == position + 4 {
            break;
        }
        position = end;
        ends.push(position);
    }
    ends.reverse();
    ends
}

/// The length of the match of `/^diff(?: -r \w+)+\s/`, if it matches.
fn mercurial_header_length(line: &JsStr) -> Option<usize> {
    mercurial_group_ends(line)
        .into_iter()
        .find(|&end| line.at(end).is_some_and(is_js_whitespace))
        .map(|end| end + 1)
}

/// The length of the match of `/^(?:Index:|diff(?: -r \w+)+)\s+/`, if it matches.
fn header_match_length(line: &JsStr) -> Option<usize> {
    let after_name = if is_index_header(line) {
        Some(6)
    } else {
        mercurial_group_ends(line)
            .into_iter()
            .find(|&end| line.at(end).is_some_and(is_js_whitespace))
    }?;
    let mut end = after_name;
    while line.at(end).is_some_and(is_js_whitespace) {
        end += 1;
    }
    Some(end)
}

/// Matches `--- ...` and `+++ ...` file header lines.
fn is_file_header(line: &JsStr) -> bool {
    (line.starts_with_str("---") || line.starts_with_str("+++"))
        && line.at(3).is_some_and(is_js_whitespace)
}

/// Matches `@@ ...` hunk header lines.
fn is_hunk_header(line: &JsStr) -> bool {
    line.starts_with_str("@@") && line.at(2).is_some_and(is_js_whitespace)
}

/// `\w` in a JavaScript regular expression: ASCII only.
fn is_word_char(unit: u16) -> bool {
    matches!(unit, 0x30..=0x39 | 0x41..=0x5a | 0x5f | 0x61..=0x7a)
}

/// `\d` in a JavaScript regular expression: ASCII only.
fn is_digit(unit: u16) -> bool {
    matches!(unit, 0x30..=0x39)
}

/// `(/^<prefix>(.*)/).exec(line)`: the rest of the line up to the first line terminator, which
/// the regular expression metacharacter `.` does not match.
fn match_rest_of_line(line: &JsStr, prefix: &str) -> Option<JsStr> {
    if !line.starts_with_str(prefix) {
        return None;
    }
    let start = JsStr::from(prefix).len();
    let mut end = start;
    while line.at(end).is_some_and(|unit| !is_line_terminator(unit)) {
        end += 1;
    }
    Some(line.slice(start, end))
}

/// `(/^<prefix>(\d+)/).exec(line)`: the run of digits after the prefix, if there is one.
fn match_digits(line: &JsStr, prefix: &str) -> Option<JsStr> {
    if !line.starts_with_str(prefix) {
        return None;
    }
    let start = JsStr::from(prefix).len();
    let mut end = start;
    while line.at(end).is_some_and(is_digit) {
        end += 1;
    }
    if end == start {
        return None;
    }
    Some(line.slice(start, end))
}

const UNDERLINE: &str = "===================================================================";

const PLUS: u16 = b'+' as u16;
const MINUS: u16 = b'-' as u16;
const SPACE: u16 = b' ' as u16;
const BACKSLASH: u16 = b'\\' as u16;

struct Parser {
    diffstr: Vec<JsStr>,
    i: usize,
}

impl Parser {
    fn line(&self, index: usize) -> JsStr {
        self.diffstr.get(index).cloned().unwrap_or_default()
    }

    fn parse_index(&mut self) -> JsResult<Patch> {
        let mut index = Patch::new();
        index.set_hunks(Vec::new());

        // Parse diff metadata
        let mut seen_diff_header = false;
        while self.i < self.diffstr.len() {
            let line = self.line(self.i);

            // File header (---, +++) or hunk header (@@) found; end parsing diff metadata
            if is_file_header(&line) || is_hunk_header(&line) {
                break;
            }

            // The next two branches handle recognized diff headers. Note that isDiffHeader
            // deliberately does NOT match arbitrary `diff` commands like `diff -u -p -r1.1 -r1.2`,
            // because in some formats (e.g. CVS diffs) such lines appear as metadata within a
            // single file's header section, after an `Index:` line.
            //
            // In both branches: if we've already seen a diff header for *this* file and now we
            // encounter another one, it must belong to the next file, so break.

            if is_git_diff_header(&line) {
                if seen_diff_header {
                    return Ok(index);
                }
                seen_diff_header = true;
                index.set_flag(PatchKey::IsGit, true);

                // Parse the old and new filenames from the `diff --git` header and tentatively set
                // oldFileName and newFileName from them. These may be overridden below by
                // `rename from` / `rename to` or `copy from` / `copy to` extended headers, or by
                // --- and +++ lines.
                if let Some((old_file_name, new_file_name)) = parse_git_diff_header(&line) {
                    index.set_str(PatchKey::OldFileName, old_file_name);
                    index.set_str(PatchKey::NewFileName, new_file_name);
                }

                // Consume Git extended headers (`old mode`, `new mode`, `rename from`,
                // `rename to`, `similarity index`, `index`, `Binary files ... differ`, etc.)
                self.i += 1;
                while self.i < self.diffstr.len() {
                    let ext_line = self.line(self.i);

                    // Stop consuming extended headers if we hit a file header, hunk header, or
                    // another diff header.
                    if is_file_header(&ext_line)
                        || is_hunk_header(&ext_line)
                        || is_diff_header(&ext_line)
                    {
                        break;
                    }

                    // Parse `rename from` / `rename to` lines - these give us unambiguous
                    // filenames. These lines don't include the a/ and b/ prefixes that appear in
                    // the `diff --git` header and --- / +++ lines, so we add them for consistency.
                    // Git C-style quotes filenames containing special characters, so we must
                    // unquote them when present.
                    if let Some(name) = match_rest_of_line(&ext_line, "rename from ") {
                        index.set_str(
                            PatchKey::OldFileName,
                            JsStr::from("a/").concat(&unquote_if_quoted(&name)),
                        );
                        index.set_flag(PatchKey::IsRename, true);
                    }
                    if let Some(name) = match_rest_of_line(&ext_line, "rename to ") {
                        index.set_str(
                            PatchKey::NewFileName,
                            JsStr::from("b/").concat(&unquote_if_quoted(&name)),
                        );
                        index.set_flag(PatchKey::IsRename, true);
                    }

                    // Parse copy from / copy to lines similarly
                    if let Some(name) = match_rest_of_line(&ext_line, "copy from ") {
                        index.set_str(
                            PatchKey::OldFileName,
                            JsStr::from("a/").concat(&unquote_if_quoted(&name)),
                        );
                        index.set_flag(PatchKey::IsCopy, true);
                    }
                    if let Some(name) = match_rest_of_line(&ext_line, "copy to ") {
                        index.set_str(
                            PatchKey::NewFileName,
                            JsStr::from("b/").concat(&unquote_if_quoted(&name)),
                        );
                        index.set_flag(PatchKey::IsCopy, true);
                    }

                    if let Some(mode) = match_digits(&ext_line, "new file mode ") {
                        index.set_flag(PatchKey::IsCreate, true);
                        index.set_str(PatchKey::NewMode, mode);
                    }
                    if let Some(mode) = match_digits(&ext_line, "deleted file mode ") {
                        index.set_flag(PatchKey::IsDelete, true);
                        index.set_str(PatchKey::OldMode, mode);
                    }
                    if let Some(mode) = match_digits(&ext_line, "old mode ") {
                        index.set_str(PatchKey::OldMode, mode);
                    }
                    if let Some(mode) = match_digits(&ext_line, "new mode ") {
                        index.set_str(PatchKey::NewMode, mode);
                    }

                    if ext_line.starts_with_str("Binary files ") {
                        index.set_flag(PatchKey::IsBinary, true);
                    }

                    self.i += 1;
                }
                continue;
            } else if is_diff_header(&line) {
                if seen_diff_header {
                    return Ok(index);
                }
                seen_diff_header = true;

                // For Mercurial-style headers like
                //     diff -r 9117c6561b0b -r 273ce12ad8f1 .hgignore
                // or Index: headers like
                //     Index: something with multiple words
                // we extract the trailing filename as the index.
                if let Some(length) = header_match_length(&line) {
                    index.set_str(PatchKey::Index, line.from_index(length).trim());
                }
            }

            self.i += 1;
        }

        // Parse file headers if they are defined. Unified diff requires them, but there's no
        // technical issues to have an isolated hunk without file header
        self.parse_file_header(&mut index);
        self.parse_file_header(&mut index);

        // If we got one file header but not the other, that's a malformed patch.
        let old_name = index.str(PatchKey::OldFileName).cloned();
        let new_name = index.str(PatchKey::NewFileName).cloned();
        if old_name.is_none() != new_name.is_none() {
            let mut message = JsStr::from("Missing ");
            message.push_str(if old_name.is_some() {
                "\"+++ ...\""
            } else {
                "\"--- ...\""
            });
            message.push_str(" file header for ");
            match old_name.or(new_name) {
                Some(name) => message.push(&name),
                None => message.push_str("undefined"),
            }
            return Err(JsError::error(message));
        }

        let mut hunks = Vec::new();
        while self.i < self.diffstr.len() {
            let line = self.line(self.i);
            if is_diff_header(&line) || is_file_header(&line) || line.starts_with_str(UNDERLINE) {
                break;
            } else if is_hunk_header(&line) {
                hunks.push(self.parse_hunk()?);
            } else {
                // Skip blank lines and any other unrecognized content between or after hunks.
                // Real-world examples of such content include `Only in <dir>: <file>` from GNU
                // `diff -r`, `Property changes on:` sections from `svn diff`, and trailing prose
                // in email patches. GNU `patch` tolerates all of these, and so do we.
                self.i += 1;
            }
        }
        index.set_hunks(hunks);

        Ok(index)
    }

    /// Parses the --- and +++ headers, if none are found, no lines are consumed.
    fn parse_file_header(&mut self, index: &mut Patch) {
        let line = self.line(self.i);
        if !is_file_header(&line) {
            return;
        }
        let prefix = line.slice(0, 3);
        let data = split_once_on_tab(&line.from_index(3).trim());
        let header = data.1.unwrap_or_default().trim();
        let mut file_name = data.0;
        if file_name.starts_with_str("\"") {
            file_name = unquote_if_quoted(&file_name);
        } else {
            file_name = unescape_double_backslashes(&file_name);
        }
        if prefix == "---" {
            index.set_str(PatchKey::OldFileName, file_name);
            index.set_str(PatchKey::OldHeader, header);
        } else {
            index.set_str(PatchKey::NewFileName, file_name);
            index.set_str(PatchKey::NewHeader, header);
        }

        self.i += 1;
    }

    /// Parses a hunk. This assumes that we are at the start of a hunk.
    fn parse_hunk(&mut self) -> JsResult<Hunk> {
        let chunk_header_index = self.i;
        let chunk_header_line = self.line(self.i);
        self.i += 1;
        let chunk_header = match_hunk_header(&chunk_header_line);

        let number = |capture: &Option<JsStr>, missing: f64| match capture {
            Some(text) => string_to_number(text),
            None => missing,
        };
        let mut old_start = number(&chunk_header.0, f64::NAN);
        let mut old_lines = number(&chunk_header.1, 1.0);
        let mut new_start = number(&chunk_header.2, f64::NAN);
        let mut new_lines = number(&chunk_header.3, 1.0);
        let mut lines: Vec<JsStr> = Vec::new();

        // Unified Diff Format quirk: If the chunk size is 0, the first number is one lower than
        // one would expect. https://www.artima.com/weblogs/viewpost.jsp?thread=164293
        if old_lines == 0.0 {
            old_start += 1.0;
        }
        if new_lines == 0.0 {
            new_start += 1.0;
        }

        let mut add_count = 0.0;
        let mut remove_count = 0.0;
        while self.i < self.diffstr.len()
            && (remove_count < old_lines
                || add_count < new_lines
                || self.line(self.i).starts_with_str("\\"))
        {
            let line = self.line(self.i);
            let operation = if line.is_empty() && self.i != self.diffstr.len() - 1 {
                Some(SPACE)
            } else {
                line.at(0)
            };
            match operation {
                Some(PLUS) => {
                    lines.push(line.clone());
                    add_count += 1.0;
                }
                Some(MINUS) => {
                    lines.push(line.clone());
                    remove_count += 1.0;
                }
                Some(SPACE) => {
                    lines.push(line.clone());
                    add_count += 1.0;
                    remove_count += 1.0;
                }
                Some(BACKSLASH) => lines.push(line.clone()),
                _ => {
                    let mut message = JsStr::from(format!(
                        "Hunk at line {} contained invalid line ",
                        chunk_header_index + 1
                    ));
                    message.push(&line);
                    return Err(JsError::error(message));
                }
            }
            self.i += 1;
        }

        // Handle the empty block count case
        if add_count == 0.0 && new_lines == 1.0 {
            new_lines = 0.0;
        }
        if remove_count == 0.0 && old_lines == 1.0 {
            old_lines = 0.0;
        }

        // Perform sanity checking
        if add_count != new_lines {
            return Err(JsError::error(format!(
                "Added line count did not match for hunk at line {}",
                chunk_header_index + 1
            )));
        }
        if remove_count != old_lines {
            return Err(JsError::error(format!(
                "Removed line count did not match for hunk at line {}",
                chunk_header_index + 1
            )));
        }

        // Check for extra hunk-body-like lines after the declared line counts were exhausted. If
        // the very next line starts with ' ', '+', or '-', the hunk's line counts were probably
        // wrong - unless it's a file header (--- or +++), which legitimately appears immediately
        // after a hunk in multi-file diffs without Index lines.
        if self.i < self.diffstr.len() {
            let line = self.line(self.i);
            if !line.is_empty()
                && matches!(line.at(0), Some(PLUS) | Some(SPACE) | Some(MINUS))
                && !is_file_header(&line)
            {
                return Err(JsError::error(format!(
                    "Hunk at line {} has more lines than expected (expected {} old lines and {} new lines)",
                    chunk_header_index + 1,
                    number_to_string(old_lines),
                    number_to_string(new_lines)
                )));
            }
        }

        Ok(Hunk::new(old_start, old_lines, new_start, new_lines, lines))
    }
}

/// `line.split(/@@ -(\d+)(?:,(\d+))? \+(\d+)(?:,(\d+))? @@/)`: the four captures of the first
/// match, if there is one.
#[allow(clippy::type_complexity)]
fn match_hunk_header(line: &JsStr) -> (Option<JsStr>, Option<JsStr>, Option<JsStr>, Option<JsStr>) {
    for start in 0..=line.len() {
        if let Some(captures) = match_hunk_header_at(line, start) {
            return captures;
        }
    }
    (None, None, None, None)
}

#[allow(clippy::type_complexity)]
fn match_hunk_header_at(
    line: &JsStr,
    start: usize,
) -> Option<(Option<JsStr>, Option<JsStr>, Option<JsStr>, Option<JsStr>)> {
    let mut position = start;
    let literal = |text: &str, position: &mut usize| -> bool {
        let text = JsStr::from(text);
        if line.slice(*position, *position + text.len()) == text {
            *position += text.len();
            true
        } else {
            false
        }
    };
    let digits = |position: &mut usize| -> Option<JsStr> {
        let begin = *position;
        while line.at(*position).is_some_and(is_digit) {
            *position += 1;
        }
        if *position == begin {
            None
        } else {
            Some(line.slice(begin, *position))
        }
    };

    if !literal("@@ -", &mut position) {
        return None;
    }
    let old_start = digits(&mut position)?;
    let mut old_lines = None;
    if literal(",", &mut position) {
        old_lines = Some(digits(&mut position)?);
    }
    if !literal(" +", &mut position) {
        return None;
    }
    let new_start = digits(&mut position)?;
    let mut new_lines = None;
    if literal(",", &mut position) {
        new_lines = Some(digits(&mut position)?);
    }
    if !literal(" @@", &mut position) {
        return None;
    }
    Some((Some(old_start), old_lines, Some(new_start), new_lines))
}

/// `text.split('\t', 2)`: the text before the first tab, and the text between the first and the
/// second tab.
fn split_once_on_tab(text: &JsStr) -> (JsStr, Option<JsStr>) {
    let tab = JsStr::from("\t");
    match text.index_of(&tab, 0) {
        Some(index) => {
            let rest = text.from_index(index + 1);
            let second = match rest.index_of(&tab, 0) {
                Some(end) => rest.slice(0, end),
                None => rest,
            };
            (text.slice(0, index), Some(second))
        }
        None => (text.clone(), None),
    }
}

/// `fileName.replace(/\\\\/g, '\\')`.
fn unescape_double_backslashes(text: &JsStr) -> JsStr {
    let units = text.units();
    let mut out = JsStr::new();
    let mut i = 0;
    while i < units.len() {
        if units[i] == 0x5c && units.get(i + 1) == Some(&0x5c) {
            out.push_unit(0x5c);
            i += 2;
        } else {
            out.push_unit(units[i]);
            i += 1;
        }
    }
    out
}

/// Parses the old and new filenames from a `diff --git` header line.
///
/// The format is `diff --git a/<old-path> b/<new-path>`. When filenames contain special
/// characters, Git quotes them with C-style escaping.
///
/// A pathological case exists in which we cannot reliably determine the paths from the header:
/// when the two paths differ, are both unquoted, and at least one of them includes the substring
/// ` b/`. In that case the header is inherently ambiguous and we pick one interpretation; a patch
/// genuinely output by Git will also carry `rename from`/`rename to` or `copy from`/`copy to`
/// headers, which the caller parses and which override what we return.
///
/// Returns `None` if the header can't be parsed at all.
fn parse_git_diff_header(line: &JsStr) -> Option<(JsStr, JsStr)> {
    // Strip the "diff --git " prefix
    let rest = line.from_index(JsStr::from("diff --git ").len());

    // Handle quoted paths: "a/path" "b/path". Git quotes paths when they contain characters like
    // newlines, tabs, backslashes, or double quotes (but notably not spaces).
    if rest.starts_with_str("\"") {
        let old_path = parse_quoted_file_name(&rest)?;
        let after_old = rest.from_index(old_path.raw_length + 1); // +1 for space
        let new_file_name = if after_old.starts_with_str("\"") {
            parse_quoted_file_name(&after_old)?.file_name
        } else {
            after_old
        };
        return Some((old_path.file_name, new_file_name));
    }

    // Check if the second path is quoted, e.g. diff --git a/simple "b/renamed\nnewline.txt"
    if let Some(quote_index) = rest.index_of(&JsStr::from("\""), 0) {
        if quote_index > 0 {
            let old_file_name = rest.slice(0, quote_index - 1);
            let new_path = parse_quoted_file_name(&rest.from_index(quote_index))?;
            return Some((old_file_name, new_path.file_name));
        }
    }

    // Unquoted paths. Find all occurrences of " b/" and split on the middle one. When old and new
    // names are the same (which is the only case where we can't rely on extended headers later in
    // the patch so HAVE to get this right), this will always be the correct split.
    if rest.starts_with_str("a/") {
        let mut splits = Vec::new();
        let mut index = 0;
        while let Some(found) = rest.index_of(&JsStr::from(" b/"), index + 1) {
            splits.push(found);
            index = found;
        }
        if !splits.is_empty() {
            let mid = splits[splits.len() / 2];
            return Some((rest.slice(0, mid), rest.from_index(mid + 1)));
        }
    }

    // Fallback: can't parse
    None
}

/// If `text` starts with a double quote, unquotes it using C-style escape rules (as used by Git).
/// Otherwise returns `text` as-is.
fn unquote_if_quoted(text: &JsStr) -> JsStr {
    if text.starts_with_str("\"") {
        if let Some(parsed) = parse_quoted_file_name(text) {
            return parsed.file_name;
        }
    }
    text.clone()
}

struct QuotedFileName {
    file_name: JsStr,
    raw_length: usize,
}

/// Parses a C-style quoted filename as used by Git or GNU `diff -u`. Returns the unescaped
/// filename and the raw length consumed (including quotes).
fn parse_quoted_file_name(text: &JsStr) -> Option<QuotedFileName> {
    if !text.starts_with_str("\"") {
        return None;
    }
    let mut result = JsStr::new();
    let mut j = 1; // skip opening quote
    while j < text.len() {
        if text.unit_is(j, '"') {
            return Some(QuotedFileName {
                file_name: result,
                raw_length: j + 1,
            });
        }
        if text.unit_is(j, '\\') && j + 1 < text.len() {
            j += 1;
            match text.at(j).unwrap_or(0) {
                unit if unit == 'a' as u16 => result.push_unit(0x07),
                unit if unit == 'b' as u16 => result.push_unit(0x08),
                unit if unit == 'f' as u16 => result.push_unit(0x0c),
                unit if unit == 'n' as u16 => result.push_unit(0x0a),
                unit if unit == 'r' as u16 => result.push_unit(0x0d),
                unit if unit == 't' as u16 => result.push_unit(0x09),
                unit if unit == 'v' as u16 => result.push_unit(0x0b),
                0x5c => result.push_unit(0x5c),
                0x22 => result.push_unit(0x22),
                unit if (0x30..=0x37).contains(&unit) => {
                    // C-style octal escapes represent raw bytes. Collect consecutive
                    // octal-escaped bytes and decode as UTF-8. Validate that we have a full
                    // 3-digit octal escape
                    if j + 2 >= text.len()
                        || !is_octal_digit(text.at(j + 1))
                        || !is_octal_digit(text.at(j + 2))
                    {
                        return None;
                    }
                    let mut bytes = vec![octal_value(text, j, 3)];
                    j += 3;
                    while text.unit_is(j, '\\') && is_octal_digit(text.at(j + 1)) {
                        if j + 3 >= text.len()
                            || !is_octal_digit(text.at(j + 2))
                            || !is_octal_digit(text.at(j + 3))
                        {
                            return None;
                        }
                        bytes.push(octal_value(text, j + 1, 3));
                        j += 4;
                    }
                    result.push(&decode_utf8(&bytes));
                    continue; // j already points at the next character
                }
                // Note that in C, there are also three kinds of hex escape sequences: \xhh,
                // \uhhhh and \Uhhhhhhhh. We do not bother to parse them here because, so far as
                // we know, they are never emitted by any tools that generate unified diff format
                // diffs, and so for now jsdiff does not consider them legal.
                _ => return None,
            }
        } else {
            result.push_unit(text.at(j).unwrap_or(0));
        }
        j += 1;
    }
    // Unterminated quote
    None
}

fn is_octal_digit(unit: Option<u16>) -> bool {
    unit.is_some_and(|unit| (0x30..=0x37).contains(&unit))
}

fn octal_value(text: &JsStr, start: usize, length: usize) -> u8 {
    let mut value = 0u32;
    for offset in 0..length {
        let digit = text.at(start + offset).unwrap_or(0x30);
        value = value * 8 + u32::from(digit.saturating_sub(0x30));
    }
    value as u8
}

/// `new TextDecoder('utf-8').decode(bytes)`: malformed sequences become U+FFFD and a leading byte
/// order mark is dropped.
fn decode_utf8(bytes: &[u8]) -> JsStr {
    let text = JsStr::from_utf8_lossy(bytes);
    if text.at(0) == Some(0xfeff) {
        text.from_index(1)
    } else {
        text
    }
}
