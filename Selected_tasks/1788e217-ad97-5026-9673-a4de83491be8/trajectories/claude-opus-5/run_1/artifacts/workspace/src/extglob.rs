// SPDX-License-Identifier: MIT
// Copyright (c) 2017-present, Jon Schlinkert.

//! Whether a repeated extglob is prone to catastrophic backtracking, and the
//! flat expression that can stand in for it.

use std::sync::OnceLock;

use crate::constants;
use crate::js::string::JsString;
use crate::options::Options;
use crate::regex::Regex;
use crate::utils;

/// `input.replace(/\\(.)/g, '$1')`
fn drop_escapes(input: &JsString) -> JsString {
    static REGEX: OnceLock<Regex> = OnceLock::new();
    REGEX
        .get_or_init(|| utils::regex(r"\\(.)"))
        .replace_all(input, |captures| match captures[1] {
            Some((start, end)) => input.slice(start, end),
            None => JsString::new(),
        })
}

/// Splits an extglob body at the `|` that are not inside brackets, parentheses
/// or quotes.
pub fn split_top_level(input: &JsString) -> Vec<JsString> {
    let mut parts = Vec::new();
    let mut bracket = 0;
    let mut paren = 0;
    let mut quote = 0;
    let mut value = JsString::new();
    let mut escaped = false;

    for ch in input.code_points() {
        if escaped {
            value += &ch;
            escaped = false;
            continue;
        }

        if ch == "\\" {
            value += &ch;
            escaped = true;
            continue;
        }

        if ch == "\"" {
            quote = if quote == 1 { 0 } else { 1 };
            value += &ch;
            continue;
        }

        if quote == 0 {
            if ch == "[" {
                bracket += 1;
            } else if ch == "]" && bracket > 0 {
                bracket -= 1;
            } else if bracket == 0 {
                if ch == "(" {
                    paren += 1;
                } else if ch == ")" && paren > 0 {
                    paren -= 1;
                } else if ch == "|" && paren == 0 {
                    parts.push(std::mem::take(&mut value));
                    continue;
                }
            }
        }

        value += &ch;
    }

    parts.push(value);
    parts
}

fn is_plain_branch(branch: &JsString) -> bool {
    let mut escaped = false;

    for ch in branch.code_points() {
        if escaped {
            escaped = false;
            continue;
        }

        if ch == "\\" {
            escaped = true;
            continue;
        }

        if ch.units().iter().any(|unit| {
            matches!(
                unit,
                0x3f | 0x2a | 0x2b | 0x40 | 0x21 | 0x28 | 0x29 | 0x5b | 0x5d | 0x7b | 0x7d
            )
        }) {
            return false;
        }
    }

    true
}

/// The literal a branch stands for, when it is one.
fn normalize_simple_branch(branch: &JsString) -> Option<JsString> {
    static REGEX: OnceLock<Regex> = OnceLock::new();
    let at_group = REGEX.get_or_init(|| utils::regex(r"^@\([^\\()[\]{}|]+\)$"));

    let mut value = branch.trim();
    while at_group.is_match(&value) {
        value = value.slice(2, value.len() - 1);
    }

    if !is_plain_branch(&value) {
        return None;
    }

    Some(drop_escapes(&value))
}

fn has_repeated_char_prefix_overlap(branches: &[JsString]) -> bool {
    let values: Vec<JsString> = branches
        .iter()
        .filter_map(normalize_simple_branch)
        .filter(|value| !value.is_empty())
        .collect();

    for i in 0..values.len() {
        for j in i + 1..values.len() {
            let a = &values[i];
            let b = &values[j];
            let ch = a.char_at(0);

            if ch.is_empty() || *a != ch.repeat(a.len()) || *b != ch.repeat(b.len()) {
                continue;
            }

            if a == b || a.starts_with_js(b) || b.starts_with_js(a) {
                return true;
            }
        }
    }

    false
}

/// A `+(...)` or `*(...)` at the start of `pattern`.
struct RepeatedExtglob {
    star: bool,
    body: JsString,
    end: usize,
}

fn parse_repeated_extglob(pattern: &JsString, require_end: bool) -> Option<RepeatedExtglob> {
    let first = pattern.at(0);
    if (first != Some(0x2b) && first != Some(0x2a)) || pattern.at(1) != Some(0x28) {
        return None;
    }

    let mut bracket = 0;
    let mut paren = 0;
    let mut quote = 0;
    let mut escaped = false;

    for i in 1..pattern.len() {
        let ch = pattern.at(i);

        if escaped {
            escaped = false;
            continue;
        }

        if ch == Some(0x5c) {
            escaped = true;
            continue;
        }

        if ch == Some(0x22) {
            quote = if quote == 1 { 0 } else { 1 };
            continue;
        }

        if quote == 1 {
            continue;
        }

        if ch == Some(0x5b) {
            bracket += 1;
            continue;
        }

        if ch == Some(0x5d) && bracket > 0 {
            bracket -= 1;
            continue;
        }

        if bracket > 0 {
            continue;
        }

        if ch == Some(0x28) {
            paren += 1;
            continue;
        }

        if ch == Some(0x29) {
            paren -= 1;

            if paren == 0 {
                if require_end && i != pattern.len() - 1 {
                    return None;
                }

                return Some(RepeatedExtglob {
                    star: first == Some(0x2a),
                    body: pattern.slice(2, i),
                    end: i,
                });
            }
        }
    }

    None
}

fn build_char_class_star(chars: &[JsString]) -> JsString {
    let mut source = JsString::new();
    if chars.len() == 1 {
        source += &utils::escape_regex(&chars[0]);
    } else {
        source += "[";
        for ch in chars {
            source += &utils::escape_regex(ch);
        }
        source += "]";
    }
    source += "*";
    source
}

/// The single characters a chain of `*(...)` repeats, when it is one.
fn star_extglob_sequence_chars(pattern: &JsString) -> Option<Vec<JsString>> {
    let mut index = 0;
    let mut chars = Vec::new();

    while index < pattern.len() {
        let found = parse_repeated_extglob(&pattern.slice_from(index), false)?;
        if !found.star {
            return None;
        }

        let branches: Vec<JsString> = split_top_level(&found.body)
            .iter()
            .map(JsString::trim)
            .collect();
        if branches.len() != 1 {
            return None;
        }

        let branch = normalize_simple_branch(&branches[0])?;
        if branch.len() != 1 {
            return None;
        }

        chars.push(branch);
        index += found.end + 1;
    }

    if chars.is_empty() {
        return None;
    }

    Some(chars)
}

fn repeated_extglob_recursion(pattern: &JsString) -> usize {
    let mut depth = 0;
    let mut value = pattern.trim();
    let mut found = parse_repeated_extglob(&value, true);

    while let Some(repeated) = found {
        depth += 1;
        value = repeated.body.trim();
        found = parse_repeated_extglob(&value, true);
    }

    depth
}

/// Whether a repeated extglob is prone to catastrophic backtracking, and the
/// flat expression that can stand in for it.
pub struct Analysis {
    pub risky: bool,
    pub safe_output: Option<JsString>,
}

pub fn analyze_repeated_extglob(body: &JsString, options: &Options) -> Analysis {
    let safe = Analysis {
        risky: false,
        safe_output: None,
    };
    let risky = || Analysis {
        risky: true,
        safe_output: None,
    };

    if options.max_extglob_recursion.is_false() {
        return safe;
    }

    let max = match options.max_extglob_recursion.as_number() {
        Some(max) => max,
        None => constants::DEFAULT_MAX_EXTGLOB_RECURSION,
    };

    let branches: Vec<JsString> = split_top_level(body).iter().map(JsString::trim).collect();

    if branches.len() > 1
        && (branches.iter().any(JsString::is_empty)
            || branches.iter().any(is_only_wildcards)
            || has_repeated_char_prefix_overlap(&branches))
    {
        return risky();
    }

    // A repeated extglob is "risky" (prone to catastrophic backtracking) when a
    // branch is itself a `*(...)` sequence, since that nests an unbounded quantifier
    // inside the outer `+(...)`/`*(...)`. When *every* branch reduces to single
    // characters we can emit one flat, ReDoS-safe character class that preserves the
    // meaning of ALL branches (e.g. `+(*(a)|*(b))` -> `[ab]*`), rather than dropping
    // every branch but the first.
    let mut safe_chars: Vec<JsString> = Vec::new();
    let mut saw_star_sequence = false;
    let mut combinable = true;

    for branch in &branches {
        if let Some(chars) = star_extglob_sequence_chars(branch) {
            saw_star_sequence = true;
            safe_chars.extend(chars);
            continue;
        }

        match normalize_simple_branch(branch) {
            Some(literal) if literal.len() == 1 => {
                safe_chars.push(literal);
                continue;
            }
            _ => {}
        }

        combinable = false;

        if (repeated_extglob_recursion(branch) as f64) > max {
            return risky();
        }
    }

    if saw_star_sequence {
        if !combinable {
            return risky();
        }
        let mut unique: Vec<JsString> = Vec::new();
        for ch in safe_chars {
            if !unique.contains(&ch) {
                unique.push(ch);
            }
        }
        return Analysis {
            risky: true,
            safe_output: Some(build_char_class_star(&unique)),
        };
    }

    safe
}

/// `/^[*?]+$/.test(branch)`
pub fn is_only_wildcards(branch: &JsString) -> bool {
    !branch.is_empty()
        && branch
            .units()
            .iter()
            .all(|&unit| unit == 0x2a || unit == 0x3f)
}
