/*
Copyright 2017 Google Inc. All rights reserved.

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

//! Formatting of errors with stack traces.

use crate::ast::{line_beginning, line_ending, LocationRange};
use crate::errors::{Error, RuntimeError, StaticError, TraceFrame};

const BUG_URL: &str = "https://github.com/google/go-jsonnet/issues";

/// Formats static, runtime, and unexpected errors prior to printing them.
///
/// Examples of the current state of the art:
/// <http://elm-lang.org/blog/compiler-errors-for-humans>
/// <https://clang.llvm.org/diagnostics.html>
pub struct ErrorFormatter {
    /// The maximum length of a stack trace before cropping.
    pub max_stack_trace_size: usize,
    pub pretty: bool,
}

impl Default for ErrorFormatter {
    fn default() -> ErrorFormatter {
        ErrorFormatter {
            max_stack_trace_size: 20,
            pretty: false,
        }
    }
}

impl ErrorFormatter {
    pub fn format(&self, err: &Error) -> String {
        match err {
            Error::Runtime(err) => self.format_runtime(err),
            Error::Static(err) => self.format_static(err),
            Error::Other(msg) => self.format_internal(msg),
        }
    }

    fn format_runtime(&self, err: &RuntimeError) -> String {
        format!("{}\n{}", err, self.build_stack_trace(&err.stack_trace))
    }

    fn format_static(&self, err: &StaticError) -> String {
        let mut buf = format!("{}\n", err);
        self.show_code(&mut buf, err.loc());
        buf
    }

    fn format_internal(&self, msg: &str) -> String {
        format!(
            "INTERNAL ERROR: {}\nPlease report a bug here: {}\n",
            msg, BUG_URL
        )
    }

    fn show_code(&self, buf: &mut String, loc: &LocationRange) {
        if loc.with_code() {
            buf.push('\n');
            let beginning = line_beginning(loc);
            let ending = line_ending(loc);
            buf.push_str(&beginning.snippet());
            buf.push_str(&loc.snippet());
            buf.push_str(&ending.snippet());
            buf.push('\n');
        }
        buf.push('\n');
    }

    fn frame(&self, frame: &TraceFrame, buf: &mut String) {
        buf.push_str(&format!("\t{}\t{}\n", frame.loc, frame.name));
        if self.pretty {
            self.show_code(buf, &frame.loc);
        }
    }

    fn build_stack_trace(&self, frames: &[TraceFrame]) -> String {
        // See https://github.com/google/jsonnet/blob/master/core/libjsonnet.cpp#L594
        let max_above = self.max_stack_trace_size / 2;
        let max_below = self.max_stack_trace_size - max_above;
        let mut buf = String::new();
        let sz = frames.len();
        let mut i = 0;
        while i < sz {
            if self.pretty {
                buf.push_str("-------------------------------------------------\n");
            }
            if self.max_stack_trace_size > 0
                && i >= max_above
                && (i as i64) < sz as i64 - max_below as i64
            {
                if self.pretty {
                    buf.push_str(&format!(
                        "\t... (skipped {} frames)\n",
                        sz as i64 - max_above as i64 - max_below as i64
                    ));
                } else {
                    buf.push_str("\t...\n");
                }

                i = sz - max_below - 1;
            } else {
                self.frame(&frames[sz - i - 1], &mut buf);
            }
            i += 1;
        }
        buf
    }
}
