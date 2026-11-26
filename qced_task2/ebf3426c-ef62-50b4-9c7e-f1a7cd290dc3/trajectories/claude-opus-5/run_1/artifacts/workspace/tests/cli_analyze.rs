//! Tests for `analyze-tables`, ported from `tests/test_analyze_tables.py`.

mod harness;

use harness::Workspace;

fn stuff() -> Workspace {
    let ws = Workspace::new();
    ws.write(
        "stuff.json",
        r#"[{"id": 1, "name": "a", "notes": null},
 {"id": 2, "name": "b", "notes": null},
 {"id": 3, "name": "a", "notes": ""}]"#,
    );
    ws.run(&["insert", "stuff.db", "stuff", "stuff.json", "--pk", "id", "--silent"])
        .ok();
    ws
}

#[test]
fn analyze_tables_describes_each_column() {
    let ws = stuff();
    let out = ws.run(&["analyze-tables", "stuff.db", "stuff", "-c", "name"]);
    out.ok();
    assert_eq!(
        out.stdout,
        "stuff.name: (1/1)\n\n  Total rows: 3\n  Null rows: 0\n  Blank rows: 0\n\n  Distinct \
values: 2\n\n  Most common:\n    2: a\n    1: b\n\n"
    );
}

#[test]
fn analyze_tables_counts_nulls_and_blanks() {
    let ws = stuff();
    let out = ws.run(&["analyze-tables", "stuff.db", "stuff", "-c", "notes"]);
    out.ok();
    // `count(distinct ...)` ignores nulls, so a column holding nulls and one
    // blank reports a single distinct value, and the one value sampled is
    // rendered through `str()` - another of the original's quirks.
    assert_eq!(
        out.stdout,
        "stuff.notes: (1/1)\n\n  Total rows: 3\n  Null rows: 2\n  Blank rows: 1\n\n  Distinct \
values: 1\n\n  Most common:\n    3: None\n\n"
    );
}

#[test]
fn analyze_tables_skips_common_values_on_request() {
    let ws = stuff();
    let out = ws.run(&["analyze-tables", "stuff.db", "stuff", "-c", "name", "--no-most"]);
    out.ok();
    assert_eq!(
        out.stdout,
        "stuff.name: (1/1)\n\n  Total rows: 3\n  Null rows: 0\n  Blank rows: 0\n\n  Distinct \
values: 2\n\n"
    );
}

#[test]
fn analyze_tables_honours_the_common_limit() {
    let ws = stuff();
    let out = ws.run(&[
        "analyze-tables",
        "stuff.db",
        "stuff",
        "-c",
        "name",
        "--common-limit",
        "1",
    ]);
    out.ok();
    assert_eq!(
        out.stdout,
        "stuff.name: (1/1)\n\n  Total rows: 3\n  Null rows: 0\n  Blank rows: 0\n\n  Distinct \
values: 2\n\n  Most common:\n    2: a\n\n  Least common:\n    1: b\n\n"
    );
}

#[test]
fn analyze_tables_rejects_unknown_columns() {
    let ws = stuff();
    let out = ws.run(&["analyze-tables", "stuff.db", "-c", "nope"]);
    assert_eq!(out.status, 1);
    assert_eq!(out.stderr, "Error: These columns were not found: nope\n");
}

#[test]
fn analyze_tables_can_save_its_results() {
    let ws = stuff();
    ws.run(&["analyze-tables", "stuff.db", "stuff", "-c", "name", "--save"])
        .ok();
    let out = ws.run(&["rows", "stuff.db", "_analyze_tables_"]);
    out.ok();
    assert_eq!(
        out.stdout,
        "[{\"table\": \"stuff\", \"column\": \"name\", \"total_rows\": 3, \"num_null\": 0, \
\"num_blank\": 0, \"num_distinct\": 2, \"most_common\": \"[[\\\"a\\\", 2], [\\\"b\\\", 1]]\", \
\"least_common\": null}]\n"
    );
}

#[test]
fn analyze_tables_covers_every_table_by_default() {
    let ws = stuff();
    ws.run(&["create-table", "stuff.db", "other", "id", "integer"]).ok();
    let out = ws.run(&["analyze-tables", "stuff.db"]);
    out.ok();
    assert!(out.stdout.contains("stuff.id: (1/4)"), "{}", out.stdout);
    assert!(out.stdout.contains("other.id: (4/4)"), "{}", out.stdout);
}

#[test]
fn analyze_runs_against_a_named_index() {
    let ws = stuff();
    ws.run(&["create-index", "stuff.db", "stuff", "name"]).ok();
    ws.run(&["analyze", "stuff.db", "idx_stuff_name"]).ok();
    let out = ws.run(&["stuff.db", "select count(*) as n from sqlite_stat1"]);
    out.ok();
    assert_eq!(out.stdout, "[{\"n\": 1}]\n");
}
