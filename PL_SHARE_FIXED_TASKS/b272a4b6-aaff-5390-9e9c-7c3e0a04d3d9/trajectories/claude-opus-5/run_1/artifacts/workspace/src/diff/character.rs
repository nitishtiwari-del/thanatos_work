// Copyright (c) 2009-2015, Kevin Decker <kpdecker@gmail.com>
// All rights reserved. BSD-3-Clause; see LICENSE.

//! Character diffs.

use super::base::{diff, Change, DiffAlgorithm};
use super::strings::{equals_with_ignore_case, join_strings, remove_empty_strings};
use crate::js::error::JsResult;
use crate::js::string::JsStr;
use crate::options::Options;

pub struct CharacterDiff;

impl DiffAlgorithm for CharacterDiff {
    type Token = JsStr;
    type Value = JsStr;

    /// `Array.from(value)`: the code points of the string.
    fn tokenize(&self, value: &JsStr, _options: &Options) -> JsResult<Vec<JsStr>> {
        Ok(value
            .code_points()
            .into_iter()
            .map(|point| value.slice(point.index, point.index + point.units))
            .collect())
    }

    fn equals(&self, left: &JsStr, right: &JsStr, options: &Options) -> JsResult<bool> {
        Ok(equals_with_ignore_case(left, right, options))
    }

    fn remove_empty(&self, tokens: Vec<JsStr>) -> Vec<JsStr> {
        remove_empty_strings(tokens)
    }

    fn join(&self, tokens: &[JsStr]) -> JsStr {
        join_strings(tokens)
    }
}

pub const CHARACTER_DIFF: CharacterDiff = CharacterDiff;

/// Diffs two blocks of text, treating each character as a token.
///
/// ("Characters" here means Unicode code points - the elements you get when you loop over a
/// string with a `for ... of ...` loop.)
pub fn diff_chars(
    old_str: &JsStr,
    new_str: &JsStr,
    options: &Options,
) -> JsResult<Option<Vec<Change<JsStr>>>> {
    diff(&CHARACTER_DIFF, old_str, new_str, options)
}
