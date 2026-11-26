/*
Copyright 2017 Google Inc. All rights reserved.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

//! Number and string formatting compatible with the one of the original
//! implementation, which relied on the Go standard library.

/// The decimal digits of a float together with the position of the decimal
/// point, as produced by Go's `strconv` internals.
struct Decimal {
    /// Significant decimal digits, without trailing zeros.
    digits: Vec<u8>,
    /// The number of digits before the decimal point.
    point: i32,
    negative: bool,
}

impl Decimal {
    fn nd(&self) -> i32 {
        self.digits.len() as i32
    }

    fn digit(&self, i: i32) -> char {
        if i >= 0 && i < self.nd() {
            self.digits[i as usize] as char
        } else {
            '0'
        }
    }

    /// Formats in the style of Go's `fmtF`: `prec` digits after the decimal
    /// point.
    fn format_f(&self, prec: i32) -> String {
        let mut out = String::new();
        if self.negative {
            out.push('-');
        }
        if self.point > 0 {
            for i in 0..self.point {
                out.push(self.digit(i));
            }
        } else {
            out.push('0');
        }
        if prec > 0 {
            out.push('.');
            for i in 0..prec {
                out.push(self.digit(self.point + i));
            }
        }
        out
    }

    /// Formats in the style of Go's `fmtE`: `prec` digits after the decimal
    /// point of the mantissa.
    fn format_e(&self, prec: i32) -> String {
        let mut out = String::new();
        if self.negative {
            out.push('-');
        }
        out.push(self.digit(0));
        if prec > 0 {
            out.push('.');
            for i in 1..=prec {
                out.push(self.digit(i));
            }
        }
        let mut exp = self.point - 1;
        if self.nd() == 0 {
            exp = 0;
        }
        out.push('e');
        if exp < 0 {
            out.push('-');
            exp = -exp;
        } else {
            out.push('+');
        }
        if exp < 10 {
            out.push('0');
        }
        out.push_str(&exp.to_string());
        out
    }
}

/// Splits a float into decimal digits and a decimal point position.
///
/// With `sig_digits == None` the shortest representation that round-trips is
/// used, otherwise the value is rounded to that many significant digits.
fn decimal_of(value: f64, sig_digits: Option<usize>) -> Decimal {
    let negative = value.is_sign_negative();
    let repr = match sig_digits {
        None => format!("{:e}", value.abs()),
        Some(n) => format!("{:.*e}", n - 1, value.abs()),
    };
    let (mantissa, exponent) = repr.split_once('e').expect("exponential float format");
    let exponent: i32 = exponent.parse().expect("float exponent");
    let mut digits: Vec<u8> = mantissa
        .bytes()
        .filter(|b| b.is_ascii_digit())
        .collect::<Vec<u8>>();
    while digits.last() == Some(&b'0') {
        digits.pop();
    }
    if digits == [b'0'] || digits.is_empty() {
        // Zero is represented by no digits at all.
        return Decimal {
            digits: Vec::new(),
            point: 0,
            negative,
        };
    }
    Decimal {
        digits,
        point: exponent + 1,
        negative,
    }
}

fn non_finite(value: f64) -> Option<&'static str> {
    if value.is_nan() {
        Some("NaN")
    } else if value.is_infinite() {
        if value > 0.0 {
            Some("+Inf")
        } else {
            Some("-Inf")
        }
    } else {
        None
    }
}

/// Formats a float like Go's `%g` verb, i.e. `strconv.FormatFloat(v, 'g',
/// prec, 64)`.  A precision of `None` means the shortest representation that
/// round-trips.
fn format_g(value: f64, precision: Option<usize>) -> String {
    if let Some(s) = non_finite(value) {
        return s.to_string();
    }
    let dec = decimal_of(value, precision);
    let nd = dec.nd();
    let mut prec = match precision {
        None => nd,
        Some(p) => p as i32,
    };
    let mut eprec = prec;
    if eprec > nd && nd >= dec.point {
        eprec = nd;
    }
    // If the precision was the shortest possible, use precision 6 for this
    // decision.
    if precision.is_none() {
        eprec = 6;
    }
    let exp = dec.point - 1;
    if exp < -4 || exp >= eprec {
        if prec > nd {
            prec = nd;
        }
        return dec.format_e(prec - 1);
    }
    if prec > dec.point {
        prec = nd;
    }
    dec.format_f(std::cmp::max(prec - dec.point, 0))
}

/// Formats a float like Go's `%v` verb for float64 values.
pub fn format_float(value: f64) -> String {
    format_g(value, None)
}

/// Formats a float like Go's `%.17g` verb.
pub fn format_float_precise(value: f64) -> String {
    format_g(value, Some(17))
}

/// Formats a float like Go's `strconv.FormatFloat(v, 'f', -1, 64)`, i.e. with
/// no exponent and the shortest representation that round-trips.
pub fn format_float_no_exponent(value: f64) -> String {
    if let Some(s) = non_finite(value) {
        return s.to_string();
    }
    let dec = decimal_of(value, None);
    dec.format_f(std::cmp::max(dec.nd() - dec.point, 0))
}

/// Formats a float like Go's `%.0f` verb.
pub fn format_float_integer(value: f64) -> String {
    if let Some(s) = non_finite(value) {
        return s.to_string();
    }
    format!("{:.0}", value)
}

/// Formats a float like Go's `%f` verb, which defaults to 6 decimal places.
pub fn format_float_fixed(value: f64) -> String {
    if let Some(s) = non_finite(value) {
        return s.to_string();
    }
    format!("{:.6}", value)
}

/// True for the characters that Go's `strconv.IsPrint` considers printable.
///
/// Go uses the Unicode tables for this; here we approximate them closely
/// enough for quoting: everything outside of the control, separator and
/// unassigned ranges is printable.
fn is_print(c: char) -> bool {
    match c {
        ' '..='~' => true,
        _ if (c as u32) < 0xa1 => false,
        // Line/paragraph separators and unassigned plane boundaries.
        '\u{2028}' | '\u{2029}' | '\u{ad}' => false,
        _ => true,
    }
}

fn push_escaped_char(out: &mut String, c: char, quote: char) {
    if c == quote || c == '\\' {
        out.push('\\');
        out.push(c);
        return;
    }
    match c {
        '\u{7}' => out.push_str("\\a"),
        '\u{8}' => out.push_str("\\b"),
        '\u{c}' => out.push_str("\\f"),
        '\n' => out.push_str("\\n"),
        '\r' => out.push_str("\\r"),
        '\t' => out.push_str("\\t"),
        '\u{b}' => out.push_str("\\v"),
        _ if is_print(c) => out.push(c),
        _ if (c as u32) < 0x100 => out.push_str(&format!("\\x{:02x}", c as u32)),
        _ if (c as u32) < 0x10000 => out.push_str(&format!("\\u{:04x}", c as u32)),
        _ => out.push_str(&format!("\\U{:08x}", c as u32)),
    }
}

/// Quotes a string like Go's `strconv.Quote`, which is also what the `%q` and
/// `%#v` verbs produce for strings.
pub fn quote(s: &str) -> String {
    let mut out = String::with_capacity(s.len() + 2);
    out.push('"');
    for c in s.chars() {
        push_escaped_char(&mut out, c, '"');
    }
    out.push('"');
    out
}

/// Quotes a character like Go's `strconv.QuoteRuneToASCII`.
pub fn quote_rune_to_ascii(c: Option<char>) -> String {
    // Go replaces invalid runes, including the lexer's end-of-file marker,
    // with the Unicode replacement character.
    let c = c.unwrap_or('\u{fffd}');
    let mut out = String::new();
    out.push('\'');
    if c == '\'' || c == '\\' {
        out.push('\\');
        out.push(c);
    } else if c.is_ascii() {
        push_escaped_char(&mut out, c, '\'');
    } else if (c as u32) < 0x10000 {
        out.push_str(&format!("\\u{:04x}", c as u32));
    } else {
        out.push_str(&format!("\\U{:08x}", c as u32));
    }
    out.push('\'');
    out
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn format_float_matches_go_percent_v() {
        for (value, want) in [
            (0.0, "0"),
            (-0.0, "-0"),
            (2.5, "2.5"),
            (1.0, "1"),
            (100000.0, "100000"),
            (1000000.0, "1e+06"),
            (1114112.0, "1.114112e+06"),
            (-1e20, "-1e+20"),
            (1e30, "1e+30"),
            (4.611686018427388e18, "4.611686018427388e+18"),
            (0.0001, "0.0001"),
            (0.00001, "1e-05"),
            (1e100, "1e+100"),
        ] {
            assert_eq!(format_float(value), want, "formatting {:?}", value);
        }
    }

    #[test]
    fn format_float_precise_matches_go_percent_17g() {
        for (value, want) in [
            (0.1, "0.10000000000000001"),
            (1.5, "1.5"),
            (1.0 / 3.0, "0.33333333333333331"),
            (0.00001, "1.0000000000000001e-05"),
            (1234.5, "1234.5"),
        ] {
            assert_eq!(format_float_precise(value), want, "formatting {:?}", value);
        }
    }

    #[test]
    fn format_float_no_exponent_matches_go() {
        for (value, want) in [
            (0.1, "0.1"),
            (1.0, "1"),
            (1e21, "1000000000000000000000"),
            (-2.5, "-2.5"),
        ] {
            assert_eq!(
                format_float_no_exponent(value),
                want,
                "formatting {:?}",
                value
            );
        }
    }

    #[test]
    fn quoting_matches_go() {
        assert_eq!(quote("foo"), "\"foo\"");
        assert_eq!(quote("a\nb"), "\"a\\nb\"");
        assert_eq!(quote("ąę"), "\"ąę\"");
        assert_eq!(quote_rune_to_ascii(Some('x')), "'x'");
        assert_eq!(quote_rune_to_ascii(Some('ą')), "'\\u0105'");
        assert_eq!(quote_rune_to_ascii(None), "'\\ufffd'");
    }
}
