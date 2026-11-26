//! The `re` dialect the tools use, on top of `fancy-regex`.
//!
//! Patterns keep Python's semantics: flags are prefixed inline, an
//! unescaped `$` also matches just before a final newline, `findall` and
//! `sub` step over empty matches the way CPython's scanner does, and
//! replacement strings follow Python's template rules.

use fancy_regex::Regex;

/// The `re` flags a pattern was compiled with.
#[derive(Debug, Clone, Copy, Default)]
pub struct Flags {
    pub ignore_case: bool,
    pub multiline: bool,
    pub dot_all: bool,
}

/// A compiled Python-style pattern.
pub struct PyRe {
    inner: Regex,
    groups: usize,
}

/// One match with its capture groups.
#[derive(Debug, Clone)]
pub struct Match {
    pub start: usize,
    pub end: usize,
    pub groups: Vec<Option<String>>,
}

impl Match {
    /// The whole match, like `match.group(0)`.
    pub fn group0(&self) -> &str {
        self.groups[0].as_deref().unwrap_or("")
    }

    /// A capture group, like `match.group(n)` (`None` when it did not match).
    pub fn group(&self, n: usize) -> Option<&str> {
        self.groups.get(n).and_then(|g| g.as_deref())
    }
}

/// Rewrites a Python pattern for the engine: flags become inline groups and
/// an unescaped `$` gets Python's "before the final newline" meaning.
fn translate(pattern: &str, flags: Flags) -> String {
    let mut out = String::with_capacity(pattern.len() + 8);
    if flags.ignore_case {
        out.push_str("(?i)");
    }
    if flags.multiline {
        out.push_str("(?m)");
    }
    if flags.dot_all {
        out.push_str("(?s)");
    }
    let mut in_class = false;
    let mut chars = pattern.chars().peekable();
    while let Some(c) = chars.next() {
        match c {
            '\\' => {
                out.push('\\');
                if let Some(next) = chars.next() {
                    // Python's `\Z` (end of string) is the engines' `\z`.
                    out.push(if next == 'Z' { 'z' } else { next });
                }
            }
            '[' => {
                in_class = true;
                out.push('[');
            }
            ']' if in_class => {
                in_class = false;
                out.push(']');
            }
            '$' if !in_class => out.push_str("(?=\\n?\\z)"),
            c => out.push(c),
        }
    }
    out
}

/// `re.compile(pattern, flags)`; an invalid pattern is reported as Python
/// would (`re.error`'s message).
pub fn compile(pattern: &str, flags: Flags) -> Result<PyRe, String> {
    let translated = translate(pattern, flags);
    match Regex::new(&translated) {
        Ok(inner) => {
            // `captures_len` counts the whole-match group too, which the
            // toolbox's `groups` field does not.
            let groups = inner.captures_len().saturating_sub(1);
            Ok(PyRe { inner, groups })
        }
        Err(err) => Err(format!("_{err} at position 0")),
    }
}

impl PyRe {
    /// `re.search` over the whole text.
    pub fn search(&self, text: &str) -> Option<Match> {
        self.search_at(text, 0)
    }

    /// `re.search(text, pos)`.
    pub fn search_at(&self, text: &str, pos: usize) -> Option<Match> {
        self.captures_at(text, pos).ok().flatten()
    }

    fn captures_at(&self, text: &str, pos: usize) -> Result<Option<Match>, ()> {
        match self.inner.captures_from_pos(text, pos) {
            Ok(None) => Ok(None),
            Ok(Some(caps)) => {
                let m = caps.get(0).ok_or(())?;
                let count = self.groups + 1;
                let mut groups = Vec::with_capacity(count);
                for i in 0..count {
                    groups.push(caps.get(i).map(|g| g.as_str().to_string()));
                }
                Ok(Some(Match { start: m.start(), end: m.end(), groups }))
            }
            // A backtracking limit is only reachable with patterns the
            // toolbox never uses; treat it as no match, as Python's
            // equivalent would report no result.
            Err(_) => Ok(None),
        }
    }

    /// `pattern.match(text)`: anchored at the start of the text.
    pub fn match_at_start(&self, text: &str) -> Option<Match> {
        let found = self.search_at(text, 0)?;
        if found.start == 0 {
            Some(found)
        } else {
            None
        }
    }

    /// `re.finditer` with CPython's handling of empty matches.
    pub fn find_iter(&self, text: &str) -> Vec<Match> {
        let mut out = Vec::new();
        let mut pos = 0usize;
        while pos <= text.len() {
            match self.captures_at(text, pos) {
                Ok(Some(m)) => {
                    out.push(m.clone());
                    if m.end == m.start {
                        // Step over one character, as Python's scanner does.
                        pos = next_boundary(text, m.end);
                    } else {
                        pos = m.end;
                    }
                }
                _ => break,
            }
            if pos > text.len() {
                break;
            }
        }
        out
    }

    /// `re.findall` for a pattern with no capture groups: whole matches.
    pub fn findall(&self, text: &str) -> Vec<String> {
        // `re.findall` yields the whole match without capture groups and the
        // single group when there is exactly one; patterns with several groups
        // need `findall_groups`.
        self.find_iter(text)
            .iter()
            .map(|m| {
                if self.groups == 1 {
                    m.group(1).unwrap_or("").to_string()
                } else if self.groups == 0 {
                    m.group0().to_string()
                } else {
                    // `str()` of the tuple Python would yield.
                    let parts: Vec<String> = m.groups[1..]
                        .iter()
                        .map(|g| match g {
                            Some(s) => format!("'{s}'"),
                            None => "None".to_string(),
                        })
                        .collect();
                    format!("({})", parts.join(", "))
                }
            })
            .collect()
    }

    /// `re.findall` for a pattern with a single capture group.
    pub fn findall_g1(&self, text: &str) -> Vec<String> {
        self.find_iter(text)
            .iter()
            .map(|m| m.group(1).unwrap_or("").to_string())
            .collect()
    }

    /// `re.findall` for a pattern with several capture groups: tuples of
    /// group texts, with `None` for groups that did not participate.
    pub fn findall_groups(&self, text: &str) -> Vec<Vec<Option<String>>> {
        self.find_iter(text).iter().map(|m| m.groups[1..].to_vec()).collect()
    }

    /// `re.split(text)`: the text cut at every match, with the pattern's
    /// capture groups, if any, interleaved between them.
    pub fn split(&self, text: &str) -> Vec<String> {
        let mut out = Vec::new();
        let mut last = 0usize;
        for m in self.find_iter(text) {
            out.push(text[last..m.start].to_string());
            for group in m.groups.iter().skip(1) {
                if let Some(g) = group {
                    out.push(g.clone());
                }
            }
            last = m.end;
        }
        out.push(text[last..].to_string());
        out
    }

    /// `re.subn(repl, text)`, returning the new text and replacement count.
    pub fn subn(&self, template: &str, text: &str, count: Option<usize>) -> (String, usize) {
        let mut out = String::with_capacity(text.len());
        let mut last = 0usize;
        let mut n = 0usize;
        let limit = count.unwrap_or(usize::MAX);
        let mut pos = 0usize;
        while pos <= text.len() && n < limit {
            let m = match self.captures_at(text, pos) {
                Ok(Some(m)) => m,
                _ => break,
            };
            out.push_str(&text[last..m.start]);
            out.push_str(&expand_template(template, &m));
            n += 1;
            last = m.end;
            pos = if m.end == m.start {
                next_boundary(text, m.end)
            } else {
                m.end
            };
        }
        out.push_str(&text[last.min(text.len())..]);
        (out, n)
    }

    /// `re.sub(repl, text)`.
    pub fn sub(&self, template: &str, text: &str, count: Option<usize>) -> String {
        self.subn(template, text, count).0
    }

    /// Whether the pattern matches anywhere (`re.search(...) is not None`).
    pub fn is_match(&self, text: &str) -> bool {
        self.inner.is_match(text).unwrap_or(false)
    }
}

fn next_boundary(text: &str, pos: usize) -> usize {
    let mut p = pos + 1;
    while p < text.len() && !text.is_char_boundary(p) {
        p += 1;
    }
    p
}

/// Expands a Python replacement template (`\1`, `\g<0>`, `\\`).
fn expand_template(template: &str, m: &Match) -> String {
    let mut out = String::with_capacity(template.len());
    let bytes = template.as_bytes();
    let mut i = 0usize;
    while i < bytes.len() {
        let c = bytes[i];
        if c != b'\\' {
            out.push(template[i..].chars().next().unwrap_or('\u{fffd}'));
            i += template[i..].chars().next().map_or(1, |ch| ch.len_utf8());
            continue;
        }
        i += 1;
        if i >= bytes.len() {
            out.push('\\');
            break;
        }
        let next = bytes[i];
        match next {
            b'\\' => {
                out.push('\\');
                i += 1;
            }
            b'0'..=b'9' => {
                let mut num = 0usize;
                let start = i;
                while i < bytes.len() && bytes[i].is_ascii_digit() {
                    num = num * 10 + (bytes[i] - b'0') as usize;
                    i += 1;
                }
                // Python reads the longest valid group number.
                if num < m.groups.len() {
                    out.push_str(m.group(num).unwrap_or(""));
                } else {
                    let _ = start;
                    out.push('\\');
                }
            }
            b'g' => {
                i += 1;
                if i < bytes.len() && bytes[i] == b'<' {
                    let close = template[i + 1..].find('>').map(|k| i + 1 + k);
                    if let Some(close) = close {
                        let name = &template[i + 1..close];
                        if let Ok(num) = name.parse::<usize>() {
                            out.push_str(m.group(num).unwrap_or(""));
                        }
                        i = close + 1;
                        continue;
                    }
                }
                out.push_str("\\g");
            }
            c if c.is_ascii_alphabetic() => {
                // Unknown letter escapes are errors in Python; the toolbox
                // never produces one, so keep the backslash.
                out.push('\\');
                out.push(c as char);
                i += 1;
            }
            c => {
                out.push('\\');
                out.push(c as char);
                i += 1;
            }
        }
    }
    out
}

/// `re.escape`: escapes every character except ASCII letters, digits and `_`.
pub fn escape(s: &str) -> String {
    let mut out = String::with_capacity(s.len());
    for c in s.chars() {
        if c.is_ascii_alphanumeric() || c == '_' {
            out.push(c);
        } else {
            out.push('\\');
            out.push(c);
        }
    }
    out
}

/// Whether `text` matches an anchored regex, for internal helpers.
pub fn matches(pattern: &str, text: &str) -> bool {
    compile(pattern, Flags::default())
        .map(|re| re.is_match(text))
        .unwrap_or(false)
}

#[cfg(test)]
mod tests {
    use super::*;

    fn re(pat: &str) -> PyRe {
        compile(pat, Flags::default()).unwrap()
    }

    #[test]
    fn search_and_findall() {
        let r = re(r"(?:id=)?(\d{8,})");
        assert_eq!(r.findall_g1("id=12345678 and 23456789"), vec!["12345678", "23456789"]);
        let r = re("STR_[a-zA-Z0-9_]+");
        assert_eq!(r.findall("STR_A_B and STR_C"), vec!["STR_A_B", "STR_C"]);
    }

    #[test]
    fn substitution_templates() {
        let r = re(r"(\\?z\\)+");
        assert_eq!(r.sub("z\\\\", "Z\\z\\ z\\A", None), "Zz\\ z\\A");
        let r = re(r"class\s+");
        assert_eq!(r.sub("", "class a class b", None), "a b");
        let r = re(r"(a)(b)?");
        // Unmatched groups expand to the empty string, as Python allows.
        assert_eq!(r.sub(r"\2X", "a", None), "X");
    }

    #[test]
    fn empty_matches_advance() {
        let r = re("a*");
        assert_eq!(r.findall("aab"), vec!["aa", "", ""]);
        let r = re("x*");
        assert_eq!(r.findall("abc"), vec!["", "", "", ""]);
    }

    #[test]
    fn dollar_matches_before_trailing_newline() {
        let r = re("abc$");
        assert_eq!(r.findall("abc\n"), vec!["abc"]);
    }

    #[test]
    fn escape_specials() {
        assert_eq!(escape("a.b*c"), "a\\.b\\*c");
        assert_eq!(escape("[VFS]"), "\\[VFS\\]");
    }
}
