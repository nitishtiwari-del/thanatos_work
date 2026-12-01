// Copyright (c) 2009-2015, Kevin Decker <kpdecker@gmail.com>
// All rights reserved. BSD-3-Clause; see LICENSE.

//! Sentence, CSS, JSON and array diffs, and the converters.

mod support;

use jsdiff::convert::dmp::convert_changes_to_dmp;
use jsdiff::diff::array::diff_arrays;
use jsdiff::diff::base::DiffAlgorithm;
use jsdiff::diff::character::diff_chars;
use jsdiff::diff::css::diff_css;
use jsdiff::diff::json::{canonicalize, diff_json, JSON_DIFF};
use jsdiff::diff::sentence::{diff_sentences, SENTENCE_DIFF};
use jsdiff::js::json::stringify;
use jsdiff::js::string::JsStr;
use jsdiff::js::value::{JsObject, Value};
use support::{no_options, options, s, tuples, values, xml};

fn object(entries: &[(&str, Value)]) -> Value {
    let mut object = JsObject::new();
    for (name, value) in entries {
        object.define(JsStr::from(*name), value.clone());
    }
    Value::Object(object)
}

#[test]
fn sentence_tokenizer_splits_on_whitespace_after_punctuation() {
    let tokens = SENTENCE_DIFF
        .tokenize(
            &s("Foo bar baz! Qux wibbly wobbly bla? \n\tYayayaya!Yayayaya!Ya! Yes!!!!! Blub"),
            &no_options(),
        )
        .unwrap();
    assert_eq!(
        SENTENCE_DIFF
            .remove_empty(tokens)
            .iter()
            .map(|token| token.to_rust_string())
            .collect::<Vec<String>>(),
        vec![
            "Foo bar baz!",
            " ",
            "Qux wibbly wobbly bla?",
            " \n\t",
            "Yayayaya!Yayayaya!Ya!",
            " ",
            "Yes!!!!!",
            " ",
            "Blub",
        ]
    );
    let tokens = SENTENCE_DIFF
        .tokenize(&s("! Hello there."), &no_options())
        .unwrap();
    assert_eq!(
        SENTENCE_DIFF
            .remove_empty(tokens)
            .iter()
            .map(|token| token.to_rust_string())
            .collect::<Vec<String>>(),
        vec!["!", " ", "Hello there."]
    );
    let tokens = SENTENCE_DIFF.tokenize(&s(""), &no_options()).unwrap();
    assert!(SENTENCE_DIFF.remove_empty(tokens).is_empty());
}

#[test]
fn diffs_sentences() {
    let result = diff_sentences(&s("New Value."), &s("New ValueMoreData."), &no_options())
        .unwrap()
        .unwrap();
    assert_eq!(
        xml(&result),
        "<del>New Value.</del><ins>New ValueMoreData.</ins>"
    );
}

#[test]
fn diffs_only_the_last_sentence() {
    let result = diff_sentences(
        &s("Here im. Rock you like old man."),
        &s("Here im. Rock you like hurricane."),
        &no_options(),
    )
    .unwrap()
    .unwrap();
    assert_eq!(
        xml(&result),
        "Here im. <del>Rock you like old man.</del><ins>Rock you like hurricane.</ins>"
    );
}

#[test]
fn diffs_css() {
    let result = diff_css(
        &s(".test,#value .test{margin-left:50px;margin-right:-40px}"),
        &s(".test2, #value2 .test {\nmargin-top:50px;\nmargin-right:-400px;\n}"),
        &no_options(),
    )
    .unwrap()
    .unwrap();
    assert_eq!(
        xml(&result),
        "<del>.test</del><ins>.test2</ins>,<del>#value</del> <ins>#value2 </ins>.test<ins> </ins>{\
         <del>margin-left</del><ins>\nmargin-top</ins>:50px;<ins>\n</ins>\
         margin-right:<del>-40px</del><ins>-400px;\n</ins>}"
    );
}

#[test]
fn diffs_arrays() {
    let a = Value::string("a");
    let b = Value::string("b");
    let c = Value::string("c");
    let result = diff_arrays(
        &vec![a.clone(), b.clone(), c.clone()],
        &vec![a.clone(), c.clone(), b.clone()],
        &no_options(),
    )
    .unwrap()
    .unwrap();
    assert_eq!(
        result
            .iter()
            .map(|change| (change.count as usize, change.added, change.removed))
            .collect::<Vec<_>>(),
        [
            (1, false, false),
            (1, false, true),
            (1, false, false),
            (1, true, false)
        ]
    );
}

#[test]
fn array_items_that_are_objects_compare_by_reference() {
    // `===` on objects is reference equality, and every value a request carries is freshly
    // parsed, so two structurally equal objects are never equal here.
    let old = vec![object(&[("a", Value::Number(1.0))])];
    let new = vec![object(&[("a", Value::Number(1.0))])];
    let result = diff_arrays(&old, &new, &no_options()).unwrap().unwrap();
    assert_eq!(
        result
            .iter()
            .map(|change| (change.count as usize, change.added, change.removed))
            .collect::<Vec<_>>(),
        [(1, false, true), (1, true, false)]
    );
}

#[test]
fn diffs_arrays_of_falsy_values() {
    // Example sequences from Myers 1986; `removeEmpty` keeps falsy items for arrays.
    let a = Value::Bool(false);
    let b = Value::Number(0.0);
    let c = Value::string("");
    let old = vec![
        a.clone(),
        b.clone(),
        c.clone(),
        a.clone(),
        b.clone(),
        b.clone(),
        a.clone(),
    ];
    let new = vec![
        c.clone(),
        b.clone(),
        a.clone(),
        b.clone(),
        a.clone(),
        c.clone(),
    ];
    let result = diff_arrays(&old, &new, &no_options()).unwrap().unwrap();
    assert_eq!(
        result
            .iter()
            .map(|change| (change.count as usize, change.added, change.removed))
            .collect::<Vec<_>>(),
        [
            (2, false, true),
            (1, false, false),
            (1, true, false),
            (2, false, false),
            (1, false, true),
            (1, false, false),
            (1, true, false),
        ]
    );
}

#[test]
fn diffs_arrays_of_strings_without_case() {
    let result = diff_arrays(
        &vec![Value::string("A"), Value::string("b")],
        &vec![Value::string("a"), Value::string("B")],
        &options(&[("ignoreCase", Value::Bool(true))]),
    )
    .unwrap()
    .unwrap();
    assert_eq!(result.len(), 1);
    assert_eq!(result[0].count, 2.0);
}

#[test]
fn diffing_arrays_without_strings_under_ignore_case_throws() {
    let error = diff_arrays(
        &vec![Value::Number(1.0)],
        &vec![Value::Number(2.0)],
        &options(&[("ignoreCase", Value::Bool(true))]),
    )
    .unwrap_err();
    assert_eq!(error.name.as_str(), "TypeError");
    assert_eq!(error.message, "left.toLowerCase is not a function");
}

#[test]
fn diffs_json_values() {
    let old = object(&[
        ("a", Value::Number(123.0)),
        ("b", Value::Number(456.0)),
        ("c", Value::Number(789.0)),
    ]);
    let new = object(&[("a", Value::Number(123.0)), ("b", Value::Number(456.0))]);
    let result = diff_json(&old, &new, &no_options()).unwrap().unwrap();
    assert_eq!(
        tuples(&result),
        [
            (
                3,
                false,
                false,
                "{\n  \"a\": 123,\n  \"b\": 456,\n".to_string()
            ),
            (1, false, true, "  \"c\": 789\n".to_string()),
            (1, false, false, "}".to_string()),
        ]
    );
}

#[test]
fn diffs_json_values_whose_properties_are_in_a_different_order() {
    let old = object(&[
        ("a", Value::Number(123.0)),
        ("b", Value::Number(456.0)),
        ("c", Value::Number(789.0)),
    ]);
    let new = object(&[("b", Value::Number(456.0)), ("a", Value::Number(123.0))]);
    let result = diff_json(&old, &new, &no_options()).unwrap().unwrap();
    assert_eq!(
        values(&result),
        ["{\n  \"a\": 123,\n  \"b\": 456,\n", "  \"c\": 789\n", "}"]
    );
}

#[test]
fn diffs_json_values_with_nested_structures() {
    let old = object(&[
        ("a", Value::Number(123.0)),
        (
            "c",
            Value::Array(vec![
                Value::Number(1.0),
                Value::Number(2.0),
                object(&[("foo", Value::string("bar"))]),
                Value::Number(4.0),
            ]),
        ),
    ]);
    let new = object(&[
        ("a", Value::Number(123.0)),
        (
            "c",
            Value::Array(vec![
                Value::Number(1.0),
                object(&[("foo", Value::string("bar"))]),
                Value::Number(4.0),
            ]),
        ),
    ]);
    let result = diff_json(&old, &new, &no_options()).unwrap().unwrap();
    assert_eq!(
        tuples(&result),
        [
            (
                4,
                false,
                false,
                "{\n  \"a\": 123,\n  \"c\": [\n    1,\n".to_string()
            ),
            (1, false, true, "    2,\n".to_string()),
            (
                6,
                false,
                false,
                "    {\n      \"foo\": \"bar\"\n    },\n    4\n  ]\n}".to_string()
            ),
        ]
    );
}

#[test]
fn diffs_already_stringified_json() {
    let old = s("{\n  \"a\": 123,\n  \"b\": 456,\n  \"c\": 789\n}");
    let new = s("{\n  \"a\": 123,\n  \"b\": 456\n}");
    let result = diff_json(&Value::String(old), &Value::String(new), &no_options())
        .unwrap()
        .unwrap();
    assert_eq!(
        values(&result),
        ["{\n  \"a\": 123,\n  \"b\": 456,\n", "  \"c\": 789\n", "}"]
    );
}

#[test]
fn diffs_json_with_an_undefined_replacement() {
    // A value the command cannot serialize at all leaves the diff with nothing to tokenize.
    let error = diff_json(&Value::Undefined, &Value::Number(1.0), &no_options()).unwrap_err();
    assert_eq!(error.name.as_str(), "TypeError");
    assert_eq!(
        error.message,
        "Cannot read properties of undefined (reading 'split')"
    );

    let result = diff_json(
        &Value::Undefined,
        &Value::Number(1.0),
        &options(&[("undefinedReplacement", Value::Null)]),
    )
    .unwrap()
    .unwrap();
    assert_eq!(values(&result), ["null", "1"]);
}

#[test]
fn canonicalize_sorts_the_properties_of_objects() {
    let value = object(&[
        ("b", Value::Number(456.0)),
        ("a", Value::Number(123.0)),
        ("10", Value::Number(1.0)),
        ("9", Value::Number(2.0)),
    ]);
    let canonical = canonicalize(&value).unwrap();
    // Array-index keys come first, in ascending order, then the rest in sorted order.
    assert_eq!(
        stringify(&canonical, "").unwrap().unwrap(),
        s("{\"9\":2,\"10\":1,\"a\":123,\"b\":456}")
    );
}

#[test]
fn canonicalize_drops_a_proto_property() {
    // Assigning `__proto__` sets a prototype instead of creating an own property.
    let value = object(&[
        ("__proto__", object(&[("x", Value::Number(1.0))])),
        ("b", Value::Number(2.0)),
    ]);
    let canonical = canonicalize(&value).unwrap();
    assert_eq!(stringify(&canonical, "").unwrap().unwrap(), s("{\"b\":2}"));
}

#[test]
fn canonicalize_calls_to_json_if_it_is_there() {
    // A `toJSON` that is not a function throws, as calling it would in JavaScript.
    let value = object(&[("toJSON", Value::Number(1.0))]);
    let error = canonicalize(&value).unwrap_err();
    assert_eq!(error.name.as_str(), "TypeError");
    assert_eq!(error.message, "obj.toJSON is not a function");
    // A falsy `toJSON` is left alone.
    let value = object(&[("toJSON", Value::Number(0.0))]);
    assert_eq!(
        stringify(&canonicalize(&value).unwrap(), "")
            .unwrap()
            .unwrap(),
        s("{\"toJSON\":0}")
    );
}

#[test]
fn json_lines_are_compared_ignoring_a_dangling_comma() {
    assert!(JSON_DIFF
        .equals(&s("  \"a\": 1,\n"), &s("  \"a\": 1\n"), &no_options())
        .unwrap());
    assert!(!JSON_DIFF
        .equals(&s("  \"a\": 1,"), &s("  \"a\": 1"), &no_options())
        .unwrap());
}

#[test]
fn converts_changes_to_the_diff_match_patch_format() {
    let result = diff_chars(&s("New Value  "), &s("New  ValueMoreData "), &no_options())
        .unwrap()
        .unwrap();
    assert_eq!(
        convert_changes_to_dmp(&result)
            .iter()
            .map(|change| (change.operation, change.value.to_rust_string()))
            .collect::<Vec<_>>(),
        [
            (0, "New ".to_string()),
            (1, " ".to_string()),
            (0, "Value".to_string()),
            (1, "MoreData".to_string()),
            (0, " ".to_string()),
            (-1, " ".to_string()),
        ]
    );
}

#[test]
fn converts_changes_to_xml_escaping_the_values() {
    let result = diff_chars(&s("<a>&\"x"), &s("<a>&\"y"), &no_options())
        .unwrap()
        .unwrap();
    assert_eq!(xml(&result), "&lt;a&gt;&amp;&quot;<del>x</del><ins>y</ins>");
}
