/*
Copyright 2016 Google Inc. All rights reserved.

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

//! Reads Jsonnet files and parses them into AST nodes.

mod context;
mod lexer;
mod parse;
mod string_util;

pub use lexer::{is_valid_identifier, lex};
pub use parse::parse;
pub use string_util::{string_escape, string_unescape};

use crate::ast::{ExprRef, Fodder};
use crate::errors::StaticError;

/// Converts a Jsonnet code snippet to an AST (without any transformations).
/// Any fodder after the final token is returned as well.
pub fn snippet_to_raw_ast(
    diagnostic_filename: &str,
    imported_filename: &str,
    snippet: &str,
) -> Result<(ExprRef, Fodder), StaticError> {
    let tokens = lex(diagnostic_filename, imported_filename, snippet)?;
    parse(tokens)
}
