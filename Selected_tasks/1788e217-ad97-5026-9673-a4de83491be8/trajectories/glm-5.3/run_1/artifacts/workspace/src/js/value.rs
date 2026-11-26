// SPDX-License-Identifier: MIT
// Copyright (c) 2017-present, Jon Schlinkert.

//! ECMAScript values as the reference command sees them: JSON values plus
//! `undefined`, with JavaScript truthiness, `Object.hasOwn`-like lookups,
//! `Array.isArray`-like classification and `JSON.stringify` serialisation.

use super::string::JString;

/// A JavaScript value.
#[derive(Clone, Debug)]
pub enum Value {
    Undefined,
    Null,
    Bool(bool),
    Number(f64),
    String(JString),
    Array(Vec<Value>),
    /// An object with members in insertion order.
    Object(Vec<(JString, Value)>),
}

impl Value {
    /// `typeof value === 'object' && value !== null && !Array.isArray(value)`
    pub fn is_object(&self) -> bool {
        matches!(self, Value::Object(_))
    }

    pub fn is_array(&self) -> bool {
        matches!(self, Value::Array(_))
    }

    /// `Array.isArray(value) || (typeof value === 'object' && value !== null)`.
    /// The reference's `lib/picomatch.js` accepts arrays and state objects here.
    pub fn is_object_like(&self) -> bool {
        matches!(self, Value::Array(_) | Value::Object(_))
    }

    /// JavaScript truthiness.
    pub fn is_truthy(&self) -> bool {
        match self {
            Value::Undefined | Value::Null => false,
            Value::Bool(b) => *b,
            Value::Number(n) => *n != 0.0 && !n.is_nan(),
            Value::String(s) => !s.is_empty(),
            Value::Array(_) | Value::Object(_) => true,
        }
    }

    /// `value === true`.
    pub fn is_true(&self) -> bool {
        matches!(self, Value::Bool(true))
    }

    /// `value === undefined`.
    pub fn is_undefined(&self) -> bool {
        matches!(self, Value::Undefined)
    }

    /// `typeof value === 'string'`.
    pub fn is_string(&self) -> bool {
        matches!(self, Value::String(_))
    }

    /// `typeof value === 'number'`.
    pub fn is_number(&self) -> bool {
        matches!(self, Value::Number(_))
    }

    pub fn as_string(&self) -> Option<&JString> {
        match self {
            Value::String(s) => Some(s),
            _ => None,
        }
    }

    pub fn as_array(&self) -> Option<&Vec<Value>> {
        match self {
            Value::Array(a) => Some(a),
            _ => None,
        }
    }

    /// `Object.hasOwn(object, key)`.
    pub fn get(&self, key: &str) -> Option<&Value> {
        match self {
            Value::Object(entries) => entries.iter().find(|(k, _)| k.eq_str(key)).map(|(_, v)| v),
            _ => None,
        }
    }

    /// The value of `object[key]`, or `undefined`.
    pub fn get_or_undefined(&self, key: &str) -> Value {
        self.get(key).cloned().unwrap_or(Value::Undefined)
    }

    /// `Object.hasOwn(object, key)`.
    pub fn has_own(&self, key: &str) -> bool {
        self.get(key).is_some()
    }

    /// Appends a member, or replaces an existing one in place (property
    /// assignment).
    pub fn set(&mut self, key: &str, value: Value) {
        if let Value::Object(entries) = self {
            if let Some(entry) = entries.iter_mut().find(|(k, _)| k.eq_str(key)) {
                entry.1 = value;
                return;
            }
            entries.push((key.to_js(), value));
        }
    }

    /// `Array.prototype.indexOf`-style equality (`===`).
    pub fn strict_equals(&self, other: &Value) -> bool {
        match (self, other) {
            (Value::Undefined, Value::Undefined) | (Value::Null, Value::Null) => true,
            (Value::Bool(a), Value::Bool(b)) => a == b,
            (Value::Number(a), Value::Number(b)) => a == b,
            (Value::String(a), Value::String(b)) => a == b,
            _ => false,
        }
    }

    /// `String(value)`.
    pub fn to_js_string(&self) -> JString {
        use super::number::js_number_to_string;
        use super::string::Js;
        match self {
            Value::Undefined => "undefined".to_js(),
            Value::Null => "null".to_js(),
            Value::Bool(true) => "true".to_js(),
            Value::Bool(false) => "false".to_js(),
            Value::Number(n) => js_number_to_string(*n).to_js(),
            Value::String(s) => s.clone(),
            Value::Array(items) => {
                // Array.prototype.toString: join with "," using null for
                // null/undefined elements.
                let mut out = JString::new();
                for (i, item) in items.iter().enumerate() {
                    if i > 0 {
                        out.push_unit(b',' as u16);
                    }
                    match item {
                        Value::Undefined | Value::Null => {}
                        other => out.push_js(&other.to_js_string()),
                    }
                }
                out
            }
            Value::Object(_) => "[object Object]".to_js(),
        }
    }
}

use super::string::Js;
