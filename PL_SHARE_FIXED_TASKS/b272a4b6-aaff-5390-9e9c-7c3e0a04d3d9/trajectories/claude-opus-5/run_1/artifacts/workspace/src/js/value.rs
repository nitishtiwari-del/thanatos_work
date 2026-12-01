// Copyright (c) 2009-2015, Kevin Decker <kpdecker@gmail.com>
// All rights reserved. BSD-3-Clause; see LICENSE.

//! JavaScript values, as a JSON request can carry them.

use super::string::JsStr;

/// A JavaScript value.
#[derive(Debug, Clone, Default)]
pub enum Value {
    #[default]
    Undefined,
    Null,
    Bool(bool),
    Number(f64),
    String(JsStr),
    Array(Vec<Value>),
    Object(JsObject),
}

impl Value {
    pub fn string(text: impl Into<JsStr>) -> Value {
        Value::String(text.into())
    }

    pub fn is_undefined(&self) -> bool {
        matches!(self, Value::Undefined)
    }

    /// `value == null`, i.e. `undefined` or `null`.
    pub fn is_nullish(&self) -> bool {
        matches!(self, Value::Undefined | Value::Null)
    }

    /// JavaScript truthiness.
    pub fn is_truthy(&self) -> bool {
        match self {
            Value::Undefined | Value::Null => false,
            Value::Bool(flag) => *flag,
            Value::Number(number) => *number != 0.0 && !number.is_nan(),
            Value::String(text) => !text.is_empty(),
            Value::Array(_) | Value::Object(_) => true,
        }
    }

    pub fn as_string(&self) -> Option<&JsStr> {
        match self {
            Value::String(text) => Some(text),
            _ => None,
        }
    }

    pub fn as_number(&self) -> Option<f64> {
        match self {
            Value::Number(number) => Some(*number),
            _ => None,
        }
    }

    pub fn as_bool(&self) -> Option<bool> {
        match self {
            Value::Bool(flag) => Some(*flag),
            _ => None,
        }
    }

    pub fn as_array(&self) -> Option<&Vec<Value>> {
        match self {
            Value::Array(items) => Some(items),
            _ => None,
        }
    }

    pub fn as_object(&self) -> Option<&JsObject> {
        match self {
            Value::Object(object) => Some(object),
            _ => None,
        }
    }

    /// `left === right`.
    ///
    /// Objects and arrays compare by reference in JavaScript. Every object a request carries is
    /// freshly parsed, so no two of them are ever the same object, and strict equality on them is
    /// always false.
    pub fn strict_equals(&self, other: &Value) -> bool {
        match (self, other) {
            (Value::Undefined, Value::Undefined) | (Value::Null, Value::Null) => true,
            (Value::Bool(left), Value::Bool(right)) => left == right,
            (Value::Number(left), Value::Number(right)) => left == right,
            (Value::String(left), Value::String(right)) => left == right,
            _ => false,
        }
    }
}

/// A JavaScript object: properties in insertion order.
#[derive(Debug, Clone, Default)]
pub struct JsObject {
    entries: Vec<(JsStr, Value)>,
}

impl JsObject {
    pub fn new() -> Self {
        JsObject {
            entries: Vec::new(),
        }
    }

    /// Creates an own property, as `JSON.parse` does, keeping `__proto__` as an own property.
    pub fn define(&mut self, key: JsStr, value: Value) {
        match self.entries.iter_mut().find(|(name, _)| *name == key) {
            Some(entry) => entry.1 = value,
            None => self.entries.push((key, value)),
        }
    }

    /// Assigns a property, as `object[key] = value` does: assigning `__proto__` sets the
    /// prototype of the object instead of creating an own property, so the property is dropped.
    pub fn assign(&mut self, key: JsStr, value: Value) {
        if key == "__proto__" {
            return;
        }
        self.define(key, value);
    }

    pub fn delete(&mut self, key: &str) {
        self.entries.retain(|(name, _)| *name != key);
    }

    pub fn has_own(&self, key: &str) -> bool {
        self.entries.iter().any(|(name, _)| *name == key)
    }

    /// `object[key]`, which is `undefined` for a property that is not there.
    pub fn get(&self, key: &str) -> &Value {
        self.entries
            .iter()
            .find(|(name, _)| *name == key)
            .map(|(_, value)| value)
            .unwrap_or(&Value::Undefined)
    }

    pub fn get_js(&self, key: &JsStr) -> &Value {
        self.entries
            .iter()
            .find(|(name, _)| name == key)
            .map(|(_, value)| value)
            .unwrap_or(&Value::Undefined)
    }

    pub fn len(&self) -> usize {
        self.entries.len()
    }

    pub fn is_empty(&self) -> bool {
        self.entries.is_empty()
    }

    /// The own properties in the order JavaScript enumerates them: array-index keys first, in
    /// ascending numeric order, then the remaining keys in insertion order.
    pub fn own_entries(&self) -> Vec<&(JsStr, Value)> {
        let mut indexed: Vec<&(JsStr, Value)> = self
            .entries
            .iter()
            .filter(|(name, _)| array_index(name).is_some())
            .collect();
        indexed.sort_by_key(|(name, _)| array_index(name));
        let rest = self
            .entries
            .iter()
            .filter(|(name, _)| array_index(name).is_none());
        indexed.into_iter().chain(rest).collect()
    }
}

/// The array index a property name denotes, if it is the canonical decimal form of one.
fn array_index(key: &JsStr) -> Option<u32> {
    let text = key.to_rust_string();
    if text.is_empty() || text.len() > 10 || !text.bytes().all(|byte| byte.is_ascii_digit()) {
        return None;
    }
    if text.len() > 1 && text.starts_with('0') {
        return None;
    }
    match text.parse::<u32>() {
        // An array index is below 2^32 - 1; `4294967295` is an ordinary property name.
        Ok(index) if index != u32::MAX => Some(index),
        _ => None,
    }
}
