// Copyright (c) 2009-2015, Kevin Decker <kpdecker@gmail.com>
// All rights reserved. BSD-3-Clause; see ./LICENSE.
//
//! Tests for the `jsdiff` command: the request protocol, its operations, and its
//! error responses.

use std::io::Write;
use std::process::{Command, Stdio};

const BINARY: &str = env!("CARGO_BIN_EXE_jsdiff");

/// Runs the command with the given standard input and any arguments, and returns
/// (status, stdout, stderr).
fn run(input: &str, args: &[&str]) -> (Option<i32>, String, String) {
    let mut child = Command::new(BINARY)
        .args(args)
        .stdin(Stdio::piped())
        .stdout(Stdio::piped())
        .stderr(Stdio::piped())
        .spawn()
        .expect("the jsdiff command should start");
    child
        .stdin
        .as_mut()
        .unwrap()
        .write_all(input.as_bytes())
        .expect("the command should read its input");
    let output = child.wait_with_output().expect("the command should finish");
    (
        output.status.code(),
        String::from_utf8_lossy(&output.stdout).into_owned(),
        String::from_utf8_lossy(&output.stderr).into_owned(),
    )
}

/// One request line, and the one response line it must produce.
fn request(line: &str, expected: &str) {
    let (status, stdout, stderr) = run(&format!("{line}\n"), &[]);
    assert_eq!(status, Some(0), "the exit status of {line}");
    assert_eq!(stdout, format!("{expected}\n"), "the stdout of {line}");
    assert!(stderr.is_empty(), "the stderr of {line}");
}

/// One request line that must fail: the response line and the exit status 1.
fn failing_request(line: &str, expected: &str) {
    let (status, stdout, stderr) = run(&format!("{line}\n"), &[]);
    assert_eq!(status, Some(1), "the exit status of {line}");
    assert_eq!(stdout, format!("{expected}\n"), "the stdout of {line}");
    assert!(stderr.is_empty(), "the stderr of {line}");
}

#[test]
fn usage_on_arguments() {
    let (status, stdout, stderr) = run("", &["--help"]);
    assert_eq!(status, Some(2));
    assert!(stdout.is_empty());
    assert!(stderr.starts_with("usage: jsdiff < requests.jsonl\n"));
    assert!(
        stderr.contains("diffChars, diffWords, diffWordsWithSpace, diffLines, diffTrimmedLines")
    );
    assert!(stderr.contains("formatPatch, parsePatch, applyPatch, applyPatches, reversePatch."));
    assert!(stderr.ends_with('\n'));
}

#[test]
fn empty_input() {
    let (status, stdout, stderr) = run("", &[]);
    assert_eq!(status, Some(0));
    assert_eq!(stdout, "");
    assert!(stderr.is_empty());
}

#[test]
fn empty_lines_are_skipped() {
    // Empty lines produce no response; the responses keep the order of the
    // requests.
    let (status, stdout, stderr) = run(
        "\n{\"op\":\"diffChars\",\"old\":\"a\",\"new\":\"b\"}\n\n{\"op\":\"diffChars\",\"old\":\"a\",\"new\":\"a\"}\n\n",
        &[],
    );
    assert_eq!(status, Some(0));
    assert_eq!(
        stdout,
        "{\"changes\":[{\"count\":1,\"added\":false,\"removed\":true,\"value\":\"a\"},{\"count\":1,\"added\":true,\"removed\":false,\"value\":\"b\"}]}\n\
         {\"changes\":[{\"count\":1,\"added\":false,\"removed\":false,\"value\":\"a\"}]}\n"
    );
    assert!(stderr.is_empty());
}

#[test]
fn a_failing_request_sets_the_exit_status_but_keeps_going() {
    let (status, stdout, _stderr) = run(
        "{\"op\":\"diffChars\",\"old\":1,\"new\":\"b\"}\n{\"op\":\"diffChars\",\"old\":\"a\",\"new\":\"b\"}\n",
        &[],
    );
    assert_eq!(status, Some(1));
    assert_eq!(
        stdout,
        "{\"error\":{\"name\":\"RequestError\",\"message\":\"old must be a string\"}}\n\
         {\"changes\":[{\"count\":1,\"added\":false,\"removed\":true,\"value\":\"a\"},{\"count\":1,\"added\":true,\"removed\":false,\"value\":\"b\"}]}\n"
    );
}

#[test]
fn a_line_that_is_not_json() {
    failing_request(
        "not json",
        "{\"error\":{\"name\":\"SyntaxError\",\"message\":\"Unexpected token 'o', \\\"not json\\\" is not valid JSON\"}}",
    );
    failing_request(
        "[1,]",
        "{\"error\":{\"name\":\"SyntaxError\",\"message\":\"Unexpected token ']', \\\"[1,]\\\" is not valid JSON\"}}",
    );
    failing_request("\"unclosed", "{\"error\":{\"name\":\"SyntaxError\",\"message\":\"Unterminated string in JSON at position 9 (line 1 column 10)\"}}");
    failing_request("{'op':'diffChars'}", "{\"error\":{\"name\":\"SyntaxError\",\"message\":\"Expected property name or '}' in JSON at position 1 (line 1 column 2)\"}}");
}

#[test]
fn a_request_that_is_not_an_object() {
    failing_request(
        "123",
        "{\"error\":{\"name\":\"RequestError\",\"message\":\"a request must be a JSON object\"}}",
    );
    failing_request(
        "\"diffChars\"",
        "{\"error\":{\"name\":\"RequestError\",\"message\":\"a request must be a JSON object\"}}",
    );
    failing_request(
        "null",
        "{\"error\":{\"name\":\"RequestError\",\"message\":\"a request must be a JSON object\"}}",
    );
}

#[test]
fn an_unknown_operation() {
    failing_request(
        "{\"op\":\"nope\"}",
        "{\"error\":{\"name\":\"RequestError\",\"message\":\"unknown op: \\\"nope\\\"\"}}",
    );
    failing_request(
        "{\"op\":123}",
        "{\"error\":{\"name\":\"RequestError\",\"message\":\"unknown op: 123\"}}",
    );
    failing_request(
        "{}",
        "{\"error\":{\"name\":\"RequestError\",\"message\":\"unknown op: undefined\"}}",
    );
}

#[test]
fn a_member_that_is_not_a_string() {
    failing_request(
        "{\"op\":\"diffChars\",\"old\":null,\"new\":\"b\"}",
        "{\"error\":{\"name\":\"RequestError\",\"message\":\"old must be a string\"}}",
    );
    failing_request(
        "{\"op\":\"diffChars\",\"old\":\"a\",\"new\":[\"b\"]}",
        "{\"error\":{\"name\":\"RequestError\",\"message\":\"new must be a string\"}}",
    );
    failing_request(
        "{\"op\":\"diffArrays\",\"old\":\"a\",\"new\":\"b\"}",
        "{\"error\":{\"name\":\"RequestError\",\"message\":\"old must be an array\"}}",
    );
}

#[test]
fn options_must_be_an_object() {
    failing_request(
        "{\"op\":\"diffChars\",\"old\":\"a\",\"new\":\"b\",\"options\":[]}",
        "{\"error\":{\"name\":\"RequestError\",\"message\":\"options must be an object\"}}",
    );
    failing_request(
        "{\"op\":\"diffChars\",\"old\":\"a\",\"new\":\"b\",\"options\":null}",
        "{\"error\":{\"name\":\"RequestError\",\"message\":\"options must be an object\"}}",
    );
    // The members the command drops are not passed to the library; the others
    // keep their values, whatever they are.
    request(
        "{\"op\":\"diffChars\",\"old\":\"a\",\"new\":\"b\",\"options\":{\"callback\":1,\"timeout\":2,\"intlSegmenter\":3,\"comparator\":4,\"compareLine\":5,\"stringifyReplacer\":6,\"maxEditLength\":1}}",
        "{\"changes\":null}",
    );
}

#[test]
fn the_diff_operations() {
    request(
        "{\"op\":\"diffChars\",\"old\":\"Old Value.\",\"new\":\"New ValueMoreData.\"}",
        "{\"changes\":[{\"count\":3,\"added\":false,\"removed\":true,\"value\":\"Old\"},{\"count\":3,\"added\":true,\"removed\":false,\"value\":\"New\"},{\"count\":6,\"added\":false,\"removed\":false,\"value\":\" Value\"},{\"count\":8,\"added\":true,\"removed\":false,\"value\":\"MoreData\"},{\"count\":1,\"added\":false,\"removed\":false,\"value\":\".\"}]}",
    );
    request("{\"op\":\"diffWords\",\"old\":\"New Value\",\"new\":\"New ValueMoreData\"}", "{\"changes\":[{\"count\":1,\"added\":false,\"removed\":false,\"value\":\"New \"},{\"count\":1,\"added\":false,\"removed\":true,\"value\":\"Value\"},{\"count\":1,\"added\":true,\"removed\":false,\"value\":\"ValueMoreData\"}]}");
    request("{\"op\":\"diffWordsWithSpace\",\"old\":\"New Value\",\"new\":\"New  ValueMoreData\"}", "{\"changes\":[{\"count\":1,\"added\":false,\"removed\":false,\"value\":\"New\"},{\"count\":2,\"added\":false,\"removed\":true,\"value\":\" Value\"},{\"count\":2,\"added\":true,\"removed\":false,\"value\":\"  ValueMoreData\"}]}");
    request(
        "{\"op\":\"diffLines\",\"old\":\"line\\nold value\\nline\",\"new\":\"line\\nnew value\\nline\"}",
        "{\"changes\":[{\"count\":1,\"added\":false,\"removed\":false,\"value\":\"line\\n\"},{\"count\":1,\"added\":false,\"removed\":true,\"value\":\"old value\\n\"},{\"count\":1,\"added\":true,\"removed\":false,\"value\":\"new value\\n\"},{\"count\":1,\"added\":false,\"removed\":false,\"value\":\"line\"}]}",
    );
    request(
        "{\"op\":\"diffTrimmedLines\",\"old\":\"line\\nvalue \\nline\",\"new\":\"line\\nvalue\\nline\"}",
        "{\"changes\":[{\"count\":3,\"added\":false,\"removed\":false,\"value\":\"line\\nvalue\\nline\"}]}",
    );
    request(
        "{\"op\":\"diffSentences\",\"old\":\"New Value.\",\"new\":\"New ValueMoreData.\"}",
        "{\"changes\":[{\"count\":1,\"added\":false,\"removed\":true,\"value\":\"New Value.\"},{\"count\":1,\"added\":true,\"removed\":false,\"value\":\"New ValueMoreData.\"}]}",
    );
    request("{\"op\":\"diffCss\",\"old\":\".main{margin:10px}\",\"new\":\".main{margin:20px}\"}", "{\"changes\":[{\"count\":4,\"added\":false,\"removed\":false,\"value\":\".main{margin:\"},{\"count\":1,\"added\":false,\"removed\":true,\"value\":\"10px\"},{\"count\":1,\"added\":true,\"removed\":false,\"value\":\"20px\"},{\"count\":1,\"added\":false,\"removed\":false,\"value\":\"}\"}]}");
    request(
        "{\"op\":\"diffJson\",\"old\":{\"a\":1},\"new\":{\"a\":2}}",
        "{\"changes\":[{\"count\":1,\"added\":false,\"removed\":false,\"value\":\"{\\n\"},{\"count\":1,\"added\":false,\"removed\":true,\"value\":\"  \\\"a\\\": 1\\n\"},{\"count\":1,\"added\":true,\"removed\":false,\"value\":\"  \\\"a\\\": 2\\n\"},{\"count\":1,\"added\":false,\"removed\":false,\"value\":\"}\"}]}",
    );
    request(
        "{\"op\":\"diffArrays\",\"old\":[1,2,3],\"new\":[1,2,4]}",
        "{\"changes\":[{\"count\":2,\"added\":false,\"removed\":false,\"value\":[1,2]},{\"count\":1,\"added\":false,\"removed\":true,\"value\":[3]},{\"count\":1,\"added\":true,\"removed\":false,\"value\":[4]}]}",
    );
}

#[test]
fn the_json_diff_accepts_any_json_values() {
    request("{\"op\":\"diffJson\",\"old\":\"a\\nb\",\"new\":\"a\\nc\"}", "{\"changes\":[{\"count\":1,\"added\":false,\"removed\":false,\"value\":\"a\\n\"},{\"count\":1,\"added\":false,\"removed\":true,\"value\":\"b\"},{\"count\":1,\"added\":true,\"removed\":false,\"value\":\"c\"}]}");
    request(
        "{\"op\":\"diffJson\",\"old\":null,\"new\":null}",
        "{\"changes\":[{\"count\":1,\"added\":false,\"removed\":false,\"value\":\"null\"}]}",
    );
}

#[test]
fn canonicalize_sorts_object_keys() {
    request(
        "{\"op\":\"canonicalize\",\"value\":{\"b\":1,\"a\":[1,{\"z\":1,\"y\":2}]}}",
        "{\"value\":{\"a\":[1,{\"y\":2,\"z\":1}],\"b\":1}}",
    );
    // Array-index keys come first, in ascending order.
    request(
        "{\"op\":\"canonicalize\",\"value\":{\"2\":1,\"10\":2,\"b\":3,\"1\":4}}",
        "{\"value\":{\"1\":4,\"2\":1,\"10\":2,\"b\":3}}",
    );
}

#[test]
fn the_formats() {
    request(
        "{\"op\":\"diffChars\",\"old\":\"New Value  \",\"new\":\"New  ValueMoreData \",\"format\":\"dmp\"}",
        "{\"changes\":[[0,\"New \"],[1,\" \"],[0,\"Value\"],[1,\"MoreData\"],[0,\" \"],[-1,\" \"]]}",
    );
    request(
        "{\"op\":\"diffChars\",\"old\":\"Old Value.\",\"new\":\"New ValueMoreData.\",\"format\":\"xml\"}",
        "{\"changes\":\"<del>Old</del><ins>New</ins> Value<ins>MoreData</ins>.\"}",
    );
    // An unknown format is an error.
    failing_request(
        "{\"op\":\"diffChars\",\"old\":\"a\",\"new\":\"b\",\"format\":\"nope\"}",
        "{\"error\":{\"name\":\"RequestError\",\"message\":\"unknown format: \\\"nope\\\"\"}}",
    );
    failing_request(
        "{\"op\":\"diffChars\",\"old\":\"a\",\"new\":\"b\",\"format\":1}",
        "{\"error\":{\"name\":\"RequestError\",\"message\":\"unknown format: 1\"}}",
    );
}

#[test]
fn max_edit_length_abandons_the_diff() {
    request(
        "{\"op\":\"diffChars\",\"old\":\"abc\",\"new\":\"abd\",\"options\":{\"maxEditLength\":0}}",
        "{\"changes\":null}",
    );
    request(
        "{\"op\":\"diffChars\",\"old\":\"abc\",\"new\":\"abc\",\"options\":{\"maxEditLength\":0}}",
        "{\"changes\":[{\"count\":3,\"added\":false,\"removed\":false,\"value\":\"abc\"}]}",
    );
    // The option value is converted as JavaScript converts it.
    request(
        "{\"op\":\"diffChars\",\"old\":\"abc\",\"new\":\"abd\",\"options\":{\"maxEditLength\":\"1\"}}",
        "{\"changes\":null}",
    );
    request(
        "{\"op\":\"diffChars\",\"old\":\"abc\",\"new\":\"abd\",\"options\":{\"maxEditLength\":null}}",
        "{\"changes\":[{\"count\":2,\"added\":false,\"removed\":false,\"value\":\"ab\"},{\"count\":1,\"added\":false,\"removed\":true,\"value\":\"c\"},{\"count\":1,\"added\":true,\"removed\":false,\"value\":\"d\"}]}",
    );
}

#[test]
fn the_patch_creation_operations() {
    request("{\"op\":\"structuredPatch\",\"oldFileName\":\"f\",\"newFileName\":\"f\",\"old\":\"a\\n\",\"new\":\"b\\n\"}", "{\"patch\":{\"oldFileName\":\"f\",\"newFileName\":\"f\",\"hunks\":[{\"oldStart\":1,\"oldLines\":1,\"newStart\":1,\"newLines\":1,\"lines\":[\"-a\",\"+b\"]}]}}");
    // A patch with no changes is undefined, which the response gives as null.
    request(
        "{\"op\":\"structuredPatch\",\"old\":\"a\\n\",\"new\":\"a\\n\"}",
        "{\"patch\":{\"hunks\":[]}}",
    );
    request("{\"op\":\"createTwoFilesPatch\",\"oldFileName\":\"old\",\"newFileName\":\"new\",\"old\":\"a\\n\",\"new\":\"b\\n\",\"oldHeader\":null,\"newHeader\":null}", "{\"patch\":\"===================================================================\\n--- old\\n+++ new\\n@@ -1,1 +1,1 @@\\n-a\\n+b\\n\"}");
    request("{\"op\":\"createPatch\",\"fileName\":\"test\",\"old\":\"line2\\nline3\\nline5\\n\",\"new\":\"line2\\nline3\\nline4\\nline5\\n\",\"oldHeader\":\"header1\",\"newHeader\":\"header2\"}", "{\"patch\":\"Index: test\\n===================================================================\\n--- test\\theader1\\n+++ test\\theader2\\n@@ -1,3 +1,4 @@\\n line2\\n line3\\n+line4\\n line5\\n\"}");
    // The context option.
    request(
        "{\"op\":\"createPatch\",\"fileName\":\"f\",\"old\":\"1\\n2\\n3\\n4\\n5\\n\",\"new\":\"1\\n2\\n3x\\n4\\n5\\n\",\"options\":{\"context\":0}}",
        "{\"patch\":\"Index: f\\n===================================================================\\n--- f\\n+++ f\\n@@ -3,1 +3,1 @@\\n-3\\n+3x\\n\"}",
    );
    request("{\"op\":\"createPatch\",\"fileName\":\"f\",\"old\":\"1\\n2\\n3\\n4\\n5\\n\",\"new\":\"1\\n2\\n3x\\n4\\n5\\n\",\"options\":{\"context\":null}}", "{\"patch\":\"Index: f\\n===================================================================\\n--- f\\n+++ f\\n@@ -3,1 +3,1 @@\\n-3\\n+3x\\n\"}");
}

#[test]
fn the_patch_operations() {
    request(
        "{\"op\":\"formatPatch\",\"patch\":{\"hunks\":[{\"oldStart\":1,\"oldLines\":1,\"newStart\":1,\"newLines\":1,\"lines\":[\"-a\",\"+b\"]}]},\"headerOptions\":\"FILE_HEADERS_ONLY\"}",
        "{\"patch\":\"@@ -1,1 +1,1 @@\\n-a\\n+b\\n\"}",
    );
    failing_request(
        "{\"op\":\"formatPatch\",\"patch\":{\"hunks\":[]},\"headerOptions\":1}",
        "{\"error\":{\"name\":\"RequestError\",\"message\":\"headerOptions must be an object or a constant name\"}}",
    );
    failing_request(
        "{\"op\":\"formatPatch\",\"patch\":{\"hunks\":\"x\"}}",
        "{\"error\":{\"name\":\"RequestError\",\"message\":\"invalid patch: hunks must be an array\"}}",
    );
    failing_request(
        "{\"op\":\"formatPatch\",\"patch\":{\"hunks\":[],\"isGit\":\"yes\"}}",
        "{\"error\":{\"name\":\"RequestError\",\"message\":\"invalid patch: isGit must be a boolean\"}}",
    );
    failing_request(
        "{\"op\":\"formatPatch\",\"patch\":{\"hunks\":[],\"nope\":1}}",
        "{\"error\":{\"name\":\"RequestError\",\"message\":\"invalid patch: unknown member \\\"nope\\\"\"}}",
    );
    failing_request(
        "{\"op\":\"formatPatch\",\"patch\":{\"hunks\":[{\"oldStart\":1.5,\"oldLines\":1,\"newStart\":1,\"newLines\":1,\"lines\":[]}]}}",
        "{\"error\":{\"name\":\"RequestError\",\"message\":\"invalid patch: hunk 0 oldStart must be an integer\"}}",
    );
    failing_request(
        "{\"op\":\"formatPatch\",\"patch\":{\"hunks\":[{\"oldStart\":1,\"oldLines\":1,\"newStart\":1,\"newLines\":1,\"lines\":[1]}]}}",
        "{\"error\":{\"name\":\"RequestError\",\"message\":\"invalid patch: hunk 0 lines must be an array of strings\"}}",
    );
    failing_request(
        "{\"op\":\"formatPatch\",\"patch\":{\"hunks\":[{\"oldStart\":1,\"oldLines\":1,\"newStart\":1,\"newLines\":1,\"lines\":[],\"extra\":1}]}}",
        "{\"error\":{\"name\":\"RequestError\",\"message\":\"invalid patch: hunk 0 has unknown member \\\"extra\\\"\"}}",
    );

    request(
        "{\"op\":\"parsePatch\",\"patch\":\"@@ -1,3 +1,4 @@\\n line2\\n line3\\n+line4\\n line5\\n\"}",
        "{\"patches\":[{\"hunks\":[{\"oldStart\":1,\"oldLines\":3,\"newStart\":1,\"newLines\":4,\"lines\":[\" line2\",\" line3\",\"+line4\",\" line5\"]}]}]}",
    );
    failing_request(
        "{\"op\":\"parsePatch\",\"patch\":1}",
        "{\"error\":{\"name\":\"RequestError\",\"message\":\"patch must be a string\"}}",
    );

    request(
        "{\"op\":\"applyPatch\",\"source\":\"line2\\nline3\\nline5\\n\",\"patch\":\"@@ -1,3 +1,4 @@\\n line2\\n line3\\n+line4\\n line5\\n\"}",
        "{\"result\":\"line2\\nline3\\nline4\\nline5\\n\"}",
    );
    request(
        "{\"op\":\"applyPatch\",\"source\":\"line2\\nline2\\nline5\\n\",\"patch\":\"@@ -1,3 +1,4 @@\\n line2\\n line3\\n+line4\\n line5\\n\"}",
        "{\"result\":false}",
    );
    // The patch may also be given as a structured patch.
    request(
        "{\"op\":\"applyPatch\",\"source\":\"a\\n\",\"patch\":{\"hunks\":[{\"oldStart\":1,\"oldLines\":1,\"newStart\":1,\"newLines\":1,\"lines\":[\"-a\",\"+b\"]}]}}",
        "{\"result\":\"b\\n\"}",
    );
    failing_request("{\"op\":\"applyPatch\",\"source\":\"a\\n\",\"patch\":{\"hunks\":[{\"oldStart\":1,\"oldLines\":1,\"newStart\":1,\"newLines\":1,\"lines\":[\"-a\",\"+b\"]}]},{\"hunks\":[]}}]}", "{\"error\":{\"name\":\"SyntaxError\",\"message\":\"Expected double-quoted property name in JSON at position 128 (line 1 column 129)\"}}");

    request("{\"op\":\"reversePatch\",\"patch\":\"--- f\\n+++ f\\n@@ -1 +1 @@\\n-a\\n+b\\n\"}", "{\"patch\":[{\"hunks\":[{\"oldLines\":1,\"oldStart\":1,\"newLines\":1,\"newStart\":1,\"lines\":[\"+a\",\"-b\"]}],\"oldFileName\":\"f\",\"oldHeader\":\"\",\"newFileName\":\"f\",\"newHeader\":\"\"}]}");

    request(
        "{\"op\":\"applyPatches\",\"patch\":\"--- a\\n+++ a\\n@@ -1 +1 @@\\n-a\\n+b\\n\",\"files\":{\"a\":\"a\\n\"}}",
        "{\"results\":[{\"oldFileName\":\"a\",\"newFileName\":\"a\",\"content\":\"b\\n\"}],\"error\":null}",
    );
    // A file the patch names that `files` does not have is an error.
    request(
        "{\"op\":\"applyPatches\",\"patch\":\"--- b\\n+++ b\\n@@ -1 +1 @@\\n-a\\n+b\\n\",\"files\":{\"a\":\"a\\n\"}}",
        "{\"results\":[],\"error\":{\"name\":\"Error\",\"message\":\"no such file: \\\"b\\\"\"}}",
    );
    failing_request(
        "{\"op\":\"applyPatches\",\"patch\":\"--- a\\n+++ a\\n@@ -1 +1 @@\\n-a\\n+b\\n\",\"files\":{\"a\":1}}",
        "{\"error\":{\"name\":\"RequestError\",\"message\":\"files must be an object of strings\"}}",
    );
}

#[test]
fn js_errors_keep_their_names_and_messages() {
    // newlineIsToken is not allowed with the patch functions.
    failing_request(
        "{\"op\":\"createPatch\",\"fileName\":\"f\",\"old\":\"a\\n\",\"new\":\"b\\n\",\"options\":{\"newlineIsToken\":true}}",
        "{\"error\":{\"name\":\"Error\",\"message\":\"newlineIsToken may not be used with patch-generation functions, only with diffing functions\"}}",
    );
    // convertChangesToXML of a non-string change object.
    failing_request(
        "{\"op\":\"diffArrays\",\"old\":[1],\"new\":[2],\"format\":\"xml\"}",
        "{\"error\":{\"name\":\"TypeError\",\"message\":\"n.replace is not a function\"}}",
    );
    // diffJson of a value with a truthy toJSON member.
    failing_request(
        "{\"op\":\"diffJson\",\"old\":{\"toJSON\":1},\"new\":1}",
        "{\"error\":{\"name\":\"TypeError\",\"message\":\"obj.toJSON is not a function\"}}",
    );
    // ignoreCase on a non-string token: reading the method of null is the runtime's
    // "cannot read properties" error, while any other value just does not have it.
    failing_request(
        "{\"op\":\"diffArrays\",\"old\":[null],\"new\":[1],\"options\":{\"ignoreCase\":true}}",
        "{\"error\":{\"name\":\"TypeError\",\"message\":\"Cannot read properties of null (reading 'toLowerCase')\"}}",
    );
    failing_request(
        "{\"op\":\"diffArrays\",\"old\":[1,2],\"new\":[1,3],\"options\":{\"ignoreCase\":true}}",
        "{\"error\":{\"name\":\"TypeError\",\"message\":\"left.toLowerCase is not a function\"}}",
    );
    failing_request(
        "{\"op\":\"diffArrays\",\"old\":[\"a\"],\"new\":[null],\"options\":{\"ignoreCase\":true}}",
        "{\"error\":{\"name\":\"TypeError\",\"message\":\"Cannot read properties of null (reading 'toLowerCase')\"}}",
    );
    failing_request(
        "{\"op\":\"diffArrays\",\"old\":[\"a\",2],\"new\":[\"b\",3],\"options\":{\"ignoreCase\":true}}",
        "{\"error\":{\"name\":\"TypeError\",\"message\":\"right.toLowerCase is not a function\"}}",
    );
}

#[test]
fn javascript_semantics() {
    // JavaScript strings are UTF-16: a surrogate pair is two code units, and a
    // lone surrogate survives.
    request(
        "{\"op\":\"diffChars\",\"old\":\"a\\ud800\",\"new\":\"a\\ud801\"}",
        "{\"changes\":[{\"count\":1,\"added\":false,\"removed\":false,\"value\":\"a\"},{\"count\":1,\"added\":false,\"removed\":true,\"value\":\"\\ud800\"},{\"count\":1,\"added\":true,\"removed\":false,\"value\":\"\\ud801\"}]}",
    );
    // `\\s` is JavaScript white space, and `toLowerCase` maps the final sigma.
    request("{\"op\":\"diffChars\",\"old\":\"A\\u03a3x\",\"new\":\"a\\u03c2x\",\"options\":{\"ignoreCase\":true}}", "{\"changes\":[{\"count\":1,\"added\":false,\"removed\":false,\"value\":\"a\"},{\"count\":1,\"added\":false,\"removed\":true,\"value\":\"Σ\"},{\"count\":1,\"added\":true,\"removed\":false,\"value\":\"ς\"},{\"count\":1,\"added\":false,\"removed\":false,\"value\":\"x\"}]}");
    // Option values are tested with truthiness and converted with ToNumber.
    request(
        "{\"op\":\"diffChars\",\"old\":\"a\",\"new\":\"b\",\"options\":{\"ignoreCase\":\"false\"}}",
        "{\"changes\":[{\"count\":1,\"added\":false,\"removed\":true,\"value\":\"a\"},{\"count\":1,\"added\":true,\"removed\":false,\"value\":\"b\"}]}",
    );
    // Numbers are printed as JavaScript prints them.
    request("{\"op\":\"structuredPatch\",\"oldFileName\":\"f\",\"newFileName\":\"f\",\"old\":\"a\\n\",\"new\":\"b\\n\",\"options\":{\"context\":1.5}}", "{\"patch\":{\"oldFileName\":\"f\",\"newFileName\":\"f\",\"hunks\":[{\"oldStart\":1,\"oldLines\":1,\"newStart\":1,\"newLines\":1,\"lines\":[\"-a\",\"+b\"]}]}}");
    request("{\"op\":\"structuredPatch\",\"oldFileName\":\"f\",\"newFileName\":\"f\",\"old\":\"1\\n2\\n3\\n4\\n5\\n\",\"new\":\"1\\n2\\n3x\\n4\\n5\\n\",\"options\":{\"context\":\"2\"}}", "{\"patch\":{\"oldFileName\":\"f\",\"newFileName\":\"f\",\"hunks\":[{\"oldStart\":1,\"oldLines\":5,\"newStart\":1,\"newLines\":5,\"lines\":[\" 1\",\" 2\",\"-3\",\"+3x\",\" 4\",\" 5\"]}]}}");
}

#[test]
fn windows_and_unix_line_endings() {
    request(
        "{\"op\":\"applyPatch\",\"source\":\"a\\r\\nb\\r\\n\",\"patch\":\"--- f\\n+++ f\\n@@ -1,2 +1,2 @@\\n a\\n-b\\n+c\\n\"}",
        "{\"result\":\"a\\r\\nc\\r\\n\"}",
    );
    request(
        "{\"op\":\"applyPatch\",\"source\":\"a\\nb\\n\",\"patch\":\"--- f\\r\\n+++ f\\r\\n@@ -1,2 +1,2 @@\\r\\n a\\r\\n-b\\r\\n+c\\r\\n\"}",
        "{\"result\":\"a\\nc\\n\"}",
    );
    // A file with mixed line endings keeps the patch's endings, even when the
    // patch then does not apply.
    request(
        "{\"op\":\"applyPatch\",\"source\":\"a\\r\\nb\\n\",\"patch\":\"--- f\\n+++ f\\n@@ -1,2 +1,2 @@\\n a\\n-b\\n+c\\n\"}",
        "{\"result\":false}",
    );
}

#[test]
fn quoted_file_names_are_utf8() {
    // Quoted names in patch headers are decoded as TextDecoder decodes UTF-8:
    // octal escapes name bytes, invalid sequences become U+FFFD, and a leading
    // byte order mark is dropped.
    request(
        "{\"op\":\"parsePatch\",\"patch\":\"--- \\\"a\\\\303\\\\251b\\\"\\n+++ f\\n@@ -1 +1 @@\\n-a\\n+b\\n\"}",
        "{\"patches\":[{\"hunks\":[{\"oldStart\":1,\"oldLines\":1,\"newStart\":1,\"newLines\":1,\"lines\":[\"-a\",\"+b\"]}],\"oldFileName\":\"aéb\",\"oldHeader\":\"\",\"newFileName\":\"f\",\"newHeader\":\"\"}]}",
    );
    request(
        "{\"op\":\"parsePatch\",\"patch\":\"--- \\\"\\\\357\\\\277\\\\275a\\\"\\n+++ f\\n@@ -1 +1 @@\\n-a\\n+b\\n\"}",
        "{\"patches\":[{\"hunks\":[{\"oldStart\":1,\"oldLines\":1,\"newStart\":1,\"newLines\":1,\"lines\":[\"-a\",\"+b\"]}],\"oldFileName\":\"�a\",\"oldHeader\":\"\",\"newFileName\":\"f\",\"newHeader\":\"\"}]}",
    );
}
