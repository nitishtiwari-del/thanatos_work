/*
Copyright 2017 Google Inc. All rights reserved.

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

//! The core interpreter and the touchpoint used to parse and execute Jsonnet.

use std::cell::RefCell;
use std::collections::{BTreeMap, HashMap};
use std::rc::Rc;

use crate::ast::ExprRef;
use crate::error_formatter::ErrorFormatter;
use crate::errors::Error;
use crate::imports::{FileImporter, ImportCache, Importer};
use crate::interpreter::{self, Interpreter, TraceOut};
use crate::program;
use crate::value::NativeFunction;

/// The kind of external variable that is being initialized for the VM.
pub enum ExtKind {
    /// A simple string.
    Var,
    /// A code snippet represented as a string.
    Code,
    /// An AST node that is passed in.
    Node(ExprRef),
}

/// An external variable or top level argument provided before execution.
pub struct Ext {
    /// Jsonnet code to evaluate, or the string to pass.
    pub value: String,
    /// The kind of external variable that is specified.
    pub kind: ExtKind,
}

pub type ExtMap = BTreeMap<String, Ext>;

/// The current version of the implementation.
const VERSION: &str = "v0.22.0";

/// Returns the Jsonnet version number.
pub fn version() -> &'static str {
    VERSION
}

/// The core interpreter and the touchpoint used to parse and execute Jsonnet.
///
/// Note: there are no garbage collection parameters because we rely on
/// reference counting.
pub struct Vm {
    pub max_stack: usize,
    ext: ExtMap,
    tla: ExtMap,
    native_funcs: HashMap<String, Rc<NativeFunction>>,
    pub error_formatter: ErrorFormatter,
    /// Expect to evaluate to a string, and output that string directly.
    pub string_output: bool,
    /// Add a trailing newline (default true).
    pub output_newline: bool,
    import_cache: Rc<ImportCache>,
    trace_out: TraceOut,
}

enum EvalKind {
    Regular,
    Multi,
    Stream,
}

impl Default for Vm {
    fn default() -> Vm {
        Vm::new()
    }
}

impl Vm {
    /// Creates a new VM with default parameters.
    pub fn new() -> Vm {
        Vm {
            max_stack: 500,
            ext: ExtMap::new(),
            tla: ExtMap::new(),
            native_funcs: HashMap::new(),
            error_formatter: ErrorFormatter::default(),
            string_output: false,
            output_newline: true,
            import_cache: Rc::new(ImportCache::new(Box::new(FileImporter::default()))),
            trace_out: Rc::new(RefCell::new(Box::new(std::io::stderr()))),
        }
    }

    /// Fully flushes the cache.  This should be executed when we are no longer
    /// sure that the source files didn't change, for example when the importer
    /// changed.
    fn flush_cache(&mut self, importer: Box<dyn Importer>) {
        self.import_cache = Rc::new(ImportCache::new(importer));
    }

    /// Flushes the value cache.  This should be executed when calculated
    /// values may no longer be up to date, for example due to a change in the
    /// external variables.
    fn flush_value_cache(&self) {
        self.import_cache.flush_value_cache();
    }

    /// Sets the output stream for the builtin function `std.trace()`.
    pub fn set_trace_out(&mut self, trace_out: Box<dyn std::io::Write>) {
        *self.trace_out.borrow_mut() = trace_out;
    }

    /// Binds a Jsonnet external var to the given value.
    pub fn ext_var(&mut self, key: &str, val: &str) {
        self.ext.insert(
            key.to_string(),
            Ext {
                value: val.to_string(),
                kind: ExtKind::Var,
            },
        );
        self.flush_value_cache();
    }

    /// Binds a Jsonnet external code var to the given code.
    pub fn ext_code(&mut self, key: &str, val: &str) {
        self.ext.insert(
            key.to_string(),
            Ext {
                value: val.to_string(),
                kind: ExtKind::Code,
            },
        );
        self.flush_value_cache();
    }

    /// Binds a Jsonnet external code var to the given AST node.
    pub fn ext_node(&mut self, key: &str, node: ExprRef) {
        self.ext.insert(
            key.to_string(),
            Ext {
                value: String::new(),
                kind: ExtKind::Node(node),
            },
        );
        self.flush_value_cache();
    }

    /// Resets all external variables registered for this VM.
    pub fn ext_reset(&mut self) {
        self.ext = ExtMap::new();
        self.flush_value_cache();
    }

    /// Binds a Jsonnet top level argument to the given value.
    ///
    /// Setting a top level argument does not require flushing the cache: only
    /// the results of evaluation of imported files are cached and the
    /// top-level arguments do not affect these, unlike external variables.
    pub fn tla_var(&mut self, key: &str, val: &str) {
        self.tla.insert(
            key.to_string(),
            Ext {
                value: val.to_string(),
                kind: ExtKind::Var,
            },
        );
    }

    /// Binds a Jsonnet top level argument to the given code.
    pub fn tla_code(&mut self, key: &str, val: &str) {
        self.tla.insert(
            key.to_string(),
            Ext {
                value: val.to_string(),
                kind: ExtKind::Code,
            },
        );
    }

    /// Binds a Jsonnet top level argument to the given AST node.
    pub fn tla_node(&mut self, key: &str, node: ExprRef) {
        self.tla.insert(
            key.to_string(),
            Ext {
                value: String::new(),
                kind: ExtKind::Node(node),
            },
        );
    }

    /// Resets all top level arguments registered for this VM.
    pub fn tla_reset(&mut self) {
        self.tla = ExtMap::new();
    }

    /// Sets the importer to use during evaluation (import callback).
    pub fn importer(&mut self, importer: Box<dyn Importer>) {
        self.flush_cache(importer);
    }

    /// Registers a native function.
    pub fn native_function(&mut self, f: NativeFunction) {
        self.native_funcs.insert(f.name.clone(), Rc::new(f));
        self.flush_value_cache();
    }

    fn build_configured_interpreter(&self) -> Result<Interpreter, Error> {
        Interpreter::new(
            &self.ext,
            self.native_funcs.clone(),
            self.max_stack,
            self.import_cache.clone(),
            self.trace_out.clone(),
        )
    }

    /// Evaluates a Jsonnet program given by an abstract syntax tree and
    /// returns serialized JSON as a string.
    pub fn evaluate(&self, node: &ExprRef) -> Result<String, Error> {
        let mut i = self.build_configured_interpreter()?;
        interpreter::evaluate(
            &mut i,
            node,
            &self.tla,
            self.string_output,
            self.output_newline,
        )
    }

    /// Evaluates a Jsonnet program given by an abstract syntax tree and
    /// returns an array of JSON strings.
    pub fn evaluate_stream(&self, node: &ExprRef) -> Result<Vec<String>, Error> {
        let mut i = self.build_configured_interpreter()?;
        interpreter::evaluate_stream(&mut i, node, &self.tla)
    }

    /// Evaluates a Jsonnet program given by an abstract syntax tree and
    /// returns key-value pairs, where the keys are filenames and the values
    /// are serialized JSON.
    pub fn evaluate_multi(&self, node: &ExprRef) -> Result<BTreeMap<String, String>, Error> {
        let mut i = self.build_configured_interpreter()?;
        interpreter::evaluate_multi(
            &mut i,
            node,
            &self.tla,
            self.string_output,
            self.output_newline,
        )
    }

    fn evaluate_snippet_inner(
        &self,
        diagnostic_filename: &str,
        filename: &str,
        snippet: &str,
        kind: EvalKind,
    ) -> Result<Output, Error> {
        let node = program::snippet_to_ast(diagnostic_filename, filename, snippet)?;
        let mut i = self.build_configured_interpreter()?;
        match kind {
            EvalKind::Regular => interpreter::evaluate(
                &mut i,
                &node,
                &self.tla,
                self.string_output,
                self.output_newline,
            )
            .map(Output::Single),
            EvalKind::Multi => interpreter::evaluate_multi(
                &mut i,
                &node,
                &self.tla,
                self.string_output,
                self.output_newline,
            )
            .map(Output::Multi),
            EvalKind::Stream => {
                interpreter::evaluate_stream(&mut i, &node, &self.tla).map(Output::Stream)
            }
        }
    }

    /// Evaluates a string containing Jsonnet code and returns a JSON string.
    ///
    /// The filename parameter is used for resolving relative imports and for
    /// error messages.
    pub fn evaluate_snippet(&self, filename: &str, snippet: &str) -> Result<String, String> {
        let output = self
            .evaluate_snippet_inner(filename, filename, snippet, EvalKind::Regular)
            .map_err(|err| self.error_formatter.format(&err))?;
        Ok(output.single())
    }

    /// Evaluates a string containing Jsonnet code to an array.  The array is
    /// returned as an array of JSON strings.
    ///
    /// The filename parameter is used for resolving relative imports and for
    /// error messages.
    pub fn evaluate_snippet_stream(
        &self,
        filename: &str,
        snippet: &str,
    ) -> Result<Vec<String>, String> {
        let output = self
            .evaluate_snippet_inner(filename, filename, snippet, EvalKind::Stream)
            .map_err(|err| self.error_formatter.format(&err))?;
        Ok(output.stream())
    }

    /// Evaluates a string containing Jsonnet code to key-value pairs.  The
    /// keys are field name strings and the values are JSON strings.
    ///
    /// The filename parameter is used for resolving relative imports and for
    /// error messages.
    pub fn evaluate_snippet_multi(
        &self,
        filename: &str,
        snippet: &str,
    ) -> Result<BTreeMap<String, String>, String> {
        let output = self
            .evaluate_snippet_inner(filename, filename, snippet, EvalKind::Multi)
            .map_err(|err| self.error_formatter.format(&err))?;
        Ok(output.multi())
    }

    /// Evaluates a string containing Jsonnet code and returns a JSON string.
    ///
    /// The filename parameter is only used for error messages.
    pub fn evaluate_anonymous_snippet(
        &self,
        filename: &str,
        snippet: &str,
    ) -> Result<String, String> {
        let output = self
            .evaluate_snippet_inner(filename, "", snippet, EvalKind::Regular)
            .map_err(|err| self.error_formatter.format(&err))?;
        Ok(output.single())
    }

    /// Evaluates a string containing Jsonnet code to an array.  The array is
    /// returned as an array of JSON strings.
    ///
    /// The filename parameter is only used for error messages.
    pub fn evaluate_anonymous_snippet_stream(
        &self,
        filename: &str,
        snippet: &str,
    ) -> Result<Vec<String>, String> {
        let output = self
            .evaluate_snippet_inner(filename, "", snippet, EvalKind::Stream)
            .map_err(|err| self.error_formatter.format(&err))?;
        Ok(output.stream())
    }

    /// Evaluates a string containing Jsonnet code to key-value pairs.  The
    /// keys are field name strings and the values are JSON strings.
    ///
    /// The filename parameter is only used for error messages.
    pub fn evaluate_anonymous_snippet_multi(
        &self,
        filename: &str,
        snippet: &str,
    ) -> Result<BTreeMap<String, String>, String> {
        let output = self
            .evaluate_snippet_inner(filename, "", snippet, EvalKind::Multi)
            .map_err(|err| self.error_formatter.format(&err))?;
        Ok(output.multi())
    }

    /// Evaluates Jsonnet code in a file and returns a JSON string.
    ///
    /// The importer is used to fetch the contents of the file.
    pub fn evaluate_file(&self, filename: &str) -> Result<String, String> {
        let (node, _) = self
            .import_ast("", filename)
            .map_err(|err| self.error_formatter.format(&err))?;
        self.evaluate(&node)
            .map_err(|err| self.error_formatter.format(&err))
    }

    /// Evaluates Jsonnet code in a file to an array.  The array is returned as
    /// an array of JSON strings.
    ///
    /// The importer is used to fetch the contents of the file.
    pub fn evaluate_file_stream(&self, filename: &str) -> Result<Vec<String>, String> {
        let (node, _) = self
            .import_ast("", filename)
            .map_err(|err| self.error_formatter.format(&err))?;
        self.evaluate_stream(&node)
            .map_err(|err| self.error_formatter.format(&err))
    }

    /// Evaluates Jsonnet code in a file to key-value pairs.  The keys are
    /// field name strings and the values are JSON strings.
    ///
    /// The importer is used to fetch the contents of the file.
    pub fn evaluate_file_multi(&self, filename: &str) -> Result<BTreeMap<String, String>, String> {
        let (node, _) = self
            .import_ast("", filename)
            .map_err(|err| self.error_formatter.format(&err))?;
        self.evaluate_multi(&node)
            .map_err(|err| self.error_formatter.format(&err))
    }

    /// Finds the actual path where the imported file can be found.  It will
    /// cache the contents of the file immediately as well, to avoid the
    /// possibility of the file disappearing after being checked.
    pub fn resolve_import(
        &self,
        imported_from: &str,
        imported_path: &str,
    ) -> Result<String, String> {
        let (_, found_at) = self
            .import_cache
            .import_data(imported_from, imported_path)?;
        Ok(found_at)
    }

    /// Fetches data just as if it was imported from a Jsonnet file located at
    /// `imported_from`.  It shares the cache with the actual evaluation.
    pub fn import_data(
        &self,
        imported_from: &str,
        imported_path: &str,
    ) -> Result<(String, String), String> {
        let (contents, found_at) = self
            .import_cache
            .import_data(imported_from, imported_path)?;
        Ok((contents.to_string_lossy(), found_at))
    }

    /// Fetches the Jsonnet AST just as if it was imported from a Jsonnet file
    /// located at `imported_from`.  It shares the cache with the actual
    /// evaluation.
    pub fn import_ast(
        &self,
        imported_from: &str,
        imported_path: &str,
    ) -> Result<(ExprRef, String), Error> {
        self.import_cache.import_ast(imported_from, imported_path)
    }
}

/// The output of an evaluation, which depends on the kind of evaluation.
enum Output {
    Single(String),
    Multi(BTreeMap<String, String>),
    Stream(Vec<String>),
}

impl Output {
    fn single(self) -> String {
        match self {
            Output::Single(output) => output,
            _ => unreachable!("expected a single output"),
        }
    }

    fn multi(self) -> BTreeMap<String, String> {
        match self {
            Output::Multi(output) => output,
            _ => unreachable!("expected a multi output"),
        }
    }

    fn stream(self) -> Vec<String> {
        match self {
            Output::Stream(output) => output,
            _ => unreachable!("expected a stream output"),
        }
    }
}

/// Parses a snippet and returns the resulting AST.
pub fn snippet_to_ast(filename: &str, snippet: &str) -> Result<ExprRef, Error> {
    Ok(program::snippet_to_ast(filename, filename, snippet)?)
}
