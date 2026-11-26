// SPDX-License-Identifier: MIT
// Copyright (c) 2017-present, Jon Schlinkert.

//! Ported from test/dotfiles.js of the JavaScript library.

mod support;

use support::*;

#[test]
fn should_not_match_dotfiles_by_default() {
    assert!(match_all(&[".dotfile"], "*").is_empty());
    assert!(match_all(&[".dotfile"], "**").is_empty());
    assert!(match_all(&["a/b/c/.dotfile.md"], "*.md").is_empty());
    assert_eq!(match_all(&["a/b", "a/.b", ".a/b", ".a/.b"], "**"), ["a/b"]);
    assert!(match_all(&["a/b/c/.dotfile"], "*.*").is_empty());
}

#[test]
fn should_match_dotfiles_when_a_leading_dot_is_defined_in_the_path() {
    assert_eq!(
        match_all(&["a/b/c/.dotfile.md"], "**/.*"),
        ["a/b/c/.dotfile.md"]
    );
    assert_eq!(
        match_all(&["a/b/c/.dotfile.md"], "**/.*.md"),
        ["a/b/c/.dotfile.md"]
    );
}

#[test]
fn should_use_negation_patterns_on_dotfiles() {
    assert_eq!(match_all(&[".a", ".b", "c", "c.md"], "!.*"), ["c", "c.md"]);
    assert_eq!(
        match_all(&[".a", ".b", "c", "c.md"], "!.b"),
        [".a", "c", "c.md"]
    );
}

#[test]
fn should_match_dotfiles_when_there_is_a_leading_dot() {
    assert_eq!(
        match_all_with(&[".dotfile"], "*", r#"{"dot":true}"#),
        [".dotfile"]
    );
    assert_eq!(
        match_all_with(&[".dotfile"], "**", r#"{"dot":true}"#),
        [".dotfile"]
    );
    assert_eq!(
        match_all_with(&["a/b", "a/.b", ".a/b", ".a/.b"], "**", r#"{"dot":true}"#),
        ["a/b", "a/.b", ".a/b", ".a/.b"]
    );
    assert_eq!(
        match_all_with(
            &["a/b", "a/.b", "a/.b", ".a/.b"],
            "a/{.*,**}",
            r#"{"dot":true}"#
        ),
        ["a/b", "a/.b"]
    );
    assert_eq!(
        match_all(&["a/b", "a/.b", "a/.b", ".a/.b"], "{.*,**}"),
        ["a/b"]
    );
    assert_eq!(
        match_all_with(
            &["a/b", "a/.b", "a/.b", ".a/.b"],
            "{.*,**}",
            r#"{"dot":true}"#
        ),
        ["a/b", "a/.b", ".a/.b"]
    );
    assert_eq!(
        match_all_with(&[".dotfile"], ".dotfile", r#"{"dot":true}"#),
        [".dotfile"]
    );
    assert_eq!(
        match_all_with(&[".dotfile.md"], ".*.md", r#"{"dot":true}"#),
        [".dotfile.md"]
    );
}

#[test]
fn should_match_dotfiles_when_there_is_not_a_leading_dot() {
    assert_eq!(
        match_all_with(&[".dotfile"], "*.*", r#"{"dot":true}"#),
        [".dotfile"]
    );
    assert_eq!(
        match_all_with(&[".a", ".b", "c", "c.md"], "*.*", r#"{"dot":true}"#),
        [".a", ".b", "c.md"]
    );
    assert!(match_all_with(&[".dotfile"], "*.md", r#"{"dot":true}"#).is_empty());
    assert!(match_all_with(&[".verb.txt"], "*.md", r#"{"dot":true}"#).is_empty());
    assert!(match_all_with(&["a/b/c/.dotfile"], "*.md", r#"{"dot":true}"#).is_empty());
    assert!(match_all_with(&["a/b/c/.dotfile.md"], "*.md", r#"{"dot":true}"#).is_empty());
    assert_eq!(
        match_all_with(&["a/b/c/.verb.md"], "**/*.md", r#"{"dot":true}"#),
        ["a/b/c/.verb.md"]
    );
    assert_eq!(
        match_all_with(&["foo.md"], "*.md", r#"{"dot":true}"#),
        ["foo.md"]
    );
}

#[test]
fn should_use_negation_patterns_on_dotfiles_2() {
    assert_eq!(match_all(&[".a", ".b", "c", "c.md"], "!.*"), ["c", "c.md"]);
    assert_eq!(
        match_all(&[".a", ".b", "c", "c.md"], "!(.*)"),
        ["c", "c.md"]
    );
    assert_eq!(
        match_all(&[".a", ".b", "c", "c.md"], "!(.*)*"),
        ["c", "c.md"]
    );
    assert_eq!(
        match_all(&[".a", ".b", "c", "c.md"], "!*.*"),
        [".a", ".b", "c"]
    );
}

#[test]
fn should_match_dotfiles_when_options_dot_is_true() {
    assert_eq!(
        match_all_with(&[".dotfile"], "*.*", r#"{"dot":true}"#),
        [".dotfile"]
    );
    assert!(match_all_with(&[".dotfile"], "*.md", r#"{"dot":true}"#).is_empty());
    assert_eq!(
        match_all_with(&[".dotfile"], ".dotfile", r#"{"dot":true}"#),
        [".dotfile"]
    );
    assert_eq!(
        match_all_with(&[".dotfile.md"], ".*.md", r#"{"dot":true}"#),
        [".dotfile.md"]
    );
    assert!(match_all_with(&[".verb.txt"], "*.md", r#"{"dot":true}"#).is_empty());
    assert!(match_all_with(&[".verb.txt"], "*.md", r#"{"dot":true}"#).is_empty());
    assert!(match_all_with(&["a/b/c/.dotfile"], "*.md", r#"{"dot":true}"#).is_empty());
    assert_eq!(
        match_all_with(&["a/b/c/.dotfile.md"], "**/*.md", r#"{"dot":true}"#),
        ["a/b/c/.dotfile.md"]
    );
    assert_eq!(
        match_all_with(&["a/b/c/.dotfile.md"], "**/.*", r#"{"dot":false}"#),
        ["a/b/c/.dotfile.md"]
    );
    assert_eq!(
        match_all_with(&["a/b/c/.dotfile.md"], "**/.*.md", r#"{"dot":false}"#),
        ["a/b/c/.dotfile.md"]
    );
    assert!(match_all_with(&["a/b/c/.dotfile.md"], "*.md", r#"{"dot":false}"#).is_empty());
    assert!(match_all_with(&["a/b/c/.dotfile.md"], "*.md", r#"{"dot":true}"#).is_empty());
    assert_eq!(
        match_all_with(&["a/b/c/.verb.md"], "**/*.md", r#"{"dot":true}"#),
        ["a/b/c/.verb.md"]
    );
    assert_eq!(
        match_all_with(&["d.md"], "*.md", r#"{"dot":true}"#),
        ["d.md"]
    );
    assert_eq!(
        match_all_with(
            &["a/./b", "a/../b", "a/c/b", "a/.d/b"],
            "a/*/b",
            r#"{"dot":true}"#
        ),
        ["a/c/b", "a/.d/b"]
    );
    assert_eq!(
        match_all(&["a/./b", "a/../b", "a/c/b", "a/.d/b"], "a/.*/b"),
        ["a/.d/b"]
    );
    assert_eq!(
        match_all_with(
            &["a/./b", "a/../b", "a/c/b", "a/.d/b"],
            "a/.*/b",
            r#"{"dot":true}"#
        ),
        ["a/.d/b"]
    );
}

#[test]
fn should_match_dotfiles_when_options_dot_is_true_2() {
    assert!(is_match_with(".dot", "**/*dot", r#"{"dot":true}"#));
    assert!(is_match_with(".dot", "*dot", r#"{"dot":true}"#));
    assert!(is_match_with(".dot", "?dot", r#"{"dot":true}"#));
    assert!(is_match_with(".dotfile.js", ".*.js", r#"{"dot":true}"#));
    assert!(is_match_with("/a/b/.dot", "/**/*dot", r#"{"dot":true}"#));
    assert!(is_match_with("/a/b/.dot", "**/*dot", r#"{"dot":true}"#));
    assert!(is_match_with("/a/b/.dot", "**/.[d]ot", r#"{"dot":true}"#));
    assert!(is_match_with("/a/b/.dot", "**/?dot", r#"{"dot":true}"#));
    assert!(is_match_with("/a/b/.dot", "/**/.[d]ot", r#"{"dot":true}"#));
    assert!(is_match_with("/a/b/.dot", "/**/?dot", r#"{"dot":true}"#));
    assert!(is_match_with("a/b/.dot", "**/*dot", r#"{"dot":true}"#));
    assert!(is_match_with("a/b/.dot", "**/.[d]ot", r#"{"dot":true}"#));
    assert!(is_match_with("a/b/.dot", "**/?dot", r#"{"dot":true}"#));
}

#[test]
fn should_not_match_dotfiles_when_options_dot_is_false() {
    assert!(!is_match_with("a/b/.dot", "**/*dot", r#"{"dot":false}"#));
    assert!(!is_match_with("a/b/.dot", "**/?dot", r#"{"dot":false}"#));
}

#[test]
fn should_not_match_dotfiles_when_dot_is_not_defined_and_a_dot_is_not_in() {
    assert!(!is_match("a/b/.dot", "**/*dot"));
    assert!(!is_match("a/b/.dot", "**/?dot"));
}

#[test]
fn micromatch_issue_63_dots() {
    assert!(!is_match("/aaa/.git/foo", "/aaa/**/*"));
    assert!(!is_match("/aaa/bbb/.git", "/aaa/bbb/*"));
    assert!(!is_match("/aaa/bbb/.git", "/aaa/bbb/**"));
    assert!(!is_match("/aaa/bbb/ccc/.git", "/aaa/bbb/**"));
    assert!(!is_match("aaa/bbb/.git", "aaa/bbb/**"));
    assert!(is_match("/aaa/bbb/", "/aaa/bbb/**"));
    assert!(is_match("/aaa/bbb/foo", "/aaa/bbb/**"));
    assert!(is_match_with(
        "/aaa/.git/foo",
        "/aaa/**/*",
        r#"{"dot":true}"#
    ));
    assert!(is_match_with(
        "/aaa/bbb/.git",
        "/aaa/bbb/*",
        r#"{"dot":true}"#
    ));
    assert!(is_match_with(
        "/aaa/bbb/.git",
        "/aaa/bbb/**",
        r#"{"dot":true}"#
    ));
    assert!(is_match_with(
        "/aaa/bbb/ccc/.git",
        "/aaa/bbb/**",
        r#"{"dot":true}"#
    ));
    assert!(is_match_with(
        "aaa/bbb/.git",
        "aaa/bbb/**",
        r#"{"dot":true}"#
    ));
}

#[test]
fn should_not_match_dotfiles_with_single_stars_by_default() {
    assert!(is_match("foo", "*"));
    assert!(is_match("foo/bar", "*/*"));
    assert!(!is_match(".foo", "*"));
    assert!(!is_match(".foo/bar", "*/*"));
    assert!(!is_match(".foo/.bar", "*/*"));
    assert!(!is_match("foo/.bar", "*/*"));
    assert!(!is_match("foo/.bar/baz", "*/*/*"));
}

#[test]
fn should_work_with_dots_in_the_path() {
    assert!(is_match("../test.js", "../*.js"));
    assert!(is_match_with("../.test.js", "../*.js", r#"{"dot":true}"#));
    assert!(!is_match("../.test.js", "../*.js"));
}

#[test]
fn should_not_match_dotfiles_with_globstar_by_default() {
    assert!(!is_match(".foo", "**/**"));
    assert!(!is_match(".foo", "**"));
    assert!(!is_match(".foo", "**/*"));
    assert!(!is_match("bar/.foo", "**/*"));
    assert!(!is_match(".bar", "**/*"));
    assert!(!is_match("foo/.bar", "**/*"));
    assert!(!is_match("foo/.bar", "**/*a*"));
}

#[test]
fn should_match_dotfiles_when_a_leading_dot_is_in_the_pattern() {
    assert!(!is_match("foo", "**/.*a*"));
    assert!(is_match(".bar", "**/.*a*"));
    assert!(is_match("foo/.bar", "**/.*a*"));
    assert!(is_match(".foo", "**/.*"));
    assert!(!is_match("foo", ".*a*"));
    assert!(is_match(".bar", ".*a*"));
    assert!(!is_match("bar", ".*a*"));
    assert!(!is_match("foo", ".b*"));
    assert!(is_match(".bar", ".b*"));
    assert!(!is_match("bar", ".b*"));
    assert!(!is_match("foo", ".*r"));
    assert!(is_match(".bar", ".*r"));
    assert!(!is_match("bar", ".*r"));
}

#[test]
fn should_not_match_a_dot_when_the_dot_is_not_explicitly_defined() {
    assert!(!is_match(".dot", "**/*dot"));
    assert!(!is_match(".dot", "**/?dot"));
    assert!(!is_match(".dot", "*/*dot"));
    assert!(!is_match(".dot", "*/?dot"));
    assert!(!is_match(".dot", "*dot"));
    assert!(!is_match(".dot", "/*dot"));
    assert!(!is_match(".dot", "/?dot"));
    assert!(!is_match("/.dot", "**/*dot"));
    assert!(!is_match("/.dot", "**/?dot"));
    assert!(!is_match("/.dot", "*/*dot"));
    assert!(!is_match("/.dot", "*/?dot"));
    assert!(!is_match("/.dot", "/*dot"));
    assert!(!is_match("/.dot", "/?dot"));
    assert!(!is_match("abc/.dot", "*/*dot"));
    assert!(!is_match("abc/.dot", "*/?dot"));
    assert!(!is_match("abc/.dot", "abc/*dot"));
    assert!(!is_match("abc/abc/.dot", "**/*dot"));
    assert!(!is_match("abc/abc/.dot", "**/?dot"));
}

#[test]
fn should_not_match_leading_dots_with_question_marks() {
    assert!(!is_match(".dot", "?dot"));
    assert!(!is_match("/.dot", "/?dot"));
    assert!(!is_match("abc/.dot", "abc/?dot"));
}

#[test]
fn should_match_double_dots_when_defined_in_pattern() {
    assert!(!is_match("../../b", "**/../*"));
    assert!(!is_match("../../b", "*/../*"));
    assert!(!is_match("../../b", "../*"));
    assert!(!is_match("../abc", "*/../*"));
    assert!(!is_match("../abc", "*/../*"));
    assert!(!is_match("../c/d", "**/../*"));
    assert!(!is_match("../c/d", "*/../*"));
    assert!(!is_match("../c/d", "../*"));
    assert!(!is_match("abc", "**/../*"));
    assert!(!is_match("abc", "*/../*"));
    assert!(!is_match("abc", "../*"));
    assert!(!is_match("abc/../abc", "../*"));
    assert!(!is_match("abc/../abc", "../*"));
    assert!(!is_match("abc/../", "**/../*"));
    assert!(is_match("..", ".."));
    assert!(is_match("../b", "../*"));
    assert!(is_match("../../b", "../../*"));
    assert!(is_match("../../..", "../../.."));
    assert!(is_match("../abc", "**/../*"));
    assert!(is_match("../abc", "../*"));
    assert!(is_match("abc/../abc", "**/../*"));
    assert!(is_match("abc/../abc", "*/../*"));
    assert!(is_match("abc/../abc", "**/../*"));
    assert!(is_match("abc/../abc", "*/../*"));
}

#[test]
fn should_not_match_double_dots_when_not_defined_in_pattern() {
    assert!(!is_match("../abc", "**/*"));
    assert!(!is_match("../abc", "**/**/**"));
    assert!(!is_match("../abc", "**/**/abc"));
    assert!(!is_match("../abc", "**/**/abc/**"));
    assert!(!is_match("../abc", "**/*/*"));
    assert!(!is_match("../abc", "**/abc/**"));
    assert!(!is_match("../abc", "*/*"));
    assert!(!is_match("../abc", "*/abc/**"));
    assert!(!is_match("abc/../abc", "**/*"));
    assert!(!is_match("abc/../abc", "**/*/*"));
    assert!(!is_match("abc/../abc", "**/*/abc"));
    assert!(!is_match("abc/../abc", "*/**/*"));
    assert!(!is_match("abc/../abc", "*/*/*"));
    assert!(!is_match("abc/../abc", "abc/**/*"));
    assert!(!is_match("abc/../abc", "**/**/*"));
    assert!(!is_match("abc/../abc", "**/*/*"));
    assert!(!is_match("abc/../abc", "*/**/*"));
    assert!(!is_match("abc/../abc", "*/*/*"));
    assert!(!is_match_with("../abc", "**/**/**", r#"{"dot":true}"#));
    assert!(!is_match_with("../abc", "**/**/abc", r#"{"dot":true}"#));
    assert!(!is_match_with("../abc", "**/**/abc/**", r#"{"dot":true}"#));
    assert!(!is_match_with("../abc", "**/abc/**", r#"{"dot":true}"#));
    assert!(!is_match_with("../abc", "*/abc/**", r#"{"dot":true}"#));
    assert!(!is_match_with("../abc", "**/*/*", r#"{"dot":true}"#));
    assert!(!is_match_with("../abc", "*/*", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/../abc", "**/*/*", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/../abc", "*/*/*", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/../abc", "**/*/*", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/../abc", "*/*/*", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/..", "**/*", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/..", "*/*", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/abc/..", "*/**/*", r#"{"dot":true}"#));
    assert!(!is_match("abc/../abc", "abc/**/*"));
    assert!(!is_match_with("abc/../abc", "abc/**/*", r#"{"dot":true}"#));
    assert!(!is_match_with(
        "abc/../abc",
        "abc/**/*/*",
        r#"{"dot":true}"#
    ));
    assert!(!is_match_with("abc/../abc", "abc/*/*/*", r#"{"dot":true}"#));
    assert!(!is_match_with(
        "abc/../abc",
        "abc/**/*/*",
        r#"{"dot":true}"#
    ));
    assert!(!is_match_with("abc/../abc", "abc/*/*/*", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/..", "abc/**/*", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/..", "abc/*/*", r#"{"dot":true}"#));
    assert!(!is_match_with(
        "abc/abc/..",
        "abc/*/**/*",
        r#"{"dot":true}"#
    ));
    assert!(!is_match_with("../abc", "**/*/*", r#"{"dot":true}"#));
    assert!(!is_match_with("../abc", "*/*", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/../abc", "**/*/*", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/../abc", "*/*/*", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/../abc", "**/*/*", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/../abc", "*/*/*", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/..", "**/*", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/..", "*/*", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/abc/..", "*/**/*", r#"{"dot":true}"#));
    assert!(!is_match_with(
        "abc/../abc",
        "abc/**/*",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc",
        "abc/**/*/*",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc",
        "abc/**/*/*",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc",
        "abc/*/*/*",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc",
        "abc/**/*/*",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc",
        "abc/*/*/*",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/..",
        "abc/**/*",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/..",
        "abc/*/*",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/abc/..",
        "abc/*/**/*",
        r#"{"strictSlashes":true}"#
    ));
}

#[test]
fn should_not_match_single_exclusive_dots_when_not_defined_in_pattern() {
    assert!(!is_match(".", "**"));
    assert!(!is_match("abc/./abc", "**"));
    assert!(!is_match("abc/abc/.", "**"));
    assert!(!is_match("abc/abc/./abc", "**"));
    assert!(!is_match_with(".", "**", r#"{"dot":true}"#));
    assert!(!is_match_with("..", "**", r#"{"dot":true}"#));
    assert!(!is_match_with("../", "**", r#"{"dot":true}"#));
    assert!(!is_match_with("/../", "**", r#"{"dot":true}"#));
    assert!(!is_match_with("/..", "**", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/./abc", "**", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/abc/.", "**", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/abc/./abc", "**", r#"{"dot":true}"#));
}

#[test]
fn should_match_leading_dots_in_root_path_when_glob_is_prefixed_with() {
    assert!(!is_match(".abc/.abc", "**/.abc/**"));
    assert!(is_match(".abc", "**/.abc/**"));
    assert!(is_match(".abc/", "**/.abc/**"));
    assert!(is_match(".abc/abc", "**/.abc/**"));
    assert!(is_match(".abc/abc/b", "**/.abc/**"));
    assert!(is_match("abc/.abc/b", "**/.abc/**"));
    assert!(is_match("abc/abc/.abc", "**/.abc"));
    assert!(is_match("abc/abc/.abc", "**/.abc/**"));
    assert!(is_match("abc/abc/.abc/", "**/.abc/**"));
    assert!(is_match("abc/abc/.abc/abc", "**/.abc/**"));
    assert!(is_match("abc/abc/.abc/c/d", "**/.abc/**"));
    assert!(is_match("abc/abc/.abc/c/d/e", "**/.abc/**"));
}

#[test]
fn should_match_a_dot_when_the_dot_is_explicitly_defined() {
    assert!(is_match("/.dot", "**/.dot*"));
    assert!(is_match("aaa/bbb/.dot", "**/.dot*"));
    assert!(is_match("aaa/.dot", "*/.dot*"));
    assert!(is_match(".aaa.bbb", ".*.*"));
    assert!(is_match(".aaa.bbb", ".*.*"));
    assert!(!is_match_with(
        ".aaa.bbb/",
        ".*.*",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match(".aaa.bbb", ".*.*/"));
    assert!(is_match(".aaa.bbb/", ".*.*/"));
    assert!(is_match(".aaa.bbb/", ".*.*{,/}"));
    assert!(is_match(".aaa.bbb", ".*.bbb"));
    assert!(is_match(".dotfile.js", ".*.js"));
    assert!(is_match(".dot", ".*ot"));
    assert!(is_match(".dot.bbb.ccc", ".*ot.*.*"));
    assert!(is_match(".dot", ".d?t"));
    assert!(is_match(".dot", ".dot*"));
    assert!(is_match("/.dot", "/.dot*"));
}

#[test]
fn should_match_dots_defined_in_brackets() {
    assert!(is_match("/.dot", "**/.[d]ot"));
    assert!(is_match("aaa/.dot", "**/.[d]ot"));
    assert!(is_match("aaa/bbb/.dot", "**/.[d]ot"));
    assert!(is_match("aaa/.dot", "*/.[d]ot"));
    assert!(is_match(".dot", ".[d]ot"));
    assert!(is_match(".dot", ".[d]ot"));
    assert!(is_match("/.dot", "/.[d]ot"));
}
