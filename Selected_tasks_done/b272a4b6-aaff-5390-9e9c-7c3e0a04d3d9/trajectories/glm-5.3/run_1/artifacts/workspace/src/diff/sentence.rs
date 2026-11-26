// Copyright (c) 2009-2015, Kevin Decker <kpdecker@gmail.com>
// All rights reserved. BSD-3-Clause; see ./LICENSE.
//
//! Diffs two blocks of text, treating each sentence, and the whitespace between each
//! pair of sentences, as a token.

use super::base::{diff_tokens, DiffKind};
use super::{base_equals, Change, Options};
use crate::js::{is_js_whitespace, JsError, JsString, JsValue};

fn is_sentence_end_punct(unit: u16) -> bool {
    unit == 0x2E || unit == 0x21 || unit == 0x3F
}

/// `tokenize`: a sentence ends at a `.`, `!` or `?` followed by whitespace; the
/// whitespace between sentences is its own token.
pub fn tokenize(value: &JsString) -> Vec<JsString> {
    let mut result = Vec::new();
    let units = value.as_units();
    let mut token_start = 0usize;
    let mut i = 0usize;
    while i < units.len() {
        if i == units.len() - 1 {
            result.push(value.slice(token_start, units.len()));
            break;
        }
        if is_sentence_end_punct(units[i]) && i + 1 < units.len() && is_js_whitespace(units[i + 1])
        {
            // We have hit a sentence break: a punctuation mark followed by whitespace.
            // Push the sentence, then the whitespace.
            result.push(value.slice(token_start, i + 1));
            i += 1;
            token_start = i;
            while i + 1 < units.len() && is_js_whitespace(units[i + 1]) {
                i += 1;
            }
            result.push(value.slice(token_start, i + 1));
            // The next sentence starts on the character after the whitespace.
            token_start = i + 1;
        }
        i += 1;
    }
    result
}

struct SentenceDiff;

impl DiffKind for SentenceDiff {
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

/// Diffs two blocks of text, treating each sentence, and the whitespace between each
/// pair of sentences, as a token. The characters `.`, `!` and `?`, when followed by
/// whitespace, are treated as marking the end of a sentence; nothing else besides the
/// end of the string is considered to mark a sentence end.
pub fn diff_sentences(
    old: &JsString,
    new: &JsString,
    options: &Options,
) -> Result<Option<Vec<Change<JsString>>>, JsError> {
    let old_tokens = super::character::remove_empty(tokenize(old));
    let new_tokens = super::character::remove_empty(tokenize(new));
    diff_tokens(&SentenceDiff, old_tokens, new_tokens, options)
}
