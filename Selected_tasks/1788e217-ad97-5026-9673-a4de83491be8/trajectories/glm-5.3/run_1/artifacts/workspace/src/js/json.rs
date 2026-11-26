// SPDX-License-Identifier: MIT
// Copyright (c) 2017-present, Jon Schlinkert.

//! `JSON.parse` over UTF-16 code units, reproducing the `SyntaxError` messages
//! of the JavaScript runtime that the reference command runs on, and
//! `JSON.stringify` with well-formed (ES2019) escaping of lone surrogates.

use super::number::js_number_to_json;
use super::string::{JString, Js};
use super::value::Value;

/// A parse error carrying the `SyntaxError` message the reference reports.
#[derive(Debug, Clone)]
pub struct JsonError {
    pub message: JString,
}

impl JsonError {
    fn new(message: String) -> Self {
        JsonError {
            message: message.to_js(),
        }
    }
}

struct Parser<'a> {
    src: &'a [u16],
    pos: usize,
    line: usize,
    /// The index of the first code unit of the current line.
    line_start: usize,
}

impl<'a> Parser<'a> {
    fn new(src: &'a [u16]) -> Self {
        Parser {
            src,
            pos: 0,
            line: 1,
            line_start: 0,
        }
    }

    fn peek(&self) -> Option<u16> {
        self.src.get(self.pos).copied()
    }

    fn bump(&mut self) -> Option<u16> {
        let c = self.peek();
        if let Some(ch) = c {
            self.pos += 1;
            if ch == 0x000A {
                self.line += 1;
                self.line_start = self.pos;
            } else if ch == 0x000D {
                self.line += 1;
                // `\r\n` counts as a single line terminator.
                if self.peek() == Some(0x000A) {
                    self.pos += 1;
                }
                self.line_start = self.pos;
            }
        }
        c
    }

    fn skip_ws(&mut self) {
        while matches!(self.peek(), Some(0x20 | 0x09 | 0x0A | 0x0D)) {
            self.bump();
        }
    }

    /// The snippet of "…is not valid JSON" messages, as JavaScript writes
    /// it: the whole input when it is short, otherwise the ten units on either
    /// side of the error, with an ellipsis outside the quotes marking each
    /// side that was cut.
    fn unexpected_token(&self, at: usize) -> JsonError {
        const MAX: usize = 20;
        let len = self.src.len();
        let (start, end) = if len <= MAX {
            (0, len)
        } else {
            (at.saturating_sub(10), (at + 10).min(len))
        };
        let mut msg = String::from("Unexpected token '");
        push_unit_literal(&mut msg, self.src.get(at).copied().unwrap_or(0));
        msg.push_str("', ");
        // The ellipsis marks a side that was cut, and the leading one appears
        // as soon as the window starts ten units before the token.
        if len > MAX && at >= 10 {
            msg.push_str("...");
        }
        msg.push('"');
        for u in &self.src[start..end] {
            push_unit_literal(&mut msg, *u);
        }
        msg.push('"');
        if len > MAX && end < len {
            msg.push_str("...");
        }
        msg.push_str(" is not valid JSON");
        JsonError::new(msg)
    }

    /// The position-bearing error messages, with "(line L column C)".
    fn at(&self, message: &str, at: usize) -> JsonError {
        // Recompute the line/column for `at`.
        let (line, column) = self.line_col(at);
        JsonError::new(format!(
            "{message} in JSON at position {at} (line {line} column {column})",
            column = column + 1
        ))
    }

    fn line_col(&self, at: usize) -> (usize, usize) {
        let mut line = 1;
        let mut line_start = 0;
        let mut i = 0;
        while i < at && i < self.src.len() {
            let c = self.src[i];
            if c == 0x000A {
                line += 1;
                line_start = i + 1;
            } else if c == 0x000D {
                line += 1;
                if i + 1 < self.src.len() && self.src[i + 1] == 0x000A {
                    i += 1;
                }
                line_start = i + 1;
            }
            i += 1;
        }
        (line, at - line_start)
    }

    fn eos(&self) -> JsonError {
        JsonError::new("Unexpected end of JSON input".to_string())
    }

    fn parse_value(&mut self) -> Result<Value, JsonError> {
        self.skip_ws();
        match self.peek() {
            None => Err(self.eos()),
            Some(0x7B) => {
                // '{'
                self.bump();
                self.parse_object()
            }
            Some(0x5B) => {
                // '['
                self.bump();
                self.parse_array()
            }
            Some(0x22) => {
                // '"'
                self.parse_string().map(Value::String)
            }
            Some(c) if c == 0x2D || (0x30..=0x39).contains(&c) => {
                // '-' or a digit
                self.parse_number()
            }
            Some(0x74) => self.parse_literal("true", Value::Bool(true)),
            Some(0x66) => self.parse_literal("false", Value::Bool(false)),
            Some(0x6E) => self.parse_literal("null", Value::Null),
            Some(_) => {
                // The whole-input literals report without the token prefix.
                if self.pos == 0 {
                    let whole = JString::from_units(self.src);
                    if whole.eq_str("NaN") {
                        return Err(JsonError::new("\"NaN\" is not valid JSON".to_string()));
                    }
                    if whole.eq_str("Infinity") {
                        return Err(JsonError::new("\"Infinity\" is not valid JSON".to_string()));
                    }
                    if whole.eq_str("undefined") {
                        return Err(JsonError::new(
                            "\"undefined\" is not valid JSON".to_string(),
                        ));
                    }
                }
                Err(self.unexpected_token(self.pos))
            }
        }
    }

    fn parse_literal(&mut self, lit: &str, value: Value) -> Result<Value, JsonError> {
        let units: Vec<u16> = lit.encode_utf16().collect();
        for (i, expected) in units.iter().enumerate() {
            match self.peek() {
                None => return Err(self.eos()),
                Some(c) if c == *expected => {
                    self.bump();
                }
                Some(c) if c == 0x2D || (0x30..=0x39).contains(&c) => {
                    // A number can start where the literal's letter was
                    // expected: the failure is reported as a number.
                    return Err(self.at("Unexpected number", self.pos));
                }
                Some(0x22) => {
                    // So can a string, after its opening quote.
                    return Err(self.at("Unexpected string", self.pos));
                }
                Some(_) => return Err(self.unexpected_token(self.pos)),
            }
            let _ = i;
        }
        Ok(value)
    }

    fn parse_string(&mut self) -> Result<JString, JsonError> {
        // self.peek() == Some('"')
        self.bump();
        let mut out: Vec<u16> = Vec::new();
        loop {
            match self.peek() {
                None => return Err(self.at("Unterminated string", self.pos)),
                Some(0x22) => {
                    self.bump();
                    return Ok(JString(out));
                }
                Some(c) if c < 0x20 => {
                    return Err(self.at("Bad control character in string literal", self.pos));
                }
                Some(0x5C) => {
                    // '\\'
                    let esc_at = self.pos;
                    self.bump();
                    match self.peek() {
                        None => return Err(self.eos()),
                        Some(0x22) => {
                            out.push(0x22);
                            self.bump();
                        }
                        Some(0x5C) => {
                            out.push(0x5C);
                            self.bump();
                        }
                        Some(0x2F) => {
                            out.push(0x2F);
                            self.bump();
                        }
                        Some(0x62) => {
                            out.push(0x08);
                            self.bump();
                        }
                        Some(0x66) => {
                            out.push(0x0C);
                            self.bump();
                        }
                        Some(0x6E) => {
                            out.push(0x0A);
                            self.bump();
                        }
                        Some(0x72) => {
                            out.push(0x0D);
                            self.bump();
                        }
                        Some(0x74) => {
                            out.push(0x09);
                            self.bump();
                        }
                        Some(0x75) => {
                            self.bump();
                            let start = self.pos;
                            let mut value: u16 = 0;
                            for _ in 0..4 {
                                match self.peek().and_then(hex_value) {
                                    Some(d) => {
                                        value = value.wrapping_mul(16).wrapping_add(d);
                                        self.bump();
                                    }
                                    None => return Err(self.at("Bad Unicode escape", self.pos)),
                                }
                            }
                            let _ = start;
                            out.push(value);
                        }
                        Some(c) if c > 0xFF => {
                            // Beyond Latin-1 the parser leaves the string and
                            // reports the character as a token.
                            return Err(self.unexpected_token(self.pos));
                        }
                        Some(_) => return Err(self.at("Bad escaped character", esc_at + 1)),
                    }
                }
                Some(c) => {
                    out.push(c);
                    self.bump();
                }
            }
        }
    }

    fn parse_number(&mut self) -> Result<Value, JsonError> {
        let start = self.pos;
        if self.peek() == Some(0x2D) {
            self.bump();
        }
        match self.peek() {
            None => return Err(self.at("No number after minus sign", self.pos)),
            Some(0x30) => {
                self.bump();
                if let Some(c) = self.peek() {
                    if (0x30..=0x39).contains(&c) {
                        return Err(self.at("Unexpected number", self.pos));
                    }
                }
            }
            Some(c) if (0x31..=0x39).contains(&c) => {
                while matches!(self.peek(), Some(d) if (0x30..=0x39).contains(&d)) {
                    self.bump();
                }
            }
            Some(_) => return Err(self.at("No number after minus sign", self.pos)),
        }
        if self.peek() == Some(0x2E) {
            // '.'
            self.bump();
            if !matches!(self.peek(), Some(d) if (0x30..=0x39).contains(&d)) {
                return Err(self.at("Unterminated fractional number", self.pos));
            }
            while matches!(self.peek(), Some(d) if (0x30..=0x39).contains(&d)) {
                self.bump();
            }
        }
        if matches!(self.peek(), Some(0x65 | 0x45)) {
            // 'e' | 'E'
            self.bump();
            if matches!(self.peek(), Some(0x2B | 0x2D)) {
                self.bump();
            }
            if !matches!(self.peek(), Some(d) if (0x30..=0x39).contains(&d)) {
                return Err(self.at("Exponent part is missing a number", self.pos));
            }
            while matches!(self.peek(), Some(d) if (0x30..=0x39).contains(&d)) {
                self.bump();
            }
        }
        let text: String = self.src[start..self.pos]
            .iter()
            .map(|&u| char::from_u32(u as u32).unwrap_or('\u{FFFD}'))
            .collect();
        Ok(Value::Number(text.parse::<f64>().unwrap_or(f64::NAN)))
    }

    fn parse_array(&mut self) -> Result<Value, JsonError> {
        let mut items: Vec<Value> = Vec::new();
        self.skip_ws();
        if self.peek() == Some(0x5D) {
            self.bump();
            return Ok(Value::Array(items));
        }
        loop {
            items.push(self.parse_value()?);
            self.skip_ws();
            match self.peek() {
                None => return Err(self.at("Expected ',' or ']' after array element", self.pos)),
                Some(0x2C) => {
                    self.bump();
                    self.skip_ws();
                    if self.peek() == Some(0x5D) {
                        return Err(self.unexpected_token(self.pos));
                    }
                }
                Some(0x5D) => {
                    self.bump();
                    return Ok(Value::Array(items));
                }
                Some(_) => {
                    return Err(self.at("Expected ',' or ']' after array element", self.pos));
                }
            }
        }
    }

    fn parse_object(&mut self) -> Result<Value, JsonError> {
        let mut entries: Vec<(JString, Value)> = Vec::new();
        self.skip_ws();
        if self.peek() == Some(0x7D) {
            self.bump();
            return Ok(Value::Object(entries));
        }
        loop {
            // Property name.
            self.skip_ws();
            match self.peek() {
                None => return Err(self.at("Expected property name or '}'", self.pos)),
                Some(0x22) => {}
                Some(_) => return Err(self.at("Expected property name or '}'", self.pos)),
            }
            let key = self.parse_string()?;
            self.skip_ws();
            match self.peek() {
                None => return Err(self.at("Expected ':' after property name", self.pos)),
                Some(0x3A) => {
                    self.bump();
                }
                Some(_) => return Err(self.at("Expected ':' after property name", self.pos)),
            }
            let value = self.parse_value()?;
            if let Some(entry) = entries.iter_mut().find(|(k, _)| *k == key) {
                entry.1 = value;
            } else {
                entries.push((key, value));
            }
            self.skip_ws();
            match self.peek() {
                None => return Err(self.at("Expected ',' or '}' after property value", self.pos)),
                Some(0x2C) => {
                    self.bump();
                    self.skip_ws();
                    match self.peek() {
                        None => {
                            return Err(self.at("Expected double-quoted property name", self.pos))
                        }
                        Some(0x22) => {}
                        Some(_) => {
                            return Err(self.at("Expected double-quoted property name", self.pos))
                        }
                    }
                }
                Some(0x7D) => {
                    self.bump();
                    return Ok(Value::Object(entries));
                }
                Some(_) => {
                    return Err(self.at("Expected ',' or '}' after property value", self.pos));
                }
            }
        }
    }
}

fn hex_value(u: u16) -> Option<u16> {
    match u {
        0x30..=0x39 => Some(u - 0x30),
        0x41..=0x46 => Some(u - 0x41 + 10),
        0x61..=0x66 => Some(u - 0x61 + 10),
        _ => None,
    }
}

/// Writes a code unit into the message string exactly as the JavaScript runtime
/// keeps it: the runtime's messages hold the raw code unit; escaping happens
/// when the response is serialised.
fn push_unit_literal(out: &mut String, u: u16) {
    if let Some(c) = char::from_u32(u as u32) {
        out.push(c);
    }
}

/// `JSON.parse(text)`.
pub fn json_parse(src: &JString) -> Result<Value, JsonError> {
    let mut parser = Parser::new(src.as_units());
    let value = parser.parse_value()?;
    parser.skip_ws();
    if parser.pos < parser.src.len() {
        let (line, column) = parser.line_col(parser.pos);
        return Err(JsonError::new(format!(
            "Unexpected non-whitespace character after JSON at position {} (line {} column {})",
            parser.pos,
            line,
            column + 1
        )));
    }
    Ok(value)
}

/// `JSON.stringify(value)` for the values the command responds with. Returns
/// `None` for `undefined` (which `JSON.stringify` omits everywhere).
pub fn json_stringify(value: &Value) -> Option<JString> {
    let mut out = JString::new();
    if write_value(&mut out, value) {
        Some(out)
    } else {
        None
    }
}

/// Serialises `value`; returns whether anything was written (`undefined` is
/// written as nothing, so members with that value are omitted).
fn write_value(out: &mut JString, value: &Value) -> bool {
    match value {
        Value::Undefined => false,
        Value::Null => {
            out.push_str("null");
            true
        }
        Value::Bool(true) => {
            out.push_str("true");
            true
        }
        Value::Bool(false) => {
            out.push_str("false");
            true
        }
        Value::Number(n) => {
            match js_number_to_json(*n) {
                Some(s) => out.push_str(&s),
                None => out.push_str("null"),
            }
            true
        }
        Value::String(s) => {
            write_json_string(out, s);
            true
        }
        Value::Array(items) => {
            out.push_unit(b'[' as u16);
            for (i, item) in items.iter().enumerate() {
                if i > 0 {
                    out.push_unit(b',' as u16);
                }
                if !write_value(out, item) {
                    out.push_str("null");
                }
            }
            out.push_unit(b']' as u16);
            true
        }
        Value::Object(entries) => {
            out.push_unit(b'{' as u16);
            let mut first = true;
            for (key, item) in entries {
                if matches!(item, Value::Undefined) {
                    continue;
                }
                if !first {
                    out.push_unit(b',' as u16);
                }
                first = false;
                write_json_string(out, key);
                out.push_unit(b':' as u16);
                write_value(out, item);
            }
            out.push_unit(b'}' as u16);
            true
        }
    }
}

/// `JSON.stringify` of a string: quotes plus the escapes of ES2019 "well-formed
/// JSON.stringify", with lone surrogates escaped.
pub fn write_json_string(out: &mut JString, s: &JString) {
    out.push_unit(b'"' as u16);
    let units = s.as_units();
    let mut i = 0;
    while i < units.len() {
        let u = units[i];
        match u {
            0x22 => out.push_str("\\\""),
            0x5C => out.push_str("\\\\"),
            0x08 => out.push_str("\\b"),
            0x09 => out.push_str("\\t"),
            0x0A => out.push_str("\\n"),
            0x0C => out.push_str("\\f"),
            0x0D => out.push_str("\\r"),
            0x20..=0x7E => out.push_unit(u),
            u if u < 0x20 => {
                out.push_str(&format!("\\u{:04x}", u));
            }
            0xD800..=0xDFFF => {
                // A well-formed pair is written as the characters it encodes;
                // only a lone surrogate is escaped.
                let low = units.get(i + 1).copied();
                if (0xD800..=0xDBFF).contains(&u) && matches!(low, Some(0xDC00..=0xDFFF)) {
                    out.push_unit(u);
                    out.push_unit(low.unwrap());
                    i += 1;
                } else {
                    out.push_str(&format!("\\u{:04x}", u));
                }
            }
            _ => out.push_unit(u),
        }
        i += 1;
    }
    out.push_unit(b'"' as u16);
}

/// `JSON.stringify` of a single string value (used for error messages that
/// embed the stringified argument).
pub fn stringify_string(s: &JString) -> JString {
    let mut out = JString::new();
    write_json_string(&mut out, s);
    out
}
