// SPDX-License-Identifier: MIT
// Copyright (c) 2017-present, Jon Schlinkert.

//! Ported from test/non-globs.js of the JavaScript library.

mod support;

use support::*;

#[test]
fn should_match_non_globs() {
    assert!(!is_match("/ab", "/a"));
    assert!(!is_match("a/a", "a/b"));
    assert!(!is_match("a/a", "a/c"));
    assert!(!is_match("a/b", "a/c"));
    assert!(!is_match("a/c", "a/b"));
    assert!(!is_match("aaa", "aa"));
    assert!(!is_match("ab", "/a"));
    assert!(!is_match("ab", "a"));
    assert!(is_match("/a", "/a"));
    assert!(is_match("/a/", "/a/"));
    assert!(is_match("/a/a", "/a/a"));
    assert!(is_match("/a/a/", "/a/a/"));
    assert!(is_match("/a/a/a", "/a/a/a"));
    assert!(is_match("/a/a/a/", "/a/a/a/"));
    assert!(is_match("/a/a/a/a", "/a/a/a/a"));
    assert!(is_match("/a/a/a/a/a", "/a/a/a/a/a"));
    assert!(is_match("a", "a"));
    assert!(is_match("a/", "a/"));
    assert!(is_match("a/a", "a/a"));
    assert!(is_match("a/a/", "a/a/"));
    assert!(is_match("a/a/a", "a/a/a"));
    assert!(is_match("a/a/a/", "a/a/a/"));
    assert!(is_match("a/a/a/a", "a/a/a/a"));
    assert!(is_match("a/a/a/a/a", "a/a/a/a/a"));
}

#[test]
fn should_match_literal_dots() {
    assert!(is_match(".", "."));
    assert!(is_match("..", ".."));
    assert!(!is_match("...", ".."));
    assert!(is_match("...", "..."));
    assert!(is_match("....", "...."));
    assert!(!is_match("....", "..."));
}

#[test]
fn should_handle_escaped_characters_as_literals() {
    assert!(!is_match("abc", "abc\\*"));
    assert!(is_match("abc*", "abc\\*"));
}

#[test]
fn should_match_windows_paths() {
    assert!(is_match_with("aaa\\bbb", "aaa/bbb", r#"{"windows":true}"#));
    assert!(is_match_with("aaa/bbb", "aaa/bbb", r#"{"windows":true}"#));
}
