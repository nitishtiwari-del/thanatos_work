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

//! The golden test suite: every program in `testdata` is evaluated and its
//! output (or error) is compared with the golden file next to it.

mod util;

use std::collections::BTreeMap;
use std::path::Path;
use std::rc::Rc;

use jsonnet::{ErrorFormatter, NativeFunction, Vm};
use util::{compare_with_golden, run_with_large_stack};

const STANDARD_EXT_VARS: &[(&str, &str)] = &[("stringVar", "2 + 2")];

const STANDARD_EXT_CODE: &[(&str, &str)] = &[
    ("codeVar", "3 + 3"),
    ("errorVar", "error 'xxx'"),
    ("staticErrorVar", ")"),
    ("UndeclaredX", "x"),
    (
        "selfRecursiveVar",
        r#"[42, std.extVar("selfRecursiveVar")[0] + 1]"#,
    ),
    (
        "mutuallyRecursiveVar1",
        r#"[42, std.extVar("mutuallyRecursiveVar2")[0] + 1]"#,
    ),
    (
        "mutuallyRecursiveVar2",
        r#"[42, std.extVar("mutuallyRecursiveVar1")[0] + 1]"#,
    ),
];

/// The tests that are evaluated with external variables.
const TESTS_WITH_EXT_VARS: &[&str] = &[
    "testdata/extvar_code",
    "testdata/extvar_error",
    "testdata/extvar_hermetic",
    "testdata/extvar_mutually_recursive",
    "testdata/extvar_self_recursive",
    "testdata/extvar_static_error",
    "testdata/extvar_string",
];

fn json_to_string() -> NativeFunction {
    NativeFunction {
        name: "jsonToString".to_string(),
        params: vec![Rc::from("x")],
        func: Box::new(|args| {
            serde_json::to_string(&args[0])
                .map(serde_json::Value::String)
                .map_err(|err| err.to_string())
        }),
    }
}

fn native_error() -> NativeFunction {
    NativeFunction {
        name: "nativeError".to_string(),
        params: Vec::new(),
        func: Box::new(|_| Err("native function error".to_string())),
    }
}

fn native_panic() -> NativeFunction {
    NativeFunction {
        name: "nativePanic".to_string(),
        params: Vec::new(),
        func: Box::new(|_| panic!("native function panic")),
    }
}

/// The way a program is evaluated, which is derived from the golden file.
enum EvalKind {
    Regular,
    Multi,
}

struct TestCase {
    name: String,
    input: String,
    golden: String,
}

/// The result of evaluating a single test program.
enum Outcome {
    Single(String),
    Multi(BTreeMap<String, String>),
}

fn run_jsonnet(test: &TestCase, kind: &EvalKind) -> Outcome {
    let mut vm = Vm::new();
    vm.error_formatter = ErrorFormatter {
        pretty: true,
        max_stack_trace_size: 9,
    };

    vm.string_output = test.golden.ends_with("_string_output.golden");
    vm.output_newline = !test.golden.contains("_no_newline");
    if TESTS_WITH_EXT_VARS.contains(&test.name.as_str()) {
        for (name, value) in STANDARD_EXT_VARS {
            vm.ext_var(name, value);
        }
        for (name, value) in STANDARD_EXT_CODE {
            vm.ext_code(name, value);
        }
    }

    vm.native_function(json_to_string());
    vm.native_function(native_error());
    vm.native_function(native_panic());

    let input = std::fs::read_to_string(&test.input).expect("reading the input file");

    match kind {
        EvalKind::Regular => match vm.evaluate_snippet(&test.name, &input) {
            Ok(output) => Outcome::Single(output),
            Err(err) => Outcome::Single(format!("{}\n", err)),
        },
        EvalKind::Multi => match vm.evaluate_snippet_multi(&test.name, &input) {
            Ok(output) => Outcome::Multi(output),
            // Since we use the golden file being a directory to determine if
            // we should run in multi-file mode, we put the error into an
            // "error" file instead.
            Err(err) => {
                let mut output = BTreeMap::new();
                output.insert("error".to_string(), format!("{}\n", err));
                Outcome::Multi(output)
            }
        },
    }
}

fn compare_multifile_golden(path: &str, output: &BTreeMap<String, String>) -> Vec<String> {
    let mut errors = Vec::new();
    let mut golden_content = BTreeMap::new();
    let entries = std::fs::read_dir(path).expect("reading the golden directory");
    for entry in entries {
        let entry = entry.expect("reading a golden directory entry");
        let name = entry.file_name().to_string_lossy().into_owned();
        let golden = std::fs::read_to_string(entry.path()).expect("reading a golden file");
        if !output.contains_key(&name) {
            errors.push(format!("jsonnet did not output expected file {}", name));
            continue;
        }
        golden_content.insert(name, golden);
    }
    for (name, content) in output.iter() {
        match golden_content.get(name) {
            None => errors.push(format!(
                "jsonnet outputted file {} which does not exist in goldens",
                name
            )),
            Some(golden) => {
                if let Some(diff) = compare_with_golden(content, golden) {
                    errors.push(format!("golden file {} has diff:\n{}", name, diff));
                }
            }
        }
    }
    errors
}

fn run_test(test: &TestCase) -> Vec<String> {
    let kind = if Path::new(&test.golden).is_dir() {
        EvalKind::Multi
    } else {
        EvalKind::Regular
    };

    match run_jsonnet(test, &kind) {
        Outcome::Single(output) => {
            let golden = match std::fs::read_to_string(&test.golden) {
                Ok(golden) => golden,
                Err(err) => {
                    return vec![format!("reading file {}: {}", test.golden, err)];
                }
            };
            match compare_with_golden(&output, &golden) {
                Some(diff) => vec![format!("golden file {} has diff:\n{}", test.golden, diff)],
                None => Vec::new(),
            }
        }
        Outcome::Multi(output) => compare_multifile_golden(&test.golden, &output),
    }
}

fn collect_tests() -> Vec<TestCase> {
    let mut tests = Vec::new();
    let entries = std::fs::read_dir("testdata").expect("reading the testdata directory");
    for entry in entries {
        let entry = entry.expect("reading a testdata entry");
        let path = entry.path().to_string_lossy().into_owned();
        let name = match path.strip_suffix(".jsonnet") {
            Some(name) => name.to_string(),
            None => continue,
        };
        tests.push(TestCase {
            golden: format!("{}.golden", name),
            name,
            input: path,
        });
    }
    tests.sort_by(|a, b| a.name.cmp(&b.name));
    tests
}

#[test]
fn eval() {
    run_with_large_stack(|| {
        let tests = collect_tests();
        assert!(!tests.is_empty(), "no test programs found");
        let mut failures = Vec::new();
        for test in tests.iter() {
            for err in run_test(test) {
                failures.push(format!("{}: {}", test.input, err));
            }
        }
        if !failures.is_empty() {
            panic!(
                "{} failure(s) out of {} programs:\n\n{}",
                failures.len(),
                tests.len(),
                failures.join("\n")
            );
        }
    });
}
