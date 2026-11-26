//! `json` with CPython's output format.
//!
//! Objects keep their insertion order, `dump`/`dumps` reproduce Python's
//! separators and `ensure_ascii` escapes, floats print as Python's `repr`
//! and integers keep their exact text so a written file is byte-identical to
//! the Python tool's output.

/// A JSON value in Python's terms: objects preserve insertion order and
/// repeated keys keep the position of their first occurrence.
#[derive(Debug, Clone, PartialEq)]
pub enum Value {
    Null,
    Bool(bool),
    Int(i64),
    /// An integer that does not fit `i64`, kept as its literal text.
    BigInt(String),
    Float(f64),
    Str(String),
    Array(Vec<Value>),
    Object(Vec<(String, Value)>),
}

impl Value {
    /// A string value.
    pub fn s(v: &str) -> Value {
        Value::Str(v.to_string())
    }

    /// An integer value.
    pub fn i(v: i64) -> Value {
        Value::Int(v)
    }

    /// An object from `(key, value)` pairs, in insertion order.
    pub fn obj(entries: Vec<(&str, Value)>) -> Value {
        Value::Object(entries.into_iter().map(|(k, v)| (k.to_string(), v)).collect())
    }

    /// An array from the given items.
    pub fn arr(items: Vec<Value>) -> Value {
        Value::Array(items)
    }

    /// `isinstance(value, dict)`.
    pub fn as_object(&self) -> Option<&Vec<(String, Value)>> {
        match self {
            Value::Object(entries) => Some(entries),
            _ => None,
        }
    }

    /// A value usable as an integer, or `None` like a failed `int()` cast.
    pub fn as_i64(&self) -> Option<i64> {
        match self {
            Value::Int(i) => Some(*i),
            Value::BigInt(s) => s.parse::<i64>().ok(),
            Value::Float(f) if f.fract() == 0.0 => Some(*f as i64),
            Value::Str(s) => s.parse::<i64>().ok(),
            _ => None,
        }
    }

    /// `isinstance(value, list)`.
    pub fn as_array(&self) -> Option<&Vec<Value>> {
        match self {
            Value::Array(items) => Some(items),
            _ => None,
        }
    }

    /// The key for the object, inserted or updated in place, like `d[k] = v`.
    pub fn obj_set(&mut self, key: &str, value: Value) {
        if let Value::Object(entries) = self {
            if let Some(slot) = entries.iter_mut().find(|(k, _)| k == key) {
                slot.1 = value;
            } else {
                entries.push((key.to_string(), value));
            }
        }
    }

    /// `list.append(value)` on an array, or on an object's array member.
    pub fn arr_push(&mut self, key: &str, value: Value) {
        if let Value::Object(entries) = self {
            if let Some((_, slot)) = entries.iter_mut().find(|(k, _)| k == key) {
                if let Value::Array(items) = slot {
                    items.push(value);
                    return;
                }
            }
        }
    }

    /// Removes one key from an object nested under two keys, as
    /// `del data[a][b][key]` does.
    pub fn remove_in(&mut self, outer: &str, inner: &str, key: &str) {
        if let Some(node) = self.get_mut(outer) {
            if let Some(hosts) = node.get_mut(inner) {
                hosts.obj_remove(key);
            }
        }
    }

    /// Sets a host entry in an object nested under two keys, like
    /// `data[a][b][name] = {...}`.
    pub fn set_host(&mut self, outer: &str, inner: &str, name: &str, host: &str, user: &str) {
        let entry = Value::obj(vec![
            ("ansible_host", Value::s(host)),
            ("ansible_user", Value::s(user)),
        ]);
        if let Some(node) = self.get_mut(outer) {
            if let Some(hosts) = node.get_mut(inner) {
                hosts.obj_set(name, entry);
            }
        }
    }

    /// A mutable value for a key, like `d[k]` on the left of an assignment.
    pub fn get_mut(&mut self, key: &str) -> Option<&mut Value> {
        if let Value::Object(entries) = self {
            entries.iter_mut().find(|(k, _)| k == key).map(|(_, v)| v)
        } else {
            None
        }
    }

    /// `del d[key]`, which quietly does nothing to a key that is absent.
    pub fn obj_remove(&mut self, key: &str) {
        if let Value::Object(entries) = self {
            entries.retain(|(k, _)| k != key);
        }
    }

    /// `dict.get(key, default)` returning a clone of the default.
    pub fn get_or(&self, key: &str, default: Value) -> Value {
        self.get(key).cloned().unwrap_or(default)
    }

    /// The value as a float, which only the float kind yields.
    pub fn as_f64(&self) -> Option<f64> {
        match self {
            Value::Float(f) => Some(*f),
            _ => None,
        }
    }

    /// The value at an index, like `list[i]`.
    pub fn at(&self, index: usize) -> Option<&Value> {
        match self {
            Value::Array(items) => items.get(index),
            _ => None,
        }
    }

    /// `dict.get(key)` for an object, or `None` for other types.
    pub fn get(&self, key: &str) -> Option<&Value> {
        match self {
            Value::Object(entries) => entries.iter().find(|(k, _)| k == key).map(|(_, v)| v),
            _ => None,
        }
    }

    /// `value.get(key, default)`, raising `AttributeError` for non-objects the
    /// way Python does when the JSON is not the shape the tool expects.
    pub fn py_get(&self, key: &str, default: Value) -> Result<Value, String> {
        match self {
            Value::Object(_) => Ok(self.get_or(key, default)),
            _ => Err(format!("'{}' object has no attribute 'get'", self.type_name())),
        }
    }

    /// `value.items()`, raising `AttributeError` for non-objects.
    pub fn py_items(&self) -> Result<Vec<(String, Value)>, String> {
        match self {
            Value::Object(entries) => Ok(entries.clone()),
            _ => Err(format!("'{}' object has no attribute 'items'", self.type_name())),
        }
    }

    /// Python's name for the type this value would decode to.
    pub fn type_name(&self) -> &'static str {
        match self {
            Value::Null => "NoneType",
            Value::Bool(_) => "bool",
            Value::Int(_) | Value::BigInt(_) => "int",
            Value::Float(_) => "float",
            Value::Str(_) => "str",
            Value::Array(_) => "list",
            Value::Object(_) => "dict",
        }
    }

    /// The object entries, for iteration in insertion order.
    pub fn entries(&self) -> &[(String, Value)] {
        match self {
            Value::Object(entries) => entries,
            _ => &[],
        }
    }

    /// Python's `value.get(key, {})` helper shape for `Json::get_or_empty`.
    pub fn as_str(&self) -> Option<&str> {
        match self {
            Value::Str(s) => Some(s),
            _ => None,
        }
    }

    /// Python's truthiness for the values the tools test.
    pub fn is_truthy(&self) -> bool {
        match self {
            Value::Null => false,
            Value::Bool(b) => *b,
            Value::Int(i) => *i != 0,
            Value::BigInt(s) => s.chars().any(|c| c != '0'),
            Value::Float(f) => *f != 0.0,
            Value::Str(s) => !s.is_empty(),
            Value::Array(a) => !a.is_empty(),
            Value::Object(o) => !o.is_empty(),
        }
    }
}

/// A parse error, carrying Python's `JSONDecodeError` text.
#[derive(Debug)]
pub struct ParseError(pub String);

impl std::fmt::Display for ParseError {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        f.write_str(&self.0)
    }
}

/// `json.loads`.
pub fn loads(text: &str) -> Result<Value, ParseError> {
    let mut parser = Parser { bytes: text.as_bytes(), pos: 0 };
    let value = parser.parse_value()?;
    parser.skip_ws();
    if parser.pos < parser.bytes.len() {
        return Err(parser.error("Extra data"));
    }
    Ok(value)
}

struct Parser<'a> {
    bytes: &'a [u8],
    pos: usize,
}

impl<'a> Parser<'a> {
    fn error(&self, msg: &str) -> ParseError {
        ParseError(format!("{msg}: line 1 column {} (char {})", self.pos + 1, self.pos))
    }

    fn skip_ws(&mut self) {
        while let Some(b) = self.bytes.get(self.pos) {
            if matches!(b, b' ' | b'\t' | b'\n' | b'\r') {
                self.pos += 1;
            } else {
                break;
            }
        }
    }

    fn parse_value(&mut self) -> Result<Value, ParseError> {
        self.skip_ws();
        match self.bytes.get(self.pos) {
            Some(b'{') => self.parse_object(),
            Some(b'[') => self.parse_array(),
            Some(b'"') => Ok(Value::Str(self.parse_string()?)),
            Some(b't') => self.parse_literal("true", Value::Bool(true)),
            Some(b'f') => self.parse_literal("false", Value::Bool(false)),
            Some(b'n') => self.parse_literal("null", Value::Null),
            Some(b'N') => self.parse_literal("NaN", Value::Float(f64::NAN)),
            Some(b'I') => self.parse_literal("Infinity", Value::Float(f64::INFINITY)),
            Some(b'-') | Some(b'0'..=b'9') => self.parse_number(),
            _ => Err(self.error("Expecting value")),
        }
    }

    fn parse_literal(&mut self, lit: &str, value: Value) -> Result<Value, ParseError> {
        if self.bytes[self.pos..].starts_with(lit.as_bytes()) {
            self.pos += lit.len();
            Ok(value)
        } else {
            Err(self.error("Expecting value"))
        }
    }

    fn parse_number(&mut self) -> Result<Value, ParseError> {
        let start = self.pos;
        if self.bytes.get(self.pos) == Some(&b'-') {
            self.pos += 1;
            // Python also allows -Infinity / -NaN.
            if self.bytes.get(self.pos) == Some(&b'I') {
                return self.parse_literal("Infinity", Value::Float(f64::NEG_INFINITY));
            }
            if self.bytes.get(self.pos) == Some(&b'N') {
                return self.parse_literal("NaN", Value::Float(f64::NAN));
            }
        }
        let int_start = self.pos;
        while matches!(self.bytes.get(self.pos), Some(b'0'..=b'9')) {
            self.pos += 1;
        }
        if self.pos == int_start {
            return Err(self.error("Expecting value"));
        }
        let mut is_float = false;
        if self.bytes.get(self.pos) == Some(&b'.') {
            is_float = true;
            self.pos += 1;
            while matches!(self.bytes.get(self.pos), Some(b'0'..=b'9')) {
                self.pos += 1;
            }
        }
        if matches!(self.bytes.get(self.pos), Some(b'e') | Some(b'E')) {
            is_float = true;
            self.pos += 1;
            if matches!(self.bytes.get(self.pos), Some(b'+') | Some(b'-')) {
                self.pos += 1;
            }
            while matches!(self.bytes.get(self.pos), Some(b'0'..=b'9')) {
                self.pos += 1;
            }
        }
        let text = std::str::from_utf8(&self.bytes[start..self.pos]).unwrap_or("");
        if !is_float {
            if let Ok(i) = text.parse::<i64>() {
                return Ok(Value::Int(i));
            }
            return Ok(Value::BigInt(text.to_string()));
        }
        text.parse::<f64>()
            .map(Value::Float)
            .map_err(|_| self.error("Invalid number"))
    }

    fn parse_string(&mut self) -> Result<String, ParseError> {
        // Assumes the current byte is a quote.
        self.pos += 1;
        let mut out = String::new();
        loop {
            let b = match self.bytes.get(self.pos) {
                Some(b) => *b,
                None => return Err(self.error("Unterminated string starting at")),
            };
            match b {
                b'"' => {
                    self.pos += 1;
                    return Ok(out);
                }
                b'\\' => {
                    self.pos += 1;
                    let esc = match self.bytes.get(self.pos) {
                        Some(e) => *e,
                        None => return Err(self.error("Unterminated string starting at")),
                    };
                    self.pos += 1;
                    match esc {
                        b'"' => out.push('"'),
                        b'\\' => out.push('\\'),
                        b'/' => out.push('/'),
                        b'b' => out.push('\u{8}'),
                        b'f' => out.push('\u{c}'),
                        b'n' => out.push('\n'),
                        b'r' => out.push('\r'),
                        b't' => out.push('\t'),
                        b'u' => {
                            let cp = self.parse_hex4()?;
                            match char::from_u32(cp as u32) {
                                Some(c) => out.push(c),
                                None => {
                                    // Low surrogate: expect the high one next.
                                    out.push('\u{fffd}');
                                }
                            }
                        }
                        _ => return Err(self.error("Invalid \\escape")),
                    }
                }
                _ => {
                    // Copy the raw UTF-8 sequence.
                    let start = self.pos;
                    let len = utf8_len(b);
                    self.pos = (self.pos + len).min(self.bytes.len());
                    out.push_str(std::str::from_utf8(&self.bytes[start..self.pos]).unwrap_or(""));
                }
            }
        }
    }

    fn parse_hex4(&mut self) -> Result<u16, ParseError> {
        let mut value = 0u16;
        for _ in 0..4 {
            let b = match self.bytes.get(self.pos) {
                Some(b) => *b,
                None => return Err(self.error("Invalid \\escape")),
            };
            let digit = match b {
                b'0'..=b'9' => b - b'0',
                b'a'..=b'f' => b - b'a' + 10,
                b'A'..=b'F' => b - b'A' + 10,
                _ => return Err(self.error("Invalid \\escape")),
            };
            value = value * 16 + digit as u16;
            self.pos += 1;
        }
        Ok(value)
    }

    fn parse_array(&mut self) -> Result<Value, ParseError> {
        self.pos += 1; // '['
        let mut items = Vec::new();
        self.skip_ws();
        if self.bytes.get(self.pos) == Some(&b']') {
            self.pos += 1;
            return Ok(Value::Array(items));
        }
        loop {
            items.push(self.parse_value()?);
            self.skip_ws();
            match self.bytes.get(self.pos) {
                Some(b',') => self.pos += 1,
                Some(b']') => {
                    self.pos += 1;
                    return Ok(Value::Array(items));
                }
                _ => return Err(self.error("Expecting ',' delimiter")),
            }
        }
    }

    fn parse_object(&mut self) -> Result<Value, ParseError> {
        self.pos += 1; // '{'
        let mut entries: Vec<(String, Value)> = Vec::new();
        self.skip_ws();
        if self.bytes.get(self.pos) == Some(&b'}') {
            self.pos += 1;
            return Ok(Value::Object(entries));
        }
        loop {
            self.skip_ws();
            if self.bytes.get(self.pos) != Some(&b'"') {
                return Err(self.error("Expecting property name enclosed in double quotes"));
            }
            let key = self.parse_string()?;
            self.skip_ws();
            if self.bytes.get(self.pos) != Some(&b':') {
                return Err(self.error("Expecting ':' delimiter"));
            }
            self.pos += 1;
            let value = self.parse_value()?;
            match entries.iter_mut().find(|(k, _)| *k == key) {
                Some(slot) => slot.1 = value,
                None => entries.push((key, value)),
            }
            self.skip_ws();
            match self.bytes.get(self.pos) {
                Some(b',') => self.pos += 1,
                Some(b'}') => {
                    self.pos += 1;
                    return Ok(Value::Object(entries));
                }
                _ => return Err(self.error("Expecting ',' delimiter")),
            }
        }
    }
}

fn utf8_len(b: u8) -> usize {
    if b < 0x80 {
        1
    } else if b < 0xE0 {
        2
    } else if b < 0xF0 {
        3
    } else {
        4
    }
}

/// Options for [`dumps`], mirroring `json.dump`'s keyword arguments.
#[derive(Clone, Copy)]
pub struct DumpOptions {
    pub indent: Option<usize>,
    /// `ensure_ascii=True` by default, like Python.
    pub ensure_ascii: bool,
}

impl Default for DumpOptions {
    /// `json.dumps`'s own defaults: ASCII-only output, no indent.
    fn default() -> Self {
        DumpOptions { indent: None, ensure_ascii: true }
    }
}

impl DumpOptions {
    /// The options Python uses when only `indent` is given.
    pub fn indented(indent: usize) -> Self {
        DumpOptions { indent: Some(indent), ensure_ascii: true }
    }
}

/// `json.dumps(value)`.
pub fn dumps(value: &Value) -> String {
    dumps_with(value, DumpOptions::default())
}

/// `json.dumps(value, indent=...)`.
pub fn dumps_indent(value: &Value, indent: usize) -> String {
    dumps_with(value, DumpOptions::indented(indent))
}

/// `json.dumps` with explicit options.
pub fn dumps_with(value: &Value, options: DumpOptions) -> String {
    let mut out = String::new();
    write_value(&mut out, value, &options, 0);
    out
}

fn write_value(out: &mut String, value: &Value, options: &DumpOptions, depth: usize) {
    match value {
        Value::Null => out.push_str("null"),
        Value::Bool(true) => out.push_str("true"),
        Value::Bool(false) => out.push_str("false"),
        Value::Int(i) => out.push_str(&i.to_string()),
        Value::BigInt(s) => out.push_str(s),
        Value::Float(f) => {
            if f.is_nan() {
                out.push_str("NaN");
            } else if f.is_infinite() {
                out.push_str(if *f > 0.0 { "Infinity" } else { "-Infinity" });
            } else {
                out.push_str(&crate::py::pynum::repr_float(*f));
            }
        }
        Value::Str(s) => write_string(out, s, options),
        Value::Array(items) => {
            if items.is_empty() {
                out.push_str("[]");
                return;
            }
            out.push('[');
            let newline = options.indent.is_some();
            for (i, item) in items.iter().enumerate() {
                if i > 0 {
                    out.push(',');
                }
                if newline {
                    out.push('\n');
                    push_indent(out, options, depth + 1);
                } else if i > 0 {
                    out.push(' ');
                }
                write_value(out, item, options, depth + 1);
            }
            if newline {
                out.push('\n');
                push_indent(out, options, depth);
            }
            out.push(']');
        }
        Value::Object(entries) => {
            if entries.is_empty() {
                out.push_str("{}");
                return;
            }
            out.push('{');
            let newline = options.indent.is_some();
            for (i, (key, item)) in entries.iter().enumerate() {
                if i > 0 {
                    out.push(',');
                }
                if newline {
                    out.push('\n');
                    push_indent(out, options, depth + 1);
                } else if i > 0 {
                    out.push(' ');
                }
                write_string(out, key, options);
                out.push_str(": ");
                write_value(out, item, options, depth + 1);
            }
            if newline {
                out.push('\n');
                push_indent(out, options, depth);
            }
            out.push('}');
        }
    }
}

fn push_indent(out: &mut String, options: &DumpOptions, depth: usize) {
    if let Some(indent) = options.indent {
        out.push_str(&" ".repeat(indent * depth));
    }
}

/// Python's `json` string escaping (with `ensure_ascii`).
fn write_string(out: &mut String, s: &str, options: &DumpOptions) {
    out.push('"');
    for c in s.chars() {
        match c {
            '"' => out.push_str("\\\""),
            '\\' => out.push_str("\\\\"),
            '\n' => out.push_str("\\n"),
            '\r' => out.push_str("\\r"),
            '\t' => out.push_str("\\t"),
            '\u{8}' => out.push_str("\\b"),
            '\u{c}' => out.push_str("\\f"),
            c if (c as u32) < 0x20 => out.push_str(&format!("\\u{:04x}", c as u32)),
            c if options.ensure_ascii && !c.is_ascii() => {
                // Non-BMP characters become surrogate pairs, as Python does.
                let cp = c as u32;
                if cp < 0x10000 {
                    out.push_str(&format!("\\u{cp:04x}"));
                } else {
                    let reduced = cp - 0x10000;
                    let high = 0xD800 + (reduced >> 10);
                    let low = 0xDC00 + (reduced & 0x3FF);
                    out.push_str(&format!("\\u{high:04x}\\u{low:04x}"));
                }
            }
            c => out.push(c),
        }
    }
    out.push('"');
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn dumps_matches_python() {
        let v = loads(r#"{"a": 1, "b": [true, null, 1.5], "c": "x\ny"}"#).unwrap();
        assert_eq!(dumps(&v), r#"{"a": 1, "b": [true, null, 1.5], "c": "x\ny"}"#);
        assert_eq!(
            dumps_indent(&v, 2),
            "{\n  \"a\": 1,\n  \"b\": [\n    true,\n    null,\n    1.5\n  ],\n  \"c\": \"x\\ny\"\n}"
        );
    }

    #[test]
    fn dumps_ensure_ascii() {
        let v = Value::Str("📦 é".to_string());
        assert_eq!(dumps(&v), "\"\\ud83d\\udce6 \\u00e9\"");
    }

    #[test]
    fn keeps_key_order_and_last_value() {
        let v = loads(r#"{"b": 1, "a": 2, "b": 3}"#).unwrap();
        assert_eq!(dumps(&v), r#"{"b": 3, "a": 2}"#);
    }

    #[test]
    fn float_repr_in_json() {
        let v = Value::Array(vec![Value::Float(1.0), Value::Float(0.00001234)]);
        assert_eq!(dumps(&v), "[1.0, 1.234e-05]");
    }
}
