//! Tests for the full-text search commands, ported from `tests/test_fts.py`
//! and `tests/test_cli.py`.

mod harness;

use harness::Workspace;

fn docs() -> Workspace {
    let ws = Workspace::new();
    ws.write(
        "docs.json",
        r#"[{"id": 1, "title": "Dog", "body": "the quick brown fox jumps over the lazy dog"},
 {"id": 2, "title": "Cat", "body": "a cat sat on the mat and the dog watched"},
 {"id": 3, "title": "Bird", "body": "birds of a feather flock together"}]"#,
    );
    ws.run(&["insert", "docs.db", "docs", "docs.json", "--pk", "id", "--silent"])
        .ok();
    ws
}

#[test]
fn enable_fts_creates_an_fts5_table() {
    let ws = docs();
    ws.run(&["enable-fts", "docs.db", "docs", "title", "body"]).ok();
    let schema = ws.run(&["schema", "docs.db", "docs_fts"]);
    schema.ok();
    assert_eq!(
        schema.stdout,
        "CREATE VIRTUAL TABLE [docs_fts] USING FTS5 (\n    [title], [body],\n    \
content=[docs]\n)\n"
    );
}

#[test]
fn enable_fts_with_fts4() {
    let ws = docs();
    ws.run(&["enable-fts", "docs.db", "docs", "title", "--fts4"]).ok();
    let schema = ws.run(&["schema", "docs.db", "docs_fts"]);
    assert_eq!(
        schema.stdout,
        "CREATE VIRTUAL TABLE [docs_fts] USING FTS4 (\n    [title],\n    content=[docs]\n)\n"
    );
}

#[test]
fn enable_fts_with_a_tokenizer() {
    let ws = docs();
    ws.run(&["enable-fts", "docs.db", "docs", "title", "--tokenize", "porter"])
        .ok();
    let schema = ws.run(&["schema", "docs.db", "docs_fts"]);
    assert_eq!(
        schema.stdout,
        "CREATE VIRTUAL TABLE [docs_fts] USING FTS5 (\n    [title],\n    tokenize='porter',\n    \
content=[docs]\n)\n"
    );
}

#[test]
fn enable_fts_rejects_both_versions() {
    let ws = docs();
    let out = ws.run(&["enable-fts", "docs.db", "docs", "title", "--fts4", "--fts5"]);
    out.ok();
    assert_eq!(out.stderr, "Can only use one of --fts4 or --fts5\n");
    let tables = ws.run(&["tables", "docs.db"]);
    assert_eq!(tables.stdout, "[{\"table\": \"docs\"}]\n");
}

#[test]
fn search_returns_matching_rows() {
    let ws = docs();
    ws.run(&["enable-fts", "docs.db", "docs", "title", "body"]).ok();
    let out = ws.run(&["search", "docs.db", "docs", "cat", "-c", "title"]);
    out.ok();
    assert_eq!(out.stdout, "[{\"title\": \"Cat\"}]\n");
}

#[test]
fn search_orders_by_relevance_then_by_an_explicit_column() {
    let ws = docs();
    ws.run(&["enable-fts", "docs.db", "docs", "title", "body"]).ok();
    let out = ws.run(&["search", "docs.db", "docs", "dog", "-c", "id"]);
    out.ok();
    assert_eq!(out.stdout, "[{\"id\": 1},\n {\"id\": 2}]\n");
    let ordered = ws.run(&["search", "docs.db", "docs", "dog", "-c", "id", "-o", "id desc"]);
    ordered.ok();
    assert_eq!(ordered.stdout, "[{\"id\": 2},\n {\"id\": 1}]\n");
}

#[test]
fn search_limit() {
    let ws = docs();
    ws.run(&["enable-fts", "docs.db", "docs", "title", "body"]).ok();
    let out = ws.run(&["search", "docs.db", "docs", "dog", "-c", "id", "--limit", "1"]);
    out.ok();
    assert_eq!(out.stdout, "[{\"id\": 1}]\n");
}

#[test]
fn search_sql_shows_the_query() {
    let ws = docs();
    ws.run(&["enable-fts", "docs.db", "docs", "title"]).ok();
    let out = ws.run(&["search", "docs.db", "docs", "dog", "--sql"]);
    out.ok();
    assert_eq!(
        out.stdout,
        concat!(
            "with original as (\n    select\n        rowid,\n        *\n    from [docs]\n)\n",
            "select\n    [original].*\nfrom\n    [original]\n",
            "    join [docs_fts] on [original].rowid = [docs_fts].rowid\n",
            "where\n    [docs_fts] match :query\norder by\n    [docs_fts].rank\n"
        )
    );
}

#[test]
fn search_sql_for_fts4_uses_rank_bm25() {
    let ws = docs();
    ws.run(&["enable-fts", "docs.db", "docs", "title", "--fts4"]).ok();
    let out = ws.run(&["search", "docs.db", "docs", "dog", "--sql"]);
    out.ok();
    assert!(
        out.stdout
            .contains("rank_bm25(matchinfo([docs_fts], 'pcnalx'))"),
        "{}",
        out.stdout
    );
    let results = ws.run(&["search", "docs.db", "docs", "dog", "-c", "id"]);
    results.ok();
    assert_eq!(results.stdout, "[{\"id\": 1}]\n");
}

#[test]
fn search_requires_an_existing_table() {
    let ws = docs();
    let out = ws.run(&["search", "docs.db", "nope", "dog"]);
    assert_eq!(out.status, 1);
    assert_eq!(out.stderr, "Error: Table 'nope' does not exist\n");
}

#[test]
fn search_requires_full_text_search() {
    let ws = docs();
    let out = ws.run(&["search", "docs.db", "docs", "dog"]);
    assert_eq!(out.status, 1);
    assert_eq!(
        out.stderr,
        "Error: Table 'docs' is not configured for full-text search\n"
    );
}

#[test]
fn search_checks_requested_columns() {
    let ws = docs();
    ws.run(&["enable-fts", "docs.db", "docs", "title"]).ok();
    let out = ws.run(&["search", "docs.db", "docs", "dog", "-c", "nope"]);
    assert_eq!(out.status, 1);
    // The original's message is missing its closing quote.
    assert_eq!(out.stderr, "Error: Table 'docs' has no column 'nope\n");
}

#[test]
fn search_suggests_quote_for_malformed_queries() {
    let ws = docs();
    ws.run(&["enable-fts", "docs.db", "docs", "title"]).ok();
    let out = ws.run(&["search", "docs.db", "docs", "dog\""]);
    assert_eq!(out.status, 1);
    assert_eq!(
        out.stderr,
        "Error: unterminated string\n\nTry running this again with the --quote option\n"
    );
    let quoted = ws.run(&["search", "docs.db", "docs", "dog\"", "--quote", "-c", "id"]);
    quoted.ok();
    assert_eq!(quoted.stdout, "[{\"id\": 1}]\n");
    // Other syntax errors are reported without the suggestion.
    let other = ws.run(&["search", "docs.db", "docs", "dog AND"]);
    assert_eq!(other.status, 1);
    assert_eq!(other.stderr, "Error: fts5: syntax error near \"\"\n");
}

#[test]
fn disable_fts_removes_the_index_and_triggers() {
    let ws = docs();
    ws.run(&["enable-fts", "docs.db", "docs", "title", "--create-triggers"])
        .ok();
    ws.run(&["disable-fts", "docs.db", "docs"]).ok();
    let tables = ws.run(&["tables", "docs.db"]);
    tables.ok();
    assert_eq!(tables.stdout, "[{\"table\": \"docs\"}]\n");
    let triggers = ws.run(&["triggers", "docs.db"]);
    triggers.ok();
    assert_eq!(triggers.stdout, "[]\n");
}

#[test]
fn enable_fts_replace_rebuilds_when_the_configuration_changes() {
    let ws = docs();
    ws.run(&["enable-fts", "docs.db", "docs", "title"]).ok();
    ws.run(&["enable-fts", "docs.db", "docs", "title", "body", "--replace"])
        .ok();
    let schema = ws.run(&["schema", "docs.db", "docs_fts"]);
    assert_eq!(
        schema.stdout,
        "CREATE VIRTUAL TABLE [docs_fts] USING FTS5 (\n    [title], [body],\n    \
content=[docs]\n)\n"
    );
}

#[test]
fn populate_rebuild_and_optimize_fts() {
    let ws = docs();
    ws.run(&["enable-fts", "docs.db", "docs", "title"]).ok();
    ws.run(&["docs.db", "insert into docs (id, title) values (4, 'Fish')"])
        .ok();
    // Without triggers the index is stale until it is re-populated.
    let before = ws.run(&["search", "docs.db", "docs", "fish", "-c", "id"]);
    before.ok();
    assert_eq!(before.stdout, "[]\n");
    ws.run(&["populate-fts", "docs.db", "docs", "title"]).ok();
    let after = ws.run(&["search", "docs.db", "docs", "fish", "-c", "id"]);
    after.ok();
    assert_eq!(after.stdout, "[{\"id\": 4}]\n");
    ws.run(&["rebuild-fts", "docs.db"]).ok();
    ws.run(&["optimize", "docs.db"]).ok();
    let still = ws.run(&["search", "docs.db", "docs", "fish", "-c", "id"]);
    still.ok();
    assert_eq!(still.stdout, "[{\"id\": 4}]\n");
}

#[test]
fn tables_can_filter_by_fts_version() {
    let ws = docs();
    ws.run(&["enable-fts", "docs.db", "docs", "title"]).ok();
    let fts5 = ws.run(&["tables", "docs.db", "--fts5"]);
    fts5.ok();
    assert_eq!(fts5.stdout, "[{\"table\": \"docs_fts\"}]\n");
    let fts4 = ws.run(&["tables", "docs.db", "--fts4"]);
    fts4.ok();
    assert_eq!(fts4.stdout, "[]\n");
}
