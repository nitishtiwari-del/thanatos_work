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

//! General testing utilities.
//!
//! Each integration test compiles this module separately, so not all of the
//! helpers are used by all of them.
#![allow(dead_code)]

/// The stack size used for evaluation, which has to accommodate deeply nested
/// programs.
const STACK_SIZE: usize = 1024 * 1024 * 1024;

/// Runs the given function on a thread with a large stack, propagating a
/// failure to the calling thread.
pub fn run_with_large_stack(f: impl FnOnce() + Send + 'static) {
    let child = std::thread::Builder::new()
        .stack_size(STACK_SIZE)
        .spawn(f)
        .expect("spawning the test thread");
    if let Err(payload) = child.join() {
        if let Some(message) = payload.downcast_ref::<String>() {
            panic!("{}", message);
        }
        if let Some(message) = payload.downcast_ref::<&str>() {
            panic!("{}", message);
        }
        panic!("the test thread panicked");
    }
}

/// Checks whether a result is the same as the golden content, producing a
/// readable report of the first differences if it is not.
pub fn compare_with_golden(result: &str, golden: &str) -> Option<String> {
    if result == golden {
        return None;
    }
    let mut report = String::new();
    let result_lines: Vec<&str> = result.split('\n').collect();
    let golden_lines: Vec<&str> = golden.split('\n').collect();
    let mut shown = 0;
    for i in 0..std::cmp::max(result_lines.len(), golden_lines.len()) {
        let actual = result_lines.get(i);
        let expected = golden_lines.get(i);
        if actual == expected {
            continue;
        }
        if shown == 10 {
            report.push_str("        ... (more differences follow)\n");
            break;
        }
        shown += 1;
        report.push_str(&format!(
            "  line {}:\n    expected: {}\n    actual:   {}\n",
            i + 1,
            quote_line(expected),
            quote_line(actual)
        ));
    }
    Some(report)
}

fn quote_line(line: Option<&&str>) -> String {
    match line {
        Some(line) => format!("{:?}", line),
        None => "<missing>".to_string(),
    }
}
