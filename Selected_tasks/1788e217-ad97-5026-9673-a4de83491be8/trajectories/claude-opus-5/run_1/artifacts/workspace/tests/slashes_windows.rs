// SPDX-License-Identifier: MIT
// Copyright (c) 2017-present, Jon Schlinkert.

//! Ported from test/slashes-windows.js of the JavaScript library.

mod support;

use support::*;

#[test]
fn should_match_windows_path_separators_with_a_string_literal() {
    assert!(!is_match_with("a\\a", "(a/b)", r#"{"windows":true}"#));
    assert!(is_match_with("a\\b", "(a/b)", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\c", "(a/b)", r#"{"windows":true}"#));
    assert!(!is_match_with("b\\a", "(a/b)", r#"{"windows":true}"#));
    assert!(!is_match_with("b\\b", "(a/b)", r#"{"windows":true}"#));
    assert!(!is_match_with("b\\c", "(a/b)", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\a", "a/b", r#"{"windows":true}"#));
    assert!(is_match_with("a\\b", "a/b", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\c", "a/b", r#"{"windows":true}"#));
    assert!(!is_match_with("b\\a", "a/b", r#"{"windows":true}"#));
    assert!(!is_match_with("b\\b", "a/b", r#"{"windows":true}"#));
    assert!(!is_match_with("b\\c", "a/b", r#"{"windows":true}"#));
}

#[test]
fn should_not_match_literal_backslashes_with_literal_forward_slashes_when() {
    assert!(!is_match_with("a\\a", "a\\b", r#"{"windows":false}"#));
    assert!(is_match_with("a\\b", "a\\b", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\c", "a\\b", r#"{"windows":false}"#));
    assert!(!is_match_with("b\\a", "a\\b", r#"{"windows":false}"#));
    assert!(!is_match_with("b\\b", "a\\b", r#"{"windows":false}"#));
    assert!(!is_match_with("b\\c", "a\\b", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\a", "a/b", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\b", "a/b", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\c", "a/b", r#"{"windows":false}"#));
    assert!(!is_match_with("b\\a", "a/b", r#"{"windows":false}"#));
    assert!(!is_match_with("b\\b", "a/b", r#"{"windows":false}"#));
    assert!(!is_match_with("b\\c", "a/b", r#"{"windows":false}"#));
}

#[test]
fn should_match_an_array_of_literal_strings() {
    assert!(!is_match_with("a\\a", "(a/b)", r#"{"windows":true}"#));
    assert!(is_match_with("a\\b", "(a/b)", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\c", "(a/b)", r#"{"windows":true}"#));
    assert!(!is_match_with("b\\a", "(a/b)", r#"{"windows":true}"#));
    assert!(!is_match_with("b\\b", "(a/b)", r#"{"windows":true}"#));
    assert!(!is_match_with("b\\c", "(a/b)", r#"{"windows":true}"#));
}

#[test]
fn should_not_match_backslashes_with_forward_slashes_when_windows_is_disa() {
    assert!(!is_match_with("a\\a", "a/(a|c)", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\b", "a/(a|c)", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\c", "a/(a|c)", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\a", "a/(a|b|c)", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\b", "a/(a|b|c)", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\c", "a/(a|b|c)", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\a", "(a\\b)", r#"{"windows":false}"#));
    assert!(is_match_with("a\\b", "(a\\\\b)", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\c", "(a\\b)", r#"{"windows":false}"#));
    assert!(!is_match_with("b\\a", "(a\\b)", r#"{"windows":false}"#));
    assert!(!is_match_with("b\\b", "(a\\b)", r#"{"windows":false}"#));
    assert!(!is_match_with("b\\c", "(a\\b)", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\a", "(a/b)", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\b", "(a/b)", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\c", "(a/b)", r#"{"windows":false}"#));
    assert!(!is_match_with("b\\a", "(a/b)", r#"{"windows":false}"#));
    assert!(!is_match_with("b\\b", "(a/b)", r#"{"windows":false}"#));
    assert!(!is_match_with("b\\c", "(a/b)", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\a", "a/c", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\b", "a/c", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\c", "a/c", r#"{"windows":false}"#));
    assert!(!is_match_with("b\\a", "a/c", r#"{"windows":false}"#));
    assert!(!is_match_with("b\\b", "a/c", r#"{"windows":false}"#));
    assert!(!is_match_with("b\\c", "a/c", r#"{"windows":false}"#));
}

#[test]
fn should_match_backslashes_when_followed_by_regex_logical_or() {
    assert!(is_match_with("a\\a", "a/(a|c)", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\b", "a/(a|c)", r#"{"windows":true}"#));
    assert!(is_match_with("a\\c", "a/(a|c)", r#"{"windows":true}"#));
    assert!(is_match_with("a\\a", "a/(a|b|c)", r#"{"windows":true}"#));
    assert!(is_match_with("a\\b", "a/(a|b|c)", r#"{"windows":true}"#));
    assert!(is_match_with("a\\c", "a/(a|b|c)", r#"{"windows":true}"#));
}

#[test]
fn should_support_matching_backslashes_with_regex_ranges() {
    assert!(!is_match_with("a\\a", "a/[b-c]", r#"{"windows":true}"#));
    assert!(is_match_with("a\\b", "a/[b-c]", r#"{"windows":true}"#));
    assert!(is_match_with("a\\c", "a/[b-c]", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\x\\y", "a/[b-c]", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\x", "a/[b-c]", r#"{"windows":true}"#));
    assert!(is_match_with("a\\a", "a/[a-z]", r#"{"windows":true}"#));
    assert!(is_match_with("a\\b", "a/[a-z]", r#"{"windows":true}"#));
    assert!(is_match_with("a\\c", "a/[a-z]", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\x\\y", "a/[a-z]", r#"{"windows":true}"#));
    assert!(is_match_with("a\\x\\y", "a/[a-z]/y", r#"{"windows":true}"#));
    assert!(is_match_with("a\\x", "a/[a-z]", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\a", "a/[b-c]", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\b", "a/[b-c]", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\c", "a/[b-c]", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\x\\y", "a/[b-c]", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\x", "a/[b-c]", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\a", "a/[a-z]", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\b", "a/[a-z]", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\c", "a/[a-z]", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\x\\y", "a/[a-z]", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\x", "a/[a-z]", r#"{"windows":false}"#));
}

#[test]
fn should_not_match_slashes_with_single_stars() {
    assert!(is_match_with("a", "*", r#"{"windows":true}"#));
    assert!(is_match_with("b", "*", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\a", "*", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\b", "*", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\c", "*", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\x", "*", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\a\\a", "*", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\a\\b", "*", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\a\\a\\a", "*", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\a\\a\\a\\a", "*", r#"{"windows":true}"#));
    assert!(!is_match_with("x\\y", "*", r#"{"windows":true}"#));
    assert!(!is_match_with("z\\z", "*", r#"{"windows":true}"#));
    assert!(!is_match_with("a", "*/*", r#"{"windows":true}"#));
    assert!(!is_match_with("b", "*/*", r#"{"windows":true}"#));
    assert!(is_match_with("a\\a", "*/*", r#"{"windows":true}"#));
    assert!(is_match_with("a\\b", "*/*", r#"{"windows":true}"#));
    assert!(is_match_with("a\\c", "*/*", r#"{"windows":true}"#));
    assert!(is_match_with("a\\x", "*/*", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\a\\a", "*/*", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\a\\b", "*/*", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\a\\a\\a", "*/*", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "a\\a\\a\\a\\a",
        "*/*",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with("x\\y", "*/*", r#"{"windows":true}"#));
    assert!(is_match_with("z\\z", "*/*", r#"{"windows":true}"#));
    assert!(!is_match_with("a", "*/*/*", r#"{"windows":true}"#));
    assert!(!is_match_with("b", "*/*/*", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\a", "*/*/*", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\b", "*/*/*", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\c", "*/*/*", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\x", "*/*/*", r#"{"windows":true}"#));
    assert!(is_match_with("a\\a\\a", "*/*/*", r#"{"windows":true}"#));
    assert!(is_match_with("a\\a\\b", "*/*/*", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\a\\a\\a", "*/*/*", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "a\\a\\a\\a\\a",
        "*/*/*",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with("x\\y", "*/*/*", r#"{"windows":true}"#));
    assert!(!is_match_with("z\\z", "*/*/*", r#"{"windows":true}"#));
    assert!(!is_match_with("a", "*/*/*/*", r#"{"windows":true}"#));
    assert!(!is_match_with("b", "*/*/*/*", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\a", "*/*/*/*", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\b", "*/*/*/*", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\c", "*/*/*/*", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\x", "*/*/*/*", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\a\\a", "*/*/*/*", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\a\\b", "*/*/*/*", r#"{"windows":true}"#));
    assert!(is_match_with(
        "a\\a\\a\\a",
        "*/*/*/*",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "a\\a\\a\\a\\a",
        "*/*/*/*",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with("x\\y", "*/*/*/*", r#"{"windows":true}"#));
    assert!(!is_match_with("z\\z", "*/*/*/*", r#"{"windows":true}"#));
    assert!(!is_match_with("a", "*/*/*/*/*", r#"{"windows":true}"#));
    assert!(!is_match_with("b", "*/*/*/*/*", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\a", "*/*/*/*/*", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\b", "*/*/*/*/*", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\c", "*/*/*/*/*", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\x", "*/*/*/*/*", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "a\\a\\a",
        "*/*/*/*/*",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "a\\a\\b",
        "*/*/*/*/*",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "a\\a\\a\\a",
        "*/*/*/*/*",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "a\\a\\a\\a\\a",
        "*/*/*/*/*",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with("x\\y", "*/*/*/*/*", r#"{"windows":true}"#));
    assert!(!is_match_with("z\\z", "*/*/*/*/*", r#"{"windows":true}"#));
    assert!(!is_match_with("a", "a/*", r#"{"windows":true}"#));
    assert!(!is_match_with("b", "a/*", r#"{"windows":true}"#));
    assert!(is_match_with("a\\a", "a/*", r#"{"windows":true}"#));
    assert!(is_match_with("a\\b", "a/*", r#"{"windows":true}"#));
    assert!(is_match_with("a\\c", "a/*", r#"{"windows":true}"#));
    assert!(is_match_with("a\\x", "a/*", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\a\\a", "a/*", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\a\\b", "a/*", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\a\\a\\a", "a/*", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "a\\a\\a\\a\\a",
        "a/*",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with("x\\y", "a/*", r#"{"windows":true}"#));
    assert!(!is_match_with("z\\z", "a/*", r#"{"windows":true}"#));
    assert!(!is_match_with("a", "a/*/*", r#"{"windows":true}"#));
    assert!(!is_match_with("b", "a/*/*", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\a", "a/*/*", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\b", "a/*/*", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\c", "a/*/*", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\x", "a/*/*", r#"{"windows":true}"#));
    assert!(is_match_with("a\\a\\a", "a/*/*", r#"{"windows":true}"#));
    assert!(is_match_with("a\\a\\b", "a/*/*", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\a\\a\\a", "a/*/*", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "a\\a\\a\\a\\a",
        "a/*/*",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with("x\\y", "a/*/*", r#"{"windows":true}"#));
    assert!(!is_match_with("z\\z", "a/*/*", r#"{"windows":true}"#));
    assert!(!is_match_with("a", "a/*/*/*", r#"{"windows":true}"#));
    assert!(!is_match_with("b", "a/*/*/*", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\a", "a/*/*/*", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\b", "a/*/*/*", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\c", "a/*/*/*", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\x", "a/*/*/*", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\a\\a", "a/*/*/*", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\a\\b", "a/*/*/*", r#"{"windows":true}"#));
    assert!(is_match_with(
        "a\\a\\a\\a",
        "a/*/*/*",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "a\\a\\a\\a\\a",
        "a/*/*/*",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with("x\\y", "a/*/*/*", r#"{"windows":true}"#));
    assert!(!is_match_with("z\\z", "a/*/*/*", r#"{"windows":true}"#));
    assert!(!is_match_with("a", "a/*/*/*/*", r#"{"windows":true}"#));
    assert!(!is_match_with("b", "a/*/*/*/*", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\a", "a/*/*/*/*", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\b", "a/*/*/*/*", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\c", "a/*/*/*/*", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\x", "a/*/*/*/*", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "a\\a\\a",
        "a/*/*/*/*",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "a\\a\\b",
        "a/*/*/*/*",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "a\\a\\a\\a",
        "a/*/*/*/*",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "a\\a\\a\\a\\a",
        "a/*/*/*/*",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with("x\\y", "a/*/*/*/*", r#"{"windows":true}"#));
    assert!(!is_match_with("z\\z", "a/*/*/*/*", r#"{"windows":true}"#));
    assert!(!is_match_with("a", "a/*/a", r#"{"windows":true}"#));
    assert!(!is_match_with("b", "a/*/a", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\a", "a/*/a", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\b", "a/*/a", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\c", "a/*/a", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\x", "a/*/a", r#"{"windows":true}"#));
    assert!(is_match_with("a\\a\\a", "a/*/a", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\a\\b", "a/*/a", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\a\\a\\a", "a/*/a", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "a\\a\\a\\a\\a",
        "a/*/a",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with("x\\y", "a/*/a", r#"{"windows":true}"#));
    assert!(!is_match_with("z\\z", "a/*/a", r#"{"windows":true}"#));
    assert!(!is_match_with("a", "a/*/b", r#"{"windows":true}"#));
    assert!(!is_match_with("b", "a/*/b", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\a", "a/*/b", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\b", "a/*/b", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\c", "a/*/b", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\x", "a/*/b", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\a\\a", "a/*/b", r#"{"windows":true}"#));
    assert!(is_match_with("a\\a\\b", "a/*/b", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\a\\a\\a", "a/*/b", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "a\\a\\a\\a\\a",
        "a/*/b",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with("x\\y", "a/*/b", r#"{"windows":true}"#));
    assert!(!is_match_with("z\\z", "a/*/b", r#"{"windows":true}"#));
    assert!(!is_match_with("a", "*/*", r#"{"windows":false}"#));
    assert!(!is_match_with("b", "*/*", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\a", "*/*", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\b", "*/*", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\c", "*/*", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\x", "*/*", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\a\\a", "*/*", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\a\\b", "*/*", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\a\\a\\a", "*/*", r#"{"windows":false}"#));
    assert!(!is_match_with(
        "a\\a\\a\\a\\a",
        "*/*",
        r#"{"windows":false}"#
    ));
    assert!(!is_match_with("x\\y", "*/*", r#"{"windows":false}"#));
    assert!(!is_match_with("z\\z", "*/*", r#"{"windows":false}"#));
    assert!(!is_match_with("a", "*/*/*", r#"{"windows":false}"#));
    assert!(!is_match_with("b", "*/*/*", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\a", "*/*/*", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\b", "*/*/*", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\c", "*/*/*", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\x", "*/*/*", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\a\\a", "*/*/*", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\a\\b", "*/*/*", r#"{"windows":false}"#));
    assert!(!is_match_with(
        "a\\a\\a\\a",
        "*/*/*",
        r#"{"windows":false}"#
    ));
    assert!(!is_match_with(
        "a\\a\\a\\a\\a",
        "*/*/*",
        r#"{"windows":false}"#
    ));
    assert!(!is_match_with("x\\y", "*/*/*", r#"{"windows":false}"#));
    assert!(!is_match_with("z\\z", "*/*/*", r#"{"windows":false}"#));
    assert!(!is_match_with("a", "*/*/*/*", r#"{"windows":false}"#));
    assert!(!is_match_with("b", "*/*/*/*", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\a", "*/*/*/*", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\b", "*/*/*/*", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\c", "*/*/*/*", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\x", "*/*/*/*", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\a\\a", "*/*/*/*", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\a\\b", "*/*/*/*", r#"{"windows":false}"#));
    assert!(!is_match_with(
        "a\\a\\a\\a",
        "*/*/*/*",
        r#"{"windows":false}"#
    ));
    assert!(!is_match_with(
        "a\\a\\a\\a\\a",
        "*/*/*/*",
        r#"{"windows":false}"#
    ));
    assert!(!is_match_with("x\\y", "*/*/*/*", r#"{"windows":false}"#));
    assert!(!is_match_with("z\\z", "*/*/*/*", r#"{"windows":false}"#));
    assert!(!is_match_with("a", "*/*/*/*/*", r#"{"windows":false}"#));
    assert!(!is_match_with("b", "*/*/*/*/*", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\a", "*/*/*/*/*", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\b", "*/*/*/*/*", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\c", "*/*/*/*/*", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\x", "*/*/*/*/*", r#"{"windows":false}"#));
    assert!(!is_match_with(
        "a\\a\\a",
        "*/*/*/*/*",
        r#"{"windows":false}"#
    ));
    assert!(!is_match_with(
        "a\\a\\b",
        "*/*/*/*/*",
        r#"{"windows":false}"#
    ));
    assert!(!is_match_with(
        "a\\a\\a\\a",
        "*/*/*/*/*",
        r#"{"windows":false}"#
    ));
    assert!(!is_match_with(
        "a\\a\\a\\a\\a",
        "*/*/*/*/*",
        r#"{"windows":false}"#
    ));
    assert!(!is_match_with("x\\y", "*/*/*/*/*", r#"{"windows":false}"#));
    assert!(!is_match_with("z\\z", "*/*/*/*/*", r#"{"windows":false}"#));
    assert!(!is_match_with("a", "a/*", r#"{"windows":false}"#));
    assert!(!is_match_with("b", "a/*", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\a", "a/*", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\b", "a/*", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\c", "a/*", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\x", "a/*", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\a\\a", "a/*", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\a\\b", "a/*", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\a\\a\\a", "a/*", r#"{"windows":false}"#));
    assert!(!is_match_with(
        "a\\a\\a\\a\\a",
        "a/*",
        r#"{"windows":false}"#
    ));
    assert!(!is_match_with("x\\y", "a/*", r#"{"windows":false}"#));
    assert!(!is_match_with("z\\z", "a/*", r#"{"windows":false}"#));
    assert!(!is_match_with("a", "a/*/*", r#"{"windows":false}"#));
    assert!(!is_match_with("b", "a/*/*", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\a", "a/*/*", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\b", "a/*/*", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\c", "a/*/*", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\x", "a/*/*", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\a\\a", "a/*/*", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\a\\b", "a/*/*", r#"{"windows":false}"#));
    assert!(!is_match_with(
        "a\\a\\a\\a",
        "a/*/*",
        r#"{"windows":false}"#
    ));
    assert!(!is_match_with(
        "a\\a\\a\\a\\a",
        "a/*/*",
        r#"{"windows":false}"#
    ));
    assert!(!is_match_with("x\\y", "a/*/*", r#"{"windows":false}"#));
    assert!(!is_match_with("z\\z", "a/*/*", r#"{"windows":false}"#));
    assert!(!is_match_with("a", "a/*/*/*", r#"{"windows":false}"#));
    assert!(!is_match_with("b", "a/*/*/*", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\a", "a/*/*/*", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\b", "a/*/*/*", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\c", "a/*/*/*", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\x", "a/*/*/*", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\a\\a", "a/*/*/*", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\a\\b", "a/*/*/*", r#"{"windows":false}"#));
    assert!(!is_match_with(
        "a\\a\\a\\a",
        "a/*/*/*",
        r#"{"windows":false}"#
    ));
    assert!(!is_match_with(
        "a\\a\\a\\a\\a",
        "a/*/*/*",
        r#"{"windows":false}"#
    ));
    assert!(!is_match_with("x\\y", "a/*/*/*", r#"{"windows":false}"#));
    assert!(!is_match_with("z\\z", "a/*/*/*", r#"{"windows":false}"#));
    assert!(!is_match_with("a", "a/*/*/*/*", r#"{"windows":false}"#));
    assert!(!is_match_with("b", "a/*/*/*/*", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\a", "a/*/*/*/*", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\b", "a/*/*/*/*", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\c", "a/*/*/*/*", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\x", "a/*/*/*/*", r#"{"windows":false}"#));
    assert!(!is_match_with(
        "a\\a\\a",
        "a/*/*/*/*",
        r#"{"windows":false}"#
    ));
    assert!(!is_match_with(
        "a\\a\\b",
        "a/*/*/*/*",
        r#"{"windows":false}"#
    ));
    assert!(!is_match_with(
        "a\\a\\a\\a",
        "a/*/*/*/*",
        r#"{"windows":false}"#
    ));
    assert!(!is_match_with(
        "a\\a\\a\\a\\a",
        "a/*/*/*/*",
        r#"{"windows":false}"#
    ));
    assert!(!is_match_with("x\\y", "a/*/*/*/*", r#"{"windows":false}"#));
    assert!(!is_match_with("z\\z", "a/*/*/*/*", r#"{"windows":false}"#));
    assert!(!is_match_with("a", "a/*/a", r#"{"windows":false}"#));
    assert!(!is_match_with("b", "a/*/a", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\a", "a/*/a", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\b", "a/*/a", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\c", "a/*/a", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\x", "a/*/a", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\a\\a", "a/*/a", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\a\\b", "a/*/a", r#"{"windows":false}"#));
    assert!(!is_match_with(
        "a\\a\\a\\a",
        "a/*/a",
        r#"{"windows":false}"#
    ));
    assert!(!is_match_with(
        "a\\a\\a\\a\\a",
        "a/*/a",
        r#"{"windows":false}"#
    ));
    assert!(!is_match_with("x\\y", "a/*/a", r#"{"windows":false}"#));
    assert!(!is_match_with("z\\z", "a/*/a", r#"{"windows":false}"#));
    assert!(!is_match_with("a", "a/*/b", r#"{"windows":false}"#));
    assert!(!is_match_with("b", "a/*/b", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\a", "a/*/b", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\b", "a/*/b", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\c", "a/*/b", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\x", "a/*/b", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\a\\a", "a/*/b", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\a\\b", "a/*/b", r#"{"windows":false}"#));
    assert!(!is_match_with(
        "a\\a\\a\\a",
        "a/*/b",
        r#"{"windows":false}"#
    ));
    assert!(!is_match_with(
        "a\\a\\a\\a\\a",
        "a/*/b",
        r#"{"windows":false}"#
    ));
    assert!(!is_match_with("x\\y", "a/*/b", r#"{"windows":false}"#));
    assert!(!is_match_with("z\\z", "a/*/b", r#"{"windows":false}"#));
}

#[test]
fn should_support_globstars() {
    assert!(is_match_with("a\\a", "a/**", r#"{"windows":true}"#));
    assert!(is_match_with("a\\b", "a/**", r#"{"windows":true}"#));
    assert!(is_match_with("a\\c", "a/**", r#"{"windows":true}"#));
    assert!(is_match_with("a\\x", "a/**", r#"{"windows":true}"#));
    assert!(is_match_with("a\\x\\y", "a/**", r#"{"windows":true}"#));
    assert!(is_match_with("a\\x\\y\\z", "a/**", r#"{"windows":true}"#));
    assert!(is_match_with("a\\a", "a/**/*", r#"{"windows":true}"#));
    assert!(is_match_with("a\\b", "a/**/*", r#"{"windows":true}"#));
    assert!(is_match_with("a\\c", "a/**/*", r#"{"windows":true}"#));
    assert!(is_match_with("a\\x", "a/**/*", r#"{"windows":true}"#));
    assert!(is_match_with("a\\x\\y", "a/**/*", r#"{"windows":true}"#));
    assert!(is_match_with("a\\x\\y\\z", "a/**/*", r#"{"windows":true}"#));
    assert!(is_match_with("a\\a", "a/**/**/*", r#"{"windows":true}"#));
    assert!(is_match_with("a\\b", "a/**/**/*", r#"{"windows":true}"#));
    assert!(is_match_with("a\\c", "a/**/**/*", r#"{"windows":true}"#));
    assert!(is_match_with("a\\x", "a/**/**/*", r#"{"windows":true}"#));
    assert!(is_match_with("a\\x\\y", "a/**/**/*", r#"{"windows":true}"#));
    assert!(is_match_with(
        "a\\x\\y\\z",
        "a/**/**/*",
        r#"{"windows":true}"#
    ));
}

#[test]
fn should_not_match_backslashes_with_globstars_when_disabled() {
    assert!(!is_match_with("a\\a", "a/**", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\b", "a/**", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\c", "a/**", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\x", "a/**", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\x\\y", "a/**", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\x\\y\\z", "a/**", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\a", "a/**/*", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\b", "a/**/*", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\c", "a/**/*", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\x", "a/**/*", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\x\\y", "a/**/*", r#"{"windows":false}"#));
    assert!(!is_match_with(
        "a\\x\\y\\z",
        "a/**/*",
        r#"{"windows":false}"#
    ));
    assert!(!is_match_with("a\\a", "a/**/**/*", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\b", "a/**/**/*", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\c", "a/**/**/*", r#"{"windows":false}"#));
    assert!(!is_match_with("a\\x", "a/**/**/*", r#"{"windows":false}"#));
    assert!(!is_match_with(
        "a\\x\\y",
        "a/**/**/*",
        r#"{"windows":false}"#
    ));
    assert!(!is_match_with(
        "a\\x\\y\\z",
        "a/**/**/*",
        r#"{"windows":false}"#
    ));
}

#[test]
fn should_work_with_file_extensions() {
    assert!(is_match_with("a.txt", "a*.txt", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\b.txt", "a*.txt", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "a\\x\\y.txt",
        "a*.txt",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "a\\x\\y\\z",
        "a*.txt",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with("a.txt", "a.txt", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\b.txt", "a.txt", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "a\\x\\y.txt",
        "a.txt",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with("a\\x\\y\\z", "a.txt", r#"{"windows":true}"#));
    assert!(!is_match_with("a.txt", "a/**/*.txt", r#"{"windows":true}"#));
    assert!(is_match_with(
        "a\\b.txt",
        "a/**/*.txt",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "a\\x\\y.txt",
        "a/**/*.txt",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "a\\x\\y\\z",
        "a/**/*.txt",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "a.txt",
        "a/**/*.txt",
        r#"{"windows":false}"#
    ));
    assert!(!is_match_with(
        "a\\b.txt",
        "a/**/*.txt",
        r#"{"windows":false}"#
    ));
    assert!(!is_match_with(
        "a\\x\\y.txt",
        "a/**/*.txt",
        r#"{"windows":false}"#
    ));
    assert!(!is_match_with(
        "a\\x\\y\\z",
        "a/**/*.txt",
        r#"{"windows":false}"#
    ));
    assert!(!is_match_with("a.txt", "a/*.txt", r#"{"windows":true}"#));
    assert!(is_match_with("a\\b.txt", "a/*.txt", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "a\\x\\y.txt",
        "a/*.txt",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "a\\x\\y\\z",
        "a/*.txt",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with("a.txt", "a/*.txt", r#"{"windows":false}"#));
    assert!(!is_match_with(
        "a\\b.txt",
        "a/*.txt",
        r#"{"windows":false}"#
    ));
    assert!(!is_match_with(
        "a\\x\\y.txt",
        "a/*.txt",
        r#"{"windows":false}"#
    ));
    assert!(!is_match_with(
        "a\\x\\y\\z",
        "a/*.txt",
        r#"{"windows":false}"#
    ));
    assert!(!is_match_with("a.txt", "a/*/*.txt", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "a\\b.txt",
        "a/*/*.txt",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "a\\x\\y.txt",
        "a/*/*.txt",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "a\\x\\y\\z",
        "a/*/*.txt",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with("a.txt", "a/*/*.txt", r#"{"windows":false}"#));
    assert!(!is_match_with(
        "a\\b.txt",
        "a/*/*.txt",
        r#"{"windows":false}"#
    ));
    assert!(!is_match_with(
        "a\\x\\y.txt",
        "a/*/*.txt",
        r#"{"windows":false}"#
    ));
    assert!(!is_match_with(
        "a\\x\\y\\z",
        "a/*/*.txt",
        r#"{"windows":false}"#
    ));
}

#[test]
fn should_support_negation_patterns() {
    assert!(is_match_with("a", "!a/b", r#"{"windows":true}"#));
    assert!(is_match_with("a\\a", "!a/b", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\b", "!a/b", r#"{"windows":true}"#));
    assert!(is_match_with("a\\c", "!a/b", r#"{"windows":true}"#));
    assert!(is_match_with("b\\a", "!a/b", r#"{"windows":true}"#));
    assert!(is_match_with("b\\b", "!a/b", r#"{"windows":true}"#));
    assert!(is_match_with("b\\c", "!a/b", r#"{"windows":true}"#));
    assert!(is_match_with("a", "!*/c", r#"{"windows":true}"#));
    assert!(is_match_with("a\\a", "!*/c", r#"{"windows":true}"#));
    assert!(is_match_with("a\\b", "!*/c", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\c", "!*/c", r#"{"windows":true}"#));
    assert!(is_match_with("b\\a", "!*/c", r#"{"windows":true}"#));
    assert!(is_match_with("b\\b", "!*/c", r#"{"windows":true}"#));
    assert!(!is_match_with("b\\c", "!*/c", r#"{"windows":true}"#));
    assert!(is_match_with("a", "!a/b", r#"{"windows":true}"#));
    assert!(is_match_with("a\\a", "!a/b", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\b", "!a/b", r#"{"windows":true}"#));
    assert!(is_match_with("a\\c", "!a/b", r#"{"windows":true}"#));
    assert!(is_match_with("b\\a", "!a/b", r#"{"windows":true}"#));
    assert!(is_match_with("b\\b", "!a/b", r#"{"windows":true}"#));
    assert!(is_match_with("b\\c", "!a/b", r#"{"windows":true}"#));
    assert!(is_match_with("a", "!*/c", r#"{"windows":true}"#));
    assert!(is_match_with("a\\a", "!*/c", r#"{"windows":true}"#));
    assert!(is_match_with("a\\b", "!*/c", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\c", "!*/c", r#"{"windows":true}"#));
    assert!(is_match_with("b\\a", "!*/c", r#"{"windows":true}"#));
    assert!(is_match_with("b\\b", "!*/c", r#"{"windows":true}"#));
    assert!(!is_match_with("b\\c", "!*/c", r#"{"windows":true}"#));
    assert!(is_match_with("a", "!a/(b)", r#"{"windows":true}"#));
    assert!(is_match_with("a\\a", "!a/(b)", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\b", "!a/(b)", r#"{"windows":true}"#));
    assert!(is_match_with("a\\c", "!a/(b)", r#"{"windows":true}"#));
    assert!(is_match_with("b\\a", "!a/(b)", r#"{"windows":true}"#));
    assert!(is_match_with("b\\b", "!a/(b)", r#"{"windows":true}"#));
    assert!(is_match_with("b\\c", "!a/(b)", r#"{"windows":true}"#));
    assert!(is_match_with("a", "!(a/b)", r#"{"windows":true}"#));
    assert!(is_match_with("a\\a", "!(a/b)", r#"{"windows":true}"#));
    assert!(!is_match_with("a\\b", "!(a/b)", r#"{"windows":true}"#));
    assert!(is_match_with("a\\c", "!(a/b)", r#"{"windows":true}"#));
    assert!(is_match_with("b\\a", "!(a/b)", r#"{"windows":true}"#));
    assert!(is_match_with("b\\b", "!(a/b)", r#"{"windows":true}"#));
    assert!(is_match_with("b\\c", "!(a/b)", r#"{"windows":true}"#));
}
