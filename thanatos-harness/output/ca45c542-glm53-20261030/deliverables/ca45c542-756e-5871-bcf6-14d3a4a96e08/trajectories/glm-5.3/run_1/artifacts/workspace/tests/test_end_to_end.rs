//! End-to-end tests that run the sqlfmt binary on copies of the test data, and
//! check its report, exit status, and the files it writes.

#[allow(dead_code)]
mod util;

use std::path::PathBuf;
use std::process::{Command, Output};

/// The sqlfmt binary that cargo built.
fn binary() -> &'static str {
    env!("CARGO_BIN_EXE_sqlfmt")
}

/// A directory for a test to work in, with a cache directory that does not leak
/// between tests.
struct Sandbox {
    dir: PathBuf,
}

impl Sandbox {
    fn new(tag: &str) -> Self {
        let dir = std::env::temp_dir().join(format!("sqlfmt-test-{tag}-{}", std::process::id()));
        let _ = std::fs::remove_dir_all(&dir);
        std::fs::create_dir_all(&dir).expect("could not create the sandbox");
        Self { dir }
    }

    /// Copies the source part of every fixture in `relpath` into the sandbox.
    fn copy_test_data(&self, relpath: &str) {
        util::copy_test_data_to_tmp(relpath, &self.dir);
    }

    /// Copies a config file into the sandbox as its pyproject.toml.
    fn copy_config(&self, name: &str) {
        let src = util::base_dir().join("config").join(name);
        std::fs::copy(src, self.dir.join("pyproject.toml")).expect("could not copy the config");
    }

    fn run(&self, args: &[&str], stdin: &[u8]) -> Output {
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
            .current_dir(&self.dir);
        command
            .stdin(std::process::Stdio::piped())
            .stdout(std::process::Stdio::piped())
            .stderr(std::process::Stdio::piped());
        let mut child = command.spawn().expect("could not run sqlfmt");
        use std::io::Write;
        child
            .stdin
            .as_mut()
            .expect("stdin is piped")
            .write_all(stdin)
            .expect("could not write to sqlfmt's stdin");
        child.wait_with_output().expect("could not wait for sqlfmt")
    }

    /// The contents of every file in the sandbox, excluding the cache, sorted
    /// by name.
    fn file_contents(&self) -> Vec<(PathBuf, String)> {
        let mut contents = Vec::new();
        for entry in std::fs::read_dir(&self.dir).expect("the sandbox exists") {
            let path = entry.expect("a directory entry").path();
            if path.file_name().is_some_and(|n| n == ".cache") {
                continue;
            }
            if path.is_file() {
                let text = std::fs::read_to_string(&path).expect("could not read the file");
                contents.push((path, text));
            }
        }
        contents.sort();
        contents
    }
}

impl Drop for Sandbox {
    fn drop(&mut self) {
        let _ = std::fs::remove_dir_all(&self.dir);
    }
}

/// The number of files that sqlfmt reports for a directory of fixtures.
fn file_count(relpath: &str) -> usize {
    let mut paths = Vec::new();
    let src_dir = util::base_dir().join(relpath);
    for entry in std::fs::read_dir(&src_dir).expect("the test data directory exists") {
        let path = entry.expect("a directory entry").path();
        if path.is_file() {
            paths.push(path);
        }
    }
    paths.len()
}

fn stderr(output: &Output) -> String {
    String::from_utf8_lossy(&output.stderr).into_owned()
}

fn stdout(output: &Output) -> String {
    String::from_utf8_lossy(&output.stdout).into_owned()
}

#[test]
fn test_end_to_end_preformatted() {
    let options: Vec<Vec<&str>> = vec![
        vec![],
        vec!["--verbose"],
        vec!["--line-length", "88"],
        vec!["-l", "88"],
        vec!["--check"],
        vec!["--check", "-v"],
        vec!["--diff"],
        vec!["-v", "--diff"],
        vec!["--check", "--diff"],
        vec!["--no-color"],
        vec!["--diff", "--no-color"],
        vec!["--no-jinjafmt"],
        vec!["-k"],
        vec!["--reset-cache"],
        vec!["--dialect", "clickhouse"],
    ];

    for options in options {
        let sandbox = Sandbox::new("preformatted");
        sandbox.copy_test_data("fast/preformatted");
        let count = file_count("fast/preformatted");

        let mut args: Vec<&str> = vec!["."];
        args.extend(&options);
        let output = sandbox.run(&args, b"");

        let stderr = stderr(&output);
        assert!(output.status.success(), "options: {options:?}");
        assert!(
            stderr.contains(&format!("{count} files")),
            "options: {options:?}\nstderr:\n{stderr}"
        );
        if options.contains(&"--check") {
            assert!(
                stderr.contains("passed formatting check"),
                "options: {options:?}\nstderr:\n{stderr}"
            );
        } else if options.contains(&"--diff") {
            assert!(
                stderr.contains("would be left unchanged"),
                "options: {options:?}\nstderr:\n{stderr}"
            );
        } else {
            assert!(
                stderr.contains("left unchanged"),
                "options: {options:?}\nstderr:\n{stderr}"
            );
        }
        if options.contains(&"-v") || options.contains(&"--verbose") {
            assert!(
                stderr.contains("001_select_1.sql"),
                "options: {options:?}\nstderr:\n{stderr}"
            );
        }
    }
}

#[test]
fn test_end_to_end_preformatted_quiet() {
    for options in [
        vec!["-q"],
        vec!["--quiet"],
        vec!["--check", "-q"],
        vec!["--diff", "-q"],
    ] {
        let sandbox = Sandbox::new("quiet");
        sandbox.copy_test_data("fast/preformatted");
        let mut args: Vec<&str> = vec!["."];
        args.extend(&options);
        let output = sandbox.run(&args, b"");
        assert!(output.status.success(), "options: {options:?}");
        assert!(
            stderr(&output).is_empty(),
            "options: {options:?}\nstderr:\n{}",
            stderr(&output)
        );
    }
}

#[test]
fn test_end_to_end_check_unformatted() {
    let options: Vec<Vec<&str>> = vec![
        vec!["--check"],
        vec!["--check", "-v"],
        vec!["--diff"],
        vec!["-v", "--diff"],
        vec!["--diff", "--check"],
        vec!["--check", "--no-color"],
        vec!["--diff", "--no-color"],
        vec!["--dialect", "clickhouse", "--check"],
    ];

    for options in options {
        let sandbox = Sandbox::new("unformatted");
        sandbox.copy_test_data("fast/unformatted");
        let count = file_count("fast/unformatted");

        let mut args: Vec<&str> = vec!["."];
        args.extend(&options);
        let output = sandbox.run(&args, b"");

        let stderr = stderr(&output);
        assert_eq!(
            output.status.code(),
            Some(1),
            "options: {options:?}\nstderr:\n{stderr}"
        );
        assert!(
            stderr.contains(&format!("{count} files")),
            "options: {options:?}\nstderr:\n{stderr}"
        );
        if options.contains(&"--diff") && !options.contains(&"--check") {
            assert!(
                stderr.contains("would be formatted"),
                "options: {options:?}\nstderr:\n{stderr}"
            );
        } else {
            assert!(
                stderr.contains("failed formatting check"),
                "options: {options:?}\nstderr:\n{stderr}"
            );
        }
        // check and diff mode never write files, so the source is unchanged
        for (path, contents) in sandbox.file_contents() {
            let name = path.file_name().expect("a name").to_str().expect("utf-8");
            let (source, _) = util::read_test_data(&format!("fast/unformatted/{name}"));
            assert_eq!(contents, source, "options: {options:?}");
        }
    }
}

#[test]
fn test_end_to_end_check_unformatted_quiet() {
    for options in [
        vec!["-q", "--check"],
        vec!["--quiet", "--check"],
        vec!["--check", "-q"],
    ] {
        let sandbox = Sandbox::new("quiet-unformatted");
        sandbox.copy_test_data("fast/unformatted");
        let mut args: Vec<&str> = vec!["."];
        args.extend(&options);
        let output = sandbox.run(&args, b"");
        assert_eq!(
            output.status.code(),
            Some(1),
            "options: {options:?}\nstderr:\n{}",
            stderr(&output)
        );
        assert!(stderr(&output).is_empty(), "options: {options:?}",);
    }
}

#[test]
fn test_end_to_end_errors() {
    for options in [
        vec![],
        vec!["--check"],
        vec!["--no-color"],
        vec!["--quiet"],
        vec!["--dialect", "clickhouse"],
    ] {
        let sandbox = Sandbox::new("errors");
        sandbox.copy_test_data("fast/errors");
        let count = file_count("fast/errors");

        let mut args: Vec<&str> = vec!["."];
        args.extend(&options);
        let output = sandbox.run(&args, b"");

        let stderr = stderr(&output);
        assert_eq!(
            output.status.code(),
            Some(2),
            "options: {options:?}\nstderr:\n{stderr}"
        );
        if !options.contains(&"--quiet") {
            assert!(
                stderr.contains(&format!("{count} files had errors")),
                "options: {options:?}\nstderr:\n{stderr}"
            );
        }
        assert!(
            stderr.contains("sqlfmt encountered an error"),
            "options: {options:?}\nstderr:\n{stderr}"
        );
        assert!(
            stderr.contains("900_bad_token.sql"),
            "options: {options:?}\nstderr:\n{stderr}"
        );
    }
}

#[test]
fn test_stdin() {
    for (options, stream_input, expected_stdout, expected_exit) in [
        (vec!["-"], "select    1\n", "select 1\n", 0),
        (vec!["-"], "select 1\n\n", "select 1\n", 0),
        (vec!["-", "--check"], "select    1\n", "", 1),
        (vec!["-", "--diff"], "select    1\n", "", 1),
        (vec!["-", "--check"], "select 1\n", "", 0),
        (vec!["-", "--diff"], "select 1\n", "", 0),
    ] {
        let sandbox = Sandbox::new("stdin");
        let output = sandbox.run(&options, stream_input.as_bytes());
        assert_eq!(
            output.status.code(),
            Some(expected_exit),
            "options: {options:?}\nstderr:\n{}",
            stderr(&output)
        );
        assert_eq!(stdout(&output), expected_stdout, "options: {options:?}");
    }
}

/// The sql files in a directory are formatted in place.
#[test]
fn test_end_to_end_unformatted() {
    let sandbox = Sandbox::new("in-place");
    sandbox.copy_test_data("fast/unformatted");
    let output = sandbox.run(&["."], b"");
    assert!(output.status.success());
    let stderr = stderr(&output);
    assert!(stderr.contains("files formatted"), "stderr:\n{stderr}");
    for (path, contents) in sandbox.file_contents() {
        let name = path.file_name().expect("a name").to_str().expect("utf-8");
        let (source, _) = util::read_test_data(&format!("fast/unformatted/{name}"));
        if source.is_empty() {
            continue;
        }
        // the file that sqlfmt wrote is formatted: it is the fixed point of
        // the formatter
        let mode = sqlfmt::Mode::new();
        let second_pass = sqlfmt::format_string(&contents, &mode)
            .unwrap_or_else(|e| panic!("could not reformat {name}: {e}"));
        assert_eq!(contents, second_pass, "{name} is not a fixed point");
    }
}

/// The config file in the formatted directory applies its options, and options
/// passed at the command line override the config file.
#[test]
fn test_preformatted_config_file() {
    // the config file sets the line length to 100 and enables check mode
    let sandbox = Sandbox::new("config");
    sandbox.copy_test_data("fast/preformatted");
    sandbox.copy_config("valid_sqlfmt_config.toml");

    let output = sandbox.run(&["."], b"");
    let config_stderr = stderr(&output);
    assert_eq!(output.status.code(), Some(1), "stderr:\n{config_stderr}");
    assert!(
        config_stderr.starts_with("3 files failed formatting check"),
        "stderr:\n{config_stderr}"
    );

    // supply CLI args to override the config file so the checks pass
    let output = sandbox.run(&["--line-length", "88", "."], b"");
    let check_stderr = stderr(&output);
    assert_eq!(output.status.code(), Some(0), "stderr:\n{check_stderr}");
    assert!(
        check_stderr.contains("passed formatting check"),
        "stderr:\n{check_stderr}"
    );
}

/// A second run with the same cache does not reformat unchanged files.
#[test]
fn test_end_to_end_cache() {
    let sandbox = Sandbox::new("cache");
    sandbox.copy_test_data("fast/preformatted");

    let first = sandbox.run(&["."], b"");
    assert!(first.status.success());

    let second = sandbox.run(&["-v", "."], b"");
    let stderr = stderr(&second);
    assert!(
        stderr.contains("left unchanged"),
        "second run stderr:\n{stderr}"
    );
}
