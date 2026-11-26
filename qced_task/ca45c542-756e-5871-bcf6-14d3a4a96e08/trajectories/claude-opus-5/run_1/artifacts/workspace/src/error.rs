//! Errors encountered while formatting user code.

use std::fmt;

/// An error encountered when formatting user code. Reported to the user by
/// [`crate::api::run`] as part of the Report.
#[derive(Clone, Debug, PartialEq, Eq)]
pub enum SqlfmtError {
    /// Raised during lexing if sqlfmt encounters a token that does not match
    /// any rules.
    Parsing(String),
    /// Raised during lexing if sqlfmt encounters mismatched, unterminated, or
    /// unexpected closing brackets.
    Bracket(String),
    /// Raised during merging if a segment is unexpectedly empty.
    Segment(String),
    /// Raised during the safety check if the result query does not lex to the
    /// same tokens as the raw query.
    Equivalence(String),
}

impl SqlfmtError {
    pub fn message(&self) -> &str {
        match self {
            SqlfmtError::Parsing(m)
            | SqlfmtError::Bracket(m)
            | SqlfmtError::Segment(m)
            | SqlfmtError::Equivalence(m) => m,
        }
    }
}

impl fmt::Display for SqlfmtError {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        write!(f, "sqlfmt encountered an error: {}", self.message())
    }
}

/// An error that aborts the whole run, rather than one file. These correspond
/// to the conditions where the original raises an exception that it never
/// catches: configuration problems, unknown encodings and internal errors.
#[derive(Clone, Debug, PartialEq, Eq)]
pub struct FatalError {
    pub message: String,
}

impl FatalError {
    pub fn new(message: impl Into<String>) -> Self {
        FatalError {
            message: message.into(),
        }
    }
}

impl fmt::Display for FatalError {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        write!(f, "{}", self.message)
    }
}

/// Either a per-file error, or a fatal error that aborts the run.
#[derive(Clone, Debug, PartialEq, Eq)]
pub enum Error {
    Sqlfmt(SqlfmtError),
    Fatal(FatalError),
}

impl From<SqlfmtError> for Error {
    fn from(e: SqlfmtError) -> Self {
        Error::Sqlfmt(e)
    }
}

impl From<FatalError> for Error {
    fn from(e: FatalError) -> Self {
        Error::Fatal(e)
    }
}

impl fmt::Display for Error {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self {
            Error::Sqlfmt(e) => e.fmt(f),
            Error::Fatal(e) => e.fmt(f),
        }
    }
}

pub type Result<T> = std::result::Result<T, Error>;

pub fn bracket_error<T>(message: impl Into<String>) -> Result<T> {
    Err(Error::Sqlfmt(SqlfmtError::Bracket(message.into())))
}

pub fn fatal<T>(message: impl Into<String>) -> Result<T> {
    Err(Error::Fatal(FatalError::new(message)))
}
