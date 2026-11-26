//! A port of the parts of Go's `encoding/json` that the command and the
//! `toJSON`/`fromJSON` builtins rely on, including the error messages.

use std::fmt::Write as _;

use crate::govalue::{format_float_e, format_float_f, StringMap, Value};

// ---------------------------------------------------------------------------
// Encoding
// ---------------------------------------------------------------------------

/// `json.Marshal`
pub fn marshal(value: &Value) -> Result<String, String> {
    let mut out = String::new();
    encode(value, &mut out, None, 0)?;
    Ok(out)
}

/// `json.MarshalIndent(value, "", indent)`
pub fn marshal_indent(value: &Value, indent: &str) -> Result<String, String> {
    let mut out = String::new();
    encode(value, &mut out, Some(indent), 0)?;
    Ok(out)
}

fn newline(out: &mut String, indent: Option<&str>, depth: usize) {
    if let Some(indent) = indent {
        out.push('\n');
        for _ in 0..depth {
            out.push_str(indent);
        }
    }
}

fn encode(
    value: &Value,
    out: &mut String,
    indent: Option<&str>,
    depth: usize,
) -> Result<(), String> {
    match value {
        Value::Nil => out.push_str("null"),
        Value::Bool(b) => out.push_str(if *b { "true" } else { "false" }),
        Value::Int(i) | Value::Int64(i) | Value::Duration(i) | Value::Month(i) => {
            let _ = write!(out, "{i}");
        }
        Value::Weekday(d) => {
            let _ = write!(out, "{d}");
        }
        Value::Uint8(b) => {
            let _ = write!(out, "{b}");
        }
        Value::Float(f) => out.push_str(&encode_float(*f)?),
        Value::Str(s) => encode_string(s, out),
        Value::Bytes(b) => encode_string(&base64_encode(b), out),
        Value::Time(t) => encode_string(&t.format("2006-01-02T15:04:05.999999999Z07:00"), out),
        // A struct with no exported fields.
        Value::Location(_) | Value::DerefLocation(_) => out.push_str("{}"),
        Value::Array(_) | Value::IntArray(_) | Value::StrArray(_) | Value::Pairs(_) => {
            let items = value.as_slice().unwrap_or_default();
            if items.is_empty() {
                out.push_str("[]");
                return Ok(());
            }
            out.push('[');
            for (i, item) in items.iter().enumerate() {
                if i > 0 {
                    out.push(',');
                }
                newline(out, indent, depth + 1);
                encode(item, out, indent, depth + 1)?;
            }
            newline(out, indent, depth);
            out.push(']');
        }
        Value::Map(m) => {
            if m.is_empty() {
                out.push_str("{}");
                return Ok(());
            }
            out.push('{');
            for (i, (key, item)) in m.iter().enumerate() {
                if i > 0 {
                    out.push(',');
                }
                newline(out, indent, depth + 1);
                encode_string(key, out);
                out.push(':');
                if indent.is_some() {
                    out.push(' ');
                }
                encode(item, out, indent, depth + 1)?;
            }
            newline(out, indent, depth);
            out.push('}');
        }
        // A map with integer or string keys and an empty struct value.
        Value::IntSet(keys) => {
            let mut names: Vec<String> = keys.iter().map(|key| key.to_string()).collect();
            names.sort();
            encode_set(&names, out, indent, depth);
        }
        Value::StrSet(keys) => {
            let mut names: Vec<String> = keys.as_ref().clone();
            names.sort();
            encode_set(&names, out, indent, depth);
        }
        Value::AnyKeyMap(_) | Value::Groups(_) => {
            return Err(format!("json: unsupported type: {}", value.type_name()))
        }
        Value::Method(_) => return Err(format!("json: unsupported type: {}", value.type_name())),
    }
    Ok(())
}

/// Encodes a set-like map whose values are the empty struct.
fn encode_set(names: &[String], out: &mut String, indent: Option<&str>, depth: usize) {
    if names.is_empty() {
        out.push_str("{}");
        return;
    }
    out.push('{');
    for (i, name) in names.iter().enumerate() {
        if i > 0 {
            out.push(',');
        }
        newline(out, indent, depth + 1);
        encode_string(name, out);
        out.push(':');
        if indent.is_some() {
            out.push(' ');
        }
        out.push_str("{}");
    }
    newline(out, indent, depth);
    out.push('}');
}

/// Floats use `%f` inside a moderate range and `%e` outside it, with the
/// exponent trimmed, exactly like `encoding/json`.
fn encode_float(f: f64) -> Result<String, String> {
    if f.is_nan() {
        return Err("json: unsupported value: NaN".to_string());
    }
    if f.is_infinite() {
        return Err(format!(
            "json: unsupported value: {}",
            if f > 0.0 { "+Inf" } else { "-Inf" }
        ));
    }
    let abs = f.abs();
    if abs != 0.0 && !(1e-6..1e21).contains(&abs) {
        let mut text = format_float_e(f);
        // Clean up e-09 to e-9.
        let bytes = text.as_bytes();
        let n = bytes.len();
        if n >= 4 && bytes[n - 4] == b'e' && bytes[n - 3] == b'-' && bytes[n - 2] == b'0' {
            let last = text.pop().unwrap();
            text.pop();
            text.push(last);
        }
        Ok(text)
    } else {
        Ok(format_float_f(f))
    }
}

/// The set of ASCII bytes `encoding/json` leaves unescaped with HTML escaping
/// enabled.
fn html_safe(b: u8) -> bool {
    if b < 0x20 {
        return false;
    }
    !matches!(b, b'"' | b'\\' | b'<' | b'>' | b'&')
}

fn encode_string(s: &str, out: &mut String) {
    out.push('"');
    for c in s.chars() {
        if (c as u32) < 0x80 {
            let b = c as u8;
            if html_safe(b) {
                out.push(c);
                continue;
            }
            match b {
                b'"' | b'\\' => {
                    out.push('\\');
                    out.push(c);
                }
                b'\n' => out.push_str("\\n"),
                b'\r' => out.push_str("\\r"),
                b'\t' => out.push_str("\\t"),
                _ => {
                    let _ = write!(out, "\\u00{:02x}", b);
                }
            }
            continue;
        }
        if c == '\u{2028}' || c == '\u{2029}' {
            let _ = write!(out, "\\u202{:x}", (c as u32) & 0xF);
            continue;
        }
        out.push(c);
    }
    out.push('"');
}

const BASE64: &[u8; 64] = b"ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/";

/// `base64.StdEncoding.EncodeToString`
pub fn base64_encode(data: &[u8]) -> String {
    let mut out = String::with_capacity(data.len().div_ceil(3) * 4);
    for chunk in data.chunks(3) {
        let b0 = chunk[0] as u32;
        let b1 = *chunk.get(1).unwrap_or(&0) as u32;
        let b2 = *chunk.get(2).unwrap_or(&0) as u32;
        let n = (b0 << 16) | (b1 << 8) | b2;
        out.push(BASE64[(n >> 18) as usize & 63] as char);
        out.push(BASE64[(n >> 12) as usize & 63] as char);
        if chunk.len() > 1 {
            out.push(BASE64[(n >> 6) as usize & 63] as char);
        } else {
            out.push('=');
        }
        if chunk.len() > 2 {
            out.push(BASE64[n as usize & 63] as char);
        } else {
            out.push('=');
        }
    }
    out
}

fn base64_value(c: u8) -> Option<u32> {
    BASE64.iter().position(|b| *b == c).map(|i| i as u32)
}

/// `base64.StdEncoding.DecodeString`
pub fn base64_decode(text: &str) -> Result<Vec<u8>, String> {
    let bytes = text.as_bytes();
    let mut out = Vec::with_capacity(bytes.len() / 4 * 3);
    let mut i = 0usize;
    while i < bytes.len() {
        if bytes.len() - i < 4 {
            // Go reports the offset of the first byte of the short chunk.
            return Err(format!(
                "illegal base64 data at input byte {}",
                bytes.len() - (bytes.len() - i)
            ));
        }
        let chunk = &bytes[i..i + 4];
        let mut n: u32 = 0;
        let mut pad = 0usize;
        for (j, c) in chunk.iter().enumerate() {
            if *c == b'=' {
                if j < 2 {
                    return Err(format!("illegal base64 data at input byte {}", i + j));
                }
                pad += 1;
                n <<= 6;
                continue;
            }
            if pad > 0 {
                return Err(format!("illegal base64 data at input byte {}", i + j));
            }
            match base64_value(*c) {
                Some(v) => n = (n << 6) | v,
                None => return Err(format!("illegal base64 data at input byte {}", i + j)),
            }
        }
        out.push((n >> 16) as u8);
        if pad < 2 {
            out.push((n >> 8) as u8);
        }
        if pad < 1 {
            out.push(n as u8);
        }
        i += 4;
        if pad > 0 && i < bytes.len() {
            return Err(format!("illegal base64 data at input byte {i}"));
        }
    }
    Ok(out)
}

// ---------------------------------------------------------------------------
// Decoding
// ---------------------------------------------------------------------------

struct Decoder<'a> {
    data: &'a [u8],
    pos: usize,
    /// Keep numbers as text, like `Decoder.UseNumber`.
    use_number: bool,
}

/// A decoded JSON value before conversion.
enum Json {
    Null,
    Bool(bool),
    Number(String),
    Float(f64),
    Str(String),
    Array(Vec<Json>),
    Object(Vec<(String, Json)>),
}

impl Json {
    /// How `cmd/expr` names the kind in its environment error message.
    fn kind(&self) -> &'static str {
        match self {
            Json::Null => "null",
            Json::Bool(_) => "a boolean",
            Json::Number(_) | Json::Float(_) => "a number",
            Json::Str(_) => "a string",
            _ => "an array",
        }
    }
}

fn quote_char(c: u8) -> String {
    match c {
        b'\'' => "'\\''".to_string(),
        b'"' => "'\"'".to_string(),
        b'\\' => "'\\\\'".to_string(),
        c if (0x20..0x7f).contains(&c) => format!("'{}'", c as char),
        b'\n' => "'\\n'".to_string(),
        b'\r' => "'\\r'".to_string(),
        b'\t' => "'\\t'".to_string(),
        c => format!("'\\x{:02x}'", c),
    }
}

impl<'a> Decoder<'a> {
    fn new(data: &'a [u8], use_number: bool) -> Self {
        Decoder {
            data,
            pos: 0,
            use_number,
        }
    }

    fn skip_space(&mut self) {
        while self.pos < self.data.len()
            && matches!(self.data[self.pos], b' ' | b'\t' | b'\n' | b'\r')
        {
            self.pos += 1;
        }
    }

    fn peek(&self) -> Option<u8> {
        self.data.get(self.pos).copied()
    }

    fn value(&mut self) -> Result<Json, String> {
        self.skip_space();
        let c = self.peek().ok_or("unexpected end of JSON input")?;
        match c {
            b'{' => self.object(),
            b'[' => self.array(),
            b'"' => self.string().map(Json::Str),
            b't' => self.literal("true").map(|_| Json::Bool(true)),
            b'f' => self.literal("false").map(|_| Json::Bool(false)),
            b'n' => self.literal("null").map(|_| Json::Null),
            b'-' | b'0'..=b'9' => self.number(),
            c => Err(format!(
                "invalid character {} looking for beginning of value",
                quote_char(c)
            )),
        }
    }

    fn literal(&mut self, text: &str) -> Result<(), String> {
        if self.data[self.pos..].starts_with(text.as_bytes()) {
            self.pos += text.len();
            return Ok(());
        }
        // Report the first mismatching character, like Go's scanner.
        for (i, expected) in text.bytes().enumerate() {
            match self.data.get(self.pos + i) {
                None => return Err("unexpected end of JSON input".to_string()),
                Some(actual) if *actual != expected => {
                    return Err(format!(
                        "invalid character {} in literal {} (expecting {})",
                        quote_char(*actual),
                        text,
                        quote_char(expected)
                    ))
                }
                Some(_) => {}
            }
        }
        Err("unexpected end of JSON input".to_string())
    }

    fn number(&mut self) -> Result<Json, String> {
        let start = self.pos;
        if self.peek() == Some(b'-') {
            self.pos += 1;
        }
        while matches!(self.peek(), Some(b'0'..=b'9')) {
            self.pos += 1;
        }
        if self.peek() == Some(b'.') {
            self.pos += 1;
            while matches!(self.peek(), Some(b'0'..=b'9')) {
                self.pos += 1;
            }
        }
        if matches!(self.peek(), Some(b'e') | Some(b'E')) {
            self.pos += 1;
            if matches!(self.peek(), Some(b'+') | Some(b'-')) {
                self.pos += 1;
            }
            while matches!(self.peek(), Some(b'0'..=b'9')) {
                self.pos += 1;
            }
        }
        let text = String::from_utf8_lossy(&self.data[start..self.pos]).into_owned();
        if !is_valid_json_number(&text) {
            let c = self.data.get(start).copied().unwrap_or(b' ');
            return Err(format!(
                "invalid character {} in numeric literal",
                quote_char(c)
            ));
        }
        if self.use_number {
            return Ok(Json::Number(text));
        }
        match text.parse::<f64>() {
            Ok(f) if f.is_finite() => Ok(Json::Float(f)),
            _ => Err(format!(
                "json: cannot unmarshal number {text} into Go value of type float64"
            )),
        }
    }

    fn string(&mut self) -> Result<String, String> {
        self.pos += 1; // the opening quote
        let mut out = String::new();
        loop {
            let c = self.peek().ok_or("unexpected end of JSON input")?;
            match c {
                b'"' => {
                    self.pos += 1;
                    return Ok(out);
                }
                b'\\' => {
                    self.pos += 1;
                    let e = self.peek().ok_or("unexpected end of JSON input")?;
                    self.pos += 1;
                    match e {
                        b'"' => out.push('"'),
                        b'\\' => out.push('\\'),
                        b'/' => out.push('/'),
                        b'b' => out.push('\u{8}'),
                        b'f' => out.push('\u{c}'),
                        b'n' => out.push('\n'),
                        b'r' => out.push('\r'),
                        b't' => out.push('\t'),
                        b'u' => {
                            let hi = self.hex4()?;
                            let code = if (0xD800..0xDC00).contains(&hi) {
                                if self.data[self.pos..].starts_with(b"\\u") {
                                    let save = self.pos;
                                    self.pos += 2;
                                    let lo = self.hex4()?;
                                    if (0xDC00..0xE000).contains(&lo) {
                                        0x10000 + ((hi - 0xD800) << 10) + (lo - 0xDC00)
                                    } else {
                                        self.pos = save;
                                        0xFFFD
                                    }
                                } else {
                                    0xFFFD
                                }
                            } else if (0xDC00..0xE000).contains(&hi) {
                                0xFFFD
                            } else {
                                hi
                            };
                            out.push(char::from_u32(code).unwrap_or('\u{fffd}'));
                        }
                        other => {
                            return Err(format!(
                                "invalid character {} in string escape code",
                                quote_char(other)
                            ))
                        }
                    }
                }
                c if c < 0x20 => {
                    return Err(format!(
                        "invalid character {} in string literal",
                        quote_char(c)
                    ))
                }
                _ => {
                    let rest = &self.data[self.pos..];
                    let text = String::from_utf8_lossy(rest);
                    let ch = text.chars().next().unwrap_or('\u{fffd}');
                    out.push(ch);
                    self.pos += ch.len_utf8().min(rest.len());
                }
            }
        }
    }

    fn hex4(&mut self) -> Result<u32, String> {
        let mut value = 0u32;
        for _ in 0..4 {
            let c = self.peek().ok_or("unexpected end of JSON input")?;
            let digit = match c {
                b'0'..=b'9' => (c - b'0') as u32,
                b'a'..=b'f' => (c - b'a' + 10) as u32,
                b'A'..=b'F' => (c - b'A' + 10) as u32,
                _ => {
                    return Err(format!(
                        "invalid character {} in \\u hexadecimal character escape",
                        quote_char(c)
                    ))
                }
            };
            value = value * 16 + digit;
            self.pos += 1;
        }
        Ok(value)
    }

    fn array(&mut self) -> Result<Json, String> {
        self.pos += 1;
        let mut items = Vec::new();
        self.skip_space();
        if self.peek() == Some(b']') {
            self.pos += 1;
            return Ok(Json::Array(items));
        }
        loop {
            items.push(self.value()?);
            self.skip_space();
            match self.peek() {
                Some(b',') => self.pos += 1,
                Some(b']') => {
                    self.pos += 1;
                    return Ok(Json::Array(items));
                }
                Some(c) => {
                    return Err(format!(
                        "invalid character {} after array element",
                        quote_char(c)
                    ))
                }
                None => return Err("unexpected end of JSON input".to_string()),
            }
        }
    }

    fn object(&mut self) -> Result<Json, String> {
        self.pos += 1;
        let mut items: Vec<(String, Json)> = Vec::new();
        self.skip_space();
        if self.peek() == Some(b'}') {
            self.pos += 1;
            return Ok(Json::Object(items));
        }
        loop {
            self.skip_space();
            match self.peek() {
                Some(b'"') => {}
                Some(c) => {
                    return Err(format!(
                        "invalid character {} looking for beginning of object key string",
                        quote_char(c)
                    ))
                }
                None => return Err("unexpected end of JSON input".to_string()),
            }
            let key = self.string()?;
            self.skip_space();
            match self.peek() {
                Some(b':') => self.pos += 1,
                Some(c) => {
                    return Err(format!(
                        "invalid character {} after object key",
                        quote_char(c)
                    ))
                }
                None => return Err("unexpected end of JSON input".to_string()),
            }
            let value = self.value()?;
            match items.iter_mut().find(|(k, _)| *k == key) {
                Some(slot) => slot.1 = value,
                None => items.push((key, value)),
            }
            self.skip_space();
            match self.peek() {
                Some(b',') => self.pos += 1,
                Some(b'}') => {
                    self.pos += 1;
                    return Ok(Json::Object(items));
                }
                Some(c) => {
                    return Err(format!(
                        "invalid character {} after object key:value pair",
                        quote_char(c)
                    ))
                }
                None => return Err("unexpected end of JSON input".to_string()),
            }
        }
    }
}

fn is_valid_json_number(text: &str) -> bool {
    let bytes = text.as_bytes();
    let mut i = 0usize;
    if i < bytes.len() && bytes[i] == b'-' {
        i += 1;
    }
    let digits_start = i;
    while i < bytes.len() && bytes[i].is_ascii_digit() {
        i += 1;
    }
    if i == digits_start {
        return false;
    }
    // No leading zeros.
    if bytes[digits_start] == b'0' && i - digits_start > 1 {
        return false;
    }
    if i < bytes.len() && bytes[i] == b'.' {
        i += 1;
        let frac_start = i;
        while i < bytes.len() && bytes[i].is_ascii_digit() {
            i += 1;
        }
        if i == frac_start {
            return false;
        }
    }
    if i < bytes.len() && (bytes[i] == b'e' || bytes[i] == b'E') {
        i += 1;
        if i < bytes.len() && (bytes[i] == b'+' || bytes[i] == b'-') {
            i += 1;
        }
        let exp_start = i;
        while i < bytes.len() && bytes[i].is_ascii_digit() {
            i += 1;
        }
        if i == exp_start {
            return false;
        }
    }
    i == bytes.len()
}

/// `json.Unmarshal` into `any`: every number becomes a `float64`.
pub fn unmarshal(text: &str) -> Result<Value, String> {
    let mut decoder = Decoder::new(text.as_bytes(), false);
    let value = decoder.value()?;
    decoder.skip_space();
    if let Some(c) = decoder.peek() {
        return Err(format!(
            "invalid character {} after top-level value",
            quote_char(c)
        ));
    }
    Ok(to_value(value))
}

fn to_value(json: Json) -> Value {
    match json {
        Json::Null => Value::Nil,
        Json::Bool(b) => Value::Bool(b),
        Json::Float(f) => Value::Float(f),
        Json::Number(text) => Value::Float(text.parse().unwrap_or(0.0)),
        Json::Str(s) => Value::string(s),
        Json::Array(items) => Value::array(items.into_iter().map(to_value).collect()),
        Json::Object(items) => {
            let mut map = StringMap::new();
            for (key, item) in items {
                map.insert(key, to_value(item));
            }
            Value::map(map)
        }
    }
}

/// Reads the one JSON object that forms the environment, like `decodeEnv` of
/// `cmd/expr`: integral numbers that fit a Go `int` become `int`, all other
/// numbers become `float64`.
pub fn decode_env(text: &str) -> Result<StringMap, String> {
    let mut decoder = Decoder::new(text.as_bytes(), true);
    let value = decoder.value()?;
    decoder.skip_space();
    if decoder.peek().is_some() {
        return Err("unexpected data after the JSON value".to_string());
    }
    let Json::Object(items) = value else {
        return Err(format!(
            "the environment must be a JSON object, not {}",
            value.kind()
        ));
    };
    let mut map = StringMap::new();
    for (key, item) in items {
        map.insert(key, convert_env_value(item)?);
    }
    Ok(map)
}

fn convert_env_value(json: Json) -> Result<Value, String> {
    match json {
        Json::Null => Ok(Value::Nil),
        Json::Bool(b) => Ok(Value::Bool(b)),
        Json::Str(s) => Ok(Value::string(s)),
        Json::Float(f) => Ok(Value::Float(f)),
        Json::Number(text) => {
            if !text.contains(['.', 'e', 'E']) {
                if let Ok(i) = text.parse::<i64>() {
                    return Ok(Value::Int(i));
                }
            }
            match text.parse::<f64>() {
                Ok(f) if f.is_finite() && (f != 0.0 || is_zero_literal(&text)) => {
                    Ok(Value::Float(f))
                }
                _ => Err(format!("number {text} is out of range")),
            }
        }
        Json::Array(items) => {
            let mut out = Vec::with_capacity(items.len());
            for item in items {
                out.push(convert_env_value(item)?);
            }
            Ok(Value::array(out))
        }
        Json::Object(items) => {
            let mut map = StringMap::new();
            for (key, item) in items {
                map.insert(key, convert_env_value(item)?);
            }
            Ok(Value::map(map))
        }
    }
}

/// True when the literal really denotes zero, so a parsed zero is exact rather
/// than an underflow that Go would report as out of range.
fn is_zero_literal(text: &str) -> bool {
    !text
        .split(['e', 'E'])
        .next()
        .unwrap_or("")
        .bytes()
        .any(|c| c.is_ascii_digit() && c != b'0')
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn marshals_like_go() {
        let mut map = StringMap::new();
        map.insert("b".into(), Value::array(vec![Value::Int(1), Value::Int(2)]));
        map.insert("a".into(), Value::Int(1));
        map.insert("c".into(), Value::Nil);
        assert_eq!(
            marshal(&Value::map(map)).unwrap(),
            r#"{"a":1,"b":[1,2],"c":null}"#
        );
        assert_eq!(marshal(&Value::Float(1.5)).unwrap(), "1.5");
        assert_eq!(marshal(&Value::Float(1e21)).unwrap(), "1e+21");
        assert_eq!(marshal(&Value::Float(1e-7)).unwrap(), "1e-7");
        assert_eq!(
            marshal(&Value::string("<a>&")).unwrap(),
            r#""\u003ca\u003e\u0026""#
        );
        assert_eq!(
            marshal(&Value::Float(f64::INFINITY)),
            Err("json: unsupported value: +Inf".to_string())
        );
    }

    #[test]
    fn decodes_env_numbers_like_go() {
        let env = decode_env(r#"{"i":1,"f":1.5,"e":1e2,"s":"x","b":true,"n":null}"#).unwrap();
        assert!(matches!(env["i"], Value::Int(1)));
        assert!(matches!(env["f"], Value::Float(_)));
        assert!(matches!(env["e"], Value::Float(_)));
        assert!(matches!(env["s"], Value::Str(_)));
        assert!(matches!(env["b"], Value::Bool(true)));
        assert!(matches!(env["n"], Value::Nil));
    }

    #[test]
    fn reports_go_syntax_errors() {
        assert_eq!(
            decode_env("x"),
            Err("invalid character 'x' looking for beginning of value".to_string())
        );
        assert_eq!(
            decode_env("[1]"),
            Err("the environment must be a JSON object, not an array".to_string())
        );
        assert_eq!(
            decode_env("1"),
            Err("the environment must be a JSON object, not a number".to_string())
        );
        assert_eq!(
            decode_env(""),
            Err("unexpected end of JSON input".to_string())
        );
    }

    #[test]
    fn base64_round_trips() {
        assert_eq!(base64_encode(b"hello"), "aGVsbG8=");
        assert_eq!(base64_decode("aGVsbG8=").unwrap(), b"hello".to_vec());
        assert!(base64_decode("!!!!").is_err());
    }
}
