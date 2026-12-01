// Copyright (c) 2009-2015, Kevin Decker <kpdecker@gmail.com>
// All rights reserved. BSD-3-Clause; see LICENSE.

//! CSS diffs.

use super::base::{diff, Change, DiffAlgorithm};
use super::strings::{equals_with_ignore_case, join_strings, remove_empty_strings};
use crate::js::error::JsResult;
use crate::js::string::{is_js_whitespace, JsStr};
use crate::options::Options;

pub struct CssDiff;

impl DiffAlgorithm for CssDiff {
    type Token = JsStr;
    type Value = JsStr;

    /// `value.split(/([{}:;,]|\s+)/)`, which keeps the separators.
    fn tokenize(&self, value: &JsStr, _options: &Options) -> JsResult<Vec<JsStr>> {
        let units = value.units();
        let mut tokens = Vec::new();
        let mut piece_start = 0;
        let mut i = 0;
        while i < units.len() {
            let length = if matches!(units[i], 0x7b | 0x7d | 0x3a | 0x3b | 0x2c) {
                1
            } else if is_js_whitespace(units[i]) {
                let mut length = 1;
                while is_js_whitespace(*units.get(i + length).unwrap_or(&0)) {
                    length += 1;
                }
                length
            } else {
                i += 1;
                continue;
            };
            tokens.push(value.slice(piece_start, i));
            tokens.push(value.slice(i, i + length));
            i += length;
            piece_start = i;
        }
        tokens.push(value.from_index(piece_start));
        Ok(tokens)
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

pub const CSS_DIFF: CssDiff = CssDiff;

/// Diffs two blocks of text, comparing CSS tokens.
pub fn diff_css(
    old_str: &JsStr,
    new_str: &JsStr,
    options: &Options,
) -> JsResult<Option<Vec<Change<JsStr>>>> {
    diff(&CSS_DIFF, old_str, new_str, options)
}
