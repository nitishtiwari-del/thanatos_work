//! Lex rules and the regex plumbing they need.

use std::collections::HashMap;
use std::sync::{Arc, Mutex, OnceLock};

use fancy_regex::{Regex, RegexBuilder};

use crate::actions::Action;

/// Any whitespace except newline.
pub const MAYBE_WHITESPACES: &str = r"[^\S\n]*";

/// The end of the source string, or the position before a final newline.
/// This is what `$` means to Python's `re` module without `re.MULTILINE`.
pub const EOS: &str = r"(?=\n?\z)";

/// Python's `\s` matches the four ASCII separator controls as well as the
/// characters with the Unicode White_Space property, which is all that Rust's
/// `\s` matches.
const PYTHON_SPACE: &str = r"[\s\x1c-\x1f]";
/// Python's `[^\S\n]`: whitespace, except a newline.
const PYTHON_SPACE_EXCEPT_NEWLINE: &str = r"[[\s\x1c-\x1f]&&[^\n]]";
/// The characters of Python's `\w`: the ones `str.isalnum()` accepts, plus
/// `_`. Rust's `\w` differs in both directions: it also matches combining
/// marks and connector punctuation, and it does not match the numeric
/// characters of category No, like `²`.
const PYTHON_WORD: &str = r"\p{Lu}\p{Ll}\p{Lt}\p{Lm}\p{Lo}\p{Nd}\p{Nl}\p{No}_";

/// Rewrites the character classes of a pattern so that they match the same
/// characters Python's `re` module matches.
fn with_python_classes(pattern: &str) -> String {
    pattern
        .replace(
            MAYBE_WHITESPACES,
            &format!("{PYTHON_SPACE_EXCEPT_NEWLINE}*"),
        )
        .replace(r"\s", PYTHON_SPACE)
        .replace(r"\w", &format!("[{PYTHON_WORD}]"))
        .replace(r"\W", &format!("[^{PYTHON_WORD}]"))
}

/// A single match of a [`Program`]. Positions are byte offsets into the
/// source string; `group` is the span of the first capture group, which for
/// every lex rule is the text of the token itself.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub struct Match {
    pub start: usize,
    pub end: usize,
    pub group: (usize, usize),
}

/// A compiled pattern that can be matched at a position or searched for.
#[derive(Debug)]
pub struct Program {
    anchored: Regex,
    unanchored: Regex,
}

fn compile(pattern: &str) -> Regex {
    RegexBuilder::new(pattern)
        .backtrack_limit(1 << 32)
        .build()
        .unwrap_or_else(|e| panic!("invalid lex pattern {pattern}: {e}"))
}

impl Program {
    /// `pattern` is matched case-insensitively, and `.` matches newlines,
    /// like Python's `re.IGNORECASE | re.DOTALL`.
    pub fn new(pattern: &str) -> Self {
        let pattern = with_python_classes(pattern);
        Program {
            anchored: compile(&format!(r"(?is)\A{pattern}")),
            unanchored: compile(&format!(r"(?is){pattern}")),
        }
    }

    fn to_match(caps: &fancy_regex::Captures<'_, str>, offset: usize) -> Option<Match> {
        let whole = caps.get(0)?;
        let group = caps.get(1)?;
        Some(Match {
            start: whole.start() + offset,
            end: whole.end() + offset,
            group: (group.start() + offset, group.end() + offset),
        })
    }

    /// Matches the pattern at `pos`, like Python's `pattern.match(s, pos)`.
    pub fn match_at(&self, text: &str, pos: usize) -> Option<Match> {
        let caps = self.anchored.captures(&text[pos..]).ok().flatten()?;
        Self::to_match(&caps, pos)
    }

    /// True if the pattern matches at `pos`, even if it has no capture groups.
    pub fn is_match_at(&self, text: &str, pos: usize) -> bool {
        self.anchored.is_match(&text[pos..]).unwrap_or(false)
    }

    /// Finds the leftmost match in `text`, like Python's `pattern.search(s)`.
    pub fn search(&self, text: &str) -> Option<Match> {
        let caps = self.unanchored.captures(text).ok().flatten()?;
        Self::to_match(&caps, 0)
    }
}

/// Compiles (and caches) a program for a pattern that is assembled at lex
/// time, the way Python's `re` module caches compiled patterns.
pub fn cached_program(pattern: &str) -> Arc<Program> {
    static CACHE: OnceLock<Mutex<HashMap<String, Arc<Program>>>> = OnceLock::new();
    let cache = CACHE.get_or_init(|| Mutex::new(HashMap::new()));
    let mut cache = cache.lock().expect("program cache poisoned");
    cache
        .entry(pattern.to_string())
        .or_insert_with(|| Arc::new(Program::new(pattern)))
        .clone()
}

/// A lex rule.
///
/// When the analyzer lexes the source string, it applies each Rule in turn,
/// in ascending order of priority. The analyzer tries to match the Rule's
/// pattern at the current position in the source string; if there is a match,
/// the analyzer applies the Rule's action, which may mutate the analyzer's
/// buffers and sets the position where the analyzer looks for the next match.
#[derive(Debug)]
pub struct Rule {
    pub name: &'static str,
    pub priority: u32,
    /// The pattern of the rule, without the leading whitespace matcher.
    pub pattern: String,
    pub program: Program,
    pub action: Action,
}

impl Rule {
    pub fn new(name: &'static str, priority: u32, pattern: String, action: Action) -> Self {
        let program = Program::new(&format!("{MAYBE_WHITESPACES}{pattern}"));
        Rule {
            name,
            priority,
            pattern,
            program,
            action,
        }
    }
}

/// Convenience function for creating grouped alternatives in a pattern.
pub fn group(choices: &[&str]) -> String {
    format!("({})", choices.join("|"))
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn matches_the_characters_python_matches() {
        let word = Program::new(r"(\w+)");
        // python's \w matches the numeric characters of category No, which
        // Rust's does not, and not the combining marks, which Rust's does
        assert!(word.is_match_at("²", 0));
        assert!(word.is_match_at("①", 0));
        assert!(word.is_match_at("name", 0));
        assert!(!word.is_match_at("\u{301}", 0));
        assert!(!word.is_match_at("-", 0));

        let space = Program::new(&format!("{MAYBE_WHITESPACES}(x)"));
        // python's \s matches the ASCII separator controls
        assert!(space.is_match_at("\u{1c} x", 0));
        assert!(space.is_match_at("\u{a0}x", 0));
        assert!(!space.is_match_at("\nx", 0));
    }

    #[test]
    fn the_end_of_string_matches_before_a_final_newline() {
        let program = Program::new(&format!("(select){EOS}"));
        assert!(program.is_match_at("select", 0));
        assert!(program.is_match_at("select\n", 0));
        assert!(!program.is_match_at("select\n\n", 0));
        assert!(!program.is_match_at("select x", 0));
    }

    #[test]
    fn matches_at_a_position_and_searches() {
        let program = Program::new(&format!("{MAYBE_WHITESPACES}(select)"));
        let m = program.match_at("a  select", 1).expect("matches at 1");
        assert_eq!(1, m.start);
        assert_eq!((3, 9), m.group);
        assert!(program.match_at("a  select", 2).is_some());
        assert!(program.match_at("ab select", 0).is_none());
        assert_eq!(Some((3, 9)), program.search("ab select").map(|m| m.group));
    }

    #[test]
    fn caches_the_programs_it_compiles() {
        let first = cached_program(r"(\w+)");
        let second = cached_program(r"(\w+)");
        assert!(std::sync::Arc::ptr_eq(&first, &second));
    }
}
