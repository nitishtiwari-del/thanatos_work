/*
Copyright 2016 Google Inc. All rights reserved.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

use std::fmt;
use std::rc::Rc;

use crate::ast::{
    fodder_append, Fodder, FodderElement, FodderKind, Location, LocationRange, Source,
};
use crate::errors::StaticError;
use crate::gofmt::quote_rune_to_ascii;

// ---------------------------------------------------------------------------
// Token

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum TokenKind {
    // Symbols
    BraceL,
    BraceR,
    BracketL,
    BracketR,
    Comma,
    Dollar,
    Dot,
    ParenL,
    ParenR,
    Semicolon,

    // Arbitrary length lexemes
    Identifier,
    Number,
    Operator,
    StringBlock,
    StringDouble,
    StringSingle,
    VerbatimStringDouble,
    VerbatimStringSingle,

    // Keywords
    Assert,
    Else,
    Error,
    False,
    For,
    Function,
    If,
    Import,
    ImportStr,
    ImportBin,
    In,
    Local,
    NullLit,
    SelfTok,
    Super,
    TailStrict,
    Then,
    True,

    /// A special token that holds line/column information about the end of the
    /// file.
    EndOfFile,
}

impl TokenKind {
    fn as_str(self) -> &'static str {
        match self {
            TokenKind::BraceL => "\"{\"",
            TokenKind::BraceR => "\"}\"",
            TokenKind::BracketL => "\"[\"",
            TokenKind::BracketR => "\"]\"",
            TokenKind::Comma => "\",\"",
            TokenKind::Dollar => "\"$\"",
            TokenKind::Dot => "\".\"",
            TokenKind::ParenL => "\"(\"",
            TokenKind::ParenR => "\")\"",
            TokenKind::Semicolon => "\";\"",

            TokenKind::Identifier => "IDENTIFIER",
            TokenKind::Number => "NUMBER",
            TokenKind::Operator => "OPERATOR",
            TokenKind::StringBlock => "STRING_BLOCK",
            TokenKind::StringDouble => "STRING_DOUBLE",
            TokenKind::StringSingle => "STRING_SINGLE",
            TokenKind::VerbatimStringDouble => "VERBATIM_STRING_DOUBLE",
            TokenKind::VerbatimStringSingle => "VERBATIM_STRING_SINGLE",

            TokenKind::Assert => "assert",
            TokenKind::Else => "else",
            TokenKind::Error => "error",
            TokenKind::False => "false",
            TokenKind::For => "for",
            TokenKind::Function => "function",
            TokenKind::If => "if",
            TokenKind::Import => "import",
            TokenKind::ImportStr => "importstr",
            TokenKind::ImportBin => "importbin",
            TokenKind::In => "in",
            TokenKind::Local => "local",
            TokenKind::NullLit => "null",
            TokenKind::SelfTok => "self",
            TokenKind::Super => "super",
            TokenKind::TailStrict => "tailstrict",
            TokenKind::Then => "then",
            TokenKind::True => "true",

            TokenKind::EndOfFile => "end of file",
        }
    }

    fn has_content(self) -> bool {
        matches!(
            self,
            TokenKind::Identifier
                | TokenKind::Number
                | TokenKind::Operator
                | TokenKind::StringBlock
                | TokenKind::StringDouble
                | TokenKind::StringSingle
                | TokenKind::VerbatimStringDouble
                | TokenKind::VerbatimStringSingle
        )
    }
}

impl fmt::Display for TokenKind {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        write!(f, "{}", self.as_str())
    }
}

#[derive(Clone, Debug)]
pub struct Token {
    /// Any fodder that occurs before this token.
    pub fodder: Fodder,
    /// Content of the token if it is not a keyword.
    pub data: String,
    /// The sequence of whitespace that indented a text block.
    pub string_block_indent: String,
    /// Always fewer whitespace characters than in `string_block_indent`.
    pub string_block_term_indent: String,
    pub loc: LocationRange,
    pub kind: TokenKind,
}

impl fmt::Display for Token {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        if self.data.is_empty() {
            write!(f, "{}", self.kind)
        } else if self.kind.has_content() {
            write!(f, "({}, \"{}\")", self.kind, self.data)
        } else {
            write!(f, "\"{}\"", self.data)
        }
    }
}

/// A sequence of tokens.
pub type Tokens = Vec<Token>;

// ---------------------------------------------------------------------------
// Helpers

fn is_upper(c: char) -> bool {
    c.is_ascii_uppercase()
}

fn is_lower(c: char) -> bool {
    c.is_ascii_lowercase()
}

fn is_number(c: char) -> bool {
    c.is_ascii_digit()
}

fn is_identifier_first(c: char) -> bool {
    is_upper(c) || is_lower(c) || c == '_'
}

fn is_identifier(c: char) -> bool {
    is_identifier_first(c) || is_number(c)
}

fn is_symbol(c: char) -> bool {
    matches!(
        c,
        '!' | '$' | ':' | '~' | '+' | '-' | '&' | '|' | '^' | '=' | '<' | '>' | '*' | '/' | '%'
    )
}

fn is_horizontal_whitespace(c: char) -> bool {
    c == ' ' || c == '\t' || c == '\r'
}

fn is_whitespace(c: char) -> bool {
    c == '\n' || is_horizontal_whitespace(c)
}

/// Strips whitespace from both ends of a string, but only up to `margin` on
/// the left hand side.  E.g., `strip_whitespace("  foo ", 1) == " foo"`.
fn strip_whitespace(s: &str, margin: usize) -> String {
    let runes: Vec<char> = s.chars().collect();
    if s.is_empty() {
        return s.to_string();
    }
    let mut i = 0;
    while i < runes.len() && is_horizontal_whitespace(runes[i]) && i < margin {
        i += 1;
    }
    let mut j = runes.len();
    while j > i && is_horizontal_whitespace(runes[j - 1]) {
        j -= 1;
    }
    runes[i..j].iter().collect()
}

/// Splits a string by `\n` and also strips left (up to margin) and right
/// whitespace from each line.
fn line_split(s: &str, margin: usize) -> Vec<String> {
    let mut ret = Vec::new();
    let mut buf = String::new();
    for c in s.chars() {
        if c == '\n' {
            ret.push(strip_whitespace(&buf, margin));
            buf.clear();
        } else {
            buf.push(c);
        }
    }
    ret.push(strip_whitespace(&buf, margin));
    ret
}

/// Checks that `b` has at least the same whitespace prefix as `a` and returns
/// the amount of this whitespace, otherwise returns 0.  If `a` has no
/// whitespace prefix then it returns 0.
fn check_whitespace(a: &str, b: &str) -> usize {
    let a = a.as_bytes();
    let b = b.as_bytes();
    let mut i = 0;
    while i < a.len() {
        if a[i] != b' ' && a[i] != b'\t' {
            // a has run out of whitespace and b matched up to this point.
            return i;
        }
        if i >= b.len() {
            // We ran off the edge of b while a still has whitespace.
            return 0;
        }
        if a[i] != b[i] {
            // a has whitespace but b does not.
            return 0;
        }
        i += 1;
    }
    // We ran off the end of a and b kept up.
    i
}

// ---------------------------------------------------------------------------
// Lexer

#[derive(Clone, Copy)]
struct Position {
    /// Byte position of last rune read.
    byte_no: usize,
    /// Line number.
    line_no: usize,
    /// Byte position of the last newline.
    line_start: usize,
}

struct Lexer<'a> {
    /// Imported filename, used for resolving relative imports.
    imported_filename: Rc<str>,
    /// The input string.
    input: &'a str,
    source: Rc<Source>,

    /// The tokens that we've generated so far.
    tokens: Tokens,

    // Information about the token we are working on right now.
    fodder: Fodder,
    token_start: usize,
    token_start_loc: Location,

    /// Was the last rune the first rune on a line (ignoring initial
    /// whitespace).
    fresh_line: bool,

    /// Current position in input.
    pos: Position,
}

impl<'a> Lexer<'a> {
    fn new(diagnostic_filename: &str, imported_filename: &str, input: &'a str) -> Lexer<'a> {
        Lexer {
            input,
            imported_filename: Rc::from(imported_filename),
            source: Source::build(diagnostic_filename, input),
            tokens: Vec::new(),
            fodder: Fodder::new(),
            token_start: 0,
            token_start_loc: Location { line: 1, column: 1 },
            fresh_line: true,
            pos: Position {
                byte_no: 0,
                line_no: 1,
                line_start: 0,
            },
        }
    }

    /// Returns the next rune in the input.
    fn next(&mut self) -> Option<char> {
        let c = self.input[self.pos.byte_no..].chars().next()?;
        self.pos.byte_no += c.len_utf8();
        if c == '\n' {
            self.pos.line_start = self.pos.byte_no;
            self.pos.line_no += 1;
            self.fresh_line = true;
        } else if self.fresh_line && !is_whitespace(c) {
            self.fresh_line = false;
        }
        Some(c)
    }

    fn accept_n(&mut self, n: usize) {
        for _ in 0..n {
            self.next();
        }
    }

    /// Returns but does not consume the next rune in the input.
    fn peek(&self) -> Option<char> {
        self.input[self.pos.byte_no..].chars().next()
    }

    fn rest(&self) -> &'a str {
        &self.input[self.pos.byte_no..]
    }

    fn location(&self) -> Location {
        Location {
            line: self.pos.line_no,
            column: self.pos.byte_no - self.pos.line_start + 1,
        }
    }

    /// Resets the current working token start to the current cursor position.
    /// This may throw away some characters.  This does not throw away any
    /// accumulated fodder.
    fn reset_token_start(&mut self) {
        self.token_start = self.pos.byte_no;
        self.token_start_loc = self.location();
    }

    fn emit_full_token(
        &mut self,
        kind: TokenKind,
        data: String,
        string_block_indent: String,
        string_block_term_indent: String,
    ) {
        let loc = LocationRange::new(
            self.imported_filename.clone(),
            Some(self.source.clone()),
            self.token_start_loc,
            self.location(),
        );
        self.tokens.push(Token {
            kind,
            fodder: std::mem::take(&mut self.fodder),
            data,
            string_block_indent,
            string_block_term_indent,
            loc,
        });
    }

    fn emit_token(&mut self, kind: TokenKind) {
        let data = self.input[self.token_start..self.pos.byte_no].to_string();
        self.emit_full_token(kind, data, String::new(), String::new());
        self.reset_token_start();
    }

    fn add_fodder(&mut self, kind: FodderKind, blanks: usize, indent: usize, comment: Vec<String>) {
        self.fodder
            .push(FodderElement::new(kind, blanks, indent, comment));
    }

    fn add_fodder_safe(
        &mut self,
        kind: FodderKind,
        blanks: usize,
        indent: usize,
        comment: Vec<String>,
    ) {
        let elem = FodderElement::new(kind, blanks, indent, comment);
        fodder_append(&mut self.fodder, elem);
    }

    fn make_static_error_point(&self, msg: impl Into<String>, loc: Location) -> StaticError {
        StaticError::new(
            msg,
            LocationRange::new(
                self.imported_filename.clone(),
                Some(self.source.clone()),
                loc,
                loc,
            ),
        )
    }

    /// Consumes all whitespace and returns the number of `\n` and the number
    /// of spaces after the last `\n`.  It also converts `\t` to spaces.
    fn lex_whitespace(&mut self) -> (usize, usize) {
        let mut indent = 0;
        let mut new_lines = 0;
        while let Some(c) = self.peek() {
            if !is_whitespace(c) {
                break;
            }
            self.next();
            match c {
                // Ignore.
                '\r' => {}
                '\n' => {
                    indent = 0;
                    new_lines += 1;
                }
                ' ' => indent += 1,
                // This only works for \t at the beginning of lines, but we
                // strip it everywhere else anyway.  The only case where this
                // will cause a problem is spaces followed by \t at the
                // beginning of a line.  However that is rare, ill-advised, and
                // if re-indentation is enabled it will be fixed later.
                '\t' => indent += 8,
                _ => {}
            }
        }
        (new_lines, indent)
    }

    /// Consumes all text until the end of the line and returns the number of
    /// blank lines after that as well as the next indent.
    fn lex_until_newline(&mut self) -> (String, usize, usize) {
        // Compute 'text'.
        let mut buf = String::new();
        let mut last_non_space = 0;
        while let Some(c) = self.peek() {
            if c == '\n' {
                break;
            }
            self.next();
            buf.push(c);
            if !is_horizontal_whitespace(c) {
                last_non_space = buf.len();
            }
        }
        // Trim whitespace off the end.
        buf.truncate(last_non_space);

        // Consume the '\n' and following indent.
        let (new_lines, indent) = self.lex_whitespace();
        let blanks = if new_lines > 0 { new_lines - 1 } else { 0 };
        (buf, blanks, indent)
    }

    /// Consumes a number and emits a token.  It is assumed that the next rune
    /// to be served by the lexer will be a leading digit.
    fn lex_number(&mut self) -> Result<(), StaticError> {
        // This function should be understood with reference to the linked
        // image: https://www.json.org/img/number.png
        //
        // Note, we deviate from the json.org documentation as follows:
        // There is no reason to lex negative numbers as atomic tokens, it is
        // better to parse them as a unary operator combined with a numeric
        // literal.  This avoids x-1 being tokenized as <identifier> <number>
        // instead of the intended <identifier> <binop> <number>.
        enum State {
            Begin,
            AfterZero,
            AfterOneToNine,
            AfterIntUnderscore,
            AfterDot,
            AfterDigit,
            AfterFracUnderscore,
            AfterE,
            AfterExpSign,
            AfterExpDigit,
            AfterExpUnderscore,
        }

        let mut cb = String::new();
        let mut state = State::Begin;

        loop {
            let r = self.peek();
            let digit = matches!(r, Some(c) if c.is_ascii_digit());
            match state {
                State::Begin => match r {
                    Some('0') => state = State::AfterZero,
                    Some(c) if ('1'..='9').contains(&c) => state = State::AfterOneToNine,
                    // The caller ensures the first rune is a digit.
                    _ => unreachable!("couldn't lex number"),
                },
                State::AfterZero => match r {
                    Some('.') => state = State::AfterDot,
                    Some('e') | Some('E') => state = State::AfterE,
                    Some('_') => {
                        return Err(self.make_static_error_point(
                            "Couldn't lex number, _ not allowed after leading 0",
                            self.location(),
                        ))
                    }
                    _ => break,
                },
                State::AfterOneToNine => match r {
                    Some('.') => state = State::AfterDot,
                    Some('e') | Some('E') => state = State::AfterE,
                    _ if digit => state = State::AfterOneToNine,
                    Some('_') => state = State::AfterIntUnderscore,
                    _ => break,
                },
                State::AfterIntUnderscore => {
                    // The only valid transition out of _ is to a digit.
                    if digit {
                        state = State::AfterOneToNine;
                    } else {
                        return Err(self.make_static_error_point(
                            format!(
                                "Couldn't lex number, junk after '_': {}",
                                quote_rune_to_ascii(r)
                            ),
                            self.location(),
                        ));
                    }
                }
                State::AfterDot => {
                    if digit {
                        state = State::AfterDigit;
                    } else {
                        return Err(self.make_static_error_point(
                            format!(
                                "Couldn't lex number, junk after decimal point: {}",
                                quote_rune_to_ascii(r)
                            ),
                            self.location(),
                        ));
                    }
                }
                State::AfterDigit => match r {
                    Some('e') | Some('E') => state = State::AfterE,
                    _ if digit => state = State::AfterDigit,
                    Some('_') => state = State::AfterFracUnderscore,
                    _ => break,
                },
                State::AfterFracUnderscore => {
                    // The only valid transition out of _ is to a digit.
                    if digit {
                        state = State::AfterDigit;
                    } else {
                        return Err(self.make_static_error_point(
                            format!(
                                "Couldn't lex number, junk after '_': {}",
                                quote_rune_to_ascii(r)
                            ),
                            self.location(),
                        ));
                    }
                }
                State::AfterE => match r {
                    Some('+') | Some('-') => state = State::AfterExpSign,
                    _ if digit => state = State::AfterExpDigit,
                    _ => {
                        return Err(self.make_static_error_point(
                            format!(
                                "Couldn't lex number, junk after 'E': {}",
                                quote_rune_to_ascii(r)
                            ),
                            self.location(),
                        ))
                    }
                },
                State::AfterExpSign => {
                    if digit {
                        state = State::AfterExpDigit;
                    } else {
                        return Err(self.make_static_error_point(
                            format!(
                                "Couldn't lex number, junk after exponent sign: {}",
                                quote_rune_to_ascii(r)
                            ),
                            self.location(),
                        ));
                    }
                }
                State::AfterExpDigit => match r {
                    _ if digit => state = State::AfterExpDigit,
                    Some('_') => state = State::AfterExpUnderscore,
                    _ => break,
                },
                State::AfterExpUnderscore => {
                    // The only valid transition out of _ is to a digit.
                    if digit {
                        state = State::AfterExpDigit;
                    } else {
                        return Err(self.make_static_error_point(
                            format!(
                                "Couldn't lex number, junk after '_': {}",
                                quote_rune_to_ascii(r)
                            ),
                            self.location(),
                        ));
                    }
                }
            }

            if let Some(c) = r {
                if c != '_' {
                    cb.push(c);
                }
            }
            self.next();
        }

        self.emit_full_token(TokenKind::Number, cb, String::new(), String::new());
        self.reset_token_start();
        Ok(())
    }

    /// Consumes an identifier and emits a token.  It is assumed that the next
    /// rune to be served by the lexer will not be a leading digit.  This may
    /// emit a keyword or an identifier.
    fn lex_identifier(&mut self) {
        while let Some(c) = self.peek() {
            if !is_identifier(c) {
                break;
            }
            self.next();
        }
        let kind = token_kind_from_id(&self.input[self.token_start..self.pos.byte_no]);
        self.emit_token(kind);
    }

    /// Lexes a token that starts with a symbol.  This could be a C or C++
    /// comment, a block quote or an operator.  This function assumes that the
    /// next rune to be served by the lexer will be the first rune of the new
    /// token.
    fn lex_symbol(&mut self) -> Result<(), StaticError> {
        // fresh_line is reset by next() so cache it here.
        let fresh_line = self.fresh_line;
        let r = self.next();

        // Single line C++ style comment.
        if r == Some('#') || (r == Some('/') && self.peek() == Some('/')) {
            let (comment, blanks, indent) = self.lex_until_newline();
            let kind = if fresh_line {
                FodderKind::Paragraph
            } else {
                FodderKind::LineEnd
            };
            let text = format!("{}{}", r.unwrap(), comment);
            self.add_fodder(kind, blanks, indent, vec![text]);
            return Ok(());
        }

        // C style comment (could be interstitial or paragraph comment).
        if r == Some('/') && self.peek() == Some('*') {
            let margin = self.pos.byte_no - self.pos.line_start - 1;
            let comment_start_loc = self.token_start_loc;

            self.next(); // consume the initial '*'
            loop {
                match self.next() {
                    None => {
                        return Err(self.make_static_error_point(
                            "Multi-line comment has no terminating */",
                            comment_start_loc,
                        ))
                    }
                    Some('*') if self.peek() == Some('/') => break,
                    Some(_) => {}
                }
            }

            self.next(); // Consume trailing '/'
                         // Includes the "/*" and "*/".
            let comment = self.input[self.token_start..self.pos.byte_no].to_string();

            let (new_lines_after, indent_after) = self.lex_whitespace();
            if !comment.contains('\n') {
                self.add_fodder(FodderKind::Interstitial, 0, 0, vec![comment]);
                if new_lines_after > 0 {
                    self.add_fodder(
                        FodderKind::LineEnd,
                        new_lines_after - 1,
                        indent_after,
                        Vec::new(),
                    );
                }
            } else {
                let mut lines = line_split(&comment, margin);
                assert!(
                    lines[0].starts_with('/'),
                    "invalid parsing of C style comment"
                );
                // Little hack to support paragraph fodder with * down the LHS:
                // add a space to lines that start with a '*'.
                let all_star = lines.iter().all(|l| l.starts_with('*'));
                if all_star {
                    for line in lines.iter_mut() {
                        *line = format!(" {}", line);
                    }
                }
                let (new_lines_after, indent_after) = if new_lines_after == 0 {
                    // Ensure a line end after the paragraph.
                    (1, 0)
                } else {
                    (new_lines_after, indent_after)
                };
                self.add_fodder_safe(
                    FodderKind::Paragraph,
                    new_lines_after - 1,
                    indent_after,
                    lines,
                );
            }
            return Ok(());
        }

        if r == Some('|') && self.rest().starts_with("||") {
            return self.lex_text_block();
        }

        // Assume any string of symbols is a single operator.
        while let Some(c) = self.peek() {
            if !is_symbol(c) {
                break;
            }
            // Comment openers are not allowed inside operators.  The lookahead
            // starts at the rune we are peeking at, so any '/' ends the
            // operator.
            if c == '/' {
                break;
            }
            // Not allowed ||| in operators (accounts for |||-).
            if c == '|' && self.rest().starts_with("||") {
                break;
            }
            self.next();
        }

        // Operators are not allowed to end with + - ~ ! unless they are one
        // rune long.  So, wind it back if we need to, but stop at the first
        // rune.  This relies on the hack that all operator symbols are ASCII
        // and thus there is no need to treat this substring as general UTF-8.
        let last = self.input.as_bytes()[self.pos.byte_no - 1] as char;
        if matches!(last, '+' | '-' | '~' | '!' | '$') {
            self.pos.byte_no = self.token_start + 1;
        }

        if &self.input[self.token_start..self.pos.byte_no] == "$" {
            self.emit_token(TokenKind::Dollar);
        } else {
            self.emit_token(TokenKind::Operator);
        }
        Ok(())
    }

    /// Lexes a `|||` text block.
    fn lex_text_block(&mut self) -> Result<(), StaticError> {
        let comment_start_loc = self.token_start_loc;
        self.accept_n(2); // Skip "||"

        let mut chomp_trailing_nl = false;
        if self.peek() == Some('-') {
            chomp_trailing_nl = true;
            self.next();
        }

        let mut cb = String::new();

        // Skip whitespace.
        let mut r = self.next();
        while r == Some(' ') || r == Some('\t') || r == Some('\r') {
            r = self.next();
        }

        // Skip \n
        if r != Some('\n') {
            return Err(self.make_static_error_point(
                "Text block requires new line after |||.",
                comment_start_loc,
            ));
        }

        // Process leading blank lines before calculating string_block_indent.
        while self.peek() == Some('\n') {
            self.next();
            cb.push('\n');
        }
        let mut num_white_space = check_whitespace(self.rest(), self.rest());
        let string_block_indent = self.rest()[..num_white_space].to_string();
        if num_white_space == 0 {
            return Err(self.make_static_error_point(
                "Text block's first line must start with whitespace",
                comment_start_loc,
            ));
        }

        loop {
            assert!(num_white_space > 0, "unexpected value for num_white_space");
            self.accept_n(num_white_space);
            loop {
                match self.next() {
                    None => {
                        return Err(
                            self.make_static_error_point("Unexpected EOF", comment_start_loc)
                        )
                    }
                    Some('\n') => break,
                    Some(c) => cb.push(c),
                }
            }
            cb.push('\n');

            // Skip any blank lines.
            while self.peek() == Some('\n') {
                self.next();
                cb.push('\n');
            }

            // Look at the next line.
            num_white_space = check_whitespace(&string_block_indent, self.rest());
            if num_white_space == 0 {
                // End of the text block.
                let mut string_block_term_indent = String::new();
                while let Some(c) = self.peek() {
                    if c != ' ' && c != '\t' {
                        break;
                    }
                    self.next();
                    string_block_term_indent.push(c);
                }
                if !self.rest().starts_with("|||") {
                    return Err(self.make_static_error_point(
                        "Text block not terminated with |||",
                        comment_start_loc,
                    ));
                }
                self.accept_n(3); // Skip '|||'

                let mut s = cb;
                if chomp_trailing_nl {
                    s.pop();
                }

                self.emit_full_token(
                    TokenKind::StringBlock,
                    s,
                    string_block_indent,
                    string_block_term_indent,
                );
                self.reset_token_start();
                return Ok(());
            }
        }
    }
}

/// Returns a keyword if the identifier string is recognised as one, otherwise
/// it returns `Identifier`.
fn token_kind_from_id(s: &str) -> TokenKind {
    match s {
        "assert" => TokenKind::Assert,
        "else" => TokenKind::Else,
        "error" => TokenKind::Error,
        "false" => TokenKind::False,
        "for" => TokenKind::For,
        "function" => TokenKind::Function,
        "if" => TokenKind::If,
        "import" => TokenKind::Import,
        "importstr" => TokenKind::ImportStr,
        "importbin" => TokenKind::ImportBin,
        "in" => TokenKind::In,
        "local" => TokenKind::Local,
        "null" => TokenKind::NullLit,
        "self" => TokenKind::SelfTok,
        "super" => TokenKind::Super,
        "tailstrict" => TokenKind::TailStrict,
        "then" => TokenKind::Then,
        "true" => TokenKind::True,
        // Not a keyword, assume it is an identifier.
        _ => TokenKind::Identifier,
    }
}

/// True if the string could be a valid identifier.
pub fn is_valid_identifier(s: &str) -> bool {
    if s.is_empty() {
        return false;
    }
    for (i, c) in s.chars().enumerate() {
        if i == 0 {
            if !is_identifier_first(c) {
                return false;
            }
        } else if !is_identifier(c) {
            return false;
        }
    }
    token_kind_from_id(s) == TokenKind::Identifier
}

/// Returns a vector of tokens recognised in `input`.
pub fn lex(
    diagnostic_filename: &str,
    imported_filename: &str,
    input: &str,
) -> Result<Tokens, StaticError> {
    let mut l = Lexer::new(diagnostic_filename, imported_filename, input);

    loop {
        let (new_lines, indent) = l.lex_whitespace();
        // If it's the end of the file, discard final whitespace.
        if l.peek().is_none() {
            l.next();
            l.reset_token_start();
            break;
        }
        if new_lines > 0 {
            // Otherwise store whitespace in fodder.
            let blanks = new_lines - 1;
            l.add_fodder(FodderKind::LineEnd, blanks, indent, Vec::new());
        }
        l.reset_token_start(); // Don't include whitespace in actual token.
        let r = l.peek().unwrap();
        match r {
            '{' => {
                l.next();
                l.emit_token(TokenKind::BraceL);
            }
            '}' => {
                l.next();
                l.emit_token(TokenKind::BraceR);
            }
            '[' => {
                l.next();
                l.emit_token(TokenKind::BracketL);
            }
            ']' => {
                l.next();
                l.emit_token(TokenKind::BracketR);
            }
            ',' => {
                l.next();
                l.emit_token(TokenKind::Comma);
            }
            '.' => {
                l.next();
                l.emit_token(TokenKind::Dot);
            }
            '(' => {
                l.next();
                l.emit_token(TokenKind::ParenL);
            }
            ')' => {
                l.next();
                l.emit_token(TokenKind::ParenR);
            }
            ';' => {
                l.next();
                l.emit_token(TokenKind::Semicolon);
            }

            '0'..='9' => l.lex_number()?,

            // String literals
            '"' | '\'' => {
                let quote = r;
                let kind = if quote == '"' {
                    TokenKind::StringDouble
                } else {
                    TokenKind::StringSingle
                };
                let string_start_loc = l.location();
                l.next();
                loop {
                    match l.next() {
                        None => {
                            return Err(
                                l.make_static_error_point("Unterminated String", string_start_loc)
                            )
                        }
                        Some(c) if c == quote => {
                            // Don't include the quotes in the token data.
                            let data = l.input[l.token_start + 1..l.pos.byte_no - 1].to_string();
                            l.emit_full_token(kind, data, String::new(), String::new());
                            l.reset_token_start();
                            break;
                        }
                        Some('\\') if l.peek().is_some() => {
                            l.next();
                        }
                        Some(_) => {}
                    }
                }
            }
            '@' => {
                let string_start_loc = l.location();
                l.next();
                // Verbatim string literals.
                // ' and " quoting is interpreted here, unlike non-verbatim
                // strings where it is done later by string unescaping.  This
                // is OK in this case because no information is lost by
                // resolving the repeated quote into a single quote, so we can
                // go back to the original form in the formatter.
                let mut data = String::new();
                let quot = l.next();
                let kind = match quot {
                    Some('"') => TokenKind::VerbatimStringDouble,
                    Some('\'') => TokenKind::VerbatimStringSingle,
                    _ => {
                        return Err(l.make_static_error_point(
                            format!(
                                "Couldn't lex verbatim string, junk after '@': {}",
                                go_rune_value(quot)
                            ),
                            string_start_loc,
                        ))
                    }
                };
                let quot = quot.unwrap();
                loop {
                    match l.next() {
                        None => {
                            return Err(
                                l.make_static_error_point("Unterminated String", string_start_loc)
                            )
                        }
                        Some(c) if c == quot => {
                            if l.peek() == Some(quot) {
                                l.next();
                                data.push(c);
                            } else {
                                l.emit_full_token(kind, data, String::new(), String::new());
                                l.reset_token_start();
                                break;
                            }
                        }
                        Some(c) => data.push(c),
                    }
                }
            }

            _ => {
                if is_identifier_first(r) {
                    l.lex_identifier();
                } else if is_symbol(r) || r == '#' {
                    l.lex_symbol()?;
                } else {
                    return Err(l.make_static_error_point(
                        format!(
                            "Could not lex the character {}",
                            quote_rune_to_ascii(Some(r))
                        ),
                        l.location(),
                    ));
                }
            }
        }
    }

    // We are currently at the EOF.  Emit a special token to capture any
    // trailing fodder.
    l.emit_token(TokenKind::EndOfFile);
    Ok(l.tokens)
}

/// Formats a rune like Go's `%v` verb does, i.e. as its numeric value.
fn go_rune_value(c: Option<char>) -> String {
    match c {
        Some(c) => (c as u32).to_string(),
        // The lexer's end-of-file marker is -1.
        None => "-1".to_string(),
    }
}
