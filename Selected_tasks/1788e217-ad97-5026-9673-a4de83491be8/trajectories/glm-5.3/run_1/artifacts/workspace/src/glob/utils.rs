// SPDX-License-Identifier: MIT
// Copyright (c) 2017-present, Jon Schlinkert.

//! Utilities of the library, ported from `lib/utils.js`.

use super::constants::{glob_chars, GlobChars};
use crate::js::JString;

/// `utils.hasRegexChars(str)`: whether the string holds one of the characters
/// that are special in a regular expression outside a character class.
pub fn has_regex_chars(s: &JString) -> bool {
    // REGEX_SPECIAL_CHARS: /[-*+?.^${}(|)[\]]/
    s.as_units().iter().any(|&c| {
        matches!(
            c,
            0x2D | 0x2A
                | 0x2B
                | 0x3F
                | 0x2E
                | 0x5E
                | 0x24
                | 0x7B
                | 0x7D
                | 0x28
                | 0x7C
                | 0x29
                | 0x5B
                | 0x5D
        )
    })
}

/// `utils.isRegexChar(str)`: a one-character string that is special.
pub fn is_regex_char(s: &JString) -> bool {
    s.len() == 1 && has_regex_chars(s)
}

/// `utils.escapeRegex(str)`: backslash-escape the special characters.
pub fn escape_regex(s: &JString) -> JString {
    let mut out = JString::new();
    for &c in s.as_units() {
        if matches!(
            c,
            0x2D | 0x2A
                | 0x2B
                | 0x3F
                | 0x2E
                | 0x5E
                | 0x24
                | 0x7B
                | 0x7D
                | 0x28
                | 0x7C
                | 0x29
                | 0x5B
                | 0x5D
        ) {
            out.push_unit(0x5C);
        }
        out.push_unit(c);
    }
    out
}

/// `utils.toPosixSlashes(str)`: `str.replace(/\\(?![*+?^${}(|)[\]])/g, '/')`.
pub fn to_posix_slashes(s: &JString) -> JString {
    let mut out = JString::new();
    let units = s.as_units();
    let mut i = 0;
    while i < units.len() {
        if units[i] == 0x5C {
            // The lookahead: the next unit is not one of *+?^${}(|)[\].
            let next = units.get(i + 1).copied();
            let special = matches!(
                next,
                Some(0x2A)
                    | Some(0x2B)
                    | Some(0x3F)
                    | Some(0x5E)
                    | Some(0x24)
                    | Some(0x7B)
                    | Some(0x7D)
                    | Some(0x28)
                    | Some(0x7C)
                    | Some(0x29)
                    | Some(0x5B)
                    | Some(0x5D)
            );
            if !special {
                out.push_unit(0x2F);
                i += 1;
                continue;
            }
        }
        out.push_unit(units[i]);
        i += 1;
    }
    out
}

/// `utils.removeBackslashes(str)`:
/// `str.replace(/(?:\[.*?[^\\]\]|\\(?=.))/g, m => (m === '\\' ? '' : m))`.
///
/// Backslashes with a character after them are removed; bracket expressions
/// are left alone. The `.` of the pattern does not cross a line terminator.
pub fn remove_backslashes(s: &JString) -> JString {
    let units = s.as_units();
    let mut out = JString::new();
    let mut i = 0;
    while i < units.len() {
        if units[i] == 0x5C {
            // `\\(?=.)`: a backslash with any unit after it, except a line
            // terminator, which `.` does not match.
            match units.get(i + 1).copied() {
                Some(c) if !is_line_terminator(c) => {
                    i += 1;
                    continue;
                }
                _ => {
                    out.push_unit(units[i]);
                    i += 1;
                    continue;
                }
            }
        }
        if units[i] == 0x5B {
            // `\[.*?[^\\]\]`: the shortest bracket expression whose closing
            // bracket is preceded by a unit that is not a backslash. The `.` of
            // the pattern does not cross a line terminator.
            let mut closed = None;
            let mut p = i + 1;
            while p + 1 < units.len() {
                if p > i + 1 && is_line_terminator(units[p - 1]) {
                    break;
                }
                if units[p] != 0x5C && units[p + 1] == 0x5D {
                    closed = Some(p + 1);
                    break;
                }
                p += 1;
            }
            if let Some(closed) = closed {
                // The match is kept as it is.
                for &c in &units[i..=closed] {
                    out.push_unit(c);
                }
                i = closed + 1;
                continue;
            }
        }
        out.push_unit(units[i]);
        i += 1;
    }
    out
}

fn is_line_terminator(c: u16) -> bool {
    matches!(c, 0x0A | 0x0D | 0x2028 | 0x2029)
}

/// `utils.escapeLast(input, char, lastIdx)`: backslash-escape the last
/// unescaped occurrence of `char`.
pub fn escape_last(input: &JString, ch: u16, last_idx: Option<usize>) -> JString {
    let mut last_idx = last_idx;
    loop {
        let idx = input.last_index_of_unit(ch, last_idx);
        let Some(idx) = idx else {
            return input.clone();
        };
        if idx > 0 && input.unit(idx - 1) == Some(0x5C) {
            last_idx = Some(idx - 1);
            continue;
        }
        let mut out = JString::new();
        out.push_js(&input.slice(0, Some(idx as i32)));
        out.push_unit(0x5C);
        out.push_js(&input.slice(idx as i32, None));
        return out;
    }
}

/// `utils.removePrefix(input, state)`: strip a leading `./` into `state.prefix`.
pub fn remove_prefix(input: &JString, prefix: &mut JString) -> JString {
    if input.starts_with("./") {
        prefix.push_str("./");
        return input.slice(2, None);
    }
    input.clone()
}

/// `utils.wrapOutput(input, state, options)`: anchor the output of the fast
/// paths, and wrap it in a negation when the state is negated.
pub fn wrap_output(input: &JString, negated: bool, contains: bool) -> JString {
    let prepend = if contains { "" } else { "^" };
    let append = if contains { "" } else { "$" };
    let mut output = JString::new();
    output.push_str(prepend);
    output.push_str("(?:");
    output.push_js(input);
    output.push_str(")");
    output.push_str(append);
    if negated {
        let mut wrapped = JString::new();
        wrapped.push_str("(?:^(?!");
        wrapped.push_js(&output);
        wrapped.push_str(").*$)");
        return wrapped;
    }
    output
}

/// `str.replace(/\\/g, '/')`: every backslash becomes a slash.
pub fn replace_backslashes(s: &JString) -> JString {
    let units: Vec<u16> = s
        .as_units()
        .iter()
        .map(|&u| if u == 0x5C { 0x2F } else { u })
        .collect();
    JString::from_units(&units)
}

/// `str.replace(/^\.\//, '')`.
pub fn strip_leading_dot_slash(input: &JString) -> JString {
    let units = input.as_units();
    if units.len() >= 2 && units[0] == 0x2E && units[1] == 0x2F {
        JString::from_units(&units[2..])
    } else {
        input.clone()
    }
}

/// `utils.basename(path, { windows })`: the last path segment, which is
/// `undefined` when the path has none and ends in a separator.
pub fn basename(path: &JString, windows: bool) -> Option<JString> {
    let segs: Vec<JString> = if windows {
        // path.split(/[\\/]/)
        path.as_units()
            .split(|&c| c == 0x2F || c == 0x5C)
            .map(JString::from_units)
            .collect()
    } else {
        path.split_unit(0x2F)
    };
    let last = &segs[segs.len() - 1];
    if last.is_empty() {
        return segs.get(segs.len() - 2).cloned();
    }
    Some(last.clone())
}

/// The platform characters for a pattern: `constants.globChars(opts.windows)`.
pub fn platform_chars(win32: bool) -> GlobChars {
    glob_chars(win32)
}
