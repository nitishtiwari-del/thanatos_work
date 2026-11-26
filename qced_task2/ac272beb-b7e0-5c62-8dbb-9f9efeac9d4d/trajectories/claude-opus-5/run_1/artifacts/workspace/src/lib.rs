//! The UKSF Taskforce Alpha DevOps toolbox.
//!
//! Every tool of the original Python toolbox lives in [`tools`] and keeps its
//! command line: `uksft-tools <tool> <arguments>` does what
//! `python3 tools/<tool>.py <arguments>` did. The data files the tools read
//! (templates, `VERSION`, `remote/`, ...) are looked up below the directory
//! named by the `UKSFTA_TOOLS_ROOT` environment variable.

pub mod py;
pub mod tools;

use std::fmt;
use std::path::PathBuf;

/// Anything that can stop a tool before it produces its own output.
#[derive(Debug)]
pub enum Error {
    /// `--help` was requested; the text goes to standard output with status 0.
    Help(String),
    /// The command line was rejected; the text goes to standard error with
    /// status 2.
    Usage(String),
    /// An operating-system failure that the original would have let surface.
    Io(std::io::Error),
    /// Any other failure, reported with the given text.
    Other(String),
}

impl fmt::Display for Error {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self {
            Error::Help(text) | Error::Usage(text) | Error::Other(text) => f.write_str(text),
            Error::Io(err) => write!(f, "{err}"),
        }
    }
}

impl std::error::Error for Error {}

impl From<std::io::Error> for Error {
    fn from(err: std::io::Error) -> Error {
        Error::Io(err)
    }
}

impl From<py::argparse::ParseExit> for Error {
    fn from(exit: py::argparse::ParseExit) -> Error {
        match exit {
            py::argparse::ParseExit::Help(text) => Error::Help(text),
            py::argparse::ParseExit::Error(text) => Error::Usage(text),
        }
    }
}

/// The result type the tools work with.
pub type Result<T> = std::result::Result<T, Error>;

/// The toolbox data directory, taken from `UKSFTA_TOOLS_ROOT`.
///
/// When the variable is unset the working directory is used, which keeps the
/// tools usable from a checkout of the toolbox itself.
pub fn tools_root() -> PathBuf {
    let raw = std::env::var("UKSFTA_TOOLS_ROOT").unwrap_or_else(|_| ".".to_string());
    py::fs::abspath(&PathBuf::from(raw))
}

/// The `tools/` directory inside the toolbox, where the data files live that
/// the scripts used to keep beside themselves.
pub fn tools_dir() -> PathBuf {
    tools_root().join("tools")
}
