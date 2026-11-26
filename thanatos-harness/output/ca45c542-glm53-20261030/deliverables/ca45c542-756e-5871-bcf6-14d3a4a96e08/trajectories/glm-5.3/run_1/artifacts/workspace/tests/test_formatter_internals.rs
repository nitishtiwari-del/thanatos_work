//! Tests for the merger, the splitter, and the segments, which use the fixtures
//! in tests/data/unit_tests.

#[allow(dead_code)]
mod util;

use sqlfmt::dialect::Dialect;
use sqlfmt::merger::LineMerger;
use sqlfmt::node_manager::NodeManager;
use sqlfmt::operator_precedence::OperatorPrecedence;
use sqlfmt::query::Query;
use sqlfmt::segment::{create_segments_from_lines, Segment};
use sqlfmt::splitter::LineSplitter;

/// An analyzer that uses the default dialect and line length.
fn analyzer() -> sqlfmt::analyzer::Analyzer {
    Dialect::Polyglot.initialize_analyzer(88)
}

/// The merger for the default line length.
fn merger() -> LineMerger {
    LineMerger::new(88)
}

/// Renders the lines without their comments, which is how the original program
/// compares the merger's and splitter's output.
fn render_lines(lines: &[sqlfmt::line::Line], query: &Query) -> String {
    lines.iter().map(|line| line.render(&query.nodes)).collect()
}

/// Renders the lines with their comments.
fn render_with_comments(lines: &[sqlfmt::line::Line], query: &Query) -> String {
    lines
        .iter()
        .map(|line| line.render_with_comments(&query.nodes, 88))
        .collect()
}

/// Splits the query's lines, and returns the split lines.
fn split(query: &mut Query) -> Vec<sqlfmt::line::Line> {
    let splitter = LineSplitter::new(NodeManager::new(false));
    let mut split_lines = Vec::new();
    for line in std::mem::take(&mut query.lines) {
        split_lines.extend(splitter.maybe_split(query, line).expect("the line splits"));
    }
    split_lines
}

#[test]
fn test_merge_lines_split_by_operators() {
    let (source, expected) =
        util::read_test_data("unit_tests/test_merger/test_merge_lines_split_by_operators.sql");
    let mut a = analyzer();
    let query = a.parse_query(&source).expect("the fixture parses");
    let merged = merger()
        .maybe_merge_lines(&query, query.lines.clone())
        .expect("the lines merge");
    assert_eq!(render_lines(&merged, &query), expected);
}

#[test]
fn test_merge_chained_parens() {
    let (source, expected) =
        util::read_test_data("unit_tests/test_merger/test_merge_chained_parens.sql");
    let mut a = analyzer();
    let query = a.parse_query(&source).expect("the fixture parses");
    let merged = merger()
        .maybe_merge_lines(&query, query.lines.clone())
        .expect("the lines merge");
    assert_eq!(render_lines(&merged, &query), expected);
}

#[test]
fn test_merge_operators_before_children() {
    let (source, expected) =
        util::read_test_data("unit_tests/test_merger/test_merge_operators_before_children.sql");
    let mut a = analyzer();
    let query = a.parse_query(&source).expect("the fixture parses");
    let merged = merger()
        .maybe_merge_lines(&query, query.lines.clone())
        .expect("the lines merge");
    assert_eq!(render_lines(&merged, &query), expected);
}

#[test]
fn test_merge_inline_comments() {
    let (source, expected) =
        util::read_test_data("unit_tests/test_merger/test_merge_inline_comments.sql");
    let mut a = analyzer();
    let query = a.parse_query(&source).expect("the fixture parses");
    let merged = merger()
        .maybe_merge_lines(&query, query.lines.clone())
        .expect("the lines merge");
    assert_eq!(render_with_comments(&merged, &query), expected);
}

#[test]
fn test_no_merge_short_multiline_nodes() {
    let (source, expected) =
        util::read_test_data("unit_tests/test_merger/test_no_merge_short_multiline_nodes.sql");
    let mut a = analyzer();
    let query = a.parse_query(&source).expect("the fixture parses");
    let merged = merger()
        .maybe_merge_lines(&query, query.lines.clone())
        .expect("the lines merge");
    assert_eq!(render_with_comments(&merged, &query), expected);
}

#[test]
fn test_no_merge_formatting_disabled() {
    let (source, expected) =
        util::read_test_data("unit_tests/test_merger/test_no_merge_formatting_disabled.sql");
    let mut a = analyzer();
    let query = a.parse_query(&source).expect("the fixture parses");
    let merged = merger()
        .maybe_merge_lines(&query, query.lines.clone())
        .expect("the lines merge");
    assert_eq!(render_with_comments(&merged, &query), expected);
}

#[test]
fn test_no_merge_operator_sequences_across_commas() {
    let (source, expected) = util::read_test_data(
        "unit_tests/test_merger/test_no_merge_operator_sequences_across_commas.sql",
    );
    let mut a = analyzer();
    let query = a.parse_query(&source).expect("the fixture parses");
    let merged = merger()
        .maybe_merge_lines(&query, query.lines.clone())
        .expect("the lines merge");
    assert_eq!(render_lines(&merged, &query), expected);
}

#[test]
fn test_do_not_merge_databricks_query_hints() {
    let (source, expected) =
        util::read_test_data("unit_tests/test_merger/test_no_merge_databricks_query_hints.sql");
    let mut a = analyzer();
    let query = a.parse_query(&source).expect("the fixture parses");
    let merged = merger()
        .maybe_merge_lines(&query, query.lines.clone())
        .expect("the lines merge");
    assert_eq!(render_lines(&merged, &query), expected);
}

/// The segments that start with operators are merged into the previous
/// segments, even when their contents don't fit.
#[test]
fn test_maybe_stubbornly_merge() {
    let (source, expected) =
        util::read_test_data("unit_tests/test_merger/test_maybe_stubbornly_merge.sql");
    let mut a = analyzer();
    let query = a.parse_query(&source).expect("the fixture parses");
    let segments = create_segments_from_lines(&query.nodes, &query.lines);
    let merged_segments = merger()
        .maybe_stubbornly_merge(&query.nodes, segments)
        .expect("the segments merge");
    let lines: Vec<_> = merged_segments
        .iter()
        .flat_map(|s| s.lines.iter().cloned())
        .collect();
    assert_eq!(render_with_comments(&lines, &query), expected);
}

/// A single segment is returned unchanged by the stubborn merge.
#[test]
fn test_maybe_stubbornly_merge_single_segment() {
    let mut a = analyzer();
    let query = a.parse_query("select\na,\nb\n").expect("the source parses");
    let segments = create_segments_from_lines(&query.nodes, &query.lines);
    assert_eq!(segments.len(), 1);
    let merged_segments = merger()
        .maybe_stubbornly_merge(&query.nodes, segments)
        .expect("the segments merge");
    assert_eq!(merged_segments.len(), 1);
    assert_eq!(
        render_lines(&merged_segments[0].lines, &query),
        render_lines(&query.lines, &query)
    );
}

/// The first two lines of a segment that starts with a standalone operator are
/// merged before anything else.
#[test]
fn test_fix_standalone_operators() {
    let (source, expected) =
        util::read_test_data("unit_tests/test_merger/test_fix_standalone_operators.sql");
    let mut a = analyzer();
    let query = a.parse_query(&source).expect("the fixture parses");

    let segments = create_segments_from_lines(&query.nodes, &query.lines);
    assert_eq!(segments.len(), 11);
    let fixed_segments = merger().fix_standalone_operators(&query.nodes, segments.clone());
    assert_eq!(fixed_segments.len(), segments.len());

    let lines: Vec<_> = fixed_segments
        .iter()
        .flat_map(|s| s.lines.iter().cloned())
        .collect();
    assert_eq!(render_lines(&lines, &query), expected);
}

/// The segments of a query continue an operator sequence based on the
/// precedence of the operator at their head.
#[test]
fn test_segment_continues_operator_sequence() {
    let (source, _) =
        util::read_test_data("unit_tests/test_merger/test_segment_continues_operator_sequence.sql");
    let mut a = analyzer();
    let query = a.parse_query(&source).expect("the fixture parses");
    let segments = create_segments_from_lines(&query.nodes, &query.lines);
    assert_eq!(segments.len(), 9);

    let merger = merger();
    let p_on: Vec<bool> = segments
        .iter()
        .map(|s| {
            merger.segment_continues_operator_sequence(&query.nodes, s, OperatorPrecedence::On)
        })
        .collect();
    assert_eq!(
        p_on,
        [false, true, true, true, false, true, false, true, true]
    );

    let p_presence: Vec<bool> = segments
        .iter()
        .map(|s| {
            merger.segment_continues_operator_sequence(
                &query.nodes,
                s,
                OperatorPrecedence::Presence,
            )
        })
        .collect();
    assert_eq!(
        p_presence,
        [false, true, true, false, false, true, false, false, true]
    );
}

/// A blank segment continues an operator sequence.
#[test]
fn test_segment_continues_operator_sequence_empty() {
    let mut a = analyzer();
    let query = a.parse_query("select\n\n1\n").expect("the source parses");
    let blank_line_idx = query
        .lines
        .iter()
        .position(|l| l.is_blank_line(&query.nodes))
        .expect("the source contains a blank line");
    let blank = Segment::new(vec![query.lines[blank_line_idx].clone()]);
    assert!(merger().segment_continues_operator_sequence(
        &query.nodes,
        &blank,
        OperatorPrecedence::On
    ));
}

/// The splitter breaks a line at its operators, keywords, and comments.
#[test]
fn test_simple_comment_split() {
    let (source, expected) =
        util::read_test_data("unit_tests/test_splitter/test_simple_comment_split.sql");
    let mut a = analyzer();
    let mut query = a.parse_query(&source).expect("the fixture parses");
    let split_lines = split(&mut query);
    assert_eq!(render_lines(&split_lines, &query), expected);

    // the comments are attached to the lines that own them
    let expected_comments = [
        "-- not distinct, just an ordinary select here, no big deal at all, it's okay really",
        "",
        "-- here is a long comment to be wrapped above this line",
        "-- a short comment",
        "-- standalone for third",
        "-- here is another long comment to be wrapped but not indented",
        "",
        "-- another comment that is a little bit too long to stay here",
        "-- this should stay",
        "",
        "-- one last comment",
    ];
    for (i, line) in split_lines.iter().enumerate() {
        if !line.comments.is_empty() {
            assert_eq!(
                line.comments[0].rendered(&query.nodes),
                expected_comments[i]
            );
        }
    }
}

#[test]
fn test_comment_split_impact_on_open_brackets() {
    let (source, expected) = util::read_test_data(
        "unit_tests/test_splitter/test_comment_split_impact_on_open_brackets.sql",
    );
    let mut a = analyzer();
    let mut query = a.parse_query(&source).expect("the fixture parses");
    let split_lines = split(&mut query);
    assert_eq!(render_lines(&split_lines, &query), expected);
}

#[test]
fn test_jinja_block_split() {
    let (source, _) = util::read_test_data("unit_tests/test_splitter/test_jinja_block_split.sql");
    let mut a = analyzer();
    let mut query = a.parse_query(&source).expect("the fixture parses");
    let split_lines = split(&mut query);
    // every jinja tag in the fixture is on its own line
    let rendered = render_lines(&split_lines, &query);
    assert!(rendered.contains("{% for i in range(n) %}\n"), "{rendered}");
    assert!(rendered.contains("{% if foo %}\n"), "{rendered}");
    assert!(rendered.contains("{% endfor %}\n"), "{rendered}");
    assert!(rendered.contains("{% endif %}\n"), "{rendered}");
}

/// A very long single line can always be split.
#[test]
fn test_can_split_very_long_lines() {
    let (source, _) =
        util::read_test_data("unit_tests/test_splitter/test_very_long_single_line.sql");
    let mut a = analyzer();
    let mut query = a.parse_query(&source).expect("the fixture parses");
    let split_lines = split(&mut query);
    assert!(!split_lines.is_empty());
}

/// A line without a terminating newline is still split.
#[test]
fn test_maybe_split_no_terminating_newline() {
    let mut a = analyzer();
    let mut query = a
        .parse_query("select 1, 2, 3\n")
        .expect("the source parses");
    assert_eq!(query.lines.len(), 1);
    let split_lines = split(&mut query);
    assert_eq!(
        render_lines(&split_lines, &query),
        "select\n    1,\n    2,\n    3\n"
    );
}

/// A segment is a list of consecutive lines that are indented from the first
/// line.
#[test]
fn test_split_into_segments() {
    let (source, _) = util::read_test_data("unit_tests/test_merger/test_split_into_segments.sql");
    let mut a = analyzer();
    let query = a.parse_query(&source).expect("the fixture parses");
    let segments = create_segments_from_lines(&query.nodes, &query.lines);
    assert!(!segments.is_empty());
    // every line of the source is in exactly one segment
    let total: usize = segments.iter().map(|s| s.lines.len()).sum();
    assert_eq!(total, query.lines.len());
}

/// The head of a segment is the first non-blank line; an all-blank segment has
/// no head.
#[test]
fn test_segment_head() {
    let (source, _) = util::read_test_data("unit_tests/test_merger/test_split_into_segments.sql");
    let mut a = analyzer();
    let query = a.parse_query(&source).expect("the fixture parses");
    let segments = create_segments_from_lines(&query.nodes, &query.lines);
    for segment in &segments {
        if segment.lines.iter().any(|l| !l.is_blank_line(&query.nodes)) {
            assert!(segment.head(&query.nodes).is_ok());
        } else {
            assert!(segment.head(&query.nodes).is_err());
        }
    }
}
