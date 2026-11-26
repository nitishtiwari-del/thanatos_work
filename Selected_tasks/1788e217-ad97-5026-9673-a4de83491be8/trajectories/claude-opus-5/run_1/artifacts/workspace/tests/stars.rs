// SPDX-License-Identifier: MIT
// Copyright (c) 2017-present, Jon Schlinkert.

//! Ported from test/stars.js of the JavaScript library.

mod support;

use support::*;

#[test]
fn should_respect_dots_defined_in_glob_pattern_micromatch_23() {
    assert!(is_match("z.js", "z*"));
    assert!(!is_match("zzjs", "z*.js"));
    assert!(!is_match("zzjs", "*z.js"));
}

#[test]
fn should_match_anything_except_slashes_and_leading_dots() {
    assert!(!is_match("a/b/c/z.js", "*.js"));
    assert!(!is_match("a/b/z.js", "*.js"));
    assert!(!is_match("a/z.js", "*.js"));
    assert!(is_match("z.js", "*.js"));
    assert!(!is_match("a/.ab", "*/*"));
    assert!(!is_match(".ab", "*"));
    assert!(is_match("z.js", "z*.js"));
    assert!(is_match("a/z", "*/*"));
    assert!(is_match("a/z.js", "*/z*.js"));
    assert!(is_match("a/z.js", "a/z*.js"));
    assert!(is_match("ab", "*"));
    assert!(is_match("abc", "*"));
    assert!(!is_match("bar", "f*"));
    assert!(!is_match("foo", "*r"));
    assert!(!is_match("foo", "b*"));
    assert!(!is_match("foo/bar", "*"));
    assert!(is_match("abc", "*c"));
    assert!(is_match("abc", "a*"));
    assert!(is_match("abc", "a*c"));
    assert!(is_match("bar", "*r"));
    assert!(is_match("bar", "b*"));
    assert!(is_match("foo", "f*"));
}

#[test]
fn should_match_spaces() {
    assert!(is_match("one abc two", "*abc*"));
    assert!(is_match("a         b", "a*b"));
}

#[test]
fn should_support_multiple_non_consecutive_stars_in_a_path_segment() {
    assert!(!is_match("foo", "*a*"));
    assert!(is_match("bar", "*a*"));
    assert!(is_match("oneabctwo", "*abc*"));
    assert!(!is_match("a-b.c-d", "*-bc-*"));
    assert!(is_match("a-b.c-d", "*-*.*-*"));
    assert!(is_match("a-b.c-d", "*-b*c-*"));
    assert!(is_match("a-b.c-d", "*-b.c-*"));
    assert!(is_match("a-b.c-d", "*.*"));
    assert!(is_match("a-b.c-d", "*.*-*"));
    assert!(is_match("a-b.c-d", "*.*-d"));
    assert!(is_match("a-b.c-d", "*.c-*"));
    assert!(is_match("a-b.c-d", "*b.*d"));
    assert!(is_match("a-b.c-d", "a*.c*"));
    assert!(is_match("a-b.c-d", "a-*.*-d"));
    assert!(is_match("a.b", "*.*"));
    assert!(is_match("a.b", "*.b"));
    assert!(is_match("a.b", "a.*"));
    assert!(is_match("a.b", "a.b"));
}

#[test]
fn should_support_multiple_stars_in_a_segment() {
    assert!(!is_match("a-b.c-d", "**-bc-**"));
    assert!(is_match("a-b.c-d", "**-**.**-**"));
    assert!(is_match("a-b.c-d", "**-b**c-**"));
    assert!(is_match("a-b.c-d", "**-b.c-**"));
    assert!(is_match("a-b.c-d", "**.**"));
    assert!(is_match("a-b.c-d", "**.**-**"));
    assert!(is_match("a-b.c-d", "**.**-d"));
    assert!(is_match("a-b.c-d", "**.c-**"));
    assert!(is_match("a-b.c-d", "**b.**d"));
    assert!(is_match("a-b.c-d", "a**.c**"));
    assert!(is_match("a-b.c-d", "a-**.**-d"));
    assert!(is_match("a.b", "**.**"));
    assert!(is_match("a.b", "**.b"));
    assert!(is_match("a.b", "a.**"));
    assert!(is_match("a.b", "a.b"));
}

#[test]
fn should_return_true_when_one_of_the_given_patterns_matches_the_string() {
    assert!(is_match("/ab", "*/*"));
    assert!(is_match(".", "."));
    assert!(!is_match("a/.b", "a/"));
    assert!(is_match("/ab", "/*"));
    assert!(is_match("/ab", "/??"));
    assert!(is_match("/ab", "/?b"));
    assert!(is_match("/cd", "/*"));
    assert!(is_match("a", "a"));
    assert!(is_match("a/.b", "a/.*"));
    assert!(is_match("a/b", "?/?"));
    assert!(is_match("a/b/c/d/e/j/n/p/o/z/c.md", "a/**/j/**/z/*.md"));
    assert!(is_match("a/b/c/d/e/z/c.md", "a/**/z/*.md"));
    assert!(is_match("a/b/c/xyz.md", "a/b/c/*.md"));
    assert!(is_match("a/b/c/xyz.md", "a/b/c/*.md"));
    assert!(is_match("a/b/z/.a", "a/*/z/.a"));
    assert!(!is_match("a/b/z/.a", "bz"));
    assert!(is_match("a/bb.bb/aa/b.b/aa/c/xyz.md", "a/**/c/*.md"));
    assert!(is_match("a/bb.bb/aa/bb/aa/c/xyz.md", "a/**/c/*.md"));
    assert!(is_match("a/bb.bb/c/xyz.md", "a/*/c/*.md"));
    assert!(is_match("a/bb/c/xyz.md", "a/*/c/*.md"));
    assert!(is_match("a/bbbb/c/xyz.md", "a/*/c/*.md"));
    assert!(is_match("aaa", "*"));
    assert!(is_match("ab", "*"));
    assert!(is_match("ab", "ab"));
}

#[test]
fn should_return_false_when_the_path_does_not_match_the_pattern() {
    assert!(!is_match_any("/ab", &["*/"]));
    assert!(!is_match_any("/ab", &["*/a"]));
    assert!(!is_match_any("/ab", &["/"]));
    assert!(!is_match_any("/ab", &["/?"]));
    assert!(!is_match_any("/ab", &["/a"]));
    assert!(!is_match_any("/ab", &["?/?"]));
    assert!(!is_match_any("/ab", &["a/*"]));
    assert!(!is_match_any("a/.b", &["a/"]));
    assert!(!is_match_any("a/b/c", &["a/*"]));
    assert!(!is_match_any("a/b/c", &["a/b"]));
    assert!(!is_match_any("a/b/c/d/e/z/c.md", &["b/c/d/e"]));
    assert!(!is_match_any("a/b/z/.a", &["b/z"]));
    assert!(!is_match_any("ab", &["*/*"]));
    assert!(!is_match_any("ab", &["/a"]));
    assert!(!is_match_any("ab", &["a"]));
    assert!(!is_match_any("ab", &["b"]));
    assert!(!is_match_any("ab", &["c"]));
    assert!(!is_match_any("abcd", &["ab"]));
    assert!(!is_match_any("abcd", &["bc"]));
    assert!(!is_match_any("abcd", &["c"]));
    assert!(!is_match_any("abcd", &["cd"]));
    assert!(!is_match_any("abcd", &["d"]));
    assert!(!is_match_any("abcd", &["f"]));
    assert!(!is_match_any("ef", &["/*"]));
}

#[test]
fn should_match_a_path_segment_for_each_single_star() {
    assert!(!is_match("aaa", "*/*/*"));
    assert!(!is_match("aaa/bb/aa/rr", "*/*/*"));
    assert!(!is_match("aaa/bba/ccc", "aaa*"));
    assert!(!is_match("aaa/bba/ccc", "aaa**"));
    assert!(!is_match("aaa/bba/ccc", "aaa/*"));
    assert!(!is_match("aaa/bba/ccc", "aaa/*ccc"));
    assert!(!is_match("aaa/bba/ccc", "aaa/*z"));
    assert!(!is_match("aaa/bbb", "*/*/*"));
    assert!(!is_match("ab/zzz/ejkl/hi", "*/*jk*/*i"));
    assert!(is_match("aaa/bba/ccc", "*/*/*"));
    assert!(is_match("aaa/bba/ccc", "aaa/**"));
    assert!(is_match("aaa/bbb", "aaa/*"));
    assert!(is_match("ab/zzz/ejkl/hi", "*/*z*/*/*i"));
    assert!(is_match("abzzzejklhi", "*j*i"));
}

#[test]
fn should_support_single_globs() {
    assert!(is_match("a", "*"));
    assert!(is_match("b", "*"));
    assert!(!is_match("a/a", "*"));
    assert!(!is_match("a/a/a", "*"));
    assert!(!is_match("a/a/b", "*"));
    assert!(!is_match("a/a/a/a", "*"));
    assert!(!is_match("a/a/a/a/a", "*"));
    assert!(!is_match("a", "*/*"));
    assert!(is_match("a/a", "*/*"));
    assert!(!is_match("a/a/a", "*/*"));
    assert!(!is_match("a", "*/*/*"));
    assert!(!is_match("a/a", "*/*/*"));
    assert!(is_match("a/a/a", "*/*/*"));
    assert!(!is_match("a/a/a/a", "*/*/*"));
    assert!(!is_match("a", "*/*/*/*"));
    assert!(!is_match("a/a", "*/*/*/*"));
    assert!(!is_match("a/a/a", "*/*/*/*"));
    assert!(is_match("a/a/a/a", "*/*/*/*"));
    assert!(!is_match("a/a/a/a/a", "*/*/*/*"));
    assert!(!is_match("a", "*/*/*/*/*"));
    assert!(!is_match("a/a", "*/*/*/*/*"));
    assert!(!is_match("a/a/a", "*/*/*/*/*"));
    assert!(!is_match("a/a/b", "*/*/*/*/*"));
    assert!(!is_match("a/a/a/a", "*/*/*/*/*"));
    assert!(is_match("a/a/a/a/a", "*/*/*/*/*"));
    assert!(!is_match("a/a/a/a/a/a", "*/*/*/*/*"));
    assert!(!is_match("a", "a/*"));
    assert!(is_match("a/a", "a/*"));
    assert!(!is_match("a/a/a", "a/*"));
    assert!(!is_match("a/a/a/a", "a/*"));
    assert!(!is_match("a/a/a/a/a", "a/*"));
    assert!(!is_match("a", "a/*/*"));
    assert!(!is_match("a/a", "a/*/*"));
    assert!(is_match("a/a/a", "a/*/*"));
    assert!(!is_match("b/a/a", "a/*/*"));
    assert!(!is_match("a/a/a/a", "a/*/*"));
    assert!(!is_match("a/a/a/a/a", "a/*/*"));
    assert!(!is_match("a", "a/*/*/*"));
    assert!(!is_match("a/a", "a/*/*/*"));
    assert!(!is_match("a/a/a", "a/*/*/*"));
    assert!(is_match("a/a/a/a", "a/*/*/*"));
    assert!(!is_match("a/a/a/a/a", "a/*/*/*"));
    assert!(!is_match("a", "a/*/*/*/*"));
    assert!(!is_match("a/a", "a/*/*/*/*"));
    assert!(!is_match("a/a/a", "a/*/*/*/*"));
    assert!(!is_match("a/a/b", "a/*/*/*/*"));
    assert!(!is_match("a/a/a/a", "a/*/*/*/*"));
    assert!(is_match("a/a/a/a/a", "a/*/*/*/*"));
    assert!(!is_match("a", "a/*/a"));
    assert!(!is_match("a/a", "a/*/a"));
    assert!(is_match("a/a/a", "a/*/a"));
    assert!(!is_match("a/a/b", "a/*/a"));
    assert!(!is_match("a/a/a/a", "a/*/a"));
    assert!(!is_match("a/a/a/a/a", "a/*/a"));
    assert!(!is_match("a", "a/*/b"));
    assert!(!is_match("a/a", "a/*/b"));
    assert!(!is_match("a/a/a", "a/*/b"));
    assert!(is_match("a/a/b", "a/*/b"));
    assert!(!is_match("a/a/a/a", "a/*/b"));
    assert!(!is_match("a/a/a/a/a", "a/*/b"));
}

#[test]
fn should_only_match_a_single_folder_per_star_when_globstars_are_used() {
    assert!(!is_match("a", "*/**/a"));
    assert!(!is_match("a/a/b", "*/**/a"));
    assert!(is_match("a/a", "*/**/a"));
    assert!(is_match("a/a/a", "*/**/a"));
    assert!(is_match("a/a/a/a", "*/**/a"));
    assert!(is_match("a/a/a/a/a", "*/**/a"));
}

#[test]
fn should_not_match_a_trailing_slash_when_a_star_is_last_char() {
    assert!(!is_match("a", "*/"));
    assert!(!is_match("a", "*/*"));
    assert!(!is_match("a", "a/*"));
    assert!(!is_match("a/", "*/*"));
    assert!(!is_match("a/", "a/*"));
    assert!(!is_match("a/a", "*"));
    assert!(!is_match("a/a", "*/"));
    assert!(!is_match("a/x/y", "*/"));
    assert!(!is_match("a/x/y", "*/*"));
    assert!(!is_match("a/x/y", "a/*"));
    assert!(!is_match_with("a/", "*", r#"{"strictSlashes":true}"#));
    assert!(is_match("a/", "*"));
    assert!(is_match("a", "*"));
    assert!(is_match("a/", "*/"));
    assert!(is_match("a/", "*{,/}"));
    assert!(is_match("a/a", "*/*"));
    assert!(is_match("a/a", "a/*"));
}

#[test]
fn should_work_with_file_extensions() {
    assert!(!is_match("a.txt", "a/**/*.txt"));
    assert!(is_match("a/x/y.txt", "a/**/*.txt"));
    assert!(!is_match("a/x/y/z", "a/**/*.txt"));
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
fn should_not_match_slashes_when_globstars_are_not_exclusive_in_a_path_se() {
    assert!(!is_match("foo/baz/bar", "foo**bar"));
    assert!(is_match("foobazbar", "foo**bar"));
}

#[test]
fn should_match_slashes_when_defined_in_braces() {
    assert!(is_match("foo", "foo{,/**}"));
}

#[test]
fn should_correctly_match_slashes() {
    assert!(!is_match("a/b", "a*"));
    assert!(!is_match("a/a/bb", "a/**/b"));
    assert!(!is_match("a/bb", "a/**/b"));
    assert!(!is_match("foo", "*/**"));
    assert!(!is_match("foo/bar", "**/"));
    assert!(!is_match("foo/bar", "**/*/"));
    assert!(!is_match("foo/bar", "*/*/"));
    assert!(!is_match_with(
        "foo/bar/",
        "**/*",
        r#"{"strictSlashes":true}"#
    ));
    assert!(is_match("/home/foo/..", "**/.."));
    assert!(is_match("a", "**/a"));
    assert!(is_match("a/a", "**"));
    assert!(is_match("a/a", "a/**"));
    assert!(is_match("a/", "a/**"));
    assert!(is_match("a", "a/**"));
    assert!(!is_match("a/a", "**/"));
    assert!(is_match("a", "**/a/**"));
    assert!(is_match("a", "a/**"));
    assert!(!is_match("a/a", "**/"));
    assert!(is_match("a/a", "*/**/a"));
    assert!(is_match("a", "a/**"));
    assert!(is_match("foo/", "*/**"));
    assert!(is_match("foo/bar", "**/*"));
    assert!(is_match("foo/bar", "*/*"));
    assert!(is_match("foo/bar", "*/**"));
    assert!(is_match("foo/bar/", "**/"));
    assert!(is_match("foo/bar/", "**/*"));
    assert!(is_match("foo/bar/", "**/*/"));
    assert!(is_match("foo/bar/", "*/**"));
    assert!(is_match("foo/bar/", "*/*/"));
    assert!(!is_match("bar/baz/foo", "*/foo"));
    assert!(!is_match("deep/foo/bar", "**/bar/*"));
    assert!(!is_match("deep/foo/bar/baz/x", "*/bar/**"));
    assert!(!is_match("ef", "/*"));
    assert!(!is_match("foo/bar", "foo?bar"));
    assert!(!is_match("foo/bar/baz", "**/bar*"));
    assert!(!is_match("foo/bar/baz", "**/bar**"));
    assert!(!is_match("foo/baz/bar", "foo**bar"));
    assert!(!is_match("foo/baz/bar", "foo*bar"));
    assert!(is_match("foo", "foo/**"));
    assert!(is_match("/ab", "/*"));
    assert!(is_match("/cd", "/*"));
    assert!(is_match("/ef", "/*"));
    assert!(is_match("a/b/j/c/z/x.md", "a/**/j/**/z/*.md"));
    assert!(is_match("a/j/z/x.md", "a/**/j/**/z/*.md"));
    assert!(is_match("bar/baz/foo", "**/foo"));
    assert!(is_match("deep/foo/bar/baz", "**/bar/*"));
    assert!(is_match("deep/foo/bar/baz/", "**/bar/**"));
    assert!(is_match("deep/foo/bar/baz/x", "**/bar/*/*"));
    assert!(is_match("foo/b/a/z/bar", "foo/**/**/bar"));
    assert!(is_match("foo/b/a/z/bar", "foo/**/bar"));
    assert!(is_match("foo/bar", "foo/**/**/bar"));
    assert!(is_match("foo/bar", "foo/**/bar"));
    assert!(is_match("foo/bar/baz/x", "*/bar/**"));
    assert!(is_match("foo/baz/bar", "foo/**/**/bar"));
    assert!(is_match("foo/baz/bar", "foo/**/bar"));
    assert!(is_match("XXX/foo", "**/foo"));
}

#[test]
fn should_ignore_leading_when_defined_on_pattern() {
    assert!(is_match("ab", "./*"));
    assert!(!is_match("ab", "./*/"));
    assert!(is_match("ab/", "./*/"));
}

#[test]
fn should_optionally_match_trailing_slashes_with_braces() {
    assert!(is_match("foo", "**/*"));
    assert!(is_match("foo", "**/*{,/}"));
    assert!(is_match("foo/", "**/*{,/}"));
    assert!(is_match("foo/bar", "**/*{,/}"));
    assert!(is_match("foo/bar/", "**/*{,/}"));
}
