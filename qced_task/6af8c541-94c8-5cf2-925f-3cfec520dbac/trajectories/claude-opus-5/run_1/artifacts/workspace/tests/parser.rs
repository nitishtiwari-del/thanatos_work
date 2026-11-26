//! Parser tests, ported from `parser/parser_test.go`. The upstream table
//! compares syntax tree structures; here the trees are compared through their
//! textual form, which is produced by the same printing rules.

mod common;

use common::{check_table, compile_error};
use expr::file::Source;
use expr::{parser, Config};

fn printed(input: &str) -> String {
    let config = Config::new();
    match parser::parse(input, &config) {
        Ok(tree) => tree.node.to_expr_string(),
        Err(err) => err.bind(&Source::new(input)).to_string(),
    }
}

#[test]
fn parses_literals() {
    let cases: &[(&str, &str)] = &[
        ("a", "a"),
        ("\"str\"", "\"str\""),
        ("`hello\nworld`", "\"hello\\u000aworld\""),
        ("3", "3"),
        ("0xFF", "255"),
        ("0x6E", "110"),
        ("0X63", "99"),
        ("0o600", "384"),
        ("0O45", "37"),
        ("0b10", "2"),
        ("0B101", "5"),
        ("10_000_000", "10000000"),
        ("2.5", "2.5"),
        ("1e3", "1000"),
        (".5", "0.5"),
        ("true", "true"),
        ("false", "false"),
        ("nil", "nil"),
        ("b\"abc\"", "b\"abc\""),
    ];
    check_table(
        "parses_literals",
        cases
            .iter()
            .map(|(input, want)| (*input, printed(input), want.to_string())),
    );
}

#[test]
fn parses_operators_with_precedence() {
    let cases: &[(&str, &str)] = &[
        ("-a", "-a"),
        ("!a", "!a"),
        ("not a", "not a"),
        ("a + b", "a + b"),
        ("a + b * c", "a + b * c"),
        ("(a + b) * c", "(a + b) * c"),
        ("a * b + c", "a * b + c"),
        ("a ** b ** c", "a ** b ** c"),
        ("(a ** b) ** c", "(a ** b) ** c"),
        ("a - b - c", "a - b - c"),
        ("a - (b - c)", "a - (b - c)"),
        ("a and b or c", "(a and b) or c"),
        ("a or b and c", "a or (b and c)"),
        ("a == b", "a == b"),
        ("a != b", "a != b"),
        ("a in b", "a in b"),
        ("a not in b", "not (a in b)"),
        ("a matches b", "a matches b"),
        ("a not matches b", "not (a matches b)"),
        ("a contains b", "a contains b"),
        ("a startsWith b", "a startsWith b"),
        ("a endsWith b", "a endsWith b"),
        ("a..b", "a..b"),
        ("a ?? b", "a ?? b"),
        ("a ? b : c", "a ? b : c"),
        ("a ?: b", "a ? a : b"),
        ("a < b < c", "a < b && b < c"),
        ("-(-1)", "--1"),
    ];
    check_table(
        "parses_operators_with_precedence",
        cases
            .iter()
            .map(|(input, want)| (*input, printed(input), want.to_string())),
    );
}

#[test]
fn parses_members_calls_and_builtins() {
    let cases: &[(&str, &str)] = &[
        ("a.b", "a.b"),
        ("a[\"b\"]", "a.b"),
        ("a[b]", "a[b]"),
        ("a[0]", "a[0]"),
        ("a[1:2]", "a[1:2]"),
        ("a[:2]", "a[:2]"),
        ("a[1:]", "a[1:]"),
        ("a[:]", "a[:]"),
        ("a.b()", "a.b()"),
        ("a(1, 2)", "a(1, 2)"),
        ("len(a)", "len(a)"),
        ("a | len()", "len(a)"),
        ("a | filter(# > 1) | len()", "len(filter(a, # > 1))"),
        ("[1, 2]", "[1, 2]"),
        ("[]", "[]"),
        ("{a: 1}", "{a: 1}"),
        ("{\"a b\": 1}", "{\"a b\": 1}"),
        ("{(1 + 2): 3}", "{(1 + 2): 3}"),
        ("{}", "{}"),
        ("map(a, #)", "map(a, #)"),
        ("map(a, #index)", "map(a, #index)"),
        ("reduce(a, #acc + #)", "reduce(a, #acc + #)"),
        ("all(a, .b)", "all(a, .b)"),
        ("let x = 1; x", "let x = 1; x"),
        ("1; 2", "1; 2"),
        ("if a { 1 } else { 2 }", "if a { 1 } else { 2 }"),
        (
            "if a { 1 } else if b { 2 } else { 3 }",
            "if a { 1 } else if b { 2 } else { 3 }",
        ),
    ];
    check_table(
        "parses_members_calls_and_builtins",
        cases
            .iter()
            .map(|(input, want)| (*input, printed(input), want.to_string())),
    );
}

#[test]
fn parses_optional_chaining() {
    let cases: &[(&str, &str)] = &[
        ("foo?.bar.baz", "foo?.bar.baz"),
        ("foo.bar?.baz", "foo.bar?.baz"),
        ("foo?.bar?.baz", "foo?.bar?.baz"),
        ("foo?.[0]", "foo?.[0]"),
        ("!foo?.bar", "!foo?.bar"),
        ("foo ?? bar", "foo ?? bar"),
    ];
    check_table(
        "parses_optional_chaining",
        cases
            .iter()
            .map(|(input, want)| (*input, printed(input), want.to_string())),
    );
}

/// The error table of `TestParse_error`.
#[test]
fn reports_parse_errors() {
    let cases: &[(&str, &str)] = &[
        (
            "foo.",
            "unexpected end of expression (1:4)\n | foo.\n | ...^",
        ),
        ("a+", "unexpected token EOF (1:2)\n | a+\n | .^"),
        (
            "a ? (1+2) c",
            "unexpected token Identifier(\"c\") (1:11)\n | a ? (1+2) c\n | ..........^",
        ),
        (
            "[a b]",
            "unexpected token Identifier(\"b\") (1:4)\n | [a b]\n | ...^",
        ),
        (
            "foo.bar(a b)",
            "unexpected token Identifier(\"b\") (1:11)\n | foo.bar(a b)\n | ..........^",
        ),
        (
            "{-}",
            "a map key must be a quoted string, a number, a identifier, or an expression enclosed in parentheses (unexpected token Operator(\"-\")) (1:2)\n | {-}\n | .^",
        ),
        (
            "[1, 2, 3,,]",
            "unexpected token Operator(\",\") (1:10)\n | [1, 2, 3,,]\n | .........^",
        ),
        ("[,]", "unexpected token Operator(\",\") (1:2)\n | [,]\n | .^"),
        (
            "{,}",
            "a map key must be a quoted string, a number, a identifier, or an expression enclosed in parentheses (unexpected token Operator(\",\")) (1:2)\n | {,}\n | .^",
        ),
        (
            "{foo:1, bar:2, ,}",
            "unexpected token Operator(\",\") (1:16)\n | {foo:1, bar:2, ,}\n | ...............^",
        ),
        (
            "foo ?? bar || baz",
            "Operator (||) and coalesce expressions (??) cannot be mixed. Wrap either by parentheses. (1:12)\n | foo ?? bar || baz\n | ...........^",
        ),
        (
            "0b15",
            "bad number syntax: \"0b15\" (1:4)\n | 0b15\n | ...^",
        ),
        (
            "0X10G",
            "bad number syntax: \"0X10G\" (1:5)\n | 0X10G\n | ....^",
        ),
        (
            "0o1E",
            "invalid float literal: strconv.ParseFloat: parsing \"0o1E\": invalid syntax (1:4)\n | 0o1E\n | ...^",
        ),
        (
            "1E",
            "invalid float literal: strconv.ParseFloat: parsing \"1E\": invalid syntax (1:2)\n | 1E\n | .^",
        ),
        (
            "1 not == [1, 2, 5]",
            "unexpected token Operator(\"==\") (1:7)\n | 1 not == [1, 2, 5]\n | ......^",
        ),
        (
            "foo(1; 2; 3)",
            "unexpected token Operator(\";\") (1:6)\n | foo(1; 2; 3)\n | .....^",
        ),
        (
            "map(ls, 1; 2; 3)",
            "wrap predicate with brackets { and } (1:10)\n | map(ls, 1; 2; 3)\n | .........^",
        ),
        (
            "[1; 2; 3]",
            "unexpected token Operator(\";\") (1:3)\n | [1; 2; 3]\n | ..^",
        ),
        (
            "1 + if true { 2 } else { 3 }",
            "unexpected token Operator(\"if\") (1:5)\n | 1 + if true { 2 } else { 3 }\n | ....^",
        ),
        (
            "if a { 1 } else b",
            "unexpected token Identifier(\"b\") (1:17)\n | if a { 1 } else b\n | ................^",
        ),
        (
            "list | all(#,,)",
            "unexpected token Operator(\",\") (1:14)\n | list | all(#,,)\n | .............^",
        ),
        (
            "'unterminated",
            "literal not terminated (1:14)\n | 'unterminated\n | .............^",
        ),
        (
            "/* unclosed",
            "unclosed comment (1:12)\n | /* unclosed\n | ...........^",
        ),
    ];
    check_table(
        "reports_parse_errors",
        cases
            .iter()
            .map(|(input, want)| (*input, printed(input), want.to_string())),
    );
}

/// `TestNodeBudget` and `TestNodeBudgetDisabled`.
#[test]
fn enforces_the_node_budget() {
    let mut config = Config::new();
    config.max_nodes = 3;
    let err = parser::parse("1 + 1 + 1 + 1", &config).expect_err("expected a budget error");
    assert_eq!(
        err.message,
        "compilation failed: expression exceeds maximum allowed nodes"
    );

    config.max_nodes = 0;
    assert!(parser::parse("1 + 1 + 1 + 1", &config).is_ok());
}

#[test]
fn comments_are_ignored() {
    assert_eq!(printed("1 /* two */ + 2"), "1 + 2");
    assert_eq!(printed("1 + 2 // sum"), "1 + 2");
    assert_eq!(compile_error("1 + 2 // sum"), "<nil>");
}
