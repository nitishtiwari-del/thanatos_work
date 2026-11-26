//! A Mode is a container for all sqlfmt config, including formatting config
//! and report config. For more info on each option, see cli.rs.

use std::path::PathBuf;

use crate::dialect::Dialect;
use crate::error::{fatal, Result};

#[derive(Clone, Debug)]
pub struct Mode {
    pub sql_extensions: Vec<String>,
    pub dialect_name: String,
    pub dialect: Dialect,
    pub line_length: i64,
    pub check: bool,
    pub diff: bool,
    pub exclude: Vec<String>,
    pub exclude_root: Option<PathBuf>,
    pub encoding: String,
    pub fast: bool,
    pub single_process: bool,
    pub no_jinjafmt: bool,
    pub reset_cache: bool,
    pub verbose: bool,
    pub quiet: bool,
    pub no_progressbar: bool,
    pub no_color: bool,
    pub force_color: bool,
}

/// The names of the Mode fields, in definition order. The original reports
/// these when a config file contains an unsupported key.
pub const FIELD_NAMES: [&str; 17] = [
    "SQL_EXTENSIONS",
    "dialect_name",
    "line_length",
    "check",
    "diff",
    "exclude",
    "exclude_root",
    "encoding",
    "fast",
    "single_process",
    "no_jinjafmt",
    "reset_cache",
    "verbose",
    "quiet",
    "no_progressbar",
    "no_color",
    "force_color",
];

impl Default for Mode {
    fn default() -> Self {
        Mode {
            sql_extensions: vec![".sql".to_string(), ".sql.jinja".to_string()],
            dialect_name: "polyglot".to_string(),
            dialect: Dialect::Polyglot,
            line_length: 88,
            check: false,
            diff: false,
            exclude: Vec::new(),
            exclude_root: None,
            encoding: "utf-8".to_string(),
            fast: false,
            single_process: false,
            no_jinjafmt: false,
            reset_cache: false,
            verbose: false,
            quiet: false,
            no_progressbar: false,
            no_color: false,
            force_color: false,
        }
    }
}

impl Mode {
    /// Resolves the dialect from its name, the way the original's
    /// `Mode.__post_init__` does.
    pub fn resolve_dialect(&mut self) -> Result<()> {
        self.dialect = match self.dialect_name.to_lowercase().as_str() {
            "polyglot" => Dialect::Polyglot,
            "clickhouse" => Dialect::ClickHouse,
            _ => {
                return fatal(format!(
                    "sqlfmt encountered an error: Mode was created with dialect_name={}, \
                     which is not supported. Did you mean 'polyglot'?",
                    self.dialect_name
                ))
            }
        };
        Ok(())
    }
}
