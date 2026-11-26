// SPDX-License-Identifier: MIT
// Copyright (c) 2017-present, Jon Schlinkert.

//! Ported from test/special-characters.js of the JavaScript library.

mod support;

use support::*;

#[test]
fn should_match_numbers_in_the_input_string() {
    assert!(!is_match("1", "*/*"));
    assert!(is_match("1/1", "*/*"));
    assert!(is_match("1/2", "*/*"));
    assert!(!is_match("1/1/1", "*/*"));
    assert!(!is_match("1/1/2", "*/*"));
    assert!(!is_match("1", "*/*/1"));
    assert!(!is_match("1/1", "*/*/1"));
    assert!(!is_match("1/2", "*/*/1"));
    assert!(is_match("1/1/1", "*/*/1"));
    assert!(!is_match("1/1/2", "*/*/1"));
    assert!(!is_match("1", "*/*/2"));
    assert!(!is_match("1/1", "*/*/2"));
    assert!(!is_match("1/2", "*/*/2"));
    assert!(!is_match("1/1/1", "*/*/2"));
    assert!(is_match("1/1/2", "*/*/2"));
}

#[test]
fn should_match_literal_in_the_input_string() {
    assert!(is_match("?", "*"));
    assert!(is_match("/?", "/*"));
    assert!(is_match("?/?", "*/*"));
    assert!(is_match("?/?/", "*/*/"));
    assert!(is_match("/?", "/?"));
    assert!(is_match("?/?", "?/?"));
    assert!(is_match("foo?/bar?", "*/*"));
}

#[test]
fn should_not_match_slashes_with_qmarks() {
    assert!(!is_match("aaa/bbb", "aaa?bbb"));
}

#[test]
fn should_match_literal_with_qmarks() {
    assert!(!is_match("?", "??"));
    assert!(!is_match("?", "???"));
    assert!(!is_match("??", "?"));
    assert!(!is_match("??", "???"));
    assert!(!is_match("???", "?"));
    assert!(!is_match("???", "??"));
    assert!(!is_match("ac?", "ab?"));
    assert!(is_match("?", "?*"));
    assert!(is_match("??", "?*"));
    assert!(is_match("???", "?*"));
    assert!(is_match("????", "?*"));
    assert!(is_match("?", "?"));
    assert!(is_match("??", "??"));
    assert!(is_match("???", "???"));
    assert!(is_match("ab?", "ab?"));
}

#[test]
fn should_match_other_non_slash_characters_with_qmarks() {
    assert!(!is_match("/a/", "?"));
    assert!(!is_match("/a/", "??"));
    assert!(!is_match("/a/", "???"));
    assert!(!is_match("/a/b/", "??"));
    assert!(!is_match("aaa/bbb", "aaa?bbb"));
    assert!(!is_match("aaa//bbb", "aaa?bbb"));
    assert!(!is_match("aaa\\\\bbb", "aaa?bbb"));
    assert!(is_match("acb/", "a?b/"));
    assert!(is_match("acdb/", "a??b/"));
    assert!(is_match("/acb", "/a?b"));
}

#[test]
fn should_match_non_slash_characters_when_is_escaped() {
    assert!(!is_match("acb/", "a\\?b/"));
    assert!(!is_match("acdb/", "a\\?\\?b/"));
    assert!(!is_match("/acb", "/a\\?b"));
}

#[test]
fn should_match_one_character_per_question_mark() {
    assert!(is_match("a", "?"));
    assert!(!is_match("aa", "?"));
    assert!(!is_match("ab", "?"));
    assert!(!is_match("aaa", "?"));
    assert!(!is_match("abcdefg", "?"));
    assert!(!is_match("a", "??"));
    assert!(is_match("aa", "??"));
    assert!(is_match("ab", "??"));
    assert!(!is_match("aaa", "??"));
    assert!(!is_match("abcdefg", "??"));
    assert!(!is_match("a", "???"));
    assert!(!is_match("aa", "???"));
    assert!(!is_match("ab", "???"));
    assert!(is_match("aaa", "???"));
    assert!(!is_match("abcdefg", "???"));
    assert!(!is_match("aaa", "a?c"));
    assert!(is_match("aac", "a?c"));
    assert!(is_match("abc", "a?c"));
    assert!(!is_match("a", "ab?"));
    assert!(!is_match("aa", "ab?"));
    assert!(!is_match("ab", "ab?"));
    assert!(!is_match("ac", "ab?"));
    assert!(!is_match("abcd", "ab?"));
    assert!(!is_match("abbb", "ab?"));
    assert!(is_match("acb", "a?b"));
    assert!(!is_match("a/bb/c/dd/e.md", "a/?/c/?/e.md"));
    assert!(is_match("a/bb/c/dd/e.md", "a/??/c/??/e.md"));
    assert!(!is_match("a/bbb/c.md", "a/??/c.md"));
    assert!(is_match("a/b/c.md", "a/?/c.md"));
    assert!(is_match("a/b/c/d/e.md", "a/?/c/?/e.md"));
    assert!(!is_match("a/b/c/d/e.md", "a/?/c/???/e.md"));
    assert!(is_match("a/b/c/zzz/e.md", "a/?/c/???/e.md"));
    assert!(!is_match("a/bb/c.md", "a/?/c.md"));
    assert!(is_match("a/bb/c.md", "a/??/c.md"));
    assert!(is_match("a/bbb/c.md", "a/???/c.md"));
    assert!(is_match("a/bbbb/c.md", "a/????/c.md"));
}

#[test]
fn should_enforce_one_character_per_qmark_even_when_preceded_by_stars() {
    assert!(!is_match("a", "*??"));
    assert!(!is_match("aa", "*???"));
    assert!(is_match("aaa", "*???"));
    assert!(!is_match("a", "*****??"));
    assert!(!is_match("aa", "*****???"));
    assert!(is_match("aaa", "*****???"));
}

#[test]
fn should_support_qmarks_and_stars() {
    assert!(!is_match("aaa", "a*?c"));
    assert!(is_match("aac", "a*?c"));
    assert!(is_match("abc", "a*?c"));
    assert!(is_match("abc", "a**?c"));
    assert!(!is_match("abb", "a**?c"));
    assert!(is_match("acc", "a**?c"));
    assert!(is_match("abc", "a*****?c"));
    assert!(is_match("a", "*****?"));
    assert!(is_match("aa", "*****?"));
    assert!(is_match("abc", "*****?"));
    assert!(is_match("zzz", "*****?"));
    assert!(is_match("bbb", "*****?"));
    assert!(is_match("aaaa", "*****?"));
    assert!(!is_match("a", "*****??"));
    assert!(is_match("aa", "*****??"));
    assert!(is_match("abc", "*****??"));
    assert!(is_match("zzz", "*****??"));
    assert!(is_match("bbb", "*****??"));
    assert!(is_match("aaaa", "*****??"));
    assert!(!is_match("a", "?*****??"));
    assert!(!is_match("aa", "?*****??"));
    assert!(is_match("abc", "?*****??"));
    assert!(is_match("zzz", "?*****??"));
    assert!(is_match("bbb", "?*****??"));
    assert!(is_match("aaaa", "?*****??"));
    assert!(is_match("abc", "?*****?c"));
    assert!(!is_match("abb", "?*****?c"));
    assert!(!is_match("zzz", "?*****?c"));
    assert!(is_match("abc", "?***?****c"));
    assert!(!is_match("bbb", "?***?****c"));
    assert!(!is_match("zzz", "?***?****c"));
    assert!(is_match("abc", "?***?****?"));
    assert!(is_match("bbb", "?***?****?"));
    assert!(is_match("zzz", "?***?****?"));
    assert!(is_match("abc", "?***?****"));
    assert!(is_match("abc", "*******c"));
    assert!(is_match("abc", "*******?"));
    assert!(is_match("abcdecdhjk", "a*cd**?**??k"));
    assert!(is_match("abcdecdhjk", "a**?**cd**?**??k"));
    assert!(is_match("abcdecdhjk", "a**?**cd**?**??k***"));
    assert!(is_match("abcdecdhjk", "a**?**cd**?**??***k"));
    assert!(is_match("abcdecdhjk", "a**?**cd**?**??***k**"));
    assert!(is_match("abcdecdhjk", "a****c**?**??*****"));
}

#[test]
fn should_support_qmarks_stars_and_slashes() {
    assert!(!is_match("a/b/c/d/e.md", "a/?/c/?/*/e.md"));
    assert!(is_match("a/b/c/d/e/e.md", "a/?/c/?/*/e.md"));
    assert!(is_match("a/b/c/d/efghijk/e.md", "a/?/c/?/*/e.md"));
    assert!(is_match("a/b/c/d/efghijk/e.md", "a/?/**/e.md"));
    assert!(!is_match("a/bb/e.md", "a/?/e.md"));
    assert!(is_match("a/bb/e.md", "a/??/e.md"));
    assert!(!is_match("a/bb/e.md", "a/?/**/e.md"));
    assert!(is_match("a/b/ccc/e.md", "a/?/**/e.md"));
    assert!(is_match("a/b/c/d/efghijk/e.md", "a/*/?/**/e.md"));
    assert!(is_match("a/b/c/d/efgh.ijk/e.md", "a/*/?/**/e.md"));
    assert!(is_match("a/b.bb/c/d/efgh.ijk/e.md", "a/*/?/**/e.md"));
    assert!(is_match("a/bbb/c/d/efgh.ijk/e.md", "a/*/?/**/e.md"));
}

#[test]
fn should_match_non_leading_dots() {
    assert!(is_match("aaa.bbb", "aaa?bbb"));
}

#[test]
fn should_not_match_leading_dots() {
    assert!(!is_match(".aaa/bbb", "?aaa/bbb"));
    assert!(!is_match("aaa/.bbb", "aaa/?bbb"));
}

#[test]
fn should_match_characters_preceding_a_dot() {
    assert!(is_match("a/bbb/abcd.md", "a/*/ab??.md"));
    assert!(is_match("a/bbb/abcd.md", "a/bbb/ab??.md"));
    assert!(is_match("a/bbb/abcd.md", "a/bbb/ab???md"));
}

#[test]
fn should_match_literal_parentheses_in_the_input_string() {
    assert!(!is_match("my/folder (Work, Accts)", "/*"));
    assert!(is_match("my/folder (Work, Accts)", "*/*"));
    assert!(is_match("my/folder (Work, Accts)", "*/*,*"));
    assert!(is_match("my/folder (Work, Accts)", "*/*(W*, *)*"));
    assert!(is_match("my/folder/(Work, Accts)", "**/*(W*, *)*"));
    assert!(!is_match("my/folder/(Work, Accts)", "*/*(W*, *)*"));
    assert!(is_match("foo(bar)baz", "foo*baz"));
}

#[test]
fn should_match_literal_parens_with_brackets() {
    assert!(is_match("foo(bar)baz", "foo[bar()]+baz"));
}

#[test]
fn should_match_windows_drives_with_globstars() {
    assert!(is_match("bar/", "**"));
    assert!(is_match("A://", "**"));
    assert!(is_match("B:foo/a/b/c/d", "**"));
    assert!(is_match("C:/Users/", "**"));
    assert!(is_match("c:\\", "**"));
    assert!(is_match("C:\\Users\\", "**"));
    assert!(is_match("C:cwd/another", "**"));
    assert!(is_match("C:cwd\\another", "**"));
}

#[test]
fn should_not_match_multiple_windows_directories_with_a_single_star() {
    assert!(is_match_with("c:\\", "*{,/}", r#"{"windows":true}"#));
    assert!(!is_match_with("C:\\Users\\", "*", r#"{"windows":true}"#));
    assert!(!is_match_with("C:cwd\\another", "*", r#"{"windows":true}"#));
}

#[test]
fn should_match_mixed_slashes_on_windows() {
    assert!(is_match_with(
        "//C://user\\docs\\Letter.txt",
        "**",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "//C:\\\\user/docs/Letter.txt",
        "**",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(":\\", "*{,/}", r#"{"windows":true}"#));
    assert!(is_match_with(":\\", ":*{,/}", r#"{"windows":true}"#));
    assert!(is_match_with("\\\\foo/bar", "**", r#"{"windows":true}"#));
    assert!(is_match_with("\\\\foo/bar", "//*/*", r#"{"windows":true}"#));
    assert!(is_match_with(
        "\\\\unc\\admin$",
        "**",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "\\\\unc\\admin$",
        "//*/*$",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "\\\\unc\\admin$\\system32",
        "//*/*$/*32",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "\\\\unc\\share\\foo",
        "//u*/s*/f*",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "foo\\bar\\baz",
        "f*/*/*",
        r#"{"windows":true}"#
    ));
}

#[test]
fn should_match_mixed_slashes_when_options_windows_is_true() {
    assert!(is_match_with(
        "//C://user\\docs\\Letter.txt",
        "**",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "//C:\\\\user/docs/Letter.txt",
        "**",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(":\\", "*{,/}", r#"{"windows":true}"#));
    assert!(is_match_with(":\\", ":*{,/}", r#"{"windows":true}"#));
    assert!(is_match_with("\\\\foo/bar", "**", r#"{"windows":true}"#));
    assert!(is_match_with("\\\\foo/bar", "//*/*", r#"{"windows":true}"#));
    assert!(is_match_with(
        "\\\\unc\\admin$",
        "//**",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "\\\\unc\\admin$",
        "//*/*$",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "\\\\unc\\admin$\\system32",
        "//*/*$/*32",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "\\\\unc\\share\\foo",
        "//u*/s*/f*",
        r#"{"windows":true}"#
    ));
    assert!(is_match_with(
        "\\\\\\\\\\\\unc\\share\\foo",
        "/\\{1,\\}u*/s*/f*",
        r#"{"windows":true,"unescape":true}"#
    ));
    assert!(is_match_with(
        "foo\\bar\\baz",
        "f*/*/*",
        r#"{"windows":true}"#
    ));
    assert!(is_match("//*:/**", "**"));
    assert!(!is_match("//server/file", "//*"));
    assert!(is_match("//server/file", "/**"));
    assert!(is_match("//server/file", "//**"));
    assert!(is_match("//server/file", "**"));
    assert!(is_match("//UNC//Server01//user//docs//Letter.txt", "**"));
    assert!(is_match("/foo", "**"));
    assert!(is_match("/foo/a/b/c/d", "**"));
    assert!(is_match("/foo/bar", "**"));
    assert!(is_match("/home/foo", "**"));
    assert!(is_match("/home/foo/..", "**/.."));
    assert!(is_match("/user/docs/Letter.txt", "**"));
    assert!(is_match("directory\\directory", "**"));
    assert!(is_match("a/b/c.js", "**"));
    assert!(is_match("directory/directory", "**"));
    assert!(is_match("foo/bar", "**"));
}

#[test]
fn should_match_any_character_zero_or_more_times_except_for() {
    assert!(!is_match("foo", "*a*"));
    assert!(!is_match("foo", "*r"));
    assert!(!is_match("foo", "b*"));
    assert!(!is_match("foo/bar", "*"));
    assert!(is_match("foo/bar", "*/*"));
    assert!(!is_match("foo/bar/baz", "*/*"));
    assert!(is_match("bar", "*a*"));
    assert!(is_match("bar", "*r"));
    assert!(is_match("bar", "b*"));
    assert!(is_match("foo/bar/baz", "*/*/*"));
}

#[test]
fn should_match_dashes_surrounded_by_spaces() {
    assert!(is_match("my/folder - 1", "*/*"));
    assert!(is_match("my/folder - copy (1)", "*/*"));
    assert!(is_match("my/folder - copy [1]", "*/*"));
    assert!(is_match("my/folder - foo + bar - copy [1]", "*/*"));
    assert!(!is_match("my/folder - foo + bar - copy [1]", "*"));
    assert!(is_match("my/folder - 1", "*/*-*"));
    assert!(is_match("my/folder - copy (1)", "*/*-*"));
    assert!(is_match("my/folder - copy [1]", "*/*-*"));
    assert!(is_match("my/folder - foo + bar - copy [1]", "*/*-*"));
    assert!(is_match("my/folder - 1", "*/*1"));
    assert!(!is_match("my/folder - copy (1)", "*/*1"));
}

#[test]
fn should_support_square_brackets_in_globs() {
    assert!(is_match("foo/bar - 1", "**/*[1]"));
    assert!(!is_match("foo/bar - copy (1)", "**/*[1]"));
    assert!(!is_match("foo/bar (1)", "**/*[1]"));
    assert!(!is_match("foo/bar (4)", "**/*[1]"));
    assert!(!is_match("foo/bar (7)", "**/*[1]"));
    assert!(!is_match("foo/bar (42)", "**/*[1]"));
    assert!(is_match("foo/bar - copy [1]", "**/*[1]"));
    assert!(is_match("foo/bar - foo + bar - copy [1]", "**/*[1]"));
}

#[test]
fn should_match_escaped_bracket_literals() {
    assert!(is_match("a [b]", "a \\[b\\]"));
    assert!(is_match("a [b] c", "a [b] c"));
    assert!(is_match("a [b]", "a \\[b\\]*"));
    assert!(is_match("a [bc]", "a \\[bc\\]*"));
    assert!(!is_match("a [b]", "a \\[b\\].*"));
    assert!(is_match("a [b].js", "a \\[b\\].*"));
    assert!(!is_match("foo/bar - 1", "**/*\\[*\\]"));
    assert!(!is_match("foo/bar - copy (1)", "**/*\\[*\\]"));
    assert!(!is_match("foo/bar (1)", "**/*\\[*\\]"));
    assert!(!is_match("foo/bar (4)", "**/*\\[*\\]"));
    assert!(!is_match("foo/bar (7)", "**/*\\[*\\]"));
    assert!(!is_match("foo/bar (42)", "**/*\\[*\\]"));
    assert!(is_match("foo/bar - copy [1]", "**/*\\[*\\]"));
    assert!(is_match("foo/bar - foo + bar - copy [1]", "**/*\\[*\\]"));
    assert!(!is_match("foo/bar - 1", "**/*\\[1\\]"));
    assert!(!is_match("foo/bar - copy (1)", "**/*\\[1\\]"));
    assert!(!is_match("foo/bar (1)", "**/*\\[1\\]"));
    assert!(!is_match("foo/bar (4)", "**/*\\[1\\]"));
    assert!(!is_match("foo/bar (7)", "**/*\\[1\\]"));
    assert!(!is_match("foo/bar (42)", "**/*\\[1\\]"));
    assert!(is_match("foo/bar - copy [1]", "**/*\\[1\\]"));
    assert!(is_match("foo/bar - foo + bar - copy [1]", "**/*\\[1\\]"));
    assert!(!is_match("foo/bar - 1", "*/*\\[*\\]"));
    assert!(!is_match("foo/bar - copy (1)", "*/*\\[*\\]"));
    assert!(!is_match("foo/bar (1)", "*/*\\[*\\]"));
    assert!(!is_match("foo/bar (4)", "*/*\\[*\\]"));
    assert!(!is_match("foo/bar (7)", "*/*\\[*\\]"));
    assert!(!is_match("foo/bar (42)", "*/*\\[*\\]"));
    assert!(is_match("foo/bar - copy [1]", "*/*\\[*\\]"));
    assert!(is_match("foo/bar - foo + bar - copy [1]", "*/*\\[*\\]"));
    assert!(is_match("a [b]", "a \\[b\\]"));
    assert!(is_match("a [b] c", "a [b] c"));
    assert!(is_match("a [b]", "a \\[b\\]*"));
    assert!(is_match("a [bc]", "a \\[bc\\]*"));
    assert!(!is_match("a [b]", "a \\[b\\].*"));
    assert!(is_match("a [b].js", "a \\[b\\].*"));
}

#[test]
fn should_match_literal() {
    assert!(is_match("*", "*"));
    assert!(is_match("*/*", "*/*"));
    assert!(is_match("*/*", "?/?"));
    assert!(is_match("*/*/", "*/*/"));
    assert!(is_match("/*", "/*"));
    assert!(is_match("/*", "/?"));
    assert!(is_match("foo*/bar*", "*/*"));
}

#[test]
fn should_support_stars_following_brackets() {
    assert!(is_match("a", "[a]*"));
    assert!(is_match("aa", "[a]*"));
    assert!(is_match("aaa", "[a]*"));
    assert!(is_match("az", "[a-z]*"));
    assert!(is_match("zzz", "[a-z]*"));
}

#[test]
fn should_support_stars_following_parens() {
    assert!(is_match("a", "(a)*"));
    assert!(is_match("ab", "(a|b)*"));
    assert!(is_match("aa", "(a)*"));
    assert!(is_match("aaab", "(a|b)*"));
    assert!(is_match("aaabbb", "(a|b)*"));
}

#[test]
fn should_not_match_slashes_with_single_stars() {
    assert!(!is_match("a/b", "(a)*"));
    assert!(!is_match("a/b", "[a]*"));
    assert!(!is_match("a/b", "a*"));
    assert!(!is_match("a/b", "(a|b)*"));
}

#[test]
fn should_not_match_dots_with_stars_by_default() {
    assert!(!is_match(".a", "(a)*"));
    assert!(!is_match(".a", "*[a]*"));
    assert!(!is_match(".a", "*[a]"));
    assert!(!is_match(".a", "*a*"));
    assert!(!is_match(".a", "*a"));
    assert!(!is_match(".a", "*(a|b)"));
}

#[test]
fn should_match_literal_2() {
    assert!(is_match("+", "*"));
    assert!(is_match("/+", "/*"));
    assert!(is_match("+/+", "*/*"));
    assert!(is_match("+/+/", "*/*/"));
    assert!(is_match("/+", "/+"));
    assert!(is_match("/+", "/?"));
    assert!(is_match("+/+", "?/?"));
    assert!(is_match("+/+", "+/+"));
    assert!(is_match("foo+/bar+", "*/*"));
}

#[test]
fn should_support_plus_signs_that_follow_brackets_and_not_escape_them() {
    assert!(is_match("a", "[a]+"));
    assert!(is_match("aa", "[a]+"));
    assert!(is_match("aaa", "[a]+"));
    assert!(is_match("az", "[a-z]+"));
    assert!(is_match("zzz", "[a-z]+"));
}

#[test]
fn should_not_escape_plus_signs_that_follow_parens() {
    assert!(is_match("a", "(a)+"));
    assert!(is_match("ab", "(a|b)+"));
    assert!(is_match("aa", "(a)+"));
    assert!(is_match("aaab", "(a|b)+"));
    assert!(is_match("aaabbb", "(a|b)+"));
}

#[test]
fn should_escape_plus_signs_to_match_string_literals() {
    assert!(is_match("a+b/src/glimini.js", "a+b/src/*.js"));
    assert!(is_match("+b/src/glimini.js", "+b/src/*.js"));
    assert!(is_match("coffee+/src/glimini.js", "coffee+/src/*.js"));
    assert!(is_match("coffee+/src/glimini.js", "coffee+/src/*.js"));
    assert!(is_match("coffee+/src/glimini.js", "coffee+/src/*"));
}

#[test]
fn should_not_escape_following_brackets() {
    assert!(is_match("a", "[a]+"));
    assert!(is_match("aa", "[a]+"));
    assert!(is_match("aaa", "[a]+"));
    assert!(is_match("az", "[a-z]+"));
    assert!(is_match("zzz", "[a-z]+"));
}

#[test]
fn should_not_escape_following_parens() {
    assert!(is_match("a", "(a)+"));
    assert!(is_match("ab", "(a|b)+"));
    assert!(is_match("aa", "(a)+"));
    assert!(is_match("aaab", "(a|b)+"));
    assert!(is_match("aaabbb", "(a|b)+"));
}

#[test]
fn should_match_dollar_signs() {
    assert!(!is_match("$", "!($)"));
    assert!(!is_match("$", "!$"));
    assert!(is_match("$$", "!$"));
    assert!(is_match("$$", "!($)"));
    assert!(is_match("$$$", "!($)"));
    assert!(is_match("^", "!($)"));
    assert!(is_match("$", "!($$)"));
    assert!(!is_match("$$", "!($$)"));
    assert!(is_match("$$$", "!($$)"));
    assert!(is_match("^", "!($$)"));
    assert!(!is_match("$", "!($*)"));
    assert!(!is_match("$$", "!($*)"));
    assert!(!is_match("$$$", "!($*)"));
    assert!(is_match("^", "!($*)"));
    assert!(is_match("$", "*"));
    assert!(is_match("$$", "*"));
    assert!(is_match("$$$", "*"));
    assert!(is_match("^", "*"));
    assert!(is_match("$", "$*"));
    assert!(is_match("$$", "$*"));
    assert!(is_match("$$$", "$*"));
    assert!(!is_match("^", "$*"));
    assert!(is_match("$", "*$*"));
    assert!(is_match("$$", "*$*"));
    assert!(is_match("$$$", "*$*"));
    assert!(!is_match("^", "*$*"));
    assert!(is_match("$", "*$"));
    assert!(is_match("$$", "*$"));
    assert!(is_match("$$$", "*$"));
    assert!(!is_match("^", "*$"));
    assert!(!is_match("$", "?$"));
    assert!(is_match("$$", "?$"));
    assert!(!is_match("$$$", "?$"));
    assert!(!is_match("^", "?$"));
}

#[test]
fn should_match_carets() {
    assert!(is_match("^", "^"));
    assert!(is_match("^/foo", "^/*"));
    assert!(is_match("^/foo", "^/*"));
    assert!(is_match("foo^", "*^"));
    assert!(is_match("^foo/foo", "^foo/*"));
    assert!(is_match("foo^/foo", "foo^/*"));
    assert!(!is_match("^", "!(^)"));
    assert!(is_match("^^", "!(^)"));
    assert!(is_match("^^^", "!(^)"));
    assert!(is_match("&", "!(^)"));
    assert!(is_match("^", "!(^^)"));
    assert!(!is_match("^^", "!(^^)"));
    assert!(is_match("^^^", "!(^^)"));
    assert!(is_match("&", "!(^^)"));
    assert!(!is_match("^", "!(^*)"));
    assert!(!is_match("^^", "!(^*)"));
    assert!(!is_match("^^^", "!(^*)"));
    assert!(is_match("&", "!(^*)"));
    assert!(is_match("^", "*"));
    assert!(is_match("^^", "*"));
    assert!(is_match("^^^", "*"));
    assert!(is_match("&", "*"));
    assert!(is_match("^", "^*"));
    assert!(is_match("^^", "^*"));
    assert!(is_match("^^^", "^*"));
    assert!(!is_match("&", "^*"));
    assert!(is_match("^", "*^*"));
    assert!(is_match("^^", "*^*"));
    assert!(is_match("^^^", "*^*"));
    assert!(!is_match("&", "*^*"));
    assert!(is_match("^", "*^"));
    assert!(is_match("^^", "*^"));
    assert!(is_match("^^^", "*^"));
    assert!(!is_match("&", "*^"));
    assert!(!is_match("^", "?^"));
    assert!(is_match("^^", "?^"));
    assert!(!is_match("^^^", "?^"));
    assert!(!is_match("&", "?^"));
}

#[test]
fn should_match_special_characters_in_paths() {
    assert!(is_match("my/folder +1", "*/*"));
    assert!(is_match("my/folder -1", "*/*"));
    assert!(is_match("my/folder *1", "*/*"));
    assert!(is_match("my/folder", "*/*"));
    assert!(is_match("my/folder+foo+bar&baz", "*/*"));
    assert!(is_match("my/folder - $1.00", "*/*"));
    assert!(is_match("my/folder - ^1.00", "*/*"));
    assert!(is_match("my/folder - %1.00", "*/*"));
    assert!(is_match("my/folder +1", "*/!(*%)*"));
    assert!(is_match("my/folder -1", "*/!(*%)*"));
    assert!(is_match("my/folder *1", "*/!(*%)*"));
    assert!(is_match("my/folder", "*/!(*%)*"));
    assert!(is_match("my/folder+foo+bar&baz", "*/!(*%)*"));
    assert!(is_match("my/folder - $1.00", "*/!(*%)*"));
    assert!(is_match("my/folder - ^1.00", "*/!(*%)*"));
    assert!(!is_match("my/folder - %1.00", "*/!(*%)*"));
    assert!(!is_match("my/folder +1", "*/*$*"));
    assert!(!is_match("my/folder -1", "*/*$*"));
    assert!(!is_match("my/folder *1", "*/*$*"));
    assert!(!is_match("my/folder", "*/*$*"));
    assert!(!is_match("my/folder+foo+bar&baz", "*/*$*"));
    assert!(is_match("my/folder - $1.00", "*/*$*"));
    assert!(!is_match("my/folder - ^1.00", "*/*$*"));
    assert!(!is_match("my/folder - %1.00", "*/*$*"));
    assert!(!is_match("my/folder +1", "*/*^*"));
    assert!(!is_match("my/folder -1", "*/*^*"));
    assert!(!is_match("my/folder *1", "*/*^*"));
    assert!(!is_match("my/folder", "*/*^*"));
    assert!(!is_match("my/folder+foo+bar&baz", "*/*^*"));
    assert!(!is_match("my/folder - $1.00", "*/*^*"));
    assert!(is_match("my/folder - ^1.00", "*/*^*"));
    assert!(!is_match("my/folder - %1.00", "*/*^*"));
    assert!(!is_match("my/folder +1", "*/*&*"));
    assert!(!is_match("my/folder -1", "*/*&*"));
    assert!(!is_match("my/folder *1", "*/*&*"));
    assert!(!is_match("my/folder", "*/*&*"));
    assert!(is_match("my/folder+foo+bar&baz", "*/*&*"));
    assert!(!is_match("my/folder - $1.00", "*/*&*"));
    assert!(!is_match("my/folder - ^1.00", "*/*&*"));
    assert!(!is_match("my/folder - %1.00", "*/*&*"));
    assert!(is_match("my/folder +1", "*/*+*"));
    assert!(!is_match("my/folder -1", "*/*+*"));
    assert!(!is_match("my/folder *1", "*/*+*"));
    assert!(!is_match("my/folder", "*/*+*"));
    assert!(is_match("my/folder+foo+bar&baz", "*/*+*"));
    assert!(!is_match("my/folder - $1.00", "*/*+*"));
    assert!(!is_match("my/folder - ^1.00", "*/*+*"));
    assert!(!is_match("my/folder - %1.00", "*/*+*"));
    assert!(!is_match("my/folder +1", "*/*-*"));
    assert!(is_match("my/folder -1", "*/*-*"));
    assert!(!is_match("my/folder *1", "*/*-*"));
    assert!(!is_match("my/folder", "*/*-*"));
    assert!(!is_match("my/folder+foo+bar&baz", "*/*-*"));
    assert!(is_match("my/folder - $1.00", "*/*-*"));
    assert!(is_match("my/folder - ^1.00", "*/*-*"));
    assert!(is_match("my/folder - %1.00", "*/*-*"));
    assert!(!is_match("my/folder +1", "*/*\\**"));
    assert!(!is_match("my/folder -1", "*/*\\**"));
    assert!(is_match("my/folder *1", "*/*\\**"));
    assert!(!is_match("my/folder", "*/*\\**"));
    assert!(!is_match("my/folder+foo+bar&baz", "*/*\\**"));
    assert!(!is_match("my/folder - $1.00", "*/*\\**"));
    assert!(!is_match("my/folder - ^1.00", "*/*\\**"));
    assert!(!is_match("my/folder - %1.00", "*/*\\**"));
}
