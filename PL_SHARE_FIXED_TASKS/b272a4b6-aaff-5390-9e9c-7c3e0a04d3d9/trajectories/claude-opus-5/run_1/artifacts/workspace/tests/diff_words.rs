// Copyright (c) 2009-2015, Kevin Decker <kpdecker@gmail.com>
// All rights reserved. BSD-3-Clause; see LICENSE.

//! Word diffs, with and without white space.

mod support;

use jsdiff::diff::base::DiffAlgorithm;
use jsdiff::diff::word::{diff_words, diff_words_with_space, WORD_DIFF};
use jsdiff::js::value::Value;
use jsdiff::options::Options;
use support::{flags, no_options, options, s, tuples, values, xml, Changes};

fn words(old: &str, new: &str, options: &Options) -> Changes {
    diff_words(&s(old), &s(new), options).unwrap().unwrap()
}

fn with_space(old: &str, new: &str, options: &Options) -> Changes {
    diff_words_with_space(&s(old), &s(new), options)
        .unwrap()
        .unwrap()
}

fn tokenize(text: &str) -> Vec<String> {
    WORD_DIFF
        .tokenize(&s(text), &no_options())
        .unwrap()
        .iter()
        .map(|token| token.to_rust_string())
        .collect()
}

#[test]
fn tokenize_gives_each_word_and_punctuation_mark_its_own_token() {
    let text = "foo bar baz jurídica wir üben    bla\t\t \txyzáxyz  \n\n\n  animá-los\r\n\r\n\
                (wibbly wobbly)().";
    assert_eq!(
        tokenize(text),
        vec![
            "foo ",
            " bar ",
            " baz ",
            " jurídica ",
            " wir ",
            " üben    ",
            "    bla\t\t \t",
            "\t\t \txyzáxyz  \n\n\n  ",
            "  \n\n\n  animá",
            "-",
            "los\r\n\r\n",
            "\r\n\r\n(",
            "wibbly ",
            " wobbly",
            ")",
            "(",
            ")",
            ".",
        ]
    );
}

#[test]
fn tokenize_treats_numbers_as_part_of_a_word() {
    assert_eq!(
        tokenize("Tea Too, also known as T2, had revenue of 57m AUD in 2012-13."),
        vec![
            "Tea ",
            " Too",
            ", ",
            " also ",
            " known ",
            " as ",
            " T2",
            ", ",
            " had ",
            " revenue ",
            " of ",
            " 57m ",
            " AUD ",
            " in ",
            " 2012",
            "-",
            "13",
            ".",
        ]
    );
}

#[test]
fn tokenize_handles_the_latin_1_supplement_the_way_we_expect() {
    // Soft hyphens are part of a word, while the multiplication, division, currency, section and
    // trademark signs and fractions are punctuation.
    assert_eq!(
        tokenize(
            "My daugh\u{ad}ter, Am\u{e9}lie, is 1½ years old and works for Google® for £6 \
                  per hour"
        ),
        vec![
            "My ",
            " daugh\u{ad}ter",
            ", ",
            " Am\u{e9}lie",
            ", ",
            " is ",
            " 1",
            "½ ",
            " years ",
            " old ",
            " and ",
            " works ",
            " for ",
            " Google",
            "® ",
            " for ",
            " £",
            "6 ",
            " per ",
            " hour",
        ]
    );
}

#[test]
fn ignores_whitespace_changes_between_unchanged_tokens() {
    assert_eq!(
        xml(&words("New    Value", "New \n \t Value", &no_options())),
        "New \n \t Value"
    );
}

#[test]
fn keeps_whitespace_bordering_changed_tokens() {
    // add and delete at the end of the text
    assert_eq!(
        xml(&words("New Value  ", "New  ValueMoreData ", &no_options())),
        "New <del>Value  </del><ins> ValueMoreData </ins>"
    );
    // add and delete in the middle of the text
    assert_eq!(
        xml(&words(
            "New Value End",
            "New  ValueMoreData End",
            &no_options()
        )),
        "New <del>Value</del><ins> ValueMoreData</ins> End"
    );
    // add and delete at the start of the text
    assert_eq!(
        xml(&words("\tValue End", " ValueMoreData   End", &no_options())),
        "<del>\tValue</del><ins> ValueMoreData  </ins> End"
    );
    // add at the start of the text
    assert_eq!(
        xml(&words("\t Value", "More  Value", &no_options())),
        "<ins>More  </ins>Value"
    );
    // delete at the start of the text
    assert_eq!(
        xml(&words("More  Value", "\t Value", &no_options())),
        "<del>More  </del>\t Value"
    );
    // add in the middle of the text
    assert_eq!(
        xml(&words("Even Value", "Even    More    Value", &no_options())),
        "Even    <ins>More    </ins>Value"
    );
    // delete in the middle of the text
    assert_eq!(
        xml(&words("Even    More    Value", "Even Value", &no_options())),
        "Even <del>   More    </del>Value"
    );
    assert_eq!(
        xml(&words("foo\nbar baz", "foo baz", &no_options())),
        "foo<del>\nbar</del> baz"
    );
    assert_eq!(
        xml(&words("foo bar baz", "foo baz", &no_options())),
        "foo <del>bar </del>baz"
    );
    assert_eq!(
        xml(&words("foo\nbar baz", "foo\n baz", &no_options())),
        "foo\n<del>bar</del> baz"
    );
    // add at the end of the text
    assert_eq!(
        xml(&words("Foo\n", "Foo Bar\n", &no_options())),
        "Foo <ins>Bar\n</ins>"
    );
    // delete at the end of the text
    assert_eq!(
        xml(&words("Foo   Bar", "Foo ", &no_options())),
        "Foo <del>  Bar</del>"
    );
}

#[test]
fn skips_the_whitespace_cleanup_in_one_change_per_token_mode() {
    assert_eq!(
        xml(&words("Foo Bar", "Foo Baz", &flags(&["oneChangePerToken"]))),
        "Foo <del> Bar</del><ins> Baz</ins>"
    );
}

#[test]
fn respects_ignore_case() {
    assert_eq!(
        xml(&words(
            "foo bar baz",
            "FOO BAR QUX",
            &flags(&["ignoreCase"])
        )),
        "FOO BAR <del>baz</del><ins>QUX</ins>"
    );
}

#[test]
fn treats_punctuation_characters_as_tokens() {
    assert_eq!(
        xml(&words(
            "New:Value:Test",
            "New,Value,More,Data ",
            &no_options()
        )),
        "New<del>:</del><ins>,</ins>Value<del>:Test</del><ins>,More,Data </ins>"
    );
}

#[test]
fn counts_tokens() {
    assert_eq!(
        tuples(&words("foo", "foo", &no_options())),
        [(1, false, false, "foo".to_string())]
    );
    assert_eq!(
        tuples(&words("foo bar", "foo bar", &no_options())),
        [(2, false, false, "foo bar".to_string())]
    );
    assert_eq!(
        tuples(&words("foo bar", "", &no_options())),
        [(2, false, true, "foo bar".to_string())]
    );
    assert_eq!(
        tuples(&words("", "foo bar", &no_options())),
        [(2, true, false, "foo bar".to_string())]
    );
}

#[test]
fn ignores_whitespace() {
    for (old, new, expected) in [
        ("hase igel fuchs", "hase igel fuchs", "hase igel fuchs"),
        ("hase igel fuchs", "hase igel fuchs\n", "hase igel fuchs\n"),
        ("hase igel fuchs\n", "hase igel fuchs", "hase igel fuchs"),
        ("hase igel fuchs", "hase igel\nfuchs", "hase igel\nfuchs"),
        ("hase igel\nfuchs", "hase igel fuchs", "hase igel fuchs"),
    ] {
        assert_eq!(
            tuples(&words(old, new, &no_options())),
            [(3, false, false, expected.to_string())]
        );
    }
}

#[test]
fn diffs_text_that_is_only_whitespace() {
    assert_eq!(xml(&words("", " ", &no_options())), "<ins> </ins>");
    assert_eq!(xml(&words(" ", "", &no_options())), "<del> </del>");
    assert_eq!(values(&words("  ", " ", &no_options())), [" "]);
}

#[test]
fn ignore_whitespace_false_calls_diff_words_with_space() {
    let result = words(
        "foo bar",
        "foo\tbar",
        &options(&[("ignoreWhitespace", Value::Bool(false))]),
    );
    assert_eq!(xml(&result), "foo<del> </del><ins>\t</ins>bar");
}

#[test]
fn with_space_diffs_whitespace() {
    assert_eq!(
        xml(&with_space(
            "New Value",
            "New  ValueMoreData",
            &no_options()
        )),
        "New<del> Value</del><ins>  ValueMoreData</ins>"
    );
    assert_eq!(
        xml(&with_space(
            "New Value  ",
            "New  ValueMoreData ",
            &no_options()
        )),
        "New<del> Value</del>  <ins>ValueMoreData </ins>"
    );
}

#[test]
fn with_space_inserts_values_in_brackets_and_quotes() {
    assert_eq!(
        xml(&with_space("()", "(word)", &no_options())),
        "(<ins>word</ins>)"
    );
    assert_eq!(
        xml(&with_space("[]", "[word]", &no_options())),
        "[<ins>word</ins>]"
    );
    assert_eq!(
        xml(&with_space("{}", "{word}", &no_options())),
        "{<ins>word</ins>}"
    );
    assert_eq!(
        xml(&with_space("''", "'word'", &no_options())),
        "'<ins>word</ins>'"
    );
    assert_eq!(
        xml(&with_space("\"\"", "\"word\"", &no_options())),
        "&quot;<ins>word</ins>&quot;"
    );
}

#[test]
fn with_space_treats_each_newline_as_its_own_token() {
    assert_eq!(
        xml(&with_space("foo\nbar", "foo\n\n\nbar", &no_options())),
        "foo\n<ins>\n\n</ins>bar"
    );
    assert_eq!(
        xml(&with_space("A\n\nB\n", "A\nB\n", &no_options())),
        "A\n<del>\n</del>B\n"
    );
    assert_eq!(
        xml(&with_space(
            "foo\r\nbar",
            "foo  \r\n\r\n\r\nbar",
            &no_options()
        )),
        "foo<ins>  </ins>\r\n<ins>\r\n\r\n</ins>bar"
    );
    assert_eq!(
        xml(&with_space("A\r\n\r\nB\r\n", "A\r\nB\r\n", &no_options())),
        "A\r\n<del>\r\n</del>B\r\n"
    );
}

#[test]
fn with_space_diffs_when_there_is_no_anchor_value() {
    assert_eq!(
        xml(&with_space(
            "New Value New Value",
            "Value Value New New",
            &no_options()
        )),
        "<del>New</del><ins>Value</ins> Value New <del>Value</del><ins>New</ins>"
    );
}

#[test]
fn with_space_respects_ignore_case() {
    assert_eq!(
        xml(&with_space(
            "new value",
            "New  ValueMoreData",
            &flags(&["ignoreCase"])
        )),
        "New<del> value</del><ins>  ValueMoreData</ins>"
    );
    assert_eq!(
        xml(&with_space(
            "new value",
            "New Value",
            &flags(&["ignoreCase"])
        )),
        "New Value"
    );
}

#[test]
fn with_space_handles_empty_inputs() {
    assert!(with_space("", "", &no_options()).is_empty());
}
