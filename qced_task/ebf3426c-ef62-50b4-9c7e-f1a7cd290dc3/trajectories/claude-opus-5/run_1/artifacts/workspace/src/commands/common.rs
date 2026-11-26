//! Helpers shared by the command implementations.

use std::io::Write;

use crate::cli::parse::Matches;
use crate::cli::Error;
use crate::db::{Database, DbError};
use crate::output::rows::OutputOptions;

/// A database error becomes a `click.ClickException`: the SQLite message is
/// printed with an `Error: ` prefix and the process exits with status 1.
impl From<DbError> for Error {
    fn from(err: DbError) -> Error {
        Error::fail(err.message)
    }
}

pub fn open_db(path: &str) -> Result<Database, Error> {
    Ok(Database::open(path)?)
}

pub fn output_options(matches: &Matches) -> OutputOptions {
    OutputOptions {
        nl: matches.flag("nl"),
        arrays: matches.flag("arrays"),
        csv: matches.flag("csv"),
        tsv: matches.flag("tsv"),
        no_headers: matches.flag("no_headers"),
        table: matches.flag("table"),
        fmt: matches.opt("fmt").map(|s| s.to_string()),
        json_cols: matches.flag("json_cols"),
    }
}

/// `click.echo(...)`
pub fn echo(text: &str) {
    let stdout = std::io::stdout();
    let mut handle = stdout.lock();
    let _ = handle.write_all(text.as_bytes());
    let _ = handle.write_all(b"\n");
}

/// Write text without a trailing newline.
pub fn write_out(text: &str) {
    let stdout = std::io::stdout();
    let mut handle = stdout.lock();
    let _ = handle.write_all(text.as_bytes());
}

/// Write raw bytes, used by `--raw` for BLOB values.
pub fn write_bytes(data: &[u8]) {
    let stdout = std::io::stdout();
    let mut handle = stdout.lock();
    let _ = handle.write_all(data);
}

/// The commands that would run Python code or load a native extension are out
/// of scope for this port.
pub fn unsupported(what: &str) -> Error {
    Error::fail(format!(
        "{} is not supported by this build of sqlite-utils",
        what
    ))
}

/// `_load_extensions` - loading native extensions is out of scope.
pub fn check_no_load_extension(matches: &Matches) -> Result<(), Error> {
    if !matches.multi("load_extension").is_empty() {
        return Err(unsupported("--load-extension"));
    }
    Ok(())
}
