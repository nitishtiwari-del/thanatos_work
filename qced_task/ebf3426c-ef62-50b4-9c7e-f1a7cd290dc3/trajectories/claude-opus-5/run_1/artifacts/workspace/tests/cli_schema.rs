//! Tests for the commands that change the schema, plus maintenance commands.

mod common;

use common::{Ctx, DOGS};

fn dogs_db(ctx: &Ctx) {
    ctx.run_stdin(&["insert", "dogs.db", "dogs", "-", "--pk", "id"], DOGS)
        .ok();
}

#[test]
fn create_database_and_wal() {
    let ctx = Ctx::new();
    ctx.run(&["create-database", "new.db"]).ok();
    assert!(ctx.path("new.db").exists());
    assert_eq!(
        ctx.run(&["new.db", "PRAGMA journal_mode"]).ok(),
        "[{\"journal_mode\": \"delete\"}]\n"
    );
    ctx.run(&["create-database", "wal.db", "--enable-wal"]).ok();
    assert_eq!(
        ctx.run(&["wal.db", "PRAGMA journal_mode"]).ok(),
        "[{\"journal_mode\": \"wal\"}]\n"
    );
    ctx.run(&["disable-wal", "wal.db"]).ok();
    assert_eq!(
        ctx.run(&["wal.db", "PRAGMA journal_mode"]).ok(),
        "[{\"journal_mode\": \"delete\"}]\n"
    );
}

#[test]
fn create_table() {
    let ctx = Ctx::new();
    ctx.run(&[
        "create-table", "t.db", "people", "id", "integer", "name", "text", "height", "float",
        "photo", "blob", "--pk", "id",
    ])
    .ok();
    assert_eq!(
        ctx.schema("t.db"),
        "CREATE TABLE [people] (\n   [id] INTEGER PRIMARY KEY,\n   [name] TEXT,\n   \
         [height] FLOAT,\n   [photo] BLOB\n);\n"
    );
}

#[test]
fn create_table_errors() {
    let ctx = Ctx::new();
    let result = ctx.run(&["create-table", "t.db", "t", "id"]);
    assert_eq!(result.code, 1);
    assert_eq!(
        result.stderr,
        "Error: columns must be an even number of 'name' 'type' pairs\n"
    );
    let result = ctx.run(&["create-table", "t.db", "t", "id", "bogus"]);
    assert_eq!(result.code, 1);
    assert_eq!(
        result.stderr,
        "Error: column types must be one of ('INTEGER', 'TEXT', 'FLOAT', 'BLOB')\n"
    );
    ctx.run(&["create-table", "t.db", "t", "id", "integer"]).ok();
    let result = ctx.run(&["create-table", "t.db", "t", "id", "integer"]);
    assert_eq!(result.code, 1);
    assert_eq!(
        result.stderr,
        "Error: Table \"t\" already exists. Use --replace to delete and replace it.\n"
    );
    // --ignore does nothing, --replace recreates
    ctx.run(&["create-table", "t.db", "t", "id", "integer", "--ignore"])
        .ok();
    ctx.run(&["create-table", "t.db", "t", "name", "text", "--replace"])
        .ok();
    assert_eq!(
        ctx.schema("t.db"),
        "CREATE TABLE [t] (\n   [name] TEXT\n);\n"
    );
}

#[test]
fn create_table_not_null_default_and_fk() {
    let ctx = Ctx::new();
    ctx.run(&["create-table", "t.db", "species", "id", "integer", "--pk", "id"])
        .ok();
    ctx.run(&[
        "create-table",
        "t.db",
        "trees",
        "id",
        "integer",
        "name",
        "text",
        "species_id",
        "integer",
        "--not-null",
        "name",
        "--default",
        "name",
        "unknown",
        "--fk",
        "species_id",
        "species",
        "id",
    ])
    .ok();
    assert_eq!(
        ctx.run(&["schema", "t.db", "trees"]).ok(),
        "CREATE TABLE [trees] (\n   [id] INTEGER,\n   [name] TEXT NOT NULL DEFAULT 'unknown',\n   \
         [species_id] INTEGER REFERENCES [species]([id])\n)\n"
    );
}

#[test]
fn create_table_strict() {
    let ctx = Ctx::new();
    ctx.run(&[
        "create-table", "t.db", "t", "id", "integer", "f", "float", "--strict",
    ])
    .ok();
    assert_eq!(
        ctx.schema("t.db"),
        "CREATE TABLE [t] (\n   [id] INTEGER,\n   [f] REAL\n) STRICT;\n"
    );
}

#[test]
fn create_and_drop_view() {
    let ctx = Ctx::new();
    dogs_db(&ctx);
    ctx.run(&["create-view", "dogs.db", "v", "select 1"]).ok();
    let result = ctx.run(&["create-view", "dogs.db", "v", "select 2"]);
    assert_eq!(result.code, 1);
    assert_eq!(
        result.stderr,
        "Error: View \"v\" already exists. Use --replace to delete and replace it.\n"
    );
    ctx.run(&["create-view", "dogs.db", "v", "select 2", "--replace"])
        .ok();
    assert_eq!(
        ctx.run(&["schema", "dogs.db", "v"]).ok(),
        "CREATE VIEW v AS select 2\n"
    );
    ctx.run(&["drop-view", "dogs.db", "v"]).ok();
    let result = ctx.run(&["drop-view", "dogs.db", "v"]);
    assert_eq!(result.code, 1);
    assert_eq!(result.stderr, "Error: View \"v\" does not exist\n");
    ctx.run(&["drop-view", "dogs.db", "v", "--ignore"]).ok();
}

#[test]
fn drop_table() {
    let ctx = Ctx::new();
    dogs_db(&ctx);
    ctx.run(&["drop-table", "dogs.db", "dogs"]).ok();
    let result = ctx.run(&["drop-table", "dogs.db", "dogs"]);
    assert_eq!(result.code, 1);
    assert_eq!(result.stderr, "Error: Table \"dogs\" does not exist\n");
    ctx.run(&["drop-table", "dogs.db", "dogs", "--ignore"]).ok();
}

#[test]
fn create_index() {
    let ctx = Ctx::new();
    dogs_db(&ctx);
    ctx.run(&["create-index", "dogs.db", "dogs", "name"]).ok();
    ctx.run(&[
        "create-index", "dogs.db", "dogs", "age", "--unique", "--name", "age_idx",
    ])
    .ok();
    // A descending index on an already indexed column clashes, because the
    // generated name ignores the leading minus.
    let result = ctx.run(&["create-index", "dogs.db", "dogs", "--", "-name"]);
    assert_eq!(result.code, 1);
    assert_eq!(
        result.stderr,
        "Error: index idx_dogs_name already exists\n"
    );
    ctx.run(&["create-index", "dogs.db", "dogs", "--", "-age"]).ok();
    assert_eq!(
        ctx.run(&[
            "dogs.db",
            "select name, sql from sqlite_master where type = 'index' order by name"
        ])
        .ok(),
        "[{\"name\": \"age_idx\", \"sql\": \"CREATE UNIQUE INDEX [age_idx]\\n    ON [dogs] ([age])\"},\n \
         {\"name\": \"idx_dogs_age\", \"sql\": \"CREATE INDEX [idx_dogs_age]\\n    ON [dogs] ([age] desc)\"},\n \
         {\"name\": \"idx_dogs_name\", \"sql\": \"CREATE INDEX [idx_dogs_name]\\n    ON [dogs] ([name])\"}]\n"
    );
    // --if-not-exists makes a repeat run a no-op
    ctx.run(&["create-index", "dogs.db", "dogs", "name", "--if-not-exists"])
        .ok();
}

#[test]
fn add_column() {
    let ctx = Ctx::new();
    dogs_db(&ctx);
    ctx.run(&["add-column", "dogs.db", "dogs", "weight", "float"])
        .ok();
    ctx.run(&["add-column", "dogs.db", "dogs", "notes"]).ok();
    assert_eq!(
        ctx.schema("dogs.db"),
        "CREATE TABLE [dogs] (\n   [id] INTEGER PRIMARY KEY,\n   [name] TEXT,\n   [age] FLOAT\n, \
         [weight] FLOAT, [notes] TEXT);\n"
    );
    let result = ctx.run(&["add-column", "dogs.db", "dogs", "name"]);
    assert_eq!(result.code, 1);
    assert_eq!(
        result.stderr,
        "Error: duplicate column name: name\n"
    );
    ctx.run(&["add-column", "dogs.db", "dogs", "name", "--ignore"])
        .ok();
}

#[test]
fn add_column_foreign_key() {
    let ctx = Ctx::new();
    dogs_db(&ctx);
    ctx.run_stdin(
        &["insert", "dogs.db", "species", "-", "--pk", "id"],
        br#"{"id": 1, "name": "Dog"}"#,
    )
    .ok();
    ctx.run(&["add-column", "dogs.db", "dogs", "species_id", "--fk", "species"])
        .ok();
    assert_eq!(
        ctx.run(&["schema", "dogs.db", "dogs"]).ok(),
        "CREATE TABLE \"dogs\" (\n   [id] INTEGER PRIMARY KEY,\n   [name] TEXT,\n   [age] FLOAT,\n   \
         [species_id] INTEGER REFERENCES [species]([id])\n)\n"
    );
}

#[test]
fn add_foreign_key_and_index() {
    let ctx = Ctx::new();
    dogs_db(&ctx);
    ctx.run_stdin(
        &["insert", "dogs.db", "species", "-", "--pk", "id"],
        br#"{"id": 1, "name": "Dog"}"#,
    )
    .ok();
    ctx.run(&["add-column", "dogs.db", "dogs", "species_id", "integer"])
        .ok();
    ctx.run(&[
        "add-foreign-key", "dogs.db", "dogs", "species_id", "species", "id",
    ])
    .ok();
    assert!(ctx
        .run(&["schema", "dogs.db", "dogs"])
        .ok()
        .contains("REFERENCES [species]([id])"));
    ctx.run(&["index-foreign-keys", "dogs.db"]).ok();
    assert_eq!(
        ctx.run(&[
            "dogs.db",
            "select name from sqlite_master where type = 'index'"
        ])
        .ok(),
        "[{\"name\": \"idx_dogs_species_id\"}]\n"
    );
}

#[test]
fn add_foreign_keys_requires_groups_of_four() {
    let ctx = Ctx::new();
    dogs_db(&ctx);
    let result = ctx.run(&["add-foreign-keys", "dogs.db", "dogs", "x"]);
    assert_eq!(result.code, 1);
    assert_eq!(
        result.stderr,
        "Error: Each foreign key requires four values: table, column, other_table, other_column\n"
    );
}

#[test]
fn rename_and_duplicate_table() {
    let ctx = Ctx::new();
    dogs_db(&ctx);
    ctx.run(&["rename-table", "dogs.db", "dogs", "beasts"]).ok();
    assert_eq!(
        ctx.run(&["tables", "dogs.db"]).ok(),
        "[{\"table\": \"beasts\"}]\n"
    );
    let result = ctx.run(&["rename-table", "dogs.db", "dogs", "x"]);
    assert_eq!(result.code, 1);
    assert_eq!(
        result.stderr,
        "Error: Table \"dogs\" could not be renamed. no such table: dogs\n"
    );
    ctx.run(&["rename-table", "dogs.db", "dogs", "x", "--ignore"])
        .ok();
    ctx.run(&["duplicate", "dogs.db", "beasts", "copy"]).ok();
    assert_eq!(ctx.rows("dogs.db", "copy"), ctx.rows("dogs.db", "beasts"));
    let result = ctx.run(&["duplicate", "dogs.db", "nope", "copy2"]);
    assert_eq!(result.code, 1);
    assert_eq!(result.stderr, "Error: Table \"nope\" does not exist\n");
}

#[test]
fn transform_table() {
    let ctx = Ctx::new();
    dogs_db(&ctx);
    ctx.run(&[
        "transform", "dogs.db", "dogs", "--type", "age", "text", "--rename", "name", "title",
        "--not-null", "title",
    ])
    .ok();
    assert_eq!(
        ctx.schema("dogs.db"),
        "CREATE TABLE \"dogs\" (\n   [id] INTEGER PRIMARY KEY,\n   [title] TEXT NOT NULL,\n   \
         [age] TEXT\n);\n"
    );
    assert_eq!(
        ctx.rows("dogs.db", "dogs"),
        "[{\"id\": 1, \"title\": \"Cleo\", \"age\": \"5.5\"},\n \
         {\"id\": 2, \"title\": \"Pancakes\", \"age\": \"4.0\"}]\n"
    );
}

#[test]
fn transform_sql_only() {
    let ctx = Ctx::new();
    dogs_db(&ctx);
    let output = ctx
        .run(&["transform", "dogs.db", "dogs", "--drop", "age", "--sql"])
        .ok()
        .to_string();
    assert!(output.contains("CREATE TABLE [dogs_new_"));
    assert!(output.contains("DROP TABLE [dogs];"));
    // Nothing was executed
    assert!(ctx.schema("dogs.db").contains("[age] FLOAT"));
}

#[test]
fn transform_pk_none_and_defaults() {
    let ctx = Ctx::new();
    dogs_db(&ctx);
    ctx.run(&[
        "transform", "dogs.db", "dogs", "--pk-none", "--default", "name", "unknown",
    ])
    .ok();
    assert_eq!(
        ctx.schema("dogs.db"),
        "CREATE TABLE \"dogs\" (\n   [id] INTEGER,\n   [name] TEXT DEFAULT 'unknown',\n   \
         [age] FLOAT\n);\n"
    );
}

#[test]
fn transform_bad_type() {
    let ctx = Ctx::new();
    dogs_db(&ctx);
    let result = ctx.run(&["transform", "dogs.db", "dogs", "--type", "age", "bogus"]);
    assert_eq!(result.code, 2);
    assert_eq!(
        result.stderr,
        "Usage: sqlite-utils transform [OPTIONS] PATH TABLE\n\
         Try 'sqlite-utils transform --help' for help.\n\n\
         Error: Invalid value for '--type': 'bogus' is not one of 'integer', 'text', 'float', 'blob'.\n"
    );
}

#[test]
fn extract_columns() {
    let ctx = Ctx::new();
    ctx.run_stdin(
        &["insert", "trees.db", "trees", "-", "--pk", "id"],
        br#"[{"id": 1, "species": "Oak"}, {"id": 2, "species": "Oak"}, {"id": 3, "species": "Elm"}]"#,
    )
    .ok();
    ctx.run(&["extract", "trees.db", "trees", "species"]).ok();
    assert_eq!(
        ctx.schema("trees.db"),
        "CREATE TABLE [species] (\n   [id] INTEGER PRIMARY KEY,\n   [species] TEXT\n);\n\
         CREATE TABLE \"trees\" (\n   [id] INTEGER PRIMARY KEY,\n   \
         [species_id] INTEGER REFERENCES [species]([id])\n);\n\
         CREATE UNIQUE INDEX [idx_species_species]\n    ON [species] ([species]);\n"
    );
    assert_eq!(
        ctx.rows("trees.db", "species"),
        "[{\"id\": 1, \"species\": \"Oak\"},\n {\"id\": 2, \"species\": \"Elm\"}]\n"
    );
    assert_eq!(
        ctx.rows("trees.db", "trees"),
        "[{\"id\": 1, \"species_id\": 1},\n {\"id\": 2, \"species_id\": 1},\n \
         {\"id\": 3, \"species_id\": 2}]\n"
    );
}

#[test]
fn enable_and_reset_counts() {
    let ctx = Ctx::new();
    dogs_db(&ctx);
    ctx.run(&["enable-counts", "dogs.db"]).ok();
    assert_eq!(
        ctx.rows("dogs.db", "_counts"),
        "[{\"table\": \"dogs\", \"count\": 2}]\n"
    );
    ctx.run_stdin(
        &["insert", "dogs.db", "dogs", "-", "--pk", "id"],
        br#"{"id": 3, "name": "New"}"#,
    )
    .ok();
    assert_eq!(
        ctx.rows("dogs.db", "_counts"),
        "[{\"table\": \"dogs\", \"count\": 3}]\n"
    );
    ctx.run(&["reset-counts", "dogs.db"]).ok();
    assert_eq!(
        ctx.rows("dogs.db", "_counts"),
        "[{\"table\": \"dogs\", \"count\": 3}]\n"
    );
    let result = ctx.run(&["enable-counts", "dogs.db", "nope"]);
    assert_eq!(result.code, 1);
    assert_eq!(result.stderr, "Error: Invalid tables: ['nope']\n");
}

#[test]
fn analyze_and_vacuum() {
    let ctx = Ctx::new();
    dogs_db(&ctx);
    ctx.run(&["create-index", "dogs.db", "dogs", "name"]).ok();
    ctx.run(&["analyze", "dogs.db"]).ok();
    assert!(ctx
        .run(&["tables", "dogs.db"])
        .ok()
        .contains("sqlite_stat1"));
    ctx.run(&["analyze", "dogs.db", "idx_dogs_name"]).ok();
    ctx.run(&["vacuum", "dogs.db"]).ok();
    let result = ctx.run(&["analyze", "dogs.db", "nope"]);
    assert_eq!(result.code, 1);
    assert_eq!(result.stderr, "Error: no such table: nope\n");
}

#[test]
fn analyze_tables_output() {
    let ctx = Ctx::new();
    ctx.run_stdin(
        &["insert", "t.db", "stuff", "-"],
        br#"[{"a": "x", "b": 1}, {"a": "x", "b": 2}, {"a": "y", "b": 3}]"#,
    )
    .ok();
    assert_eq!(
        ctx.run(&["analyze-tables", "t.db", "stuff", "-c", "a"]).ok(),
        "stuff.a: (1/1)\n\n  \
         Total rows: 3\n  \
         Null rows: 0\n  \
         Blank rows: 0\n\n  \
         Distinct values: 2\n\n  \
         Most common:\n    \
         2: x\n    \
         1: y\n\n"
    );
    let result = ctx.run(&["analyze-tables", "t.db", "stuff", "-c", "nope"]);
    assert_eq!(result.code, 1);
    assert_eq!(result.stderr, "Error: These columns were not found: nope\n");
}

#[test]
fn analyze_tables_save() {
    let ctx = Ctx::new();
    ctx.run_stdin(
        &["insert", "t.db", "stuff", "-"],
        br#"[{"a": "x"}, {"a": "x"}]"#,
    )
    .ok();
    ctx.run(&["analyze-tables", "t.db", "stuff", "--save"]).ok();
    assert_eq!(
        ctx.rows("t.db", "_analyze_tables_"),
        "[{\"table\": \"stuff\", \"column\": \"a\", \"total_rows\": 2, \"num_null\": 0, \
         \"num_blank\": 0, \"num_distinct\": 1, \"most_common\": \"[[\\\"x\\\", 2]]\", \
         \"least_common\": null}]\n"
    );
}

#[test]
fn enable_fts_and_triggers() {
    let ctx = Ctx::new();
    dogs_db(&ctx);
    ctx.run(&["enable-fts", "dogs.db", "dogs", "name", "--create-triggers"])
        .ok();
    assert_eq!(
        ctx.run(&["triggers", "dogs.db"]).ok(),
        "[{\"name\": \"dogs_ai\", \"table\": \"dogs\", \"sql\": \"CREATE TRIGGER [dogs_ai] AFTER INSERT ON [dogs] BEGIN\\n  INSERT INTO [dogs_fts] (rowid, [name]) VALUES (new.rowid, new.[name]);\\nEND\"},\n \
         {\"name\": \"dogs_ad\", \"table\": \"dogs\", \"sql\": \"CREATE TRIGGER [dogs_ad] AFTER DELETE ON [dogs] BEGIN\\n  INSERT INTO [dogs_fts] ([dogs_fts], rowid, [name]) VALUES('delete', old.rowid, old.[name]);\\nEND\"},\n \
         {\"name\": \"dogs_au\", \"table\": \"dogs\", \"sql\": \"CREATE TRIGGER [dogs_au] AFTER UPDATE ON [dogs] BEGIN\\n  INSERT INTO [dogs_fts] ([dogs_fts], rowid, [name]) VALUES('delete', old.rowid, old.[name]);\\n  INSERT INTO [dogs_fts] (rowid, [name]) VALUES (new.rowid, new.[name]);\\nEND\"}]\n"
    );
    // The index is kept up to date by the triggers
    ctx.run_stdin(
        &["insert", "dogs.db", "dogs", "-", "--pk", "id"],
        br#"{"id": 3, "name": "Nixie"}"#,
    )
    .ok();
    assert_eq!(
        ctx.run(&["search", "dogs.db", "dogs", "Nixie", "-c", "name"])
            .ok(),
        "[{\"name\": \"Nixie\"}]\n"
    );
    ctx.run(&["disable-fts", "dogs.db", "dogs"]).ok();
    assert_eq!(ctx.run(&["triggers", "dogs.db"]).ok(), "[]\n");
    assert_eq!(
        ctx.run(&["tables", "dogs.db"]).ok(),
        "[{\"table\": \"dogs\"}]\n"
    );
}

#[test]
fn enable_fts_fts4_and_replace() {
    let ctx = Ctx::new();
    dogs_db(&ctx);
    ctx.run(&["enable-fts", "dogs.db", "dogs", "name", "--fts4"])
        .ok();
    assert_eq!(
        ctx.run(&["schema", "dogs.db", "dogs_fts"]).ok(),
        "CREATE VIRTUAL TABLE [dogs_fts] USING FTS4 (\n    [name],\n    content=[dogs]\n)\n"
    );
    // Running it again without --replace fails
    let result = ctx.run(&["enable-fts", "dogs.db", "dogs", "name", "--fts4"]);
    assert_eq!(result.code, 1);
    assert_eq!(result.stderr, "Error: table [dogs_fts] already exists\n");
    ctx.run(&["enable-fts", "dogs.db", "dogs", "name", "--replace"])
        .ok();
    assert_eq!(
        ctx.run(&["schema", "dogs.db", "dogs_fts"]).ok(),
        "CREATE VIRTUAL TABLE [dogs_fts] USING FTS5 (\n    [name],\n    content=[dogs]\n)\n"
    );
    let result = ctx.run(&["enable-fts", "dogs.db", "dogs", "name", "--fts4", "--fts5"]);
    assert_eq!(result.code, 0);
    assert_eq!(result.stderr, "Can only use one of --fts4 or --fts5\n");
}

#[test]
fn populate_rebuild_and_optimize_fts() {
    let ctx = Ctx::new();
    dogs_db(&ctx);
    ctx.run(&["enable-fts", "dogs.db", "dogs", "name"]).ok();
    ctx.run(&["dogs.db", "insert into dogs (id, name) values (3, 'Nixie')"])
        .ok();
    // Without triggers the new row is missing from the index
    assert_eq!(ctx.run(&["search", "dogs.db", "dogs", "Nixie"]).ok(), "[]\n");
    ctx.run(&["populate-fts", "dogs.db", "dogs", "name"]).ok();
    assert_eq!(
        ctx.run(&["search", "dogs.db", "dogs", "Nixie", "-c", "name"])
            .ok(),
        "[{\"name\": \"Nixie\"}]\n"
    );
    ctx.run(&["rebuild-fts", "dogs.db"]).ok();
    ctx.run(&["optimize", "dogs.db"]).ok();
    ctx.run(&["optimize", "dogs.db", "--no-vacuum"]).ok();
    assert_eq!(
        ctx.run(&["search", "dogs.db", "dogs", "Nixie", "-c", "name"])
            .ok(),
        "[{\"name\": \"Nixie\"}]\n"
    );
}

#[test]
fn commands_that_are_out_of_scope() {
    let ctx = Ctx::new();
    for args in [
        vec!["convert", "t.db", "t", "c", "code"],
        vec!["plugins"],
        vec!["add-geometry-column", "t.db", "t", "geom"],
        vec!["create-spatial-index", "t.db", "t", "geom"],
    ] {
        let result = ctx.run(&args);
        assert_eq!(result.code, 1, "{:?}", args);
        assert!(
            result.stderr.contains("is not supported by this build"),
            "{:?}: {}",
            args,
            result.stderr
        );
    }
}
