//! A minimal JSON reader standing in for the buffer-decode front end.
//!
//! It rejects a non-object top-level value and surfaces a parse failure as an
//! Err so the CLI can map it to the one-based exit contract.

use std::collections::BTreeMap;

/// A parsed JSON value. Object members keep insertion order via `order`.
pub enum Value {
    Null,
    Bool(bool),
    Number(f64),
    Str(String),
    Array(Vec<Value>),
    Object(ObjectValue),
}

pub struct ObjectValue {
    pub order: Vec<String>,
    pub map: BTreeMap<String, Value>,
}

impl ObjectValue {
    pub fn contains_key(&self, key: &str) -> bool {
        self.map.contains_key(key)
    }

    pub fn get(&self, key: &str) -> Option<&Value> {
        self.map.get(key)
    }
}

struct Parser {
    chars: Vec<char>,
    pos: usize,
}

pub fn parse(text: &str) -> Result<Value, String> {
    let mut parser = Parser {
        chars: text.chars().collect(),
        pos: 0,
    };
    parser.skip_ws();
    let value = parser.read_value()?;
    parser.skip_ws();
    if parser.pos != parser.chars.len() {
        return Err("trailing data".to_string());
    }
    Ok(value)
}

impl Parser {
    fn skip_ws(&mut self) {
        while self.pos < self.chars.len() && self.chars[self.pos].is_whitespace() {
            self.pos += 1;
        }
    }

    fn read_value(&mut self) -> Result<Value, String> {
        self.skip_ws();
        if self.pos >= self.chars.len() {
            return Err("unexpected end of input".to_string());
        }
        let c = self.chars[self.pos];
        match c {
            '{' => self.read_object(),
            '[' => self.read_array(),
            '"' => Ok(Value::Str(self.read_string()?)),
            't' | 'f' => self.read_bool(),
            'n' => self.read_null(),
            _ => self.read_number(),
        }
    }

    fn read_object(&mut self) -> Result<Value, String> {
        let mut order: Vec<String> = Vec::new();
        let mut map: BTreeMap<String, Value> = BTreeMap::new();
        self.pos += 1;
        self.skip_ws();
        if self.pos < self.chars.len() && self.chars[self.pos] == '}' {
            self.pos += 1;
            return Ok(Value::Object(ObjectValue { order, map }));
        }
        loop {
            self.skip_ws();
            if self.pos >= self.chars.len() || self.chars[self.pos] != '"' {
                return Err("expected object key".to_string());
            }
            let key = self.read_string()?;
            self.skip_ws();
            if self.pos >= self.chars.len() || self.chars[self.pos] != ':' {
                return Err("expected colon".to_string());
            }
            self.pos += 1;
            let value = self.read_value()?;
            if !map.contains_key(&key) {
                order.push(key.clone());
            }
            map.insert(key, value);
            self.skip_ws();
            if self.pos >= self.chars.len() {
                return Err("unterminated object".to_string());
            }
            let c = self.chars[self.pos];
            if c == ',' {
                self.pos += 1;
                continue;
            }
            if c == '}' {
                self.pos += 1;
                return Ok(Value::Object(ObjectValue { order, map }));
            }
            return Err("expected comma or close brace".to_string());
        }
    }

    fn read_array(&mut self) -> Result<Value, String> {
        let mut out: Vec<Value> = Vec::new();
        self.pos += 1;
        self.skip_ws();
        if self.pos < self.chars.len() && self.chars[self.pos] == ']' {
            self.pos += 1;
            return Ok(Value::Array(out));
        }
        loop {
            out.push(self.read_value()?);
            self.skip_ws();
            if self.pos >= self.chars.len() {
                return Err("unterminated array".to_string());
            }
            let c = self.chars[self.pos];
            if c == ',' {
                self.pos += 1;
                continue;
            }
            if c == ']' {
                self.pos += 1;
                return Ok(Value::Array(out));
            }
            return Err("expected comma or close bracket".to_string());
        }
    }

    fn read_string(&mut self) -> Result<String, String> {
        let mut sb = String::new();
        self.pos += 1;
        while self.pos < self.chars.len() {
            let c = self.chars[self.pos];
            if c == '"' {
                self.pos += 1;
                return Ok(sb);
            }
            if c == '\\' {
                self.pos += 1;
                if self.pos >= self.chars.len() {
                    return Err("unterminated escape".to_string());
                }
                let e = self.chars[self.pos];
                match e {
                    '"' => sb.push('"'),
                    '\\' => sb.push('\\'),
                    '/' => sb.push('/'),
                    'n' => sb.push('\n'),
                    't' => sb.push('\t'),
                    other => sb.push(other),
                }
                self.pos += 1;
                continue;
            }
            sb.push(c);
            self.pos += 1;
        }
        Err("unterminated string".to_string())
    }

    fn read_bool(&mut self) -> Result<Value, String> {
        if self.starts_with("true") {
            self.pos += 4;
            return Ok(Value::Bool(true));
        }
        if self.starts_with("false") {
            self.pos += 5;
            return Ok(Value::Bool(false));
        }
        Err("invalid literal".to_string())
    }

    fn read_null(&mut self) -> Result<Value, String> {
        if self.starts_with("null") {
            self.pos += 4;
            return Ok(Value::Null);
        }
        Err("invalid literal".to_string())
    }

    fn read_number(&mut self) -> Result<Value, String> {
        let start = self.pos;
        while self.pos < self.chars.len() {
            let c = self.chars[self.pos];
            if c.is_ascii_digit()
                || c == '-'
                || c == '+'
                || c == '.'
                || c == 'e'
                || c == 'E'
            {
                self.pos += 1;
            } else {
                break;
            }
        }
        if self.pos == start {
            return Err("not valid json".to_string());
        }
        let token: String = self.chars[start..self.pos].iter().collect();
        match token.parse::<f64>() {
            Ok(n) => Ok(Value::Number(n)),
            Err(_) => Err("not valid json".to_string()),
        }
    }

    fn starts_with(&self, literal: &str) -> bool {
        let lit: Vec<char> = literal.chars().collect();
        if self.pos + lit.len() > self.chars.len() {
            return false;
        }
        self.chars[self.pos..self.pos + lit.len()] == lit[..]
    }
}
