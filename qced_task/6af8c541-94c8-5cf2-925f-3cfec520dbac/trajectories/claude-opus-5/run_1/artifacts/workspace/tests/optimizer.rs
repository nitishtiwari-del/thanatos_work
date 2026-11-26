//! Optimizer tests, ported from the `optimizer` package tests. Each case
//! compares the textual form of the optimized syntax tree.

mod common;

use common::{check_table, eval_text, optimized_tree};

#[test]
fn folds_constants() {
    let cases: &[(&str, &str)] = &[
        ("1 + 2", "3"),
        ("1 - 2", "-1"),
        ("2 * 3", "6"),
        ("6 / 3", "2"),
        ("7 % 3", "1"),
        ("2 ** 3", "8"),
        ("1 + 2 + 3", "6"),
        ("2 * 3 + 1", "7"),
        ("1 + 2.5", "3.5"),
        ("2.5 * 2", "5"),
        ("1 / 2", "0.5"),
        ("-(1 + 2)", "-3"),
        ("+1", "1"),
        ("not true", "false"),
        ("!false", "true"),
        ("\"a\" + \"b\"", "\"ab\""),
        ("1 == 1", "true"),
        ("1 == 2", "false"),
        ("\"a\" == \"a\"", "true"),
        ("true == false", "false"),
        ("true and a", "a"),
        ("a and true", "a"),
        ("false and a", "false"),
        ("a and false", "false"),
        ("false or a", "a"),
        ("a or false", "a"),
        ("true or a", "true"),
        ("a or true", "true"),
        ("[1, 2, 3]", "[1,2,3]"),
        ("[1, \"a\", true]", "[1,\"a\",true]"),
        ("[1, a]", "[1, a]"),
    ];
    check_table(
        "folds_constants",
        cases
            .iter()
            .map(|(input, want)| (*input, optimized_tree(input), want.to_string())),
    );
}

#[test]
fn rewrites_predicate_pipelines() {
    let cases: &[(&str, &str)] = &[
        ("len(filter(a, # > 1))", "count(a, # > 1)"),
        ("filter(a, # > 1)[0]", "find(a, # > 1)"),
        ("filter(a, # > 1)[-1]", "findLast(a, # > 1)"),
        ("first(filter(a, # > 1))", "find(a, # > 1)"),
        ("last(filter(a, # > 1))", "findLast(a, # > 1)"),
        ("map(filter(a, # > 1), # * 2)", "filter(a, # > 1)"),
        (
            "map(filter(a, # > 1), #index)",
            "map(filter(a, # > 1), #index)",
        ),
        (
            "filter(filter(a, # > 1), # < 5)",
            "filter(a, # > 1 && # < 5)",
        ),
        ("sum(map(a, # * 2))", "sum(a, # * 2)"),
        ("sum(1..10)", "55"),
        ("sum(1..10, #)", "55"),
        ("sum(1..10, # * 2)", "110"),
        ("sum(1..10, # + 1)", "65"),
        ("sum(1..10, # - 1)", "45"),
        ("sum(1..10, 1 - #)", "-45"),
        ("reduce(1..10, # + #acc)", "55"),
        ("reduce(1..10, # + #acc, 5)", "60"),
        ("sum([a, b, c])", "a + (b + c)"),
        // Folding turns an array of literals into a constant first.
        ("sum([1, 2, 3])", "sum([1,2,3])"),
        ("all(a, # > 1) and all(a, # < 5)", "all(a, # > 1 and # < 5)"),
        ("any(a, # > 1) or any(a, # < 5)", "any(a, # > 1 or # < 5)"),
        (
            "none(a, # > 1) and none(a, # < 5)",
            "none(a, # > 1 or # < 5)",
        ),
        ("count(a, # > 1) > 0", "any(a, # > 1)"),
        ("count(a, # > 1) >= 1", "any(a, # > 1)"),
        ("count(a, # > 1) > 2", "count(a, # > 1) > 2"),
    ];
    check_table(
        "rewrites_predicate_pipelines",
        cases
            .iter()
            .map(|(input, want)| (*input, optimized_tree(input), want.to_string())),
    );
}

#[test]
fn rewrites_membership_tests() {
    let cases: &[(&str, &str)] = &[
        ("1 in [1, 2, 3]", "1 in {\"1\":{},\"2\":{},\"3\":{}}"),
        ("\"a\" in [\"a\", \"b\"]", "\"a\" in {\"a\":{},\"b\":{}}"),
        ("1 in 1..3", "1 >= 1 and 1 <= 3"),
        ("[1, 2] == [1, 2]", "[1,2] == [1,2]"),
    ];
    check_table(
        "rewrites_membership_tests",
        cases
            .iter()
            .map(|(input, want)| (*input, optimized_tree(input), want.to_string())),
    );
}

/// The rewrites must not change what an expression evaluates to.
#[test]
fn rewrites_preserve_results() {
    let cases: &[(&str, &str)] = &[
        ("len(filter([1, 2, 3], # > 1))", "2"),
        ("filter([1, 2, 3], # > 1)[0]", "2"),
        ("filter([1, 2, 3], # > 1)[-1]", "3"),
        ("first(filter([1, 2, 3], # > 5))", "<nil>"),
        ("last(filter([1, 2, 3], # > 5))", "<nil>"),
        ("map(filter([1, 2, 3], # > 1), # * 2)", "[4 6]"),
        ("sum(map([1, 2, 3], # * 2))", "12"),
        ("sum(1..10)", "55"),
        ("reduce(1..10, # + #acc)", "55"),
        ("sum([1, 2, 3])", "6"),
        ("count([1, 2, 3], # > 1) > 0", "true"),
        ("count([1, 2, 3, 4, 5], # > 1) > 2", "true"),
        ("count([1, 2, 3, 4, 5], # > 1) < 2", "false"),
        ("1 in [1, 2, 3]", "true"),
        ("4 in [1, 2, 3]", "false"),
        ("\"a\" in [\"a\"]", "true"),
        ("2 in 1..3", "true"),
        ("all([1, 2], # > 0) and all([1, 2], # < 5)", "true"),
        ("none([1, 2], # > 5) and none([1, 2], # < 0)", "true"),
    ];
    check_table(
        "rewrites_preserve_results",
        cases
            .iter()
            .map(|(input, want)| (*input, eval_text(input), Ok(want.to_string()))),
    );
}

#[test]
fn reports_constant_division_by_zero() {
    assert_eq!(
        common::compile_error("1 % 0"),
        "integer divide by zero (1:3)\n | 1 % 0\n | ..^"
    );
}
