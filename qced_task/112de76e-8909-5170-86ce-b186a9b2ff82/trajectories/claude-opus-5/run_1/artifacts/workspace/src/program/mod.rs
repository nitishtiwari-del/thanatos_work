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

//! AST pre-processing (desugaring, static analysis).

mod desugarer;
mod static_analyzer;

use crate::ast::ExprRef;
use crate::errors::StaticError;
use crate::parser::snippet_to_raw_ast;

/// Converts a Jsonnet code snippet to a desugared and analyzed AST.
pub fn snippet_to_ast(
    diagnostic_filename: &str,
    imported_filename: &str,
    snippet: &str,
) -> Result<ExprRef, StaticError> {
    let (mut node, _) = snippet_to_raw_ast(diagnostic_filename, imported_filename, snippet)?;
    desugarer::desugar_ast(&mut node)?;
    static_analyzer::analyze(&mut node)?;
    Ok(node)
}
