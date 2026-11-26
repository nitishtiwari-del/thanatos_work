//! Tests for the analyzer, which use the fixtures in tests/data/unit_tests.

#[allow(dead_code)]
mod util;

use sqlfmt::dialect::Dialect;
use sqlfmt::tokens::TokenType;

/// An analyzer that uses the default dialect and line length.
fn analyzer() -> sqlfmt::analyzer::Analyzer {
    Dialect::Polyglot.initialize_analyzer(88)
}

/// The sql depth of the first node of every line of the query.
fn line_depths(query: &sqlfmt::query::Query) -> Vec<usize> {
    query
        .lines
        .iter()
        .map(|line| line.depth(&query.nodes).0)
        .collect()
}

/// The sql depth of every node of the query.
fn node_depths(query: &sqlfmt::query::Query) -> Vec<usize> {
    query
        .node_ids()
        .iter()
        .map(|id| query.nodes.get(*id).depth().0)
        .collect()
}

fn token_types(query: &sqlfmt::query::Query) -> Vec<TokenType> {
    query.tokens().into_iter().map(|t| t.token_type).collect()
}

#[test]
fn test_simple_query_parsing() {
    let (source, _) =
        util::read_test_data("unit_tests/test_analyzer/test_simple_query_parsing.sql");
    let mut a = analyzer();
    let query = a.parse_query(&source).expect("the fixture parses");

    assert_eq!(query.source_string, source);
    assert_eq!(query.lines.len(), 6);
    assert_eq!(line_depths(&query), [0, 1, 1, 1, 0, 0]);
    assert_eq!(query.tokens().len(), 26);

    let types = token_types(&query);
    assert_eq!(types[0], TokenType::UntermKeyword);
    assert_eq!(types[1], TokenType::Newline);
    assert_eq!(types[2], TokenType::Name);
    assert_eq!(types[3], TokenType::Comma);
    assert_eq!(types[4], TokenType::Newline);

    // the query starts with select
    assert_eq!(query.tokens()[0].token, "select");
    assert_eq!(query.tokens()[0].spos, 0);
    assert_eq!(query.tokens()[0].epos, 6);
}

#[test]
fn test_case_statement_parsing() {
    let (source, _) =
        util::read_test_data("unit_tests/test_analyzer/test_case_statement_parsing.sql");
    let mut a = analyzer();
    let query = a.parse_query(&source).expect("the fixture parses");

    assert_eq!(query.source_string, source);
    assert_eq!(query.lines.len(), 20);
    assert_eq!(
        line_depths(&query),
        [0, 1, 1, 1, 2, 2, 1, 1, 2, 2, 2, 3, 1, 1, 2, 1, 1, 1, 1, 0]
    );

    let types = token_types(&query);
    assert_eq!(
        types
            .iter()
            .filter(|t| **t == TokenType::StatementStart)
            .count(),
        6
    );
    assert_eq!(
        types
            .iter()
            .filter(|t| **t == TokenType::StatementEnd)
            .count(),
        6
    );
}

#[test]
fn test_cte_parsing() {
    let (source, _) = util::read_test_data("unit_tests/test_analyzer/test_cte_parsing.sql");
    let mut a = analyzer();
    let query = a.parse_query(&source).expect("the fixture parses");

    assert_eq!(query.lines.len(), 3);
    assert_eq!(line_depths(&query), [0, 1, 0]);
    assert_eq!(
        node_depths(&query),
        [0, 1, 1, 1, 1, 2, 3, 3, 3, 3, 3, 2, 3, 3, 3, 1, 1, 0, 1, 0, 1, 1]
    );
}

/// A multiline comment or jinja tag is lexed as a single token, with no comment
/// start or end tokens.
#[test]
fn test_multiline_parsing() {
    let (source, _) = util::read_test_data("unit_tests/test_analyzer/test_multiline_parsing.sql");
    let mut a = analyzer();
    let query = a.parse_query(&source).expect("the fixture parses");

    assert_eq!(query.source_string, source);
    assert!(query.lines.len() < source.split('\n').count());

    let types = token_types(&query);
    assert!(!types.contains(&TokenType::CommentStart));
    assert!(!types.contains(&TokenType::CommentEnd));

    // the four multiline comments of the fixture, in order
    let comments: Vec<_> = query.comments().to_vec();
    assert_eq!(comments.len(), 4);
    assert_eq!(
        comments[0].token.token,
        "/*\n * This is a typical multiline comment.\n * It contains newlines.\n * And even \
         /* some {% special characters %}\n * but we're not going to parse those\n*/"
    );
    assert_eq!(comments[0].token.spos, 157);
    assert_eq!(comments[0].token.epos, 310);
    assert!(comments[0].is_standalone);
    assert_eq!(comments[0].previous_node, Some(query.node_ids()[2]));

    assert_eq!(
        comments[1].token.token,
        "/* This is a multiline comment in very bad style,\n    * which starts and ends on \
         lines with other tokens.\n    */"
    );
    assert_eq!(comments[1].token.spos, 386);
    assert_eq!(comments[1].token.epos, 499);
    assert!(comments[1].is_standalone);
    assert_eq!(comments[1].previous_node, Some(query.node_ids()[17]));

    assert_eq!(
        comments[2].token.token,
        "{#\n # And this is a nice multiline jinja comment\n # that we will also handle.\n#}"
    );
    assert_eq!(comments[2].token.spos, 757);
    assert_eq!(comments[2].token.epos, 837);
    assert!(comments[2].is_standalone);
    assert_eq!(comments[2].previous_node, Some(query.node_ids()[38]));

    assert_eq!(comments[3].token.token, "/* what!?! */");
    assert_eq!(comments[3].token.spos, 860);
    assert_eq!(comments[3].token.epos, 874);
    assert!(!comments[3].is_standalone);
    assert_eq!(comments[3].previous_node, Some(query.node_ids()[42]));

    // the first token of the query is the jinja config tag
    assert_eq!(types[0], TokenType::JinjaExpression);
    assert!(types.contains(&TokenType::JinjaStatement));
}

/// The jinja blocks of the fixture are lexed as block starts, keywords, and
/// ends, in order.
#[test]
fn test_jinja_block_parsing() {
    let (source, _) = util::read_test_data("unit_tests/test_analyzer/test_jinja_block_parsing.sql");
    let mut a = analyzer();
    let query = a.parse_query(&source).expect("the fixture parses");

    assert_eq!(query.lines.len(), 22);
    let types: Vec<TokenType> = query
        .node_ids()
        .iter()
        .filter(|id| !query.nodes.is_newline(**id))
        .map(|id| query.nodes.get(*id).token.token_type)
        .collect();
    assert_eq!(
        types,
        [
            TokenType::JinjaBlockStart,   // {% macro ... %}
            TokenType::JinjaBlockStart,   // {% if contents == "foo" %}
            TokenType::JinjaBlockStart,   // {%- for _ in range(num_times * 10) %}
            TokenType::JinjaExpression,   // {{ contents }}
            TokenType::JinjaBlockEnd,     // {% endfor %}
            TokenType::JinjaBlockKeyword, // {% elif contents == "bar" %}
            TokenType::JinjaBlockStart,   // {% if num_times > 10 %}
            TokenType::JinjaBlockStart,   // {%- for _ in range(num_times * 5) %}
            TokenType::QuotedName,        // "TIMES 5!!"
            TokenType::JinjaExpression,   // {{ contents }}
            TokenType::JinjaBlockEnd,     // {% endfor %}
            TokenType::JinjaBlockKeyword, // {% else %}
            TokenType::JinjaBlockStart,   // {%- for _ in range(num_times * 2) %}
            TokenType::JinjaExpression,   // {{ contents }}
            TokenType::JinjaBlockEnd,     // {% endfor %}
            TokenType::JinjaBlockEnd,     // {% endif %}
            TokenType::JinjaBlockKeyword, // {% else %}
            TokenType::JinjaBlockStart,   // {%- for _ in range(num_times) %}
            TokenType::JinjaExpression,   // {{ contents }}
            TokenType::JinjaBlockEnd,     // {% endfor %}
            TokenType::JinjaBlockEnd,     // {% endif %}
            TokenType::JinjaBlockEnd,     // {% endmacro %}
        ]
    );
}

/// A semicolon inside a comment must not terminate an unsupported statement.
#[test]
fn test_semicolon_in_unsupported_ddl_comment() {
    for source in [
        "create TABLE a (\n    A text --test; it's a comment\n)\n",
        "create table a (x int); -- trailing; comment\n",
        "create table a (\n    x int  # hash; comment\n)\n",
        "create table a (\n    x int  /* block; comment */\n)\n",
    ] {
        let mut a = analyzer();
        let query = a.parse_query(source).expect("the source parses");
        let comment_tokens: Vec<_> = query
            .lines
            .iter()
            .flat_map(|line| line.comments.iter())
            .map(|c| c.token.token.clone())
            .collect();
        assert!(
            comment_tokens.iter().any(|t| t.contains(';')),
            "source: {source:?}"
        );
    }
}

/// A closing bracket that was never opened raises a bracket error, and an
/// unterminated multiline token raises one too.
#[test]
fn test_analyzer_errors() {
    let mut a = analyzer();
    let err = a
        .parse_query("select )\n")
        .expect_err("an unopened bracket is an error")
        .to_string();
    assert!(err.contains("before bracket was opened"), "error: {err}");

    let mut a = analyzer();
    let err = a
        .parse_query("{{\n")
        .expect_err("an unterminated multiline token is an error")
        .to_string();
    assert!(err.contains("Unterminated multiline token"), "error: {err}");

    let mut a = analyzer();
    let err = a
        .parse_query("select \n 1 ; \n )\n")
        .expect_err("an unmatched closing bracket is an error")
        .to_string();
    assert!(
        err.contains("does not match last opened bracket")
            || err.contains("before bracket was opened"),
        "error: {err}"
    );
}
