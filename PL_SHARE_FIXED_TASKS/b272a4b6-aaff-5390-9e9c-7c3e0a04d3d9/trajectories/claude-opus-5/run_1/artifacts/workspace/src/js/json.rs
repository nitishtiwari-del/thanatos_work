// Copyright (c) 2009-2015, Kevin Decker <kpdecker@gmail.com>
// All rights reserved. BSD-3-Clause; see LICENSE.

//! `JSON.parse` and `JSON.stringify`.
//!
//! The command parses its requests with `JSON.parse` and writes its responses with
//! `JSON.stringify`, and a request that is not JSON is answered with the `SyntaxError` the
//! JavaScript engine throws, so both the syntax accepted and the wording of the errors are part
//! of the behaviour.

use super::error::{JsError, JsResult};
use super::number::number_to_string;
use super::string::{is_line_terminator, JsStr};
use super::value::{JsObject, Value};

/// How deeply a value may be nested before a recursive walk over it runs out of stack. The
/// engine's own limit depends on how much stack it is left with; this one is where the walks here
/// give up with the error it gives up with.
pub const MAX_VALUE_DEPTH: usize = 3651;

/// How deeply a value may be nested to be parsed at all. The engine's JSON parser does not
/// recurse, so this bound is only there to keep the walks over the parsed value in reach of
/// [`MAX_VALUE_DEPTH`] and of the stack.
const MAX_PARSE_DEPTH: usize = 10_000;

/// `JSON.parse(text)`.
pub fn parse(source: &JsStr) -> JsResult<Value> {
    let mut parser = Parser {
        source,
        units: source.units(),
        position: 0,
        depth: 0,
    };
    parser.skip_whitespace();
    let value = parser.parse_value()?;
    parser.skip_whitespace();
    if parser.position < parser.units.len() {
        return Err(parser.message_text("Unexpected non-whitespace character after JSON"));
    }
    Ok(value)
}

/// `JSON.stringify(value, null, indent)`; `None` where `JSON.stringify` returns `undefined`.
pub fn stringify(value: &Value, indent: &str) -> JsResult<Option<JsStr>> {
    let mut out = JsStr::new();
    if serialize(value, indent, "", 0, &mut out)? {
        Ok(Some(out))
    } else {
        Ok(None)
    }
}

/// `JSON.stringify(value)`.
pub fn stringify_compact(value: &Value) -> JsResult<Option<JsStr>> {
    stringify(value, "")
}

/// `JSON.stringify(text)` for a string, as the library's error messages quote names.
pub fn quote(text: &JsStr) -> JsStr {
    let mut out = JsStr::new();
    quote_into(text, &mut out);
    out
}

fn serialize(
    value: &Value,
    indent: &str,
    current: &str,
    depth: usize,
    out: &mut JsStr,
) -> JsResult<bool> {
    if depth > MAX_VALUE_DEPTH {
        return Err(JsError::stack_overflow());
    }
    match value {
        Value::Undefined => return Ok(false),
        Value::Null => out.push_str("null"),
        Value::Bool(flag) => out.push_str(if *flag { "true" } else { "false" }),
        Value::Number(number) => {
            if number.is_finite() {
                out.push_str(&number_to_string(*number));
            } else {
                out.push_str("null");
            }
        }
        Value::String(text) => quote_into(text, out),
        Value::Array(items) => {
            if items.is_empty() {
                out.push_str("[]");
                return Ok(true);
            }
            let inner = format!("{current}{indent}");
            out.push_str("[");
            for (index, item) in items.iter().enumerate() {
                if index > 0 {
                    out.push_str(",");
                }
                if !indent.is_empty() {
                    out.push_str("\n");
                    out.push_str(&inner);
                }
                if !serialize(item, indent, &inner, depth + 1, out)? {
                    out.push_str("null");
                }
            }
            if !indent.is_empty() {
                out.push_str("\n");
                out.push_str(current);
            }
            out.push_str("]");
        }
        Value::Object(object) => {
            let entries: Vec<&(JsStr, Value)> = object.own_entries();
            let inner = format!("{current}{indent}");
            let mut written = 0;
            let mut body = JsStr::new();
            for (key, property) in entries {
                let mut piece = JsStr::new();
                if written > 0 {
                    piece.push_str(",");
                }
                if !indent.is_empty() {
                    piece.push_str("\n");
                    piece.push_str(&inner);
                }
                quote_into(key, &mut piece);
                piece.push_str(":");
                if !indent.is_empty() {
                    piece.push_str(" ");
                }
                if !serialize(property, indent, &inner, depth + 1, &mut piece)? {
                    continue;
                }
                body.push(&piece);
                written += 1;
            }
            if written == 0 {
                out.push_str("{}");
                return Ok(true);
            }
            out.push_str("{");
            out.push(&body);
            if !indent.is_empty() {
                out.push_str("\n");
                out.push_str(current);
            }
            out.push_str("}");
        }
    }
    Ok(true)
}

fn quote_into(text: &JsStr, out: &mut JsStr) {
    out.push_str("\"");
    for (index, &unit) in text.units().iter().enumerate() {
        match unit {
            0x22 => out.push_str("\\\""),
            0x5c => out.push_str("\\\\"),
            0x08 => out.push_str("\\b"),
            0x0c => out.push_str("\\f"),
            0x0a => out.push_str("\\n"),
            0x0d => out.push_str("\\r"),
            0x09 => out.push_str("\\t"),
            unit if unit < 0x20 => out.push_str(&format!("\\u{unit:04x}")),
            unit if (0xd800..0xe000).contains(&unit) => {
                let paired = if unit < 0xdc00 {
                    text.at(index + 1)
                        .is_some_and(|next| (0xdc00..0xe000).contains(&next))
                } else {
                    index > 0
                        && text
                            .at(index - 1)
                            .is_some_and(|previous| (0xd800..0xdc00).contains(&previous))
                };
                if paired {
                    out.push_unit(unit);
                } else {
                    out.push_str(&format!("\\u{unit:04x}"));
                }
            }
            unit => out.push_unit(unit),
        }
    }
    out.push_str("\"");
}

/// The three literals the engine names in full when they are the whole of the input.
const WHOLE_INPUT_LITERALS: [&str; 3] = ["undefined", "NaN", "Infinity"];

/// How many code units of context an "Unexpected token" message shows on each side of the token.
const CONTEXT_UNITS: usize = 10;

struct Parser<'a> {
    source: &'a JsStr,
    units: &'a [u16],
    position: usize,
    depth: usize,
}

impl<'a> Parser<'a> {
    fn at(&self, index: usize) -> Option<u16> {
        self.units.get(index).copied()
    }

    fn peek(&self) -> Option<u16> {
        self.at(self.position)
    }

    fn peek_is(&self, unit: char) -> bool {
        self.peek() == Some(unit as u16)
    }

    fn skip_whitespace(&mut self) {
        while matches!(
            self.peek(),
            Some(0x09) | Some(0x0a) | Some(0x0d) | Some(0x20)
        ) {
            self.position += 1;
        }
    }

    /// `Unexpected end of JSON input`.
    fn end_of_input(&self) -> JsError {
        JsError::syntax_error("Unexpected end of JSON input")
    }

    /// A message that names the position of the current token, as every "Expected ..." message
    /// of the engine's JSON parser does.
    fn message(&self, text: &str) -> JsError {
        self.message_at(text, self.position)
    }

    fn message_at(&self, text: &str, position: usize) -> JsError {
        self.message_text_at(&format!("{text} in JSON"), position)
    }

    /// A message that already says where it is about, and only wants the position appended.
    fn message_text(&self, text: &str) -> JsError {
        self.message_text_at(text, self.position)
    }

    fn message_text_at(&self, text: &str, position: usize) -> JsError {
        let (line, column) = self.line_and_column(position);
        JsError::syntax_error(format!(
            "{text} at position {position} (line {line} column {column})"
        ))
    }

    fn line_and_column(&self, position: usize) -> (usize, usize) {
        let mut line = 1;
        let mut line_start = 0;
        for index in 0..position.min(self.units.len()) {
            if is_line_terminator(self.units[index]) {
                line += 1;
                line_start = index + 1;
            }
        }
        (line, position - line_start + 1)
    }

    /// The error for a token that is not the one the parser expected, where it had no more
    /// specific expectation: the end of the input, a string or a number are named, and any other
    /// token is quoted together with the text around it.
    fn unexpected_token(&self, position: usize) -> JsError {
        let Some(unit) = self.at(position) else {
            return self.end_of_input();
        };
        if unit == '"' as u16 {
            return self.message_at("Unexpected string", position);
        }
        if unit == '-' as u16 || is_digit(unit) {
            return self.message_at("Unexpected number", position);
        }

        for literal in WHOLE_INPUT_LITERALS {
            if *self.source == *literal {
                let mut message = JsStr::from("\"");
                message.push_str(literal);
                message.push_str("\" is not valid JSON");
                return JsError::syntax_error(message);
            }
        }

        let length = self.units.len();
        let (start, end, leading, trailing) = if length <= 2 * CONTEXT_UNITS {
            (0, length, false, false)
        } else if position < CONTEXT_UNITS {
            (0, position + CONTEXT_UNITS, false, true)
        } else if position + CONTEXT_UNITS >= length {
            (position - CONTEXT_UNITS, length, true, false)
        } else {
            (
                position - CONTEXT_UNITS,
                position + CONTEXT_UNITS,
                true,
                true,
            )
        };
        let mut message = JsStr::from("Unexpected token '");
        message.push_unit(unit);
        message.push_str("', ");
        if leading {
            message.push_str("...");
        }
        message.push_str("\"");
        message.push(&self.source.slice(start, end));
        message.push_str("\"");
        if trailing {
            message.push_str("...");
        }
        message.push_str(" is not valid JSON");
        JsError::syntax_error(message)
    }

    /// Parses one value, counting how deeply the values are nested and giving up where the
    /// engine would run out of stack.
    fn parse_value(&mut self) -> JsResult<Value> {
        self.depth += 1;
        if self.depth > MAX_PARSE_DEPTH {
            return Err(JsError::stack_overflow());
        }
        let value = self.parse_value_of_any_type();
        self.depth -= 1;
        value
    }

    fn parse_value_of_any_type(&mut self) -> JsResult<Value> {
        match self.peek() {
            None => Err(self.end_of_input()),
            Some(unit) => match unit {
                unit if unit == '{' as u16 => self.parse_object(),
                unit if unit == '[' as u16 => self.parse_array(),
                unit if unit == '"' as u16 => Ok(Value::String(self.parse_string()?)),
                unit if unit == 't' as u16 => {
                    self.parse_keyword("true")?;
                    Ok(Value::Bool(true))
                }
                unit if unit == 'f' as u16 => {
                    self.parse_keyword("false")?;
                    Ok(Value::Bool(false))
                }
                unit if unit == 'n' as u16 => {
                    self.parse_keyword("null")?;
                    Ok(Value::Null)
                }
                unit if unit == '-' as u16 || is_digit(unit) => self.parse_number(),
                _ => Err(self.unexpected_token(self.position)),
            },
        }
    }

    fn parse_keyword(&mut self, keyword: &str) -> JsResult<()> {
        for expected in keyword.chars() {
            match self.peek() {
                None => return Err(self.end_of_input()),
                Some(unit) if unit == expected as u16 => self.position += 1,
                Some(_) => return Err(self.unexpected_token(self.position)),
            }
        }
        Ok(())
    }

    fn parse_object(&mut self) -> JsResult<Value> {
        self.position += 1;
        let mut object = JsObject::new();
        self.skip_whitespace();
        if self.peek_is('}') {
            self.position += 1;
            return Ok(Value::Object(object));
        }
        if !self.peek_is('"') {
            return Err(self.message("Expected property name or '}'"));
        }
        loop {
            let key = self.parse_string()?;
            self.skip_whitespace();
            if !self.peek_is(':') {
                return Err(self.message("Expected ':' after property name"));
            }
            self.position += 1;
            self.skip_whitespace();
            let value = self.parse_value()?;
            object.define(key, value);
            self.skip_whitespace();
            if self.peek_is('}') {
                self.position += 1;
                return Ok(Value::Object(object));
            }
            if !self.peek_is(',') {
                return Err(self.message("Expected ',' or '}' after property value"));
            }
            self.position += 1;
            self.skip_whitespace();
            if !self.peek_is('"') {
                return Err(self.message("Expected double-quoted property name"));
            }
        }
    }

    fn parse_array(&mut self) -> JsResult<Value> {
        self.position += 1;
        let mut items = Vec::new();
        self.skip_whitespace();
        if self.peek_is(']') {
            self.position += 1;
            return Ok(Value::Array(items));
        }
        loop {
            items.push(self.parse_value()?);
            self.skip_whitespace();
            if self.peek_is(']') {
                self.position += 1;
                return Ok(Value::Array(items));
            }
            if !self.peek_is(',') {
                return Err(self.message("Expected ',' or ']' after array element"));
            }
            self.position += 1;
            self.skip_whitespace();
        }
    }

    fn parse_string(&mut self) -> JsResult<JsStr> {
        self.position += 1;
        let mut out = JsStr::new();
        loop {
            let unit = match self.peek() {
                None => return Err(self.message("Unterminated string")),
                Some(unit) => unit,
            };
            self.position += 1;
            match unit {
                0x22 => return Ok(out),
                0x5c => {
                    let escape = match self.peek() {
                        None => return Err(self.end_of_input()),
                        Some(escape) => escape,
                    };
                    self.position += 1;
                    match escape {
                        0x22 => out.push_unit(0x22),
                        0x5c => out.push_unit(0x5c),
                        0x2f => out.push_unit(0x2f),
                        escape if escape == 'b' as u16 => out.push_unit(0x08),
                        escape if escape == 'f' as u16 => out.push_unit(0x0c),
                        escape if escape == 'n' as u16 => out.push_unit(0x0a),
                        escape if escape == 'r' as u16 => out.push_unit(0x0d),
                        escape if escape == 't' as u16 => out.push_unit(0x09),
                        escape if escape == 'u' as u16 => {
                            let mut code = 0u16;
                            for _ in 0..4 {
                                let digit = match self.peek().and_then(hex_digit) {
                                    None => return Err(self.message("Bad Unicode escape")),
                                    Some(digit) => digit,
                                };
                                code = code * 16 + u16::from(digit);
                                self.position += 1;
                            }
                            out.push_unit(code);
                        }
                        _ => {
                            return Err(self.message_at("Bad escaped character", self.position - 1))
                        }
                    }
                }
                unit if unit < 0x20 => {
                    return Err(self
                        .message_at("Bad control character in string literal", self.position - 1))
                }
                unit => out.push_unit(unit),
            }
        }
    }

    fn parse_number(&mut self) -> JsResult<Value> {
        let start = self.position;
        if self.peek_is('-') {
            self.position += 1;
            if !self.peek().is_some_and(is_digit) {
                return Err(self.message("No number after minus sign"));
            }
        }
        if self.peek_is('0') {
            self.position += 1;
            if self.peek().is_some_and(is_digit) {
                return Err(self.message("Unexpected number"));
            }
        } else {
            while self.peek().is_some_and(is_digit) {
                self.position += 1;
            }
        }
        if self.peek_is('.') {
            self.position += 1;
            if !self.peek().is_some_and(is_digit) {
                return Err(self.message("Unterminated fractional number"));
            }
            while self.peek().is_some_and(is_digit) {
                self.position += 1;
            }
        }
        if self.peek_is('e') || self.peek_is('E') {
            self.position += 1;
            if self.peek_is('+') || self.peek_is('-') {
                self.position += 1;
            }
            if !self.peek().is_some_and(is_digit) {
                return Err(self.message("Exponent part is missing a number"));
            }
            while self.peek().is_some_and(is_digit) {
                self.position += 1;
            }
        }
        let text = self.source.slice(start, self.position).to_rust_string();
        Ok(Value::Number(text.parse::<f64>().unwrap_or(f64::NAN)))
    }
}

fn is_digit(unit: u16) -> bool {
    (0x30..=0x39).contains(&unit)
}

fn hex_digit(unit: u16) -> Option<u8> {
    match unit {
        0x30..=0x39 => Some((unit - 0x30) as u8),
        0x41..=0x46 => Some((unit - 0x41 + 10) as u8),
        0x61..=0x66 => Some((unit - 0x61 + 10) as u8),
        _ => None,
    }
}
