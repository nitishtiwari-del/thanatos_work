// Copyright (c) 2009-2015, Kevin Decker <kpdecker@gmail.com>
// All rights reserved. BSD-3-Clause; see LICENSE.

//! The `jsdiff` command: its requests, its responses and its errors.

use jsdiff::cli::{run, USAGE};

/// The responses to a sequence of request lines.
fn responses(lines: &[&str]) -> Vec<String> {
    let input = lines.join("\n");
    let output = run(&[], input.as_bytes());
    assert!(output.stderr.is_empty());
    String::from_utf8(output.stdout)
        .unwrap()
        .lines()
        .map(|line| line.to_string())
        .collect()
}

/// The response to one request line.
fn respond(line: &str) -> String {
    responses(&[line]).pop().unwrap_or_default()
}

fn status(input: &str) -> i32 {
    run(&[], input.as_bytes()).status
}

#[test]
fn answers_one_request_per_line_in_order() {
    assert_eq!(
        responses(&[
            r#"{"op":"diffChars","old":"abc","new":"abd"}"#,
            "",
            r#"{"op":"canonicalize","value":[2,1]}"#,
        ]),
        [
            r#"{"changes":[{"count":2,"added":false,"removed":false,"value":"ab"},{"count":1,"added":false,"removed":true,"value":"c"},{"count":1,"added":true,"removed":false,"value":"d"}]}"#,
            r#"{"value":[2,1]}"#,
        ]
    );
}

#[test]
fn empty_input_writes_nothing() {
    let output = run(&[], b"");
    assert!(output.stdout.is_empty());
    assert!(output.stderr.is_empty());
    assert_eq!(output.status, 0);
}

#[test]
fn an_argument_is_a_usage_error() {
    let output = run(&["--help".to_string()], b"");
    assert!(output.stdout.is_empty());
    assert_eq!(String::from_utf8(output.stderr).unwrap(), USAGE);
    assert_eq!(output.status, 2);
}

#[test]
fn the_status_is_one_when_a_request_failed() {
    assert_eq!(status("{\"op\":\"canonicalize\",\"value\":1}\n"), 0);
    assert_eq!(status("{\"op\":\"nope\"}\n"), 1);
    assert_eq!(status("not json\n"), 1);
}

#[test]
fn a_line_that_is_not_json_is_a_syntax_error() {
    assert_eq!(
        respond("abc"),
        r#"{"error":{"name":"SyntaxError","message":"Unexpected token 'a', \"abc\" is not valid JSON"}}"#
    );
    assert_eq!(
        respond("{"),
        r#"{"error":{"name":"SyntaxError","message":"Expected property name or '}' in JSON at position 1 (line 1 column 2)"}}"#
    );
    assert_eq!(
        respond("["),
        r#"{"error":{"name":"SyntaxError","message":"Unexpected end of JSON input"}}"#
    );
    assert_eq!(
        respond("undefined"),
        r#"{"error":{"name":"SyntaxError","message":"\"undefined\" is not valid JSON"}}"#
    );
    assert_eq!(
        respond("1 2"),
        r#"{"error":{"name":"SyntaxError","message":"Unexpected non-whitespace character after JSON at position 2 (line 1 column 3)"}}"#
    );
}

#[test]
fn a_request_must_be_an_object_naming_an_operation() {
    assert_eq!(
        respond("[1]"),
        r#"{"error":{"name":"RequestError","message":"a request must be a JSON object"}}"#
    );
    assert_eq!(
        respond("{}"),
        r#"{"error":{"name":"RequestError","message":"unknown op: undefined"}}"#
    );
    assert_eq!(
        respond(r#"{"op":"nope"}"#),
        r#"{"error":{"name":"RequestError","message":"unknown op: \"nope\""}}"#
    );
    assert_eq!(
        respond(r#"{"op":5}"#),
        r#"{"error":{"name":"RequestError","message":"unknown op: 5"}}"#
    );
}

#[test]
fn the_members_of_a_request_are_checked() {
    assert_eq!(
        respond(r#"{"op":"diffChars","old":1,"new":"a"}"#),
        r#"{"error":{"name":"RequestError","message":"old must be a string"}}"#
    );
    assert_eq!(
        respond(r#"{"op":"diffArrays","old":"ab","new":["a"]}"#),
        r#"{"error":{"name":"RequestError","message":"old must be an array"}}"#
    );
    assert_eq!(
        respond(r#"{"op":"diffChars","old":"a","new":"b","options":[]}"#),
        r#"{"error":{"name":"RequestError","message":"options must be an object"}}"#
    );
    assert_eq!(
        respond(r#"{"op":"diffChars","old":"a","new":"b","format":"nope"}"#),
        r#"{"error":{"name":"RequestError","message":"unknown format: \"nope\""}}"#
    );
    assert_eq!(
        respond(r#"{"op":"structuredPatch","old":"a","new":"b","oldHeader":5}"#),
        r#"{"error":{"name":"RequestError","message":"oldHeader must be a string or null"}}"#
    );
    assert_eq!(
        respond(r#"{"op":"createPatch","old":"a","new":"b","options":{"headerOptions":5}}"#),
        r#"{"error":{"name":"RequestError","message":"headerOptions must be an object or a constant name"}}"#
    );
}

#[test]
fn a_patch_argument_is_checked() {
    assert_eq!(
        respond(r#"{"op":"formatPatch","patch":5}"#),
        r#"{"error":{"name":"RequestError","message":"patch must be a patch or an array of patches"}}"#
    );
    assert_eq!(
        respond(r#"{"op":"formatPatch","patch":{}}"#),
        r#"{"error":{"name":"RequestError","message":"invalid patch: hunks must be an array"}}"#
    );
    assert_eq!(
        respond(r#"{"op":"formatPatch","patch":{"hunks":[],"nope":1}}"#),
        r#"{"error":{"name":"RequestError","message":"invalid patch: unknown member \"nope\""}}"#
    );
    assert_eq!(
        respond(r#"{"op":"formatPatch","patch":{"hunks":[],"isGit":"yes"}}"#),
        r#"{"error":{"name":"RequestError","message":"invalid patch: isGit must be a boolean"}}"#
    );
    assert_eq!(
        respond(
            r#"{"op":"formatPatch","patch":{"hunks":[{"oldStart":1.5,"oldLines":1,"newStart":1,"newLines":1,"lines":[]}]}}"#
        ),
        r#"{"error":{"name":"RequestError","message":"invalid patch: hunk 0 oldStart must be an integer"}}"#
    );
    assert_eq!(
        respond(
            r#"{"op":"formatPatch","patch":{"hunks":[{"oldStart":1,"oldLines":1,"newStart":1,"newLines":1,"lines":[5]}]}}"#
        ),
        r#"{"error":{"name":"RequestError","message":"invalid patch: hunk 0 lines must be an array of strings"}}"#
    );
    assert_eq!(
        respond(r#"{"op":"applyPatch","source":"a","patch":5}"#),
        r#"{"error":{"name":"RequestError","message":"patch must be a string, a patch or an array of patches"}}"#
    );
}

#[test]
fn errors_the_library_throws_are_reported_with_their_name() {
    assert_eq!(
        respond(r#"{"op":"parsePatch","patch":"--- a\n@@ -1 +1 @@\n-a\n+b\n"}"#),
        r#"{"error":{"name":"Error","message":"Missing \"+++ ...\" file header for a"}}"#
    );
    assert_eq!(
        respond(r#"{"op":"diffJson","new":{"a":1}}"#),
        r#"{"error":{"name":"TypeError","message":"Cannot read properties of undefined (reading 'split')"}}"#
    );
    assert_eq!(
        respond(r#"{"op":"canonicalize","value":{"toJSON":1}}"#),
        r#"{"error":{"name":"TypeError","message":"obj.toJSON is not a function"}}"#
    );
}

#[test]
fn diff_responses_can_be_converted_to_other_formats() {
    assert_eq!(
        respond(r#"{"op":"diffChars","old":"ab","new":"ba","format":"dmp"}"#),
        r#"{"changes":[[-1,"a"],[0,"b"],[1,"a"]]}"#
    );
    assert_eq!(
        respond(r#"{"op":"diffChars","old":"<a","new":"<b","format":"xml"}"#),
        r#"{"changes":"&lt;<del>a</del><ins>b</ins>"}"#
    );
    // A diff that was abandoned after `maxEditLength` has no changes at all.
    assert_eq!(
        respond(r#"{"op":"diffChars","old":"ab","new":"ba","options":{"maxEditLength":1}}"#),
        r#"{"changes":null}"#
    );
}

#[test]
fn patches_are_returned_with_their_members_in_the_order_they_were_set() {
    assert_eq!(
        respond(
            r#"{"op":"structuredPatch","oldFileName":"a","newFileName":"b","old":"a\n","new":"b\n"}"#
        ),
        r#"{"patch":{"oldFileName":"a","newFileName":"b","hunks":[{"oldStart":1,"oldLines":1,"newStart":1,"newLines":1,"lines":["-a","+b"]}]}}"#
    );
    // `parsePatch` sets `hunks` first, then what it learns from the headers.
    assert_eq!(
        respond(
            r#"{"op":"parsePatch","patch":"diff --git a/f b/f\n--- a/f\n+++ b/f\n@@ -1 +1 @@\n-a\n+b\n"}"#
        ),
        r#"{"patches":[{"hunks":[{"oldStart":1,"oldLines":1,"newStart":1,"newLines":1,"lines":["-a","+b"]}],"isGit":true,"oldFileName":"a/f","newFileName":"b/f","oldHeader":"","newHeader":""}]}"#
    );
    // `reversePatch` builds its hunks with the old and new lines the other way round.
    assert_eq!(
        respond(
            r#"{"op":"reversePatch","patch":{"hunks":[{"oldStart":1,"oldLines":1,"newStart":2,"newLines":1,"lines":["-a","+b"]}]}}"#
        ),
        r#"{"patch":{"hunks":[{"oldLines":1,"oldStart":2,"newLines":1,"newStart":1,"lines":["+a","-b"]}]}}"#
    );
}

#[test]
fn hunk_numbers_are_javascript_numbers() {
    // A fractional context gives fractional line counts, printed as JavaScript prints them.
    assert_eq!(
        respond(
            r#"{"op":"structuredPatch","old":"a\nb\nc\nd\n","new":"a\nx\nc\nd\n","options":{"context":0.5}}"#
        ),
        r#"{"patch":{"hunks":[{"oldStart":1,"oldLines":2.5,"newStart":1,"newLines":2.5,"lines":[" a","-b","+x"]}]}}"#
    );
    // And a context that is not a number at all gives NaN, which JSON writes as null.
    assert_eq!(
        respond(
            r#"{"op":"structuredPatch","old":"a\nb\n","new":"a\nx\n","options":{"context":"x"}}"#
        ),
        r#"{"patch":{"hunks":[{"oldStart":2,"oldLines":null,"newStart":2,"newLines":null,"lines":["-b","+x"]}]}}"#
    );
}

#[test]
fn apply_patch_answers_with_the_patched_text_or_false() {
    assert_eq!(
        respond(r#"{"op":"applyPatch","source":"a\n","patch":"@@ -1 +1 @@\n-a\n+b\n"}"#),
        r#"{"result":"b\n"}"#
    );
    assert_eq!(
        respond(r#"{"op":"applyPatch","source":"x\n","patch":"@@ -1 +1 @@\n-a\n+b\n"}"#),
        r#"{"result":false}"#
    );
}

#[test]
fn apply_patches_reports_its_results_and_its_error() {
    assert_eq!(
        respond(
            r#"{"op":"applyPatches","patch":"--- a\n+++ b\n@@ -1 +1 @@\n-x\n+y\n","files":{"a":"x\n"}}"#
        ),
        r#"{"results":[{"oldFileName":"a","newFileName":"b","content":"y\n"}],"error":null}"#
    );
    assert_eq!(
        respond(
            r#"{"op":"applyPatches","patch":"--- a\n+++ b\n@@ -1 +1 @@\n-x\n+y\n","files":{}}"#
        ),
        r#"{"results":[],"error":{"name":"Error","message":"no such file: \"a\""}}"#
    );
    assert_eq!(
        respond(r#"{"op":"applyPatches","patch":"x","files":5}"#),
        r#"{"error":{"name":"RequestError","message":"files must be an object of strings"}}"#
    );
}

#[test]
fn canonicalize_answers_with_the_canonical_value() {
    assert_eq!(
        respond(r#"{"op":"canonicalize","value":{"b":1,"10":2,"9":3,"a":{"d":1,"c":2}}}"#),
        r#"{"value":{"9":3,"10":2,"a":{"c":2,"d":1},"b":1}}"#
    );
    // An absent value is `undefined`, which JSON leaves out.
    assert_eq!(respond(r#"{"op":"canonicalize"}"#), "{}");
}

#[test]
fn strings_are_sequences_of_utf_16_code_units() {
    // A lone surrogate survives, and is escaped again on the way out.
    assert_eq!(
        respond(r#"{"op":"diffChars","old":"\ud800","new":"\ud800x"}"#),
        r#"{"changes":[{"count":1,"added":false,"removed":false,"value":"\ud800"},{"count":1,"added":true,"removed":false,"value":"x"}]}"#
    );
    // A surrogate pair is one character.
    assert_eq!(
        respond(r#"{"op":"diffChars","old":"\ud83d\ude00","new":"x"}"#),
        r#"{"changes":[{"count":1,"added":false,"removed":true,"value":"😀"},{"count":1,"added":true,"removed":false,"value":"x"}]}"#
    );
}

#[test]
fn input_that_is_not_utf_8_is_decoded_with_replacement_characters() {
    let output = run(&[], b"{\"op\":\"canonicalize\",\"value\":\"\xff\"}\n");
    assert_eq!(
        String::from_utf8(output.stdout).unwrap(),
        "{\"value\":\"\u{fffd}\"}\n"
    );
}

#[test]
fn quoted_file_names_are_encoded_as_utf_8() {
    assert_eq!(
        respond(
            r#"{"op":"formatPatch","patch":{"hunks":[],"oldFileName":"fé","newFileName":"g"},"headerOptions":"FILE_HEADERS_ONLY"}"#
        ),
        r#"{"patch":"--- \"f\\303\\251\"\n+++ g\n"}"#
    );
    assert_eq!(
        respond(
            r#"{"op":"parsePatch","patch":"--- \"a/f\\303\\251\"\n+++ b\n@@ -1 +1 @@\n-a\n+b\n"}"#
        ),
        r#"{"patches":[{"hunks":[{"oldStart":1,"oldLines":1,"newStart":1,"newLines":1,"lines":["-a","+b"]}],"oldFileName":"a/fé","oldHeader":"","newFileName":"b","newHeader":""}]}"#
    );
}

#[test]
fn options_the_command_drops_are_ignored() {
    assert_eq!(
        respond(
            r#"{"op":"diffChars","old":"a","new":"a","options":{"callback":1,"timeout":0,"comparator":2}}"#
        ),
        r#"{"changes":[{"count":1,"added":false,"removed":false,"value":"a"}]}"#
    );
}
