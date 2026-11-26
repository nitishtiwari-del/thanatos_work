// Sane List Extension for Python-Markdown
// =======================================
//
// Original code Copyright 2011 Waylan Limberg (https://github.com/waylan)
//
// All changes Copyright 2011-2014 The Python Markdown Project
//
// License: BSD (https://opensource.org/licenses/bsd-license.php)

//! Lists that do not mix ordered and unordered items.
//!
//! Mirrors `markdown.extensions.sane_lists`.

use crate::blockprocessors::{self, BlockProc};
use crate::core::Md;

/// Register the processors.
pub fn extend(md: &mut Md) {
    let tab = md.tab_length;
    md.blockprocessors.register(
        BlockProc::List(blockprocessors::olist_proc(tab, true)),
        "olist",
        40.0,
    );
    md.blockprocessors.register(
        BlockProc::List(blockprocessors::ulist_proc(tab, true)),
        "ulist",
        30.0,
    );
}
