//! Compiling regular expressions with the behaviour of Go's `regexp`
//! package. Go and Rust both implement RE2 syntax, but they differ in two
//! ways that are visible to an expression: Go accepts a few forms Rust
//! rejects, such as a literal `{`, and its Perl character classes are ASCII
//! only. The pattern is therefore checked and rewritten before it is handed
//! to the `regex` crate, and failures are reported with Go's wording.

/// Compiles a regular expression, reporting the error text of Go's `regexp`
/// package.
pub fn compile(pattern: &str) -> Result<regex::Regex, String> {
    let translated = check_regexp(pattern)
        .map_err(|(reason, expr)| format!("error parsing regexp: {reason}: `{expr}`"))?;
    regex::Regex::new(&translated).map_err(|_| {
        format!("error parsing regexp: invalid or unsupported Perl syntax: `{pattern}`")
    })
}

/// The error codes of `regexp/syntax` that this port can reproduce, together
/// with the offending sub-expression.
type RegexpFailure<'a> = (&'static str, &'a str);

/// The escapes Go's parser accepts after a backslash, besides punctuation.
const REGEXP_ESCAPES: &str = "afnrtvdDsSwWbBAzpPxQE";

/// Go's limit on a repetition count.
const REGEXP_MAX_REPEAT: u32 = 1000;

/// Validates a pattern the way `regexp/syntax` does and returns a pattern
/// that Rust's `regex` crate accepts for the same language.
fn check_regexp(pattern: &str) -> Result<String, RegexpFailure<'_>> {
    let bytes = pattern.as_bytes();
    let mut out = String::with_capacity(pattern.len());
    let mut depth = 0i32;
    let mut i = 0usize;
    let mut has_operand = false;
    let mut last_repeat: Option<usize> = None;

    while i < bytes.len() {
        match bytes[i] {
            b'\\' => {
                if i + 1 >= bytes.len() {
                    return Err(("trailing backslash at end of expression", ""));
                }
                let escape = bytes[i + 1];
                let valid = escape.is_ascii_punctuation()
                    || (b'0'..=b'7').contains(&escape)
                    || REGEXP_ESCAPES.as_bytes().contains(&escape);
                if !valid {
                    return Err(("invalid escape sequence", &pattern[i..i + 2]));
                }
                // Go quotes everything between `\Q` and `\E`, which Rust does
                // not support, so the literal text is escaped instead.
                if escape == b'Q' {
                    let literal = &pattern[i + 2..];
                    let (literal, rest) = match literal.find("\\E") {
                        Some(offset) => (&literal[..offset], i + 2 + offset + 2),
                        None => (literal, pattern.len()),
                    };
                    out.push_str(&regex::escape(literal));
                    has_operand = true;
                    last_repeat = None;
                    i = rest;
                    continue;
                }
                if escape == b'E' {
                    i += 2;
                    continue;
                }
                // A Unicode class carries a braced name that must survive the
                // brace handling below.
                if escape == b'p' || escape == b'P' {
                    let end = unicode_class_end(pattern, i);
                    out.push_str(&pattern[i..end]);
                    has_operand = true;
                    last_repeat = None;
                    i = end;
                    continue;
                }
                out.push_str(&translate_escape(&pattern[i..i + 2], false));
                has_operand = true;
                last_repeat = None;
                i += 2;
            }
            b'[' => {
                let end = class_end(pattern, i).ok_or(("missing closing ]", &pattern[i..]))?;
                check_class_ranges(pattern, i, end)?;
                out.push_str(&translate_class(&pattern[i..end]));
                has_operand = true;
                last_repeat = None;
                i = end;
            }
            b'(' => {
                if let Some(rest) = pattern[i..].strip_prefix("(?") {
                    let (group, opens) = group_prefix(rest).ok_or((
                        "invalid or unsupported Perl syntax",
                        &pattern[i..(i + 3).min(pattern.len())],
                    ))?;
                    out.push_str(&pattern[i..i + 2 + group]);
                    i += 2 + group;
                    if opens {
                        depth += 1;
                    }
                    has_operand = !opens;
                    last_repeat = None;
                    continue;
                }
                depth += 1;
                has_operand = false;
                last_repeat = None;
                out.push('(');
                i += 1;
            }
            b')' => {
                depth -= 1;
                if depth < 0 {
                    return Err(("unexpected )", pattern));
                }
                has_operand = true;
                last_repeat = None;
                out.push(')');
                i += 1;
            }
            b'|' => {
                has_operand = false;
                last_repeat = None;
                out.push('|');
                i += 1;
            }
            b'*' | b'+' | b'?' => {
                if let Some(start) = last_repeat {
                    return Err(("invalid nested repetition operator", &pattern[start..i + 1]));
                }
                if !has_operand {
                    return Err((
                        "missing argument to repetition operator",
                        &pattern[i..i + 1],
                    ));
                }
                // A `?` directly after a repetition makes it non-greedy.
                last_repeat = if bytes[i] == b'?' { None } else { Some(i) };
                has_operand = false;
                out.push(bytes[i] as char);
                i += 1;
            }
            b'{' => match repeat_spec(pattern, i) {
                Some((end, min, max)) => {
                    if let Some(start) = last_repeat {
                        return Err(("invalid nested repetition operator", &pattern[start..end]));
                    }
                    if !has_operand {
                        return Err(("missing argument to repetition operator", &pattern[i..end]));
                    }
                    if min > REGEXP_MAX_REPEAT
                        || max.map(|max| max > REGEXP_MAX_REPEAT || max < min) == Some(true)
                    {
                        return Err(("invalid repeat count", &pattern[i..end]));
                    }
                    last_repeat = Some(i);
                    has_operand = false;
                    out.push_str(&pattern[i..end]);
                    i = end;
                }
                None => {
                    // Go treats an incomplete repetition as a literal brace.
                    out.push_str("\\{");
                    has_operand = true;
                    last_repeat = None;
                    i += 1;
                }
            },
            b'}' => {
                out.push_str("\\}");
                has_operand = true;
                last_repeat = None;
                i += 1;
            }
            _ => {
                let c = pattern[i..].chars().next().unwrap_or('\0');
                out.push(c);
                has_operand = true;
                last_repeat = None;
                i += c.len_utf8();
            }
        }
    }
    if depth > 0 {
        return Err(("missing closing )", pattern));
    }
    Ok(out)
}

/// The index just past a `\p{Name}` or `\pN` Unicode class at `start`.
fn unicode_class_end(pattern: &str, start: usize) -> usize {
    let bytes = pattern.as_bytes();
    if bytes.get(start + 2) == Some(&b'{') {
        return match pattern[start + 2..].find('}') {
            Some(offset) => start + 2 + offset + 1,
            None => pattern.len(),
        };
    }
    (start + 3).min(pattern.len())
}

/// Go's Perl classes are ASCII only, while Rust's are Unicode aware, so they
/// are rewritten to the ranges RE2 defines.
fn translate_escape(escape: &str, in_class: bool) -> String {
    let (outside, inside) = match escape {
        "\\d" => ("[0-9]", "0-9"),
        "\\D" => ("[^0-9]", ""),
        "\\w" => ("[0-9A-Za-z_]", "0-9A-Za-z_"),
        "\\W" => ("[^0-9A-Za-z_]", ""),
        "\\s" => ("[\\t\\n\\f\\r ]", "\\t\\n\\f\\r "),
        "\\S" => ("[^\\t\\n\\f\\r ]", ""),
        // Word boundaries are ASCII in Go as well.
        "\\b" => ("(?-u:\\b)", ""),
        "\\B" => ("(?-u:\\B)", ""),
        other => return other.to_string(),
    };
    if in_class && !inside.is_empty() {
        return inside.to_string();
    }
    if in_class {
        // A negated class inside a class cannot be expanded; Rust's own
        // meaning is the closest available.
        return escape.to_string();
    }
    outside.to_string()
}

/// Rewrites the Perl classes inside a character class.
fn translate_class(class: &str) -> String {
    let bytes = class.as_bytes();
    let mut out = String::with_capacity(class.len());
    let mut i = 0usize;
    while i < bytes.len() {
        if bytes[i] == b'\\' && i + 1 < bytes.len() {
            if bytes[i + 1] == b'p' || bytes[i + 1] == b'P' {
                let end = unicode_class_end(class, i);
                out.push_str(&class[i..end]);
                i = end;
                continue;
            }
            out.push_str(&translate_escape(&class[i..i + 2], true));
            i += 2;
            continue;
        }
        let c = class[i..].chars().next().unwrap_or('\0');
        out.push(c);
        i += c.len_utf8();
    }
    out
}

/// The index just past the `]` that closes the class starting at `start`.
fn class_end(pattern: &str, start: usize) -> Option<usize> {
    let bytes = pattern.as_bytes();
    let mut i = start + 1;
    if bytes.get(i) == Some(&b'^') {
        i += 1;
    }
    if bytes.get(i) == Some(&b']') {
        i += 1;
    }
    while i < bytes.len() {
        match bytes[i] {
            b'\\' => i += 2,
            b']' => return Some(i + 1),
            _ => i += 1,
        }
    }
    None
}

/// Rejects ranges whose bounds are out of order, like `[z-a]`.
fn check_class_ranges(pattern: &str, start: usize, end: usize) -> Result<(), RegexpFailure<'_>> {
    let class = &pattern[start + 1..end - 1];
    let chars: Vec<char> = class.chars().collect();
    let mut i = 0usize;
    while i < chars.len() {
        if chars[i] == '\\' {
            i += 2;
            continue;
        }
        if i + 2 < chars.len() && chars[i + 1] == '-' && chars[i + 2] != ']' {
            if chars[i + 2] == '\\' {
                i += 4;
                continue;
            }
            if chars[i] > chars[i + 2] {
                let range_start = start
                    + 1
                    + class
                        .char_indices()
                        .nth(i)
                        .map(|(offset, _)| offset)
                        .unwrap_or(0);
                let range_end = range_start + chars[i].len_utf8() + 1 + chars[i + 2].len_utf8();
                return Err((
                    "invalid character class range",
                    &pattern[range_start..range_end],
                ));
            }
            i += 3;
            continue;
        }
        i += 1;
    }
    Ok(())
}

/// The length of a `(?...` group prefix and whether it opens a group, or
/// `None` when Go rejects the prefix.
fn group_prefix(rest: &str) -> Option<(usize, bool)> {
    let bytes = rest.as_bytes();
    if bytes.first() == Some(&b'P') || bytes.first() == Some(&b'<') {
        let skip = usize::from(bytes[0] == b'P');
        if rest[skip..].starts_with('<') {
            let end = rest[skip + 1..].find('>')?;
            return Some((skip + 1 + end + 1, true));
        }
        return None;
    }
    // A flag setting, `(?flags)`, or a flag group, `(?flags:`.
    let mut i = 0usize;
    while i < bytes.len() && b"imsU-".contains(&bytes[i]) {
        i += 1;
    }
    match bytes.get(i) {
        Some(b')') => Some((i + 1, false)),
        Some(b':') => Some((i + 1, true)),
        _ => None,
    }
}

/// Parses `{n}`, `{n,}` or `{n,m}` at `start`.
fn repeat_spec(pattern: &str, start: usize) -> Option<(usize, u32, Option<u32>)> {
    let bytes = pattern.as_bytes();
    let mut i = start + 1;
    let digits_start = i;
    while i < bytes.len() && bytes[i].is_ascii_digit() {
        i += 1;
    }
    if i == digits_start {
        return None;
    }
    let min: u32 = pattern[digits_start..i].parse().unwrap_or(u32::MAX);
    let mut max = Some(min);
    if bytes.get(i) == Some(&b',') {
        i += 1;
        let max_start = i;
        while i < bytes.len() && bytes[i].is_ascii_digit() {
            i += 1;
        }
        max = if i == max_start {
            None
        } else {
            Some(pattern[max_start..i].parse().unwrap_or(u32::MAX))
        };
    }
    if bytes.get(i) != Some(&b'}') {
        return None;
    }
    Some((i + 1, min, max))
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn reports_go_error_messages() {
        let cases: &[(&str, &str)] = &[
            ("(", "error parsing regexp: missing closing ): `(`"),
            ("a)", "error parsing regexp: unexpected ): `a)`"),
            ("[[", "error parsing regexp: missing closing ]: `[[`"),
            (
                "*a",
                "error parsing regexp: missing argument to repetition operator: `*`",
            ),
            (
                "a**",
                "error parsing regexp: invalid nested repetition operator: `**`",
            ),
            (
                "a{1000000}",
                "error parsing regexp: invalid repeat count: `{1000000}`",
            ),
            (
                "[z-a]",
                "error parsing regexp: invalid character class range: `z-a`",
            ),
            (
                "\\q",
                "error parsing regexp: invalid escape sequence: `\\q`",
            ),
            (
                "(?!a)",
                "error parsing regexp: invalid or unsupported Perl syntax: `(?!`",
            ),
        ];
        for (pattern, want) in cases {
            assert_eq!(
                compile(pattern).err().as_deref(),
                Some(*want),
                "pattern {pattern}"
            );
        }
    }

    #[test]
    fn accepts_the_forms_go_accepts() {
        // A brace that does not start a repetition is a literal.
        assert!(compile("a{").expect("a{").is_match("a{"));
        assert!(compile("{}").expect("{}").is_match("{}"));
        // Perl classes are ASCII only.
        assert!(!compile("\\w").expect("\\w").is_match("\u{c9}"));
        assert!(compile("\\w").expect("\\w").is_match("a"));
        assert!(!compile("\\d").expect("\\d").is_match("\u{ff11}"));
        // Unicode classes and quoting still work.
        assert!(compile("\\p{L}").expect("class").is_match("\u{c9}"));
        assert!(compile("\\Qa+b\\E").expect("quoted").is_match("a+b"));
        assert!(compile("(?i)a").expect("flags").is_match("A"));
    }
}
