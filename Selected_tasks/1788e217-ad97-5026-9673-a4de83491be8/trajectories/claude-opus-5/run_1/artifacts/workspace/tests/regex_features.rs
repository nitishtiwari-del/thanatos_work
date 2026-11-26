// SPDX-License-Identifier: MIT
// Copyright (c) 2017-present, Jon Schlinkert.

//! Ported from test/regex-features.js of the JavaScript library.

mod support;

use support::*;

#[test]
fn should_support_word_boundaries() {
    assert!(is_match("a", "a\\b"));
}

#[test]
fn should_support_word_boundaries_in_parens() {
    assert!(is_match("a", "(a\\b)"));
}

#[test]
fn should_support_regex_lookbehinds() {
    assert!(is_match("foo/cbaz", "foo/*(?<!d)baz"));
    assert!(!is_match("foo/cbaz", "foo/*(?<!c)baz"));
    assert!(!is_match("foo/cbaz", "foo/*(?<=d)baz"));
    assert!(is_match("foo/cbaz", "foo/*(?<=c)baz"));
}

#[test]
fn should_support_regex_backreferences() {
    assert!(!is_match("1/2", "(*)/\\1"));
    assert!(is_match("1/1", "(*)/\\1"));
    assert!(is_match("1/1/1/1", "(*)/\\1/\\1/\\1"));
    assert!(!is_match("1/11/111/1111", "(*)/\\1/\\1/\\1"));
    assert!(is_match("1/11/111/1111", "(*)/(\\1)+/(\\1)+/(\\1)+"));
    assert!(!is_match("1/2/1/1", "(*)/\\1/\\1/\\1"));
    assert!(!is_match("1/1/2/1", "(*)/\\1/\\1/\\1"));
    assert!(!is_match("1/1/1/2", "(*)/\\1/\\1/\\1"));
    assert!(is_match("1/1/1/1", "(*)/\\1/(*)/\\2"));
    assert!(!is_match("1/1/2/1", "(*)/\\1/(*)/\\2"));
    assert!(!is_match("1/1/2/1", "(*)/\\1/(*)/\\2"));
    assert!(is_match("1/1/2/2", "(*)/\\1/(*)/\\2"));
}

#[test]
fn should_not_match_with_character_classes_when_disabled() {
    assert!(!is_match_with("a/a", "a/[a-z]", r#"{"nobracket":true}"#));
    assert!(!is_match_with("a/b", "a/[a-z]", r#"{"nobracket":true}"#));
    assert!(!is_match_with("a/c", "a/[a-z]", r#"{"nobracket":true}"#));
}

#[test]
fn should_match_with_character_classes_by_default() {
    assert!(is_match("a/a", "a/[a-z]"));
    assert!(is_match("a/b", "a/[a-z]"));
    assert!(is_match("a/c", "a/[a-z]"));
    assert!(!is_match("foo/bar", "**/[jkl]*"));
    assert!(is_match("foo/jar", "**/[jkl]*"));
    assert!(is_match("foo/bar", "**/[^jkl]*"));
    assert!(!is_match("foo/jar", "**/[^jkl]*"));
    assert!(is_match("foo/bar", "**/[abc]*"));
    assert!(!is_match("foo/jar", "**/[abc]*"));
    assert!(!is_match("foo/bar", "**/[^abc]*"));
    assert!(is_match("foo/jar", "**/[^abc]*"));
    assert!(is_match("foo/bar", "**/[abc]ar"));
    assert!(!is_match("foo/jar", "**/[abc]ar"));
}

#[test]
fn should_match_character_classes() {
    assert!(!is_match("abc", "a[bc]d"));
    assert!(is_match("abd", "a[bc]d"));
}

#[test]
fn should_match_character_class_alphabetical_ranges() {
    assert!(!is_match("abc", "a[b-d]e"));
    assert!(!is_match("abd", "a[b-d]e"));
    assert!(is_match("abe", "a[b-d]e"));
    assert!(!is_match("ac", "a[b-d]e"));
    assert!(!is_match("a-", "a[b-d]e"));
    assert!(!is_match("abc", "a[b-d]"));
    assert!(!is_match("abd", "a[b-d]"));
    assert!(is_match("abd", "a[b-d]+"));
    assert!(!is_match("abe", "a[b-d]"));
    assert!(is_match("ac", "a[b-d]"));
    assert!(!is_match("a-", "a[b-d]"));
}

#[test]
fn should_match_character_classes_with_leading_dashes() {
    assert!(!is_match("abc", "a[-c]"));
    assert!(is_match("ac", "a[-c]"));
    assert!(is_match("a-", "a[-c]"));
}

#[test]
fn should_match_character_classes_with_trailing_dashes() {
    assert!(!is_match("abc", "a[c-]"));
    assert!(is_match("ac", "a[c-]"));
    assert!(is_match("a-", "a[c-]"));
}

#[test]
fn should_match_bracket_literals() {
    assert!(is_match("a]c", "a[]]c"));
    assert!(is_match("a]c", "a]c"));
    assert!(is_match("a]", "a]"));
    assert!(is_match("a[c", "a[\\[]c"));
    assert!(is_match("a[c", "a[c"));
    assert!(is_match("a[", "a["));
}

#[test]
fn should_support_negated_character_classes() {
    assert!(!is_match("a]", "a[^bc]d"));
    assert!(!is_match("acd", "a[^bc]d"));
    assert!(is_match("aed", "a[^bc]d"));
    assert!(is_match("azd", "a[^bc]d"));
    assert!(!is_match("ac", "a[^bc]d"));
    assert!(!is_match("a-", "a[^bc]d"));
}

#[test]
fn should_match_negated_dashes() {
    assert!(!is_match("abc", "a[^-b]c"));
    assert!(is_match("adc", "a[^-b]c"));
    assert!(!is_match("a-c", "a[^-b]c"));
}

#[test]
fn should_match_negated_pm() {
    assert!(is_match("a-c", "a[^\\]b]c"));
    assert!(!is_match("abc", "a[^\\]b]c"));
    assert!(!is_match("a]c", "a[^\\]b]c"));
    assert!(is_match("adc", "a[^\\]b]c"));
}

#[test]
fn should_match_alpha_numeric_characters() {
    assert!(!is_match("0123e45g78", "[\\de]+"));
    assert!(is_match("0123e456", "[\\de]+"));
    assert!(is_match("01234", "[\\de]+"));
}

#[test]
fn should_support_valid_regex_ranges() {
    assert!(!is_match("a/a", "a/[b-c]"));
    assert!(!is_match("a/z", "a/[b-c]"));
    assert!(is_match("a/b", "a/[b-c]"));
    assert!(is_match("a/c", "a/[b-c]"));
    assert!(is_match("a/b", "[a-z]/[a-z]"));
    assert!(is_match("a/z", "[a-z]/[a-z]"));
    assert!(is_match("z/z", "[a-z]/[a-z]"));
    assert!(!is_match("a/x/y", "a/[a-z]"));
    assert!(is_match("a.a", "[a-b].[a-b]"));
    assert!(is_match("a.b", "[a-b].[a-b]"));
    assert!(!is_match("a.a.a", "[a-b].[a-b]"));
    assert!(!is_match("c.a", "[a-b].[a-b]"));
    assert!(!is_match("d.a.d", "[a-b].[a-b]"));
    assert!(!is_match("a.bb", "[a-b].[a-b]"));
    assert!(!is_match("a.ccc", "[a-b].[a-b]"));
    assert!(is_match("a.a", "[a-d].[a-b]"));
    assert!(is_match("a.b", "[a-d].[a-b]"));
    assert!(!is_match("a.a.a", "[a-d].[a-b]"));
    assert!(is_match("c.a", "[a-d].[a-b]"));
    assert!(!is_match("d.a.d", "[a-d].[a-b]"));
    assert!(!is_match("a.bb", "[a-d].[a-b]"));
    assert!(!is_match("a.ccc", "[a-d].[a-b]"));
    assert!(is_match("a.a", "[a-d]*.[a-b]"));
    assert!(is_match("a.b", "[a-d]*.[a-b]"));
    assert!(is_match("a.a.a", "[a-d]*.[a-b]"));
    assert!(is_match("c.a", "[a-d]*.[a-b]"));
    assert!(!is_match("d.a.d", "[a-d]*.[a-b]"));
    assert!(!is_match("a.bb", "[a-d]*.[a-b]"));
    assert!(!is_match("a.ccc", "[a-d]*.[a-b]"));
}

#[test]
fn should_support_valid_regex_ranges_with_glob_negation_patterns() {
    assert!(!is_match("a.a", "!*.[a-b]"));
    assert!(!is_match("a.b", "!*.[a-b]"));
    assert!(!is_match("a.a.a", "!*.[a-b]"));
    assert!(!is_match("c.a", "!*.[a-b]"));
    assert!(is_match("d.a.d", "!*.[a-b]"));
    assert!(is_match("a.bb", "!*.[a-b]"));
    assert!(is_match("a.ccc", "!*.[a-b]"));
    assert!(!is_match("a.a", "!*.[a-b]*"));
    assert!(!is_match("a.b", "!*.[a-b]*"));
    assert!(!is_match("a.a.a", "!*.[a-b]*"));
    assert!(!is_match("c.a", "!*.[a-b]*"));
    assert!(!is_match("d.a.d", "!*.[a-b]*"));
    assert!(!is_match("a.bb", "!*.[a-b]*"));
    assert!(is_match("a.ccc", "!*.[a-b]*"));
    assert!(!is_match("a.a", "![a-b].[a-b]"));
    assert!(!is_match("a.b", "![a-b].[a-b]"));
    assert!(is_match("a.a.a", "![a-b].[a-b]"));
    assert!(is_match("c.a", "![a-b].[a-b]"));
    assert!(is_match("d.a.d", "![a-b].[a-b]"));
    assert!(is_match("a.bb", "![a-b].[a-b]"));
    assert!(is_match("a.ccc", "![a-b].[a-b]"));
    assert!(!is_match("a.a", "![a-b]+.[a-b]+"));
    assert!(!is_match("a.b", "![a-b]+.[a-b]+"));
    assert!(is_match("a.a.a", "![a-b]+.[a-b]+"));
    assert!(is_match("c.a", "![a-b]+.[a-b]+"));
    assert!(is_match("d.a.d", "![a-b]+.[a-b]+"));
    assert!(!is_match("a.bb", "![a-b]+.[a-b]+"));
    assert!(is_match("a.ccc", "![a-b]+.[a-b]+"));
}

#[test]
fn should_support_valid_regex_ranges_in_negated_character_classes() {
    assert!(!is_match("a.a", "*.[^a-b]"));
    assert!(!is_match("a.b", "*.[^a-b]"));
    assert!(!is_match("a.a.a", "*.[^a-b]"));
    assert!(!is_match("c.a", "*.[^a-b]"));
    assert!(is_match("d.a.d", "*.[^a-b]"));
    assert!(!is_match("a.bb", "*.[^a-b]"));
    assert!(!is_match("a.ccc", "*.[^a-b]"));
    assert!(!is_match("a.a", "a.[^a-b]*"));
    assert!(!is_match("a.b", "a.[^a-b]*"));
    assert!(!is_match("a.a.a", "a.[^a-b]*"));
    assert!(!is_match("c.a", "a.[^a-b]*"));
    assert!(!is_match("d.a.d", "a.[^a-b]*"));
    assert!(!is_match("a.bb", "a.[^a-b]*"));
    assert!(is_match("a.ccc", "a.[^a-b]*"));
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
fn should_support_regex_character_classes_inside_extglobs() {
    assert!(!is_match("foo/bar", "**/!([a-k])*"));
    assert!(!is_match("foo/jar", "**/!([a-k])*"));
    assert!(!is_match("foo/bar", "**/!([a-i])*"));
    assert!(is_match("foo/bar", "**/!([c-i])*"));
    assert!(is_match("foo/jar", "**/!([a-i])*"));
}

#[test]
fn should_support_regex_capture_groups() {
    assert!(is_match("a/bb/c/dd/e.md", "a/??/?/(dd)/e.md"));
    assert!(is_match("a/b/c/d/e.md", "a/?/c/?/(e|f).md"));
    assert!(is_match("a/b/c/d/f.md", "a/?/c/?/(e|f).md"));
}

#[test]
fn should_support_regex_capture_groups_with_slashes() {
    assert!(!is_match("a/a", "(a/b)"));
    assert!(is_match("a/b", "(a/b)"));
    assert!(!is_match("a/c", "(a/b)"));
    assert!(!is_match("b/a", "(a/b)"));
    assert!(!is_match("b/b", "(a/b)"));
    assert!(!is_match("b/c", "(a/b)"));
}

#[test]
fn should_support_regex_non_capture_groups() {
    assert!(is_match("a/bb/c/dd/e.md", "a/**/(?:dd)/e.md"));
    assert!(is_match("a/b/c/d/e.md", "a/?/c/?/(?:e|f).md"));
    assert!(is_match("a/b/c/d/f.md", "a/?/c/?/(?:e|f).md"));
}

#[test]
fn should_support_regex_quantifiers_by_escaping_braces() {
    assert!(is_match_with("a   ", "a \\{1,5\\}", r#"{"unescape":true}"#));
    assert!(!is_match_with(
        "a   ",
        "a \\{1,2\\}",
        r#"{"unescape":true}"#
    ));
    assert!(!is_match("a   ", "a \\{1,2\\}"));
}

#[test]
fn should_support_extglobs_with_regex_quantifiers() {
    assert!(!is_match_with(
        "a  ",
        "@(!(a) \\{1,2\\})*",
        r#"{"unescape":true}"#
    ));
    assert!(!is_match_with(
        "a ",
        "@(!(a) \\{1,2\\})*",
        r#"{"unescape":true}"#
    ));
    assert!(!is_match_with(
        "a",
        "@(!(a) \\{1,2\\})*",
        r#"{"unescape":true}"#
    ));
    assert!(!is_match_with(
        "aa",
        "@(!(a) \\{1,2\\})*",
        r#"{"unescape":true}"#
    ));
    assert!(!is_match_with(
        "aaa",
        "@(!(a) \\{1,2\\})*",
        r#"{"unescape":true}"#
    ));
    assert!(!is_match_with(
        "b",
        "@(!(a) \\{1,2\\})*",
        r#"{"unescape":true}"#
    ));
    assert!(!is_match_with(
        "bb",
        "@(!(a) \\{1,2\\})*",
        r#"{"unescape":true}"#
    ));
    assert!(!is_match_with(
        "bbb",
        "@(!(a) \\{1,2\\})*",
        r#"{"unescape":true}"#
    ));
    assert!(is_match_with(
        " a ",
        "@(!(a) \\{1,2\\})*",
        r#"{"unescape":true}"#
    ));
    assert!(is_match_with(
        "b  ",
        "@(!(a) \\{1,2\\})*",
        r#"{"unescape":true}"#
    ));
    assert!(is_match_with(
        "b ",
        "@(!(a) \\{1,2\\})*",
        r#"{"unescape":true}"#
    ));
    assert!(is_match("a   ", "@(!(a \\{1,2\\}))*"));
    assert!(is_match("a   b", "@(!(a \\{1,2\\}))*"));
    assert!(is_match("a  b", "@(!(a \\{1,2\\}))*"));
    assert!(is_match("a  ", "@(!(a \\{1,2\\}))*"));
    assert!(is_match("a ", "@(!(a \\{1,2\\}))*"));
    assert!(is_match("a", "@(!(a \\{1,2\\}))*"));
    assert!(is_match("aa", "@(!(a \\{1,2\\}))*"));
    assert!(is_match("b", "@(!(a \\{1,2\\}))*"));
    assert!(is_match("bb", "@(!(a \\{1,2\\}))*"));
    assert!(is_match(" a ", "@(!(a \\{1,2\\}))*"));
    assert!(is_match("b  ", "@(!(a \\{1,2\\}))*"));
    assert!(is_match("b ", "@(!(a \\{1,2\\}))*"));
}
