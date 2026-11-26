// SPDX-License-Identifier: MIT
// Copyright (c) 2017-present, Jon Schlinkert.

//! The picomatch command: one JSON request per line in, one JSON response per
//! line out.

use std::io::Write;
use std::process::{Command, Stdio};

/// Runs the command on `input` and answers its output, its error output and its
/// exit status.
fn run(arguments: &[&str], input: &str) -> (String, String, i32) {
    let mut child = Command::new(env!("CARGO_BIN_EXE_picomatch"))
        .args(arguments)
        .stdin(Stdio::piped())
        .stdout(Stdio::piped())
        .stderr(Stdio::piped())
        .spawn()
        .expect("the command should start");
    child
        .stdin
        .take()
        .expect("standard input should be a pipe")
        .write_all(input.as_bytes())
        .expect("the request should be written");
    let output = child.wait_with_output().expect("the command should finish");
    (
        String::from_utf8_lossy(&output.stdout).to_string(),
        String::from_utf8_lossy(&output.stderr).to_string(),
        output.status.code().unwrap_or(-1),
    )
}

fn answers(requests: &str) -> Vec<String> {
    let (output, errors, status) = run(&[], requests);
    assert_eq!(errors, "", "the command should not write to standard error");
    assert!(status == 0 || status == 1, "unexpected status {status}");
    output.lines().map(str::to_string).collect()
}

fn answer(request: &str) -> String {
    let answers = answers(&format!("{request}\n"));
    assert_eq!(answers.len(), 1, "one request, one response");
    answers.into_iter().next().unwrap_or_default()
}

#[test]
fn answers_one_response_per_request() {
    assert_eq!(
        answer(r#"{"op":"isMatch","patterns":"*.js","inputs":["a.js","a.md","a/b.js"]}"#),
        r#"{"results":[true,false,false]}"#
    );
    assert_eq!(
        answer(r#"{"op":"isMatch","patterns":["a*","b*"],"inputs":["ab","bc","c"]}"#),
        r#"{"results":[true,true,false]}"#
    );
    assert_eq!(
        answer(r#"{"op":"match","patterns":"a*","inputs":["ab",""]}"#),
        concat!(
            r#"{"results":[{"isMatch":true,"output":"ab","match":{"captures":["ab"],"#,
            r#""index":0}},{"isMatch":false,"output":""}]}"#
        )
    );
    assert_eq!(
        answer(r#"{"op":"match","patterns":"a*","inputs":["a*"]}"#),
        r#"{"results":[{"isMatch":true,"output":"a*","match":true}]}"#
    );
    assert_eq!(
        answer(r#"{"op":"matchBase","glob":"*.js","input":"a/b.js"}"#),
        r#"{"result":true}"#
    );
}

#[test]
fn answers_the_captures_of_a_match() {
    assert_eq!(
        answer(r#"{"op":"match","patterns":"*","inputs":["ab"],"options":{"capture":true}}"#),
        r#"{"results":[{"isMatch":true,"output":"ab","match":{"captures":["ab","ab"],"index":0}}]}"#
    );
    assert_eq!(
        answer(r#"{"op":"toRegex","source":"(?<x>a)(b)?","inputs":["ab","a","b"]}"#),
        r#"{"results":[{"captures":["ab","a","b"],"index":0,"groups":{"x":"a"}},{"captures":["a","a",null],"index":0,"groups":{"x":"a"}},null]}"#
    );
}

#[test]
fn answers_the_events_of_a_matcher() {
    assert_eq!(
        answer(
            r#"{"op":"isMatch","patterns":"*","inputs":["a","bb"],"events":true,"options":{"ignore":"b*"}}"#
        ),
        r#"{"results":[true,false],"events":[["result","a",true,"a"],["match","a",true,"a"],["result","bb",true,"bb"],["ignore","bb",true,"bb"]]}"#
    );
}

#[test]
fn answers_the_state_of_a_scan() {
    assert_eq!(
        answer(r#"{"op":"scan","input":"foo/bar/*.js"}"#),
        concat!(
            r#"{"prefix":"","input":"foo/bar/*.js","start":0,"base":"foo/bar","glob":"*.js","#,
            r#""isBrace":false,"isBracket":false,"isGlob":true,"isExtglob":false,"#,
            r#""isGlobstar":false,"negated":false,"negatedExtglob":false}"#
        )
    );
    assert_eq!(
        answer(r#"{"op":"scan","input":"a/**","options":{"tokens":true}}"#),
        concat!(
            r#"{"prefix":"","input":"a/**","start":0,"base":"a","glob":"**","isBrace":false,"#,
            r#""isBracket":false,"isGlob":true,"isExtglob":false,"isGlobstar":true,"#,
            r#""negated":false,"negatedExtglob":false,"maxDepth":null,"tokens":[{"value":"a","#,
            r#""depth":1,"isGlob":false},{"value":"**","depth":null,"isGlob":true,"#,
            r#""isGlobstar":true}],"slashes":[1],"parts":["a","**"]}"#
        )
    );
}

#[test]
fn answers_the_tokens_of_a_parse() {
    assert_eq!(
        answer(r#"{"op":"parse","pattern":"a*"}"#),
        concat!(
            r#"{"input":"a*","index":1,"start":0,"dot":false,"consumed":"a*","prefix":"","#,
            r#""backtrack":false,"negated":false,"brackets":0,"braces":0,"parens":0,"#,
            r#""quotes":0,"globstar":false,"tokens":[{"type":"bos","value":""},"#,
            r#"{"type":"text","value":"a"},{"type":"star","value":"*"},"#,
            r#"{"type":"maybe_slash","value":""}]}"#
        )
    );
    assert!(answer(r#"{"op":"parse","pattern":["a","b"]}"#).contains(r#""states":["#));
}

#[test]
fn answers_an_error_for_a_request_it_cannot_serve() {
    assert_eq!(
        answer(r#"{"op":"nope"}"#),
        r#"{"error":{"name":"RequestError","message":"unknown op: \"nope\""}}"#
    );
    assert_eq!(
        answer(r#"{"op":"isMatch","patterns":"","inputs":["a"]}"#),
        concat!(
            r#"{"error":{"name":"TypeError","message":"Expected pattern to be a "#,
            r#"non-empty string"}}"#
        )
    );
    assert_eq!(
        answer(r#"{"op":"isMatch","patterns":"a","inputs":[1]}"#),
        r#"{"error":{"name":"TypeError","message":"Expected input to be a string"}}"#
    );
    assert_eq!(
        answer(r#"{"op":"scan","input":1}"#),
        r#"{"error":{"name":"RequestError","message":"input must be a string"}}"#
    );
    assert_eq!(
        answer(r#"{"op":"isMatch","patterns":"a","inputs":[],"options":5}"#),
        r#"{"error":{"name":"RequestError","message":"options must be an object"}}"#
    );
    assert_eq!(
        answer("[1,2]"),
        r#"{"error":{"name":"RequestError","message":"a request must be a JSON object"}}"#
    );
}

#[test]
fn answers_a_syntax_error_for_a_line_that_is_not_json() {
    assert_eq!(
        answer("nope"),
        concat!(
            r#"{"error":{"name":"SyntaxError","message":"Unexpected token 'o', \"nope\" "#,
            r#"is not valid JSON"}}"#
        )
    );
    assert_eq!(
        answer("{"),
        concat!(
            r#"{"error":{"name":"SyntaxError","message":"Expected property name or '}' "#,
            r#"in JSON at position 1 (line 1 column 2)"}}"#
        )
    );
}

#[test]
fn skips_the_empty_lines_and_keeps_the_order() {
    let answers = answers(concat!(
        "\n",
        "{\"op\":\"isMatch\",\"patterns\":\"a\",\"inputs\":[\"a\"]}\n",
        "\n",
        "{\"op\":\"isMatch\",\"patterns\":\"b\",\"inputs\":[\"a\"]}\n"
    ));
    assert_eq!(answers, [r#"{"results":[true]}"#, r#"{"results":[false]}"#]);
}

#[test]
fn answers_nothing_for_no_request() {
    assert_eq!(run(&[], ""), (String::new(), String::new(), 0));
}

#[test]
fn fails_when_a_request_failed() {
    let (_, _, status) = run(&[], "{\"op\":\"nope\"}\n");
    assert_eq!(status, 1);
    let (_, _, status) = run(&[], "{\"op\":\"scan\",\"input\":\"a\"}\n");
    assert_eq!(status, 0);
}

#[test]
fn reports_its_usage_for_an_argument() {
    let (output, errors, status) = run(&["--help"], "");
    assert_eq!(status, 2);
    assert_eq!(output, "");
    assert!(
        errors.starts_with("usage: picomatch < requests.jsonl\n"),
        "the usage text is {errors:?}"
    );
}
