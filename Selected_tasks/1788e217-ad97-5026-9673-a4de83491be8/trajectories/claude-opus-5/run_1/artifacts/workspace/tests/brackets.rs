// SPDX-License-Identifier: MIT
// Copyright (c) 2017-present, Jon Schlinkert.

//! Ported from test/brackets.js of the JavaScript library.

mod support;

use support::*;

#[test]
fn should_support_stars_following_brackets() {
    assert!(is_match("a", "[a]*"));
    assert!(is_match("aa", "[a]*"));
    assert!(is_match("aaa", "[a]*"));
    assert!(is_match("az", "[a-z]*"));
    assert!(is_match("zzz", "[a-z]*"));
}

#[test]
fn should_match_slashes_defined_in_brackets() {
    assert!(is_match("foo/bar", "foo[/]bar"));
    assert!(is_match("foo/bar/", "foo[/]bar[/]"));
    assert!(is_match("foo/bar/baz", "foo[/]bar[/]baz"));
}

#[test]
fn should_not_match_slashes_following_brackets() {
    assert!(!is_match("a/b", "[a]*"));
}

#[test]
fn should_negate_a_bracket_expression_with_a_leading() {
    assert!(!is_match("a", "[!abc]"));
    assert!(!is_match("b", "[!abc]"));
    assert!(!is_match("c", "[!abc]"));
    assert!(is_match("d", "[!abc]"));
    assert!(is_match("x", "[!abc]"));
}

#[test]
fn should_negate_ranges_with_a_leading() {
    assert!(!is_match("a", "[!a-c]"));
    assert!(!is_match("c", "[!a-c]"));
    assert!(is_match("d", "[!a-c]"));
}

#[test]
fn should_support_as_an_alternative_to() {
    assert!(!is_match("a", "[^abc]"));
    assert!(is_match("d", "[^abc]"));
    assert!(!is_match("a", "[^a-c]"));
    assert!(is_match("d", "[^a-c]"));
}

#[test]
fn should_support_negated_brackets_in_larger_patterns() {
    assert!(!is_match("abc", "a[!b]c"));
    assert!(is_match("axc", "a[!b]c"));
    assert!(!is_match("ad", "[!abc]d"));
    assert!(is_match("xd", "[!abc]d"));
}

#[test]
fn should_not_match_slashes_with_negated_brackets() {
    assert!(!is_match("/", "[!a]"));
    assert!(!is_match("a/b", "a[!x]b"));
}

#[test]
fn should_treat_escaped_as_a_literal_character() {
    assert!(is_match("!", "[\\!a]"));
    assert!(is_match("a", "[\\!a]"));
    assert!(!is_match("b", "[\\!a]"));
}

#[test]
fn should_treat_non_leading_as_literal_characters() {
    assert!(is_match("!", "[a!]"));
    assert!(is_match("a", "[a!]"));
    assert!(!is_match("b", "[a!]"));
}

#[test]
fn should_negate_a_literal() {
    assert!(!is_match("!", "[!!]"));
    assert!(is_match("a", "[!!]"));
}

#[test]
fn should_preserve_incomplete_bracket_expressions() {
    assert!(is_match("zx[!]y", "*x[!]y"));
    assert!(is_match("zx!y", "*x[!]y"));
}

#[test]
fn should_negate_a_closing_bracket_when_it_is_first_in_the_class() {
    assert!(!is_match("]", "[!]]"));
    assert!(is_match("a", "[!]]"));
}

#[test]
fn should_negate_brackets_when_options_posix_is_false() {
    assert!(!is_match_with("a", "[!abc]", r#"{"posix":false}"#));
    assert!(is_match_with("d", "[!abc]", r#"{"posix":false}"#));
}

#[test]
fn should_respect_options_literalbrackets() {
    assert!(is_match_with(
        "zx[!a]y",
        "*x[!a]y",
        r#"{"literalBrackets":true}"#
    ));
    assert!(!is_match_with(
        "xby",
        "x[!a]y",
        r#"{"literalBrackets":true}"#
    ));
}

#[test]
fn should_respect_options_nobracket() {
    assert!(is_match_with("zx[!a]y", "*x[!a]y", r#"{"nobracket":true}"#));
    assert!(!is_match_with("xby", "x[!a]y", r#"{"nobracket":true}"#));
}
