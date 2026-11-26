//! CPython's `repr()` for floats.
//!
//! Rust's `Display` for `f64` and CPython's `repr` both print the shortest
//! decimal string that round-trips, but they disagree about when to use
//! exponential notation and about the trailing `.0` on integral values, so the
//! digits produced by Rust are reformatted using CPython's rules here.

/// Format `value` the way CPython's `repr(float)` does.
pub fn repr_float(value: f64) -> String {
    if value.is_nan() {
        return "NaN".to_string();
    }
    if value.is_infinite() {
        return if value > 0.0 { "Infinity" } else { "-Infinity" }.to_string();
    }
    let negative = value.is_sign_negative();
    let magnitude = value.abs();
    let (digits, decpt) = shortest_digits(magnitude);
    // CPython's `format_float_short` in repr mode switches to exponential
    // notation when the decimal point falls outside [-3, 16].
    let body = if decpt <= -4 || decpt > 16 {
        exponential(&digits, decpt)
    } else {
        fixed(&digits, decpt)
    };
    if negative {
        format!("-{}", body)
    } else {
        body
    }
}

/// Return the shortest round-tripping decimal digits of `value` (which must be
/// finite and non-negative) together with the decimal exponent `decpt`, such
/// that `value == 0.<digits> * 10^decpt`.
fn shortest_digits(value: f64) -> (String, i32) {
    if value == 0.0 {
        return ("0".to_string(), 1);
    }
    // `{:e}` yields the shortest round-tripping mantissa, e.g. "1.25e2".
    let s = format!("{:e}", value);
    let (mantissa, exp) = s.split_once('e').expect("LowerExp always emits 'e'");
    let exp: i32 = exp.parse().expect("LowerExp emits a decimal exponent");
    let mut digits = String::new();
    for c in mantissa.chars() {
        if c.is_ascii_digit() {
            digits.push(c);
        }
    }
    while digits.len() > 1 && digits.ends_with('0') {
        digits.pop();
    }
    (digits, exp + 1)
}

fn fixed(digits: &str, decpt: i32) -> String {
    let mut out = String::new();
    if decpt <= 0 {
        out.push_str("0.");
        for _ in 0..(-decpt) {
            out.push('0');
        }
        out.push_str(digits);
    } else {
        let decpt = decpt as usize;
        if digits.len() <= decpt {
            out.push_str(digits);
            for _ in 0..(decpt - digits.len()) {
                out.push('0');
            }
            out.push_str(".0");
        } else {
            out.push_str(&digits[..decpt]);
            out.push('.');
            out.push_str(&digits[decpt..]);
        }
    }
    out
}

fn exponential(digits: &str, decpt: i32) -> String {
    let exp = decpt - 1;
    let mut out = String::new();
    out.push_str(&digits[..1]);
    if digits.len() > 1 {
        out.push('.');
        out.push_str(&digits[1..]);
    }
    out.push('e');
    if exp < 0 {
        out.push('-');
    } else {
        out.push('+');
    }
    let abs = exp.abs();
    if abs < 10 {
        out.push('0');
    }
    out.push_str(&abs.to_string());
    out
}

#[cfg(test)]
mod tests {
    use super::repr_float;

    #[test]
    fn matches_cpython_repr() {
        assert_eq!(repr_float(1.0), "1.0");
        assert_eq!(repr_float(-1.5), "-1.5");
        assert_eq!(repr_float(0.0), "0.0");
        assert_eq!(repr_float(1e15), "1000000000000000.0");
        assert_eq!(repr_float(1e16), "1e+16");
        assert_eq!(repr_float(1e-4), "0.0001");
        assert_eq!(repr_float(1e-5), "1e-05");
        assert_eq!(repr_float(1.5e300), "1.5e+300");
        assert_eq!(repr_float(0.1), "0.1");
        assert_eq!(repr_float(1.0 / 3.0), "0.3333333333333333");
        assert_eq!(repr_float(f64::NAN), "NaN");
        assert_eq!(repr_float(f64::INFINITY), "Infinity");
    }
}
