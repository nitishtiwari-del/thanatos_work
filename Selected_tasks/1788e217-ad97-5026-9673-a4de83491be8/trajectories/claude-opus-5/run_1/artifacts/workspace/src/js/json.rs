//! `JSON.parse`, with the `SyntaxError` messages of the JavaScript runtime.

use super::string::JsString;
use super::value::{Object, Value};

/// The `SyntaxError` message of a failed parse.
#[derive(Debug)]
pub struct JsonError {
    pub message: JsString,
}

/// `JSON.parse(text)`
pub fn parse(text: &JsString) -> Result<Value, JsonError> {
    let mut parser = Parser {
        source: text.units(),
        position: 0,
    };
    parser.skip_white_space();
    let value = parser.parse_value()?;
    parser.skip_white_space();
    if parser.position < parser.source.len() {
        let position = parser.position;
        return Err(parser.message_at("Unexpected non-whitespace character after JSON", position));
    }
    Ok(value)
}

struct Parser<'a> {
    source: &'a [u16],
    position: usize,
}

impl<'a> Parser<'a> {
    fn peek(&self) -> Option<u16> {
        self.source.get(self.position).copied()
    }

    fn skip_white_space(&mut self) {
        while matches!(self.peek(), Some(0x09 | 0x0a | 0x0d | 0x20)) {
            self.position += 1;
        }
    }

    /// One of the messages that carry the position of the error.
    fn at(&self, text: &str) -> JsonError {
        self.at_position(text, self.position)
    }

    fn at_position(&self, text: &str, position: usize) -> JsonError {
        self.message_at(&format!("{text} in JSON"), position)
    }

    fn message_at(&self, text: &str, position: usize) -> JsonError {
        let (line, column) = line_and_column(self.source, position);
        JsonError {
            message: JsString::from(format!(
                "{text} at position {position} (line {line} column {column})"
            )),
        }
    }

    fn unexpected_end(&self) -> JsonError {
        JsonError {
            message: JsString::from("Unexpected end of JSON input"),
        }
    }

    /// The message that quotes the source around the offending code unit.
    fn unexpected_token(&self, position: usize) -> JsonError {
        let source = JsString::from_units(self.source.to_vec());
        for literal in ["NaN", "Infinity", "undefined"] {
            if source == literal {
                return JsonError {
                    message: JsString::from(format!("\"{literal}\" is not valid JSON")),
                };
            }
        }

        let token = source.char_at(position);
        let mut message = JsString::from(format!("Unexpected token '{token}', "));
        if source.len() <= 2 * CONTEXT {
            message.push_str("\"");
            message.push_js(&source);
            message.push_str("\"");
        } else {
            let start = position.saturating_sub(CONTEXT);
            let end = (position + CONTEXT).min(source.len());
            if start > 0 {
                message.push_str("...");
            }
            message.push_str("\"");
            message.push_js(&source.slice(start, end));
            message.push_str("\"");
            if end < source.len() {
                message.push_str("...");
            }
        }
        message.push_str(" is not valid JSON");
        JsonError { message }
    }

    fn parse_value(&mut self) -> Result<Value, JsonError> {
        match self.peek() {
            None => Err(self.unexpected_end()),
            Some(0x22) => self.parse_string().map(Value::Str),
            Some(0x7b) => self.parse_object(),
            Some(0x5b) => self.parse_array(),
            Some(0x2d) | Some(0x30..=0x39) => self.parse_number(),
            Some(0x74) => self.parse_literal("true", Value::Bool(true)),
            Some(0x66) => self.parse_literal("false", Value::Bool(false)),
            Some(0x6e) => self.parse_literal("null", Value::Null),
            Some(_) => Err(self.unexpected_token(self.position)),
        }
    }

    fn parse_literal(&mut self, literal: &str, value: Value) -> Result<Value, JsonError> {
        for (offset, unit) in literal.encode_utf16().enumerate() {
            match self.source.get(self.position + offset) {
                None => return Err(self.unexpected_end()),
                Some(&found) if found == unit => continue,
                Some(_) => return Err(self.unexpected_token(self.position + offset)),
            }
        }
        self.position += literal.len();
        Ok(value)
    }

    fn parse_object(&mut self) -> Result<Value, JsonError> {
        let mut object = Object::new();
        self.position += 1;
        self.skip_white_space();
        if self.peek() == Some(0x7d) {
            self.position += 1;
            return Ok(Value::Obj(object));
        }
        let mut first = true;
        loop {
            if self.peek() != Some(0x22) {
                return Err(self.at(if first {
                    "Expected property name or '}'"
                } else {
                    "Expected double-quoted property name"
                }));
            }
            let key = self.parse_string()?;
            self.skip_white_space();
            if self.peek() != Some(0x3a) {
                return Err(self.at("Expected ':' after property name"));
            }
            self.position += 1;
            self.skip_white_space();
            let value = self.parse_value()?;
            object.set_js(key, value);
            self.skip_white_space();
            match self.peek() {
                Some(0x2c) => {
                    self.position += 1;
                    self.skip_white_space();
                    first = false;
                }
                Some(0x7d) => {
                    self.position += 1;
                    return Ok(Value::Obj(object));
                }
                _ => return Err(self.at("Expected ',' or '}' after property value")),
            }
        }
    }

    fn parse_array(&mut self) -> Result<Value, JsonError> {
        let mut items = Vec::new();
        self.position += 1;
        self.skip_white_space();
        if self.peek() == Some(0x5d) {
            self.position += 1;
            return Ok(Value::Arr(items));
        }
        loop {
            items.push(self.parse_value()?);
            self.skip_white_space();
            match self.peek() {
                Some(0x2c) => {
                    self.position += 1;
                    self.skip_white_space();
                }
                Some(0x5d) => {
                    self.position += 1;
                    return Ok(Value::Arr(items));
                }
                _ => return Err(self.at("Expected ',' or ']' after array element")),
            }
        }
    }

    fn parse_string(&mut self) -> Result<JsString, JsonError> {
        let mut out = JsString::new();
        self.position += 1;
        loop {
            let unit = match self.peek() {
                None => return Err(self.at("Unterminated string")),
                Some(unit) => unit,
            };
            match unit {
                0x22 => {
                    self.position += 1;
                    return Ok(out);
                }
                0x5c => {
                    self.position += 1;
                    let escape = match self.peek() {
                        None => return Err(self.at("Unterminated string")),
                        Some(escape) => escape,
                    };
                    let unescaped = match escape {
                        0x22 => 0x22,
                        0x5c => 0x5c,
                        0x2f => 0x2f,
                        0x62 => 0x08,
                        0x66 => 0x0c,
                        0x6e => 0x0a,
                        0x72 => 0x0d,
                        0x74 => 0x09,
                        0x75 => {
                            let mut code = 0u16;
                            for offset in 0..4 {
                                let position = self.position + 1 + offset;
                                let digit = self
                                    .source
                                    .get(position)
                                    .copied()
                                    .and_then(hex_value)
                                    .ok_or_else(|| {
                                        self.at_position("Bad Unicode escape", position)
                                    })?;
                                code = (code << 4) | digit;
                            }
                            self.position += 5;
                            out.push(code);
                            continue;
                        }
                        _ => return Err(self.at("Bad escaped character")),
                    };
                    self.position += 1;
                    out.push(unescaped);
                }
                unit if unit < 0x20 => {
                    return Err(self.at("Bad control character in string literal"))
                }
                _ => {
                    self.position += 1;
                    out.push(unit);
                }
            }
        }
    }

    fn parse_number(&mut self) -> Result<Value, JsonError> {
        let start = self.position;
        if self.peek() == Some(0x2d) {
            self.position += 1;
            if !matches!(self.peek(), Some(0x30..=0x39)) {
                return Err(self.at("No number after minus sign"));
            }
        }
        if self.peek() == Some(0x30) {
            self.position += 1;
            if matches!(self.peek(), Some(0x30..=0x39)) {
                return Err(self.at_position("Unexpected number", self.position));
            }
        } else {
            while matches!(self.peek(), Some(0x30..=0x39)) {
                self.position += 1;
            }
        }
        if self.peek() == Some(0x2e) {
            self.position += 1;
            if !matches!(self.peek(), Some(0x30..=0x39)) {
                return Err(self.at("Unterminated fractional number"));
            }
            while matches!(self.peek(), Some(0x30..=0x39)) {
                self.position += 1;
            }
        }
        if matches!(self.peek(), Some(0x45 | 0x65)) {
            self.position += 1;
            if matches!(self.peek(), Some(0x2b | 0x2d)) {
                self.position += 1;
            }
            if !matches!(self.peek(), Some(0x30..=0x39)) {
                return Err(self.at("Exponent part is missing a number"));
            }
            while matches!(self.peek(), Some(0x30..=0x39)) {
                self.position += 1;
            }
        }
        let literal: String = self.source[start..self.position]
            .iter()
            .map(|&unit| unit as u8 as char)
            .collect();
        Ok(Value::Num(literal.parse::<f64>().unwrap_or(f64::NAN)))
    }
}

/// How many code units of context the "unexpected token" message quotes.
const CONTEXT: usize = 10;

fn hex_value(unit: u16) -> Option<u16> {
    match unit {
        0x30..=0x39 => Some(unit - 0x30),
        0x41..=0x46 => Some(unit - 0x41 + 10),
        0x61..=0x66 => Some(unit - 0x61 + 10),
        _ => None,
    }
}

/// The one based line and column of a position, counting line terminators as the
/// runtime does when it reports a position in a source text.
fn line_and_column(source: &[u16], position: usize) -> (usize, usize) {
    let mut line = 1;
    let mut line_start = 0;
    let mut index = 0;
    while index < position {
        match source[index] {
            0x0d => {
                if source.get(index + 1) == Some(&0x0a) {
                    index += 1;
                }
                line += 1;
                line_start = index + 1;
            }
            0x0a | 0x2028 | 0x2029 => {
                line += 1;
                line_start = index + 1;
            }
            _ => {}
        }
        index += 1;
    }
    (line, position.saturating_sub(line_start) + 1)
}

#[cfg(test)]
mod tests {
    use super::parse;
    use crate::js::string::JsString;

    fn error(text: &str) -> String {
        parse(&JsString::from(text))
            .expect_err("the text is not valid JSON")
            .message
            .to_utf8()
    }

    #[test]
    fn reports_the_runtime_messages() {
        assert_eq!(error(""), "Unexpected end of JSON input");
        assert_eq!(
            error("abc"),
            "Unexpected token 'a', \"abc\" is not valid JSON"
        );
        assert_eq!(error("NaN"), "\"NaN\" is not valid JSON");
        assert_eq!(
            error("NaN "),
            "Unexpected token 'N', \"NaN \" is not valid JSON"
        );
        assert_eq!(
            error("{"),
            "Expected property name or '}' in JSON at position 1 (line 1 column 2)"
        );
        assert_eq!(
            error("{\"a\""),
            "Expected ':' after property name in JSON at position 4 (line 1 column 5)"
        );
        assert_eq!(
            error("{\"a\":1,}"),
            "Expected double-quoted property name in JSON at position 7 (line 1 column 8)"
        );
        assert_eq!(
            error("[1 2]"),
            "Expected ',' or ']' after array element in JSON at position 3 (line 1 column 4)"
        );
        assert_eq!(
            error("1 2"),
            "Unexpected non-whitespace character after JSON at position 2 (line 1 column 3)"
        );
        assert_eq!(
            error("\t\n{"),
            "Expected property name or '}' in JSON at position 3 (line 2 column 2)"
        );
        assert_eq!(
            error("\r\n{"),
            "Expected property name or '}' in JSON at position 3 (line 2 column 2)"
        );
        assert_eq!(
            error("[\"aaaaaaaaaaaaaaaa\",]"),
            "Unexpected token ']', ...\"aaaaaaaa\",]\" is not valid JSON"
        );
        assert_eq!(
            error("abcdefghijklmnopqrstu"),
            "Unexpected token 'a', \"abcdefghij\"... is not valid JSON"
        );
        assert_eq!(
            error("\"\\u12\""),
            "Bad Unicode escape in JSON at position 5 (line 1 column 6)"
        );
        assert_eq!(
            error("1."),
            "Unterminated fractional number in JSON at position 2 (line 1 column 3)"
        );
        assert_eq!(
            error("01"),
            "Unexpected number in JSON at position 1 (line 1 column 2)"
        );
    }

    #[test]
    fn parses_values() {
        let value = parse(&JsString::from("{\"a\":[1,true,null,\"x\"],\"a\":2}")).unwrap();
        assert_eq!(value.stringify().unwrap().to_utf8(), "{\"a\":2}");
        let value = parse(&JsString::from("\"\\ud800\\u0041\"")).unwrap();
        assert_eq!(value.stringify().unwrap().to_utf8(), "\"\\ud800A\"");
    }
}
