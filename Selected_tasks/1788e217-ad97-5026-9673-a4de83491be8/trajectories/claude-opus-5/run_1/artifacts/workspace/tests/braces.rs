// SPDX-License-Identifier: MIT
// Copyright (c) 2017-present, Jon Schlinkert.

//! Ported from test/braces.js of the JavaScript library.

mod support;

use support::*;

#[test]
fn should_not_match_with_brace_patterns_when_disabled() {
    assert_eq!(match_all(&["a", "b", "c"], "{a,b,c,d}"), ["a", "b", "c"]);
    assert!(match_all_with(&["a", "b", "c"], "{a,b,c,d}", r#"{"nobrace":true}"#).is_empty());
    assert!(match_all_with(&["1", "2", "3"], "{1..2}", r#"{"nobrace":true}"#).is_empty());
    assert!(!is_match_with("a/a", "a/{a,b}", r#"{"nobrace":true}"#));
    assert!(!is_match_with("a/b", "a/{a,b}", r#"{"nobrace":true}"#));
    assert!(!is_match_with("a/c", "a/{a,b}", r#"{"nobrace":true}"#));
    assert!(!is_match_with("b/b", "a/{a,b}", r#"{"nobrace":true}"#));
    assert!(!is_match_with("b/b", "a/{a,b,c}", r#"{"nobrace":true}"#));
    assert!(!is_match_with("a/c", "a/{a,b,c}", r#"{"nobrace":true}"#));
    assert!(!is_match_with("a/a", "a/{a..c}", r#"{"nobrace":true}"#));
    assert!(!is_match_with("a/b", "a/{a..c}", r#"{"nobrace":true}"#));
    assert!(!is_match_with("a/c", "a/{a..c}", r#"{"nobrace":true}"#));
}

#[test]
fn should_treat_single_set_braces_as_literals() {
    assert!(is_match("a {abc} b", "a {abc} b"));
    assert!(is_match("a {a-b-c} b", "a {a-b-c} b"));
    assert!(is_match("a {a.c} b", "a {a.c} b"));
}

#[test]
fn should_match_literal_braces_when_escaped() {
    assert!(is_match("a {1,2}", "a \\{1,2\\}"));
    assert!(is_match("a {a..b}", "a \\{a..b\\}"));
}

#[test]
fn should_match_using_brace_patterns() {
    assert!(!is_match("a/c", "a/{a,b}"));
    assert!(!is_match("b/b", "a/{a,b,c}"));
    assert!(!is_match("b/b", "a/{a,b}"));
    assert!(is_match("a/a", "a/{a,b}"));
    assert!(is_match("a/b", "a/{a,b}"));
    assert!(is_match("a/c", "a/{a,b,c}"));
}

#[test]
fn should_support_brace_ranges() {
    assert!(is_match("a/a", "a/{a..c}"));
    assert!(is_match("a/b", "a/{a..c}"));
    assert!(is_match("a/c", "a/{a..c}"));
}

#[test]
fn should_support_kleene_stars() {
    assert!(is_match("ab", "{ab,c}*"));
    assert!(is_match("abab", "{ab,c}*"));
    assert!(is_match("abc", "{ab,c}*"));
    assert!(is_match("c", "{ab,c}*"));
    assert!(is_match("cab", "{ab,c}*"));
    assert!(is_match("cc", "{ab,c}*"));
    assert!(is_match("ababab", "{ab,c}*"));
    assert!(is_match("ababc", "{ab,c}*"));
    assert!(is_match("abcab", "{ab,c}*"));
    assert!(is_match("abcc", "{ab,c}*"));
    assert!(is_match("cabab", "{ab,c}*"));
    assert!(is_match("cabc", "{ab,c}*"));
    assert!(is_match("ccab", "{ab,c}*"));
    assert!(is_match("ccc", "{ab,c}*"));
}

#[test]
fn should_not_convert_braces_inside_brackets() {
    assert!(is_match("foo{}baz", "foo[{a,b}]+baz"));
    assert!(is_match("{a}{b}{c}", "[abc{}]+"));
}

#[test]
fn should_support_braces_containing_slashes() {
    assert!(is_match("a", "{/,}a/**"));
    assert!(is_match("aa.txt", "a{a,b/}*.txt"));
    assert!(is_match("ab/.txt", "a{a,b/}*.txt"));
    assert!(is_match("ab/a.txt", "a{a,b/}*.txt"));
    assert!(is_match("a/", "a/**{/,}"));
    assert!(is_match("a/a", "a/**{/,}"));
    assert!(is_match("a/a/", "a/**{/,}"));
}

#[test]
fn should_support_braces_with_empty_elements() {
    assert!(!is_match("abc.txt", "a{,b}.txt"));
    assert!(!is_match("abc.txt", "a{a,b,}.txt"));
    assert!(!is_match("abc.txt", "a{b,}.txt"));
    assert!(is_match("a.txt", "a{,b}.txt"));
    assert!(is_match("a.txt", "a{b,}.txt"));
    assert!(is_match("aa.txt", "a{a,b,}.txt"));
    assert!(is_match("aa.txt", "a{a,b,}.txt"));
    assert!(is_match("ab.txt", "a{,b}.txt"));
    assert!(is_match("ab.txt", "a{b,}.txt"));
}

#[test]
fn should_support_braces_with_slashes_and_empty_elements() {
    assert!(is_match("a.txt", "a{,/}*.txt"));
    assert!(is_match("ab.txt", "a{,/}*.txt"));
    assert!(is_match("a/b.txt", "a{,/}*.txt"));
    assert!(is_match("a/ab.txt", "a{,/}*.txt"));
}

#[test]
fn should_support_braces_with_stars() {
    assert!(is_match("a.txt", "a{,.*{foo,db},\\(bar\\)}.txt"));
    assert!(!is_match("adb.txt", "a{,.*{foo,db},\\(bar\\)}.txt"));
    assert!(is_match("a.db.txt", "a{,.*{foo,db},\\(bar\\)}.txt"));
    assert!(is_match("a.txt", "a{,*.{foo,db},\\(bar\\)}.txt"));
    assert!(!is_match("adb.txt", "a{,*.{foo,db},\\(bar\\)}.txt"));
    assert!(is_match("a.db.txt", "a{,*.{foo,db},\\(bar\\)}.txt"));
    assert!(is_match("a", "a{,.*{foo,db},\\(bar\\)}"));
    assert!(!is_match("adb", "a{,.*{foo,db},\\(bar\\)}"));
    assert!(is_match("a.db", "a{,.*{foo,db},\\(bar\\)}"));
    assert!(is_match("a", "a{,*.{foo,db},\\(bar\\)}"));
    assert!(!is_match("adb", "a{,*.{foo,db},\\(bar\\)}"));
    assert!(is_match("a.db", "a{,*.{foo,db},\\(bar\\)}"));
    assert!(!is_match("a", "{,.*{foo,db},\\(bar\\)}"));
    assert!(!is_match("adb", "{,.*{foo,db},\\(bar\\)}"));
    assert!(!is_match("a.db", "{,.*{foo,db},\\(bar\\)}"));
    assert!(is_match(".db", "{,.*{foo,db},\\(bar\\)}"));
    assert!(!is_match("a", "{,*.{foo,db},\\(bar\\)}"));
    assert!(is_match("a", "{*,*.{foo,db},\\(bar\\)}"));
    assert!(!is_match("adb", "{,*.{foo,db},\\(bar\\)}"));
    assert!(is_match("a.db", "{,*.{foo,db},\\(bar\\)}"));
}

#[test]
fn should_support_braces_in_patterns_with_globstars() {
    assert!(!is_match("a/b/c/xyz.md", "a/b/**/c{d,e}/**/xyz.md"));
    assert!(!is_match("a/b/d/xyz.md", "a/b/**/c{d,e}/**/xyz.md"));
    assert!(is_match("a/b/cd/xyz.md", "a/b/**/c{d,e}/**/xyz.md"));
    assert!(is_match("a/b/c/xyz.md", "a/b/**/{c,d,e}/**/xyz.md"));
    assert!(is_match("a/b/d/xyz.md", "a/b/**/{c,d,e}/**/xyz.md"));
}

#[test]
fn should_support_braces_with_globstars_slashes_and_empty_elements() {
    assert!(is_match("a.txt", "a{,/**/}*.txt"));
    assert!(is_match("a/b.txt", "a{,/**/,/}*.txt"));
    assert!(is_match("a/x/y.txt", "a{,/**/}*.txt"));
    assert!(!is_match("a/x/y/z", "a{,/**/}*.txt"));
}

#[test]
fn should_support_braces_with_globstars_and_empty_elements() {
    assert!(is_match("a/b/foo/bar/baz.qux", "a/b{,/**}/bar{,/**}/*.*"));
    assert!(is_match("a/b/bar/baz.qux", "a/b{,/**}/bar{,/**}/*.*"));
}

#[test]
fn should_support_kleene_plus() {
    assert!(is_match("ab", "{ab,c}+"));
    assert!(is_match("abab", "{ab,c}+"));
    assert!(is_match("abc", "{ab,c}+"));
    assert!(is_match("c", "{ab,c}+"));
    assert!(is_match("cab", "{ab,c}+"));
    assert!(is_match("cc", "{ab,c}+"));
    assert!(is_match("ababab", "{ab,c}+"));
    assert!(is_match("ababc", "{ab,c}+"));
    assert!(is_match("abcab", "{ab,c}+"));
    assert!(is_match("abcc", "{ab,c}+"));
    assert!(is_match("cabab", "{ab,c}+"));
    assert!(is_match("cabc", "{ab,c}+"));
    assert!(is_match("ccab", "{ab,c}+"));
    assert!(is_match("ccc", "{ab,c}+"));
    assert!(is_match("ccc", "{a,b,c}+"));
    assert!(is_match("a", "{a,b,c}+"));
    assert!(is_match("b", "{a,b,c}+"));
    assert!(is_match("c", "{a,b,c}+"));
    assert!(is_match("aa", "{a,b,c}+"));
    assert!(is_match("ab", "{a,b,c}+"));
    assert!(is_match("ac", "{a,b,c}+"));
    assert!(is_match("ba", "{a,b,c}+"));
    assert!(is_match("bb", "{a,b,c}+"));
    assert!(is_match("bc", "{a,b,c}+"));
    assert!(is_match("ca", "{a,b,c}+"));
    assert!(is_match("cb", "{a,b,c}+"));
    assert!(is_match("cc", "{a,b,c}+"));
    assert!(is_match("aaa", "{a,b,c}+"));
    assert!(is_match("aab", "{a,b,c}+"));
    assert!(is_match("abc", "{a,b,c}+"));
}

#[test]
fn should_support_braces() {
    assert!(is_match("a", "{a,b,c}"));
    assert!(is_match("b", "{a,b,c}"));
    assert!(is_match("c", "{a,b,c}"));
    assert!(!is_match("aa", "{a,b,c}"));
    assert!(!is_match("bb", "{a,b,c}"));
    assert!(!is_match("cc", "{a,b,c}"));
}
