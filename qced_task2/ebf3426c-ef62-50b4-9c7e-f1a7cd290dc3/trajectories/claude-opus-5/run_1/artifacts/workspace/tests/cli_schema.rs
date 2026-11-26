//! Tests for the commands that inspect or alter a schema, ported from
//! `tests/test_cli.py`, `tests/test_introspect.py`, `tests/test_transform.py`
//! and `tests/test_extract.py`.

mod harness;

use harness::Workspace;

/// A database with a `dogs` table holding two rows.
fn dogs() -> Workspace {
    let ws = Workspace::new();
    ws.write(
        "dogs.json",
        r#"[{"id": 1, "name": "Cleo", "age": 4}, {"id": 2, "name": "Pancakes", "age": 2}]"#,
    );
    ws.run(&["insert", "dogs.db", "dogs", "dogs.json", "--pk", "id", "--silent"])
        .ok();
    ws
}

#[test]
fn tables_lists_tables() {
    let ws = dogs();
    let out = ws.run(&["tables", "dogs.db"]);
    out.ok();
    assert_eq!(out.stdout, "[{\"table\": \"dogs\"}]\n");
}

#[test]
fn tables_with_counts_columns_and_schema() {
    let ws = dogs();
    let out = ws.run(&["tables", "dogs.db", "--counts", "--columns"]);
    out.ok();
    assert_eq!(
        out.stdout,
        "[{\"table\": \"dogs\", \"count\": 2, \"columns\": [\"id\", \"name\", \"age\"]}]\n"
    );
    let csv = ws.run(&["tables", "dogs.db", "--columns", "--csv"]);
    csv.ok();
    assert_eq!(csv.stdout, "table,columns\r\ndogs,\"id\nname\nage\"\r\n");
}

#[test]
fn tables_as_a_formatted_table() {
    let ws = dogs();
    let out = ws.run(&["tables", "dogs.db", "--counts", "-t"]);
    out.ok();
    assert_eq!(out.stdout, "table      count\n-------  -------\ndogs           2\n");
}

#[test]
fn views_lists_views() {
    let ws = dogs();
    ws.run(&["create-view", "dogs.db", "v", "select * from dogs"]).ok();
    let out = ws.run(&["views", "dogs.db", "--counts"]);
    out.ok();
    assert_eq!(out.stdout, "[{\"view\": \"v\", \"count\": 2}]\n");
}

#[test]
fn schema_for_one_table() {
    let ws = dogs();
    let out = ws.run(&["schema", "dogs.db", "dogs"]);
    out.ok();
    assert_eq!(
        out.stdout,
        "CREATE TABLE [dogs] (\n   [id] INTEGER PRIMARY KEY,\n   [name] TEXT,\n   [age] \
INTEGER\n)\n"
    );
}

#[test]
fn dump_outputs_a_sql_dump() {
    let ws = dogs();
    let out = ws.run(&["dump", "dogs.db"]);
    out.ok();
    assert_eq!(
        out.stdout,
        "BEGIN TRANSACTION;\nCREATE TABLE [dogs] (\n   [id] INTEGER PRIMARY KEY,\n   [name] \
TEXT,\n   [age] INTEGER\n);\nINSERT INTO \"dogs\" VALUES(1,'Cleo',4);\nINSERT INTO \"dogs\" \
VALUES(2,'Pancakes',2);\nCOMMIT;\n"
    );
}

#[test]
fn create_table_with_options() {
    let ws = Workspace::new();
    let out = ws.run(&[
        "create-table", "t.db", "people", "id", "integer", "name", "text", "height", "float",
        "photo", "blob", "--pk", "id",
    ]);
    out.ok();
    let schema = ws.run(&["schema", "t.db"]);
    assert_eq!(
        schema.stdout,
        "CREATE TABLE [people] (\n   [id] INTEGER PRIMARY KEY,\n   [name] TEXT,\n   [height] \
FLOAT,\n   [photo] BLOB\n);\n"
    );
}

#[test]
fn create_table_rejects_odd_column_lists() {
    let ws = Workspace::new();
    let out = ws.run(&["create-table", "t.db", "t", "id"]);
    assert_eq!(out.status, 1);
    assert_eq!(
        out.stderr,
        "Error: columns must be an even number of 'name' 'type' pairs\n"
    );
}

#[test]
fn create_table_rejects_unknown_types() {
    let ws = Workspace::new();
    let out = ws.run(&["create-table", "t.db", "t", "id", "bad"]);
    assert_eq!(out.status, 1);
    assert_eq!(
        out.stderr,
        "Error: column types must be one of ('INTEGER', 'TEXT', 'FLOAT', 'BLOB')\n"
    );
}

#[test]
fn create_table_refuses_to_overwrite() {
    let ws = dogs();
    let out = ws.run(&["create-table", "dogs.db", "dogs", "id", "integer"]);
    assert_eq!(out.status, 1);
    assert_eq!(
        out.stderr,
        "Error: Table \"dogs\" already exists. Use --replace to delete and replace it.\n"
    );
    ws.run(&["create-table", "dogs.db", "dogs", "id", "integer", "--ignore"])
        .ok();
    ws.run(&["create-table", "dogs.db", "dogs", "id", "integer", "--replace"])
        .ok();
    let schema = ws.run(&["schema", "dogs.db"]);
    assert_eq!(schema.stdout, "CREATE TABLE [dogs] (\n   [id] INTEGER\n);\n");
}

#[test]
fn create_table_strict_maps_float_to_real() {
    let ws = Workspace::new();
    ws.run(&[
        "create-table", "t.db", "t", "id", "integer", "w", "float", "--pk", "id", "--strict",
    ])
    .ok();
    let schema = ws.run(&["schema", "t.db"]);
    assert_eq!(
        schema.stdout,
        "CREATE TABLE [t] (\n   [id] INTEGER PRIMARY KEY,\n   [w] REAL\n) STRICT;\n"
    );
}

#[test]
fn add_column_with_type() {
    let ws = dogs();
    ws.run(&["add-column", "dogs.db", "dogs", "weight", "float"]).ok();
    let schema = ws.run(&["schema", "dogs.db"]);
    assert!(schema.stdout.contains("[weight] FLOAT"), "{}", schema.stdout);
}

#[test]
fn add_column_reports_duplicates() {
    let ws = dogs();
    let out = ws.run(&["add-column", "dogs.db", "dogs", "name"]);
    assert_eq!(out.status, 1);
    assert_eq!(out.stderr, "Error: duplicate column name: name\n");
    ws.run(&["add-column", "dogs.db", "dogs", "name", "--ignore"]).ok();
}

#[test]
fn add_foreign_key_rewrites_the_table() {
    let ws = Workspace::new();
    ws.run(&["create-table", "b.db", "authors", "id", "integer", "--pk", "id"])
        .ok();
    ws.run(&[
        "create-table", "b.db", "books", "id", "integer", "author_id", "integer", "--pk", "id",
    ])
    .ok();
    ws.run(&["add-foreign-key", "b.db", "books", "author_id", "authors", "id"])
        .ok();
    let schema = ws.run(&["schema", "b.db", "books"]);
    assert_eq!(
        schema.stdout,
        "CREATE TABLE \"books\" (\n   [id] INTEGER PRIMARY KEY,\n   [author_id] INTEGER \
REFERENCES [authors]([id])\n)\n"
    );
}

#[test]
fn add_foreign_key_guesses_the_other_table() {
    let ws = Workspace::new();
    ws.run(&["create-table", "b.db", "authors", "id", "integer", "--pk", "id"])
        .ok();
    ws.run(&[
        "create-table", "b.db", "books", "id", "integer", "author_id", "integer", "--pk", "id",
    ])
    .ok();
    ws.run(&["add-foreign-key", "b.db", "books", "author_id"]).ok();
    let schema = ws.run(&["schema", "b.db", "books"]);
    assert!(
        schema.stdout.contains("REFERENCES [authors]([id])"),
        "{}",
        schema.stdout
    );
}

#[test]
fn add_foreign_keys_requires_groups_of_four() {
    let ws = Workspace::new();
    ws.run(&["create-table", "b.db", "t", "id", "integer", "--pk", "id"])
        .ok();
    let out = ws.run(&["add-foreign-keys", "b.db", "t", "id", "t"]);
    assert_eq!(out.status, 1);
    assert_eq!(
        out.stderr,
        "Error: Each foreign key requires four values: table, column, other_table, other_column\n"
    );
}

#[test]
fn transform_drops_and_renames_columns() {
    let ws = dogs();
    ws.run(&["transform", "dogs.db", "dogs", "--drop", "age", "--rename", "name", "title"])
        .ok();
    let schema = ws.run(&["schema", "dogs.db"]);
    assert_eq!(
        schema.stdout,
        "CREATE TABLE \"dogs\" (\n   [id] INTEGER PRIMARY KEY,\n   [title] TEXT\n);\n"
    );
    let rows = ws.run(&["rows", "dogs.db", "dogs"]);
    assert_eq!(
        rows.stdout,
        "[{\"id\": 1, \"title\": \"Cleo\"},\n {\"id\": 2, \"title\": \"Pancakes\"}]\n"
    );
}

#[test]
fn transform_changes_types() {
    let ws = dogs();
    ws.run(&["transform", "dogs.db", "dogs", "--type", "age", "text"]).ok();
    let schema = ws.run(&["schema", "dogs.db"]);
    assert!(schema.stdout.contains("[age] TEXT"), "{}", schema.stdout);
}

#[test]
fn transform_sql_only_prints_statements() {
    let ws = dogs();
    let out = ws.run(&["transform", "dogs.db", "dogs", "--drop", "age", "--sql"]);
    out.ok();
    assert!(out.stdout.starts_with("CREATE TABLE [dogs_new_"), "{}", out.stdout);
    assert!(out.stdout.contains("DROP TABLE [dogs];"), "{}", out.stdout);
    // Nothing was actually changed.
    let schema = ws.run(&["schema", "dogs.db"]);
    assert!(schema.stdout.contains("[age] INTEGER"), "{}", schema.stdout);
}

#[test]
fn transform_adds_and_removes_primary_keys() {
    let ws = dogs();
    ws.run(&["transform", "dogs.db", "dogs", "--pk-none"]).ok();
    let schema = ws.run(&["schema", "dogs.db"]);
    assert!(!schema.stdout.contains("PRIMARY KEY"), "{}", schema.stdout);
    ws.run(&["transform", "dogs.db", "dogs", "--pk", "name"]).ok();
    let schema = ws.run(&["schema", "dogs.db"]);
    assert!(
        schema.stdout.contains("[name] TEXT PRIMARY KEY"),
        "{}",
        schema.stdout
    );
}

#[test]
fn transform_sets_not_null_and_defaults() {
    let ws = dogs();
    ws.run(&[
        "transform", "dogs.db", "dogs", "--not-null", "name", "--default", "age", "1",
    ])
    .ok();
    let schema = ws.run(&["schema", "dogs.db"]);
    assert!(
        schema.stdout.contains("[name] TEXT NOT NULL"),
        "{}",
        schema.stdout
    );
    assert!(
        schema.stdout.contains("[age] INTEGER DEFAULT '1'"),
        "{}",
        schema.stdout
    );
}

#[test]
fn extract_moves_a_column_into_a_lookup_table() {
    let ws = dogs();
    ws.run(&["extract", "dogs.db", "dogs", "name"]).ok();
    let schema = ws.run(&["schema", "dogs.db"]);
    assert_eq!(
        schema.stdout,
        "CREATE TABLE [name] (\n   [id] INTEGER PRIMARY KEY,\n   [name] TEXT\n);\nCREATE TABLE \
\"dogs\" (\n   [id] INTEGER PRIMARY KEY,\n   [name_id] INTEGER REFERENCES [name]([id]),\n   \
[age] INTEGER\n);\nCREATE UNIQUE INDEX [idx_name_name]\n    ON [name] ([name]);\n"
    );
    let rows = ws.run(&["rows", "dogs.db", "dogs"]);
    assert_eq!(
        rows.stdout,
        "[{\"id\": 1, \"name_id\": 1, \"age\": 4},\n {\"id\": 2, \"name_id\": 2, \"age\": 2}]\n"
    );
}

#[test]
fn drop_table_and_view() {
    let ws = dogs();
    ws.run(&["create-view", "dogs.db", "v", "select 1"]).ok();
    ws.run(&["drop-view", "dogs.db", "v"]).ok();
    ws.run(&["drop-table", "dogs.db", "dogs"]).ok();
    let out = ws.run(&["tables", "dogs.db"]);
    out.ok();
    assert_eq!(out.stdout, "[]\n");
    let missing = ws.run(&["drop-table", "dogs.db", "dogs"]);
    assert_eq!(missing.status, 1);
    assert_eq!(missing.stderr, "Error: Table \"dogs\" does not exist\n");
    ws.run(&["drop-table", "dogs.db", "dogs", "--ignore"]).ok();
}

#[test]
fn duplicate_and_rename() {
    let ws = dogs();
    ws.run(&["duplicate", "dogs.db", "dogs", "dogs2"]).ok();
    ws.run(&["rename-table", "dogs.db", "dogs2", "dogs3"]).ok();
    let out = ws.run(&["tables", "dogs.db"]);
    assert_eq!(
        out.stdout,
        "[{\"table\": \"dogs\"},\n {\"table\": \"dogs3\"}]\n"
    );
    let missing = ws.run(&["duplicate", "dogs.db", "nope", "x"]);
    assert_eq!(missing.status, 1);
    assert_eq!(missing.stderr, "Error: Table \"nope\" does not exist\n");
}

#[test]
fn create_index_and_indexes() {
    let ws = dogs();
    ws.run(&["create-index", "dogs.db", "dogs", "name"]).ok();
    let schema = ws.run(&["schema", "dogs.db"]);
    assert!(
        schema
            .stdout
            .contains("CREATE INDEX [idx_dogs_name]\n    ON [dogs] ([name]);"),
        "{}",
        schema.stdout
    );
    let out = ws.run(&["indexes", "dogs.db"]);
    out.ok();
    assert_eq!(
        out.stdout,
        "[{\"table\": \"dogs\", \"index_name\": \"idx_dogs_name\", \"seqno\": 0, \"cid\": 1, \
\"name\": \"name\", \"desc\": 0, \"coll\": \"BINARY\", \"key\": 1}]\n"
    );
}

#[test]
fn create_index_descending() {
    let ws = dogs();
    ws.run(&["create-index", "dogs.db", "dogs", "--", "-name"]).ok();
    let schema = ws.run(&["schema", "dogs.db"]);
    assert!(
        schema.stdout.contains("ON [dogs] ([name] desc);"),
        "{}",
        schema.stdout
    );
}

#[test]
fn index_foreign_keys_creates_indexes() {
    let ws = Workspace::new();
    ws.run(&["create-table", "b.db", "authors", "id", "integer", "--pk", "id"])
        .ok();
    ws.run(&[
        "create-table", "b.db", "books", "id", "integer", "author_id", "integer", "--pk", "id",
        "--fk", "author_id", "authors", "id",
    ])
    .ok();
    ws.run(&["index-foreign-keys", "b.db"]).ok();
    let schema = ws.run(&["schema", "b.db"]);
    assert!(
        schema.stdout.contains("[idx_books_author_id]"),
        "{}",
        schema.stdout
    );
}

#[test]
fn wal_mode_can_be_toggled() {
    let ws = dogs();
    ws.run(&["enable-wal", "dogs.db"]).ok();
    let mode = ws.run(&["dogs.db", "pragma journal_mode", "-r"]);
    mode.ok();
    assert_eq!(mode.stdout, "wal");
    ws.run(&["disable-wal", "dogs.db"]).ok();
    let mode = ws.run(&["dogs.db", "pragma journal_mode", "-r"]);
    assert_eq!(mode.stdout, "delete");
}

#[test]
fn counts_table_is_maintained_by_triggers() {
    let ws = dogs();
    ws.run(&["enable-counts", "dogs.db"]).ok();
    let out = ws.run(&["dogs.db", "select * from _counts"]);
    out.ok();
    assert_eq!(out.stdout, "[{\"table\": \"dogs\", \"count\": 2}]\n");
    ws.run(&["dogs.db", "insert into dogs (id, name) values (3, 'Ruby')"])
        .ok();
    let out = ws.run(&["dogs.db", "select count from _counts"]);
    assert_eq!(out.stdout, "[{\"count\": 3}]\n");
    ws.run(&["reset-counts", "dogs.db"]).ok();
    let out = ws.run(&["dogs.db", "select count from _counts"]);
    assert_eq!(out.stdout, "[{\"count\": 3}]\n");
}

#[test]
fn enable_counts_rejects_unknown_tables() {
    let ws = dogs();
    let out = ws.run(&["enable-counts", "dogs.db", "nope"]);
    assert_eq!(out.status, 1);
    assert_eq!(out.stderr, "Error: Invalid tables: ['nope']\n");
}

#[test]
fn triggers_are_listed() {
    let ws = dogs();
    ws.run(&["enable-fts", "dogs.db", "dogs", "name", "--create-triggers"])
        .ok();
    let out = ws.run(&["dogs.db", "select name from sqlite_master where type = 'trigger'"]);
    out.ok();
    assert_eq!(
        out.stdout,
        "[{\"name\": \"dogs_ai\"},\n {\"name\": \"dogs_ad\"},\n {\"name\": \"dogs_au\"}]\n"
    );
    let triggers = ws.run(&["triggers", "dogs.db", "--arrays"]);
    triggers.ok();
    assert!(triggers.stdout.contains("\"dogs_ai\""), "{}", triggers.stdout);
}
