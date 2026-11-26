// SPDX-License-Identifier: MIT
// Copyright (c) 2017-present, Jon Schlinkert.

//! Ported from test/slashes-posix.js of the JavaScript library.

mod support;

use support::*;

#[test]
fn should_match_a_literal_string() {
    assert!(!is_match("a/a", "(a/b)"));
    assert!(is_match("a/b", "(a/b)"));
    assert!(!is_match("a/c", "(a/b)"));
    assert!(!is_match("b/a", "(a/b)"));
    assert!(!is_match("b/b", "(a/b)"));
    assert!(!is_match("b/c", "(a/b)"));
    assert!(!is_match("a/a", "a/b"));
    assert!(is_match("a/b", "a/b"));
    assert!(!is_match("a/c", "a/b"));
    assert!(!is_match("b/a", "a/b"));
    assert!(!is_match("b/b", "a/b"));
    assert!(!is_match("b/c", "a/b"));
}

#[test]
fn should_match_an_array_of_literal_strings() {
    assert!(!is_match("a/a", "a/b"));
    assert!(is_match("a/b", "a/b"));
    assert!(!is_match("a/c", "a/b"));
    assert!(!is_match("b/a", "a/b"));
    assert!(!is_match("b/b", "a/b"));
    assert!(is_match("b/b", "b/b"));
    assert!(!is_match("b/c", "a/b"));
}

#[test]
fn should_support_regex_logical_or() {
    assert!(is_match("a/a", "a/(a|c)"));
    assert!(!is_match("a/b", "a/(a|c)"));
    assert!(is_match("a/c", "a/(a|c)"));
    assert!(is_match("a/a", "a/(a|b|c)"));
    assert!(is_match("a/b", "a/(a|b|c)"));
    assert!(is_match("a/c", "a/(a|b|c)"));
}

#[test]
fn should_support_regex_ranges() {
    assert!(!is_match("a/a", "a/[b-c]"));
    assert!(is_match("a/b", "a/[b-c]"));
    assert!(is_match("a/c", "a/[b-c]"));
    assert!(is_match("a/a", "a/[a-z]"));
    assert!(is_match("a/b", "a/[a-z]"));
    assert!(is_match("a/c", "a/[a-z]"));
    assert!(!is_match("a/x/y", "a/[a-z]"));
    assert!(is_match("a/x", "a/[a-z]"));
}

#[test]
fn should_support_single_globs() {
    assert!(is_match("a", "*"));
    assert!(is_match("b", "*"));
    assert!(!is_match("a/a", "*"));
    assert!(!is_match("a/b", "*"));
    assert!(!is_match("a/c", "*"));
    assert!(!is_match("a/x", "*"));
    assert!(!is_match("a/a/a", "*"));
    assert!(!is_match("a/a/b", "*"));
    assert!(!is_match("a/a/a/a", "*"));
    assert!(!is_match("a/a/a/a/a", "*"));
    assert!(!is_match("x/y", "*"));
    assert!(!is_match("z/z", "*"));
    assert!(!is_match("a", "*/*"));
    assert!(!is_match("b", "*/*"));
    assert!(is_match("a/a", "*/*"));
    assert!(is_match("a/b", "*/*"));
    assert!(is_match("a/c", "*/*"));
    assert!(is_match("a/x", "*/*"));
    assert!(!is_match("a/a/a", "*/*"));
    assert!(!is_match("a/a/b", "*/*"));
    assert!(!is_match("a/a/a/a", "*/*"));
    assert!(!is_match("a/a/a/a/a", "*/*"));
    assert!(is_match("x/y", "*/*"));
    assert!(is_match("z/z", "*/*"));
    assert!(!is_match("a", "*/*/*"));
    assert!(!is_match("b", "*/*/*"));
    assert!(!is_match("a/a", "*/*/*"));
    assert!(!is_match("a/b", "*/*/*"));
    assert!(!is_match("a/c", "*/*/*"));
    assert!(!is_match("a/x", "*/*/*"));
    assert!(is_match("a/a/a", "*/*/*"));
    assert!(is_match("a/a/b", "*/*/*"));
    assert!(!is_match("a/a/a/a", "*/*/*"));
    assert!(!is_match("a/a/a/a/a", "*/*/*"));
    assert!(!is_match("x/y", "*/*/*"));
    assert!(!is_match("z/z", "*/*/*"));
    assert!(!is_match("a", "*/*/*/*"));
    assert!(!is_match("b", "*/*/*/*"));
    assert!(!is_match("a/a", "*/*/*/*"));
    assert!(!is_match("a/b", "*/*/*/*"));
    assert!(!is_match("a/c", "*/*/*/*"));
    assert!(!is_match("a/x", "*/*/*/*"));
    assert!(!is_match("a/a/a", "*/*/*/*"));
    assert!(!is_match("a/a/b", "*/*/*/*"));
    assert!(is_match("a/a/a/a", "*/*/*/*"));
    assert!(!is_match("a/a/a/a/a", "*/*/*/*"));
    assert!(!is_match("x/y", "*/*/*/*"));
    assert!(!is_match("z/z", "*/*/*/*"));
    assert!(!is_match("a", "*/*/*/*/*"));
    assert!(!is_match("b", "*/*/*/*/*"));
    assert!(!is_match("a/a", "*/*/*/*/*"));
    assert!(!is_match("a/b", "*/*/*/*/*"));
    assert!(!is_match("a/c", "*/*/*/*/*"));
    assert!(!is_match("a/x", "*/*/*/*/*"));
    assert!(!is_match("a/a/a", "*/*/*/*/*"));
    assert!(!is_match("a/a/b", "*/*/*/*/*"));
    assert!(!is_match("a/a/a/a", "*/*/*/*/*"));
    assert!(is_match("a/a/a/a/a", "*/*/*/*/*"));
    assert!(!is_match("x/y", "*/*/*/*/*"));
    assert!(!is_match("z/z", "*/*/*/*/*"));
    assert!(!is_match("a", "a/*"));
    assert!(!is_match("b", "a/*"));
    assert!(is_match("a/a", "a/*"));
    assert!(is_match("a/b", "a/*"));
    assert!(is_match("a/c", "a/*"));
    assert!(is_match("a/x", "a/*"));
    assert!(!is_match("a/a/a", "a/*"));
    assert!(!is_match("a/a/b", "a/*"));
    assert!(!is_match("a/a/a/a", "a/*"));
    assert!(!is_match("a/a/a/a/a", "a/*"));
    assert!(!is_match("x/y", "a/*"));
    assert!(!is_match("z/z", "a/*"));
    assert!(!is_match("a", "a/*/*"));
    assert!(!is_match("b", "a/*/*"));
    assert!(!is_match("a/a", "a/*/*"));
    assert!(!is_match("a/b", "a/*/*"));
    assert!(!is_match("a/c", "a/*/*"));
    assert!(!is_match("a/x", "a/*/*"));
    assert!(is_match("a/a/a", "a/*/*"));
    assert!(is_match("a/a/b", "a/*/*"));
    assert!(!is_match("a/a/a/a", "a/*/*"));
    assert!(!is_match("a/a/a/a/a", "a/*/*"));
    assert!(!is_match("x/y", "a/*/*"));
    assert!(!is_match("z/z", "a/*/*"));
    assert!(!is_match("a", "a/*/*/*"));
    assert!(!is_match("b", "a/*/*/*"));
    assert!(!is_match("a/a", "a/*/*/*"));
    assert!(!is_match("a/b", "a/*/*/*"));
    assert!(!is_match("a/c", "a/*/*/*"));
    assert!(!is_match("a/x", "a/*/*/*"));
    assert!(!is_match("a/a/a", "a/*/*/*"));
    assert!(!is_match("a/a/b", "a/*/*/*"));
    assert!(is_match("a/a/a/a", "a/*/*/*"));
    assert!(!is_match("a/a/a/a/a", "a/*/*/*"));
    assert!(!is_match("x/y", "a/*/*/*"));
    assert!(!is_match("z/z", "a/*/*/*"));
    assert!(!is_match("a", "a/*/*/*/*"));
    assert!(!is_match("b", "a/*/*/*/*"));
    assert!(!is_match("a/a", "a/*/*/*/*"));
    assert!(!is_match("a/b", "a/*/*/*/*"));
    assert!(!is_match("a/c", "a/*/*/*/*"));
    assert!(!is_match("a/x", "a/*/*/*/*"));
    assert!(!is_match("a/a/a", "a/*/*/*/*"));
    assert!(!is_match("a/a/b", "a/*/*/*/*"));
    assert!(!is_match("a/a/a/a", "a/*/*/*/*"));
    assert!(is_match("a/a/a/a/a", "a/*/*/*/*"));
    assert!(!is_match("x/y", "a/*/*/*/*"));
    assert!(!is_match("z/z", "a/*/*/*/*"));
    assert!(!is_match("a", "a/*/a"));
    assert!(!is_match("b", "a/*/a"));
    assert!(!is_match("a/a", "a/*/a"));
    assert!(!is_match("a/b", "a/*/a"));
    assert!(!is_match("a/c", "a/*/a"));
    assert!(!is_match("a/x", "a/*/a"));
    assert!(is_match("a/a/a", "a/*/a"));
    assert!(!is_match("a/a/b", "a/*/a"));
    assert!(!is_match("a/a/a/a", "a/*/a"));
    assert!(!is_match("a/a/a/a/a", "a/*/a"));
    assert!(!is_match("x/y", "a/*/a"));
    assert!(!is_match("z/z", "a/*/a"));
    assert!(!is_match("a", "a/*/b"));
    assert!(!is_match("b", "a/*/b"));
    assert!(!is_match("a/a", "a/*/b"));
    assert!(!is_match("a/b", "a/*/b"));
    assert!(!is_match("a/c", "a/*/b"));
    assert!(!is_match("a/x", "a/*/b"));
    assert!(!is_match("a/a/a", "a/*/b"));
    assert!(is_match("a/a/b", "a/*/b"));
    assert!(!is_match("a/a/a/a", "a/*/b"));
    assert!(!is_match("a/a/a/a/a", "a/*/b"));
    assert!(!is_match("x/y", "a/*/b"));
    assert!(!is_match("z/z", "a/*/b"));
}

#[test]
fn should_support_globstars() {
    assert!(is_match("a", "a"));
    assert!(!is_match("a/", "a"));
    assert!(!is_match("a/a", "a"));
    assert!(!is_match("a/b", "a"));
    assert!(!is_match("a/c", "a"));
    assert!(!is_match("a/x", "a"));
    assert!(!is_match("a/x/y", "a"));
    assert!(!is_match("a/x/y/z", "a"));
    assert!(is_match("a", "*"));
    assert!(is_match_with("a/", "*", r#"{"relaxSlashes":true}"#));
    assert!(is_match("a/", "*{,/}"));
    assert!(!is_match("a/a", "*"));
    assert!(!is_match("a/b", "*"));
    assert!(!is_match("a/c", "*"));
    assert!(!is_match("a/x", "*"));
    assert!(!is_match("a/x/y", "*"));
    assert!(!is_match("a/x/y/z", "*"));
    assert!(!is_match("a", "*/"));
    assert!(is_match("a/", "*/"));
    assert!(!is_match("a/a", "*/"));
    assert!(!is_match("a/b", "*/"));
    assert!(!is_match("a/c", "*/"));
    assert!(!is_match("a/x", "*/"));
    assert!(!is_match("a/x/y", "*/"));
    assert!(!is_match("a/x/y/z", "*/"));
    assert!(!is_match("a", "*/*"));
    assert!(!is_match("a/", "*/*"));
    assert!(is_match("a/a", "*/*"));
    assert!(is_match("a/b", "*/*"));
    assert!(is_match("a/c", "*/*"));
    assert!(is_match("a/x", "*/*"));
    assert!(!is_match("a/x/y", "*/*"));
    assert!(!is_match("a/x/y/z", "*/*"));
    assert!(is_match("a", "**"));
    assert!(is_match("a/", "**"));
    assert!(is_match("a/a", "**"));
    assert!(is_match("a/b", "**"));
    assert!(is_match("a/c", "**"));
    assert!(is_match("a/x", "**"));
    assert!(is_match("a/x/y", "**"));
    assert!(is_match("a/x/y/z", "**"));
    assert!(!is_match("a/", "**/a"));
    assert!(!is_match("a/b", "**/a"));
    assert!(!is_match("a/c", "**/a"));
    assert!(!is_match("a/x", "**/a"));
    assert!(!is_match("a/x/y/z", "**/a"));
    assert!(is_match("a/x/y/z/a", "**/a"));
    assert!(is_match("a", "**/a"));
    assert!(is_match("a/a", "**/a"));
    assert!(!is_match("a", "a/*"));
    assert!(!is_match("a/", "a/*"));
    assert!(is_match("a/a", "a/*"));
    assert!(is_match("a/b", "a/*"));
    assert!(is_match("a/c", "a/*"));
    assert!(is_match("a/x", "a/*"));
    assert!(!is_match("a/x/y", "a/*"));
    assert!(!is_match("a/x/y/z", "a/*"));
    assert!(is_match("a", "a/**"));
    assert!(is_match("a/", "a/**"));
    assert!(is_match("a/a", "a/**"));
    assert!(is_match("a/b", "a/**"));
    assert!(is_match("a/c", "a/**"));
    assert!(is_match("a/x", "a/**"));
    assert!(is_match("a/x/y", "a/**"));
    assert!(is_match("a/x/y/z", "a/**"));
    assert!(!is_match("a", "a/**/*"));
    assert!(!is_match("a/", "a/**/*"));
    assert!(is_match("a/a", "a/**/*"));
    assert!(is_match("a/b", "a/**/*"));
    assert!(is_match("a/c", "a/**/*"));
    assert!(is_match("a/x", "a/**/*"));
    assert!(is_match("a/x/y", "a/**/*"));
    assert!(is_match("a/x/y/z", "a/**/*"));
    assert!(!is_match("a", "a/**/**/*"));
    assert!(!is_match("a/", "a/**/**/*"));
    assert!(is_match("a/a", "a/**/**/*"));
    assert!(is_match("a/b", "a/**/**/*"));
    assert!(is_match("a/c", "a/**/**/*"));
    assert!(is_match("a/x", "a/**/**/*"));
    assert!(is_match("a/x/y", "a/**/**/*"));
    assert!(is_match("a/x/y/z", "a/**/**/*"));
    assert!(is_match("a/b/foo/bar/baz.qux", "a/b/**/bar/**/*.*"));
    assert!(is_match("a/b/bar/baz.qux", "a/b/**/bar/**/*.*"));
}

#[test]
fn should_support_negation_patterns() {
    assert!(is_match("a/a", "!a/b"));
    assert!(!is_match("a/b", "!a/b"));
    assert!(is_match("a/c", "!a/b"));
    assert!(is_match("b/a", "!a/b"));
    assert!(is_match("b/b", "!a/b"));
    assert!(is_match("b/c", "!a/b"));
    assert!(is_match_any("a/a", &["*/*", "!a/b", "!*/c"]));
    assert!(is_match_any("a/b", &["*/*", "!a/b", "!*/c"]));
    assert!(is_match_any("a/c", &["*/*", "!a/b", "!*/c"]));
    assert!(is_match_any("b/a", &["*/*", "!a/b", "!*/c"]));
    assert!(is_match_any("b/b", &["*/*", "!a/b", "!*/c"]));
    assert!(is_match_any("b/c", &["*/*", "!a/b", "!*/c"]));
    assert!(is_match_any("a/a", &["!a/b", "!*/c"]));
    assert!(is_match_any("a/b", &["!a/b", "!*/c"]));
    assert!(is_match_any("a/c", &["!a/b", "!*/c"]));
    assert!(is_match_any("b/a", &["!a/b", "!*/c"]));
    assert!(is_match_any("b/b", &["!a/b", "!*/c"]));
    assert!(is_match_any("b/c", &["!a/b", "!*/c"]));
    assert!(is_match_any("a/a", &["!a/b", "!a/c"]));
    assert!(is_match_any("a/b", &["!a/b", "!a/c"]));
    assert!(is_match_any("a/c", &["!a/b", "!a/c"]));
    assert!(is_match_any("b/a", &["!a/b", "!a/c"]));
    assert!(is_match_any("b/b", &["!a/b", "!a/c"]));
    assert!(is_match_any("b/c", &["!a/b", "!a/c"]));
    assert!(is_match("a/a", "!a/(b)"));
    assert!(!is_match("a/b", "!a/(b)"));
    assert!(is_match("a/c", "!a/(b)"));
    assert!(is_match("b/a", "!a/(b)"));
    assert!(is_match("b/b", "!a/(b)"));
    assert!(is_match("b/c", "!a/(b)"));
    assert!(is_match("a/a", "!(a/b)"));
    assert!(!is_match("a/b", "!(a/b)"));
    assert!(is_match("a/c", "!(a/b)"));
    assert!(is_match("b/a", "!(a/b)"));
    assert!(is_match("b/b", "!(a/b)"));
    assert!(is_match("b/c", "!(a/b)"));
}

#[test]
fn should_work_with_file_extensions() {
    assert!(!is_match("a.txt", "a/**/*.txt"));
    assert!(is_match("a/b.txt", "a/**/*.txt"));
    assert!(is_match("a/x/y.txt", "a/**/*.txt"));
    assert!(!is_match_any("a/x/y/z", &["a/**/*.txt"]));
    assert!(!is_match("a.txt", "a/*.txt"));
    assert!(is_match("a/b.txt", "a/*.txt"));
    assert!(!is_match("a/x/y.txt", "a/*.txt"));
    assert!(!is_match("a/x/y/z", "a/*.txt"));
    assert!(is_match("a.txt", "a*.txt"));
    assert!(!is_match("a/b.txt", "a*.txt"));
    assert!(!is_match("a/x/y.txt", "a*.txt"));
    assert!(!is_match("a/x/y/z", "a*.txt"));
    assert!(is_match("a.txt", "*.txt"));
    assert!(!is_match("a/b.txt", "*.txt"));
    assert!(!is_match("a/x/y.txt", "*.txt"));
    assert!(!is_match("a/x/y/z", "*.txt"));
}

#[test]
fn should_match_one_directory_level_with_a_single_star() {
    assert!(!is_match("/a", "*/"));
    assert!(!is_match("/a", "*/*/*"));
    assert!(!is_match("/a", "*/*/*/*"));
    assert!(!is_match("/a", "*/*/*/*/*"));
    assert!(!is_match("/a", "/*/"));
    assert!(!is_match("/a", "a/*"));
    assert!(!is_match("/a", "a/*/*"));
    assert!(!is_match("/a", "a/*/*/*"));
    assert!(!is_match("/a", "a/*/*/*/*"));
    assert!(!is_match("/a", "a/*/a"));
    assert!(!is_match("/a", "a/*/b"));
    assert!(!is_match("/a/", "*"));
    assert!(!is_match_with("/a/", "**/*", r#"{"strictSlashes":true}"#));
    assert!(!is_match("/a/", "*/"));
    assert!(!is_match_with("/a/", "*/*", r#"{"strictSlashes":true}"#));
    assert!(!is_match("/a/", "*/*/*"));
    assert!(!is_match("/a/", "*/*/*/*"));
    assert!(!is_match("/a/", "*/*/*/*/*"));
    assert!(!is_match_with("/a/", "/*", r#"{"strictSlashes":true}"#));
    assert!(!is_match("/a/", "a/*"));
    assert!(!is_match("/a/", "a/*/*"));
    assert!(!is_match("/a/", "a/*/*/*"));
    assert!(!is_match("/a/", "a/*/*/*/*"));
    assert!(!is_match("/a/", "a/*/a"));
    assert!(!is_match("/a/", "a/*/b"));
    assert!(!is_match("/ab", "*"));
    assert!(!is_match("/abc", "*"));
    assert!(!is_match("/b", "*"));
    assert!(!is_match("/b", "*/"));
    assert!(!is_match("/b", "*/*/*"));
    assert!(!is_match("/b", "*/*/*/*"));
    assert!(!is_match("/b", "*/*/*/*/*"));
    assert!(!is_match("/b", "/*/"));
    assert!(!is_match("/b", "a/*"));
    assert!(!is_match("/b", "a/*/*"));
    assert!(!is_match("/b", "a/*/*/*"));
    assert!(!is_match("/b", "a/*/*/*/*"));
    assert!(!is_match("/b", "a/*/a"));
    assert!(!is_match("/b", "a/*/b"));
    assert!(!is_match("a", "*/"));
    assert!(!is_match("a", "*/*"));
    assert!(!is_match("a", "*/*/*"));
    assert!(!is_match("a", "*/*/*/*"));
    assert!(!is_match("a", "*/*/*/*/*"));
    assert!(!is_match("a", "/*"));
    assert!(!is_match("a", "/*/"));
    assert!(!is_match("a", "a/*"));
    assert!(!is_match("a", "a/*/*"));
    assert!(!is_match("a", "a/*/*/*"));
    assert!(!is_match("a", "a/*/*/*/*"));
    assert!(!is_match("a", "a/*/a"));
    assert!(!is_match("a", "a/*/b"));
    assert!(!is_match_with("a/", "*", r#"{"strictSlashes":true}"#));
    assert!(!is_match_with("a/", "**/*", r#"{"strictSlashes":true}"#));
    assert!(!is_match_with("a/", "*/*", r#"{"strictSlashes":true}"#));
    assert!(!is_match_with("a/", "*/*/*/*", r#"{"strictSlashes":true}"#));
    assert!(!is_match_with(
        "a/",
        "*/*/*/*/*",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with("a/", "/*", r#"{"strictSlashes":true}"#));
    assert!(!is_match_with("a/", "/*/", r#"{"strictSlashes":true}"#));
    assert!(!is_match_with("a/", "a/*", r#"{"strictSlashes":true}"#));
    assert!(!is_match_with("a/", "a/*/*", r#"{"strictSlashes":true}"#));
    assert!(!is_match_with("a/", "a/*/*/*", r#"{"strictSlashes":true}"#));
    assert!(!is_match_with(
        "a/",
        "a/*/*/*/*",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with("a/", "a/*/a", r#"{"strictSlashes":true}"#));
    assert!(!is_match_with("a/", "a/*/b", r#"{"strictSlashes":true}"#));
    assert!(!is_match("a/a", "*"));
    assert!(!is_match("a/a", "*/"));
    assert!(!is_match("a/a", "*/*/*"));
    assert!(!is_match("a/a", "*/*/*/*"));
    assert!(!is_match("a/a", "*/*/*/*/*"));
    assert!(!is_match("a/a", "/*"));
    assert!(!is_match("a/a", "/*/"));
    assert!(!is_match("a/a", "a/*/*"));
    assert!(!is_match("a/a", "a/*/*/*"));
    assert!(!is_match("a/a", "a/*/*/*/*"));
    assert!(!is_match("a/a", "a/*/a"));
    assert!(!is_match("a/a", "a/*/b"));
    assert!(!is_match("a/a/a", "*"));
    assert!(!is_match("a/a/a", "*/"));
    assert!(!is_match("a/a/a", "*/*"));
    assert!(!is_match("a/a/a", "*/*/*/*"));
    assert!(!is_match("a/a/a", "*/*/*/*/*"));
    assert!(!is_match("a/a/a", "/*"));
    assert!(!is_match("a/a/a", "/*/"));
    assert!(!is_match("a/a/a", "a/*"));
    assert!(!is_match("a/a/a", "a/*/*/*"));
    assert!(!is_match("a/a/a", "a/*/*/*/*"));
    assert!(!is_match("a/a/a", "a/*/b"));
    assert!(!is_match("a/a/a/a", "*"));
    assert!(!is_match("a/a/a/a", "*/"));
    assert!(!is_match("a/a/a/a", "*/*"));
    assert!(!is_match("a/a/a/a", "*/*/*"));
    assert!(!is_match("a/a/a/a", "*/*/*/*/*"));
    assert!(!is_match("a/a/a/a", "/*"));
    assert!(!is_match("a/a/a/a", "/*/"));
    assert!(!is_match("a/a/a/a", "a/*"));
    assert!(!is_match("a/a/a/a", "a/*/*"));
    assert!(!is_match("a/a/a/a", "a/*/*/*/*"));
    assert!(!is_match("a/a/a/a", "a/*/a"));
    assert!(!is_match("a/a/a/a", "a/*/b"));
    assert!(!is_match("a/a/a/a/a", "*"));
    assert!(!is_match("a/a/a/a/a", "*/"));
    assert!(!is_match("a/a/a/a/a", "*/*"));
    assert!(!is_match("a/a/a/a/a", "*/*/*"));
    assert!(!is_match("a/a/a/a/a", "*/*/*/*"));
    assert!(!is_match("a/a/a/a/a", "/*"));
    assert!(!is_match("a/a/a/a/a", "/*/"));
    assert!(!is_match("a/a/a/a/a", "a/*"));
    assert!(!is_match("a/a/a/a/a", "a/*/*"));
    assert!(!is_match("a/a/a/a/a", "a/*/*/*"));
    assert!(!is_match("a/a/a/a/a", "a/*/a"));
    assert!(!is_match("a/a/a/a/a", "a/*/b"));
    assert!(!is_match("a/a/b", "*"));
    assert!(!is_match("a/a/b", "*/"));
    assert!(!is_match("a/a/b", "*/*"));
    assert!(!is_match("a/a/b", "*/*/*/*"));
    assert!(!is_match("a/a/b", "*/*/*/*/*"));
    assert!(!is_match("a/a/b", "/*"));
    assert!(!is_match("a/a/b", "/*/"));
    assert!(!is_match("a/a/b", "a/*"));
    assert!(!is_match("a/a/b", "a/*/*/*"));
    assert!(!is_match("a/a/b", "a/*/*/*/*"));
    assert!(!is_match("a/a/b", "a/*/a"));
    assert!(!is_match("a/b", "*"));
    assert!(!is_match("a/b", "*/"));
    assert!(!is_match("a/b", "*/*/*/*"));
    assert!(!is_match("a/b", "*/*/*/*/*"));
    assert!(!is_match("a/b", "/*"));
    assert!(!is_match("a/b", "/*/"));
    assert!(!is_match("a/b", "a/*/*"));
    assert!(!is_match("a/b", "a/*/*/*"));
    assert!(!is_match("a/b", "a/*/*/*/*"));
    assert!(!is_match("a/b", "a/*/a"));
    assert!(!is_match("a/b", "a/*/b"));
    assert!(!is_match("a/c", "*"));
    assert!(!is_match("a/c", "*/"));
    assert!(!is_match("a/c", "*/*/*/*"));
    assert!(!is_match("a/c", "*/*/*/*/*"));
    assert!(!is_match("a/c", "/*"));
    assert!(!is_match("a/c", "/*/"));
    assert!(!is_match("a/c", "a/*/*"));
    assert!(!is_match("a/c", "a/*/*/*"));
    assert!(!is_match("a/c", "a/*/*/*/*"));
    assert!(!is_match("a/c", "a/*/a"));
    assert!(!is_match("a/c", "a/*/b"));
    assert!(!is_match("a/x", "*"));
    assert!(!is_match("a/x", "*/"));
    assert!(!is_match("a/x", "*/*/*/*"));
    assert!(!is_match("a/x", "*/*/*/*/*"));
    assert!(!is_match("a/x", "/*"));
    assert!(!is_match("a/x", "/*/"));
    assert!(!is_match("a/x", "a/*/*"));
    assert!(!is_match("a/x", "a/*/*/*"));
    assert!(!is_match("a/x", "a/*/*/*/*"));
    assert!(!is_match("a/x", "a/*/a"));
    assert!(!is_match("a/x", "a/*/b"));
    assert!(!is_match("b", "*/"));
    assert!(!is_match("b", "*/*"));
    assert!(!is_match("b", "*/*/*/*"));
    assert!(!is_match("b", "*/*/*/*/*"));
    assert!(!is_match("b", "/*"));
    assert!(!is_match("b", "/*/"));
    assert!(!is_match("b", "a/*"));
    assert!(!is_match("b", "a/*/*"));
    assert!(!is_match("b", "a/*/*/*"));
    assert!(!is_match("b", "a/*/*/*/*"));
    assert!(!is_match("b", "a/*/a"));
    assert!(!is_match("b", "a/*/b"));
    assert!(!is_match("x/y", "*"));
    assert!(!is_match("x/y", "*/"));
    assert!(!is_match("x/y", "*/*/*"));
    assert!(!is_match("x/y", "*/*/*/*"));
    assert!(!is_match("x/y", "*/*/*/*/*"));
    assert!(!is_match("x/y", "/*"));
    assert!(!is_match("x/y", "/*/"));
    assert!(!is_match("x/y", "a/*"));
    assert!(!is_match("x/y", "a/*/*"));
    assert!(!is_match("x/y", "a/*/*/*"));
    assert!(!is_match("x/y", "a/*/*/*/*"));
    assert!(!is_match("x/y", "a/*/a"));
    assert!(!is_match("x/y", "a/*/b"));
    assert!(!is_match("z/z", "*"));
    assert!(!is_match("z/z", "*/"));
    assert!(!is_match("z/z", "*/*/*/*"));
    assert!(!is_match("z/z", "*/*/*/*/*"));
    assert!(!is_match("z/z", "/*"));
    assert!(!is_match("z/z", "/*/"));
    assert!(!is_match("z/z", "a/*"));
    assert!(!is_match("z/z", "a/*/*"));
    assert!(!is_match("z/z", "a/*/*/*"));
    assert!(!is_match("z/z", "a/*/*/*/*"));
    assert!(!is_match("z/z", "a/*/a"));
    assert!(!is_match("z/z", "a/*/b"));
    assert!(is_match("/a", "**/*"));
    assert!(is_match("/a", "*/*"));
    assert!(is_match("/a", "/*"));
    assert!(is_match("/a/", "**/*{,/}"));
    assert!(is_match("/a/", "*/*"));
    assert!(is_match("/a/", "*/*{,/}"));
    assert!(is_match("/a/", "/*"));
    assert!(is_match("/a/", "/*/"));
    assert!(is_match("/a/", "/*{,/}"));
    assert!(is_match("/b", "**/*"));
    assert!(is_match("/b", "*/*"));
    assert!(is_match("/b", "/*"));
    assert!(is_match("a", "*"));
    assert!(is_match("a", "**/*"));
    assert!(is_match("a/", "**/*{,/}"));
    assert!(is_match("a/", "*/"));
    assert!(is_match("a/", "*{,/}"));
    assert!(is_match("a/a", "**/*"));
    assert!(is_match("a/a", "*/*"));
    assert!(is_match("a/a", "a/*"));
    assert!(is_match("a/a/a", "**/*"));
    assert!(is_match("a/a/a", "*/*/*"));
    assert!(is_match("a/a/a", "a/*/*"));
    assert!(is_match("a/a/a", "a/*/a"));
    assert!(is_match("a/a/a/a", "**/*"));
    assert!(is_match("a/a/a/a", "*/*/*/*"));
    assert!(is_match("a/a/a/a", "a/*/*/*"));
    assert!(is_match("a/a/a/a/a", "**/*"));
    assert!(is_match("a/a/a/a/a", "*/*/*/*/*"));
    assert!(is_match("a/a/a/a/a", "a/*/*/*/*"));
    assert!(is_match("a/a/b", "**/*"));
    assert!(is_match("a/a/b", "a/*/*"));
    assert!(is_match("a/a/b", "a/*/b"));
    assert!(is_match("a/b", "**/*"));
    assert!(is_match("a/b", "*/*"));
    assert!(is_match("a/b", "a/*"));
    assert!(is_match("a/c", "**/*"));
    assert!(is_match("a/c", "*/*"));
    assert!(is_match("a/c", "a/*"));
    assert!(is_match("a/x", "**/*"));
    assert!(is_match("a/x", "*/*"));
    assert!(is_match("a/x", "a/*"));
    assert!(is_match("b", "*"));
    assert!(is_match("b", "**/*"));
    assert!(is_match("x/y", "**/*"));
    assert!(is_match("x/y", "*/*"));
    assert!(is_match("z/z", "**/*"));
    assert!(is_match("z/z", "*/*"));
}

#[test]
fn should_match_one_or_more_directories_with_a_globstar() {
    assert!(!is_match("a/", "**/a"));
    assert!(!is_match("/a/", "**/a"));
    assert!(!is_match("a/a/", "**/a"));
    assert!(!is_match("/a/a/", "**/a"));
    assert!(!is_match("a/a/a/", "**/a"));
    assert!(is_match("a", "**/a"));
    assert!(is_match("a/a", "**/a"));
    assert!(is_match("a/a/a", "**/a"));
    assert!(is_match("/a", "**/a"));
    assert!(is_match("a/a/", "**/a/*{,/}"));
    assert!(!is_match_with(
        "a/a/",
        "**/a/*",
        r#"{"strictSlashes":true}"#
    ));
    assert!(is_match("/a/a", "**/a"));
    assert!(is_match("a", "a/**"));
    assert!(!is_match("/a", "a/**"));
    assert!(!is_match("/a/", "a/**"));
    assert!(!is_match("/a/a", "a/**"));
    assert!(!is_match("/a/a/", "a/**"));
    assert!(is_match("/a", "/a/**"));
    assert!(is_match("/a/", "/a/**"));
    assert!(is_match("/a/a", "/a/**"));
    assert!(is_match("/a/a/", "/a/**"));
    assert!(is_match("a/", "a/**"));
    assert!(is_match("a/a", "a/**"));
    assert!(is_match("a/a/", "a/**"));
    assert!(is_match("a/a/a", "a/**"));
    assert!(is_match("a/a/a/", "a/**"));
    assert!(is_match("a", "**/a/**"));
    assert!(is_match("/a", "**/a/**"));
    assert!(is_match("/a/", "**/a/**"));
    assert!(is_match("/a/a", "**/a/**"));
    assert!(is_match("/a/a/", "**/a/**"));
    assert!(is_match("a/", "**/a/**"));
    assert!(is_match("a/a", "**/a/**"));
    assert!(is_match("a/a/", "**/a/**"));
    assert!(is_match("a/a/a", "**/a/**"));
    assert!(is_match("a/a/a/", "**/a/**"));
}

#[test]
fn should_match_one_or_more_characters() {
    assert!(is_match("a", "*"));
    assert!(is_match("aa", "*"));
    assert!(is_match("aaa", "*"));
    assert!(is_match("aaaa", "*"));
    assert!(is_match("ab", "*"));
    assert!(is_match("b", "*"));
    assert!(is_match("bb", "*"));
    assert!(is_match("c", "*"));
    assert!(is_match("cc", "*"));
    assert!(is_match("cac", "*"));
    assert!(!is_match("a/a", "*"));
    assert!(!is_match("a/b", "*"));
    assert!(!is_match("a/c", "*"));
    assert!(!is_match("a/x", "*"));
    assert!(!is_match("a/a/a", "*"));
    assert!(!is_match("a/a/b", "*"));
    assert!(!is_match("a/a/a/a", "*"));
    assert!(!is_match("a/a/a/a/a", "*"));
    assert!(!is_match("x/y", "*"));
    assert!(!is_match("z/z", "*"));
    assert!(is_match("a", "a*"));
    assert!(is_match("aa", "a*"));
    assert!(is_match("aaa", "a*"));
    assert!(is_match("aaaa", "a*"));
    assert!(is_match("ab", "a*"));
    assert!(!is_match("b", "a*"));
    assert!(!is_match("bb", "a*"));
    assert!(!is_match("c", "a*"));
    assert!(!is_match("cc", "a*"));
    assert!(!is_match("cac", "a*"));
    assert!(!is_match("a/a", "a*"));
    assert!(!is_match("a/b", "a*"));
    assert!(!is_match("a/c", "a*"));
    assert!(!is_match("a/x", "a*"));
    assert!(!is_match("a/a/a", "a*"));
    assert!(!is_match("a/a/b", "a*"));
    assert!(!is_match("a/a/a/a", "a*"));
    assert!(!is_match("a/a/a/a/a", "a*"));
    assert!(!is_match("x/y", "a*"));
    assert!(!is_match("z/z", "a*"));
    assert!(!is_match("a", "*b"));
    assert!(!is_match("aa", "*b"));
    assert!(!is_match("aaa", "*b"));
    assert!(!is_match("aaaa", "*b"));
    assert!(is_match("ab", "*b"));
    assert!(is_match("b", "*b"));
    assert!(is_match("bb", "*b"));
    assert!(!is_match("c", "*b"));
    assert!(!is_match("cc", "*b"));
    assert!(!is_match("cac", "*b"));
    assert!(!is_match("a/a", "*b"));
    assert!(!is_match("a/b", "*b"));
    assert!(!is_match("a/c", "*b"));
    assert!(!is_match("a/x", "*b"));
    assert!(!is_match("a/a/a", "*b"));
    assert!(!is_match("a/a/b", "*b"));
    assert!(!is_match("a/a/a/a", "*b"));
    assert!(!is_match("a/a/a/a/a", "*b"));
    assert!(!is_match("x/y", "*b"));
    assert!(!is_match("z/z", "*b"));
}

#[test]
fn should_match_one_or_zero_characters() {
    assert!(is_match("a", "*"));
    assert!(is_match("aa", "*"));
    assert!(is_match("aaa", "*"));
    assert!(is_match("aaaa", "*"));
    assert!(is_match("ab", "*"));
    assert!(is_match("b", "*"));
    assert!(is_match("bb", "*"));
    assert!(is_match("c", "*"));
    assert!(is_match("cc", "*"));
    assert!(is_match("cac", "*"));
    assert!(!is_match("a/a", "*"));
    assert!(!is_match("a/b", "*"));
    assert!(!is_match("a/c", "*"));
    assert!(!is_match("a/x", "*"));
    assert!(!is_match("a/a/a", "*"));
    assert!(!is_match("a/a/b", "*"));
    assert!(!is_match("a/a/a/a", "*"));
    assert!(!is_match("a/a/a/a/a", "*"));
    assert!(!is_match("x/y", "*"));
    assert!(!is_match("z/z", "*"));
    assert!(is_match("a", "*a*"));
    assert!(is_match("aa", "*a*"));
    assert!(is_match("aaa", "*a*"));
    assert!(is_match("aaaa", "*a*"));
    assert!(is_match("ab", "*a*"));
    assert!(!is_match("b", "*a*"));
    assert!(!is_match("bb", "*a*"));
    assert!(!is_match("c", "*a*"));
    assert!(!is_match("cc", "*a*"));
    assert!(is_match("cac", "*a*"));
    assert!(!is_match("a/a", "*a*"));
    assert!(!is_match("a/b", "*a*"));
    assert!(!is_match("a/c", "*a*"));
    assert!(!is_match("a/x", "*a*"));
    assert!(!is_match("a/a/a", "*a*"));
    assert!(!is_match("a/a/b", "*a*"));
    assert!(!is_match("a/a/a/a", "*a*"));
    assert!(!is_match("a/a/a/a/a", "*a*"));
    assert!(!is_match("x/y", "*a*"));
    assert!(!is_match("z/z", "*a*"));
    assert!(!is_match("a", "*b*"));
    assert!(!is_match("aa", "*b*"));
    assert!(!is_match("aaa", "*b*"));
    assert!(!is_match("aaaa", "*b*"));
    assert!(is_match("ab", "*b*"));
    assert!(is_match("b", "*b*"));
    assert!(is_match("bb", "*b*"));
    assert!(!is_match("c", "*b*"));
    assert!(!is_match("cc", "*b*"));
    assert!(!is_match("cac", "*b*"));
    assert!(!is_match("a/a", "*b*"));
    assert!(!is_match("a/b", "*b*"));
    assert!(!is_match("a/c", "*b*"));
    assert!(!is_match("a/x", "*b*"));
    assert!(!is_match("a/a/a", "*b*"));
    assert!(!is_match("a/a/b", "*b*"));
    assert!(!is_match("a/a/a/a", "*b*"));
    assert!(!is_match("a/a/a/a/a", "*b*"));
    assert!(!is_match("x/y", "*b*"));
    assert!(!is_match("z/z", "*b*"));
    assert!(!is_match("a", "*c*"));
    assert!(!is_match("aa", "*c*"));
    assert!(!is_match("aaa", "*c*"));
    assert!(!is_match("aaaa", "*c*"));
    assert!(!is_match("ab", "*c*"));
    assert!(!is_match("b", "*c*"));
    assert!(!is_match("bb", "*c*"));
    assert!(is_match("c", "*c*"));
    assert!(is_match("cc", "*c*"));
    assert!(is_match("cac", "*c*"));
    assert!(!is_match("a/a", "*c*"));
    assert!(!is_match("a/b", "*c*"));
    assert!(!is_match("a/c", "*c*"));
    assert!(!is_match("a/x", "*c*"));
    assert!(!is_match("a/a/a", "*c*"));
    assert!(!is_match("a/a/b", "*c*"));
    assert!(!is_match("a/a/a/a", "*c*"));
    assert!(!is_match("a/a/a/a/a", "*c*"));
    assert!(!is_match("x/y", "*c*"));
    assert!(!is_match("z/z", "*c*"));
}

#[test]
fn should_respect_trailing_slashes_on_paterns() {
    assert!(!is_match("a", "*/"));
    assert!(is_match("a/", "*/"));
    assert!(!is_match("b", "*/"));
    assert!(is_match("b/", "*/"));
    assert!(!is_match("a/a", "*/"));
    assert!(!is_match("a/a/", "*/"));
    assert!(!is_match("a/b", "*/"));
    assert!(!is_match("a/b/", "*/"));
    assert!(!is_match("a/c", "*/"));
    assert!(!is_match("a/c/", "*/"));
    assert!(!is_match("a/x", "*/"));
    assert!(!is_match("a/x/", "*/"));
    assert!(!is_match("a/a/a", "*/"));
    assert!(!is_match("a/a/b", "*/"));
    assert!(!is_match("a/a/b/", "*/"));
    assert!(!is_match("a/a/a/", "*/"));
    assert!(!is_match("a/a/a/a", "*/"));
    assert!(!is_match("a/a/a/a/", "*/"));
    assert!(!is_match("a/a/a/a/a", "*/"));
    assert!(!is_match("a/a/a/a/a/", "*/"));
    assert!(!is_match("x/y", "*/"));
    assert!(!is_match("z/z", "*/"));
    assert!(!is_match("x/y/", "*/"));
    assert!(!is_match("z/z/", "*/"));
    assert!(!is_match("a/b/c/.d/e/", "*/"));
    assert!(!is_match("a", "*/*/"));
    assert!(!is_match("a/", "*/*/"));
    assert!(!is_match("b", "*/*/"));
    assert!(!is_match("b/", "*/*/"));
    assert!(!is_match("a/a", "*/*/"));
    assert!(is_match("a/a/", "*/*/"));
    assert!(!is_match("a/b", "*/*/"));
    assert!(is_match("a/b/", "*/*/"));
    assert!(!is_match("a/c", "*/*/"));
    assert!(is_match("a/c/", "*/*/"));
    assert!(!is_match("a/x", "*/*/"));
    assert!(is_match("a/x/", "*/*/"));
    assert!(!is_match("a/a/a", "*/*/"));
    assert!(!is_match("a/a/b", "*/*/"));
    assert!(!is_match("a/a/b/", "*/*/"));
    assert!(!is_match("a/a/a/", "*/*/"));
    assert!(!is_match("a/a/a/a", "*/*/"));
    assert!(!is_match("a/a/a/a/", "*/*/"));
    assert!(!is_match("a/a/a/a/a", "*/*/"));
    assert!(!is_match("a/a/a/a/a/", "*/*/"));
    assert!(!is_match("x/y", "*/*/"));
    assert!(!is_match("z/z", "*/*/"));
    assert!(is_match("x/y/", "*/*/"));
    assert!(is_match("z/z/", "*/*/"));
    assert!(!is_match("a/b/c/.d/e/", "*/*/"));
    assert!(!is_match("a", "*/*/*/"));
    assert!(!is_match("a/", "*/*/*/"));
    assert!(!is_match("b", "*/*/*/"));
    assert!(!is_match("b/", "*/*/*/"));
    assert!(!is_match("a/a", "*/*/*/"));
    assert!(!is_match("a/a/", "*/*/*/"));
    assert!(!is_match("a/b", "*/*/*/"));
    assert!(!is_match("a/b/", "*/*/*/"));
    assert!(!is_match("a/c", "*/*/*/"));
    assert!(!is_match("a/c/", "*/*/*/"));
    assert!(!is_match("a/x", "*/*/*/"));
    assert!(!is_match("a/x/", "*/*/*/"));
    assert!(!is_match("a/a/a", "*/*/*/"));
    assert!(!is_match("a/a/b", "*/*/*/"));
    assert!(is_match("a/a/b/", "*/*/*/"));
    assert!(is_match("a/a/a/", "*/*/*/"));
    assert!(!is_match("a/a/a/a", "*/*/*/"));
    assert!(!is_match("a/a/a/a/", "*/*/*/"));
    assert!(!is_match("a/a/a/a/a", "*/*/*/"));
    assert!(!is_match("a/a/a/a/a/", "*/*/*/"));
    assert!(!is_match("x/y", "*/*/*/"));
    assert!(!is_match("z/z", "*/*/*/"));
    assert!(!is_match("x/y/", "*/*/*/"));
    assert!(!is_match("z/z/", "*/*/*/"));
    assert!(!is_match("a/b/c/.d/e/", "*/*/*/"));
    assert!(!is_match("a", "*/*/*/*/"));
    assert!(!is_match("a/", "*/*/*/*/"));
    assert!(!is_match("b", "*/*/*/*/"));
    assert!(!is_match("b/", "*/*/*/*/"));
    assert!(!is_match("a/a", "*/*/*/*/"));
    assert!(!is_match("a/a/", "*/*/*/*/"));
    assert!(!is_match("a/b", "*/*/*/*/"));
    assert!(!is_match("a/b/", "*/*/*/*/"));
    assert!(!is_match("a/c", "*/*/*/*/"));
    assert!(!is_match("a/c/", "*/*/*/*/"));
    assert!(!is_match("a/x", "*/*/*/*/"));
    assert!(!is_match("a/x/", "*/*/*/*/"));
    assert!(!is_match("a/a/a", "*/*/*/*/"));
    assert!(!is_match("a/a/b", "*/*/*/*/"));
    assert!(!is_match("a/a/b/", "*/*/*/*/"));
    assert!(!is_match("a/a/a/", "*/*/*/*/"));
    assert!(!is_match("a/a/a/a", "*/*/*/*/"));
    assert!(is_match("a/a/a/a/", "*/*/*/*/"));
    assert!(!is_match("a/a/a/a/a", "*/*/*/*/"));
    assert!(!is_match("a/a/a/a/a/", "*/*/*/*/"));
    assert!(!is_match("x/y", "*/*/*/*/"));
    assert!(!is_match("z/z", "*/*/*/*/"));
    assert!(!is_match("x/y/", "*/*/*/*/"));
    assert!(!is_match("z/z/", "*/*/*/*/"));
    assert!(!is_match("a/b/c/.d/e/", "*/*/*/*/"));
    assert!(!is_match("a", "*/*/*/*/*/"));
    assert!(!is_match("a/", "*/*/*/*/*/"));
    assert!(!is_match("b", "*/*/*/*/*/"));
    assert!(!is_match("b/", "*/*/*/*/*/"));
    assert!(!is_match("a/a", "*/*/*/*/*/"));
    assert!(!is_match("a/a/", "*/*/*/*/*/"));
    assert!(!is_match("a/b", "*/*/*/*/*/"));
    assert!(!is_match("a/b/", "*/*/*/*/*/"));
    assert!(!is_match("a/c", "*/*/*/*/*/"));
    assert!(!is_match("a/c/", "*/*/*/*/*/"));
    assert!(!is_match("a/x", "*/*/*/*/*/"));
    assert!(!is_match("a/x/", "*/*/*/*/*/"));
    assert!(!is_match("a/a/a", "*/*/*/*/*/"));
    assert!(!is_match("a/a/b", "*/*/*/*/*/"));
    assert!(!is_match("a/a/b/", "*/*/*/*/*/"));
    assert!(!is_match("a/a/a/", "*/*/*/*/*/"));
    assert!(!is_match("a/a/a/a", "*/*/*/*/*/"));
    assert!(!is_match("a/a/a/a/", "*/*/*/*/*/"));
    assert!(!is_match("a/a/a/a/a", "*/*/*/*/*/"));
    assert!(is_match("a/a/a/a/a/", "*/*/*/*/*/"));
    assert!(!is_match("x/y", "*/*/*/*/*/"));
    assert!(!is_match("z/z", "*/*/*/*/*/"));
    assert!(!is_match("x/y/", "*/*/*/*/*/"));
    assert!(!is_match("z/z/", "*/*/*/*/*/"));
    assert!(!is_match("a/b/c/.d/e/", "*/*/*/*/*/"));
    assert!(!is_match("a", "a/*/"));
    assert!(!is_match("a/", "a/*/"));
    assert!(!is_match("b", "a/*/"));
    assert!(!is_match("b/", "a/*/"));
    assert!(!is_match("a/a", "a/*/"));
    assert!(is_match("a/a/", "a/*/"));
    assert!(!is_match("a/b", "a/*/"));
    assert!(is_match("a/b/", "a/*/"));
    assert!(!is_match("a/c", "a/*/"));
    assert!(is_match("a/c/", "a/*/"));
    assert!(!is_match("a/x", "a/*/"));
    assert!(is_match("a/x/", "a/*/"));
    assert!(!is_match("a/a/a", "a/*/"));
    assert!(!is_match("a/a/b", "a/*/"));
    assert!(!is_match("a/a/b/", "a/*/"));
    assert!(!is_match("a/a/a/", "a/*/"));
    assert!(!is_match("a/a/a/a", "a/*/"));
    assert!(!is_match("a/a/a/a/", "a/*/"));
    assert!(!is_match("a/a/a/a/a", "a/*/"));
    assert!(!is_match("a/a/a/a/a/", "a/*/"));
    assert!(!is_match("x/y", "a/*/"));
    assert!(!is_match("z/z", "a/*/"));
    assert!(!is_match("x/y/", "a/*/"));
    assert!(!is_match("z/z/", "a/*/"));
    assert!(!is_match("a/b/c/.d/e/", "a/*/"));
    assert!(!is_match("a", "a/*/*/"));
    assert!(!is_match("a/", "a/*/*/"));
    assert!(!is_match("b", "a/*/*/"));
    assert!(!is_match("b/", "a/*/*/"));
    assert!(!is_match("a/a", "a/*/*/"));
    assert!(!is_match("a/a/", "a/*/*/"));
    assert!(!is_match("a/b", "a/*/*/"));
    assert!(!is_match("a/b/", "a/*/*/"));
    assert!(!is_match("a/c", "a/*/*/"));
    assert!(!is_match("a/c/", "a/*/*/"));
    assert!(!is_match("a/x", "a/*/*/"));
    assert!(!is_match("a/x/", "a/*/*/"));
    assert!(!is_match("a/a/a", "a/*/*/"));
    assert!(!is_match("a/a/b", "a/*/*/"));
    assert!(is_match("a/a/b/", "a/*/*/"));
    assert!(is_match("a/a/a/", "a/*/*/"));
    assert!(!is_match("a/a/a/a", "a/*/*/"));
    assert!(!is_match("a/a/a/a/", "a/*/*/"));
    assert!(!is_match("a/a/a/a/a", "a/*/*/"));
    assert!(!is_match("a/a/a/a/a/", "a/*/*/"));
    assert!(!is_match("x/y", "a/*/*/"));
    assert!(!is_match("z/z", "a/*/*/"));
    assert!(!is_match("x/y/", "a/*/*/"));
    assert!(!is_match("z/z/", "a/*/*/"));
    assert!(!is_match("a/b/c/.d/e/", "a/*/*/"));
    assert!(!is_match("a", "a/*/*/*/"));
    assert!(!is_match("a/", "a/*/*/*/"));
    assert!(!is_match("b", "a/*/*/*/"));
    assert!(!is_match("b/", "a/*/*/*/"));
    assert!(!is_match("a/a", "a/*/*/*/"));
    assert!(!is_match("a/a/", "a/*/*/*/"));
    assert!(!is_match("a/b", "a/*/*/*/"));
    assert!(!is_match("a/b/", "a/*/*/*/"));
    assert!(!is_match("a/c", "a/*/*/*/"));
    assert!(!is_match("a/c/", "a/*/*/*/"));
    assert!(!is_match("a/x", "a/*/*/*/"));
    assert!(!is_match("a/x/", "a/*/*/*/"));
    assert!(!is_match("a/a/a", "a/*/*/*/"));
    assert!(!is_match("a/a/b", "a/*/*/*/"));
    assert!(!is_match("a/a/b/", "a/*/*/*/"));
    assert!(!is_match("a/a/a/", "a/*/*/*/"));
    assert!(!is_match("a/a/a/a", "a/*/*/*/"));
    assert!(is_match("a/a/a/a/", "a/*/*/*/"));
    assert!(!is_match("a/a/a/a/a", "a/*/*/*/"));
    assert!(!is_match("a/a/a/a/a/", "a/*/*/*/"));
    assert!(!is_match("x/y", "a/*/*/*/"));
    assert!(!is_match("z/z", "a/*/*/*/"));
    assert!(!is_match("x/y/", "a/*/*/*/"));
    assert!(!is_match("z/z/", "a/*/*/*/"));
    assert!(!is_match("a/b/c/.d/e/", "a/*/*/*/"));
    assert!(!is_match("a", "a/*/*/*/*/"));
    assert!(!is_match("a/", "a/*/*/*/*/"));
    assert!(!is_match("b", "a/*/*/*/*/"));
    assert!(!is_match("b/", "a/*/*/*/*/"));
    assert!(!is_match("a/a", "a/*/*/*/*/"));
    assert!(!is_match("a/a/", "a/*/*/*/*/"));
    assert!(!is_match("a/b", "a/*/*/*/*/"));
    assert!(!is_match("a/b/", "a/*/*/*/*/"));
    assert!(!is_match("a/c", "a/*/*/*/*/"));
    assert!(!is_match("a/c/", "a/*/*/*/*/"));
    assert!(!is_match("a/x", "a/*/*/*/*/"));
    assert!(!is_match("a/x/", "a/*/*/*/*/"));
    assert!(!is_match("a/a/a", "a/*/*/*/*/"));
    assert!(!is_match("a/a/b", "a/*/*/*/*/"));
    assert!(!is_match("a/a/b/", "a/*/*/*/*/"));
    assert!(!is_match("a/a/a/", "a/*/*/*/*/"));
    assert!(!is_match("a/a/a/a", "a/*/*/*/*/"));
    assert!(!is_match("a/a/a/a/", "a/*/*/*/*/"));
    assert!(!is_match("a/a/a/a/a", "a/*/*/*/*/"));
    assert!(is_match("a/a/a/a/a/", "a/*/*/*/*/"));
    assert!(!is_match("x/y", "a/*/*/*/*/"));
    assert!(!is_match("z/z", "a/*/*/*/*/"));
    assert!(!is_match("x/y/", "a/*/*/*/*/"));
    assert!(!is_match("z/z/", "a/*/*/*/*/"));
    assert!(!is_match("a/b/c/.d/e/", "a/*/*/*/*/"));
    assert!(!is_match("a", "a/*/a/"));
    assert!(!is_match("a/", "a/*/a/"));
    assert!(!is_match("b", "a/*/a/"));
    assert!(!is_match("b/", "a/*/a/"));
    assert!(!is_match("a/a", "a/*/a/"));
    assert!(!is_match("a/a/", "a/*/a/"));
    assert!(!is_match("a/b", "a/*/a/"));
    assert!(!is_match("a/b/", "a/*/a/"));
    assert!(!is_match("a/c", "a/*/a/"));
    assert!(!is_match("a/c/", "a/*/a/"));
    assert!(!is_match("a/x", "a/*/a/"));
    assert!(!is_match("a/x/", "a/*/a/"));
    assert!(!is_match("a/a/a", "a/*/a/"));
    assert!(!is_match("a/a/b", "a/*/a/"));
    assert!(!is_match("a/a/b/", "a/*/a/"));
    assert!(is_match("a/a/a/", "a/*/a/"));
    assert!(!is_match("a/a/a/a", "a/*/a/"));
    assert!(!is_match("a/a/a/a/", "a/*/a/"));
    assert!(!is_match("a/a/a/a/a", "a/*/a/"));
    assert!(!is_match("a/a/a/a/a/", "a/*/a/"));
    assert!(!is_match("x/y", "a/*/a/"));
    assert!(!is_match("z/z", "a/*/a/"));
    assert!(!is_match("x/y/", "a/*/a/"));
    assert!(!is_match("z/z/", "a/*/a/"));
    assert!(!is_match("a/b/c/.d/e/", "a/*/a/"));
    assert!(!is_match("a", "a/*/b/"));
    assert!(!is_match("a/", "a/*/b/"));
    assert!(!is_match("b", "a/*/b/"));
    assert!(!is_match("b/", "a/*/b/"));
    assert!(!is_match("a/a", "a/*/b/"));
    assert!(!is_match("a/a/", "a/*/b/"));
    assert!(!is_match("a/b", "a/*/b/"));
    assert!(!is_match("a/b/", "a/*/b/"));
    assert!(!is_match("a/c", "a/*/b/"));
    assert!(!is_match("a/c/", "a/*/b/"));
    assert!(!is_match("a/x", "a/*/b/"));
    assert!(!is_match("a/x/", "a/*/b/"));
    assert!(!is_match("a/a/a", "a/*/b/"));
    assert!(!is_match("a/a/b", "a/*/b/"));
    assert!(is_match("a/a/b/", "a/*/b/"));
    assert!(!is_match("a/a/a/", "a/*/b/"));
    assert!(!is_match("a/a/a/a", "a/*/b/"));
    assert!(!is_match("a/a/a/a/", "a/*/b/"));
    assert!(!is_match("a/a/a/a/a", "a/*/b/"));
    assert!(!is_match("a/a/a/a/a/", "a/*/b/"));
    assert!(!is_match("x/y", "a/*/b/"));
    assert!(!is_match("z/z", "a/*/b/"));
    assert!(!is_match("x/y/", "a/*/b/"));
    assert!(!is_match("z/z/", "a/*/b/"));
    assert!(!is_match("a/b/c/.d/e/", "a/*/b/"));
}

#[test]
fn should_match_a_literal_star_when_escaped() {
    assert!(!is_match(".md", "\\*"));
    assert!(!is_match("a**a.md", "\\*"));
    assert!(!is_match("**a.md", "\\*"));
    assert!(!is_match("**/a.md", "\\*"));
    assert!(!is_match("**.md", "\\*"));
    assert!(!is_match(".md", "\\*"));
    assert!(is_match("*", "\\*"));
    assert!(!is_match("**", "\\*"));
    assert!(!is_match("*.md", "\\*"));
    assert!(!is_match(".md", "\\*.md"));
    assert!(!is_match("a**a.md", "\\*.md"));
    assert!(!is_match("**a.md", "\\*.md"));
    assert!(!is_match("**/a.md", "\\*.md"));
    assert!(!is_match("**.md", "\\*.md"));
    assert!(!is_match(".md", "\\*.md"));
    assert!(!is_match("*", "\\*.md"));
    assert!(!is_match("**", "\\*.md"));
    assert!(is_match("*.md", "\\*.md"));
    assert!(!is_match(".md", "\\**.md"));
    assert!(!is_match("a**a.md", "\\**.md"));
    assert!(is_match("**a.md", "\\**.md"));
    assert!(!is_match("**/a.md", "\\**.md"));
    assert!(is_match("**.md", "\\**.md"));
    assert!(!is_match(".md", "\\**.md"));
    assert!(!is_match("*", "\\**.md"));
    assert!(!is_match("**", "\\**.md"));
    assert!(is_match("*.md", "\\**.md"));
    assert!(!is_match(".md", "a\\**.md"));
    assert!(is_match("a**a.md", "a\\**.md"));
    assert!(!is_match("**a.md", "a\\**.md"));
    assert!(!is_match("**/a.md", "a\\**.md"));
    assert!(!is_match("**.md", "a\\**.md"));
    assert!(!is_match(".md", "a\\**.md"));
    assert!(!is_match("*", "a\\**.md"));
    assert!(!is_match("**", "a\\**.md"));
    assert!(!is_match("*.md", "a\\**.md"));
}

#[test]
fn should_match_file_paths() {
    assert!(!is_match("a/.b", "a/**/z/*.md"));
    assert!(!is_match("a/b/c/j/e/z/c.txt", "a/**/j/**/z/*.md"));
    assert!(!is_match("a/b/z/.a", "a/**/z/*.a"));
    assert!(!is_match("a/b/z/.a", "a/*/z/*.a"));
    assert!(!is_match("foo.txt", "*/*.txt"));
    assert!(is_match("a/.b", "a/.*"));
    assert!(is_match("a/b/c/d/e/j/n/p/o/z/c.md", "a/**/j/**/z/*.md"));
    assert!(is_match("a/b/c/d/e/z/c.md", "a/**/z/*.md"));
    assert!(is_match("a/b/c/xyz.md", "a/b/c/*.md"));
    assert!(is_match("a/b/z/.a", "a/*/z/.a"));
    assert!(is_match("a/bb.bb/aa/b.b/aa/c/xyz.md", "a/**/c/*.md"));
    assert!(is_match("a/bb.bb/aa/bb/aa/c/xyz.md", "a/**/c/*.md"));
    assert!(is_match("a/bb.bb/c/xyz.md", "a/*/c/*.md"));
    assert!(is_match("a/bb/c/xyz.md", "a/*/c/*.md"));
    assert!(is_match("a/bbbb/c/xyz.md", "a/*/c/*.md"));
    assert!(is_match("foo.txt", "**/foo.txt"));
    assert!(is_match("foo/bar.txt", "**/*.txt"));
    assert!(is_match("foo/bar/baz.txt", "**/*.txt"));
}

#[test]
fn should_match_leading_slashes() {
    assert!(!is_match("ef", "/*"));
    assert!(is_match("/ef", "/*"));
    assert!(is_match("/foo/bar.txt", "/foo/*"));
    assert!(is_match("/foo/bar.txt", "/foo/**"));
    assert!(is_match("/foo/bar.txt", "/foo/**/**/*.txt"));
    assert!(is_match("/foo/bar.txt", "/foo/**/**/bar.txt"));
    assert!(is_match("/foo/bar.txt", "/foo/**/*.txt"));
    assert!(is_match("/foo/bar.txt", "/foo/**/bar.txt"));
    assert!(!is_match("/foo/bar.txt", "/foo/*/bar.txt"));
    assert!(!is_match("/foo/bar/baz.txt", "/foo/*"));
    assert!(is_match("/foo/bar/baz.txt", "/foo/**"));
    assert!(is_match("/foo/bar/baz.txt", "/foo/**"));
    assert!(is_match("/foo/bar/baz.txt", "/foo/**/*.txt"));
    assert!(is_match("/foo/bar/baz.txt", "/foo/**/*/*.txt"));
    assert!(is_match("/foo/bar/baz.txt", "/foo/**/*/baz.txt"));
    assert!(!is_match("/foo/bar/baz.txt", "/foo/*.txt"));
    assert!(is_match("/foo/bar/baz.txt", "/foo/*/*.txt"));
    assert!(!is_match("/foo/bar/baz.txt", "/foo/*/*/baz.txt"));
    assert!(!is_match("/foo/bar/baz.txt", "/foo/bar**"));
    assert!(is_match("/foo/bar/baz/qux.txt", "**/*.txt"));
    assert!(!is_match("/foo/bar/baz/qux.txt", "**/.txt"));
    assert!(!is_match("/foo/bar/baz/qux.txt", "*/*.txt"));
    assert!(!is_match("/foo/bar/baz/qux.txt", "/foo/**.txt"));
    assert!(is_match("/foo/bar/baz/qux.txt", "/foo/**/*.txt"));
    assert!(!is_match("/foo/bar/baz/qux.txt", "/foo/*/*.txt"));
    assert!(!is_match("/foo/bar/baz/qux.txt", "/foo/bar**/*.txt"));
    assert!(!is_match("/.txt", "*.txt"));
    assert!(!is_match("/.txt", "/*.txt"));
    assert!(!is_match("/.txt", "*/*.txt"));
    assert!(!is_match("/.txt", "**/*.txt"));
    assert!(!is_match_with("/.txt", "*.txt", r#"{"dot":true}"#));
    assert!(is_match_with("/.txt", "/*.txt", r#"{"dot":true}"#));
    assert!(is_match_with("/.txt", "*/*.txt", r#"{"dot":true}"#));
    assert!(is_match_with("/.txt", "**/*.txt", r#"{"dot":true}"#));
}

#[test]
fn should_match_double_slashes() {
    assert!(!is_match(
        "https://foo.com/bar/baz/app.min.js",
        "https://foo.com/*"
    ));
    assert!(!is_match(
        "https://foo.com/bar/baz/app.min.js",
        "https://foo.com/*"
    ));
    assert!(is_match(
        "https://foo.com/bar/baz/app.min.js",
        "https://foo.com/**"
    ));
    assert!(!is_match_with(
        "https://foo.com/bar/baz/app.min.js",
        "https://foo.com/**",
        r#"{"noglobstar":true}"#
    ));
    assert!(is_match(
        "https://foo.com/bar/baz/app.min.js",
        "https://foo.com/**"
    ));
    assert!(is_match(
        "https://foo.com/bar/baz/app.min.js",
        "https://foo.com/**/app.min.js"
    ));
    assert!(is_match(
        "https://foo.com/bar/baz/app.min.js",
        "https://foo.com/*/*/app.min.js"
    ));
    assert!(is_match_with(
        "https://foo.com/bar/baz/app.min.js",
        "https://foo.com/*/*/app.min.js",
        r#"{"noglobstar":true}"#
    ));
    assert!(!is_match(
        "https://foo.com/bar/baz/app.min.js",
        "https://foo.com/*/app.min.js"
    ));
    assert!(!is_match(
        "https://foo.com/bar/baz/app.min.js",
        "https://foo.com/*/app.min.js"
    ));
    assert!(is_match(
        "https://foo.com/bar/baz/app.min.js",
        "https://foo.com/**/app.min.js"
    ));
    assert!(!is_match_with(
        "https://foo.com/bar/baz/app.min.js",
        "https://foo.com/**/app.min.js",
        r#"{"noglobstar":true}"#
    ));
}
