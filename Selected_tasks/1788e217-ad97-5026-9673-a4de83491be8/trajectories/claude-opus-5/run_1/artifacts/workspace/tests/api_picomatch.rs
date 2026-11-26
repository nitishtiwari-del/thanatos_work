// SPDX-License-Identifier: MIT
// Copyright (c) 2017-present, Jon Schlinkert.

//! Ported from test/api.picomatch.js of the JavaScript library.

mod support;

use support::*;

#[test]
fn should_return_true_when_any_of_the_patterns_match() {
    assert!(is_match_any(".", &[".", "foo"]));
    assert!(is_match_any("a", &["a", "foo"]));
    assert!(is_match_any("ab", &["*", "foo", "bar"]));
    assert!(is_match_any("ab", &["*b", "foo", "bar"]));
    assert!(is_match_any("ab", &["./*", "foo", "bar"]));
    assert!(is_match_any("ab", &["a*", "foo", "bar"]));
    assert!(is_match_any("ab", &["ab", "foo"]));
}

#[test]
fn should_return_false_when_none_of_the_patterns_match() {
    assert!(!is_match_any("/ab", &["/a", "foo"]));
    assert!(!is_match_any("/ab", &["?/?", "foo", "bar"]));
    assert!(!is_match_any("/ab", &["a/*", "foo", "bar"]));
    assert!(!is_match_any("a/b/c", &["a/b", "foo"]));
    assert!(!is_match_any("ab", &["*/*", "foo", "bar"]));
    assert!(!is_match_any("ab", &["/a", "foo", "bar"]));
    assert!(!is_match_any("ab", &["a", "foo"]));
    assert!(!is_match_any("ab", &["b", "foo"]));
    assert!(!is_match_any("ab", &["c", "foo", "bar"]));
    assert!(!is_match_any("abcd", &["ab", "foo"]));
    assert!(!is_match_any("abcd", &["bc", "foo"]));
    assert!(!is_match_any("abcd", &["c", "foo"]));
    assert!(!is_match_any("abcd", &["cd", "foo"]));
    assert!(!is_match_any("abcd", &["d", "foo"]));
    assert!(!is_match_any("abcd", &["f", "foo", "bar"]));
    assert!(!is_match_any("ef", &["/*", "foo", "bar"]));
}

#[test]
fn should_match_files_that_contain_the_given_extension() {
    assert!(!is_match(".c.md", "*.md"));
    assert!(!is_match(".c.md", ".c."));
    assert!(!is_match(".c.md", ".md"));
    assert!(!is_match(".md", "*.md"));
    assert!(!is_match(".md", ".m"));
    assert!(!is_match("a/b/c.md", "*.md"));
    assert!(!is_match("a/b/c.md", ".md"));
    assert!(!is_match("a/b/c.md", "a/*.md"));
    assert!(!is_match("a/b/c/c.md", "*.md"));
    assert!(!is_match("a/b/c/c.md", "c.js"));
    assert!(is_match(".c.md", ".*.md"));
    assert!(is_match(".md", ".md"));
    assert!(is_match("a/b/c.js", "a/**/*.*"));
    assert!(is_match("a/b/c.md", "**/*.md"));
    assert!(is_match("a/b/c.md", "a/*/*.md"));
    assert!(is_match("c.md", "*.md"));
}

#[test]
fn should_not_match_dotfiles_when_a_leading_dot_is_not_defined_in_a_path() {
    assert!(!is_match(".a", "(a)*"));
    assert!(!is_match(".a", "*(a|b)"));
    assert!(!is_match(".a", "*.md"));
    assert!(!is_match(".a", "*[a]"));
    assert!(!is_match(".a", "*[a]*"));
    assert!(!is_match(".a", "*a"));
    assert!(!is_match(".a", "*a*"));
    assert!(!is_match(".a.md", "a/b/c/*.md"));
    assert!(!is_match(".ab", "*.*"));
    assert!(!is_match(".abc", ".a"));
    assert!(!is_match(".ba", ".a"));
    assert!(!is_match(".c.md", "*.md"));
    assert!(!is_match(".md", "a/b/c/*.md"));
    assert!(!is_match(".txt", ".md"));
    assert!(!is_match(".verb.txt", "*.md"));
    assert!(!is_match("a/.c.md", "*.md"));
    assert!(!is_match("a/b/d/.md", "a/b/c/*.md"));
    assert!(is_match(".a", ".a"));
    assert!(is_match(".ab", ".*"));
    assert!(is_match(".ab", ".a*"));
    assert!(is_match(".b", ".b*"));
    assert!(is_match(".md", ".md"));
    assert!(is_match("a/.c.md", "a/.c.md"));
    assert!(is_match("a/b/c/.xyz.md", "a/b/c/.*.md"));
    assert!(is_match("a/b/c/d.a.md", "a/b/c/*.md"));
}

#[test]
fn should_match_dotfiles_when_options_dot_is_true() {
    assert!(!is_match_with("a/b/c/.xyz.md", ".*.md", r#"{"dot":true}"#));
    assert!(is_match_with(".c.md", "*.md", r#"{"dot":true}"#));
    assert!(is_match_with(".c.md", ".*", r#"{"dot":true}"#));
    assert!(is_match_with("a/b/c/.xyz.md", "**/*.md", r#"{"dot":true}"#));
    assert!(is_match_with(
        "a/b/c/.xyz.md",
        "**/.*.md",
        r#"{"dot":true}"#
    ));
    assert!(is_match_with(
        "a/b/c/.xyz.md",
        "a/b/c/*.md",
        r#"{"dot":true}"#
    ));
    assert!(is_match_with(
        "a/b/c/.xyz.md",
        "a/b/c/.*.md",
        r#"{"dot":true}"#
    ));
}

#[test]
fn should_escape_plus_signs_to_match_string_literals() {
    assert!(is_match("a+b/src/glimini.js", "a+b/src/*.js"));
    assert!(is_match("+b/src/glimini.js", "+b/src/*.js"));
    assert!(is_match("coffee+/src/glimini.js", "coffee+/src/*.js"));
    assert!(is_match("coffee+/src/glimini.js", "coffee+/src/*"));
}

#[test]
fn should_match_with_non_glob_patterns() {
    assert!(is_match(".", "."));
    assert!(is_match("/a", "/a"));
    assert!(!is_match("/ab", "/a"));
    assert!(is_match("a", "a"));
    assert!(!is_match("ab", "/a"));
    assert!(!is_match("ab", "a"));
    assert!(is_match("ab", "ab"));
    assert!(!is_match("abcd", "cd"));
    assert!(!is_match("abcd", "bc"));
    assert!(!is_match("abcd", "ab"));
}

#[test]
fn should_match_file_names() {
    assert!(is_match("a.b", "a.b"));
    assert!(is_match("a.b", "*.b"));
    assert!(is_match("a.b", "a.*"));
    assert!(is_match("a.b", "*.*"));
    assert!(is_match("a-b.c-d", "a*.c*"));
    assert!(is_match("a-b.c-d", "*b.*d"));
    assert!(is_match("a-b.c-d", "*.*"));
    assert!(is_match("a-b.c-d", "*.*-*"));
    assert!(is_match("a-b.c-d", "*-*.*-*"));
    assert!(is_match("a-b.c-d", "*.c-*"));
    assert!(is_match("a-b.c-d", "*.*-d"));
    assert!(is_match("a-b.c-d", "a-*.*-d"));
    assert!(is_match("a-b.c-d", "*-b.c-*"));
    assert!(is_match("a-b.c-d", "*-b*c-*"));
    assert!(!is_match("a-b.c-d", "*-bc-*"));
}

#[test]
fn should_match_with_common_glob_patterns() {
    assert!(!is_match("/ab", "./*/"));
    assert!(!is_match("/ef", "*"));
    assert!(!is_match("ab", "./*/"));
    assert!(!is_match("ef", "/*"));
    assert!(is_match("/ab", "/*"));
    assert!(is_match("/cd", "/*"));
    assert!(is_match("ab", "*"));
    assert!(is_match("ab", "./*"));
    assert!(is_match("ab", "ab"));
    assert!(is_match("ab/", "./*/"));
}

#[test]
fn should_match_files_with_the_given_extension() {
    assert!(!is_match(".md", "*.md"));
    assert!(is_match(".md", ".md"));
    assert!(!is_match(".c.md", "*.md"));
    assert!(is_match(".c.md", ".*.md"));
    assert!(is_match("c.md", "*.md"));
    assert!(is_match("c.md", "*.md"));
    assert!(!is_match("a/b/c/c.md", "*.md"));
    assert!(!is_match("a/b/c.md", "a/*.md"));
    assert!(is_match("a/b/c.md", "a/*/*.md"));
    assert!(is_match("a/b/c.md", "**/*.md"));
    assert!(is_match("a/b/c.js", "a/**/*.*"));
}

#[test]
fn should_match_wildcards() {
    assert!(!is_match("a/b/c/z.js", "*.js"));
    assert!(!is_match("a/b/z.js", "*.js"));
    assert!(!is_match("a/z.js", "*.js"));
    assert!(is_match("z.js", "*.js"));
    assert!(is_match("z.js", "z*.js"));
    assert!(is_match("a/z.js", "a/z*.js"));
    assert!(is_match("a/z.js", "*/z*.js"));
}

#[test]
fn should_match_globstars() {
    assert!(is_match("a/b/c/z.js", "**/*.js"));
    assert!(is_match("a/b/z.js", "**/*.js"));
    assert!(is_match("a/z.js", "**/*.js"));
    assert!(is_match("a/b/c/d/e/z.js", "a/b/**/*.js"));
    assert!(is_match("a/b/c/d/z.js", "a/b/**/*.js"));
    assert!(is_match("a/b/c/z.js", "a/b/c/**/*.js"));
    assert!(is_match("a/b/c/z.js", "a/b/c**/*.js"));
    assert!(is_match("a/b/c/z.js", "a/b/**/*.js"));
    assert!(is_match("a/b/z.js", "a/b/**/*.js"));
    assert!(!is_match("a/z.js", "a/b/**/*.js"));
    assert!(!is_match("z.js", "a/b/**/*.js"));
    assert!(is_match("z.js", "z*"));
    assert!(is_match("z.js", "**/z*"));
    assert!(is_match("z.js", "**/z*.js"));
    assert!(is_match("z.js", "**/*.js"));
    assert!(is_match("foo", "**/foo"));
}

#[test]
fn issue_23() {
    assert!(!is_match("zzjs", "z*.js"));
    assert!(!is_match("zzjs", "*z.js"));
}

#[test]
fn issue_24_should_match_zero_or_more_directories() {
    assert!(!is_match("a/b/c/d/", "a/b/**/f"));
    assert!(is_match("a", "a/**"));
    assert!(is_match("a", "**"));
    assert!(is_match("a/", "**"));
    assert!(is_match("a/b-c/d/e/z.js", "a/b-*/**/z.js"));
    assert!(is_match("a/b-c/z.js", "a/b-*/**/z.js"));
    assert!(is_match("a/b/c/d", "**"));
    assert!(is_match("a/b/c/d/", "**"));
    assert!(is_match("a/b/c/d/", "**/**"));
    assert!(is_match("a/b/c/d/", "**/b/**"));
    assert!(is_match("a/b/c/d/", "a/b/**"));
    assert!(is_match("a/b/c/d/", "a/b/**/"));
    assert!(is_match("a/b/c/d/", "a/b/**/c/**/"));
    assert!(is_match("a/b/c/d/", "a/b/**/c/**/d/"));
    assert!(is_match("a/b/c/d/e.f", "a/b/**/**/*.*"));
    assert!(is_match("a/b/c/d/e.f", "a/b/**/*.*"));
    assert!(is_match("a/b/c/d/e.f", "a/b/**/c/**/d/*.*"));
    assert!(is_match("a/b/c/d/e.f", "a/b/**/d/**/*.*"));
    assert!(is_match("a/b/c/d/g/e.f", "a/b/**/d/**/*.*"));
    assert!(is_match("a/b/c/d/g/g/e.f", "a/b/**/d/**/*.*"));
}

#[test]
fn should_match_slashes() {
    assert!(!is_match("bar/baz/foo", "*/foo"));
    assert!(!is_match("deep/foo/bar", "**/bar/*"));
    assert!(!is_match("deep/foo/bar/baz/x", "*/bar/**"));
    assert!(!is_match("foo/bar", "foo?bar"));
    assert!(!is_match("foo/bar/baz", "**/bar*"));
    assert!(!is_match("foo/bar/baz", "**/bar**"));
    assert!(!is_match("foo/baz/bar", "foo**bar"));
    assert!(!is_match("foo/baz/bar", "foo*bar"));
    assert!(!is_match("deep/foo/bar/baz", "**/bar/*/"));
    assert!(!is_match_with(
        "deep/foo/bar/baz/",
        "**/bar/*",
        r#"{"strictSlashes":true}"#
    ));
    assert!(is_match("deep/foo/bar/baz/", "**/bar/*"));
    assert!(is_match("deep/foo/bar/baz", "**/bar/*"));
    assert!(is_match("foo", "foo/**"));
    assert!(is_match("deep/foo/bar/baz/", "**/bar/*{,/}"));
    assert!(is_match("a/b/j/c/z/x.md", "a/**/j/**/z/*.md"));
    assert!(is_match("a/j/z/x.md", "a/**/j/**/z/*.md"));
    assert!(is_match("bar/baz/foo", "**/foo"));
    assert!(is_match("deep/foo/bar/", "**/bar/**"));
    assert!(is_match("deep/foo/bar/baz", "**/bar/*"));
    assert!(is_match("deep/foo/bar/baz/", "**/bar/*/"));
    assert!(is_match("deep/foo/bar/baz/", "**/bar/**"));
    assert!(is_match("deep/foo/bar/baz/x", "**/bar/*/*"));
    assert!(is_match("foo/b/a/z/bar", "foo/**/**/bar"));
    assert!(is_match("foo/b/a/z/bar", "foo/**/bar"));
    assert!(is_match("foo/bar", "foo/**/**/bar"));
    assert!(is_match("foo/bar", "foo/**/bar"));
    assert!(is_match("foo/bar", "foo[/]bar"));
    assert!(is_match("foo/bar/baz/x", "*/bar/**"));
    assert!(is_match("foo/baz/bar", "foo/**/**/bar"));
    assert!(is_match("foo/baz/bar", "foo/**/bar"));
    assert!(is_match("foobazbar", "foo**bar"));
    assert!(is_match("XXX/foo", "**/foo"));
    assert!(is_match("foo//baz.md", "foo//baz.md"));
    assert!(is_match("foo//baz.md", "foo//*baz.md"));
    assert!(is_match("foo//baz.md", "foo{/,//}baz.md"));
    assert!(is_match("foo/baz.md", "foo{/,//}baz.md"));
    assert!(!is_match("foo//baz.md", "foo/+baz.md"));
    assert!(!is_match("foo//baz.md", "foo//+baz.md"));
    assert!(!is_match("foo//baz.md", "foo/baz.md"));
    assert!(!is_match("foo/baz.md", "foo//baz.md"));
}

#[test]
fn question_marks_should_not_match_slashes() {
    assert!(!is_match("aaa/bbb", "aaa?bbb"));
}

#[test]
fn should_not_match_dotfiles_when_dot_or_dotfiles_are_not_set() {
    assert!(!is_match(".c.md", "*.md"));
    assert!(!is_match("a/.c.md", "*.md"));
    assert!(is_match("a/.c.md", "a/.c.md"));
    assert!(!is_match(".a", "*.md"));
    assert!(!is_match(".verb.txt", "*.md"));
    assert!(is_match("a/b/c/.xyz.md", "a/b/c/.*.md"));
    assert!(is_match(".md", ".md"));
    assert!(!is_match(".txt", ".md"));
    assert!(is_match(".md", ".md"));
    assert!(is_match(".a", ".a"));
    assert!(is_match(".b", ".b*"));
    assert!(is_match(".ab", ".a*"));
    assert!(is_match(".ab", ".*"));
    assert!(!is_match(".ab", "*.*"));
    assert!(!is_match(".md", "a/b/c/*.md"));
    assert!(!is_match(".a.md", "a/b/c/*.md"));
    assert!(is_match("a/b/c/d.a.md", "a/b/c/*.md"));
    assert!(!is_match("a/b/d/.md", "a/b/c/*.md"));
}

#[test]
fn should_match_dotfiles_when_dot_or_dotfiles_is_set() {
    assert!(is_match_with(".c.md", "*.md", r#"{"dot":true}"#));
    assert!(is_match_with(".c.md", ".*", r#"{"dot":true}"#));
    assert!(is_match_with(
        "a/b/c/.xyz.md",
        "a/b/c/*.md",
        r#"{"dot":true}"#
    ));
    assert!(is_match_with(
        "a/b/c/.xyz.md",
        "a/b/c/.*.md",
        r#"{"dot":true}"#
    ));
}
