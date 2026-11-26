//! Tests for the lexer, ported from tests/unit_tests/test_analyzer.py.

mod common;

use common::read_test_data;
use sqlfmt::error::{Error, SqlfmtError};
use sqlfmt::mode::Mode;
use sqlfmt::tokens::{Token, TokenType};

fn parse(source: &str) -> (Vec<Token>, Vec<(usize, usize)>) {
    let mode = Mode::default();
    let mut analyzer = mode.dialect.initialize_analyzer(mode.line_length);
    let query = analyzer.parse_query(source).expect("query parses");
    let depths = query
        .lines
        .iter()
        .map(|line| line.depth(&analyzer.arena))
        .collect();
    (query.tokens(&analyzer.arena), depths)
}

#[test]
fn simple_query_parsing() {
    let (source, _) = read_test_data("unit_tests/test_analyzer/test_simple_query_parsing.sql");
    let (tokens, depths) = parse(&source);

    assert_eq!(6, depths.len());
    assert_eq!(
        vec![0, 1, 1, 1, 0, 0],
        depths.iter().map(|d| d.0).collect::<Vec<_>>()
    );
    assert_eq!(26, tokens.len());

    let expected = [
        (TokenType::UntermKeyword, "", "select", 0, 6),
        (TokenType::Newline, "", "\n", 6, 7),
        (TokenType::Name, "    ", "a_long_field_name", 7, 28),
        (TokenType::Comma, "", ",", 28, 29),
        (TokenType::Newline, "", "\n", 29, 30),
        (TokenType::Name, "    ", "another_long_field_name", 30, 57),
        (TokenType::Comma, "", ",", 57, 58),
        (TokenType::Newline, "", "\n", 58, 59),
        (TokenType::BracketOpen, "    ", "(", 59, 64),
        (TokenType::Name, "", "one_field", 64, 73),
        (TokenType::Operator, " ", "+", 73, 75),
        (TokenType::Name, " ", "another_field", 75, 89),
        (TokenType::BracketClose, "", ")", 89, 90),
        (TokenType::WordOperator, " ", "as", 90, 93),
        (TokenType::Name, " ", "c", 93, 95),
        (TokenType::Newline, "", "\n", 95, 96),
        (TokenType::UntermKeyword, "", "from", 96, 100),
        (TokenType::Name, " ", "my_schema", 100, 110),
        (TokenType::Dot, "", ".", 110, 111),
        (TokenType::QuotedName, "", "\"my_QUOTED_ table!\"", 111, 130),
        (TokenType::Newline, "", "\n", 130, 131),
        (TokenType::UntermKeyword, "", "where", 131, 136),
        (TokenType::Name, " ", "one_field", 136, 146),
        (TokenType::Operator, " ", "<", 146, 148),
        (TokenType::Name, " ", "another_field", 148, 162),
        (TokenType::Newline, "", "\n", 162, 162),
    ];
    for (i, (token_type, prefix, text, spos, epos)) in expected.into_iter().enumerate() {
        assert_eq!(
            Token::new(token_type, prefix, text, spos, epos),
            tokens[i],
            "token {i} differs"
        );
    }
}

#[test]
fn case_statement_parsing() {
    let (source, _) = read_test_data("unit_tests/test_analyzer/test_case_statement_parsing.sql");
    let (tokens, depths) = parse(&source);

    assert_eq!(
        vec![0, 1, 1, 1, 2, 2, 1, 1, 2, 2, 2, 3, 1, 1, 2, 1, 1, 1, 1, 0],
        depths.iter().map(|d| d.0).collect::<Vec<_>>()
    );
    // there are 6 case statements in the test data
    let starts = tokens
        .iter()
        .filter(|t| t.token_type == TokenType::StatementStart)
        .count();
    let ends = tokens
        .iter()
        .filter(|t| t.token_type == TokenType::StatementEnd)
        .count();
    assert_eq!(6, starts);
    assert_eq!(6, ends);
}

#[test]
fn cte_parsing() {
    let (source, _) = read_test_data("unit_tests/test_analyzer/test_cte_parsing.sql");
    let (tokens, depths) = parse(&source);

    assert_eq!(
        vec![0, 1, 0],
        depths.iter().map(|d| d.0).collect::<Vec<_>>()
    );
    assert_eq!(1, tokens.iter().filter(|t| t.token == "with").count());
}

#[test]
fn multiline_parsing() {
    let (source, _) = read_test_data("unit_tests/test_analyzer/test_multiline_parsing.sql");
    let (tokens, _) = parse(&source);

    let multiline: Vec<&Token> = tokens
        .iter()
        .filter(|t| t.token.contains('\n') && t.token_type != TokenType::Newline)
        .collect();
    assert!(!multiline.is_empty());
    for token in multiline {
        assert!(
            matches!(
                token.token_type,
                TokenType::Comment
                    | TokenType::JinjaExpression
                    | TokenType::JinjaStatement
                    | TokenType::Data
            ),
            "unexpected multiline token {token:?}"
        );
    }
}

#[test]
fn jinja_block_parsing() {
    let (source, _) = read_test_data("unit_tests/test_analyzer/test_jinja_block_parsing.sql");
    let (tokens, _) = parse(&source);

    let starts = tokens
        .iter()
        .filter(|t| t.token_type == TokenType::JinjaBlockStart)
        .count();
    let ends = tokens
        .iter()
        .filter(|t| t.token_type == TokenType::JinjaBlockEnd)
        .count();
    assert_eq!(starts, ends);
    assert!(tokens
        .iter()
        .any(|t| t.token_type == TokenType::JinjaBlockKeyword));
}

fn parse_error(source: &str) -> Error {
    let mode = Mode::default();
    let mut analyzer = mode.dialect.initialize_analyzer(mode.line_length);
    analyzer
        .parse_query(source)
        .expect_err("source should not parse")
}

#[test]
fn reports_unparseable_tokens() {
    let error = parse_error("select ‽");
    match error {
        Error::Sqlfmt(SqlfmtError::Parsing(message)) => {
            assert_eq!("Could not parse SQL at position 6: '‽'", message);
        }
        other => panic!("unexpected error {other:?}"),
    }
}

#[test]
fn reports_positions_in_characters() {
    // the ‽ is three bytes long, but the reported position counts characters
    let error = parse_error("select ‽, ‽");
    match error {
        Error::Sqlfmt(SqlfmtError::Parsing(message)) => {
            assert_eq!("Could not parse SQL at position 6: '‽, ‽'", message);
        }
        other => panic!("unexpected error {other:?}"),
    }
}

#[test]
fn reports_unmatched_brackets() {
    for (source, expected) in [
        (
            "select )",
            "Closing bracket ')' found at 6 before bracket was opened.",
        ),
        (
            "select (1]",
            "Closing bracket ']' found at 9 does not match last opened bracket '(' \
             found at 6.",
        ),
        (
            "select 1 /* unterminated",
            "Unterminated multiline token 'comment_start' started near position 11.",
        ),
        (
            "select 1 %}",
            "Encountered closing bracket '%}' at position 9, before matching opening \
             bracket. Context: %}",
        ),
    ] {
        match parse_error(source) {
            Error::Sqlfmt(SqlfmtError::Bracket(message)) => assert_eq!(expected, message),
            other => panic!("unexpected error for {source:?}: {other:?}"),
        }
    }
}
