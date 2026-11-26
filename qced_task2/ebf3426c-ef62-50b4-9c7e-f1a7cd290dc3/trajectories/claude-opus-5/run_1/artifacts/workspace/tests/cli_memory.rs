//! Tests for `sqlite-utils memory`, ported from `tests/test_cli_memory.py`.

mod harness;

use harness::Workspace;

fn files() -> Workspace {
    let ws = Workspace::new();
    ws.write("dogs.csv", "id,name,age\n1,Cleo,4\n2,Pancakes,2\n");
    ws.write("dogs.tsv", "id\tname\n1\tCleo\n");
    ws.write("cats.json", r#"[{"id": 1, "name": "Mozie"}]"#);
    ws
}

#[test]
fn memory_queries_a_csv_file() {
    let ws = files();
    let out = ws.run(&["memory", "dogs.csv", "select name from dogs"]);
    out.ok();
    assert_eq!(
        out.stdout,
        "[{\"name\": \"Cleo\"},\n {\"name\": \"Pancakes\"}]\n"
    );
}

#[test]
fn memory_provides_t_views() {
    let ws = files();
    let out = ws.run(&["memory", "dogs.csv", "select name from t"]);
    out.ok();
    assert_eq!(
        out.stdout,
        "[{\"name\": \"Cleo\"},\n {\"name\": \"Pancakes\"}]\n"
    );
    let numbered = ws.run(&["memory", "dogs.csv", "select name from t1"]);
    numbered.ok();
    assert_eq!(numbered.stdout, out.stdout);
}

#[test]
fn memory_joins_two_files() {
    let ws = files();
    let out = ws.run(&[
        "memory",
        "dogs.csv",
        "cats.json",
        "select dogs.name as dog, cats.name as cat from dogs join cats on dogs.id = cats.id",
    ]);
    out.ok();
    assert_eq!(out.stdout, "[{\"dog\": \"Cleo\", \"cat\": \"Mozie\"}]\n");
}

#[test]
fn memory_detects_types_in_csv() {
    let ws = files();
    let out = ws.run(&["memory", "dogs.csv", "--schema"]);
    out.ok();
    assert_eq!(
        out.stdout,
        "CREATE TABLE \"dogs\" (\n   [id] INTEGER,\n   [name] TEXT,\n   [age] INTEGER\n);\nCREATE \
VIEW t1 AS select * from [dogs];\nCREATE VIEW t AS select * from [dogs];\n"
    );
}

#[test]
fn memory_no_detect_types_keeps_text() {
    let ws = files();
    let out = ws.run(&["memory", "dogs.csv", "-n", "--schema"]);
    out.ok();
    assert_eq!(
        out.stdout,
        "CREATE TABLE [dogs] (\n   [id] TEXT,\n   [name] TEXT,\n   [age] TEXT\n);\nCREATE VIEW t1 \
AS select * from [dogs];\nCREATE VIEW t AS select * from [dogs];\n"
    );
}

#[test]
fn memory_reads_standard_input() {
    let ws = files();
    let out = ws.run_with_stdin(
        &["memory", "-", "select name from stdin"],
        b"id,name\n1,Cleo\n",
    );
    out.ok();
    assert_eq!(out.stdout, "[{\"name\": \"Cleo\"}]\n");
}

#[test]
fn memory_honours_an_explicit_format() {
    let ws = files();
    let out = ws.run_with_stdin(
        &["memory", "stdin:csv", "select name from stdin"],
        b"id,name\n1,Cleo\n",
    );
    out.ok();
    assert_eq!(out.stdout, "[{\"name\": \"Cleo\"}]\n");
}

#[test]
fn memory_detects_tab_separated_files() {
    let ws = files();
    let out = ws.run(&["memory", "dogs.tsv", "select name from dogs"]);
    out.ok();
    assert_eq!(out.stdout, "[{\"name\": \"Cleo\"}]\n");
}

#[test]
fn memory_dump() {
    let ws = files();
    let out = ws.run(&["memory", "cats.json", "--dump"]);
    out.ok();
    assert_eq!(
        out.stdout,
        "BEGIN TRANSACTION;\nCREATE TABLE [cats] (\n   [id] INTEGER,\n   [name] TEXT\n);\nINSERT \
INTO \"cats\" VALUES(1,'Mozie');\nCREATE VIEW t1 AS select * from [cats];\nCREATE VIEW t AS \
select * from [cats];\nCOMMIT;\n"
    );
}

#[test]
fn memory_save_writes_a_database() {
    let ws = files();
    ws.run(&["memory", "cats.json", "--save", "saved.db"]).ok();
    let out = ws.run(&["rows", "saved.db", "cats"]);
    out.ok();
    assert_eq!(out.stdout, "[{\"id\": 1, \"name\": \"Mozie\"}]\n");
}

#[test]
fn memory_analyze() {
    let ws = files();
    let out = ws.run(&["memory", "cats.json", "--analyze"]);
    out.ok();
    assert_eq!(
        out.stdout,
        "cats.id: (1/2)\n\n  Total rows: 1\n  Null rows: 0\n  Blank rows: 0\n\n  Distinct \
values: 1\n\n  Most common:\n    1: 1\n\ncats.name: (2/2)\n\n  Total rows: 1\n  Null rows: 0\n  \
Blank rows: 0\n\n  Distinct values: 1\n\n  Most common:\n    1: Mozie\n\n"
    );
}

#[test]
fn memory_repeated_stems_are_numbered() {
    let ws = files();
    std::fs::create_dir(ws.path("sub")).expect("create directory");
    std::fs::copy(ws.path("dogs.csv"), ws.path("sub/dogs.csv")).expect("copy fixture");
    let out = ws.run(&[
        "memory",
        "dogs.csv",
        "sub/dogs.csv",
        "select count(*) as n from dogs_2",
    ]);
    out.ok();
    assert_eq!(out.stdout, "[{\"n\": 2}]\n");
}

#[test]
fn memory_flatten() {
    let ws = Workspace::new();
    ws.write("nested.json", r#"[{"a": {"b": 1}}]"#);
    let out = ws.run(&["memory", "nested.json", "select * from nested", "--flatten"]);
    out.ok();
    assert_eq!(out.stdout, "[{\"a_b\": 1}]\n");
}
