//! Tests for `insert`, `upsert`, `bulk` and `insert-files`, ported from
//! `tests/test_cli_insert.py`, `tests/test_cli_bulk.py` and `tests/test_cli.py`.

mod harness;

use harness::Workspace;

const DOGS_JSON: &str = r#"[{"id": 1, "name": "Cleo", "age": 4}, {"id": 2, "name": "Pancakes", "age": 2}]"#;

#[test]
fn insert_json_creates_the_table() {
    let ws = Workspace::new();
    ws.write("dogs.json", DOGS_JSON);
    let out = ws.run(&["insert", "dogs.db", "dogs", "dogs.json", "--silent"]);
    out.ok();
    assert_eq!(out.stdout, "");
    let schema = ws.run(&["schema", "dogs.db"]);
    schema.ok();
    assert_eq!(
        schema.stdout,
        "CREATE TABLE [dogs] (\n   [id] INTEGER,\n   [name] TEXT,\n   [age] INTEGER\n);\n"
    );
}

#[test]
fn insert_without_silent_writes_an_empty_progress_line() {
    let ws = Workspace::new();
    ws.write("dogs.json", DOGS_JSON);
    let out = ws.run(&["insert", "dogs.db", "dogs", "dogs.json"]);
    out.ok();
    assert_eq!(out.stdout, "\n");
}

#[test]
fn insert_from_stdin_shows_no_progress_line() {
    let ws = Workspace::new();
    let out = ws.run_with_stdin(&["insert", "dogs.db", "dogs", "-"], DOGS_JSON.as_bytes());
    out.ok();
    assert_eq!(out.stdout, "");
}

#[test]
fn insert_with_primary_key() {
    let ws = Workspace::new();
    ws.write("dogs.json", DOGS_JSON);
    ws.run(&["insert", "dogs.db", "dogs", "dogs.json", "--pk", "id", "--silent"])
        .ok();
    let schema = ws.run(&["schema", "dogs.db"]);
    assert_eq!(
        schema.stdout,
        "CREATE TABLE [dogs] (\n   [id] INTEGER PRIMARY KEY,\n   [name] TEXT,\n   [age] INTEGER\n);\n"
    );
}

#[test]
fn insert_with_compound_primary_key() {
    let ws = Workspace::new();
    ws.write("dogs.json", DOGS_JSON);
    ws.run(&[
        "insert", "dogs.db", "dogs", "dogs.json", "--pk", "id", "--pk", "name", "--silent",
    ])
    .ok();
    let schema = ws.run(&["schema", "dogs.db"]);
    assert_eq!(
        schema.stdout,
        "CREATE TABLE [dogs] (\n   [id] INTEGER,\n   [name] TEXT,\n   [age] INTEGER,\n   \
PRIMARY KEY ([id], [name])\n);\n"
    );
}

#[test]
fn insert_csv_stores_everything_as_text() {
    let ws = Workspace::new();
    ws.write("dogs.csv", "id,name,age\n1,Cleo,4\n");
    ws.run(&["insert", "dogs.db", "dogs", "dogs.csv", "--csv", "--silent"])
        .ok();
    let schema = ws.run(&["schema", "dogs.db"]);
    assert_eq!(
        schema.stdout,
        "CREATE TABLE [dogs] (\n   [id] TEXT,\n   [name] TEXT,\n   [age] TEXT\n);\n"
    );
}

#[test]
fn insert_csv_with_detect_types() {
    let ws = Workspace::new();
    ws.write("dogs.csv", "id,name,weight\n1,Cleo,2.5\n");
    ws.run(&["insert", "dogs.db", "dogs", "dogs.csv", "--csv", "-d", "--silent"])
        .ok();
    let schema = ws.run(&["schema", "dogs.db"]);
    assert_eq!(
        schema.stdout,
        "CREATE TABLE \"dogs\" (\n   [id] INTEGER,\n   [name] TEXT,\n   [weight] FLOAT\n);\n"
    );
}

#[test]
fn insert_csv_without_headers() {
    let ws = Workspace::new();
    ws.write("dogs.csv", "1,Cleo\n");
    ws.run(&[
        "insert",
        "dogs.db",
        "dogs",
        "dogs.csv",
        "--csv",
        "--no-headers",
        "--silent",
    ])
    .ok();
    let rows = ws.run(&["rows", "dogs.db", "dogs"]);
    rows.ok();
    assert_eq!(
        rows.stdout,
        "[{\"untitled_1\": \"1\", \"untitled_2\": \"Cleo\"}]\n"
    );
}

#[test]
fn insert_tsv() {
    let ws = Workspace::new();
    ws.write("dogs.tsv", "id\tname\n1\tCleo\n");
    ws.run(&["insert", "dogs.db", "dogs", "dogs.tsv", "--tsv", "--silent"])
        .ok();
    let rows = ws.run(&["rows", "dogs.db", "dogs"]);
    assert_eq!(rows.stdout, "[{\"id\": \"1\", \"name\": \"Cleo\"}]\n");
}

#[test]
fn insert_csv_empty_null() {
    let ws = Workspace::new();
    ws.write("dogs.csv", "id,name\n1,\n");
    ws.run(&[
        "insert",
        "dogs.db",
        "dogs",
        "dogs.csv",
        "--csv",
        "--empty-null",
        "--silent",
    ])
    .ok();
    let rows = ws.run(&["rows", "dogs.db", "dogs"]);
    assert_eq!(rows.stdout, "[{\"id\": \"1\", \"name\": null}]\n");
}

#[test]
fn insert_sniffs_the_delimiter() {
    let ws = Workspace::new();
    ws.write("dogs.csv", "id;name\n1;Cleo\n2;Pancakes\n");
    ws.run(&["insert", "dogs.db", "dogs", "dogs.csv", "--sniff", "--silent"])
        .ok();
    let rows = ws.run(&["rows", "dogs.db", "dogs"]);
    assert_eq!(
        rows.stdout,
        "[{\"id\": \"1\", \"name\": \"Cleo\"},\n {\"id\": \"2\", \"name\": \"Pancakes\"}]\n"
    );
}

#[test]
fn insert_lines_and_text() {
    let ws = Workspace::new();
    let lines = ws.run_with_stdin(&["insert", "l.db", "t", "-", "--lines"], b"one\ntwo\n");
    lines.ok();
    let rows = ws.run(&["rows", "l.db", "t"]);
    assert_eq!(
        rows.stdout,
        "[{\"line\": \"one\"},\n {\"line\": \"two\"}]\n"
    );
    let text = ws.run_with_stdin(&["insert", "x.db", "t", "-", "--text"], b"one\ntwo\n");
    text.ok();
    let rows = ws.run(&["rows", "x.db", "t"]);
    assert_eq!(rows.stdout, "[{\"text\": \"one\\ntwo\\n\"}]\n");
}

#[test]
fn insert_newline_delimited_json() {
    let ws = Workspace::new();
    let out = ws.run_with_stdin(
        &["insert", "n.db", "t", "-", "--nl"],
        b"{\"a\": 1}\n{\"a\": 2}\n",
    );
    out.ok();
    let rows = ws.run(&["rows", "n.db", "t"]);
    assert_eq!(rows.stdout, "[{\"a\": 1},\n {\"a\": 2}]\n");
}

#[test]
fn insert_flatten_nested_objects() {
    let ws = Workspace::new();
    let out = ws.run_with_stdin(
        &["insert", "f.db", "t", "-", "--flatten"],
        b"{\"a\": {\"b\": 1}}",
    );
    out.ok();
    let rows = ws.run(&["rows", "f.db", "t"]);
    assert_eq!(rows.stdout, "[{\"a_b\": 1}]\n");
}

#[test]
fn insert_decodes_base64_values() {
    let ws = Workspace::new();
    ws.run_with_stdin(
        &["insert", "b.db", "t", "-"],
        b"{\"a\": {\"$base64\": true, \"encoded\": \"aGk=\"}}",
    )
    .ok();
    let rows = ws.run(&["rows", "b.db", "t"]);
    assert_eq!(
        rows.stdout,
        "[{\"a\": {\"$base64\": true, \"encoded\": \"aGk=\"}}]\n"
    );
    let schema = ws.run(&["schema", "b.db"]);
    assert_eq!(schema.stdout, "CREATE TABLE [t] (\n   [a] BLOB\n);\n");
}

#[test]
fn insert_stop_after() {
    let ws = Workspace::new();
    ws.write("dogs.json", DOGS_JSON);
    ws.run(&[
        "insert",
        "dogs.db",
        "dogs",
        "dogs.json",
        "--stop-after",
        "1",
        "--silent",
    ])
    .ok();
    let rows = ws.run(&["rows", "dogs.db", "dogs", "-c", "id"]);
    assert_eq!(rows.stdout, "[{\"id\": 1}]\n");
}

#[test]
fn insert_rejects_conflicting_formats() {
    let ws = Workspace::new();
    ws.write("dogs.csv", "id\n1\n");
    let out = ws.run(&["insert", "dogs.db", "dogs", "dogs.csv", "--csv", "--tsv"]);
    assert_eq!(out.status, 1);
    assert_eq!(out.stderr, "Error: Use just one of --nl, --csv or --tsv\n");
}

#[test]
fn insert_rejects_flatten_with_csv() {
    let ws = Workspace::new();
    ws.write("dogs.csv", "id\n1\n");
    let out = ws.run(&["insert", "dogs.db", "dogs", "dogs.csv", "--csv", "--flatten"]);
    assert_eq!(out.status, 1);
    assert_eq!(
        out.stderr,
        "Error: --flatten cannot be used with --csv or --tsv\n"
    );
}

#[test]
fn insert_rejects_empty_null_without_csv() {
    let ws = Workspace::new();
    ws.write("dogs.json", DOGS_JSON);
    let out = ws.run(&["insert", "dogs.db", "dogs", "dogs.json", "--empty-null"]);
    assert_eq!(out.status, 1);
    assert_eq!(
        out.stderr,
        "Error: --empty-null can only be used with --csv or --tsv\n"
    );
}

#[test]
fn insert_rejects_encoding_without_csv() {
    let ws = Workspace::new();
    ws.write("dogs.json", DOGS_JSON);
    let out = ws.run(&[
        "insert", "dogs.db", "dogs", "dogs.json", "--encoding", "latin-1",
    ]);
    assert_eq!(out.status, 1);
    assert_eq!(
        out.stderr,
        "Error: --encoding must be used with --csv or --tsv\n"
    );
}

#[test]
fn insert_reports_invalid_json() {
    let ws = Workspace::new();
    let out = ws.run_with_stdin(&["insert", "d.db", "t", "-"], b"this is not json");
    assert_eq!(out.status, 1);
    assert_eq!(
        out.stderr,
        "Error: Invalid JSON - use --csv for CSV or --tsv for TSV files\n\nJSON error: Expecting \
value: line 1 column 1 (char 0)\n"
    );
}

#[test]
fn insert_requires_dictionaries() {
    let ws = Workspace::new();
    let out = ws.run_with_stdin(&["insert", "d.db", "t", "-"], b"[1, 2]");
    assert_eq!(out.status, 1);
    assert_eq!(
        out.stderr,
        "Error: Rows must all be dictionaries, got: 1\n"
    );
}

#[test]
fn insert_suggests_alter_for_missing_columns() {
    let ws = Workspace::new();
    ws.run(&["create-table", "d.db", "t", "id", "integer", "--pk", "id"])
        .ok();
    let out = ws.run_with_stdin(&["insert", "d.db", "t", "-"], b"{\"id\": 1, \"extra\": 2}");
    assert_eq!(out.status, 1);
    assert_eq!(
        out.stderr,
        "Error: table t has no column named extra\n\nTry using --alter to add additional columns\n"
    );
}

#[test]
fn insert_alter_adds_missing_columns() {
    let ws = Workspace::new();
    ws.run(&["create-table", "d.db", "t", "id", "integer", "--pk", "id"])
        .ok();
    ws.run_with_stdin(
        &["insert", "d.db", "t", "-", "--alter"],
        b"{\"id\": 1, \"extra\": 2}",
    )
    .ok();
    let rows = ws.run(&["rows", "d.db", "t"]);
    assert_eq!(rows.stdout, "[{\"id\": 1, \"extra\": 2}]\n");
}

#[test]
fn insert_reports_the_failing_statement() {
    let ws = Workspace::new();
    ws.write("dogs.json", DOGS_JSON);
    ws.run(&["insert", "dogs.db", "dogs", "dogs.json", "--pk", "id", "--silent"])
        .ok();
    let out = ws.run(&["insert", "dogs.db", "dogs", "dogs.json", "--silent"]);
    assert_eq!(out.status, 1);
    assert_eq!(
        out.stderr,
        "Error: UNIQUE constraint failed: dogs.id\n\nsql = INSERT INTO [dogs] ([age], [id], \
[name]) VALUES (?, ?, ?), (?, ?, ?);\nparameters = [4, 1, 'Cleo', 2, 2, 'Pancakes']\n"
    );
}

#[test]
fn insert_replace_and_ignore() {
    let ws = Workspace::new();
    ws.write("dogs.json", DOGS_JSON);
    ws.run(&["insert", "dogs.db", "dogs", "dogs.json", "--pk", "id", "--silent"])
        .ok();
    ws.write("more.json", r#"[{"id": 1, "name": "Cleo2", "age": 5}]"#);
    ws.run(&[
        "insert", "dogs.db", "dogs", "more.json", "--pk", "id", "--replace", "--silent",
    ])
    .ok();
    let rows = ws.run(&["rows", "dogs.db", "dogs", "-c", "name", "--where", "id = 1"]);
    assert_eq!(rows.stdout, "[{\"name\": \"Cleo2\"}]\n");
    ws.run(&[
        "insert", "dogs.db", "dogs", "dogs.json", "--pk", "id", "--ignore", "--silent",
    ])
    .ok();
    let rows = ws.run(&["rows", "dogs.db", "dogs", "-c", "name", "--where", "id = 1"]);
    assert_eq!(rows.stdout, "[{\"name\": \"Cleo2\"}]\n");
}

#[test]
fn insert_truncate_empties_the_table_first() {
    let ws = Workspace::new();
    ws.write("dogs.json", DOGS_JSON);
    ws.run(&["insert", "dogs.db", "dogs", "dogs.json", "--pk", "id", "--silent"])
        .ok();
    ws.write("one.json", r#"[{"id": 3, "name": "Ruby", "age": 1}]"#);
    ws.run(&[
        "insert", "dogs.db", "dogs", "one.json", "--pk", "id", "--truncate", "--silent",
    ])
    .ok();
    let rows = ws.run(&["rows", "dogs.db", "dogs", "-c", "id"]);
    assert_eq!(rows.stdout, "[{\"id\": 3}]\n");
}

#[test]
fn upsert_updates_matching_rows() {
    let ws = Workspace::new();
    ws.write("dogs.json", DOGS_JSON);
    ws.run(&["insert", "dogs.db", "dogs", "dogs.json", "--pk", "id", "--silent"])
        .ok();
    ws.write("more.json", r#"[{"id": 1, "name": "Cleo3"}, {"id": 3, "name": "Ruby"}]"#);
    ws.run(&["upsert", "dogs.db", "dogs", "more.json", "--pk", "id", "--silent"])
        .ok();
    let rows = ws.run(&["rows", "dogs.db", "dogs", "-c", "id", "-c", "name"]);
    assert_eq!(
        rows.stdout,
        "[{\"id\": 1, \"name\": \"Cleo3\"},\n {\"id\": 2, \"name\": \"Pancakes\"},\n \
{\"id\": 3, \"name\": \"Ruby\"}]\n"
    );
}

#[test]
fn upsert_requires_a_primary_key() {
    let ws = Workspace::new();
    ws.write("dogs.json", DOGS_JSON);
    let out = ws.run(&["upsert", "dogs.db", "dogs", "dogs.json"]);
    assert_eq!(out.status, 2);
    assert!(
        out.stderr.ends_with("Error: Missing option '--pk'.\n"),
        "unexpected stderr: {}",
        out.stderr
    );
}

#[test]
fn bulk_runs_a_statement_per_record() {
    let ws = Workspace::new();
    ws.write("dogs.json", DOGS_JSON);
    ws.run(&["insert", "dogs.db", "dogs", "dogs.json", "--pk", "id", "--silent"])
        .ok();
    ws.write(
        "updates.json",
        r#"[{"id": 1, "name": "Cleo2"}, {"id": 2, "name": "Pancakes2"}]"#,
    );
    let out = ws.run(&[
        "bulk",
        "dogs.db",
        "update dogs set name = :name where id = :id",
        "updates.json",
    ]);
    out.ok();
    let rows = ws.run(&["rows", "dogs.db", "dogs", "-c", "name"]);
    assert_eq!(
        rows.stdout,
        "[{\"name\": \"Cleo2\"},\n {\"name\": \"Pancakes2\"}]\n"
    );
}

#[test]
fn bulk_reports_sql_errors() {
    let ws = Workspace::new();
    ws.write("dogs.json", DOGS_JSON);
    let out = ws.run(&["bulk", "dogs.db", "nonsense", "dogs.json"]);
    assert_eq!(out.status, 1);
    assert_eq!(out.stderr, "Error: near \"nonsense\": syntax error\n");
}

#[test]
fn missing_input_file_is_a_usage_error() {
    let ws = Workspace::new();
    let out = ws.run(&["insert", "dogs.db", "dogs", "nope.json"]);
    assert_eq!(out.status, 2);
    assert!(
        out.stderr
            .ends_with("Error: Invalid value for 'FILE': 'nope.json': No such file or directory\n"),
        "unexpected stderr: {}",
        out.stderr
    );
    // The database is not created, because the argument fails to parse.
    assert!(!ws.path("dogs.db").exists());
}

#[test]
fn insert_files_stores_file_contents() {
    let ws = Workspace::new();
    ws.write_bytes("one.bin", &[0, 1, 2]);
    let out = ws.run(&[
        "insert-files",
        "files.db",
        "files",
        "one.bin",
        "-c",
        "name:name",
        "-c",
        "content:content",
        "-c",
        "size:size",
        "--pk",
        "name",
        "-s",
    ]);
    out.ok();
    let rows = ws.run(&["rows", "files.db", "files"]);
    assert_eq!(
        rows.stdout,
        "[{\"name\": \"one.bin\", \"content\": {\"$base64\": true, \"encoded\": \"AAEC\"}, \
\"size\": 3}]\n"
    );
}

#[test]
fn insert_files_rejects_unknown_column_definitions() {
    let ws = Workspace::new();
    ws.write("one.txt", "hi");
    let out = ws.run(&["insert-files", "f.db", "files", "one.txt", "-c", "x:nope", "-s"]);
    assert_eq!(out.status, 1);
    assert_eq!(
        out.stderr,
        "Error: 'nope' is not a valid column definition - options are name, path, fullpath, \
sha256, md5, mode, content, mtime, ctime, mtime_int, ctime_int, mtime_iso, ctime_iso, size, \
stem, suffix, content_text\n"
    );
}

#[test]
fn insert_files_hashes_content() {
    let ws = Workspace::new();
    ws.write("one.txt", "hi");
    ws.run(&[
        "insert-files",
        "f.db",
        "files",
        "one.txt",
        "-c",
        "sha256:sha256",
        "-c",
        "md5:md5",
        "-s",
    ])
    .ok();
    let rows = ws.run(&["rows", "f.db", "files"]);
    assert_eq!(
        rows.stdout,
        "[{\"sha256\": \"8f434346648f6b96df89dda901c5176b10a6d83961dd3c1ac88b59b2dc327aa4\", \
\"md5\": \"49f68a5c8493ec2c0bf489821c21fc3b\"}]\n"
    );
}
