// SPDX-License-Identifier: MIT
// Copyright (c) 2017-present, Jon Schlinkert.

//! The glob parser, ported from `lib/parse.js`: it turns a glob pattern into
//! the source of a regular expression and the tokens the reference exposes.

use super::constants::{
    self, ExtglobChar, GlobChars, EXTGLOB_NEGATE, EXTGLOB_PLUS, EXTGLOB_QMARK, EXTGLOB_STAR,
};
use super::errors::{syntax_error, JsError, Result};
use super::options::{ExpandRange, Options};
use super::utils;
use crate::js::{JString, Js, Value};

fn js(s: &str) -> JString {
    s.to_js()
}

/// One token of the parser.
#[derive(Clone, Debug)]
pub struct Token {
    pub kind: &'static str,
    pub value: JString,
    /// `output`: `None` mirrors a missing property.
    pub output: Option<JString>,
    /// `prev`: the index of the token before this one.
    pub prev: Option<usize>,
    pub star: bool,
    pub extglob: bool,
    pub posix: bool,
    pub suffix: Option<JString>,
}

impl Token {
    fn new(kind: &'static str, value: JString) -> Token {
        Token {
            kind,
            value,
            output: None,
            prev: None,
            star: false,
            extglob: false,
            posix: false,
            suffix: None,
        }
    }

    /// The token as JavaScript leaves it, every member it gained in the order
    /// the code assigned it: this is what the reference reports for the states
    /// of a pattern array nested inside a `parse` request.
    pub fn raw_value(&self, arena: &[Token], live: usize) -> Value {
        let mut members: Vec<(JString, Value)> = Vec::new();
        members.push((js("type"), Value::String(js(self.kind))));
        if self.extglob {
            members.push((js("extglob"), Value::Bool(true)));
        }
        members.push((js("value"), Value::String(self.value.clone())));
        if let Some(output) = &self.output {
            members.push((js("output"), Value::String(output.clone())));
        }
        if let Some(prev) = self.prev {
            if prev < live {
                let prev_value = arena[prev].raw_value(arena, live);
                members.push((js("prev"), prev_value));
            }
        }
        if self.star {
            members.push((js("star"), Value::Bool(true)));
        }
        if self.posix {
            members.push((js("posix"), Value::Bool(true)));
        }
        if let Some(suffix) = &self.suffix {
            members.push((js("suffix"), Value::String(suffix.clone())));
        }
        Value::Object(members)
    }

    /// The token as the command reports it: the type and the value, except a
    /// bracket's, whose value is regular expression source too.
    pub fn public_value(&self) -> Value {
        let mut members: Vec<(JString, Value)> = Vec::new();
        members.push((js("type"), Value::String(js(self.kind))));
        if self.kind != "bracket" {
            members.push((js("value"), Value::String(self.value.clone())));
        }
        Value::Object(members)
    }

    /// `token.output != null ? token.output : token.value`.
    fn out(&self) -> JString {
        match &self.output {
            Some(o) => o.clone(),
            None => self.value.clone(),
        }
    }

    /// `token.output || token.value`: an empty output falls back to the value.
    fn truthy_out(&self) -> JString {
        match &self.output {
            Some(o) if !o.is_empty() => o.clone(),
            _ => self.value.clone(),
        }
    }
}

/// The parse state, `picomatch.parse(pattern, options)`'s result.
#[derive(Clone, Debug)]
pub struct ParseState {
    pub input: JString,
    pub index: i64,
    pub start: usize,
    pub dot: bool,
    pub consumed: JString,
    pub output: JString,
    pub prefix: JString,
    pub backtrack: bool,
    pub negated: bool,
    pub negated_extglob: Option<bool>,
    pub brackets: i64,
    pub braces: i64,
    pub parens: i64,
    pub quotes: i64,
    pub globstar: bool,
    pub tokens: Vec<Token>,
    /// The number of live tokens: the parser pops from the front of the
    /// pattern but keeps the tokens referenced by the ones it pushes.
    pub live: usize,
}

impl ParseState {
    /// The state as JavaScript leaves it, `output` and the token members
    /// included: this is what the reference reports for the states of a
    /// pattern array nested inside a `parse` request.
    pub fn raw_value(&self) -> Value {
        let mut members: Vec<(JString, Value)> =
            vec![(js("input"), Value::String(self.input.clone()))];
        members.push((js("index"), Value::Number(self.index as f64)));
        members.push((js("start"), Value::Number(self.start as f64)));
        members.push((js("dot"), Value::Bool(self.dot)));
        members.push((js("consumed"), Value::String(self.consumed.clone())));
        members.push((js("output"), Value::String(self.output.clone())));
        members.push((js("prefix"), Value::String(self.prefix.clone())));
        members.push((js("backtrack"), Value::Bool(self.backtrack)));
        members.push((js("negated"), Value::Bool(self.negated)));
        members.push((js("brackets"), Value::Number(self.brackets as f64)));
        members.push((js("braces"), Value::Number(self.braces as f64)));
        members.push((js("parens"), Value::Number(self.parens as f64)));
        members.push((js("quotes"), Value::Number(self.quotes as f64)));
        members.push((js("globstar"), Value::Bool(self.globstar)));
        members.push((
            js("tokens"),
            Value::Array(
                self.tokens[..self.live]
                    .iter()
                    .map(|t| t.raw_value(&self.tokens, self.live))
                    .collect(),
            ),
        ));
        if let Some(negated_extglob) = self.negated_extglob {
            members.push((js("negatedExtglob"), Value::Bool(negated_extglob)));
        }
        Value::Object(members)
    }

    /// The state without the regular expression source, as the command
    /// reports `picomatch.parse`: every member but `output` and the functions,
    /// with the tokens reduced to their type and value.
    pub fn public_value(&self) -> Value {
        let mut members: Vec<(JString, Value)> =
            vec![(js("input"), Value::String(self.input.clone()))];
        members.push((js("index"), Value::Number(self.index as f64)));
        members.push((js("start"), Value::Number(self.start as f64)));
        members.push((js("dot"), Value::Bool(self.dot)));
        members.push((js("consumed"), Value::String(self.consumed.clone())));
        members.push((js("prefix"), Value::String(self.prefix.clone())));
        members.push((js("backtrack"), Value::Bool(self.backtrack)));
        members.push((js("negated"), Value::Bool(self.negated)));
        members.push((js("brackets"), Value::Number(self.brackets as f64)));
        members.push((js("braces"), Value::Number(self.braces as f64)));
        members.push((js("parens"), Value::Number(self.parens as f64)));
        members.push((js("quotes"), Value::Number(self.quotes as f64)));
        members.push((js("globstar"), Value::Bool(self.globstar)));
        members.push((
            js("tokens"),
            Value::Array(
                self.tokens[..self.live]
                    .iter()
                    .map(Token::public_value)
                    .collect(),
            ),
        ));
        if let Some(negated_extglob) = self.negated_extglob {
            members.push((js("negatedExtglob"), Value::Bool(negated_extglob)));
        }
        Value::Object(members)
    }
}

/// The token of an open brace. The brace object is shared with the tokens
/// array, so its mutations go through the token's index there.
#[derive(Clone, Debug)]
struct BraceOpen {
    token_index: usize,
    output_index: usize,
    tokens_index: usize,
    dots: bool,
    comma: bool,
}

/// An open extglob on the `extglobs` stack.
#[derive(Clone, Debug)]
struct ExtglobOpen {
    kind: usize,
    close: JString,
    conditions: usize,
    inner: JString,
    prev_kind: &'static str,
    parens: i64,
    output: JString,
    start_index: usize,
    tokens_index: usize,
}

/// The parser: the parse state plus the derived constants of one call.
struct Parser<'a> {
    state: ParseState,
    input: JString,
    len: usize,
    opts: &'a Options,
    chars: GlobChars,
    extglob_chars: [ExtglobChar; 5],
    capture: &'static str,
    star: JString,
    nodot: &'static str,
    qmark_no_dot: &'static str,
    prev: usize,
    braces: Vec<BraceOpen>,
    extglobs: Vec<ExtglobOpen>,
    stack: Vec<&'static str>,
}

/// `globstar(opts)` of the parser: the source of the globstar.
fn globstar_source(chars: &GlobChars, dot: bool, capture: &str) -> JString {
    let mut out = js("(");
    out.push_str(capture);
    out.push_str("(?:(?!");
    out.push_str(chars.start_anchor);
    out.push_str(if dot {
        chars.dots_slash
    } else {
        chars.dot_literal
    });
    out.push_str(")[\\s\\S])*?)");
    out
}

/// `parse(input, options)`.
pub fn parse(input: &JString, options: &Options) -> Result<ParseState> {
    let input = match constants::replacement(&input.to_rust_string()) {
        Some(r) => js(r),
        None => input.clone(),
    };

    let max = options.max_length(constants::MAX_LENGTH);
    let len = input.len() as f64;
    if len > max {
        return Err(too_long(len, max));
    }

    let capture: &'static str = if options.capture_truthy() { "" } else { "?:" };
    let chars = constants::glob_chars(options.windows());
    let extglob_chars = constants::extglob_chars(chars);

    let mut star = if options.bash_is_true() {
        globstar_source(&chars, options.dot_truthy(), capture)
    } else {
        js(chars.star)
    };
    if options.capture_truthy() {
        let mut wrapped = js("(");
        wrapped.push_js(&star);
        wrapped.push_str(")");
        star = wrapped;
    }

    let nodot: &'static str = if options.dot_truthy() {
        ""
    } else {
        chars.no_dot
    };
    let qmark_no_dot: &'static str = if options.dot_truthy() {
        chars.qmark
    } else {
        chars.qmark_no_dot
    };

    let bos = Token::new("bos", js(""));
    let bos_output = options.prepend_or_empty().unwrap_or_else(|| js(""));
    let mut state = ParseState {
        input: input.clone(),
        index: -1,
        start: 0,
        dot: options.dot_is_true(),
        consumed: js(""),
        output: js(""),
        prefix: js(""),
        backtrack: false,
        negated: false,
        negated_extglob: None,
        brackets: 0,
        braces: 0,
        parens: 0,
        quotes: 0,
        globstar: false,
        tokens: vec![bos],
        live: 1,
    };
    state.tokens[0].output = Some(bos_output);

    let input = utils::remove_prefix(&input, &mut state.prefix);

    let mut parser = Parser {
        state,
        input,
        len: 0,
        opts: options,
        chars,
        extglob_chars,
        capture,
        star,
        nodot,
        qmark_no_dot,
        prev: 0,
        braces: Vec::new(),
        extglobs: Vec::new(),
        stack: Vec::new(),
    };
    parser.len = parser.input.len();
    parser.run()?;
    Ok(parser.state)
}

fn too_long(len: f64, max: f64) -> JsError {
    let mut message = js("Input length: ");
    message.push_str(&crate::js::js_number_to_json(len).unwrap_or_default());
    message.push_str(", exceeds maximum allowed length: ");
    message.push_str(&crate::js::js_number_to_json(max).unwrap_or_default());
    JsError::syntax_error(message)
}

impl<'a> Parser<'a> {
    fn eos(&self) -> bool {
        self.state.index == self.len as i64 - 1
    }

    /// `peek(n)`: the unit at `index + n`, or an empty string.
    fn peek(&self, n: usize) -> Option<u16> {
        let at = self.state.index + n as i64 + 1;
        if at >= 0 && (at as usize) < self.len {
            Some(self.input.unit(at as usize).unwrap_or(0))
        } else {
            None
        }
    }

    /// `advance()`: the unit after `index`, or an empty string.
    fn advance(&mut self) -> JString {
        self.state.index += 1;
        if self.state.index >= 0 && (self.state.index as usize) < self.len {
            JString::from_units(&[self.input.unit(self.state.index as usize).unwrap_or(0)])
        } else {
            js("")
        }
    }

    /// `remaining()`: the input after `index`.
    fn remaining(&self) -> JString {
        let from = (self.state.index + 1).max(0) as usize;
        if from >= self.len {
            js("")
        } else {
            self.input.slice(from as i32, None)
        }
    }

    fn consume(&mut self, value: &JString, num: usize) {
        self.state.consumed.push_js(value);
        self.state.index += num as i64;
    }

    /// `append(token)`.
    fn append(&mut self, token: &Token) {
        self.state.output.push_js(&token.out());
        self.consume(&token.value, 0);
    }

    fn increment(&mut self, kind: &'static str) {
        match kind {
            "parens" => self.state.parens += 1,
            "brackets" => self.state.brackets += 1,
            "braces" => self.state.braces += 1,
            _ => {}
        }
        self.stack.push(kind);
    }

    fn decrement(&mut self, kind: &'static str) {
        match kind {
            "parens" => self.state.parens -= 1,
            "brackets" => self.state.brackets -= 1,
            "braces" => self.state.braces -= 1,
            _ => {}
        }
        self.stack.pop();
    }

    /// `negate()`: count the leading exclamation marks.
    fn negate(&mut self) -> bool {
        let mut count = 1;
        loop {
            let next = self.peek(0);
            let peek2 = self.peek(1);
            let peek3 = self.peek(2);
            if next == Some(0x21) && (peek2 != Some(0x28) || peek3 == Some(0x3F)) {
                self.advance();
                self.state.start += 1;
                count += 1;
                continue;
            }
            break;
        }
        if count % 2 == 0 {
            return false;
        }
        self.state.negated = true;
        self.state.start += 1;
        true
    }

    /// `push(tok)`.
    fn push(&mut self, mut tok: Token) {
        let prev = self.prev;
        if self.state.tokens[prev].kind == "globstar" {
            let is_brace = self.state.braces > 0 && (tok.kind == "comma" || tok.kind == "brace");
            let is_extglob = tok.extglob
                || (!self.extglobs.is_empty() && (tok.kind == "pipe" || tok.kind == "paren"));
            if tok.kind != "slash" && tok.kind != "paren" && !is_brace && !is_extglob {
                let prev_out_len = self.state.tokens[prev].out().len();
                self.state.output = self.state.output.slice(0, Some(-(prev_out_len as i32)));
                self.state.tokens[prev].kind = "star";
                self.state.tokens[prev].value = js("*");
                self.state.tokens[prev].output = Some(self.star.clone());
                let out = self.state.tokens[prev].out();
                self.state.output.push_js(&out);
            }
        }

        if !self.extglobs.is_empty() && tok.kind != "paren" {
            let last = self.extglobs.len() - 1;
            let value = tok.value.clone();
            self.extglobs[last].inner.push_js(&value);
        }

        if !tok.value.is_empty() || tok.output.as_ref().is_some_and(|o| !o.is_empty()) {
            self.append(&tok);
        }

        let prev = self.prev;
        if self.state.tokens[prev].kind == "text" && tok.kind == "text" {
            let tok_value = tok.value.clone();
            let prev_out = self.state.tokens[prev].truthy_out();
            self.state.tokens[prev].output = Some({
                let mut o = prev_out;
                o.push_js(&tok_value);
                o
            });
            self.state.tokens[prev].value.push_js(&tok_value);
            return;
        }

        tok.prev = Some(prev);
        if self.state.live == self.state.tokens.len() {
            self.state.tokens.push(tok);
        } else {
            self.state.tokens[self.state.live] = tok;
        }
        self.state.live += 1;
        self.prev = self.state.live - 1;
    }

    /// `extglobOpen(type, value)`.
    fn extglob_open(&mut self, kind: &'static str, value: &JString, kind_index: usize) {
        let ext = self.extglob_chars[kind_index].clone();
        let token = ExtglobOpen {
            kind: kind_index,
            close: js(&ext.close),
            conditions: 1,
            inner: js(""),
            prev_kind: self.state.tokens[self.prev].kind,
            parens: self.state.parens,
            output: self.state.output.clone(),
            start_index: self.state.index.max(0) as usize,
            tokens_index: self.state.live,
        };

        let mut output = JString::new();
        if self.opts.capture_truthy() {
            output.push_str("(");
        }
        output.push_str(&ext.open);

        self.increment("parens");

        let had_output = !self.state.output.is_empty();
        let mut first = Token::new(kind, value.clone());
        first.output = Some(if had_output {
            js("")
        } else {
            js(self.chars.one_char)
        });
        self.push(first);

        let value = self.advance();
        let mut tok = Token::new("paren", value);
        tok.extglob = true;
        tok.output = Some(output);
        self.push(tok);

        self.extglobs.push(token);
    }

    /// `extglobClose(token)`.
    fn extglob_close(&mut self) {
        let Some(mut token) = self.extglobs.pop() else {
            return;
        };
        let start_index = token.start_index;
        let state_index = self.state.index.max(0) as usize;
        let literal = self
            .input
            .slice(start_index as i32, Some((state_index + 1) as i32));
        let body = self
            .input
            .slice((start_index + 2) as i32, Some(state_index as i32));
        let analysis = analyze_repeated_extglob(&body, self.opts);

        if (token.kind == EXTGLOB_PLUS || token.kind == EXTGLOB_STAR) && analysis.risky {
            let safe_output = analysis.safe_output.map(|safe| {
                let mut out = if token.output.is_empty() {
                    js(self.chars.one_char)
                } else {
                    js("")
                };
                if self.opts.capture_truthy() {
                    out.push_str("(");
                    out.push_js(&safe);
                    out.push_str(")");
                } else {
                    out.push_js(&safe);
                }
                out
            });
            let open_index = token.tokens_index;
            let open_output = safe_output
                .clone()
                .unwrap_or_else(|| utils::escape_regex(&literal));
            self.state.tokens[open_index].kind = "text";
            self.state.tokens[open_index].value = literal.clone();
            self.state.tokens[open_index].output = Some(open_output.clone());
            for i in (open_index + 1)..self.state.live {
                self.state.tokens[i].value = js("");
                self.state.tokens[i].output = Some(js(""));
                self.state.tokens[i].suffix = None;
            }
            self.state.output = token.output.clone();
            self.state.output.push_js(&open_output);
            self.state.backtrack = true;

            let mut tok = Token::new("paren", js(")"));
            tok.extglob = true;
            tok.output = Some(js(""));
            self.push(tok);
            self.decrement("parens");
            return;
        }

        let mut output = token.close.clone();
        if self.opts.capture_truthy() {
            output.push_str(")");
        }

        if token.kind == EXTGLOB_NEGATE {
            let mut extglob_star = self.star.clone();
            if !token.inner.is_empty() && token.inner.len() > 1 && token.inner.contains_unit(0x2F) {
                extglob_star = globstar_source(&self.chars, self.opts.dot_truthy(), self.capture);
            }

            let extglob_star_is_star = extglob_star == self.star;
            let rest_all = all_closing_parens(&self.remaining());
            if !extglob_star_is_star || self.eos() || rest_all {
                let mut close = js(")$))");
                close.push_js(&extglob_star);
                token.close = close.clone();
                output = close;
            }

            if token.inner.contains_unit(0x2A) {
                let rest = self.remaining();
                if !rest.is_empty() && is_dot_suffix(&rest) {
                    let mut recursive = self.opts.clone();
                    recursive.fastpaths = Some(Value::Bool(false));
                    if let Ok(state) = parse(&rest, &recursive) {
                        let mut close = js(")");
                        close.push_js(&state.output);
                        close.push_str(")");
                        close.push_js(&extglob_star);
                        close.push_str(")");
                        token.close = close.clone();
                        output = close;
                    }
                }
            }

            if token.prev_kind == "bos" {
                self.state.negated_extglob = Some(true);
            }
        }

        let mut tok = Token::new("paren", js(")"));
        tok.extglob = true;
        tok.output = Some(output);
        self.push(tok);
        self.decrement("parens");
    }

    /// A member of a regex character class: the reference appends it to the
    /// bracket's value and to the output.
    fn bracket_member(&mut self, value: JString) {
        let prev = self.prev;
        let prev_value = self.state.tokens[prev].value.clone();
        let is_open = prev_value.eq_str("[") || prev_value.eq_str("[^");

        if self.opts.posix_not_false() && value.eq_str(":") {
            let inner = prev_value.slice(1, None);
            if inner.contains("[") {
                self.state.tokens[prev].posix = true;
                if inner.contains(":") {
                    let idx = prev_value.last_index_of("[", None).unwrap_or(0);
                    let pre = prev_value.slice(0, Some(idx as i32));
                    let rest = prev_value.slice((idx + 2) as i32, None);
                    if let Some(posix) = constants::posix_regex_source(&rest.to_rust_string()) {
                        let mut new_value = pre.clone();
                        new_value.push_str(posix);
                        self.state.tokens[prev].value = new_value;
                        self.state.backtrack = true;
                        self.advance();
                        if self.state.tokens[0]
                            .output
                            .as_ref()
                            .is_none_or(|o| o.is_empty())
                            && prev == 1
                        {
                            self.state.tokens[0].output = Some(js(self.chars.one_char));
                        }
                        return;
                    }
                }
            }
        }

        let mut value = value;
        if (value.eq_str("[") && self.peek(0) != Some(0x3A))
            || (value.eq_str("-") && self.peek(0) == Some(0x5D))
        {
            let mut v = js("\\");
            v.push_js(&value);
            value = v;
        }
        if value.eq_str("]") && is_open {
            let mut v = js("\\");
            v.push_js(&value);
            value = v;
        }
        if value.eq_str("!") && prev_value.eq_str("[") && !self.opts.literal_brackets_is_true() {
            let remaining = self.remaining();
            let lone = self.peek(0) == Some(0x5D) && !remaining.slice(1, None).contains("]");
            if !lone {
                value = js("^");
            }
        }
        self.state.tokens[prev].value.push_js(&value);
        let tok = Token::new("text", value);
        self.append(&tok);
    }

    /// The main tokenizer loop.
    fn run(&mut self) -> Result<()> {
        if self.opts.fastpaths_not_false()
            && !starts_with_star_or_bang(&self.input)
            && !has_fastpath_specials(&self.input)
        {
            self.fast_path();
            return Ok(());
        }

        while !self.eos() {
            let value = self.advance();
            if value.eq_str("\u{0}") {
                continue;
            }

            if value.eq_str("\\") {
                let next = self.peek(0);
                if next == Some(0x2F) && !self.opts.bash_is_true() {
                    continue;
                }
                if next == Some(0x2E) || next == Some(0x3B) {
                    continue;
                }
                if next.is_none() {
                    let tok = Token::new("text", js("\\\\"));
                    self.push(tok);
                    continue;
                }

                // Collapse long runs of backslashes.
                let remaining = self.remaining();
                let run = leading_backslashes(&remaining);
                let mut value = js("\\");
                if run > 2 {
                    self.state.index += run as i64;
                    if !run.is_multiple_of(2) {
                        value.push_str("\\");
                    }
                }

                if self.opts.unescape_is_true() {
                    value = self.advance();
                } else {
                    value.push_js(&self.advance());
                }

                if self.state.brackets == 0 {
                    let tok = Token::new("text", value);
                    self.push(tok);
                    continue;
                }
                self.bracket_member(value);
                continue;
            }

            // Inside a regex character class.
            if self.state.brackets > 0 {
                let prev = self.prev;
                let prev_value = self.state.tokens[prev].value.clone();
                let is_open = prev_value.eq_str("[") || prev_value.eq_str("[^");
                if !value.eq_str("]") || is_open {
                    self.bracket_member(value);
                    continue;
                }
            }

            // Inside a quoted string.
            if self.state.quotes == 1 && !value.eq_str("\"") {
                let escaped = utils::escape_regex(&value);
                let prev = self.prev;
                self.state.tokens[prev].value.push_js(&escaped);
                let tok = Token::new("text", escaped);
                self.append(&tok);
                continue;
            }

            if value.eq_str("\"") {
                self.state.quotes = if self.state.quotes == 1 { 0 } else { 1 };
                if self.opts.keep_quotes_is_true() {
                    let tok = Token::new("text", value);
                    self.push(tok);
                }
                continue;
            }

            if value.eq_str("(") {
                self.increment("parens");
                let tok = Token::new("paren", value);
                self.push(tok);
                continue;
            }

            if value.eq_str(")") {
                if self.state.parens == 0 && self.opts.strict_brackets_is_true() {
                    return Err(JsError::syntax_error(syntax_error("opening", "(")));
                }
                let closes_extglob = self
                    .extglobs
                    .last()
                    .is_some_and(|ext| self.state.parens == ext.parens + 1);
                if closes_extglob {
                    self.extglob_close();
                    continue;
                }
                let mut tok = Token::new("paren", value);
                tok.output = Some(if self.state.parens != 0 {
                    js(")")
                } else {
                    js("\\)")
                });
                self.push(tok);
                self.decrement("parens");
                continue;
            }

            if value.eq_str("[") {
                let mut value = value.clone();
                if self.opts.nobracket_is_true() || !self.remaining().contains("]") {
                    if !self.opts.nobracket_is_true() && self.opts.strict_brackets_is_true() {
                        return Err(JsError::syntax_error(syntax_error("closing", "]")));
                    }
                    value = js("\\[");
                } else {
                    self.increment("brackets");
                }
                let tok = Token::new("bracket", value);
                self.push(tok);
                continue;
            }

            if value.eq_str("]") {
                let prev = self.prev;
                let prev_kind = self.state.tokens[prev].kind;
                let is_lone_bracket =
                    prev_kind == "bracket" && self.state.tokens[prev].value.len() == 1;
                if self.opts.nobracket_is_true() || is_lone_bracket {
                    let mut tok = Token::new("text", value.clone());
                    tok.output = Some(js("\\]"));
                    self.push(tok);
                    continue;
                }
                if self.state.brackets == 0 {
                    if self.opts.strict_brackets_is_true() {
                        return Err(JsError::syntax_error(syntax_error("opening", "[")));
                    }
                    let mut tok = Token::new("text", value.clone());
                    tok.output = Some(js("\\]"));
                    self.push(tok);
                    continue;
                }
                self.decrement("brackets");

                let prev_value = self.state.tokens[prev].value.slice(1, None);
                let mut value = value.clone();
                if !self.state.tokens[prev].posix
                    && prev_value.unit(0) == Some(0x5E)
                    && !prev_value.contains("/")
                {
                    let mut v = js("/");
                    v.push_js(&value);
                    value = v;
                }
                self.state.tokens[prev].value.push_js(&value);
                let tok = Token::new("text", value);
                self.append(&tok);

                if self.opts.literal_brackets_is_false() || utils::has_regex_chars(&prev_value) {
                    continue;
                }

                let bracket_value = self.state.tokens[prev].value.clone();
                let escaped = utils::escape_regex(&bracket_value);
                self.state.output = self
                    .state
                    .output
                    .slice(0, Some(-(bracket_value.len() as i32)));

                if self.opts.literal_brackets_is_true() {
                    self.state.output.push_js(&escaped);
                    self.state.tokens[prev].value = escaped;
                    continue;
                }

                let mut replaced = js("(");
                replaced.push_str(self.capture);
                replaced.push_js(&escaped);
                replaced.push_str("|");
                replaced.push_js(&self.state.tokens[prev].value.clone());
                replaced.push_str(")");
                self.state.tokens[prev].value = replaced.clone();
                self.state.output.push_js(&replaced);
                continue;
            }

            if value.eq_str("{") && self.opts.nobrace_not_true() {
                self.increment("braces");
                let open = BraceOpen {
                    token_index: self.state.live,
                    output_index: self.state.output.len(),
                    tokens_index: self.state.live,
                    dots: false,
                    comma: false,
                };
                let mut tok = Token::new("brace", value);
                tok.output = Some(js("("));
                self.push(tok);
                self.braces.push(open);
                continue;
            }

            if value.eq_str("}") {
                if self.opts.nobrace_is_true() || self.braces.is_empty() {
                    let mut tok = Token::new("text", value.clone());
                    tok.output = Some(value.clone());
                    self.push(tok);
                    continue;
                }
                let brace = match self.braces.last() {
                    Some(brace) => brace.clone(),
                    None => unreachable!("the braces stack is checked above"),
                };

                let mut output = js(")");
                let mut value = value.clone();

                if brace.dots {
                    let arr: Vec<Token> = self.state.tokens[..self.state.live].to_vec();
                    let mut range: Vec<JString> = Vec::new();
                    let mut i = arr.len();
                    while i > 0 {
                        i -= 1;
                        self.state.live -= 1;
                        if arr[i].kind == "brace" {
                            break;
                        }
                        if arr[i].kind != "dots" {
                            range.insert(0, arr[i].value.clone());
                        }
                    }
                    output = expand_range(&range, self.opts);
                    self.state.backtrack = true;
                }

                if !brace.comma && !brace.dots {
                    let out = self.state.output.slice(0, Some(brace.output_index as i32));
                    let brace_index = brace.token_index;
                    self.state.tokens[brace_index].value = js("\\{");
                    self.state.tokens[brace_index].output = Some(js("\\{"));
                    value = js("\\}");
                    output = js("\\}");
                    self.state.output = out;
                    for t in &self.state.tokens[brace.tokens_index..self.state.live] {
                        let piece = t.truthy_out();
                        self.state.output.push_js(&piece);
                    }
                }

                let mut tok = Token::new("brace", value);
                tok.output = Some(output);
                self.push(tok);
                self.decrement("braces");
                self.braces.pop();
                continue;
            }

            if value.eq_str("|") {
                if let Some(last) = self.extglobs.last_mut() {
                    last.conditions += 1;
                }
                let tok = Token::new("text", value);
                self.push(tok);
                continue;
            }

            if value.eq_str(",") {
                let mut output = value.clone();
                if let Some(brace) = self.braces.last_mut() {
                    if self.stack.last() == Some(&"braces") {
                        brace.comma = true;
                        output = js("|");
                    }
                }
                let mut tok = Token::new("comma", value);
                tok.output = Some(output);
                self.push(tok);
                continue;
            }

            if value.eq_str("/") {
                let prev = self.prev;
                if self.state.tokens[prev].kind == "dot"
                    && self.state.index == self.state.start as i64 + 1
                {
                    self.state.start = (self.state.index + 1).max(0) as usize;
                    self.state.consumed = js("");
                    self.state.output = js("");
                    self.state.live -= 1;
                    self.prev = 0;
                    continue;
                }
                let mut tok = Token::new("slash", value);
                tok.output = Some(js(self.chars.slash_literal));
                self.push(tok);
                continue;
            }

            if value.eq_str(".") {
                let prev = self.prev;
                if self.state.braces > 0 && self.state.tokens[prev].kind == "dot" {
                    if self.state.tokens[prev].value.eq_str(".") {
                        self.state.tokens[prev].output = Some(js(self.chars.dot_literal));
                    }
                    if let Some(brace) = self.braces.last_mut() {
                        brace.dots = true;
                    }
                    self.state.tokens[prev].kind = "dots";
                    let mut out = self.state.tokens[prev].truthy_out();
                    out.push_str(".");
                    self.state.tokens[prev].output = Some(out);
                    self.state.tokens[prev].value.push_str(".");
                    continue;
                }
                if self.state.braces + self.state.parens == 0
                    && self.state.tokens[prev].kind != "bos"
                    && self.state.tokens[prev].kind != "slash"
                {
                    let mut tok = Token::new("text", value.clone());
                    tok.output = Some(js(self.chars.dot_literal));
                    self.push(tok);
                    continue;
                }
                let mut tok = Token::new("dot", value);
                tok.output = Some(js(self.chars.dot_literal));
                self.push(tok);
                continue;
            }

            if value.eq_str("?") {
                let prev = self.prev;
                let is_group = self.state.tokens[prev].value.eq_str("(");
                if !is_group
                    && self.opts.noextglob_not_true()
                    && self.peek(0) == Some(0x28)
                    && self.peek(1) != Some(0x3F)
                {
                    self.extglob_open("qmark", &value, EXTGLOB_QMARK);
                    continue;
                }
                if self.state.tokens[prev].kind == "paren" {
                    let next = self.peek(0);
                    let mut output = value.clone();
                    let prev_value = self.state.tokens[prev].value.clone();
                    if (prev_value.eq_str("(") && !is_lookaround_start(next))
                        || (next == Some(0x3C) && !remaining_has_group_open(&self.remaining()))
                    {
                        output = js("\\?");
                    }
                    let mut tok = Token::new("text", value);
                    tok.output = Some(output);
                    self.push(tok);
                    continue;
                }
                let mut tok = Token::new("qmark", value);
                if !self.opts.dot_truthy()
                    && (self.state.tokens[prev].kind == "slash"
                        || self.state.tokens[prev].kind == "bos")
                {
                    tok.output = Some(js(self.qmark_no_dot));
                } else {
                    tok.output = Some(js(self.chars.qmark));
                }
                self.push(tok);
                continue;
            }

            if value.eq_str("!") {
                if self.opts.noextglob_not_true()
                    && self.peek(0) == Some(0x28)
                    && (self.peek(1) != Some(0x3F) || !is_lookaround_start(self.peek(2)))
                {
                    self.extglob_open("negate", &value, EXTGLOB_NEGATE);
                    continue;
                }
                if self.opts.nonegate_not_true() && self.state.index == 0 {
                    self.negate();
                    continue;
                }
            }

            if value.eq_str("+") {
                let prev = self.prev;
                if self.opts.noextglob_not_true()
                    && self.peek(0) == Some(0x28)
                    && self.peek(1) != Some(0x3F)
                {
                    self.extglob_open("plus", &value, EXTGLOB_PLUS);
                    continue;
                }
                if self.state.tokens[prev].value.eq_str("(") || self.opts.regex_is_false() {
                    let mut tok = Token::new("plus", value.clone());
                    tok.output = Some(js(self.chars.plus_literal));
                    self.push(tok);
                    continue;
                }
                let prev_kind = self.state.tokens[prev].kind;
                if prev_kind == "bracket"
                    || prev_kind == "paren"
                    || prev_kind == "brace"
                    || self.state.parens > 0
                {
                    let tok = Token::new("plus", value);
                    self.push(tok);
                    continue;
                }
                let tok = Token::new("plus", js(self.chars.plus_literal));
                self.push(tok);
                continue;
            }

            if value.eq_str("@") {
                if self.opts.noextglob_not_true()
                    && self.peek(0) == Some(0x28)
                    && self.peek(1) != Some(0x3F)
                {
                    let mut tok = Token::new("at", value.clone());
                    tok.extglob = true;
                    tok.output = Some(js(""));
                    self.push(tok);
                    continue;
                }
                let tok = Token::new("text", value);
                self.push(tok);
                continue;
            }

            if !value.eq_str("*") {
                let mut value = value;
                if value.eq_str("$") || value.eq_str("^") {
                    let mut v = js("\\");
                    v.push_js(&value);
                    value = v;
                }
                let remaining = self.remaining();
                if let Some(run) = leading_non_specials(&remaining) {
                    value.push_js(&remaining.slice(0, Some(run as i32)));
                    self.state.index += run as i64;
                }
                let tok = Token::new("text", value);
                self.push(tok);
                continue;
            }

            // Stars.
            let prev = self.prev;
            if self.state.tokens[prev].kind == "globstar" || self.state.tokens[prev].star {
                self.state.tokens[prev].kind = "star";
                self.state.tokens[prev].star = true;
                self.state.tokens[prev].value.push_str("*");
                self.state.tokens[prev].output = Some(self.star.clone());
                self.state.backtrack = true;
                self.state.globstar = true;
                self.consume(&value, 0);
                continue;
            }

            let mut rest = self.remaining();
            if self.opts.noextglob_not_true() && starts_with_unquestioned_paren(&rest) {
                self.extglob_open("star", &value, EXTGLOB_STAR);
                continue;
            }

            if self.state.tokens[prev].kind == "star" {
                if self.opts.noglobstar_is_true() {
                    self.consume(&value, 0);
                    continue;
                }
                let prior = self.state.tokens[prev].prev.unwrap_or(0);
                let before = self.state.tokens[prior].prev;
                let prior_kind = self.state.tokens[prior].kind;
                let before_kind = before.map(|b| self.state.tokens[b].kind);
                let is_start = prior_kind == "slash" || prior_kind == "bos";
                let after_star = matches!(before_kind, Some("star") | Some("globstar"));

                if self.opts.bash_is_true()
                    && (!is_start || rest.unit(0).is_some_and(|c| c != 0x2F))
                {
                    let mut tok = Token::new("star", value.clone());
                    tok.output = Some(js(""));
                    self.push(tok);
                    continue;
                }

                let is_brace =
                    self.state.braces > 0 && (prior_kind == "comma" || prior_kind == "brace");
                let is_extglob =
                    !self.extglobs.is_empty() && (prior_kind == "pipe" || prior_kind == "paren");
                if !is_start && prior_kind != "paren" && !is_brace && !is_extglob {
                    let mut tok = Token::new("star", value.clone());
                    tok.output = Some(js(""));
                    self.push(tok);
                    continue;
                }

                // Strip consecutive `/**/`.
                loop {
                    if !rest.starts_with("/**") {
                        break;
                    }
                    let after = self
                        .input
                        .unit((self.state.index + 4).max(0) as usize)
                        .filter(|&c| c != 0);
                    if after.is_some() && after != Some(0x2F) {
                        break;
                    }
                    rest = rest.slice(3, None);
                    self.consume(&js("/**"), 3);
                }

                let is_end = self.eos()
                    || (self.state.parens > 0
                        && rest == closing_parens(self.state.parens)
                        && !self.extglobs.iter().any(|ext| ext.kind == EXTGLOB_NEGATE));

                if prior_kind == "bos" && self.eos() {
                    let globstar =
                        globstar_source(&self.chars, self.opts.dot_truthy(), self.capture);
                    self.state.tokens[prev].kind = "globstar";
                    self.state.tokens[prev].value.push_str("*");
                    self.state.tokens[prev].output = Some(globstar.clone());
                    self.state.output = globstar;
                    self.state.globstar = true;
                    self.consume(&value, 0);
                    continue;
                }

                if prior_kind == "slash" && before_kind != Some("bos") && !after_star && is_end {
                    let prior_out_len = self.state.tokens[prior].out().len();
                    let prev_out_len = self.state.tokens[prev].out().len();
                    self.state.output = self
                        .state
                        .output
                        .slice(0, Some(-((prior_out_len + prev_out_len) as i32)));
                    let mut prior_out = js("(?:");
                    prior_out.push_js(&self.state.tokens[prior].out());
                    self.state.tokens[prior].output = Some(prior_out);

                    let mut globstar =
                        globstar_source(&self.chars, self.opts.dot_truthy(), self.capture);
                    globstar.push_str(if self.opts.strict_slashes_truthy() {
                        ")"
                    } else {
                        "|$)"
                    });
                    self.state.tokens[prev].kind = "globstar";
                    self.state.tokens[prev].output = Some(globstar.clone());
                    self.state.tokens[prev].value.push_str("*");
                    self.state.globstar = true;
                    self.state.output.push_js(&self.state.tokens[prior].out());
                    self.state.output.push_js(&globstar);
                    self.consume(&value, 0);
                    continue;
                }

                if prior_kind == "slash" && before_kind != Some("bos") && rest.unit(0) == Some(0x2F)
                {
                    let end = if rest.unit(1).is_some() { "|$" } else { "" };
                    let prior_out_len = self.state.tokens[prior].out().len();
                    let prev_out_len = self.state.tokens[prev].out().len();
                    self.state.output = self
                        .state
                        .output
                        .slice(0, Some(-((prior_out_len + prev_out_len) as i32)));
                    let mut prior_out = js("(?:");
                    prior_out.push_js(&self.state.tokens[prior].out());
                    self.state.tokens[prior].output = Some(prior_out);

                    let mut globstar =
                        globstar_source(&self.chars, self.opts.dot_truthy(), self.capture);
                    globstar.push_str(self.chars.slash_literal);
                    globstar.push_str("|");
                    globstar.push_str(self.chars.slash_literal);
                    globstar.push_str(end);
                    globstar.push_str(")");
                    self.state.tokens[prev].kind = "globstar";
                    self.state.tokens[prev].output = Some(globstar.clone());
                    self.state.tokens[prev].value.push_str("*");
                    self.state.globstar = true;
                    self.state.output.push_js(&self.state.tokens[prior].out());
                    self.state.output.push_js(&globstar);

                    let mut consumed = value.clone();
                    consumed.push_js(&self.advance());
                    self.consume(&consumed, 0);

                    let mut tok = Token::new("slash", js("/"));
                    tok.output = Some(js(""));
                    self.push(tok);
                    continue;
                }

                if prior_kind == "bos" && rest.unit(0) == Some(0x2F) {
                    let mut globstar = js("(?:^|");
                    globstar.push_str(self.chars.slash_literal);
                    globstar.push_str("|");
                    globstar.push_js(&globstar_source(
                        &self.chars,
                        self.opts.dot_truthy(),
                        self.capture,
                    ));
                    globstar.push_str(self.chars.slash_literal);
                    globstar.push_str(")");
                    self.state.tokens[prev].kind = "globstar";
                    self.state.tokens[prev].value.push_str("*");
                    self.state.tokens[prev].output = Some(globstar.clone());
                    self.state.output = globstar;
                    self.state.globstar = true;

                    let mut consumed = value.clone();
                    consumed.push_js(&self.advance());
                    self.consume(&consumed, 0);

                    let mut tok = Token::new("slash", js("/"));
                    tok.output = Some(js(""));
                    self.push(tok);
                    continue;
                }

                // Remove the single star from the output and make it a globstar.
                let prev_out_len = self.state.tokens[prev].out().len();
                self.state.output = self.state.output.slice(0, Some(-(prev_out_len as i32)));
                let globstar = globstar_source(&self.chars, self.opts.dot_truthy(), self.capture);
                self.state.tokens[prev].kind = "globstar";
                self.state.tokens[prev].output = Some(globstar.clone());
                self.state.tokens[prev].value.push_str("*");
                self.state.output.push_js(&globstar);
                self.state.globstar = true;
                self.consume(&value, 0);
                continue;
            }

            let mut token = Token::new("star", value.clone());
            token.output = Some(self.star.clone());

            if self.opts.bash_is_true() {
                let mut out = js(".*?");
                let prev_kind = self.state.tokens[self.prev].kind;
                if prev_kind == "bos" || prev_kind == "slash" {
                    let mut prefixed = js(self.nodot);
                    prefixed.push_js(&out);
                    out = prefixed;
                }
                token.output = Some(out);
                self.push(token);
                continue;
            }

            let prev = self.prev;
            let prev_kind = self.state.tokens[prev].kind;
            if (prev_kind == "bracket" || prev_kind == "paren") && self.opts.regex_is_true() {
                token.output = Some(js("*"));
                self.push(token);
                continue;
            }

            if self.state.index == self.state.start as i64
                || prev_kind == "slash"
                || prev_kind == "dot"
            {
                let extra: &str = if prev_kind == "dot" {
                    self.chars.no_dot_slash
                } else if self.opts.dot_truthy() {
                    self.chars.no_dots_slash
                } else {
                    self.nodot
                };
                self.state.output.push_str(extra);
                let mut prev_out = self.state.tokens[prev].truthy_out();
                prev_out.push_str(extra);
                self.state.tokens[prev].output = Some(prev_out);

                if self.peek(0) != Some(0x2A) {
                    self.state.output.push_str(self.chars.one_char);
                    let mut prev_out = self.state.tokens[prev].truthy_out();
                    prev_out.push_str(self.chars.one_char);
                    self.state.tokens[prev].output = Some(prev_out);
                }
            }

            self.push(token);
        }

        while self.state.brackets > 0 {
            if self.opts.strict_brackets_is_true() {
                return Err(JsError::syntax_error(syntax_error("closing", "]")));
            }
            self.state.output = utils::escape_last(&self.state.output, 0x5B, None);
            self.decrement("brackets");
        }

        while self.state.parens > 0 {
            if self.opts.strict_brackets_is_true() {
                return Err(JsError::syntax_error(syntax_error("closing", ")")));
            }
            self.state.output = utils::escape_last(&self.state.output, 0x28, None);
            self.decrement("parens");
        }

        while self.state.braces > 0 {
            if self.opts.strict_brackets_is_true() {
                return Err(JsError::syntax_error(syntax_error("closing", "}")));
            }
            self.state.output = utils::escape_last(&self.state.output, 0x7B, None);
            self.decrement("braces");
        }

        if self.opts.strict_slashes_not_true()
            && (self.state.tokens[self.prev].kind == "star"
                || self.state.tokens[self.prev].kind == "bracket")
        {
            let mut tok = Token::new("maybe_slash", js(""));
            let mut out = js(self.chars.slash_literal);
            out.push_str("?");
            tok.output = Some(out);
            self.push(tok);
        }

        if self.state.backtrack {
            let mut output = JString::new();
            for token in &self.state.tokens[..self.state.live] {
                output.push_js(&token.out());
                if let Some(suffix) = &token.suffix {
                    output.push_js(suffix);
                }
            }
            self.state.output = output;
        }

        Ok(())
    }

    /// The fast paths of the tokenizer.
    fn fast_path(&mut self) {
        let input = self.input.clone();
        let mut backslashes = false;
        let mut output = fastpaths_replace(
            &input,
            &self.star,
            self.qmark_no_dot,
            self.chars.qmark,
            self.chars.dot_literal,
            &mut backslashes,
        );
        if backslashes {
            if self.opts.unescape_is_true() {
                let mut stripped = JString::new();
                for &u in output.as_units() {
                    if u != 0x5C {
                        stripped.push_unit(u);
                    }
                }
                output = stripped;
            } else {
                output = collapse_backslashes(&output);
            }
        }

        if output == input && self.opts.contains_is_true() {
            self.state.output = input;
            return;
        }
        let negated = self.state.negated;
        self.state.output = utils::wrap_output(&output, negated, self.opts.contains_truthy());
    }
}

/// Whether the string starts with `*` or `!`.
fn starts_with_star_or_bang(input: &JString) -> bool {
    matches!(input.unit(0), Some(0x2A) | Some(0x21))
}

/// `[/()[\]{}"]`.
fn has_fastpath_specials(input: &JString) -> bool {
    input
        .as_units()
        .iter()
        .any(|&c| matches!(c, 0x2F | 0x28 | 0x29 | 0x5B | 0x5D | 0x7B | 0x7D | 0x22))
}

/// The number of backslashes at the start of the string (`/^\\+/`).
fn leading_backslashes(s: &JString) -> usize {
    s.as_units().iter().take_while(|&&c| c == 0x5C).count()
}

/// `/^[^@![\].,$*+?^{}()|\\/]+/`: the leading run of characters that are not
/// special to the parser.
fn leading_non_specials(s: &JString) -> Option<usize> {
    let mut n = 0;
    for &c in s.as_units() {
        if matches!(
            c,
            0x40 | 0x21
                | 0x5B
                | 0x5D
                | 0x2E
                | 0x2C
                | 0x24
                | 0x2A
                | 0x2B
                | 0x3F
                | 0x5E
                | 0x7B
                | 0x7D
                | 0x28
                | 0x29
                | 0x7C
                | 0x5C
                | 0x2F
        ) {
            break;
        }
        n += 1;
    }
    if n == 0 {
        None
    } else {
        Some(n)
    }
}

/// Whether the string consists only of closing parentheses.
fn all_closing_parens(s: &JString) -> bool {
    !s.is_empty() && s.as_units().iter().all(|&c| c == 0x29)
}

/// `')'.repeat(n)`.
fn closing_parens(n: i64) -> JString {
    let mut out = JString::new();
    for _ in 0..n {
        out.push_str(")");
    }
    out
}

/// `/^\.[^\\/.]+$/`.
fn is_dot_suffix(rest: &JString) -> bool {
    let units = rest.as_units();
    if units.first() != Some(&0x2E) {
        return false;
    }
    if units.len() == 1 {
        return false;
    }
    units[1..].iter().all(|&c| !matches!(c, 0x5C | 0x2F | 0x2E))
}

/// `/^\([^?]/`: a `(` followed by one code unit that is not `?`. A lone `(` at the
/// end of the string does not match, since `[^?]` needs one unit to consume.
fn starts_with_unquestioned_paren(s: &JString) -> bool {
    s.unit(0) == Some(0x28) && s.unit(1).is_some_and(|c| c != 0x3F)
}

/// `/[!=<:]/` on a single unit.
fn is_lookaround_start(c: Option<u16>) -> bool {
    matches!(c, Some(0x21) | Some(0x3D) | Some(0x3C) | Some(0x3A))
}

/// `/<([!=]|\w+>)/`.
fn remaining_has_group_open(s: &JString) -> bool {
    let units = s.as_units();
    for (i, &c) in units.iter().enumerate() {
        if c != 0x3C {
            continue;
        }
        let next = units.get(i + 1);
        if matches!(next, Some(0x21) | Some(0x3D)) {
            return true;
        }
        let mut j = i + 1;
        let start = j;
        while j < units.len() && (is_word_unit(units[j])) {
            j += 1;
        }
        if j > start && units.get(j) == Some(&0x3E) {
            return true;
        }
    }
    false
}

/// `output.replace(/\\+/g, m => m.length % 2 === 0 ? '\\\\' : (m ? '\\' : ''))`.
fn collapse_backslashes(s: &JString) -> JString {
    let units = s.as_units();
    let mut out = JString::new();
    let mut i = 0;
    while i < units.len() {
        if units[i] == 0x5C {
            let mut n = 0;
            while i + n < units.len() && units[i + n] == 0x5C {
                n += 1;
            }
            if n % 2 == 0 {
                out.push_str("\\\\");
            } else {
                out.push_str("\\");
            }
            i += n;
            continue;
        }
        out.push_unit(units[i]);
        i += 1;
    }
    out
}

/// A word character of `\w` (non-unicode mode).
fn is_word_unit(c: u16) -> bool {
    matches!(c, 0x30..=0x39 | 0x41..=0x5A | 0x61..=0x7A | 0x5F)
}

/// The `REGEX_SPECIAL_CHARS_BACKREF` replacement of the fast paths.
fn fastpaths_replace(
    input: &JString,
    star: &JString,
    qmark_no_dot: &str,
    qmark: &str,
    dot_literal: &str,
    backslashes: &mut bool,
) -> JString {
    let units = input.as_units();
    let mut out = JString::new();
    let mut i = 0;
    while i < units.len() {
        let c = units[i];
        if c == 0x5C {
            // `(\\?)`: try with the backslash, then without it.
            if let Some(&next) = units.get(i + 1) {
                if !is_word_unit(next) {
                    let mut run = 1;
                    while i + 1 + run < units.len() && units[i + 1 + run] == next {
                        run += 1;
                    }
                    let rest_len = run - 1;
                    out.push_js(&replacer(
                        i,
                        run + 1,
                        true,
                        next,
                        rest_len,
                        star,
                        qmark_no_dot,
                        qmark,
                        dot_literal,
                        backslashes,
                    ));
                    i += run + 1;
                    continue;
                }
            }
            // Without the escape: a run of backslashes.
            let mut run = 1;
            while i + run < units.len() && units[i + run] == 0x5C {
                run += 1;
            }
            out.push_js(&replacer(
                i,
                run,
                false,
                0x5C,
                run - 1,
                star,
                qmark_no_dot,
                qmark,
                dot_literal,
                backslashes,
            ));
            i += run;
            continue;
        }
        if !is_word_unit(c) {
            let mut run = 1;
            while i + run < units.len() && units[i + run] == c {
                run += 1;
            }
            out.push_js(&replacer(
                i,
                run,
                false,
                c,
                run - 1,
                star,
                qmark_no_dot,
                qmark,
                dot_literal,
                backslashes,
            ));
            i += run;
            continue;
        }
        out.push_unit(c);
        i += 1;
    }
    out
}

/// The replacer of `REGEX_SPECIAL_CHARS_BACKREF`: `(m, esc, chars, first,
/// rest, index)`.
#[allow(clippy::too_many_arguments)]
fn replacer(
    index: usize,
    matched_len: usize,
    escaped: bool,
    first_unit: u16,
    rest_len: usize,
    star: &JString,
    qmark_no_dot: &str,
    qmark: &str,
    dot_literal: &str,
    backslashes: &mut bool,
) -> JString {
    let esc_len = if escaped { 1 } else { 0 };
    let chars_len = matched_len - esc_len;
    let mut matched = JString::new();
    if escaped {
        matched.push_unit(0x5C);
    }
    for _ in 0..chars_len {
        matched.push_unit(first_unit);
    }

    let mut out = JString::new();
    if first_unit == 0x5C {
        *backslashes = true;
        return matched;
    }
    if first_unit == 0x3F {
        if escaped {
            out.push_unit(0x5C);
            out.push_unit(0x3F);
            for _ in 0..rest_len {
                out.push_str(qmark);
            }
            return out;
        }
        if index == 0 {
            out.push_str(qmark_no_dot);
            for _ in 0..rest_len {
                out.push_str(qmark);
            }
            return out;
        }
        for _ in 0..chars_len {
            out.push_str(qmark);
        }
        return out;
    }
    if first_unit == 0x2E {
        for _ in 0..chars_len {
            out.push_str(dot_literal);
        }
        return out;
    }
    if first_unit == 0x2A {
        if escaped {
            out.push_unit(0x5C);
            out.push_unit(0x2A);
            if rest_len > 0 {
                out.push_js(star);
            }
            return out;
        }
        return star.clone();
    }
    if escaped {
        return matched;
    }
    out.push_unit(0x5C);
    out.push_js(&matched);
    out
}

/// `splitTopLevel(input)`: the top-level branches of an extglob body.
fn split_top_level(input: &JString) -> Vec<JString> {
    let units = input.as_units();
    let mut parts = Vec::new();
    let mut bracket = 0i64;
    let mut paren = 0i64;
    let mut quote = 0i64;
    let mut value = JString::new();
    let mut escaped = false;
    let mut i = 0;
    while i < units.len() {
        // `for (const ch of input)` iterates code points, but every comparison
        // is against a single-unit string, so unit iteration is equal.
        let ch = units[i];
        if escaped {
            value.push_unit(ch);
            escaped = false;
            i += 1;
            continue;
        }
        if ch == 0x5C {
            value.push_unit(ch);
            escaped = true;
            i += 1;
            continue;
        }
        if ch == 0x22 {
            quote = if quote == 1 { 0 } else { 1 };
            value.push_unit(ch);
            i += 1;
            continue;
        }
        if quote == 0 {
            if ch == 0x5B {
                bracket += 1;
            } else if ch == 0x5D && bracket > 0 {
                bracket -= 1;
            } else if bracket == 0 {
                if ch == 0x28 {
                    paren += 1;
                } else if ch == 0x29 && paren > 0 {
                    paren -= 1;
                } else if ch == 0x7C && paren == 0 {
                    parts.push(std::mem::take(&mut value));
                    i += 1;
                    continue;
                }
            }
        }
        value.push_unit(ch);
        i += 1;
    }
    parts.push(value);
    parts
}

/// `isPlainBranch(branch)`.
fn is_plain_branch(branch: &JString) -> bool {
    let mut escaped = false;
    for &ch in branch.as_units() {
        if escaped {
            escaped = false;
            continue;
        }
        if ch == 0x5C {
            escaped = true;
            continue;
        }
        if matches!(
            ch,
            0x3F | 0x2A | 0x2B | 0x40 | 0x21 | 0x28 | 0x29 | 0x5B | 0x5D | 0x7B | 0x7D
        ) {
            return false;
        }
    }
    true
}

/// `normalizeSimpleBranch(branch)`: unwrap `@(...)` and drop escapes. Returns
/// `None` for the JavaScript `undefined`.
fn normalize_simple_branch(branch: &JString) -> Option<JString> {
    let mut value = branch.trim();
    while unwrap_at_pattern(&value) {
        value = value.slice(2, Some(-1));
    }
    if !is_plain_branch(&value) {
        return None;
    }
    // `value.replace(/\\(.)/g, '$1')`.
    let units = value.as_units();
    let mut out = JString::new();
    let mut i = 0;
    while i < units.len() {
        if units[i] == 0x5C && i + 1 < units.len() {
            out.push_unit(units[i + 1]);
            i += 2;
            continue;
        }
        out.push_unit(units[i]);
        i += 1;
    }
    Some(out)
}

/// `/^@\([^\\()[\]{}|]+\)$/`.
fn unwrap_at_pattern(value: &JString) -> bool {
    let units = value.as_units();
    if units.len() < 4 {
        return false;
    }
    if units[0] != 0x40 || units[1] != 0x28 || units[units.len() - 1] != 0x29 {
        return false;
    }
    for &u in &units[2..units.len() - 1] {
        if matches!(u, 0x5C | 0x28 | 0x29 | 0x5B | 0x5D | 0x7B | 0x7D | 0x7C) {
            return false;
        }
    }
    units.len() - 3 > 0
}

/// `hasRepeatedCharPrefixOverlap(branches)`.
fn has_repeated_char_prefix_overlap(branches: &[JString]) -> bool {
    let values: Vec<JString> = branches
        .iter()
        .filter_map(normalize_simple_branch)
        .filter(|v| !v.is_empty())
        .collect();
    for i in 0..values.len() {
        for j in (i + 1)..values.len() {
            let a = &values[i];
            let b = &values[j];
            let Some(char_unit) = a.unit(0) else {
                continue;
            };
            if !is_all_same_char(a, char_unit) || !is_all_same_char(b, char_unit) {
                continue;
            }
            if a == b || starts_with_units(a, b) || starts_with_units(b, a) {
                return true;
            }
        }
    }
    false
}

/// Whether the string is one character repeated.
fn is_all_same_char(s: &JString, unit: u16) -> bool {
    !s.is_empty() && s.as_units().iter().all(|&c| c == unit)
}

/// `String.prototype.startsWith` on another JavaScript string.
fn starts_with_units(s: &JString, prefix: &JString) -> bool {
    s.as_units().starts_with(prefix.as_units())
}

/// `parseRepeatedExtglob(pattern, requireEnd)`.
struct RepeatedExtglob {
    kind: u16,
    body: JString,
    end: usize,
}

fn parse_repeated_extglob(pattern: &JString, require_end: bool) -> Option<RepeatedExtglob> {
    let units = pattern.as_units();
    let first = *units.first()?;
    if first != 0x2B && first != 0x2A {
        return None;
    }
    if units.get(1) != Some(&0x28) {
        return None;
    }
    let mut bracket = 0i64;
    let mut paren = 0i64;
    let mut quote = 0i64;
    let mut escaped = false;
    for i in 1..units.len() {
        let ch = units[i];
        if escaped {
            escaped = false;
            continue;
        }
        if ch == 0x5C {
            escaped = true;
            continue;
        }
        if ch == 0x22 {
            quote = if quote == 1 { 0 } else { 1 };
            continue;
        }
        if quote == 1 {
            continue;
        }
        if ch == 0x5B {
            bracket += 1;
            continue;
        }
        if ch == 0x5D && bracket > 0 {
            bracket -= 1;
            continue;
        }
        if bracket > 0 {
            continue;
        }
        if ch == 0x28 {
            paren += 1;
            continue;
        }
        if ch == 0x29 {
            paren -= 1;
            if paren == 0 {
                if require_end && i != units.len() - 1 {
                    return None;
                }
                return Some(RepeatedExtglob {
                    kind: first,
                    body: pattern.slice(2, Some(i as i32)),
                    end: i,
                });
            }
        }
    }
    None
}

/// `buildCharClassStar(chars)`.
fn build_char_class_star(chars: &[JString]) -> JString {
    let mut out = JString::new();
    if chars.len() == 1 {
        out.push_js(&utils::escape_regex(&chars[0]));
    } else {
        out.push_str("[");
        for ch in chars {
            out.push_js(&utils::escape_regex(ch));
        }
        out.push_str("]");
    }
    out.push_str("*");
    out
}

/// `getStarExtglobSequenceChars(pattern)`.
fn get_star_extglob_sequence_chars(pattern: &JString) -> Option<Vec<JString>> {
    let mut index = 0;
    let mut chars: Vec<JString> = Vec::new();
    while index < pattern.len() {
        let rest = pattern.slice(index as i32, None);
        let found = parse_repeated_extglob(&rest, false)?;
        if found.kind != 0x2A {
            return None;
        }
        let branches: Vec<JString> = split_top_level(&found.body)
            .into_iter()
            .map(|b| b.trim())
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

/// `repeatedExtglobRecursion(pattern)`.
fn repeated_extglob_recursion(pattern: &JString) -> usize {
    let mut depth = 0;
    let mut value = pattern.trim();
    while let Some(found) = parse_repeated_extglob(&value, true) {
        depth += 1;
        value = found.body.trim();
    }
    depth
}

/// The result of `analyzeRepeatedExtglob`.
struct RepeatedAnalysis {
    risky: bool,
    safe_output: Option<JString>,
}

/// `analyzeRepeatedExtglob(body, options)`.
fn analyze_repeated_extglob(body: &JString, options: &Options) -> RepeatedAnalysis {
    let not_risky = RepeatedAnalysis {
        risky: false,
        safe_output: None,
    };
    let is_false = options
        .max_extglob_recursion
        .as_ref()
        .map(|v| v.strict_equals(&Value::Bool(false)))
        .unwrap_or(false);
    if is_false {
        return not_risky;
    }
    let max = match &options.max_extglob_recursion {
        Some(Value::Number(n)) => *n,
        _ => constants::DEFAULT_MAX_EXTGLOB_RECURSION,
    };

    let branches: Vec<JString> = split_top_level(body)
        .into_iter()
        .map(|b| b.trim())
        .collect();

    if branches.len() > 1 {
        let any_empty = branches.iter().any(|b| b.is_empty());
        let any_wildcard = branches.iter().any(all_stars_or_qmarks);
        if any_empty || any_wildcard || has_repeated_char_prefix_overlap(&branches) {
            return RepeatedAnalysis {
                risky: true,
                safe_output: None,
            };
        }
    }

    let mut safe_chars: Vec<JString> = Vec::new();
    let mut saw_star_sequence = false;
    let mut combinable = true;

    for branch in &branches {
        if let Some(chars) = get_star_extglob_sequence_chars(branch) {
            saw_star_sequence = true;
            safe_chars.extend(chars);
            continue;
        }
        if let Some(literal) = normalize_simple_branch(branch) {
            if !literal.is_empty() && literal.len() == 1 {
                safe_chars.push(literal);
                continue;
            }
        }
        combinable = false;
        if (repeated_extglob_recursion(branch) as f64) > max {
            return RepeatedAnalysis {
                risky: true,
                safe_output: None,
            };
        }
    }

    if saw_star_sequence {
        if combinable {
            // `[...new Set(safeChars)]` keeps the first of each equal string.
            let mut unique: Vec<JString> = Vec::new();
            for ch in &safe_chars {
                if !unique.iter().any(|u| u == ch) {
                    unique.push(ch.clone());
                }
            }
            return RepeatedAnalysis {
                risky: true,
                safe_output: Some(build_char_class_star(&unique)),
            };
        }
        return RepeatedAnalysis {
            risky: true,
            safe_output: None,
        };
    }

    not_risky
}

/// `/^[*?]+$/`.
fn all_stars_or_qmarks(s: &JString) -> bool {
    !s.is_empty() && s.as_units().iter().all(|&c| c == 0x2A || c == 0x3F)
}

/// `expandRange(args, options)`.
fn expand_range(args: &[JString], options: &Options) -> JString {
    // `options.expandRange(...args, options)`: with fewer than two collected
    // range values the called function's second parameter is the options
    // object, which stringifies to "[object Object]", and with none its first
    // parameter is too.
    let (first, second) = match args.len() {
        0 => (js("[object Object]"), js("undefined")),
        1 => (args[0].clone(), js("[object Object]")),
        _ => (args[0].clone(), args[1].clone()),
    };

    match options.expand_range {
        Some(ExpandRange::Group) => {
            let mut out = js("([");
            out.push_js(&first);
            out.push_str("-");
            out.push_js(&second);
            out.push_str("])");
            out
        }
        Some(ExpandRange::Alternate) => {
            let mut out = js("(");
            out.push_js(&first);
            out.push_str("|");
            out.push_js(&second);
            out.push_str(")");
            out
        }
        // `(${fill(a, b, { toRegex: true })})` of the library's tests: the
        // `to-regex-range` helper's source for the numeric range, and a
        // character class for anything else.
        Some(ExpandRange::FillRange) => {
            let a = first.to_rust_string();
            let b = second.to_rust_string();
            let mut out = js("(");
            out.push_str(&fill_range_regex(&a, &b));
            out.push_str(")");
            out
        }
        None => {
            // `args.sort()`: the default sort compares the strings' code units.
            let mut sorted = args.to_vec();
            sorted.sort_by(|a, b| a.as_units().cmp(b.as_units()));
            let mut value = js("[");
            for (i, arg) in sorted.iter().enumerate() {
                if i > 0 {
                    value.push_str("-");
                }
                value.push_js(arg);
            }
            value.push_str("]");
            if crate::regex::Regex::new(value.as_units(), "").is_ok() {
                value
            } else {
                let mut out = JString::new();
                for (i, arg) in sorted.iter().enumerate() {
                    if i > 0 {
                        out.push_str("..");
                    }
                    out.push_js(&utils::escape_regex(arg));
                }
                out
            }
        }
    }
}

/// The source the `to-regex-range` helper builds for a brace range: a
/// character class for one code unit, and the alternation of the character
/// classes of the numeric range for numbers.
fn fill_range_regex(a: &str, b: &str) -> String {
    if a.len() == 1 && b.len() == 1 && a.as_bytes()[0].is_ascii() && b.as_bytes()[0].is_ascii() {
        return format!("[{a}-{b}]");
    }
    match (a.parse::<u64>(), b.parse::<u64>()) {
        (Ok(from), Ok(to)) if from <= to => format!("(?:{})", numeric_range(from, to)),
        _ => format!("[{a}-{b}]"),
    }
}

/// The numbers `from` to `to` as an alternation of character classes, split
/// where the length of the numbers and their leading digit change.
fn numeric_range(from: u64, to: u64) -> String {
    if from == to {
        return from.to_string();
    }
    let low_len = from.to_string().len();
    let high = to.to_string();
    let mut parts: Vec<String> = Vec::new();
    let mut start = from;
    for digits in low_len..=high.len() {
        let top = if digits == high.len() {
            to
        } else {
            10u64.pow(digits as u32) - 1
        };
        if start <= top {
            parts.push(same_length_range(&start.to_string(), &top.to_string()));
        }
        // Saturates for the widest range, whose bound is never read again.
        start = 10u64.saturating_pow(digits as u32);
    }
    parts.join("|")
}

/// The numbers of one length, from `low` to `high`, as an alternation of
/// character classes.
fn same_length_range(low: &str, high: &str) -> String {
    if low == high {
        return low.to_string();
    }
    if low.len() == 1 {
        return format!("[{low}-{high}]");
    }
    let first_low = low.as_bytes()[0];
    let first_high = high.as_bytes()[0];
    if first_low == first_high {
        let rest = same_length_range(&low[1..], &high[1..]);
        return format!("{}{rest}", first_low as char);
    }
    let zeros = "0".repeat(low.len() - 1);
    let nines = "9".repeat(low.len() - 1);
    let mut parts: Vec<String> = Vec::new();
    let mut run: Option<(u8, u8)> = None;
    for digit in first_low..=first_high {
        let sub_low = if digit == first_low {
            low.to_string()
        } else {
            format!("{}{zeros}", digit as char)
        };
        let sub_high = if digit == first_high {
            high.to_string()
        } else {
            format!("{}{nines}", digit as char)
        };
        let full = sub_low[1..] == *zeros && sub_high[1..] == *nines;
        if full {
            run = match run {
                Some((from, _)) => Some((from, digit)),
                None => Some((digit, digit)),
            };
        } else {
            flush_full_run(&mut parts, &mut run, zeros.len());
            parts.push(format!(
                "{}{}",
                digit as char,
                same_length_range(&sub_low[1..], &sub_high[1..])
            ));
        }
    }
    flush_full_run(&mut parts, &mut run, zeros.len());
    parts.join("|")
}

/// A run of leading digits whose numbers fill their length entirely, as
/// `[d1-d2]` followed by `[0-9]` classes.
fn flush_full_run(parts: &mut Vec<String>, run: &mut Option<(u8, u8)>, rest: usize) {
    if let Some((from, to)) = *run {
        let mut out = String::new();
        if from == to {
            out.push(from as char);
        } else {
            out.push_str(&format!("[{}-{}]", from as char, to as char));
        }
        for _ in 0..rest {
            out.push_str("[0-9]");
        }
        parts.push(out);
    }
    *run = None;
}

/// `parse.fastpaths(input, options)`.
pub fn fastpaths(input: &JString, options: &Options) -> Result<Option<JString>> {
    let max = options.max_length(constants::MAX_LENGTH);
    let len = input.len() as f64;
    if len > max {
        return Err(too_long(len, max));
    }

    let input = match constants::replacement(&input.to_rust_string()) {
        Some(r) => js(r),
        None => input.clone(),
    };

    let chars = constants::glob_chars(options.windows());
    let nodot: &'static str = if options.dot_truthy() {
        chars.no_dots
    } else {
        chars.no_dot
    };
    let slash_dot: &'static str = if options.dot_truthy() {
        chars.no_dots_slash
    } else {
        chars.no_dot
    };
    let capture: &'static str = if options.capture_truthy() { "" } else { "?:" };
    let mut star = if options.bash_is_true() {
        js(".*?")
    } else {
        js(chars.star)
    };
    if options.capture_truthy() {
        let mut wrapped = js("(");
        wrapped.push_js(&star);
        wrapped.push_str(")");
        star = wrapped;
    }
    let noglobstar = options.noglobstar_is_true();
    let dot = options.dot_truthy();
    let star_for_globstar = star.clone();

    fn create(
        s: &JString,
        chars: &GlobChars,
        nodot: &str,
        slash_dot: &str,
        star: &JString,
        globstar: &dyn Fn() -> JString,
    ) -> Option<JString> {
        let mut out = JString::new();
        if s.eq_str("*") {
            out.push_str(nodot);
            out.push_str(chars.one_char);
            out.push_js(star);
            return Some(out);
        }
        if s.eq_str(".*") {
            out.push_str(chars.dot_literal);
            out.push_str(chars.one_char);
            out.push_js(star);
            return Some(out);
        }
        if s.eq_str("*.*") {
            out.push_str(nodot);
            out.push_js(star);
            out.push_str(chars.dot_literal);
            out.push_str(chars.one_char);
            out.push_js(star);
            return Some(out);
        }
        if s.eq_str("*/*") {
            out.push_str(nodot);
            out.push_js(star);
            out.push_str(chars.slash_literal);
            out.push_str(chars.one_char);
            out.push_str(slash_dot);
            out.push_js(star);
            return Some(out);
        }
        if s.eq_str("**") {
            out.push_str(nodot);
            out.push_js(&globstar());
            return Some(out);
        }
        if s.eq_str("**/*") {
            out.push_str("(?:");
            out.push_str(nodot);
            out.push_js(&globstar());
            out.push_str(chars.slash_literal);
            out.push_str(")?");
            out.push_str(slash_dot);
            out.push_str(chars.one_char);
            out.push_js(star);
            return Some(out);
        }
        if s.eq_str("**/*.*") {
            out.push_str("(?:");
            out.push_str(nodot);
            out.push_js(&globstar());
            out.push_str(chars.slash_literal);
            out.push_str(")?");
            out.push_str(slash_dot);
            out.push_js(star);
            out.push_str(chars.dot_literal);
            out.push_str(chars.one_char);
            out.push_js(star);
            return Some(out);
        }
        if s.eq_str("**/.*") {
            out.push_str("(?:");
            out.push_str(nodot);
            out.push_js(&globstar());
            out.push_str(chars.slash_literal);
            out.push_str(")?");
            out.push_str(chars.dot_literal);
            out.push_str(chars.one_char);
            out.push_js(star);
            return Some(out);
        }
        // `^(.*?)\.(\w+)$`
        let (head, tail) = split_extension(s)?;
        if head.eq_str("**") {
            return None;
        }
        let mut source = create(&head, chars, nodot, slash_dot, star, globstar)?;
        source.push_str(chars.dot_literal);
        source.push_js(&tail);
        Some(source)
    }

    let globstar = move || {
        if noglobstar {
            return star_for_globstar.clone();
        }
        globstar_source(&chars, dot, capture)
    };

    let mut state_prefix = JString::new();
    let output = utils::remove_prefix(&input, &mut state_prefix);
    let mut source = create(&output, &chars, nodot, slash_dot, &star, &globstar);

    if let Some(source) = source.as_mut() {
        if options.strict_slashes_not_true() {
            source.push_str(chars.slash_literal);
            source.push_str("?");
        }
    }
    Ok(source)
}

/// `^(.*?)\.(\w+)$`: the shortest head before a dot whose tail is all word
/// characters.
fn split_extension(s: &JString) -> Option<(JString, JString)> {
    let units = s.as_units();
    for split in 0..units.len() {
        if units[split] != 0x2E {
            continue;
        }
        let tail = &units[split + 1..];
        if tail.is_empty() || !tail.iter().all(|&c| is_word_unit(c)) {
            continue;
        }
        return Some((
            s.slice(0, Some(split as i32)),
            s.slice((split + 1) as i32, None),
        ));
    }
    None
}

#[cfg(test)]
mod tests {
    use super::{fill_range_regex, numeric_range};

    #[test]
    fn fill_ranges_build_character_class_alternations() {
        assert_eq!(fill_range_regex("4", "10"), "(?:[4-9]|10)");
        assert_eq!(fill_range_regex("4", "43"), "(?:[4-9]|[1-3][0-9]|4[0-3])");
        assert_eq!(fill_range_regex("1", "100"), "(?:[1-9]|[1-9][0-9]|100)");
        assert_eq!(fill_range_regex("10", "27"), "(?:1[0-9]|2[0-7])");
        assert_eq!(fill_range_regex("100", "100"), "(?:100)");
        assert_eq!(fill_range_regex("a", "e"), "[a-e]");
    }

    #[test]
    fn fill_ranges_of_the_widest_numbers_do_not_overflow() {
        assert!(!numeric_range(1, u64::MAX).is_empty());
        assert_eq!(numeric_range(0, 0), "0");
    }
}
