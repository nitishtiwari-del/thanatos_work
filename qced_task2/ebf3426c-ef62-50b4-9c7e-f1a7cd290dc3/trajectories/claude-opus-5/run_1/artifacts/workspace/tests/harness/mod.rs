//! Shared helpers for the command line tests: a temporary working directory
//! and a way to run the built binary inside it.

use std::io::Write;
use std::path::PathBuf;
use std::process::{Command, Stdio};

/// The result of one invocation of the binary.
pub struct Output {
    pub status: i32,
    pub stdout: String,
    pub stderr: String,
    pub stdout_bytes: Vec<u8>,
}

impl Output {
    /// Assert the command succeeded, showing standard error if it did not.
    pub fn ok(&self) -> &Self {
        assert_eq!(self.status, 0, "unexpected failure: {}", self.stderr);
        self
    }
}

/// A temporary directory that the tests run commands in.
pub struct Workspace {
    dir: PathBuf,
}

impl Workspace {
    pub fn new() -> Workspace {
        let dir = tempfile::Builder::new()
            .prefix("sqlite-utils-test")
            .tempdir()
            .expect("create temporary directory")
            .keep();
        Workspace { dir }
    }

    pub fn path(&self, name: &str) -> PathBuf {
        self.dir.join(name)
    }

    /// Write a text file into the workspace.
    pub fn write(&self, name: &str, contents: &str) {
        std::fs::write(self.path(name), contents).expect("write fixture");
    }

    pub fn write_bytes(&self, name: &str, contents: &[u8]) {
        std::fs::write(self.path(name), contents).expect("write fixture");
    }

    pub fn run(&self, args: &[&str]) -> Output {
        self.run_with_stdin(args, b"")
    }

    pub fn run_with_stdin(&self, args: &[&str], stdin: &[u8]) -> Output {
        let mut child = Command::new(binary())
            .args(args)
            .current_dir(&self.dir)
            .env("LANG", "C.UTF-8")
            .env_remove("COLUMNS")
            .env_remove("SQLITE_UTILS_DETECT_TYPES")
            .stdin(Stdio::piped())
            .stdout(Stdio::piped())
            .stderr(Stdio::piped())
            .spawn()
            .expect("run sqlite-utils");
        child
            .stdin
            .as_mut()
            .expect("stdin")
            .write_all(stdin)
            .expect("write stdin");
        let output = child.wait_with_output().expect("collect output");
        Output {
            status: output.status.code().unwrap_or(-1),
            stdout: String::from_utf8_lossy(&output.stdout).into_owned(),
            stderr: String::from_utf8_lossy(&output.stderr).into_owned(),
            stdout_bytes: output.stdout,
        }
    }
}

impl Drop for Workspace {
    fn drop(&mut self) {
        let _ = std::fs::remove_dir_all(&self.dir);
    }
}

/// The binary under test, which Cargo builds next to the test executable.
fn binary() -> PathBuf {
    let mut path = std::env::current_exe().expect("test executable path");
    path.pop();
    if path.ends_with("deps") {
        path.pop();
    }
    let candidate = path.join("sqlite-utils");
    assert!(
        candidate.exists(),
        "the sqlite-utils binary was not found at {}",
        candidate.display()
    );
    candidate
}
