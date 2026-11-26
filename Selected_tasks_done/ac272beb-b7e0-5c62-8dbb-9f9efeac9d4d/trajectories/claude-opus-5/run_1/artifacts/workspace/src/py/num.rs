//! Number formatting with CPython semantics.

/// Python's `repr()` of a float, which is also what `str()` and `"%s"` produce.
pub fn repr_float(value: f64) -> String {
    if value.is_nan() {
        return "nan".to_string();
    }
    if value.is_infinite() {
        return if value > 0.0 { "inf" } else { "-inf" }.to_string();
    }
    let shortest = format!("{value}");
    if shortest.contains(['.', 'e', 'E']) {
        return shortest;
    }
    // CPython keeps a fractional part for integral values inside the
    // fixed-notation range and switches to exponent form outside it.
    let magnitude = value.abs();
    if magnitude != 0.0 && !(1e-4..1e16).contains(&magnitude) {
        return exponent_form(value);
    }
    format!("{shortest}.0")
}

/// Renders a float in CPython's `repr` exponent notation, e.g. `1e+16`.
fn exponent_form(value: f64) -> String {
    let formatted = format!("{value:e}");
    match formatted.split_once('e') {
        Some((mantissa, exponent)) => {
            let exponent: i32 = exponent.parse().unwrap_or(0);
            let sign = if exponent < 0 { '-' } else { '+' };
            format!("{mantissa}e{sign}{:02}", exponent.abs())
        }
        None => formatted,
    }
}

/// Python's `round(value, digits)` for floats: correctly rounded to the given
/// number of decimal places using round-half-to-even.
pub fn round_digits(value: f64, digits: usize) -> f64 {
    if !value.is_finite() {
        return value;
    }
    format!("{value:.digits$}").parse().unwrap_or(value)
}

/// Python's `int(text)` for decimal strings, allowing surrounding whitespace,
/// a sign and underscore separators.
pub fn parse_int(text: &str) -> Option<i64> {
    let trimmed = text.trim_matches(super::text::is_py_space);
    if trimmed.is_empty() {
        return None;
    }
    let (sign, digits) = match trimmed.strip_prefix('-') {
        Some(rest) => (-1i64, rest),
        None => (1i64, trimmed.strip_prefix('+').unwrap_or(trimmed)),
    };
    if digits.is_empty() || digits.starts_with('_') || digits.ends_with('_') {
        return None;
    }
    let mut cleaned = String::with_capacity(digits.len());
    let mut previous_underscore = false;
    for c in digits.chars() {
        if c == '_' {
            if previous_underscore {
                return None;
            }
            previous_underscore = true;
            continue;
        }
        if !c.is_ascii_digit() {
            return None;
        }
        previous_underscore = false;
        cleaned.push(c);
    }
    cleaned.parse::<i64>().ok().map(|v| sign * v)
}
