//! Tests for `insert`, `upsert`, `bulk` and `insert-files`.

mod common;

use common::{Ctx, DOGS};

#[test]
fn insert_json_from_stdin() {
    let ctx = Ctx::new();
    let result = ctx.run_stdin(
        &["insert", "dogs.db", "dogs", "-"],
        br#"{"name": "Cleo", "age": 4}"#,
    );
    assert_eq!(result.ok(), "");
    assert_eq!(
        ctx.rows("dogs.db", "dogs"),
        "[{\"name\": \"Cleo\", \"age\": 4}]\n"
    );
}

#[test]
fn insert_json_array_with_pk() {
    let ctx = Ctx::new();
    ctx.write("dogs.json", DOGS);
    // Reading from a file shows a progress bar, which prints an empty line.
    assert_eq!(
        ctx.run(&["insert", "dogs.db", "dogs", "dogs.json", "--pk", "id"])
            .ok(),
        "\n"
    );
    assert_eq!(
        ctx.schema("dogs.db"),
        "CREATE TABLE [dogs] (\n   [id] INTEGER PRIMARY KEY,\n   [name] TEXT,\n   [age] FLOAT\n);\n"
    );
}

#[test]
fn insert_silent_hides_the_progress_bar() {
    let ctx = Ctx::new();
    ctx.write("dogs.json", DOGS);
    assert_eq!(
        ctx.run(&["insert", "dogs.db", "dogs", "dogs.json", "--silent"])
            .ok(),
        ""
    );
}

#[test]
fn insert_invalid_json_error() {
    let ctx = Ctx::new();
    let result = ctx.run_stdin(&["insert", "dogs.db", "dogs", "-"], b"name,age\nCleo,4");
    assert_eq!(result.code, 1);
    assert_eq!(
        result.stderr,
        "Error: Invalid JSON - use --csv for CSV or --tsv for TSV files\n\n\
         JSON error: Expecting value: line 1 column 1 (char 0)\n"
    );
    // The database file is still created.
    assert_eq!(ctx.dump("dogs.db"), "BEGIN TRANSACTION;\nCOMMIT;\n");
}

#[test]
fn insert_suggests_alter_if_column_missing() {
    let ctx = Ctx::new();
    ctx.run_stdin(&["insert", "dogs.db", "dogs", "-"], br#"{"id": 1}"#)
        .ok();
    let result = ctx.run_stdin(
        &["insert", "dogs.db", "dogs", "-"],
        br#"{"id": 2, "age": 43}"#,
    );
    assert_eq!(result.code, 1);
    assert_eq!(
        result.stderr,
        "Error: table dogs has no column named age\n\n\
         Try using --alter to add additional columns\n"
    );
}

#[test]
fn insert_alter_adds_columns() {
    let ctx = Ctx::new();
    ctx.run_stdin(&["insert", "dogs.db", "dogs", "-"], br#"{"id": 1}"#)
        .ok();
    ctx.run_stdin(
        &["insert", "dogs.db", "dogs", "-", "--alter"],
        br#"{"id": 2, "age": 43}"#,
    )
    .ok();
    assert_eq!(
        ctx.schema("dogs.db"),
        "CREATE TABLE [dogs] (\n   [id] INTEGER\n, [age] INTEGER);\n"
    );
}

#[test]
fn insert_replace_and_ignore() {
    let ctx = Ctx::new();
    ctx.run_stdin(
        &["insert", "dogs.db", "dogs", "-", "--pk", "id"],
        br#"{"id": 1, "name": "Cleo"}"#,
    )
    .ok();
    let dupe = br#"{"id": 1, "name": "Nixie"}"#;
    let result = ctx.run_stdin(&["insert", "dogs.db", "dogs", "-", "--pk", "id"], dupe);
    assert_eq!(result.code, 1);
    assert_eq!(
        result.stderr,
        "Error: UNIQUE constraint failed: dogs.id\n\n\
         sql = INSERT INTO [dogs] ([id], [name]) VALUES (?, ?);\n\
         parameters = [1, 'Nixie']\n"
    );
    ctx.run_stdin(
        &["insert", "dogs.db", "dogs", "-", "--pk", "id", "--ignore"],
        dupe,
    )
    .ok();
    assert_eq!(
        ctx.rows("dogs.db", "dogs"),
        "[{\"id\": 1, \"name\": \"Cleo\"}]\n"
    );
    ctx.run_stdin(
        &["insert", "dogs.db", "dogs", "-", "--pk", "id", "--replace"],
        dupe,
    )
    .ok();
    assert_eq!(
        ctx.rows("dogs.db", "dogs"),
        "[{\"id\": 1, \"name\": \"Nixie\"}]\n"
    );
}

#[test]
fn insert_truncate() {
    let ctx = Ctx::new();
    ctx.run_stdin(
        &["insert", "dogs.db", "dogs", "-", "--pk", "id"],
        br#"{"id": 1, "name": "Cleo"}"#,
    )
    .ok();
    ctx.run_stdin(
        &["insert", "dogs.db", "dogs", "-", "--pk", "id", "--truncate"],
        br#"{"id": 2, "name": "Nixie"}"#,
    )
    .ok();
    assert_eq!(
        ctx.rows("dogs.db", "dogs"),
        "[{\"id\": 2, \"name\": \"Nixie\"}]\n"
    );
}

#[test]
fn insert_nl_json() {
    let ctx = Ctx::new();
    ctx.run_stdin(
        &["insert", "dogs.db", "dogs", "-", "--nl"],
        b"{\"id\": 1}\n\n{\"id\": 2}\n",
    )
    .ok();
    assert_eq!(ctx.rows("dogs.db", "dogs"), "[{\"id\": 1},\n {\"id\": 2}]\n");
}

#[test]
fn insert_csv_and_tsv() {
    let ctx = Ctx::new();
    ctx.run_stdin(
        &["insert", "dogs.db", "dogs", "-", "--csv"],
        b"id,name\n1,Cleo\n",
    )
    .ok();
    ctx.run_stdin(
        &["insert", "dogs.db", "cats", "-", "--tsv"],
        b"id\tname\n1\tKitty\n",
    )
    .ok();
    assert_eq!(
        ctx.schema("dogs.db"),
        "CREATE TABLE [dogs] (\n   [id] TEXT,\n   [name] TEXT\n);\n\
         CREATE TABLE [cats] (\n   [id] TEXT,\n   [name] TEXT\n);\n"
    );
}

#[test]
fn insert_csv_detect_types() {
    let ctx = Ctx::new();
    ctx.run_stdin(
        &["insert", "dogs.db", "dogs", "-", "--csv", "--detect-types"],
        b"id,name,weight\n1,Cleo,5.5\n",
    )
    .ok();
    assert_eq!(
        ctx.schema("dogs.db"),
        "CREATE TABLE \"dogs\" (\n   [id] INTEGER,\n   [name] TEXT,\n   [weight] FLOAT\n);\n"
    );
}

#[test]
fn insert_csv_empty_null() {
    let ctx = Ctx::new();
    ctx.run_stdin(
        &["insert", "dogs.db", "dogs", "-", "--csv", "--empty-null"],
        b"id,name\n1,\n",
    )
    .ok();
    assert_eq!(
        ctx.rows("dogs.db", "dogs"),
        "[{\"id\": \"1\", \"name\": null}]\n"
    );
}

#[test]
fn insert_csv_no_headers() {
    let ctx = Ctx::new();
    ctx.run_stdin(
        &["insert", "dogs.db", "dogs", "-", "--csv", "--no-headers"],
        b"1,Cleo\n2,Pancakes\n",
    )
    .ok();
    assert_eq!(
        ctx.rows("dogs.db", "dogs"),
        "[{\"untitled_1\": \"1\", \"untitled_2\": \"Cleo\"},\n \
         {\"untitled_1\": \"2\", \"untitled_2\": \"Pancakes\"}]\n"
    );
}

#[test]
fn insert_csv_delimiter_and_sniff() {
    let ctx = Ctx::new();
    ctx.run_stdin(
        &["insert", "dogs.db", "dogs", "-", "--csv", "--delimiter", ";"],
        b"id;name\n1;Cleo\n",
    )
    .ok();
    ctx.run_stdin(
        &["insert", "dogs.db", "sniffed", "-", "--sniff"],
        b"id;name\n1;Cleo\n",
    )
    .ok();
    assert_eq!(
        ctx.rows("dogs.db", "dogs"),
        ctx.rows("dogs.db", "sniffed")
    );
}

#[test]
fn insert_csv_bom_is_stripped_by_default() {
    let ctx = Ctx::new();
    ctx.write("bom.csv", b"\xef\xbb\xbfname,age\nCleo,5");
    ctx.run(&["insert", "dogs.db", "fixed", "bom.csv", "--csv"])
        .ok();
    ctx.run(&[
        "insert",
        "dogs.db",
        "broken",
        "bom.csv",
        "--csv",
        "--encoding",
        "utf-8",
    ])
    .ok();
    assert_eq!(
        ctx.schema("dogs.db"),
        "CREATE TABLE [fixed] (\n   [name] TEXT,\n   [age] TEXT\n);\n\
         CREATE TABLE [broken] (\n   [\u{feff}name] TEXT,\n   [age] TEXT\n);\n"
    );
}

#[test]
fn insert_encoding_error_then_latin1() {
    let ctx = Ctx::new();
    let mut latin1: Vec<u8> = b"date,name\n2020-03-04,S".to_vec();
    latin1.push(0xe3);
    latin1.extend_from_slice(b"o Paulo\n");
    ctx.write("places.csv", &latin1);
    let result = ctx.run(&["insert", "places.db", "places", "places.csv", "--csv"]);
    assert_eq!(result.code, 1);
    assert_eq!(
        result.stderr,
        "Error: 'utf-8' codec can't decode byte 0xe3 in position 22: invalid continuation byte\n\n\
         The input you provided uses a character encoding other than utf-8.\n\n\
         You can fix this by passing the --encoding= option with the encoding of the file.\n\n\
         If you do not know the encoding, running 'file filename.csv' may tell you.\n\n\
         It's often worth trying: --encoding=latin-1\n"
    );
    ctx.run(&[
        "insert",
        "places.db",
        "places",
        "places.csv",
        "--csv",
        "--encoding",
        "latin-1",
    ])
    .ok();
    assert_eq!(
        ctx.rows("places.db", "places"),
        "[{\"date\": \"2020-03-04\", \"name\": \"S\\u00e3o Paulo\"}]\n"
    );
}

#[test]
fn insert_lines_and_text() {
    let ctx = Ctx::new();
    ctx.run_stdin(
        &["insert", "dogs.db", "lines", "-", "--lines"],
        b"one\ntwo\n",
    )
    .ok();
    ctx.run_stdin(&["insert", "dogs.db", "text", "-", "--text"], b"one\ntwo\n")
        .ok();
    assert_eq!(
        ctx.rows("dogs.db", "lines"),
        "[{\"line\": \"one\"},\n {\"line\": \"two\"}]\n"
    );
    assert_eq!(
        ctx.rows("dogs.db", "text"),
        "[{\"text\": \"one\\ntwo\\n\"}]\n"
    );
}

#[test]
fn insert_flatten() {
    let ctx = Ctx::new();
    ctx.run_stdin(
        &["insert", "dogs.db", "items", "-", "--flatten"],
        br#"{"nested": {"data": 4}}"#,
    )
    .ok();
    assert_eq!(
        ctx.rows("dogs.db", "items"),
        "[{\"nested_data\": 4}]\n"
    );
}

#[test]
fn insert_nested_json_is_stored_as_text() {
    let ctx = Ctx::new();
    ctx.run_stdin(
        &["insert", "dogs.db", "items", "-"],
        br#"{"a": {"b": 1}, "c": [1, 2]}"#,
    )
    .ok();
    assert_eq!(
        ctx.rows("dogs.db", "items"),
        "[{\"a\": \"{\\\"b\\\": 1}\", \"c\": \"[1, 2]\"}]\n"
    );
}

#[test]
fn insert_base64_values() {
    let ctx = Ctx::new();
    ctx.run_stdin(
        &["insert", "dogs.db", "items", "-"],
        br#"{"content": {"$base64": true, "encoded": "aGVsbG8="}}"#,
    )
    .ok();
    assert_eq!(
        ctx.run(&["dogs.db", "select hex(content) as h from items"]).ok(),
        "[{\"h\": \"68656C6C6F\"}]\n"
    );
}

#[test]
fn insert_integer_overflow_error() {
    let ctx = Ctx::new();
    let result = ctx.run_stdin(
        &["insert", "items.db", "items", "-"],
        br#"{"bignumber": 34223049823094832094802398430298048240}"#,
    );
    assert_eq!(result.code, 1);
    assert_eq!(
        result.stderr,
        "Error: Python int too large to convert to SQLite INTEGER\n\n\
         sql = INSERT INTO [items] ([bignumber]) VALUES (?);\n\
         parameters = [34223049823094832094802398430298048240]\n"
    );
}

#[test]
fn insert_option_combination_errors() {
    let ctx = Ctx::new();
    for (args, message) in [
        (
            vec!["insert", "d.db", "t", "-", "--nl", "--csv"],
            "Error: Use just one of --nl, --csv or --tsv\n",
        ),
        (
            vec!["insert", "d.db", "t", "-", "--csv", "--flatten"],
            "Error: --flatten cannot be used with --csv or --tsv\n",
        ),
        (
            vec!["insert", "d.db", "t", "-", "--empty-null"],
            "Error: --empty-null can only be used with --csv or --tsv\n",
        ),
        (
            vec!["insert", "d.db", "t", "-", "--encoding", "latin-1"],
            "Error: --encoding must be used with --csv or --tsv\n",
        ),
    ] {
        let result = ctx.run_stdin(&args, b"");
        assert_eq!(result.code, 1);
        assert_eq!(result.stderr, message);
    }
}

#[test]
fn insert_not_null_and_default() {
    let ctx = Ctx::new();
    ctx.run_stdin(
        &[
            "insert", "dogs.db", "dogs", "-", "--not-null", "name", "--default", "age", "1",
        ],
        br#"{"name": "Cleo", "age": 5}"#,
    )
    .ok();
    assert_eq!(
        ctx.schema("dogs.db"),
        "CREATE TABLE [dogs] (\n   [name] TEXT NOT NULL,\n   [age] INTEGER DEFAULT '1'\n);\n"
    );
}

#[test]
fn insert_stop_after() {
    let ctx = Ctx::new();
    ctx.run_stdin(
        &["insert", "dogs.db", "dogs", "-", "--nl", "--stop-after", "1"],
        b"{\"id\": 1}\n{\"id\": 2}\n",
    )
    .ok();
    assert_eq!(ctx.rows("dogs.db", "dogs"), "[{\"id\": 1}]\n");
}

#[test]
fn insert_rows_must_be_dictionaries() {
    let ctx = Ctx::new();
    let result = ctx.run_stdin(&["insert", "dogs.db", "dogs", "-"], b"[1, 2]");
    assert_eq!(result.code, 1);
    assert_eq!(
        result.stderr,
        "Error: Rows must all be dictionaries, got: 1\n"
    );
}

#[test]
fn upsert_updates_existing_rows() {
    let ctx = Ctx::new();
    ctx.run_stdin(
        &["insert", "dogs.db", "dogs", "-", "--pk", "id"],
        br#"[{"id": 1, "name": "Cleo"}, {"id": 2, "name": "Nixie"}]"#,
    )
    .ok();
    ctx.run_stdin(
        &["upsert", "dogs.db", "dogs", "-", "--pk", "id"],
        br#"[{"id": 1, "name": "Cleo updated"}, {"id": 3, "name": "New"}]"#,
    )
    .ok();
    assert_eq!(
        ctx.rows("dogs.db", "dogs"),
        "[{\"id\": 1, \"name\": \"Cleo updated\"},\n \
         {\"id\": 2, \"name\": \"Nixie\"},\n \
         {\"id\": 3, \"name\": \"New\"}]\n"
    );
}

#[test]
fn upsert_requires_pk() {
    let ctx = Ctx::new();
    let result = ctx.run_stdin(&["upsert", "dogs.db", "dogs", "-"], b"{}");
    assert_eq!(result.code, 2);
    assert_eq!(
        result.stderr,
        "Usage: sqlite-utils upsert [OPTIONS] PATH TABLE FILE\n\
         Try 'sqlite-utils upsert --help' for help.\n\n\
         Error: Missing option '--pk'.\n"
    );
}

#[test]
fn upsert_alter_reports_missing_column() {
    let ctx = Ctx::new();
    ctx.run_stdin(
        &["insert", "dogs.db", "dogs", "-", "--pk", "id"],
        br#"{"id": 1, "name": "Cleo"}"#,
    )
    .ok();
    let result = ctx.run_stdin(
        &["upsert", "dogs.db", "dogs", "-", "--pk", "id"],
        br#"{"id": 1, "age": 5}"#,
    );
    assert_eq!(result.code, 1);
    assert_eq!(
        result.stderr,
        "Error: no such column: age\n\n\
         sql = UPDATE [dogs] SET [age] = ? WHERE [id] = ?\n\
         parameters = [5, 1]\n"
    );
    ctx.run_stdin(
        &["upsert", "dogs.db", "dogs", "-", "--pk", "id", "--alter"],
        br#"{"id": 1, "age": 5}"#,
    )
    .ok();
    assert_eq!(
        ctx.rows("dogs.db", "dogs"),
        "[{\"id\": 1, \"name\": \"Cleo\", \"age\": 5}]\n"
    );
}

#[test]
fn bulk_runs_sql_for_each_record() {
    let ctx = Ctx::new();
    ctx.run_stdin(
        &["insert", "dogs.db", "dogs", "-", "--pk", "id"],
        br#"[{"id": 1, "name": "Cleo"}, {"id": 2, "name": "Nixie"}]"#,
    )
    .ok();
    ctx.run_stdin(
        &[
            "bulk",
            "dogs.db",
            "update dogs set name = :name where id = :id",
            "-",
        ],
        br#"[{"id": 1, "name": "One"}, {"id": 2, "name": "Two"}]"#,
    )
    .ok();
    assert_eq!(
        ctx.rows("dogs.db", "dogs"),
        "[{\"id\": 1, \"name\": \"One\"},\n {\"id\": 2, \"name\": \"Two\"}]\n"
    );
}

#[test]
fn bulk_reports_sql_errors() {
    let ctx = Ctx::new();
    let result = ctx.run_stdin(
        &["bulk", "dogs.db", "update nope set name = :name", "-"],
        br#"[{"name": "One"}]"#,
    );
    assert_eq!(result.code, 1);
    assert_eq!(result.stderr, "Error: no such table: nope\n");
}

#[test]
fn insert_files_defaults() {
    let ctx = Ctx::new();
    ctx.write("one.txt", b"hello");
    assert_eq!(
        ctx.run(&["insert-files", "files.db", "files", "one.txt"]).ok(),
        "\n"
    );
    assert_eq!(
        ctx.schema("files.db"),
        "CREATE TABLE [files] (\n   [path] TEXT PRIMARY KEY,\n   [content] BLOB,\n   [size] INTEGER\n);\n"
    );
    assert_eq!(
        ctx.run(&["files.db", "select path, size from files"]).ok(),
        "[{\"path\": \"one.txt\", \"size\": 5}]\n"
    );
}

#[test]
fn insert_files_column_definitions() {
    let ctx = Ctx::new();
    ctx.write("one.txt", b"hello");
    ctx.run(&[
        "insert-files",
        "files.db",
        "files",
        "one.txt",
        "-c",
        "name:name",
        "-c",
        "sha:sha256",
        "-c",
        "md:md5",
        "-c",
        "text:content_text",
        "--pk",
        "name",
    ])
    .ok();
    assert_eq!(
        ctx.rows("files.db", "files"),
        "[{\"name\": \"one.txt\", \"sha\": \"2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824\", \
         \"md\": \"5d41402abc4b2a76b9719d911017c592\", \"text\": \"hello\"}]\n"
    );
}

#[test]
fn insert_files_invalid_column() {
    let ctx = Ctx::new();
    ctx.write("one.txt", b"hello");
    let result = ctx.run(&["insert-files", "files.db", "files", "one.txt", "-c", "x:nope"]);
    assert_eq!(result.code, 1);
    assert_eq!(
        result.stderr,
        "Error: 'nope' is not a valid column definition - options are name, path, fullpath, \
         sha256, md5, mode, content, mtime, ctime, mtime_int, ctime_int, mtime_iso, ctime_iso, \
         size, stem, suffix, content_text\n"
    );
}

#[test]
fn insert_files_from_stdin() {
    let ctx = Ctx::new();
    ctx.run_stdin(
        &["insert-files", "files.db", "files", "-", "--name", "stdin.txt"],
        b"hello",
    )
    .ok();
    assert_eq!(
        ctx.run(&["files.db", "select path, size from files"]).ok(),
        "[{\"path\": \"stdin.txt\", \"size\": 5}]\n"
    );
}
