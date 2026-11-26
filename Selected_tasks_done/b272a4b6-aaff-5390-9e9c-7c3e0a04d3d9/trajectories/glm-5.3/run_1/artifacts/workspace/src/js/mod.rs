// Copyright (c) 2009-2015, Kevin Decker <kpdecker@gmail.com>
// All rights reserved. BSD-3-Clause; see ./LICENSE.
//
//! The JavaScript runtime semantics that the library is specified against: JavaScript
//! strings (arrays of UTF-16 code units), JavaScript values with objects that keep
//! their properties in insertion order, and JavaScript's notions of truthiness.
//!
//! The ported library is specified by the behaviour of the original TypeScript code
//! under a JavaScript runtime, so these types reproduce that runtime's strings and
//! values rather than Rust's.

pub mod case_tables;
pub mod json;
pub mod number;
pub mod unicode;

pub use json::{json_parse, json_stringify, json_stringify_indent};
pub use number::{number_to_string, to_int32, to_number, to_string_value};
pub use unicode::{is_js_whitespace, to_lower_case, trim, utf8_decode, utf8_encode};

use std::rc::Rc;

/// A JavaScript error, identified only by the `name` and `message` that the command
/// reports.
#[derive(Clone, Debug, PartialEq, Eq)]
pub struct JsError {
    pub name: JsString,
    pub message: JsString,
}

impl JsError {
    pub fn new(name: &str, message: impl Into<JsString>) -> Self {
        JsError {
            name: JsString::from(name),
            message: message.into(),
        }
    }

    /// An error as `new Error(message)` creates it: the errors the library throws.
    pub fn error(message: impl Into<JsString>) -> Self {
        Self::new("Error", message)
    }

    /// A `TypeError`, as thrown by the JavaScript runtime.
    pub fn type_error(message: impl Into<JsString>) -> Self {
        Self::new("TypeError", message)
    }

    /// A `SyntaxError`, as thrown by `JSON.parse` on input it cannot parse.
    pub fn syntax_error(message: impl Into<JsString>) -> Self {
        Self::new("SyntaxError", message)
    }

    /// `TypeError` for reading a property of `undefined` or `null`, as V8 words it.
    pub fn cannot_read_properties(value: &str, property: &str) -> Self {
        Self::type_error(JsString::from(format!(
            "Cannot read properties of {value} (reading '{property}')"
        )))
    }

    /// `TypeError` for calling a method that the receiver does not have, as V8 words
    /// it when the receiver is a named value.
    pub fn not_a_function(value: &str) -> Self {
        Self::type_error(JsString::from(format!("{value} is not a function")))
    }
}

/// A JavaScript string: a sequence of UTF-16 code units. Lone surrogates are
/// representable, and every length, index and slice counts code units, exactly as the
/// original code does.
#[derive(Clone, Debug, Default, PartialEq, Eq, PartialOrd, Ord, Hash)]
pub struct JsString {
    units: Vec<u16>,
}

impl JsString {
    pub fn new() -> Self {
        JsString { units: Vec::new() }
    }

    pub fn from_units(units: Vec<u16>) -> Self {
        JsString { units }
    }

    /// Decodes UTF-8 bytes as `TextDecoder` does: invalid bytes become U+FFFD.
    pub fn from_utf8(bytes: &[u8]) -> Self {
        unicode::utf8_decode(bytes)
    }

    pub fn as_units(&self) -> &[u16] {
        &self.units
    }

    /// `String.prototype.length`: the number of code units.
    pub fn len(&self) -> usize {
        self.units.len()
    }

    pub fn is_empty(&self) -> bool {
        self.units.is_empty()
    }

    /// JavaScript's truthiness for a string: only the empty string is falsy.
    pub fn is_truthy(&self) -> bool {
        !self.units.is_empty()
    }

    /// `str[i]`: the code unit at `i`, or `None` when `i` is out of range.
    pub fn unit(&self, i: usize) -> Option<u16> {
        self.units.get(i).copied()
    }

    pub fn first_unit(&self) -> Option<u16> {
        self.units.first().copied()
    }

    pub fn last_unit(&self) -> Option<u16> {
        self.units.last().copied()
    }

    /// The part of the string between code unit indices `start` (inclusive) and `end`
    /// (exclusive), both clamped to the string.
    pub fn slice(&self, start: usize, end: usize) -> Self {
        let len = self.units.len();
        let start = start.min(len);
        let end = end.min(len).max(start);
        JsString {
            units: self.units[start..end].to_vec(),
        }
    }

    /// `str.substring(start, end)`, with the clamping JavaScript does.
    pub fn substring(&self, start: usize, end: usize) -> Self {
        let (a, b) = if start > end {
            (end, start)
        } else {
            (start, end)
        };
        self.slice(a, b)
    }

    /// The last `n` code units, or the whole string when it is shorter.
    pub fn slice_from_end(&self, n: usize) -> Self {
        let start = self.units.len().saturating_sub(n);
        JsString {
            units: self.units[start..].to_vec(),
        }
    }

    pub fn push_unit(&mut self, unit: u16) {
        self.units.push(unit);
    }

    pub fn push(&mut self, other: &JsString) {
        self.units.extend_from_slice(&other.units);
    }

    pub fn push_str(&mut self, s: &str) {
        self.units.extend(s.encode_utf16());
    }

    pub fn concat(&self, other: &JsString) -> Self {
        let mut out = JsString {
            units: self.units.clone(),
        };
        out.push(other);
        out
    }

    /// `String.prototype.indexOf(searchElement, fromIndex)`.
    pub fn index_of(&self, needle: &JsString, from: usize) -> Option<usize> {
        if needle.units.is_empty() {
            return Some(from.min(self.units.len()));
        }
        if from > self.units.len() || needle.units.len() > self.units.len() - from {
            return None;
        }
        self.units[from..]
            .windows(needle.units.len())
            .position(|w| w == needle.units)
            .map(|i| i + from)
    }

    pub fn starts_with(&self, prefix: &JsString) -> bool {
        prefix.units.len() <= self.units.len() && self.units[..prefix.units.len()] == prefix.units
    }

    pub fn ends_with(&self, suffix: &JsString) -> bool {
        suffix.units.len() <= self.units.len()
            && self.units[self.units.len() - suffix.units.len()..] == suffix.units
    }

    pub fn contains(&self, needle: &JsString) -> bool {
        self.index_of(needle, 0).is_some()
    }

    /// The code points of the string, as `Array.from` (and `for ... of`) see them:
    /// an unpaired surrogate is yielded as itself.
    pub fn code_points(&self) -> impl Iterator<Item = u32> + '_ {
        let mut i = 0;
        let units = &self.units;
        std::iter::from_fn(move || {
            let a = *units.get(i)?;
            i += 1;
            if (0xD800..0xDC00).contains(&a) {
                if let Some(&b) = units.get(i) {
                    if (0xDC00..0xE000).contains(&b) {
                        i += 1;
                        return Some(0x10000 + ((a as u32 - 0xD800) << 10) + (b as u32 - 0xDC00));
                    }
                }
            }
            Some(a as u32)
        })
    }

    /// The Unicode default case conversion to lower case, as JavaScript's
    /// `toLowerCase` applies it (including the Greek final sigma condition).
    pub fn to_lower_case(&self) -> Self {
        unicode::to_lower_case(self)
    }

    /// `String.prototype.trim`: strips JavaScript white space and line terminators.
    pub fn trim(&self) -> Self {
        unicode::trim(self)
    }

    /// The string as Rust text, with lone surrogates replaced by U+FFFD. Only used
    /// where the result is known to be valid Unicode: JSON output escapes lone
    /// surrogates itself.
    pub fn to_rust_string(&self) -> String {
        String::from_utf16_lossy(&self.units)
    }

    /// `str.split(sep)` for a single code unit separator.
    pub fn split_on_char(&self, sep: u16) -> Vec<JsString> {
        let mut out = Vec::new();
        let mut start = 0;
        for (i, &u) in self.units.iter().enumerate() {
            if u == sep {
                out.push(JsString {
                    units: self.units[start..i].to_vec(),
                });
                start = i + 1;
            }
        }
        out.push(JsString {
            units: self.units[start..].to_vec(),
        });
        out
    }
}

impl From<&str> for JsString {
    fn from(s: &str) -> Self {
        JsString {
            units: s.encode_utf16().collect(),
        }
    }
}

impl PartialEq<str> for JsString {
    fn eq(&self, other: &str) -> bool {
        self.units == other.encode_utf16().collect::<Vec<u16>>()
    }
}

impl PartialEq<&str> for JsString {
    fn eq(&self, other: &&str) -> bool {
        self == *other
    }
}

impl From<String> for JsString {
    fn from(s: String) -> Self {
        JsString::from(s.as_str())
    }
}

impl From<&JsString> for JsString {
    fn from(s: &JsString) -> Self {
        s.clone()
    }
}

/// A JavaScript object: its own properties, in the order they were defined. A value
/// of `JsValue::Undefined` records a property that exists with the value `undefined`,
/// which `JSON.stringify` skips but property order still records.
#[derive(Clone, Debug, Default, PartialEq)]
pub struct JsObject {
    entries: Vec<(JsString, JsValue)>,
}

impl JsObject {
    pub fn new() -> Self {
        JsObject {
            entries: Vec::new(),
        }
    }

    /// Defines a property, as the object spread, `JSON.parse` and
    /// `Object.defineProperty` do: a property that already exists keeps its position
    /// and takes the new value.
    pub fn define(&mut self, key: &str, value: JsValue) {
        let key = JsString::from(key);
        if let Some(entry) = self.entries.iter_mut().find(|(k, _)| *k == key) {
            entry.1 = value;
        } else {
            self.entries.push((key, value));
        }
    }

    /// Defines a property with a string key.
    pub fn define_key(&mut self, key: JsString, value: JsValue) {
        if let Some(entry) = self.entries.iter_mut().find(|(k, _)| *k == key) {
            entry.1 = value;
        } else {
            self.entries.push((key, value));
        }
    }

    /// Assigns a property, as `obj[key] = value` does: assigning `__proto__` sets the
    /// prototype instead of defining a property when the value is an object, and does
    /// nothing otherwise. Nothing reads inherited properties, so no prototype is
    /// stored.
    pub fn set(&mut self, key: &str, value: JsValue) {
        if key == "__proto__" {
            return;
        }
        self.define(key, value);
    }

    pub fn get(&self, key: &str) -> Option<&JsValue> {
        self.get_by_key(&JsString::from(key))
    }

    pub fn get_by_key(&self, key: &JsString) -> Option<&JsValue> {
        self.entries.iter().find(|(k, _)| k == key).map(|(_, v)| v)
    }

    /// Assigns a property with a string key, as `obj[key] = value` does.
    pub fn set_key(&mut self, key: &JsString, value: JsValue) {
        if key == &JsString::from("__proto__") {
            return;
        }
        self.define_key(key.clone(), value);
    }

    /// Whether an own property with this key exists.
    pub fn has_key(&self, key: &JsString) -> bool {
        self.entries.iter().any(|(k, _)| k == key)
    }

    /// Whether `Object.hasOwn` would be true.
    pub fn has_own(&self, key: &str) -> bool {
        let key = JsString::from(key);
        self.entries.iter().any(|(k, _)| *k == key)
    }

    pub fn delete(&mut self, key: &str) {
        let key = JsString::from(key);
        self.entries.retain(|(k, _)| *k != key);
    }

    /// The own properties, in definition order.
    pub fn entries(&self) -> &[(JsString, JsValue)] {
        &self.entries
    }

    pub fn keys(&self) -> impl Iterator<Item = &JsString> {
        self.entries.iter().map(|(k, _)| k)
    }

    pub fn len(&self) -> usize {
        self.entries.len()
    }

    pub fn is_empty(&self) -> bool {
        self.entries.is_empty()
    }
}

/// A JavaScript value. Objects and arrays are shared, so that strict equality (`===`)
/// compares their identity, as it does in JavaScript.
#[derive(Clone, Debug, Default, PartialEq)]
pub enum JsValue {
    #[default]
    Undefined,
    Null,
    Bool(bool),
    Number(f64),
    Str(JsString),
    Object(Rc<JsObject>),
    Array(Rc<Vec<JsValue>>),
}

impl JsValue {
    pub fn str(s: impl Into<JsString>) -> Self {
        JsValue::Str(s.into())
    }

    pub fn object(obj: JsObject) -> Self {
        JsValue::Object(Rc::new(obj))
    }

    pub fn array(items: Vec<JsValue>) -> Self {
        JsValue::Array(Rc::new(items))
    }

    /// Whether the value is `undefined` or `null` (`== null`).
    pub fn is_nullish(&self) -> bool {
        matches!(self, JsValue::Undefined | JsValue::Null)
    }

    /// Whether the value is an object, as the front end means it: not an array, not
    /// `null`, not a primitive.
    pub fn is_object(&self) -> bool {
        matches!(self, JsValue::Object(_))
    }

    pub fn is_array(&self) -> bool {
        matches!(self, JsValue::Array(_))
    }

    pub fn as_str(&self) -> Option<&JsString> {
        match self {
            JsValue::Str(s) => Some(s),
            _ => None,
        }
    }

    pub fn as_object(&self) -> Option<&Rc<JsObject>> {
        match self {
            JsValue::Object(o) => Some(o),
            _ => None,
        }
    }

    pub fn as_array(&self) -> Option<&Rc<Vec<JsValue>>> {
        match self {
            JsValue::Array(a) => Some(a),
            _ => None,
        }
    }

    pub fn as_number(&self) -> Option<f64> {
        match self {
            JsValue::Number(n) => Some(*n),
            _ => None,
        }
    }

    pub fn as_bool(&self) -> Option<bool> {
        match self {
            JsValue::Bool(b) => Some(*b),
            _ => None,
        }
    }

    /// JavaScript's notion of truthiness.
    pub fn is_truthy(&self) -> bool {
        match self {
            JsValue::Undefined | JsValue::Null => false,
            JsValue::Bool(b) => *b,
            JsValue::Number(n) => *n != 0.0 && !n.is_nan(),
            JsValue::Str(s) => !s.is_empty(),
            JsValue::Object(_) | JsValue::Array(_) => true,
        }
    }

    /// Strict equality (`===`): NaN is not equal to itself, and objects compare by
    /// identity.
    pub fn strict_equals(&self, other: &JsValue) -> bool {
        match (self, other) {
            (JsValue::Undefined, JsValue::Undefined) | (JsValue::Null, JsValue::Null) => true,
            (JsValue::Bool(a), JsValue::Bool(b)) => a == b,
            (JsValue::Number(a), JsValue::Number(b)) => a == b,
            (JsValue::Str(a), JsValue::Str(b)) => a == b,
            (JsValue::Object(a), JsValue::Object(b)) => Rc::ptr_eq(a, b),
            (JsValue::Array(a), JsValue::Array(b)) => Rc::ptr_eq(a, b),
            _ => false,
        }
    }

    /// The name that `typeof` gives the value.
    pub fn type_of(&self) -> &'static str {
        match self {
            JsValue::Undefined => "undefined",
            JsValue::Null => "object",
            JsValue::Bool(_) => "boolean",
            JsValue::Number(_) => "number",
            JsValue::Str(_) => "string",
            JsValue::Object(_) | JsValue::Array(_) => "object",
        }
    }
}

/// Reads `array[index]` where `index` is a JavaScript number: only a non-negative
/// integral index within the array names an element.
pub fn js_index<T>(array: &[T], index: f64) -> Option<&T> {
    if index >= 0.0 && index.fract() == 0.0 && index <= array.len() as f64 {
        array.get(index as usize)
    } else {
        None
    }
}

/// `Math.min`, which yields NaN when either argument is NaN.
pub fn js_min(a: f64, b: f64) -> f64 {
    if a.is_nan() || b.is_nan() {
        f64::NAN
    } else if a < b {
        a
    } else {
        b
    }
}

/// `Math.max`, which yields NaN when either argument is NaN.
pub fn js_max(a: f64, b: f64) -> f64 {
    if a.is_nan() || b.is_nan() {
        f64::NAN
    } else if a > b {
        a
    } else {
        b
    }
}
