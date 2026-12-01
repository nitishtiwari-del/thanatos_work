// Copyright (c) 2009-2015, Kevin Decker <kpdecker@gmail.com>
// All rights reserved. BSD-3-Clause; see ./LICENSE.
//
//! Diffs two arrays of values, comparing each item for strict equality.

use super::base::{diff_tokens, DiffKind};
use super::{base_equals, Change, Options};
use crate::js::{JsError, JsValue};

/// The array diff: the items are the tokens, unchanged.
struct ArrayDiff;

impl DiffKind for ArrayDiff {
    type Token = JsValue;
    type Value = Vec<JsValue>;

    fn equals(&self, left: &JsValue, right: &JsValue, options: &Options) -> Result<bool, JsError> {
        base_equals(left, right, options)
    }

    fn token_len(&self, token: &JsValue) -> usize {
        match token {
            JsValue::Str(s) => s.len(),
            _ => 0,
        }
    }

    /// `join` is the identity for arrays: a run of tokens is the array of them.
    fn join(&self, tokens: &[JsValue]) -> Result<Vec<JsValue>, JsError> {
        Ok(tokens.to_vec())
    }
}

/// Diffs two arrays of tokens, comparing each item for strict equality (===).
pub fn diff_arrays(
    old: &[JsValue],
    new: &[JsValue],
    options: &Options,
) -> Result<Option<Vec<Change<Vec<JsValue>>>>, JsError> {
    // `tokenize` is `value.slice()` and `removeEmpty` keeps every item, even the
    // falsy ones.
    diff_tokens(&ArrayDiff, old.to_vec(), new.to_vec(), options)
}
