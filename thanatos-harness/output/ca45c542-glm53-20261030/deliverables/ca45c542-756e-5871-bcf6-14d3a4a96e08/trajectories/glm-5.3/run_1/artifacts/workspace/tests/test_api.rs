//! Tests for the api: file discovery, formatting strings, running sqlfmt on
//! files, and the cache.

#[allow(dead_code)]
mod util;

use std::collections::HashSet;
use std::path::{Path, PathBuf};

use sqlfmt::Mode;

/// The directory that holds the file discovery fixtures, which includes a
/// symlinked directory.
fn file_discovery_dir() -> PathBuf {
    util::base_dir()
        .join("unit_tests/test_api/test_file_discovery")
        .canonicalize()
        .expect("the test data directory exists")
}

/// The paths of the fixture directory's entries.
fn iterdir(dir: &Path) -> Vec<PathBuf> {
    std::fs::read_dir(dir)
        .expect("the directory exists")
        .map(|entry| entry.expect("a directory entry").path())
        .collect()
}

/// A set of paths, for comparing with the discovered paths.
fn path_set(paths: &[PathBuf]) -> HashSet<PathBuf> {
    paths
        .iter()
        .map(|p| p.canonicalize().expect("a real path"))
        .collect()
}

#[test]
fn test_file_discovery() {
    let dir = file_discovery_dir();
    let mode = Mode::new();
    let res = sqlfmt::get_matching_paths(&iterdir(&dir), &mode);

    let expected = path_set(&[
        dir.join("top_level_file.sql"),
        dir.join("top_level_file.two.sql"),
        dir.join("a_directory/one_file.sql"),
        dir.join("a_directory/nested_directory/another_file.sql"),
        dir.join("a_directory/nested_directory/j2_extension.sql.jinja"),
        dir.join("a_directory/symlink_source_directory/symlink_file.sql"),
        dir.join("a_directory/symlink_target_directory/symlink_file.sql"),
    ]);
    assert_eq!(
        res.iter()
            .map(|p| p.canonicalize().unwrap())
            .collect::<HashSet<_>>(),
        expected
    );
}

#[test]
fn test_file_discovery_with_excludes() {
    let dir = file_discovery_dir();
    let excludes: Vec<Vec<&str>> = vec![
        vec!["**/*_file*"],
        vec!["**/*.sql"],
        vec![
            "**/top*",
            "**/a_directory/*",
            "**/a_directory/**/another_file.sql",
            "**/a_directory/**/symlink_file.sql",
        ],
    ];
    for exclude in excludes {
        let mode = Mode {
            exclude: exclude.iter().map(|s| s.to_string()).collect(),
            exclude_root: Some(dir.clone()),
            ..Mode::new()
        };
        let res = sqlfmt::get_matching_paths(&iterdir(&dir), &mode);
        let expected = path_set(&[dir.join("a_directory/nested_directory/j2_extension.sql.jinja")]);
        assert_eq!(
            res.iter()
                .map(|p| p.canonicalize().unwrap())
                .collect::<HashSet<_>>(),
            expected,
            "exclude: {exclude:?}"
        );
    }
}

#[test]
fn test_file_discovery_with_abs_excludes() {
    let dir = file_discovery_dir();
    let mode = Mode {
        exclude: vec![format!("{}/**/*.sql", dir.display())],
        exclude_root: None,
        ..Mode::new()
    };
    let res = sqlfmt::get_matching_paths(&iterdir(&dir), &mode);
    let expected = path_set(&[dir.join("a_directory/nested_directory/j2_extension.sql.jinja")]);
    assert_eq!(
        res.iter()
            .map(|p| p.canonicalize().unwrap())
            .collect::<HashSet<_>>(),
        expected
    );
}

#[test]
fn test_file_discovery_with_invalid_excludes() {
    let dir = file_discovery_dir();
    let expected = path_set(&[
        dir.join("top_level_file.sql"),
        dir.join("top_level_file.two.sql"),
        dir.join("a_directory/one_file.sql"),
        dir.join("a_directory/nested_directory/another_file.sql"),
        dir.join("a_directory/nested_directory/j2_extension.sql.jinja"),
        dir.join("a_directory/symlink_source_directory/symlink_file.sql"),
        dir.join("a_directory/symlink_target_directory/symlink_file.sql"),
    ]);
    for exclude_root in [Some(dir.clone()), None] {
        let mode = Mode {
            exclude: vec![".".to_owned()],
            exclude_root: exclude_root.clone(),
            ..Mode::new()
        };
        let res = sqlfmt::get_matching_paths(&iterdir(&dir), &mode);
        assert_eq!(
            res.iter()
                .map(|p| p.canonicalize().unwrap())
                .collect::<HashSet<_>>(),
            expected
        );
    }
}

#[test]
fn test_format_empty_string() {
    for (check, diff) in [(false, false), (true, false), (false, true), (true, true)] {
        let mode = Mode {
            check,
            diff,
            ..Mode::new()
        };
        assert_eq!(
            sqlfmt::format_string("", &mode).expect("the empty string formats"),
            ""
        );
    }
}

#[test]
fn test_format_bad_string() {
    for (source, message) in [
        ("select )\n", "before bracket was opened"),
        ("{{\n", "started near position"),
    ] {
        let mode = Mode::new();
        let err = sqlfmt::format_string(source, &mode)
            .expect_err("the string does not parse")
            .to_string();
        assert!(err.contains(message), "source: {source:?}, error: {err}");
    }
}

/// Formats a directory of fixtures and checks the report that summarizes the
/// run.
#[test]
fn test_run_unformatted() {
    let dir = std::env::temp_dir().join(format!("sqlfmt-api-run-{}", std::process::id()));
    let _ = std::fs::remove_dir_all(&dir);
    std::fs::create_dir_all(&dir).expect("could not create the directory");
    util::copy_test_data_to_tmp("fast/unformatted", &dir);

    let files: Vec<PathBuf> = iterdir(&dir);
    let mode = Mode::new();
    let report = sqlfmt::run(&files, &mode).expect("the run succeeds");

    assert_eq!(report.number_changed(), files.len());
    assert_eq!(report.number_unchanged(), 0);
    assert_eq!(report.number_errored(), 0);
    assert!(!report.results.iter().any(|res| res.from_cache));

    // the cached run reports the same files as unchanged
    let cached = sqlfmt::run(&files, &mode).expect("the cached run succeeds");
    assert_eq!(cached.number_changed(), 0);
    assert_eq!(cached.number_unchanged(), files.len());
    assert_eq!(cached.number_errored(), 0);

    // the files were written with their formatted contents
    for res in &report.results {
        let contents = std::fs::read_to_string(&res.source_path).expect("the file was written");
        assert_eq!(contents, res.formatted_string);
        assert_ne!(contents, res.source_string);
    }

    let _ = std::fs::remove_dir_all(&dir);
}

/// Formats a directory of fixtures that have errors, and checks the report.
#[test]
fn test_run_error() {
    let dir = std::env::temp_dir().join(format!("sqlfmt-api-error-{}", std::process::id()));
    let _ = std::fs::remove_dir_all(&dir);
    std::fs::create_dir_all(&dir).expect("could not create the directory");
    util::copy_test_data_to_tmp("fast/errors", &dir);

    let files: Vec<PathBuf> = iterdir(&dir);
    let mode = Mode::new();
    let report = sqlfmt::run(&files, &mode).expect("the run succeeds");
    assert_eq!(report.number_errored(), files.len());
    assert_eq!(report.number_changed(), 0);
    assert_eq!(report.number_unchanged(), 0);

    // the files were not modified
    for res in &report.results {
        let contents = std::fs::read_to_string(&res.source_path).expect("the file exists");
        assert_eq!(contents, res.source_string);
    }

    let _ = std::fs::remove_dir_all(&dir);
}

/// Running sqlfmt on no files succeeds, and reports nothing.
#[test]
fn test_run_on_nothing() {
    let mode = Mode::new();
    let report = sqlfmt::run(&[], &mode).expect("the run succeeds");
    assert_eq!(report.number_changed(), 0);
    assert_eq!(report.number_unchanged(), 0);
    assert_eq!(report.number_errored(), 0);
}

/// The safety check re-lexes the formatted query, and compares its tokens and
/// comments to the raw query's.
#[test]
fn test_perform_safety_check() {
    let mode = Mode::new();
    let dialect = mode.dialect().expect("the polyglot dialect is supported");
    let source_string = "select 1, 2, 3\n";

    let mut analyzer = dialect.initialize_analyzer(mode.line_length);
    let raw_query = analyzer
        .parse_query(source_string)
        .expect("the source string parses");

    // drops the last token
    let err = sqlfmt::api::perform_safety_check(&mut analyzer, &raw_query, "select 1, 2, \n")
        .expect_err("the safety check fails");
    assert!(
        err.to_string()
            .contains("Raw query was 6 tokens; formatted query was 5 tokens."),
        "error: {err}"
    );

    // changes a token
    let err = sqlfmt::api::perform_safety_check(&mut analyzer, &raw_query, "select a, 2, 3\n")
        .expect_err("the safety check fails");
    assert!(
        err.to_string()
            .contains("First mismatching token at position 1: raw: Number; result: Name."),
        "error: {err}"
    );

    // adds a comment
    let err = sqlfmt::api::perform_safety_check(
        &mut analyzer,
        &raw_query,
        "select\n-- new comment\n    1, 2, 3\n",
    )
    .expect_err("the safety check fails");
    assert!(
        err.to_string().contains(
            "Raw query had 0 comment characters; formatted query had 10 comment characters"
        ),
        "error: {err}"
    );

    // does not raise
    sqlfmt::api::perform_safety_check(&mut analyzer, &raw_query, "select\n    1, 2, 3\n")
        .expect("the equivalent result passes");
}

/// The cache file lives under the user's cache directory, keyed by the version.
#[test]
fn test_get_cache_file() {
    let file = sqlfmt::cache::get_cache_file();
    let parent = file.parent().expect("the cache file has a parent");
    assert!(
        parent.display().to_string().contains("sqlfmt"),
        "{:?}",
        parent
    );
    assert!(file.display().to_string().contains("0.32.0"), "{:?}", file);
}
