// SPDX-License-Identifier: MIT
// Copyright (c) 2017-present, Jon Schlinkert.

//! Ported from test/options.maxExtglobRecursion.js of the JavaScript library.

mod support;

use support::*;

#[test]
fn should_preserve_non_risky_extglobs_by_default() {
    assert!(is_match("abcabc", "+(abc)"));
    assert!(is_match("foobar", "*(foo|bar)"));
    assert!(is_match("a", "(a|@(b|c)|d)"));
    assert!(is_match("fffooo", "*(*(f)*(o))"));
    assert!(is_match("abc", "+(*)c"));
}

#[test]
fn should_allow_limited_nested_repeated_extglobs_when_configured() {
    assert!(is_match_with(
        "aaa",
        "+(+(a))",
        r#"{"maxExtglobRecursion":1}"#
    ));
    assert!(is_match_with(
        "aaa",
        "*(+(a))",
        r#"{"maxExtglobRecursion":1}"#
    ));
}

#[test]
fn should_rewrite_risky_repeated_extglobs_embedded_in_larger_patterns() {
    assert!(is_match("foo/+(a|aa)/bar", "foo/+(a|aa)/bar"));
    assert!(!is_match("foo/aa/bar", "foo/+(a|aa)/bar"));
    assert!(is_match("x+(a|aa)y", "x+(a|aa)y"));
    assert!(!is_match("xaay", "x+(a|aa)y"));
}

#[test]
fn should_rewrite_star_only_repeated_extglobs_embedded_in_larger_patterns() {
    assert!(is_match("prefoopost", "pre*(*(f)*(o))post"));
}

#[test]
fn should_rewrite_star_only_repeated_extglobs() {
    assert!(is_match("fff", "*(*(f))"));
}

#[test]
fn should_rewrite_multi_branch_star_only_repeated_extglobs_without_droppi() {
    assert!(!is_match("c", "+(*(a)|*(b))"));
    assert!(!is_match("d", "*(*(a)|c)"));
}

#[test]
fn should_only_rewrite_the_risky_repeated_extglob_when_adjacent_extglobs() {
    assert!(is_match("+(a|aa)x", "+(a|aa)@(x)"));
    assert!(!is_match("aaax", "+(a|aa)@(x)"));
}
