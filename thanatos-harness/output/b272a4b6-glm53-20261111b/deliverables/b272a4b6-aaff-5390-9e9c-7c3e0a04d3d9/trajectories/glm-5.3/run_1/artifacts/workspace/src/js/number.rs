// Copyright (c) 2009-2015, Kevin Decker <kpdecker@gmail.com>
// All rights reserved. BSD-3-Clause; see ./LICENSE.
//
//! JavaScript number semantics: `ToNumber`, which the library applies to option
//! values, and `Number::toString`, which string concatenation and `JSON.stringify`
//! use to print numbers.

use super::unicode::{is_js_whitespace, is_line_terminator};
use super::{JsString, JsValue};

/// `ToNumber(value)`.
pub fn to_number(value: &JsValue) -> f64 {
    match value {
        JsValue::Undefined => f64::NAN,
        JsValue::Null => 0.0,
        JsValue::Bool(b) => {
            if *b {
                1.0
            } else {
                0.0
            }
        }
        JsValue::Number(n) => *n,
        JsValue::Str(s) => string_to_number(s),
        // ToPrimitive of a plain object or array yields its string value, which is
        // then converted.
        JsValue::Object(_) | JsValue::Array(_) => string_to_number(&to_string_value(value)),
    }
}

/// `ToNumber` on a string, per `StringToNumber`.
pub fn string_to_number(s: &JsString) -> f64 {
    let text = trim_for_number(s);
    if text.is_empty() {
        return 0.0;
    }
    let units = text.as_units();
    let (sign, body) = match units[0] {
        0x2B => (1.0, &units[1..]),  // +
        0x2D => (-1.0, &units[1..]), // -
        _ => (1.0, units),
    };
    if body.is_empty() {
        return f64::NAN;
    }
    // The sign only applies to decimal literals, and `Infinity`.
    if *body == "Infinity".encode_utf16().collect::<Vec<u16>>()[..] {
        return sign * f64::INFINITY;
    }
    if body[0] == 0x30 {
        // 0
        if body.len() >= 2 {
            let (radix, digits) = match body[1] {
                0x78 | 0x58 => (16, &body[2..]), // x or X
                0x6F | 0x4F => (8, &body[2..]),  // o or O
                0x62 | 0x42 => (2, &body[2..]),  // b or B
                _ => (0, &body[0..0]),           // fall through to decimal below
            };
            if radix != 0 {
                if digits.is_empty() {
                    return f64::NAN;
                }
                for &d in digits {
                    let digit = match d {
                        0x30..=0x39 => (d - 0x30) as u32,
                        0x41..=0x46 => (d - 0x41) as u32 + 10,
                        0x61..=0x66 => (d - 0x61) as u32 + 10,
                        _ => return f64::NAN,
                    };
                    if digit >= radix {
                        return f64::NAN;
                    }
                }
                // The literal's value is the exact integer the digits spell, which
                // fits a 128-bit integer for anything but absurdly many digits.
                return sign * radix_literal(digits, radix as u128);
            }
        }
    }
    sign * decimal_literal(body)
}

/// The value of a `0x`, `0o` or `0b` literal's digits: the exact integer, accumulated
/// in floating point once 128 bits cannot hold it.
fn radix_literal(digits: &[u16], radix: u128) -> f64 {
    let mut exact: u128 = 0;
    for (i, &d) in digits.iter().enumerate() {
        let digit = match d {
            0x30..=0x39 => (d - 0x30) as u128,
            0x41..=0x46 => (d - 0x41) as u128 + 10,
            0x61..=0x66 => (d - 0x61) as u128 + 10,
            _ => 0,
        };
        match exact.checked_mul(radix).and_then(|v| v.checked_add(digit)) {
            Some(value) => exact = value,
            None => {
                // More digits than 128 bits can hold: the value is beyond every
                // finite double this could still be meaningful for, so accumulate the
                // remaining digits in floating point.
                let mut value = exact as f64;
                for &d in &digits[i..] {
                    let digit = match d {
                        0x30..=0x39 => (d - 0x30) as f64,
                        0x41..=0x46 => (d - 0x41) as f64 + 10.0,
                        0x61..=0x66 => (d - 0x61) as f64 + 10.0,
                        _ => 0.0,
                    };
                    value = value * radix as f64 + digit;
                }
                return value;
            }
        }
    }
    exact as f64
}

/// A `StrDecimalLiteral`: `[digits][.digits][(e|E)[+|-]digits]`.
fn decimal_literal(units: &[u16]) -> f64 {
    let mut i = 0;
    let mut digits = String::new();
    let mut seen_digit = false;
    while i < units.len() && (0x30..=0x39).contains(&units[i]) {
        digits.push(units[i] as u8 as char);
        i += 1;
        seen_digit = true;
    }
    if i < units.len() && units[i] == 0x2E {
        // .
        i += 1;
        digits.push('.');
        while i < units.len() && (0x30..=0x39).contains(&units[i]) {
            digits.push(units[i] as u8 as char);
            i += 1;
            seen_digit = true;
        }
    }
    if !seen_digit {
        return f64::NAN;
    }
    if i < units.len() && (units[i] == 0x65 || units[i] == 0x45) {
        i += 1;
        let mut exponent = String::from("e");
        if i < units.len() && (units[i] == 0x2B || units[i] == 0x2D) {
            exponent.push(units[i] as u8 as char);
            i += 1;
        }
        let mut seen_exp_digit = false;
        while i < units.len() && (0x30..=0x39).contains(&units[i]) {
            exponent.push(units[i] as u8 as char);
            i += 1;
            seen_exp_digit = true;
        }
        if !seen_exp_digit {
            return f64::NAN;
        }
        digits.push_str(&exponent);
    }
    if i != units.len() {
        return f64::NAN;
    }
    digits.parse::<f64>().unwrap_or(f64::NAN)
}

/// Trims JavaScript white space and line terminators from both ends, as `TrimString`
/// does for numbers.
fn trim_for_number(s: &JsString) -> JsString {
    let units = s.as_units();
    let start = units
        .iter()
        .position(|&u| !(is_js_whitespace(u) || is_line_terminator(u)))
        .unwrap_or(units.len());
    let end = units
        .iter()
        .rposition(|&u| !(is_js_whitespace(u) || is_line_terminator(u)))
        .map(|i| i + 1)
        .unwrap_or(start);
    s.slice(start, end)
}

/// `ToInt32(value)`: the truncating conversion that `String.prototype.repeat` and the
/// like apply.
pub fn to_int32(value: &JsValue) -> i32 {
    let n = to_number(value);
    if !n.is_finite() || n == 0.0 {
        return 0;
    }
    let truncated = n.trunc();
    let modulo = (truncated - 4294967296.0 * (truncated / 4294967296.0).floor()) as u64;
    let wrapped = modulo % 4294967296;
    if wrapped >= 2147483648 {
        (wrapped as i64 - 4294967296) as i32
    } else {
        wrapped as i32
    }
}

/// `ToString(value)`, the conversion that string concatenation and `ToNumber` of
/// objects and arrays apply: objects give `[object Object]`, arrays give their
/// elements joined by commas with `null` and `undefined` as empty strings.
pub fn to_string_value(value: &JsValue) -> JsString {
    match value {
        JsValue::Undefined => JsString::from("undefined"),
        JsValue::Null => JsString::from("null"),
        JsValue::Bool(b) => JsString::from(if *b { "true" } else { "false" }),
        JsValue::Number(n) => number_to_string(*n),
        JsValue::Str(s) => s.clone(),
        JsValue::Object(_) => JsString::from("[object Object]"),
        JsValue::Array(items) => {
            let mut out = JsString::new();
            for (i, item) in items.iter().enumerate() {
                if i > 0 {
                    out.push_unit(b',' as u16);
                }
                if matches!(item, JsValue::Undefined | JsValue::Null) {
                    continue;
                }
                out.push(&to_string_value(item));
            }
            out
        }
    }
}

/// `Number::toString(n)`, the format in which JavaScript prints numbers.
pub fn number_to_string(n: f64) -> JsString {
    if n.is_nan() {
        return JsString::from("NaN");
    }
    if n == 0.0 {
        return JsString::from("0");
    }
    if n < 0.0 {
        return JsString::from("-").concat(&number_to_string(-n));
    }
    if n.is_infinite() {
        return JsString::from("Infinity");
    }
    // The shortest round-tripping decimal digits of `n`, and the position of the
    // decimal point, as Rust's LowerExp formatting of `f64` yields them.
    let exp = format!("{:e}", n);
    let (mantissa, exponent) = exp.split_once('e').expect("LowerExp has an exponent");
    let exponent: i32 = exponent.parse().expect("LowerExp has an integer exponent");
    let digits: String = mantissa
        .chars()
        .filter(|c| *c != '.' && *c != '-')
        .collect();
    let k = digits.len() as i32;
    // `digits` times 10^(n - k) is `n`, so `n` is the decimal point position.
    let point = exponent + 1;

    let mut out = String::new();
    if point >= k && point <= 21 {
        // Just digits, followed by zeros.
        out.push_str(&digits);
        for _ in k..point {
            out.push('0');
        }
    } else if 0 < point && point < k && point <= 21 {
        // A decimal point inside the digits.
        out.push_str(&digits[..point as usize]);
        out.push('.');
        out.push_str(&digits[point as usize..]);
    } else if -6 < point && point <= 0 {
        // 0.000ddd
        out.push_str("0.");
        for _ in 0..(-point) {
            out.push('0');
        }
        out.push_str(&digits);
    } else {
        // Exponential notation.
        out.push_str(&digits[..1]);
        if k > 1 {
            out.push('.');
            out.push_str(&digits[1..]);
        }
        out.push('e');
        let e = point - 1;
        if e < 0 {
            out.push('-');
        } else {
            out.push('+');
        }
        out.push_str(&e.abs().to_string());
    }
    JsString::from(out)
}
