//! Python Markdown
//!
//! A Rust implementation of John Gruber's Markdown.
//!
//! Copyright 2007-2023 The Python Markdown Project (v. 1.7 and later)
//! Copyright 2004, 2005, 2006 Yuri Takhteyev (v. 0.2-1.6b)
//! Copyright 2004 Manfred Stienstra (the original version)
//!
//! License: BSD (see LICENSE.md for details).

pub mod blockparser;
pub mod blockprocessors;
pub mod cli;
pub mod codecs;
pub mod core;
pub mod delimiterprocessor;
pub mod entities;
pub mod extensions;
pub mod htmlparser;
pub mod inlinepatterns;
pub mod json;
pub mod modules;
pub mod postprocessors;
pub mod preprocessors;
pub mod pytext;
pub mod registry;
pub mod serializers;
pub mod tree;
pub mod treeprocessors;
pub mod util;
