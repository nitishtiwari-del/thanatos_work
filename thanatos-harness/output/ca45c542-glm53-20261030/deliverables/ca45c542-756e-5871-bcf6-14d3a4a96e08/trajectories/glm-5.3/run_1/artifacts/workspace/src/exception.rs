//! Error types for sqlfmt.
//!
//! [`SqlfmtError`] is the family of errors caused by errors in user code;
//! those are caught by the api layer and reported to the user.  The
//! control-flow exceptions raised by the lexer and the merger are modelled as
//! variants of [`ControlFlowError`]; they are always caught, never shown to
//! the user.  [`FatalError`] marks the places where the original program
//! would stop with an uncaught exception.

use std::fmt;

/// The prefix that [`SqlfmtError`] adds to its message when displayed.
const ERROR_INTRO: &str = "sqlfmt encountered an error: ";

/// An error encountered while formatting user code.  Displayed to the user.
#[derive(Debug, Clone, PartialEq, Eq)]
pub enum SqlfmtError {
    /// Raised during opening or parsing a pyproject.toml file.
    Config(String),
    /// Raised while reading input that cannot be decoded into a string.
    Unicode(String),
    /// Raised during lexing when a token does not match any rule.
    Parsing(String),
    /// Raised during lexing for mismatched, unterminated, or unexpected
    /// closing brackets.
    Bracket(String),
    /// Raised during merging when a segment is unexpectedly empty.
    Segment(String),
    /// Raised by the safety check when the result does not lex to the same
    /// tokens as the raw query.
    Equivalence(String),
}

impl SqlfmtError {
    pub fn message(&self) -> &str {
        match self {
            Self::Config(m)
            | Self::Unicode(m)
            | Self::Parsing(m)
            | Self::Bracket(m)
            | Self::Segment(m)
            | Self::Equivalence(m) => m,
        }
    }
}

impl fmt::Display for SqlfmtError {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        write!(f, "{ERROR_INTRO}{}", self.message())
    }
}

impl std::error::Error for SqlfmtError {}

/// The control-flow exceptions used by the analyzer, the merger, and the
/// segment helpers.  They are always caught by the application and never
/// shown to the user.
#[derive(Debug, Clone, PartialEq, Eq)]
pub enum ControlFlowError {
    /// Raised by an analyzer action to indicate that further lexing should
    /// use the previous ruleset.
    StopRulesetLexing,
    /// Raised by the merger if the passed lines cannot be merged.
    CannotMerge,
}

/// The places where the original program stops with an uncaught exception.
/// The exit status is matched; the traceback is not.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct FatalError {
    pub message: String,
}

impl FatalError {
    pub fn new(message: impl Into<String>) -> Self {
        Self {
            message: message.into(),
        }
    }
}

impl fmt::Display for FatalError {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        write!(f, "{}", self.message)
    }
}

impl std::error::Error for FatalError {}

/// The result of a single pass of the lexer, which can fail with a user
/// error, a control-flow signal, or a fatal error.
pub type LexResult<T> = Result<T, LexError>;

#[derive(Debug)]
pub enum LexError {
    Sqlfmt(SqlfmtError),
    ControlFlow(ControlFlowError),
    Fatal(FatalError),
}

impl From<SqlfmtError> for LexError {
    fn from(e: SqlfmtError) -> Self {
        Self::Sqlfmt(e)
    }
}

impl From<ControlFlowError> for LexError {
    fn from(e: ControlFlowError) -> Self {
        Self::ControlFlow(e)
    }
}

impl std::fmt::Display for LexError {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self {
            Self::Sqlfmt(e) => write!(f, "{e}"),
            Self::ControlFlow(_) => write!(f, "a control-flow error escaped the formatter"),
            Self::Fatal(e) => write!(f, "{e}"),
        }
    }
}

impl std::fmt::Display for MergeError {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self {
            Self::Sqlfmt(e) => write!(f, "{e}"),
            Self::CannotMerge => write!(f, "the lines cannot be merged"),
        }
    }
}

impl From<FatalError> for LexError {
    fn from(e: FatalError) -> Self {
        Self::Fatal(e)
    }
}

/// The result of the merging stage, which can only fail with a control-flow
/// signal (a line that cannot be merged) or a user error.
pub type MergeResult<T> = Result<T, MergeError>;

#[derive(Debug)]
pub enum MergeError {
    Sqlfmt(SqlfmtError),
    CannotMerge,
}

impl From<MergeError> for LexError {
    fn from(e: MergeError) -> Self {
        match e {
            MergeError::Sqlfmt(err) => LexError::Sqlfmt(err),
            MergeError::CannotMerge => LexError::ControlFlow(ControlFlowError::CannotMerge),
        }
    }
}

impl From<SqlfmtError> for MergeError {
    fn from(e: SqlfmtError) -> Self {
        Self::Sqlfmt(e)
    }
}

impl From<ControlFlowError> for MergeError {
    fn from(e: ControlFlowError) -> Self {
        match e {
            ControlFlowError::CannotMerge => Self::CannotMerge,
            ControlFlowError::StopRulesetLexing => Self::CannotMerge,
        }
    }
}
