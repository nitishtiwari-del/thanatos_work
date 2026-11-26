//! Tests for the help pages, the version banner and the usage errors, ported
//! from `tests/test_cli.py` and `tests/test_docs.py`.

mod harness;

use harness::Workspace;

/// Every command in the tool, which must all appear in the group's help page
/// and have a help page of their own.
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

#[test]
fn version_is_reported() {
    let ws = Workspace::new();
    let out = ws.run(&["--version"]);
    out.ok();
    assert_eq!(out.stdout, "sqlite-utils, version 3.39.1\n");
}

#[test]
fn group_help_lists_every_command() {
    let ws = Workspace::new();
    let out = ws.run(&["--help"]);
    out.ok();
    assert!(
        out.stdout.starts_with(
            "Usage: sqlite-utils [OPTIONS] COMMAND [ARGS]...\n\n  Commands for interacting with \
a SQLite database\n\nOptions:\n  --version   Show the version and exit.\n  -h, --help  Show this \
message and exit.\n\nCommands:\n"
        ),
        "{}",
        out.stdout
    );
    for command in COMMANDS {
        let marker = format!("\n  {}", command);
        assert!(
            out.stdout.contains(&marker) || out.stdout.contains(&format!("\n  {}*", command)),
            "{} is missing from the command list",
            command
        );
    }
    // The default command is marked with an asterisk and listed first.
    assert!(out.stdout.contains("\n  query*  "), "{}", out.stdout);
}

#[test]
fn short_help_flag_matches_long_one() {
    let ws = Workspace::new();
    assert_eq!(ws.run(&["-h"]).stdout, ws.run(&["--help"]).stdout);
}

#[test]
fn every_command_has_a_help_page() {
    let ws = Workspace::new();
    for command in COMMANDS {
        let out = ws.run(&[command, "--help"]);
        out.ok();
        assert!(
            out.stdout
                .starts_with(&format!("Usage: sqlite-utils {} [OPTIONS]", command)),
            "unexpected help page for {}: {}",
            command,
            out.stdout
        );
        assert!(
            out.stdout.ends_with("  -h, --help  Show this message and exit.\n")
                || out.stdout.contains("-h, --help"),
            "{} help page has no help option: {}",
            command,
            out.stdout
        );
    }
}

#[test]
fn long_usage_lines_wrap() {
    let ws = Workspace::new();
    let out = ws.run(&["add-column", "--help"]);
    out.ok();
    assert!(
        out.stdout.starts_with(concat!(
            "Usage: sqlite-utils add-column [OPTIONS] PATH TABLE COL_NAME\n",
            "                               [integer|int|float|text|str|blob|bytes]\n"
        )),
        "{}",
        out.stdout
    );
}

#[test]
fn missing_arguments_are_a_usage_error() {
    let ws = Workspace::new();
    let out = ws.run(&["insert"]);
    assert_eq!(out.status, 2);
    assert_eq!(
        out.stderr,
        "Usage: sqlite-utils insert [OPTIONS] PATH TABLE FILE\nTry 'sqlite-utils insert --help' \
for help.\n\nError: Missing argument 'PATH'.\n"
    );
}

#[test]
fn no_arguments_runs_the_default_command() {
    let ws = Workspace::new();
    let out = ws.run(&[]);
    assert_eq!(out.status, 2);
    assert_eq!(
        out.stderr,
        "Usage: sqlite-utils query [OPTIONS] PATH SQL\nTry 'sqlite-utils query --help' for \
help.\n\nError: Missing argument 'PATH'.\n"
    );
}

#[test]
fn an_unknown_command_is_treated_as_a_path() {
    let ws = Workspace::new();
    let out = ws.run(&["nonexistent-command"]);
    assert_eq!(out.status, 2);
    assert_eq!(
        out.stderr,
        "Usage: sqlite-utils query [OPTIONS] PATH SQL\nTry 'sqlite-utils query --help' for \
help.\n\nError: Missing argument 'SQL'.\n"
    );
}

#[test]
fn a_missing_database_is_a_usage_error() {
    let ws = Workspace::new();
    let out = ws.run(&["tables", "/nope.db"]);
    assert_eq!(out.status, 2);
    assert_eq!(
        out.stderr,
        "Usage: sqlite-utils tables [OPTIONS] PATH\nTry 'sqlite-utils tables --help' for \
help.\n\nError: Invalid value for 'PATH': File '/nope.db' does not exist.\n"
    );
}

#[test]
fn a_directory_is_not_a_database() {
    let ws = Workspace::new();
    let out = ws.run(&["tables", "."]);
    assert_eq!(out.status, 2);
    assert!(
        out.stderr
            .ends_with("Error: Invalid value for 'PATH': File '.' is a directory.\n"),
        "{}",
        out.stderr
    );
}

#[test]
fn unknown_options_are_reported_with_a_suggestion() {
    let ws = Workspace::new();
    let out = ws.run(&["tables", "--nope"]);
    assert_eq!(out.status, 2);
    assert_eq!(
        out.stderr,
        "Usage: sqlite-utils tables [OPTIONS] PATH\nTry 'sqlite-utils tables --help' for \
help.\n\nError: No such option '--nope'. Did you mean '--nl'?\n"
    );
}

#[test]
fn invalid_choices_list_the_options() {
    let ws = Workspace::new();
    ws.run(&["create-database", "t.db"]).ok();
    let out = ws.run(&["add-column", "t.db", "t", "c", "badtype"]);
    assert_eq!(out.status, 2);
    assert!(
        out.stderr.ends_with(concat!(
            "Error: Invalid value for '[integer|int|float|text|str|blob|bytes]': 'badtype' ",
            "is not one of 'integer', 'int', 'float', 'text', 'str', 'blob', 'bytes'.\n"
        )),
        "{}",
        out.stderr
    );
}

#[test]
fn invalid_tuple_choices_list_the_options() {
    let ws = Workspace::new();
    let out = ws.run(&["transform", "t.db", "t", "--type", "a", "bad"]);
    assert_eq!(out.status, 2);
    assert!(
        out.stderr.ends_with(
            "Error: Invalid value for '--type': 'bad' is not one of 'integer', 'text', 'float', \
'blob'.\n"
        ),
        "{}",
        out.stderr
    );
}

#[test]
fn invalid_integers_are_reported() {
    let ws = Workspace::new();
    let out = ws.run(&["rows", "t.db", "t", "--limit", "abc"]);
    assert_eq!(out.status, 2);
    assert!(
        out.stderr
            .ends_with("Error: Invalid value for '--limit': 'abc' is not a valid integer.\n"),
        "{}",
        out.stderr
    );
}

#[test]
fn group_level_options_are_passed_to_the_default_command() {
    let ws = Workspace::new();
    let out = ws.run(&["--fmt", "github"]);
    assert_eq!(out.status, 2);
    assert_eq!(
        out.stderr,
        "Usage: sqlite-utils query [OPTIONS] PATH SQL\nTry 'sqlite-utils query --help' for \
help.\n\nError: Missing argument 'PATH'.\n"
    );
}

#[test]
fn a_double_dash_ends_group_option_parsing() {
    let ws = Workspace::new();
    let out = ws.run(&["--", "tables", "/nope.db"]);
    assert_eq!(out.status, 2);
    assert!(
        out.stderr
            .starts_with("Usage: sqlite-utils tables [OPTIONS] PATH"),
        "{}",
        out.stderr
    );
}

#[test]
fn plugins_reports_an_empty_list() {
    let ws = Workspace::new();
    let out = ws.run(&["plugins"]);
    out.ok();
    assert_eq!(out.stdout, "[]\n");
}

#[test]
fn convert_validates_its_options_before_running_code() {
    let ws = Workspace::new();
    let out = ws.run(&["convert", "t.db", "t", "a", "b", "code", "--output", "x"]);
    assert_eq!(out.status, 1);
    assert_eq!(
        out.stderr,
        "Error: Cannot use --output with more than one column\n"
    );
    let drop = ws.run(&["convert", "t.db", "t", "a", "code", "--drop"]);
    assert_eq!(drop.status, 1);
    assert_eq!(
        drop.stderr,
        "Error: --drop can only be used with --output or --multi\n"
    );
}

#[test]
fn spatialite_commands_check_the_table_first() {
    let ws = Workspace::new();
    let out = ws.run(&["add-geometry-column", "t.db", "t", "geom"]);
    assert_eq!(out.status, 1);
    assert_eq!(
        out.stderr,
        "Error: You must create a table before adding a geometry column\n"
    );
    let index = ws.run(&["create-spatial-index", "t.db", "t", "geom"]);
    assert_eq!(index.status, 1);
    assert_eq!(
        index.stderr,
        "Error: You must create a table and add a geometry column before creating a spatial \
index\n"
    );
}
