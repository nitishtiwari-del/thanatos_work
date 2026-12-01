// Copyright (c) 2009-2015, Kevin Decker <kpdecker@gmail.com>
// All rights reserved. BSD-3-Clause; see LICENSE.

//! Array diffs.

use super::base::{diff, Change, DiffAlgorithm};
use crate::js::error::{JsError, JsResult};
use crate::js::string::JsStr;
use crate::js::value::Value;
use crate::options::Options;

pub struct ArrayDiff;

impl DiffAlgorithm for ArrayDiff {
    type Token = Value;
    type Value = Vec<Value>;

    fn tokenize(&self, value: &Vec<Value>, _options: &Options) -> JsResult<Vec<Value>> {
        Ok(value.clone())
    }

    /// The base class's equality, which calls `toLowerCase` on the tokens under `ignoreCase`;
    /// the items of an array need not be strings, and then the call throws.
    fn equals(&self, left: &Value, right: &Value, options: &Options) -> JsResult<bool> {
        if left.strict_equals(right) {
            return Ok(true);
        }
        if !options.truthy("ignoreCase") {
            return Ok(false);
        }
        Ok(to_lower_case(left, "left")? == to_lower_case(right, "right")?)
    }

    /// `removeEmpty` is a no-op for arrays: every item is kept, falsy or not.
    fn remove_empty(&self, tokens: Vec<Value>) -> Vec<Value> {
        tokens
    }

    fn join(&self, tokens: &[Value]) -> Vec<Value> {
        tokens.to_vec()
    }
}

fn to_lower_case(value: &Value, name: &str) -> JsResult<JsStr> {
    match value {
        Value::String(text) => Ok(text.to_lower_case()),
        Value::Undefined => Err(JsError::undefined_property("toLowerCase")),
        Value::Null => Err(JsError::null_property("toLowerCase")),
        _ => Err(JsError::not_a_function(&format!("{name}.toLowerCase"))),
    }
}

pub const ARRAY_DIFF: ArrayDiff = ArrayDiff;

/// Diffs two arrays of tokens, comparing each item for strict equality (`===`).
pub fn diff_arrays(
    old_arr: &Vec<Value>,
    new_arr: &Vec<Value>,
    options: &Options,
) -> JsResult<Option<Vec<Change<Vec<Value>>>>> {
    diff(&ARRAY_DIFF, old_arr, new_arr, options)
}
