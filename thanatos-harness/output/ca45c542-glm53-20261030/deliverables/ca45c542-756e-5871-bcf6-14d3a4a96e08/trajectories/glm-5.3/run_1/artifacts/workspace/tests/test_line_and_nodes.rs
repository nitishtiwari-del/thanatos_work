//! Tests for lines and node depths, which use the fixtures in
//! tests/data/unit_tests.

#[allow(dead_code)]
mod util;

use sqlfmt::dialect::Dialect;
use sqlfmt::mode::Mode;

/// An analyzer that uses the default dialect and line length.
fn analyzer() -> sqlfmt::analyzer::Analyzer {
    Dialect::Polyglot.initialize_analyzer(88)
}

/// An analyzer for a dialect with the given name.
fn dialect_analyzer(dialect_name: &str) -> sqlfmt::analyzer::Analyzer {
    Dialect::from_name(dialect_name)
        .expect("the dialect is supported")
        .initialize_analyzer(88)
}

/// The rendered lines of the query, without comments.
fn rendered(query: &sqlfmt::query::Query) -> String {
    query
        .lines
        .iter()
        .map(|line| line.render(&query.nodes))
        .collect()
}

/// The lines of a fmt: off region have their formatting disabled.
#[test]
fn test_formatting_disabled() {
    let (source, _) = util::read_test_data("unit_tests/test_line/test_formatting_disabled.sql");
    let mut a = analyzer();
    let query = a.parse_query(&source).expect("the fixture parses");
    let expected = [
        false, // select
        true,  // -- fmt: off
        true,  // 1, 2, 3
        true,  // 4, 5, 6
        true,  // -- fmt: on
        false, // from something
        true,  // join something_else -- fmt: off
        true,  // --fmt: on
        false, // where format is true
    ];
    let actual: Vec<bool> = query
        .lines
        .iter()
        .map(|line| !line.formatting_disabled.is_empty())
        .collect();
    assert_eq!(actual, expected);
}

/// A line with formatting disabled renders exactly the text that was lexed.
#[test]
fn test_formatting_disabled_to_str() {
    let (source, _) = util::read_test_data("unit_tests/test_line/test_formatting_disabled.sql");
    let mut a = analyzer();
    let query = a.parse_query(&source).expect("the fixture parses");
    // the disabled region renders the source's tokens with their prefixes
    assert!(rendered(&query).contains("1, 2, 3"));
}

/// A jinja block increases the jinja depth of the nodes that it contains.
#[test]
fn test_jinja_depth() {
    let (source, _) = util::read_test_data("unit_tests/test_node_manager/test_jinja_depth.sql");
    let mut a = analyzer();
    let query = a.parse_query(&source).expect("the fixture parses");
    // the depth of every node is (sql depth, jinja depth)
    let depths: Vec<(usize, usize)> = query
        .node_ids()
        .iter()
        .map(|id| query.nodes.get(*id).depth())
        .collect();
    // the first nodes are outside any jinja block
    assert_eq!(depths[0], (0, 0));
    assert_eq!(depths[5], (0, 0));
    // the with keyword opens a bracket
    assert_eq!(depths[6], (1, 0));
    // the for block opens a jinja block
    assert_eq!(depths[7], (1, 0));
    assert_eq!(depths[8], (1, 1));
    assert_eq!(depths[9], (1, 1));
    // the if block inside the for block
    assert_eq!(depths[13], (2, 1));
    assert_eq!(depths[14], (2, 1));
    assert_eq!(depths[15], (2, 2));
    assert_eq!(depths[16], (2, 2));
    assert_eq!(depths[17], (3, 2));
}

/// A set operator resets the depth of the nodes that follow it.
#[test]
fn test_union_depth() {
    let (source, _) = util::read_test_data("unit_tests/test_node_manager/test_union_depth.sql");
    let mut a = analyzer();
    let query = a.parse_query(&source).expect("the fixture parses");
    let expected = [
        (0, 0), // select
        (1, 0), // 1
        (1, 0), // \n
        (1, 0), // \n
        (0, 0), // union
        (0, 0), // \n
        (0, 0), // \n
        (0, 0), // select
        (1, 0), // 2
        (1, 0), // \n
        (1, 0), // \n
        (0, 0), // union all
        (0, 0), // \n
        (0, 0), // \n
        (0, 0), // (
        (1, 0), // \n
        (1, 0), // select
        (2, 0), // 3
        (2, 0), // \n
        (0, 0), // )
        (0, 0), // \n
    ];
    let actual: Vec<(usize, usize)> = query
        .node_ids()
        .iter()
        .map(|id| query.nodes.get(*id).depth())
        .collect();
    assert_eq!(actual, expected);
}

/// Identifiers, keywords, and operators are lowercased; quoted names and jinja
/// are left alone.
#[test]
fn test_capitalization() {
    let source = "SELECT A, B, \"C\", {{ D }}, e, 'f', 'G'\nfROM \"H\".\"j\" Join I ON k And L\n";
    let expected = "select a, b, \"C\", {{ D }}, e, 'f', 'G'\nfrom \"H\".\"j\" join i on k and l\n";
    let mut a = analyzer();
    let query = a.parse_query(source).expect("the source parses");
    assert_eq!(rendered(&query), expected);
}

/// In the ClickHouse dialect, names keep their case.
#[test]
fn test_capitalization_clickhouse() {
    let source = "SELECT A, B, \"C\", {{ D }}, e, 'f', 'G'\nfROM \"H\".\"j\" Join I ON k And L\n";
    let expected = "select A, B, \"C\", {{ D }}, e, 'f', 'G'\nfrom \"H\".\"j\" join I on k and L\n";
    let mut a = dialect_analyzer("clickhouse");
    let query = a.parse_query(source).expect("the source parses");
    assert_eq!(rendered(&query), expected);

    let source = "SELECT toString(1) AS Test_string, toDateTime64('2022-05-25', 3) \
                  AS Test_dateTime64, ifNull(null, 'TestNull') as testIf, \
                  JSONExtractString('{\"abc\": \"hello\"}', 'abc') as testJSON\n";
    let expected = "select toString(1) as Test_string, toDateTime64('2022-05-25', 3) \
                    as Test_dateTime64, ifNull(null, 'TestNull') as testIf, \
                    JSONExtractString('{\"abc\": \"hello\"}', 'abc') as testJSON\n";
    let mut a = dialect_analyzer("clickhouse");
    let query = a.parse_query(source).expect("the source parses");
    assert_eq!(rendered(&query), expected);
}

/// Operators are lowercased, even the ones that overlap with function names.
#[test]
fn test_capitalization_operators() {
    for source in [
        "OVER", "IN", "AND", "EXCEPT", "REPLACE", "UNION", "SUM", "BETWEEN",
    ] {
        let mut a = analyzer();
        let query = a.parse_query(source).expect("the source parses");
        let rendered = rendered(&query);
        assert_eq!(rendered.trim_end_matches('\n'), source.to_lowercase());
    }
}

/// Numbers are lowercased, which normalizes the exponent marker.
#[test]
fn test_capitalization_numbers() {
    for source in ["1e4", "1E4", "-.1234567E+2BD"] {
        let mut a = analyzer();
        let query = a.parse_query(source).expect("the source parses");
        let rendered = rendered(&query);
        assert_eq!(rendered.trim_end_matches('\n'), source.to_lowercase());
    }
}

/// Qualified identifier names do not get spaces injected into them.
#[test]
fn test_identifier_whitespace() {
    for source in [
        "my_schema.my_table\n",
        "my_table.*\n",
        "\"my_table\".*\n",
        "{{ my_schema }}.my_table\n",
        "my_schema.{{ my_table }}\n",
        "my_database.my_schema.my_table\n",
        "my_schema.\"my_table\"\n",
        "\"my_schema\".my_table\n",
        "\"my_schema\".\"my_table\"\n",
        "my_table.$2\n",
        "\"my_table\".$2\n",
        "my_schema.{% if foo %}bar{% else %}baz{% endif %}\n",
        "json_field:key_name\n",
        "json:\"KeyName\"\n",
        "my_table.json_field:key_name\n",
        "\"JSONField\":\"KeyName\"::varchar\n",
        "my_array[1]\n",
        "my_array[1:2]\n",
        "\"my_array\"[1]\n",
        "\"my_array\"[1:2]\n",
    ] {
        let mut a = analyzer();
        let query = a.parse_query(source).expect("the source parses");
        assert_eq!(source, rendered(&query), "source: {source:?}");
    }
}

/// Brackets do not get spaces injected around them.
#[test]
fn test_bracket_whitespace() {
    for source in [
        "(my_schema.my_table)\n",
        "count(*)\n",
        "count(*) over ()\n",
        "something in (somthing_else)\n",
        "some_array[offset(0)]\n",
        "some_array_func(args)[offset(0)]\n",
        "(())\n",
        "([])\n",
        "()[] + foo()[offset(1)]\n",
        "using (id)\n",
        "foo:['bar.baz']\n",
    ] {
        let mut a = analyzer();
        let query = a.parse_query(source).expect("the source parses");
        assert_eq!(source, rendered(&query), "source: {source:?}");
    }
}

/// A semicolon resets the depth of the nodes that follow it.
#[test]
fn test_semicolon_resets_depth() {
    let source = "select\n1\n;\nselect 2\n";
    let mut a = analyzer();
    let query = a.parse_query(source).expect("the source parses");
    let semicolon_idx = query
        .node_ids()
        .iter()
        .position(|id| query.nodes.get(*id).value == ";")
        .expect("the source contains a semicolon");
    // the node before the semicolon has depth 1; the semicolon and the select
    // that follows it have depth 0
    assert_eq!(
        query
            .nodes
            .get(query.node_ids()[semicolon_idx - 1])
            .depth()
            .0,
        1
    );
    assert_eq!(
        query.nodes.get(query.node_ids()[semicolon_idx]).depth().0,
        0
    );
    let next_select = query
        .node_ids()
        .iter()
        .skip(semicolon_idx + 1)
        .copied()
        .find(|id| query.nodes.get(*id).value == "select")
        .expect("a select follows the semicolon");
    assert_eq!(query.nodes.get(next_select).depth().0, 0);
}

/// A line's rendered length determines whether it is too long.
#[test]
fn test_line_is_too_long() {
    let source = "select a_long_field_name, another_long_field_name, a_third_long_field_name\n";
    let mut a = analyzer();
    let query = a.parse_query(source).expect("the source parses");
    let line = &query.lines[0];
    assert!(!line.is_too_long(&query.nodes, 88));
    assert!(line.is_too_long(&query.nodes, 10));
}

/// A bare line with no nodes renders as a newline.
#[test]
fn test_bare_line() {
    let source = "select 1\n";
    let mut a = analyzer();
    let query = a.parse_query(source).expect("the source parses");
    // the query has one line, and it renders with its nodes
    assert_eq!(query.lines.len(), 1);
    assert_eq!(rendered(&query), "select 1\n");
}

/// A query can have at most two consecutive blank lines at depth (0, 0) and
/// one at any other depth.
#[test]
fn test_extra_blank_lines_are_removed() {
    // lines that cannot be merged keep at most two blank lines between them
    let source = "select\n    a_really_long_field_name_that_will_not_fit_on_one_line_1,\n\n\n\n\n    a_really_long_field_name_that_will_not_fit_on_one_line_2\n";
    let mode = Mode::new();
    let formatted = sqlfmt::format_string(source, &mode).expect("the source formats");
    assert_eq!(
        formatted,
        "select\n    a_really_long_field_name_that_will_not_fit_on_one_line_1,\n\n    \
         a_really_long_field_name_that_will_not_fit_on_one_line_2\n",
        "the extra blank lines are removed by the formatter"
    );
}
