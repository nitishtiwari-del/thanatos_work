//! JSON values, parsing and serialisation that match CPython's `json` module.
//!
//! The tool reports `json` module error messages verbatim and writes JSON with
//! CPython's default separators and `ensure_ascii=True` escaping, so neither
//! parsing nor serialisation can be delegated to a general purpose library.

use crate::pyfloat::repr_float;
use indexmap::IndexMap;
use std::fmt::Write as _;

#[derive(Debug, Clone, PartialEq)]
pub enum Json {
    Null,
    Bool(bool),
    Int(i64),
    /// An integer that does not fit in an `i64`; kept as its decimal text.
    BigInt(String),
    Float(f64),
    Str(String),
    Array(Vec<Json>),
    Object(IndexMap<String, Json>),
}

// ---------------------------------------------------------------------------
// Serialisation
// ---------------------------------------------------------------------------

/// Escape a string the way `json.dumps(..., ensure_ascii=True)` does.
pub fn escape_string(s: &str, out: &mut String) {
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
            c if (c as u32) < 0x20 => {
                let _ = write!(out, "\\u{:04x}", c as u32);
            }
            c if (c as u32) < 0x7f => out.push(c),
            c => {
                let cp = c as u32;
                if cp <= 0xffff {
                    let _ = write!(out, "\\u{:04x}", cp);
                } else {
                    // CPython emits a UTF-16 surrogate pair.
                    let v = cp - 0x10000;
                    let _ = write!(
                        out,
                        "\\u{:04x}\\u{:04x}",
                        0xd800 + (v >> 10),
                        0xdc00 + (v & 0x3ff)
                    );
                }
            }
        }
    }
    out.push('"');
}

/// Escape a string the way `json.dumps(..., ensure_ascii=False)` does.
fn escape_string_unicode(s: &str, out: &mut String) {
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
            c if (c as u32) < 0x20 => {
                let _ = write!(out, "\\u{:04x}", c as u32);
            }
            c => out.push(c),
        }
    }
    out.push('"');
}

/// Options controlling serialisation, mirroring `json.dumps` keyword arguments.
pub struct DumpOptions {
    pub item_separator: &'static str,
    pub key_separator: &'static str,
    pub sort_keys: bool,
}

impl Default for DumpOptions {
    fn default() -> Self {
        DumpOptions {
            item_separator: ", ",
            key_separator: ": ",
            sort_keys: false,
        }
    }
}

pub fn dumps(value: &Json) -> String {
    let mut out = String::new();
    dump_into(value, &DumpOptions::default(), &mut out);
    out
}

/// `json.dumps(value, ensure_ascii=False)`, used by `jsonify_if_needed` when
/// storing nested structures as text.
pub fn dumps_ensure_unicode(value: &Json) -> String {
    let mut out = String::new();
    dump_unicode(value, &mut out);
    out
}

fn dump_unicode(value: &Json, out: &mut String) {
    match value {
        Json::Str(s) => escape_string_unicode(s, out),
        Json::Array(items) => {
            out.push('[');
            for (i, item) in items.iter().enumerate() {
                if i > 0 {
                    out.push_str(", ");
                }
                dump_unicode(item, out);
            }
            out.push(']');
        }
        Json::Object(map) => {
            out.push('{');
            for (i, (key, val)) in map.iter().enumerate() {
                if i > 0 {
                    out.push_str(", ");
                }
                escape_string_unicode(key, out);
                out.push_str(": ");
                dump_unicode(val, out);
            }
            out.push('}');
        }
        other => dump_into(other, &DumpOptions::default(), out),
    }
}

fn dump_into(value: &Json, opts: &DumpOptions, out: &mut String) {
    match value {
        Json::Null => out.push_str("null"),
        Json::Bool(true) => out.push_str("true"),
        Json::Bool(false) => out.push_str("false"),
        Json::Int(i) => {
            let _ = write!(out, "{}", i);
        }
        Json::BigInt(s) => out.push_str(s),
        Json::Float(f) => out.push_str(&repr_float(*f)),
        Json::Str(s) => escape_string(s, out),
        Json::Array(items) => {
            out.push('[');
            for (i, item) in items.iter().enumerate() {
                if i > 0 {
                    out.push_str(opts.item_separator);
                }
                dump_into(item, opts, out);
            }
            out.push(']');
        }
        Json::Object(map) => {
            out.push('{');
            let mut keys: Vec<&String> = map.keys().collect();
            if opts.sort_keys {
                keys.sort();
            }
            for (i, key) in keys.iter().enumerate() {
                if i > 0 {
                    out.push_str(opts.item_separator);
                }
                escape_string(key, out);
                out.push_str(opts.key_separator);
                dump_into(&map[*key], opts, out);
            }
            out.push('}');
        }
    }
}

// ---------------------------------------------------------------------------
// Parsing
// ---------------------------------------------------------------------------

/// The equivalent of `json.JSONDecodeError`; `Display` renders the same text
/// CPython's `str(exception)` produces.
#[derive(Debug)]
pub struct JsonError {
    pub msg: String,
    pub pos: usize,
    pub lineno: usize,
    pub colno: usize,
}

impl std::fmt::Display for JsonError {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        write!(
            f,
            "{}: line {} column {} (char {})",
            self.msg, self.lineno, self.colno, self.pos
        )
    }
}

struct Parser<'a> {
    /// The document as a vector of characters: CPython reports positions in
    /// code points, not bytes.
    chars: Vec<char>,
    doc: &'a str,
}

impl<'a> Parser<'a> {
    fn err(&self, msg: impl Into<String>, pos: usize) -> JsonError {
        let msg = msg.into();
        let pos = pos.min(self.chars.len());
        let mut lineno = 1;
        let mut last_newline: Option<usize> = None;
        for (i, c) in self.chars[..pos].iter().enumerate() {
            if *c == '\n' {
                lineno += 1;
                last_newline = Some(i);
            }
        }
        let colno = match last_newline {
            Some(i) => pos - i,
            None => pos + 1,
        };
        JsonError {
            msg,
            pos,
            lineno,
            colno,
        }
    }

    fn skip_ws(&self, mut i: usize) -> usize {
        while i < self.chars.len() && matches!(self.chars[i], ' ' | '\t' | '\n' | '\r') {
            i += 1;
        }
        i
    }

    fn peek(&self, i: usize) -> Option<char> {
        self.chars.get(i).copied()
    }

    fn starts_with(&self, i: usize, s: &str) -> bool {
        let mut j = i;
        for c in s.chars() {
            if self.peek(j) != Some(c) {
                return false;
            }
            j += 1;
        }
        true
    }

    fn parse_value(&self, i: usize) -> Result<(Json, usize), JsonError> {
        match self.peek(i) {
            Some('"') => {
                let (s, next) = self.parse_string(i + 1)?;
                Ok((Json::Str(s), next))
            }
            Some('{') => self.parse_object(i + 1),
            Some('[') => self.parse_array(i + 1),
            Some('n') if self.starts_with(i, "null") => Ok((Json::Null, i + 4)),
            Some('t') if self.starts_with(i, "true") => Ok((Json::Bool(true), i + 4)),
            Some('f') if self.starts_with(i, "false") => Ok((Json::Bool(false), i + 5)),
            Some('N') if self.starts_with(i, "NaN") => Ok((Json::Float(f64::NAN), i + 3)),
            Some('I') if self.starts_with(i, "Infinity") => {
                Ok((Json::Float(f64::INFINITY), i + 8))
            }
            Some('-') if self.starts_with(i, "-Infinity") => {
                Ok((Json::Float(f64::NEG_INFINITY), i + 9))
            }
            _ => match self.parse_number(i) {
                Some(v) => Ok(v),
                None => Err(self.err("Expecting value", i)),
            },
        }
    }

    fn parse_number(&self, i: usize) -> Option<(Json, usize)> {
        let mut j = i;
        if self.peek(j) == Some('-') {
            j += 1;
        }
        let int_start = j;
        if self.peek(j) == Some('0') {
            j += 1;
        } else if matches!(self.peek(j), Some(c) if c.is_ascii_digit()) {
            while matches!(self.peek(j), Some(c) if c.is_ascii_digit()) {
                j += 1;
            }
        } else {
            return None;
        }
        let int_end = j;
        let mut is_float = false;
        if self.peek(j) == Some('.') && matches!(self.peek(j + 1), Some(c) if c.is_ascii_digit()) {
            is_float = true;
            j += 1;
            while matches!(self.peek(j), Some(c) if c.is_ascii_digit()) {
                j += 1;
            }
        }
        if matches!(self.peek(j), Some('e') | Some('E')) {
            let mut k = j + 1;
            if matches!(self.peek(k), Some('+') | Some('-')) {
                k += 1;
            }
            if matches!(self.peek(k), Some(c) if c.is_ascii_digit()) {
                is_float = true;
                j = k;
                while matches!(self.peek(j), Some(c) if c.is_ascii_digit()) {
                    j += 1;
                }
            }
        }
        let text: String = self.chars[i..j].iter().collect();
        if is_float {
            Some((Json::Float(text.parse::<f64>().unwrap_or(f64::NAN)), j))
        } else {
            let digits: String = self.chars[int_start..int_end].iter().collect();
            match text.parse::<i64>() {
                Ok(v) => Some((Json::Int(v), j)),
                Err(_) => {
                    let _ = digits;
                    Some((Json::BigInt(text), j))
                }
            }
        }
    }

    /// `json.decoder.scanstring`; `i` points just past the opening quote.
    fn parse_string(&self, i: usize) -> Result<(String, usize), JsonError> {
        let begin = i - 1;
        let mut out = String::new();
        let mut j = i;
        loop {
            let c = match self.peek(j) {
                Some(c) => c,
                None => return Err(self.err("Unterminated string starting at", begin)),
            };
            match c {
                '"' => return Ok((out, j + 1)),
                '\\' => {
                    j += 1;
                    let esc = match self.peek(j) {
                        Some(c) => c,
                        None => return Err(self.err("Unterminated string starting at", begin)),
                    };
                    if esc == 'u' {
                        let cp = self.parse_hex4(j + 1)?;
                        j += 5;
                        let mut value = cp as u32;
                        if (0xd800..0xdc00).contains(&cp)
                            && self.peek(j) == Some('\\')
                            && self.peek(j + 1) == Some('u')
                        {
                            if let Ok(low) = self.parse_hex4(j + 2) {
                                if (0xdc00..0xe000).contains(&low) {
                                    value = 0x10000
                                        + (((cp as u32) - 0xd800) << 10)
                                        + ((low as u32) - 0xdc00);
                                    j += 6;
                                }
                            }
                        }
                        out.push(char::from_u32(value).unwrap_or('\u{fffd}'));
                    } else {
                        let replacement = match esc {
                            '"' => '"',
                            '\\' => '\\',
                            '/' => '/',
                            'b' => '\u{8}',
                            'f' => '\u{c}',
                            'n' => '\n',
                            'r' => '\r',
                            't' => '\t',
                            _ => {
                                return Err(self.err(
                                    format!("Invalid \\escape: {}", py_repr_char(esc)),
                                    j - 1,
                                ))
                            }
                        };
                        out.push(replacement);
                        j += 1;
                    }
                }
                c if (c as u32) < 0x20 => {
                    return Err(self.err(
                        format!("Invalid control character {} at", py_repr_char(c)),
                        j,
                    ))
                }
                c => {
                    out.push(c);
                    j += 1;
                }
            }
        }
    }

    fn parse_hex4(&self, i: usize) -> Result<u16, JsonError> {
        let mut value: u32 = 0;
        for k in 0..4 {
            let c = self
                .peek(i + k)
                .ok_or_else(|| self.err("Invalid \\uXXXX escape", i - 2))?;
            let d = c
                .to_digit(16)
                .ok_or_else(|| self.err("Invalid \\uXXXX escape", i - 2))?;
            value = value * 16 + d;
        }
        Ok(value as u16)
    }

    fn parse_object(&self, i: usize) -> Result<(Json, usize), JsonError> {
        let mut map: IndexMap<String, Json> = IndexMap::new();
        let mut j = self.skip_ws(i);
        if self.peek(j) == Some('}') {
            return Ok((Json::Object(map), j + 1));
        }
        loop {
            if self.peek(j) != Some('"') {
                return Err(self.err("Expecting property name enclosed in double quotes", j));
            }
            let (key, next) = self.parse_string(j + 1)?;
            j = self.skip_ws(next);
            if self.peek(j) != Some(':') {
                return Err(self.err("Expecting ':' delimiter", j));
            }
            j = self.skip_ws(j + 1);
            let (value, next) = self.parse_value(j)?;
            map.insert(key, value);
            j = self.skip_ws(next);
            match self.peek(j) {
                Some('}') => return Ok((Json::Object(map), j + 1)),
                Some(',') => {
                    j = self.skip_ws(j + 1);
                }
                _ => return Err(self.err("Expecting ',' delimiter", j)),
            }
        }
    }

    fn parse_array(&self, i: usize) -> Result<(Json, usize), JsonError> {
        let mut items: Vec<Json> = Vec::new();
        let mut j = self.skip_ws(i);
        if self.peek(j) == Some(']') {
            return Ok((Json::Array(items), j + 1));
        }
        loop {
            let (value, next) = self.parse_value(j)?;
            items.push(value);
            j = self.skip_ws(next);
            match self.peek(j) {
                Some(']') => return Ok((Json::Array(items), j + 1)),
                Some(',') => {
                    j = self.skip_ws(j + 1);
                }
                _ => return Err(self.err("Expecting ',' delimiter", j)),
            }
        }
    }
}

/// `json.loads(text)`.
pub fn loads(text: &str) -> Result<Json, JsonError> {
    let parser = Parser {
        chars: text.chars().collect(),
        doc: text,
    };
    let _ = parser.doc;
    let start = parser.skip_ws(0);
    let (value, end) = parser.parse_value(start)?;
    let end = parser.skip_ws(end);
    if end != parser.chars.len() {
        return Err(parser.err("Extra data", end));
    }
    Ok(value)
}

/// Python's `repr()` of a single-character string, used in `json` error text.
fn py_repr_char(c: char) -> String {
    let mut body = String::new();
    match c {
        '\\' => body.push_str("\\\\"),
        '\n' => body.push_str("\\n"),
        '\r' => body.push_str("\\r"),
        '\t' => body.push_str("\\t"),
        c if (c as u32) < 0x20 || c as u32 == 0x7f => {
            let _ = write!(body, "\\x{:02x}", c as u32);
        }
        c => body.push(c),
    }
    if c == '\'' {
        format!("\"{}\"", body)
    } else {
        format!("'{}'", body)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn dumps_matches_python_defaults() {
        let mut map = IndexMap::new();
        map.insert("a".to_string(), Json::Int(1));
        map.insert("b".to_string(), Json::Float(1.0));
        map.insert("c".to_string(), Json::Str("é".to_string()));
        assert_eq!(
            dumps(&Json::Object(map)),
            "{\"a\": 1, \"b\": 1.0, \"c\": \"\\u00e9\"}"
        );
    }

    #[test]
    fn error_messages_match_python() {
        let e = loads("{").unwrap_err();
        assert_eq!(
            e.to_string(),
            "Expecting property name enclosed in double quotes: line 1 column 2 (char 1)"
        );
        let e = loads("this is not json").unwrap_err();
        assert_eq!(e.to_string(), "Expecting value: line 1 column 1 (char 0)");
        let e = loads("[1, 2] x").unwrap_err();
        assert_eq!(e.to_string(), "Extra data: line 1 column 8 (char 7)");
    }

    #[test]
    fn parses_nested_values() {
        let v = loads(" {\"a\": [1, 2.5, null, true, \"x\"]} ").unwrap();
        assert_eq!(dumps(&v), "{\"a\": [1, 2.5, null, true, \"x\"]}");
    }
}
