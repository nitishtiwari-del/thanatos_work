//! Tests for the sqlfmt command line interface, including the environment
//! variables, the config file options, and the exit statuses.

#[allow(dead_code)]
mod util;

use std::collections::HashMap;
use std::path::PathBuf;
use std::process::{Command, Output};

/// The sqlfmt binary that cargo built.
fn binary() -> &'static str {
    env!("CARGO_BIN_EXE_sqlfmt")
}

/// A sandbox to run sqlfmt in, populated with a copy of the test data.
struct Sandbox {
    dir: PathBuf,
}

impl Sandbox {
    fn new(tag: &str) -> Self {
        Self::with_data(tag, "fast/preformatted")
    }

    /// A sandbox with the test data from `relpath` copied into it.
    fn with_data(tag: &str, relpath: &str) -> Self {
        let dir = std::env::temp_dir().join(format!("sqlfmt-cli-{tag}-{}", std::process::id()));
        let _ = std::fs::remove_dir_all(&dir);
        std::fs::create_dir_all(&dir).expect("could not create the sandbox");
        util::copy_test_data_to_tmp(relpath, &dir);
        Self { dir }
    }

    /// An empty sandbox with no test data.
    fn empty(tag: &str) -> Self {
        let dir = std::env::temp_dir().join(format!("sqlfmt-cli-{tag}-{}", std::process::id()));
        let _ = std::fs::remove_dir_all(&dir);
        std::fs::create_dir_all(&dir).expect("could not create the sandbox");
        Self { dir }
    }

    fn copy_config(&self, name: &str) {
        let src = util::base_dir().join("config").join(name);
        std::fs::copy(src, self.dir.join("pyproject.toml")).expect("could not copy the config");
    }

    fn run(&self, args: &[&str]) -> Output {
        self.run_with_env(args, &HashMap::new())
    }

    fn run_with_env(&self, args: &[&str], env: &HashMap<&str, String>) -> Output {
        let mut cache = self.dir.clone();
        cache.push(".cache");
        let mut command = Command::new(binary());
        command
            .args(args)
            .env("XDG_CACHE_HOME", &cache)
            .env("LANG", "C.UTF-8")
            .env_remove("NO_COLOR")
            .env_remove("SQLFMT_CHECK")
            .env_remove("SQLFMT_DIFF")
            .env_remove("SQLFMT_VERBOSE")
            .env_remove("SQLFMT_QUIET")
            .env_remove("SQLFMT_EXCLUDE")
            .env_remove("SQLFMT_ENCODING")
            .env_remove("SQLFMT_LINE_LENGTH")
            .env_remove("SQLFMT_DIALECT")
            .env_remove("SQLFMT_NO_JINJAFMT")
            .env_remove("SQLFMT_SINGLE_PROCESS")
            .env_remove("SQLFMT_FAST")
            .env_remove("SQLFMT_RESET_CACHE")
            .env_remove("SQLFMT_CONFIG")
            .current_dir(&self.dir);
        for (key, value) in env {
            command.env(key, value);
        }
        command
            .stdin(std::process::Stdio::null())
            .stdout(std::process::Stdio::piped())
            .stderr(std::process::Stdio::piped());
        command.output().expect("could not run sqlfmt")
    }

    fn path(&self) -> String {
        self.dir.display().to_string()
    }
}

impl Drop for Sandbox {
    fn drop(&mut self) {
        let _ = std::fs::remove_dir_all(&self.dir);
    }
}

fn stdout(output: &Output) -> String {
    String::from_utf8_lossy(&output.stdout).into_owned()
}

fn stderr(output: &Output) -> String {
    String::from_utf8_lossy(&output.stderr).into_owned()
}

#[test]
fn test_help_command() {
    let sandbox = Sandbox::empty("help");
    let output = sandbox.run(&["--help"]);
    assert_eq!(output.status.code(), Some(0));
    assert!(stdout(&output).starts_with("Usage: sqlfmt"));
}

#[test]
fn test_version_command() {
    let sandbox = Sandbox::empty("version");
    let output = sandbox.run(&["--version"]);
    assert_eq!(output.status.code(), Some(0));
    let stdout = stdout(&output);
    assert!(stdout.starts_with("sqlfmt, version "));
    assert!(stdout.contains("0.32.0"), "stdout: {stdout}");
}

#[test]
fn test_stdin() {
    let sandbox = Sandbox::empty("stdin");
    let mut command = Command::new(binary());
    command
        .arg("-")
        .env("XDG_CACHE_HOME", format!("{}/.cache", sandbox.path()))
        .env("LANG", "C.UTF-8")
        .stdin(std::process::Stdio::piped())
        .stdout(std::process::Stdio::piped())
        .stderr(std::process::Stdio::piped())
        .current_dir(&sandbox.dir);
    let mut child = command.spawn().expect("could not run sqlfmt");
    use std::io::Write;
    child
        .stdin
        .as_mut()
        .expect("stdin is piped")
        .write_all(b"select 1")
        .expect("could not write to sqlfmt's stdin");
    let output = child.wait_with_output().expect("could not wait for sqlfmt");
    assert_eq!(output.status.code(), Some(0));
    assert_eq!(stdout(&output), "select 1\n");
}

#[test]
fn test_preformatted_check() {
    let sandbox = Sandbox::new("check");

    let output = sandbox.run(&["--check", "."]);
    assert_eq!(output.status.code(), Some(0));
    assert!(stderr(&output).contains("passed formatting check"));

    // the SQLFMT_CHECK environment variable sets the same option
    let mut env = HashMap::new();
    env.insert("SQLFMT_CHECK", "1".to_owned());
    let output = sandbox.run_with_env(&["."], &env);
    assert_eq!(output.status.code(), Some(0));
    assert!(stderr(&output).contains("passed formatting check"));
}

#[test]
fn test_preformatted_short_lines_env() {
    let sandbox = Sandbox::new("short-lines");

    let mut env = HashMap::new();
    env.insert("SQLFMT_LINE_LENGTH", "1".to_owned());
    let output = sandbox.run_with_env(&["."], &env);
    assert_eq!(output.status.code(), Some(0));
    assert!(stderr(&output).contains("5 files formatted"));

    // the CLI flag overrides the environment variable
    let output = sandbox.run_with_env(&["-l", "88", "--check", "."], &env);
    assert_eq!(output.status.code(), Some(0));
    assert!(
        stderr(&output).contains("6 files passed formatting check"),
        "stderr:\n{}",
        stderr(&output)
    );
}

#[test]
fn test_unformatted_check() {
    let sandbox = Sandbox::with_data("unformatted-check", "fast/unformatted");

    let output = sandbox.run(&["--check", "."]);
    assert_eq!(output.status.code(), Some(1));
    assert!(stderr(&output).contains("failed formatting check"));

    let mut env = HashMap::new();
    env.insert("SQLFMT_CHECK", "1".to_owned());
    let output = sandbox.run_with_env(&["."], &env);
    assert_eq!(output.status.code(), Some(1));
    assert!(stderr(&output).contains("failed formatting check"));
}

#[test]
fn test_error_check() {
    let sandbox = Sandbox::with_data("error-check", "fast/errors");
    let output = sandbox.run(&["--check", "."]);
    assert_eq!(output.status.code(), Some(2));
}

#[test]
fn test_preformatted_single_process() {
    let sandbox = Sandbox::new("single-process");
    let output = sandbox.run(&["--single-process", "."]);
    assert_eq!(output.status.code(), Some(0));
}

#[test]
fn test_preformatted_exclude_all() {
    let sandbox = Sandbox::new("exclude-all");
    let path = sandbox.path();
    let pattern = format!("{path}/*.sql");
    let output = sandbox.run(&["--exclude", &pattern, "."]);
    assert_eq!(output.status.code(), Some(0));
    assert!(
        stderr(&output).starts_with("0 files left unchanged"),
        "stderr:\n{}",
        stderr(&output)
    );
}

#[test]
fn test_preformatted_clickhouse() {
    let sandbox = Sandbox::new("clickhouse");
    let output = sandbox.run(&["--check", "--dialect", "clickhouse", "."]);
    assert_eq!(output.status.code(), Some(0));
}

#[test]
fn test_preformatted_no_progressbar() {
    let sandbox = Sandbox::new("no-progressbar");
    let output = sandbox.run(&["--check", "--no-progressbar", "."]);
    assert_eq!(output.status.code(), Some(0));
}

#[test]
fn test_preformatted_fast_safe() {
    for option in ["--fast", "--safe"] {
        let sandbox = Sandbox::new("fast-safe");
        let output = sandbox.run(&["--check", option, "."]);
        assert_eq!(output.status.code(), Some(0), "option: {option}");
    }
}

#[test]
fn test_preformatted_utf_8_sig_encoding() {
    let sandbox = Sandbox::new("utf-8-sig");
    let output = sandbox.run(&["--check", "--encoding", "utf-8-sig", "."]);
    assert_eq!(output.status.code(), Some(0));
}

#[test]
fn test_preformatted_inherit_encoding() {
    let sandbox = Sandbox::new("inherit");
    let output = sandbox.run(&["--check", "--encoding", "inherit", "."]);
    // the system encoding is utf-8, so the file with a BOM still formats
    assert_eq!(output.status.code(), Some(0));
}

#[test]
fn test_config_option() {
    let sandbox = Sandbox::new("config-option");
    sandbox.copy_config("valid_sqlfmt_config.toml");
    let path = sandbox.path();
    let config = format!("{path}/pyproject.toml");

    // the --config option selects the config file
    let output = sandbox.run(&["--config", &config, "--check", "."]);
    assert_eq!(output.status.code(), Some(1));
    assert!(
        stderr(&output).starts_with("3 files failed formatting check"),
        "stderr:\n{}",
        stderr(&output)
    );

    // the SQLFMT_CONFIG environment variable selects the config file, too
    let mut env = HashMap::new();
    env.insert("SQLFMT_CONFIG", config.clone());
    let output = sandbox.run_with_env(&["--check", "."], &env);
    assert_eq!(output.status.code(), Some(1));
    assert!(
        stderr(&output).starts_with("3 files failed formatting check"),
        "stderr:\n{}",
        stderr(&output)
    );

    // options passed at the command line override the config file
    let output = sandbox.run(&["--config", &config, "--line-length", "88", "--check", "."]);
    assert_eq!(output.status.code(), Some(0));

    let output = sandbox.run_with_env(&["--line-length", "88", "--check", "."], &env);
    assert_eq!(output.status.code(), Some(0));
}

#[test]
fn test_config_does_not_exist() {
    let sandbox = Sandbox::new("no-config");
    let path = sandbox.path();

    // sqlfmt fails fast if the passed config doesn't exist
    let output = sandbox.run(&["--config", &format!("{path}/does_not_exist.toml"), "."]);
    assert_eq!(output.status.code(), Some(2));
    let stderr = stderr(&output);
    assert!(
        stderr.contains("Error: Invalid value for '--config'"),
        "stderr:\n{stderr}"
    );
    assert!(stderr.contains("does not exist"), "stderr:\n{stderr}");

    // the SQLFMT_CONFIG environment variable is checked the same way
    let mut env = HashMap::new();
    env.insert("SQLFMT_CONFIG", format!("{path}/does_not_exist.toml"));
    let output = sandbox.run_with_env(&["."], &env);
    assert_eq!(output.status.code(), Some(2));
}

/// An unknown option is an error, with a suggestion for a similar option.
#[test]
fn test_no_such_option() {
    let sandbox = Sandbox::empty("no-such-option");
    let output = sandbox.run(&["--bogus"]);
    assert_eq!(output.status.code(), Some(2));
    let stderr = stderr(&output);
    assert!(
        stderr.contains("Error: No such option '--bogus'. Did you mean '--verbose'?"),
        "stderr:\n{stderr}"
    );
}

/// A missing value for an option is an error, without the usage block.
#[test]
fn test_option_requires_an_argument() {
    let sandbox = Sandbox::empty("requires-arg");
    let output = sandbox.run(&["-l"]);
    assert_eq!(output.status.code(), Some(2));
    let stderr = stderr(&output);
    assert_eq!(stderr, "Error: Option '-l' requires an argument.\n");
}

/// A value that is not a valid integer is an error.
#[test]
fn test_invalid_integer() {
    let sandbox = Sandbox::empty("invalid-int");
    let output = sandbox.run(&["--line-length", "abc"]);
    assert_eq!(output.status.code(), Some(2));
    let stderr = stderr(&output);
    assert!(
        stderr.contains(
            "Error: Invalid value for '-l' / '--line-length': 'abc' is not a valid integer."
        ),
        "stderr:\n{stderr}"
    );
}

/// A value that is not a valid dialect is an error.
#[test]
fn test_invalid_dialect() {
    let sandbox = Sandbox::empty("invalid-dialect");
    let output = sandbox.run(&["--dialect", "bogus"]);
    assert_eq!(output.status.code(), Some(2));
    let stderr = stderr(&output);
    assert!(
        stderr.contains(
            "Error: Invalid value for '-d' / '--dialect': 'bogus' is not one of 'polyglot', \
             'clickhouse'."
        ),
        "stderr:\n{stderr}"
    );
}

/// A path that does not exist is an error.
#[test]
fn test_nonexistent_file() {
    let sandbox = Sandbox::empty("nonexistent");
    let output = sandbox.run(&["nonexistent.sql"]);
    assert_eq!(output.status.code(), Some(2));
    let stderr = stderr(&output);
    assert!(
        stderr.contains(
            "Error: Invalid value for '[FILES]...': Path 'nonexistent.sql' does not exist."
        ),
        "stderr:\n{stderr}"
    );
}

/// Running sqlfmt with no arguments prints the welcome message.
#[test]
fn test_welcome_message() {
    let sandbox = Sandbox::empty("welcome");
    let output = sandbox.run(&[]);
    assert_eq!(output.status.code(), Some(0));
    let stderr = stderr(&output);
    assert!(
        stderr.contains("sqlfmt formats your dbt SQL files so you don't have to."),
        "stderr:\n{stderr}"
    );
    assert!(stdout(&output).is_empty());
}
