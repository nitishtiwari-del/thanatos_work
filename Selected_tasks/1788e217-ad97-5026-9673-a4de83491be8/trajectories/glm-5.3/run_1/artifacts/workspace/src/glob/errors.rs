// SPDX-License-Identifier: MIT
// Copyright (c) 2017-present, Jon Schlinkert.

//! The errors the library throws: a `Result` value carries the JavaScript
//! error's `name` and `message`.

use crate::js::{JString, Js};

/// A thrown JavaScript error, as the command reports it.
#[derive(Clone, Debug)]
pub struct JsError {
    pub name: &'static str,
    pub message: JString,
}

impl JsError {
    pub fn type_error(message: &str) -> JsError {
        JsError {
            name: "TypeError",
            message: message.to_js(),
        }
    }

    pub fn syntax_error(message: JString) -> JsError {
        JsError {
            name: "SyntaxError",
            message,
        }
    }
}

pub type Result<T> = std::result::Result<T, JsError>;

/// `syntaxError(type, char)` of `lib/parse.js`: the message of the
/// `strictBrackets` errors.
pub fn syntax_error(kind: &str, ch: &str) -> JString {
    let mut out = JString::new();
    out.push_str("Missing ");
    out.push_str(kind);
    out.push_str(": \"");
    out.push_str(ch);
    out.push_str("\" - use \"\\\\");
    out.push_str(ch);
    out.push_str("\" to match literal characters");
    out
}
