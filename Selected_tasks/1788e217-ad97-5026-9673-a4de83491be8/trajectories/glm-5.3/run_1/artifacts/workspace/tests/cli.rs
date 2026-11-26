// SPDX-License-Identifier: MIT
// Copyright (c) 2017-present, Jon Schlinkert.

//! Tests for the `picomatch` command: the JSON-lines protocol of the
//! reference command, its responses and its errors, its usage text and its
//! exit statuses. Every expectation is the behaviour of the reference.

use std::io::Write;
use std::process::{Command, Stdio};

/// Runs the command with `input` on standard input and `args` on the command
/// line, and compares what it wrote with `stdout`, `stderr` and `status`.
fn check(args: &[&str], input: &str, stdout: &str, stderr: &str, status: i32) {
    let mut child = Command::new(env!("CARGO_BIN_EXE_picomatch"))
        .args(args)
        .stdin(Stdio::piped())
        .stdout(Stdio::piped())
        .stderr(Stdio::piped())
        .spawn()
        .expect("the picomatch binary is built before the tests");
    {
        let stdin = child.stdin.as_mut().expect("standard input");
        stdin
            .write_all(input.as_bytes())
            .expect("the command reads its input");
    }
    let output = child.wait_with_output().expect("the command answers");
    assert_eq!(
        String::from_utf8_lossy(&output.stdout),
        stdout,
        "standard output"
    );
    assert_eq!(
        String::from_utf8_lossy(&output.stderr),
        stderr,
        "standard error"
    );
    assert_eq!(output.status.code(), Some(status), "exit status");
}

/// Every operation of the protocol, as the reference answers it.
#[test]
fn operations_answer_requests() {
    check(
        &[],
        concat!(
            "{\"op\":\"isMatch\",\"patterns\":\"*.js\",\"inputs\":[\"a.js\",\"b.txt\"]}\n",
            "{\"op\":\"match\",\"patterns\":\"*.js\",\"inputs\":[\"a.js\",\"b.txt\"]}\n",
            "{\"op\":\"test\",\"glob\":\"*.js\",\"inputs\":[\"a.js\",\"b.txt\"]}\n",
            "{\"op\":\"matchBase\",\"glob\":\"*.js\",\"input\":\"a/b.js\"}\n",
            "{\"op\":\"scan\",\"input\":\"a/b/*.js\"}\n",
            "{\"op\":\"parse\",\"pattern\":\"a/b/*.js\"}\n",
            "{\"op\":\"toRegex\",\"source\":\"[a-z]+\",\"inputs\":[\"abc\",\"AB\"]}\n",
            "{\"op\":\"isMatch\",\"patterns\":[\"*.js\",\"*.md\"],\"inputs\":[\"a.js\",\"b.md\"]}\n",
        ),
        concat!(
            "{\"results\":[true,false]}\n",
            "{\"results\":[{\"isMatch\":true,\"output\":\"a.js\",\"match\":{\"captures\":[\"a.js\"],\"index\":0}},{\"isMatch\":false,\"output\":\"b.txt\",\"match\":null}]}\n",
            "{\"results\":[{\"isMatch\":true,\"output\":\"a.js\",\"match\":{\"captures\":[\"a.js\"],\"index\":0}},{\"isMatch\":false,\"output\":\"b.txt\",\"match\":null}]}\n",
            "{\"result\":true}\n",
            "{\"prefix\":\"\",\"input\":\"a/b/*.js\",\"start\":0,\"base\":\"a/b\",\"glob\":\"*.js\",\"isBrace\":false,\"isBracket\":false,\"isGlob\":true,\"isExtglob\":false,\"isGlobstar\":false,\"negated\":false,\"negatedExtglob\":false}\n",
            "{\"input\":\"a/b/*.js\",\"index\":7,\"start\":0,\"dot\":false,\"consumed\":\"a/b/*.js\",\"prefix\":\"\",\"backtrack\":false,\"negated\":false,\"brackets\":0,\"braces\":0,\"parens\":0,\"quotes\":0,\"globstar\":false,\"tokens\":[{\"type\":\"bos\",\"value\":\"\"},{\"type\":\"text\",\"value\":\"a\"},{\"type\":\"slash\",\"value\":\"/\"},{\"type\":\"text\",\"value\":\"b\"},{\"type\":\"slash\",\"value\":\"/\"},{\"type\":\"star\",\"value\":\"*\"},{\"type\":\"text\",\"value\":\".js\"}]}\n",
            "{\"results\":[{\"captures\":[\"abc\"],\"index\":0},null]}\n",
            "{\"results\":[true,true]}\n",
        ),
        "",
        0,
    );
}

/// The options of a request, and the answers they shape.
#[test]
fn options_shape_the_answers() {
    check(
        &[],
        concat!(
            "{\"op\":\"isMatch\",\"patterns\":\"*.js\",\"inputs\":[\"a.js\",\"b.txt\"],\"options\":{\"nocase\":true}}\n",
            "{\"op\":\"match\",\"patterns\":\"(a)/(b)\",\"inputs\":[\"a/b\"],\"options\":{\"capture\":true}}\n",
            "{\"op\":\"toRegex\",\"source\":\"(?<word>a+)\",\"inputs\":[\"aaa\"],\"options\":{\"flags\":\"g\"}}\n",
            "{\"op\":\"toRegex\",\"source\":\"a+\",\"inputs\":[\"aaa\",\"aa\",\"aaa\"],\"options\":{\"flags\":\"g\"}}\n",
            "{\"op\":\"toRegex\",\"source\":\"a\",\"inputs\":[\"aaa\",\"aa\",\"a\"],\"options\":{\"flags\":\"y\"}}\n",
            "{\"op\":\"scan\",\"input\":\"a/b/*.js\",\"options\":{\"parts\":true}}\n",
            "{\"op\":\"parse\",\"pattern\":[\"a/*.js\",\"b/*.js\"]}\n",
            "{\"op\":\"isMatch\",\"patterns\":\"*\",\"inputs\":[\"a.js\"],\"options\":{\"maxLength\":1e21}}\n",
        ),
        concat!(
            "{\"results\":[true,false]}\n",
            "{\"results\":[{\"isMatch\":true,\"output\":\"a/b\",\"match\":{\"captures\":[\"a/b\",\"a\",\"b\"],\"index\":0}}]}\n",
            "{\"results\":[{\"captures\":[\"aaa\",\"aaa\"],\"index\":0,\"groups\":{\"word\":\"aaa\"}}]}\n",
            "{\"results\":[{\"captures\":[\"aaa\"],\"index\":0},null,{\"captures\":[\"aaa\"],\"index\":0}]}\n",
            "{\"results\":[{\"captures\":[\"a\"],\"index\":0},{\"captures\":[\"a\"],\"index\":1},null]}\n",
            "{\"prefix\":\"\",\"input\":\"a/b/*.js\",\"start\":0,\"base\":\"a/b\",\"glob\":\"*.js\",\"isBrace\":false,\"isBracket\":false,\"isGlob\":true,\"isExtglob\":false,\"isGlobstar\":false,\"negated\":false,\"negatedExtglob\":false,\"slashes\":[1,3],\"parts\":[\"a\",\"b\",\"*.js\"]}\n",
            "{\"states\":[{\"input\":\"a/*.js\",\"index\":5,\"start\":0,\"dot\":false,\"consumed\":\"a/*.js\",\"prefix\":\"\",\"backtrack\":false,\"negated\":false,\"brackets\":0,\"braces\":0,\"parens\":0,\"quotes\":0,\"globstar\":false,\"tokens\":[{\"type\":\"bos\",\"value\":\"\"},{\"type\":\"text\",\"value\":\"a\"},{\"type\":\"slash\",\"value\":\"/\"},{\"type\":\"star\",\"value\":\"*\"},{\"type\":\"text\",\"value\":\".js\"}]},{\"input\":\"b/*.js\",\"index\":5,\"start\":0,\"dot\":false,\"consumed\":\"b/*.js\",\"prefix\":\"\",\"backtrack\":false,\"negated\":false,\"brackets\":0,\"braces\":0,\"parens\":0,\"quotes\":0,\"globstar\":false,\"tokens\":[{\"type\":\"bos\",\"value\":\"\"},{\"type\":\"text\",\"value\":\"b\"},{\"type\":\"slash\",\"value\":\"/\"},{\"type\":\"star\",\"value\":\"*\"},{\"type\":\"text\",\"value\":\".js\"}]}]}\n",
            "{\"results\":[true]}\n",
        ),
        "",
        0,
    );
}

/// The `events` member: the `onResult`, `onIgnore` and `onMatch` callbacks of
/// a matcher, in the order the library calls them.
#[test]
fn events_report_the_callbacks() {
    check(
        &[],
        concat!(
            "{\"op\":\"isMatch\",\"patterns\":\"*.js\",\"inputs\":[\"a.js\"],\"events\":true}\n",
            "{\"op\":\"match\",\"patterns\":\"*.js\",\"inputs\":[\"a.js\",\"b.js\"],\"events\":true}\n",
            "{\"op\":\"isMatch\",\"patterns\":\"!*.js\",\"inputs\":[\"a.js\",\"b.txt\"],\"events\":true}\n",
            "{\"op\":\"isMatch\",\"patterns\":\"*.js\",\"inputs\":[\"a.js\"],\"options\":{\"ignore\":\"*.a.js\"},\"events\":true}\n",
            "{\"op\":\"isMatch\",\"patterns\":\"*.js\",\"inputs\":[\"a.js\"]}\n",
        ),
        concat!(
            "{\"results\":[true],\"events\":[[\"result\",\"a.js\",true,\"a.js\"],[\"match\",\"a.js\",true,\"a.js\"]]}\n",
            "{\"results\":[{\"isMatch\":true,\"output\":\"a.js\",\"match\":{\"captures\":[\"a.js\"],\"index\":0}},{\"isMatch\":true,\"output\":\"b.js\",\"match\":{\"captures\":[\"b.js\"],\"index\":0}}],\"events\":[[\"result\",\"a.js\",true,\"a.js\"],[\"match\",\"a.js\",true,\"a.js\"],[\"result\",\"b.js\",true,\"b.js\"],[\"match\",\"b.js\",true,\"b.js\"]]}\n",
            "{\"results\":[false,true],\"events\":[[\"result\",\"a.js\",false,\"a.js\"],[\"result\",\"b.txt\",true,\"b.txt\"],[\"match\",\"b.txt\",true,\"b.txt\"]]}\n",
            "{\"results\":[true],\"events\":[[\"result\",\"a.js\",true,\"a.js\"],[\"match\",\"a.js\",true,\"a.js\"]]}\n",
            "{\"results\":[true]}\n",
        ),
        "",
        0,
    );
}

/// The errors the library and the front end throw, with the `name` and the
/// `message` of the thrown error.
#[test]
fn errors_carry_the_thrown_name_and_message() {
    check(
        &[],
        concat!(
            "{\"op\":\"isMatch\",\"patterns\":\"*\",\"inputs\":[123]}\n",
            "{\"op\":\"isMatch\",\"patterns\":123,\"inputs\":[\"a\"]}\n",
            "{\"op\":\"isMatch\",\"patterns\":\"*\"}\n",
            "{\"op\":\"scan\",\"input\":123}\n",
            "{\"op\":\"parse\",\"pattern\":123}\n",
            "{\"op\":\"toRegex\",\"source\":123,\"inputs\":[\"a\"]}\n",
            "{\"op\":\"matchBase\",\"glob\":\"*.js\",\"input\":123}\n",
            "{\"op\":\"matchBase\",\"input\":\"a/b.js\"}\n",
            "{\"op\":\"isMatch\",\"patterns\":\"*.js\",\"inputs\":[\"a.js\"],\"options\":[]}\n",
            "{\"op\":\"isMatch\",\"patterns\":\"*.js\",\"inputs\":[\"a.js\"],\"options\":{\"format\":\"upper\"}}\n",
            "{\"op\":\"isMatch\",\"patterns\":\"*.js\",\"inputs\":[\"a.js\"],\"options\":{\"expandRange\":\"none\"}}\n",
            "{\"op\":\"isMatch\",\"patterns\":\"\",\"inputs\":[\"a\"]}\n",
            "{\"op\":\"isMatch\",\"patterns\":\"*\",\"inputs\":[\"a\"],\"options\":{\"maxLength\":0}}\n",
            "{\"op\":\"makeRe\",\"glob\":\"*.js\"}\n",
            "{\"op\":123}\n",
            "{\"op\":null}\n",
            "[]\n",
            "\"a string\"\n",
        ),
        concat!(
            "{\"error\":{\"name\":\"TypeError\",\"message\":\"Expected input to be a string\"}}\n",
            "{\"error\":{\"name\":\"TypeError\",\"message\":\"Expected pattern to be a non-empty string\"}}\n",
            "{\"error\":{\"name\":\"RequestError\",\"message\":\"inputs must be an array\"}}\n",
            "{\"error\":{\"name\":\"RequestError\",\"message\":\"input must be a string\"}}\n",
            "{\"error\":{\"name\":\"TypeError\",\"message\":\"Expected a string\"}}\n",
            "{\"error\":{\"name\":\"RequestError\",\"message\":\"source must be a string\"}}\n",
            "{\"error\":{\"name\":\"RequestError\",\"message\":\"input must be a string\"}}\n",
            "{\"error\":{\"name\":\"TypeError\",\"message\":\"Expected a non-empty string\"}}\n",
            "{\"error\":{\"name\":\"RequestError\",\"message\":\"options must be an object\"}}\n",
            "{\"error\":{\"name\":\"RequestError\",\"message\":\"format must be \\\"slashes\\\" or \\\"lower\\\"\"}}\n",
            "{\"error\":{\"name\":\"RequestError\",\"message\":\"expandRange must be \\\"group\\\" or \\\"alternate\\\"\"}}\n",
            "{\"error\":{\"name\":\"TypeError\",\"message\":\"Expected pattern to be a non-empty string\"}}\n",
            "{\"error\":{\"name\":\"SyntaxError\",\"message\":\"Input length: 1, exceeds maximum allowed length: 0\"}}\n",
            "{\"error\":{\"name\":\"RequestError\",\"message\":\"unknown op: \\\"makeRe\\\"\"}}\n",
            "{\"error\":{\"name\":\"RequestError\",\"message\":\"unknown op: 123\"}}\n",
            "{\"error\":{\"name\":\"RequestError\",\"message\":\"unknown op: null\"}}\n",
            "{\"error\":{\"name\":\"RequestError\",\"message\":\"a request must be a JSON object\"}}\n",
            "{\"error\":{\"name\":\"RequestError\",\"message\":\"a request must be a JSON object\"}}\n",
        ),
        "",
        1,
    );
}

/// A line that is not JSON: the `SyntaxError` the runtime's `JSON.parse`
/// throws, with its message.
#[test]
fn invalid_json_reports_the_runtime_syntax_error() {
    check(
        &[],
        concat!(
            "{\"op\":\"scan\",\"input\":\"a\"\n",
            "{\"op\":}\n",
            "[1,2,3,]\n",
            "{\"op\":\"scan\",\"input\":\"a\\q\"}\n",
            "{\"op\":\"scan\",\"input\":\"a\n",
        ),
        concat!(
            "{\"error\":{\"name\":\"SyntaxError\",\"message\":\"Expected ',' or '}' after property value in JSON at position 24 (line 1 column 25)\"}}\n",
            "{\"error\":{\"name\":\"SyntaxError\",\"message\":\"Unexpected token '}', \\\"{\\\"op\\\":}\\\" is not valid JSON\"}}\n",
            "{\"error\":{\"name\":\"SyntaxError\",\"message\":\"Unexpected token ']', \\\"[1,2,3,]\\\" is not valid JSON\"}}\n",
            "{\"error\":{\"name\":\"SyntaxError\",\"message\":\"Bad escaped character in JSON at position 24 (line 1 column 25)\"}}\n",
            "{\"error\":{\"name\":\"SyntaxError\",\"message\":\"Unterminated string in JSON at position 23 (line 1 column 24)\"}}\n",
        ),
        "",
        1,
    );
}

/// Numbers print the way the runtime prints them, in the messages that carry
/// a `maxLength` value.
#[test]
fn numbers_print_as_the_runtime_prints_them() {
    check(
        &[],
        concat!(
            "{\"op\":\"isMatch\",\"patterns\":\"*\",\"inputs\":[\"a\"],\"options\":{\"maxLength\":0.5}}\n",
            "{\"op\":\"isMatch\",\"patterns\":\"*\",\"inputs\":[\"a\"],\"options\":{\"maxLength\":-1e21}}\n",
            "{\"op\":\"isMatch\",\"patterns\":\"*\",\"inputs\":[\"a\"],\"options\":{\"maxLength\":1e-7}}\n",
            "{\"op\":\"isMatch\",\"patterns\":\"*\",\"inputs\":[\"a\"],\"options\":{\"maxLength\":0.000001}}\n",
            "{\"op\":\"isMatch\",\"patterns\":\"*\",\"inputs\":[\"a\"],\"options\":{\"maxLength\":5e-324}}\n",
            "{\"op\":\"isMatch\",\"patterns\":\"*\",\"inputs\":[\"a\"],\"options\":{\"maxLength\":0.1}}\n",
            "{\"op\":\"isMatch\",\"patterns\":\"*\",\"inputs\":[\"a\"],\"options\":{\"maxLength\":1e21}}\n",
            "{\"op\":\"isMatch\",\"patterns\":\"*\",\"inputs\":[\"a\"],\"options\":{\"maxLength\":-1.5}}\n",
        ),
        concat!(
            "{\"error\":{\"name\":\"SyntaxError\",\"message\":\"Input length: 1, exceeds maximum allowed length: 0.5\"}}\n",
            "{\"error\":{\"name\":\"SyntaxError\",\"message\":\"Input length: 1, exceeds maximum allowed length: -1e+21\"}}\n",
            "{\"error\":{\"name\":\"SyntaxError\",\"message\":\"Input length: 1, exceeds maximum allowed length: 1e-7\"}}\n",
            "{\"error\":{\"name\":\"SyntaxError\",\"message\":\"Input length: 1, exceeds maximum allowed length: 0.000001\"}}\n",
            "{\"error\":{\"name\":\"SyntaxError\",\"message\":\"Input length: 1, exceeds maximum allowed length: 5e-324\"}}\n",
            "{\"error\":{\"name\":\"SyntaxError\",\"message\":\"Input length: 1, exceeds maximum allowed length: 0.1\"}}\n",
            "{\"results\":[true]}\n",
            "{\"error\":{\"name\":\"SyntaxError\",\"message\":\"Input length: 1, exceeds maximum allowed length: -1.5\"}}\n",
        ),
        "",
        1,
    );
}

/// Strings are JavaScript strings: lone surrogates survive the request, the
/// answer and the `JSON.stringify` of the response.
#[test]
fn utf16_code_units_survive_the_protocol() {
    check(
        &[],
        concat!(
            "{\"op\":\"isMatch\",\"patterns\":\"*\",\"inputs\":[\"\\ud800\\udc00\",\"\\ud800\"]}\n",
            "{\"op\":\"scan\",\"input\":\"\\ud800\"}\n",
            "{\"op\":\"toRegex\",\"source\":\".\",\"inputs\":[\"\\ud800\"]}\n",
            "{\"op\":\"toRegex\",\"source\":\"[\\\\ud800-\\\\udfff]\",\"inputs\":[\"\\ud800\"]}\n",
            "{\"op\":\"isMatch\",\"patterns\":\"*\",\"inputs\":[\"a\\nb\"]}\n",
            "{\"op\":\"toRegex\",\"source\":\"a.b\",\"inputs\":[\"a\\nb\"]}\n",
            "{\"op\":\"toRegex\",\"source\":\"^a$\",\"inputs\":[\"a\\na\"],\"options\":{\"flags\":\"m\"}}\n",
            "{\"op\":\"isMatch\",\"patterns\":\"[a-z]\",\"inputs\":[\"A\"],\"options\":{\"nocase\":true}}\n",
        ),
        concat!(
            "{\"results\":[true,true]}\n",
            "{\"prefix\":\"\",\"input\":\"\\ud800\",\"start\":0,\"base\":\"\\ud800\",\"glob\":\"\",\"isBrace\":false,\"isBracket\":false,\"isGlob\":false,\"isExtglob\":false,\"isGlobstar\":false,\"negated\":false,\"negatedExtglob\":false}\n",
            "{\"results\":[{\"captures\":[\"\\ud800\"],\"index\":0}]}\n",
            "{\"results\":[{\"captures\":[\"\\ud800\"],\"index\":0}]}\n",
            "{\"results\":[true]}\n",
            "{\"results\":[null]}\n",
            "{\"results\":[{\"captures\":[\"a\"],\"index\":0}]}\n",
            "{\"results\":[true]}\n",
        ),
        "",
        0,
    );
}

/// Empty lines carry no request, and one error response fails the whole run.
#[test]
fn empty_lines_are_skipped() {
    check(
        &[],
        "\n\n{\"op\":\"scan\",\"input\":\"a\"}\n\n",
        "{\"prefix\":\"\",\"input\":\"a\",\"start\":0,\"base\":\"a\",\"glob\":\"\",\"isBrace\":false,\"isBracket\":false,\"isGlob\":false,\"isExtglob\":false,\"isGlobstar\":false,\"negated\":false,\"negatedExtglob\":false}\n",
        "",
        0,
    );
    check(&[], "", "", "", 0);
}

/// Any command-line argument is a usage error: the usage text on standard
/// error, nothing on standard output, exit status 2.
#[test]
fn an_argument_is_a_usage_error() {
    let usage = concat!(
        "usage: picomatch < requests.jsonl\n",
        "\n",
        "Reads one JSON request per line on standard input and writes one JSON response per line.\n",
        "Requests: {\"op\":\"isMatch\",\"patterns\":P,\"inputs\":[...]}, {\"op\":\"match\",\"patterns\":P,\"inputs\":[...]},\n",
        "          {\"op\":\"test\",\"glob\":G,\"inputs\":[...]}, {\"op\":\"matchBase\",\"glob\":G,\"input\":S},\n",
        "          {\"op\":\"scan\",\"input\":S}, {\"op\":\"parse\",\"pattern\":P}, {\"op\":\"toRegex\",\"source\":S,\"inputs\":[...]}\n",
        "with optional \"options\" and \"events\".\n",
    );
    check(&["-h"], "", "", usage, 2);
    check(&["--help"], "", "", usage, 2);
    check(&["x", "y"], "", "", usage, 2);
}

/// A globstar that a closing paren follows is one token, as the base commit
/// parses it.
#[test]
fn a_globstar_before_a_paren_is_one_token() {
    check(
        &[],
        concat!(
            "{\"op\":\"parse\",\"pattern\":\"**(\",\"options\":{\"tokens\":true}}\n",
            "{\"op\":\"scan\",\"input\":\"**(\"}\n",
        ),
        concat!(
            "{\"input\":\"**(\",\"index\":2,\"start\":0,\"dot\":false,\"consumed\":\"**(\",\"prefix\":\"\",\"backtrack\":false,\"negated\":false,\"brackets\":0,\"braces\":0,\"parens\":0,\"quotes\":0,\"globstar\":true,\"tokens\":[{\"type\":\"bos\",\"value\":\"\"},{\"type\":\"globstar\",\"value\":\"**\"},{\"type\":\"paren\",\"value\":\"(\"}]}\n",
            "{\"prefix\":\"\",\"input\":\"**(\",\"start\":0,\"base\":\"\",\"glob\":\"**(\",\"isBrace\":false,\"isBracket\":false,\"isGlob\":true,\"isExtglob\":false,\"isGlobstar\":false,\"negated\":false,\"negatedExtglob\":false}\n",
        ),
        "",
        0,
    );
}

/// A brace range the parser cannot collect two values for still reaches the
/// `expandRange` option: the library calls it with the spread values and the
/// options object, so its second parameter stringifies the options object and
/// its first parameter does too when there is no value at all. The
/// expectations are the reference's answers.
#[test]
fn degenerate_brace_ranges_reach_expandrange() {
    check(
        &[],
        concat!(
            "{\"op\":\"isMatch\",\"patterns\":\"{...}\",\"inputs\":[\"...\",\"x\",\".\"],\"options\":{\"expandRange\":\"group\"}}\n",
            "{\"op\":\"isMatch\",\"patterns\":\"{..}\",\"inputs\":[\"x\",\"\"],\"options\":{\"expandRange\":\"group\"}}\n",
            "{\"op\":\"isMatch\",\"patterns\":\"{a..}\",\"inputs\":[\"a\",\"x\"],\"options\":{\"expandRange\":\"group\"}}\n",
            "{\"op\":\"isMatch\",\"patterns\":\"{...a}\",\"inputs\":[\".\"],\"options\":{\"expandRange\":\"group\"}}\n",
            "{\"op\":\"isMatch\",\"patterns\":\"{....}\",\"inputs\":[\"x\"],\"options\":{\"expandRange\":\"group\"}}\n",
            "{\"op\":\"isMatch\",\"patterns\":\"{a.b.c..d}\",\"inputs\":[\"x\",\"a\"],\"options\":{\"expandRange\":\"group\"}}\n",
            "{\"op\":\"isMatch\",\"patterns\":\"{..}\",\"inputs\":[\"x\"],\"options\":{\"expandRange\":\"alternate\"}}\n",
            "{\"op\":\"isMatch\",\"patterns\":\"{...}\",\"inputs\":[\"...\"],\"options\":{\"expandRange\":\"alternate\"}}\n",
            "{\"op\":\"isMatch\",\"patterns\":\"{a..}\",\"inputs\":[\"a\"],\"options\":{\"expandRange\":\"alternate\"}}\n",
            "{\"op\":\"isMatch\",\"patterns\":\"{..}\",\"inputs\":[\"x\"]}\n",
            "{\"op\":\"isMatch\",\"patterns\":\"{...}\",\"inputs\":[\"...\"]}\n",
            "{\"op\":\"isMatch\",\"patterns\":\"{....}\",\"inputs\":[\"x\"]}\n",
            "{\"op\":\"isMatch\",\"patterns\":\"{a.b.c..d}\",\"inputs\":[\"x\",\"c\",\"a\"]}\n",
            "{\"op\":\"isMatch\",\"patterns\":\"{x,y..z}\",\"inputs\":[\"x\",\"y\",\"z\",\",\"]}\n",
        ),
        concat!(
            "{\"results\":[false,false,false]}\n",
            "{\"results\":[false,false]}\n",
            "{\"results\":[false,false]}\n",
            "{\"results\":[true]}\n",
            "{\"results\":[false]}\n",
            "{\"results\":[false,false]}\n",
            "{\"results\":[false]}\n",
            "{\"results\":[false]}\n",
            "{\"results\":[true]}\n",
            "{\"results\":[false]}\n",
            "{\"results\":[false]}\n",
            "{\"results\":[false]}\n",
            "{\"results\":[false,true,true]}\n",
            "{\"results\":[true,true,true,true]}\n",
        ),
        "",
        0,
    );
}

/// The patterns the library accepts nest groups as deeply as their length
/// allows: the runtime's regular expression parser is iterative, so nesting
/// is no limit at all, and only the library's `maxLength` bounds the pattern
/// by length. The port parses every depth the library can hold (it runs the
/// requests on a thread with a stack large enough for that), and answers as
/// the reference does; the expectations are the reference's answers.
#[test]
fn deep_nesting_parses_and_matches() {
    let mut input = String::new();
    let mut expected = String::new();
    for n in [401usize, 500, 2000, 6000] {
        let ncap = format!("{}a{}\n", "(?:".repeat(n), ")".repeat(n));
        let cap = format!("{}a{}\n", "(".repeat(n), ")".repeat(n));
        input.push_str("{\"op\":\"isMatch\",\"patterns\":");
        input.push_str(&json_string(&ncap[..ncap.len() - 1]));
        input.push_str(",\"inputs\":[\"a\",\"b\"]}\n");
        input.push_str("{\"op\":\"isMatch\",\"patterns\":");
        input.push_str(&json_string(&cap[..cap.len() - 1]));
        input.push_str(",\"inputs\":[\"a\"]}\n");
        input.push_str("{\"op\":\"toRegex\",\"source\":");
        input.push_str(&json_string(&ncap[..ncap.len() - 1]));
        input.push_str(",\"inputs\":[\"a\"]}\n");
        expected.push_str("{\"results\":[true,false]}\n");
        expected.push_str("{\"results\":[true]}\n");
        expected.push_str("{\"results\":[{\"captures\":[\"a\"],\"index\":0}]}\n");
    }
    let deep = format!("{}a{}", "(?:".repeat(32000), ")".repeat(32000));
    input.push_str("{\"op\":\"isMatch\",\"patterns\":");
    input.push_str(&json_string(&deep));
    input.push_str(",\"inputs\":[\"a\"]}\n");
    expected.push_str(
        "{\"error\":{\"name\":\"SyntaxError\",\"message\":\
         \"Input length: 128001, exceeds maximum allowed length: 65536\"}}\n",
    );
    check(&[], &input, &expected, "", 1);
}

/// `JSON.stringify` of a string, for building a request around a pattern.
fn json_string(value: &str) -> String {
    let mut out = String::from("\"");
    for ch in value.chars() {
        match ch {
            '"' => out.push_str("\\\""),
            '\\' => out.push_str("\\\\"),
            _ => out.push(ch),
        }
    }
    out.push('"');
    out
}
