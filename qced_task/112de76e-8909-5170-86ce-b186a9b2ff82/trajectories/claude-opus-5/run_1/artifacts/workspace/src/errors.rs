/*
Copyright 2016 Google Inc. All rights reserved.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

//! Internal representation of errors.

use std::fmt;

use crate::ast::LocationRange;

/// An error during parsing/lexing or static analysis.
#[derive(Clone, Debug)]
pub struct StaticError {
    msg: String,
    loc: LocationRange,
}

impl StaticError {
    /// Creates a static error with a message and a location range.
    pub fn new(msg: impl Into<String>, loc: LocationRange) -> StaticError {
        StaticError {
            msg: msg.into(),
            loc,
        }
    }

    /// Creates a static error with a message but no location.
    pub fn msg_only(msg: impl Into<String>) -> StaticError {
        StaticError {
            msg: msg.into(),
            loc: LocationRange::default(),
        }
    }

    /// Returns a new static error with additional context before the error
    /// message.
    pub fn with_context(self, context: &str) -> StaticError {
        StaticError {
            loc: self.loc,
            msg: format!("{} while {}", self.msg, context),
        }
    }

    /// The place in the source code that triggered the error.
    pub fn loc(&self) -> &LocationRange {
        &self.loc
    }
}

impl fmt::Display for StaticError {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        let loc = if self.loc.is_set() {
            self.loc.to_string()
        } else {
            String::new()
        };
        write!(f, "{} {}", loc, self.msg)
    }
}

/// Tracing information about a single frame of the call stack.
#[derive(Clone, Debug)]
pub struct TraceFrame {
    pub name: String,
    pub loc: LocationRange,
}

/// An error discovered during evaluation of the program.
#[derive(Clone, Debug)]
pub struct RuntimeError {
    pub msg: String,
    pub stack_trace: Vec<TraceFrame>,
}

impl RuntimeError {
    pub fn new(msg: impl Into<String>, stack_trace: Vec<TraceFrame>) -> RuntimeError {
        RuntimeError {
            msg: msg.into(),
            stack_trace,
        }
    }
}

impl fmt::Display for RuntimeError {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        write!(f, "RUNTIME ERROR: {}", self.msg)
    }
}

/// Any error that can be produced while processing a Jsonnet program.
#[derive(Clone, Debug)]
pub enum Error {
    /// An error during parsing/lexing or static analysis.
    Static(StaticError),
    /// An error during evaluation.
    Runtime(RuntimeError),
    /// Any other error, e.g. coming from an importer.
    Other(String),
}

impl Error {
    pub fn other(msg: impl Into<String>) -> Error {
        Error::Other(msg.into())
    }
}

impl fmt::Display for Error {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self {
            Error::Static(err) => err.fmt(f),
            Error::Runtime(err) => err.fmt(f),
            Error::Other(msg) => write!(f, "{}", msg),
        }
    }
}

impl std::error::Error for Error {}

impl From<StaticError> for Error {
    fn from(err: StaticError) -> Error {
        Error::Static(err)
    }
}

impl From<RuntimeError> for Error {
    fn from(err: RuntimeError) -> Error {
        Error::Runtime(err)
    }
}
