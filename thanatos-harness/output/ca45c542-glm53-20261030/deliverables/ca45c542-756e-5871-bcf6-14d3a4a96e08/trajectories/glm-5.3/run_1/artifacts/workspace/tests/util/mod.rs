//! Shared helpers for sqlfmt's integration tests.

use std::path::{Path, PathBuf};

/// The marker that separates the unformatted and formatted parts of a test
/// data file.
const SENTINEL: &str = ")))))__SQLFMT_OUTPUT__(((((";

/// The directory that holds the test data.
pub fn base_dir() -> PathBuf {
    PathBuf::from(env!("CARGO_MANIFEST_DIR")).join("tests/data")
}

/// Reads a test data file and returns a tuple of strings corresponding to the
/// unformatted and formatted examples in the file.  If the test file doesn't
/// include a sentinel, returns the same string twice (as the input is assumed to
/// be pre-formatted).  `relpath` is relative to `tests/data/`.
pub fn read_test_data(relpath: &str) -> (String, String) {
    let test_path = base_dir().join(relpath);

    let contents = std::fs::read_to_string(&test_path)
        .unwrap_or_else(|e| panic!("could not read {}: {e}", test_path.display()));

    // the lines keep their line endings, so that the formatted example is
    // exactly the text after the sentinel
    let lines: Vec<&str> = contents.split_inclusive('\n').collect();

    let source_query: Vec<&str> = lines
        .iter()
        .copied()
        .take_while(|line| line.trim_end() != SENTINEL)
        .collect();
    let formatted_query: Vec<&str> = lines
        .iter()
        .copied()
        .skip_while(|line| line.trim_end() != SENTINEL)
        .skip(1)
        .collect();

    let source = format!("{}\n", source_query.join("").trim());
    let formatted = if !source_query.is_empty() && formatted_query.is_empty() {
        source_query.join("")
    } else {
        formatted_query.join("")
    };

    (source, formatted)
}

/// Reads the source part of every test data file in a directory (and its
/// subdirectories), and creates a copy of each file in `dst`.
///
/// Returns the paths of the new files, which the tests use as the files to
/// format.
pub fn copy_test_data_to_tmp(relpath: &str, dst: &Path) -> Vec<PathBuf> {
    let mut paths = Vec::new();
    let src_dir = base_dir().join(relpath);
    discover_test_files(&src_dir, &mut paths);
    paths.sort();

    for abspath in &paths {
        let (source, _) = read_test_data(
            abspath
                .strip_prefix(base_dir())
                .expect("the path is under the test data dir")
                .to_str()
                .expect("a utf-8 path"),
        );
        let new_path = dst.join(abspath.file_name().expect("a test data file has a name"));
        std::fs::write(&new_path, source).expect("could not write test data");
    }

    std::fs::read_dir(dst)
        .expect("the destination directory exists")
        .map(|entry| entry.expect("a directory entry").path())
        .collect()
}

fn discover_test_files(dir: &Path, paths: &mut Vec<PathBuf>) {
    for entry in std::fs::read_dir(dir).expect("the test data directory exists") {
        let entry = entry.expect("a directory entry");
        let path = entry.path();
        if path.is_dir() {
            discover_test_files(&path, paths);
        } else if path.extension().is_some_and(|ext| ext == "sql") {
            paths.push(path);
        }
    }
}

/// Asserts that the expected and actual strings are the same, and prints both
/// when they are not.
#[track_caller]
pub fn assert_formatting(expected: &str, actual: &str) {
    if expected != actual {
        panic!("Formatting error.\nexpected:\n{expected}\nactual:\n{actual}");
    }
}

/// Asserts that the expected and actual strings are the same, and reports the
/// fixture that differs.
#[track_caller]
pub fn assert_formatting_for(expected: &str, actual: &str, ctx: &str) {
    if expected != actual {
        panic!("Formatting error for {ctx}.\nexpected:\n{expected}\nactual:\n{actual}");
    }
}
