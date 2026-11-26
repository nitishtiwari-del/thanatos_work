// SPDX-License-Identifier: MIT
// Copyright (c) 2017-present, Jon Schlinkert.

//! The assertions the fixture extractor could not translate, ported by hand:
//!
//! * `test/braces.js` and `test/options.expandRange.js` pass an `expandRange`
//!   that expands the range with the `fill-range` helper's `toRegex` mode; the
//!   port's `fill` expansion builds the same character-class alternation.
//! * `test/options.onMatch.js` collects the `output` of every match through
//!   `test/support/match.js`; its `onMatch` callback is inert (the library
//!   calls it with one argument, so the `matches` set it expects is undefined),
//!   so what the assertions test is the `format` option together with the
//!   match helper.
//! * `test/options.ignore.js` compares against a `.sort()`ed expectation,
//!   which the extractor did not translate.

mod support;

use support::{check_match_outputs, check_tokens, run_case, Case, Pat, V};

const FILL: &[(&str, V)] = &[("expandRange", V::S("fill"))];
const STRIPDOT: &[(&str, V)] = &[("format", V::S("stripdot"))];

/// `test/braces.js`: "should match special chars and expand ranges in
/// parentheses", with `expandRange = (a, b) => \`(\\${fill(a, b, { toRegex: true })})\``.
#[test]
fn braces_expand_ranges_in_parentheses() {
    let cases = [
        ("foo/bar - 1", "*/* {4..10}", false),
        ("foo/bar - copy (1)", "*/* - * \\({4..10}\\)", false),
        ("foo/bar (1)", "*/* \\({4..10}\\)", false),
        ("foo/bar (4)", "*/* \\({4..10}\\)", true),
        ("foo/bar (7)", "*/* \\({4..10}\\)", true),
        ("foo/bar (42)", "*/* \\({4..10}\\)", false),
        ("foo/bar (42)", "*/* \\({4..43}\\)", true),
        ("foo/bar - copy [1]", "*/* \\[{0..5}\\]", true),
        ("foo/bar - foo + bar - copy [1]", "*/* \\[{0..5}\\]", true),
        ("foo/bar - 1", "*/* \\({4..10}\\)", false),
        ("foo/bar - copy (1)", "*/* \\({4..10}\\)", false),
        ("foo/bar (1)", "*/* \\({4..10}\\)", false),
        ("foo/bar (4)", "*/* \\({4..10}\\)", true),
        ("foo/bar (7)", "*/* \\({4..10}\\)", true),
        ("foo/bar (42)", "*/* \\({4..10}\\)", false),
        ("foo/bar - copy [1]", "*/* \\({4..10}\\)", false),
        ("foo/bar - foo + bar - copy [1]", "*/* \\({4..10}\\)", false),
    ];
    for (input, pattern, expected) in cases {
        run_case(&Case {
            input,
            patterns: Pat::S(pattern),
            options: FILL,
            expected,
        });
    }
}

/// `test/options.expandRange.js`: the range expanded with `fill-range`'s
/// `toRegex` mode, the one assertion of that file the extractor skipped.
#[test]
fn options_expand_range_fill() {
    let cases = [("a/99", "a/{1..100}", true)];
    for (input, pattern, expected) in cases {
        run_case(&Case {
            input,
            patterns: Pat::S(pattern),
            options: FILL,
            expected,
        });
    }
}

/// `test/options.onMatch.js`: the `match(fixtures, pattern, options())`
/// assertions. The `options()` helper is `{ format, onMatch }`, with the
/// `format` that strips a leading `./`.
#[test]
fn options_on_match_match_helper() {
    let fixtures = [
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
        "./z/z",
    ];
    let cases = [
        ("*", vec!["a", "b"]),
        (
            "**/a/**",
            vec![
                "a",
                "a/a",
                "a/c",
                "a/b",
                "a/x",
                "a/a/a",
                "a/a/b",
                "a/a/a/a",
                "a/a/a/a/a",
            ],
        ),
        ("*/*", vec!["a/a", "a/b", "a/c", "a/x", "x/y", "z/z"]),
        ("*/*/*", vec!["a/a/a", "a/a/b"]),
        ("*/*/*/*", vec!["a/a/a/a"]),
        ("*/*/*/*/*", vec!["a/a/a/a/a"]),
        ("./*", vec!["a", "b"]),
        (
            "./**/a/**",
            vec![
                "a",
                "a/a",
                "a/b",
                "a/c",
                "a/x",
                "a/a/a",
                "a/a/b",
                "a/a/a/a",
                "a/a/a/a/a",
            ],
        ),
        ("./a/*/a", vec!["a/a/a"]),
        ("a/*", vec!["a/a", "a/b", "a/c", "a/x"]),
        ("a/*/*", vec!["a/a/a", "a/a/b"]),
        ("a/*/*/*", vec!["a/a/a/a"]),
        ("a/*/*/*/*", vec!["a/a/a/a/a"]),
        ("a/*/a", vec!["a/a/a"]),
    ];
    for (pattern, expected) in cases {
        let expected: &[&str] = &expected;
        // `equal` of that file sorts both sides before comparing.
        check_match_outputs(&fixtures, &Pat::S(pattern), STRIPDOT, expected, true);
    }
}

/// `test/options.ignore.js`: the two assertions whose expectation ends in
/// `.sort()`.
#[test]
fn options_ignore_sorted_expectations() {
    let globs = [
        ".a",
        ".a/a",
        ".a/a/a",
        ".a/a/a/a",
        "a",
        "a/.a",
        "a/a",
        "a/a/.a",
        "a/a/a",
        "a/a/a/a",
        "a/a/a/a/a",
        "a/a/b",
        "a/b",
        "a/b/c",
        "a/c",
        "a/x",
        "b",
        "b/b/b",
        "b/b/c",
        "c/c/c",
        "e/f/g",
        "h/i/a",
        "x/x/x",
        "x/y",
        "z/z",
        "z/z/z",
    ];
    let dot_opts: &[(&str, V)] = &[
        ("ignore", V::A(&[V::S("a/**")])),
        ("strictSlashes", V::B(true)),
        ("dot", V::B(true)),
    ];
    check_match_outputs(
        &globs,
        &Pat::S("*/*"),
        dot_opts,
        &[".a/a", "x/y", "z/z"],
        false,
    );
    check_match_outputs(
        &globs,
        &Pat::S("*/*/*"),
        dot_opts,
        &[
            ".a/a/a", "b/b/b", "b/b/c", "c/c/c", "e/f/g", "h/i/a", "x/x/x", "z/z/z",
        ],
        false,
    );
}

/// A brace without a comma and without a range is not an expansion: the parser
/// rewinds it and emits the braces as literals, keeping the escaped characters
/// of the member (`lib/parse.js` turns the open and close tokens into `\{` and
/// `\}` and re-emits the outputs of the tokens it collected). The assertions
/// are the reference's answers.
#[test]
fn single_member_braces_are_literals() {
    let cases = [
        ("{abc}", "abc", false),
        ("{abc}", "{abc}", true),
        ("{a\\,b}", "{a,b}", true),
        ("{a\\,b}", "a,b", false),
        ("{a\\,b}", "ab", false),
        ("{a\\,b,c}", "a,b", true),
        ("{a\\,b,c}", "c", true),
        ("{a\\,b,c}", "a\\,b", false),
        ("x{a\\,b}y", "x{a,b}y", true),
        ("x{a\\,b}y", "xa,by", false),
        ("{\\{a}", "{a", false),
        ("{a\\}b}", "a}b", false),
        ("{*}", "abc", false),
        ("{*}", "{abc}", true),
        ("{[a]}", "[a]", false),
        ("{[a]}", "a", false),
        ("{a{b}c}", "{a{b}c}", true),
    ];
    for (patterns, input, expected) in cases {
        run_case(&Case {
            input,
            patterns: Pat::S(patterns),
            options: &[],
            expected,
        });
    }
}

/// The same brace, parsed: the rewind must leave the literal braces and the
/// escaped member in the output.
#[test]
fn single_member_braces_parse_to_literal_tokens() {
    check_tokens(
        "{a\\,b}",
        &[],
        &[
            ("bos", ""),
            ("brace", "\\{"),
            ("text", "a\\,b"),
            ("brace", "\\}"),
        ],
    );
    check_tokens(
        "{abc}",
        &[],
        &[
            ("bos", ""),
            ("brace", "\\{"),
            ("text", "abc"),
            ("brace", "\\}"),
        ],
    );
}
