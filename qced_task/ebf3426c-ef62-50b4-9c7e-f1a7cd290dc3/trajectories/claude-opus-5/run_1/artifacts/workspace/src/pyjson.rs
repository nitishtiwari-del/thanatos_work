//! A JSON parser that accepts exactly what Python's `json` module accepts and
//! reports the same `JSONDecodeError` messages.

use indexmap::IndexMap;

use crate::db::value::PyValue;

pub struct JsonError {
    pub message: String,
    pub pos: usize,
}

impl JsonError {
    /// The `str()` of a Python `JSONDecodeError`.
    pub fn render(&self, doc: &[char]) -> String {
        let (line, col) = line_col(doc, self.pos);
        format!(
            "{}: line {} column {} (char {})",
            self.message, line, col, self.pos
        )
    }
}

fn line_col(doc: &[char], pos: usize) -> (usize, usize) {
    let upto = &doc[..pos.min(doc.len())];
    let lineno = upto.iter().filter(|c| **c == '\n').count() + 1;
    let last_newline = upto.iter().rposition(|c| *c == '\n');
    let colno = match last_newline {
        Some(idx) => pos - idx,
        None => pos + 1,
    };
    (lineno, colno)
}

struct Parser<'a> {
    doc: &'a [char],
    pos: usize,
}

impl<'a> Parser<'a> {
    fn err(&self, message: &str, pos: usize) -> JsonError {
        JsonError {
            message: message.to_string(),
            pos,
        }
    }

    fn skip_ws(&mut self) {
        while self.pos < self.doc.len() {
            match self.doc[self.pos] {
                ' ' | '\t' | '\n' | '\r' => self.pos += 1,
                _ => break,
            }
        }
    }

    fn peek(&self) -> Option<char> {
        self.doc.get(self.pos).copied()
    }

    fn starts_with(&self, word: &str) -> bool {
        let chars: Vec<char> = word.chars().collect();
        self.doc.len() >= self.pos + chars.len()
            && self.doc[self.pos..self.pos + chars.len()] == chars[..]
    }

    fn parse_value(&mut self) -> Result<PyValue, JsonError> {
        let start = self.pos;
        let c = match self.peek() {
            None => return Err(self.err("Expecting value", start)),
            Some(c) => c,
        };
        match c {
            '"' => Ok(PyValue::Str(self.parse_string()?)),
            '{' => self.parse_object(),
            '[' => self.parse_array(),
            _ => {
                if self.starts_with("null") {
                    self.pos += 4;
                    return Ok(PyValue::None);
                }
                if self.starts_with("true") {
                    self.pos += 4;
                    return Ok(PyValue::Bool(true));
                }
                if self.starts_with("false") {
                    self.pos += 5;
                    return Ok(PyValue::Bool(false));
                }
                if self.starts_with("NaN") {
                    self.pos += 3;
                    return Ok(PyValue::Float(f64::NAN));
                }
                if self.starts_with("Infinity") {
                    self.pos += 8;
                    return Ok(PyValue::Float(f64::INFINITY));
                }
                if self.starts_with("-Infinity") {
                    self.pos += 9;
                    return Ok(PyValue::Float(f64::NEG_INFINITY));
                }
                self.parse_number()
            }
        }
    }

    fn parse_number(&mut self) -> Result<PyValue, JsonError> {
        let start = self.pos;
        let mut pos = self.pos;
        let mut is_float = false;
        if pos < self.doc.len() && self.doc[pos] == '-' {
            pos += 1;
        }
        let int_start = pos;
        while pos < self.doc.len() && self.doc[pos].is_ascii_digit() {
            pos += 1;
        }
        if pos == int_start {
            return Err(self.err("Expecting value", start));
        }
        // Python's number regex rejects leading zeroes in the integer part.
        if self.doc[int_start] == '0' && pos - int_start > 1 {
            pos = int_start + 1;
        }
        if pos < self.doc.len() && self.doc[pos] == '.' {
            let frac_start = pos + 1;
            let mut p = frac_start;
            while p < self.doc.len() && self.doc[p].is_ascii_digit() {
                p += 1;
            }
            if p > frac_start {
                is_float = true;
                pos = p;
            }
        }
        if pos < self.doc.len() && (self.doc[pos] == 'e' || self.doc[pos] == 'E') {
            let mut p = pos + 1;
            if p < self.doc.len() && (self.doc[p] == '+' || self.doc[p] == '-') {
                p += 1;
            }
            let digits_start = p;
            while p < self.doc.len() && self.doc[p].is_ascii_digit() {
                p += 1;
            }
            if p > digits_start {
                is_float = true;
                pos = p;
            }
        }
        let text: String = self.doc[start..pos].iter().collect();
        self.pos = pos;
        if is_float {
            Ok(PyValue::Float(text.parse::<f64>().unwrap_or(f64::NAN)))
        } else {
            match text.parse::<i64>() {
                Ok(v) => Ok(PyValue::Int(v)),
                // Python integers have arbitrary precision.
                Err(_) => Ok(PyValue::BigInt(text)),
            }
        }
    }

    fn parse_string(&mut self) -> Result<String, JsonError> {
        let begin = self.pos;
        self.pos += 1; // opening quote
        let mut out = String::new();
        loop {
            let c = match self.peek() {
                None => return Err(self.err("Unterminated string starting at", begin)),
                Some(c) => c,
            };
            match c {
                '"' => {
                    self.pos += 1;
                    return Ok(out);
                }
                '\\' => {
                    self.pos += 1;
                    let esc = match self.peek() {
                        None => return Err(self.err("Unterminated string starting at", begin)),
                        Some(c) => c,
                    };
                    self.pos += 1;
                    match esc {
                        '"' => out.push('"'),
                        '\\' => out.push('\\'),
                        '/' => out.push('/'),
                        'b' => out.push('\u{8}'),
                        'f' => out.push('\u{c}'),
                        'n' => out.push('\n'),
                        'r' => out.push('\r'),
                        't' => out.push('\t'),
                        'u' => {
                            let code = self.parse_hex4()?;
                            if (0xd800..0xdc00).contains(&code)
                                && self.peek() == Some('\\')
                                && self.doc.get(self.pos + 1) == Some(&'u')
                            {
                                let save = self.pos;
                                self.pos += 2;
                                let low = self.parse_hex4()?;
                                if (0xdc00..0xe000).contains(&low) {
                                    let combined =
                                        0x10000 + ((code - 0xd800) << 10) + (low - 0xdc00);
                                    out.push(char::from_u32(combined).unwrap_or('\u{fffd}'));
                                } else {
                                    self.pos = save;
                                    out.push(char::from_u32(code).unwrap_or('\u{fffd}'));
                                }
                            } else {
                                out.push(char::from_u32(code).unwrap_or('\u{fffd}'));
                            }
                        }
                        other => {
                            return Err(self.err(
                                &format!("Invalid \\escape: '{}'", other),
                                self.pos - 2,
                            ))
                        }
                    }
                }
                c if (c as u32) < 0x20 => {
                    return Err(self.err(
                        &format!("Invalid control character {:?} at", c),
                        self.pos,
                    ))
                }
                c => {
                    out.push(c);
                    self.pos += 1;
                }
            }
        }
    }

    fn parse_hex4(&mut self) -> Result<u32, JsonError> {
        let start = self.pos;
        if self.pos + 4 > self.doc.len() {
            return Err(self.err("Invalid \\uXXXX escape", start));
        }
        let text: String = self.doc[self.pos..self.pos + 4].iter().collect();
        match u32::from_str_radix(&text, 16) {
            Ok(v) => {
                self.pos += 4;
                Ok(v)
            }
            Err(_) => Err(self.err("Invalid \\uXXXX escape", start)),
        }
    }

    fn parse_object(&mut self) -> Result<PyValue, JsonError> {
        self.pos += 1;
        let mut map: IndexMap<String, PyValue> = IndexMap::new();
        self.skip_ws();
        if self.peek() == Some('}') {
            self.pos += 1;
            return Ok(PyValue::Dict(map));
        }
        loop {
            self.skip_ws();
            if self.peek() != Some('"') {
                return Err(self.err(
                    "Expecting property name enclosed in double quotes",
                    self.pos,
                ));
            }
            let key = self.parse_string()?;
            self.skip_ws();
            if self.peek() != Some(':') {
                return Err(self.err("Expecting ':' delimiter", self.pos));
            }
            self.pos += 1;
            self.skip_ws();
            let value = self.parse_value()?;
            map.insert(key, value);
            self.skip_ws();
            match self.peek() {
                Some('}') => {
                    self.pos += 1;
                    return Ok(PyValue::Dict(map));
                }
                Some(',') => {
                    self.pos += 1;
                }
                _ => return Err(self.err("Expecting ',' delimiter", self.pos)),
            }
        }
    }

    fn parse_array(&mut self) -> Result<PyValue, JsonError> {
        self.pos += 1;
        let mut items: Vec<PyValue> = Vec::new();
        self.skip_ws();
        if self.peek() == Some(']') {
            self.pos += 1;
            return Ok(PyValue::List(items));
        }
        loop {
            self.skip_ws();
            let value = self.parse_value()?;
            items.push(value);
            self.skip_ws();
            match self.peek() {
                Some(']') => {
                    self.pos += 1;
                    return Ok(PyValue::List(items));
                }
                Some(',') => {
                    self.pos += 1;
                }
                _ => return Err(self.err("Expecting ',' delimiter", self.pos)),
            }
        }
    }
}

/// `json.loads(text)`
pub fn loads(text: &str) -> Result<PyValue, String> {
    let doc: Vec<char> = text.chars().collect();
    let mut parser = Parser { doc: &doc, pos: 0 };
    parser.skip_ws();
    let value = parser.parse_value().map_err(|e| e.render(&doc))?;
    parser.skip_ws();
    if parser.pos != doc.len() {
        return Err(JsonError {
            message: "Extra data".to_string(),
            pos: parser.pos,
        }
        .render(&doc));
    }
    Ok(value)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn reports_python_error_messages() {
        assert_eq!(
            loads("name,age\nCleo,4").unwrap_err(),
            "Expecting value: line 1 column 1 (char 0)"
        );
        assert_eq!(
            loads("{\"a\": 1} x").unwrap_err(),
            "Extra data: line 1 column 10 (char 9)"
        );
    }

    #[test]
    fn parses_values() {
        assert_eq!(loads("[1, 2.5, null]").unwrap(),
            PyValue::List(vec![PyValue::Int(1), PyValue::Float(2.5), PyValue::None]));
    }
}
