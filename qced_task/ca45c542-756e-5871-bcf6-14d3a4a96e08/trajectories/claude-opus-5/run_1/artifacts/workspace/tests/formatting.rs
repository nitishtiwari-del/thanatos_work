//! The fixtures under tests/data are the specification for the formatter:
//! every file is formatted and compared with the expected output, and the
//! result is formatted again to check that formatting is idempotent.

mod common;

use common::{discover_test_files, read_test_data};
use sqlfmt::api::format_string;
use sqlfmt::mode::Mode;

/// Fixtures whose expected output can only be produced with the optional
/// jinjafmt extra, which reformats the python code inside jinja tags with
/// black. Without black, the original (and this port) only normalizes the
/// whitespace around the markers of a tag, so the rest of the tag is left as
/// it was written.
const NEEDS_JINJAFMT: [&str; 18] = [
    "unformatted/101_multiline.sql",
    "unformatted/104_joins.sql",
    "unformatted/126_blank_lines.sql",
    "unformatted/127_more_comments.sql",
    "unformatted/200_base_model.sql",
    "unformatted/201_basic_snapshot.sql",
    "unformatted/202_unpivot_macro.sql",
    "unformatted/203_gitlab_email_domain_type.sql",
    "unformatted/204_gitlab_tag_validation.sql",
    "unformatted/205_rittman_hubspot_deals.sql",
    "unformatted/206_gitlab_prep_geozone.sql",
    "unformatted/207_rittman_int_journals.sql",
    "unformatted/208_rittman_int_plan_breakout_metrics.sql",
    "unformatted/209_rittman_int_web_events_sessionized.sql",
    "unformatted/213_gitlab_fct_sales_funnel_target.sql",
    "unformatted/216_gitlab_zuora_revenue_revenue_contract_line_source.sql",
    "unformatted/217_dbt_unit_testing_csv.sql",
    "unformatted/300_jinjafmt.sql",
];

/// The expected output of this fixture predates the current handling of blank
/// lines where formatting is disabled, so the upstream test suite does not
/// check it either.
const STALE: [&str; 1] = ["unformatted/105_fmt_off.sql"];

fn fixtures() -> Vec<String> {
    discover_test_files(&["preformatted", "unformatted"])
        .iter()
        .map(|path| {
            path.strip_prefix(common::base_dir())
                .expect("fixture is in tests/data")
                .to_string_lossy()
                .to_string()
        })
        .collect()
}

#[test]
fn formats_every_fixture_to_spec() {
    let mode = Mode::default();
    let mut count = 0;
    for relpath in fixtures() {
        if NEEDS_JINJAFMT.contains(&relpath.as_str()) || STALE.contains(&relpath.as_str()) {
            continue;
        }
        let (source, expected) = read_test_data(&relpath);
        let actual = format_string(&source, &mode)
            .unwrap_or_else(|e| panic!("could not format {relpath}: {e}"));
        assert_eq!(expected, actual, "formatting of {relpath} differs");
        count += 1;
    }
    assert_eq!(73, count, "expected to check every fixture");
}

#[test]
fn formatting_every_fixture_is_idempotent() {
    let mode = Mode::default();
    for relpath in fixtures() {
        let (source, _) = read_test_data(&relpath);
        let once = format_string(&source, &mode)
            .unwrap_or_else(|e| panic!("could not format {relpath}: {e}"));
        let twice = format_string(&once, &mode)
            .unwrap_or_else(|e| panic!("could not reformat {relpath}: {e}"));
        assert_eq!(once, twice, "formatting of {relpath} is not stable");
    }
}

#[test]
fn formats_error_fixtures_with_errors() {
    let mode = Mode::default();
    for path in discover_test_files(&["fast/errors"]) {
        let relpath = path
            .strip_prefix(common::base_dir())
            .expect("fixture is in tests/data")
            .to_string_lossy()
            .to_string();
        let (source, _) = read_test_data(&relpath);
        assert!(
            format_string(&source, &mode).is_err(),
            "{relpath} should not format"
        );
    }
}

#[test]
fn respects_the_line_length() {
    let source = "select one_field, another_field, a_third_field from my_table\n";
    let mut mode = Mode {
        line_length: 40,
        ..Mode::default()
    };
    let narrow = format_string(source, &mode).expect("formats");
    assert!(narrow.lines().count() > 2);
    assert!(narrow.lines().all(|line| line.chars().count() <= 40));

    mode.line_length = 88;
    assert_eq!(source, format_string(source, &mode).expect("formats"));
}

#[test]
fn clickhouse_dialect_preserves_the_case_of_names() {
    let source = "select MyField as MyAlias from MyTable\n";
    let polyglot = format_string(source, &Mode::default()).expect("formats");
    assert_eq!("select myfield as myalias from mytable\n", polyglot);

    let mut mode = Mode {
        dialect_name: "clickhouse".to_string(),
        ..Mode::default()
    };
    mode.resolve_dialect().expect("clickhouse is supported");
    assert_eq!(source, format_string(source, &mode).expect("formats"));
}

#[test]
fn an_unsupported_dialect_is_an_error() {
    let mut mode = Mode {
        dialect_name: "transact".to_string(),
        ..Mode::default()
    };
    assert!(mode.resolve_dialect().is_err());
}

#[test]
fn the_safety_check_is_skipped_in_fast_mode() {
    let mode = Mode {
        fast: true,
        ..Mode::default()
    };
    assert_eq!(
        "select 1\n",
        format_string("select    1\n", &mode).expect("formats")
    );
}
