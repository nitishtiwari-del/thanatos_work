// Copyright (c) 2009-2015, Kevin Decker <kpdecker@gmail.com>
// All rights reserved. BSD-3-Clause; see LICENSE.

//! JavaScript strings: sequences of UTF-16 code units.
//!
//! The library indexes, slices and compares strings by code unit and keeps lone surrogates, just
//! as the JavaScript original does, so the port stores strings as `Vec<u16>` rather than as Rust
//! `String`s. Code points (what `Array.from` and the word tokenizers' regular expressions with
//! the `u` flag iterate over) are recovered by [`JsStr::code_points`].

use std::fmt;

/// A JavaScript string.
#[derive(Clone, Default, PartialEq, Eq, PartialOrd, Ord, Hash)]
pub struct JsStr(Vec<u16>);

impl JsStr {
    pub fn new() -> Self {
        JsStr(Vec::new())
    }

    pub fn from_units(units: Vec<u16>) -> Self {
        JsStr(units)
    }

    pub fn units(&self) -> &[u16] {
        &self.0
    }

    /// `string.length`: the number of UTF-16 code units.
    pub fn len(&self) -> usize {
        self.0.len()
    }

    pub fn is_empty(&self) -> bool {
        self.0.is_empty()
    }

    /// `string[i]`, as a code unit, or `None` where JavaScript gives `undefined`.
    pub fn at(&self, i: usize) -> Option<u16> {
        self.0.get(i).copied()
    }

    /// Whether the code unit at `i` is `unit`.
    pub fn unit_is(&self, i: usize, unit: char) -> bool {
        self.at(i) == Some(unit as u16)
    }

    /// `string.slice(start, end)` with indices already clamped to the string.
    pub fn slice(&self, start: usize, end: usize) -> JsStr {
        let start = start.min(self.0.len());
        let end = end.clamp(start, self.0.len());
        JsStr(self.0[start..end].to_vec())
    }

    /// `string.substring(start)`, i.e. the rest of the string from `start`.
    pub fn from_index(&self, start: usize) -> JsStr {
        self.slice(start, self.0.len())
    }

    /// `string.slice(0, -count)`: everything but the last `count` code units.
    pub fn without_last(&self, count: usize) -> JsStr {
        self.slice(0, self.0.len().saturating_sub(count))
    }

    /// `string.slice(-count)`: the last `count` code units.
    pub fn last(&self, count: usize) -> JsStr {
        self.from_index(self.0.len().saturating_sub(count))
    }

    pub fn push_unit(&mut self, unit: u16) {
        self.0.push(unit);
    }

    pub fn push(&mut self, other: &JsStr) {
        self.0.extend_from_slice(&other.0);
    }

    pub fn push_str(&mut self, other: &str) {
        self.0.extend(other.encode_utf16());
    }

    /// `a + b`.
    pub fn concat(&self, other: &JsStr) -> JsStr {
        let mut result = self.clone();
        result.push(other);
        result
    }

    pub fn starts_with(&self, prefix: &JsStr) -> bool {
        self.0.starts_with(&prefix.0)
    }

    pub fn starts_with_str(&self, prefix: &str) -> bool {
        self.starts_with(&JsStr::from(prefix))
    }

    pub fn ends_with(&self, suffix: &JsStr) -> bool {
        self.0.ends_with(&suffix.0)
    }

    pub fn ends_with_str(&self, suffix: &str) -> bool {
        self.ends_with(&JsStr::from(suffix))
    }

    /// `string.indexOf(needle, from)`.
    pub fn index_of(&self, needle: &JsStr, from: usize) -> Option<usize> {
        if needle.0.len() > self.0.len() {
            return None;
        }
        let last = self.0.len() - needle.0.len();
        (from.min(self.0.len())..=last).find(|&i| self.0[i..i + needle.0.len()] == needle.0[..])
    }

    pub fn includes(&self, needle: &JsStr) -> bool {
        self.index_of(needle, 0).is_some()
    }

    pub fn includes_str(&self, needle: &str) -> bool {
        self.includes(&JsStr::from(needle))
    }

    /// `string.trim()`.
    pub fn trim(&self) -> JsStr {
        let mut start = 0;
        let mut end = self.0.len();
        while start < end && is_js_whitespace(self.0[start]) {
            start += 1;
        }
        while end > start && is_js_whitespace(self.0[end - 1]) {
            end -= 1;
        }
        self.slice(start, end)
    }

    /// `string.toLowerCase()`: the Unicode default case conversion, which Rust's
    /// `str::to_lowercase` also implements (the final sigma included). Lone surrogates have no
    /// case mapping and are kept as they are.
    pub fn to_lower_case(&self) -> JsStr {
        let mut out = Vec::with_capacity(self.0.len());
        let mut run = String::new();
        let flush = |run: &mut String, out: &mut Vec<u16>| {
            if !run.is_empty() {
                out.extend(run.to_lowercase().encode_utf16());
                run.clear();
            }
        };
        for item in self.decode() {
            match item {
                CodeUnitRun::Scalar(c) => run.push(c),
                CodeUnitRun::Lone(unit) => {
                    flush(&mut run, &mut out);
                    out.push(unit);
                }
            }
        }
        flush(&mut run, &mut out);
        JsStr(out)
    }

    /// The code points of the string, as `Array.from` and `for ... of` give them: a surrogate
    /// pair counts as one, a lone surrogate counts as itself.
    pub fn code_points(&self) -> Vec<CodePoint> {
        let mut result = Vec::new();
        let mut i = 0;
        while i < self.0.len() {
            let unit = self.0[i];
            if (0xd800..0xdc00).contains(&unit) && i + 1 < self.0.len() {
                let next = self.0[i + 1];
                if (0xdc00..0xe000).contains(&next) {
                    result.push(CodePoint {
                        value: 0x10000
                            + ((u32::from(unit) - 0xd800) << 10)
                            + (u32::from(next) - 0xdc00),
                        index: i,
                        units: 2,
                    });
                    i += 2;
                    continue;
                }
            }
            result.push(CodePoint {
                value: u32::from(unit),
                index: i,
                units: 1,
            });
            i += 1;
        }
        result
    }

    fn decode(&self) -> Vec<CodeUnitRun> {
        self.code_points()
            .into_iter()
            .map(|point| match char::from_u32(point.value) {
                Some(c) => CodeUnitRun::Scalar(c),
                None => CodeUnitRun::Lone(point.value as u16),
            })
            .collect()
    }

    /// The UTF-8 bytes of the string, as `TextEncoder` and Node.js's stream writes produce them:
    /// a lone surrogate becomes U+FFFD.
    pub fn to_utf8(&self) -> Vec<u8> {
        let mut out = Vec::with_capacity(self.0.len());
        let mut buffer = [0u8; 4];
        for item in self.decode() {
            let c = match item {
                CodeUnitRun::Scalar(c) => c,
                CodeUnitRun::Lone(_) => char::REPLACEMENT_CHARACTER,
            };
            out.extend_from_slice(c.encode_utf8(&mut buffer).as_bytes());
        }
        out
    }

    /// The string as Rust text, with lone surrogates replaced as [`JsStr::to_utf8`] does.
    pub fn to_rust_string(&self) -> String {
        String::from_utf16_lossy(&self.0)
    }

    /// Decodes UTF-8 bytes the way Node.js decodes input and `TextDecoder` decodes patches:
    /// malformed sequences become U+FFFD.
    pub fn from_utf8_lossy(bytes: &[u8]) -> JsStr {
        JsStr(String::from_utf8_lossy(bytes).encode_utf16().collect())
    }
}

/// One code point of a string, with its position and width in code units.
#[derive(Debug, Clone, Copy)]
pub struct CodePoint {
    pub value: u32,
    pub index: usize,
    pub units: usize,
}

enum CodeUnitRun {
    Scalar(char),
    Lone(u16),
}

impl From<&str> for JsStr {
    fn from(value: &str) -> Self {
        JsStr(value.encode_utf16().collect())
    }
}

impl From<String> for JsStr {
    fn from(value: String) -> Self {
        JsStr::from(value.as_str())
    }
}

impl From<&JsStr> for JsStr {
    fn from(value: &JsStr) -> Self {
        value.clone()
    }
}

impl PartialEq<str> for JsStr {
    fn eq(&self, other: &str) -> bool {
        self.0.iter().copied().eq(other.encode_utf16())
    }
}

impl PartialEq<&str> for JsStr {
    fn eq(&self, other: &&str) -> bool {
        self == *other
    }
}

impl fmt::Debug for JsStr {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        write!(f, "{:?}", self.to_rust_string())
    }
}

impl fmt::Display for JsStr {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        write!(f, "{}", self.to_rust_string())
    }
}

/// Whether a code unit is matched by the JavaScript regular expression class `\s`, i.e. is
/// JavaScript white space or a line terminator.
pub fn is_js_whitespace(unit: u16) -> bool {
    matches!(
        unit,
        0x09 | 0x0a
            | 0x0b
            | 0x0c
            | 0x0d
            | 0x20
            | 0xa0
            | 0x1680
            | 0x2028
            | 0x2029
            | 0x202f
            | 0x205f
            | 0x3000
            | 0xfeff
    ) || (0x2000..=0x200a).contains(&unit)
}

/// Whether a code unit is matched by `[\n\r\u2028\u2029]`, the line terminators that stop the
/// regular expression metacharacter `.` and start a new line in error messages.
pub fn is_line_terminator(unit: u16) -> bool {
    matches!(unit, 0x0a | 0x0d | 0x2028 | 0x2029)
}
