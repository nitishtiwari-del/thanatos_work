/*
Copyright 2017 Google Inc. All rights reserved.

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

//! Parsing of JSON documents, as used by `std.parseJson`.
//!
//! The data model is the one of the original implementation: every number is
//! a double and the last of a set of duplicated keys wins.

use std::collections::BTreeMap;

use crate::gofmt::quote_rune_to_ascii;
use crate::interpreter::Json;

/// Parses a JSON document.
pub fn parse(input: &str) -> Result<Json, String> {
    let mut parser = Parser {
        input: input.as_bytes(),
        pos: 0,
    };
    parser.skip_whitespace();
    if parser.pos == parser.input.len() {
        return Err("unexpected end of JSON input".to_string());
    }
    let value = parser.parse_value()?;
    parser.skip_whitespace();
    if parser.pos != parser.input.len() {
        return Err(format!(
            "invalid character {} after top-level value",
            parser.quote_at(parser.pos)
        ));
    }
    Ok(value)
}

struct Parser<'a> {
    input: &'a [u8],
    pos: usize,
}

impl<'a> Parser<'a> {
    fn skip_whitespace(&mut self) {
        while let Some(c) = self.input.get(self.pos) {
            match c {
                b' ' | b'\t' | b'\n' | b'\r' => self.pos += 1,
                _ => break,
            }
        }
    }

    fn peek(&self) -> Option<u8> {
        self.input.get(self.pos).copied()
    }

    /// Quotes the character at the given byte position for error messages.
    fn quote_at(&self, pos: usize) -> String {
        let rest = String::from_utf8_lossy(&self.input[pos..]).into_owned();
        quote_rune_to_ascii(rest.chars().next())
    }

    fn unexpected(&self) -> String {
        if self.pos >= self.input.len() {
            return "unexpected end of JSON input".to_string();
        }
        format!(
            "invalid character {} looking for beginning of value",
            self.quote_at(self.pos)
        )
    }

    fn expect(&mut self, c: u8, what: &str) -> Result<(), String> {
        if self.peek() == Some(c) {
            self.pos += 1;
            return Ok(());
        }
        if self.pos >= self.input.len() {
            return Err("unexpected end of JSON input".to_string());
        }
        Err(format!(
            "invalid character {} {}",
            self.quote_at(self.pos),
            what
        ))
    }

    fn literal(&mut self, word: &str, value: Json) -> Result<Json, String> {
        for (i, expected) in word.bytes().enumerate() {
            match self.input.get(self.pos + i) {
                None => return Err("unexpected end of JSON input".to_string()),
                Some(c) if *c == expected => {}
                Some(_) => {
                    return Err(format!(
                        "invalid character {} in literal {} (expecting {})",
                        self.quote_at(self.pos + i),
                        word,
                        quote_rune_to_ascii(Some(expected as char))
                    ))
                }
            }
        }
        self.pos += word.len();
        Ok(value)
    }

    fn parse_value(&mut self) -> Result<Json, String> {
        match self.peek() {
            None => Err("unexpected end of JSON input".to_string()),
            Some(b'n') => self.literal("null", Json::Null),
            Some(b't') => self.literal("true", Json::Bool(true)),
            Some(b'f') => self.literal("false", Json::Bool(false)),
            Some(b'"') => {
                let s = self.parse_string()?;
                Ok(Json::String(s))
            }
            Some(b'[') => self.parse_array(),
            Some(b'{') => self.parse_object(),
            Some(c) if c == b'-' || c.is_ascii_digit() => self.parse_number(),
            Some(_) => Err(self.unexpected()),
        }
    }

    fn parse_array(&mut self) -> Result<Json, String> {
        self.pos += 1; // '['
        let mut elements = Vec::new();
        self.skip_whitespace();
        if self.peek() == Some(b']') {
            self.pos += 1;
            return Ok(Json::Array(elements));
        }
        loop {
            self.skip_whitespace();
            elements.push(self.parse_value()?);
            self.skip_whitespace();
            match self.peek() {
                Some(b',') => self.pos += 1,
                Some(b']') => {
                    self.pos += 1;
                    return Ok(Json::Array(elements));
                }
                _ => {
                    return Err(self
                        .expect(b']', "after array element")
                        .expect_err("the next character is not a delimiter"))
                }
            }
        }
    }

    fn parse_object(&mut self) -> Result<Json, String> {
        self.pos += 1; // '{'
        let mut fields = BTreeMap::new();
        self.skip_whitespace();
        if self.peek() == Some(b'}') {
            self.pos += 1;
            return Ok(Json::Object(fields));
        }
        loop {
            self.skip_whitespace();
            if self.peek() != Some(b'"') {
                return Err(match self.pos >= self.input.len() {
                    true => "unexpected end of JSON input".to_string(),
                    false => format!(
                        "invalid character {} looking for beginning of object key string",
                        self.quote_at(self.pos)
                    ),
                });
            }
            let key = self.parse_string()?;
            self.skip_whitespace();
            self.expect(b':', "after object key")?;
            self.skip_whitespace();
            let value = self.parse_value()?;
            // The last of a set of duplicated keys wins.
            fields.insert(key, value);
            self.skip_whitespace();
            match self.peek() {
                Some(b',') => self.pos += 1,
                Some(b'}') => {
                    self.pos += 1;
                    return Ok(Json::Object(fields));
                }
                _ => {
                    return Err(self
                        .expect(b'}', "after object key:value pair")
                        .expect_err("the next character is not a delimiter"))
                }
            }
        }
    }

    fn parse_number(&mut self) -> Result<Json, String> {
        let start = self.pos;
        if self.peek() == Some(b'-') {
            self.pos += 1;
        }
        match self.peek() {
            Some(b'0') => self.pos += 1,
            Some(c) if c.is_ascii_digit() => {
                while matches!(self.peek(), Some(c) if c.is_ascii_digit()) {
                    self.pos += 1;
                }
            }
            _ => return Err(self.unexpected()),
        }
        if self.peek() == Some(b'.') {
            self.pos += 1;
            if !matches!(self.peek(), Some(c) if c.is_ascii_digit()) {
                return Err(self.number_error(start));
            }
            while matches!(self.peek(), Some(c) if c.is_ascii_digit()) {
                self.pos += 1;
            }
        }
        if matches!(self.peek(), Some(b'e') | Some(b'E')) {
            self.pos += 1;
            if matches!(self.peek(), Some(b'+') | Some(b'-')) {
                self.pos += 1;
            }
            if !matches!(self.peek(), Some(c) if c.is_ascii_digit()) {
                return Err(self.number_error(start));
            }
            while matches!(self.peek(), Some(c) if c.is_ascii_digit()) {
                self.pos += 1;
            }
        }
        let text = std::str::from_utf8(&self.input[start..self.pos])
            .expect("the number consists of ASCII characters");
        match text.parse::<f64>() {
            Ok(value) => Ok(Json::Number(value)),
            Err(_) => Err(format!("invalid number literal {}", text)),
        }
    }

    fn number_error(&self, start: usize) -> String {
        if self.pos >= self.input.len() {
            return "unexpected end of JSON input".to_string();
        }
        format!(
            "invalid character {} in numeric literal (starting at offset {})",
            self.quote_at(self.pos),
            start
        )
    }

    fn parse_string(&mut self) -> Result<String, String> {
        self.pos += 1; // '"'
        let mut out = String::new();
        loop {
            let c = match self.peek() {
                None => return Err("unexpected end of JSON input".to_string()),
                Some(c) => c,
            };
            match c {
                b'"' => {
                    self.pos += 1;
                    return Ok(out);
                }
                b'\\' => {
                    self.pos += 1;
                    let escape = match self.peek() {
                        None => return Err("unexpected end of JSON input".to_string()),
                        Some(escape) => escape,
                    };
                    self.pos += 1;
                    match escape {
                        b'"' => out.push('"'),
                        b'\\' => out.push('\\'),
                        b'/' => out.push('/'),
                        b'b' => out.push('\u{8}'),
                        b'f' => out.push('\u{c}'),
                        b'n' => out.push('\n'),
                        b'r' => out.push('\r'),
                        b't' => out.push('\t'),
                        b'u' => {
                            let code = self.parse_hex4()?;
                            let code = if (0xd800..0xdc00).contains(&code) {
                                // A high surrogate, which may be followed by a
                                // low one.
                                match self.parse_low_surrogate() {
                                    Some(low) => (code - 0xd800) * 0x400 + (low - 0xdc00) + 0x10000,
                                    None => 0xfffd,
                                }
                            } else if (0xdc00..0xe000).contains(&code) {
                                0xfffd
                            } else {
                                code
                            };
                            out.push(char::from_u32(code).unwrap_or('\u{fffd}'));
                        }
                        _ => {
                            return Err(format!(
                                "invalid character {} in string escape code",
                                quote_rune_to_ascii(Some(escape as char))
                            ))
                        }
                    }
                }
                c if c < 0x20 => {
                    return Err(format!(
                        "invalid character {} in string literal",
                        quote_rune_to_ascii(Some(c as char))
                    ))
                }
                _ => {
                    let rest = String::from_utf8_lossy(&self.input[self.pos..]).into_owned();
                    let c = rest.chars().next().expect("the input is not empty");
                    self.pos += c.len_utf8();
                    out.push(c);
                }
            }
        }
    }

    fn parse_hex4(&mut self) -> Result<u32, String> {
        if self.pos + 4 > self.input.len() {
            return Err("unexpected end of JSON input".to_string());
        }
        let digits = &self.input[self.pos..self.pos + 4];
        if !digits.iter().all(u8::is_ascii_hexdigit) {
            return Err("invalid character in \\u hexadecimal character escape".to_string());
        }
        self.pos += 4;
        let text = std::str::from_utf8(digits).expect("hexadecimal digits are ASCII");
        Ok(u32::from_str_radix(text, 16).expect("four hexadecimal digits fit in a u32"))
    }

    /// Consumes a `\uXXXX` low surrogate if there is one.
    fn parse_low_surrogate(&mut self) -> Option<u32> {
        if !self.input[self.pos..].starts_with(b"\\u") {
            return None;
        }
        let saved = self.pos;
        self.pos += 2;
        match self.parse_hex4() {
            Ok(code) if (0xdc00..0xe000).contains(&code) => Some(code),
            _ => {
                self.pos = saved;
                None
            }
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn parse_ok(input: &str) -> Json {
        parse(input).expect("parsing succeeds")
    }

    #[test]
    fn parses_values() {
        assert!(matches!(parse_ok("null"), Json::Null));
        assert!(matches!(parse_ok(" true "), Json::Bool(true)));
        assert!(matches!(parse_ok("1.5"), Json::Number(n) if n == 1.5));
        assert!(matches!(parse_ok("-2e3"), Json::Number(n) if n == -2000.0));
        assert!(matches!(parse_ok(r#""a\nb""#), Json::String(s) if s == "a\nb"));
        assert!(matches!(parse_ok(r#""\ud83d\ude00""#), Json::String(s) if s == "😀"));
        match parse_ok(r#"{"a": [1, 2], "a": 3}"#) {
            Json::Object(fields) => {
                assert_eq!(fields.len(), 1);
                assert!(matches!(fields["a"], Json::Number(n) if n == 3.0));
            }
            _ => panic!("expected an object"),
        }
    }

    #[test]
    fn parses_floats_exactly() {
        // The shortest representation of the nearest double to 1.1e-101.
        match parse_ok("1.1e-101") {
            Json::Number(n) => assert_eq!(n, 1.1e-101),
            _ => panic!("expected a number"),
        }
    }

    #[test]
    fn rejects_bad_documents() {
        assert!(parse("").is_err());
        assert!(parse("[1,]").is_err());
        assert!(parse("{\"a\" 1}").is_err());
        assert!(parse("1 2").is_err());
        assert!(parse("01").is_err());
        assert!(parse("\"a").is_err());
    }
}
