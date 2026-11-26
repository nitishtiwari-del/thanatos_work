// Copyright (c) 2009-2015, Kevin Decker <kpdecker@gmail.com>
// All rights reserved. BSD-3-Clause; see ./LICENSE.
//
//! Tests for the diffing functions, ported from the original's test/diff/*.

use jsdiff::convert::{convert_changes_to_dmp, convert_changes_to_xml};
use jsdiff::diff::{Change, Options};
use jsdiff::js::{json_parse, JsObject, JsString, JsValue};
use jsdiff::{
    diff_arrays, diff_chars, diff_css, diff_json, diff_lines, diff_sentences, diff_trimmed_lines,
    diff_words, diff_words_with_space,
};

/// The value a string change object carries.
fn text_value(value: &JsString) -> JsValue {
    JsValue::Str(value.clone())
}

/// The change objects of a diff, in the XML form the original's tests use.
fn xml(changes: Option<Vec<Change<JsString>>>) -> String {
    match changes {
        None => "undefined".to_string(),
        Some(list) => convert_changes_to_xml(&list, &text_value)
            .expect("string change objects")
            .to_rust_string(),
    }
}

fn text(old: &str, new: &str) -> String {
    xml(diff_chars(
        &JsString::from(old),
        &JsString::from(new),
        &Options::new(None),
    )
    .unwrap())
}

fn text_options(old: &str, new: &str, options: &JsObject) -> String {
    xml(diff_chars(
        &JsString::from(old),
        &JsString::from(new),
        &Options::new(Some(options)),
    )
    .unwrap())
}

fn words(old: &str, new: &str) -> String {
    xml(diff_words(
        &JsString::from(old),
        &JsString::from(new),
        &Options::new(None),
    )
    .unwrap())
}

fn words_with_space(old: &str, new: &str) -> String {
    xml(diff_words_with_space(
        &JsString::from(old),
        &JsString::from(new),
        &Options::new(None),
    )
    .unwrap())
}

fn lines(old: &str, new: &str) -> String {
    xml(diff_lines(
        &JsString::from(old),
        &JsString::from(new),
        &Options::new(None),
    )
    .unwrap())
}

fn trimmed_lines(old: &str, new: &str) -> String {
    xml(diff_trimmed_lines(
        &JsString::from(old),
        &JsString::from(new),
        &Options::new(None),
    )
    .unwrap())
}

fn trimmed_lines_options(old: &str, new: &str, options: &JsObject) -> String {
    xml(diff_trimmed_lines(
        &JsString::from(old),
        &JsString::from(new),
        &Options::new(Some(options)),
    )
    .unwrap())
}

fn sentences(old: &str, new: &str) -> String {
    xml(diff_sentences(
        &JsString::from(old),
        &JsString::from(new),
        &Options::new(None),
    )
    .unwrap())
}

fn css(old: &str, new: &str) -> String {
    xml(diff_css(
        &JsString::from(old),
        &JsString::from(new),
        &Options::new(None),
    )
    .unwrap())
}

/// The change objects as (added, removed, value) triples.
fn pairs(changes: &[Change<JsString>]) -> Vec<(bool, bool, String)> {
    changes
        .iter()
        .map(|change| (change.added, change.removed, change.value.to_rust_string()))
        .collect()
}

fn options(entries: &[(&str, JsValue)]) -> JsObject {
    let mut obj = JsObject::new();
    for (key, value) in entries {
        obj.define(key, value.clone());
    }
    obj
}

#[test]
fn chars_should_diff_chars() {
    assert_eq!(
        text("Old Value.", "New ValueMoreData."),
        "<del>Old</del><ins>New</ins> Value<ins>MoreData</ins>."
    );
}

#[test]
fn chars_one_change_per_token_emits_one_change_per_character() {
    let one_change_per_token = options(&[("oneChangePerToken", JsValue::Bool(true))]);
    let result = diff_chars(
        &JsString::from("Old Value."),
        &JsString::from("New ValueMoreData."),
        &Options::new(Some(&one_change_per_token)),
    )
    .unwrap()
    .unwrap();
    assert_eq!(result.len(), 21);
    assert_eq!(
        text_options("Old Value.", "New ValueMoreData.", &one_change_per_token),
        "<del>O</del><del>l</del><del>d</del><ins>N</ins><ins>e</ins><ins>w</ins> \
         Value<ins>M</ins><ins>o</ins><ins>r</ins><ins>e</ins><ins>D</ins><ins>a</ins>\
         <ins>t</ins><ins>a</ins>."
    );
}

#[test]
fn chars_one_change_per_token_handles_identical_texts() {
    let one_change_per_token = options(&[("oneChangePerToken", JsValue::Bool(true))]);
    let result = diff_chars(
        &JsString::from("foo bar baz qux"),
        &JsString::from("foo bar baz qux"),
        &Options::new(Some(&one_change_per_token)),
    )
    .unwrap()
    .unwrap();
    let expected = [
        "f", "o", "o", " ", "b", "a", "r", " ", "b", "a", "z", " ", "q", "u", "x",
    ];
    assert_eq!(result.len(), expected.len());
    for (change, value) in result.iter().zip(expected.iter()) {
        assert_eq!(change.value, JsString::from(*value));
        assert_eq!(change.count, 1);
        assert!(!change.added && !change.removed);
    }
}

#[test]
fn chars_treats_a_surrogate_pair_as_one_character() {
    let result = diff_chars(
        &JsString::from("𝟘𝟙𝟚𝟛"),
        &JsString::from("𝟘𝟙𝟚𝟜𝟝𝟞"),
        &Options::new(None),
    )
    .unwrap()
    .unwrap();
    assert_eq!(result.len(), 3);
    assert_eq!(result[2].count, 3);
    assert_eq!(text("𝟘𝟙𝟚𝟛", "𝟘𝟙𝟚𝟜𝟝𝟞"), "𝟘𝟙𝟚<del>𝟛</del><ins>𝟜𝟝𝟞</ins>");
}

#[test]
fn chars_case_insensitivity_without_difference() {
    let ignore_case = options(&[("ignoreCase", JsValue::Bool(true))]);
    assert_eq!(
        text_options("New Value.", "New value.", &ignore_case),
        "New value."
    );
}

#[test]
fn chars_case_insensitivity_with_difference() {
    let ignore_case = options(&[("ignoreCase", JsValue::Bool(true))]);
    assert_eq!(
        text_options("New Values.", "New value.", &ignore_case),
        "New value<del>s</del>."
    );
}

#[test]
fn chars_dmp_format() {
    let result = diff_chars(
        &JsString::from("New Value  "),
        &JsString::from("New  ValueMoreData "),
        &Options::new(None),
    )
    .unwrap()
    .unwrap();
    let dmp = convert_changes_to_dmp(&result);
    let printed: Vec<(f64, String)> = dmp
        .iter()
        .map(|(operation, value)| (*operation, value.to_rust_string()))
        .collect();
    assert_eq!(
        printed,
        vec![
            (0.0, "New ".to_string()),
            (1.0, " ".to_string()),
            (0.0, "Value".to_string()),
            (1.0, "MoreData".to_string()),
            (0.0, " ".to_string()),
            (-1.0, " ".to_string()),
        ]
    );
}

#[test]
fn words_ignores_whitespace_changes_between_tokens() {
    assert_eq!(words("New    Value", "New \n \t Value"), "New \n \t Value");
}

#[test]
fn words_whitespace_around_added_and_deleted_tokens() {
    assert_eq!(
        words("New Value  ", "New  ValueMoreData "),
        "New <del>Value  </del><ins> ValueMoreData </ins>"
    );
    assert_eq!(
        words("New Value End", "New  ValueMoreData End"),
        "New <del>Value</del><ins> ValueMoreData</ins> End"
    );
    assert_eq!(
        words("\tValue End", " ValueMoreData   End"),
        "<del>\tValue</del><ins> ValueMoreData  </ins> End"
    );
    assert_eq!(words("\t Value", "More  Value"), "<ins>More  </ins>Value");
    assert_eq!(
        words("More  Value", "\t Value"),
        "<del>More  </del>\t Value"
    );
    assert_eq!(
        words("Even Value", "Even    More    Value"),
        "Even    <ins>More    </ins>Value"
    );
    assert_eq!(
        words("Even    More    Value", "Even Value"),
        "Even <del>   More    </del>Value"
    );
    assert_eq!(words("foo\nbar baz", "foo baz"), "foo<del>\nbar</del> baz");
    assert_eq!(words("foo bar baz", "foo baz"), "foo <del>bar </del>baz");
    assert_eq!(
        words("foo\nbar baz", "foo\n baz"),
        "foo\n<del>bar</del> baz"
    );
    assert_eq!(words("Foo\n", "Foo Bar\n"), "Foo <ins>Bar\n</ins>");
    assert_eq!(words("Foo   Bar", "Foo "), "Foo <del>  Bar</del>");
}

#[test]
fn words_skips_postprocessing_in_one_change_per_token_mode() {
    let one_change_per_token = options(&[("oneChangePerToken", JsValue::Bool(true))]);
    assert_eq!(
        words_with_token_option("Foo Bar", "Foo Baz", &one_change_per_token),
        "Foo <del> Bar</del><ins> Baz</ins>"
    );
}

fn words_with_token_option(old: &str, new: &str, options: &JsObject) -> String {
    xml(diff_words(
        &JsString::from(old),
        &JsString::from(new),
        &Options::new(Some(options)),
    )
    .unwrap())
}

#[test]
fn words_respects_ignore_case() {
    let ignore_case = options(&[("ignoreCase", JsValue::Bool(true))]);
    assert_eq!(
        words_with_token_option("foo bar baz", "FOO BAR QUX", &ignore_case),
        "FOO BAR <del>baz</del><ins>QUX</ins>"
    );
}

#[test]
fn words_treats_punctuation_characters_as_tokens() {
    assert_eq!(
        words("New:Value:Test", "New,Value,More,Data "),
        "New<del>:</del><ins>,</ins>Value<del>:Test</del><ins>,More,Data </ins>"
    );
}

#[test]
fn words_identity_and_empty_cases() {
    assert_eq!(words("New Value", "New Value"), "New Value");
    assert_eq!(words("", ""), "");
    assert_eq!(words("New Value", "New  Value"), "New  Value");
    assert_eq!(words("New Value", ""), "<del>New Value</del>");
    assert_eq!(words("", "New Value"), "<ins>New Value</ins>");
    assert_eq!(words("", " "), "<ins> </ins>");
    assert_eq!(words(" ", ""), "<del> </del>");
}

#[test]
fn words_counts() {
    let identity = diff_words(
        &JsString::from("foo bar"),
        &JsString::from("foo bar"),
        &Options::new(None),
    )
    .unwrap()
    .unwrap();
    assert_eq!(
        pairs(&identity),
        vec![(false, false, "foo bar".to_string())]
    );
    assert_eq!(identity[0].count, 2);

    let removed = diff_words(
        &JsString::from("foo bar"),
        &JsString::from(""),
        &Options::new(None),
    )
    .unwrap()
    .unwrap();
    assert_eq!(pairs(&removed), vec![(false, true, "foo bar".to_string())]);

    let added = diff_words(
        &JsString::from(""),
        &JsString::from("foo bar"),
        &Options::new(None),
    )
    .unwrap()
    .unwrap();
    assert_eq!(pairs(&added), vec![(true, false, "foo bar".to_string())]);
}

#[test]
fn words_ignores_whitespace() {
    assert_eq!(
        words("hase igel fuchs\n", "hase igel fuchs"),
        "hase igel fuchs"
    );
    assert_eq!(
        words("hase igel fuchs", "hase igel\nfuchs"),
        "hase igel\nfuchs"
    );
}

#[test]
fn words_calls_diff_words_with_space_for_ignore_whitespace_false() {
    // Passing `ignoreWhitespace: false` to diffWords makes it behave as
    // diffWordsWithSpace, in which whitespace runs are tokens of their own.
    let ignore_whitespace = options(&[("ignoreWhitespace", JsValue::Bool(false))]);
    assert_eq!(
        words_with_token_option("New Value", "New  Value", &ignore_whitespace),
        words_with_space("New Value", "New  Value")
    );
    assert_eq!(
        words_with_token_option("New Value", "New  Value", &ignore_whitespace),
        "New<del> </del><ins>  </ins>Value"
    );
}

#[test]
fn words_with_space_diffs_whitespace() {
    assert_eq!(
        words_with_space("New Value", "New  ValueMoreData"),
        "New<del> Value</del><ins>  ValueMoreData</ins>"
    );
    assert_eq!(
        words_with_space("New Value  ", "New  ValueMoreData "),
        "New<del> Value</del>  <ins>ValueMoreData </ins>"
    );
    assert_eq!(words_with_space("()", "(word)"), "(<ins>word</ins>)");
    assert_eq!(words_with_space("[]", "[word]"), "[<ins>word</ins>]");
    assert_eq!(words_with_space("{}", "{word}"), "{<ins>word</ins>}");
    assert_eq!(words_with_space("''", "'word'"), "'<ins>word</ins>'");
    assert_eq!(
        words_with_space("\"\"", "\"word\""),
        "&quot;<ins>word</ins>&quot;"
    );
    assert_eq!(
        words_with_space("foo\nbar", "foo\n\n\nbar"),
        "foo\n<ins>\n\n</ins>bar"
    );
    assert_eq!(
        words_with_space("A\n\nB\n", "A\nB\n"),
        "A\n<del>\n</del>B\n"
    );
    assert_eq!(
        words_with_space("foo\r\nbar", "foo  \r\n\r\n\r\nbar"),
        "foo<ins>  </ins>\r\n<ins>\r\n\r\n</ins>bar"
    );
    assert_eq!(
        words_with_space("A\r\n\r\nB\r\n", "A\r\nB\r\n"),
        "A\r\n<del>\r\n</del>B\r\n"
    );
    assert_eq!(
        words_with_space("New Value New Value", "Value Value New New"),
        "<del>New</del><ins>Value</ins> Value New <del>Value</del><ins>New</ins>"
    );
    assert_eq!(words_with_space("", ""), "");
}

#[test]
fn words_with_space_case_insensitivity() {
    let ignore_case = options(&[("ignoreCase", JsValue::Bool(true))]);
    assert_eq!(
        xml(diff_words_with_space(
            &JsString::from("new value"),
            &JsString::from("New  ValueMoreData"),
            &Options::new(Some(&ignore_case)),
        )
        .unwrap()),
        "New<del> value</del><ins>  ValueMoreData</ins>"
    );
    assert_eq!(
        xml(diff_words_with_space(
            &JsString::from("new value"),
            &JsString::from("New Value"),
            &Options::new(Some(&ignore_case)),
        )
        .unwrap()),
        "New Value"
    );
}

#[test]
fn lines_should_diff_lines() {
    assert_eq!(
        lines("line\nold value\nline", "line\nnew value\nline"),
        "line\n<del>old value\n</del><ins>new value\n</ins>line"
    );
    assert_eq!(
        lines("line\nvalue\nline", "line\nvalue\nline"),
        "line\nvalue\nline"
    );
    assert_eq!(
        lines("line\nvalue \nline", "line\nvalue\nline"),
        "line\n<del>value \n</del><ins>value\n</ins>line"
    );
    assert_eq!(
        lines("line\r\nold value \r\nline", "line\r\nnew value\r\nline"),
        "line\r\n<del>old value \r\n</del><ins>new value\r\n</ins>line"
    );
    assert_eq!(
        lines("line\n\nold value \n\nline", "line\n\nnew value\n\nline"),
        "line\n\n<del>old value \n</del><ins>new value\n</ins>\nline"
    );
    assert_eq!(
        lines("line\n\nold value \n\nline", ""),
        "<del>line\n\nold value \n\nline</del>"
    );
}

#[test]
fn lines_prefers_deletions_before_insertions() {
    assert_eq!(
        lines("a\nb\nc\nd\n", "a\nc\nb\nd\n"),
        "a\n<del>b\n</del>c\n<ins>b\n</ins>d\n"
    );
    assert_eq!(
        lines("a\nc\nb\nd\n", "a\nb\nc\nd\n"),
        "a\n<del>c\n</del>b\n<ins>c\n</ins>d\n"
    );
}

#[test]
fn lines_max_edit_length_terminates_early() {
    let max_edit_length = options(&[("maxEditLength", JsValue::Number(1.0))]);
    let result = diff_lines(
        &JsString::from("line\nold value\nline"),
        &JsString::from("line\nnew value\nline"),
        &Options::new(Some(&max_edit_length)),
    )
    .unwrap();
    assert!(result.is_none());
}

#[test]
fn lines_max_edit_length_zero() {
    let max_edit_length = options(&[("maxEditLength", JsValue::Number(0.0))]);
    let identical = diff_lines(
        &JsString::from("foo\nbar\nbaz\nqux\n"),
        &JsString::from("foo\nbar\nbaz\nqux\n"),
        &Options::new(Some(&max_edit_length)),
    )
    .unwrap()
    .unwrap();
    assert_eq!(xml(Some(identical)), "foo\nbar\nbaz\nqux\n");
    let changed = diff_lines(
        &JsString::from("foo\nbar\nbaz\nqux\n"),
        &JsString::from("fox\nbar\nbaz\nqux\n"),
        &Options::new(Some(&max_edit_length)),
    )
    .unwrap();
    assert!(changed.is_none());
}

#[test]
fn lines_one_change_per_token_emits_one_change_per_line() {
    let one_change_per_token = options(&[("oneChangePerToken", JsValue::Bool(true))]);
    let result = diff_lines(
        &JsString::from("foo\nbar\nbaz\nqux\n"),
        &JsString::from("fox\nbar\nbaz\nqux\n"),
        &Options::new(Some(&one_change_per_token)),
    )
    .unwrap()
    .unwrap();
    assert_eq!(
        pairs(&result),
        vec![
            (false, true, "foo\n".to_string()),
            (true, false, "fox\n".to_string()),
            (false, false, "bar\n".to_string()),
            (false, false, "baz\n".to_string()),
            (false, false, "qux\n".to_string()),
        ]
    );
}

#[test]
fn lines_newline_is_token() {
    let newline_is_token = options(&[("newlineIsToken", JsValue::Bool(true))]);
    let result = diff_lines(
        &JsString::from("restaurant"),
        &JsString::from("restaurant\n"),
        &Options::new(Some(&newline_is_token)),
    )
    .unwrap()
    .unwrap();
    assert_eq!(
        pairs(&result),
        vec![
            (false, false, "restaurant".to_string()),
            (true, false, "\n".to_string()),
        ]
    );
    let result = diff_lines(
        &JsString::from("restaurant"),
        &JsString::from("restaurant\nhello"),
        &Options::new(Some(&newline_is_token)),
    )
    .unwrap()
    .unwrap();
    assert_eq!(
        pairs(&result),
        vec![
            (false, false, "restaurant".to_string()),
            (true, false, "\nhello".to_string()),
        ]
    );
}

#[test]
fn lines_strip_trailing_cr() {
    let strip_trailing_cr = options(&[("stripTrailingCr", JsValue::Bool(true))]);
    let result = diff_lines(
        &JsString::from("line\nline"),
        &JsString::from("line\r\nline"),
        &Options::new(Some(&strip_trailing_cr)),
    )
    .unwrap()
    .unwrap();
    assert_eq!(
        pairs(&result),
        vec![(false, false, "line\nline".to_string())]
    );
}

#[test]
fn lines_ignore_newline_at_eof() {
    let result = diff_lines(
        &JsString::from("a\nb\nc"),
        &JsString::from("a\nb"),
        &Options::new(None),
    )
    .unwrap()
    .unwrap();
    assert_eq!(
        pairs(&result),
        vec![
            (false, false, "a\n".to_string()),
            (false, true, "b\nc".to_string()),
            (true, false, "b".to_string()),
        ]
    );
    let ignore_newline_at_eof = options(&[("ignoreNewlineAtEof", JsValue::Bool(true))]);
    let result = diff_lines(
        &JsString::from("a\nb\nc"),
        &JsString::from("a\nb"),
        &Options::new(Some(&ignore_newline_at_eof)),
    )
    .unwrap()
    .unwrap();
    assert_eq!(
        pairs(&result),
        vec![
            (false, false, "a\nb".to_string()),
            (false, true, "c".to_string()),
        ]
    );
    let result = diff_lines(
        &JsString::from("a\nb"),
        &JsString::from("a\nb\nc"),
        &Options::new(Some(&ignore_newline_at_eof)),
    )
    .unwrap()
    .unwrap();
    assert_eq!(
        pairs(&result),
        vec![
            (false, false, "a\nb\n".to_string()),
            (true, false, "c".to_string()),
        ]
    );
}

#[test]
fn trimmed_lines_should_diff_lines() {
    assert_eq!(
        trimmed_lines("line\nold value\nline", "line\nnew value\nline"),
        "line\n<del>old value\n</del><ins>new value\n</ins>line"
    );
    assert_eq!(
        trimmed_lines("line\nvalue\nline", "line\nvalue\nline"),
        "line\nvalue\nline"
    );
    assert_eq!(
        trimmed_lines("line\nvalue \nline", "line\nvalue\nline"),
        "line\nvalue\nline"
    );
    assert_eq!(
        trimmed_lines("line\nvalue\nline", "line\nvalue \nline"),
        "line\nvalue \nline"
    );
    assert_eq!(
        trimmed_lines("line\n value\nline", "line\nvalue\nline"),
        "line\nvalue\nline"
    );
    assert_eq!(
        trimmed_lines("line\nvalue\nline", "line\n value\nline"),
        "line\n value\nline"
    );
    assert_eq!(trimmed_lines("foo\n\nbar", "foo\n \nbar"), "foo\n \nbar");
    assert_eq!(
        trimmed_lines("line\r\nold value \r\nline", "line\r\nnew value\r\nline"),
        "line\r\n<del>old value \r\n</del><ins>new value\r\n</ins>line"
    );
}

#[test]
fn trimmed_lines_keeps_whitespace_in_the_output() {
    let old = "[\n  10,\n  20,\n  30\n]";
    let new = "{\n  \"data\": [\n    10,\n    42,\n    30\n  ]\n}";
    let result = diff_trimmed_lines(
        &JsString::from(old),
        &JsString::from(new),
        &Options::new(None),
    )
    .unwrap()
    .unwrap();
    let kept: String = result
        .iter()
        .filter(|change| !change.removed)
        .map(|change| change.value.to_rust_string())
        .collect();
    assert_eq!(kept, "{\n  \"data\": [\n    10,\n    42,\n    30\n  ]\n}");
    assert_eq!(
        convert_changes_to_xml(&result, &text_value)
            .expect("string change objects")
            .to_rust_string(),
        "<del>[\n</del><ins>{\n  &quot;data&quot;: [\n</ins>    10,\n<del>  20,\n</del>\
         <ins>    42,\n</ins>    30\n  ]\n<ins>}</ins>"
    );
}

#[test]
fn trimmed_lines_is_compatible_with_newline_is_token() {
    let newline_is_token = options(&[("newlineIsToken", JsValue::Bool(true))]);
    assert_eq!(
        trimmed_lines_options(
            "line1\nline2\n   \nline4\n \n",
            "line1\nline2\n\n\nline4\n   \n",
            &newline_is_token
        ),
        "line1\nline2\n<del>   </del>\n<ins>\n</ins>line4\n   \n"
    );
}

#[test]
fn lines_ignores_whitespace_only_lines_at_the_end() {
    let ignore_whitespace = options(&[("ignoreWhitespace", JsValue::Bool(true))]);
    let result = diff_lines(
        &JsString::from("foo\nbar\n"),
        &JsString::from("foo\nbar\n  \n  \n  \n"),
        &Options::new(Some(&ignore_whitespace)),
    )
    .unwrap()
    .unwrap();
    let last = result.last().unwrap();
    assert_eq!(last.count, 3);
    assert!(last.added);

    let result = diff_lines(
        &JsString::from("foo\nbar\n\n"),
        &JsString::from("foo\nbar\n"),
        &Options::new(Some(&ignore_whitespace)),
    )
    .unwrap()
    .unwrap();
    assert!(result.last().unwrap().removed);
}

#[test]
fn sentences_should_diff_sentences() {
    assert_eq!(
        sentences("New Value.", "New ValueMoreData."),
        "<del>New Value.</del><ins>New ValueMoreData.</ins>"
    );
    assert_eq!(
        sentences(
            "Here im. Rock you like old man.",
            "Here im. Rock you like hurricane."
        ),
        "Here im. <del>Rock you like old man.</del><ins>Rock you like hurricane.</ins>"
    );
}

#[test]
fn sentences_tokenize() {
    // The sentence tokenizer splits on whitespace after a punctuation mark and
    // keeps the whitespace as a token.
    let split = |text: &str| -> Vec<String> {
        jsdiff::diff::sentence::tokenize(&JsString::from(text))
            .into_iter()
            .filter(|token| !token.is_empty())
            .map(|token| token.to_rust_string())
            .collect()
    };
    assert_eq!(split(""), Vec::<String>::new());
    assert_eq!(
        split("Foo bar baz! Qux wibbly wobbly bla? \n\tYayayaya!Yayayaya!Ya! Yes!!!!! Blub"),
        vec![
            "Foo bar baz!".to_string(),
            " ".to_string(),
            "Qux wibbly wobbly bla?".to_string(),
            " \n\t".to_string(),
            "Yayayaya!Yayayaya!Ya!".to_string(),
            " ".to_string(),
            "Yes!!!!!".to_string(),
            " ".to_string(),
            "Blub".to_string(),
        ]
    );
    assert_eq!(
        split("! Hello there."),
        vec!["!".to_string(), " ".to_string(), "Hello there.".to_string()]
    );
    assert_eq!(
        split("    foo bar baz."),
        vec!["    foo bar baz.".to_string()]
    );
}

#[test]
fn css_should_diff_css() {
    assert_eq!(
        css(
            ".test,#value .test{margin-left:50px;margin-right:-40px}",
            ".test2, #value2 .test {\nmargin-top:50px;\nmargin-right:-400px;\n}"
        ),
        "<del>.test</del><ins>.test2</ins>,<del>#value</del> <ins>#value2 </ins>.test<ins> </ins>\
         {<del>margin-left</del><ins>\nmargin-top</ins>:50px;<ins>\n</ins>margin-right:\
         <del>-40px</del><ins>-400px;\n</ins>}"
    );
}

#[test]
fn json_diffs_objects() {
    let old = json_value(r#"{"a": 123, "b": 456, "c": 789}"#);
    let new = json_value(r#"{"a": 123, "b": 456}"#);
    let result = diff_json(&old, &new, &Options::new(None)).unwrap().unwrap();
    assert_eq!(
        pairs(&result),
        vec![
            (
                false,
                false,
                "{\n  \"a\": 123,\n  \"b\": 456,\n".to_string()
            ),
            (false, true, "  \"c\": 789\n".to_string()),
            (false, false, "}".to_string()),
        ]
    );
}

#[test]
fn json_diffs_objects_with_different_order() {
    let old = json_value(r#"{"a": 123, "b": 456, "c": 789}"#);
    let new = json_value(r#"{"b": 456, "a": 123}"#);
    let result = diff_json(&old, &new, &Options::new(None)).unwrap().unwrap();
    assert_eq!(
        pairs(&result),
        vec![
            (
                false,
                false,
                "{\n  \"a\": 123,\n  \"b\": 456,\n".to_string()
            ),
            (false, true, "  \"c\": 789\n".to_string()),
            (false, false, "}".to_string()),
        ]
    );
}

#[test]
fn json_diffs_nested_structures() {
    let old = json_value(r#"{"a": 123, "b": 456, "c": [1, 2, {"foo": "bar"}, 4]}"#);
    let new = json_value(r#"{"a": 123, "b": 456, "c": [1, {"foo": "bar"}, 4]}"#);
    let result = diff_json(&old, &new, &Options::new(None)).unwrap().unwrap();
    assert_eq!(
        pairs(&result),
        vec![
            (
                false,
                false,
                "{\n  \"a\": 123,\n  \"b\": 456,\n  \"c\": [\n    1,\n".to_string()
            ),
            (false, true, "    2,\n".to_string()),
            (
                false,
                false,
                "    {\n      \"foo\": \"bar\"\n    },\n    4\n  ]\n}".to_string()
            ),
        ]
    );
}

#[test]
fn json_ignores_dangling_commas() {
    let old = json_value(r#"{"a": 123, "b": 456, "c": 789}"#);
    let new = json_value(r#"{"a": 123, "b": 456}"#);
    let result = diff_json(&old, &new, &Options::new(None)).unwrap().unwrap();
    assert_eq!(
        convert_changes_to_xml(&result, &text_value)
            .expect("string change objects")
            .to_rust_string(),
        "{\n  &quot;a&quot;: 123,\n  &quot;b&quot;: 456,\n<del>  &quot;c&quot;: 789\n</del>}"
    );
    let result = diff_json(&new, &old, &Options::new(None)).unwrap().unwrap();
    assert_eq!(
        convert_changes_to_xml(&result, &text_value)
            .expect("string change objects")
            .to_rust_string(),
        "{\n  &quot;a&quot;: 123,\n  &quot;b&quot;: 456,\n<ins>  &quot;c&quot;: 789\n</ins>}"
    );
}

#[test]
fn json_accepts_stringified_json() {
    let old = JsValue::str("{\n  \"a\": 123,\n  \"b\": 456,\n  \"c\": 789\n}");
    let new = JsValue::str("{\n  \"a\": 123,\n  \"b\": 456\n}");
    let result = diff_json(&old, &new, &Options::new(None)).unwrap().unwrap();
    assert_eq!(
        pairs(&result),
        vec![
            (
                false,
                false,
                "{\n  \"a\": 123,\n  \"b\": 456,\n".to_string()
            ),
            (false, true, "  \"c\": 789\n".to_string()),
            (false, false, "}".to_string()),
        ]
    );
}

#[test]
fn json_canonicalizes_keys() {
    let value = json_value(r#"{"b": 456, "a": {"d": 123, "c": 456}, "0": 1, "1": 2}"#);
    let canonical = jsdiff::canonicalize(&value).unwrap();
    let printed = jsdiff::js::json_stringify(&canonical)
        .unwrap()
        .to_rust_string();
    assert_eq!(printed, r#"{"0":1,"1":2,"a":{"c":456,"d":123},"b":456}"#);
}

#[test]
fn json_to_json_member_is_called() {
    let value = json_value(r#"{"toJSON": 1}"#);
    let error = jsdiff::canonicalize(&value).unwrap_err();
    assert_eq!(error.name.to_rust_string(), "TypeError");
    assert_eq!(
        error.message.to_rust_string(),
        "obj.toJSON is not a function"
    );
}

#[test]
fn arrays_should_diff_arrays() {
    let old = vec![JsValue::str("a"), JsValue::str("b"), JsValue::str("c")];
    let new = vec![JsValue::str("a"), JsValue::str("c"), JsValue::str("b")];
    let result = diff_arrays(&old, &new, &Options::new(None))
        .unwrap()
        .unwrap();
    let printed: Vec<(usize, bool, bool, Vec<String>)> = result
        .iter()
        .map(|change| {
            let values = change
                .value
                .iter()
                .map(|item| match item {
                    JsValue::Str(s) => s.to_rust_string(),
                    other => panic!("a string, not {other:?}"),
                })
                .collect();
            (change.count, change.added, change.removed, values)
        })
        .collect();
    assert_eq!(
        printed,
        vec![
            (1, false, false, vec!["a".to_string()]),
            (1, false, true, vec!["b".to_string()]),
            (1, false, false, vec!["c".to_string()]),
            (1, true, false, vec!["b".to_string()]),
        ]
    );
}

#[test]
fn arrays_should_diff_falsey_values() {
    // The Myers 1986 example sequences, with falsey values.
    let old = vec![
        JsValue::Bool(false),
        JsValue::Number(0.0),
        JsValue::str(""),
        JsValue::Bool(false),
        JsValue::Number(0.0),
        JsValue::Number(0.0),
        JsValue::Bool(false),
    ];
    let new = vec![
        JsValue::str(""),
        JsValue::Number(0.0),
        JsValue::Bool(false),
        JsValue::Number(0.0),
        JsValue::Bool(false),
        JsValue::str(""),
    ];
    let result = diff_arrays(&old, &new, &Options::new(None))
        .unwrap()
        .unwrap();
    let printed: Vec<(usize, bool, bool, Vec<JsValue>)> = result
        .iter()
        .map(|change| {
            (
                change.count,
                change.added,
                change.removed,
                change.value.to_vec(),
            )
        })
        .collect();
    let kinds: Vec<(usize, bool, bool, usize)> = printed
        .iter()
        .map(|(count, added, removed, values)| (*count, *added, *removed, values.len()))
        .collect();
    assert_eq!(
        kinds,
        vec![
            (2, false, true, 2),
            (1, false, false, 1),
            (1, true, false, 1),
            (2, false, false, 2),
            (1, false, true, 1),
            (1, false, false, 1),
            (1, true, false, 1),
        ]
    );
    assert_eq!(printed[0].3[0], JsValue::Bool(false));
    assert_eq!(printed[0].3[1], JsValue::Number(0.0));
    assert_eq!(printed[1].3[0], JsValue::str(""));
    assert_eq!(printed[2].3[0], JsValue::Number(0.0));
}

#[test]
fn arrays_identical_inputs() {
    let old = vec![
        JsValue::Number(0.0),
        JsValue::Number(1.0),
        JsValue::Number(2.0),
    ];
    let new = old.clone();
    let result = diff_arrays(&old, &new, &Options::new(None))
        .unwrap()
        .unwrap();
    assert_eq!(result.len(), 1);
    assert_eq!(result[0].count, 3);
    assert!(!result[0].added && !result[0].removed);
    assert_eq!(result[0].value, old);
}

/// Parses a JSON value with the library's own parser.
fn json_value(text: &str) -> JsValue {
    json_parse(&JsString::from(text)).expect("valid JSON in a test")
}
