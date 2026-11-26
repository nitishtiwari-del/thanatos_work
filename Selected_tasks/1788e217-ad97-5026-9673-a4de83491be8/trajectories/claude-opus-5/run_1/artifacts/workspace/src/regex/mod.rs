//! Regular expressions with the behaviour of JavaScript's `RegExp` without the
//! `u` flag: the pattern grammar, the backtracking order and the case folding of
//! the specification, Annex B syntax included.

pub mod case;
mod exec;
pub mod parser;

use crate::js::string::JsString;
use exec::Matcher;
use parser::{Flags, Node, SyntaxError};

pub use exec::Captures;

/// A compiled pattern.
pub struct Regex {
    root: Node,
    group_count: usize,
    group_names: Vec<(JsString, usize)>,
    flags: Flags,
}

impl Regex {
    /// `new RegExp(source, flags)`
    pub fn new(source: &JsString, flags: &JsString) -> Result<Regex, SyntaxError> {
        let flags = parser::parse_flags(flags.units())?;
        let pattern = parser::parse(source.units(), flags)?;
        Ok(Regex {
            root: pattern.root,
            group_count: pattern.group_count,
            group_names: pattern.group_names,
            flags,
        })
    }

    pub fn group_count(&self) -> usize {
        self.group_count
    }

    pub fn group_names(&self) -> &[(JsString, usize)] {
        &self.group_names
    }

    pub fn flags(&self) -> Flags {
        self.flags
    }

    /// Matches at exactly `start`.
    pub fn match_at(&self, input: &JsString, start: usize) -> Option<Captures> {
        let matcher = Matcher {
            input: input.units(),
            flags: self.flags,
        };
        matcher.match_at(&self.root, self.group_count, start)
    }

    /// The first match at or after `from`.
    pub fn search(&self, input: &JsString, from: usize) -> Option<Captures> {
        (from..=input.len()).find_map(|at| self.match_at(input, at))
    }

    /// `regexp.test(input)` for a pattern without the `g` and `y` flags.
    pub fn is_match(&self, input: &JsString) -> bool {
        self.search(input, 0).is_some()
    }

    /// `input.replace(regexp, replacer)` with the `g` flag: every match is
    /// handed to `replacer`, which answers with the replacement.
    pub fn replace_all(
        &self,
        input: &JsString,
        mut replacer: impl FnMut(&Captures) -> JsString,
    ) -> JsString {
        let mut out = JsString::new();
        let mut copied = 0;
        let mut from = 0;
        while from <= input.len() {
            let captures = match self.search(input, from) {
                Some(captures) => captures,
                None => break,
            };
            let (start, end) = match captures[0] {
                Some(span) => span,
                None => break,
            };
            out.push_js(&input.slice(copied, start));
            out.push_js(&replacer(&captures));
            copied = end;
            from = if end == start { end + 1 } else { end };
        }
        out.push_js(&input.slice_from(copied));
        out
    }
}

/// A `RegExp` object: a pattern and its `lastIndex`.
pub struct RegExpObject {
    regex: Regex,
    pub last_index: usize,
}

impl RegExpObject {
    pub fn new(regex: Regex) -> Self {
        Self {
            regex,
            last_index: 0,
        }
    }

    pub fn regex(&self) -> &Regex {
        &self.regex
    }

    /// `regexp.exec(input)`
    pub fn exec(&mut self, input: &JsString) -> Option<Captures> {
        let flags = self.regex.flags;
        let stateful = flags.global || flags.sticky;
        let mut index = if stateful { self.last_index } else { 0 };
        loop {
            if index > input.len() {
                if stateful {
                    self.last_index = 0;
                }
                return None;
            }
            match self.regex.match_at(input, index) {
                Some(captures) => {
                    if stateful {
                        self.last_index = captures[0].map_or(0, |(_, end)| end);
                    }
                    return Some(captures);
                }
                None => {
                    if flags.sticky {
                        self.last_index = 0;
                        return None;
                    }
                    index += 1;
                }
            }
        }
    }

    /// `regexp.test(input)`
    pub fn test(&mut self, input: &JsString) -> bool {
        self.exec(input).is_some()
    }
}

#[cfg(test)]
mod tests {
    use super::Regex;
    use crate::js::string::{js, JsString};

    fn exec(source: &str, flags: &str, input: &str) -> Option<Vec<Option<String>>> {
        let regex = Regex::new(&js(source), &js(flags)).expect("the pattern should compile");
        let input = js(input);
        regex.match_at(&input, 0).map(|captures| {
            captures
                .iter()
                .map(|span| span.map(|(start, end)| input.slice(start, end).to_utf8()))
                .collect()
        })
    }

    fn matched(source: &str, input: &str) -> bool {
        exec(source, "", input).is_some()
    }

    #[test]
    fn matches_literals_and_classes() {
        assert!(matched("^abc$", "abc"));
        assert!(!matched("^abc$", "abd"));
        assert!(matched("a[^/]*?b", "axxb"));
        assert!(matched("[\\d-z]", "-"));
        assert!(!matched(".", "\n"));
        assert!(matched("[^]", "\n"));
    }

    #[test]
    fn keeps_the_capture_order_of_the_specification() {
        assert_eq!(
            exec("(?:(a)|b)+", "", "ab"),
            Some(vec![Some("ab".to_string()), None])
        );
        assert_eq!(exec("(a*)*", "", ""), Some(vec![Some(String::new()), None]));
        assert_eq!(
            exec("(a*)+", "", ""),
            Some(vec![Some(String::new()), Some(String::new())])
        );
        assert_eq!(
            exec("(z)((a+)?(b+)?(c))*", "", "zaacbbbcac"),
            Some(vec![
                Some("zaacbbbcac".to_string()),
                Some("z".to_string()),
                Some("ac".to_string()),
                Some("a".to_string()),
                None,
                Some("c".to_string()),
            ])
        );
    }

    #[test]
    fn reads_annex_b_escapes() {
        assert!(matched("\\1", "\u{1}"));
        assert!(matched("\\8", "8"));
        assert!(matched("\\400", " 0"));
        assert!(matched("\\c", "\\c"));
        assert!(matched("\\c1", "\\c1"));
        assert!(matched("[\\c1]", "\u{11}"));
        assert!(matched("\\u12", "u12"));
        assert!(matched("\\p{L}", "p{L}"));
        assert!(matched("a{,2}", "a{,2}"));
        assert!(matched("]", "]"));
    }

    #[test]
    fn rejects_what_the_runtime_rejects() {
        for source in [
            "{1}",
            "^*",
            "\\b*",
            "(?<=a)*",
            "x{2,1}",
            "[b-a]",
            ")",
            "(",
            "[",
            "a**",
            "\\",
            "(?<a>x)(?<a>y)",
            "(?<1a>x)",
            "(?<a>x)\\k<b>",
            "(?a)",
        ] {
            assert!(
                Regex::new(&js(source), &JsString::new()).is_err(),
                "{source} should not compile"
            );
        }
        for source in ["a{1", "[\\d-z]", "[a-]", "\\k<a>", "a{}", "}", "{"] {
            assert!(
                Regex::new(&js(source), &JsString::new()).is_ok(),
                "{source} should compile"
            );
        }
        assert!(Regex::new(&js("a"), &js("gg")).is_err());
        assert!(Regex::new(&js("a"), &js("x")).is_err());
    }

    #[test]
    fn folds_case_without_the_unicode_flag() {
        assert_eq!(exec("K", "i", "\u{212a}"), None);
        assert_eq!(exec("\u{17f}", "i", "s"), None);
        assert!(exec("[a-z]", "i", "K").is_some());
        assert!(exec("\u{3c2}", "i", "\u{3c3}").is_some());
    }

    #[test]
    fn looks_behind() {
        assert_eq!(
            exec("(?<=(\\d+))x", "", "123x"),
            None,
            "a lookbehind only matches where the match starts"
        );
        let regex = Regex::new(&js("(?<=(\\d+))x"), &JsString::new()).unwrap();
        let input = js("123x");
        let captures = regex.match_at(&input, 3).expect("should match at 3");
        assert_eq!(captures[0], Some((3, 4)));
        assert_eq!(captures[1], Some((0, 3)));
    }
}
