// `NL2BR` Extension
// =================
//
// Original code Copyright 2011 Brian Neal (https://deathofagremmie.com/)
//
// All changes Copyright 2011-2014 The Python Markdown Project
//
// License: BSD (https://opensource.org/licenses/bsd-license.php)

//! Treat newlines as hard breaks, similar to GitHub-flavored Markdown.
//!
//! Mirrors `markdown.extensions.nl2br`.

use std::rc::Rc;

use crate::core::Md;
use crate::inlinepatterns::InlinePattern;
use crate::pyre::Pattern;

/// Register the processor.
pub fn extend(md: &mut Md) {
    md.inline_patterns.register(
        InlinePattern::SubstituteTag(Rc::new(Pattern::new(r"\n")), "br"),
        "nl",
        5.0,
    );
}
