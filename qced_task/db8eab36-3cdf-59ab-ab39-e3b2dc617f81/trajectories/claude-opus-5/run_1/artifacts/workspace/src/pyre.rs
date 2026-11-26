//! A thin layer over [`fancy_regex`] that reproduces Python's `re` semantics.
//!
//! Three differences between Python's dialect and the one `fancy-regex` accepts
//! matter for this port and are dealt with here:
//!
//! * Python's character classes are defined over different code point sets.
//!   `\w` is `[_\p{L}\p{Nd}\p{Nl}\p{No}]` and `\s` additionally contains the
//!   information separators `U+001C`..`U+001F`. The constants below spell them
//!   out so patterns can embed the exact classes.
//! * Without `re.MULTILINE`, Python's `$` also matches just before a trailing
//!   newline, whereas `fancy-regex` only matches at the very end. Patterns that
//!   need the Python meaning spell it `(?=\n?\z)`, for which [`EOS`] is provided.
//! * Python iterates matches by restarting the search at the end of the previous
//!   match, advancing one character when that match was empty. [`find_iter`] and
//!   [`replace_all`] implement exactly that loop.
//!
//! All offsets are byte offsets into the subject string, which is how
//! Python-Markdown uses them too: every index it computes is only ever used to
//! slice the same string again.

use fancy_regex::{Captures, Regex};

/// Body of Python's `\w` character class.
pub const W: &str = r"_\p{L}\p{Nd}\p{Nl}\p{No}";

/// Body of Python's `\s` character class.
pub const S: &str = "\\t\\n\\x0b\\f\\r\\x1c-\\x1f \u{85}\u{a0}\u{1680}\
                     \u{2000}-\u{200a}\u{2028}\u{2029}\u{202f}\u{205f}\u{3000}";

/// Python's `$` outside of `re.MULTILINE`.
pub const EOS: &str = r"(?=\n?\z)";

/// Python's `\b`, expressed with Python's definition of a word character.
pub const B: &str = r"(?:(?<![_\p{L}\p{Nd}\p{Nl}\p{No}])(?=[_\p{L}\p{Nd}\p{Nl}\p{No}])|(?<=[_\p{L}\p{Nd}\p{Nl}\p{No}])(?![_\p{L}\p{Nd}\p{Nl}\p{No}]))";

/// Python's `\B`: a position which is not a word boundary.
pub const NOT_B: &str = r"(?:(?<=[_\p{L}\p{Nd}\p{Nl}\p{No}])(?=[_\p{L}\p{Nd}\p{Nl}\p{No}])|(?<![_\p{L}\p{Nd}\p{Nl}\p{No}])(?![_\p{L}\p{Nd}\p{Nl}\p{No}]))";

/// Compile a pattern that is known to be valid.
///
/// Every pattern in this crate is either a literal or built from
/// [`escape`]d text, so a compilation failure is a bug rather than
/// something a caller could handle.
pub fn compile(pattern: &str) -> Regex {
    match Regex::new(pattern) {
        Ok(re) => re,
        Err(e) => panic!("invalid regular expression {pattern:?}: {e}"),
    }
}

/// A single match with its capture group boundaries.
#[derive(Clone, Debug)]
pub struct Match {
    groups: Vec<Option<(usize, usize)>>,
    names: Vec<(String, usize)>,
}

impl Match {
    fn from_captures(caps: &Captures<'_, str>, names: &[(String, usize)]) -> Match {
        Match {
            groups: (0..caps.len())
                .map(|i| caps.get(i).map(|m| (m.start(), m.end())))
                .collect(),
            names: names.to_vec(),
        }
    }

    /// Byte range of a group, or `None` when the group did not participate.
    pub fn span(&self, group: usize) -> Option<(usize, usize)> {
        self.groups.get(group).copied().flatten()
    }

    /// Start of group 0.
    pub fn start(&self) -> usize {
        self.groups[0].expect("group 0 always participates").0
    }

    /// End of group 0.
    pub fn end(&self) -> usize {
        self.groups[0].expect("group 0 always participates").1
    }

    /// Start of a group; panics when the group did not participate.
    pub fn group_start(&self, group: usize) -> usize {
        self.span(group).expect("group did not participate").0
    }

    /// End of a group; panics when the group did not participate.
    pub fn group_end(&self, group: usize) -> usize {
        self.span(group).expect("group did not participate").1
    }

    /// Text of a group, or `None` when the group did not participate.
    pub fn group<'t>(&self, text: &'t str, group: usize) -> Option<&'t str> {
        self.span(group).map(|(s, e)| &text[s..e])
    }

    /// Text of group 0.
    pub fn as_str<'t>(&self, text: &'t str) -> &'t str {
        &text[self.start()..self.end()]
    }

    /// Byte range of a named group.
    pub fn name_span(&self, name: &str) -> Option<(usize, usize)> {
        let idx = self.names.iter().find(|(n, _)| n == name)?.1;
        self.span(idx)
    }

    /// Text of a named group.
    pub fn name<'t>(&self, text: &'t str, name: &str) -> Option<&'t str> {
        self.name_span(name).map(|(s, e)| &text[s..e])
    }

    /// Name of the highest numbered named group that participated.
    ///
    /// Stands in for Python's `Match.lastgroup`, which the emphasis parser uses
    /// to tell an opening delimiter from a closing one.
    pub fn last_group(&self) -> Option<&str> {
        self.names
            .iter()
            .filter(|(_, i)| self.span(*i).is_some())
            .max_by_key(|(_, i)| *i)
            .map(|(n, _)| n.as_str())
    }

    /// Number of groups, including group 0.
    pub fn group_count(&self) -> usize {
        self.groups.len()
    }
}

/// A compiled pattern together with its group names.
#[derive(Clone, Debug)]
pub struct Pattern {
    re: Regex,
    names: Vec<(String, usize)>,
}

impl Pattern {
    /// Compile `pattern`, which must be valid.
    pub fn new(pattern: &str) -> Pattern {
        let re = compile(pattern);
        let names = re
            .capture_names()
            .enumerate()
            .filter_map(|(i, n)| n.map(|n| (n.to_string(), i)))
            .collect();
        Pattern { re, names }
    }

    /// Python's `pattern.search(text, pos)`.
    pub fn search_at(&self, text: &str, pos: usize) -> Option<Match> {
        if pos > text.len() {
            return None;
        }
        match self.re.captures_from_pos(text, pos) {
            Ok(Some(caps)) => Some(Match::from_captures(&caps, &self.names)),
            _ => None,
        }
    }

    /// Python's `pattern.search(text)`.
    pub fn search(&self, text: &str) -> Option<Match> {
        self.search_at(text, 0)
    }

    /// Python's `pattern.match(text, pos)`: the match must begin at `pos`.
    pub fn match_at(&self, text: &str, pos: usize) -> Option<Match> {
        let m = self.search_at(text, pos)?;
        if m.start() == pos {
            Some(m)
        } else {
            None
        }
    }

    /// Python's `pattern.match(text)`.
    pub fn match_str(&self, text: &str) -> Option<Match> {
        self.match_at(text, 0)
    }

    /// `true` when the pattern matches anywhere in `text`.
    pub fn is_match(&self, text: &str) -> bool {
        self.search(text).is_some()
    }

    /// Python's `pattern.finditer(text)` starting at `pos`.
    pub fn find_iter(&self, text: &str, pos: usize) -> Vec<Match> {
        let mut out = Vec::new();
        let mut pos = pos;
        while pos <= text.len() {
            let Some(m) = self.search_at(text, pos) else {
                break;
            };
            let (start, end) = (m.start(), m.end());
            out.push(m);
            pos = if end > start {
                end
            } else {
                next_boundary(text, end)
            };
        }
        out
    }

    /// Python's `pattern.sub(repl, text)` with a callable replacement.
    ///
    /// Returning `None` from `repl` stands for a replacement function that
    /// returned `None`, which Python renders as the empty string.
    pub fn replace_all<F>(&self, text: &str, mut repl: F) -> String
    where
        F: FnMut(&Match) -> Option<String>,
    {
        let mut out = String::with_capacity(text.len());
        let mut last = 0usize;
        for m in self.find_iter(text, 0) {
            out.push_str(&text[last..m.start()]);
            if let Some(s) = repl(&m) {
                out.push_str(&s);
            }
            last = m.end();
        }
        out.push_str(&text[last..]);
        out
    }

    /// Python's `pattern.sub(literal, text)` for a replacement without
    /// backreferences.
    pub fn replace_all_str(&self, text: &str, repl: &str) -> String {
        self.replace_all(text, |_| Some(repl.to_string()))
    }

    /// Python's `pattern.split(text, maxsplit)` for a pattern without groups.
    pub fn split_once<'t>(&self, text: &'t str) -> (&'t str, Option<&'t str>) {
        match self.search(text) {
            Some(m) => (&text[..m.start()], Some(&text[m.end()..])),
            None => (text, None),
        }
    }
}

/// Byte offset of the character after `pos`, clamped to the end of `text`.
fn next_boundary(text: &str, pos: usize) -> usize {
    if pos >= text.len() {
        return pos + 1;
    }
    let mut i = pos + 1;
    while i < text.len() && !text.is_char_boundary(i) {
        i += 1;
    }
    i
}

/// The characters `re.escape` escapes, which is its `_special_chars_map`.
///
/// Note that `<` and `>` are not among them: in Python they are ordinary
/// characters, whereas in this dialect `\<` and `\>` are word boundary
/// assertions, so escaping them would change the meaning of a pattern.
const SPECIAL_CHARS: &str = "()[]{}?*+-|^$\\.&~# \t\n\r\u{b}\u{c}";

/// Python's `re.escape`.
pub fn escape(text: &str) -> String {
    let mut out = String::with_capacity(text.len());
    for c in text.chars() {
        if SPECIAL_CHARS.contains(c) {
            out.push('\\');
        }
        out.push(c);
    }
    out
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn empty_matches_advance_like_python() {
        let p = Pattern::new("x*");
        let found: Vec<&str> = p
            .find_iter("xaxb", 0)
            .iter()
            .map(|m| m.as_str("xaxb"))
            .collect();
        assert_eq!(found, vec!["x", "", "x", "", ""]);
    }

    #[test]
    fn match_at_is_anchored() {
        let p = Pattern::new("b");
        assert!(p.match_at("ab", 0).is_none());
        assert!(p.match_at("ab", 1).is_some());
    }

    #[test]
    fn last_group_reports_the_participating_name() {
        let p = Pattern::new("(?<a>x)|(?<b>y)");
        let m = p.search("y").unwrap();
        assert_eq!(m.last_group(), Some("b"));
    }

    #[test]
    fn python_word_class_excludes_combining_marks() {
        let p = Pattern::new(&format!("[{W}]+"));
        assert_eq!(p.search("ž9").unwrap().as_str("ž9"), "ž9");
        let p = Pattern::new(&format!("^[{W}]+$"));
        assert!(!p.is_match("a\u{300}"));
    }

    #[test]
    fn escape_matches_python() {
        assert_eq!(escape("a-b."), "a\\-b\\.");
        assert_eq!(escape("é"), "é");
        // `re.escape` leaves these alone, and so must this.
        assert_eq!(escape("<a>:/"), "<a>:/");
    }
}
