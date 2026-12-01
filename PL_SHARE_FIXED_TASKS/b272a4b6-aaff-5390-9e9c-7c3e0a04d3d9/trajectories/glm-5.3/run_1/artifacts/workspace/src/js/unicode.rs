// Copyright (c) 2009-2015, Kevin Decker <kpdecker@gmail.com>
// All rights reserved. BSD-3-Clause; see ./LICENSE.
//
//! The Unicode and encoding behaviour that the JavaScript runtime gives the library:
//! JavaScript's `\s` class, `String.prototype.trim` and `toLowerCase`, and the UTF-8
//! encoding of `TextEncoder` and `TextDecoder`.

use super::case_tables::{CASED, CASE_IGNORABLE};
use super::JsString;

/// Whether a code unit is in JavaScript's `\s`: the union of the white space and line
/// terminator characters.
pub fn is_js_whitespace(unit: u16) -> bool {
    matches!(
        unit,
        0x0009 | 0x000A | 0x000B | 0x000C | 0x000D | 0x0020 | 0x00A0 | 0x1680 | 0x2000
            ..=0x200A | 0x2028 | 0x2029 | 0x202F | 0x205F | 0x3000 | 0xFEFF
    )
}

/// Whether a code unit is a line terminator, which `.` does not match.
pub fn is_line_terminator(unit: u16) -> bool {
    matches!(unit, 0x000A | 0x000D | 0x2028 | 0x2029)
}

/// `String.prototype.trim`, which strips the same characters that `\s` matches.
pub fn trim(s: &JsString) -> JsString {
    let units = s.as_units();
    let start = units.iter().position(|&u| !is_js_whitespace(u));
    match start {
        None => JsString::new(),
        Some(start) => {
            let end = units
                .iter()
                .rposition(|&u| !is_js_whitespace(u))
                .expect("a non-whitespace code unit exists")
                + 1;
            s.slice(start, end)
        }
    }
}

/// Whether a code point has the Unicode `Cased` property, as the JavaScript runtime
/// applies it to the final sigma condition.
fn is_cased(cp: u32) -> bool {
    in_ranges(CASED, cp)
}

/// Whether a code point has the Unicode `Case_Ignorable` property.
fn is_case_ignorable(cp: u32) -> bool {
    in_ranges(CASE_IGNORABLE, cp)
}

fn in_ranges(ranges: &[(u32, u32)], cp: u32) -> bool {
    ranges
        .binary_search_by(|&(start, end)| {
            if cp < start {
                std::cmp::Ordering::Greater
            } else if cp > end {
                std::cmp::Ordering::Less
            } else {
                std::cmp::Ordering::Equal
            }
        })
        .is_ok()
}

/// `String.prototype.toLowerCase`: the Unicode default case conversion, which maps the
/// Greek capital sigma to the final sigma when it ends a word.
pub fn to_lower_case(s: &JsString) -> JsString {
    let mut out = JsString::new();
    let units = s.as_units();
    let mut i = 0;
    while i < units.len() {
        let unit = units[i];
        // An astral code point is mapped as a whole; a lone surrogate maps to itself.
        let (cp, width) = if (0xD800..0xDC00).contains(&unit)
            && i + 1 < units.len()
            && (0xDC00..0xE000).contains(&units[i + 1])
        {
            (
                0x10000 + ((unit as u32 - 0xD800) << 10) + (units[i + 1] as u32 - 0xDC00),
                2,
            )
        } else {
            (unit as u32, 1)
        };
        if cp == 0x03A3 && is_final_sigma(units, i) {
            // U+03C2, the final sigma.
            out.push_unit(0x03C2);
        } else if (0xD800..0xE000).contains(&cp) {
            // A lone surrogate is no code point and maps to itself.
            out.push_unit(unit);
        } else {
            let ch = char::from_u32(cp).expect("a code point outside surrogates");
            for lower in ch.to_lowercase() {
                out.push_str(&lower.to_string());
            }
        }
        i += width;
    }
    out
}

/// The Unicode `Final_Sigma` condition: the capital sigma is preceded by a cased letter
/// (ignoring case-ignorable characters), and not followed by one.
fn is_final_sigma(units: &[u16], pos: usize) -> bool {
    // Backwards: skip case-ignorable characters, then require a cased character.
    let mut i = pos;
    loop {
        if i == 0 {
            return false;
        }
        i -= 1;
        let (cp, width) = code_point_ending_at(units, i);
        if !is_case_ignorable(cp) {
            if !is_cased(cp) {
                return false;
            }
            break;
        }
        i -= width - 1;
    }
    // Forwards: skip case-ignorable characters, then reject a cased character.
    let mut i = pos + 1;
    while i < units.len() {
        let (cp, width) = code_point_at(units, i);
        if !is_case_ignorable(cp) {
            return !is_cased(cp);
        }
        i += width;
    }
    true
}

/// The code point starting at `i` and its width in code units.
fn code_point_at(units: &[u16], i: usize) -> (u32, usize) {
    let unit = units[i];
    if (0xD800..0xDC00).contains(&unit)
        && i + 1 < units.len()
        && (0xDC00..0xE000).contains(&units[i + 1])
    {
        (
            0x10000 + ((unit as u32 - 0xD800) << 10) + (units[i + 1] as u32 - 0xDC00),
            2,
        )
    } else {
        (unit as u32, 1)
    }
}

/// The code point that ends at `i`.
fn code_point_ending_at(units: &[u16], i: usize) -> (u32, usize) {
    let unit = units[i];
    if (0xDC00..0xE000).contains(&unit) && i > 0 && (0xD800..0xDC00).contains(&units[i - 1]) {
        (
            0x10000 + ((units[i - 1] as u32 - 0xD800) << 10) + (unit as u32 - 0xDC00),
            2,
        )
    } else {
        (unit as u32, 1)
    }
}

/// Decodes UTF-8 as the command's runtime decodes standard input: every invalid
/// sequence becomes U+FFFD, one per maximal subpart, and a byte order mark is kept.
pub fn decode_utf8_keep_bom(bytes: &[u8]) -> Vec<u16> {
    decode_utf8(bytes)
}

/// Decodes UTF-8 as `TextDecoder` does: every invalid sequence becomes U+FFFD, one per
/// maximal subpart, and a leading byte order mark is dropped.
pub fn utf8_decode(bytes: &[u8]) -> JsString {
    let mut units = decode_utf8(bytes);
    if !units.is_empty() && units[0] == 0xFEFF {
        units.remove(0);
    }
    JsString::from_units(units)
}

/// The UTF-8 decoding itself, shared by the standard input (where a byte order mark is
/// kept) and quoted file names (where `TextDecoder` drops it).
fn decode_utf8(bytes: &[u8]) -> Vec<u16> {
    let mut units = Vec::with_capacity(bytes.len());
    let mut i = 0;
    while i < bytes.len() {
        let b = bytes[i];
        let (width, min_second, max_second) = match b {
            0x00..=0x7F => {
                units.push(b as u16);
                i += 1;
                continue;
            }
            0xC2..=0xDF => (2usize, 0x80u8, 0xBFu8),
            0xE0 => (3, 0xA0, 0xBF),
            0xE1..=0xEC | 0xEE..=0xEF => (3, 0x80, 0xBF),
            0xED => (3, 0x80, 0x9F),
            0xF0 => (4, 0x90, 0xBF),
            0xF1..=0xF3 => (4, 0x80, 0xBF),
            0xF4 => (4, 0x80, 0x8F),
            _ => {
                // An invalid start byte is a maximal subpart of an invalid sequence.
                units.push(0xFFFD);
                i += 1;
                continue;
            }
        };
        // The continuation bytes; the longest valid prefix is the maximal subpart, and
        // one U+FFFD replaces it, the byte that broke it still to be read.
        let mut j = 1;
        while j < width && i + j < bytes.len() {
            let b = bytes[i + j];
            let (lo, hi) = if j == 1 {
                (min_second, max_second)
            } else {
                (0x80, 0xBF)
            };
            if b < lo || b > hi {
                break;
            }
            j += 1;
        }
        if j < width {
            // Either a byte does not continue the sequence or the input ends in the
            // middle of it: one U+FFFD, and the byte that broke it is read again.
            units.push(0xFFFD);
            i += j;
            continue;
        }
        let cp = match width {
            2 => (b as u32 & 0x1F) << 6 | (bytes[i + 1] as u32 & 0x3F),
            3 => {
                (b as u32 & 0x0F) << 12
                    | (bytes[i + 1] as u32 & 0x3F) << 6
                    | (bytes[i + 2] as u32 & 0x3F)
            }
            _ => {
                (b as u32 & 0x07) << 18
                    | (bytes[i + 1] as u32 & 0x3F) << 12
                    | (bytes[i + 2] as u32 & 0x3F) << 6
                    | (bytes[i + 3] as u32 & 0x3F)
            }
        };
        push_code_point(&mut units, cp);
        i += width;
    }
    units
}

/// Encodes as `TextEncoder` does: lone surrogates become U+FFFD.
pub fn utf8_encode(s: &JsString) -> Vec<u8> {
    let mut bytes = Vec::with_capacity(s.len());
    for cp in s.code_points() {
        let cp = if (0xD800..0xE000).contains(&cp) {
            0xFFFD
        } else {
            cp
        };
        // Encode the code point as UTF-8. Every code point here is scalar, so this
        // cannot fail.
        let mut buffer = [0u8; 4];
        let encoded = char::from_u32(cp)
            .expect("a scalar value")
            .encode_utf8(&mut buffer);
        bytes.extend_from_slice(encoded.as_bytes());
    }
    bytes
}

fn push_code_point(units: &mut Vec<u16>, cp: u32) {
    let mut buffer = [0u16; 2];
    if let Some(unit) = char::from_u32(cp) {
        units.extend(unit.encode_utf16(&mut buffer).iter().copied());
    } else {
        units.push(0xFFFD);
    }
}
