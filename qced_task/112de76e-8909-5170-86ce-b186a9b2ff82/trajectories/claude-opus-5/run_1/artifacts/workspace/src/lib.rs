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

//! An implementation of the Jsonnet data templating language.
//!
//! Jsonnet programs are evaluated by a [`Vm`], which can evaluate files or
//! snippets, and be configured with external variables, top-level arguments,
//! library search paths and native functions:
//!
//! ```
//! let mut vm = jsonnet::Vm::new();
//! vm.ext_var("name", "world");
//! let json = vm
//!     .evaluate_anonymous_snippet("example.jsonnet", "{ hello: std.extVar('name') }")
//!     .expect("evaluation succeeds");
//! assert_eq!(json, "{\n   \"hello\": \"world\"\n}\n");
//! ```

pub mod ast;
mod builtins;
mod error_formatter;
pub mod errors;
pub mod formatter;
mod gofmt;
mod gomath;
pub mod gopath;
mod imports;
mod interpreter;
mod json;
mod parser;
mod program;
mod value;
mod vm;
mod yaml;

pub use error_formatter::ErrorFormatter;
pub use errors::Error;
pub use imports::{Contents, FileImporter, ImportCache, Importer, MemoryImporter};
pub use value::NativeFunction;
pub use vm::{snippet_to_ast, version, Vm};
