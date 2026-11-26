//! A lexer for jinja templates, used to check that a matched jinja
//! expression really ends with a `variable_end` token.
//!
//! This is a port of the parts of the jinja2 lexer that the original program
//! relies on: it lexes a template with a default environment and reports the
//! type of the last token.  The original program uses that to keep searching
//! for the end of a jinja expression when the expression contains nested
//! dictionaries, e.g. `{{ {'a': {'b': 1}} }}`.
//!
//! The yielded token types are the raw types of the lexer (``operator`` for
//! every operator, ``name`` for every identifier); the original program does
//! not wrap the token stream, so the operators are not resolved into their
//! specific types.

use std::sync::LazyLock;

use fancy_regex::{Regex, RegexInput};

use crate::exception::{FatalError, LexError, LexResult};
use crate::jinja_name_pattern::JINJA_NAME_PATTERN;

/// The pattern for python identifiers, with the unicode characters that python
/// allows in identifiers.
static NAME_RE: LazyLock<Regex> = LazyLock::new(|| Regex::new(JINJA_NAME_PATTERN).unwrap());

static WHITESPACE_RE: LazyLock<Regex> = LazyLock::new(|| Regex::new(r"\s+").unwrap());

static NEWLINE_RE: LazyLock<Regex> = LazyLock::new(|| Regex::new(r"(\r\n|\r|\n)").unwrap());

static STRING_RE: LazyLock<Regex> = LazyLock::new(|| {
    Regex::new(r#"('([^'\\]*(?:\\.[^'\\]*)*)'|"([^"\\]*(?:\\.[^"\\]*)*)")"#).unwrap()
});

static INTEGER_RE: LazyLock<Regex> = LazyLock::new(|| {
    Regex::new(r"(0b(_?[0-1])+|0o(_?[0-7])+|0x(_?[\da-f])+|[1-9](_?\d)*|0(_?0)*)").unwrap()
});

static FLOAT_RE: LazyLock<Regex> = LazyLock::new(|| {
    Regex::new(r"(?<!\.)(\d+_)*\d+((\.(\d+_)*\d+)?e[+\-]?(\d+_)*\d+|\.(\d+_)*\d+)").unwrap()
});

/// The operators, sorted by descending length so that longer operators are
/// matched first, which the original program does to keep the lexer working
/// when one operator is a prefix of another.
static OPERATOR_RE: LazyLock<Regex> = LazyLock::new(|| {
    Regex::new(r"(//|\*\*|==|!=|>=|<=|\+|-|/|\*|%|~|\[|\]|\(|\)|\{|\}|>|<|=|\.|:|\||,|;)").unwrap()
});

/// The root rule: the text before the next tag, then the tag itself.  The
/// alternatives are ordered so that ``raw`` blocks are matched first, then
/// variable, comment, and block tags.
static ROOT_RULE_RE: LazyLock<Regex> = LazyLock::new(|| {
    Regex::new(
        r"(?s)(.*?)(?:\{%(?:\-|\+|)\s*raw\s*(?:\-%\}\s*|%\})|(\{\{)(\-|\+|)|(\{#)(\-|\+|)|(\{%)(\-|\+|))",
    )
    .unwrap()
});

/// Any run of characters, matched in the root state.
static DATA_RE: LazyLock<Regex> = LazyLock::new(|| Regex::new(r"(?s).+").unwrap());

static COMMENT_END_RE: LazyLock<Regex> =
    LazyLock::new(|| Regex::new(r"(.*?)((?:\+\#\}|\-\#\}\s*|\#\}))").unwrap());

static BLOCK_END_RE: LazyLock<Regex> =
    LazyLock::new(|| Regex::new(r"(?:\+%|\-%\}\s*|%\})").unwrap());

static VARIABLE_END_RE: LazyLock<Regex> = LazyLock::new(|| Regex::new(r"\-\}\}\s*|\}\}").unwrap());

static RAW_END_RE: LazyLock<Regex> = LazyLock::new(|| {
    Regex::new(r"(?s)(.*?)((?:\{%(?:\-|\+|))\s*endraw\s*(?:\+%|\-%\}\s*|%\}))").unwrap()
});

/// The type of the token that ends a variable expression.
pub const VARIABLE_END: &str = "variable_end";

/// The states of the lexer's stack.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
enum State {
    Root,
    Variable,
    Block,
    Comment,
    Raw,
}

impl State {
    /// The name of the token type that opens this state.
    fn name(self) -> &'static str {
        match self {
            Self::Root => "data",
            Self::Variable => "variable_begin",
            Self::Block => "block_begin",
            Self::Comment => "comment_begin",
            Self::Raw => "raw_begin",
        }
    }
}

/// Lexes `source` with a default jinja environment and returns the type of the
/// last token.  Returns an error where the original program would stop with an
/// uncaught exception.
pub fn lex_last_token_type(source: &str) -> LexResult<String> {
    let source = normalize_newlines(source);
    let lexer = JinjaLexer {
        source: &source,
        pos: 0,
        stack: vec![State::Root],
        balancing_stack: Vec::new(),
        last: None,
    };
    match lexer.run()? {
        Some(token_type) => Ok(token_type),
        // the original program would raise IndexError on an empty token
        // stream, which is not caught anywhere
        None => Err(FatalError::new("no tokens").into()),
    }
}

/// Splits the source on newlines, drops a single trailing newline, and joins
/// the lines back together with a single newline, which is how the original
/// program normalizes its input.
fn normalize_newlines(source: &str) -> String {
    let mut lines: Vec<&str> = Vec::new();
    let mut rest = source;
    while let Some(m) = NEWLINE_RE.find(rest).ok().flatten() {
        lines.push(&rest[..m.start()]);
        rest = &rest[m.end()..];
    }
    lines.push(rest);
    if lines.last() == Some(&"") {
        lines.pop();
    }
    lines.join("\n")
}

struct JinjaLexer<'a> {
    source: &'a str,
    pos: usize,
    stack: Vec<State>,
    balancing_stack: Vec<char>,
    last: Option<String>,
}

impl<'a> JinjaLexer<'a> {
    fn run(mut self) -> LexResult<Option<String>> {
        while self.pos < self.source.len() {
            let state = *self.stack.last().expect("state stack");
            match state {
                State::Root => self.lex_root()?,
                State::Comment => self.lex_comment()?,
                State::Block => self.lex_block_or_variable(true)?,
                State::Variable => self.lex_block_or_variable(false)?,
                State::Raw => self.lex_raw()?,
            }
        }
        Ok(self.last)
    }

    /// A token is yielded if its data is not empty, or if its type is not one
    /// of the types that are ignored when they are empty.
    fn yield_token(&mut self, token_type: &str, data: &str) {
        if !data.is_empty() || !matches!(token_type, "whitespace" | "data" | "comment") {
            self.last = Some(token_type.to_owned());
        }
    }

    fn lex_root(&mut self) -> LexResult<()> {
        // directives: any text, then a tag
        if let Some(captures) = captures_at(&ROOT_RULE_RE, self.source, self.pos)? {
            let text = captures.get(1).map(|m| m.as_str()).unwrap_or("");
            let (tag, tag_len, control) = tag_from_captures(&captures);
            if control == "-" {
                // strip all whitespace between the text and the tag
                let stripped = text.trim_end();
                self.yield_token("data", stripped);
                self.pos += stripped.len() + tag_len;
            } else {
                self.yield_token("data", text);
                self.pos += text.len() + tag_len;
            }
            if tag != State::Root {
                self.yield_token(tag.name(), "");
                self.stack.push(tag);
            }
            return Ok(());
        }
        // data
        if let Some(end) = match_at(&DATA_RE, self.source, self.pos)? {
            self.yield_token("data", &self.source[self.pos..end]);
            self.pos = end;
            return Ok(());
        }
        self.unexpected_char()
    }

    fn lex_comment(&mut self) -> LexResult<()> {
        if let Some(captures) = captures_at(&COMMENT_END_RE, self.source, self.pos)? {
            let text = captures.get(1).map(|m| m.as_str()).unwrap_or("");
            let end = captures.get(2).map(|m| m.as_str()).unwrap_or("");
            self.yield_token("comment", text);
            self.yield_token("comment_end", end);
            self.pos += text.len() + end.len();
            self.stack.pop();
            return Ok(());
        }
        Err(FatalError::new("Missing end of comment tag").into())
    }

    fn lex_block_or_variable(&mut self, block: bool) -> LexResult<()> {
        // the end of the tag is only matched if the brackets and parens are
        // balanced
        if self.balancing_stack.is_empty() {
            let program = if block {
                &BLOCK_END_RE
            } else {
                &VARIABLE_END_RE
            };
            if let Some(end) = match_at(program, self.source, self.pos)? {
                self.yield_token(
                    if block { "block_end" } else { VARIABLE_END },
                    &self.source[self.pos..end],
                );
                self.pos = end;
                self.stack.pop();
                return Ok(());
            }
        }
        self.lex_tag_rules()
    }

    fn lex_tag_rules(&mut self) -> LexResult<()> {
        for (token_type, end) in [
            (
                "whitespace",
                match_at(&WHITESPACE_RE, self.source, self.pos)?,
            ),
            ("float", match_at(&FLOAT_RE, self.source, self.pos)?),
            ("integer", match_at(&INTEGER_RE, self.source, self.pos)?),
            ("name", match_at(&NAME_RE, self.source, self.pos)?),
            ("string", match_at(&STRING_RE, self.source, self.pos)?),
            ("operator", match_at(&OPERATOR_RE, self.source, self.pos)?),
        ] {
            let Some(end) = end else { continue };
            let data = &self.source[self.pos..end];
            if token_type == "operator" {
                self.track_balance(data)?;
            }
            self.yield_token(token_type, data);
            self.pos = end;
            return Ok(());
        }
        self.unexpected_char()
    }

    /// Updates the bracket balance for an operator token, and raises where
    /// the original program raises.
    fn track_balance(&mut self, data: &str) -> LexResult<()> {
        match data {
            "{" => self.balancing_stack.push('}'),
            "(" => self.balancing_stack.push(')'),
            "[" => self.balancing_stack.push(']'),
            "}" | ")" | "]" => {
                let expected = self
                    .balancing_stack
                    .pop()
                    .ok_or_else(|| FatalError::new(format!("unexpected '{data}'")))?;
                if expected != data.chars().next().expect("operator") {
                    return Err(FatalError::new(format!(
                        "unexpected '{data}', expected '{expected}'"
                    ))
                    .into());
                }
            }
            _ => {}
        }
        Ok(())
    }

    fn lex_raw(&mut self) -> LexResult<()> {
        if let Some(captures) = captures_at(&RAW_END_RE, self.source, self.pos)? {
            let text = captures.get(1).map(|m| m.as_str()).unwrap_or("");
            let end = captures.get(2).map(|m| m.as_str()).unwrap_or("");
            self.yield_token("data", text);
            self.yield_token("raw_end", end);
            self.pos += text.len() + end.len();
            self.stack.pop();
            return Ok(());
        }
        Err(FatalError::new("Missing end of raw directive").into())
    }

    fn unexpected_char(&self) -> LexResult<()> {
        Err(FatalError::new(format!(
            "unexpected char {:?} at {}",
            self.source[self.pos..].chars().next().unwrap_or(' '),
            self.pos
        ))
        .into())
    }
}

/// The state, the length of the matched tag, and the whitespace-control marker
/// for the tag matched by the root rule.
///
/// The root rule's alternatives are, in order: a raw block, a variable tag, a
/// comment tag, and a block tag.  The tag that matched is the one whose group
/// participated in the match; the raw block alternative has no group of its
/// own, so if none of the others matched, the tag is a raw block.
fn tag_from_captures<'a>(captures: &fancy_regex::Captures<'a, str>) -> (State, usize, &'a str) {
    if let Some(tag) = captures.get(2) {
        return (
            State::Variable,
            tag.as_str().len() + control_len(captures, 3),
            control(captures, 3),
        );
    }
    if let Some(tag) = captures.get(4) {
        return (
            State::Comment,
            tag.as_str().len() + control_len(captures, 5),
            control(captures, 5),
        );
    }
    if let Some(tag) = captures.get(6) {
        return (
            State::Block,
            tag.as_str().len() + control_len(captures, 7),
            control(captures, 7),
        );
    }
    // the raw block: the whole match, less the text before the tag
    let whole = captures.get(0).expect("whole match");
    let text = captures.get(1).map(|m| m.as_str().len()).unwrap_or(0);
    (State::Raw, whole.as_str().len() - text, "")
}

fn control<'a>(captures: &fancy_regex::Captures<'a, str>, group: usize) -> &'a str {
    captures.get(group).map(|m| m.as_str()).unwrap_or("")
}

fn control_len(captures: &fancy_regex::Captures<'_, str>, group: usize) -> usize {
    captures.get(group).map(|m| m.as_str().len()).unwrap_or(0)
}

/// An anchored match of a program at `pos`, returning the end of the match.
fn match_at(program: &Regex, source: &str, pos: usize) -> LexResult<Option<usize>> {
    let input = RegexInput::new(source).from_pos(pos).anchored(true);
    match program.find_input(input) {
        Ok(Some(m)) => Ok(Some(m.end())),
        Ok(None) => Ok(None),
        Err(e) => Err(LexError::Fatal(FatalError::new(e.to_string()))),
    }
}

/// An anchored match of a program at `pos`, returning its captures.
fn captures_at<'a>(
    program: &Regex,
    source: &'a str,
    pos: usize,
) -> LexResult<Option<fancy_regex::Captures<'a, str>>> {
    let input = RegexInput::new(source).from_pos(pos).anchored(true);
    match program.captures_input(input) {
        Ok(Some(captures)) => Ok(Some(captures)),
        Ok(None) => Ok(None),
        Err(e) => Err(LexError::Fatal(FatalError::new(e.to_string()))),
    }
}
