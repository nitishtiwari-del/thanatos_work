// Legacy Em Extension for Python-Markdown
// =======================================
//
// Copyright 2015-2018 The Python Markdown Project
//
// License: BSD (https://opensource.org/licenses/bsd-license.php)

//! Legacy behavior for `_connected_words_`.
//!
//! Mirrors `markdown.extensions.legacy_em`.

use crate::core::Md;
use crate::inlinepatterns::{DelimiterProcessor, InlinePattern};

/// Register the processor.
pub fn extend(md: &mut Md) {
    match &mut md.ps.delimiters {
        // Replacing the smart `_` delimiter with a plain one is what restores
        // the legacy behaviour.
        Some(delimiters) => delimiters.add("_", "strong,em", false, false),
        None => {
            md.ps.delimiters = Some(DelimiterProcessor::new("_", "strong,em", false, false));
            md.inline_patterns
                .register(InlinePattern::Delimiter, "em_strong", 60.0);
        }
    }
}
