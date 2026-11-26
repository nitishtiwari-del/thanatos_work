//! Lexer tests, ported from `parser/lexer/lexer_test.go`.

mod common;

use common::check_table;
use expr::file::Source;
use expr::lexer::{self, Kind};

fn tokens(input: &str) -> Result<Vec<(Kind, String)>, String> {
    let source = Source::new(input);
    lexer::lex_all(&source, false)
        .map(|tokens| {
            tokens
                .into_iter()
                .map(|token| (token.kind, token.value))
                .collect()
        })
        .map_err(|err| err.to_string())
}

fn kinds(input: &str) -> Result<String, String> {
    tokens(input).map(|tokens| {
        tokens
            .iter()
            .map(|(kind, value)| format!("{kind:?}({value})"))
            .collect::<Vec<_>>()
            .join(" ")
    })
}

#[test]
fn lexes_every_token_kind() {
    let cases: &[(&str, &str)] = &[
        ("a", "Identifier(a) Eof()"),
        ("1", "Number(1) Eof()"),
        ("1.5", "Number(1.5) Eof()"),
        ("0x1F", "Number(0x1F) Eof()"),
        ("1_000", "Number(1_000) Eof()"),
        ("\"a\"", "String(a) Eof()"),
        ("'a'", "String(a) Eof()"),
        ("`a`", "String(a) Eof()"),
        ("b\"a\"", "Bytes(a) Eof()"),
        ("+", "Operator(+) Eof()"),
        ("-", "Operator(-) Eof()"),
        ("**", "Operator(**) Eof()"),
        ("==", "Operator(==) Eof()"),
        ("&&", "Operator(&&) Eof()"),
        ("||", "Operator(||) Eof()"),
        ("??", "Operator(??) Eof()"),
        ("?.", "Operator(?.) Eof()"),
        ("..", "Operator(..) Eof()"),
        ("::", "Operator(::) Eof()"),
        ("(", "Bracket(() Eof()"),
        ("[]", "Bracket([) Bracket(]) Eof()"),
        ("{}", "Bracket({) Bracket(}) Eof()"),
        ("and", "Operator(and) Eof()"),
        ("or", "Operator(or) Eof()"),
        ("in", "Operator(in) Eof()"),
        ("not", "Operator(not) Eof()"),
        ("not in", "Operator(not) Operator(in) Eof()"),
        ("not a", "Operator(not) Identifier(a) Eof()"),
        ("matches", "Operator(matches) Eof()"),
        ("let", "Operator(let) Eof()"),
        ("if", "Operator(if) Eof()"),
        ("else", "Operator(else) Eof()"),
        ("true", "Identifier(true) Eof()"),
        ("#", "Operator(#) Eof()"),
        ("#index", "Operator(#) Identifier(index) Eof()"),
        ("##", "Operator(##) Eof()"),
        ("1..2", "Number(1) Operator(..) Number(2) Eof()"),
        (".5", "Number(.5) Eof()"),
        ("a.b", "Identifier(a) Operator(.) Identifier(b) Eof()"),
        ("1 // comment", "Number(1) Eof()"),
        (
            "1 /* comment */ + 2",
            "Number(1) Operator(+) Number(2) Eof()",
        ),
        ("1 / 2", "Number(1) Operator(/) Number(2) Eof()"),
    ];
    check_table(
        "lexes_every_token_kind",
        cases
            .iter()
            .map(|(input, want)| (*input, kinds(input), Ok(want.to_string()))),
    );
}

#[test]
fn unescapes_string_literals() {
    let cases: &[(&str, &str)] = &[
        ("\"a\\tb\"", "a\tb"),
        ("\"a\\nb\"", "a\nb"),
        ("\"a\\\\b\"", "a\\b"),
        ("\"a\\\"b\"", "a\"b"),
        ("'a\\'b'", "a'b"),
        ("\"\\x41\"", "A"),
        ("\"\\101\"", "A"),
        ("\"\\u00e9\"", "é"),
        ("\"\\U0001F600\"", "😀"),
        ("\"\\u{1F600}\"", "😀"),
        ("`a\\nb`", "a\\nb"),
        ("`a``b`", "a`b"),
    ];
    check_table(
        "unescapes_string_literals",
        cases.iter().map(|(input, want)| {
            let got = tokens(input).map(|tokens| tokens[0].1.clone());
            (*input, got, Ok(want.to_string()))
        }),
    );
}

#[test]
fn reports_lexer_errors() {
    let cases: &[(&str, &str)] = &[
        ("\"a", "literal not terminated (1:3)\n | \"a\n | ..^"),
        ("'a", "literal not terminated (1:3)\n | 'a\n | ..^"),
        ("`a", "literal not terminated (1:3)\n | `a\n | ..^"),
        ("\"\\q\"", "invalid char escape (1:3)\n | \"\\q\"\n | ..^"),
        (
            "0b15",
            "bad number syntax: \"0b15\" (1:4)\n | 0b15\n | ...^",
        ),
        ("/* a", "unclosed comment (1:5)\n | /* a\n | ....^"),
        (
            "\u{1F600}",
            "unrecognized character: U+1F600 '\u{1F600}' (1:1)\n | \u{1F600}\n | ^",
        ),
    ];
    check_table(
        "reports_lexer_errors",
        cases
            .iter()
            .map(|(input, want)| (*input, kinds(input), Err(want.to_string()))),
    );
}

#[test]
fn treats_if_as_an_identifier_when_disabled() {
    let source = Source::new("if");
    let tokens = lexer::lex_all(&source, true).expect("lex");
    assert_eq!(tokens[0].kind, Kind::Identifier);
    let tokens = lexer::lex_all(&source, false).expect("lex");
    assert_eq!(tokens[0].kind, Kind::Operator);
}
