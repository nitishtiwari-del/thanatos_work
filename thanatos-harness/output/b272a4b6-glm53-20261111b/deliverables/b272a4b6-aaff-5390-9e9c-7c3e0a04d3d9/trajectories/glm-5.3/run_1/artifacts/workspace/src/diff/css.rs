// Copyright (c) 2009-2015, Kevin Decker <kpdecker@gmail.com>
// All rights reserved. BSD-3-Clause; see ./LICENSE.
//
//! Diffs two blocks of text, comparing CSS tokens.

use super::base::{diff_tokens, DiffKind};
use super::{base_equals, Change, Options};
use crate::js::{is_js_whitespace, JsError, JsString, JsValue};

/// `value.split(/([{}:;,]|\s+)/)`: the CSS tokens, with the separators kept (because
/// the regular expression has a capturing group).
pub fn tokenize(value: &JsString) -> Vec<JsString> {
    let mut out = Vec::new();
    let units = value.as_units();
    let mut start = 0;
    let mut i = 0;
    while i < units.len() {
        let sep_len = if matches!(units[i], 0x7B | 0x7D | 0x3A | 0x3B | 0x2C) {
            1
        } else if is_js_whitespace(units[i]) {
            let mut len = 1;
            while i + len < units.len() && is_js_whitespace(units[i + len]) {
                len += 1;
            }
            len
        } else {
            0
        };
        if sep_len > 0 {
            if i > start {
                out.push(value.slice(start, i));
            }
            out.push(value.slice(i, i + sep_len));
            i += sep_len;
            start = i;
        } else {
            i += 1;
        }
    }
    if units.len() > start {
        out.push(value.slice(start, units.len()));
    } else {
        // split() ends with an empty string when the separator is at the end.
        out.push(JsString::new());
    }
    out
}

struct CssDiff;

impl DiffKind for CssDiff {
    type Token = JsString;
    type Value = JsString;

    fn equals(
        &self,
        left: &JsString,
        right: &JsString,
        options: &Options,
    ) -> Result<bool, JsError> {
        base_equals(
            &JsValue::Str(left.clone()),
            &JsValue::Str(right.clone()),
            options,
        )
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

/// Diffs two blocks of text, comparing CSS tokens.
pub fn diff_css(
    old: &JsString,
    new: &JsString,
    options: &Options,
) -> Result<Option<Vec<Change<JsString>>>, JsError> {
    let old_tokens = super::character::remove_empty(tokenize(old));
    let new_tokens = super::character::remove_empty(tokenize(new));
    diff_tokens(&CssDiff, old_tokens, new_tokens, options)
}
