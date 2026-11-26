//! Helpers shared by the integration tests, ported from tests/util.py.

// Not every test binary uses every helper.
#![allow(dead_code)]

use std::path::{Path, PathBuf};

const SENTINEL: &str = ")))))__SQLFMT_OUTPUT__(((((";

pub fn base_dir() -> PathBuf {
    Path::new(env!("CARGO_MANIFEST_DIR")).join("tests/data")
}

/// Reads a test file and returns the unformatted and formatted examples in
/// it. If the test file doesn't include a sentinel, returns the same string
/// twice (as the input is assumed to be pre-formatted). `relpath` is relative
/// to tests/data/.
pub fn read_test_data(relpath: &str) -> (String, String) {
    let contents = std::fs::read_to_string(base_dir().join(relpath))
        .unwrap_or_else(|e| panic!("could not read fixture {relpath}: {e}"));

    let mut source = String::new();
    let mut formatted = String::new();
    let mut in_formatted = false;
    for line in contents.split_inclusive('\n') {
        if line.trim_end() == SENTINEL {
            in_formatted = true;
            continue;
        }
        if in_formatted {
            formatted.push_str(line);
        } else {
            source.push_str(line);
        }
    }

    if !source.is_empty() && formatted.is_empty() {
        formatted = source.clone();
    }

    (format!("{}\n", source.trim()), formatted)
}

/// Every .sql file under the given paths, which are relative to tests/data/.
pub fn discover_test_files(relpaths: &[&str]) -> Vec<PathBuf> {
    let mut files = Vec::new();
    for relpath in relpaths {
        collect(&base_dir().join(relpath), &mut files);
    }
    files.sort();
    files
}

fn collect(path: &Path, files: &mut Vec<PathBuf>) {
    if path.is_file() {
        if path.extension().is_some_and(|ext| ext == "sql") {
            files.push(path.to_path_buf());
        }
    } else if path.is_dir() {
        let Ok(entries) = std::fs::read_dir(path) else {
            return;
        };
        for entry in entries.filter_map(|e| e.ok()) {
            collect(&entry.path(), files);
        }
    }
}

/// Copies the source queries of the fixtures under `relpaths` into `dst`.
pub fn copy_test_data_to_tmp(relpaths: &[&str], dst: &Path) {
    for path in discover_test_files(relpaths) {
        let relpath = path.strip_prefix(base_dir()).expect("fixture is in data");
        let (source, _) = read_test_data(&relpath.to_string_lossy());
        let name = path.file_name().expect("fixture has a file name");
        std::fs::write(dst.join(name), source).expect("could not write fixture copy");
    }
}
