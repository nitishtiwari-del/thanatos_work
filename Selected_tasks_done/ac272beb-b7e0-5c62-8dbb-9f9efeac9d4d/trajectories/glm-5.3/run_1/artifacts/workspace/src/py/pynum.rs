//! Python number handling: `str`/`repr` of floats, `round()` and the
//! `format()` mini-language the tools use.
//!
//! Python formats and rounds floats on their *exact* binary value, so
//! [`round_f`] computes the correctly rounded decimal result with integer
//! arithmetic instead of relying on the floating point unit.

/// Shortest round-trip `repr` of a float, in Python's notation.
///
/// Python keeps plain decimal notation while the decimal point sits within
/// the shortest digit string at position -3..=16, and switches to `1e+21`
/// style notation outside that range.
pub fn repr_float(v: f64) -> String {
    if v.is_nan() {
        return "nan".to_string();
    }
    if v.is_infinite() {
        return if v > 0.0 { "inf".to_string() } else { "-inf".to_string() };
    }
    let neg = v < 0.0 || (v == 0.0 && v.is_sign_negative());
    let a = v.abs();
    if a == 0.0 {
        return if neg { "-0.0".to_string() } else { "0.0".to_string() };
    }
    // Rust's Display yields the shortest round-trip decimal in plain
    // notation; recover the digit string and decimal point from it.
    let s = format!("{a}");
    let (int_part, frac_part) = match s.split_once('.') {
        Some((i, f)) => (i.to_string(), f.to_string()),
        None => (s, String::new()),
    };
    let all: String = format!("{int_part}{frac_part}");
    let leading_zeros = all.len() - all.trim_start_matches('0').len();
    let mut digits = all[leading_zeros..].to_string();
    while digits.len() > 1 && digits.ends_with('0') {
        digits.pop();
    }
    let decpt = int_part.len() as i32 - leading_zeros as i32;
    let ndigits = digits.len() as i32;
    let sign = if neg { "-" } else { "" };
    if !(-3..=16).contains(&decpt) {
        let mantissa = if ndigits == 1 {
            digits.clone()
        } else {
            format!("{}.{}", &digits[..1], &digits[1..])
        };
        let exp = decpt - 1;
        format!("{sign}{mantissa}e{exp:+03}")
    } else if decpt <= 0 {
        format!("{sign}0.{}{digits}", "0".repeat((-decpt) as usize))
    } else if decpt >= ndigits {
        format!("{sign}{digits}{}.0", "0".repeat((decpt - ndigits) as usize))
    } else {
        format!("{sign}{}.{}", &digits[..decpt as usize], &digits[decpt as usize..])
    }
}

/// Python `round(value, ndigits)` for a non-negative `ndigits`.
pub fn round_f(v: f64, ndigits: u32) -> f64 {
    if !v.is_finite() {
        return v;
    }
    if ndigits > 17 || v == 0.0 {
        return v;
    }
    // The sign is carried separately: the mantissa below is the magnitude.
    let neg = v < 0.0 || (v == 0.0 && v.is_sign_negative());
    let bits = v.to_bits();
    let exp_field = ((bits >> 52) & 0x7ff) as i32;
    let mantissa = (bits & 0x000f_ffff_ffff_ffff) as i64;
    let (m, e) = if exp_field > 0 {
        (mantissa | (1i64 << 52), exp_field - 1075)
    } else {
        (mantissa, -1074)
    };
    if e >= 0 {
        return v; // already an integral value
    }
    let k = -e; // v = m / 2^k
    let pow10 = 10i128.pow(ndigits);
    let a = (m as i128).checked_mul(pow10);
    let a = match a {
        Some(a) => a,
        None => return v,
    };
    if k >= 127 {
        // |v| < 1e-22: any rounding at this precision leaves it at zero.
        return if neg { -0.0 } else { 0.0 };
    }
    let divisor = 1i128 << k;
    let mut q = a / divisor;
    let r = a % divisor;
    let half = divisor >> 1;
    if r > half || (r == half && q % 2 != 0) {
        q += 1;
    }
    let rounded = (q as f64) / pow10 as f64;
    if neg { -rounded } else { rounded }
}

/// Pad `s` to `width` following Python's default alignment for its type.
pub fn pad(s: String, width: usize, left_align: bool, fill: char) -> String {
    let len = s.chars().count();
    if len >= width {
        return s;
    }
    let pad = fill.to_string().repeat(width - len);
    if left_align {
        format!("{s}{pad}")
    } else {
        format!("{pad}{s}")
    }
}

/// Python `format(v, ".Nf")`.
pub fn format_fixed(v: f64, precision: usize) -> String {
    // Rust's fixed-point formatting rounds the exact binary value like
    // Python's 'f' presentation.
    format!("{v:.p$}", p = precision)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn repr_float_matches_python() {
        assert_eq!(repr_float(0.1), "0.1");
        assert_eq!(repr_float(1.0), "1.0");
        assert_eq!(repr_float(-1.5), "-1.5");
        assert_eq!(repr_float(1e21), "1e+21");
        assert_eq!(repr_float(1e-5), "1e-05");
        assert_eq!(repr_float(0.0001), "0.0001");
        assert_eq!(repr_float(1234567890123456.0), "1234567890123456.0");
        assert_eq!(repr_float(0.0), "0.0");
    }

    #[test]
    fn round_matches_python() {
        assert_eq!(round_f(1.125, 2), 1.12);
        assert_eq!(round_f(1.135, 2), 1.14); // 1.135 is above the midpoint
        assert_eq!(round_f(2.675, 2), 2.67);
        assert_eq!(round_f(1500.0 / 1024.0, 2), 1.46);
        // The double nearest 0.005 sits above the midpoint, so Python
        // rounds it up where a decimal tie would round to even.
        assert_eq!(round_f(0.005, 2), 0.01);
        assert_eq!(round_f(-1.125, 2), -1.12);
        assert_eq!(round_f(1.0 / 3.0, 1), 0.3);
    }
}
