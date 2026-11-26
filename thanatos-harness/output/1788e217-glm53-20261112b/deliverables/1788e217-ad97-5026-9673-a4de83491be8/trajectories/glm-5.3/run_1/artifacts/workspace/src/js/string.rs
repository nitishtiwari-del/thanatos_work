// SPDX-License-Identifier: MIT
// Copyright (c) 2017-present, Jon Schlinkert.

//! JavaScript strings: sequences of UTF-16 code units. Lengths, indices and
//! every character class in the port count code units, and lone surrogates
//! are preserved, exactly as in the reference implementation.

/// A JavaScript string: a sequence of UTF-16 code units.
#[derive(Clone, Default, PartialEq, Eq, Hash)]
pub struct JString(pub Vec<u16>);

/// Helpers for building and inspecting [`JString`]s.
pub trait Js {
    fn to_js(&self) -> JString;
}

impl Js for str {
    fn to_js(&self) -> JString {
        JString(self.encode_utf16().collect())
    }
}

impl Js for String {
    fn to_js(&self) -> JString {
        self.as_str().to_js()
    }
}

impl JString {
    /// An empty string.
    pub fn new() -> Self {
        JString(Vec::new())
    }

    pub fn from_units(units: &[u16]) -> Self {
        JString(units.to_vec())
    }

    pub fn from_char(c: char) -> Self {
        JString(char_units(c))
    }

    pub fn len(&self) -> usize {
        self.0.len()
    }

    pub fn is_empty(&self) -> bool {
        self.0.is_empty()
    }

    pub fn unit(&self, i: usize) -> Option<u16> {
        self.0.get(i).copied()
    }

    /// `String.prototype.charCodeAt` (returns `NaN` in JavaScript; callers
    /// that would observe that use [`JString::char_code_at`] instead).
    pub fn char_code_at(&self, i: usize) -> Option<u16> {
        self.unit(i)
    }

    /// The code unit at `i`, or `0` when out of range (`charCodeAt` returning
    /// `NaN` compared as a number is falsy everywhere the library uses it).
    pub fn code_at(&self, i: usize) -> u16 {
        self.0.get(i).copied().unwrap_or(0)
    }

    pub fn push_unit(&mut self, u: u16) {
        self.0.push(u);
    }

    pub fn push_str(&mut self, s: &str) {
        self.0.extend(s.encode_utf16());
    }

    pub fn push_js(&mut self, other: &JString) {
        self.0.extend_from_slice(&other.0);
    }

    /// `String.prototype.slice(start, end)` with `i32` semantics.
    pub fn slice(&self, start: i32, end: Option<i32>) -> JString {
        let len = self.len() as i32;
        let norm = |v: i32| -> usize {
            if v < 0 {
                (len + v).max(0) as usize
            } else {
                v.min(len) as usize
            }
        };
        let s = norm(start);
        let e = match end {
            None => norm(len),
            Some(v) => norm(v),
        };
        if s >= e {
            return JString::new();
        }
        JString::from_units(&self.0[s..e])
    }

    /// `String.prototype.substring(start, end)`.
    pub fn substring(&self, start: i32, end: Option<i32>) -> JString {
        let len = self.len() as i32;
        let clamp = |v: i32| v.clamp(0, len);
        let mut s = clamp(start);
        let mut e = match end {
            None => len,
            Some(v) => clamp(v),
        };
        if s > e {
            std::mem::swap(&mut s, &mut e);
        }
        JString::from_units(&self.0[s as usize..e as usize])
    }

    pub fn starts_with(&self, prefix: &str) -> bool {
        let p: Vec<u16> = prefix.encode_utf16().collect();
        self.0.len() >= p.len() && self.0[..p.len()] == p[..]
    }

    pub fn ends_with(&self, suffix: &str) -> bool {
        let p: Vec<u16> = suffix.encode_utf16().collect();
        self.0.len() >= p.len() && self.0[self.0.len() - p.len()..] == p[..]
    }

    pub fn index_of(&self, needle: &str, from: usize) -> Option<usize> {
        let n: Vec<u16> = needle.encode_utf16().collect();
        if n.is_empty() {
            return Some(from.min(self.len()));
        }
        if self.len() < n.len() {
            return None;
        }
        let start = from.min(self.len() - n.len());
        let mut i = start;
        while i + n.len() <= self.len() {
            if self.0[i..i + n.len()] == n[..] {
                return Some(i);
            }
            i += 1;
        }
        None
    }

    /// `String.prototype.lastIndexOf(searchString, position)`.
    pub fn last_index_of(&self, needle: &str, position: Option<usize>) -> Option<usize> {
        let n: Vec<u16> = needle.encode_utf16().collect();
        if n.is_empty() {
            let len = self.len();
            let pos = position
                .map(|p| p.min(len.saturating_sub(1)))
                .unwrap_or(len);
            return Some(pos.min(len));
        }
        let limit = match position {
            None => self.len(),
            Some(p) => p + n.len(),
        };
        if limit > self.len() || limit < n.len() {
            if n.len() > self.len() {
                return None;
            }
            return None;
        }
        let mut i = limit - n.len();
        loop {
            if self.0[i..i + n.len()] == n[..] {
                return Some(i);
            }
            if i == 0 {
                return None;
            }
            i -= 1;
        }
    }

    /// `String.prototype.lastIndexOf(searchElement, position)` for a single
    /// code unit, as used by `String.prototype.lastIndexOf` on one-character
    /// strings.
    pub fn last_index_of_unit(&self, unit: u16, position: Option<usize>) -> Option<usize> {
        let len = self.len();
        let limit = match position {
            None => len,
            Some(p) if p >= len => len,
            Some(p) => p + 1,
        };
        let mut i = limit;
        while i > 0 {
            i -= 1;
            if self.0[i] == unit {
                return Some(i);
            }
        }
        None
    }

    /// Whether the string contains a single code unit.
    pub fn contains_unit(&self, unit: u16) -> bool {
        self.0.contains(&unit)
    }

    pub fn contains(&self, needle: &str) -> bool {
        self.index_of(needle, 0).is_some()
    }

    pub fn concat(&self, other: &JString) -> JString {
        let mut v = self.0.clone();
        v.extend_from_slice(&other.0);
        JString(v)
    }

    /// `String.prototype.split(sep)` where `sep` is a single-unit string.
    pub fn split_unit(&self, sep: u16) -> Vec<JString> {
        self.0
            .split(|&c| c == sep)
            .map(|p| JString(p.to_vec()))
            .collect()
    }

    /// `String.prototype.split(separator)` for a string separator of any length.
    pub fn split(&self, sep: &str) -> Vec<JString> {
        let n: Vec<u16> = sep.encode_utf16().collect();
        if n.is_empty() {
            return vec![self.clone()];
        }
        let mut parts = Vec::new();
        let mut start = 0;
        if self.len() >= n.len() {
            let mut i = 0;
            while i + n.len() <= self.len() {
                if self.0[i..i + n.len()] == n[..] {
                    parts.push(JString::from_units(&self.0[start..i]));
                    i += n.len();
                    start = i;
                    continue;
                }
                i += 1;
            }
        }
        parts.push(JString::from_units(&self.0[start..]));
        parts
    }

    /// `String.prototype.trim()` (ECMAScript `WhiteSpace` and `LineTerminator`).
    pub fn trim(&self) -> JString {
        let is_ws = |c: u16| is_js_whitespace(c);
        let mut start = 0;
        let mut end = self.len();
        while start < end && is_ws(self.0[start]) {
            start += 1;
        }
        while end > start && is_ws(self.0[end - 1]) {
            end -= 1;
        }
        JString::from_units(&self.0[start..end])
    }

    /// `String.prototype.toLowerCase()` for the whole string, including the
    /// special mappings and context-sensitive `Final_Sigma` rule of Unicode.
    pub fn to_lower_case(&self) -> JString {
        lower_case(&self.0)
    }

    /// `String.prototype.toUpperCase()` per code point.
    pub fn to_upper_case(&self) -> JString {
        upper_case(&self.0)
    }

    /// The string as Rust `String`s joined by U+FFFD for lone surrogates.
    /// Only used where the reference would never see a lone surrogate.
    pub fn to_rust_string(&self) -> String {
        String::from_utf16_lossy(&self.0)
    }

    /// Equality with a `&str`.
    pub fn eq_str(&self, other: &str) -> bool {
        self.0.iter().copied().eq(other.encode_utf16())
    }

    pub fn as_units(&self) -> &[u16] {
        &self.0
    }
}

/// ECMAScript `WhiteSpace` and `LineTerminator` code units.
pub fn is_js_whitespace(c: u16) -> bool {
    matches!(
        c,
        0x0009
            | 0x000A
            | 0x000B
            | 0x000C
            | 0x000D
            | 0x0020
            | 0x00A0
            | 0x1680
            | 0x2028
            | 0x2029
            | 0x202F
            | 0x205F
            | 0x3000
            | 0xFEFF
    ) || (0x2000..=0x200A).contains(&c)
}

/// JavaScript `String.prototype.toLowerCase`: Unicode default case conversion,
/// applied per code point with the `Final_Sigma` context rule. Lone surrogates
/// and code points without a lowercase mapping are copied unchanged.
fn lower_case(units: &[u16]) -> JString {
    let mut out: Vec<u16> = Vec::with_capacity(units.len());
    let mut i = 0;
    while i < units.len() {
        let c = units[i];
        if (0xD800..0xDC00).contains(&c)
            && i + 1 < units.len()
            && (0xDC00..0xE000).contains(&units[i + 1])
        {
            let cp = 0x10000 + (((c as u32) - 0xD800) << 10) + ((units[i + 1] as u32) - 0xDC00);
            let ch = char::from_u32(cp).unwrap_or('\u{FFFD}');
            // Final_Sigma context rules.
            if ch == 'Σ' {
                if is_final_sigma_before(units, i) && !is_final_sigma_after(units, i + 2) {
                    out.push(0x03C2);
                } else {
                    out.push(0x03C3);
                }
            } else {
                out.extend(char_lower(ch));
            }
            i += 2;
        } else if (0xD800..0xE000).contains(&c) {
            // Lone surrogate: unchanged.
            out.push(c);
            i += 1;
        } else {
            let ch = char::from_u32(c as u32).unwrap();
            if ch == 'Σ' {
                if is_final_sigma_before(units, i) && !is_final_sigma_after(units, i + 1) {
                    out.push(0x03C2);
                } else {
                    out.push(0x03C3);
                }
            } else {
                out.extend(char_lower(ch));
            }
            i += 1;
        }
    }
    JString(out)
}

/// Whether the character before `pos` is a cased letter immediately or through
/// uncased letters (one half of the Unicode `Final_Sigma` condition).
fn is_final_sigma_before(units: &[u16], pos: usize) -> bool {
    let mut i = pos;
    while i > 0 {
        i -= 1;
        let cp = units[i];
        let ch = match char::from_u32(cp as u32) {
            Some(c) => c,
            None => return false,
        };
        if is_case_ignorable(ch) {
            continue;
        }
        return is_cased(ch);
    }
    false
}

/// Whether the character at `pos` is a cased letter (the other half of the
/// Unicode `Final_Sigma` condition).
fn is_final_sigma_after(units: &[u16], pos: usize) -> bool {
    let mut i = pos;
    while i < units.len() {
        let cp = units[i];
        let ch = match char::from_u32(cp as u32) {
            Some(c) => c,
            None => return false,
        };
        if is_case_ignorable(ch) {
            i += 1;
            continue;
        }
        return is_cased(ch);
    }
    false
}

/// Approximation of the Unicode `Case_Ignorable` property.
fn is_case_ignorable(c: char) -> bool {
    let u = c as u32;
    if u == 0 {
        return false;
    }
    if c.is_whitespace() {
        return true;
    }
    // Common Case_Ignorable ranges (Mn, Me, Cf and a few Po/So characters).
    matches!(
        u,
        0x0027
            | 0x002E
            | 0x00AD
            | 0x00B7
            | 0x2018
            | 0x2019
            | 0x2024
            | 0x2027
            | 0x2028
            | 0x005F
            | 0x203F
            | 0x2040
            | 0x2054
            | 0xFE33
            | 0xFE34
            | 0xFE4D
            | 0xFE4E
            | 0xFE4F
            | 0xFF07
            | 0xFF0E
            | 0xFF3F
            | 0xFF65
    ) || (0x0300..=0x036F).contains(&u)
        || (0x0483..=0x0489).contains(&u)
        || (0x0591..=0x05BD).contains(&u)
        || (0x05BF..=0x05C2).contains(&u)
        || u == 0x05C4
        || u == 0x05C5
        || u == 0x05C7
        || (0x0610..=0x061A).contains(&u)
        || (0x064B..=0x065F).contains(&u)
        || u == 0x0670
        || (0x06D6..=0x06DC).contains(&u)
        || (0x06DF..=0x06E4).contains(&u)
        || (0x06E7..=0x06E8).contains(&u)
        || (0x06EA..=0x06ED).contains(&u)
        || u == 0x0711
        || (0x0730..=0x074A).contains(&u)
        || (0x07A6..=0x07B0).contains(&u)
        || (0x07EB..=0x07F3).contains(&u)
        || (0x0816..=0x0819).contains(&u)
        || (0x081B..=0x0823).contains(&u)
        || (0x0825..=0x0827).contains(&u)
        || (0x0829..=0x082D).contains(&u)
        || (0x0859..=0x085B).contains(&u)
        || (0x08D3..=0x08E1).contains(&u)
        || (0x08E3..=0x0902).contains(&u)
        || (0x093A..=0x093C).contains(&u)
        || (0x1AB0..=0x1AFF).contains(&u)
        || (0x1DC0..=0x1DFF).contains(&u)
        || (0x200B..=0x200F).contains(&u)
        || (0x202A..=0x202E).contains(&u)
        || (0x2060..=0x2064).contains(&u)
        || (0x2066..=0x206F).contains(&u)
        || (0x20D0..=0x20F0).contains(&u)
        || (0xFE00..=0xFE0F).contains(&u)
        || (0xFE20..=0xFE2F).contains(&u)
        || (0xFFF9..=0xFFFB).contains(&u)
        || (0x101FD..=0x101FE).contains(&u)
        || (0x1D167..=0x1D169).contains(&u)
        || (0x1D173..=0x1D182).contains(&u)
        || (0xE0100..=0xE01EF).contains(&u)
}

/// Approximation of the Unicode `Cased` property (letters with case).
fn is_cased(c: char) -> bool {
    let mut it = c.to_lowercase();
    let lower_single = it.next().map(|x| x as u32);
    if lower_single != Some(c as u32) {
        return true;
    }
    let mut it = c.to_uppercase();
    let upper_single = it.next().map(|x| x as u32);
    upper_single != Some(c as u32)
}

fn upper_case(units: &[u16]) -> JString {
    let mut out: Vec<u16> = Vec::with_capacity(units.len());
    let mut i = 0;
    while i < units.len() {
        let c = units[i];
        if (0xD800..0xDC00).contains(&c)
            && i + 1 < units.len()
            && (0xDC00..0xE000).contains(&units[i + 1])
        {
            let cp = 0x10000 + (((c as u32) - 0xD800) << 10) + ((units[i + 1] as u32) - 0xDC00);
            if let Some(ch) = char::from_u32(cp) {
                out.extend(char_upper(ch));
            }
            i += 2;
        } else if (0xD800..0xE000).contains(&c) {
            out.push(c);
            i += 1;
        } else if let Some(ch) = char::from_u32(c as u32) {
            out.extend(char_upper(ch));
            i += 1;
        } else {
            out.push(c);
            i += 1;
        }
    }
    JString(out)
}

/// The UTF-16 code units of a code point.
fn char_units(c: char) -> Vec<u16> {
    let mut buf = [0u16; 2];
    c.encode_utf16(&mut buf).to_vec()
}

/// The lowercase mapping of a code point as UTF-16 code units.
fn char_lower(c: char) -> Vec<u16> {
    c.to_lowercase().flat_map(char_units).collect()
}

/// The uppercase mapping of a code point as UTF-16 code units.
fn char_upper(c: char) -> Vec<u16> {
    c.to_uppercase().flat_map(char_units).collect()
}

impl std::fmt::Debug for JString {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        write!(f, "{:?}", self.to_rust_string())
    }
}

impl std::fmt::Display for JString {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        write!(f, "{}", self.to_rust_string())
    }
}

/// Builds a `JString` from a `&str`.
pub fn js(s: &str) -> JString {
    s.to_js()
}
