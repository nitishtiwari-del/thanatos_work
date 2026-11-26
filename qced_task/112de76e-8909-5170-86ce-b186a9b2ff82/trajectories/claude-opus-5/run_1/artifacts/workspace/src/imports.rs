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

//! Importing of data from paths.

use std::cell::RefCell;
use std::collections::HashMap;
use std::rc::Rc;

use crate::ast::ExprRef;
use crate::errors::{Error, StaticError};
use crate::gofmt::quote;
use crate::gopath;
use crate::interpreter::{make_initial_env, Interpreter};
use crate::program::snippet_to_ast;
use crate::value::{ArrayValue, CachedThunk, EvalResult, ThunkRef, Value};

/// A representation of imported data.  It is a simple byte wrapper, which
/// makes it easier to enforce the caching policy.
#[derive(Clone, Debug)]
pub struct Contents {
    data: Rc<Vec<u8>>,
}

impl Contents {
    /// Creates contents from a string.
    pub fn from_string(s: &str) -> Contents {
        Contents {
            data: Rc::new(s.as_bytes().to_vec()),
        }
    }

    /// Creates contents from (possibly non-utf8) bytes.
    pub fn from_bytes(bytes: Vec<u8>) -> Contents {
        Contents {
            data: Rc::new(bytes),
        }
    }

    /// The content bytes.
    pub fn data(&self) -> &[u8] {
        &self.data
    }

    /// The content as a string, with invalid UTF-8 replaced like Go does when
    /// converting bytes to runes.
    pub fn to_string_lossy(&self) -> String {
        String::from_utf8_lossy(&self.data).into_owned()
    }

    fn same_instance(&self, other: &Contents) -> bool {
        Rc::ptr_eq(&self.data, &other.data)
    }
}

/// Imports data from a path.
pub trait Importer {
    /// Fetches data from a given path.  It may be relative to the file where
    /// we do the import.  What "relative path" means depends on the importer.
    ///
    /// It is required that:
    /// a) for given (imported_from, imported_path) the same (contents,
    ///    found_at) are returned on subsequent calls.
    /// b) for given found_at, the contents are always the same.
    ///
    /// It is recommended that if there are multiple locations that need to be
    /// probed (e.g. relative + multiple library paths) then all results of all
    /// attempts will be cached separately, both nonexistence and contents of
    /// existing ones.  `FileImporter` may serve as an example.
    ///
    /// IMPORTANT: The passed `imported_from` might be empty.  It means that
    /// the import is coming from an ad-hoc snippet, e.g. code passed on the
    /// command line, read from stdin or passed as a snippet to execute.  An
    /// importer may have a "default" path to use in such case or it may only
    /// allow absolute imports from such "anonymous locations".
    ///
    /// Importing the same file multiple times must be a cheap operation and
    /// shouldn't involve copying the whole file - the same buffer should be
    /// returned.
    fn import(
        &self,
        imported_from: &str,
        imported_path: &str,
    ) -> Result<(Contents, String), String>;
}

/// A cache of imported data.
///
/// While the user-defined importer implementations are required to cache file
/// content, this cache is an additional layer of optimization that caches
/// values (i.e. the result of executing the file content).  It also verifies
/// that the content is the same for two identical `found_at` values.
pub struct ImportCache {
    found_at_verification: RefCell<HashMap<String, Contents>>,
    ast_cache: RefCell<HashMap<String, Result<ExprRef, StaticError>>>,
    code_cache: RefCell<HashMap<String, ThunkRef>>,
    importer: Box<dyn Importer>,
}

impl ImportCache {
    /// Creates an import cache using an importer.
    pub fn new(importer: Box<dyn Importer>) -> ImportCache {
        ImportCache {
            importer,
            found_at_verification: RefCell::new(HashMap::new()),
            ast_cache: RefCell::new(HashMap::new()),
            code_cache: RefCell::new(HashMap::new()),
        }
    }

    pub fn flush_value_cache(&self) {
        self.code_cache.borrow_mut().clear();
    }

    pub fn import_data(
        &self,
        imported_from: &str,
        imported_path: &str,
    ) -> Result<(Contents, String), String> {
        let (contents, found_at) = self.importer.import(imported_from, imported_path)?;
        let mut verification = self.found_at_verification.borrow_mut();
        match verification.get(&found_at) {
            Some(cached) => assert!(
                cached.same_instance(&contents),
                "importer problem: a different instance of contents returned when importing {} again",
                quote(&found_at)
            ),
            None => {
                verification.insert(found_at.clone(), contents.clone());
            }
        }
        Ok((contents, found_at))
    }

    pub fn import_ast(
        &self,
        imported_from: &str,
        imported_path: &str,
    ) -> Result<(ExprRef, String), Error> {
        let (contents, found_at) = self
            .import_data(imported_from, imported_path)
            .map_err(Error::Other)?;
        if let Some(entry) = self.ast_cache.borrow().get(&found_at) {
            return match entry {
                Ok(node) => Ok((node.clone(), found_at)),
                Err(err) => Err(Error::Static(err.clone())),
            };
        }
        let result = snippet_to_ast(&found_at, &found_at, &contents.to_string_lossy());
        self.ast_cache
            .borrow_mut()
            .insert(found_at.clone(), result.clone());
        match result {
            Ok(node) => Ok((node, found_at)),
            Err(err) => Err(Error::Static(err)),
        }
    }

    /// Imports a string, caches it and then returns it.
    pub fn import_string(
        &self,
        imported_from: &str,
        imported_path: &str,
        i: &Interpreter,
    ) -> EvalResult<Value> {
        let (data, _) = self
            .import_data(imported_from, imported_path)
            .map_err(|err| i.error(err))?;
        Ok(Value::str(&data.to_string_lossy()))
    }

    /// Imports an array of bytes, caches it and then returns it.
    pub fn import_binary(
        &self,
        imported_from: &str,
        imported_path: &str,
        i: &Interpreter,
    ) -> EvalResult<Value> {
        let (data, _) = self
            .import_data(imported_from, imported_path)
            .map_err(|err| i.error(err))?;
        let elements = data
            .data()
            .iter()
            .map(|byte| CachedThunk::ready(Value::number_from_int(*byte as i64)))
            .collect();
        Ok(Value::Array(ArrayValue::new(elements)))
    }

    /// Imports code from a path.
    pub fn import_code(
        &self,
        imported_from: &str,
        imported_path: &str,
        i: &mut Interpreter,
    ) -> EvalResult<Value> {
        let (node, found_at) = self
            .import_ast(imported_from, imported_path)
            .map_err(|err| i.error(err.to_string()))?;
        let cached = self.code_cache.borrow().get(&found_at).cloned();
        let thunk = match cached {
            Some(thunk) => thunk,
            None => {
                // File hasn't been parsed and analyzed before, update the
                // cache record.
                let env = make_initial_env(&found_at, i.base_std());
                let thunk = CachedThunk::new(env.shared(), node);
                self.code_cache.borrow_mut().insert(found_at, thunk.clone());
                thunk
            }
        };
        thunk.get_value(i)
    }
}

// Concrete importers
// -------------------------------------

struct FsCacheEntry {
    contents: Contents,
    exists: bool,
}

/// Imports data from the filesystem.
#[derive(Default)]
pub struct FileImporter {
    fs_cache: RefCell<HashMap<String, Rc<FsCacheEntry>>>,

    /// Extra paths to search for relative imports.
    ///
    /// Note this is not an isolation or restriction mechanism; absolute import
    /// paths or paths that traverse up the directory hierarchy are both
    /// allowed, so imports can access any file path regardless of the content
    /// of the library paths.
    jpaths: Vec<String>,
}

impl FileImporter {
    pub fn new(jpaths: Vec<String>) -> FileImporter {
        FileImporter {
            fs_cache: RefCell::new(HashMap::new()),
            jpaths,
        }
    }

    fn try_path(&self, dir: &str, imported_path: &str) -> Result<(bool, Contents, String), String> {
        let abs_path = if gopath::is_abs(imported_path) {
            imported_path.to_string()
        } else {
            gopath::join(&[dir, imported_path])
        };
        let cached = self.fs_cache.borrow().get(&abs_path).cloned();
        let entry = match cached {
            Some(entry) => entry,
            None => {
                let entry = match std::fs::read(&abs_path) {
                    Ok(content_bytes) => Rc::new(FsCacheEntry {
                        exists: true,
                        contents: Contents::from_bytes(content_bytes),
                    }),
                    Err(err) if err.kind() == std::io::ErrorKind::NotFound => {
                        Rc::new(FsCacheEntry {
                            exists: false,
                            contents: Contents::from_bytes(Vec::new()),
                        })
                    }
                    Err(err) => return Err(go_read_file_error(&abs_path, &err)),
                };
                self.fs_cache
                    .borrow_mut()
                    .insert(abs_path.clone(), entry.clone());
                entry
            }
        };
        Ok((entry.exists, entry.contents.clone(), abs_path))
    }
}

impl Importer for FileImporter {
    fn import(
        &self,
        imported_from: &str,
        imported_path: &str,
    ) -> Result<(Contents, String), String> {
        // We need to relativize the paths in the error formatter, so that the
        // stack traces don't have ugly absolute paths (less readable and messy
        // with golden tests).
        let (dir, _) = gopath::split(imported_from);
        let (mut found, mut content, mut found_here) = self.try_path(dir, imported_path)?;

        let mut i = self.jpaths.len();
        while !found && i > 0 {
            i -= 1;
            let (f, c, fh) = self.try_path(&self.jpaths[i], imported_path)?;
            found = f;
            content = c;
            found_here = fh;
        }

        if !found {
            return Err(format!(
                "couldn't open import {}: no match locally or in the Jsonnet library paths",
                quote(imported_path)
            ));
        }
        Ok((content, found_here))
    }
}

/// "Imports" data from an in-memory map.
pub struct MemoryImporter {
    pub data: HashMap<String, Contents>,
}

impl Importer for MemoryImporter {
    /// Fetches data from a map entry.  All paths are treated as absolute keys.
    fn import(
        &self,
        _imported_from: &str,
        imported_path: &str,
    ) -> Result<(Contents, String), String> {
        match self.data.get(imported_path) {
            Some(content) => Ok((content.clone(), imported_path.to_string())),
            None => Err(format!("import not available {}", imported_path)),
        }
    }
}

/// Formats a file reading error the way Go's `os.ReadFile` does.
fn go_read_file_error(path: &str, err: &std::io::Error) -> String {
    // Go's os.ReadFile opens the file and then reads it, so errors detected
    // when opening and when reading have different operation names.
    let op = match err.raw_os_error() {
        // EISDIR is only reported by the read call.
        Some(21) => "read",
        _ => "open",
    };
    format!("{} {}: {}", op, path, go_errno_message(err))
}

/// The message Go's `syscall.Errno` produces for an error.
fn go_errno_message(err: &std::io::Error) -> String {
    let message = match err.raw_os_error() {
        Some(1) => "operation not permitted",
        Some(2) => "no such file or directory",
        Some(5) => "input/output error",
        Some(12) => "cannot allocate memory",
        Some(13) => "permission denied",
        Some(20) => "not a directory",
        Some(21) => "is a directory",
        Some(24) => "too many open files",
        Some(36) => "file name too long",
        Some(40) => "too many levels of symbolic links",
        _ => return err.to_string(),
    };
    message.to_string()
}
