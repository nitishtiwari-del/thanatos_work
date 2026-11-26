//! JSON serialization that matches Python's `json.dumps`, including its float
//! repr and its `ensure_ascii` escaping.

use crate::db::value::{PyValue, Value};

/// Python's `repr()` of a float, which is what `json.dumps` writes.
pub fn py_float_repr(value: f64) -> String {
    if value.is_nan() {
        return "NaN".to_string();
    }
    if value.is_infinite() {
        return if value > 0.0 {
            "Infinity".to_string()
        } else {
            "-Infinity".to_string()
        };
    }
    // `{:e}` gives the shortest round-tripping digits plus an exponent.
    let sci = format!("{:e}", value);
    let (mantissa, exponent) = sci.split_once('e').unwrap();
    let exponent: i32 = exponent.parse().unwrap();
    let negative = mantissa.starts_with('-');
    let mantissa = mantissa.trim_start_matches('-');
    let digits: String = mantissa.chars().filter(|c| *c != '.').collect();
    let digits = digits.trim_end_matches('0');
    let digits = if digits.is_empty() { "0" } else { digits };
    // decpt: the value is 0.<digits> * 10^decpt
    let decpt = exponent + 1;

    let body = if digits == "0" {
        "0.0".to_string()
    } else if decpt <= -4 || decpt > 16 {
        let mut out = String::new();
        out.push_str(&digits[..1]);
        if digits.len() > 1 {
            out.push('.');
            out.push_str(&digits[1..]);
        }
        let exp = decpt - 1;
        out.push('e');
        out.push(if exp < 0 { '-' } else { '+' });
        out.push_str(&format!("{:02}", exp.abs()));
        out
    } else if decpt <= 0 {
        format!("0.{}{}", "0".repeat((-decpt) as usize), digits)
    } else if (decpt as usize) >= digits.len() {
        format!("{}{}.0", digits, "0".repeat(decpt as usize - digits.len()))
    } else {
        format!("{}.{}", &digits[..decpt as usize], &digits[decpt as usize..])
    };
    if negative {
        format!("-{}", body)
    } else {
        body
    }
}

fn escape_string(s: &str, ensure_ascii: bool, out: &mut String) {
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
            c if ensure_ascii && (c as u32) > 0x7e => {
                let code = c as u32;
                if code > 0xffff {
                    let code = code - 0x10000;
                    out.push_str(&format!("\\u{:04x}", 0xd800 + (code >> 10)));
                    out.push_str(&format!("\\u{:04x}", 0xdc00 + (code & 0x3ff)));
                } else {
                    out.push_str(&format!("\\u{:04x}", code));
                }
            }
            c => out.push(c),
        }
    }
    out.push('"');
}

fn write_py(value: &PyValue, ensure_ascii: bool, out: &mut String) {
    match value {
        PyValue::None => out.push_str("null"),
        PyValue::Bool(b) => out.push_str(if *b { "true" } else { "false" }),
        PyValue::Int(i) => out.push_str(&i.to_string()),
        PyValue::BigInt(digits) => out.push_str(digits),
        PyValue::Float(f) => out.push_str(&py_float_repr(*f)),
        PyValue::Str(s) => escape_string(s, ensure_ascii, out),
        // `default=repr` is used for values json cannot serialize.
        PyValue::Bytes(b) => escape_string(&bytes_repr(b), ensure_ascii, out),
        PyValue::List(items) => {
            out.push('[');
            for (i, item) in items.iter().enumerate() {
                if i > 0 {
                    out.push_str(", ");
                }
                write_py(item, ensure_ascii, out);
            }
            out.push(']');
        }
        PyValue::Dict(items) => {
            out.push('{');
            for (i, (key, item)) in items.iter().enumerate() {
                if i > 0 {
                    out.push_str(", ");
                }
                escape_string(key, ensure_ascii, out);
                out.push_str(": ");
                write_py(item, ensure_ascii, out);
            }
            out.push('}');
        }
    }
}

/// Python's `repr()` of a bytes object.
fn bytes_repr(value: &[u8]) -> String {
    let mut out = String::from("b'");
    for b in value {
        match *b {
            b'\\' => out.push_str("\\\\"),
            b'\'' => out.push_str("\\'"),
            b'\n' => out.push_str("\\n"),
            b'\r' => out.push_str("\\r"),
            b'\t' => out.push_str("\\t"),
            0x20..=0x7e => out.push(*b as char),
            other => out.push_str(&format!("\\x{:02x}", other)),
        }
    }
    out.push('\'');
    out
}

/// `json.dumps(value, ensure_ascii=False)`, used when storing nested JSON.
pub fn dumps_compact_unicode(value: &PyValue) -> String {
    let mut out = String::new();
    write_py(value, false, &mut out);
    out
}

/// `json.dumps(value)` with the default settings.
pub fn dumps(value: &PyValue) -> String {
    let mut out = String::new();
    write_py(value, true, &mut out);
    out
}

/// A value from a query result, serialized the way `output_rows` does it.
pub fn write_sql_value(value: &Value, out: &mut String) {
    match value {
        Value::Null => out.push_str("null"),
        Value::Int(i) => out.push_str(&i.to_string()),
        Value::BigInt(digits) => out.push_str(digits),
        Value::Real(f) => out.push_str(&py_float_repr(*f)),
        Value::Text(s) => escape_string(s, true, out),
        Value::Blob(b) => {
            // json_binary() in cli.py
            out.push_str("{\"$base64\": true, \"encoded\": ");
            let encoded = base64_encode(b);
            escape_string(&encoded, true, out);
            out.push('}');
        }
    }
}

pub fn base64_encode(data: &[u8]) -> String {
    use base64::Engine;
    base64::engine::general_purpose::STANDARD.encode(data)
}

pub fn base64_decode(data: &str) -> Option<Vec<u8>> {
    use base64::Engine;
    base64::engine::general_purpose::STANDARD.decode(data).ok()
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn float_repr_matches_python() {
        assert_eq!(py_float_repr(4.0), "4.0");
        assert_eq!(py_float_repr(5.5), "5.5");
        assert_eq!(py_float_repr(1e16), "1e+16");
        assert_eq!(py_float_repr(1e-5), "1e-05");
        assert_eq!(py_float_repr(0.0001), "0.0001");
        assert_eq!(py_float_repr(-2.5), "-2.5");
        assert_eq!(py_float_repr(0.0), "0.0");
        assert_eq!(py_float_repr(1234567890123456.0), "1234567890123456.0");
    }
}
