// Copyright (c) 2009-2015, Kevin Decker <kpdecker@gmail.com>
// All rights reserved. BSD-3-Clause; see LICENSE.

//! The string helpers, and the JavaScript string and number semantics they rest on.

mod support;

use jsdiff::js::number::{number_to_string, string_to_number, to_number};
use jsdiff::js::string::JsStr;
use jsdiff::js::value::Value;
use jsdiff::util::string::{
    has_only_unix_line_endings, has_only_win_line_endings, leading_ws, longest_common_prefix,
    longest_common_suffix, maximum_overlap, remove_prefix, remove_suffix, replace_prefix,
    replace_suffix, trailing_ws,
};
use support::s;

#[test]
fn finds_the_longest_common_prefix() {
    for (first, second, expected) in [
        ("food", "foolish", "foo"),
        ("foolish", "food", "foo"),
        ("foolish", "foo", "foo"),
        ("foo", "foolish", "foo"),
        ("foo", "", ""),
        ("", "foo", ""),
        ("", "", ""),
        ("foo", "bar", ""),
    ] {
        assert_eq!(longest_common_prefix(&s(first), &s(second)), s(expected));
    }
}

#[test]
fn finds_the_longest_common_suffix() {
    for (first, second, expected) in [
        ("bumpy", "grumpy", "umpy"),
        ("grumpy", "bumpy", "umpy"),
        ("grumpy", "umpy", "umpy"),
        ("umpy", "grumpy", "umpy"),
        ("foo", "", ""),
        ("", "foo", ""),
        ("", "", ""),
        ("foo", "bar", ""),
    ] {
        assert_eq!(longest_common_suffix(&s(first), &s(second)), s(expected));
    }
}

#[test]
fn replaces_a_prefix_or_a_suffix() {
    assert_eq!(
        replace_prefix(&s("food"), &s("foo"), &s("gla")).unwrap(),
        s("glad")
    );
    assert_eq!(
        replace_prefix(&s("food"), &s(""), &s("good ")).unwrap(),
        s("good food")
    );
    assert!(replace_prefix(&s("food"), &s("drin"), &s("goo")).is_err());

    assert_eq!(
        replace_suffix(&s("bangle"), &s("gle"), &s("jo")).unwrap(),
        s("banjo")
    );
    assert_eq!(
        replace_suffix(&s("bun"), &s(""), &s("gle")).unwrap(),
        s("bungle")
    );
    assert!(replace_suffix(&s("food"), &s("ool"), &s("ondle")).is_err());
}

#[test]
fn removes_a_prefix_or_a_suffix() {
    assert_eq!(
        remove_prefix(&s("inconceivable"), &s("in")).unwrap(),
        s("conceivable")
    );
    assert_eq!(
        remove_prefix(&s("inconceivable"), &s("")).unwrap(),
        s("inconceivable")
    );
    assert!(remove_prefix(&s("food"), &s("dr")).is_err());

    assert_eq!(
        remove_suffix(&s("counterfactual"), &s("factual")).unwrap(),
        s("counter")
    );
    assert_eq!(
        remove_suffix(&s("counterfactual"), &s("")).unwrap(),
        s("counterfactual")
    );
    assert!(remove_suffix(&s("food"), &s("dr")).is_err());
}

#[test]
fn reports_the_error_of_a_prefix_that_is_not_there_with_the_quoted_strings() {
    let error = remove_prefix(&s("food"), &s("dr")).unwrap_err();
    assert_eq!(
        error.message,
        "string \"food\" doesn't start with prefix \"dr\"; this is a bug"
    );
}

#[test]
fn finds_the_maximum_overlap() {
    for (first, second, expected) in [
        ("qwertyuiop", "uiopasdfgh", "uiop"),
        ("qwertyuiop", "qwertyuiop", "qwertyuiop"),
        ("qwertyuiop", "asdfghjkl", ""),
        ("qwertyuiop", "", ""),
        ("uiopasdfgh", "qwertyuiop", ""),
        ("x   ", "  x", "  "),
        ("", "", ""),
    ] {
        assert_eq!(maximum_overlap(&s(first), &s(second)), s(expected));
    }
}

#[test]
fn finds_leading_and_trailing_whitespace() {
    let text = s("\t\u{300}  foo bar\n baz qux\t \u{300} ");
    assert_eq!(leading_ws(&text), s("\t"));
    assert_eq!(trailing_ws(&text), s(" "));
    assert_eq!(leading_ws(&s("   ")), s("   "));
    assert_eq!(trailing_ws(&s("   ")), s("   "));
    // The white space class is JavaScript's `\s`, which includes these.
    assert_eq!(
        leading_ws(&s("\u{a0}\u{feff}\u{2028}x")),
        s("\u{a0}\u{feff}\u{2028}")
    );
    // But not a zero width space.
    assert_eq!(leading_ws(&s("\u{200b}x")), s(""));
}

#[test]
fn recognizes_consistent_line_endings() {
    assert!(has_only_win_line_endings(&s("a\r\nb\r\n")));
    assert!(!has_only_win_line_endings(&s("a\r\nb\n")));
    assert!(!has_only_win_line_endings(&s("\na\r\n")));
    assert!(has_only_unix_line_endings(&s("a\nb\n")));
    assert!(!has_only_unix_line_endings(&s("a\r\nb\n")));
    assert!(!has_only_unix_line_endings(&s("ab")));
}

#[test]
fn strings_are_sequences_of_utf_16_code_units() {
    let text = JsStr::from("a\u{1f600}b");
    assert_eq!(text.len(), 4);
    assert_eq!(text.code_points().len(), 3);
    assert_eq!(text.slice(1, 2).units(), [0xd83d]);
    assert_eq!(text.to_lower_case(), text);
}

#[test]
fn to_lower_case_follows_the_unicode_default_case_conversion() {
    assert_eq!(s("ΑΣ").to_lower_case(), s("ας"));
    assert_eq!(s("ΑΣΑ").to_lower_case(), s("ασα"));
    assert_eq!(s("İ").to_lower_case(), s("i\u{307}"));
    assert_eq!(s("ẛ").to_lower_case(), s("ẛ"));
}

#[test]
fn numbers_print_as_javascript_prints_them() {
    for (value, expected) in [
        (0.0, "0"),
        (-0.0, "0"),
        (1.0, "1"),
        (-1.5, "-1.5"),
        (1e20, "100000000000000000000"),
        (1e21, "1e+21"),
        (1e-6, "0.000001"),
        (1e-7, "1e-7"),
        (0.1, "0.1"),
        (1.0 / 3.0, "0.3333333333333333"),
        (9007199254740991.0, "9007199254740991"),
        (f64::NAN, "NaN"),
        (f64::INFINITY, "Infinity"),
        (f64::NEG_INFINITY, "-Infinity"),
        (5e-324, "5e-324"),
        (1.7976931348623157e308, "1.7976931348623157e+308"),
    ] {
        assert_eq!(number_to_string(value), expected, "printing {value:?}");
    }
}

#[test]
fn strings_convert_to_numbers_as_javascript_converts_them() {
    assert_eq!(string_to_number(&s("")), 0.0);
    assert_eq!(string_to_number(&s("  12  ")), 12.0);
    assert_eq!(string_to_number(&s("0x10")), 16.0);
    assert_eq!(string_to_number(&s("1e3")), 1000.0);
    assert_eq!(string_to_number(&s("Infinity")), f64::INFINITY);
    assert!(string_to_number(&s("12px")).is_nan());
    assert!(string_to_number(&s("nan")).is_nan());
}

#[test]
fn values_convert_to_numbers_as_javascript_converts_them() {
    assert!(to_number(&Value::Undefined).unwrap().is_nan());
    assert_eq!(to_number(&Value::Null).unwrap(), 0.0);
    assert_eq!(to_number(&Value::Bool(true)).unwrap(), 1.0);
    assert_eq!(to_number(&Value::Array(vec![])).unwrap(), 0.0);
    assert_eq!(
        to_number(&Value::Array(vec![Value::Number(3.0)])).unwrap(),
        3.0
    );
    assert!(
        to_number(&Value::Array(vec![Value::Number(3.0), Value::Number(4.0)]))
            .unwrap()
            .is_nan()
    );
    assert!(
        to_number(&Value::Object(jsdiff::js::value::JsObject::new()))
            .unwrap()
            .is_nan()
    );
}
