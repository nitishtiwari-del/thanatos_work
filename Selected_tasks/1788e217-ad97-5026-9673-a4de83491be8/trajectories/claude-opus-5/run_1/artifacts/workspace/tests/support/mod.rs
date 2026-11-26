// SPDX-License-Identifier: MIT
// Copyright (c) 2017-present, Jon Schlinkert.

//! The helpers the ported tests share: they take patterns, inputs and options
//! the way the JavaScript test suite wrote them down.

#![allow(dead_code)]

use picomatch::error::Error;
use picomatch::js::json;
use picomatch::js::string::js;
use picomatch::js::value::Value;
use picomatch::matcher::{self, MatchResult, Patterns};
use picomatch::options::{self, Options};
use picomatch::parse::State;

/// The options a JSON object asks for.
pub fn opts(text: &str) -> Options {
    let value = json::parse(&js(text)).expect("the options should be valid JSON");
    options::from_value(&value).expect("the options should be valid")
}

/// `picomatch.isMatch(input, pattern)`
pub fn is_match(input: &str, pattern: &str) -> bool {
    is_match_with(input, pattern, "{}")
}

pub fn is_match_with(input: &str, pattern: &str, options: &str) -> bool {
    matched(input, Patterns::One(js(pattern)), &opts(options))
}

/// `picomatch.isMatch(input, [pattern, ...])`
pub fn is_match_any(input: &str, patterns: &[&str]) -> bool {
    is_match_any_with(input, patterns, "{}")
}

pub fn is_match_any_with(input: &str, patterns: &[&str], options: &str) -> bool {
    matched(input, many(patterns), &opts(options))
}

fn many(patterns: &[&str]) -> Patterns {
    Patterns::Many(
        patterns
            .iter()
            .map(|pattern| Patterns::One(js(pattern)))
            .collect(),
    )
}

fn matched(input: &str, patterns: Patterns, options: &Options) -> bool {
    matcher::matcher(&patterns, options)
        .expect("the pattern should compile")
        .is_match(&js(input))
        .expect("the input should be matched")
}

/// The outputs of the inputs that match, deduplicated, as the `match` helper of
/// the JavaScript test suite collects them.
pub fn match_all(list: &[&str], pattern: &str) -> Vec<String> {
    match_all_with(list, pattern, "{}")
}

pub fn match_all_with(list: &[&str], pattern: &str, options: &str) -> Vec<String> {
    let options = opts(options);
    let mut matcher = matcher::matcher(&Patterns::One(js(pattern)), &options)
        .expect("the pattern should compile");
    let mut matches: Vec<String> = Vec::new();
    for item in list {
        let result = matcher
            .match_result(&js(item))
            .expect("the input should be matched");
        if let MatchResult::Result(outcome) = result {
            if outcome.is_match && !outcome.output.is_empty() {
                let output = outcome.output.to_utf8();
                if !matches.contains(&output) {
                    matches.push(output);
                }
            }
        }
    }
    matches
}

/// The source of the regular expression a glob compiles to.
pub fn make_re_source(pattern: &str) -> String {
    make_re_source_with(pattern, "{}")
}

pub fn make_re_source_with(pattern: &str, options: &str) -> String {
    matcher::make_re_source(&js(pattern), &opts(options))
        .expect("the pattern should compile")
        .to_utf8()
}

/// Whether the regular expression of a glob matches a string, with no
/// formatting of the input.
pub fn regex_matches(pattern: &str, options: &str, input: &str) -> bool {
    matcher::make_re(&js(pattern), &opts(options))
        .expect("the pattern should compile")
        .test(&js(input))
}

/// `picomatch.parse(pattern, options)`
pub fn parse(pattern: &str, options: &str) -> State {
    matcher::parse_glob(&js(pattern), &opts(options)).expect("the pattern should parse")
}

/// The regular expression source a glob parses to.
pub fn parse_output(pattern: &str, options: &str) -> String {
    parse(pattern, options).output.to_utf8()
}

/// The type and value of every token of a parsed glob.
pub fn tokens(state: &State) -> Vec<(String, String)> {
    state
        .tokens
        .iter()
        .map(|&index| {
            let token = state.token(index);
            (token.ty.as_str().to_string(), token.value.to_utf8())
        })
        .collect()
}

/// The type, output and value of every token of a parsed glob.
pub fn token_outputs(state: &State) -> Vec<(String, Option<String>, String)> {
    state
        .tokens
        .iter()
        .map(|&index| {
            let token = state.token(index);
            (
                token.ty.as_str().to_string(),
                token.output.as_ref().map(|output| output.to_utf8()),
                token.value.to_utf8(),
            )
        })
        .collect()
}

/// `picomatch.scan(input, options)`
pub fn scan(input: &str, options: &str) -> Value {
    picomatch::scan(&js(input), &opts(options))
}

/// One member of a scan state, as JSON.
pub fn member(input: &str, options: &str, name: &str) -> String {
    match scan(input, options) {
        Value::Obj(state) => state
            .get(name)
            .cloned()
            .unwrap_or(Value::Undefined)
            .stringify()
            .unwrap_or_else(|| js("undefined"))
            .to_utf8(),
        _ => panic!("a scan answers an object"),
    }
}

/// The `base` and `glob` of a scan, which most of the scan tests look at.
pub fn base_and_glob(input: &str, options: &str) -> (String, String) {
    let state = scan(input, options);
    (text_of(&state, "base"), text_of(&state, "glob"))
}

pub fn base(input: &str, options: &str) -> String {
    text_of(&scan(input, options), "base")
}

pub fn text_of(state: &Value, name: &str) -> String {
    match state {
        Value::Obj(state) => match state.get(name) {
            Some(Value::Str(value)) => value.to_utf8(),
            other => panic!("{name} is {other:?}, not a string"),
        },
        _ => panic!("a scan answers an object"),
    }
}

/// The parts a scan splits an input into.
pub fn parts(input: &str) -> Vec<String> {
    let state = scan(input, r#"{"parts":true}"#);
    match &state {
        Value::Obj(state) => match state.get("parts") {
            Some(Value::Arr(parts)) => parts
                .iter()
                .map(|part| match part {
                    Value::Str(part) => part.to_utf8(),
                    other => panic!("a part is {other:?}"),
                })
                .collect(),
            other => panic!("parts is {other:?}"),
        },
        _ => panic!("a scan answers an object"),
    }
}

/// Checks a scan against the state a JSON object describes, the way
/// `deepStrictEqual` does: every member has to be there, and no other.
pub fn assert_scan(input: &str, options: &str, expected: &str) {
    let found = scan(input, options);
    let expected = json::parse(&js(expected)).expect("the state should be valid JSON");
    assert!(
        deep_equal(&found, &expected),
        "scan({input:?}, {options}) is {} and not {}",
        found.stringify().unwrap_or_default().to_utf8(),
        expected.stringify().unwrap_or_default().to_utf8()
    );
}

/// Whether two values hold the same members, in whatever order.
fn deep_equal(found: &Value, expected: &Value) -> bool {
    match (found, expected) {
        (Value::Obj(found), Value::Obj(expected)) => {
            found.entries().len() == expected.entries().len()
                && found.entries().iter().all(|(key, value)| {
                    expected
                        .entries()
                        .iter()
                        .any(|(other, item)| other == key && deep_equal(value, item))
                })
        }
        (Value::Arr(found), Value::Arr(expected)) => {
            found.len() == expected.len()
                && found
                    .iter()
                    .zip(expected)
                    .all(|(value, item)| deep_equal(value, item))
        }
        (found, expected) => found == expected,
    }
}

/// The message of a failing call.
pub fn error_of<T>(result: Result<T, Error>) -> String {
    match result {
        Ok(_) => panic!("the call should have failed"),
        Err(error) => error.message.to_utf8(),
    }
}

/// The message of a matcher that cannot be built.
pub fn matcher_error(pattern: &str, options: &str) -> String {
    error_of(matcher::matcher(
        &Patterns::One(js(pattern)),
        &opts(options),
    ))
}
