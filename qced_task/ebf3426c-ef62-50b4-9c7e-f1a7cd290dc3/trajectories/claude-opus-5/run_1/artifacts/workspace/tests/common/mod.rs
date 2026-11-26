//! Helpers for the command line tests: each test gets a temporary directory
//! and runs the built binary in it.

use std::io::Write;
use std::path::PathBuf;
use std::process::{Command, Stdio};

pub struct Output {
    pub code: i32,
    pub stdout: String,
    pub stderr: String,
}

impl Output {
    /// Assert a successful run and return standard output.
    pub fn ok(&self) -> &str {
        assert_eq!(
            self.code, 0,
            "expected success, got {}: {}{}",
            self.code, self.stdout, self.stderr
        );
        &self.stdout
    }
}

pub struct Ctx {
    dir: tempfile::TempDir,
}

impl Ctx {
    pub fn new() -> Ctx {
        Ctx {
            dir: tempfile::tempdir().expect("temp dir"),
        }
    }

    pub fn path(&self, name: &str) -> PathBuf {
        self.dir.path().join(name)
    }

    pub fn write(&self, name: &str, content: &[u8]) -> PathBuf {
        let path = self.path(name);
        std::fs::write(&path, content).expect("write file");
        path
    }

    pub fn run(&self, args: &[&str]) -> Output {
        self.run_stdin(args, b"")
    }

    pub fn run_stdin(&self, args: &[&str], stdin: &[u8]) -> Output {
        let mut child = Command::new(env!("CARGO_BIN_EXE_sqlite-utils"))
            .args(args)
            .current_dir(self.dir.path())
            .env("LANG", "C.UTF-8")
            .env_remove("COLUMNS")
            .env_remove("SQLITE_UTILS_DETECT_TYPES")
            .stdin(Stdio::piped())
            .stdout(Stdio::piped())
            .stderr(Stdio::piped())
            .spawn()
            .expect("spawn binary");
        child
            .stdin
            .as_mut()
            .expect("stdin")
            .write_all(stdin)
            .expect("write stdin");
        let output = child.wait_with_output().expect("run binary");
        Output {
            code: output.status.code().unwrap_or(-1),
            stdout: String::from_utf8_lossy(&output.stdout).into_owned(),
            stderr: String::from_utf8_lossy(&output.stderr).into_owned(),
        }
    }

    /// The schema and contents of a database, for comparing side effects.
    pub fn dump(&self, db: &str) -> String {
        self.run(&["dump", db]).ok().to_string()
    }

    pub fn schema(&self, db: &str) -> String {
        self.run(&["schema", db]).ok().to_string()
    }

    pub fn rows(&self, db: &str, table: &str) -> String {
        self.run(&["rows", db, table]).ok().to_string()
    }
}

/// A small JSON fixture used by many tests.
pub const DOGS: &[u8] =
    br#"[{"id": 1, "name": "Cleo", "age": 5.5}, {"id": 2, "name": "Pancakes", "age": 4}]"#;
