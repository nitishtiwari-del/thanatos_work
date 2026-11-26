// Copyright (c) 2009-2015, Kevin Decker <kpdecker@gmail.com>
// All rights reserved. BSD-3-Clause; see ./LICENSE.
//
//! `JSON.parse` and `JSON.stringify`, reproducing the JavaScript runtime's behaviour
//! exactly: the messages with which `JSON.parse` rejects input, and the text (property
//! order, number format, escaping) that `JSON.stringify` writes.

use super::number::number_to_string;
use super::{JsObject, JsString, JsValue};

/// `JSON.parse(text)`.
pub fn json_parse(text: &JsString) -> Result<JsValue, super::JsError> {
    Parser::new(text).parse()
}

/// `JSON.stringify(value)`: the text it writes, or `None` when `JSON.stringify` returns
/// `undefined` (a top-level `undefined`, a function, or a symbol).
pub fn json_stringify(value: &JsValue) -> Option<JsString> {
    if matches!(value, JsValue::Undefined) {
        return None;
    }
    let mut out = String::new();
    write_value(&mut out, value, None, 0);
    Some(JsString::from(out))
}

/// `JSON.stringify(value, null, "  ")`: pretty-printed with two spaces of indentation.
pub fn json_stringify_indent(value: &JsValue) -> Option<JsString> {
    if matches!(value, JsValue::Undefined) {
        return None;
    }
    let mut out = String::new();
    write_value(&mut out, value, Some(2), 0);
    Some(JsString::from(out))
}

/// Writes one value.
fn write_value(out: &mut String, value: &JsValue, indent: Option<usize>, depth: usize) {
    match value {
        // Where objects skip undefined properties, arrays substitute null.
        JsValue::Undefined | JsValue::Null => out.push_str("null"),
        JsValue::Bool(b) => out.push_str(if *b { "true" } else { "false" }),
        JsValue::Number(n) => {
            if n.is_finite() {
                out.push_str(&number_to_string(*n).to_rust_string());
            } else {
                out.push_str("null");
            }
        }
        JsValue::Str(s) => write_json_string(out, s),
        JsValue::Object(obj) => {
            // EnumerableOwnProperties: array index keys first, in ascending order,
            // then the other keys in the order they were defined (a stable sort with
            // the index as the key of the first group gives exactly that).
            let mut entries: Vec<(&JsString, &JsValue)> = obj
                .entries()
                .iter()
                .filter(|(_, v)| !matches!(v, JsValue::Undefined))
                .map(|(k, v)| (k, v))
                .collect();
            entries.sort_by_key(|(key, _)| match array_index(key) {
                Some(index) => (0, index),
                None => (1, 0),
            });
            if entries.is_empty() {
                out.push_str("{}");
            } else {
                out.push('{');
                for (i, (key, value)) in entries.iter().enumerate() {
                    if i > 0 {
                        out.push(',');
                    }
                    newline_and_indent(out, indent, depth + 1);
                    write_json_string(out, key);
                    out.push(':');
                    if indent.is_some() {
                        out.push(' ');
                    }
                    write_value(out, value, indent, depth + 1);
                }
                newline_and_indent(out, indent, depth);
                out.push('}');
            }
        }
        JsValue::Array(items) => {
            if items.is_empty() {
                out.push_str("[]");
            } else {
                out.push('[');
                for (i, item) in items.iter().enumerate() {
                    if i > 0 {
                        out.push(',');
                    }
                    newline_and_indent(out, indent, depth + 1);
                    write_value(out, item, indent, depth + 1);
                }
                newline_and_indent(out, indent, depth);
                out.push(']');
            }
        }
    }
}

fn newline_and_indent(out: &mut String, indent: Option<usize>, depth: usize) {
    if let Some(width) = indent {
        out.push('\n');
        for _ in 0..width * depth {
            out.push(' ');
        }
    }
}

/// `QuoteJSONString`: the escaping `JSON.stringify` applies, including the
/// well-formedness escaping of lone surrogates.
fn write_json_string(out: &mut String, s: &JsString) {
    out.push('"');
    let units = s.as_units();
    let mut i = 0;
    while i < units.len() {
        let unit = units[i];
        match unit {
            0x22 => out.push_str("\\\""),
            0x5C => out.push_str("\\\\"),
            0x08 => out.push_str("\\b"),
            0x09 => out.push_str("\\t"),
            0x0A => out.push_str("\\n"),
            0x0C => out.push_str("\\f"),
            0x0D => out.push_str("\\r"),
            // The runtime escapes the other control characters as \u00xx.
            0x00..=0x1F => {
                out.push_str(&format!("\\u{:04x}", unit));
            }
            0x20..=0x7F => out.push(unit as u8 as char),
            0xD800..0xDC00 => {
                // A high surrogate: one half of a pair when a low surrogate follows.
                if i + 1 < units.len() && (0xDC00..0xE000).contains(&units[i + 1]) {
                    let cp =
                        0x10000 + ((unit as u32 - 0xD800) << 10) + (units[i + 1] as u32 - 0xDC00);
                    out.push(char::from_u32(cp).expect("a surrogate pair is a code point"));
                    i += 1;
                } else {
                    push_lone_surrogate(out, unit);
                }
            }
            0xDC00..0xE000 => push_lone_surrogate(out, unit),
            _ => out.push(char::from_u32(unit as u32).expect("a BMP code point")),
        }
        i += 1;
    }
    out.push('"');
}

fn push_lone_surrogate(out: &mut String, unit: u16) {
    out.push_str("\\u");
    out.push_str(&format!("{unit:04x}"));
}

/// Whether a property key is an array index: a canonical decimal integer below
/// 2^32 - 1. Property enumeration and `JSON.stringify` order these keys first, in
/// ascending order.
pub fn array_index(key: &JsString) -> Option<u32> {
    let units = key.as_units();
    if units.is_empty() || units.len() > 10 {
        return None;
    }
    if units[0] == 0x30 && units.len() > 1 {
        return None;
    }
    let mut value: u64 = 0;
    for &unit in units {
        if !(0x30..=0x39).contains(&unit) {
            return None;
        }
        value = value * 10 + (unit - 0x30) as u64;
    }
    u32::try_from(value).ok().filter(|&v| v < u32::MAX)
}

/// The parser for `JSON.parse`, with the messages and positions that the JavaScript
/// runtime reports.
struct Parser<'a> {
    units: &'a [u16],
    pos: usize,
}

fn infinity_nan_units(literal: &str) -> Vec<u16> {
    literal.encode_utf16().collect()
}

impl<'a> Parser<'a> {
    fn new(source: &'a JsString) -> Self {
        Parser {
            units: source.as_units(),
            pos: 0,
        }
    }

    fn parse(mut self) -> Result<JsValue, super::JsError> {
        // The runtime has a dedicated message for the identifiers that are not JSON.
        for literal in ["undefined", "Infinity", "NaN"] {
            if self.units == infinity_nan_units(literal).as_slice() {
                return Err(super::JsError::syntax_error(format!(
                    "\"{literal}\" is not valid JSON"
                )));
            }
        }
        let value = self.parse_value()?;
        self.skip_whitespace();
        if self.pos < self.units.len() {
            let pos = self.pos;
            return Err(self.after_json(pos));
        }
        Ok(value)
    }

    fn skip_whitespace(&mut self) {
        while matches!(self.units.get(self.pos), Some(0x20 | 0x09 | 0x0A | 0x0D)) {
            self.pos += 1;
        }
    }

    fn at_end(&self) -> bool {
        self.pos >= self.units.len()
    }

    fn peek(&self) -> Option<u16> {
        self.units.get(self.pos).copied()
    }

    /// A message with the position suffix the runtime appends.
    fn positioned(&self, message: &str, pos: usize) -> super::JsError {
        let (line, column) = self.line_column(pos);
        super::JsError::syntax_error(format!(
            "{message} in JSON at position {pos} (line {line} column {column})"
        ))
    }

    /// "Unexpected non-whitespace character after JSON", whose message the runtime
    /// reports without "in JSON".
    fn after_json(&self, pos: usize) -> super::JsError {
        let (line, column) = self.line_column(pos);
        super::JsError::syntax_error(format!(
            "Unexpected non-whitespace character after JSON at position {pos} (line {line} column {column})"
        ))
    }

    fn line_column(&self, pos: usize) -> (usize, usize) {
        let mut line = 1;
        let mut line_start = 0;
        let mut i = 0;
        while i < pos {
            match self.units[i] {
                0x0A => {
                    line += 1;
                    line_start = i + 1;
                }
                0x0D => {
                    line += 1;
                    if i + 1 < self.units.len() && self.units[i + 1] == 0x0A {
                        i += 1;
                        line_start = i + 1;
                    } else {
                        line_start = i + 1;
                    }
                }
                _ => {}
            }
            i += 1;
        }
        (line, pos - line_start + 1)
    }

    /// The error for an unexpected character at a value position (or inside a
    /// keyword): its class decides the message.
    /// "Unexpected token '<unit>', <snippet> is not valid JSON". The snippet is the
    /// source itself, unescaped, in literal quotes: all of it when it is at most
    /// twenty code units long, otherwise the ten code units before and after the
    /// position, with "..." outside the quotes where the source continues.
    fn unexpected_character(&self, pos: usize) -> super::JsError {
        let unit = self.units[pos];
        match unit {
            0x22 => self.positioned("Unexpected string", pos),
            0x30..=0x39 | 0x2D => self.positioned("Unexpected number", pos),
            _ => {
                let mut units: Vec<u16> = "Unexpected token '".encode_utf16().collect();
                units.push(unit);
                units.extend("', ".encode_utf16());
                let len = self.units.len();
                let (start, end) = if len <= 20 {
                    (0, len)
                } else {
                    let start = pos.saturating_sub(10);
                    let end = (pos + 10).min(len);
                    (start, end)
                };
                if start > 0 {
                    units.extend("...".encode_utf16());
                }
                units.push(0x22);
                units.extend_from_slice(&self.units[start..end]);
                units.push(0x22);
                if end < len {
                    units.extend("...".encode_utf16());
                }
                units.extend(" is not valid JSON".encode_utf16());
                super::JsError::syntax_error(JsString::from_units(units))
            }
        }
    }

    /// "Unexpected end of JSON input", which the runtime reports without a position.
    fn end_of_input(&self) -> super::JsError {
        super::JsError::syntax_error("Unexpected end of JSON input")
    }

    fn parse_value(&mut self) -> Result<JsValue, super::JsError> {
        self.skip_whitespace();
        let unit = match self.peek() {
            Some(unit) => unit,
            None => return Err(self.end_of_input()),
        };
        match unit {
            0x22 => Ok(JsValue::Str(self.parse_string()?)),
            0x2D | 0x30..=0x39 => Ok(JsValue::Number(self.parse_number()?)),
            0x7B => self.parse_object(),
            0x5B => self.parse_array(),
            0x74 => {
                self.pos += 1; // t
                self.parse_keyword(&[0x72, 0x75, 0x65])?; // rue
                Ok(JsValue::Bool(true))
            }
            0x66 => {
                self.pos += 1; // f
                self.parse_keyword(&[0x61, 0x6C, 0x73, 0x65])?; // alse
                Ok(JsValue::Bool(false))
            }
            0x6E => {
                self.pos += 1; // n
                self.parse_keyword(&[0x75, 0x6C, 0x6C])?; // ull
                Ok(JsValue::Null)
            }
            _ => {
                let pos = self.pos;
                Err(self.unexpected_character(pos))
            }
        }
    }

    /// Matches the rest of `true`, `false` or `null` after the first character.
    fn parse_keyword(&mut self, rest: &[u16]) -> Result<(), super::JsError> {
        for &expected in rest {
            match self.peek() {
                None => return Err(self.end_of_input()),
                Some(unit) if unit == expected => self.pos += 1,
                Some(0x30..=0x39) => {
                    let pos = self.pos;
                    return Err(self.positioned("Unexpected number", pos));
                }
                Some(_) => {
                    let pos = self.pos;
                    return Err(self.unexpected_character(pos));
                }
            }
        }
        Ok(())
    }

    fn parse_number(&mut self) -> Result<f64, super::JsError> {
        let start = self.pos;
        if self.peek() == Some(0x2D) {
            self.pos += 1;
        }
        // The integer part.
        match self.peek() {
            None => return Err(self.positioned("No number after minus sign", self.pos)),
            Some(0x30) => {
                self.pos += 1;
                // A leading zero may not be followed by a digit.
                if matches!(self.peek(), Some(0x30..=0x39)) {
                    return Err(self.positioned("Unexpected number", self.pos));
                }
            }
            Some(0x31..=0x39) => {
                while matches!(self.peek(), Some(0x30..=0x39)) {
                    self.pos += 1;
                }
            }
            Some(_) => return Err(self.positioned("No number after minus sign", self.pos)),
        }
        // The fraction.
        if self.peek() == Some(0x2E) {
            self.pos += 1;
            if !matches!(self.peek(), Some(0x30..=0x39)) {
                return Err(self.positioned("Unterminated fractional number", self.pos));
            }
            while matches!(self.peek(), Some(0x30..=0x39)) {
                self.pos += 1;
            }
        }
        // The exponent.
        if matches!(self.peek(), Some(0x65 | 0x45)) {
            self.pos += 1;
            if matches!(self.peek(), Some(0x2B | 0x2D)) {
                self.pos += 1;
            }
            if !matches!(self.peek(), Some(0x30..=0x39)) {
                return Err(self.positioned("Exponent part is missing a number", self.pos));
            }
            while matches!(self.peek(), Some(0x30..=0x39)) {
                self.pos += 1;
            }
        }
        let mut text = String::new();
        for &unit in &self.units[start..self.pos] {
            text.push(unit as u8 as char);
        }
        text.parse::<f64>().map_err(|_| self.end_of_input())
    }

    fn parse_string(&mut self) -> Result<JsString, super::JsError> {
        // The opening quote.
        self.pos += 1;
        let mut units = Vec::new();
        loop {
            let unit = match self.peek() {
                Some(unit) => unit,
                None => return Err(self.positioned("Unterminated string", self.pos)),
            };
            match unit {
                0x22 => {
                    self.pos += 1;
                    return Ok(JsString::from_units(units));
                }
                0x5C => {
                    self.pos += 1;
                    let escape = match self.peek() {
                        Some(escape) => escape,
                        None => return Err(self.end_of_input()),
                    };
                    self.pos += 1;
                    match escape {
                        0x22 => units.push(0x22),
                        0x5C => units.push(0x5C),
                        0x2F => units.push(0x2F),
                        0x62 => units.push(0x08),
                        0x66 => units.push(0x0C),
                        0x6E => units.push(0x0A),
                        0x72 => units.push(0x0D),
                        0x74 => units.push(0x09),
                        0x75 => {
                            let mut value: u16 = 0;
                            for _ in 0..4 {
                                let digit = match self.peek() {
                                    Some(digit) => digit,
                                    None => {
                                        return Err(self.positioned("Bad Unicode escape", self.pos))
                                    }
                                };
                                let nibble = match digit {
                                    0x30..=0x39 => digit - 0x30,
                                    0x41..=0x46 => digit - 0x41 + 10,
                                    0x61..=0x66 => digit - 0x61 + 10,
                                    _ => {
                                        return Err(self.positioned("Bad Unicode escape", self.pos))
                                    }
                                };
                                value = value * 16 + nibble;
                                self.pos += 1;
                            }
                            units.push(value);
                        }
                        _ => {
                            return Err(self.positioned("Bad escaped character", self.pos - 1));
                        }
                    }
                }
                0x00..=0x1F => {
                    return Err(
                        self.positioned("Bad control character in string literal", self.pos)
                    );
                }
                _ => {
                    units.push(unit);
                    self.pos += 1;
                }
            }
        }
    }

    fn parse_object(&mut self) -> Result<JsValue, super::JsError> {
        // The opening brace.
        self.pos += 1;
        let mut object = JsObject::new();
        self.skip_whitespace();
        if self.at_end() {
            return Err(self.positioned("Expected property name or '}'", self.pos));
        }
        if self.peek() == Some(0x7D) {
            self.pos += 1;
            return Ok(JsValue::object(object));
        }
        let mut pairs_seen = false;
        loop {
            // A property name.
            match self.peek() {
                None => {
                    return Err(self.positioned(
                        if pairs_seen {
                            "Expected double-quoted property name"
                        } else {
                            "Expected property name or '}'"
                        },
                        self.pos,
                    ));
                }
                Some(0x22) => {}
                Some(_) => {
                    return Err(self.positioned(
                        if pairs_seen {
                            "Expected double-quoted property name"
                        } else {
                            "Expected property name or '}'"
                        },
                        self.pos,
                    ));
                }
            }
            let key = self.parse_string()?;
            // The colon.
            self.skip_whitespace();
            match self.peek() {
                None => {
                    return Err(self.positioned("Expected ':' after property name", self.pos));
                }
                Some(0x3A) => self.pos += 1,
                Some(_) => {
                    return Err(self.positioned("Expected ':' after property name", self.pos));
                }
            }
            let value = self.parse_value()?;
            object.define_key(key, value);
            // The separator or the closing brace.
            self.skip_whitespace();
            match self.peek() {
                None => {
                    return Err(
                        self.positioned("Expected ',' or '}' after property value", self.pos)
                    );
                }
                Some(0x2C) => {
                    self.pos += 1;
                    pairs_seen = true;
                    self.skip_whitespace();
                }
                Some(0x7D) => {
                    self.pos += 1;
                    return Ok(JsValue::object(object));
                }
                Some(_) => {
                    return Err(
                        self.positioned("Expected ',' or '}' after property value", self.pos)
                    );
                }
            }
        }
    }

    fn parse_array(&mut self) -> Result<JsValue, super::JsError> {
        // The opening bracket.
        self.pos += 1;
        let mut items = Vec::new();
        self.skip_whitespace();
        if self.peek() == Some(0x5D) {
            self.pos += 1;
            return Ok(JsValue::array(items));
        }
        loop {
            items.push(self.parse_value()?);
            self.skip_whitespace();
            match self.peek() {
                None => {
                    return Err(
                        self.positioned("Expected ',' or ']' after array element", self.pos)
                    );
                }
                Some(0x2C) => {
                    self.pos += 1;
                }
                Some(0x5D) => {
                    self.pos += 1;
                    return Ok(JsValue::array(items));
                }
                Some(_) => {
                    return Err(
                        self.positioned("Expected ',' or ']' after array element", self.pos)
                    );
                }
            }
        }
    }
}
