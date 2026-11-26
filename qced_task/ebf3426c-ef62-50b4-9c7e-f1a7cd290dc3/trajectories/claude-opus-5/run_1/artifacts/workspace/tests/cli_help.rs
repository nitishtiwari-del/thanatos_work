//! Tests for the help pages and for the usage errors the parser produces.

mod common;

use common::Ctx;

/// The expected output of `sqlite-utils --help`.
const GROUP_HELP: &[&str] = &[
    "Usage: sqlite-utils [OPTIONS] COMMAND [ARGS]...",
    "",
    "  Commands for interacting with a SQLite database",
    "",
    "Options:",
    "  --version   Show the version and exit.",
    "  -h, --help  Show this message and exit.",
    "",
    "Commands:",
    "  query*                Execute SQL query and return the results as JSON",
    "  add-column            Add a column to the specified table",
    "  add-foreign-key       Add a new foreign key constraint to an existing...",
    "  add-foreign-keys      Add multiple new foreign key constraints to a...",
    "  add-geometry-column   Add a SpatiaLite geometry column to an existing...",
    "  analyze               Run ANALYZE against the whole database, or...",
    "  analyze-tables        Analyze the columns in one or more tables",
    "  bulk                  Execute parameterized SQL against the provided...",
    "  convert               Convert columns using Python code you supply.",
    "  create-database       Create a new empty database file",
    "  create-index          Add an index to the specified table for the...",
    "  create-spatial-index  Create a spatial index on a SpatiaLite geometry...",
    "  create-table          Add a table with the specified columns.",
    "  create-view           Create a view for the provided SELECT query",
    "  disable-fts           Disable full-text search for specific table",
    "  disable-wal           Disable WAL for database files",
    "  drop-table            Drop the specified table",
    "  drop-view             Drop the specified view",
    "  dump                  Output a SQL dump of the schema and full contents...",
    "  duplicate             Create a duplicate of this table, copying across...",
    "  enable-counts         Configure triggers to update a _counts table with...",
    "  enable-fts            Enable full-text search for specific table and...",
    "  enable-wal            Enable WAL for database files",
    "  extract               Extract one or more columns into a separate table",
    "  index-foreign-keys    Ensure every foreign key column has an index on it",
    "  indexes               Show indexes for the whole database or specific...",
    "  insert                Insert records from FILE into a table, creating...",
    "  insert-files          Insert one or more files using BLOB columns in...",
    "  install               Install packages from PyPI into the same...",
    "  memory                Execute SQL query against an in-memory database,...",
    "  optimize              Optimize all full-text search tables and then run...",
    "  plugins               List installed plugins",
    "  populate-fts          Re-populate full-text search for specific table...",
    "  rebuild-fts           Rebuild all or specific full-text search tables",
    "  rename-table          Rename this table.",
    "  reset-counts          Reset calculated counts in the _counts table",
    "  rows                  Output all rows in the specified table",
    "  schema                Show full schema for this database or for...",
    "  search                Execute a full-text search against this table",
    "  tables                List the tables in the database",
    "  transform             Transform a table beyond the capabilities of...",
    "  triggers              Show triggers configured in this database",
    "  uninstall             Uninstall Python packages from the sqlite-utils...",
    "  upsert                Upsert records based on their primary key.",
    "  vacuum                Run VACUUM against the database",
    "  views                 List the views in the database",
];

/// The expected output of `sqlite-utils query --help`.
const QUERY_HELP: &[&str] = &[
    "Usage: sqlite-utils query [OPTIONS] PATH SQL",
    "",
    "  Execute SQL query and return the results as JSON",
    "",
    "  Example:",
    "",
    "      sqlite-utils data.db \\",
    "          \"select * from chickens where age > :age\" \\",
    "          -p age 1",
    "",
    "Options:",
    "  --attach <TEXT FILE>...     Additional databases to attach - specify alias",
    "                              and filepath",
    "  --nl                        Output newline-delimited JSON",
    "  --arrays                    Output rows as arrays instead of objects",
    "  --csv                       Output CSV",
    "  --tsv                       Output TSV",
    "  --no-headers                Omit CSV headers",
    "  -t, --table                 Output as a formatted table",
    "  --fmt TEXT                  Table format - one of asciidoc, colon_grid,",
    "                              double_grid, double_outline, fancy_grid,",
    "                              fancy_outline, github, grid, heavy_grid,",
    "                              heavy_outline, html, jira, latex,",
    "                              latex_booktabs, latex_longtable, latex_raw,",
    "                              mediawiki, mixed_grid, mixed_outline, moinmoin,",
    "                              orgtbl, outline, pipe, plain, presto, pretty,",
    "                              psql, rounded_grid, rounded_outline, rst,",
    "                              simple, simple_grid, simple_outline, textile,",
    "                              tsv, unsafehtml, youtrack",
    "  --json-cols                 Detect JSON cols and output them as JSON, not",
    "                              escaped strings",
    "  -r, --raw                   Raw output, first column of first row",
    "  --raw-lines                 Raw output, first column of each row",
    "  -p, --param <TEXT TEXT>...  Named :parameters for SQL query",
    "  --functions TEXT            Python code or file path defining custom SQL",
    "                              functions",
    "  --load-extension TEXT       Path to SQLite extension, with optional",
    "                              :entrypoint",
    "  -h, --help                  Show this message and exit.",
];

/// Every command that the top level help lists.
const COMMANDS: &[&str] = &[
    "add-column",
    "add-foreign-key",
    "add-foreign-keys",
    "add-geometry-column",
    "analyze",
    "analyze-tables",
    "bulk",
    "convert",
    "create-database",
    "create-index",
    "create-spatial-index",
    "create-table",
    "create-view",
    "disable-fts",
    "disable-wal",
    "drop-table",
    "drop-view",
    "dump",
    "duplicate",
    "enable-counts",
    "enable-fts",
    "enable-wal",
    "extract",
    "index-foreign-keys",
    "indexes",
    "insert",
    "insert-files",
    "install",
    "memory",
    "optimize",
    "plugins",
    "populate-fts",
    "query",
    "rebuild-fts",
    "rename-table",
    "reset-counts",
    "rows",
    "schema",
    "search",
    "tables",
    "transform",
    "triggers",
    "uninstall",
    "upsert",
    "vacuum",
    "views",
];

fn expected(lines: &[&str]) -> String {
    format!("{}\n", lines.join("\n"))
}

#[test]
fn group_help() {
    let ctx = Ctx::new();
    assert_eq!(ctx.run(&["--help"]).ok(), expected(GROUP_HELP));
    assert_eq!(ctx.run(&["-h"]).ok(), expected(GROUP_HELP));
}

#[test]
fn version() {
    let ctx = Ctx::new();
    assert_eq!(
        ctx.run(&["--version"]).ok(),
        "sqlite-utils, version 3.39.1\n"
    );
}

#[test]
fn query_help() {
    let ctx = Ctx::new();
    assert_eq!(ctx.run(&["query", "--help"]).ok(), expected(QUERY_HELP));
}

#[test]
fn every_command_has_help() {
    let ctx = Ctx::new();
    for command in COMMANDS {
        for flag in ["--help", "-h"] {
            let result = ctx.run(&[command, flag]);
            let output = result.ok();
            assert!(
                output.starts_with(&format!("Usage: sqlite-utils {} [OPTIONS]", command)),
                "{} {}: {}",
                command,
                flag,
                output
            );
            assert!(
                output.ends_with("  -h, --help              Show this message and exit.\n")
                    || output.contains("-h, --help"),
                "{}: {}",
                command,
                output
            );
        }
    }
}

#[test]
fn no_arguments_runs_the_default_command() {
    let ctx = Ctx::new();
    let result = ctx.run(&[]);
    assert_eq!(result.code, 2);
    assert_eq!(
        result.stderr,
        "Usage: sqlite-utils query [OPTIONS] PATH SQL\n\
         Try 'sqlite-utils query --help' for help.\n\n\
         Error: Missing argument 'PATH'.\n"
    );
}

#[test]
fn unknown_option_suggests_alternatives() {
    let ctx = Ctx::new();
    let result = ctx.run(&["--foo"]);
    assert_eq!(result.code, 2);
    assert_eq!(
        result.stderr,
        "Usage: sqlite-utils query [OPTIONS] PATH SQL\n\
         Try 'sqlite-utils query --help' for help.\n\n\
         Error: No such option '--foo'. Did you mean '--fmt'?\n"
    );
    let result = ctx.run(&["rows", "--nope"]);
    assert_eq!(result.code, 2);
    assert_eq!(
        result.stderr,
        "Usage: sqlite-utils rows [OPTIONS] PATH DBTABLE\n\
         Try 'sqlite-utils rows --help' for help.\n\n\
         Error: No such option '--nope'. (Did you mean one of: '--nl', '--order'?)\n"
    );
}

#[test]
fn missing_argument_errors() {
    let ctx = Ctx::new();
    let result = ctx.run(&["rows"]);
    assert_eq!(result.code, 2);
    assert_eq!(
        result.stderr,
        "Usage: sqlite-utils rows [OPTIONS] PATH DBTABLE\n\
         Try 'sqlite-utils rows --help' for help.\n\n\
         Error: Missing argument 'PATH'.\n"
    );
}

#[test]
fn usage_line_wraps_like_click() {
    let ctx = Ctx::new();
    let result = ctx.run(&["add-foreign-key"]);
    assert_eq!(result.code, 2);
    assert_eq!(
        result.stderr,
        "Usage: sqlite-utils add-foreign-key [OPTIONS] PATH TABLE COLUMN [OTHER_TABLE]\n\
        \x20                                   [OTHER_COLUMN]\n\
         Try 'sqlite-utils add-foreign-key --help' for help.\n\n\
         Error: Missing argument 'PATH'.\n"
    );
}

#[test]
fn option_requires_an_argument() {
    let ctx = Ctx::new();
    // BadOptionUsage is raised without a context, so no usage line is shown.
    let result = ctx.run(&["insert", "--pk"]);
    assert_eq!(result.code, 2);
    assert_eq!(result.stderr, "Error: Option '--pk' requires an argument.\n");
    let result = ctx.run(&["transform", "--type", "a"]);
    assert_eq!(result.code, 2);
    assert_eq!(
        result.stderr,
        "Error: Option '--type' requires 2 arguments.\n"
    );
}

#[test]
fn invalid_values() {
    let ctx = Ctx::new();
    let result = ctx.run(&["rows", "t.db", "t", "--limit", "x"]);
    assert_eq!(result.code, 2);
    assert_eq!(
        result.stderr,
        "Usage: sqlite-utils rows [OPTIONS] PATH DBTABLE\n\
         Try 'sqlite-utils rows --help' for help.\n\n\
         Error: Invalid value for '--limit': 'x' is not a valid integer.\n"
    );
    let result = ctx.run(&["tables", "missing.db"]);
    assert_eq!(result.code, 2);
    assert_eq!(
        result.stderr,
        "Usage: sqlite-utils tables [OPTIONS] PATH\n\
         Try 'sqlite-utils tables --help' for help.\n\n\
         Error: Invalid value for 'PATH': File 'missing.db' does not exist.\n"
    );
    ctx.write("db.db", b"");
    let result = ctx.run(&["insert", "db.db", "t", "nope.json"]);
    assert_eq!(result.code, 2);
    assert_eq!(
        result.stderr,
        "Usage: sqlite-utils insert [OPTIONS] PATH TABLE FILE\n\
         Try 'sqlite-utils insert --help' for help.\n\n\
         Error: Invalid value for 'FILE': 'nope.json': No such file or directory\n"
    );
}

#[test]
fn extra_arguments() {
    let ctx = Ctx::new();
    ctx.write("db.db", b"");
    let result = ctx.run(&["db.db", "select 1", "extra"]);
    assert_eq!(result.code, 2);
    assert_eq!(
        result.stderr,
        "Usage: sqlite-utils query [OPTIONS] PATH SQL\n\
         Try 'sqlite-utils query --help' for help.\n\n\
         Error: Got unexpected extra argument (extra)\n"
    );
}

#[test]
fn choice_argument_error() {
    let ctx = Ctx::new();
    ctx.write("db.db", b"");
    let result = ctx.run(&["add-column", "db.db", "t", "c", "bogus"]);
    assert_eq!(result.code, 2);
    assert_eq!(
        result.stderr,
        "Usage: sqlite-utils add-column [OPTIONS] PATH TABLE COL_NAME\n\
        \x20                              [integer|int|float|text|str|blob|bytes]\n\
         Try 'sqlite-utils add-column --help' for help.\n\n\
         Error: Invalid value for '[integer|int|float|text|str|blob|bytes]': 'bogus' is not one of 'integer', 'int', 'float', 'text', 'str', 'blob', 'bytes'.\n"
    );
}

#[test]
fn load_extension_is_out_of_scope() {
    let ctx = Ctx::new();
    ctx.write("db.db", b"");
    let result = ctx.run(&["tables", "db.db", "--load-extension", "spatialite"]);
    assert_eq!(result.code, 1);
    assert_eq!(
        result.stderr,
        "Error: --load-extension is not supported by this build of sqlite-utils\n"
    );
}
