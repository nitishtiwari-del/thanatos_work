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

//! The formatter golden test suite: every program in `formatter/testdata` is
//! reformatted and the result compared with the golden file next to it.

mod util;

use jsonnet::formatter::{self, Options};
use util::{compare_with_golden, run_with_large_stack};

/// Formats a program, using the error message as the output if it fails, like
/// the golden files do.
fn format_or_error(name: &str, input: &str, options: Options) -> String {
    match formatter::format(name, input, options) {
        Ok(output) => output,
        Err(err) => err.to_string(),
    }
}

#[test]
fn formatter() {
    run_with_large_stack(|| {
        let mut tests = Vec::new();
        let entries =
            std::fs::read_dir("formatter/testdata").expect("reading the testdata directory");
        for entry in entries {
            let entry = entry.expect("reading a testdata entry");
            let input = entry.path().to_string_lossy().into_owned();
            // Skip escaped filenames.
            if input.contains('%') {
                continue;
            }
            let name = match input.strip_suffix(".jsonnet") {
                Some(name) => name.to_string(),
                None => continue,
            };
            // The golden files were produced with the formatter directory as
            // the working directory, and the name appears in error messages.
            let test_name = name
                .strip_prefix("formatter/")
                .expect("the test lives in the formatter directory")
                .to_string();
            tests.push((test_name, input, format!("{}.fmt.golden", name)));
        }
        tests.sort();
        assert!(!tests.is_empty(), "no test programs found");

        let mut failures = Vec::new();
        for (name, input_path, golden_path) in tests.iter() {
            let input = std::fs::read_to_string(input_path).expect("reading the input file");
            let output = format_or_error(name, &input, Options::default());
            let golden = std::fs::read_to_string(golden_path).expect("reading the golden file");
            if let Some(diff) = compare_with_golden(&output, &golden) {
                failures.push(format!(
                    "{}: golden file {} has diff:\n{}",
                    input_path, golden_path, diff
                ));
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

/// A regression test for the parentheses that are needed when an implicit plus
/// is made explicit, see
/// <https://github.com/google/go-jsonnet/issues/809#issuecomment-3897434856>.
///
/// The input evaluates to 9801, and so does the formatted output; without the
/// parentheses it would fail to evaluate.
#[test]
fn format_no_implicit_plus() {
    let tests = [
        (
            "implicit-plus-apply",
            "{ f(x):: x * x } { a: 1 }.f(99)\n",
            "({ f(x):: x * x } + { a: 1 }).f(99)\n",
        ),
        (
            "implicit-plus-index",
            "{ a: 1 } { b: 2 }.a\n",
            "({ a: 1 } + { b: 2 }).a\n",
        ),
        (
            "implicit-plus",
            "{ a: 1 } { b: 2 }\n",
            "{ a: 1 } + { b: 2 }\n",
        ),
        (
            "implicit-plus-three",
            "{ a: 1 } { b: 2 } { c: 3 }\n",
            "{ a: 1 } + { b: 2 } + { c: 3 }\n",
        ),
        (
            "implicit-plus-left",
            "{ a: 1 } + { b: 2 } { c: 3 }\n",
            "{ a: 1 } + ({ b: 2 } + { c: 3 })\n",
        ),
        (
            "implicit-plus-right",
            "{ a: 1 } { b: 2 } + { c: 3 }\n",
            "{ a: 1 } + { b: 2 } + { c: 3 }\n",
        ),
        (
            "implicit-plus-unary",
            "+ 42 { b: 2 }\n",
            "+(42 + { b: 2 })\n",
        ),
        (
            "implicit-plus-mul-right",
            "{ a: 1 } * { b: 2 } { c: 3 }\n",
            "{ a: 1 } * ({ b: 2 } + { c: 3 })\n",
        ),
        (
            "implicit-plus-mul-left",
            "{ a: 1 } { b: 2 } * { c: 3 }\n",
            "({ a: 1 } + { b: 2 }) * { c: 3 }\n",
        ),
    ];

    let options = Options {
        use_implicit_plus: false,
        ..Options::default()
    };

    for (name, input, golden) in tests {
        let output = format_or_error(name, input, options);
        if let Some(diff) = compare_with_golden(&output, golden) {
            panic!("golden output for {} has diff:\n{}", name, diff);
        }
    }
}
