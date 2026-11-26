// Python Markdown
//
// A Rust implementation of John Gruber's Markdown, ported from Python-Markdown.
//
// - Documentation: https://python-markdown.github.io/
// - GitHub: https://github.com/Python-Markdown/markdown/
//
// Started by Manfred Stienstra (http://www.dwerg.net/).
// Maintained for a few years by Yuri Takhteyev (http://www.freewisdom.org).
// Currently maintained by Waylan Limberg (https://github.com/waylan),
// Dmitry Shachnev (https://github.com/mitya57) and Isaac Muse (https://github.com/facelessuser).
//
// - Copyright 2007-2023 The Python Markdown Project (v. 1.7 and later)
// - Copyright 2004, 2005, 2006 Yuri Takhteyev (v. 0.2-1.6b)
// - Copyright 2004 Manfred Stienstra (the original version)
//
// License: BSD (see LICENSE.md for details).

//! A Rust implementation of John Gruber's Markdown, ported from Python-Markdown.
//!
//! The entry points are [`markdown`] for a one-shot conversion and [`Md`] for
//! finer control. The module layout follows the Python package: the pipeline
//! runs [`preprocessors`], [`blockparser`] with its [`blockprocessors`],
//! [`treeprocessors`] (one of which applies the [`inlinepatterns`]),
//! [`serializers`] and finally [`postprocessors`].
//!
//! ```
//! use markdown::core::Options;
//!
//! let html = markdown::markdown("*hello*", &Options::default()).unwrap();
//! assert_eq!(html, "<p><em>hello</em></p>");
//! ```

pub mod blockparser;
pub mod blockprocessors;
pub mod cli;
pub mod codecs;
pub mod core;
pub mod data;
pub mod etree;
pub mod extensions;
pub mod html;
pub mod htmlparser;
pub mod inlinepatterns;
pub mod json;
pub mod modules;
pub mod postprocessors;
pub mod preprocessors;
pub mod pyre;
pub mod pystr;
pub mod serializers;
pub mod treeprocessors;
pub mod util;

pub use crate::core::{markdown, Error, Md, Options};

/// The version of Python-Markdown this port follows.
pub const VERSION: &str = "3.11.2";
