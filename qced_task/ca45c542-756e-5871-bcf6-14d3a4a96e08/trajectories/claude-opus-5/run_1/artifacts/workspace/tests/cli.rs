//! End-to-end tests for the sqlfmt command, ported from
//! tests/unit_tests/test_cli.py and tests/functional_tests.

mod common;

use std::io::Write;
use std::path::Path;
use std::process::{Command, Output, Stdio};

struct Run {
    status: i32,
    stdout: String,
    stderr: String,
}

/// Runs sqlfmt in `dir`, with its own cache directory.
fn sqlfmt(dir: &Path, args: &[&str], stdin: &str) -> Run {
    let cache_home = tempfile::tempdir().expect("temp cache");
    let mut child = Command::new(env!("CARGO_BIN_EXE_sqlfmt"))
        .args(args)
        .current_dir(dir)
        .env("XDG_CACHE_HOME", cache_home.path())
        .env("LANG", "C.UTF-8")
        .env_remove("NO_COLOR")
        .env_remove("SQLFMT_CHECK")
        .stdin(Stdio::piped())
        .stdout(Stdio::piped())
        .stderr(Stdio::piped())
        .spawn()
        .expect("sqlfmt starts");
    child
        .stdin
        .as_mut()
        .expect("stdin is piped")
        .write_all(stdin.as_bytes())
        .expect("stdin is writable");
    let Output {
        status,
        stdout,
        stderr,
    } = child.wait_with_output().expect("sqlfmt exits");
    Run {
        status: status.code().expect("sqlfmt was not killed"),
        stdout: String::from_utf8_lossy(&stdout).to_string(),
        stderr: String::from_utf8_lossy(&stderr).to_string(),
    }
}

fn preformatted_dir() -> tempfile::TempDir {
    let tmp = tempfile::tempdir().expect("temp dir");
    common::copy_test_data_to_tmp(&["fast/preformatted"], tmp.path());
    tmp
}

fn unformatted_dir() -> tempfile::TempDir {
    let tmp = tempfile::tempdir().expect("temp dir");
    common::copy_test_data_to_tmp(&["fast/unformatted"], tmp.path());
    tmp
}

fn error_dir() -> tempfile::TempDir {
    let tmp = tempfile::tempdir().expect("temp dir");
    common::copy_test_data_to_tmp(&["fast/errors"], tmp.path());
    tmp
}

#[test]
fn no_arguments_shows_the_welcome_message() {
    let tmp = tempfile::tempdir().expect("temp dir");
    let run = sqlfmt(tmp.path(), &[], "");
    assert_eq!(0, run.status);
    assert!(run.stdout.is_empty());
    assert!(run.stderr.contains("https://sqlfmt.com"));
    assert!(run.stderr.contains("sqlfmt ."));
}

#[test]
fn help_shows_the_usage_message() {
    let tmp = tempfile::tempdir().expect("temp dir");
    let run = sqlfmt(tmp.path(), &["--help"], "");
    assert_eq!(0, run.status);
    assert!(run.stdout.starts_with("Usage: sqlfmt"));
    assert!(run.stdout.contains("--line-length INTEGER"));
    assert!(run.stderr.is_empty());
}

#[test]
fn version_shows_the_version() {
    let tmp = tempfile::tempdir().expect("temp dir");
    let run = sqlfmt(tmp.path(), &["--version"], "");
    assert_eq!(0, run.status);
    assert_eq!(
        format!("sqlfmt, version {}\n", env!("CARGO_PKG_VERSION")),
        run.stdout
    );
}

#[test]
fn formats_standard_input_to_standard_output() {
    let tmp = tempfile::tempdir().expect("temp dir");
    for (input, expected, status) in [
        ("select    1\n", "select 1\n", 0),
        ("select 1\n\n", "select 1\n", 0),
    ] {
        let run = sqlfmt(tmp.path(), &["-"], input);
        assert_eq!(status, run.status);
        assert_eq!(expected, run.stdout);
    }
}

#[test]
fn check_and_diff_do_not_print_formatted_queries() {
    let tmp = tempfile::tempdir().expect("temp dir");
    for (args, input, status) in [
        (vec!["-", "--check"], "select    1\n", 1),
        (vec!["-", "--diff"], "select    1\n", 1),
        (vec!["-", "--check"], "select 1\n", 0),
        (vec!["-", "--diff"], "select 1\n", 0),
    ] {
        let run = sqlfmt(tmp.path(), &args, input);
        assert_eq!(status, run.status, "{args:?} with {input:?}");
        assert!(run.stdout.is_empty(), "{args:?} printed to stdout");
    }
}

#[test]
fn diff_prints_a_unified_diff() {
    let tmp = tempfile::tempdir().expect("temp dir");
    let run = sqlfmt(tmp.path(), &["-", "--diff"], "select    1\n");
    assert_eq!(1, run.status);
    assert!(run.stderr.contains("--- STDIN\t(Source Query)"));
    assert!(run.stderr.contains("+++ STDOUT\t(Formatted Query)"));
    assert!(run.stderr.contains("@@ -1 +1 @@"));
    assert!(run.stderr.contains("-select    1"));
    assert!(run.stderr.contains("+select 1"));
}

#[test]
fn preformatted_files_are_left_unchanged() {
    let tmp = preformatted_dir();
    let count = std::fs::read_dir(tmp.path()).expect("temp dir").count();
    for args in [
        vec!["."],
        vec![".", "--verbose"],
        vec![".", "--check"],
        vec![".", "--diff"],
        vec![".", "--no-color"],
        vec![".", "--no-jinjafmt"],
        vec![".", "-k"],
        vec![".", "--dialect", "clickhouse"],
        vec![".", "--single-process"],
        vec![".", "--fast"],
        vec![".", "--safe"],
    ] {
        let run = sqlfmt(tmp.path(), &args, "");
        assert_eq!(0, run.status, "{args:?}");
        assert!(
            run.stderr.contains(&format!("{count} files")),
            "{args:?}: {}",
            run.stderr
        );
    }
}

#[test]
fn quiet_mode_prints_nothing() {
    let tmp = preformatted_dir();
    for args in [
        vec![".", "-q"],
        vec![".", "--quiet"],
        vec![".", "--check", "-q"],
    ] {
        let run = sqlfmt(tmp.path(), &args, "");
        assert_eq!(0, run.status);
        assert_eq!("", run.stderr);
    }
}

#[test]
fn unformatted_files_fail_the_check() {
    let tmp = unformatted_dir();
    let count = std::fs::read_dir(tmp.path()).expect("temp dir").count();
    for (args, expected) in [
        (vec![".", "--check"], "failed formatting check"),
        (vec![".", "--check", "-v"], "failed formatting check"),
        (vec![".", "--diff"], "would be formatted"),
        (vec![".", "--diff", "--check"], "failed formatting check"),
    ] {
        let run = sqlfmt(tmp.path(), &args, "");
        assert_eq!(1, run.status, "{args:?}");
        assert!(run.stderr.contains(&format!("{count} files")), "{args:?}");
        assert!(run.stderr.contains(expected), "{args:?}");
    }
}

#[test]
fn unformatted_files_are_formatted_in_place() {
    let tmp = unformatted_dir();
    let run = sqlfmt(tmp.path(), &["."], "");
    assert_eq!(0, run.status);
    assert!(run.stderr.contains("files formatted."));

    // the files are now formatted, so a second run has nothing to do
    let run = sqlfmt(tmp.path(), &[".", "--check"], "");
    assert_eq!(0, run.status);
    assert!(run.stderr.contains("passed formatting check."));
}

#[test]
fn files_with_errors_exit_with_two() {
    let tmp = error_dir();
    let count = std::fs::read_dir(tmp.path()).expect("temp dir").count();
    for args in [vec!["."], vec![".", "--check"], vec![".", "--no-color"]] {
        let run = sqlfmt(tmp.path(), &args, "");
        assert_eq!(2, run.status, "{args:?}");
        assert!(run
            .stderr
            .contains(&format!("{count} files had errors while formatting.")));
        assert!(run.stderr.contains("sqlfmt encountered an error"));
        assert!(run.stderr.contains("900_bad_token.sql"));
    }
}

#[test]
fn the_exclude_option_skips_files() {
    let tmp = preformatted_dir();
    let run = sqlfmt(tmp.path(), &[".", "--exclude", "*.sql"], "");
    assert_eq!(0, run.status);
    assert!(run.stderr.starts_with("0 files left unchanged."));
}

#[test]
fn the_config_file_sets_options() {
    let tmp = preformatted_dir();
    let config = common::base_dir().join("config/valid_sqlfmt_config.toml");
    std::fs::copy(config, tmp.path().join("pyproject.toml")).expect("config copied");

    // the config file sets check mode and a line length of 100, so three
    // files fail the check
    let run = sqlfmt(tmp.path(), &["."], "");
    assert_eq!(1, run.status);
    assert!(run.stderr.starts_with("3 files failed formatting check"));

    // options given at the command line override the config file
    let run = sqlfmt(tmp.path(), &[".", "--line-length", "88"], "");
    assert_eq!(0, run.status);
}

#[test]
fn a_missing_config_file_is_a_usage_error() {
    let tmp = preformatted_dir();
    let run = sqlfmt(tmp.path(), &["--config", "does_not_exist.toml", "."], "");
    assert_eq!(2, run.status);
    assert!(run.stderr.contains("Error: Invalid value for '--config'"));
    assert!(run.stderr.contains("does not exist"));
}

#[test]
fn unknown_options_are_usage_errors() {
    let tmp = tempfile::tempdir().expect("temp dir");
    let run = sqlfmt(tmp.path(), &["--nope"], "");
    assert_eq!(2, run.status);
    assert!(run.stderr.starts_with("Usage: sqlfmt [OPTIONS] [FILES]..."));
    assert!(run.stderr.contains("Error: No such option '--nope'."));

    let run = sqlfmt(tmp.path(), &["--exclud", "x"], "");
    assert_eq!(2, run.status);
    assert!(run
        .stderr
        .contains("Error: No such option '--exclud'. Did you mean '--exclude'?"));
}

#[test]
fn invalid_option_values_are_usage_errors() {
    let tmp = tempfile::tempdir().expect("temp dir");
    for (args, expected) in [
        (
            vec!["-l", "x", "-"],
            "Error: Invalid value for '-l' / '--line-length': 'x' is not a valid integer.",
        ),
        (
            vec!["-d", "foo", "-"],
            "Error: Invalid value for '-d' / '--dialect': 'foo' is not one of \
             'polyglot', 'clickhouse'.",
        ),
        (
            vec!["nope.sql"],
            "Error: Invalid value for '[FILES]...': Path 'nope.sql' does not exist.",
        ),
    ] {
        let run = sqlfmt(tmp.path(), &args, "");
        assert_eq!(2, run.status, "{args:?}");
        assert!(run.stderr.contains(expected), "{args:?}: {}", run.stderr);
    }

    let run = sqlfmt(tmp.path(), &["-l"], "");
    assert_eq!(2, run.status);
    assert_eq!("Error: Option '-l' requires an argument.\n", run.stderr);
}

#[test]
fn environment_variables_set_options() {
    let tmp = unformatted_dir();
    let cache_home = tempfile::tempdir().expect("temp cache");
    let output = Command::new(env!("CARGO_BIN_EXE_sqlfmt"))
        .arg(".")
        .current_dir(tmp.path())
        .env("XDG_CACHE_HOME", cache_home.path())
        .env("SQLFMT_CHECK", "1")
        .output()
        .expect("sqlfmt runs");
    assert_eq!(Some(1), output.status.code());
    assert!(String::from_utf8_lossy(&output.stderr).contains("failed formatting check"));
}

#[test]
fn an_invalid_environment_variable_is_a_usage_error() {
    let tmp = unformatted_dir();
    let cache_home = tempfile::tempdir().expect("temp cache");
    let output = Command::new(env!("CARGO_BIN_EXE_sqlfmt"))
        .arg(".")
        .current_dir(tmp.path())
        .env("XDG_CACHE_HOME", cache_home.path())
        .env("SQLFMT_CHECK", "bogus")
        .output()
        .expect("sqlfmt runs");
    assert_eq!(Some(2), output.status.code());
    assert!(String::from_utf8_lossy(&output.stderr)
        .contains("Error: Invalid value for '--check': 'bogus' is not a valid boolean."));
}
