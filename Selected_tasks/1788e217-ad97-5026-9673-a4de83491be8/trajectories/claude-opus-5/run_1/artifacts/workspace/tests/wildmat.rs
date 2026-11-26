// SPDX-License-Identifier: MIT
// Copyright (c) 2017-present, Jon Schlinkert.

//! Ported from test/wildmat.js of the JavaScript library.

mod support;

use support::*;

#[test]
fn basic_wildmat_features() {
    assert!(!is_match("foo", "*f"));
    assert!(!is_match("foo", "??"));
    assert!(!is_match("foo", "bar"));
    assert!(!is_match("foobar", "foo\\*bar"));
    assert!(is_match("?a?b", "\\??\\?b"));
    assert!(is_match("aaaaaaabababab", "*ab"));
    assert!(is_match("foo", "*"));
    assert!(is_match("foo", "*foo*"));
    assert!(is_match("foo", "???"));
    assert!(is_match("foo", "f*"));
    assert!(is_match("foo", "foo"));
    assert!(is_match("foobar", "*ob*a*r*"));
}

#[test]
fn should_support_recursion() {
    assert!(!is_match(
        "-adobe-courier-bold-o-normal--12-120-75-75-/-70-iso8859-1",
        "-*-*-*-*-*-*-12-*-*-*-m-*-*-*"
    ));
    assert!(!is_match(
        "-adobe-courier-bold-o-normal--12-120-75-75-X-70-iso8859-1",
        "-*-*-*-*-*-*-12-*-*-*-m-*-*-*"
    ));
    assert!(!is_match("ab/cXd/efXg/hi", "*X*i"));
    assert!(!is_match("ab/cXd/efXg/hi", "*Xg*i"));
    assert!(!is_match(
        "abcd/abcdefg/abcdefghijk/abcdefghijklmnop.txtz",
        "**/*a*b*g*n*t"
    ));
    assert!(!is_match("foo", "*/*/*"));
    assert!(!is_match("foo", "fo"));
    assert!(!is_match("foo/bar", "*/*/*"));
    assert!(!is_match("foo/bar", "foo?bar"));
    assert!(!is_match("foo/bb/aa/rr", "*/*/*"));
    assert!(!is_match("foo/bba/arr", "foo*"));
    assert!(!is_match("foo/bba/arr", "foo**"));
    assert!(!is_match("foo/bba/arr", "foo/*"));
    assert!(!is_match("foo/bba/arr", "foo/**arr"));
    assert!(!is_match("foo/bba/arr", "foo/**z"));
    assert!(!is_match("foo/bba/arr", "foo/*arr"));
    assert!(!is_match("foo/bba/arr", "foo/*z"));
    assert!(!is_match(
        "XXX/adobe/courier/bold/o/normal//12/120/75/75/X/70/iso8859/1",
        "XXX/*/*/*/*/*/*/12/*/*/*/m/*/*/*"
    ));
    assert!(is_match(
        "-adobe-courier-bold-o-normal--12-120-75-75-m-70-iso8859-1",
        "-*-*-*-*-*-*-12-*-*-*-m-*-*-*"
    ));
    assert!(is_match("ab/cXd/efXg/hi", "**/*X*/**/*i"));
    assert!(is_match("ab/cXd/efXg/hi", "*/*X*/*/*i"));
    assert!(is_match(
        "abcd/abcdefg/abcdefghijk/abcdefghijklmnop.txt",
        "**/*a*b*g*n*t"
    ));
    assert!(is_match("abcXdefXghi", "*X*i"));
    assert!(is_match("foo", "foo"));
    assert!(is_match("foo/bar", "foo/*"));
    assert!(is_match("foo/bar", "foo/bar"));
    assert!(is_match("foo/bar", "foo[/]bar"));
    assert!(is_match("foo/bb/aa/rr", "**/**/**"));
    assert!(is_match("foo/bba/arr", "*/*/*"));
    assert!(is_match("foo/bba/arr", "foo/**"));
}
