// SPDX-License-Identifier: MIT
// Copyright (c) 2017-present, Jon Schlinkert.

//! Parsing a glob into the source of a regular expression.

use std::sync::OnceLock;

use crate::constants::{self, ExtglobKind, GlobChars};
use crate::error::{Error, Result};
use crate::extglob::analyze_repeated_extglob;
use crate::js::number::number_to_string;
use crate::js::string::{js, JsString};
use crate::js::value::{Object, Value};
use crate::options::Options;
use crate::regex::Regex;
use crate::utils;

/// The kinds of token the parser produces.
#[derive(Clone, Copy, PartialEq, Eq, Debug, Default)]
pub enum Ty {
    #[default]
    Bos,
    Text,
    Paren,
    Bracket,
    Brace,
    Comma,
    Slash,
    Dot,
    Dots,
    Qmark,
    Plus,
    At,
    Star,
    Globstar,
    MaybeSlash,
    Negate,
}

impl Ty {
    pub fn as_str(&self) -> &'static str {
        match self {
            Ty::Bos => "bos",
            Ty::Text => "text",
            Ty::Paren => "paren",
            Ty::Bracket => "bracket",
            Ty::Brace => "brace",
            Ty::Comma => "comma",
            Ty::Slash => "slash",
            Ty::Dot => "dot",
            Ty::Dots => "dots",
            Ty::Qmark => "qmark",
            Ty::Plus => "plus",
            Ty::At => "at",
            Ty::Star => "star",
            Ty::Globstar => "globstar",
            Ty::MaybeSlash => "maybe_slash",
            Ty::Negate => "negate",
        }
    }
}

/// One token of a parsed glob.
#[derive(Clone, Default, Debug)]
pub struct Token {
    pub ty: Ty,
    pub value: JsString,
    pub output: Option<JsString>,
    pub prev: Option<usize>,
    pub posix: bool,
    pub star: bool,
    pub extglob: bool,
    pub dots: bool,
    pub comma: bool,
    pub output_index: usize,
    pub tokens_index: usize,
}

impl Token {
    fn new(ty: Ty, value: JsString) -> Token {
        Token {
            ty,
            value,
            ..Token::default()
        }
    }

    fn with_output(ty: Ty, value: JsString, output: JsString) -> Token {
        Token {
            ty,
            value,
            output: Some(output),
            ..Token::default()
        }
    }
}

/// What the parser knows while it works, and what it answers with.
#[derive(Clone, Debug)]
pub struct State {
    pub input: JsString,
    pub index: isize,
    pub start: isize,
    pub dot: bool,
    pub consumed: JsString,
    pub output: JsString,
    pub prefix: JsString,
    pub backtrack: bool,
    pub negated: bool,
    pub brackets: isize,
    pub braces: isize,
    pub parens: isize,
    pub quotes: isize,
    pub globstar: bool,
    /// The tokens, as positions in `arena`.
    pub tokens: Vec<usize>,
    pub negated_extglob: Option<bool>,
    /// Every token the parser made, the ones it dropped from `tokens` included:
    /// tokens refer to each other and outlive the list.
    pub arena: Vec<Token>,
}

impl State {
    fn new(input: JsString, bos: Token) -> State {
        State {
            input,
            index: -1,
            start: 0,
            dot: false,
            consumed: JsString::new(),
            output: JsString::new(),
            prefix: JsString::new(),
            backtrack: false,
            negated: false,
            brackets: 0,
            braces: 0,
            parens: 0,
            quotes: 0,
            globstar: false,
            tokens: vec![0],
            negated_extglob: None,
            arena: vec![bos],
        }
    }

    pub fn token(&self, index: usize) -> &Token {
        &self.arena[index]
    }

    /// The state as the `parse` method of the library hands it out, without the
    /// regular expression source: every token's type and value, and a bracket
    /// token's type alone.
    pub fn to_value(&self) -> Value {
        let mut out = Object::new();
        out.set("input", Value::Str(self.input.clone()));
        out.set("index", Value::Num(self.index as f64));
        out.set("start", Value::Num(self.start as f64));
        out.set("dot", Value::Bool(self.dot));
        out.set("consumed", Value::Str(self.consumed.clone()));
        out.set("prefix", Value::Str(self.prefix.clone()));
        out.set("backtrack", Value::Bool(self.backtrack));
        out.set("negated", Value::Bool(self.negated));
        out.set("brackets", Value::Num(self.brackets as f64));
        out.set("braces", Value::Num(self.braces as f64));
        out.set("parens", Value::Num(self.parens as f64));
        out.set("quotes", Value::Num(self.quotes as f64));
        out.set("globstar", Value::Bool(self.globstar));
        let tokens = self
            .tokens
            .iter()
            .map(|&index| {
                let token = self.token(index);
                let mut out = Object::new();
                out.set("type", Value::string(token.ty.as_str()));
                if token.ty != Ty::Bracket {
                    out.set("value", Value::Str(token.value.clone()));
                }
                Value::Obj(out)
            })
            .collect();
        out.set("tokens", Value::Arr(tokens));
        if let Some(negated_extglob) = self.negated_extglob {
            out.set("negatedExtglob", Value::Bool(negated_extglob));
        }
        Value::Obj(out)
    }
}

/// The counters the parser keeps, and the stack of the ones it has open.
#[derive(Clone, Copy, PartialEq, Eq, Debug)]
enum Counter {
    Brackets,
    Braces,
    Parens,
}

/// An open extglob.
struct Extglob {
    kind: ExtglobKind,
    open: &'static str,
    close: JsString,
    inner: JsString,
    prev: usize,
    parens: isize,
    output: JsString,
    start_index: isize,
    tokens_index: usize,
}

fn expand_range(args: &[JsString], options: &Options) -> JsString {
    if let Some(expand_range) = options.expand_range {
        return expand_range.apply(args);
    }

    let mut args = args.to_vec();
    args.sort();
    let mut value = js("[");
    for (index, arg) in args.iter().enumerate() {
        if index > 0 {
            value += "-";
        }
        value += arg;
    }
    value += "]";

    if Regex::new(&value, &JsString::new()).is_err() {
        let mut out = JsString::new();
        for (index, arg) in args.iter().enumerate() {
            if index > 0 {
                out += "..";
            }
            out += &utils::escape_regex(arg);
        }
        return out;
    }

    value
}

/// Create the message for a syntax error
fn syntax_error(kind: &str, ch: &str) -> Error {
    Error::syntax_error(JsString::from(format!(
        "Missing {kind}: \"{ch}\" - use \"\\\\{ch}\" to match literal characters"
    )))
}

/// Parse the given input string.
pub fn parse(input: &JsString, options: &Options) -> Result<State> {
    Parser::new(input, options)?.run()
}

struct Parser<'a> {
    options: &'a Options,
    opts: Options,
    input: JsString,
    len: usize,
    chars: &'static GlobChars,
    state: State,
    extglobs: Vec<Extglob>,
    braces: Vec<usize>,
    stack: Vec<Counter>,
    prev: usize,
    star: JsString,
    nodot: &'static str,
    qmark_no_dot: &'static str,
    capture: &'static str,
}

impl<'a> Parser<'a> {
    fn new(input: &JsString, options: &'a Options) -> Result<Parser<'a>> {
        let input = match constants::replacement(&input.to_utf8()) {
            Some(replacement) => js(replacement),
            None => input.clone(),
        };

        let opts = options.clone();
        let max = opts.max_length();

        let len = input.len();
        if (len as f64) > max {
            return Err(Error::syntax_error(JsString::from(format!(
                "Input length: {len}, exceeds maximum allowed length: {}",
                number_to_string(max)
            ))));
        }

        let bos = Token::with_output(
            Ty::Bos,
            JsString::new(),
            if opts.prepend.truthy() {
                opts.prepend.to_js_string()
            } else {
                JsString::new()
            },
        );

        let capture = if opts.capture.truthy() { "" } else { "?:" };
        let chars = constants::glob_chars(opts.windows.is_true());

        let nodot = if opts.dot.truthy() { "" } else { chars.no_dot };
        let qmark_no_dot = if opts.dot.truthy() {
            chars.qmark
        } else {
            chars.qmark_no_dot
        };

        let mut parser = Parser {
            options,
            opts,
            state: State::new(input.clone(), bos),
            input,
            len,
            chars,
            extglobs: Vec::new(),
            braces: Vec::new(),
            stack: Vec::new(),
            prev: 0,
            star: JsString::new(),
            nodot,
            qmark_no_dot,
            capture,
        };

        parser.state.dot = parser.opts.dot.is_true();
        parser.star = if parser.opts.bash.is_true() {
            parser.globstar()
        } else {
            js(chars.star)
        };
        if parser.opts.capture.truthy() {
            let mut star = js("(");
            star += &parser.star;
            star += ")";
            parser.star = star;
        }

        // minimatch options support
        if matches!(parser.opts.noext, Value::Bool(_)) {
            parser.opts.noextglob = parser.opts.noext.clone();
        }

        let input = utils::remove_prefix(&parser.input, &mut parser.state.prefix);
        parser.input = input;
        parser.len = parser.input.len();

        Ok(parser)
    }

    fn globstar(&self) -> JsString {
        let mut out = js("(");
        out += self.capture;
        out += "(?:(?!";
        out += self.chars.start_anchor;
        out += if self.opts.dot.truthy() {
            self.chars.dots_slash
        } else {
            self.chars.dot_literal
        };
        out += r")[\s\S])*?)";
        out
    }

    // Tokenizing helpers

    fn char_at(&self, index: isize) -> Option<u16> {
        if index < 0 {
            return None;
        }
        self.input.at(index as usize)
    }

    fn eos(&self) -> bool {
        self.state.index == self.len as isize - 1
    }

    fn peek(&self, n: isize) -> Option<u16> {
        self.char_at(self.state.index + n)
    }

    fn advance(&mut self) -> JsString {
        self.state.index += 1;
        match self.char_at(self.state.index) {
            Some(unit) => JsString::from_units(vec![unit]),
            None => JsString::new(),
        }
    }

    fn remaining(&self) -> JsString {
        self.input
            .slice_from((self.state.index + 1).max(0) as usize)
    }

    fn consume(&mut self, value: &JsString, num: isize) {
        self.state.consumed += value;
        self.state.index += num;
    }

    fn append(&mut self, output: Option<&JsString>, value: &JsString) {
        match output {
            Some(output) => self.state.output += output,
            None => self.state.output += value,
        }
        self.consume(&value.clone(), 0);
    }

    /// Push tokens onto the tokens array. This helper speeds up tokenizing by
    /// helping us avoid backtracking as much as possible, and by helping us
    /// avoid creating extra tokens when consecutive characters are plain text.
    fn push(&mut self, tok: Token) {
        let mut tok = tok;
        if self.state.token(self.prev).ty == Ty::Globstar {
            let is_brace = self.state.braces > 0 && (tok.ty == Ty::Comma || tok.ty == Ty::Brace);
            let is_extglob = tok.extglob || (!self.extglobs.is_empty() && tok.ty == Ty::Paren);

            if tok.ty != Ty::Slash && tok.ty != Ty::Paren && !is_brace && !is_extglob {
                let length = self
                    .state
                    .token(self.prev)
                    .output
                    .clone()
                    .unwrap_or_default()
                    .len();
                self.state.output = self.state.output.slice_neg_end(length);
                let star = self.star.clone();
                let prev = &mut self.state.arena[self.prev];
                prev.ty = Ty::Star;
                prev.value = js("*");
                prev.output = Some(star.clone());
                self.state.output += &star;
            }
        }

        if let Some(extglob) = self.extglobs.last_mut() {
            if tok.ty != Ty::Paren {
                extglob.inner += &tok.value;
            }
        }

        if !tok.value.is_empty() || tok.output.as_ref().is_some_and(|out| !out.is_empty()) {
            let output = tok.output.clone();
            let value = tok.value.clone();
            self.append(output.as_ref(), &value);
        }

        if self.state.token(self.prev).ty == Ty::Text && tok.ty == Ty::Text {
            let prev = &mut self.state.arena[self.prev];
            let output = match &prev.output {
                Some(output) if !output.is_empty() => output.clone(),
                _ => prev.value.clone(),
            };
            prev.output = Some(output.concat(&tok.value));
            prev.value += &tok.value;
            return;
        }

        tok.prev = Some(self.prev);
        self.state.arena.push(tok);
        let index = self.state.arena.len() - 1;
        self.state.tokens.push(index);
        self.prev = index;
    }

    fn negate(&mut self) -> bool {
        let mut count = 1;

        while self.peek(1) == Some(0x21)
            && (self.peek(2) != Some(0x28) || self.peek(3) == Some(0x3f))
        {
            self.advance();
            self.state.start += 1;
            count += 1;
        }

        if count % 2 == 0 {
            return false;
        }

        self.state.negated = true;
        self.state.start += 1;
        true
    }

    fn counter(&mut self, kind: Counter) -> &mut isize {
        match kind {
            Counter::Brackets => &mut self.state.brackets,
            Counter::Braces => &mut self.state.braces,
            Counter::Parens => &mut self.state.parens,
        }
    }

    fn increment(&mut self, kind: Counter) {
        *self.counter(kind) += 1;
        self.stack.push(kind);
    }

    fn decrement(&mut self, kind: Counter) {
        *self.counter(kind) -= 1;
        self.stack.pop();
    }

    fn extglob_open(&mut self, ty: Ty, value: &JsString) {
        let chars = constants::extglob_chars(self.chars, value.at(0).unwrap_or(0))
            .expect("an extglob only opens on one of its own characters");
        let token = Extglob {
            kind: chars.kind,
            open: chars.open,
            close: JsString::from(chars.close),
            inner: JsString::new(),
            prev: self.prev,
            parens: self.state.parens,
            output: self.state.output.clone(),
            start_index: self.state.index,
            tokens_index: self.state.tokens.len(),
        };

        let mut output = js(if self.opts.capture.truthy() { "(" } else { "" });
        output += token.open;

        self.increment(Counter::Parens);
        let one_char = if self.state.output.is_empty() {
            js(self.chars.one_char)
        } else {
            JsString::new()
        };
        self.push(Token::with_output(ty, value.clone(), one_char));
        let paren = self.advance();
        self.push(Token {
            extglob: true,
            ..Token::with_output(Ty::Paren, paren, output)
        });
        self.extglobs.push(token);
    }

    fn extglob_close(&mut self, token: Extglob, value: &JsString) -> Result<()> {
        let literal = self.input.slice(
            token.start_index.max(0) as usize,
            (self.state.index + 1).max(0) as usize,
        );
        let body = self.input.slice(
            (token.start_index + 2).max(0) as usize,
            self.state.index.max(0) as usize,
        );
        let analysis = analyze_repeated_extglob(&body, &self.opts);

        if (token.kind == ExtglobKind::Plus || token.kind == ExtglobKind::Star) && analysis.risky {
            let safe_output = analysis.safe_output.map(|safe| {
                let mut out = if token.output.is_empty() {
                    js(self.chars.one_char)
                } else {
                    JsString::new()
                };
                if self.opts.capture.truthy() {
                    out += "(";
                    out += &safe;
                    out += ")";
                } else {
                    out += &safe;
                }
                out
            });
            let open = self.state.tokens[token.tokens_index];
            let output = match safe_output {
                Some(output) if !output.is_empty() => output,
                _ => utils::escape_regex(&literal),
            };
            {
                let open = &mut self.state.arena[open];
                open.ty = Ty::Text;
                open.value = literal;
                open.output = Some(output.clone());
            }

            for index in token.tokens_index + 1..self.state.tokens.len() {
                let token = self.state.tokens[index];
                let token = &mut self.state.arena[token];
                token.value = JsString::new();
                token.output = Some(JsString::new());
            }

            self.state.output = token.output.concat(&output);
            self.state.backtrack = true;

            self.push(Token {
                extglob: true,
                ..Token::with_output(Ty::Paren, value.clone(), JsString::new())
            });
            self.decrement(Counter::Parens);
            return Ok(());
        }

        let mut output = token.close.clone();
        if self.opts.capture.truthy() {
            output += ")";
        }

        if token.kind == ExtglobKind::Negate {
            let mut extglob_star = self.star.clone();

            if token.inner.len() > 1 && token.inner.includes("/") {
                extglob_star = self.globstar();
            }

            if extglob_star != self.star || self.eos() || is_only_closing_parens(&self.remaining())
            {
                let mut close = js(")$))");
                close += &extglob_star;
                output = close;
            }

            if token.inner.includes("*") {
                let rest = self.remaining();
                if !rest.is_empty() && is_plain_extension(&rest) {
                    // Any non-magical string (`.ts`) or even nested expression
                    // (`.{ts,tsx}`) can follow after the closing parenthesis. In
                    // this case, we need to parse the string and use it in the
                    // output of the original pattern.
                    let expression = parse(&rest, &self.options.without_fastpaths())?.output;
                    let mut close = js(")");
                    close += &expression;
                    close += ")";
                    close += &extglob_star;
                    close += ")";
                    output = close;
                }
            }

            if self.state.token(token.prev).ty == Ty::Bos {
                self.state.negated_extglob = Some(true);
            }
        }

        self.push(Token {
            extglob: true,
            ..Token::with_output(Ty::Paren, value.clone(), output)
        });
        self.decrement(Counter::Parens);
        Ok(())
    }

    fn run(mut self) -> Result<State> {
        if !self.opts.fastpaths.is_false() && !has_slow_characters(&self.input) {
            return self.fast_output();
        }

        self.tokenize()?;

        while self.state.brackets > 0 {
            if self.opts.strict_brackets.is_true() {
                return Err(syntax_error("closing", "]"));
            }
            self.state.output = utils::escape_last(&self.state.output, 0x5b, None);
            self.decrement(Counter::Brackets);
        }

        while self.state.parens > 0 {
            if self.opts.strict_brackets.is_true() {
                return Err(syntax_error("closing", ")"));
            }
            self.state.output = utils::escape_last(&self.state.output, 0x28, None);
            self.decrement(Counter::Parens);
        }

        while self.state.braces > 0 {
            if self.opts.strict_brackets.is_true() {
                return Err(syntax_error("closing", "}"));
            }
            self.state.output = utils::escape_last(&self.state.output, 0x7b, None);
            self.decrement(Counter::Braces);
        }

        if !self.opts.strict_slashes.is_true()
            && matches!(self.state.token(self.prev).ty, Ty::Star | Ty::Bracket)
        {
            let mut output = js(self.chars.slash_literal);
            output += "?";
            self.push(Token::with_output(Ty::MaybeSlash, JsString::new(), output));
        }

        // rebuild the output if we had to backtrack at any point
        if self.state.backtrack {
            self.state.output = JsString::new();

            for index in self.state.tokens.clone() {
                let token = self.state.token(index);
                let part = match &token.output {
                    Some(output) => output.clone(),
                    None => token.value.clone(),
                };
                self.state.output += &part;
            }
        }

        Ok(self.state)
    }

    /// The path for patterns that hold nothing but plain text, stars and
    /// question marks.
    fn fast_output(mut self) -> Result<State> {
        static REGEX: OnceLock<Regex> = OnceLock::new();
        let special = REGEX.get_or_init(|| utils::regex(r"(\\?)((\W)(\3*))"));

        let input = self.input.clone();
        let mut backslashes = false;
        let qmark = self.chars.qmark;
        let dot_literal = self.chars.dot_literal;
        let star = self.star.clone();
        let qmark_no_dot = self.qmark_no_dot;

        let mut output = special.replace_all(&input, |captures| {
            let text = |group: usize| {
                captures
                    .get(group)
                    .copied()
                    .flatten()
                    .map_or_else(JsString::new, |(start, end)| input.slice(start, end))
            };
            let (index, _) = captures[0].expect("the whole match is always there");
            let whole = text(0);
            let esc = text(1);
            let chars = text(2);
            let first = text(3);
            let rest = text(4);

            if first == "\\" {
                backslashes = true;
                return whole;
            }

            if first == "?" {
                if !esc.is_empty() {
                    let mut out = esc;
                    out += &first;
                    if !rest.is_empty() {
                        out += &js(qmark).repeat(rest.len());
                    }
                    return out;
                }
                if index == 0 {
                    let mut out = js(qmark_no_dot);
                    if !rest.is_empty() {
                        out += &js(qmark).repeat(rest.len());
                    }
                    return out;
                }
                return js(qmark).repeat(chars.len());
            }

            if first == "." {
                return js(dot_literal).repeat(chars.len());
            }

            if first == "*" {
                if !esc.is_empty() {
                    let mut out = esc;
                    out += &first;
                    if !rest.is_empty() {
                        out += &star;
                    }
                    return out;
                }
                return star.clone();
            }

            if esc.is_empty() {
                let mut out = js("\\");
                out += &whole;
                out
            } else {
                whole
            }
        });

        if backslashes {
            if self.opts.unescape.is_true() {
                output = utils::replace_all_units(&output, 0x5c, "");
            } else {
                output = collapse_backslashes(&output);
            }
        }

        if output == input && self.opts.contains.is_true() {
            self.state.output = input;
            return Ok(self.state);
        }

        self.state.output =
            utils::wrap_output(&output, self.state.negated, self.options.contains.truthy());
        Ok(self.state)
    }

    /// Tokenize input until we reach end-of-string
    fn tokenize(&mut self) -> Result<()> {
        while !self.eos() {
            let mut value = self.advance();

            if value == "\u{0}" {
                continue;
            }

            // Escaped characters

            if value == "\\" {
                let next = self.peek(1);

                if next == Some(0x2f) && !self.opts.bash.is_true() {
                    continue;
                }

                if next == Some(0x2e) || next == Some(0x3b) {
                    continue;
                }

                if next.is_none() {
                    value += "\\";
                    self.push(Token::new(Ty::Text, value));
                    continue;
                }

                // collapse slashes to reduce potential for exploits
                let slashes = leading_backslashes(&self.remaining());
                if slashes > 2 {
                    self.state.index += slashes as isize;
                    if !slashes.is_multiple_of(2) {
                        value += "\\";
                    }
                }

                if self.opts.unescape.is_true() {
                    value = self.advance();
                } else {
                    let next = self.advance();
                    value += &next;
                }

                if self.state.brackets == 0 {
                    self.push(Token::new(Ty::Text, value));
                    continue;
                }
            }

            // If we're inside a regex character class, continue until we reach
            // the closing bracket.

            if self.state.brackets > 0
                && (value != "]"
                    || self.state.token(self.prev).value == "["
                    || self.state.token(self.prev).value == "[^")
            {
                if !self.opts.posix.is_false() && value == ":" {
                    let inner = self.state.token(self.prev).value.slice_from(1);
                    if inner.includes("[") {
                        self.state.arena[self.prev].posix = true;

                        if inner.includes(":") {
                            let prev_value = self.state.token(self.prev).value.clone();
                            let idx = prev_value.last_index_of(0x5b, None).unwrap_or(0);
                            let pre = prev_value.slice(0, idx);
                            let rest = prev_value.slice_from(idx + 2);
                            if let Some(posix) = constants::posix_regex_source(&rest.to_utf8()) {
                                self.state.arena[self.prev].value = pre.concat(&js(posix));
                                self.state.backtrack = true;
                                self.advance();

                                let bos_empty = self.state.arena[0]
                                    .output
                                    .as_ref()
                                    .is_none_or(JsString::is_empty);
                                if bos_empty && self.state.tokens.get(1) == Some(&self.prev) {
                                    self.state.arena[0].output = Some(js(self.chars.one_char));
                                }
                                continue;
                            }
                        }
                    }
                }

                if (value == "[" && self.peek(1) != Some(0x3a))
                    || (value == "-" && self.peek(1) == Some(0x5d))
                {
                    value = js("\\").concat(&value);
                }

                if value == "]"
                    && (self.state.token(self.prev).value == "["
                        || self.state.token(self.prev).value == "[^")
                {
                    value = js("\\").concat(&value);
                }

                if value == "!"
                    && self.state.token(self.prev).value == "["
                    && !self.opts.literal_brackets.is_true()
                {
                    let is_lone_negation =
                        self.peek(1) == Some(0x5d) && !self.remaining().slice_from(1).includes("]");
                    if !is_lone_negation {
                        // POSIX bracket negation: [!abc] is equivalent to [^abc]
                        value = js("^");
                    }
                }

                self.state.arena[self.prev].value += &value;
                self.append(None, &value);
                continue;
            }

            // If we're inside a quoted string, continue until we reach the
            // closing double quote.

            if self.state.quotes == 1 && value != "\"" {
                value = utils::escape_regex(&value);
                self.state.arena[self.prev].value += &value;
                self.append(None, &value);
                continue;
            }

            // Double quotes

            if value == "\"" {
                self.state.quotes = if self.state.quotes == 1 { 0 } else { 1 };
                if self.opts.keep_quotes.is_true() {
                    self.push(Token::new(Ty::Text, value));
                }
                continue;
            }

            // Parentheses

            if value == "(" {
                self.increment(Counter::Parens);
                self.push(Token::new(Ty::Paren, value));
                continue;
            }

            if value == ")" {
                if self.state.parens == 0 && self.opts.strict_brackets.is_true() {
                    return Err(syntax_error("opening", "("));
                }

                let closes_extglob = self
                    .extglobs
                    .last()
                    .is_some_and(|extglob| self.state.parens == extglob.parens + 1);
                if closes_extglob {
                    let extglob = self.extglobs.pop().expect("the extglob was just seen");
                    self.extglob_close(extglob, &value)?;
                    continue;
                }

                let output = js(if self.state.parens != 0 { ")" } else { "\\)" });
                self.push(Token::with_output(Ty::Paren, value, output));
                self.decrement(Counter::Parens);
                continue;
            }

            // Square brackets

            if value == "[" {
                if self.opts.nobracket.is_true() || !self.remaining().includes("]") {
                    if !self.opts.nobracket.is_true() && self.opts.strict_brackets.is_true() {
                        return Err(syntax_error("closing", "]"));
                    }

                    value = js("\\").concat(&value);
                } else {
                    self.increment(Counter::Brackets);
                }

                self.push(Token::new(Ty::Bracket, value));
                continue;
            }

            if value == "]" {
                if self.opts.nobracket.is_true()
                    || (self.state.token(self.prev).ty == Ty::Bracket
                        && self.state.token(self.prev).value.len() == 1)
                {
                    let output = js("\\").concat(&value);
                    self.push(Token::with_output(Ty::Text, value, output));
                    continue;
                }

                if self.state.brackets == 0 {
                    if self.opts.strict_brackets.is_true() {
                        return Err(syntax_error("opening", "["));
                    }

                    let output = js("\\").concat(&value);
                    self.push(Token::with_output(Ty::Text, value, output));
                    continue;
                }

                self.decrement(Counter::Brackets);

                let prev_value = self.state.token(self.prev).value.slice_from(1);
                if !self.state.token(self.prev).posix
                    && prev_value.at(0) == Some(0x5e)
                    && !prev_value.includes("/")
                {
                    value = js("/").concat(&value);
                }

                self.state.arena[self.prev].value += &value;
                self.append(None, &value);

                // when literal brackets are explicitly disabled
                // assume we should match with a regex character class
                if self.opts.literal_brackets.is_false() || utils::has_regex_chars(&prev_value) {
                    continue;
                }

                let escaped = utils::escape_regex(&self.state.token(self.prev).value);
                let length = self.state.token(self.prev).value.len();
                self.state.output = self.state.output.slice_neg_end(length);

                // when literal brackets are explicitly enabled
                // assume we should escape the brackets to match literal characters
                if self.opts.literal_brackets.is_true() {
                    self.state.output += &escaped;
                    self.state.arena[self.prev].value = escaped;
                    continue;
                }

                // when the user specifies nothing, try to match both
                let mut both = js("(");
                both += self.capture;
                both += &escaped;
                both += "|";
                both += &self.state.token(self.prev).value;
                both += ")";
                self.state.arena[self.prev].value = both.clone();
                self.state.output += &both;
                continue;
            }

            // Braces

            if value == "{" && !self.opts.nobrace.is_true() {
                self.increment(Counter::Braces);

                let open = Token {
                    output_index: self.state.output.len(),
                    tokens_index: self.state.tokens.len(),
                    ..Token::with_output(Ty::Brace, value, js("("))
                };

                self.push(open);
                let index = self.prev;
                self.braces.push(index);
                continue;
            }

            if value == "}" {
                let brace = match self.braces.last().copied() {
                    Some(brace) if !self.opts.nobrace.is_true() => brace,
                    _ => {
                        let output = value.clone();
                        self.push(Token::with_output(Ty::Text, value, output));
                        continue;
                    }
                };

                let mut output = js(")");

                if self.state.token(brace).dots {
                    let arr = self.state.tokens.clone();
                    let mut range: Vec<JsString> = Vec::new();

                    for index in arr.iter().rev() {
                        self.state.tokens.pop();
                        if self.state.token(*index).ty == Ty::Brace {
                            break;
                        }
                        if self.state.token(*index).ty != Ty::Dots {
                            range.insert(0, self.state.token(*index).value.clone());
                        }
                    }

                    output = expand_range(&range, &self.opts);
                    self.state.backtrack = true;
                }

                if !self.state.token(brace).comma && !self.state.token(brace).dots {
                    let out = self
                        .state
                        .output
                        .slice(0, self.state.token(brace).output_index);
                    let toks: Vec<usize> = self
                        .state
                        .tokens
                        .iter()
                        .skip(self.state.token(brace).tokens_index)
                        .copied()
                        .collect();
                    {
                        let brace = &mut self.state.arena[brace];
                        brace.value = js("\\{");
                        brace.output = Some(js("\\{"));
                    }
                    value = js("\\}");
                    output = js("\\}");
                    self.state.output = out;
                    for token in toks {
                        let part = match &self.state.token(token).output {
                            Some(output) if !output.is_empty() => output.clone(),
                            _ => self.state.token(token).value.clone(),
                        };
                        self.state.output += &part;
                    }
                }

                self.push(Token::with_output(Ty::Brace, value, output));
                self.decrement(Counter::Braces);
                self.braces.pop();
                continue;
            }

            // Pipes

            if value == "|" {
                self.push(Token::new(Ty::Text, value));
                continue;
            }

            // Commas

            if value == "," {
                let mut output = value.clone();

                if let Some(&brace) = self.braces.last() {
                    if self.stack.last() == Some(&Counter::Braces) {
                        self.state.arena[brace].comma = true;
                        output = js("|");
                    }
                }

                self.push(Token::with_output(Ty::Comma, value, output));
                continue;
            }

            // Slashes

            if value == "/" {
                // if the beginning of the glob is "./", advance the start
                // to the current index, and don't add the "./" characters
                // to the state. This greatly simplifies lookbehinds when
                // checking for BOS characters like "!" and "." (not "./")
                if self.state.token(self.prev).ty == Ty::Dot
                    && self.state.index == self.state.start + 1
                {
                    self.state.start = self.state.index + 1;
                    self.state.consumed = JsString::new();
                    self.state.output = JsString::new();
                    self.state.tokens.pop();
                    self.prev = 0; // reset "prev" to the first token
                    continue;
                }

                let output = js(self.chars.slash_literal);
                self.push(Token::with_output(Ty::Slash, value, output));
                continue;
            }

            // Dots

            if value == "." {
                if self.state.braces > 0 && self.state.token(self.prev).ty == Ty::Dot {
                    if self.state.token(self.prev).value == "." {
                        self.state.arena[self.prev].output = Some(js(self.chars.dot_literal));
                    }
                    let brace = self.braces.last().copied();
                    let prev = &mut self.state.arena[self.prev];
                    prev.ty = Ty::Dots;
                    let output = match &prev.output {
                        Some(output) => output.concat(&value),
                        None => value.clone(),
                    };
                    prev.output = Some(output);
                    prev.value += &value;
                    if let Some(brace) = brace {
                        self.state.arena[brace].dots = true;
                    }
                    continue;
                }

                if self.state.braces + self.state.parens == 0
                    && self.state.token(self.prev).ty != Ty::Bos
                    && self.state.token(self.prev).ty != Ty::Slash
                {
                    let output = js(self.chars.dot_literal);
                    self.push(Token::with_output(Ty::Text, value, output));
                    continue;
                }

                let output = js(self.chars.dot_literal);
                self.push(Token::with_output(Ty::Dot, value, output));
                continue;
            }

            // Question marks

            if value == "?" {
                let is_group = self.state.token(self.prev).value == "(";
                if !is_group
                    && !self.opts.noextglob.is_true()
                    && self.peek(1) == Some(0x28)
                    && self.peek(2) != Some(0x3f)
                {
                    self.extglob_open(Ty::Qmark, &value);
                    continue;
                }

                if self.state.token(self.prev).ty == Ty::Paren {
                    let next = self.peek(1);
                    let mut output = value.clone();

                    if (self.state.token(self.prev).value == "(" && !is_group_marker(next))
                        || (next == Some(0x3c) && !is_group_name_ahead(&self.remaining()))
                    {
                        output = js("\\").concat(&value);
                    }

                    self.push(Token::with_output(Ty::Text, value, output));
                    continue;
                }

                if !self.opts.dot.is_true()
                    && matches!(self.state.token(self.prev).ty, Ty::Slash | Ty::Bos)
                {
                    let output = js(self.qmark_no_dot);
                    self.push(Token::with_output(Ty::Qmark, value, output));
                    continue;
                }

                let output = js(self.chars.qmark);
                self.push(Token::with_output(Ty::Qmark, value, output));
                continue;
            }

            // Exclamation

            if value == "!" {
                if !self.opts.noextglob.is_true()
                    && self.peek(1) == Some(0x28)
                    && (self.peek(2) != Some(0x3f) || !is_group_marker(self.peek(3)))
                {
                    self.extglob_open(Ty::Negate, &value);
                    continue;
                }

                if !self.opts.nonegate.is_true() && self.state.index == 0 {
                    self.negate();
                    continue;
                }
            }

            // Plus

            if value == "+" {
                if !self.opts.noextglob.is_true()
                    && self.peek(1) == Some(0x28)
                    && self.peek(2) != Some(0x3f)
                {
                    self.extglob_open(Ty::Plus, &value);
                    continue;
                }

                if self.state.token(self.prev).value == "(" || self.opts.regex.is_false() {
                    let output = js(self.chars.plus_literal);
                    self.push(Token::with_output(Ty::Plus, value, output));
                    continue;
                }

                if matches!(
                    self.state.token(self.prev).ty,
                    Ty::Bracket | Ty::Paren | Ty::Brace
                ) || self.state.parens > 0
                {
                    self.push(Token::new(Ty::Plus, value));
                    continue;
                }

                self.push(Token::new(Ty::Plus, js(self.chars.plus_literal)));
                continue;
            }

            // Plain text

            if value == "@" {
                if !self.opts.noextglob.is_true()
                    && self.peek(1) == Some(0x28)
                    && self.peek(2) != Some(0x3f)
                {
                    self.push(Token {
                        extglob: true,
                        ..Token::with_output(Ty::At, value, JsString::new())
                    });
                    continue;
                }

                self.push(Token::new(Ty::Text, value));
                continue;
            }

            // Plain text

            if value != "*" {
                if value == "$" || value == "^" {
                    value = js("\\").concat(&value);
                }

                let length = leading_non_special(&self.remaining());
                if length > 0 {
                    value += &self.remaining().slice(0, length);
                    self.state.index += length as isize;
                }

                self.push(Token::new(Ty::Text, value));
                continue;
            }

            // Stars

            if self.state.token(self.prev).ty == Ty::Globstar || self.state.token(self.prev).star {
                let star = self.star.clone();
                let prev = &mut self.state.arena[self.prev];
                prev.ty = Ty::Star;
                prev.star = true;
                prev.value += &value;
                prev.output = Some(star);
                self.state.backtrack = true;
                self.state.globstar = true;
                self.consume(&value, 0);
                continue;
            }

            let mut rest = self.remaining();
            if !self.opts.noextglob.is_true() && opens_star_extglob(&rest) {
                self.extglob_open(Ty::Star, &value);
                continue;
            }

            if self.state.token(self.prev).ty == Ty::Star {
                if self.opts.noglobstar.is_true() {
                    self.consume(&value, 0);
                    continue;
                }

                let prior = self
                    .state
                    .token(self.prev)
                    .prev
                    .expect("a star has a token before it");
                let before = self.state.token(prior).prev;
                let is_start = matches!(self.state.token(prior).ty, Ty::Slash | Ty::Bos);
                let after_star = before.is_some_and(|before| {
                    matches!(self.state.token(before).ty, Ty::Star | Ty::Globstar)
                });

                if self.opts.bash.is_true()
                    && (!is_start || rest.at(0).is_some_and(|unit| unit != 0x2f))
                {
                    self.push(Token::with_output(Ty::Star, value, JsString::new()));
                    continue;
                }

                let is_brace = self.state.braces > 0
                    && matches!(self.state.token(prior).ty, Ty::Comma | Ty::Brace);
                let is_extglob =
                    !self.extglobs.is_empty() && self.state.token(prior).ty == Ty::Paren;
                if !is_start && self.state.token(prior).ty != Ty::Paren && !is_brace && !is_extglob
                {
                    self.push(Token::with_output(Ty::Star, value, JsString::new()));
                    continue;
                }

                // strip consecutive `/**/`
                while rest.slice(0, 3) == "/**" {
                    let after = self.char_at(self.state.index + 4);
                    if after.is_some_and(|unit| unit != 0x2f) {
                        break;
                    }
                    rest = rest.slice_from(3);
                    self.consume(&js("/**"), 3);
                }

                // A globstar followed only by balanced closing parens is at the
                // logical end of patterns like `test(/utils/**)` and
                // `test?(/utils/**)`. Treat it as EOS so the trailing `/**` can
                // match its parent path, except in negated extglobs where that
                // would change the exclusion semantics.
                let is_end = self.eos()
                    || (self.state.parens > 0
                        && rest == js(")").repeat(self.state.parens.max(0) as usize)
                        && !self
                            .extglobs
                            .iter()
                            .any(|extglob| extglob.kind == ExtglobKind::Negate));

                if self.state.token(prior).ty == Ty::Bos && self.eos() {
                    let globstar = self.globstar();
                    let prev = &mut self.state.arena[self.prev];
                    prev.ty = Ty::Globstar;
                    prev.value += &value;
                    prev.output = Some(globstar.clone());
                    self.state.output = globstar;
                    self.state.globstar = true;
                    self.consume(&value, 0);
                    continue;
                }

                let prior_prev_is_bos = self
                    .state
                    .token(prior)
                    .prev
                    .is_some_and(|index| self.state.token(index).ty == Ty::Bos);

                if self.state.token(prior).ty == Ty::Slash
                    && !prior_prev_is_bos
                    && !after_star
                    && is_end
                {
                    let length = self
                        .state
                        .token(prior)
                        .output
                        .clone()
                        .unwrap_or_default()
                        .len()
                        + self
                            .state
                            .token(self.prev)
                            .output
                            .clone()
                            .unwrap_or_default()
                            .len();
                    self.state.output = self.state.output.slice_neg_end(length);

                    let prior_output = {
                        let output = self.state.token(prior).output.clone().unwrap_or_default();
                        js("(?:").concat(&output)
                    };
                    self.state.arena[prior].output = Some(prior_output.clone());

                    let mut output = self.globstar();
                    output += if self.opts.strict_slashes.truthy() {
                        ")"
                    } else {
                        "|$)"
                    };
                    let prev = &mut self.state.arena[self.prev];
                    prev.ty = Ty::Globstar;
                    prev.output = Some(output.clone());
                    prev.value += &value;
                    self.state.globstar = true;
                    self.state.output += &prior_output;
                    self.state.output += &output;
                    self.consume(&value, 0);
                    continue;
                }

                if self.state.token(prior).ty == Ty::Slash
                    && !prior_prev_is_bos
                    && rest.at(0) == Some(0x2f)
                {
                    let end = if rest.at(1).is_some() { "|$" } else { "" };

                    let length = self
                        .state
                        .token(prior)
                        .output
                        .clone()
                        .unwrap_or_default()
                        .len()
                        + self
                            .state
                            .token(self.prev)
                            .output
                            .clone()
                            .unwrap_or_default()
                            .len();
                    self.state.output = self.state.output.slice_neg_end(length);

                    let prior_output = {
                        let output = self.state.token(prior).output.clone().unwrap_or_default();
                        js("(?:").concat(&output)
                    };
                    self.state.arena[prior].output = Some(prior_output.clone());

                    let mut output = self.globstar();
                    output += self.chars.slash_literal;
                    output += "|";
                    output += self.chars.slash_literal;
                    output += end;
                    output += ")";
                    let prev = &mut self.state.arena[self.prev];
                    prev.ty = Ty::Globstar;
                    prev.output = Some(output.clone());
                    prev.value += &value;

                    self.state.output += &prior_output;
                    self.state.output += &output;
                    self.state.globstar = true;

                    let next = self.advance();
                    self.consume(&value.concat(&next), 0);

                    self.push(Token::with_output(Ty::Slash, js("/"), JsString::new()));
                    continue;
                }

                if self.state.token(prior).ty == Ty::Bos && rest.at(0) == Some(0x2f) {
                    let mut output = js("(?:^|");
                    output += self.chars.slash_literal;
                    output += "|";
                    output += &self.globstar();
                    output += self.chars.slash_literal;
                    output += ")";
                    let prev = &mut self.state.arena[self.prev];
                    prev.ty = Ty::Globstar;
                    prev.value += &value;
                    prev.output = Some(output.clone());
                    self.state.output = output;
                    self.state.globstar = true;
                    let next = self.advance();
                    self.consume(&value.concat(&next), 0);
                    self.push(Token::with_output(Ty::Slash, js("/"), JsString::new()));
                    continue;
                }

                // remove single star from output
                let length = self
                    .state
                    .token(self.prev)
                    .output
                    .clone()
                    .unwrap_or_default()
                    .len();
                self.state.output = self.state.output.slice_neg_end(length);

                // reset previous token to globstar
                let globstar = self.globstar();
                let prev = &mut self.state.arena[self.prev];
                prev.ty = Ty::Globstar;
                prev.output = Some(globstar.clone());
                prev.value += &value;

                // reset output with globstar
                self.state.output += &globstar;
                self.state.globstar = true;
                self.consume(&value, 0);
                continue;
            }

            let mut token = Token::with_output(Ty::Star, value.clone(), self.star.clone());

            if self.opts.bash.is_true() {
                let mut output = js(".*?");
                if matches!(self.state.token(self.prev).ty, Ty::Bos | Ty::Slash) {
                    output = js(self.nodot).concat(&output);
                }
                token.output = Some(output);
                self.push(token);
                continue;
            }

            if matches!(self.state.token(self.prev).ty, Ty::Bracket | Ty::Paren)
                && self.opts.regex.is_true()
            {
                token.output = Some(value);
                self.push(token);
                continue;
            }

            if self.state.index == self.state.start
                || matches!(self.state.token(self.prev).ty, Ty::Slash | Ty::Dot)
            {
                let addition = if self.state.token(self.prev).ty == Ty::Dot {
                    js(self.chars.no_dot_slash)
                } else if self.opts.dot.is_true() {
                    js(self.chars.no_dots_slash)
                } else {
                    js(self.nodot)
                };
                self.state.output += &addition;
                let prev = &mut self.state.arena[self.prev];
                prev.output = Some(prev.output.clone().unwrap_or_default().concat(&addition));

                if self.peek(1) != Some(0x2a) {
                    let one_char = js(self.chars.one_char);
                    self.state.output += &one_char;
                    let prev = &mut self.state.arena[self.prev];
                    prev.output = Some(prev.output.clone().unwrap_or_default().concat(&one_char));
                }
            }

            self.push(token);
        }

        Ok(())
    }
}

/// `/(^[*!]|[/()[\]{}"])/.test(input)`
fn has_slow_characters(input: &JsString) -> bool {
    if matches!(input.at(0), Some(0x2a) | Some(0x21)) {
        return true;
    }
    input
        .units()
        .iter()
        .any(|unit| matches!(unit, 0x2f | 0x28 | 0x29 | 0x5b | 0x5d | 0x7b | 0x7d | 0x22))
}

/// `/^\)+$/.test(input)`
fn is_only_closing_parens(input: &JsString) -> bool {
    !input.is_empty() && input.units().iter().all(|&unit| unit == 0x29)
}

/// `/^\.[^\\/.]+$/.test(input)`
fn is_plain_extension(input: &JsString) -> bool {
    input.at(0) == Some(0x2e)
        && input.len() > 1
        && input.units()[1..]
            .iter()
            .all(|unit| !matches!(unit, 0x5c | 0x2f | 0x2e))
}

/// `/[!=<:]/.test(value)`
fn is_group_marker(value: Option<u16>) -> bool {
    matches!(value, Some(0x21) | Some(0x3d) | Some(0x3c) | Some(0x3a))
}

/// `/<([!=]|\w+>)/.test(input)`
fn is_group_name_ahead(input: &JsString) -> bool {
    static REGEX: OnceLock<Regex> = OnceLock::new();
    REGEX
        .get_or_init(|| utils::regex(r"<([!=]|\w+>)"))
        .is_match(input)
}

/// `/^\([^?]/.test(input)`
fn opens_star_extglob(input: &JsString) -> bool {
    input.at(0) == Some(0x28) && matches!(input.at(1), Some(unit) if unit != 0x3f)
}

/// The length of `/^\\+/`
fn leading_backslashes(input: &JsString) -> usize {
    input
        .units()
        .iter()
        .take_while(|&&unit| unit == 0x5c)
        .count()
}

/// The length of `/^[^@![\].,$*+?^{}()|\\/]+/`
fn leading_non_special(input: &JsString) -> usize {
    input
        .units()
        .iter()
        .take_while(|&&unit| {
            !matches!(
                unit,
                0x40 | 0x21
                    | 0x5b
                    | 0x5d
                    | 0x2e
                    | 0x2c
                    | 0x24
                    | 0x2a
                    | 0x2b
                    | 0x3f
                    | 0x5e
                    | 0x7b
                    | 0x7d
                    | 0x28
                    | 0x29
                    | 0x7c
                    | 0x5c
                    | 0x2f
            )
        })
        .count()
}

/// `output.replace(/\\+/g, m => m.length % 2 === 0 ? '\\\\' : '\\')`
fn collapse_backslashes(input: &JsString) -> JsString {
    let mut out = JsString::new();
    let units = input.units();
    let mut index = 0;
    while index < units.len() {
        if units[index] != 0x5c {
            out.push(units[index]);
            index += 1;
            continue;
        }
        let mut run = 0;
        while index + run < units.len() && units[index + run] == 0x5c {
            run += 1;
        }
        out.push_str(if run % 2 == 0 { "\\\\" } else { "\\" });
        index += run;
    }
    out
}

/// Fast paths for creating regular expressions for common glob patterns.
/// This can significantly speed up processing and has very little downside
/// impact when none of the fast paths match.
pub fn fastpaths(input: &JsString, options: &Options) -> Result<Option<JsString>> {
    let opts = options.clone();
    let max = opts.max_length();
    let len = input.len();
    if (len as f64) > max {
        return Err(Error::syntax_error(JsString::from(format!(
            "Input length: {len}, exceeds maximum allowed length: {}",
            number_to_string(max)
        ))));
    }

    let input = match constants::replacement(&input.to_utf8()) {
        Some(replacement) => js(replacement),
        None => input.clone(),
    };

    let chars = constants::glob_chars(opts.windows.is_true());
    let nodot = if opts.dot.truthy() {
        chars.no_dots
    } else {
        chars.no_dot
    };
    let slash_dot = if opts.dot.truthy() {
        chars.no_dots_slash
    } else {
        chars.no_dot
    };
    let capture = if opts.capture.truthy() { "" } else { "?:" };
    let mut state_prefix = JsString::new();

    let mut star = js(if opts.bash.is_true() {
        ".*?"
    } else {
        chars.star
    });
    if opts.capture.truthy() {
        let mut captured = js("(");
        captured += &star;
        captured += ")";
        star = captured;
    }

    let globstar = || -> JsString {
        if opts.noglobstar.is_true() {
            return star.clone();
        }
        let mut out = js("(");
        out += capture;
        out += "(?:(?!";
        out += chars.start_anchor;
        out += if opts.dot.truthy() {
            chars.dots_slash
        } else {
            chars.dot_literal
        };
        out += r")[\s\S])*?)";
        out
    };

    let output = utils::remove_prefix(&input, &mut state_prefix);
    let source = create_fastpath(&output, &star, &globstar, nodot, slash_dot, chars);

    Ok(source.map(|mut source| {
        if !opts.strict_slashes.is_true() {
            source += chars.slash_literal;
            source += "?";
        }
        source
    }))
}

fn create_fastpath(
    str: &JsString,
    star: &JsString,
    globstar: &dyn Fn() -> JsString,
    nodot: &'static str,
    slash_dot: &'static str,
    chars: &'static GlobChars,
) -> Option<JsString> {
    let mut out = JsString::new();
    if *str == "*" {
        out += nodot;
        out += chars.one_char;
        out += star;
        return Some(out);
    }
    if *str == ".*" {
        out += chars.dot_literal;
        out += chars.one_char;
        out += star;
        return Some(out);
    }
    if *str == "*.*" {
        out += nodot;
        out += star;
        out += chars.dot_literal;
        out += chars.one_char;
        out += star;
        return Some(out);
    }
    if *str == "*/*" {
        out += nodot;
        out += star;
        out += chars.slash_literal;
        out += chars.one_char;
        out += slash_dot;
        out += star;
        return Some(out);
    }
    if *str == "**" {
        out += nodot;
        out += &globstar();
        return Some(out);
    }
    if *str == "**/*" {
        out += "(?:";
        out += nodot;
        out += &globstar();
        out += chars.slash_literal;
        out += ")?";
        out += slash_dot;
        out += chars.one_char;
        out += star;
        return Some(out);
    }
    if *str == "**/*.*" {
        out += "(?:";
        out += nodot;
        out += &globstar();
        out += chars.slash_literal;
        out += ")?";
        out += slash_dot;
        out += star;
        out += chars.dot_literal;
        out += chars.one_char;
        out += star;
        return Some(out);
    }
    if *str == "**/.*" {
        out += "(?:";
        out += nodot;
        out += &globstar();
        out += chars.slash_literal;
        out += ")?";
        out += chars.dot_literal;
        out += chars.one_char;
        out += star;
        return Some(out);
    }

    let (stem, extension) = split_extension(str)?;
    // A bare `**` here is adjacent to a literal extension in the same path
    // segment (e.g. `**.js`), so it must act as a single star rather than a
    // globstar. Bail out of the fast path and let the full parser handle it.
    if stem == "**" {
        return None;
    }
    let source = create_fastpath(&stem, star, globstar, nodot, slash_dot, chars)?;
    let mut out = source;
    out += chars.dot_literal;
    out += &extension;
    Some(out)
}

/// `/^(.*?)\.(\w+)$/.exec(str)`: the shortest stem before a dot that is followed
/// by nothing but word characters. The stem cannot hold a line terminator,
/// which `.` does not match.
fn split_extension(str: &JsString) -> Option<(JsString, JsString)> {
    let units = str.units();
    for (index, &unit) in units.iter().enumerate() {
        if unit != 0x2e || index + 1 == units.len() {
            continue;
        }
        if !units[index + 1..].iter().all(|&unit| is_word_unit(unit)) {
            continue;
        }
        if units[..index].iter().any(|&unit| is_line_terminator(unit)) {
            return None;
        }
        return Some((str.slice(0, index), str.slice_from(index + 1)));
    }
    None
}

fn is_word_unit(unit: u16) -> bool {
    matches!(unit, 0x30..=0x39 | 0x41..=0x5a | 0x5f | 0x61..=0x7a)
}

fn is_line_terminator(unit: u16) -> bool {
    matches!(unit, 0x0a | 0x0d | 0x2028 | 0x2029)
}
