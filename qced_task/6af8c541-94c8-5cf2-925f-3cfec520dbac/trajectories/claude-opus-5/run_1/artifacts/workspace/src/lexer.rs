//! The lexer, a port of `parser/lexer`.

use crate::file::{Error, Location, Source};

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Kind {
    Identifier,
    Number,
    String,
    Bytes,
    Operator,
    Bracket,
    Eof,
}

impl Kind {
    fn name(self) -> &'static str {
        match self {
            Kind::Identifier => "Identifier",
            Kind::Number => "Number",
            Kind::String => "String",
            Kind::Bytes => "Bytes",
            Kind::Operator => "Operator",
            Kind::Bracket => "Bracket",
            Kind::Eof => "EOF",
        }
    }
}

#[derive(Clone, Debug, PartialEq, Eq)]
pub struct Token {
    pub location: Location,
    pub kind: Kind,
    pub value: String,
    /// The raw payload of a [`Kind::Bytes`] token, which need not be UTF-8.
    pub bytes: Vec<u8>,
}

impl Token {
    pub fn is(&self, kind: Kind, values: &[&str]) -> bool {
        if self.kind != kind {
            return false;
        }
        if values.is_empty() {
            return true;
        }
        values.iter().any(|v| *v == self.value)
    }

    /// `Token.String`, used in "unexpected token %v" messages.
    pub fn describe(&self) -> String {
        if self.value.is_empty() {
            self.kind.name().to_string()
        } else {
            format!("{}({})", self.kind.name(), go_quote_sharp_v(&self.value))
        }
    }
}

/// `fmt`'s `%#v` for a Go string, as used by `lexer.Token.String`.
fn go_quote_sharp_v(s: &str) -> String {
    let mut out = String::with_capacity(s.len() + 2);
    out.push('"');
    for c in s.chars() {
        match c {
            '"' => out.push_str("\\\""),
            '\\' => out.push_str("\\\\"),
            '\n' => out.push_str("\\n"),
            '\r' => out.push_str("\\r"),
            '\t' => out.push_str("\\t"),
            '\u{7}' => out.push_str("\\a"),
            '\u{8}' => out.push_str("\\b"),
            '\u{c}' => out.push_str("\\f"),
            '\u{b}' => out.push_str("\\v"),
            c if (c as u32) < 0x20 || c as u32 == 0x7f => {
                out.push_str(&format!("\\x{:02x}", c as u32));
            }
            c => out.push(c),
        }
    }
    out.push('"');
    out
}

pub fn is_space(c: char) -> bool {
    c.is_whitespace()
}

pub fn is_alphabetic(c: char) -> bool {
    c == '_' || c == '$' || c.is_alphabetic()
}

pub fn is_alphanumeric(c: char) -> bool {
    is_alphabetic(c) || c.is_numeric()
}

pub fn is_valid_identifier(s: &str) -> bool {
    let mut chars = s.chars();
    match chars.next() {
        None => false,
        Some(first) if !is_alphabetic(first) => false,
        Some(_) => chars.all(is_alphanumeric),
    }
}

const EOF: char = '\0';

struct Position {
    byte: usize,
    rune: usize,
}

struct Lexer<'a> {
    src: &'a str,
    tokens: Vec<Token>,
    err: Option<Error>,
    start: Position,
    end: Position,
    at_eof: bool,
    disable_if_operator: bool,
}

/// The outcome of tokenizing. The Go lexer is lazy, so the parser only sees
/// an error once it asks for the token that fails to scan; the tokens before
/// the failure are still usable.
pub struct Lexed {
    pub tokens: Vec<Token>,
    pub error: Option<Error>,
}

/// Tokenizes an expression.
pub fn lex(source: &Source, disable_if_operator: bool) -> Lexed {
    let mut l = Lexer {
        src: source.as_str(),
        tokens: Vec::new(),
        err: None,
        start: Position { byte: 0, rune: 0 },
        end: Position { byte: 0, rune: 0 },
        at_eof: false,
        disable_if_operator,
    };
    l.run();
    Lexed {
        tokens: l.tokens,
        error: l.err.map(|err| err.bind(source)),
    }
}

/// Tokenizes an expression that must scan completely.
pub fn lex_all(source: &Source, disable_if_operator: bool) -> Result<Vec<Token>, Error> {
    let lexed = lex(source, disable_if_operator);
    match lexed.error {
        Some(err) => Err(err),
        None => Ok(lexed.tokens),
    }
}

impl<'a> Lexer<'a> {
    fn run(&mut self) {
        let mut state = State::Root;
        loop {
            if self.err.is_some() {
                return;
            }
            state = match state {
                State::Root => match self.root() {
                    Some(next) => next,
                    None => return,
                },
                State::Number => self.number(),
                State::Dot => self.dot(),
                State::Identifier => self.identifier(),
                State::Not => self.not(),
                State::QuestionMark => self.question_mark(),
                State::Slash => self.slash(),
                State::Pointer => self.pointer(),
                State::SingleLineComment => self.single_line_comment(),
                State::MultiLineComment => match self.multi_line_comment() {
                    Some(next) => next,
                    None => return,
                },
            };
        }
    }

    fn commit(&mut self) {
        self.start = Position {
            byte: self.end.byte,
            rune: self.end.rune,
        };
    }

    fn next(&mut self) -> char {
        if self.end.byte >= self.src.len() {
            self.at_eof = true;
            return EOF;
        }
        let c = self.src[self.end.byte..].chars().next().unwrap();
        self.end.rune += 1;
        self.end.byte += c.len_utf8();
        c
    }

    fn peek(&self) -> char {
        if self.end.byte < self.src.len() {
            self.src[self.end.byte..].chars().next().unwrap()
        } else {
            EOF
        }
    }

    fn backup(&mut self) {
        if self.at_eof {
            self.at_eof = false;
        } else if self.end.rune > 0 {
            let c = self.src[..self.end.byte].chars().next_back().unwrap();
            self.end.byte -= c.len_utf8();
            self.end.rune -= 1;
        }
    }

    fn word(&self) -> &'a str {
        &self.src[self.start.byte..self.end.byte]
    }

    fn emit(&mut self, kind: Kind) {
        let value = self.word().to_string();
        self.emit_value(kind, value);
    }

    fn emit_value(&mut self, kind: Kind, value: String) {
        self.tokens.push(Token {
            location: Location::new(self.start.rune, self.end.rune),
            kind,
            value,
            bytes: Vec::new(),
        });
        self.commit();
    }

    fn emit_bytes(&mut self, bytes: Vec<u8>) {
        self.tokens.push(Token {
            location: Location::new(self.start.rune, self.end.rune),
            kind: Kind::Bytes,
            value: String::from_utf8_lossy(&bytes).into_owned(),
            bytes,
        });
        self.commit();
    }

    fn emit_eof(&mut self) {
        let from = self.end.rune.saturating_sub(1);
        let to = self.end.rune;
        self.tokens.push(Token {
            location: Location::new(from, to),
            kind: Kind::Eof,
            value: String::new(),
            bytes: Vec::new(),
        });
        self.commit();
    }

    fn skip(&mut self) {
        self.commit();
    }

    fn accept(&mut self, valid: &str) -> bool {
        let c = self.peek();
        if c != EOF && valid.contains(c) {
            self.next();
            return true;
        }
        false
    }

    fn accept_run(&mut self, valid: &str) {
        while self.accept(valid) {}
    }

    fn skip_spaces(&mut self) {
        self.accept_run(" ");
        self.skip();
    }

    fn error(&mut self, message: String) {
        if self.err.is_none() {
            let mut end = self.end.rune;
            if self.at_eof {
                end += 1;
            }
            self.err = Some(Error::new(
                Location::new(end.saturating_sub(1), end),
                message,
            ));
        }
    }

    fn root(&mut self) -> Option<State> {
        let c = self.next();
        if self.at_eof {
            self.emit_eof();
            return None;
        }
        match c {
            c if is_space(c) => {
                self.skip();
                Some(State::Root)
            }
            '\'' | '"' => {
                self.scan_string(c);
                if self.err.is_some() {
                    return None;
                }
                let word = self.word().to_string();
                match unescape(&word) {
                    Ok(s) => self.emit_value(Kind::String, s),
                    Err(message) => {
                        self.error(message);
                        return None;
                    }
                }
                Some(State::Root)
            }
            '`' => {
                self.scan_raw_string('`');
                Some(State::Root)
            }
            'b' | 'B' if self.peek() == '\'' || self.peek() == '"' => {
                let quote = self.next();
                self.scan_string(quote);
                if self.err.is_some() {
                    return None;
                }
                let word = self.word()[1..].to_string();
                match unescape_bytes(&word) {
                    Ok(bytes) => self.emit_bytes(bytes),
                    Err(message) => {
                        self.error(message);
                        return None;
                    }
                }
                Some(State::Root)
            }
            '0'..='9' => {
                self.backup();
                Some(State::Number)
            }
            '?' => Some(State::QuestionMark),
            '/' => Some(State::Slash),
            '#' => Some(State::Pointer),
            '|' => {
                self.accept("|");
                self.emit(Kind::Operator);
                Some(State::Root)
            }
            ':' => {
                self.accept(":");
                self.emit(Kind::Operator);
                Some(State::Root)
            }
            '(' | '[' | '{' | ')' | ']' | '}' => {
                self.emit(Kind::Bracket);
                Some(State::Root)
            }
            ',' | ';' | '%' | '+' | '-' | '^' => {
                self.emit(Kind::Operator);
                Some(State::Root)
            }
            '&' | '!' | '=' | '*' | '<' | '>' => {
                self.accept("&=*");
                self.emit(Kind::Operator);
                Some(State::Root)
            }
            '.' => {
                self.backup();
                Some(State::Dot)
            }
            c if is_alphanumeric(c) => {
                self.backup();
                Some(State::Identifier)
            }
            c => {
                self.error(format!("unrecognized character: {}", go_sharp_u(c)));
                None
            }
        }
    }

    fn number(&mut self) -> State {
        if !self.scan_number() {
            let word = self.word().to_string();
            self.error(format!(
                "bad number syntax: {}",
                crate::govalue::quote_go_string(&word)
            ));
            return State::Root;
        }
        self.emit(Kind::Number);
        State::Root
    }

    fn scan_number(&mut self) -> bool {
        let mut digits = "0123456789_";
        if self.accept("0") {
            if self.accept("xX") {
                digits = "0123456789abcdefABCDEF_";
            } else if self.accept("oO") {
                digits = "01234567_";
            } else if self.accept("bB") {
                digits = "01_";
            }
        }
        self.accept_run(digits);
        let end_byte = self.end.byte;
        let end_rune = self.end.rune;
        if self.accept(".") {
            // Look for the `..` range operator.
            if self.peek() == '.' {
                self.end = Position {
                    byte: end_byte,
                    rune: end_rune,
                };
                return true;
            }
            self.accept_run(digits);
        }
        if self.accept("eE") {
            self.accept("+-");
            self.accept_run(digits);
        }
        let p = self.peek();
        if p != EOF && is_alphanumeric(p) {
            self.next();
            return false;
        }
        true
    }

    fn dot(&mut self) -> State {
        self.next();
        if self.accept("0123456789") {
            self.backup();
            return State::Number;
        }
        self.accept(".");
        self.emit(Kind::Operator);
        State::Root
    }

    fn identifier(&mut self) -> State {
        loop {
            let c = self.next();
            if c != EOF && is_alphanumeric(c) {
                continue;
            }
            self.backup();
            match self.word() {
                "not" => return State::Not,
                "in" | "or" | "and" | "matches" | "contains" | "startsWith" | "endsWith"
                | "let" => self.emit(Kind::Operator),
                "if" | "else" => {
                    if self.disable_if_operator {
                        self.emit(Kind::Identifier)
                    } else {
                        self.emit(Kind::Operator)
                    }
                }
                _ => self.emit(Kind::Identifier),
            }
            return State::Root;
        }
    }

    fn not(&mut self) -> State {
        self.emit(Kind::Operator);
        self.skip_spaces();
        let end_byte = self.end.byte;
        let end_rune = self.end.rune;
        loop {
            let c = self.next();
            if c != EOF && is_alphanumeric(c) {
                continue;
            }
            self.backup();
            break;
        }
        match self.word() {
            "in" | "matches" | "contains" | "startsWith" | "endsWith" => self.emit(Kind::Operator),
            _ => {
                self.end = Position {
                    byte: end_byte,
                    rune: end_rune,
                }
            }
        }
        State::Root
    }

    fn question_mark(&mut self) -> State {
        self.accept(".?");
        self.emit(Kind::Operator);
        State::Root
    }

    fn slash(&mut self) -> State {
        if self.accept("/") {
            return State::SingleLineComment;
        }
        if self.accept("*") {
            return State::MultiLineComment;
        }
        self.emit(Kind::Operator);
        State::Root
    }

    fn single_line_comment(&mut self) -> State {
        loop {
            let c = self.next();
            if self.at_eof || c == '\n' {
                break;
            }
        }
        self.skip();
        State::Root
    }

    fn multi_line_comment(&mut self) -> Option<State> {
        loop {
            let c = self.next();
            if self.at_eof {
                self.error("unclosed comment".to_string());
                return None;
            }
            if c == '*' && self.accept("/") {
                break;
            }
        }
        self.skip();
        Some(State::Root)
    }

    fn pointer(&mut self) -> State {
        self.accept("#");
        self.emit(Kind::Operator);
        loop {
            let c = self.next();
            if c != EOF && is_alphanumeric(c) {
                continue;
            }
            self.backup();
            if !self.word().is_empty() {
                self.emit(Kind::Identifier);
            }
            return State::Root;
        }
    }

    fn scan_string(&mut self, quote: char) {
        let mut c = self.next();
        while c != quote {
            if c == '\n' || self.at_eof {
                self.error("literal not terminated".to_string());
                return;
            }
            if c == '\\' {
                c = self.scan_escape(quote);
                if self.err.is_some() {
                    return;
                }
            } else {
                c = self.next();
            }
        }
    }

    fn scan_digits(&mut self, ch: char, base: u32, n: usize) -> char {
        let mut ch = ch;
        let mut n = n;
        while n > 0 && digit_val(ch) < base {
            ch = self.next();
            n -= 1;
        }
        if n > 0 {
            self.error("invalid char escape".to_string());
        }
        ch
    }

    fn scan_escape(&mut self, quote: char) -> char {
        let ch = self.next();
        match ch {
            'a' | 'b' | 'f' | 'n' | 'r' | 't' | 'v' | '\\' => self.next(),
            c if c == quote => self.next(),
            '0'..='7' => self.scan_digits(ch, 8, 3),
            'x' => {
                let c = self.next();
                self.scan_digits(c, 16, 2)
            }
            'u' => {
                if self.peek() == '{' {
                    self.next();
                    let mut digits = 0usize;
                    loop {
                        let p = self.peek();
                        if p == '}' {
                            break;
                        }
                        if digit_val(p) >= 16 || digits >= 6 {
                            self.error("invalid char escape".to_string());
                            return EOF;
                        }
                        self.next();
                        digits += 1;
                    }
                    if self.peek() != '}' || digits == 0 {
                        self.error("invalid char escape".to_string());
                        return EOF;
                    }
                    self.next();
                    return self.next();
                }
                let c = self.next();
                self.scan_digits(c, 16, 4)
            }
            'U' => {
                let c = self.next();
                self.scan_digits(c, 16, 8)
            }
            _ => {
                self.error("invalid char escape".to_string());
                ch
            }
        }
    }

    fn scan_raw_string(&mut self, quote: char) {
        let mut escaped_quotes = 0usize;
        loop {
            let mut c = self.next();
            while c == quote && self.peek() == quote {
                self.next();
                c = self.next();
                escaped_quotes += 1;
            }
            if c == quote {
                break;
            }
            if self.at_eof {
                self.error("literal not terminated".to_string());
                return;
            }
        }
        let text = self.src[self.start.byte + 1..self.end.byte - 1].to_string();
        if escaped_quotes == 0 {
            self.emit_value(Kind::String, text);
            return;
        }
        let mut out = String::with_capacity(text.len() - escaped_quotes);
        let mut skipped = false;
        for c in text.chars() {
            if c == quote {
                if !skipped {
                    skipped = true;
                    continue;
                }
                skipped = false;
            }
            out.push(c);
        }
        self.emit_value(Kind::String, out);
    }
}

enum State {
    Root,
    Number,
    Dot,
    Identifier,
    Not,
    QuestionMark,
    Slash,
    Pointer,
    SingleLineComment,
    MultiLineComment,
}

fn digit_val(ch: char) -> u32 {
    match ch {
        '0'..='9' => ch as u32 - '0' as u32,
        'a'..='f' => ch as u32 - 'a' as u32 + 10,
        'A'..='F' => ch as u32 - 'A' as u32 + 10,
        _ => 16,
    }
}

/// `fmt`'s `%#U`, used by the "unrecognized character" message.
fn go_sharp_u(c: char) -> String {
    if c.is_control() {
        format!("U+{:04X}", c as u32)
    } else {
        format!("U+{:04X} '{}'", c as u32, c)
    }
}

/// Unquotes and unescapes a string literal, like `lexer.unescape`.
pub fn unescape(value: &str) -> Result<String, String> {
    let value = normalize_newlines(value);
    let bytes = value.as_bytes();
    let n = bytes.len();
    if n < 2 {
        return Err("unable to unescape string".to_string());
    }
    if bytes[0] != bytes[n - 1] || (bytes[0] != b'"' && bytes[0] != b'\'') {
        return Err("unable to unescape string".to_string());
    }
    let mut rest = &value[1..n - 1];
    let mut out: Vec<u8> = Vec::with_capacity(3 * n / 2);
    while !rest.is_empty() {
        let (c, multibyte, tail) = unescape_char(rest)?;
        rest = tail;
        if c < 0x80 || !multibyte {
            out.push(c as u8);
        } else {
            let mut buf = [0u8; 4];
            let s = char::from_u32(c)
                .unwrap_or('\u{fffd}')
                .encode_utf8(&mut buf);
            out.extend_from_slice(s.as_bytes());
        }
    }
    Ok(String::from_utf8_lossy(&out).into_owned())
}

/// Unquotes and unescapes a bytes literal, like `lexer.unescapeBytes`.
pub fn unescape_bytes(value: &str) -> Result<Vec<u8>, String> {
    let value = normalize_newlines(value);
    let bytes = value.as_bytes();
    let n = bytes.len();
    if n < 2 {
        return Err("unable to unescape string".to_string());
    }
    if bytes[0] != bytes[n - 1] || (bytes[0] != b'"' && bytes[0] != b'\'') {
        return Err("unable to unescape string".to_string());
    }
    let mut rest = &value[1..n - 1];
    let mut out: Vec<u8> = Vec::with_capacity(3 * n / 2);
    while !rest.is_empty() {
        let (c, multibyte, tail) = unescape_byte_char(rest)?;
        rest = tail;
        if c < 0x80 || !multibyte {
            out.push(c as u8);
        } else {
            let mut buf = [0u8; 4];
            let s = char::from_u32(c)
                .unwrap_or('\u{fffd}')
                .encode_utf8(&mut buf);
            out.extend_from_slice(s.as_bytes());
        }
    }
    Ok(out)
}

fn normalize_newlines(value: &str) -> String {
    value.replace("\r\n", "\n").replace('\r', "\n")
}

fn unhex(b: u8) -> Option<u32> {
    match b {
        b'0'..=b'9' => Some((b - b'0') as u32),
        b'a'..=b'f' => Some((b - b'a' + 10) as u32),
        b'A'..=b'F' => Some((b - b'A' + 10) as u32),
        _ => None,
    }
}

const MAX_RUNE: u32 = 0x10FFFF;

fn unescape_char(s: &str) -> Result<(u32, bool, &str), String> {
    let bytes = s.as_bytes();
    let c = bytes[0];
    if c >= 0x80 {
        let ch = s.chars().next().unwrap();
        return Ok((ch as u32, true, &s[ch.len_utf8()..]));
    }
    if c != b'\\' {
        return Ok((c as u32, false, &s[1..]));
    }
    if s.len() <= 1 {
        return Err("unable to unescape string, found '\\' as last character".to_string());
    }
    let c = bytes[1];
    let mut rest = &s[2..];
    let bad = || "unable to unescape string".to_string();
    let value: u32;
    let mut multibyte = false;
    match c {
        b'a' => value = 0x07,
        b'b' => value = 0x08,
        b'f' => value = 0x0c,
        b'n' => value = 0x0a,
        b'r' => value = 0x0d,
        b't' => value = 0x09,
        b'v' => value = 0x0b,
        b'\\' => value = 0x5c,
        b'\'' => value = 0x27,
        b'"' => value = 0x22,
        b'`' => value = 0x60,
        b'?' => value = 0x3f,
        b'x' | b'X' | b'u' | b'U' => {
            if c == b'u' && rest.as_bytes().first() == Some(&b'{') {
                rest = &rest[1..];
                let mut v: u32 = 0;
                let mut digits = 0usize;
                while let Some(&ch) = rest.as_bytes().first() {
                    if ch == b'}' {
                        break;
                    }
                    let x = unhex(ch).ok_or_else(bad)?;
                    if digits >= 6 {
                        return Err(bad());
                    }
                    v = v << 4 | x;
                    rest = &rest[1..];
                    digits += 1;
                }
                if rest.as_bytes().first() != Some(&b'}') || digits == 0 {
                    return Err(bad());
                }
                rest = &rest[1..];
                if v > MAX_RUNE {
                    return Err(bad());
                }
                return Ok((v, true, rest));
            }
            let n = match c {
                b'x' | b'X' => 2,
                b'u' => 4,
                _ => 8,
            };
            if rest.len() < n {
                return Err(bad());
            }
            let mut v: u32 = 0;
            for j in 0..n {
                let x = unhex(rest.as_bytes()[j]).ok_or_else(bad)?;
                v = v << 4 | x;
            }
            rest = &rest[n..];
            if v > MAX_RUNE {
                return Err(bad());
            }
            value = v;
            multibyte = true;
        }
        b'0'..=b'3' => {
            if rest.len() < 2 {
                return Err("unable to unescape octal sequence in string".to_string());
            }
            let mut v: u32 = (c - b'0') as u32;
            for j in 0..2 {
                let x = rest.as_bytes()[j];
                if !(b'0'..=b'7').contains(&x) {
                    return Err("unable to unescape octal sequence in string".to_string());
                }
                v = v * 8 + (x - b'0') as u32;
            }
            rest = &rest[2..];
            value = v;
            multibyte = true;
        }
        _ => return Err(bad()),
    }
    Ok((value, multibyte, rest))
}

fn unescape_byte_char(s: &str) -> Result<(u32, bool, &str), String> {
    let bytes = s.as_bytes();
    let c = bytes[0];
    if c != b'\\' {
        if c >= 0x80 {
            let ch = s.chars().next().unwrap();
            return Ok((ch as u32, true, &s[ch.len_utf8()..]));
        }
        return Ok((c as u32, false, &s[1..]));
    }
    if s.len() <= 1 {
        return Err("unable to unescape string, found '\\' as last character".to_string());
    }
    let c = bytes[1];
    let rest = &s[2..];
    let bad = || "unable to unescape string".to_string();
    match c {
        b'a' => Ok((0x07, false, rest)),
        b'b' => Ok((0x08, false, rest)),
        b'f' => Ok((0x0c, false, rest)),
        b'n' => Ok((0x0a, false, rest)),
        b'r' => Ok((0x0d, false, rest)),
        b't' => Ok((0x09, false, rest)),
        b'v' => Ok((0x0b, false, rest)),
        b'\\' => Ok((0x5c, false, rest)),
        b'\'' => Ok((0x27, false, rest)),
        b'"' => Ok((0x22, false, rest)),
        b'`' => Ok((0x60, false, rest)),
        b'?' => Ok((0x3f, false, rest)),
        b'x' | b'X' => {
            if rest.len() < 2 {
                return Err(bad());
            }
            let hi = unhex(rest.as_bytes()[0]).ok_or_else(bad)?;
            let lo = unhex(rest.as_bytes()[1]).ok_or_else(bad)?;
            Ok((hi << 4 | lo, false, &rest[2..]))
        }
        b'0'..=b'3' => {
            if rest.len() < 2 {
                return Err("unable to unescape octal sequence in string".to_string());
            }
            let (a, b) = (rest.as_bytes()[0], rest.as_bytes()[1]);
            if !(b'0'..=b'7').contains(&a) || !(b'0'..=b'7').contains(&b) {
                return Err("unable to unescape octal sequence in string".to_string());
            }
            let v = (c - b'0') as u32 * 64 + (a - b'0') as u32 * 8 + (b - b'0') as u32;
            if v > 255 {
                return Err(bad());
            }
            Ok((v, false, &rest[2..]))
        }
        _ => Err(bad()),
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn kinds(input: &str) -> Vec<(Kind, String)> {
        let source = Source::new(input);
        lex_all(&source, false)
            .expect("lex")
            .into_iter()
            .map(|t| (t.kind, t.value))
            .collect()
    }

    #[test]
    fn lexes_operators_and_literals() {
        assert_eq!(
            kinds("1 + 2"),
            vec![
                (Kind::Number, "1".into()),
                (Kind::Operator, "+".into()),
                (Kind::Number, "2".into()),
                (Kind::Eof, "".into()),
            ]
        );
    }

    #[test]
    fn lexes_not_in_as_two_operators() {
        assert_eq!(
            kinds("a not in b"),
            vec![
                (Kind::Identifier, "a".into()),
                (Kind::Operator, "not".into()),
                (Kind::Operator, "in".into()),
                (Kind::Identifier, "b".into()),
                (Kind::Eof, "".into()),
            ]
        );
    }

    #[test]
    fn lexes_range_after_number() {
        assert_eq!(
            kinds("1..2"),
            vec![
                (Kind::Number, "1".into()),
                (Kind::Operator, "..".into()),
                (Kind::Number, "2".into()),
                (Kind::Eof, "".into()),
            ]
        );
    }

    #[test]
    fn unescapes_strings() {
        assert_eq!(unescape("\"a\\nb\""), Ok("a\nb".to_string()));
        assert_eq!(unescape("'\\u00e9'"), Ok("é".to_string()));
        assert!(unescape("\"\\q\"").is_err());
    }

    #[test]
    fn reports_unterminated_literal() {
        let source = Source::new("'abc");
        let err = lex_all(&source, false).expect_err("expected error");
        assert_eq!(err.message, "literal not terminated");
    }
}
