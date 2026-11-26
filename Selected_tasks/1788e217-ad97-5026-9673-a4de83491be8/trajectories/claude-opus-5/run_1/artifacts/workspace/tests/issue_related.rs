// SPDX-License-Identifier: MIT
// Copyright (c) 2017-present, Jon Schlinkert.

//! Ported from test/issue-related.js of the JavaScript library.

mod support;

use support::*;

#[test]
fn should_match_with_braces_see_picomatch_issues_8() {
    assert!(is_match_with(
        "directory/.test.txt",
        "{file.txt,directory/**/*}",
        r#"{"dot":true}"#
    ));
    assert!(is_match_with(
        "directory/test.txt",
        "{file.txt,directory/**/*}",
        r#"{"dot":true}"#
    ));
    assert!(!is_match(
        "directory/.test.txt",
        "{file.txt,directory/**/*}"
    ));
    assert!(is_match("directory/test.txt", "{file.txt,directory/**/*}"));
}

#[test]
fn should_match_japanese_characters_see_micromatch_issues_127() {
    assert!(is_match("フォルダ/aaa.js", "フ*/**/*"));
    assert!(is_match("フォルダ/aaa.js", "フォ*/**/*"));
    assert!(is_match("フォルダ/aaa.js", "フォル*/**/*"));
    assert!(is_match("フォルダ/aaa.js", "フ*ル*/**/*"));
    assert!(is_match("フォルダ/aaa.js", "フォルダ/**/*"));
}

#[test]
fn micromatch_issue_15() {
    assert!(is_match("a/b-c/d/e/z.js", "a/b-*/**/z.js"));
    assert!(is_match("z.js", "z*"));
    assert!(is_match("z.js", "**/z*"));
    assert!(is_match("z.js", "**/z*.js"));
    assert!(is_match("z.js", "**/*.js"));
    assert!(is_match("foo", "**/foo"));
}

#[test]
fn micromatch_issue_23() {
    assert!(!is_match("zzjs", "z*.js"));
    assert!(!is_match("zzjs", "*z.js"));
}

#[test]
fn micromatch_issue_24() {
    assert!(!is_match("a/b/c/d/", "a/b/**/f"));
    assert!(is_match("a", "a/**"));
    assert!(is_match("a", "**"));
    assert!(is_match("a/", "**"));
    assert!(is_match("a/b/c/d", "**"));
    assert!(is_match("a/b/c/d/", "**"));
    assert!(is_match("a/b/c/d/", "**/**"));
    assert!(is_match("a/b/c/d/", "**/b/**"));
    assert!(is_match("a/b/c/d/", "a/b/**"));
    assert!(is_match("a/b/c/d/", "a/b/**/"));
    assert!(is_match("a/b/c/d/e.f", "a/b/**/**/*.*"));
    assert!(is_match("a/b/c/d/e.f", "a/b/**/*.*"));
    assert!(is_match("a/b/c/d/g/e.f", "a/b/**/d/**/*.*"));
    assert!(is_match("a/b/c/d/g/g/e.f", "a/b/**/d/**/*.*"));
}

#[test]
fn micromatch_issue_58_only_match_nested_dirs_when_is_the_only_thing_in_a() {
    assert!(!is_match("a/b/c", "a/b**"));
    assert!(!is_match("a/c/b", "a/**b"));
}

#[test]
fn micromatch_issue_79() {
    assert!(is_match("a/foo.js", "**/foo.js"));
    assert!(is_match("foo.js", "**/foo.js"));
    assert!(is_match_with("a/foo.js", "**/foo.js", r#"{"dot":true}"#));
    assert!(is_match_with("foo.js", "**/foo.js", r#"{"dot":true}"#));
}

#[test]
fn picomatch_issue_142_should_match_trailing_globstars_in_parens() {
    assert!(is_match("test/utils", "test(/utils/**)"));
    assert!(is_match("test/utils", "test?(/utils/**)"));
    assert!(is_match("test/utils/file", "test(/utils/**)"));
    assert!(is_match("test/utils/file", "test?(/utils/**)"));
    assert!(!is_match("test", "test(/utils/**)"));
    assert!(is_match("test", "test?(/utils/**)"));
    assert!(!is_match_with(
        "test/utils",
        "test(/utils/**)",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match("test/utils", "test(/utils/**)/file"));
}

#[test]
fn should_treat_a_leading_followed_by_a_literal_as_a_single_star_picomatc() {
    assert!(!is_match("somepath/test.thing.js", "**.thing.js"));
    assert!(!is_match("a/b/c.js", "**.js"));
    assert!(!is_match("somepath/test.dash-thing.js", "**.dash-thing.js"));
    assert!(is_match("test.thing.js", "**.thing.js"));
    assert!(is_match("somepath/test.thing.js", "**/*.thing.js"));
}
