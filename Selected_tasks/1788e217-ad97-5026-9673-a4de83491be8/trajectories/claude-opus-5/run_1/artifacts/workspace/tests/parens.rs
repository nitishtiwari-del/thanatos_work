// SPDX-License-Identifier: MIT
// Copyright (c) 2017-present, Jon Schlinkert.

//! Ported from test/parens.js of the JavaScript library.

mod support;

use support::*;

#[test]
fn should_support_stars_following_parens() {
    assert!(is_match("a", "(a)*"));
    assert!(is_match("az", "(a)*"));
    assert!(!is_match("zz", "(a)*"));
    assert!(is_match("ab", "(a|b)*"));
    assert!(is_match("abc", "(a|b)*"));
    assert!(is_match("aa", "(a)*"));
    assert!(is_match("aaab", "(a|b)*"));
    assert!(is_match("aaabbb", "(a|b)*"));
}

#[test]
fn should_not_match_slashes_with_single_stars() {
    assert!(!is_match("a/b", "(a)*"));
    assert!(!is_match("a/b", "(a|b)*"));
}
