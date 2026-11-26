// SPDX-License-Identifier: MIT
// Copyright (c) 2017-present, Jon Schlinkert.

//! The library's public API, ported from `lib/picomatch.js`: matchers, the
//! regular expressions they run, and the operations the command exposes.

pub mod constants;
pub mod errors;
pub mod options;
pub mod parse;
pub mod picomatch;
pub mod scan;
pub mod utils;

pub use options::Options;
