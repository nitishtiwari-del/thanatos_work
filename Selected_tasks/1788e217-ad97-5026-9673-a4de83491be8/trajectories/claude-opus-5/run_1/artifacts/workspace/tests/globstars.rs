// SPDX-License-Identifier: MIT
// Copyright (c) 2017-present, Jon Schlinkert.

//! Ported from test/globstars.js of the JavaScript library.

mod support;

use support::*;

#[test]
fn should_match_paths_with_no_slashes_micromatch_15() {
    assert!(is_match("a.js", "**/*.js"));
    assert!(is_match("a.js", "**/a*"));
    assert!(is_match("a.js", "**/a*.js"));
    assert!(is_match("abc", "**/abc"));
}

#[test]
fn should_regard_non_exclusive_double_stars_as_single_stars() {
    assert_eq!(
        match_all(
            &[
                "a",
                "a/",
                "a/a",
                "a/a/",
                "a/a/a",
                "a/a/a/",
                "a/a/a/a",
                "a/a/a/a/",
                "a/a/a/a/a",
                "a/a/a/a/a/",
                "a/a/b",
                "a/a/b/",
                "a/b",
                "a/b/",
                "a/b/c/.d/e/",
                "a/c",
                "a/c/",
                "a/b",
                "a/x/",
                "b",
                "b/",
                "x/y",
                "x/y/",
                "z/z",
                "z/z/"
            ],
            "**a/a/*/"
        ),
        ["a/a/a/", "a/a/b/"]
    );
    assert!(!is_match("aaa/bba/ccc", "aaa/**ccc"));
    assert!(!is_match("aaa/bba/ccc", "aaa/**z"));
    assert!(is_match("aaa/bba/ccc", "aaa/**b**/ccc"));
    assert!(!is_match("a/b/c", "**c"));
    assert!(!is_match("a/b/c", "a/**c"));
    assert!(!is_match("a/b/c", "a/**z"));
    assert!(!is_match("a/b/c/b/c", "a/**b**/c"));
    assert!(!is_match("a/b/c/d/e.js", "a/b/c**/*.js"));
    assert!(is_match("a/b/c/b/c", "a/**/b/**/c"));
    assert!(is_match("a/aba/c", "a/**b**/c"));
    assert!(is_match("a/b/c", "a/**b**/c"));
    assert!(is_match("a/b/c/d.js", "a/b/c**/*.js"));
}

#[test]
fn should_support_globstars_followed_by_braces() {
    assert!(is_match("a/b/c/d/e/z/foo.md", "a/**/c/**{,(/z|/x)}/*.md"));
    assert!(is_match("a/b/c/d/e/z/foo.md", "a/**{,(/x|/z)}/*.md"));
}

#[test]
fn should_support_globstars_followed_by_braces_with_nested_extglobs() {
    assert!(is_match("/x/foo.md", "@(/x|/z)/*.md"));
    assert!(is_match("/z/foo.md", "@(/x|/z)/*.md"));
    assert!(is_match("a/b/c/d/e/z/foo.md", "a/**/c/**@(/z|/x)/*.md"));
    assert!(is_match("a/b/c/d/e/z/foo.md", "a/**@(/x|/z)/*.md"));
}

#[test]
fn should_support_multiple_globstars_in_one_pattern() {
    assert!(!is_match("a/b/c/d/e/z/foo.md", "a/**/j/**/z/*.md"));
    assert!(!is_match("a/b/c/j/e/z/foo.txt", "a/**/j/**/z/*.md"));
    assert!(is_match("a/b/c/d/e/j/n/p/o/z/foo.md", "a/**/j/**/z/*.md"));
    assert!(is_match("a/b/c/d/e/z/foo.md", "a/**/z/*.md"));
    assert!(is_match("a/b/c/j/e/z/foo.md", "a/**/j/**/z/*.md"));
}

#[test]
fn should_match_file_extensions() {
    assert_eq!(
        match_all(&[".md", "a.md", "a/b/c.md", ".txt"], "**/*.md"),
        ["a.md", "a/b/c.md"]
    );
    assert_eq!(
        match_all(&[".md/.md", ".md", "a/.md", "a/b/.md"], "**/.md"),
        [".md", "a/.md", "a/b/.md"]
    );
    assert_eq!(
        match_all(
            &[".md/.md", ".md/foo/.md", ".md", "a/.md", "a/b/.md"],
            ".md/**/.md"
        ),
        [".md/.md", ".md/foo/.md"]
    );
}

#[test]
fn should_respect_trailing_slashes_on_patterns() {
    assert_eq!(
        match_all(
            &[
                "a",
                "a/",
                "a/a",
                "a/a/",
                "a/a/a",
                "a/a/a/",
                "a/a/a/a",
                "a/a/a/a/",
                "a/a/a/a/a",
                "a/a/a/a/a/",
                "a/a/b",
                "a/a/b/",
                "a/b",
                "a/b/",
                "a/b/c/.d/e/",
                "a/c",
                "a/c/",
                "a/b",
                "a/x/",
                "b",
                "b/",
                "x/y",
                "x/y/",
                "z/z",
                "z/z/"
            ],
            "**/*/a/"
        ),
        ["a/a/", "a/a/a/", "a/a/a/a/", "a/a/a/a/a/"]
    );
    assert_eq!(
        match_all(
            &[
                "a",
                "a/",
                "a/a",
                "a/a/",
                "a/a/a",
                "a/a/a/",
                "a/a/a/a",
                "a/a/a/a/",
                "a/a/a/a/a",
                "a/a/a/a/a/",
                "a/a/b",
                "a/a/b/",
                "a/b",
                "a/b/",
                "a/b/c/.d/e/",
                "a/c",
                "a/c/",
                "a/b",
                "a/x/",
                "b",
                "b/",
                "x/y",
                "x/y/",
                "z/z",
                "z/z/"
            ],
            "**/*/a/*/"
        ),
        ["a/a/a/", "a/a/a/a/", "a/a/a/a/a/", "a/a/b/"]
    );
    assert_eq!(
        match_all(
            &[
                "a",
                "a/",
                "a/a",
                "a/a/",
                "a/a/a",
                "a/a/a/",
                "a/a/a/a",
                "a/a/a/a/",
                "a/a/a/a/a",
                "a/a/a/a/a/",
                "a/a/b",
                "a/a/b/",
                "a/b",
                "a/b/",
                "a/b/c/.d/e/",
                "a/c",
                "a/c/",
                "a/b",
                "a/x/",
                "b",
                "b/",
                "x/y",
                "x/y/",
                "z/z",
                "z/z/"
            ],
            "**/*/x/"
        ),
        ["a/x/"]
    );
    assert_eq!(
        match_all(
            &[
                "a",
                "a/",
                "a/a",
                "a/a/",
                "a/a/a",
                "a/a/a/",
                "a/a/a/a",
                "a/a/a/a/",
                "a/a/a/a/a",
                "a/a/a/a/a/",
                "a/a/b",
                "a/a/b/",
                "a/b",
                "a/b/",
                "a/b/c/.d/e/",
                "a/c",
                "a/c/",
                "a/b",
                "a/x/",
                "b",
                "b/",
                "x/y",
                "x/y/",
                "z/z",
                "z/z/"
            ],
            "**/*/*/*/*/"
        ),
        ["a/a/a/a/", "a/a/a/a/a/"]
    );
    assert_eq!(
        match_all(
            &[
                "a",
                "a/",
                "a/a",
                "a/a/",
                "a/a/a",
                "a/a/a/",
                "a/a/a/a",
                "a/a/a/a/",
                "a/a/a/a/a",
                "a/a/a/a/a/",
                "a/a/b",
                "a/a/b/",
                "a/b",
                "a/b/",
                "a/b/c/.d/e/",
                "a/c",
                "a/c/",
                "a/b",
                "a/x/",
                "b",
                "b/",
                "x/y",
                "x/y/",
                "z/z",
                "z/z/"
            ],
            "**/*/*/*/*/*/"
        ),
        ["a/a/a/a/a/"]
    );
    assert_eq!(
        match_all(
            &[
                "a",
                "a/",
                "a/a",
                "a/a/",
                "a/a/a",
                "a/a/a/",
                "a/a/a/a",
                "a/a/a/a/",
                "a/a/a/a/a",
                "a/a/a/a/a/",
                "a/a/b",
                "a/a/b/",
                "a/b",
                "a/b/",
                "a/b/c/.d/e/",
                "a/c",
                "a/c/",
                "a/b",
                "a/x/",
                "b",
                "b/",
                "x/y",
                "x/y/",
                "z/z",
                "z/z/"
            ],
            "*a/a/*/"
        ),
        ["a/a/a/", "a/a/b/"]
    );
    assert_eq!(
        match_all(
            &[
                "a",
                "a/",
                "a/a",
                "a/a/",
                "a/a/a",
                "a/a/a/",
                "a/a/a/a",
                "a/a/a/a/",
                "a/a/a/a/a",
                "a/a/a/a/a/",
                "a/a/b",
                "a/a/b/",
                "a/b",
                "a/b/",
                "a/b/c/.d/e/",
                "a/c",
                "a/c/",
                "a/b",
                "a/x/",
                "b",
                "b/",
                "x/y",
                "x/y/",
                "z/z",
                "z/z/"
            ],
            "**a/a/*/"
        ),
        ["a/a/a/", "a/a/b/"]
    );
    assert_eq!(
        match_all(
            &[
                "a",
                "a/",
                "a/a",
                "a/a/",
                "a/a/a",
                "a/a/a/",
                "a/a/a/a",
                "a/a/a/a/",
                "a/a/a/a/a",
                "a/a/a/a/a/",
                "a/a/b",
                "a/a/b/",
                "a/b",
                "a/b/",
                "a/b/c/.d/e/",
                "a/c",
                "a/c/",
                "a/b",
                "a/x/",
                "b",
                "b/",
                "x/y",
                "x/y/",
                "z/z",
                "z/z/"
            ],
            "**/a/*/*/"
        ),
        ["a/a/a/", "a/a/a/a/", "a/a/a/a/a/", "a/a/b/"]
    );
    assert_eq!(
        match_all(
            &[
                "a",
                "a/",
                "a/a",
                "a/a/",
                "a/a/a",
                "a/a/a/",
                "a/a/a/a",
                "a/a/a/a/",
                "a/a/a/a/a",
                "a/a/a/a/a/",
                "a/a/b",
                "a/a/b/",
                "a/b",
                "a/b/",
                "a/b/c/.d/e/",
                "a/c",
                "a/c/",
                "a/b",
                "a/x/",
                "b",
                "b/",
                "x/y",
                "x/y/",
                "z/z",
                "z/z/"
            ],
            "**/a/*/*/*/"
        ),
        ["a/a/a/a/", "a/a/a/a/a/"]
    );
    assert_eq!(
        match_all(
            &[
                "a",
                "a/",
                "a/a",
                "a/a/",
                "a/a/a",
                "a/a/a/",
                "a/a/a/a",
                "a/a/a/a/",
                "a/a/a/a/a",
                "a/a/a/a/a/",
                "a/a/b",
                "a/a/b/",
                "a/b",
                "a/b/",
                "a/b/c/.d/e/",
                "a/c",
                "a/c/",
                "a/b",
                "a/x/",
                "b",
                "b/",
                "x/y",
                "x/y/",
                "z/z",
                "z/z/"
            ],
            "**/a/*/*/*/*/"
        ),
        ["a/a/a/a/a/"]
    );
    assert_eq!(
        match_all(
            &[
                "a",
                "a/",
                "a/a",
                "a/a/",
                "a/a/a",
                "a/a/a/",
                "a/a/a/a",
                "a/a/a/a/",
                "a/a/a/a/a",
                "a/a/a/a/a/",
                "a/a/b",
                "a/a/b/",
                "a/b",
                "a/b/",
                "a/b/c/.d/e/",
                "a/c",
                "a/c/",
                "a/b",
                "a/x/",
                "b",
                "b/",
                "x/y",
                "x/y/",
                "z/z",
                "z/z/"
            ],
            "**/a/*/a/"
        ),
        ["a/a/a/", "a/a/a/a/", "a/a/a/a/a/"]
    );
    assert_eq!(
        match_all(
            &[
                "a",
                "a/",
                "a/a",
                "a/a/",
                "a/a/a",
                "a/a/a/",
                "a/a/a/a",
                "a/a/a/a/",
                "a/a/a/a/a",
                "a/a/a/a/a/",
                "a/a/b",
                "a/a/b/",
                "a/b",
                "a/b/",
                "a/b/c/.d/e/",
                "a/c",
                "a/c/",
                "a/b",
                "a/x/",
                "b",
                "b/",
                "x/y",
                "x/y/",
                "z/z",
                "z/z/"
            ],
            "**/a/*/b/"
        ),
        ["a/a/b/"]
    );
}

#[test]
fn should_match_literal_globstars_when_stars_are_escaped() {
    assert_eq!(
        match_all(&[".md", "**a.md", "**.md", ".md", "**"], "\\*\\**.md"),
        ["**a.md", "**.md"]
    );
    assert_eq!(
        match_all(&[".md", "**a.md", "**.md", ".md", "**"], "\\*\\*.md"),
        ["**.md"]
    );
}

#[test]
fn single_dots() {
    assert!(!is_match(".a/a", "**"));
    assert!(!is_match("a/.a", "**"));
    assert!(!is_match(".a/a", "**/"));
    assert!(!is_match("a/.a", "**/"));
    assert!(!is_match(".a/a", "**/**"));
    assert!(!is_match("a/.a", "**/**"));
    assert!(!is_match(".a/a", "**/**/*"));
    assert!(!is_match("a/.a", "**/**/*"));
    assert!(!is_match(".a/a", "**/**/x"));
    assert!(!is_match("a/.a", "**/**/x"));
    assert!(!is_match(".a/a", "**/x"));
    assert!(!is_match("a/.a", "**/x"));
    assert!(!is_match(".a/a", "**/x/*"));
    assert!(!is_match("a/.a", "**/x/*"));
    assert!(!is_match(".a/a", "**/x/**"));
    assert!(!is_match("a/.a", "**/x/**"));
    assert!(!is_match(".a/a", "**/x/*/*"));
    assert!(!is_match("a/.a", "**/x/*/*"));
    assert!(!is_match(".a/a", "*/x/**"));
    assert!(!is_match("a/.a", "*/x/**"));
    assert!(!is_match(".a/a", "a/**"));
    assert!(!is_match("a/.a", "a/**"));
    assert!(!is_match(".a/a", "a/**/*"));
    assert!(!is_match("a/.a", "a/**/*"));
    assert!(!is_match(".a/a", "a/**/**/*"));
    assert!(!is_match("a/.a", "a/**/**/*"));
    assert!(!is_match(".a/a", "b/**"));
    assert!(!is_match("a/.a", "b/**"));
}

#[test]
fn double_dots() {
    assert!(!is_match("a/../a", "**"));
    assert!(!is_match("ab/../ac", "**"));
    assert!(!is_match("../a", "**"));
    assert!(!is_match("../../b", "**"));
    assert!(!is_match("../c", "**"));
    assert!(!is_match("../c/d", "**"));
    assert!(!is_match("a/../a", "**/"));
    assert!(!is_match("ab/../ac", "**/"));
    assert!(!is_match("../a", "**/"));
    assert!(!is_match("../../b", "**/"));
    assert!(!is_match("../c", "**/"));
    assert!(!is_match("../c/d", "**/"));
    assert!(!is_match("a/../a", "**/**"));
    assert!(!is_match("ab/../ac", "**/**"));
    assert!(!is_match("../a", "**/**"));
    assert!(!is_match("../../b", "**/**"));
    assert!(!is_match("../c", "**/**"));
    assert!(!is_match("../c/d", "**/**"));
    assert!(!is_match("a/../a", "**/**/*"));
    assert!(!is_match("ab/../ac", "**/**/*"));
    assert!(!is_match("../a", "**/**/*"));
    assert!(!is_match("../../b", "**/**/*"));
    assert!(!is_match("../c", "**/**/*"));
    assert!(!is_match("../c/d", "**/**/*"));
    assert!(!is_match("a/../a", "**/**/x"));
    assert!(!is_match("ab/../ac", "**/**/x"));
    assert!(!is_match("../a", "**/**/x"));
    assert!(!is_match("../../b", "**/**/x"));
    assert!(!is_match("../c", "**/**/x"));
    assert!(!is_match("../c/d", "**/**/x"));
    assert!(!is_match("a/../a", "**/x"));
    assert!(!is_match("ab/../ac", "**/x"));
    assert!(!is_match("../a", "**/x"));
    assert!(!is_match("../../b", "**/x"));
    assert!(!is_match("../c", "**/x"));
    assert!(!is_match("../c/d", "**/x"));
    assert!(!is_match("a/../a", "**/x/*"));
    assert!(!is_match("ab/../ac", "**/x/*"));
    assert!(!is_match("../a", "**/x/*"));
    assert!(!is_match("../../b", "**/x/*"));
    assert!(!is_match("../c", "**/x/*"));
    assert!(!is_match("../c/d", "**/x/*"));
    assert!(!is_match("a/../a", "**/x/**"));
    assert!(!is_match("ab/../ac", "**/x/**"));
    assert!(!is_match("../a", "**/x/**"));
    assert!(!is_match("../../b", "**/x/**"));
    assert!(!is_match("../c", "**/x/**"));
    assert!(!is_match("../c/d", "**/x/**"));
    assert!(!is_match("a/../a", "**/x/*/*"));
    assert!(!is_match("ab/../ac", "**/x/*/*"));
    assert!(!is_match("../a", "**/x/*/*"));
    assert!(!is_match("../../b", "**/x/*/*"));
    assert!(!is_match("../c", "**/x/*/*"));
    assert!(!is_match("../c/d", "**/x/*/*"));
    assert!(!is_match("a/../a", "*/x/**"));
    assert!(!is_match("ab/../ac", "*/x/**"));
    assert!(!is_match("../a", "*/x/**"));
    assert!(!is_match("../../b", "*/x/**"));
    assert!(!is_match("../c", "*/x/**"));
    assert!(!is_match("../c/d", "*/x/**"));
    assert!(!is_match("a/../a", "a/**"));
    assert!(!is_match("ab/../ac", "a/**"));
    assert!(!is_match("../a", "a/**"));
    assert!(!is_match("../../b", "a/**"));
    assert!(!is_match("../c", "a/**"));
    assert!(!is_match("../c/d", "a/**"));
    assert!(!is_match("a/../a", "a/**/*"));
    assert!(!is_match("ab/../ac", "a/**/*"));
    assert!(!is_match("../a", "a/**/*"));
    assert!(!is_match("../../b", "a/**/*"));
    assert!(!is_match("../c", "a/**/*"));
    assert!(!is_match("../c/d", "a/**/*"));
    assert!(!is_match("a/../a", "a/**/**/*"));
    assert!(!is_match("ab/../ac", "a/**/**/*"));
    assert!(!is_match("../a", "a/**/**/*"));
    assert!(!is_match("../../b", "a/**/**/*"));
    assert!(!is_match("../c", "a/**/**/*"));
    assert!(!is_match("../c/d", "a/**/**/*"));
    assert!(!is_match("a/../a", "b/**"));
    assert!(!is_match("ab/../ac", "b/**"));
    assert!(!is_match("../a", "b/**"));
    assert!(!is_match("../../b", "b/**"));
    assert!(!is_match("../c", "b/**"));
    assert!(!is_match("../c/d", "b/**"));
}

#[test]
fn should_match() {
    assert!(!is_match("a", "**/"));
    assert!(!is_match("a", "**/a/*"));
    assert!(!is_match("a", "**/a/*/*"));
    assert!(!is_match("a", "*/a/**"));
    assert!(!is_match("a", "a/**/*"));
    assert!(!is_match("a", "a/**/**/*"));
    assert!(!is_match("a/b", "**/"));
    assert!(!is_match("a/b", "**/b/*"));
    assert!(!is_match("a/b", "**/b/*/*"));
    assert!(!is_match("a/b", "b/**"));
    assert!(!is_match("a/b/c", "**/"));
    assert!(!is_match("a/b/c", "**/**/b"));
    assert!(!is_match("a/b/c", "**/b"));
    assert!(!is_match("a/b/c", "**/b/*/*"));
    assert!(!is_match("a/b/c", "b/**"));
    assert!(!is_match("a/b/c/d", "**/"));
    assert!(!is_match("a/b/c/d", "**/d/*"));
    assert!(!is_match("a/b/c/d", "b/**"));
    assert!(is_match("a", "**"));
    assert!(is_match("a", "**/**"));
    assert!(is_match("a", "**/**/*"));
    assert!(is_match("a", "**/**/a"));
    assert!(is_match("a", "**/a"));
    assert!(is_match("a", "**/a/**"));
    assert!(is_match("a", "a/**"));
    assert!(is_match("a/b", "**"));
    assert!(is_match("a/b", "**/**"));
    assert!(is_match("a/b", "**/**/*"));
    assert!(is_match("a/b", "**/**/b"));
    assert!(is_match("a/b", "**/b"));
    assert!(is_match("a/b", "**/b/**"));
    assert!(is_match("a/b", "*/b/**"));
    assert!(is_match("a/b", "a/**"));
    assert!(is_match("a/b", "a/**/*"));
    assert!(is_match("a/b", "a/**/**/*"));
    assert!(is_match("a/b/c", "**"));
    assert!(is_match("a/b/c", "**/**"));
    assert!(is_match("a/b/c", "**/**/*"));
    assert!(is_match("a/b/c", "**/b/*"));
    assert!(is_match("a/b/c", "**/b/**"));
    assert!(is_match("a/b/c", "*/b/**"));
    assert!(is_match("a/b/c", "a/**"));
    assert!(is_match("a/b/c", "a/**/*"));
    assert!(is_match("a/b/c", "a/**/**/*"));
    assert!(is_match("a/b/c/d", "**"));
    assert!(is_match("a/b/c/d", "**/**"));
    assert!(is_match("a/b/c/d", "**/**/*"));
    assert!(is_match("a/b/c/d", "**/**/d"));
    assert!(is_match("a/b/c/d", "**/b/**"));
    assert!(is_match("a/b/c/d", "**/b/*/*"));
    assert!(is_match("a/b/c/d", "**/d"));
    assert!(is_match("a/b/c/d", "*/b/**"));
    assert!(is_match("a/b/c/d", "a/**"));
    assert!(is_match("a/b/c/d", "a/**/*"));
    assert!(is_match("a/b/c/d", "a/**/**/*"));
}

#[test]
fn should_match_nested_directories() {
    assert!(is_match("a/b", "*/*"));
    assert!(is_match("a/b/c/xyz.md", "a/b/c/*.md"));
    assert!(is_match("a/bb.bb/c/xyz.md", "a/*/c/*.md"));
    assert!(is_match("a/bb/c/xyz.md", "a/*/c/*.md"));
    assert!(is_match("a/bbbb/c/xyz.md", "a/*/c/*.md"));
    assert!(is_match("a/b/c", "**/*"));
    assert!(is_match("a/b/c", "**/**"));
    assert!(is_match("a/b/c", "*/**"));
    assert!(is_match("a/b/c/d/e/j/n/p/o/z/c.md", "a/**/j/**/z/*.md"));
    assert!(is_match("a/b/c/d/e/z/c.md", "a/**/z/*.md"));
    assert!(is_match("a/bb.bb/aa/b.b/aa/c/xyz.md", "a/**/c/*.md"));
    assert!(is_match("a/bb.bb/aa/bb/aa/c/xyz.md", "a/**/c/*.md"));
    assert!(!is_match("a/b/c/j/e/z/c.txt", "a/**/j/**/z/*.md"));
    assert!(!is_match("a/b/c/xyz.md", "a/b/**/c{d,e}/**/xyz.md"));
    assert!(!is_match("a/b/d/xyz.md", "a/b/**/c{d,e}/**/xyz.md"));
    assert!(!is_match("a/b", "a/**/"));
    assert!(!is_match("a/b/.js/c.txt", "**/*"));
    assert!(!is_match("a/b/c/d", "a/**/"));
    assert!(!is_match("a/bb", "a/**/"));
    assert!(!is_match("a/cb", "a/**/"));
    assert!(is_match("/a/b", "/**"));
    assert!(is_match("a.b", "**/*"));
    assert!(is_match("a.js", "**/*"));
    assert!(is_match("a.js", "**/*.js"));
    assert!(is_match("a/", "a/**/"));
    assert!(is_match("a/a.js", "**/*.js"));
    assert!(is_match("a/a/b.js", "**/*.js"));
    assert!(is_match("a/b", "a/**/b"));
    assert!(is_match("a/b", "a/**b"));
    assert!(is_match("a/b.md", "**/*.md"));
    assert!(is_match("a/b/c.js", "**/*"));
    assert!(is_match("a/b/c.txt", "**/*"));
    assert!(is_match("a/b/c/d/", "a/**/"));
    assert!(is_match("a/b/c/d/a.js", "**/*"));
    assert!(is_match("a/b/c/z.js", "a/b/**/*.js"));
    assert!(is_match("a/b/z.js", "a/b/**/*.js"));
    assert!(is_match("ab", "**/*"));
    assert!(is_match("ab/c", "**/*"));
    assert!(is_match("ab/c/d", "**/*"));
    assert!(is_match("abc.js", "**/*"));
}

#[test]
fn should_not_match_dotfiles_by_default() {
    assert!(!is_match("a/.b", "a/**/z/*.md"));
    assert!(!is_match("a/b/z/.a", "a/**/z/*.a"));
    assert!(!is_match("a/b/z/.a", "a/*/z/*.a"));
    assert!(!is_match("a/b/z/.a", "b/a"));
    assert!(!is_match("a/foo/z/.b", "a/**/z/*.md"));
}

#[test]
fn should_match_leading_dots_when_defined_in_pattern() {
    assert!(!is_match(".gitignore", "a/**/z/*.md"));
    assert!(!is_match("a/b/z/.dotfile", "a/**/z/*.md"));
    assert!(!is_match("a/b/z/.dotfile.md", "**/c/.*.md"));
    assert!(is_match("a/.b", "a/.*"));
    assert!(is_match("a/b/z/.a", "a/*/z/.a"));
    assert!(is_match("a/b/z/.dotfile.md", "**/.*.md"));
    assert!(is_match("a/b/z/.dotfile.md", "a/**/z/.*.md"));
    assert_eq!(
        match_all(&[".md", "a.md", "a/b/c.md", ".txt"], "**/*.md"),
        ["a.md", "a/b/c.md"]
    );
    assert_eq!(
        match_all(&[".md/.md", ".md", "a/.md", "a/b/.md"], "**/.md"),
        [".md", "a/.md", "a/b/.md"]
    );
    assert_eq!(
        match_all(
            &[".md/.md", ".md/foo/.md", ".md", "a/.md", "a/b/.md"],
            ".md/**/.md"
        ),
        [".md/.md", ".md/foo/.md"]
    );
    assert_eq!(
        match_all(
            &[
                ".gitignore",
                "a/b/z/.dotfile",
                "a/b/z/.dotfile.md",
                "a/b/z/.dotfile.md",
                "a/b/z/.dotfile.md"
            ],
            "a/**/z/.*.md"
        ),
        ["a/b/z/.dotfile.md"]
    );
}

#[test]
fn todo_micromatch_24() {
    assert!(is_match(
        "foo/bar/baz/one/image.png",
        "foo/bar/**/one/**/*.*"
    ));
    assert!(is_match(
        "foo/bar/baz/one/two/image.png",
        "foo/bar/**/one/**/*.*"
    ));
    assert!(is_match(
        "foo/bar/baz/one/two/three/image.png",
        "foo/bar/**/one/**/*.*"
    ));
    assert!(!is_match("a/b/c/d/", "a/b/**/f"));
    assert!(is_match("a", "a/**"));
    assert!(is_match("a", "**"));
    assert!(is_match("a", "a{,/**}"));
    assert!(is_match("a/", "**"));
    assert!(is_match("a/", "a/**"));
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
    assert!(is_match("a/b-c/z.js", "a/b-*/**/z.js"));
    assert!(is_match("a/b-c/d/e/z.js", "a/b-*/**/z.js"));
}

#[test]
fn should_match_globstars() {
    assert!(is_match("a/b/c/d.js", "**/*.js"));
    assert!(is_match("a/b/c.js", "**/*.js"));
    assert!(is_match("a/b.js", "**/*.js"));
    assert!(is_match("a/b/c/d/e/f.js", "a/b/**/*.js"));
    assert!(is_match("a/b/c/d/e.js", "a/b/**/*.js"));
    assert!(is_match("a/b/c/d.js", "a/b/c/**/*.js"));
    assert!(is_match("a/b/c/d.js", "a/b/**/*.js"));
    assert!(is_match("a/b/d.js", "a/b/**/*.js"));
    assert!(!is_match("a/d.js", "a/b/**/*.js"));
    assert!(!is_match("d.js", "a/b/**/*.js"));
}

#[test]
fn should_regard_non_exclusive_double_stars_as_single_stars_2() {
    assert!(!is_match("a/b/c", "**c"));
    assert!(!is_match("a/b/c", "a/**c"));
    assert!(!is_match("a/b/c", "a/**z"));
    assert!(!is_match("a/b/c/b/c", "a/**b**/c"));
    assert!(!is_match("a/b/c/d/e.js", "a/b/c**/*.js"));
    assert!(is_match("a/b/c/b/c", "a/**/b/**/c"));
    assert!(is_match("a/aba/c", "a/**b**/c"));
    assert!(is_match("a/b/c", "a/**b**/c"));
    assert!(is_match("a/b/c/d.js", "a/b/c**/*.js"));
}

#[test]
fn should_support_globstars() {
    assert!(!is_match("a", "a/**/*"));
    assert!(!is_match("a", "a/**/**/*"));
    assert!(!is_match("a", "a/**/**/**/*"));
    assert!(!is_match("a/", "**/a"));
    assert!(!is_match("a/", "a/**/*"));
    assert!(!is_match("a/", "a/**/**/*"));
    assert!(!is_match("a/", "a/**/**/**/*"));
    assert!(!is_match("a/b", "**/a"));
    assert!(!is_match("a/b/c/j/e/z/c.txt", "a/**/j/**/z/*.md"));
    assert!(!is_match("a/bb", "a/**/b"));
    assert!(!is_match("a/c", "**/a"));
    assert!(!is_match("a/b", "**/a"));
    assert!(!is_match("a/x/y", "**/a"));
    assert!(!is_match("a/b/c/d", "**/a"));
    assert!(is_match("a", "**"));
    assert!(is_match("a", "**/a"));
    assert!(is_match("a", "a/**"));
    assert!(is_match("a/", "**"));
    assert!(is_match("a/", "**/a/**"));
    assert!(is_match("a/", "a/**"));
    assert!(is_match("a/", "a/**/**"));
    assert!(is_match("a/a", "**/a"));
    assert!(is_match("a/b", "**"));
    assert!(is_match("a/b", "*/*"));
    assert!(is_match("a/b", "a/**"));
    assert!(is_match("a/b", "a/**/*"));
    assert!(is_match("a/b", "a/**/**/*"));
    assert!(is_match("a/b", "a/**/**/**/*"));
    assert!(is_match("a/b", "a/**/b"));
    assert!(is_match("a/b/c", "**"));
    assert!(is_match("a/b/c", "**/*"));
    assert!(is_match("a/b/c", "**/**"));
    assert!(is_match("a/b/c", "*/**"));
    assert!(is_match("a/b/c", "a/**"));
    assert!(is_match("a/b/c", "a/**/*"));
    assert!(is_match("a/b/c", "a/**/**/*"));
    assert!(is_match("a/b/c", "a/**/**/**/*"));
    assert!(is_match("a/b/c/d", "**"));
    assert!(is_match("a/b/c/d", "a/**"));
    assert!(is_match("a/b/c/d", "a/**/*"));
    assert!(is_match("a/b/c/d", "a/**/**/*"));
    assert!(is_match("a/b/c/d", "a/**/**/**/*"));
    assert!(is_match("a/b/c/d.e", "a/b/**/c/**/*.*"));
    assert!(is_match("a/b/c/d/e/f/g.md", "a/**/f/*.md"));
    assert!(is_match("a/b/c/d/e/f/g/h/i/j/k/l.md", "a/**/f/**/k/*.md"));
    assert!(is_match("a/b/c/def.md", "a/b/c/*.md"));
    assert!(is_match("a/bb.bb/c/ddd.md", "a/*/c/*.md"));
    assert!(is_match("a/bb.bb/cc/d.d/ee/f/ggg.md", "a/**/f/*.md"));
    assert!(is_match("a/bb.bb/cc/dd/ee/f/ggg.md", "a/**/f/*.md"));
    assert!(is_match("a/bb/c/ddd.md", "a/*/c/*.md"));
    assert!(is_match("a/bbbb/c/ddd.md", "a/*/c/*.md"));
}

#[test]
fn should_match_paths_containing_newlines() {
    assert!(is_match("hello\nworld", "**"));
    assert!(is_match("foo/hello\nworld", "**/*"));
    assert!(is_match("foo\nbar/bar", "**/bar"));
    assert!(is_match("foo\nbar/baz\nqux", "**/**"));
    assert!(is_match("hello\rworld", "**"));
    assert!(is_match("foo/hello\r\nworld", "**/*"));
    assert!(is_match("foo\rbar/bar", "**/bar"));
}
