//! A JSON value model and serialiser that reproduces CPython's `json` module,
//! including insertion-ordered objects and `ensure_ascii` escaping.

use std::fmt;

use super::num::repr_float;

/// A JSON value with the ordering guarantees Python dictionaries provide.
#[derive(Clone, Debug, PartialEq)]
pub enum Json {
    Null,
    Bool(bool),
    Int(i64),
    Float(f64),
    Str(String),
    List(Vec<Json>),
    Object(Vec<(String, Json)>),
}

impl Json {
    /// Builds an empty object.
    pub fn object() -> Json {
        Json::Object(Vec::new())
    }

    /// Looks a key up in an object, returning `None` for any other value.
    pub fn get(&self, key: &str) -> Option<&Json> {
        match self {
            Json::Object(items) => items.iter().find(|(k, _)| k == key).map(|(_, v)| v),
            _ => None,
        }
    }

    /// Inserts or replaces a key, preserving the position of existing keys.
    pub fn insert(&mut self, key: &str, value: Json) {
        if let Json::Object(items) = self {
            match items.iter_mut().find(|(k, _)| k == key) {
                Some(slot) => slot.1 = value,
                None => items.push((key.to_string(), value)),
            }
        }
    }

    /// Removes a key from an object.
    pub fn remove(&mut self, key: &str) {
        if let Json::Object(items) = self {
            items.retain(|(k, _)| k != key);
        }
    }

    /// The string behind a `Json::Str`, if this is one.
    pub fn as_str(&self) -> Option<&str> {
        match self {
            Json::Str(s) => Some(s),
            _ => None,
        }
    }

    /// The entries of an object, if this is one.
    pub fn as_object(&self) -> Option<&Vec<(String, Json)>> {
        match self {
            Json::Object(items) => Some(items),
            _ => None,
        }
    }

    /// The elements of a list, if this is one.
    pub fn as_list(&self) -> Option<&Vec<Json>> {
        match self {
            Json::List(items) => Some(items),
            _ => None,
        }
    }

    /// Serialises with the given indentation, like `json.dumps(indent=n)`.
    pub fn dumps_indent(&self, indent: usize) -> String {
        let mut out = String::new();
        write_value(&mut out, self, Some(indent), 0);
        out
    }

    /// Serialises compactly, like `json.dumps(obj)`.
    pub fn dumps(&self) -> String {
        let mut out = String::new();
        write_value(&mut out, self, None, 0);
        out
    }
}

fn write_value(out: &mut String, value: &Json, indent: Option<usize>, level: usize) {
    match value {
        Json::Null => out.push_str("null"),
        Json::Bool(true) => out.push_str("true"),
        Json::Bool(false) => out.push_str("false"),
        Json::Int(i) => out.push_str(&i.to_string()),
        Json::Float(f) => out.push_str(&float_literal(*f)),
        Json::Str(s) => out.push_str(&encode_string(s)),
        Json::List(items) => {
            if items.is_empty() {
                out.push_str("[]");
                return;
            }
            out.push('[');
            for (index, item) in items.iter().enumerate() {
                if index > 0 {
                    out.push(',');
                }
                write_newline_indent(out, indent, level + 1);
                write_value(out, item, indent, level + 1);
            }
            write_newline_indent(out, indent, level);
            out.push(']');
        }
        Json::Object(items) => {
            if items.is_empty() {
                out.push_str("{}");
                return;
            }
            out.push('{');
            for (index, (key, item)) in items.iter().enumerate() {
                if index > 0 {
                    out.push(',');
                }
                write_newline_indent(out, indent, level + 1);
                out.push_str(&encode_string(key));
                out.push_str(": ");
                write_value(out, item, indent, level + 1);
            }
            write_newline_indent(out, indent, level);
            out.push('}');
        }
    }
}

fn write_newline_indent(out: &mut String, indent: Option<usize>, level: usize) {
    if let Some(width) = indent {
        out.push('\n');
        out.push_str(&" ".repeat(width * level));
    }
}

/// CPython writes floats with `repr` and spells out the non-finite values.
fn float_literal(value: f64) -> String {
    if value.is_nan() {
        "NaN".to_string()
    } else if value.is_infinite() {
        if value > 0.0 {
            "Infinity".to_string()
        } else {
            "-Infinity".to_string()
        }
    } else {
        repr_float(value)
    }
}

/// Escapes a string the way `json.dumps(ensure_ascii=True)` does.
pub fn encode_string(text: &str) -> String {
    let mut out = String::with_capacity(text.len() + 2);
    out.push('"');
    for c in text.chars() {
        match c {
            '"' => out.push_str("\\\""),
            '\\' => out.push_str("\\\\"),
            '\n' => out.push_str("\\n"),
            '\r' => out.push_str("\\r"),
            '\t' => out.push_str("\\t"),
            '\u{8}' => out.push_str("\\b"),
            '\u{c}' => out.push_str("\\f"),
            c if (c as u32) < 0x20 => out.push_str(&format!("\\u{:04x}", c as u32)),
            c if (c as u32) < 0x7f => out.push(c),
            c => {
                let code = c as u32;
                if code <= 0xffff {
                    out.push_str(&format!("\\u{code:04x}"));
                } else {
                    let adjusted = code - 0x10000;
                    let high = 0xd800 + (adjusted >> 10);
                    let low = 0xdc00 + (adjusted & 0x3ff);
                    out.push_str(&format!("\\u{high:04x}\\u{low:04x}"));
                }
            }
        }
    }
    out.push('"');
    out
}

/// A parse failure, carrying the message CPython's `json` module would raise.
#[derive(Debug)]
pub struct ParseError {
    pub message: String,
}

impl fmt::Display for ParseError {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        f.write_str(&self.message)
    }
}

impl std::error::Error for ParseError {}

/// Parses JSON text into a [`Json`] value, like `json.loads`.
pub fn loads(text: &str) -> Result<Json, ParseError> {
    let chars: Vec<char> = text.chars().collect();
    let mut parser = Parser { chars, pos: 0 };
    parser.skip_whitespace();
    let value = parser.parse_value()?;
    parser.skip_whitespace();
    if parser.pos != parser.chars.len() {
        return Err(parser.error("Extra data"));
    }
    Ok(value)
}

struct Parser {
    chars: Vec<char>,
    pos: usize,
}

impl Parser {
    fn error(&self, what: &str) -> ParseError {
        let (line, column) = self.line_column();
        ParseError {
            message: format!("{what}: line {line} column {column} (char {})", self.pos),
        }
    }

    fn line_column(&self) -> (usize, usize) {
        let mut line = 1;
        let mut column = 1;
        for c in &self.chars[..self.pos.min(self.chars.len())] {
            if *c == '\n' {
                line += 1;
                column = 1;
            } else {
                column += 1;
            }
        }
        (line, column)
    }

    fn peek(&self) -> Option<char> {
        self.chars.get(self.pos).copied()
    }

    fn skip_whitespace(&mut self) {
        while matches!(self.peek(), Some(' ') | Some('\t') | Some('\n') | Some('\r')) {
            self.pos += 1;
        }
    }

    fn expect(&mut self, c: char) -> Result<(), ParseError> {
        if self.peek() == Some(c) {
            self.pos += 1;
            Ok(())
        } else {
            Err(self.error(&format!("Expecting '{c}' delimiter")))
        }
    }

    fn parse_value(&mut self) -> Result<Json, ParseError> {
        match self.peek() {
            Some('{') => self.parse_object(),
            Some('[') => self.parse_list(),
            Some('"') => Ok(Json::Str(self.parse_string()?)),
            Some('t') if self.starts_with("true") => {
                self.pos += 4;
                Ok(Json::Bool(true))
            }
            Some('f') if self.starts_with("false") => {
                self.pos += 5;
                Ok(Json::Bool(false))
            }
            Some('n') if self.starts_with("null") => {
                self.pos += 4;
                Ok(Json::Null)
            }
            Some(c) if c == '-' || c.is_ascii_digit() => self.parse_number(),
            _ => Err(self.error("Expecting value")),
        }
    }

    fn starts_with(&self, word: &str) -> bool {
        self.chars[self.pos..]
            .iter()
            .take(word.chars().count())
            .copied()
            .eq(word.chars())
    }

    fn parse_object(&mut self) -> Result<Json, ParseError> {
        self.expect('{')?;
        let mut items: Vec<(String, Json)> = Vec::new();
        self.skip_whitespace();
        if self.peek() == Some('}') {
            self.pos += 1;
            return Ok(Json::Object(items));
        }
        loop {
            self.skip_whitespace();
            let key = self.parse_string()?;
            self.skip_whitespace();
            self.expect(':')?;
            self.skip_whitespace();
            let value = self.parse_value()?;
            match items.iter_mut().find(|(k, _)| *k == key) {
                Some(slot) => slot.1 = value,
                None => items.push((key, value)),
            }
            self.skip_whitespace();
            match self.peek() {
                Some(',') => self.pos += 1,
                Some('}') => {
                    self.pos += 1;
                    return Ok(Json::Object(items));
                }
                _ => return Err(self.error("Expecting ',' delimiter")),
            }
        }
    }

    fn parse_list(&mut self) -> Result<Json, ParseError> {
        self.expect('[')?;
        let mut items = Vec::new();
        self.skip_whitespace();
        if self.peek() == Some(']') {
            self.pos += 1;
            return Ok(Json::List(items));
        }
        loop {
            self.skip_whitespace();
            items.push(self.parse_value()?);
            self.skip_whitespace();
            match self.peek() {
                Some(',') => self.pos += 1,
                Some(']') => {
                    self.pos += 1;
                    return Ok(Json::List(items));
                }
                _ => return Err(self.error("Expecting ',' delimiter")),
            }
        }
    }

    fn parse_string(&mut self) -> Result<String, ParseError> {
        self.expect('"')?;
        let mut out = String::new();
        let mut pending_high: Option<u32> = None;
        loop {
            let c = match self.peek() {
                Some(c) => c,
                None => return Err(self.error("Unterminated string starting at")),
            };
            self.pos += 1;
            match c {
                '"' => {
                    if let Some(high) = pending_high.take() {
                        out.push(char::from_u32(high).unwrap_or('\u{fffd}'));
                    }
                    return Ok(out);
                }
                '\\' => {
                    let escape = match self.peek() {
                        Some(e) => e,
                        None => return Err(self.error("Invalid \\escape")),
                    };
                    self.pos += 1;
                    let decoded = match escape {
                        '"' => '"',
                        '\\' => '\\',
                        '/' => '/',
                        'b' => '\u{8}',
                        'f' => '\u{c}',
                        'n' => '\n',
                        'r' => '\r',
                        't' => '\t',
                        'u' => {
                            let code = self.parse_hex4()?;
                            if let Some(high) = pending_high.take() {
                                if (0xdc00..0xe000).contains(&code) {
                                    let combined =
                                        0x10000 + ((high - 0xd800) << 10) + (code - 0xdc00);
                                    out.push(char::from_u32(combined).unwrap_or('\u{fffd}'));
                                    continue;
                                }
                                out.push(char::from_u32(high).unwrap_or('\u{fffd}'));
                            }
                            if (0xd800..0xdc00).contains(&code) {
                                pending_high = Some(code);
                                continue;
                            }
                            char::from_u32(code).unwrap_or('\u{fffd}')
                        }
                        _ => return Err(self.error("Invalid \\escape")),
                    };
                    if let Some(high) = pending_high.take() {
                        out.push(char::from_u32(high).unwrap_or('\u{fffd}'));
                    }
                    out.push(decoded);
                }
                other => {
                    if let Some(high) = pending_high.take() {
                        out.push(char::from_u32(high).unwrap_or('\u{fffd}'));
                    }
                    out.push(other);
                }
            }
        }
    }

    fn parse_hex4(&mut self) -> Result<u32, ParseError> {
        let mut value = 0u32;
        for _ in 0..4 {
            let c = match self.peek() {
                Some(c) => c,
                None => return Err(self.error("Invalid \\uXXXX escape")),
            };
            let digit = match c.to_digit(16) {
                Some(d) => d,
                None => return Err(self.error("Invalid \\uXXXX escape")),
            };
            value = value * 16 + digit;
            self.pos += 1;
        }
        Ok(value)
    }

    fn parse_number(&mut self) -> Result<Json, ParseError> {
        let start = self.pos;
        if self.peek() == Some('-') {
            self.pos += 1;
        }
        while matches!(self.peek(), Some(c) if c.is_ascii_digit()) {
            self.pos += 1;
        }
        let mut is_float = false;
        if self.peek() == Some('.') {
            is_float = true;
            self.pos += 1;
            while matches!(self.peek(), Some(c) if c.is_ascii_digit()) {
                self.pos += 1;
            }
        }
        if matches!(self.peek(), Some('e') | Some('E')) {
            is_float = true;
            self.pos += 1;
            if matches!(self.peek(), Some('+') | Some('-')) {
                self.pos += 1;
            }
            while matches!(self.peek(), Some(c) if c.is_ascii_digit()) {
                self.pos += 1;
            }
        }
        let text: String = self.chars[start..self.pos].iter().collect();
        if is_float {
            text.parse::<f64>()
                .map(Json::Float)
                .map_err(|_| self.error("Expecting value"))
        } else {
            match text.parse::<i64>() {
                Ok(v) => Ok(Json::Int(v)),
                Err(_) => text
                    .parse::<f64>()
                    .map(Json::Float)
                    .map_err(|_| self.error("Expecting value")),
            }
        }
    }
}
