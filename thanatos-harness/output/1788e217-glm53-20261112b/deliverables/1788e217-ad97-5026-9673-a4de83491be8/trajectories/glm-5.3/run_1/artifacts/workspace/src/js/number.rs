// SPDX-License-Identifier: MIT
// Copyright (c) 2017-present, Jon Schlinkert.

//! `Number::toString` and `JSON.stringify` number formatting (ECMAScript).

/// `Number.prototype.toString()` for a finite `f64`.
pub fn js_number_to_string(v: f64) -> String {
    if v.is_nan() {
        return "NaN".to_string();
    }
    if v.is_infinite() {
        return if v > 0.0 { "Infinity" } else { "-Infinity" }.to_string();
    }
    if v == 0.0 {
        return "0".to_string();
    }
    let neg = v < 0.0;
    let digits_spec = shortest_digits(v.abs());
    let s = format_radix10(&digits_spec);
    if neg {
        format!("-{s}")
    } else {
        s
    }
}

/// `JSON.stringify` of a number: `NaN`/`±Infinity` become `null`, `-0`
/// becomes `0`, everything else is `Number::toString`.
pub fn js_number_to_json(v: f64) -> Option<String> {
    if v.is_nan() || v.is_infinite() {
        return None;
    }
    Some(js_number_to_string(v))
}

/// The shortest round-tripping decimal digits of `v > 0` and the decimal
/// exponent `n` such that the value is `0.d1d2…dk × 10^n`.
struct Digits {
    digits: String,
    n: i32,
}

fn shortest_digits(v: f64) -> Digits {
    debug_assert!(v > 0.0);
    // Rust's `{:e}` formats the shortest round-tripping representation in the
    // form d.ddddde±X, i.e. v = 0.digits × 10^(X+1).
    let s = format!("{:e}", v);
    let (mantissa, exp) = s.split_once('e').expect("exponential format");
    let exp: i32 = exp.parse().expect("exponent");
    let digits: String = mantissa.chars().filter(|c| *c != '.').collect();
    // Strip trailing zeros (Rust does not emit them, but be safe).
    let trimmed = digits.trim_end_matches('0');
    let digits = if trimmed.is_empty() {
        "0".to_string()
    } else {
        trimmed.to_string()
    };
    Digits { digits, n: exp + 1 }
}

/// ECMAScript `Number::toString(10)` from the shortest digits.
fn format_radix10(d: &Digits) -> String {
    let digits = d.digits.as_bytes();
    let k = digits.len() as i32;
    let n = d.n;
    if k <= n && n <= 21 {
        // d1…dk followed by n-k zeros
        let mut s = d.digits.clone();
        for _ in 0..(n - k) {
            s.push('0');
        }
        s
    } else if 0 < n && n <= 21 {
        // d1…dn "." dn+1…dk
        let mut s = String::new();
        s.push_str(&d.digits[..n as usize]);
        s.push('.');
        s.push_str(&d.digits[n as usize..]);
        s
    } else if -6 < n && n <= 0 {
        // "0." (-n zeros) d1…dk
        let mut s = String::from("0.");
        for _ in 0..(-n) {
            s.push('0');
        }
        s.push_str(&d.digits);
        s
    } else if k == 1 {
        // d1 "e" (±)(n-1)
        let mut s = d.digits.clone();
        s.push('e');
        push_exp(&mut s, n - 1);
        s
    } else {
        // d1 "." d2…dk "e" (±)(n-1)
        let mut s = String::new();
        s.push_str(&d.digits[..1]);
        s.push('.');
        s.push_str(&d.digits[1..]);
        s.push('e');
        push_exp(&mut s, n - 1);
        s
    }
}

fn push_exp(s: &mut String, e: i32) {
    if e >= 0 {
        s.push('+');
    } else {
        s.push('-');
    }
    s.push_str(&e.abs().to_string());
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn formats_like_javascript() {
        assert_eq!(js_number_to_string(0.0), "0");
        assert_eq!(js_number_to_string(-0.0), "0");
        assert_eq!(js_number_to_string(1.0), "1");
        assert_eq!(js_number_to_string(-1.5), "-1.5");
        assert_eq!(js_number_to_string(1e21), "1e+21");
        assert_eq!(js_number_to_string(1e20), "100000000000000000000");
        assert_eq!(js_number_to_string(0.000001), "0.000001");
        assert_eq!(js_number_to_string(0.0000001), "1e-7");
        assert_eq!(js_number_to_string(123.456), "123.456");
        assert_eq!(js_number_to_string(65536.0), "65536");
        assert_eq!(js_number_to_string(1e100), "1e+100");
        assert_eq!(js_number_to_string(1.5e-10), "1.5e-10");
        assert_eq!(js_number_to_string(9007199254740993.0), "9007199254740992");
    }
}
