// Copyright (c) 2009-2015, Kevin Decker <kpdecker@gmail.com>
// All rights reserved. BSD-3-Clause; see LICENSE.

//! Sentence diffs.

use super::base::{diff, Change, DiffAlgorithm};
use super::strings::{equals_with_ignore_case, join_strings, remove_empty_strings};
use crate::js::error::JsResult;
use crate::js::string::{is_js_whitespace, JsStr};
use crate::options::Options;

fn is_sentence_end_punct(unit: u16) -> bool {
    unit == '.' as u16 || unit == '!' as u16 || unit == '?' as u16
}

fn is_whitespace_at(value: &JsStr, index: usize) -> bool {
    value.at(index).is_some_and(is_js_whitespace)
}

pub struct SentenceDiff;

impl DiffAlgorithm for SentenceDiff {
    type Token = JsStr;
    type Value = JsStr;

    /// Each sentence, and the white space between each pair of sentences, is a token. The
    /// original spells this out by hand rather than with a look-behind regular expression.
    fn tokenize(&self, value: &JsStr, _options: &Options) -> JsResult<Vec<JsStr>> {
        let mut result = Vec::new();
        let mut token_start = 0;
        let mut i = 0;
        while i < value.len() {
            if i == value.len() - 1 {
                result.push(value.from_index(token_start));
                break;
            }

            if value.at(i).is_some_and(is_sentence_end_punct) && is_whitespace_at(value, i + 1) {
                // We've hit a sentence break - i.e. a punctuation mark followed by whitespace.
                // We now want to push TWO tokens to the result:
                // 1. the sentence
                result.push(value.slice(token_start, i + 1));

                // 2. the whitespace
                i += 1;
                token_start = i;
                while is_whitespace_at(value, i + 1) {
                    i += 1;
                }
                result.push(value.slice(token_start, i + 1));

                // Then the next token (a sentence) starts on the character after the whitespace.
                token_start = i + 1;
            }
            i += 1;
        }

        Ok(result)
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

pub const SENTENCE_DIFF: SentenceDiff = SentenceDiff;

/// Diffs two blocks of text, treating each sentence, and the whitespace between each pair of
/// sentences, as a token. The characters `.`, `!`, and `?`, when followed by whitespace, are
/// treated as marking the end of a sentence; nothing else besides the end of the string is
/// considered to mark a sentence end.
pub fn diff_sentences(
    old_str: &JsStr,
    new_str: &JsStr,
    options: &Options,
) -> JsResult<Option<Vec<Change<JsStr>>>> {
    diff(&SENTENCE_DIFF, old_str, new_str, options)
}
