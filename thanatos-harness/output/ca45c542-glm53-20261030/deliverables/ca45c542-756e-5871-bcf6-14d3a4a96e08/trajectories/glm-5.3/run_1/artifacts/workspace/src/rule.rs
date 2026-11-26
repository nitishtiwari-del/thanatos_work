//! A lex rule, and the actions that rules trigger.

use fancy_regex::{Captures, Regex, RegexInput};

use crate::exception::{LexError, LexResult};
use crate::tokens::TokenType;

/// Any whitespace except a newline.  Every rule's pattern is prefixed with
/// this, so that the prefix between the current lex position and the token
/// text is part of the match.
pub const MAYBE_WHITESPACES: &str = r"[^\S\n]*";

/// The flags the original program compiles its rules with.
const FLAGS: &str = "(?is)";

/// A marker for the ruleset that an action switches to.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum RulesetId {
    Main,
    Jinja,
    JinjaData,
    Pragma,
    Grant,
    Clone,
    Function,
    Warehouse,
    Unsupported,
    /// The ruleset that is currently active; used by the jinja data rules,
    /// which lex their contents with the ruleset that was active when the
    /// block started.
    Current,
}

/// The action a rule triggers when its pattern matches.
#[derive(Debug, Clone)]
pub enum Action {
    AddNodeToBuffer(TokenType),
    SafeAddNodeToBuffer {
        token_type: TokenType,
        fallback_token_type: TokenType,
    },
    AddCommentToBuffer,
    /// Adds a jinja comment to the buffer and stops lexing with this ruleset.
    AddJinjaCommentToBuffer,
    RaiseSqlfmtBracketError,
    HandleNewline,
    HandleSemicolon,
    HandleNumber,
    HandleSetOperator,
    HandleDdlAs,
    HandleClosingAngleBracket,
    /// Checks for a preceding dot, and if there is one, lexes this token as
    /// a name instead.
    HandleReservedKeyword(Box<Action>),
    /// Checks whether we are at depth 0; if we are, takes the passed action,
    /// otherwise lexes this token as a name.
    HandleNonreservedTopLevelKeyword(Box<Action>),
    HandlePotentiallyNestedTokens {
        start_name: &'static str,
        end_name: &'static str,
        token_type: TokenType,
    },
    HandleJinja {
        start_name: &'static str,
        end_name: &'static str,
        token_type: TokenType,
    },
    HandleJinjaBlockStart,
    HandleJinjaBlockKeyword,
    HandleJinjaBlockEnd {
        reset_sql_depth: bool,
    },
    HandleJinjaDataBlockStart {
        new_ruleset: RulesetId,
        raises: bool,
    },
    LexRuleset(RulesetId),
}

/// Convenience function for creating grouped alternatives in a regex.
pub fn group(choices: &[&str]) -> String {
    format!("({})", choices.join("|"))
}

/// The same as [`group`], for patterns that are built at runtime.
pub fn group_owned(choices: &[String]) -> String {
    format!("({})", choices.join("|"))
}

/// Rewrites a pattern written for the original program so that an unescaped
/// `$` matches the end of the haystack, or just before a newline at the end
/// of the haystack.  That is the semantics of `$` in the original program,
/// which the regex engines here do not share.
fn rewrite_dollar(pattern: &str) -> String {
    let mut out = String::with_capacity(pattern.len() + 16);
    let mut escaped = false;
    for c in pattern.chars() {
        if escaped {
            out.push('\\');
            out.push(c);
            escaped = false;
        } else if c == '\\' {
            escaped = true;
        } else if c == '$' {
            out.push_str(r"(?:\z|(?=\n\z))");
        } else {
            out.push(c);
        }
    }
    if escaped {
        out.push('\\');
    }
    out
}

/// A lex rule.
///
/// When the analyzer lexes the source string, it applies each rule in turn,
/// in ascending order of priority.  The analyzer tries to match the rule's
/// pattern at the current position in the source string; if there is a match,
/// the analyzer calls the rule's action.
#[derive(Debug, Clone)]
pub struct Rule {
    pub name: &'static str,
    /// Lower numbers get matched first.
    pub priority: u32,
    /// The pattern, without the leading whitespace prefix.
    pub pattern: String,
    pub program: Regex,
    pub action: Action,
}

/// Compiles a rule pattern the way the original program does: with the
/// whitespace prefix, matching case-insensitively, with `.` matching
/// newlines.
pub fn compile_program(pattern: &str) -> Regex {
    let rewritten = rewrite_dollar(pattern);
    let full = format!("{FLAGS}{MAYBE_WHITESPACES}{rewritten}");
    Regex::new(&full).expect("rule pattern must compile")
}

/// Compiles a pattern without the whitespace prefix or the rewrite.  Used
/// for the ad-hoc programs the original builds from other rules' patterns.
pub fn compile_raw(pattern: &str) -> Regex {
    Regex::new(&format!("{FLAGS}{pattern}")).expect("pattern must compile")
}

/// Sorts rules by priority, preserving the declaration order of rules with
/// equal priority.
pub fn sorted_by_priority(mut rules: Vec<Rule>) -> Vec<Rule> {
    rules.sort_by_key(|r| r.priority);
    rules
}

impl Rule {
    pub fn new(name: &'static str, priority: u32, pattern: &str, action: Action) -> Self {
        Self {
            name,
            priority,
            pattern: pattern.to_string(),
            program: compile_program(pattern),
            action,
        }
    }

    /// Tries to match this rule's pattern at `pos` in `source`.  Returns the
    /// span of the whole match and of the token text (capturing group 1).
    pub fn match_at(&self, source: &str, pos: usize) -> Option<RuleMatch> {
        let input = RegexInput::new(source).from_pos(pos).anchored(true);
        self.program
            .captures_input(input)
            .ok()
            .flatten()
            .map(|captures| RuleMatch::from_captures(&captures))
    }
}

/// The spans of a rule match: the whole match, and the token text.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub struct RuleMatch {
    /// The start of the whole match, including any whitespace prefix.
    pub match_start: usize,
    /// The start of the token text (capturing group 1).
    pub token_start: usize,
    /// The end of the token text.
    pub token_end: usize,
}

impl RuleMatch {
    pub(crate) fn from_captures(captures: &Captures<'_, str>) -> Self {
        let match_start = captures.get(0).map(|m| m.start()).unwrap_or(0);
        let token_start = captures.get(1).map(|m| m.start()).unwrap_or(match_start);
        let token_end = captures.get(1).map(|m| m.end()).unwrap_or(match_start);
        Self {
            match_start,
            token_start,
            token_end,
        }
    }
}

/// An anchored match of a compiled pattern at `pos` in `source`.
pub fn match_program_at(program: &Regex, source: &str, pos: usize) -> LexResult<Option<RuleMatch>> {
    let input = RegexInput::new(source).from_pos(pos).anchored(true);
    match program.captures_input(input) {
        Ok(Some(captures)) => Ok(Some(RuleMatch::from_captures(&captures))),
        Ok(None) => Ok(None),
        Err(e) => Err(LexError::Fatal(crate::exception::FatalError::new(
            e.to_string(),
        ))),
    }
}

/// The first match of a compiled pattern in a haystack, searching from the
/// start of the haystack.
pub fn search_first(program: &Regex, haystack: &str) -> LexResult<Option<RuleMatch>> {
    match program.captures(haystack) {
        Ok(Some(captures)) => Ok(Some(RuleMatch::from_captures(&captures))),
        Ok(None) => Ok(None),
        Err(e) => Err(LexError::Fatal(crate::exception::FatalError::new(
            e.to_string(),
        ))),
    }
}
