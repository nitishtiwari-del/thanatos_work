//! `Number::toString`: how JavaScript prints a double.

/// Formats `value` the way JavaScript's `String(number)` does.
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

    let (digits, exponent) = shortest_digits(value);
    let count = digits.len() as i32;
    // `exponent` is the position of the decimal point relative to the digits, so
    // that the value is 0.<digits> * 10^exponent.
    if count <= exponent && exponent <= 21 {
        let mut out = digits;
        out.push_str(&"0".repeat((exponent - count) as usize));
        out
    } else if 0 < exponent && exponent <= 21 {
        format!(
            "{}.{}",
            &digits[..exponent as usize],
            &digits[exponent as usize..]
        )
    } else if -6 < exponent && exponent <= 0 {
        format!("0.{}{}", "0".repeat(-exponent as usize), digits)
    } else {
        let sign = if exponent > 0 { '+' } else { '-' };
        let magnitude = (exponent - 1).abs();
        if count == 1 {
            format!("{}e{}{}", digits, sign, magnitude)
        } else {
            format!("{}.{}e{}{}", &digits[..1], &digits[1..], sign, magnitude)
        }
    }
}

/// The shortest decimal digit string that round-trips, and the decimal exponent
/// such that the value equals `0.<digits> * 10^exponent`.
fn shortest_digits(value: f64) -> (String, i32) {
    let formatted = format!("{:e}", value);
    let (mantissa, exponent) = match formatted.split_once('e') {
        Some(parts) => parts,
        None => (formatted.as_str(), "0"),
    };
    let exponent: i32 = exponent.parse().unwrap_or(0);
    let digits: String = mantissa.chars().filter(|ch| ch.is_ascii_digit()).collect();
    let digits = digits.trim_end_matches('0');
    let digits = if digits.is_empty() { "0" } else { digits };
    (digits.to_string(), exponent + 1)
}

#[cfg(test)]
mod tests {
    use super::number_to_string;

    #[test]
    fn prints_like_javascript() {
        let cases: &[(f64, &str)] = &[
            (0.0, "0"),
            (-0.0, "0"),
            (1.0, "1"),
            (-1.0, "-1"),
            (1.5, "1.5"),
            (100.0, "100"),
            (1e21, "1e+21"),
            (1e20, "100000000000000000000"),
            (1e-6, "0.000001"),
            (1e-7, "1e-7"),
            (1.5e-7, "1.5e-7"),
            (f64::INFINITY, "Infinity"),
            (f64::NEG_INFINITY, "-Infinity"),
            (f64::NAN, "NaN"),
            (1.0 / 3.0, "0.3333333333333333"),
            (65536.0, "65536"),
            (123456789012345680000.0, "123456789012345680000"),
            (5e-324, "5e-324"),
            (1.7976931348623157e308, "1.7976931348623157e+308"),
        ];
        for &(value, expected) in cases {
            assert_eq!(number_to_string(value), expected, "{value}");
        }
    }
}
