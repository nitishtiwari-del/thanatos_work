// SPDX-License-Identifier: MIT
// Copyright (c) 2017-present, Jon Schlinkert.

//! The errors the library throws, with the names the runtime gives them.

use crate::js::string::JsString;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Error {
    pub name: &'static str,
    pub message: JsString,
}

impl Error {
    pub fn type_error(message: &str) -> Error {
        Error {
            name: "TypeError",
            message: JsString::from(message),
        }
    }

    pub fn syntax_error(message: JsString) -> Error {
        Error {
            name: "SyntaxError",
            message,
        }
    }
}

impl std::fmt::Display for Error {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        write!(f, "{}: {}", self.name, self.message)
    }
}

impl std::error::Error for Error {}

pub type Result<T> = std::result::Result<T, Error>;
