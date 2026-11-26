// SPDX-License-Identifier: MIT
// Copyright (c) 2017-present, Jon Schlinkert.

//! A blazing fast, accurate glob matcher with no dependencies and full support
//! for standard and extended Bash glob features, including braces, extglobs,
//! POSIX brackets, and regular expressions.
//!
//! This is a Rust port of the original JavaScript library. The public API
//! mirrors it: [`picomatch`] builds matchers, and `scan`, `parse`, `make_re`
//! and `to_regex` expose the pieces the library is built from.

pub mod cli;
pub mod glob;
pub mod js;
pub mod regex;

pub use regex::{CompileError, Regex};

#[cfg(test)]
mod tests_regex;

/// A small helper for tests and internal use.
pub fn utf16(s: &str) -> Vec<u16> {
    s.encode_utf16().collect()
}
