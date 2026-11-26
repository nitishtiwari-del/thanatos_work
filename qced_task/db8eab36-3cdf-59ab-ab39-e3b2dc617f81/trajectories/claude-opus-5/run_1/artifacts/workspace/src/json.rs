//! A JSON reader for the `--extension_configs` file.
//!
//! The original falls back to `json.load` because the installed distribution
//! has no YAML library, so only JSON needs to be understood. Parse failures
//! carry no detail: the original replaces the message of the exception it
//! re-raises with the name of the configuration file.

use std::collections::HashMap;

/// A JSON value.
#[derive(Clone, Debug, PartialEq)]
pub enum Json {
    Null,
    Bool(bool),
    Int(i64),
    Float(f64),
    Str(String),
    Array(Vec<Json>),
    Object(Vec<(String, Json)>),
}

impl Json {
    /// Name Python would use for this value's type in an error message.
    pub fn type_name(&self) -> &'static str {
        match self {
            Json::Null => "NoneType",
            Json::Bool(_) => "bool",
            Json::Int(_) => "int",
            Json::Float(_) => "float",
            Json::Str(_) => "str",
            Json::Array(_) => "list",
            Json::Object(_) => "dict",
        }
    }

    /// The value rendered the way `str()` would render the Python object.
    pub fn to_python_str(&self) -> String {
        match self {
            Json::Null => "None".to_string(),
            Json::Bool(true) => "True".to_string(),
            Json::Bool(false) => "False".to_string(),
            Json::Int(i) => i.to_string(),
            Json::Float(f) => format_float(*f),
            Json::Str(s) => s.clone(),
            Json::Array(_) | Json::Object(_) => self.to_python_repr(),
        }
    }

    /// The value rendered the way `repr()` would render the Python object.
    pub fn to_python_repr(&self) -> String {
        match self {
            Json::Str(s) => format!("'{}'", s.replace('\\', "\\\\").replace('\'', "\\'")),
            Json::Array(items) => format!(
                "[{}]",
                items
                    .iter()
                    .map(Json::to_python_repr)
                    .collect::<Vec<String>>()
                    .join(", ")
            ),
            Json::Object(items) => format!(
                "{{{}}}",
                items
                    .iter()
                    .map(|(k, v)| format!(
                        "{}: {}",
                        Json::Str(k.clone()).to_python_repr(),
                        v.to_python_repr()
                    ))
                    .collect::<Vec<String>>()
                    .join(", ")
            ),
            other => other.to_python_str(),
        }
    }

    /// The object's entries when it is a mapping.
    pub fn as_object(&self) -> Option<&Vec<(String, Json)>> {
        match self {
            Json::Object(items) => Some(items),
            _ => None,
        }
    }

    /// The mapping as a hash map, keeping the last value for repeated keys.
    pub fn to_map(&self) -> Option<HashMap<String, Json>> {
        self.as_object()
            .map(|items| items.iter().cloned().collect())
    }
}

/// Render a float the way Python's `repr` does for the common cases.
fn format_float(f: f64) -> String {
    if f == f.trunc() && f.abs() < 1e16 {
        format!("{f:.1}")
    } else {
        let mut s = format!("{f}");
        if !s.contains('.') && !s.contains('e') {
            s.push_str(".0");
        }
        s
    }
}

/// A JSON document which could not be parsed.
///
/// The original replaces the message of whatever its parser raised with the
/// name of the configuration file, so no detail is needed.
#[derive(Copy, Clone, Debug, PartialEq, Eq)]
pub struct ParseError;

/// Parse a JSON document.
pub fn parse(text: &str) -> Result<Json, ParseError> {
    let chars: Vec<char> = text.chars().collect();
    let mut p = Parser { chars, pos: 0 };
    p.skip_ws();
    let value = p.value()?;
    p.skip_ws();
    if p.pos != p.chars.len() {
        return Err(ParseError);
    }
    Ok(value)
}

struct Parser {
    chars: Vec<char>,
    pos: usize,
}

impl Parser {
    fn peek(&self) -> Option<char> {
        self.chars.get(self.pos).copied()
    }

    fn skip_ws(&mut self) {
        while matches!(self.peek(), Some(' ' | '\t' | '\n' | '\r')) {
            self.pos += 1;
        }
    }

    fn expect(&mut self, c: char) -> Result<(), ParseError> {
        if self.peek() == Some(c) {
            self.pos += 1;
            Ok(())
        } else {
            Err(ParseError)
        }
    }

    fn literal(&mut self, word: &str) -> Result<(), ParseError> {
        for c in word.chars() {
            self.expect(c)?;
        }
        Ok(())
    }

    fn value(&mut self) -> Result<Json, ParseError> {
        match self.peek().ok_or(ParseError)? {
            '{' => self.object(),
            '[' => self.array(),
            '"' => Ok(Json::Str(self.string()?)),
            't' => {
                self.literal("true")?;
                Ok(Json::Bool(true))
            }
            'f' => {
                self.literal("false")?;
                Ok(Json::Bool(false))
            }
            'n' => {
                self.literal("null")?;
                Ok(Json::Null)
            }
            'N' => {
                self.literal("NaN")?;
                Ok(Json::Float(f64::NAN))
            }
            'I' => {
                self.literal("Infinity")?;
                Ok(Json::Float(f64::INFINITY))
            }
            _ => self.number(),
        }
    }

    fn object(&mut self) -> Result<Json, ParseError> {
        self.expect('{')?;
        let mut items = Vec::new();
        self.skip_ws();
        if self.peek() == Some('}') {
            self.pos += 1;
            return Ok(Json::Object(items));
        }
        loop {
            self.skip_ws();
            let key = self.string()?;
            self.skip_ws();
            self.expect(':')?;
            self.skip_ws();
            let value = self.value()?;
            items.retain(|(k, _): &(String, Json)| *k != key);
            items.push((key, value));
            self.skip_ws();
            match self.peek() {
                Some(',') => self.pos += 1,
                Some('}') => {
                    self.pos += 1;
                    return Ok(Json::Object(items));
                }
                _ => return Err(ParseError),
            }
        }
    }

    fn array(&mut self) -> Result<Json, ParseError> {
        self.expect('[')?;
        let mut items = Vec::new();
        self.skip_ws();
        if self.peek() == Some(']') {
            self.pos += 1;
            return Ok(Json::Array(items));
        }
        loop {
            self.skip_ws();
            items.push(self.value()?);
            self.skip_ws();
            match self.peek() {
                Some(',') => self.pos += 1,
                Some(']') => {
                    self.pos += 1;
                    return Ok(Json::Array(items));
                }
                _ => return Err(ParseError),
            }
        }
    }

    fn string(&mut self) -> Result<String, ParseError> {
        self.expect('"')?;
        let mut out = String::new();
        loop {
            let c = self.peek().ok_or(ParseError)?;
            self.pos += 1;
            match c {
                '"' => return Ok(out),
                '\\' => {
                    let e = self.peek().ok_or(ParseError)?;
                    self.pos += 1;
                    match e {
                        '"' => out.push('"'),
                        '\\' => out.push('\\'),
                        '/' => out.push('/'),
                        'b' => out.push('\u{8}'),
                        'f' => out.push('\u{c}'),
                        'n' => out.push('\n'),
                        'r' => out.push('\r'),
                        't' => out.push('\t'),
                        'u' => out.push(self.unicode_escape()?),
                        _ => return Err(ParseError),
                    }
                }
                c if (c as u32) < 0x20 => return Err(ParseError),
                c => out.push(c),
            }
        }
    }

    fn hex4(&mut self) -> Result<u32, ParseError> {
        let mut value = 0u32;
        for _ in 0..4 {
            let c = self.peek().ok_or(ParseError)?;
            self.pos += 1;
            value = value * 16 + c.to_digit(16).ok_or(ParseError)?;
        }
        Ok(value)
    }

    fn unicode_escape(&mut self) -> Result<char, ParseError> {
        let first = self.hex4()?;
        if (0xd800..0xdc00).contains(&first)
            && self.peek() == Some('\\')
            && self.chars.get(self.pos + 1) == Some(&'u')
        {
            let save = self.pos;
            self.pos += 2;
            let second = self.hex4()?;
            if (0xdc00..0xe000).contains(&second) {
                let cp = 0x10000 + ((first - 0xd800) << 10) + (second - 0xdc00);
                return char::from_u32(cp).ok_or(ParseError);
            }
            self.pos = save;
        }
        // Python's decoder keeps lone surrogates; they cannot be represented as
        // a Rust `char`, so the replacement character stands in for them.
        Ok(char::from_u32(first).unwrap_or('\u{fffd}'))
    }

    fn number(&mut self) -> Result<Json, ParseError> {
        let start = self.pos;
        if self.peek() == Some('-') {
            self.pos += 1;
            if self.peek() == Some('I') {
                self.literal("Infinity")?;
                return Ok(Json::Float(f64::NEG_INFINITY));
            }
        }
        let mut is_float = false;
        while let Some(c) = self.peek() {
            match c {
                '0'..='9' => self.pos += 1,
                '.' | 'e' | 'E' | '+' | '-' => {
                    is_float = true;
                    self.pos += 1;
                }
                _ => break,
            }
        }
        if self.pos == start {
            return Err(ParseError);
        }
        let text: String = self.chars[start..self.pos].iter().collect();
        if is_float {
            text.parse::<f64>().map(Json::Float).map_err(|_| ParseError)
        } else {
            text.parse::<i64>().map(Json::Int).map_err(|_| ParseError)
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn parses_nested_values() {
        let v = parse(r#"{"a": {"b": [1, 2.5, true, null, "x"]}}"#).unwrap();
        let outer = v.as_object().unwrap();
        assert_eq!(outer.len(), 1);
        let inner = outer[0].1.as_object().unwrap();
        assert_eq!(
            inner[0].1,
            Json::Array(vec![
                Json::Int(1),
                Json::Float(2.5),
                Json::Bool(true),
                Json::Null,
                Json::Str("x".to_string())
            ])
        );
    }

    #[test]
    fn rejects_trailing_content() {
        assert!(parse("{}x").is_err());
        assert!(parse("{").is_err());
    }

    #[test]
    fn decodes_escapes() {
        assert_eq!(
            parse(r#""a\u00e9\n\ud83d\ude00""#).unwrap(),
            Json::Str("aé\n😀".to_string())
        );
    }
}
