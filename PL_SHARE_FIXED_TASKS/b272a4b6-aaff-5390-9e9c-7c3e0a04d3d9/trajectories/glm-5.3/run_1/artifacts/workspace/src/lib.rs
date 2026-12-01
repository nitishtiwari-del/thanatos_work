// Copyright (c) 2009-2015, Kevin Decker <kpdecker@gmail.com>
// All rights reserved. BSD-3-Clause; see ./LICENSE.
//
// A text diff.
//
// This library supports the following APIs:
// Diff.diffChars: Character by character diff
// Diff.diffWords: Word (as defined by \b regex) diff which ignores whitespace
// Diff.diffLines: Line based diff
//
// Diff.diffCss: Diff targeted at CSS content
//
// These methods are based on the implementation proposed in
// "An O(ND) Difference Algorithm and its Variations" (Myers, 1986).
// http://citeseerx.ist.psu.edu/viewdoc/summary?doi=10.1.1.4.6927

pub mod cli;
pub mod convert;
pub mod diff;
pub mod js;
pub mod patch;

pub use convert::{convert_changes_to_dmp, convert_changes_to_xml};
pub use diff::array::diff_arrays;
pub use diff::character::diff_chars;
pub use diff::css::diff_css;
pub use diff::json::{canonicalize, diff_json};
pub use diff::line::{diff_lines, diff_trimmed_lines};
pub use diff::sentence::diff_sentences;
pub use diff::word::{diff_words, diff_words_with_space};
pub use patch::apply::{apply_patch, apply_patches, ApplyPatchOptions, PatchInput};
pub use patch::create::{create_patch, create_two_files_patch, format_patch, structured_patch};
pub use patch::parse::parse_patch;
pub use patch::reverse::{reverse_patch, reverse_patches};
