// Copyright (c) 2009-2015, Kevin Decker <kpdecker@gmail.com>
// All rights reserved. BSD-3-Clause; see LICENSE.

//! Character diffs.

mod support;

use jsdiff::diff::character::diff_chars;
use jsdiff::js::string::JsStr;
use jsdiff::js::value::Value;
use jsdiff::options::Options;
use support::{flags, no_options, options, s, tuples, xml, Changes};

fn chars(old: &str, new: &str, options: &Options) -> Changes {
    diff_chars(&s(old), &s(new), options).unwrap().unwrap()
}

#[test]
fn diffs_chars() {
    let result = chars("Old Value.", "New ValueMoreData.", &no_options());
    assert_eq!(
        xml(&result),
        "<del>Old</del><ins>New</ins> Value<ins>MoreData</ins>."
    );
}

#[test]
fn one_change_per_token_emits_one_change_per_character() {
    let result = chars(
        "Old Value.",
        "New ValueMoreData.",
        &flags(&["oneChangePerToken"]),
    );
    assert_eq!(result.len(), 21);
    assert_eq!(
        xml(&result),
        "<del>O</del><del>l</del><del>d</del><ins>N</ins><ins>e</ins><ins>w</ins> Value\
         <ins>M</ins><ins>o</ins><ins>r</ins><ins>e</ins><ins>D</ins><ins>a</ins><ins>t</ins>\
         <ins>a</ins>."
    );
}

#[test]
fn one_change_per_token_handles_identical_texts() {
    let result = chars(
        "foo bar baz qux",
        "foo bar baz qux",
        &flags(&["oneChangePerToken"]),
    );
    assert_eq!(
        tuples(&result),
        "foo bar baz qux"
            .chars()
            .map(|c| (1, false, false, c.to_string()))
            .collect::<Vec<_>>()
    );
}

#[test]
fn treats_a_code_point_of_two_code_units_as_one_character() {
    let result = chars("𝟘𝟙𝟚𝟛", "𝟘𝟙𝟚𝟜𝟝𝟞", &no_options());
    assert_eq!(result.len(), 3);
    assert_eq!(result[2].count, 3.0);
    assert_eq!(xml(&result), "𝟘𝟙𝟚<del>𝟛</del><ins>𝟜𝟝𝟞</ins>");
}

#[test]
fn keeps_lone_surrogates_as_their_own_characters() {
    let old = JsStr::from_units(vec![0xd834, 0x0078]);
    let new = JsStr::from_units(vec![0xdd1e, 0x0078]);
    let result = diff_chars(&old, &new, &no_options()).unwrap().unwrap();
    assert_eq!(result.len(), 3);
    assert_eq!(result[0].value.units(), [0xd834]);
    assert_eq!(result[1].value.units(), [0xdd1e]);
    assert_eq!(result[2].value, s("x"));
}

#[test]
fn ignore_case_when_there_is_no_difference() {
    let result = chars("New Value.", "New value.", &flags(&["ignoreCase"]));
    assert_eq!(xml(&result), "New value.");
}

#[test]
fn ignore_case_when_there_is_a_difference() {
    let result = chars("New Values.", "New value.", &flags(&["ignoreCase"]));
    assert_eq!(xml(&result), "New value<del>s</del>.");
}

#[test]
fn ignore_case_uses_full_unicode_case_mapping() {
    // "ΑΣ" lowercases to "ας" at the end of a word, but to "ασ" elsewhere.
    assert_eq!(
        xml(&chars("ΑΣ", "ας", &flags(&["ignoreCase"]))),
        "α<del>Σ</del><ins>ς</ins>"
    );
    assert_eq!(xml(&chars("ΑΣΑ", "ασα", &flags(&["ignoreCase"]))), "ασα");
}

#[test]
fn max_edit_length_abandons_the_diff() {
    assert!(diff_chars(
        &s("abcd"),
        &s("wxyz"),
        &options(&[("maxEditLength", Value::Number(3.0))])
    )
    .unwrap()
    .is_none());
    assert!(diff_chars(
        &s("abcd"),
        &s("wxyz"),
        &options(&[("maxEditLength", Value::Number(8.0))])
    )
    .unwrap()
    .is_some());
}

#[test]
fn max_edit_length_zero_still_accepts_identical_texts() {
    let same = diff_chars(
        &s("abc"),
        &s("abc"),
        &options(&[("maxEditLength", Value::Number(0.0))]),
    )
    .unwrap()
    .unwrap();
    assert_eq!(xml(&same), "abc");
    assert!(diff_chars(
        &s("abc"),
        &s("abd"),
        &options(&[("maxEditLength", Value::Number(0.0))])
    )
    .unwrap()
    .is_none());
}

#[test]
fn option_values_are_converted_as_javascript_converts_them() {
    // `Math.min(newLen + oldLen, options.maxEditLength)` with `ToNumber` applied to the option.
    let as_string = options(&[("maxEditLength", Value::string("0"))]);
    assert!(diff_chars(&s("ab"), &s("ba"), &as_string)
        .unwrap()
        .is_none());
    let as_array = options(&[("maxEditLength", Value::Array(vec![Value::Number(8.0)]))]);
    assert!(diff_chars(&s("ab"), &s("ba"), &as_array).unwrap().is_some());
    // `options.maxEditLength != null` is false for null, which leaves the limit alone.
    let as_null = options(&[("maxEditLength", Value::Null)]);
    assert!(diff_chars(&s("ab"), &s("ba"), &as_null).unwrap().is_some());
}

#[test]
fn diffs_empty_inputs() {
    assert!(chars("", "", &no_options()).is_empty());
    assert_eq!(xml(&chars("", "abc", &no_options())), "<ins>abc</ins>");
    assert_eq!(xml(&chars("abc", "", &no_options())), "<del>abc</del>");
}
