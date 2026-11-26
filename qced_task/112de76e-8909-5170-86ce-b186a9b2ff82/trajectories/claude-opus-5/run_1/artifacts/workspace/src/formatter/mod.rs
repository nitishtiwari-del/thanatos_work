/*
Copyright 2019 Google Inc. All rights reserved.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

//! What powers jsonnetfmt, a Jsonnet formatter.
//!
//! It works like most other code formatters.  Basically said, it takes the
//! contents of a file and returns them properly formatted.  Behaviour can be
//! customized using the options.

mod fix_indentation;
mod fix_newlines;
mod fix_trailing_commas;
pub mod pass;
mod passes;
mod sort_imports;
mod unparser;

use std::rc::Rc;

use crate::ast::{ExprRef, Fodder, FodderKind};
use crate::errors::StaticError;

use fix_indentation::FixIndentation;
use fix_newlines::FixNewlines;
use fix_trailing_commas::FixTrailingCommas;
use pass::AstPass;
use passes::{
    AddPlusObject, EnforceCommentStyle, EnforceMaxBlankLines, EnforceStringStyle, FixParens,
    NoRedundantSliceColon, PrettyFieldNames, RemovePlusObject, StripAllButComments, StripComments,
    StripEverything,
};
use unparser::Unparser;

/// Controls how the reformatter rewrites string literals.
///
/// Strings that contain a `'` or a `"` use the optimal syntax to avoid
/// escaping those characters.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum StringStyle {
    /// `"this"`
    Double,
    /// `'this'`
    Single,
    /// Strings are left how they were found.
    Leave,
}

/// Controls how the reformatter rewrites comments.
///
/// Comments that look like a `#!` hashbang are always left alone.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum CommentStyle {
    /// `#`
    Hash,
    /// `//`
    Slash,
    /// Comments are left as they are found.
    Leave,
}

/// A set of parameters that control the reformatter's behaviour.
#[derive(Clone, Copy, Debug)]
pub struct Options {
    /// The number of spaces for each level of indentation.
    pub indent: usize,
    /// The max allowed number of consecutive blank lines.
    pub max_blank_lines: usize,
    pub string_style: StringStyle,
    pub comment_style: CommentStyle,
    /// Causes fields to only be wrapped in `''` when needed.
    pub pretty_field_names: bool,
    /// Causes arrays to be written like `[ this ]` instead of `[this]`.
    pub pad_arrays: bool,
    /// Causes objects to be written like `{ this }` instead of `{this}`.
    pub pad_objects: bool,
    /// Causes imports at the top of the file to be sorted in groups by
    /// filename.
    pub sort_imports: bool,
    /// Removes plus signs where they are not required.
    pub use_implicit_plus: bool,

    pub strip_everything: bool,
    pub strip_comments: bool,
    pub strip_all_but_comments: bool,
}

impl Default for Options {
    /// The recommended formatter behaviour.
    fn default() -> Options {
        Options {
            indent: 2,
            max_blank_lines: 2,
            string_style: StringStyle::Single,
            comment_style: CommentStyle::Slash,
            use_implicit_plus: true,
            pretty_field_names: true,
            pad_arrays: false,
            pad_objects: true,
            sort_imports: true,
            strip_everything: false,
            strip_comments: false,
            strip_all_but_comments: false,
        }
    }
}

fn remove_initial_newlines(node: &mut ExprRef) {
    let fodder = crate::ast::open_fodder_mut(Rc::make_mut(node));
    while !fodder.is_empty() && fodder[0].kind == FodderKind::LineEnd {
        fodder.remove(0);
    }
}

fn remove_extra_trailing_newlines(final_fodder: &mut Fodder) {
    if let Some(last) = final_fodder.last_mut() {
        last.blanks = 0;
    }
}

fn visit_file(p: &mut dyn AstPass, node: &mut ExprRef, final_fodder: &mut Fodder) {
    p.file(node, final_fodder);
}

/// Returns code that is equivalent to its input but better formatted
/// according to the given options.
pub fn format(filename: &str, input: &str, options: Options) -> Result<String, StaticError> {
    let (node, final_fodder) = crate::parser::snippet_to_raw_ast(filename, "", input)?;
    Ok(format_node(node, final_fodder, options))
}

/// Returns code that is equivalent to its input but better formatted
/// according to the given options.
pub fn format_node(node: ExprRef, final_fodder: Fodder, options: Options) -> String {
    let mut node = node;
    let mut final_fodder = final_fodder;

    // Passes to enforce style on the AST.
    if options.sort_imports {
        sort_imports::sort_imports(&mut node);
    }
    remove_initial_newlines(&mut node);
    if options.max_blank_lines > 0 {
        visit_file(
            &mut EnforceMaxBlankLines { options },
            &mut node,
            &mut final_fodder,
        );
    }
    visit_file(&mut FixNewlines, &mut node, &mut final_fodder);
    visit_file(&mut FixTrailingCommas, &mut node, &mut final_fodder);
    visit_file(&mut FixParens, &mut node, &mut final_fodder);
    if options.use_implicit_plus {
        visit_file(&mut RemovePlusObject, &mut node, &mut final_fodder);
    } else {
        visit_file(&mut AddPlusObject, &mut node, &mut final_fodder);
    }
    visit_file(&mut NoRedundantSliceColon, &mut node, &mut final_fodder);
    if options.strip_comments {
        visit_file(&mut StripComments, &mut node, &mut final_fodder);
    } else if options.strip_all_but_comments {
        visit_file(
            &mut StripAllButComments::default(),
            &mut node,
            &mut final_fodder,
        );
    } else if options.strip_everything {
        visit_file(&mut StripEverything, &mut node, &mut final_fodder);
    }
    if options.pretty_field_names {
        visit_file(&mut PrettyFieldNames, &mut node, &mut final_fodder);
    }
    if options.string_style != StringStyle::Leave {
        visit_file(
            &mut EnforceStringStyle { options },
            &mut node,
            &mut final_fodder,
        );
    }
    if options.comment_style != CommentStyle::Leave {
        visit_file(
            &mut EnforceCommentStyle {
                options,
                seen_first_fodder: false,
            },
            &mut node,
            &mut final_fodder,
        );
    }
    if options.indent > 0 {
        let mut visitor = FixIndentation::new(options);
        visitor.visit_whole_file(&mut node, &mut final_fodder);
    }
    remove_extra_trailing_newlines(&mut final_fodder);

    let mut u = Unparser::new(options);
    u.unparse(&node, false);
    u.fill_final(&final_fodder, true, false);
    if final_fodder.is_empty()
        || final_fodder[final_fodder.len() - 1].kind == FodderKind::Interstitial
    {
        // Final whitespace is stripped at lexing time.  If we didn't just
        // output a new line in fill_final, then add a single new line to
        // ensure Jsonnet files end with a new line.
        u.write("\n");
    }
    u.into_string()
}
