//! JavaScript strings: sequences of UTF-16 code units, with the operations the
//! library uses on them (`slice`, `trim`, `split`, `toLowerCase`, ...).

use std::fmt;
use std::ops::AddAssign;

/// A JavaScript string: a sequence of UTF-16 code units, lone surrogates included.
#[derive(Clone, Default, PartialEq, Eq, PartialOrd, Ord, Hash)]
pub struct JsString {
    units: Vec<u16>,
}

impl JsString {
    pub fn new() -> Self {
        Self { units: Vec::new() }
    }

    pub fn from_units(units: Vec<u16>) -> Self {
        Self { units }
    }

    pub fn units(&self) -> &[u16] {
        &self.units
    }

    pub fn len(&self) -> usize {
        self.units.len()
    }

    pub fn is_empty(&self) -> bool {
        self.units.is_empty()
    }

    /// `str[index]`: the code unit at `index`, or `undefined` past the end.
    pub fn at(&self, index: usize) -> Option<u16> {
        self.units.get(index).copied()
    }

    /// `str[index]` as a string of one code unit (empty past the end).
    pub fn char_at(&self, index: usize) -> JsString {
        match self.at(index) {
            Some(unit) => JsString::from_units(vec![unit]),
            None => JsString::new(),
        }
    }

    /// `str.slice(start, end)` with both bounds already non-negative.
    pub fn slice(&self, start: usize, end: usize) -> JsString {
        let start = start.min(self.len());
        let end = end.min(self.len()).max(start);
        JsString::from_units(self.units[start..end].to_vec())
    }

    /// `str.slice(start)`
    pub fn slice_from(&self, start: usize) -> JsString {
        self.slice(start, self.len())
    }

    /// `str.slice(0, -count)`, including the `-0` case that yields an empty string.
    pub fn slice_neg_end(&self, count: usize) -> JsString {
        if count == 0 {
            return JsString::new();
        }
        self.slice(0, self.len().saturating_sub(count))
    }

    pub fn push(&mut self, unit: u16) {
        self.units.push(unit);
    }

    pub fn push_str(&mut self, text: &str) {
        self.units.extend(text.encode_utf16());
    }

    pub fn push_js(&mut self, other: &JsString) {
        self.units.extend_from_slice(&other.units);
    }

    pub fn concat(&self, other: &JsString) -> JsString {
        let mut out = self.clone();
        out.push_js(other);
        out
    }

    /// `str.repeat(count)`
    pub fn repeat(&self, count: usize) -> JsString {
        let mut out = Vec::with_capacity(self.len() * count);
        for _ in 0..count {
            out.extend_from_slice(&self.units);
        }
        JsString::from_units(out)
    }

    pub fn starts_with(&self, prefix: &str) -> bool {
        let prefix: Vec<u16> = prefix.encode_utf16().collect();
        self.units.starts_with(&prefix)
    }

    pub fn starts_with_js(&self, prefix: &JsString) -> bool {
        self.units.starts_with(prefix.units())
    }

    pub fn index_of(&self, needle: &[u16], from: usize) -> Option<usize> {
        if needle.is_empty() {
            return Some(from.min(self.len()));
        }
        if self.len() < needle.len() {
            return None;
        }
        (from..=self.len() - needle.len()).find(|&i| &self.units[i..i + needle.len()] == needle)
    }

    /// `str.lastIndexOf(unit, from)`; `from` of `None` searches the whole string.
    pub fn last_index_of(&self, unit: u16, from: Option<usize>) -> Option<usize> {
        let last = match from {
            Some(from) => from.min(self.len().saturating_sub(1)),
            None => self.len().checked_sub(1)?,
        };
        (0..=last).rev().find(|&i| self.units[i] == unit)
    }

    pub fn includes_unit(&self, unit: u16) -> bool {
        self.units.contains(&unit)
    }

    pub fn includes(&self, needle: &str) -> bool {
        let needle: Vec<u16> = needle.encode_utf16().collect();
        self.index_of(&needle, 0).is_some()
    }

    /// `str.split(separator)` for a one code unit separator.
    pub fn split(&self, separator: u16) -> Vec<JsString> {
        self.split_any(&[separator])
    }

    /// `str.split(/[ab]/)`: split at every code unit in `separators`.
    pub fn split_any(&self, separators: &[u16]) -> Vec<JsString> {
        let mut parts = Vec::new();
        let mut current = JsString::new();
        for &unit in &self.units {
            if separators.contains(&unit) {
                parts.push(std::mem::take(&mut current));
            } else {
                current.push(unit);
            }
        }
        parts.push(current);
        parts
    }

    /// `str.trim()`: strips white space and line terminators from both ends.
    pub fn trim(&self) -> JsString {
        let mut start = 0;
        let mut end = self.len();
        while start < end && is_js_white_space(self.units[start]) {
            start += 1;
        }
        while end > start && is_js_white_space(self.units[end - 1]) {
            end -= 1;
        }
        self.slice(start, end)
    }

    /// `str.toLowerCase()`: the Unicode default case conversion, lone surrogates kept.
    pub fn to_lower_case(&self) -> JsString {
        let mut out = JsString::new();
        let mut run = String::new();
        let mut index = 0;
        while index < self.len() {
            match decode_at(&self.units, index) {
                (Some(ch), width) => {
                    run.push(ch);
                    index += width;
                }
                (None, _) => {
                    out.push_str(&run.to_lowercase());
                    run.clear();
                    out.push(self.units[index]);
                    index += 1;
                }
            }
        }
        out.push_str(&run.to_lowercase());
        out
    }

    /// The code points of the string, as `for (const ch of str)` yields them.
    pub fn code_points(&self) -> Vec<JsString> {
        let mut out = Vec::new();
        let mut index = 0;
        while index < self.len() {
            let (_, width) = decode_at(&self.units, index);
            out.push(self.slice(index, index + width));
            index += width;
        }
        out
    }

    /// The string as UTF-8, with unpaired surrogates replaced, for display and output.
    pub fn to_utf8(&self) -> String {
        String::from_utf16_lossy(&self.units)
    }
}

/// The code point starting at `index`, and how many code units it spans. A lone
/// surrogate decodes to `None` and spans one code unit.
fn decode_at(units: &[u16], index: usize) -> (Option<char>, usize) {
    let unit = units[index];
    if (0xd800..0xdc00).contains(&unit) {
        if let Some(&low) = units.get(index + 1) {
            if (0xdc00..0xe000).contains(&low) {
                let code = 0x10000 + (((unit as u32) - 0xd800) << 10) + ((low as u32) - 0xdc00);
                return (char::from_u32(code), 2);
            }
        }
        return (None, 1);
    }
    if (0xdc00..0xe000).contains(&unit) {
        return (None, 1);
    }
    (char::from_u32(unit as u32), 1)
}

/// The code units `String.prototype.trim` strips: WhiteSpace and LineTerminator.
pub fn is_js_white_space(unit: u16) -> bool {
    matches!(
        unit,
        0x09 | 0x0a | 0x0b | 0x0c | 0x0d | 0x20 | 0xa0 | 0x1680 | 0x2000
            ..=0x200a | 0x2028 | 0x2029 | 0x202f | 0x205f | 0x3000 | 0xfeff
    )
}

impl From<&str> for JsString {
    fn from(text: &str) -> Self {
        JsString::from_units(text.encode_utf16().collect())
    }
}

impl From<String> for JsString {
    fn from(text: String) -> Self {
        JsString::from(text.as_str())
    }
}

impl From<char> for JsString {
    fn from(ch: char) -> Self {
        let mut buffer = [0u16; 2];
        JsString::from_units(ch.encode_utf16(&mut buffer).to_vec())
    }
}

impl AddAssign<&JsString> for JsString {
    fn add_assign(&mut self, other: &JsString) {
        self.push_js(other);
    }
}

impl AddAssign<&str> for JsString {
    fn add_assign(&mut self, other: &str) {
        self.push_str(other);
    }
}

impl AddAssign<u16> for JsString {
    fn add_assign(&mut self, other: u16) {
        self.push(other);
    }
}

impl PartialEq<str> for JsString {
    fn eq(&self, other: &str) -> bool {
        self.units.iter().copied().eq(other.encode_utf16())
    }
}

impl PartialEq<&str> for JsString {
    fn eq(&self, other: &&str) -> bool {
        self == *other
    }
}

impl fmt::Display for JsString {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        f.write_str(&self.to_utf8())
    }
}

impl fmt::Debug for JsString {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        write!(f, "{:?}", self.to_utf8())
    }
}

/// Shorthand for `JsString::from`.
pub fn js(text: &str) -> JsString {
    JsString::from(text)
}
