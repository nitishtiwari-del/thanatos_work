// Copyright (c) 2009-2015, Kevin Decker <kpdecker@gmail.com>
// All rights reserved. BSD-3-Clause; see LICENSE.

//! JavaScript numbers: every number the library computes with is an IEEE-754 double, and the
//! library converts option values with `ToNumber` and prints numbers with `Number::toString`.

use super::error::{JsError, JsResult};
use super::string::{is_js_whitespace, JsStr};
use super::value::Value;

/// `Number.isInteger(value)` for a number.
pub fn is_integer(value: f64) -> bool {
    value.is_finite() && value.fract() == 0.0
}

/// `Number.isSafeInteger(value)` for a number.
pub fn is_safe_integer(value: f64) -> bool {
    is_integer(value) && value.abs() <= 9_007_199_254_740_991.0
}

/// `ToIntegerOrInfinity(value)`, which `Array.prototype.slice` applies to its arguments.
pub fn to_integer_or_infinity(value: f64) -> f64 {
    if value.is_nan() {
        0.0
    } else if value.is_infinite() {
        value
    } else {
        value.trunc()
    }
}

/// `Math.min(left, right)`, which gives NaN when either argument is NaN.
pub fn math_min(left: f64, right: f64) -> f64 {
    if left.is_nan() || right.is_nan() {
        f64::NAN
    } else if right < left {
        right
    } else {
        left
    }
}

/// `Math.max(left, right)`, which gives NaN when either argument is NaN.
pub fn math_max(left: f64, right: f64) -> f64 {
    if left.is_nan() || right.is_nan() {
        f64::NAN
    } else if right > left {
        right
    } else {
        left
    }
}

/// `String(value)` for a number, i.e. `Number::toString` with radix 10.
pub fn number_to_string(value: f64) -> String {
    if value.is_nan() {
        return "NaN".to_string();
    }
    if value == 0.0 {
        return "0".to_string();
    }
    if value < 0.0 {
        return format!("-{}", number_to_string(-value));
    }
    if value.is_infinite() {
        return "Infinity".to_string();
    }

    // Rust's exponential formatting without a precision gives the shortest digits that round-trip,
    // which is what the specification's `s` and `n` are defined from.
    let formatted = format!("{value:e}");
    let (mantissa, exponent) = formatted
        .split_once('e')
        .unwrap_or((formatted.as_str(), "0"));
    let digits: String = mantissa.chars().filter(|c| c.is_ascii_digit()).collect();
    let digits = digits.trim_end_matches('0');
    let digits = if digits.is_empty() { "0" } else { digits };
    let k = digits.len() as i64;
    let n = exponent.parse::<i64>().unwrap_or(0) + 1;

    if k <= n && n <= 21 {
        let mut out = digits.to_string();
        out.push_str(&"0".repeat((n - k) as usize));
        out
    } else if 0 < n && n <= 21 {
        format!("{}.{}", &digits[..n as usize], &digits[n as usize..])
    } else if -6 < n && n <= 0 {
        format!("0.{}{}", "0".repeat((-n) as usize), digits)
    } else {
        let exponent = n - 1;
        let sign = if exponent >= 0 { "+" } else { "-" };
        let mantissa = if k == 1 {
            digits.to_string()
        } else {
            format!("{}.{}", &digits[..1], &digits[1..])
        };
        format!("{mantissa}e{sign}{}", exponent.abs())
    }
}

/// `ToNumber(string)`: the string is trimmed and must be a complete numeric literal.
pub fn string_to_number(text: &JsStr) -> f64 {
    let units = text.units();
    let mut start = 0;
    let mut end = units.len();
    while start < end && is_js_whitespace(units[start]) {
        start += 1;
    }
    while end > start && is_js_whitespace(units[end - 1]) {
        end -= 1;
    }
    if start == end {
        return 0.0;
    }
    let text: String = match String::from_utf16(&units[start..end]) {
        Ok(text) => text,
        Err(_) => return f64::NAN,
    };
    parse_numeric_literal(&text)
}

fn parse_numeric_literal(text: &str) -> f64 {
    let (sign, rest) = match text.strip_prefix('-') {
        Some(rest) => (-1.0, rest),
        None => (1.0, text.strip_prefix('+').unwrap_or(text)),
    };
    if rest == "Infinity" {
        return sign * f64::INFINITY;
    }
    if sign == 1.0 && !text.starts_with('+') {
        if let Some(value) = parse_radix_literal(rest) {
            return value;
        }
    }
    if !is_decimal_literal(rest) {
        return f64::NAN;
    }
    match rest.parse::<f64>() {
        Ok(value) => sign * value,
        Err(_) => f64::NAN,
    }
}

fn parse_radix_literal(text: &str) -> Option<f64> {
    let (radix, digits) = match text.get(..2)? {
        "0x" | "0X" => (16, &text[2..]),
        "0o" | "0O" => (8, &text[2..]),
        "0b" | "0B" => (2, &text[2..]),
        _ => return None,
    };
    if digits.is_empty() || !digits.chars().all(|c| c.is_digit(radix)) {
        return Some(f64::NAN);
    }
    let mut value = 0.0f64;
    for c in digits.chars() {
        value = value * f64::from(radix) + f64::from(c.to_digit(radix).unwrap_or(0));
    }
    Some(value)
}

/// Whether the text is a `StrUnsignedDecimalLiteral` (so that Rust's parser, which also accepts
/// `inf` and `nan`, is only used on strings JavaScript accepts).
fn is_decimal_literal(text: &str) -> bool {
    let bytes = text.as_bytes();
    let mut i = 0;
    let mut digits = 0;
    while i < bytes.len() && bytes[i].is_ascii_digit() {
        i += 1;
        digits += 1;
    }
    if i < bytes.len() && bytes[i] == b'.' {
        i += 1;
        while i < bytes.len() && bytes[i].is_ascii_digit() {
            i += 1;
            digits += 1;
        }
    }
    if digits == 0 {
        return false;
    }
    if i < bytes.len() && (bytes[i] == b'e' || bytes[i] == b'E') {
        i += 1;
        if i < bytes.len() && (bytes[i] == b'+' || bytes[i] == b'-') {
            i += 1;
        }
        let mut exponent_digits = 0;
        while i < bytes.len() && bytes[i].is_ascii_digit() {
            i += 1;
            exponent_digits += 1;
        }
        if exponent_digits == 0 {
            return false;
        }
    }
    i == bytes.len()
}

/// `ToNumber(value)`, as the library's arithmetic, comparisons and `Math.min` apply it to option
/// values.
pub fn to_number(value: &Value) -> JsResult<f64> {
    Ok(match value {
        Value::Undefined => f64::NAN,
        Value::Null => 0.0,
        Value::Bool(flag) => {
            if *flag {
                1.0
            } else {
                0.0
            }
        }
        Value::Number(number) => *number,
        Value::String(text) => string_to_number(text),
        Value::Array(_) | Value::Object(_) => string_to_number(&to_primitive_string(value)?),
    })
}

/// `ToPrimitive(value, string)` for the values a JSON request can carry: arrays stringify as
/// `Array.prototype.join`, and objects as `Object.prototype.toString` unless they carry a
/// non-callable `toString` of their own, in which case the conversion throws.
pub fn to_primitive_string(value: &Value) -> JsResult<JsStr> {
    match value {
        Value::Array(items) => {
            let mut out = JsStr::new();
            for (index, item) in items.iter().enumerate() {
                if index > 0 {
                    out.push_str(",");
                }
                match item {
                    Value::Undefined | Value::Null => {}
                    other => out.push(&to_primitive_string(other)?),
                }
            }
            Ok(out)
        }
        Value::Object(object) => {
            if object.has_own("toString") {
                // A `toString` a JSON request can carry is never callable, so
                // `OrdinaryToPrimitive` runs out of methods to try.
                Err(JsError::type_error(
                    "Cannot convert object to primitive value",
                ))
            } else {
                Ok(JsStr::from("[object Object]"))
            }
        }
        Value::Undefined => Ok(JsStr::from("undefined")),
        Value::Null => Ok(JsStr::from("null")),
        Value::Bool(flag) => Ok(JsStr::from(if *flag { "true" } else { "false" })),
        Value::Number(number) => Ok(JsStr::from(number_to_string(*number))),
        Value::String(text) => Ok(text.clone()),
    }
}
