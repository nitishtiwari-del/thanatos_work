// SPDX-License-Identifier: MIT
// Copyright (c) 2017-present, Jon Schlinkert.

//! Ported from test/negation.js of the JavaScript library.

mod support;

use support::*;

#[test]
fn should_patterns_with_a_leading_as_negated_inverted_globs() {
    assert!(!is_match("abc", "!*"));
    assert!(!is_match("abc", "!abc"));
    assert!(!is_match("bar.md", "*!.md"));
    assert!(!is_match("bar.md", "foo!.md"));
    assert!(!is_match("foo!.md", "\\!*!*.md"));
    assert!(!is_match("foo!bar.md", "\\!*!*.md"));
    assert!(is_match("!foo!.md", "*!*.md"));
    assert!(is_match("!foo!.md", "\\!*!*.md"));
    assert!(is_match("abc", "!*foo"));
    assert!(is_match("abc", "!foo*"));
    assert!(is_match("abc", "!xyz"));
    assert!(is_match("ba!r.js", "*!*.*"));
    assert!(is_match("bar.md", "*.md"));
    assert!(is_match("foo!.md", "*!*.*"));
    assert!(is_match("foo!.md", "*!*.md"));
    assert!(is_match("foo!.md", "*!.md"));
    assert!(is_match("foo!.md", "*.md"));
    assert!(is_match("foo!.md", "foo!.md"));
    assert!(is_match("foo!bar.md", "*!*.md"));
    assert!(is_match("foobar.md", "*b*.md"));
}

#[test]
fn should_treat_non_leading_as_literal_characters() {
    assert!(!is_match("a", "a!!b"));
    assert!(!is_match("aa", "a!!b"));
    assert!(!is_match("a/b", "a!!b"));
    assert!(!is_match("a!b", "a!!b"));
    assert!(is_match("a!!b", "a!!b"));
    assert!(!is_match("a/!!/b", "a!!b"));
}

#[test]
fn should_support_negation_in_globs_that_have_no_other_special_characters() {
    assert!(!is_match("a/b", "!a/b"));
    assert!(is_match("a", "!a/b"));
    assert!(is_match("a.b", "!a/b"));
    assert!(is_match("a/a", "!a/b"));
    assert!(is_match("a/c", "!a/b"));
    assert!(is_match("b/a", "!a/b"));
    assert!(is_match("b/b", "!a/b"));
    assert!(is_match("b/c", "!a/b"));
}

#[test]
fn should_support_multiple_leading_to_toggle_negation() {
    assert!(!is_match("abc", "!abc"));
    assert!(is_match("abc", "!!abc"));
    assert!(!is_match("abc", "!!!abc"));
    assert!(is_match("abc", "!!!!abc"));
    assert!(!is_match("abc", "!!!!!abc"));
    assert!(is_match("abc", "!!!!!!abc"));
    assert!(!is_match("abc", "!!!!!!!abc"));
    assert!(is_match("abc", "!!!!!!!!abc"));
}

#[test]
fn should_support_negation_extglobs_after_leading() {
    assert!(!is_match("abc", "!(abc)"));
    assert!(is_match("abc", "!!(abc)"));
    assert!(!is_match("abc", "!!!(abc)"));
    assert!(is_match("abc", "!!!!(abc)"));
    assert!(!is_match("abc", "!!!!!(abc)"));
    assert!(is_match("abc", "!!!!!!(abc)"));
    assert!(!is_match("abc", "!!!!!!!(abc)"));
    assert!(is_match("abc", "!!!!!!!!(abc)"));
}

#[test]
fn should_support_negation_with_globs() {
    assert!(!is_match("a/a", "!(*/*)"));
    assert!(!is_match("a/b", "!(*/*)"));
    assert!(!is_match("a/c", "!(*/*)"));
    assert!(!is_match("b/a", "!(*/*)"));
    assert!(!is_match("b/b", "!(*/*)"));
    assert!(!is_match("b/c", "!(*/*)"));
    assert!(!is_match("a/b", "!(*/b)"));
    assert!(!is_match("b/b", "!(*/b)"));
    assert!(!is_match("a/b", "!(a/b)"));
    assert!(!is_match("a", "!*"));
    assert!(!is_match("a.b", "!*"));
    assert!(!is_match("a/a", "!*/*"));
    assert!(!is_match("a/b", "!*/*"));
    assert!(!is_match("a/c", "!*/*"));
    assert!(!is_match("b/a", "!*/*"));
    assert!(!is_match("b/b", "!*/*"));
    assert!(!is_match("b/c", "!*/*"));
    assert!(!is_match("a/b", "!*/b"));
    assert!(!is_match("b/b", "!*/b"));
    assert!(!is_match("a/c", "!*/c"));
    assert!(!is_match("a/c", "!*/c"));
    assert!(!is_match("b/c", "!*/c"));
    assert!(!is_match("b/c", "!*/c"));
    assert!(!is_match("bar", "!*a*"));
    assert!(!is_match("fab", "!*a*"));
    assert!(!is_match("a/a", "!a/(*)"));
    assert!(!is_match("a/b", "!a/(*)"));
    assert!(!is_match("a/c", "!a/(*)"));
    assert!(!is_match("a/b", "!a/(b)"));
    assert!(!is_match("a/a", "!a/*"));
    assert!(!is_match("a/b", "!a/*"));
    assert!(!is_match("a/c", "!a/*"));
    assert!(!is_match("fab", "!f*b"));
    assert!(is_match("a", "!(*/*)"));
    assert!(is_match("a.b", "!(*/*)"));
    assert!(is_match("a", "!(*/b)"));
    assert!(is_match("a.b", "!(*/b)"));
    assert!(is_match("a/a", "!(*/b)"));
    assert!(is_match("a/c", "!(*/b)"));
    assert!(is_match("b/a", "!(*/b)"));
    assert!(is_match("b/c", "!(*/b)"));
    assert!(is_match("a", "!(a/b)"));
    assert!(is_match("a.b", "!(a/b)"));
    assert!(is_match("a/a", "!(a/b)"));
    assert!(is_match("a/c", "!(a/b)"));
    assert!(is_match("b/a", "!(a/b)"));
    assert!(is_match("b/b", "!(a/b)"));
    assert!(is_match("b/c", "!(a/b)"));
    assert!(is_match("a/a", "!*"));
    assert!(is_match("a/b", "!*"));
    assert!(is_match("a/c", "!*"));
    assert!(is_match("b/a", "!*"));
    assert!(is_match("b/b", "!*"));
    assert!(is_match("b/c", "!*"));
    assert!(is_match("a", "!*/*"));
    assert!(is_match("a.b", "!*/*"));
    assert!(is_match("a", "!*/b"));
    assert!(is_match("a.b", "!*/b"));
    assert!(is_match("a/a", "!*/b"));
    assert!(is_match("a/c", "!*/b"));
    assert!(is_match("b/a", "!*/b"));
    assert!(is_match("b/c", "!*/b"));
    assert!(is_match("a", "!*/c"));
    assert!(is_match("a.b", "!*/c"));
    assert!(is_match("a/a", "!*/c"));
    assert!(is_match("a/b", "!*/c"));
    assert!(is_match("b/a", "!*/c"));
    assert!(is_match("b/b", "!*/c"));
    assert!(is_match("foo", "!*a*"));
    assert!(is_match("a", "!a/(*)"));
    assert!(is_match("a.b", "!a/(*)"));
    assert!(is_match("b/a", "!a/(*)"));
    assert!(is_match("b/b", "!a/(*)"));
    assert!(is_match("b/c", "!a/(*)"));
    assert!(is_match("a", "!a/(b)"));
    assert!(is_match("a.b", "!a/(b)"));
    assert!(is_match("a/a", "!a/(b)"));
    assert!(is_match("a/c", "!a/(b)"));
    assert!(is_match("b/a", "!a/(b)"));
    assert!(is_match("b/b", "!a/(b)"));
    assert!(is_match("b/c", "!a/(b)"));
    assert!(is_match("a", "!a/*"));
    assert!(is_match("a.b", "!a/*"));
    assert!(is_match("b/a", "!a/*"));
    assert!(is_match("b/b", "!a/*"));
    assert!(is_match("b/c", "!a/*"));
    assert!(is_match("bar", "!f*b"));
    assert!(is_match("foo", "!f*b"));
}

#[test]
fn should_negate_files_with_extensions() {
    assert!(!is_match(".md", "!.md"));
    assert!(is_match("a.js", "!**/*.md"));
    assert!(!is_match("b.md", "!**/*.md"));
    assert!(is_match("c.txt", "!**/*.md"));
    assert!(is_match("a.js", "!*.md"));
    assert!(!is_match("b.md", "!*.md"));
    assert!(is_match("c.txt", "!*.md"));
    assert!(!is_match("abc.md", "!*.md"));
    assert!(is_match("abc.txt", "!*.md"));
    assert!(!is_match("foo.md", "!*.md"));
    assert!(is_match("foo.md", "!.md"));
}

#[test]
fn should_support_negated_single_stars() {
    assert!(is_match("a.js", "!*.md"));
    assert!(is_match("b.txt", "!*.md"));
    assert!(!is_match("c.md", "!*.md"));
    assert!(!is_match("a/a/a.js", "!a/*/a.js"));
    assert!(!is_match("a/b/a.js", "!a/*/a.js"));
    assert!(!is_match("a/c/a.js", "!a/*/a.js"));
    assert!(!is_match("a/a/a/a.js", "!a/*/*/a.js"));
    assert!(is_match("b/a/b/a.js", "!a/*/*/a.js"));
    assert!(is_match("c/a/c/a.js", "!a/*/*/a.js"));
    assert!(!is_match("a/a.txt", "!a/a*.txt"));
    assert!(is_match("a/b.txt", "!a/a*.txt"));
    assert!(is_match("a/c.txt", "!a/a*.txt"));
    assert!(!is_match("a.a.txt", "!a.a*.txt"));
    assert!(is_match("a.b.txt", "!a.a*.txt"));
    assert!(is_match("a.c.txt", "!a.a*.txt"));
    assert!(!is_match("a/a.txt", "!a/*.txt"));
    assert!(!is_match("a/b.txt", "!a/*.txt"));
    assert!(!is_match("a/c.txt", "!a/*.txt"));
}

#[test]
fn should_support_negated_globstars_multiple_stars() {
    assert!(is_match("a.js", "!*.md"));
    assert!(is_match("b.txt", "!*.md"));
    assert!(!is_match("c.md", "!*.md"));
    assert!(!is_match("a/a/a.js", "!**/a.js"));
    assert!(!is_match("a/b/a.js", "!**/a.js"));
    assert!(!is_match("a/c/a.js", "!**/a.js"));
    assert!(is_match("a/a/b.js", "!**/a.js"));
    assert!(!is_match("a/a/a/a.js", "!a/**/a.js"));
    assert!(is_match("b/a/b/a.js", "!a/**/a.js"));
    assert!(is_match("c/a/c/a.js", "!a/**/a.js"));
    assert!(is_match("a/b.js", "!**/*.md"));
    assert!(is_match("a.js", "!**/*.md"));
    assert!(!is_match("a/b.md", "!**/*.md"));
    assert!(!is_match("a.md", "!**/*.md"));
    assert!(!is_match("a/b.js", "**/*.md"));
    assert!(!is_match("a.js", "**/*.md"));
    assert!(is_match("a/b.md", "**/*.md"));
    assert!(is_match("a.md", "**/*.md"));
    assert!(is_match("a/b.js", "!**/*.md"));
    assert!(is_match("a.js", "!**/*.md"));
    assert!(!is_match("a/b.md", "!**/*.md"));
    assert!(!is_match("a.md", "!**/*.md"));
    assert!(is_match("a/b.js", "!*.md"));
    assert!(is_match("a.js", "!*.md"));
    assert!(is_match("a/b.md", "!*.md"));
    assert!(!is_match("a.md", "!*.md"));
    assert!(is_match("a.js", "!**/*.md"));
    assert!(!is_match("b.md", "!**/*.md"));
    assert!(is_match("c.txt", "!**/*.md"));
}

#[test]
fn should_not_negate_when_inside_quoted_strings() {
    assert!(!is_match("foo.md", "\"!*\".md"));
    assert!(is_match("\"!*\".md", "\"!*\".md"));
    assert!(is_match("!*.md", "\"!*\".md"));
    assert!(!is_match_with(
        "foo.md",
        "\"!*\".md",
        r#"{"keepQuotes":true}"#
    ));
    assert!(is_match_with(
        "\"!*\".md",
        "\"!*\".md",
        r#"{"keepQuotes":true}"#
    ));
    assert!(!is_match_with(
        "!*.md",
        "\"!*\".md",
        r#"{"keepQuotes":true}"#
    ));
    assert!(!is_match("foo.md", "\"**\".md"));
    assert!(is_match("\"**\".md", "\"**\".md"));
    assert!(is_match("**.md", "\"**\".md"));
    assert!(!is_match_with(
        "foo.md",
        "\"**\".md",
        r#"{"keepQuotes":true}"#
    ));
    assert!(is_match_with(
        "\"**\".md",
        "\"**\".md",
        r#"{"keepQuotes":true}"#
    ));
    assert!(!is_match_with(
        "**.md",
        "\"**\".md",
        r#"{"keepQuotes":true}"#
    ));
}

#[test]
fn should_negate_dotfiles() {
    assert!(!is_match(".dotfile.md", "!.*.md"));
    assert!(is_match(".dotfile.md", "!*.md"));
    assert!(is_match(".dotfile.txt", "!*.md"));
    assert!(is_match(".dotfile.txt", "!*.md"));
    assert!(is_match("a/b/.dotfile", "!*.md"));
    assert!(!is_match(".gitignore", "!.gitignore"));
    assert!(is_match("a", "!.gitignore"));
    assert!(is_match("b", "!.gitignore"));
}

#[test]
fn should_not_match_slashes_with_a_single_star() {
    assert!(is_match("foo/bar.md", "!*.md"));
    assert!(!is_match("foo.md", "!*.md"));
}

#[test]
fn should_match_nested_directories_with_globstars() {
    assert!(!is_match("a", "!a/**"));
    assert!(!is_match("a/", "!a/**"));
    assert!(!is_match("a/b", "!a/**"));
    assert!(!is_match("a/b/c", "!a/**"));
    assert!(is_match("b", "!a/**"));
    assert!(is_match("b/c", "!a/**"));
    assert!(is_match("foo", "!f*b"));
    assert!(is_match("bar", "!f*b"));
    assert!(!is_match("fab", "!f*b"));
}
