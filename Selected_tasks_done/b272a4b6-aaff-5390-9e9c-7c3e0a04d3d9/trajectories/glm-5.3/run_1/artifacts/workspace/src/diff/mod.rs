// Copyright (c) 2009-2015, Kevin Decker <kpdecker@gmail.com>
// All rights reserved. BSD-3-Clause; see ./LICENSE.
//
//! The diffing functions: each tokenizes text in its own way and hands the tokens to
//! the diff engine in `base`.

pub mod array;
pub mod base;
pub mod character;
pub mod css;
pub mod json;
pub mod line;
pub mod sentence;
pub mod word;

use crate::js::{JsObject, JsValue};

/// One change object: a run of tokens that was kept, added or removed.
#[derive(Clone, Debug, PartialEq)]
pub struct Change<V> {
    /// How many tokens (characters, lines, words, ...) the value consists of.
    pub count: usize,
    pub added: bool,
    pub removed: bool,
    pub value: V,
}

impl<V> Change<V> {
    pub fn new(count: usize, added: bool, removed: bool, value: V) -> Self {
        Change {
            count,
            added,
            removed,
            value,
        }
    }
}

impl Change<crate::js::JsString> {
    /// The value, for the XML format of change objects.
    pub fn value_string(&self) -> crate::js::JsString {
        self.value.clone()
    }
}

/// The options a diffing function reads. The members keep the JSON values the caller
/// passed, which the library tests with truthiness, `== null` and `ToNumber`.
#[derive(Clone, Copy, Debug)]
pub struct Options<'a> {
    obj: Option<&'a JsObject>,
}

impl<'a> Options<'a> {
    /// The options object the caller passed, or `None` for `undefined`.
    pub fn new(obj: Option<&'a JsObject>) -> Self {
        Options { obj }
    }

    /// The value of a member, or `None` when it is absent.
    pub fn get(&self, name: &str) -> Option<&'a JsValue> {
        self.obj.and_then(|obj| obj.get(name))
    }

    /// Whether a member is present and truthy.
    pub fn truthy(&self, name: &str) -> bool {
        self.get(name).is_some_and(JsValue::is_truthy)
    }

    /// Whether a member is absent, `undefined` or `null` (`== null`).
    pub fn nullish(&self, name: &str) -> bool {
        self.get(name).is_none_or(JsValue::is_nullish)
    }

    /// The options object the caller passed.
    pub fn object(&self) -> Option<&'a JsObject> {
        self.obj
    }
}

/// `equals` as the diff engine implements it: identity, or case-insensitive
/// comparison when the option asks for it.
pub fn base_equals(
    left: &JsValue,
    right: &JsValue,
    options: &Options,
) -> Result<bool, crate::js::JsError> {
    if left.strict_equals(right) {
        return Ok(true);
    }
    if options.truthy("ignoreCase") {
        // `(left as string).toLowerCase() === (right as string).toLowerCase()`: the
        // left operand is evaluated first, so it is the one that reports not having
        // the method. Reading the method of `null` or `undefined` is the runtime's
        // "cannot read properties" error; any other value simply does not have it.
        let lower =
            |value: &JsValue, name: &str| -> Result<crate::js::JsString, crate::js::JsError> {
                match value {
                    JsValue::Str(s) => Ok(s.to_lower_case()),
                    JsValue::Null => Err(crate::js::JsError::cannot_read_properties(
                        "null",
                        "toLowerCase",
                    )),
                    JsValue::Undefined => Err(crate::js::JsError::cannot_read_properties(
                        "undefined",
                        "toLowerCase",
                    )),
                    _ => Err(crate::js::JsError::not_a_function(&format!(
                        "{name}.toLowerCase"
                    ))),
                }
            };
        let left = lower(left, "left")?;
        let right = lower(right, "right")?;
        Ok(left == right)
    } else {
        Ok(false)
    }
}
