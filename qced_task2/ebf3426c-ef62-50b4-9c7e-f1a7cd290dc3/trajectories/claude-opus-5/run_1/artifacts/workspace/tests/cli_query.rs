//! Tests for `query`, `rows` and the shared output formats, ported from
//! `tests/test_cli.py` and `tests/test_query.py`.

mod harness;

use harness::Workspace;

/// A database with a `dogs` table holding two rows.
fn dogs() -> Workspace {
    let ws = Workspace::new();
    ws.write(
        "dogs.json",
        r#"[{"id": 1, "name": "Cleo", "age": 4, "weight": 2.5, "notes": null},
 {"id": 2, "name": "Pancakes", "age": 2, "weight": 1.25, "notes": "good dog"}]"#,
    );
    ws.run(&["insert", "dogs.db", "dogs", "dogs.json", "--pk", "id", "--silent"])
        .ok();
    ws
}

#[test]
fn query_defaults_to_json() {
    let ws = dogs();
    let out = ws.run(&["dogs.db", "select id, name from dogs"]);
    out.ok();
    assert_eq!(
        out.stdout,
        "[{\"id\": 1, \"name\": \"Cleo\"},\n {\"id\": 2, \"name\": \"Pancakes\"}]\n"
    );
}

#[test]
fn query_is_the_default_command() {
    let ws = dogs();
    let explicit = ws.run(&["query", "dogs.db", "select id from dogs"]);
    let implicit = ws.run(&["dogs.db", "select id from dogs"]);
    explicit.ok();
    assert_eq!(explicit.stdout, implicit.stdout);
}

#[test]
fn query_newline_delimited() {
    let ws = dogs();
    let out = ws.run(&["dogs.db", "select id from dogs", "--nl"]);
    out.ok();
    assert_eq!(out.stdout, "{\"id\": 1}\n{\"id\": 2}\n");
}

#[test]
fn query_arrays() {
    let ws = dogs();
    let out = ws.run(&["dogs.db", "select id, name from dogs", "--arrays"]);
    out.ok();
    assert_eq!(out.stdout, "[[1, \"Cleo\"],\n [2, \"Pancakes\"]]\n");
}

#[test]
fn query_csv_and_tsv() {
    let ws = dogs();
    let csv = ws.run(&["dogs.db", "select id, name from dogs", "--csv"]);
    csv.ok();
    assert_eq!(csv.stdout, "id,name\r\n1,Cleo\r\n2,Pancakes\r\n");
    let tsv = ws.run(&["dogs.db", "select id, name from dogs", "--tsv"]);
    tsv.ok();
    assert_eq!(tsv.stdout, "id\tname\r\n1\tCleo\r\n2\tPancakes\r\n");
    let bare = ws.run(&["dogs.db", "select id from dogs", "--csv", "--no-headers"]);
    bare.ok();
    assert_eq!(bare.stdout, "1\r\n2\r\n");
}

#[test]
fn query_table_output() {
    let ws = dogs();
    let out = ws.run(&["dogs.db", "select id, name from dogs", "-t"]);
    out.ok();
    assert_eq!(
        out.stdout,
        "  id  name\n----  --------\n   1  Cleo\n   2  Pancakes\n"
    );
}

#[test]
fn query_named_format() {
    let ws = dogs();
    let out = ws.run(&["dogs.db", "select id, name from dogs", "--fmt", "github"]);
    out.ok();
    assert_eq!(
        out.stdout,
        "|   id | name     |\n|------|----------|\n|    1 | Cleo     |\n|    2 | Pancakes |\n"
    );
}

#[test]
fn unknown_format_falls_back_to_simple() {
    let ws = dogs();
    let fallback = ws.run(&["dogs.db", "select id from dogs", "--fmt", "nope"]);
    let simple = ws.run(&["dogs.db", "select id from dogs", "--fmt", "simple"]);
    fallback.ok();
    assert_eq!(fallback.stdout, simple.stdout);
}

#[test]
fn query_raw_and_raw_lines() {
    let ws = dogs();
    let raw = ws.run(&["dogs.db", "select name from dogs", "-r"]);
    raw.ok();
    assert_eq!(raw.stdout, "Cleo");
    let lines = ws.run(&["dogs.db", "select name from dogs", "--raw-lines"]);
    lines.ok();
    assert_eq!(lines.stdout, "Cleo\nPancakes\n");
}

#[test]
fn query_raw_writes_binary_unchanged() {
    let ws = Workspace::new();
    ws.run(&["v.db", "create table t (data blob)"]).ok();
    ws.run(&["v.db", "insert into t values (x'0001ff')"]).ok();
    let out = ws.run(&["v.db", "select data from t", "-r"]);
    out.ok();
    assert_eq!(out.stdout_bytes, vec![0x00, 0x01, 0xff]);
}

#[test]
fn query_parameters() {
    let ws = dogs();
    let out = ws.run(&[
        "dogs.db",
        "select name from dogs where age > :age",
        "-p",
        "age",
        "2",
    ]);
    out.ok();
    assert_eq!(out.stdout, "[{\"name\": \"Cleo\"}]\n");
}

#[test]
fn query_reports_rows_affected_for_updates() {
    let ws = dogs();
    let out = ws.run(&["dogs.db", "update dogs set age = 5"]);
    out.ok();
    assert_eq!(out.stdout, "[{\"rows_affected\": 2}]\n");
}

#[test]
fn query_reports_minus_one_for_other_statements() {
    let ws = dogs();
    let out = ws.run(&["dogs.db", "create table other (id integer)"]);
    out.ok();
    assert_eq!(out.stdout, "[{\"rows_affected\": -1}]\n");
}

#[test]
fn query_errors_are_reported() {
    let ws = dogs();
    let out = ws.run(&["dogs.db", "select * from nope"]);
    assert_eq!(out.status, 1);
    assert_eq!(out.stderr, "Error: no such table: nope\n");
}

#[test]
fn empty_result_is_an_empty_list() {
    let ws = dogs();
    let out = ws.run(&["dogs.db", "select * from dogs where 0"]);
    out.ok();
    assert_eq!(out.stdout, "[]\n");
}

#[test]
fn json_cols_detects_embedded_json() {
    let ws = dogs();
    let plain = ws.run(&["dogs.db", "select '[1, 2]' as j"]);
    plain.ok();
    assert_eq!(plain.stdout, "[{\"j\": \"[1, 2]\"}]\n");
    let detected = ws.run(&["dogs.db", "select '[1, 2]' as j", "--json-cols"]);
    detected.ok();
    assert_eq!(detected.stdout, "[{\"j\": [1, 2]}]\n");
}

#[test]
fn floats_use_python_repr() {
    let ws = dogs();
    let out = ws.run(&["dogs.db", "select 1.0 as a, 1e100 as b, 1e-5 as c"]);
    out.ok();
    assert_eq!(
        out.stdout,
        "[{\"a\": 1.0, \"b\": 1e+100, \"c\": 1e-05}]\n"
    );
}

#[test]
fn non_ascii_is_escaped_in_json() {
    let ws = dogs();
    let out = ws.run(&["dogs.db", "select 'Clé' as name"]);
    out.ok();
    assert_eq!(out.stdout, "[{\"name\": \"Cl\\u00e9\"}]\n");
}

#[test]
fn blobs_are_base64_encoded_in_json() {
    let ws = Workspace::new();
    ws.run(&["v.db", "create table t (data blob)"]).ok();
    ws.run(&["v.db", "insert into t values (x'0001ff')"]).ok();
    let out = ws.run(&["v.db", "select data from t"]);
    out.ok();
    assert_eq!(
        out.stdout,
        "[{\"data\": {\"$base64\": true, \"encoded\": \"AAH/\"}}]\n"
    );
}

#[test]
fn rows_command_supports_filters() {
    let ws = dogs();
    let out = ws.run(&["rows", "dogs.db", "dogs", "-c", "name", "--where", "age > 2"]);
    out.ok();
    assert_eq!(out.stdout, "[{\"name\": \"Cleo\"}]\n");
    let ordered = ws.run(&["rows", "dogs.db", "dogs", "-c", "name", "-o", "name desc"]);
    ordered.ok();
    assert_eq!(
        ordered.stdout,
        "[{\"name\": \"Pancakes\"},\n {\"name\": \"Cleo\"}]\n"
    );
    let limited = ws.run(&[
        "rows", "dogs.db", "dogs", "-c", "name", "--limit", "1", "--offset", "1",
    ]);
    limited.ok();
    assert_eq!(limited.stdout, "[{\"name\": \"Pancakes\"}]\n");
}

#[test]
fn attach_makes_another_database_available() {
    let ws = Workspace::new();
    ws.run(&["create-table", "one.db", "t1", "id", "integer", "--pk", "id"])
        .ok();
    ws.run(&["create-table", "two.db", "t2", "id", "integer", "--pk", "id"])
        .ok();
    ws.run(&["two.db", "insert into t2 values (7)"]).ok();
    let out = ws.run(&[
        "one.db",
        "select id from two.t2",
        "--attach",
        "two",
        "two.db",
    ]);
    out.ok();
    assert_eq!(out.stdout, "[{\"id\": 7}]\n");
}
