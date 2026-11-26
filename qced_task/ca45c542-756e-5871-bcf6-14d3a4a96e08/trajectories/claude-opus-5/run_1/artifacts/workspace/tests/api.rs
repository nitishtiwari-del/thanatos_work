//! Tests for file discovery, the cache and reports, ported from
//! tests/unit_tests/test_api.py, test_cache.py and test_report.py.

mod common;

use std::collections::BTreeSet;
use std::path::PathBuf;
use std::sync::{Mutex, MutexGuard};

use sqlfmt::api::{get_matching_paths, run};
use sqlfmt::mode::Mode;

/// The cache lives under XDG_CACHE_HOME, so the tests that exercise it point
/// that at a temporary directory and run one at a time.
fn with_temp_cache() -> (MutexGuard<'static, ()>, tempfile::TempDir) {
    static LOCK: Mutex<()> = Mutex::new(());
    let guard = LOCK.lock().unwrap_or_else(|e| e.into_inner());
    let cache_home = tempfile::tempdir().expect("temp cache");
    std::env::set_var("XDG_CACHE_HOME", cache_home.path());
    (guard, cache_home)
}

fn discovery_dir() -> PathBuf {
    common::base_dir().join("unit_tests/test_api/test_file_discovery")
}

fn all_discoverable_files() -> BTreeSet<PathBuf> {
    let p = discovery_dir();
    [
        "top_level_file.sql",
        "top_level_file.two.sql",
        "a_directory/one_file.sql",
        "a_directory/nested_directory/another_file.sql",
        "a_directory/nested_directory/j2_extension.sql.jinja",
        "a_directory/symlink_source_directory/symlink_file.sql",
        "a_directory/symlink_target_directory/symlink_file.sql",
    ]
    .iter()
    .map(|relpath| p.join(relpath))
    .collect()
}

fn children(dir: &PathBuf) -> Vec<PathBuf> {
    let mut paths: Vec<PathBuf> = std::fs::read_dir(dir)
        .expect("fixture directory exists")
        .filter_map(|entry| entry.ok())
        .map(|entry| entry.path())
        .collect();
    paths.sort();
    paths
}

#[test]
fn discovers_sql_files_in_directories() {
    let mode = Mode::default();
    let matched = get_matching_paths(&children(&discovery_dir()), &mode);
    assert_eq!(all_discoverable_files(), matched);
}

#[test]
fn excludes_matching_globs() {
    let dir = discovery_dir();
    for exclude in [
        vec!["**/*_file*".to_string()],
        vec!["**/*.sql".to_string()],
        vec!["**/top*".to_string(), "**/*other*".to_string()],
    ] {
        let mode = Mode {
            exclude,
            exclude_root: Some(dir.clone()),
            ..Mode::default()
        };
        let matched = get_matching_paths(&children(&dir), &mode);
        assert_ne!(all_discoverable_files(), matched);
    }
}

#[test]
fn excludes_nothing_when_no_glob_matches() {
    let dir = discovery_dir();
    let mode = Mode {
        exclude: vec!["**/does_not_exist/*".to_string()],
        exclude_root: Some(dir.clone()),
        ..Mode::default()
    };
    assert_eq!(
        all_discoverable_files(),
        get_matching_paths(&children(&dir), &mode)
    );
}

#[test]
fn formats_files_in_place_and_reports_them() {
    let tmp = tempfile::tempdir().expect("temp dir");
    common::copy_test_data_to_tmp(&["fast/unformatted"], tmp.path());
    let _cache = with_temp_cache();

    let mode = Mode::default();
    let files: BTreeSet<PathBuf> = get_matching_paths(&[tmp.path().to_path_buf()], &mode);
    assert_eq!(7, files.len());

    let report = run(&files, &mode).expect("run succeeds");
    assert_eq!(7, report.number_changed());
    assert_eq!(0, report.number_unchanged());
    assert_eq!(0, report.number_errored());
    assert!(report.render().starts_with("7 files formatted."));

    // the files on disk are now formatted, and the second run finds them in
    // the cache
    let second = run(&files, &mode).expect("run succeeds");
    assert_eq!(0, second.number_changed());
    assert_eq!(7, second.number_unchanged());
}

#[test]
fn reports_files_that_could_not_be_formatted() {
    let tmp = tempfile::tempdir().expect("temp dir");
    common::copy_test_data_to_tmp(&["fast/errors"], tmp.path());
    let _cache = with_temp_cache();

    let mode = Mode {
        check: true,
        ..Mode::default()
    };
    let files: BTreeSet<PathBuf> = get_matching_paths(&[tmp.path().to_path_buf()], &mode);
    let report = run(&files, &mode).expect("run succeeds");
    assert_eq!(files.len(), report.number_errored());
    let rendered = report.render();
    assert!(rendered.contains("4 files had errors while formatting."));
    assert!(rendered.contains("sqlfmt encountered an error:"));
    assert!(rendered.contains("900_bad_token.sql"));
}

#[test]
fn check_mode_does_not_write_files() {
    let tmp = tempfile::tempdir().expect("temp dir");
    common::copy_test_data_to_tmp(&["fast/unformatted"], tmp.path());
    let _cache = with_temp_cache();

    let path = tmp.path().join("100_select_case.sql");
    let before = std::fs::read_to_string(&path).expect("fixture copied");

    let mode = Mode {
        check: true,
        ..Mode::default()
    };
    let files: BTreeSet<PathBuf> = get_matching_paths(&[tmp.path().to_path_buf()], &mode);
    let report = run(&files, &mode).expect("run succeeds");
    assert!(report.number_changed() > 0);
    assert_eq!(before, std::fs::read_to_string(&path).expect("file exists"));
}
