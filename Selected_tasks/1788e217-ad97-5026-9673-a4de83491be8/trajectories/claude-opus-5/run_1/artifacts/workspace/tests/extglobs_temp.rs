// SPDX-License-Identifier: MIT
// Copyright (c) 2017-present, Jon Schlinkert.

//! Ported from test/extglobs-temp.js of the JavaScript library.

mod support;

use support::*;

#[test]
fn should_match_extended_globs_from_the_bash_spec() {
    assert!(is_match_with("bar", "!(foo)", r#"{"windows":true}"#));
    assert!(is_match_with("f", "!(foo)", r#"{"windows":true}"#));
    assert!(is_match_with("fa", "!(foo)", r#"{"windows":true}"#));
    assert!(is_match_with("fb", "!(foo)", r#"{"windows":true}"#));
    assert!(is_match_with("ff", "!(foo)", r#"{"windows":true}"#));
    assert!(is_match_with("fff", "!(foo)", r#"{"windows":true}"#));
    assert!(is_match_with("fo", "!(foo)", r#"{"windows":true}"#));
    assert!(!is_match_with("foo", "!(foo)", r#"{"windows":true}"#));
    assert!(!is_match_with("foo/bar", "!(foo)", r#"{"windows":true}"#));
    assert!(!is_match_with("foo/bar", "!(foo)/*", r#"{"windows":true}"#));
    assert!(is_match_with("foobar", "!(foo)", r#"{"windows":true}"#));
    assert!(is_match_with("foot", "!(foo)", r#"{"windows":true}"#));
    assert!(is_match_with("foox", "!(foo)", r#"{"windows":true}"#));
    assert!(is_match_with("o", "!(foo)", r#"{"windows":true}"#));
    assert!(is_match_with("of", "!(foo)", r#"{"windows":true}"#));
    assert!(is_match_with("ooo", "!(foo)", r#"{"windows":true}"#));
    assert!(is_match_with("ox", "!(foo)", r#"{"windows":true}"#));
    assert!(is_match_with("x", "!(foo)", r#"{"windows":true}"#));
    assert!(is_match_with("xx", "!(foo)", r#"{"windows":true}"#));
    assert!(!is_match_with("bar", "!(!(foo))", r#"{"windows":true}"#));
    assert!(!is_match_with("f", "!(!(foo))", r#"{"windows":true}"#));
    assert!(!is_match_with("fa", "!(!(foo))", r#"{"windows":true}"#));
    assert!(!is_match_with("fb", "!(!(foo))", r#"{"windows":true}"#));
    assert!(!is_match_with("ff", "!(!(foo))", r#"{"windows":true}"#));
    assert!(!is_match_with("fff", "!(!(foo))", r#"{"windows":true}"#));
    assert!(!is_match_with("fo", "!(!(foo))", r#"{"windows":true}"#));
    assert!(is_match_with("foo", "!(!(foo))", r#"{"windows":true}"#));
    assert!(is_match_with(
        "foo/bar",
        "!(!(bar)/baz)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foo/bar",
        "!(!(foo))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with("foobar", "!(!(foo))", r#"{"windows":true}"#));
    assert!(!is_match_with("foot", "!(!(foo))", r#"{"windows":true}"#));
    assert!(!is_match_with("foox", "!(!(foo))", r#"{"windows":true}"#));
    assert!(!is_match_with("o", "!(!(foo))", r#"{"windows":true}"#));
    assert!(!is_match_with("of", "!(!(foo))", r#"{"windows":true}"#));
    assert!(!is_match_with("ooo", "!(!(foo))", r#"{"windows":true}"#));
    assert!(!is_match_with("ox", "!(!(foo))", r#"{"windows":true}"#));
    assert!(!is_match_with("x", "!(!(foo))", r#"{"windows":true}"#));
    assert!(!is_match_with("xx", "!(!(foo))", r#"{"windows":true}"#));
    assert!(is_match_with("bar", "!(!(!(foo)))", r#"{"windows":true}"#));
    assert!(is_match_with("f", "!(!(!(foo)))", r#"{"windows":true}"#));
    assert!(is_match_with("fa", "!(!(!(foo)))", r#"{"windows":true}"#));
    assert!(is_match_with("fb", "!(!(!(foo)))", r#"{"windows":true}"#));
    assert!(is_match_with("ff", "!(!(!(foo)))", r#"{"windows":true}"#));
    assert!(is_match_with("fff", "!(!(!(foo)))", r#"{"windows":true}"#));
    assert!(is_match_with("fo", "!(!(!(foo)))", r#"{"windows":true}"#));
    assert!(!is_match_with("foo", "!(!(!(foo)))", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "foo/bar",
        "!(!(!(foo)))",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "foobar",
        "!(!(!(foo)))",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with("foot", "!(!(!(foo)))", r#"{"windows":true}"#));
    assert!(is_match_with("foox", "!(!(!(foo)))", r#"{"windows":true}"#));
    assert!(is_match_with("o", "!(!(!(foo)))", r#"{"windows":true}"#));
    assert!(is_match_with("of", "!(!(!(foo)))", r#"{"windows":true}"#));
    assert!(is_match_with("ooo", "!(!(!(foo)))", r#"{"windows":true}"#));
    assert!(is_match_with("ox", "!(!(!(foo)))", r#"{"windows":true}"#));
    assert!(is_match_with("x", "!(!(!(foo)))", r#"{"windows":true}"#));
    assert!(is_match_with("xx", "!(!(!(foo)))", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "bar",
        "!(!(!(!(foo))))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "f",
        "!(!(!(!(foo))))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "fa",
        "!(!(!(!(foo))))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "fb",
        "!(!(!(!(foo))))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ff",
        "!(!(!(!(foo))))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "fff",
        "!(!(!(!(foo))))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "fo",
        "!(!(!(!(foo))))",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "foo",
        "!(!(!(!(foo))))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foo/bar",
        "!(!(!(!(foo))))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foot",
        "!(!(!(!(foo))))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "o",
        "!(!(!(!(foo))))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "of",
        "!(!(!(!(foo))))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ooo",
        "!(!(!(!(foo))))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ox",
        "!(!(!(!(foo))))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "x",
        "!(!(!(!(foo))))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "xx",
        "!(!(!(!(foo))))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with("bar", "!(!(foo))*", r#"{"windows":true}"#));
    assert!(!is_match_with("f", "!(!(foo))*", r#"{"windows":true}"#));
    assert!(!is_match_with("fa", "!(!(foo))*", r#"{"windows":true}"#));
    assert!(!is_match_with("fb", "!(!(foo))*", r#"{"windows":true}"#));
    assert!(!is_match_with("ff", "!(!(foo))*", r#"{"windows":true}"#));
    assert!(!is_match_with("fff", "!(!(foo))*", r#"{"windows":true}"#));
    assert!(!is_match_with("fo", "!(!(foo))*", r#"{"windows":true}"#));
    assert!(is_match_with("foo", "!(!(foo))*", r#"{"windows":true}"#));
    assert!(is_match_with("foobar", "!(!(foo))*", r#"{"windows":true}"#));
    assert!(is_match_with("foot", "!(!(foo))*", r#"{"windows":true}"#));
    assert!(is_match_with("foox", "!(!(foo))*", r#"{"windows":true}"#));
    assert!(!is_match_with("o", "!(!(foo))*", r#"{"windows":true}"#));
    assert!(!is_match_with("of", "!(!(foo))*", r#"{"windows":true}"#));
    assert!(!is_match_with("ooo", "!(!(foo))*", r#"{"windows":true}"#));
    assert!(!is_match_with("ox", "!(!(foo))*", r#"{"windows":true}"#));
    assert!(!is_match_with("x", "!(!(foo))*", r#"{"windows":true}"#));
    assert!(!is_match_with("xx", "!(!(foo))*", r#"{"windows":true}"#));
    assert!(is_match_with("bar", "!(f!(o))", r#"{"windows":true}"#));
    assert!(!is_match_with("f", "!(f!(o))", r#"{"windows":true}"#));
    assert!(!is_match_with("fa", "!(f!(o))", r#"{"windows":true}"#));
    assert!(!is_match_with("fb", "!(f!(o))", r#"{"windows":true}"#));
    assert!(!is_match_with("ff", "!(f!(o))", r#"{"windows":true}"#));
    assert!(!is_match_with("fff", "!(f!(o))", r#"{"windows":true}"#));
    assert!(is_match_with("fo", "!(f!(o))", r#"{"windows":true}"#));
    assert!(is_match_with("foo", "!(!(foo))", r#"{"windows":true}"#));
    assert!(!is_match_with("foo", "!(f)!(o)!(o)", r#"{"windows":true}"#));
    assert!(is_match_with("foo", "!(fo)", r#"{"windows":true}"#));
    assert!(is_match_with("foo", "!(f!(o)*)", r#"{"windows":true}"#));
    assert!(!is_match_with("foo", "!(f!(o))", r#"{"windows":true}"#));
    assert!(!is_match_with("foo/bar", "!(f!(o))", r#"{"windows":true}"#));
    assert!(!is_match_with("foobar", "!(f!(o))", r#"{"windows":true}"#));
    assert!(is_match_with("o", "!(f!(o))", r#"{"windows":true}"#));
    assert!(is_match_with("of", "!(f!(o))", r#"{"windows":true}"#));
    assert!(is_match_with("ooo", "!(f!(o))", r#"{"windows":true}"#));
    assert!(is_match_with("ox", "!(f!(o))", r#"{"windows":true}"#));
    assert!(is_match_with("x", "!(f!(o))", r#"{"windows":true}"#));
    assert!(is_match_with("xx", "!(f!(o))", r#"{"windows":true}"#));
    assert!(is_match_with("bar", "!(f(o))", r#"{"windows":true}"#));
    assert!(is_match_with("f", "!(f(o))", r#"{"windows":true}"#));
    assert!(is_match_with("fa", "!(f(o))", r#"{"windows":true}"#));
    assert!(is_match_with("fb", "!(f(o))", r#"{"windows":true}"#));
    assert!(is_match_with("ff", "!(f(o))", r#"{"windows":true}"#));
    assert!(is_match_with("fff", "!(f(o))", r#"{"windows":true}"#));
    assert!(!is_match_with("fo", "!(f(o))", r#"{"windows":true}"#));
    assert!(is_match_with("foo", "!(f(o))", r#"{"windows":true}"#));
    assert!(!is_match_with("foo/bar", "!(f(o))", r#"{"windows":true}"#));
    assert!(is_match_with("foobar", "!(f(o))", r#"{"windows":true}"#));
    assert!(is_match_with("foot", "!(f(o))", r#"{"windows":true}"#));
    assert!(is_match_with("foox", "!(f(o))", r#"{"windows":true}"#));
    assert!(is_match_with("o", "!(f(o))", r#"{"windows":true}"#));
    assert!(is_match_with("of", "!(f(o))", r#"{"windows":true}"#));
    assert!(is_match_with("ooo", "!(f(o))", r#"{"windows":true}"#));
    assert!(is_match_with("ox", "!(f(o))", r#"{"windows":true}"#));
    assert!(is_match_with("x", "!(f(o))", r#"{"windows":true}"#));
    assert!(is_match_with("xx", "!(f(o))", r#"{"windows":true}"#));
    assert!(is_match_with("bar", "!(f)", r#"{"windows":true}"#));
    assert!(!is_match_with("f", "!(f)", r#"{"windows":true}"#));
    assert!(is_match_with("fa", "!(f)", r#"{"windows":true}"#));
    assert!(is_match_with("fb", "!(f)", r#"{"windows":true}"#));
    assert!(is_match_with("ff", "!(f)", r#"{"windows":true}"#));
    assert!(is_match_with("fff", "!(f)", r#"{"windows":true}"#));
    assert!(is_match_with("fo", "!(f)", r#"{"windows":true}"#));
    assert!(is_match_with("foo", "!(f)", r#"{"windows":true}"#));
    assert!(!is_match_with("foo/bar", "!(f)", r#"{"windows":true}"#));
    assert!(is_match_with("foobar", "!(f)", r#"{"windows":true}"#));
    assert!(is_match_with("foot", "!(f)", r#"{"windows":true}"#));
    assert!(is_match_with("foox", "!(f)", r#"{"windows":true}"#));
    assert!(is_match_with("o", "!(f)", r#"{"windows":true}"#));
    assert!(is_match_with("of", "!(f)", r#"{"windows":true}"#));
    assert!(is_match_with("ooo", "!(f)", r#"{"windows":true}"#));
    assert!(is_match_with("ox", "!(f)", r#"{"windows":true}"#));
    assert!(is_match_with("x", "!(f)", r#"{"windows":true}"#));
    assert!(is_match_with("xx", "!(f)", r#"{"windows":true}"#));
    assert!(is_match_with("bar", "!(f)", r#"{"windows":true}"#));
    assert!(!is_match_with("f", "!(f)", r#"{"windows":true}"#));
    assert!(is_match_with("fa", "!(f)", r#"{"windows":true}"#));
    assert!(is_match_with("fb", "!(f)", r#"{"windows":true}"#));
    assert!(is_match_with("ff", "!(f)", r#"{"windows":true}"#));
    assert!(is_match_with("fff", "!(f)", r#"{"windows":true}"#));
    assert!(is_match_with("fo", "!(f)", r#"{"windows":true}"#));
    assert!(is_match_with("foo", "!(f)", r#"{"windows":true}"#));
    assert!(!is_match_with("foo/bar", "!(f)", r#"{"windows":true}"#));
    assert!(is_match_with("foobar", "!(f)", r#"{"windows":true}"#));
    assert!(is_match_with("foot", "!(f)", r#"{"windows":true}"#));
    assert!(is_match_with("foox", "!(f)", r#"{"windows":true}"#));
    assert!(is_match_with("o", "!(f)", r#"{"windows":true}"#));
    assert!(is_match_with("of", "!(f)", r#"{"windows":true}"#));
    assert!(is_match_with("ooo", "!(f)", r#"{"windows":true}"#));
    assert!(is_match_with("ox", "!(f)", r#"{"windows":true}"#));
    assert!(is_match_with("x", "!(f)", r#"{"windows":true}"#));
    assert!(is_match_with("xx", "!(f)", r#"{"windows":true}"#));
    assert!(is_match_with("bar", "!(foo)", r#"{"windows":true}"#));
    assert!(is_match_with("f", "!(foo)", r#"{"windows":true}"#));
    assert!(is_match_with("fa", "!(foo)", r#"{"windows":true}"#));
    assert!(is_match_with("fb", "!(foo)", r#"{"windows":true}"#));
    assert!(is_match_with("ff", "!(foo)", r#"{"windows":true}"#));
    assert!(is_match_with("fff", "!(foo)", r#"{"windows":true}"#));
    assert!(is_match_with("fo", "!(foo)", r#"{"windows":true}"#));
    assert!(!is_match_with("foo", "!(foo)", r#"{"windows":true}"#));
    assert!(!is_match_with("foo/bar", "!(foo)", r#"{"windows":true}"#));
    assert!(is_match_with("foobar", "!(foo)", r#"{"windows":true}"#));
    assert!(is_match_with("foot", "!(foo)", r#"{"windows":true}"#));
    assert!(is_match_with("foox", "!(foo)", r#"{"windows":true}"#));
    assert!(is_match_with("o", "!(foo)", r#"{"windows":true}"#));
    assert!(is_match_with("of", "!(foo)", r#"{"windows":true}"#));
    assert!(is_match_with("ooo", "!(foo)", r#"{"windows":true}"#));
    assert!(is_match_with("ox", "!(foo)", r#"{"windows":true}"#));
    assert!(is_match_with("x", "!(foo)", r#"{"windows":true}"#));
    assert!(is_match_with("xx", "!(foo)", r#"{"windows":true}"#));
    assert!(is_match_with("bar", "!(foo)*", r#"{"windows":true}"#));
    assert!(is_match_with("f", "!(foo)*", r#"{"windows":true}"#));
    assert!(is_match_with("fa", "!(foo)*", r#"{"windows":true}"#));
    assert!(is_match_with("fb", "!(foo)*", r#"{"windows":true}"#));
    assert!(is_match_with("ff", "!(foo)*", r#"{"windows":true}"#));
    assert!(is_match_with("fff", "!(foo)*", r#"{"windows":true}"#));
    assert!(is_match_with("fo", "!(foo)*", r#"{"windows":true}"#));
    assert!(!is_match_with("foo", "!(foo)*", r#"{"windows":true}"#));
    assert!(!is_match_with("foo/bar", "!(foo)*", r#"{"windows":true}"#));
    assert!(!is_match_with("foobar", "!(foo)*", r#"{"windows":true}"#));
    assert!(!is_match_with("foot", "!(foo)*", r#"{"windows":true}"#));
    assert!(!is_match_with("foox", "!(foo)*", r#"{"windows":true}"#));
    assert!(is_match_with("o", "!(foo)*", r#"{"windows":true}"#));
    assert!(is_match_with("of", "!(foo)*", r#"{"windows":true}"#));
    assert!(is_match_with("ooo", "!(foo)*", r#"{"windows":true}"#));
    assert!(is_match_with("ox", "!(foo)*", r#"{"windows":true}"#));
    assert!(is_match_with("x", "!(foo)*", r#"{"windows":true}"#));
    assert!(is_match_with("xx", "!(foo)*", r#"{"windows":true}"#));
    assert!(is_match_with("bar", "!(x)", r#"{"windows":true}"#));
    assert!(is_match_with("f", "!(x)", r#"{"windows":true}"#));
    assert!(is_match_with("fa", "!(x)", r#"{"windows":true}"#));
    assert!(is_match_with("fb", "!(x)", r#"{"windows":true}"#));
    assert!(is_match_with("ff", "!(x)", r#"{"windows":true}"#));
    assert!(is_match_with("fff", "!(x)", r#"{"windows":true}"#));
    assert!(is_match_with("fo", "!(x)", r#"{"windows":true}"#));
    assert!(is_match_with("foo", "!(x)", r#"{"windows":true}"#));
    assert!(!is_match_with("foo/bar", "!(x)", r#"{"windows":true}"#));
    assert!(is_match_with("foobar", "!(x)", r#"{"windows":true}"#));
    assert!(is_match_with("foot", "!(x)", r#"{"windows":true}"#));
    assert!(is_match_with("foox", "!(x)", r#"{"windows":true}"#));
    assert!(is_match_with("o", "!(x)", r#"{"windows":true}"#));
    assert!(is_match_with("of", "!(x)", r#"{"windows":true}"#));
    assert!(is_match_with("ooo", "!(x)", r#"{"windows":true}"#));
    assert!(is_match_with("ox", "!(x)", r#"{"windows":true}"#));
    assert!(!is_match_with("x", "!(x)", r#"{"windows":true}"#));
    assert!(is_match_with("xx", "!(x)", r#"{"windows":true}"#));
    assert!(is_match_with("bar", "!(x)*", r#"{"windows":true}"#));
    assert!(is_match_with("f", "!(x)*", r#"{"windows":true}"#));
    assert!(is_match_with("fa", "!(x)*", r#"{"windows":true}"#));
    assert!(is_match_with("fb", "!(x)*", r#"{"windows":true}"#));
    assert!(is_match_with("ff", "!(x)*", r#"{"windows":true}"#));
    assert!(is_match_with("fff", "!(x)*", r#"{"windows":true}"#));
    assert!(is_match_with("fo", "!(x)*", r#"{"windows":true}"#));
    assert!(is_match_with("foo", "!(x)*", r#"{"windows":true}"#));
    assert!(!is_match_with("foo/bar", "!(x)*", r#"{"windows":true}"#));
    assert!(is_match_with("foobar", "!(x)*", r#"{"windows":true}"#));
    assert!(is_match_with("foot", "!(x)*", r#"{"windows":true}"#));
    assert!(is_match_with("foox", "!(x)*", r#"{"windows":true}"#));
    assert!(is_match_with("o", "!(x)*", r#"{"windows":true}"#));
    assert!(is_match_with("of", "!(x)*", r#"{"windows":true}"#));
    assert!(is_match_with("ooo", "!(x)*", r#"{"windows":true}"#));
    assert!(is_match_with("ox", "!(x)*", r#"{"windows":true}"#));
    assert!(!is_match_with("x", "!(x)*", r#"{"windows":true}"#));
    assert!(!is_match_with("xx", "!(x)*", r#"{"windows":true}"#));
    assert!(is_match_with("bar", "*(!(f))", r#"{"windows":true}"#));
    assert!(!is_match_with("f", "*(!(f))", r#"{"windows":true}"#));
    assert!(is_match_with("fa", "*(!(f))", r#"{"windows":true}"#));
    assert!(is_match_with("fb", "*(!(f))", r#"{"windows":true}"#));
    assert!(is_match_with("ff", "*(!(f))", r#"{"windows":true}"#));
    assert!(is_match_with("fff", "*(!(f))", r#"{"windows":true}"#));
    assert!(is_match_with("fo", "*(!(f))", r#"{"windows":true}"#));
    assert!(is_match_with("foo", "*(!(f))", r#"{"windows":true}"#));
    assert!(!is_match_with("foo/bar", "*(!(f))", r#"{"windows":true}"#));
    assert!(is_match_with("foobar", "*(!(f))", r#"{"windows":true}"#));
    assert!(is_match_with("foot", "*(!(f))", r#"{"windows":true}"#));
    assert!(is_match_with("foox", "*(!(f))", r#"{"windows":true}"#));
    assert!(is_match_with("o", "*(!(f))", r#"{"windows":true}"#));
    assert!(is_match_with("of", "*(!(f))", r#"{"windows":true}"#));
    assert!(is_match_with("ooo", "*(!(f))", r#"{"windows":true}"#));
    assert!(is_match_with("ox", "*(!(f))", r#"{"windows":true}"#));
    assert!(is_match_with("x", "*(!(f))", r#"{"windows":true}"#));
    assert!(is_match_with("xx", "*(!(f))", r#"{"windows":true}"#));
    assert!(!is_match_with("bar", "*((foo))", r#"{"windows":true}"#));
    assert!(!is_match_with("f", "*((foo))", r#"{"windows":true}"#));
    assert!(!is_match_with("fa", "*((foo))", r#"{"windows":true}"#));
    assert!(!is_match_with("fb", "*((foo))", r#"{"windows":true}"#));
    assert!(!is_match_with("ff", "*((foo))", r#"{"windows":true}"#));
    assert!(!is_match_with("fff", "*((foo))", r#"{"windows":true}"#));
    assert!(!is_match_with("fo", "*((foo))", r#"{"windows":true}"#));
    assert!(is_match_with("foo", "*((foo))", r#"{"windows":true}"#));
    assert!(!is_match_with("foo/bar", "*((foo))", r#"{"windows":true}"#));
    assert!(!is_match_with("foobar", "*((foo))", r#"{"windows":true}"#));
    assert!(!is_match_with("foot", "*((foo))", r#"{"windows":true}"#));
    assert!(!is_match_with("foox", "*((foo))", r#"{"windows":true}"#));
    assert!(!is_match_with("o", "*((foo))", r#"{"windows":true}"#));
    assert!(!is_match_with("of", "*((foo))", r#"{"windows":true}"#));
    assert!(!is_match_with("ooo", "*((foo))", r#"{"windows":true}"#));
    assert!(!is_match_with("ox", "*((foo))", r#"{"windows":true}"#));
    assert!(!is_match_with("x", "*((foo))", r#"{"windows":true}"#));
    assert!(!is_match_with("xx", "*((foo))", r#"{"windows":true}"#));
    assert!(is_match_with("bar", "+(!(f))", r#"{"windows":true}"#));
    assert!(!is_match_with("f", "+(!(f))", r#"{"windows":true}"#));
    assert!(is_match_with("fa", "+(!(f))", r#"{"windows":true}"#));
    assert!(is_match_with("fb", "+(!(f))", r#"{"windows":true}"#));
    assert!(is_match_with("ff", "+(!(f))", r#"{"windows":true}"#));
    assert!(is_match_with("fff", "+(!(f))", r#"{"windows":true}"#));
    assert!(is_match_with("fo", "+(!(f))", r#"{"windows":true}"#));
    assert!(is_match_with("foo", "+(!(f))", r#"{"windows":true}"#));
    assert!(!is_match_with("foo/bar", "+(!(f))", r#"{"windows":true}"#));
    assert!(is_match_with("foobar", "+(!(f))", r#"{"windows":true}"#));
    assert!(is_match_with("foot", "+(!(f))", r#"{"windows":true}"#));
    assert!(is_match_with("foox", "+(!(f))", r#"{"windows":true}"#));
    assert!(is_match_with("o", "+(!(f))", r#"{"windows":true}"#));
    assert!(is_match_with("of", "+(!(f))", r#"{"windows":true}"#));
    assert!(is_match_with("ooo", "+(!(f))", r#"{"windows":true}"#));
    assert!(is_match_with("ox", "+(!(f))", r#"{"windows":true}"#));
    assert!(is_match_with("x", "+(!(f))", r#"{"windows":true}"#));
    assert!(is_match_with("xx", "+(!(f))", r#"{"windows":true}"#));
    assert!(is_match_with("bar", "@(!(z*)|*x)", r#"{"windows":true}"#));
    assert!(is_match_with("f", "@(!(z*)|*x)", r#"{"windows":true}"#));
    assert!(is_match_with("fa", "@(!(z*)|*x)", r#"{"windows":true}"#));
    assert!(is_match_with("fb", "@(!(z*)|*x)", r#"{"windows":true}"#));
    assert!(is_match_with("ff", "@(!(z*)|*x)", r#"{"windows":true}"#));
    assert!(is_match_with("fff", "@(!(z*)|*x)", r#"{"windows":true}"#));
    assert!(is_match_with("fo", "@(!(z*)|*x)", r#"{"windows":true}"#));
    assert!(is_match_with("foo", "@(!(z*)|*x)", r#"{"windows":true}"#));
    assert!(is_match_with(
        "foo/bar",
        "@(!(z*/*)|*x)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foo/bar",
        "@(!(z*)|*x)",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "foobar",
        "@(!(z*)|*x)",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with("foot", "@(!(z*)|*x)", r#"{"windows":true}"#));
    assert!(is_match_with("foox", "@(!(z*)|*x)", r#"{"windows":true}"#));
    assert!(is_match_with("o", "@(!(z*)|*x)", r#"{"windows":true}"#));
    assert!(is_match_with("of", "@(!(z*)|*x)", r#"{"windows":true}"#));
    assert!(is_match_with("ooo", "@(!(z*)|*x)", r#"{"windows":true}"#));
    assert!(is_match_with("ox", "@(!(z*)|*x)", r#"{"windows":true}"#));
    assert!(is_match_with("x", "@(!(z*)|*x)", r#"{"windows":true}"#));
    assert!(is_match_with("xx", "@(!(z*)|*x)", r#"{"windows":true}"#));
    assert!(!is_match_with("bar", "foo/!(foo)", r#"{"windows":true}"#));
    assert!(!is_match_with("f", "foo/!(foo)", r#"{"windows":true}"#));
    assert!(!is_match_with("fa", "foo/!(foo)", r#"{"windows":true}"#));
    assert!(!is_match_with("fb", "foo/!(foo)", r#"{"windows":true}"#));
    assert!(!is_match_with("ff", "foo/!(foo)", r#"{"windows":true}"#));
    assert!(!is_match_with("fff", "foo/!(foo)", r#"{"windows":true}"#));
    assert!(!is_match_with("fo", "foo/!(foo)", r#"{"windows":true}"#));
    assert!(!is_match_with("foo", "foo/!(foo)", r#"{"windows":true}"#));
    assert!(is_match_with(
        "foo/bar",
        "foo/!(foo)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foobar",
        "foo/!(foo)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with("foot", "foo/!(foo)", r#"{"windows":true}"#));
    assert!(!is_match_with("foox", "foo/!(foo)", r#"{"windows":true}"#));
    assert!(!is_match_with("o", "foo/!(foo)", r#"{"windows":true}"#));
    assert!(!is_match_with("of", "foo/!(foo)", r#"{"windows":true}"#));
    assert!(!is_match_with("ooo", "foo/!(foo)", r#"{"windows":true}"#));
    assert!(!is_match_with("ox", "foo/!(foo)", r#"{"windows":true}"#));
    assert!(!is_match_with("x", "foo/!(foo)", r#"{"windows":true}"#));
    assert!(!is_match_with("xx", "foo/!(foo)", r#"{"windows":true}"#));
    assert!(!is_match_with("ffffffo", "(foo)bb", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "fffooofoooooffoofffooofff",
        "(foo)bb",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with("ffo", "(foo)bb", r#"{"windows":true}"#));
    assert!(!is_match_with("fofo", "(foo)bb", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "fofoofoofofoo",
        "(foo)bb",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with("foo", "(foo)bb", r#"{"windows":true}"#));
    assert!(!is_match_with("foob", "(foo)bb", r#"{"windows":true}"#));
    assert!(is_match_with("foobb", "(foo)bb", r#"{"windows":true}"#));
    assert!(!is_match_with("foofoofo", "(foo)bb", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "fooofoofofooo",
        "(foo)bb",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with("foooofo", "(foo)bb", r#"{"windows":true}"#));
    assert!(!is_match_with("foooofof", "(foo)bb", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "foooofofx",
        "(foo)bb",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foooxfooxfoxfooox",
        "(foo)bb",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foooxfooxfxfooox",
        "(foo)bb",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foooxfooxofoxfooox",
        "(foo)bb",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with("foot", "(foo)bb", r#"{"windows":true}"#));
    assert!(!is_match_with("foox", "(foo)bb", r#"{"windows":true}"#));
    assert!(!is_match_with("ofoofo", "(foo)bb", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "ofooofoofofooo",
        "(foo)bb",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofoooxoofxo",
        "(foo)bb",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofoooxoofxoofoooxoofxo",
        "(foo)bb",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofoooxoofxoofoooxoofxofo",
        "(foo)bb",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofoooxoofxoofoooxoofxoo",
        "(foo)bb",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofoooxoofxoofoooxoofxooofxofxo",
        "(foo)bb",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with("ofxoofxo", "(foo)bb", r#"{"windows":true}"#));
    assert!(!is_match_with("oofooofo", "(foo)bb", r#"{"windows":true}"#));
    assert!(!is_match_with("ooo", "(foo)bb", r#"{"windows":true}"#));
    assert!(!is_match_with("oxfoxfox", "(foo)bb", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "oxfoxoxfox",
        "(foo)bb",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "xfoooofof",
        "(foo)bb",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "ffffffo",
        "*(*(f)*(o))",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "fffooofoooooffoofffooofff",
        "*(*(f)*(o))",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with("ffo", "*(*(f)*(o))", r#"{"windows":true}"#));
    assert!(is_match_with("fofo", "*(*(f)*(o))", r#"{"windows":true}"#));
    assert!(is_match_with(
        "fofoofoofofoo",
        "*(*(f)*(o))",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with("foo", "*(*(f)*(o))", r#"{"windows":true}"#));
    assert!(!is_match_with("foob", "*(*(f)*(o))", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "foobb",
        "*(*(f)*(o))",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "foofoofo",
        "*(*(f)*(o))",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "fooofoofofooo",
        "*(*(f)*(o))",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "foooofo",
        "*(*(f)*(o))",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "foooofof",
        "*(*(f)*(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foooofofx",
        "*(*(f)*(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foooxfooxfoxfooox",
        "*(*(f)*(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foooxfooxfxfooox",
        "*(*(f)*(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foooxfooxofoxfooox",
        "*(*(f)*(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with("foot", "*(*(f)*(o))", r#"{"windows":true}"#));
    assert!(!is_match_with("foox", "*(*(f)*(o))", r#"{"windows":true}"#));
    assert!(is_match_with(
        "ofoofo",
        "*(*(f)*(o))",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "ofooofoofofooo",
        "*(*(f)*(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofoooxoofxo",
        "*(*(f)*(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofoooxoofxoofoooxoofxo",
        "*(*(f)*(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofoooxoofxoofoooxoofxofo",
        "*(*(f)*(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofoooxoofxoofoooxoofxoo",
        "*(*(f)*(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofoooxoofxoofoooxoofxooofxofxo",
        "*(*(f)*(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofxoofxo",
        "*(*(f)*(o))",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "oofooofo",
        "*(*(f)*(o))",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with("ooo", "*(*(f)*(o))", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "oxfoxfox",
        "*(*(f)*(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "oxfoxoxfox",
        "*(*(f)*(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "xfoooofof",
        "*(*(f)*(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ffffffo",
        "*(*(of*(o)x)o)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "fffooofoooooffoofffooofff",
        "*(*(of*(o)x)o)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ffo",
        "*(*(of*(o)x)o)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "fofo",
        "*(*(of*(o)x)o)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "fofoofoofofoo",
        "*(*(of*(o)x)o)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foo",
        "*(*(of*(o)x)o)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foob",
        "*(*(of*(o)x)o)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foobb",
        "*(*(of*(o)x)o)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foofoofo",
        "*(*(of*(o)x)o)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "fooofoofofooo",
        "*(*(of*(o)x)o)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foooofo",
        "*(*(of*(o)x)o)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foooofof",
        "*(*(of*(o)x)o)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foooofofx",
        "*(*(of*(o)x)o)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foooxfooxfoxfooox",
        "*(*(of*(o)x)o)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foooxfooxfxfooox",
        "*(*(of*(o)x)o)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foooxfooxofoxfooox",
        "*(*(of*(o)x)o)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foot",
        "*(*(of*(o)x)o)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foox",
        "*(*(of*(o)x)o)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofoofo",
        "*(*(of*(o)x)o)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofooofoofofooo",
        "*(*(of*(o)x)o)",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "ofoooxoofxo",
        "*(*(of*(o)x)o)",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "ofoooxoofxoofoooxoofxo",
        "*(*(of*(o)x)o)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofoooxoofxoofoooxoofxofo",
        "*(*(of*(o)x)o)",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "ofoooxoofxoofoooxoofxoo",
        "*(*(of*(o)x)o)",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "ofoooxoofxoofoooxoofxooofxofxo",
        "*(*(of*(o)x)o)",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "ofxoofxo",
        "*(*(of*(o)x)o)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "oofooofo",
        "*(*(of*(o)x)o)",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "ooo",
        "*(*(of*(o)x)o)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "oxfoxfox",
        "*(*(of*(o)x)o)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "oxfoxoxfox",
        "*(*(of*(o)x)o)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "xfoooofof",
        "*(*(of*(o)x)o)",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with("ffffffo", "*(f*(o))", r#"{"windows":true}"#));
    assert!(is_match_with(
        "fffooofoooooffoofffooofff",
        "*(f*(o))",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with("ffo", "*(f*(o))", r#"{"windows":true}"#));
    assert!(is_match_with("fofo", "*(f*(o))", r#"{"windows":true}"#));
    assert!(is_match_with(
        "fofoofoofofoo",
        "*(f*(o))",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with("foo", "*(f*(o))", r#"{"windows":true}"#));
    assert!(!is_match_with("foob", "*(f*(o))", r#"{"windows":true}"#));
    assert!(!is_match_with("foobb", "*(f*(o))", r#"{"windows":true}"#));
    assert!(is_match_with("foofoofo", "*(f*(o))", r#"{"windows":true}"#));
    assert!(is_match_with(
        "fooofoofofooo",
        "*(f*(o))",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with("foooofo", "*(f*(o))", r#"{"windows":true}"#));
    assert!(is_match_with("foooofof", "*(f*(o))", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "foooofofx",
        "*(f*(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foooxfooxfoxfooox",
        "*(f*(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foooxfooxfxfooox",
        "*(f*(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foooxfooxofoxfooox",
        "*(f*(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with("foot", "*(f*(o))", r#"{"windows":true}"#));
    assert!(!is_match_with("foox", "*(f*(o))", r#"{"windows":true}"#));
    assert!(!is_match_with("ofoofo", "*(f*(o))", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "ofooofoofofooo",
        "*(f*(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofoooxoofxo",
        "*(f*(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofoooxoofxoofoooxoofxo",
        "*(f*(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofoooxoofxoofoooxoofxofo",
        "*(f*(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofoooxoofxoofoooxoofxoo",
        "*(f*(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofoooxoofxoofoooxoofxooofxofxo",
        "*(f*(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofxoofxo",
        "*(f*(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "oofooofo",
        "*(f*(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with("ooo", "*(f*(o))", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "oxfoxfox",
        "*(f*(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "oxfoxoxfox",
        "*(f*(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "xfoooofof",
        "*(f*(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ffffffo",
        "*(f*(o)x)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "fffooofoooooffoofffooofff",
        "*(f*(o)x)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with("ffo", "*(f*(o)x)", r#"{"windows":true}"#));
    assert!(!is_match_with("fofo", "*(f*(o)x)", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "fofoofoofofoo",
        "*(f*(o)x)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with("foo", "*(f*(o)x)", r#"{"windows":true}"#));
    assert!(!is_match_with("foob", "*(f*(o)x)", r#"{"windows":true}"#));
    assert!(!is_match_with("foobb", "*(f*(o)x)", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "foofoofo",
        "*(f*(o)x)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "fooofoofofooo",
        "*(f*(o)x)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foooofo",
        "*(f*(o)x)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foooofof",
        "*(f*(o)x)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foooofofx",
        "*(f*(o)x)",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "foooxfooxfoxfooox",
        "*(f*(o)x)",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "foooxfooxfxfooox",
        "*(f*(o)x)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foooxfooxofoxfooox",
        "*(f*(o)x)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with("foot", "*(f*(o)x)", r#"{"windows":true}"#));
    assert!(is_match_with("foox", "*(f*(o)x)", r#"{"windows":true}"#));
    assert!(!is_match_with("ofoofo", "*(f*(o)x)", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "ofooofoofofooo",
        "*(f*(o)x)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofoooxoofxo",
        "*(f*(o)x)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofoooxoofxoofoooxoofxo",
        "*(f*(o)x)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofoooxoofxoofoooxoofxofo",
        "*(f*(o)x)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofoooxoofxoofoooxoofxoo",
        "*(f*(o)x)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofoooxoofxoofoooxoofxooofxofxo",
        "*(f*(o)x)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofxoofxo",
        "*(f*(o)x)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "oofooofo",
        "*(f*(o)x)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with("ooo", "*(f*(o)x)", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "oxfoxfox",
        "*(f*(o)x)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "oxfoxoxfox",
        "*(f*(o)x)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "xfoooofof",
        "*(f*(o)x)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with("ffffffo", "*(f+(o))", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "fffooofoooooffoofffooofff",
        "*(f+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with("ffo", "*(f+(o))", r#"{"windows":true}"#));
    assert!(is_match_with("fofo", "*(f+(o))", r#"{"windows":true}"#));
    assert!(is_match_with(
        "fofoofoofofoo",
        "*(f+(o))",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with("foo", "*(f+(o))", r#"{"windows":true}"#));
    assert!(!is_match_with("foob", "*(f+(o))", r#"{"windows":true}"#));
    assert!(!is_match_with("foobb", "*(f+(o))", r#"{"windows":true}"#));
    assert!(is_match_with("foofoofo", "*(f+(o))", r#"{"windows":true}"#));
    assert!(is_match_with(
        "fooofoofofooo",
        "*(f+(o))",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with("foooofo", "*(f+(o))", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "foooofof",
        "*(f+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foooofofx",
        "*(f+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foooxfooxfoxfooox",
        "*(f+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foooxfooxfxfooox",
        "*(f+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foooxfooxofoxfooox",
        "*(f+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with("foot", "*(f+(o))", r#"{"windows":true}"#));
    assert!(!is_match_with("foox", "*(f+(o))", r#"{"windows":true}"#));
    assert!(!is_match_with("ofoofo", "*(f+(o))", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "ofooofoofofooo",
        "*(f+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofoooxoofxo",
        "*(f+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofoooxoofxoofoooxoofxo",
        "*(f+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofoooxoofxoofoooxoofxofo",
        "*(f+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofoooxoofxoofoooxoofxoo",
        "*(f+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofoooxoofxoofoooxoofxooofxofxo",
        "*(f+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofxoofxo",
        "*(f+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "oofooofo",
        "*(f+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with("ooo", "*(f+(o))", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "oxfoxfox",
        "*(f+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "oxfoxoxfox",
        "*(f+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "xfoooofof",
        "*(f+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ffffffo",
        "*(of+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "fffooofoooooffoofffooofff",
        "*(of+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with("ffo", "*(of+(o))", r#"{"windows":true}"#));
    assert!(!is_match_with("fofo", "*(of+(o))", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "fofoofoofofoo",
        "*(of+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with("foo", "*(of+(o))", r#"{"windows":true}"#));
    assert!(!is_match_with("foob", "*(of+(o))", r#"{"windows":true}"#));
    assert!(!is_match_with("foobb", "*(of+(o))", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "foofoofo",
        "*(of+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "fooofoofofooo",
        "*(of+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foooofo",
        "*(of+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foooofof",
        "*(of+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foooofofx",
        "*(of+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foooxfooxfoxfooox",
        "*(of+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foooxfooxfxfooox",
        "*(of+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foooxfooxofoxfooox",
        "*(of+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with("foot", "*(of+(o))", r#"{"windows":true}"#));
    assert!(!is_match_with("foox", "*(of+(o))", r#"{"windows":true}"#));
    assert!(is_match_with("ofoofo", "*(of+(o))", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "ofooofoofofooo",
        "*(of+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofoooxoofxo",
        "*(of+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofoooxoofxoofoooxoofxo",
        "*(of+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofoooxoofxoofoooxoofxofo",
        "*(of+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofoooxoofxoofoooxoofxoo",
        "*(of+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofoooxoofxoofoooxoofxooofxofxo",
        "*(of+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofxoofxo",
        "*(of+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "oofooofo",
        "*(of+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with("ooo", "*(of+(o))", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "oxfoxfox",
        "*(of+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "oxfoxoxfox",
        "*(of+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "xfoooofof",
        "*(of+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ffffffo",
        "*(of+(o)|f)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "fffooofoooooffoofffooofff",
        "*(of+(o)|f)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with("ffo", "*(of+(o)|f)", r#"{"windows":true}"#));
    assert!(is_match_with("fofo", "*(of+(o)|f)", r#"{"windows":true}"#));
    assert!(is_match_with(
        "fofoofoofofoo",
        "*(of+(o)|f)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with("foo", "*(of+(o)|f)", r#"{"windows":true}"#));
    assert!(!is_match_with("foob", "*(of+(o)|f)", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "foobb",
        "*(of+(o)|f)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foofoofo",
        "*(of+(o)|f)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "fooofoofofooo",
        "*(of+(o)|f)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foooofo",
        "*(of+(o)|f)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foooofof",
        "*(of+(o)|f)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foooofofx",
        "*(of+(o)|f)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foooxfooxfoxfooox",
        "*(of+(o)|f)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foooxfooxfxfooox",
        "*(of+(o)|f)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foooxfooxofoxfooox",
        "*(of+(o)|f)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with("foot", "*(of+(o)|f)", r#"{"windows":true}"#));
    assert!(!is_match_with("foox", "*(of+(o)|f)", r#"{"windows":true}"#));
    assert!(is_match_with(
        "ofoofo",
        "*(of+(o)|f)",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "ofooofoofofooo",
        "*(of+(o)|f)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofoooxoofxo",
        "*(of+(o)|f)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofoooxoofxoofoooxoofxo",
        "*(of+(o)|f)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofoooxoofxoofoooxoofxofo",
        "*(of+(o)|f)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofoooxoofxoofoooxoofxoo",
        "*(of+(o)|f)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofoooxoofxoofoooxoofxooofxofxo",
        "*(of+(o)|f)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofxoofxo",
        "*(of+(o)|f)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "oofooofo",
        "*(of+(o)|f)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with("ooo", "*(of+(o)|f)", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "oxfoxfox",
        "*(of+(o)|f)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "oxfoxoxfox",
        "*(of+(o)|f)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "xfoooofof",
        "*(of+(o)|f)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ffffffo",
        "*(of|oof+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "fffooofoooooffoofffooofff",
        "*(of|oof+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ffo",
        "*(of|oof+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "fofo",
        "*(of|oof+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "fofoofoofofoo",
        "*(of|oof+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foo",
        "*(of|oof+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foob",
        "*(of|oof+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foobb",
        "*(of|oof+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foofoofo",
        "*(of|oof+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "fooofoofofooo",
        "*(of|oof+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foooofo",
        "*(of|oof+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foooofof",
        "*(of|oof+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foooofofx",
        "*(of|oof+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foooxfooxfoxfooox",
        "*(of|oof+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foooxfooxfxfooox",
        "*(of|oof+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foooxfooxofoxfooox",
        "*(of|oof+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foot",
        "*(of|oof+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foox",
        "*(of|oof+(o))",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "ofoofo",
        "*(of|oof+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofooofoofofooo",
        "*(of|oof+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofoooxoofxo",
        "*(of|oof+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofoooxoofxoofoooxoofxo",
        "*(of|oof+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofoooxoofxoofoooxoofxofo",
        "*(of|oof+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofoooxoofxoofoooxoofxoo",
        "*(of|oof+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofoooxoofxoofoooxoofxooofxofxo",
        "*(of|oof+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofxoofxo",
        "*(of|oof+(o))",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "oofooofo",
        "*(of|oof+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ooo",
        "*(of|oof+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "oxfoxfox",
        "*(of|oof+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "oxfoxoxfox",
        "*(of|oof+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "xfoooofof",
        "*(of|oof+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ffffffo",
        "*(oxf+(ox))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "fffooofoooooffoofffooofff",
        "*(oxf+(ox))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with("ffo", "*(oxf+(ox))", r#"{"windows":true}"#));
    assert!(!is_match_with("fofo", "*(oxf+(ox))", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "fofoofoofofoo",
        "*(oxf+(ox))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with("foo", "*(oxf+(ox))", r#"{"windows":true}"#));
    assert!(!is_match_with("foob", "*(oxf+(ox))", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "foobb",
        "*(oxf+(ox))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foofoofo",
        "*(oxf+(ox))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "fooofoofofooo",
        "*(oxf+(ox))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foooofo",
        "*(oxf+(ox))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foooofof",
        "*(oxf+(ox))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foooofofx",
        "*(oxf+(ox))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foooxfooxfoxfooox",
        "*(oxf+(ox))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foooxfooxfxfooox",
        "*(oxf+(ox))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foooxfooxofoxfooox",
        "*(oxf+(ox))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with("foot", "*(oxf+(ox))", r#"{"windows":true}"#));
    assert!(!is_match_with("foox", "*(oxf+(ox))", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "ofoofo",
        "*(oxf+(ox))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofooofoofofooo",
        "*(oxf+(ox))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofoooxoofxo",
        "*(oxf+(ox))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofoooxoofxoofoooxoofxo",
        "*(oxf+(ox))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofoooxoofxoofoooxoofxofo",
        "*(oxf+(ox))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofoooxoofxoofoooxoofxoo",
        "*(oxf+(ox))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofoooxoofxoofoooxoofxooofxofxo",
        "*(oxf+(ox))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofxoofxo",
        "*(oxf+(ox))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "oofooofo",
        "*(oxf+(ox))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with("ooo", "*(oxf+(ox))", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "oxfoxfox",
        "*(oxf+(ox))",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "oxfoxoxfox",
        "*(oxf+(ox))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "xfoooofof",
        "*(oxf+(ox))",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "ffffffo",
        "@(!(z*)|*x)",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "fffooofoooooffoofffooofff",
        "@(!(z*)|*x)",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with("ffo", "@(!(z*)|*x)", r#"{"windows":true}"#));
    assert!(is_match_with("fofo", "@(!(z*)|*x)", r#"{"windows":true}"#));
    assert!(is_match_with(
        "fofoofoofofoo",
        "@(!(z*)|*x)",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with("foo", "@(!(z*)|*x)", r#"{"windows":true}"#));
    assert!(is_match_with("foob", "@(!(z*)|*x)", r#"{"windows":true}"#));
    assert!(is_match_with("foobb", "@(!(z*)|*x)", r#"{"windows":true}"#));
    assert!(is_match_with(
        "foofoofo",
        "@(!(z*)|*x)",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "fooofoofofooo",
        "@(!(z*)|*x)",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "foooofo",
        "@(!(z*)|*x)",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "foooofof",
        "@(!(z*)|*x)",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "foooofofx",
        "@(!(z*)|*x)",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "foooxfooxfoxfooox",
        "@(!(z*)|*x)",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "foooxfooxfxfooox",
        "@(!(z*)|*x)",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "foooxfooxofoxfooox",
        "@(!(z*)|*x)",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with("foot", "@(!(z*)|*x)", r#"{"windows":true}"#));
    assert!(is_match_with("foox", "@(!(z*)|*x)", r#"{"windows":true}"#));
    assert!(is_match_with(
        "ofoofo",
        "@(!(z*)|*x)",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "ofooofoofofooo",
        "@(!(z*)|*x)",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "ofoooxoofxo",
        "@(!(z*)|*x)",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "ofoooxoofxoofoooxoofxo",
        "@(!(z*)|*x)",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "ofoooxoofxoofoooxoofxofo",
        "@(!(z*)|*x)",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "ofoooxoofxoofoooxoofxoo",
        "@(!(z*)|*x)",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "ofoooxoofxoofoooxoofxooofxofxo",
        "@(!(z*)|*x)",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "ofxoofxo",
        "@(!(z*)|*x)",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "oofooofo",
        "@(!(z*)|*x)",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with("ooo", "@(!(z*)|*x)", r#"{"windows":true}"#));
    assert!(is_match_with(
        "oxfoxfox",
        "@(!(z*)|*x)",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "oxfoxoxfox",
        "@(!(z*)|*x)",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "xfoooofof",
        "@(!(z*)|*x)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ffffffo",
        "@(foo|f|fo)*(f|of+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "fffooofoooooffoofffooofff",
        "@(foo|f|fo)*(f|of+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ffo",
        "@(foo|f|fo)*(f|of+(o))",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "fofo",
        "@(foo|f|fo)*(f|of+(o))",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "fofoofoofofoo",
        "@(foo|f|fo)*(f|of+(o))",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "foo",
        "@(foo|f|fo)*(f|of+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foob",
        "@(foo|f|fo)*(f|of+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foobb",
        "@(foo|f|fo)*(f|of+(o))",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "foofoofo",
        "@(foo|f|fo)*(f|of+(o))",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "fooofoofofooo",
        "@(foo|f|fo)*(f|of+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foooofo",
        "@(foo|f|fo)*(f|of+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foooofof",
        "@(foo|f|fo)*(f|of+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foooofofx",
        "@(foo|f|fo)*(f|of+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foooxfooxfoxfooox",
        "@(foo|f|fo)*(f|of+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foooxfooxfxfooox",
        "@(foo|f|fo)*(f|of+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foooxfooxofoxfooox",
        "@(foo|f|fo)*(f|of+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foot",
        "@(foo|f|fo)*(f|of+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foox",
        "@(foo|f|fo)*(f|of+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofoofo",
        "@(foo|f|fo)*(f|of+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofooofoofofooo",
        "@(foo|f|fo)*(f|of+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofoooxoofxo",
        "@(foo|f|fo)*(f|of+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofoooxoofxoofoooxoofxo",
        "@(foo|f|fo)*(f|of+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofoooxoofxoofoooxoofxofo",
        "@(foo|f|fo)*(f|of+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofoooxoofxoofoooxoofxoo",
        "@(foo|f|fo)*(f|of+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofoooxoofxoofoooxoofxooofxofxo",
        "@(foo|f|fo)*(f|of+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofxoofxo",
        "@(foo|f|fo)*(f|of+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "oofooofo",
        "@(foo|f|fo)*(f|of+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ooo",
        "@(foo|f|fo)*(f|of+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "oxfoxfox",
        "@(foo|f|fo)*(f|of+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "oxfoxoxfox",
        "@(foo|f|fo)*(f|of+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "xfoooofof",
        "@(foo|f|fo)*(f|of+(o))",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with("aaac", "*(@(a))a@(c)", r#"{"windows":true}"#));
    assert!(is_match_with("aac", "*(@(a))a@(c)", r#"{"windows":true}"#));
    assert!(is_match_with("ac", "*(@(a))a@(c)", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "abbcd",
        "*(@(a))a@(c)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "abcd",
        "*(@(a))a@(c)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with("acd", "*(@(a))a@(c)", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "baaac",
        "*(@(a))a@(c)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with("c", "*(@(a))a@(c)", r#"{"windows":true}"#));
    assert!(!is_match_with("foo", "*(@(a))a@(c)", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "aaac",
        "@(ab|a*(b))*(c)d",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "aac",
        "@(ab|a*(b))*(c)d",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ac",
        "@(ab|a*(b))*(c)d",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "abbcd",
        "@(ab|a*(b))*(c)d",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "abcd",
        "@(ab|a*(b))*(c)d",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "acd",
        "@(ab|a*(b))*(c)d",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "baaac",
        "@(ab|a*(b))*(c)d",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "c",
        "@(ab|a*(b))*(c)d",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foo",
        "@(ab|a*(b))*(c)d",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "aaac",
        "?@(a|b)*@(c)d",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "aac",
        "?@(a|b)*@(c)d",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with("ac", "?@(a|b)*@(c)d", r#"{"windows":true}"#));
    assert!(is_match_with(
        "abbcd",
        "?@(a|b)*@(c)d",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "abcd",
        "?@(a|b)*@(c)d",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "acd",
        "?@(a|b)*@(c)d",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "baaac",
        "?@(a|b)*@(c)d",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with("c", "?@(a|b)*@(c)d", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "foo",
        "?@(a|b)*@(c)d",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "aaac",
        "@(ab|a*@(b))*(c)d",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "aac",
        "@(ab|a*@(b))*(c)d",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ac",
        "@(ab|a*@(b))*(c)d",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "abbcd",
        "@(ab|a*@(b))*(c)d",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "abcd",
        "@(ab|a*@(b))*(c)d",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "acd",
        "@(ab|a*@(b))*(c)d",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "baaac",
        "@(ab|a*@(b))*(c)d",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "c",
        "@(ab|a*@(b))*(c)d",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foo",
        "@(ab|a*@(b))*(c)d",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with("aac", "*(@(a))b@(c)", r#"{"windows":true}"#));
}

#[test]
fn should_support_backtracking_in_alternation_matches() {
    assert!(is_match_with(
        "fofoofoofofoo",
        "*(fo|foo)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ffffffo",
        "*(fo|foo)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "fffooofoooooffoofffooofff",
        "*(fo|foo)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with("ffo", "*(fo|foo)", r#"{"windows":true}"#));
    assert!(is_match_with("fofo", "*(fo|foo)", r#"{"windows":true}"#));
    assert!(is_match_with(
        "fofoofoofofoo",
        "*(fo|foo)",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with("foo", "*(fo|foo)", r#"{"windows":true}"#));
    assert!(!is_match_with("foob", "*(fo|foo)", r#"{"windows":true}"#));
    assert!(!is_match_with("foobb", "*(fo|foo)", r#"{"windows":true}"#));
    assert!(is_match_with(
        "foofoofo",
        "*(fo|foo)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "fooofoofofooo",
        "*(fo|foo)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foooofo",
        "*(fo|foo)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foooofof",
        "*(fo|foo)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foooofofx",
        "*(fo|foo)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foooxfooxfoxfooox",
        "*(fo|foo)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foooxfooxfxfooox",
        "*(fo|foo)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foooxfooxofoxfooox",
        "*(fo|foo)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with("foot", "*(fo|foo)", r#"{"windows":true}"#));
    assert!(!is_match_with("foox", "*(fo|foo)", r#"{"windows":true}"#));
    assert!(!is_match_with("ofoofo", "*(fo|foo)", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "ofooofoofofooo",
        "*(fo|foo)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofoooxoofxo",
        "*(fo|foo)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofoooxoofxoofoooxoofxo",
        "*(fo|foo)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofoooxoofxoofoooxoofxofo",
        "*(fo|foo)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofoooxoofxoofoooxoofxoo",
        "*(fo|foo)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofoooxoofxoofoooxoofxooofxofxo",
        "*(fo|foo)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofxoofxo",
        "*(fo|foo)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "oofooofo",
        "*(fo|foo)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with("ooo", "*(fo|foo)", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "oxfoxfox",
        "*(fo|foo)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "oxfoxoxfox",
        "*(fo|foo)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "xfoooofof",
        "*(fo|foo)",
        r#"{"windows":true}"#
    ));
}

#[test]
fn should_support_exclusions() {
    assert!(!is_match_with("foob", "!(foo)b*", r#"{"windows":true}"#));
    assert!(!is_match_with("foobb", "!(foo)b*", r#"{"windows":true}"#));
    assert!(!is_match_with("foo", "!(foo)b*", r#"{"windows":true}"#));
    assert!(is_match_with("bar", "!(foo)b*", r#"{"windows":true}"#));
    assert!(is_match_with("baz", "!(foo)b*", r#"{"windows":true}"#));
    assert!(!is_match_with("foobar", "!(foo)b*", r#"{"windows":true}"#));
    assert!(!is_match_with("foo", "*(!(foo))", r#"{"windows":true}"#));
    assert!(is_match_with("bar", "*(!(foo))", r#"{"windows":true}"#));
    assert!(is_match_with("baz", "*(!(foo))", r#"{"windows":true}"#));
    assert!(is_match_with("foobar", "*(!(foo))", r#"{"windows":true}"#));
    assert!(!is_match_with("foo", "!(foo)*", r#"{"windows":true}"#));
    assert!(!is_match_with("foobar", "!(foo)*", r#"{"windows":true}"#));
    assert!(is_match_with("bar", "!(foo)*", r#"{"windows":true}"#));
    assert!(is_match_with("baz", "!(foo)*", r#"{"windows":true}"#));
    assert!(!is_match_with("moo.cow", "!(*.*)", r#"{"windows":true}"#));
    assert!(is_match_with("moo", "!(*.*)", r#"{"windows":true}"#));
    assert!(is_match_with("cow", "!(*.*)", r#"{"windows":true}"#));
    assert!(is_match_with(
        "moo.cow",
        "!(a*).!(b*)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "moo.cow",
        "!(*).!(*)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "moo.cow.moo.cow",
        "!(*.*).!(*.*)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "mad.moo.cow",
        "!(*.*).!(*.*)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with("moo.cow", "!(*.*).", r#"{"windows":true}"#));
    assert!(!is_match_with("moo", "!(*.*).", r#"{"windows":true}"#));
    assert!(!is_match_with("cow", "!(*.*).", r#"{"windows":true}"#));
    assert!(!is_match_with("moo.cow", ".!(*.*)", r#"{"windows":true}"#));
    assert!(!is_match_with("moo", ".!(*.*)", r#"{"windows":true}"#));
    assert!(!is_match_with("cow", ".!(*.*)", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "mucca.pazza",
        "mu!(*(c))?.pa!(*(z))?",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "effgz",
        "@(b+(c)d|e*(f)g?|?(h)i@(j|k))",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "efgz",
        "@(b+(c)d|e*(f)g?|?(h)i@(j|k))",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "egz",
        "@(b+(c)d|e*(f)g?|?(h)i@(j|k))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "egz",
        "@(b+(c)d|e+(f)g?|?(h)i@(j|k))",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "egzefffgzbcdij",
        "*(b+(c)d|e*(f)g?|?(h)i@(j|k))",
        r#"{"windows":true}"#
    ));
}

#[test]
fn valid_numbers() {
    assert!(is_match_with(
        "/dev/udp/129.22.8.102/45",
        "/dev/@(tcp|udp)/*/*",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with("0", "[1-6]([0-9])", r#"{"windows":true}"#));
    assert!(is_match_with("12", "[1-6]([0-9])", r#"{"windows":true}"#));
    assert!(!is_match_with("1", "[1-6]([0-9])", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "12abc",
        "[1-6]([0-9])",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with("555", "[1-6]([0-9])", r#"{"windows":true}"#));
    assert!(!is_match_with("0", "[1-6]*([0-9])", r#"{"windows":true}"#));
    assert!(is_match_with("12", "[1-6]*([0-9])", r#"{"windows":true}"#));
    assert!(is_match_with("1", "[1-6]*([0-9])", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "12abc",
        "[1-6]*([0-9])",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with("555", "[1-6]*([0-9])", r#"{"windows":true}"#));
    assert!(!is_match_with("0", "[1-5]*([6-9])", r#"{"windows":true}"#));
    assert!(!is_match_with("12", "[1-5]*([6-9])", r#"{"windows":true}"#));
    assert!(is_match_with("1", "[1-5]*([6-9])", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "12abc",
        "[1-5]*([6-9])",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "555",
        "[1-5]*([6-9])",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with("0", "0|[1-6]*([0-9])", r#"{"windows":true}"#));
    assert!(is_match_with(
        "12",
        "0|[1-6]*([0-9])",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with("1", "0|[1-6]*([0-9])", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "12abc",
        "0|[1-6]*([0-9])",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "555",
        "0|[1-6]*([0-9])",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with("07", "+([0-7])", r#"{"windows":true}"#));
    assert!(is_match_with("0377", "+([0-7])", r#"{"windows":true}"#));
    assert!(!is_match_with("09", "+([0-7])", r#"{"windows":true}"#));
}

#[test]
fn check_extended_globbing_in_pattern_removal() {
    assert!(is_match_with("a", "+(a|abc)", r#"{"windows":true}"#));
    assert!(is_match_with("abc", "+(a|abc)", r#"{"windows":true}"#));
    assert!(!is_match_with("abcd", "+(a|abc)", r#"{"windows":true}"#));
    assert!(!is_match_with("abcde", "+(a|abc)", r#"{"windows":true}"#));
    assert!(!is_match_with("abcedf", "+(a|abc)", r#"{"windows":true}"#));
    assert!(is_match_with("f", "+(def|f)", r#"{"windows":true}"#));
    assert!(is_match_with("def", "+(f|def)", r#"{"windows":true}"#));
    assert!(!is_match_with("cdef", "+(f|def)", r#"{"windows":true}"#));
    assert!(!is_match_with("bcdef", "+(f|def)", r#"{"windows":true}"#));
    assert!(!is_match_with("abcedf", "+(f|def)", r#"{"windows":true}"#));
    assert!(is_match_with("abcd", "*(a|b)cd", r#"{"windows":true}"#));
    assert!(!is_match_with("a", "*(a|b)cd", r#"{"windows":true}"#));
    assert!(!is_match_with("ab", "*(a|b)cd", r#"{"windows":true}"#));
    assert!(!is_match_with("abc", "*(a|b)cd", r#"{"windows":true}"#));
    assert!(!is_match_with("a", "\"*(a|b)cd\"", r#"{"windows":true}"#));
    assert!(!is_match_with("ab", "\"*(a|b)cd\"", r#"{"windows":true}"#));
    assert!(!is_match_with("abc", "\"*(a|b)cd\"", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "abcde",
        "\"*(a|b)cd\"",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "abcdef",
        "\"*(a|b)cd\"",
        r#"{"windows":true}"#
    ));
}

#[test]
fn more_tests_derived_from_a_bug_report_in_bash_concerning_extended_glob() {
    assert!(is_match_with(
        "/dev/udp/129.22.8.102/45",
        "/dev\\/@(tcp|udp)\\/*\\/*",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with("123abc", "(a+|b)*", r#"{"windows":true}"#));
    assert!(is_match_with("ab", "(a+|b)*", r#"{"windows":true}"#));
    assert!(is_match_with("abab", "(a+|b)*", r#"{"windows":true}"#));
    assert!(is_match_with("abcdef", "(a+|b)*", r#"{"windows":true}"#));
    assert!(is_match_with("accdef", "(a+|b)*", r#"{"windows":true}"#));
    assert!(is_match_with("abcfefg", "(a+|b)*", r#"{"windows":true}"#));
    assert!(is_match_with("abef", "(a+|b)*", r#"{"windows":true}"#));
    assert!(is_match_with("abcfef", "(a+|b)*", r#"{"windows":true}"#));
    assert!(is_match_with("abd", "(a+|b)*", r#"{"windows":true}"#));
    assert!(is_match_with("acd", "(a+|b)*", r#"{"windows":true}"#));
    assert!(!is_match_with("123abc", "(a+|b)+", r#"{"windows":true}"#));
    assert!(is_match_with("ab", "(a+|b)+", r#"{"windows":true}"#));
    assert!(is_match_with("abab", "(a+|b)+", r#"{"windows":true}"#));
    assert!(!is_match_with("abcdef", "(a+|b)+", r#"{"windows":true}"#));
    assert!(!is_match_with("accdef", "(a+|b)+", r#"{"windows":true}"#));
    assert!(!is_match_with("abcfefg", "(a+|b)+", r#"{"windows":true}"#));
    assert!(!is_match_with("abef", "(a+|b)+", r#"{"windows":true}"#));
    assert!(!is_match_with("abcfef", "(a+|b)+", r#"{"windows":true}"#));
    assert!(!is_match_with("abd", "(a+|b)+", r#"{"windows":true}"#));
    assert!(!is_match_with("acd", "(a+|b)+", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "123abc",
        "a(b*(foo|bar))d",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ab",
        "a(b*(foo|bar))d",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "abab",
        "a(b*(foo|bar))d",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "abcdef",
        "a(b*(foo|bar))d",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "accdef",
        "a(b*(foo|bar))d",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "abcfefg",
        "a(b*(foo|bar))d",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "abef",
        "a(b*(foo|bar))d",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "abcfef",
        "a(b*(foo|bar))d",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "abd",
        "a(b*(foo|bar))d",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "acd",
        "a(b*(foo|bar))d",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with("123abc", "ab*(e|f)", r#"{"windows":true}"#));
    assert!(is_match_with("ab", "ab*(e|f)", r#"{"windows":true}"#));
    assert!(!is_match_with("abab", "ab*(e|f)", r#"{"windows":true}"#));
    assert!(!is_match_with("abcdef", "ab*(e|f)", r#"{"windows":true}"#));
    assert!(!is_match_with("accdef", "ab*(e|f)", r#"{"windows":true}"#));
    assert!(!is_match_with("abcfefg", "ab*(e|f)", r#"{"windows":true}"#));
    assert!(is_match_with("abef", "ab*(e|f)", r#"{"windows":true}"#));
    assert!(!is_match_with("abcfef", "ab*(e|f)", r#"{"windows":true}"#));
    assert!(!is_match_with("abd", "ab*(e|f)", r#"{"windows":true}"#));
    assert!(!is_match_with("acd", "ab*(e|f)", r#"{"windows":true}"#));
    assert!(!is_match_with("123abc", "ab**(e|f)", r#"{"windows":true}"#));
    assert!(is_match_with("ab", "ab**(e|f)", r#"{"windows":true}"#));
    assert!(is_match_with("abab", "ab**(e|f)", r#"{"windows":true}"#));
    assert!(is_match_with("abcdef", "ab**(e|f)", r#"{"windows":true}"#));
    assert!(!is_match_with("accdef", "ab**(e|f)", r#"{"windows":true}"#));
    assert!(is_match_with("abcfefg", "ab**(e|f)", r#"{"windows":true}"#));
    assert!(is_match_with("abef", "ab**(e|f)", r#"{"windows":true}"#));
    assert!(is_match_with("abcfef", "ab**(e|f)", r#"{"windows":true}"#));
    assert!(is_match_with("abd", "ab**(e|f)", r#"{"windows":true}"#));
    assert!(!is_match_with("acd", "ab**(e|f)", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "123abc",
        "ab**(e|f)g",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with("ab", "ab**(e|f)g", r#"{"windows":true}"#));
    assert!(!is_match_with("abab", "ab**(e|f)g", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "abcdef",
        "ab**(e|f)g",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "accdef",
        "ab**(e|f)g",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "abcfefg",
        "ab**(e|f)g",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with("abef", "ab**(e|f)g", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "abcfef",
        "ab**(e|f)g",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with("abd", "ab**(e|f)g", r#"{"windows":true}"#));
    assert!(!is_match_with("acd", "ab**(e|f)g", r#"{"windows":true}"#));
    assert!(!is_match_with("123abc", "ab***ef", r#"{"windows":true}"#));
    assert!(!is_match_with("ab", "ab***ef", r#"{"windows":true}"#));
    assert!(!is_match_with("abab", "ab***ef", r#"{"windows":true}"#));
    assert!(is_match_with("abcdef", "ab***ef", r#"{"windows":true}"#));
    assert!(!is_match_with("accdef", "ab***ef", r#"{"windows":true}"#));
    assert!(!is_match_with("abcfefg", "ab***ef", r#"{"windows":true}"#));
    assert!(is_match_with("abef", "ab***ef", r#"{"windows":true}"#));
    assert!(is_match_with("abcfef", "ab***ef", r#"{"windows":true}"#));
    assert!(!is_match_with("abd", "ab***ef", r#"{"windows":true}"#));
    assert!(!is_match_with("acd", "ab***ef", r#"{"windows":true}"#));
    assert!(!is_match_with("123abc", "ab*+(e|f)", r#"{"windows":true}"#));
    assert!(!is_match_with("ab", "ab*+(e|f)", r#"{"windows":true}"#));
    assert!(!is_match_with("abab", "ab*+(e|f)", r#"{"windows":true}"#));
    assert!(is_match_with("abcdef", "ab*+(e|f)", r#"{"windows":true}"#));
    assert!(!is_match_with("accdef", "ab*+(e|f)", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "abcfefg",
        "ab*+(e|f)",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with("abef", "ab*+(e|f)", r#"{"windows":true}"#));
    assert!(is_match_with("abcfef", "ab*+(e|f)", r#"{"windows":true}"#));
    assert!(!is_match_with("abd", "ab*+(e|f)", r#"{"windows":true}"#));
    assert!(!is_match_with("acd", "ab*+(e|f)", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "123abc",
        "ab*d*(e|f)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with("ab", "ab*d*(e|f)", r#"{"windows":true}"#));
    assert!(!is_match_with("abab", "ab*d*(e|f)", r#"{"windows":true}"#));
    assert!(is_match_with("abcdef", "ab*d*(e|f)", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "accdef",
        "ab*d*(e|f)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "abcfefg",
        "ab*d*(e|f)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with("abef", "ab*d*(e|f)", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "abcfef",
        "ab*d*(e|f)",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with("abd", "ab*d*(e|f)", r#"{"windows":true}"#));
    assert!(!is_match_with("acd", "ab*d*(e|f)", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "123abc",
        "ab*d+(e|f)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with("ab", "ab*d+(e|f)", r#"{"windows":true}"#));
    assert!(!is_match_with("abab", "ab*d+(e|f)", r#"{"windows":true}"#));
    assert!(is_match_with("abcdef", "ab*d+(e|f)", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "accdef",
        "ab*d+(e|f)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "abcfefg",
        "ab*d+(e|f)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with("abef", "ab*d+(e|f)", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "abcfef",
        "ab*d+(e|f)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with("abd", "ab*d+(e|f)", r#"{"windows":true}"#));
    assert!(!is_match_with("acd", "ab*d+(e|f)", r#"{"windows":true}"#));
    assert!(!is_match_with("123abc", "ab?*(e|f)", r#"{"windows":true}"#));
    assert!(!is_match_with("ab", "ab?*(e|f)", r#"{"windows":true}"#));
    assert!(!is_match_with("abab", "ab?*(e|f)", r#"{"windows":true}"#));
    assert!(!is_match_with("abcdef", "ab?*(e|f)", r#"{"windows":true}"#));
    assert!(!is_match_with("accdef", "ab?*(e|f)", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "abcfefg",
        "ab?*(e|f)",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with("abef", "ab?*(e|f)", r#"{"windows":true}"#));
    assert!(is_match_with("abcfef", "ab?*(e|f)", r#"{"windows":true}"#));
    assert!(is_match_with("abd", "ab?*(e|f)", r#"{"windows":true}"#));
    assert!(!is_match_with("acd", "ab?*(e|f)", r#"{"windows":true}"#));
}

#[test]
fn bug_in_all_versions_up_to_and_including_bash_2_05b() {
    assert!(is_match_with("123abc", "*?(a)bc", r#"{"windows":true}"#));
}

#[test]
fn should_work_with_character_classes() {
    assert!(is_match_with("a.b", "a[^[:alnum:]]b", r#"{"posix":true}"#));
    assert!(is_match_with("a,b", "a[^[:alnum:]]b", r#"{"posix":true}"#));
    assert!(is_match_with("a:b", "a[^[:alnum:]]b", r#"{"posix":true}"#));
    assert!(is_match_with("a-b", "a[^[:alnum:]]b", r#"{"posix":true}"#));
    assert!(is_match_with("a;b", "a[^[:alnum:]]b", r#"{"posix":true}"#));
    assert!(is_match_with("a b", "a[^[:alnum:]]b", r#"{"posix":true}"#));
    assert!(is_match_with("a_b", "a[^[:alnum:]]b", r#"{"posix":true}"#));
    assert!(is_match_with(
        "a.b",
        "a[-.,:\\;\\ _]b",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "a,b",
        "a[-.,:\\;\\ _]b",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "a:b",
        "a[-.,:\\;\\ _]b",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "a-b",
        "a[-.,:\\;\\ _]b",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "a;b",
        "a[-.,:\\;\\ _]b",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "a b",
        "a[-.,:\\;\\ _]b",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "a_b",
        "a[-.,:\\;\\ _]b",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "a.b",
        "a@([^[:alnum:]])b",
        r#"{"posix":true}"#
    ));
    assert!(is_match_with(
        "a,b",
        "a@([^[:alnum:]])b",
        r#"{"posix":true}"#
    ));
    assert!(is_match_with(
        "a:b",
        "a@([^[:alnum:]])b",
        r#"{"posix":true}"#
    ));
    assert!(is_match_with(
        "a-b",
        "a@([^[:alnum:]])b",
        r#"{"posix":true}"#
    ));
    assert!(is_match_with(
        "a;b",
        "a@([^[:alnum:]])b",
        r#"{"posix":true}"#
    ));
    assert!(is_match_with(
        "a b",
        "a@([^[:alnum:]])b",
        r#"{"posix":true}"#
    ));
    assert!(is_match_with(
        "a_b",
        "a@([^[:alnum:]])b",
        r#"{"posix":true}"#
    ));
    assert!(is_match_with(
        "a.b",
        "a@([-.,:; _])b",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "a,b",
        "a@([-.,:; _])b",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "a:b",
        "a@([-.,:; _])b",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "a-b",
        "a@([-.,:; _])b",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "a;b",
        "a@([-.,:; _])b",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "a b",
        "a@([-.,:; _])b",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "a_b",
        "a@([-.,:; _])b",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with("a.b", "a@([.])b", r#"{"windows":true}"#));
    assert!(!is_match_with("a,b", "a@([.])b", r#"{"windows":true}"#));
    assert!(!is_match_with("a:b", "a@([.])b", r#"{"windows":true}"#));
    assert!(!is_match_with("a-b", "a@([.])b", r#"{"windows":true}"#));
    assert!(!is_match_with("a;b", "a@([.])b", r#"{"windows":true}"#));
    assert!(!is_match_with("a b", "a@([.])b", r#"{"windows":true}"#));
    assert!(!is_match_with("a_b", "a@([.])b", r#"{"windows":true}"#));
    assert!(!is_match_with("a.b", "a@([^.])b", r#"{"windows":true}"#));
    assert!(is_match_with("a,b", "a@([^.])b", r#"{"windows":true}"#));
    assert!(is_match_with("a:b", "a@([^.])b", r#"{"windows":true}"#));
    assert!(is_match_with("a-b", "a@([^.])b", r#"{"windows":true}"#));
    assert!(is_match_with("a;b", "a@([^.])b", r#"{"windows":true}"#));
    assert!(is_match_with("a b", "a@([^.])b", r#"{"windows":true}"#));
    assert!(is_match_with("a_b", "a@([^.])b", r#"{"windows":true}"#));
    assert!(is_match_with("a.b", "a@([^x])b", r#"{"windows":true}"#));
    assert!(is_match_with("a,b", "a@([^x])b", r#"{"windows":true}"#));
    assert!(is_match_with("a:b", "a@([^x])b", r#"{"windows":true}"#));
    assert!(is_match_with("a-b", "a@([^x])b", r#"{"windows":true}"#));
    assert!(is_match_with("a;b", "a@([^x])b", r#"{"windows":true}"#));
    assert!(is_match_with("a b", "a@([^x])b", r#"{"windows":true}"#));
    assert!(is_match_with("a_b", "a@([^x])b", r#"{"windows":true}"#));
    assert!(is_match_with(
        "a.b",
        "a+([^[:alnum:]])b",
        r#"{"posix":true}"#
    ));
    assert!(is_match_with(
        "a,b",
        "a+([^[:alnum:]])b",
        r#"{"posix":true}"#
    ));
    assert!(is_match_with(
        "a:b",
        "a+([^[:alnum:]])b",
        r#"{"posix":true}"#
    ));
    assert!(is_match_with(
        "a-b",
        "a+([^[:alnum:]])b",
        r#"{"posix":true}"#
    ));
    assert!(is_match_with(
        "a;b",
        "a+([^[:alnum:]])b",
        r#"{"posix":true}"#
    ));
    assert!(is_match_with(
        "a b",
        "a+([^[:alnum:]])b",
        r#"{"posix":true}"#
    ));
    assert!(is_match_with(
        "a_b",
        "a+([^[:alnum:]])b",
        r#"{"posix":true}"#
    ));
    assert!(is_match_with(
        "a.b",
        "a@(.|[^[:alnum:]])b",
        r#"{"posix":true}"#
    ));
    assert!(is_match_with(
        "a,b",
        "a@(.|[^[:alnum:]])b",
        r#"{"posix":true}"#
    ));
    assert!(is_match_with(
        "a:b",
        "a@(.|[^[:alnum:]])b",
        r#"{"posix":true}"#
    ));
    assert!(is_match_with(
        "a-b",
        "a@(.|[^[:alnum:]])b",
        r#"{"posix":true}"#
    ));
    assert!(is_match_with(
        "a;b",
        "a@(.|[^[:alnum:]])b",
        r#"{"posix":true}"#
    ));
    assert!(is_match_with(
        "a b",
        "a@(.|[^[:alnum:]])b",
        r#"{"posix":true}"#
    ));
    assert!(is_match_with(
        "a_b",
        "a@(.|[^[:alnum:]])b",
        r#"{"posix":true}"#
    ));
}

#[test]
fn should_support_posix_character_classes_in_extglobs() {
    assert!(is_match_with("a.c", "+([[:alpha:].])", r#"{"posix":true}"#));
    assert!(is_match_with(
        "a.c",
        "+([[:alpha:].])+([[:alpha:].])",
        r#"{"posix":true}"#
    ));
    assert!(is_match_with("a.c", "*([[:alpha:].])", r#"{"posix":true}"#));
    assert!(is_match_with(
        "a.c",
        "*([[:alpha:].])*([[:alpha:].])",
        r#"{"posix":true}"#
    ));
    assert!(is_match_with(
        "a.c",
        "?([[:alpha:].])?([[:alpha:].])?([[:alpha:].])",
        r#"{"posix":true}"#
    ));
    assert!(is_match_with(
        "a.c",
        "@([[:alpha:].])@([[:alpha:].])@([[:alpha:].])",
        r#"{"posix":true}"#
    ));
    assert!(!is_match_with(".", "!(\\.)", r#"{"posix":true}"#));
    assert!(!is_match_with(".", "!([[:alpha:].])", r#"{"posix":true}"#));
    assert!(is_match_with(".", "?([[:alpha:].])", r#"{"posix":true}"#));
    assert!(is_match_with(".", "@([[:alpha:].])", r#"{"posix":true}"#));
}

#[test]
fn should_pass_extglob2_tests() {
    assert!(!is_match_with(
        "baaac",
        "*(@(a))a@(c)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with("c", "*(@(a))a@(c)", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "egz",
        "@(b+(c)d|e+(f)g?|?(h)i@(j|k))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foooofof",
        "*(f+(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foooofofx",
        "*(f*(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "foooxfooxofoxfooox",
        "*(f*(o)x)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofooofoofofooo",
        "*(f*(o))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "ofoooxoofxoofoooxoofxofo",
        "*(*(of*(o)x)o)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "oxfoxfox",
        "*(oxf+(ox))",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "xfoooofof",
        "*(f*(o))",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with("aaac", "*(@(a))a@(c)", r#"{"windows":true}"#));
    assert!(is_match_with("aac", "*(@(a))a@(c)", r#"{"windows":true}"#));
    assert!(is_match_with(
        "abbcd",
        "@(ab|a*(b))*(c)d",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "abcd",
        "?@(a|b)*@(c)d",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "abcd",
        "@(ab|a*@(b))*(c)d",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with("ac", "*(@(a))a@(c)", r#"{"windows":true}"#));
    assert!(is_match_with(
        "acd",
        "@(ab|a*(b))*(c)d",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "effgz",
        "@(b+(c)d|e*(f)g?|?(h)i@(j|k))",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "efgz",
        "@(b+(c)d|e*(f)g?|?(h)i@(j|k))",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "egz",
        "@(b+(c)d|e*(f)g?|?(h)i@(j|k))",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "egzefffgzbcdij",
        "*(b+(c)d|e*(f)g?|?(h)i@(j|k))",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "fffooofoooooffoofffooofff",
        "*(*(f)*(o))",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with("ffo", "*(f*(o))", r#"{"windows":true}"#));
    assert!(is_match_with("fofo", "*(f*(o))", r#"{"windows":true}"#));
    assert!(is_match_with(
        "foofoofo",
        "@(foo|f|fo)*(f|of+(o))",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "fooofoofofooo",
        "*(f*(o))",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with("foooofo", "*(f*(o))", r#"{"windows":true}"#));
    assert!(is_match_with("foooofof", "*(f*(o))", r#"{"windows":true}"#));
    assert!(is_match_with(
        "foooxfooxfoxfooox",
        "*(f*(o)x)",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "foooxfooxfxfooox",
        "*(f*(o)x)",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with("ofoofo", "*(of+(o))", r#"{"windows":true}"#));
    assert!(is_match_with(
        "ofoofo",
        "*(of+(o)|f)",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "ofoooxoofxo",
        "*(*(of*(o)x)o)",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "ofoooxoofxoofoooxoofxo",
        "*(*(of*(o)x)o)",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "ofoooxoofxoofoooxoofxoo",
        "*(*(of*(o)x)o)",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "ofoooxoofxoofoooxoofxooofxofxo",
        "*(*(of*(o)x)o)",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "ofxoofxo",
        "*(*(of*(o)x)o)",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "oofooofo",
        "*(of|oof+(o))",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "oxfoxoxfox",
        "*(oxf+(ox))",
        r#"{"windows":true}"#
    ));
}

#[test]
fn should_support_exclusions_2() {
    assert!(!is_match_with("f", "!(f)", r#"{"windows":true}"#));
    assert!(!is_match_with("f", "*(!(f))", r#"{"windows":true}"#));
    assert!(!is_match_with("f", "+(!(f))", r#"{"windows":true}"#));
    assert!(!is_match_with("foo", "!(foo)", r#"{"windows":true}"#));
    assert!(!is_match_with("foob", "!(foo)b*", r#"{"windows":true}"#));
    assert!(!is_match_with(
        "mad.moo.cow",
        "!(*.*).!(*.*)",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with(
        "mucca.pazza",
        "mu!(*(c))?.pa!(*(z))?",
        r#"{"windows":true}"#
    ));
    assert!(!is_match_with("zoot", "@(!(z*)|*x)", r#"{"windows":true}"#));
    assert!(is_match_with("fff", "!(f)", r#"{"windows":true}"#));
    assert!(is_match_with("fff", "*(!(f))", r#"{"windows":true}"#));
    assert!(is_match_with("fff", "+(!(f))", r#"{"windows":true}"#));
    assert!(is_match_with("foo", "!(f)", r#"{"windows":true}"#));
    assert!(is_match_with("foo", "!(x)", r#"{"windows":true}"#));
    assert!(is_match_with("foo", "!(x)*", r#"{"windows":true}"#));
    assert!(is_match_with("foo", "*(!(f))", r#"{"windows":true}"#));
    assert!(is_match_with("foo", "+(!(f))", r#"{"windows":true}"#));
    assert!(is_match_with("foobar", "!(foo)", r#"{"windows":true}"#));
    assert!(is_match_with("foot", "@(!(z*)|*x)", r#"{"windows":true}"#));
    assert!(is_match_with("foox", "@(!(z*)|*x)", r#"{"windows":true}"#));
    assert!(is_match_with("ooo", "!(f)", r#"{"windows":true}"#));
    assert!(is_match_with("ooo", "*(!(f))", r#"{"windows":true}"#));
    assert!(is_match_with("ooo", "+(!(f))", r#"{"windows":true}"#));
    assert!(is_match_with("zoox", "@(!(z*)|*x)", r#"{"windows":true}"#));
}
