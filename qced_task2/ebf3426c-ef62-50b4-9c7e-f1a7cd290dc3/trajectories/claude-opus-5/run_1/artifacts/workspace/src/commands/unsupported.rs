//! The commands and options that run Python code or load native extensions.
//!
//! They are out of scope for this implementation: their help pages are still
//! produced exactly as the original's, and the checks the original performs
//! before it needs Python or SpatiaLite are still performed, but the work
//! itself reports an error.

use super::{click, echo_lines, open_db, reject_load_extension};
use crate::cli::{CliError, CliResult, Matches};

/// `convert`, which evaluates Python code against every value in a column.
pub fn convert(m: &Matches) -> CliResult<()> {
    // The original connects first, which creates the database file.
    let _db = open_db(m.arg("db_path").unwrap_or_default())?;
    let columns = m.arg_list("columns");
    if m.value("output").is_some() && columns.len() > 1 {
        return Err(CliError::exception(
            "Cannot use --output with more than one column",
        ));
    }
    if m.flag("multi") && columns.len() > 1 {
        return Err(CliError::exception(
            "Cannot use --multi with more than one column",
        ));
    }
    if m.flag("drop") && !(m.value("output").is_some() || m.flag("multi")) {
        return Err(CliError::exception(
            "--drop can only be used with --output or --multi",
        ));
    }
    Err(CliError::exception(
        "convert requires a Python interpreter, which this build does not embed",
    ))
}

/// `install` and `uninstall`, which drive `pip`.
pub fn pip(name: &str) -> CliResult<()> {
    Err(CliError::exception(format!(
        "{} is not supported by this build: there is no Python environment to manage",
        name
    )))
}

/// `plugins`. A build without a Python plugin system has none installed, so
/// the answer is the empty list the original prints.
pub fn plugins() -> CliResult<()> {
    echo_lines(&["[]".to_string()]);
    Ok(())
}

pub fn add_geometry_column(m: &Matches) -> CliResult<()> {
    let db = open_db(m.arg("db_path").unwrap_or_default())?;
    reject_load_extension(m)?;
    if !db
        .table(m.arg("table").unwrap_or_default())
        .exists()
        .map_err(click)?
    {
        return Err(CliError::exception(
            "You must create a table before adding a geometry column",
        ));
    }
    Err(CliError::exception(
        "add-geometry-column requires the SpatiaLite extension, which this build cannot load",
    ))
}

pub fn create_spatial_index(m: &Matches) -> CliResult<()> {
    let db = open_db(m.arg("db_path").unwrap_or_default())?;
    reject_load_extension(m)?;
    if !db
        .table(m.arg("table").unwrap_or_default())
        .exists()
        .map_err(click)?
    {
        return Err(CliError::exception(
            "You must create a table and add a geometry column before creating a spatial index",
        ));
    }
    Err(CliError::exception(
        "create-spatial-index requires the SpatiaLite extension, which this build cannot load",
    ))
}
