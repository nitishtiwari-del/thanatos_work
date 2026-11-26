// SPDX-License-Identifier: MIT
// Copyright (c) 2017-present, Jon Schlinkert.

//! Ported from the parts of test/api.picomatch.js, test/api.posix.js,
//! test/malicious.js, test/options.expandRange.js, test/options.format.js and
//! test/options.onMatch.js that reach for the API itself.

mod support;

use std::cell::RefCell;
use std::rc::Rc;

use picomatch::js::string::js;
use picomatch::matcher::{self, Match, MatchResult, Patterns};
use picomatch::options::CallbackInfo;
use support::*;

#[test]
fn should_throw_an_error_when_invalid_arguments_are_given() {
    assert_eq!(
        matcher_error("", "{}"),
        "Expected pattern to be a non-empty string"
    );
    assert_eq!(
        error_of(matcher::patterns_from(&picomatch::js::value::Value::Null)),
        "Expected pattern to be a non-empty string"
    );
    assert_eq!(
        error_of(matcher::make_re(&js(""), &opts("{}"))),
        "Expected a non-empty string"
    );
}

#[test]
fn should_create_tokens_from_a_pattern() {
    let state = parse("a*.txt", "{}");
    assert_eq!(
        tokens(&state),
        [
            ("bos".to_string(), String::new()),
            ("text".to_string(), "a".to_string()),
            ("star".to_string(), "*".to_string()),
            ("text".to_string(), ".txt".to_string()),
        ]
    );

    let state = parse("{a,b}*", "{}");
    assert_eq!(
        tokens(&state),
        [
            ("bos".to_string(), String::new()),
            ("brace".to_string(), "{".to_string()),
            ("text".to_string(), "a".to_string()),
            ("comma".to_string(), ",".to_string()),
            ("text".to_string(), "b".to_string()),
            ("brace".to_string(), "}".to_string()),
            ("star".to_string(), "*".to_string()),
            ("maybe_slash".to_string(), String::new()),
        ]
    );

    let state = parse("foo.(m|c|)js", "{}");
    assert_eq!(
        token_outputs(&state),
        [
            ("bos".to_string(), Some(String::new()), String::new()),
            (
                "text".to_string(),
                Some("foo.".to_string()),
                "foo.".to_string()
            ),
            ("paren".to_string(), None, "(".to_string()),
            (
                "text".to_string(),
                Some("m|c|".to_string()),
                "m|c|".to_string()
            ),
            ("paren".to_string(), Some(")".to_string()), ")".to_string()),
            ("text".to_string(), None, "js".to_string()),
        ]
    );
}

#[test]
fn should_report_the_source_of_the_regular_expression() {
    assert_eq!(make_re_source("*.js"), "^(?:(?!\\.)(?=.)[^/]*?\\.js\\/?)$");
    assert_eq!(make_re_source("+(a|aa)"), "^(?:\\+\\(a\\|aa\\))$");
    assert_eq!(
        make_re_source_with("+(+(a))", r#"{"maxExtglobRecursion":1}"#),
        "^(?:(?=.)(?:(?:a)+)+)$"
    );
    assert_eq!(make_re_source("*(*(f))"), "^(?:(?=.)f*)$");
    assert_eq!(make_re_source("+(*(a)|*(b))"), "^(?:(?=.)[ab]*)$");
    assert_eq!(
        make_re_source("[[:constructor:]]"),
        "^(?:[[:constructor:]\\])$"
    );
}

#[test]
fn should_match_the_basename_of_a_path() {
    assert!(matcher::match_base(&js("foo/bar.js"), &js("*.js"), &opts("{}")).unwrap());
    assert!(!matcher::match_base(&js("foo/bar.js"), &js("*.md"), &opts("{}")).unwrap());
    assert!(matcher::match_base(
        &js("foo\\bar.js"),
        &js("bar.js"),
        &opts(r#"{"windows":true}"#)
    )
    .unwrap());
}

#[test]
fn should_answer_what_the_regular_expression_captured() {
    let mut matcher = matcher::matcher(&Patterns::One(js("*.js")), &opts(r#"{"capture":true}"#))
        .expect("the pattern should compile");
    match matcher.match_result(&js("a.js")).unwrap() {
        MatchResult::Result(outcome) => {
            assert!(outcome.is_match);
            assert_eq!(outcome.output.to_utf8(), "a.js");
            match outcome.matched {
                Match::Exec(Some(captures)) => {
                    assert_eq!(captures[0], Some((0, 4)));
                    assert_eq!(captures[1], Some((0, 1)));
                }
                other => panic!("the match is {other:?}"),
            }
        }
        MatchResult::Boolean(_) => panic!("one pattern answers a result"),
    }
}

#[test]
fn should_report_every_result_to_the_callbacks() {
    let seen: Rc<RefCell<Vec<String>>> = Rc::new(RefCell::new(Vec::new()));
    let log = |kind: &'static str| {
        let seen = Rc::clone(&seen);
        Rc::new(move |info: &CallbackInfo| {
            seen.borrow_mut()
                .push(format!("{kind}:{}:{}", info.input, info.is_match));
        }) as picomatch::options::Callback
    };
    let mut options = opts(r#"{"ignore":"b*"}"#);
    options.on_result = Some(log("result"));
    options.on_ignore = Some(log("ignore"));
    options.on_match = Some(log("match"));

    let mut matcher =
        matcher::matcher(&Patterns::One(js("*")), &options).expect("the pattern should compile");
    for input in ["a", "bb", ""] {
        matcher.is_match(&js(input)).unwrap();
    }

    assert_eq!(
        seen.borrow().as_slice(),
        [
            "result:a:true",
            "match:a:true",
            "result:bb:true",
            "ignore:bb:true",
            "result::false",
        ]
    );
}

#[test]
fn should_use_posix_paths_only_by_default() {
    assert!(is_match("a/b", "a/**"));
    assert!(!is_match("a\\b", "a/**"));
}

#[test]
fn should_still_be_manually_configurable_to_accept_non_posix_paths() {
    assert!(is_match_with("a\\b", "a/**", r#"{"windows":true}"#));
    assert!(is_match_with("a/b", "a/**", r#"{"windows":true}"#));
}

#[test]
fn should_support_a_custom_function_for_expanding_ranges_in_brace_patterns() {
    // The command and the library name the two expansions the tests use.
    assert!(is_match_with(
        "a/c",
        "a/{a..c}",
        r#"{"expandRange":"group"}"#
    ));
    assert!(!is_match_with(
        "a/z",
        "a/{a..c}",
        r#"{"expandRange":"group"}"#
    ));
    assert!(is_match_with(
        "a/c",
        "a/{a..c}",
        r#"{"expandRange":"alternate"}"#
    ));
    assert!(!is_match_with(
        "a/b",
        "a/{a..c}",
        r#"{"expandRange":"alternate"}"#
    ));
    // The options are handed to the function after the values of the range, so
    // a range of one value sees them in place of the one it is missing.
    assert_eq!(
        make_re_source_with("{\\..A}", r#"{"expandRange":"group"}"#),
        "^(?:([A-[object Object]]))$"
    );
    assert_eq!(
        make_re_source_with("{..}", r#"{"expandRange":"alternate"}"#),
        "^(?:([object Object]|undefined))$"
    );
}

#[test]
fn should_match_the_string_returned_by_options_format() {
    // `format: "slashes"` is the function the test suite hands to the option.
    let options = r#"{"format":"slashes","strictSlashes":true}"#;
    assert!(!is_match_with("./.a", "*.a", options));
    assert!(!is_match_with("./.a", "./*.a", options));
    assert!(!is_match_with("./.a", "a/**/z/*.md", options));
    assert!(!is_match_with(
        "./a/b/c/d/e/z/c.md",
        "./a/**/j/**/z/*.md",
        options
    ));
    assert!(is_match_with("./.a", "./.a", options));
    assert!(is_match_with("./a/b/c.md", "a/**/*.md", options));
    assert!(is_match_with("./a/b/c/d/e/z/c.md", "**/*.md", options));
    assert!(is_match_with(".a", "./.a", options));
    assert!(is_match_with("./a", "*", options));
    assert!(is_match_with("./foo/bar.js", "**/foo/**", options));
    assert!(is_match_with(".\\foo\\bar.js", "./**/foo/**", options));
    assert_eq!(
        match_all_with(
            &[
                "a",
                "./a",
                "b",
                "a/a",
                "./a/b",
                "a/c",
                "./a/x",
                "./a/a/a",
                "a/a/b",
                "./a/a/a/a",
                "./a/a/a/a/a",
                "x/y",
                "./z/z"
            ],
            "*",
            options
        ),
        ["a", "b"]
    );
    assert_eq!(
        match_all_with(&["a/a", "./a/b", "a/c", "./a/x"], "a/*", options),
        ["a/a", "a/b", "a/c", "a/x"]
    );
}

#[test]
fn should_support_long_escape_sequences() {
    let escapes = "\\".repeat(65500);
    assert!(is_match("\\A", &format!("{escapes}A")));
    assert!(is_match("A", &format!("!{escapes}A")));
    assert!(is_match("A", &format!("!({escapes}A)")));
    assert!(!is_match("A", &format!("[!({escapes}A")));
}

#[test]
fn should_throw_an_error_when_the_pattern_is_too_long() {
    assert_eq!(
        matcher_error(&"*".repeat(65537), "{}"),
        "Input length: 65537, exceeds maximum allowed length: 65536"
    );
    let escapes = "\\".repeat(65536);
    assert_eq!(
        matcher_error(&format!("!({escapes}A)"), "{}"),
        "Input length: 65540, exceeds maximum allowed length: 65536"
    );
    let escapes = "\\".repeat(500);
    assert_eq!(
        matcher_error(&format!("!({escapes}A)"), r#"{"maxLength":499}"#),
        "Input length: 504, exceeds maximum allowed length: 499"
    );
}

#[test]
fn should_be_able_to_accept_object_instance_properties() {
    assert!(is_match("constructor", "constructor"));
    assert!(is_match("__proto__", "__proto__"));
    assert!(is_match("toString", "toString"));
}

#[test]
fn should_not_expose_internal_prototype_properties() {
    assert!(!is_match("f }]", "[[:constructor:]]"));
    assert!(!is_match("a }]", "[[:constructor:]]"));
}

#[test]
fn should_report_a_syntax_error_for_unbalanced_brackets() {
    assert_eq!(
        matcher_error("a[b", r#"{"strictBrackets":true}"#),
        "Missing closing: \"]\" - use \"\\\\]\" to match literal characters"
    );
    assert_eq!(
        matcher_error("a)b", r#"{"strictBrackets":true}"#),
        "Missing opening: \"(\" - use \"\\\\(\" to match literal characters"
    );
}
