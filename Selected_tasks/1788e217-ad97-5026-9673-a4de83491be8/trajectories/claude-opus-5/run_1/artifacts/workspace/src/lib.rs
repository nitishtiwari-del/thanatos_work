// SPDX-License-Identifier: MIT
// Copyright (c) 2017-present, Jon Schlinkert.

//! Blazing fast and accurate glob matcher, with full support for standard and
//! extended Bash glob features, including braces, extglobs, POSIX brackets, and
//! regular expressions.
//!
//! ```
//! use picomatch::js::string::js;
//! use picomatch::matcher::Patterns;
//! use picomatch::Options;
//!
//! let pattern = Patterns::One(js("*.js"));
//! let mut matcher = picomatch::matcher(&pattern, &Options::default()).unwrap();
//! assert!(matcher.is_match(&js("a.js")).unwrap());
//! assert!(!matcher.is_match(&js("a.md")).unwrap());
//! ```

pub mod constants;
pub mod error;
pub mod extglob;
pub mod js;
pub mod matcher;
pub mod options;
pub mod parse;
pub mod regex;
pub mod scan;
pub mod utils;

pub use error::Error;
pub use matcher::{matcher, Matcher};
pub use options::Options;
pub use parse::parse;
pub use scan::scan;
