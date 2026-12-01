// Copyright (c) 2009-2015, Kevin Decker <kpdecker@gmail.com>
// All rights reserved. BSD-3-Clause; see LICENSE.

//! Line diffs.

mod support;

use jsdiff::diff::line::{diff_lines, diff_trimmed_lines};
use jsdiff::js::value::Value;
use jsdiff::options::Options;
use support::{flags, no_options, options, s, tuples, xml, Changes};

fn lines(old: &str, new: &str, options: &Options) -> Changes {
    diff_lines(&s(old), &s(new), options).unwrap().unwrap()
}

fn trimmed(old: &str, new: &str, options: &Options) -> Changes {
    diff_trimmed_lines(&s(old), &s(new), options)
        .unwrap()
        .unwrap()
}

#[test]
fn diffs_lines() {
    let result = lines(
        "line\nold value\nline",
        "line\nnew value\nline",
        &no_options(),
    );
    assert_eq!(
        xml(&result),
        "line\n<del>old value\n</del><ins>new value\n</ins>line"
    );
}

#[test]
fn treats_identical_lines_as_equal() {
    let result = lines("line\nvalue\nline", "line\nvalue\nline", &no_options());
    assert_eq!(xml(&result), "line\nvalue\nline");
}

#[test]
fn keeps_leading_and_trailing_whitespace() {
    let result = lines("line\nvalue \nline", "line\nvalue\nline", &no_options());
    assert_eq!(
        xml(&result),
        "line\n<del>value \n</del><ins>value\n</ins>line"
    );
}

#[test]
fn handles_windows_line_endings() {
    let result = lines(
        "line\r\nold value \r\nline",
        "line\r\nnew value\r\nline",
        &no_options(),
    );
    assert_eq!(
        xml(&result),
        "line\r\n<del>old value \r\n</del><ins>new value\r\n</ins>line"
    );
}

#[test]
fn handles_empty_lines() {
    let result = lines(
        "line\n\nold value \n\nline",
        "line\n\nnew value\n\nline",
        &no_options(),
    );
    assert_eq!(
        xml(&result),
        "line\n\n<del>old value \n</del><ins>new value\n</ins>\nline"
    );
}

#[test]
fn handles_empty_input() {
    let result = lines("line\n\nold value \n\nline", "", &no_options());
    assert_eq!(xml(&result), "<del>line\n\nold value \n\nline</del>");
}

#[test]
fn prefers_deletions_before_insertions_like_unix_diff() {
    // There are two diffs of equal edit distance here; we want the one that deletes first.
    assert_eq!(
        xml(&lines("a\nb\nc\nd\n", "a\nc\nb\nd\n", &no_options())),
        "a\n<del>b\n</del>c\n<ins>b\n</ins>d\n"
    );
    assert_eq!(
        xml(&lines("a\nc\nb\nd\n", "a\nb\nc\nd\n", &no_options())),
        "a\n<del>c\n</del>b\n<ins>c\n</ins>d\n"
    );
}

#[test]
fn max_edit_length_zero() {
    let same = diff_lines(
        &s("foo\nbar\nbaz\nqux\n"),
        &s("foo\nbar\nbaz\nqux\n"),
        &options(&[("maxEditLength", Value::Number(0.0))]),
    )
    .unwrap()
    .unwrap();
    assert_eq!(xml(&same), "foo\nbar\nbaz\nqux\n");
    assert!(diff_lines(
        &s("foo\nbar\nbaz\nqux\n"),
        &s("fox\nbar\nbaz\nqux\n"),
        &options(&[("maxEditLength", Value::Number(0.0))])
    )
    .unwrap()
    .is_none());
}

#[test]
fn one_change_per_token_emits_one_change_per_line() {
    let result = lines(
        "foo\nbar\nbaz\nqux\n",
        "fox\nbar\nbaz\nqux\n",
        &flags(&["oneChangePerToken"]),
    );
    assert_eq!(
        tuples(&result),
        [
            (1, false, true, "foo\n".to_string()),
            (1, true, false, "fox\n".to_string()),
            (1, false, false, "bar\n".to_string()),
            (1, false, false, "baz\n".to_string()),
            (1, false, false, "qux\n".to_string()),
        ]
    );
}

#[test]
fn trimmed_lines_ignores_leading_and_trailing_whitespace() {
    assert_eq!(
        xml(&trimmed(
            "line\nvalue \nline",
            "line\nvalue\nline",
            &no_options()
        )),
        "line\nvalue\nline"
    );
    assert_eq!(
        xml(&trimmed(
            "line\nvalue\nline",
            "line\nvalue \nline",
            &no_options()
        )),
        "line\nvalue \nline"
    );
    assert_eq!(
        xml(&trimmed(
            "line\n value\nline",
            "line\nvalue\nline",
            &no_options()
        )),
        "line\nvalue\nline"
    );
    assert_eq!(
        xml(&trimmed(
            "line\nvalue\nline",
            "line\n value\nline",
            &no_options()
        )),
        "line\n value\nline"
    );
}

#[test]
fn trimmed_lines_can_be_overridden_by_the_options() {
    // `generateOptions` lets an explicit `ignoreWhitespace: false` win over the default.
    let result = trimmed(
        "line\nvalue \nline",
        "line\nvalue\nline",
        &options(&[("ignoreWhitespace", Value::Bool(false))]),
    );
    assert_eq!(
        xml(&result),
        "line\n<del>value \n</del><ins>value\n</ins>line"
    );
}

#[test]
fn ignore_whitespace_does_not_ignore_added_or_deleted_whitespace_lines() {
    let result = lines(
        "foo\nbar\n",
        "foo\nbar\n  \n  \n  \n",
        &flags(&["ignoreWhitespace"]),
    );
    let last = result.last().unwrap();
    assert_eq!(last.count, 3.0);
    assert!(last.added);

    let result = lines("foo\nbar\n\n", "foo\nbar\n", &flags(&["ignoreWhitespace"]));
    assert!(result.last().unwrap().removed);
}

#[test]
fn does_not_consider_adding_whitespace_to_an_empty_line_an_insertion() {
    assert_eq!(
        xml(&trimmed("foo\n\nbar", "foo\n \nbar", &no_options())),
        "foo\n \nbar"
    );
}

#[test]
fn newline_is_token() {
    assert_eq!(
        tuples(&lines(
            "restaurant",
            "restaurant\n",
            &flags(&["newlineIsToken"])
        )),
        [
            (1, false, false, "restaurant".to_string()),
            (1, true, false, "\n".to_string())
        ]
    );
    assert_eq!(
        tuples(&lines(
            "restaurant",
            "restaurant\nhello",
            &flags(&["newlineIsToken"])
        )),
        [
            (1, false, false, "restaurant".to_string()),
            (2, true, false, "\nhello".to_string())
        ]
    );
    // A Windows line ending is a single token too.
    assert_eq!(
        tuples(&lines("a\r\nb", "a\r\nc", &flags(&["newlineIsToken"]))),
        [
            (2, false, false, "a\r\n".to_string()),
            (1, false, true, "b".to_string()),
            (1, true, false, "c".to_string()),
        ]
    );
}

#[test]
fn trimmed_lines_is_compatible_with_newline_is_token() {
    let result = trimmed(
        "line1\nline2\n   \nline4\n \n",
        "line1\nline2\n\n\nline4\n   \n",
        &flags(&["newlineIsToken"]),
    );
    assert_eq!(
        xml(&result),
        "line1\nline2\n<del>   </del>\n<ins>\n</ins>line4\n   \n"
    );
}

#[test]
fn strip_trailing_cr() {
    assert_eq!(
        tuples(&lines(
            "line\nline",
            "line\r\nline",
            &flags(&["stripTrailingCr"])
        )),
        [(2, false, false, "line\nline".to_string())]
    );
}

#[test]
fn ignore_newline_at_eof() {
    assert_eq!(
        tuples(&lines("a\nb\nc", "a\nb", &no_options())),
        [
            (1, false, false, "a\n".to_string()),
            (2, false, true, "b\nc".to_string()),
            (1, true, false, "b".to_string()),
        ]
    );
    assert_eq!(
        tuples(&lines("a\nb\nc", "a\nb", &flags(&["ignoreNewlineAtEof"]))),
        [
            (2, false, false, "a\nb".to_string()),
            (1, false, true, "c".to_string())
        ]
    );
    assert_eq!(
        tuples(&lines("a\nb", "a\nb\nc", &flags(&["ignoreNewlineAtEof"]))),
        [
            (2, false, false, "a\nb\n".to_string()),
            (1, true, false, "c".to_string())
        ]
    );
}

#[test]
fn ignore_case_compares_lines_without_case() {
    assert_eq!(
        xml(&lines("Foo\nbar\n", "foo\nBAR\n", &flags(&["ignoreCase"]))),
        "foo\nBAR\n"
    );
}
