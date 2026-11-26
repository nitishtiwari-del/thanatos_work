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

//! Tests of the library API.

mod util;

use std::collections::HashMap;
use std::rc::Rc;

use jsonnet::{Contents, FileImporter, MemoryImporter, NativeFunction, Vm};
use util::run_with_large_stack;

#[test]
fn evaluates_a_snippet() {
    run_with_large_stack(|| {
        let vm = Vm::new();
        let json = vm
            .evaluate_anonymous_snippet("example.jsonnet", "{ x: 1 + 1 }")
            .expect("evaluation succeeds");
        assert_eq!(json, "{\n   \"x\": 2\n}\n");
    });
}

#[test]
fn reports_a_static_error_with_its_location() {
    run_with_large_stack(|| {
        let vm = Vm::new();
        let err = vm
            .evaluate_anonymous_snippet("example.jsonnet", "{ x: }")
            .expect_err("evaluation fails");
        assert_eq!(
            err,
            "example.jsonnet:1:6-7 Unexpected: \"}\" while parsing terminal\n\n{ x: }\n\n"
        );
    });
}

#[test]
fn binds_external_variables_and_code() {
    run_with_large_stack(|| {
        let mut vm = Vm::new();
        vm.ext_var("name", "Alice");
        vm.ext_code("numbers", "[1, 2]");
        let json = vm
            .evaluate_anonymous_snippet(
                "example.jsonnet",
                "[std.extVar('name'), std.extVar('numbers')]",
            )
            .expect("evaluation succeeds");
        assert_eq!(json, "[\n   \"Alice\",\n   [\n      1,\n      2\n   ]\n]\n");

        // Resetting the external variables makes them undefined again.
        vm.ext_reset();
        let err = vm
            .evaluate_anonymous_snippet("example.jsonnet", "std.extVar('name')")
            .expect_err("evaluation fails");
        assert!(
            err.starts_with("RUNTIME ERROR: Undefined external variable: name"),
            "unexpected error: {}",
            err
        );
    });
}

#[test]
fn binds_top_level_arguments() {
    run_with_large_stack(|| {
        let mut vm = Vm::new();
        vm.tla_var("who", "world");
        vm.tla_code("times", "2");
        let json = vm
            .evaluate_anonymous_snippet(
                "example.jsonnet",
                "function(who, times) std.repeat(who, times)",
            )
            .expect("evaluation succeeds");
        assert_eq!(json, "\"worldworld\"\n");
    });
}

#[test]
fn calls_native_functions() {
    run_with_large_stack(|| {
        let mut vm = Vm::new();
        vm.native_function(NativeFunction {
            name: "concat".to_string(),
            params: vec![Rc::from("a"), Rc::from("b")],
            func: Box::new(|args| {
                let a = args[0].as_str().unwrap_or_default();
                let b = args[1].as_str().unwrap_or_default();
                Ok(serde_json::Value::String(format!("{}{}", a, b)))
            }),
        });
        let json = vm
            .evaluate_anonymous_snippet("example.jsonnet", "std.native('concat')('a', 'b')")
            .expect("evaluation succeeds");
        assert_eq!(json, "\"ab\"\n");
    });
}

#[test]
fn imports_from_memory() {
    run_with_large_stack(|| {
        let mut data = HashMap::new();
        data.insert(
            "lib.jsonnet".to_string(),
            Contents::from_string("{ x: 42 }"),
        );
        let mut vm = Vm::new();
        vm.importer(Box::new(MemoryImporter { data }));
        let json = vm
            .evaluate_anonymous_snippet("example.jsonnet", "(import 'lib.jsonnet').x")
            .expect("evaluation succeeds");
        assert_eq!(json, "42\n");
    });
}

#[test]
fn imports_from_library_paths() {
    run_with_large_stack(|| {
        let mut vm = Vm::new();
        vm.importer(Box::new(FileImporter::new(vec!["testdata".to_string()])));
        let json = vm
            .evaluate_anonymous_snippet("example.jsonnet", "import 'true.jsonnet'")
            .expect("evaluation succeeds");
        assert_eq!(json, "true\n");
    });
}

#[test]
fn evaluates_a_file() {
    run_with_large_stack(|| {
        let vm = Vm::new();
        let json = vm
            .evaluate_file("testdata/true.jsonnet")
            .expect("evaluation succeeds");
        assert_eq!(json, "true\n");
    });
}

/// A regression test for <https://github.com/google/go-jsonnet/issues/822>:
/// evaluating the same erroneous file twice in the same VM has to give the
/// same error both times.
#[test]
fn reports_a_cached_error_twice() {
    run_with_large_stack(|| {
        let vm = Vm::new();
        let first = vm
            .evaluate_file("testdata/syntax_error.jsonnet")
            .expect_err("evaluation fails");
        let second = vm
            .evaluate_file("testdata/syntax_error.jsonnet")
            .expect_err("evaluation fails");
        assert_eq!(first, second);
    });
}

#[test]
fn evaluates_to_multiple_files_and_to_a_stream() {
    run_with_large_stack(|| {
        let vm = Vm::new();
        let files = vm
            .evaluate_anonymous_snippet_multi("example.jsonnet", "{ 'a.json': { x: 1 } }")
            .expect("evaluation succeeds");
        assert_eq!(files.len(), 1);
        assert_eq!(files["a.json"], "{\n   \"x\": 1\n}\n");

        let docs = vm
            .evaluate_anonymous_snippet_stream("example.jsonnet", "[1, 2]")
            .expect("evaluation succeeds");
        assert_eq!(docs, vec!["1\n".to_string(), "2\n".to_string()]);
    });
}

#[test]
fn manifests_a_string_directly() {
    run_with_large_stack(|| {
        let mut vm = Vm::new();
        vm.string_output = true;
        vm.output_newline = false;
        let output = vm
            .evaluate_anonymous_snippet("example.jsonnet", "'no quotes'")
            .expect("evaluation succeeds");
        assert_eq!(output, "no quotes");
    });
}
