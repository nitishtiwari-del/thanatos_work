// Copyright (c) 2009-2015, Kevin Decker <kpdecker@gmail.com>
// All rights reserved. BSD-3-Clause; see LICENSE.

//! A text diff, patch and unified diff library: a port of the JavaScript
//! [jsdiff](https://github.com/kpdecker/jsdiff).
//!
//! The library supports the following APIs:
//! - [`diff::character::diff_chars`]: character by character diff
//! - [`diff::word::diff_words`]: word diff which ignores white space
//! - [`diff::line::diff_lines`]: line based diff
//! - [`diff::css::diff_css`]: diff targeted at CSS content
//! - [`diff::json::diff_json`]: diff of JSON-serializable values
//! - [`diff::array::diff_arrays`]: diff of arrays of values
//! - [`patch`]: creating, formatting, parsing, applying and reversing patches
//!
//! These methods are based on the implementation proposed in "An O(ND) Difference Algorithm and
//! its Variations" (Myers, 1986). <http://citeseerx.ist.psu.edu/viewdoc/summary?doi=10.1.1.4.6927>
//!
//! The library is a translation of the JavaScript original and keeps its behaviour, including the
//! JavaScript semantics its results depend on: strings are sequences of UTF-16 code units, numbers
//! are doubles printed as JavaScript prints them, and option values are JavaScript values the
//! library tests for truthiness and converts with `ToNumber` (see [`js`] and [`options`]).

pub mod cli;
pub mod convert;
pub mod diff;
pub mod js;
pub mod options;
pub mod patch;
pub mod util;
