//! A JSON reader for the `--extension_configs` option.
//!
//! The original falls back to `json.load` when no YAML library is installed,
//! which is the case for the original as installed here.

use std::fmt;

/// A parsed JSON value. Object keys keep their insertion order, matching the
/// `dict` that Python's `json` produces.
#[derive(Clone, Debug, PartialEq, Default)]
pub enum Json {
    #[default]
    Null,
    Bool(bool),
    Int(i64),
    Float(f64),
    Str(String),
    Array(Vec<Json>),
    Object(Vec<(String, Json)>),
}

impl Json {
    /// The Python type name of the value, used in error messages.
    pub fn type_name(&self) -> &'static str {
        match self {
            Json::Null => "NoneType",
            Json::Bool(_) => "bool",
            Json::Int(_) | Json::Float(_) => "int",
            Json::Str(_) => "str",
            Json::Array(_) => "list",
            Json::Object(_) => "dict",
        }
    }

    pub fn as_object(&self) -> Option<&Vec<(String, Json)>> {
        match self {
            Json::Object(o) => Some(o),
            _ => None,
        }
    }

    pub fn as_str(&self) -> Option<&str> {
        match self {
            Json::Str(s) => Some(s),
            _ => None,
        }
    }

    pub fn as_bool(&self) -> Option<bool> {
        match self {
            Json::Bool(b) => Some(*b),
            _ => None,
        }
    }
}

impl fmt::Display for Json {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self {
            Json::Null => write!(f, "None"),
            Json::Bool(b) => write!(f, "{b}"),
            Json::Int(i) => write!(f, "{i}"),
            Json::Float(x) => write!(f, "{x}"),
            Json::Str(s) => write!(f, "{s:?}"),
            Json::Array(items) => {
                write!(f, "[")?;
                for (i, item) in items.iter().enumerate() {
                    if i > 0 {
                        write!(f, ", ")?;
                    }
                    write!(f, "{item}")?;
                }
                write!(f, "]")
            }
            Json::Object(items) => {
                write!(f, "{{")?;
                for (i, (k, v)) in items.iter().enumerate() {
                    if i > 0 {
                        write!(f, ", ")?;
                    }
                    write!(f, "{k:?}: {v}")?;
                }
                write!(f, "}}")
            }
        }
    }
}

/// The reason a JSON document could not be parsed, with the message Python's
/// `json` would report.
#[derive(Debug)]
pub struct JsonError {
    pub message: String,
}

pub fn load(text: &str) -> Result<Json, JsonError> {
    let mut parser = Parser {
        chars: text.chars().collect(),
        pos: 0,
    };
    let value = parser.parse_value()?;
    parser.skip_whitespace();
    if parser.pos < parser.chars.len() {
        return Err(parser.error("Extra data"));
    }
    Ok(value)
}

struct Parser {
    chars: Vec<char>,
    pos: usize,
}

impl Parser {
    fn error(&self, message: &str) -> JsonError {
        JsonError {
            message: format!("Failed parsing extension config file: {message}"),
        }
    }

    fn skip_whitespace(&mut self) {
        while let Some(c) = self.chars.get(self.pos) {
            if matches!(c, ' ' | '\t' | '\n' | '\r') {
                self.pos += 1;
            } else {
                break;
            }
        }
    }

    fn peek(&self) -> Option<char> {
        self.chars.get(self.pos).copied()
    }

    fn parse_value(&mut self) -> Result<Json, JsonError> {
        self.skip_whitespace();
        match self.peek() {
            None => Err(self.error("Expecting value")),
            Some('n') => self.parse_word("null", Json::Null),
            Some('t') => self.parse_word("true", Json::Bool(true)),
            Some('f') => self.parse_word("false", Json::Bool(false)),
            Some('"') => self.parse_string().map(Json::Str),
            Some('[') => self.parse_array(),
            Some('{') => self.parse_object(),
            Some(_) => self.parse_number(),
        }
    }

    fn parse_word(&mut self, word: &str, value: Json) -> Result<Json, JsonError> {
        let rest: String = self.chars[self.pos..].iter().take(word.len()).collect();
        if rest == word {
            self.pos += word.len();
            Ok(value)
        } else {
            Err(self.error("Expecting value"))
        }
    }

    fn parse_string(&mut self) -> Result<String, JsonError> {
        // Consume the opening quote.
        self.pos += 1;
        let mut out = String::new();
        loop {
            match self.chars.get(self.pos).copied() {
                None => return Err(self.error("Unterminated string starting at")),
                Some('"') => {
                    self.pos += 1;
                    return Ok(out);
                }
                Some('\\') => {
                    self.pos += 1;
                    match self.chars.get(self.pos).copied() {
                        Some('"') => out.push('"'),
                        Some('\\') => out.push('\\'),
                        Some('/') => out.push('/'),
                        Some('b') => out.push('\u{8}'),
                        Some('f') => out.push('\u{c}'),
                        Some('n') => out.push('\n'),
                        Some('r') => out.push('\r'),
                        Some('t') => out.push('\t'),
                        Some('u') => {
                            let hex: String = self
                                .chars
                                .iter()
                                .skip(self.pos + 1)
                                .take(4)
                                .collect();
                            let code = u32::from_str_radix(&hex, 16)
                                .map_err(|_| self.error("Invalid \\uXXXX escape"))?;
                            self.pos += 4;
                            if (0xD800..0xDC00).contains(&code) {
                                // A surrogate pair: `\uD8xx\uDCxx`.
                                let rest: String = self
                                    .chars
                                    .iter()
                                    .skip(self.pos + 1)
                                    .take(6)
                                    .collect();
                                if rest.starts_with("\\u") {
                                    let low_hex: String =
                                        rest.chars().skip(2).take(4).collect();
                                    if let Ok(low) = u32::from_str_radix(&low_hex, 16) {
                                        if (0xDC00..0xE000).contains(&low) {
                                            let combined = 0x10000
                                                + ((code - 0xD800) << 10)
                                                + (low - 0xDC00);
                                            out.push(
                                                char::from_u32(combined).unwrap_or('\u{fffd}'),
                                            );
                                            self.pos += 6;
                                            self.pos += 1;
                                            continue;
                                        }
                                    }
                                }
                                out.push('\u{fffd}');
                            } else {
                                out.push(char::from_u32(code).unwrap_or('\u{fffd}'));
                            }
                        }
                        _ => return Err(self.error("Invalid \\escape")),
                    }
                    self.pos += 1;
                }
                Some(c) if (c as u32) < 0x20 => {
                    return Err(self.error("Invalid control character"))
                }
                Some(c) => {
                    out.push(c);
                    self.pos += 1;
                }
            }
        }
    }

    fn parse_array(&mut self) -> Result<Json, JsonError> {
        self.pos += 1;
        let mut items = Vec::new();
        self.skip_whitespace();
        if self.peek() == Some(']') {
            self.pos += 1;
            return Ok(Json::Array(items));
        }
        loop {
            let value = self.parse_value()?;
            items.push(value);
            self.skip_whitespace();
            match self.peek() {
                Some(',') => {
                    self.pos += 1;
                }
                Some(']') => {
                    self.pos += 1;
                    return Ok(Json::Array(items));
                }
                _ => return Err(self.error("Expecting ',' delimiter")),
            }
        }
    }

    fn parse_object(&mut self) -> Result<Json, JsonError> {
        self.pos += 1;
        let mut items: Vec<(String, Json)> = Vec::new();
        self.skip_whitespace();
        if self.peek() == Some('}') {
            self.pos += 1;
            return Ok(Json::Object(items));
        }
        loop {
            self.skip_whitespace();
            if self.peek() != Some('"') {
                return Err(self.error("Expecting property name enclosed in double quotes"));
            }
            let key = self.parse_string()?;
            self.skip_whitespace();
            if self.peek() != Some(':') {
                return Err(self.error("Expecting ':' delimiter"));
            }
            self.pos += 1;
            let value = self.parse_value()?;
            // Python's `dict` keeps the last value for a duplicate key, in
            // the position of the first occurrence.
            if let Some(existing) = items.iter_mut().find(|(k, _)| *k == key) {
                existing.1 = value;
            } else {
                items.push((key, value));
            }
            self.skip_whitespace();
            match self.peek() {
                Some(',') => {
                    self.pos += 1;
                }
                Some('}') => {
                    self.pos += 1;
                    return Ok(Json::Object(items));
                }
                _ => return Err(self.error("Expecting ',' delimiter")),
            }
        }
    }

    fn parse_number(&mut self) -> Result<Json, JsonError> {
        let start = self.pos;
        if self.peek() == Some('-') {
            self.pos += 1;
        }
        while let Some(c) = self.peek() {
            if c.is_ascii_digit() || c == '.' || c == 'e' || c == 'E' || c == '+' || c == '-' {
                self.pos += 1;
            } else {
                break;
            }
        }
        let text: String = self.chars[start..self.pos].iter().collect();
        if !text.chars().any(|c| c == '.' || c == 'e' || c == 'E') {
            if let Ok(int) = text.parse::<i64>() {
                return Ok(Json::Int(int));
            }
        }
        text.parse::<f64>()
            .map(Json::Float)
            .map_err(|_| self.error("Expecting value"))
    }
}
