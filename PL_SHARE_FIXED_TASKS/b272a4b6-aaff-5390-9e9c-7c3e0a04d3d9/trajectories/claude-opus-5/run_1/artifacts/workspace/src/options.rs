// Copyright (c) 2009-2015, Kevin Decker <kpdecker@gmail.com>
// All rights reserved. BSD-3-Clause; see LICENSE.

//! The options object the diff and patch functions take.
//!
//! Option values keep whatever JavaScript value they were given: the library tests them with
//! truthiness and `== null`, and converts them with `ToNumber` where it does arithmetic, so the
//! options are kept as a JavaScript object rather than as typed fields.

use crate::js::error::JsResult;
use crate::js::number::to_number;
use crate::js::string::JsStr;
use crate::js::value::{JsObject, Value};

/// A diff or patch options object; an absent options argument behaves like `{}`.
#[derive(Debug, Clone, Default)]
pub struct Options {
    object: JsObject,
}

impl Options {
    pub fn new() -> Self {
        Options {
            object: JsObject::new(),
        }
    }

    pub fn from_object(object: JsObject) -> Self {
        Options { object }
    }

    /// `generateOptions(options, defaults)`: the defaults, overridden by every own member of the
    /// options object.
    pub fn with_defaults(&self, defaults: &[(&str, Value)]) -> Options {
        let mut object = JsObject::new();
        for (name, value) in defaults {
            object.define(JsStr::from(*name), value.clone());
        }
        for (name, value) in self.object.own_entries() {
            object.define(name.clone(), value.clone());
        }
        Options { object }
    }

    /// `options[name]`.
    pub fn get(&self, name: &str) -> &Value {
        self.object.get(name)
    }

    /// `options[name] = value`.
    pub fn set(&mut self, name: &str, value: Value) {
        self.object.assign(JsStr::from(name), value);
    }

    /// `Object.hasOwn(options, name)`.
    pub fn has(&self, name: &str) -> bool {
        self.object.has_own(name)
    }

    /// Whether `options[name]` is truthy.
    pub fn truthy(&self, name: &str) -> bool {
        self.object.get(name).is_truthy()
    }

    /// `ToNumber(options[name])`.
    pub fn number(&self, name: &str) -> JsResult<f64> {
        to_number(self.object.get(name))
    }

    pub fn object(&self) -> &JsObject {
        &self.object
    }
}
