//! Tests for `query`, `memory`, `rows`, `search` and the output formats.

mod common;

use common::{Ctx, DOGS};

fn dogs_db(ctx: &Ctx) {
    ctx.run_stdin(&["insert", "dogs.db", "dogs", "-", "--pk", "id"], DOGS)
        .ok();
}

#[test]
fn query_json() {
    let ctx = Ctx::new();
    dogs_db(&ctx);
    assert_eq!(
        ctx.run(&["dogs.db", "select * from dogs"]).ok(),
        "[{\"id\": 1, \"name\": \"Cleo\", \"age\": 5.5},\n \
         {\"id\": 2, \"name\": \"Pancakes\", \"age\": 4.0}]\n"
    );
}

#[test]
fn query_nl_and_arrays() {
    let ctx = Ctx::new();
    dogs_db(&ctx);
    assert_eq!(
        ctx.run(&["dogs.db", "select id from dogs", "--nl"]).ok(),
        "{\"id\": 1}\n{\"id\": 2}\n"
    );
    assert_eq!(
        ctx.run(&["dogs.db", "select id, name from dogs", "--arrays"])
            .ok(),
        "[[1, \"Cleo\"],\n [2, \"Pancakes\"]]\n"
    );
    assert_eq!(
        ctx.run(&["dogs.db", "select id from dogs", "--arrays", "--nl"])
            .ok(),
        "[1]\n[2]\n"
    );
}

#[test]
fn query_csv_and_tsv_use_crlf() {
    let ctx = Ctx::new();
    dogs_db(&ctx);
    assert_eq!(
        ctx.run(&["dogs.db", "select * from dogs", "--csv"]).ok(),
        "id,name,age\r\n1,Cleo,5.5\r\n2,Pancakes,4.0\r\n"
    );
    assert_eq!(
        ctx.run(&["dogs.db", "select * from dogs", "--tsv"]).ok(),
        "id\tname\tage\r\n1\tCleo\t5.5\r\n2\tPancakes\t4.0\r\n"
    );
    assert_eq!(
        ctx.run(&["dogs.db", "select * from dogs", "--csv", "--no-headers"])
            .ok(),
        "1,Cleo,5.5\r\n2,Pancakes,4.0\r\n"
    );
}

#[test]
fn query_csv_quoting() {
    let ctx = Ctx::new();
    dogs_db(&ctx);
    assert_eq!(
        ctx.run(&["dogs.db", "select 'a,b' as x, 'c\"d' as y", "--csv"])
            .ok(),
        "x,y\r\n\"a,b\",\"c\"\"d\"\r\n"
    );
    assert_eq!(
        ctx.run(&["dogs.db", "select null as x", "--csv"]).ok(),
        "x\r\n\"\"\r\n"
    );
}

#[test]
fn query_table_format() {
    let ctx = Ctx::new();
    dogs_db(&ctx);
    assert_eq!(
        ctx.run(&["dogs.db", "select * from dogs", "-t"]).ok(),
        "  id  name        age\n\
         ----  --------  -----\n   \
         1  Cleo        5.5\n   \
         2  Pancakes    4\n"
    );
}

#[test]
fn query_fmt_formats() {
    let ctx = Ctx::new();
    dogs_db(&ctx);
    assert_eq!(
        ctx.run(&["dogs.db", "select id, name from dogs", "--fmt", "github"])
            .ok(),
        "|   id | name     |\n\
         |------|----------|\n\
         |    1 | Cleo     |\n\
         |    2 | Pancakes |\n"
    );
    assert_eq!(
        ctx.run(&["dogs.db", "select id from dogs", "--fmt", "grid"])
            .ok(),
        "+------+\n\
         |   id |\n\
         +======+\n\
         |    1 |\n\
         +------+\n\
         |    2 |\n\
         +------+\n"
    );
    assert_eq!(
        ctx.run(&["dogs.db", "select id from dogs", "--fmt", "tsv"])
            .ok(),
        "  id\n   1\n   2\n"
    );
    // An unknown format falls back to "simple".
    assert_eq!(
        ctx.run(&["dogs.db", "select id from dogs", "--fmt", "bogus"])
            .ok(),
        ctx.run(&["dogs.db", "select id from dogs", "--fmt", "simple"])
            .ok()
    );
}

#[test]
fn query_raw_and_raw_lines() {
    let ctx = Ctx::new();
    dogs_db(&ctx);
    assert_eq!(
        ctx.run(&["dogs.db", "select name from dogs", "-r"]).ok(),
        "Cleo"
    );
    assert_eq!(
        ctx.run(&["dogs.db", "select name from dogs", "--raw-lines"])
            .ok(),
        "Cleo\nPancakes\n"
    );
}

#[test]
fn query_params() {
    let ctx = Ctx::new();
    dogs_db(&ctx);
    assert_eq!(
        ctx.run(&[
            "dogs.db",
            "select name from dogs where id = :id",
            "-p",
            "id",
            "2"
        ])
        .ok(),
        "[{\"name\": \"Pancakes\"}]\n"
    );
}

#[test]
fn query_empty_result() {
    let ctx = Ctx::new();
    dogs_db(&ctx);
    assert_eq!(
        ctx.run(&["dogs.db", "select * from dogs where 0"]).ok(),
        "[]\n"
    );
    assert_eq!(
        ctx.run(&["dogs.db", "select * from dogs where 0", "--nl"])
            .ok(),
        "[]\n"
    );
}

#[test]
fn query_rows_affected() {
    let ctx = Ctx::new();
    dogs_db(&ctx);
    assert_eq!(
        ctx.run(&["dogs.db", "update dogs set name = 'x'"]).ok(),
        "[{\"rows_affected\": 2}]\n"
    );
    // Statements that are not DML report -1, like Python's cursor.rowcount.
    assert_eq!(
        ctx.run(&["dogs.db", "create table t (id integer)"]).ok(),
        "[{\"rows_affected\": -1}]\n"
    );
}

#[test]
fn query_error() {
    let ctx = Ctx::new();
    dogs_db(&ctx);
    let result = ctx.run(&["dogs.db", "select * from nope"]);
    assert_eq!(result.code, 1);
    assert_eq!(result.stderr, "Error: no such table: nope\n");
}

#[test]
fn query_json_cols() {
    let ctx = Ctx::new();
    ctx.run_stdin(
        &["insert", "dogs.db", "items", "-"],
        br#"[{"id": 1, "j": "{\"a\": [1, 2]}"}]"#,
    )
    .ok();
    assert_eq!(
        ctx.run(&["dogs.db", "select * from items"]).ok(),
        "[{\"id\": 1, \"j\": \"{\\\"a\\\": [1, 2]}\"}]\n"
    );
    assert_eq!(
        ctx.run(&["dogs.db", "select * from items", "--json-cols"])
            .ok(),
        "[{\"id\": 1, \"j\": {\"a\": [1, 2]}}]\n"
    );
}

#[test]
fn query_blob_values() {
    let ctx = Ctx::new();
    dogs_db(&ctx);
    assert_eq!(
        ctx.run(&["dogs.db", "select x'68690a' as b"]).ok(),
        "[{\"b\": {\"$base64\": true, \"encoded\": \"aGkK\"}}]\n"
    );
    assert_eq!(
        ctx.run(&["dogs.db", "select x'68690a' as b", "--csv"]).ok(),
        "b\r\nb'hi\\n'\r\n"
    );
}

#[test]
fn query_non_ascii_is_escaped_in_json() {
    let ctx = Ctx::new();
    dogs_db(&ctx);
    assert_eq!(
        ctx.run(&["dogs.db", "select '\u{3a9}' as x"]).ok(),
        "[{\"x\": \"\\u03a9\"}]\n"
    );
    assert_eq!(
        ctx.run(&["dogs.db", "select '\u{3a9}' as x", "--csv"]).ok(),
        "x\r\n\u{3a9}\r\n"
    );
}

#[test]
fn query_float_formatting() {
    let ctx = Ctx::new();
    dogs_db(&ctx);
    assert_eq!(
        ctx.run(&["dogs.db", "select 1.0 as a, 1e100 as b, 1e-7 as c"])
            .ok(),
        "[{\"a\": 1.0, \"b\": 1e+100, \"c\": 1e-07}]\n"
    );
    assert_eq!(
        ctx.run(&["dogs.db", "select 1.0 as a, 1e100 as b, 1e-7 as c", "-t"])
            .ok(),
        "  a       b      c\n---  ------  -----\n  1  1e+100  1e-07\n"
    );
}

#[test]
fn query_attach() {
    let ctx = Ctx::new();
    dogs_db(&ctx);
    ctx.run_stdin(&["insert", "other.db", "cats", "-"], br#"{"name": "Kitty"}"#)
        .ok();
    assert_eq!(
        ctx.run(&[
            "dogs.db",
            "--attach",
            "o",
            "other.db",
            "select name from o.cats"
        ])
        .ok(),
        "[{\"name\": \"Kitty\"}]\n"
    );
}

#[test]
fn rows_options() {
    let ctx = Ctx::new();
    dogs_db(&ctx);
    assert_eq!(
        ctx.run(&["rows", "dogs.db", "dogs", "-c", "name"]).ok(),
        "[{\"name\": \"Cleo\"},\n {\"name\": \"Pancakes\"}]\n"
    );
    assert_eq!(
        ctx.run(&["rows", "dogs.db", "dogs", "--where", "id > 1"])
            .ok(),
        "[{\"id\": 2, \"name\": \"Pancakes\", \"age\": 4.0}]\n"
    );
    assert_eq!(
        ctx.run(&["rows", "dogs.db", "dogs", "-o", "name", "--limit", "1"])
            .ok(),
        "[{\"id\": 1, \"name\": \"Cleo\", \"age\": 5.5}]\n"
    );
    assert_eq!(
        ctx.run(&["rows", "dogs.db", "dogs", "--limit", "1", "--offset", "1"])
            .ok(),
        "[{\"id\": 2, \"name\": \"Pancakes\", \"age\": 4.0}]\n"
    );
    assert_eq!(
        ctx.run(&[
            "rows",
            "dogs.db",
            "dogs",
            "--where",
            "id = :id",
            "-p",
            "id",
            "1"
        ])
        .ok(),
        "[{\"id\": 1, \"name\": \"Cleo\", \"age\": 5.5}]\n"
    );
}

#[test]
fn rows_missing_table() {
    let ctx = Ctx::new();
    dogs_db(&ctx);
    let result = ctx.run(&["rows", "dogs.db", "nope"]);
    assert_eq!(result.code, 1);
    assert_eq!(result.stderr, "Error: no such table: nope\n");
}

#[test]
fn tables_and_views() {
    let ctx = Ctx::new();
    dogs_db(&ctx);
    ctx.run(&["create-view", "dogs.db", "v", "select * from dogs"])
        .ok();
    assert_eq!(
        ctx.run(&["tables", "dogs.db"]).ok(),
        "[{\"table\": \"dogs\"}]\n"
    );
    assert_eq!(
        ctx.run(&["tables", "dogs.db", "--counts"]).ok(),
        "[{\"table\": \"dogs\", \"count\": 2}]\n"
    );
    assert_eq!(
        ctx.run(&["tables", "dogs.db", "--columns"]).ok(),
        "[{\"table\": \"dogs\", \"columns\": [\"id\", \"name\", \"age\"]}]\n"
    );
    assert_eq!(
        ctx.run(&["tables", "dogs.db", "--columns", "--csv"]).ok(),
        "table,columns\r\ndogs,\"id\nname\nage\"\r\n"
    );
    // With --tsv the column list is written as a Python list, like the original.
    assert_eq!(
        ctx.run(&["tables", "dogs.db", "--columns", "--tsv"]).ok(),
        "table\tcolumns\r\ndogs\t['id', 'name', 'age']\r\n"
    );
    assert_eq!(
        ctx.run(&["views", "dogs.db", "--counts"]).ok(),
        "[{\"view\": \"v\", \"count\": 2}]\n"
    );
}

#[test]
fn tables_empty_database() {
    let ctx = Ctx::new();
    ctx.run(&["create-database", "empty.db"]).ok();
    assert_eq!(ctx.run(&["tables", "empty.db"]).ok(), "[]\n");
    assert_eq!(ctx.run(&["tables", "empty.db", "-t"]).ok(), "table\n-------\n");
}

#[test]
fn schema_and_dump() {
    let ctx = Ctx::new();
    dogs_db(&ctx);
    assert_eq!(
        ctx.schema("dogs.db"),
        "CREATE TABLE [dogs] (\n   [id] INTEGER PRIMARY KEY,\n   [name] TEXT,\n   [age] FLOAT\n);\n"
    );
    assert_eq!(
        ctx.dump("dogs.db"),
        "BEGIN TRANSACTION;\n\
         CREATE TABLE [dogs] (\n   [id] INTEGER PRIMARY KEY,\n   [name] TEXT,\n   [age] FLOAT\n);\n\
         INSERT INTO \"dogs\" VALUES(1,'Cleo',5.5);\n\
         INSERT INTO \"dogs\" VALUES(2,'Pancakes',4.0);\n\
         COMMIT;\n"
    );
}

#[test]
fn triggers_and_indexes() {
    let ctx = Ctx::new();
    dogs_db(&ctx);
    ctx.run(&["create-index", "dogs.db", "dogs", "name"]).ok();
    assert_eq!(
        ctx.run(&["indexes", "dogs.db"]).ok(),
        "[{\"table\": \"dogs\", \"index_name\": \"idx_dogs_name\", \"seqno\": 0, \"cid\": 1, \
         \"name\": \"name\", \"desc\": 0, \"coll\": \"BINARY\", \"key\": 1}]\n"
    );
    assert_eq!(ctx.run(&["triggers", "dogs.db"]).ok(), "[]\n");
}

#[test]
fn memory_csv() {
    let ctx = Ctx::new();
    ctx.write("dogs.csv", b"id,name\n1,Cleo\n2,Pancakes\n");
    assert_eq!(
        ctx.run(&["memory", "dogs.csv", "select * from dogs"]).ok(),
        "[{\"id\": 1, \"name\": \"Cleo\"},\n {\"id\": 2, \"name\": \"Pancakes\"}]\n"
    );
    // --no-detect-types keeps everything as text
    assert_eq!(
        ctx.run(&[
            "memory",
            "dogs.csv",
            "select * from dogs",
            "--no-detect-types"
        ])
        .ok(),
        "[{\"id\": \"1\", \"name\": \"Cleo\"},\n {\"id\": \"2\", \"name\": \"Pancakes\"}]\n"
    );
}

#[test]
fn memory_stdin_and_views() {
    let ctx = Ctx::new();
    assert_eq!(
        ctx.run_stdin(&["memory", "-", "select * from stdin"], b"a,b\n1,2\n")
            .ok(),
        "[{\"a\": 1, \"b\": 2}]\n"
    );
    ctx.write("dogs.csv", b"id,name\n1,Cleo\n");
    assert_eq!(
        ctx.run(&["memory", "dogs.csv", "select * from t"]).ok(),
        "[{\"id\": 1, \"name\": \"Cleo\"}]\n"
    );
}

#[test]
fn memory_join_two_files() {
    let ctx = Ctx::new();
    ctx.write("one.csv", b"id,name\n1,Cleo\n");
    ctx.write("two.csv", b"id,size\n1,10\n");
    assert_eq!(
        ctx.run(&[
            "memory",
            "one.csv",
            "two.csv",
            "select * from t1 join t2 on t1.id = t2.id"
        ])
        .ok(),
        "[{\"id\": 1, \"name\": \"Cleo\", \"size\": 10}]\n"
    );
}

#[test]
fn memory_schema_dump_and_save() {
    let ctx = Ctx::new();
    ctx.write("dogs.csv", b"id,name\n1,Cleo\n");
    assert_eq!(
        ctx.run(&["memory", "dogs.csv", "--schema"]).ok(),
        "CREATE TABLE \"dogs\" (\n   [id] INTEGER,\n   [name] TEXT\n);\n\
         CREATE VIEW t1 AS select * from [dogs];\n\
         CREATE VIEW t AS select * from [dogs];\n"
    );
    assert!(ctx
        .run(&["memory", "dogs.csv", "--dump"])
        .ok()
        .contains("INSERT INTO \"dogs\" VALUES(1,'Cleo');"));
    ctx.run(&["memory", "dogs.csv", "--save", "saved.db"]).ok();
    assert_eq!(
        ctx.rows("saved.db", "dogs"),
        "[{\"id\": 1, \"name\": \"Cleo\"}]\n"
    );
}

#[test]
fn memory_explicit_format() {
    let ctx = Ctx::new();
    ctx.write("data.dat", b"{\"a\": 1}\n{\"a\": 2}\n");
    assert_eq!(
        ctx.run(&["memory", "data.dat:nl", "select * from data"]).ok(),
        "[{\"a\": 1},\n {\"a\": 2}]\n"
    );
}

#[test]
fn search_full_text() {
    let ctx = Ctx::new();
    dogs_db(&ctx);
    ctx.run(&["enable-fts", "dogs.db", "dogs", "name"]).ok();
    assert_eq!(
        ctx.run(&["search", "dogs.db", "dogs", "Cleo"]).ok(),
        "[{\"rowid\": 1, \"id\": 1, \"name\": \"Cleo\", \"age\": 5.5}]\n"
    );
    assert_eq!(
        ctx.run(&["search", "dogs.db", "dogs", "Cleo", "-c", "name"])
            .ok(),
        "[{\"name\": \"Cleo\"}]\n"
    );
    assert_eq!(
        ctx.run(&["search", "dogs.db", "dogs", "Cleo", "--sql"]).ok(),
        "with original as (\n    select\n        rowid,\n        *\n    from [dogs]\n)\n\
         select\n    [original].*\nfrom\n    [original]\n    \
         join [dogs_fts] on [original].rowid = [dogs_fts].rowid\nwhere\n    \
         [dogs_fts] match :query\norder by\n    [dogs_fts].rank\n"
    );
}

#[test]
fn search_errors() {
    let ctx = Ctx::new();
    dogs_db(&ctx);
    let result = ctx.run(&["search", "dogs.db", "nope", "Cleo"]);
    assert_eq!(result.code, 1);
    assert_eq!(result.stderr, "Error: Table 'nope' does not exist\n");
    let result = ctx.run(&["search", "dogs.db", "dogs", "Cleo"]);
    assert_eq!(result.code, 1);
    assert_eq!(
        result.stderr,
        "Error: Table 'dogs' is not configured for full-text search\n"
    );
}

#[test]
fn search_quote_option() {
    let ctx = Ctx::new();
    dogs_db(&ctx);
    ctx.run(&["enable-fts", "dogs.db", "dogs", "name"]).ok();
    let result = ctx.run(&["search", "dogs.db", "dogs", "Cleo\""]);
    assert_eq!(result.code, 1);
    assert_eq!(
        result.stderr,
        "Error: unterminated string\n\nTry running this again with the --quote option\n"
    );
    // Quoting turns the terms into literals, so "OR" stops being an operator.
    assert_eq!(
        ctx.run(&["search", "dogs.db", "dogs", "Cleo OR", "--quote"])
            .ok(),
        "[]\n"
    );
}

#[test]
fn search_fts4_uses_bm25_ranking() {
    let ctx = Ctx::new();
    dogs_db(&ctx);
    ctx.run(&["enable-fts", "dogs.db", "dogs", "name", "--fts4"])
        .ok();
    assert_eq!(
        ctx.run(&["search", "dogs.db", "dogs", "Cleo"]).ok(),
        "[{\"rowid\": 1, \"id\": 1, \"name\": \"Cleo\", \"age\": 5.5}]\n"
    );
}
