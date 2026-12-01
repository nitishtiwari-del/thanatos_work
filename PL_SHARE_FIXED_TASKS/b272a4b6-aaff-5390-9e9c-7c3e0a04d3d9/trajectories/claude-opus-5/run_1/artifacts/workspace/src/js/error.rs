// Copyright (c) 2009-2015, Kevin Decker <kpdecker@gmail.com>
// All rights reserved. BSD-3-Clause; see LICENSE.

//! Errors, modelled on JavaScript's error objects.
//!
//! Only the two members the command reports are kept: the error's `name` and its `message`. The
//! message is a JavaScript string because some messages quote text that may contain lone
//! surrogates.

use super::string::JsStr;

/// The `name` of a JavaScript error.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum ErrorName {
    /// `Error`, thrown by the library itself.
    Error,
    /// `TypeError`, thrown by the JavaScript runtime inside the library.
    Type,
    /// `SyntaxError`, thrown by `JSON.parse`.
    Syntax,
    /// `RangeError`, thrown when a value is nested too deeply to work on.
    Range,
    /// `RequestError`, the command's own error class.
    Request,
}

impl ErrorName {
    pub fn as_str(self) -> &'static str {
        match self {
            ErrorName::Error => "Error",
            ErrorName::Type => "TypeError",
            ErrorName::Syntax => "SyntaxError",
            ErrorName::Range => "RangeError",
            ErrorName::Request => "RequestError",
        }
    }
}

/// A thrown JavaScript error.
#[derive(Debug, Clone)]
pub struct JsError {
    pub name: ErrorName,
    pub message: JsStr,
}

impl JsError {
    pub fn new(name: ErrorName, message: impl Into<JsStr>) -> Self {
        JsError {
            name,
            message: message.into(),
        }
    }

    /// `new Error(message)`.
    pub fn error(message: impl Into<JsStr>) -> Self {
        JsError::new(ErrorName::Error, message)
    }

    /// `new TypeError(message)`.
    pub fn type_error(message: impl Into<JsStr>) -> Self {
        JsError::new(ErrorName::Type, message)
    }

    /// `new SyntaxError(message)`.
    pub fn syntax_error(message: impl Into<JsStr>) -> Self {
        JsError::new(ErrorName::Syntax, message)
    }

    /// The `TypeError` the runtime throws for reading a property of `undefined`.
    pub fn undefined_property(property: &str) -> Self {
        JsError::type_error(format!(
            "Cannot read properties of undefined (reading '{property}')"
        ))
    }

    /// The `TypeError` the runtime throws for reading a property of `null`.
    pub fn null_property(property: &str) -> Self {
        JsError::type_error(format!(
            "Cannot read properties of null (reading '{property}')"
        ))
    }

    /// The `TypeError` the runtime throws for calling something that is not a function.
    pub fn not_a_function(expression: &str) -> Self {
        JsError::type_error(format!("{expression} is not a function"))
    }

    /// The `RangeError` the runtime throws when it runs out of stack on a deeply nested value.
    pub fn stack_overflow() -> Self {
        JsError::new(ErrorName::Range, "Maximum call stack size exceeded")
    }
}

pub type JsResult<T> = Result<T, JsError>;
