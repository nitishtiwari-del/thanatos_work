// Copyright (c) 2009-2015, Kevin Decker <kpdecker@gmail.com>
// All rights reserved. BSD-3-Clause; see ./LICENSE.
//
//! Diffs two JSON-serializable values by first serializing them to prettily-formatted
//! JSON and then treating each line of the JSON as a token, plus the `canonicalize`
//! function that sorts object properties.

use super::base::{diff_tokens, DiffKind};
use super::{base_equals, Change, Options};
use crate::js::{json_stringify_indent, JsError, JsObject, JsString, JsValue};

/// `equals` of the JSON diff: compares lines with a dangling comma ignored.
fn json_equals(left: &JsString, right: &JsString, options: &Options) -> Result<bool, JsError> {
    base_equals(
        &JsValue::Str(strip_dangling_comma(left)),
        &JsValue::Str(strip_dangling_comma(right)),
        options,
    )
}

/// `left.replace(/,([\r\n])/g, '$1')`: a comma directly before a line break.
fn strip_dangling_comma(s: &JsString) -> JsString {
    let units = s.as_units();
    let mut out = JsString::new();
    let mut i = 0;
    while i < units.len() {
        if units[i] == 0x2C && i + 1 < units.len() && matches!(units[i + 1], 0x0D | 0x0A) {
            out.push_unit(units[i + 1]);
            i += 2;
        } else {
            out.push_unit(units[i]);
            i += 1;
        }
    }
    out
}

struct JsonDiff;

impl DiffKind for JsonDiff {
    type Token = JsString;
    type Value = JsString;

    fn equals(
        &self,
        left: &JsString,
        right: &JsString,
        options: &Options,
    ) -> Result<bool, JsError> {
        json_equals(left, right, options)
    }

    // Discriminate between two lines of pretty-printed, serialized JSON where one of
    // them has a dangling comma and the other doesn't: including the dangling comma
    // yields the nicest output.
    fn use_longest_token(&self) -> bool {
        true
    }

    fn token_len(&self, token: &JsString) -> usize {
        token.len()
    }

    fn join(&self, tokens: &[JsString]) -> Result<JsString, JsError> {
        let mut out = JsString::new();
        for token in tokens {
            out.push(token);
        }
        Ok(out)
    }
}

/// `castInput`: the value as pretty-printed JSON, or the string itself.
fn cast_input(value: &JsValue, options: &Options) -> Result<JsString, JsError> {
    // `const {undefinedReplacement, stringifyReplacer = (k, v) => ...} = options`.
    // The command cannot carry a replacer function, so the default one is used: it
    // replaces undefined with the `undefinedReplacement` option.
    let undefined_replacement = options.get("undefinedReplacement").cloned();
    let serialized = match value {
        JsValue::Str(s) => s.clone(),
        other => {
            let canonical = canonicalize_with_replacement(other, undefined_replacement.as_ref())?;
            match json_stringify_indent(&canonical) {
                Some(text) => text,
                // JSON.stringify returns undefined for undefined: the caller then
                // tokenizes it, and reading its methods is a TypeError.
                None => {
                    return Err(JsError::cannot_read_properties("undefined", "split"));
                }
            }
        }
    };
    Ok(serialized)
}

/// Diffs two JSON-serializable values by first serializing them to prettily-formatted
/// JSON and then treating each line of the JSON as a token. Object properties are
/// ordered alphabetically in the serialized JSON, so the order of properties in the
/// objects being compared doesn't affect the result.
pub fn diff_json(
    old: &JsValue,
    new: &JsValue,
    options: &Options,
) -> Result<Option<Vec<Change<JsString>>>, JsError> {
    let old_input = cast_input(old, options)?;
    let new_input = cast_input(new, options)?;
    let old_tokens = super::character::remove_empty(super::line::tokenize(&old_input, options));
    let new_tokens = super::character::remove_empty(super::line::tokenize(&new_input, options));
    diff_tokens(&JsonDiff, old_tokens, new_tokens, options)
}

/// `canonicalize(obj, stack, replacementStack, replacer, key)`, as the command calls
/// it: without a replacer.
pub fn canonicalize(obj: &JsValue) -> Result<JsValue, JsError> {
    canonicalize_inner(obj, &mut Vec::new(), &mut Vec::new(), None)
}

/// `canonicalize` with the JSON diff's default replacer, which replaces `undefined`
/// with the `undefinedReplacement` option.
fn canonicalize_with_replacement(
    obj: &JsValue,
    replacement: Option<&JsValue>,
) -> Result<JsValue, JsError> {
    canonicalize_inner(obj, &mut Vec::new(), &mut Vec::new(), replacement)
}

/// This function handles the presence of circular references by bailing out when
/// encountering an object that is already on the "stack" of items being processed.
///
/// The values it is given come from `JSON.parse`, whose objects are all distinct, so
/// no value can appear on the stack twice; the check is kept for fidelity with the
/// original. A `toJSON` member is never called, since JSON cannot carry one.
fn canonicalize_inner(
    obj: &JsValue,
    stack: &mut Vec<StackEntry>,
    replacement_stack: &mut Vec<JsValue>,
    replacement_for_undefined: Option<&JsValue>,
) -> Result<JsValue, JsError> {
    // `if (replacer) obj = replacer(key, obj)`.
    let obj: JsValue = match (&replacement_for_undefined, obj) {
        (Some(replacement), JsValue::Undefined) => (*replacement).clone(),
        _ => obj.clone(),
    };

    if let Some(position) = stack.iter().position(|entry| entry.matches(&obj)) {
        return Ok(replacement_stack[position].clone());
    }

    if let JsValue::Array(items) = &obj {
        let mut canonicalized = Vec::with_capacity(items.len());
        stack.push(StackEntry::new(std::rc::Rc::as_ptr(items) as usize));
        replacement_stack.push(JsValue::Undefined);
        for item in items.iter() {
            canonicalized.push(canonicalize_inner(
                item,
                stack,
                replacement_stack,
                replacement_for_undefined,
            )?);
        }
        stack.pop();
        replacement_stack.pop();
        Ok(JsValue::Array(std::rc::Rc::new(canonicalized)))
    } else if let JsValue::Object(source) = &obj {
        // `if (obj && obj.toJSON) obj = obj.toJSON()`: the object has just been seen
        // to be truthy, so a truthy `toJSON` member is called. No JSON value is a
        // function, so calling it is the TypeError the runtime reports.
        if let Some(to_json) = source.get("toJSON") {
            if to_json.is_truthy() {
                return Err(JsError::not_a_function("obj.toJSON"));
            }
        }
        let source = source.as_ref().clone();
        stack.push(StackEntry::new(
            std::rc::Rc::as_ptr(&obj_as_object(&obj)) as usize
        ));
        replacement_stack.push(JsValue::Undefined);
        // The keys of a JSON object in the order `for (key in obj)` enumerates them:
        // array index keys first in ascending order, then the other keys in the order
        // they were defined. `sortedKeys.sort()` then orders all of them by code
        // units.
        let mut keys: Vec<JsString> = source.keys().cloned().collect();
        keys.sort_by_key(|key| match crate::js::json::array_index(key) {
            Some(index) => (0, index),
            None => (1, 0),
        });
        keys.sort();
        let mut canonicalized = JsObject::new();
        for key in keys {
            let value = source
                .get_by_key(&key)
                .cloned()
                .expect("an own property that was just enumerated");
            let value =
                canonicalize_inner(&value, stack, replacement_stack, replacement_for_undefined)?;
            // `canonicalizedObj[key] = ...`: assigning `__proto__` sets the prototype
            // rather than defining a property, which no reader of the result sees.
            canonicalized.set_key(&key, value);
        }
        stack.pop();
        replacement_stack.pop();
        Ok(JsValue::Object(std::rc::Rc::new(canonicalized)))
    } else {
        Ok(obj)
    }
}

/// An object or array on the stack, identified by identity for the `===` of the
/// circular reference check.
struct StackEntry {
    pointer: usize,
}

impl StackEntry {
    fn new(pointer: usize) -> Self {
        StackEntry { pointer }
    }

    fn matches(&self, value: &JsValue) -> bool {
        match value {
            JsValue::Object(o) => self.pointer == std::rc::Rc::as_ptr(o) as usize,
            JsValue::Array(a) => self.pointer == std::rc::Rc::as_ptr(a) as usize,
            _ => false,
        }
    }
}

fn obj_as_object(value: &JsValue) -> std::rc::Rc<JsObject> {
    match value {
        JsValue::Object(o) => o.clone(),
        _ => unreachable!("canonicalize checked for an object"),
    }
}
