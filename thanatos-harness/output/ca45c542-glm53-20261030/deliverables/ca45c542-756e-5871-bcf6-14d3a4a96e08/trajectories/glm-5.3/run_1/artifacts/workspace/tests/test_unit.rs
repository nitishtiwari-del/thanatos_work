//! Unit tests for the internals: the analyzer, nodes, lines, and the operator
//! precedence, using the library's public api.

#[allow(dead_code)]
mod util;

use sqlfmt::analyzer::Analyzer;
use sqlfmt::dialect::Dialect;
use sqlfmt::operator_precedence::OperatorPrecedence;
use sqlfmt::tokens::TokenType;

/// An analyzer that uses the default dialect and line length.
fn default_analyzer() -> Analyzer {
    Dialect::Polyglot.initialize_analyzer(88)
}

/// The id of the first node whose value is `value`.
fn find_node(query: &sqlfmt::query::Query, value: &str) -> usize {
    query
        .nodes
        .nodes
        .iter()
        .position(|n| n.value == value)
        .unwrap_or_else(|| panic!("no node with value {value:?}"))
}

#[test]
fn test_tiers_sorted() {
    let tiers = sqlfmt::operator_precedence::tiers();
    let mut sorted = tiers.clone();
    sorted.sort();
    assert_eq!(tiers, sorted);
}

#[test]
fn test_operator_precedence() {
    for (source_string, expected) in [
        ("::", OperatorPrecedence::DoubleColon),
        ("as", OperatorPrecedence::As),
        ("over", OperatorPrecedence::OtherTight),
        ("^", OperatorPrecedence::Exponent),
        ("/", OperatorPrecedence::Multiplication),
        ("%", OperatorPrecedence::Multiplication),
        ("%%", OperatorPrecedence::Multiplication),
        ("+", OperatorPrecedence::Addition),
        ("-", OperatorPrecedence::Addition),
        ("in", OperatorPrecedence::Membership),
        ("not in", OperatorPrecedence::Membership),
        ("like", OperatorPrecedence::Membership),
        ("not like", OperatorPrecedence::Membership),
        ("similar to", OperatorPrecedence::Membership),
        ("between", OperatorPrecedence::Membership),
        ("=", OperatorPrecedence::Comparators),
        ("<=", OperatorPrecedence::Comparators),
        (">=", OperatorPrecedence::Comparators),
        ("<", OperatorPrecedence::Comparators),
        (">", OperatorPrecedence::Comparators),
        ("<>", OperatorPrecedence::Comparators),
        ("!=", OperatorPrecedence::Comparators),
        ("is", OperatorPrecedence::Presence),
        ("notnull", OperatorPrecedence::Presence),
        ("not", OperatorPrecedence::BoolNot),
        ("and", OperatorPrecedence::BoolAnd),
        ("or", OperatorPrecedence::BoolOr),
        ("||/", OperatorPrecedence::Other),
        ("<@", OperatorPrecedence::Other),
        ("exists", OperatorPrecedence::Other),
    ] {
        let mut analyzer = default_analyzer();
        let query = analyzer
            .parse_query(source_string)
            .expect("the source string parses");
        let precedence = OperatorPrecedence::from_node(&query.nodes, 0);
        assert_eq!(precedence, expected, "source: {source_string:?}");
    }
}

/// An operator in a longer expression has the same precedence.
#[test]
fn test_operator_precedence_in_context() {
    for (source_string, expected_value, expected) in [
        ("select 1 + 1\n", "+", OperatorPrecedence::Addition),
        (
            "select a from b where x = 1 and y = 2\n",
            "and",
            OperatorPrecedence::BoolAnd,
        ),
        (
            "select a from b where x between 1 and 2\n",
            "between",
            OperatorPrecedence::Membership,
        ),
    ] {
        let mut analyzer = default_analyzer();
        let query = analyzer
            .parse_query(source_string)
            .expect("the source string parses");
        let node = find_node(&query, expected_value);
        let precedence = OperatorPrecedence::from_node(&query.nodes, node);
        assert_eq!(
            precedence, expected,
            "source: {source_string:?}, node {expected_value:?}"
        );
    }
}

/// The "between" operator is only the keyword itself, and the lexer lowercases
/// keywords, so a differently-cased or compound name is not a between operator.
#[test]
fn test_is_the_between_operator() {
    for (source, result) in [
        ("select 1 between 2 and 3\n", true),
        ("select 1 between_test 2\n", false),
        ("select 1 test_between 2\n", false),
    ] {
        let mut analyzer = default_analyzer();
        let query = analyzer
            .parse_query(source)
            .expect("the source string parses");
        if let Some(node) = query.nodes.nodes.iter().position(|n| n.value == "between") {
            assert_eq!(
                query.nodes.is_the_between_operator(node),
                result,
                "source: {source:?}"
            );
        } else {
            assert!(!result, "source: {source:?} has no between operator");
        }
    }
}

/// A square bracket that follows a name is a bracket operator.
#[test]
fn test_is_square_bracket_operator() {
    for (source_string, result) in [
        ("select arr[1]\n", true),
        ("select my_table.my_array[1]\n", true),
        ("select f(a)[1]\n", true),
        ("select [1, 2, 3]\n", false),
        ("select myfunc([1])[1]\n", true),
    ] {
        let mut analyzer = default_analyzer();
        let query = analyzer
            .parse_query(source_string)
            .expect("the source string parses");
        let node = query
            .nodes
            .nodes
            .iter()
            .rposition(|n| n.value == "[")
            .expect("the source contains a bracket");
        assert_eq!(
            query.nodes.is_bracket_operator(node),
            result,
            "source: {source_string:?}"
        );
    }
}

/// A paren that follows a closing angle bracket is a bracket operator.
#[test]
fn test_is_paren_bracket_operator() {
    for (source_string, result) in [("select struct<int64>(1)\n", true), ("select (1)\n", false)] {
        let mut analyzer = default_analyzer();
        let query = analyzer
            .parse_query(source_string)
            .expect("the source string parses");
        // the last paren in the query follows the closing angle bracket
        let node = query
            .nodes
            .nodes
            .iter()
            .rposition(|n| n.value == "(")
            .expect("the source contains a paren");
        assert_eq!(
            query.nodes.is_bracket_operator(node),
            result,
            "source: {source_string:?}"
        );
    }
}

/// A star is the multiplication operator unless it follows a keyword or comma.
#[test]
fn test_is_multiplication_star() {
    for (source_string, result) in [
        ("select a * b\n", true),
        ("select *\n", false),
        ("select a, *b\n", false),
        ("select a.b.*\n", false),
    ] {
        let mut analyzer = default_analyzer();
        let query = analyzer
            .parse_query(source_string)
            .expect("the source string parses");
        let node = find_node(&query, "*");
        assert_eq!(
            query.nodes.is_multiplication_star(node),
            result,
            "source: {source_string:?}"
        );
    }
}

/// The "and" that follows a "between" operator binds tightly.
#[test]
fn test_is_the_and_after_the_between_operator() {
    let (source, _) =
        util::read_test_data("unit_tests/test_node/test_is_the_and_after_the_between_operator.sql");
    let mut analyzer = default_analyzer();
    let query = analyzer.parse_query(&source).expect("the fixture parses");

    let and_nodes: Vec<usize> = query
        .nodes
        .nodes
        .iter()
        .enumerate()
        .filter(|(_, n)| n.token.token_type == TokenType::BooleanOperator)
        .map(|(i, _)| i)
        .collect();
    assert!(!and_nodes.is_empty(), "the fixture contains and operators");

    // the ands alternate: the ones that join boolean expressions are not the
    // and of a between operator; the ones that end a between expression are
    for (idx, node) in and_nodes.iter().enumerate() {
        let expected = idx % 2 == 1;
        assert_eq!(
            query.nodes.is_the_and_after_the_between_operator(*node),
            expected,
            "node {node}"
        );
    }

    // no other node is the and of a between operator
    let other_nodes: Vec<usize> = query
        .nodes
        .nodes
        .iter()
        .enumerate()
        .filter(|(_, n)| n.token.token_type != TokenType::BooleanOperator)
        .map(|(i, _)| i)
        .collect();
    assert!(other_nodes
        .iter()
        .all(|node| !query.nodes.is_the_and_after_the_between_operator(*node)));
}

/// The depth of a node is the number of open brackets and jinja blocks that
/// contain it.
#[test]
fn test_node_depth() {
    let mut analyzer = default_analyzer();
    let query = analyzer
        .parse_query("select a\n")
        .expect("the source string parses");
    assert_eq!(query.nodes.nodes[0].depth(), (0, 0));

    let mut analyzer = default_analyzer();
    let query = analyzer
        .parse_query("select a from (select b)\n")
        .expect("the source string parses");
    let paren = find_node(&query, "(");
    assert_eq!(query.nodes.nodes[paren].depth(), (1, 0));
    // the inner select is one bracket deeper
    let inner = query
        .nodes
        .nodes
        .iter()
        .rposition(|n| n.value == "select")
        .expect("the source contains a second select");
    assert_eq!(query.nodes.nodes[inner].depth(), (2, 0));
}

/// A quoted name is lexed as a single token, even with escapes.
#[test]
fn test_quoted_names() {
    for (source, expected_value) in [
        ("select 'a'\n", "'a'"),
        ("select 'it''s'\n", "'it''s'"),
        ("select \"double\"\n", "\"double\""),
        ("select `backtick`\n", "`backtick`"),
        ("select $tag$dollar$tag$\n", "$tag$dollar$tag$"),
        ("select $$nested dollar$$\n", "$$nested dollar$$"),
    ] {
        let mut analyzer = default_analyzer();
        let query = analyzer
            .parse_query(source)
            .unwrap_or_else(|e| panic!("could not parse {source:?}: {e}"));
        assert_eq!(
            query.nodes.nodes[1].value, expected_value,
            "source: {source:?}"
        );
        assert_eq!(query.nodes.nodes[1].token.token_type, TokenType::QuotedName);
    }
}

/// A comment is lexed as a comment token.
#[test]
fn test_comments() {
    let mut analyzer = default_analyzer();
    let query = analyzer
        .parse_query("select 1 -- a comment\n")
        .expect("the source string parses");
    assert_eq!(query.lines[0].comments.len(), 1);
    let comment = &query.lines[0].comments[0];
    assert_eq!(comment.token.token, "-- a comment");
    // the comment follows nodes, so it is rendered inline
    assert!(!comment.is_standalone);
    assert!(comment.is_inline());
    assert_eq!(comment.body(&query.nodes), "a comment");

    // a comment on its own line is standalone
    let mut analyzer = default_analyzer();
    let query = analyzer
        .parse_query("-- a standalone comment\nselect 1\n")
        .expect("the source string parses");
    let comment = &query.lines[0].comments[0];
    assert!(comment.is_standalone);
    assert!(!comment.is_inline());
}

/// A double-slash comment is rewritten to the standard marker.
#[test]
fn test_double_slash_comment_marker() {
    let mut analyzer = default_analyzer();
    let query = analyzer
        .parse_query("select 1 // a comment\n")
        .expect("the source string parses");
    let comment = &query.lines[0].comments[0];
    assert_eq!(comment.rendered(&query.nodes), "-- a comment");
}

/// Long standalone comments are wrapped onto multiple lines.
#[test]
fn test_long_comment_is_wrapped() {
    let mut analyzer = default_analyzer();
    let source = format!("-- {}\n", "a very long comment ".repeat(20));
    let query = analyzer
        .parse_query(&source)
        .expect("the source string parses");
    let comment = &query.lines[0].comments[0];
    let rendered = comment.render_standalone(&query.nodes, 88, "");
    let longest = rendered
        .lines()
        .map(|l| l.chars().count())
        .max()
        .unwrap_or(0);
    assert!(
        longest <= 88,
        "the wrapped comment is {longest} chars:\n{rendered}"
    );
    assert!(rendered.lines().count() > 1, "the comment should wrap");
}
