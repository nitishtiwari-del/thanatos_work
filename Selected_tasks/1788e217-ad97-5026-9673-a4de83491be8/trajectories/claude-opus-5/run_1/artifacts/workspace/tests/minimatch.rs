// SPDX-License-Identifier: MIT
// Copyright (c) 2017-present, Jon Schlinkert.

//! Ported from test/minimatch.js of the JavaScript library.

mod support;

use support::*;

#[test]
fn https_github_com_isaacs_minimatch_issues_29() {
    assert!(is_match("foo/bar.txt", "foo/**/*.txt"));
    assert!(!is_match("n/!(axios)/**", "n/axios/a.js"));
}

#[test]
fn https_github_com_isaacs_minimatch_issues_50() {
    assert!(is_match("foo/bar-[ABC].txt", "foo/**/*-\\[ABC\\].txt"));
    assert!(!is_match("foo/bar-[ABC].txt", "foo/**/*-\\[abc\\].txt"));
    assert!(is_match_with(
        "foo/bar-[ABC].txt",
        "foo/**/*-\\[abc\\].txt",
        r#"{"nocase":true}"#
    ));
}

#[test]
fn https_github_com_isaacs_minimatch_issues_67_should_work_consistently_w() {
    assert!(is_match(
        "node_modules/foobar/foo.bar",
        "node_modules/foobar/**/*.bar"
    ));
}

#[test]
fn https_github_com_isaacs_minimatch_issues_75() {
    assert!(is_match("foo/baz.qux.js", "foo/@(baz.qux).js"));
    assert!(is_match("foo/baz.qux.js", "foo/+(baz.qux).js"));
    assert!(is_match("foo/baz.qux.js", "foo/*(baz.qux).js"));
    assert!(!is_match("foo/baz.qux.js", "foo/!(baz.qux).js"));
    assert!(!is_match("foo/bar/baz.qux.js", "foo/*/!(baz.qux).js"));
    assert!(!is_match("foo/bar/bazqux.js", "**/!(bazqux).js"));
    assert!(!is_match("foo/bar/bazqux.js", "**/bar/!(bazqux).js"));
    assert!(!is_match("foo/bar/bazqux.js", "foo/**/!(bazqux).js"));
    assert!(!is_match("foo/bar/bazqux.js", "foo/**/!(bazqux)*.js"));
    assert!(!is_match("foo/bar/baz.qux.js", "foo/**/!(baz.qux)*.js"));
    assert!(!is_match("foo/bar/baz.qux.js", "foo/**/!(baz.qux).js"));
    assert!(!is_match("foobar.js", "!(foo)*.js"));
    assert!(!is_match("foo.js", "!(foo).js"));
    assert!(!is_match("foo.js", "!(foo)*.js"));
}

#[test]
fn https_github_com_isaacs_minimatch_issues_78() {
    assert!(is_match_with(
        "a\\b\\c.txt",
        "a/**/*.txt",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "a/b/c.txt",
        "a/**/*.txt",
        r#"{"windows":true}"#
    ));
}

#[test]
fn https_github_com_isaacs_minimatch_issues_82() {
    assert!(is_match("src/test/a.js", "**/test/**"));
}

#[test]
fn https_github_com_isaacs_minimatch_issues_83() {
    assert!(!is_match("foo/!(bar)/**", "foo/bar/a.js"));
}
