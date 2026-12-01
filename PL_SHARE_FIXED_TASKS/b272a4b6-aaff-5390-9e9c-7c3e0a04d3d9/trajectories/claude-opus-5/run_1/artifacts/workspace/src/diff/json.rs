// Copyright (c) 2009-2015, Kevin Decker <kpdecker@gmail.com>
// All rights reserved. BSD-3-Clause; see LICENSE.

//! JSON diffs: the values are serialized to prettily-formatted JSON and then diffed by line.

use super::base::{diff_tokens, Change, DiffAlgorithm};
use super::line::{tokenize, tokenize_undefined_error};
use super::strings::{equals_with_ignore_case, join_strings, remove_empty_strings};
use crate::js::error::{JsError, JsResult};
use crate::js::json::{stringify, MAX_VALUE_DEPTH};
use crate::js::string::JsStr;
use crate::js::value::{JsObject, Value};
use crate::options::Options;

pub struct JsonDiff;

impl DiffAlgorithm for JsonDiff {
    type Token = JsStr;
    type Value = JsStr;

    fn tokenize(&self, value: &JsStr, options: &Options) -> JsResult<Vec<JsStr>> {
        Ok(tokenize(value, options))
    }

    /// Lines are compared ignoring a dangling comma.
    fn equals(&self, left: &JsStr, right: &JsStr, options: &Options) -> JsResult<bool> {
        Ok(equals_with_ignore_case(
            &drop_comma_before_newline(left),
            &drop_comma_before_newline(right),
            options,
        ))
    }

    fn remove_empty(&self, tokens: Vec<JsStr>) -> Vec<JsStr> {
        remove_empty_strings(tokens)
    }

    fn join(&self, tokens: &[JsStr]) -> JsStr {
        join_strings(tokens)
    }

    /// Discriminate between two lines of pretty-printed, serialized JSON where one of them has a
    /// dangling comma and the other doesn't. Turns out including the dangling comma yields the
    /// nicest output.
    fn use_longest_token(&self) -> bool {
        true
    }

    fn longest_token(&self, old_token: &JsStr, new_token: &JsStr) -> JsStr {
        if old_token.len() > new_token.len() {
            old_token.clone()
        } else {
            new_token.clone()
        }
    }
}

pub const JSON_DIFF: JsonDiff = JsonDiff;

/// `value.replace(/,([\r\n])/g, '$1')`.
fn drop_comma_before_newline(value: &JsStr) -> JsStr {
    let units = value.units();
    let mut out = JsStr::new();
    let mut i = 0;
    while i < units.len() {
        if units[i] == ',' as u16 && matches!(units.get(i + 1), Some(0x0a) | Some(0x0d)) {
            i += 1;
            continue;
        }
        out.push_unit(units[i]);
        i += 1;
    }
    out
}

/// `castInput`: a string is diffed as it is, anything else is canonicalized and serialized.
/// `None` stands for the `undefined` that `JSON.stringify` returns for `undefined`.
fn cast_input(value: &Value, options: &Options) -> JsResult<Option<JsStr>> {
    if let Value::String(text) = value {
        return Ok(Some(text.clone()));
    }
    let undefined_replacement = options.get("undefinedReplacement");
    let canonical = canonicalize_with_replacer(value, Some(undefined_replacement), 0)?;
    stringify(&canonical, "  ")
}

/// Diffs two JSON-serializable values by first serializing them to prettily-formatted JSON and
/// then treating each line of the JSON as a token. Object properties are ordered alphabetically
/// in the serialized JSON, so the order of properties in the values being compared doesn't affect
/// the result.
pub fn diff_json(
    old_value: &Value,
    new_value: &Value,
    options: &Options,
) -> JsResult<Option<Vec<Change<JsStr>>>> {
    let old_str = cast_input(old_value, options)?;
    let new_str = cast_input(new_value, options)?;
    let old_tokens = tokenize_cast(&old_str, options)?;
    let new_tokens = tokenize_cast(&new_str, options)?;
    diff_tokens(&JSON_DIFF, &old_tokens, &new_tokens, options)
}

fn tokenize_cast(value: &Option<JsStr>, options: &Options) -> JsResult<Vec<JsStr>> {
    match value {
        Some(value) => Ok(JSON_DIFF.remove_empty(tokenize(value, options))),
        None => Err(tokenize_undefined_error(options)),
    }
}

/// `canonicalize(obj, null, null)`: sorts the keys of every object so that two values that differ
/// only in property order serialize the same.
///
/// The original keeps a stack of the values it is working on so that it can bail out of circular
/// references; the values the command can pass are always trees, so there is nothing to bail out
/// of here.
pub fn canonicalize(value: &Value) -> JsResult<Value> {
    canonicalize_with_replacer(value, None, 0)
}

fn canonicalize_with_replacer(
    value: &Value,
    undefined_replacement: Option<&Value>,
    depth: usize,
) -> JsResult<Value> {
    if depth > MAX_VALUE_DEPTH {
        return Err(JsError::stack_overflow());
    }
    // The only replacer the command can reach is `diffJson`'s default one, which replaces
    // `undefined` with the `undefinedReplacement` option.
    let value = match undefined_replacement {
        Some(replacement) if value.is_undefined() => replacement,
        _ => value,
    };

    match value {
        Value::Array(items) => {
            let mut canonicalized = Vec::with_capacity(items.len());
            for item in items {
                canonicalized.push(canonicalize_with_replacer(
                    item,
                    undefined_replacement,
                    depth + 1,
                )?);
            }
            Ok(Value::Array(canonicalized))
        }
        Value::Object(object) => {
            if object.get("toJSON").is_truthy() {
                // `obj = obj.toJSON()`, and a `toJSON` a JSON request can carry is not callable.
                return Err(JsError::not_a_function("obj.toJSON"));
            }
            let mut keys: Vec<&JsStr> = object
                .own_entries()
                .into_iter()
                .map(|(key, _)| key)
                .collect();
            keys.sort();
            let mut canonicalized = JsObject::new();
            for key in keys {
                let property = canonicalize_with_replacer(
                    object.get_js(key),
                    undefined_replacement,
                    depth + 1,
                )?;
                canonicalized.assign(key.clone(), property);
            }
            Ok(Value::Object(canonicalized))
        }
        other => Ok(other.clone()),
    }
}
