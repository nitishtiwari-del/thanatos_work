// Copyright (c) 2009-2015, Kevin Decker <kpdecker@gmail.com>
// All rights reserved. BSD-3-Clause; see ./LICENSE.
//
//! Diffs two blocks of text, treating each character (Unicode code point) as a token.

use super::base::{diff_tokens, DiffKind};
use super::{base_equals, Change, Options};
use crate::js::{JsString, JsValue};

/// Removes empty tokens, as `removeEmpty` does for every diff of strings.
pub fn remove_empty(tokens: Vec<JsString>) -> Vec<JsString> {
    tokens.into_iter().filter(|t| t.is_truthy()).collect()
}

/// `Array.from(value)`: the characters of a string, one token per code point.
pub fn tokenize_code_points(value: &JsString) -> Vec<JsString> {
    value
        .code_points()
        .map(|cp| {
            let mut units = Vec::new();
            if cp >= 0x10000 {
                units.push((0xD800 + ((cp - 0x10000) >> 10)) as u16);
                units.push((0xDC00 + ((cp - 0x10000) & 0x3FF)) as u16);
            } else {
                units.push(cp as u16);
            }
            JsString::from_units(units)
        })
        .collect()
}

/// The character diff: the diff engine with code points as tokens.
struct CharacterDiff;

impl DiffKind for CharacterDiff {
    type Token = JsString;
    type Value = JsString;

    fn equals(
        &self,
        left: &JsString,
        right: &JsString,
        options: &Options,
    ) -> Result<bool, crate::js::JsError> {
        base_equals(
            &JsValue::Str(left.clone()),
            &JsValue::Str(right.clone()),
            options,
        )
    }

    fn token_len(&self, token: &JsString) -> usize {
        token.len()
    }

    fn join(&self, tokens: &[JsString]) -> Result<JsString, crate::js::JsError> {
        let mut out = JsString::new();
        for token in tokens {
            out.push(token);
        }
        Ok(out)
    }
}

/// Diffs two blocks of text, treating each character as a token. "Characters" are
/// Unicode code points: the elements a `for ... of` loop yields.
pub fn diff_chars(
    old: &JsString,
    new: &JsString,
    options: &Options,
) -> Result<Option<Vec<Change<JsString>>>, crate::js::JsError> {
    let old_tokens = remove_empty(tokenize_code_points(old));
    let new_tokens = remove_empty(tokenize_code_points(new));
    diff_tokens(&CharacterDiff, old_tokens, new_tokens, options)
}
