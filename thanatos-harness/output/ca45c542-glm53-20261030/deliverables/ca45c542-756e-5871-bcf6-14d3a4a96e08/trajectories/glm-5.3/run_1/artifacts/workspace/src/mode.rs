//! A Mode is a container for all sqlfmt config, including formatting config
//! and report config.

use std::path::Path;

use crate::dialect::Dialect;
use crate::exception::SqlfmtError;

/// The file extensions that sqlfmt formats.
pub const SQL_EXTENSIONS: [&str; 2] = [".sql", ".sql.jinja"];

/// A container for all sqlfmt config.
#[derive(Debug, Clone)]
pub struct Mode {
    pub sql_extensions: Vec<String>,
    pub dialect_name: String,
    pub line_length: usize,
    pub check: bool,
    pub diff: bool,
    pub exclude: Vec<String>,
    pub exclude_root: Option<std::path::PathBuf>,
    pub encoding: String,
    pub fast: bool,
    pub single_process: bool,
    /// Do not format jinja tags.  Accepted for compatibility with the original
    /// program's `--no-jinjafmt` option; jinja tags are only normalized, never
    /// reformatted with a Python code formatter, so this option does not change
    /// the output.
    pub no_jinjafmt: bool,
    pub reset_cache: bool,
    pub verbose: bool,
    pub quiet: bool,
    /// Never print a progress bar.  Accepted for compatibility with the
    /// original program's `--no-progressbar` option; the progress bar is only
    /// drawn on a terminal, and sqlfmt does not draw one.
    pub no_progressbar: bool,
    pub no_color: bool,
    pub force_color: bool,
}

impl Default for Mode {
    fn default() -> Self {
        Self::new()
    }
}

impl Mode {
    pub fn new() -> Self {
        Self {
            sql_extensions: SQL_EXTENSIONS.iter().map(|s| s.to_string()).collect(),
            dialect_name: "polyglot".to_owned(),
            line_length: 88,
            check: false,
            diff: false,
            exclude: Vec::new(),
            exclude_root: None,
            encoding: "utf-8".to_owned(),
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

    /// The dialect named by [`Mode::dialect_name`].
    pub fn dialect(&self) -> Result<Dialect, SqlfmtError> {
        Dialect::from_name(&self.dialect_name).ok_or_else(|| {
            SqlfmtError::Config(format!(
                "Mode was created with dialect_name={}, which is not supported. Did you mean \
                 'polyglot'?",
                self.dialect_name
            ))
        })
    }

    /// There are 4 considerations for setting color:
    ///
    /// 1. The --force-color option
    /// 2. The --no-color option
    /// 3. The NO_COLOR environment variable
    /// 4. The default behavior, which is to colorize output
    ///
    /// See no-color.org for details.
    pub fn color(&self) -> bool {
        if self.force_color {
            true
        } else if self.no_color {
            false
        } else {
            !std::env::var_os("NO_COLOR").is_some_and(|v| !v.is_empty())
        }
    }

    /// True if `path` has a file extension that sqlfmt formats.
    pub fn matches_extension(&self, path: &Path) -> bool {
        let name = path.as_os_str().to_string_lossy();
        self.sql_extensions
            .iter()
            .any(|ext| name.ends_with(ext.as_str()))
    }
}

/// The environment variable that can be used to disable color.
pub const NO_COLOR_ENV: &str = "NO_COLOR";
