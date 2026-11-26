//! Loads sqlfmt's configuration from a pyproject.toml file.

use std::path::{Path, PathBuf};

use crate::exception::FatalError;
use crate::mode::Mode;

/// The keys that a `[tool.sqlfmt]` section supports, in the order that the
/// original program reports them.
const SUPPORTED_KEYS: [&str; 17] = [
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

/// A single setting from the config file.
#[derive(Debug, Clone)]
pub enum ConfigValue {
    Bool(bool),
    Int(i64),
    Str(String),
    Array(Vec<String>),
}

/// The settings from the `[tool.sqlfmt]` section of a pyproject.toml file.
pub type Config = Vec<(String, ConfigValue)>;

/// Finds a pyproject.toml file in the common parent directory of `files` (or
/// in the common parent's parents), and loads the `[tool.sqlfmt]` section
/// from it.
///
/// If `config_path` is provided, searching for a config via `files` is skipped
/// entirely.
///
/// Returns an error where the original program stops with an uncaught
/// exception.
pub fn load_config_file(
    files: &[PathBuf],
    config_path: Option<&Path>,
) -> Result<Config, FatalError> {
    let config_path = match config_path {
        Some(p) => Some(p.to_path_buf()),
        None => find_config_file(&get_common_parents(files)),
    };
    load_config_from_path(config_path.as_deref())
}

/// For a list of absolute paths, returns the paths of all of the common
/// parents of the files, starting with the most specific.
fn get_common_parents(files: &[PathBuf]) -> Vec<PathBuf> {
    let mut common_parents: Vec<PathBuf> = Vec::new();
    for p in files {
        // a "-" means the user is formatting stdin, so there is no common
        // parent; the original program stops looking at the first one
        if p.as_os_str() == "-" {
            common_parents.clear();
            break;
        }
        let mut parents: Vec<PathBuf> = Vec::new();
        if let Some(parent) = p.parent() {
            let mut current = parent.to_path_buf();
            loop {
                parents.push(current.clone());
                match current.parent() {
                    Some(grandparent) if grandparent != current => {
                        current = grandparent.to_path_buf()
                    }
                    _ => break,
                }
            }
        }
        if p.is_dir() {
            parents.push(p.clone());
        }
        if common_parents.is_empty() {
            common_parents = parents;
        } else {
            common_parents.retain(|p| parents.contains(p));
        }
    }

    // the root directory is the lowest (i.e. most specific) common parent
    // among all of the files passed to sqlfmt
    let root_dir = match common_parents.iter().max_by_key(|p| p.components().count()) {
        Some(root) => root.clone(),
        // if there are no common parents (e.g., stdin), just use the cwd
        None => std::env::current_dir().unwrap_or_else(|_| PathBuf::from(".")),
    };
    let mut search_paths = vec![root_dir.clone()];
    search_paths.extend(root_dir.ancestors().skip(1).map(Path::to_path_buf));
    search_paths
}

/// Given an ordered list of directories, returns the path to a pyproject.toml
/// file in the lowest (most specific) directory.  Returns `None` if no file
/// exists.
fn find_config_file(search_paths: &[PathBuf]) -> Option<PathBuf> {
    for p in search_paths {
        let f = p.join("pyproject.toml");
        if f.exists() {
            return Some(f);
        }
    }
    None
}

/// Loads a toml file located at `config_path`, and returns the contents of
/// its `[tool.sqlfmt]` section.
fn load_config_from_path(config_path: Option<&Path>) -> Result<Config, FatalError> {
    let Some(config_path) = config_path else {
        return Ok(Vec::new());
    };

    let contents = std::fs::read(config_path).map_err(|e| {
        FatalError::new(format!(
            "Error opening pyproject.toml config file at {}. {e}",
            config_path.display()
        ))
    })?;
    let contents = String::from_utf8_lossy(&contents);
    let pyproject: toml::Table = toml::from_str(&contents).map_err(|e| {
        FatalError::new(format!(
            "Error decoding pyproject.toml config file at {}. Check for invalid TOML. {e}",
            config_path.display()
        ))
    })?;

    let raw_config = pyproject
        .get("tool")
        .and_then(|tool| tool.as_table())
        .and_then(|tool| tool.get("sqlfmt"))
        .and_then(|sqlfmt| sqlfmt.as_table());

    let raw_config = match raw_config {
        Some(t) => t,
        None => return Ok(Vec::new()),
    };

    let mut config = Vec::new();
    for (key, value) in raw_config {
        let key = key.to_lowercase();
        if key == "dialect" {
            config.push((
                "dialect_name".to_owned(),
                ConfigValue::Str(value.as_str().ok_or_else(mismatch)?.to_owned()),
            ));
        } else if !SUPPORTED_KEYS.contains(&key.as_str()) {
            return Err(FatalError::new(format!(
                "Config file contains key {key}, which is not a supported option. Must be one \
                 of [{}]",
                SUPPORTED_KEYS
                    .iter()
                    .map(|k| format!("'{k}'"))
                    .collect::<Vec<_>>()
                    .join(", ")
            )));
        } else {
            config.push((key, toml_to_config_value(value)?));
        }
    }

    // the exclude patterns are relative to the config file's directory
    if config.iter().any(|(k, _)| k == "exclude")
        && !config.iter().any(|(k, _)| k == "exclude_root")
    {
        config.push((
            "exclude_root".to_owned(),
            ConfigValue::Str(
                config_path
                    .parent()
                    .unwrap_or(Path::new("."))
                    .display()
                    .to_string(),
            ),
        ));
    }
    Ok(config)
}

fn mismatch() -> FatalError {
    FatalError::new("config value has the wrong type")
}

fn toml_to_config_value(value: &toml::Value) -> Result<ConfigValue, FatalError> {
    match value {
        toml::Value::Boolean(b) => Ok(ConfigValue::Bool(*b)),
        toml::Value::Integer(i) => Ok(ConfigValue::Int(*i)),
        toml::Value::String(s) => Ok(ConfigValue::Str(s.clone())),
        toml::Value::Array(a) => {
            let mut items = Vec::new();
            for v in a {
                items.push(v.as_str().map(|s| s.to_owned()).ok_or_else(mismatch)?);
            }
            Ok(ConfigValue::Array(items))
        }
        _ => Err(mismatch()),
    }
}

/// Applies the settings from a config file to a mode, which is used to
/// initialize the mode before the command-line options are applied.
pub fn apply_config(mode: &mut Mode, config: &Config) -> Result<(), FatalError> {
    for (key, value) in config {
        match (key.as_str(), value) {
            ("SQL_EXTENSIONS", ConfigValue::Array(items)) => mode.sql_extensions = items.clone(),
            ("dialect_name", ConfigValue::Str(s)) => mode.dialect_name = s.clone(),
            ("line_length", ConfigValue::Int(i)) => mode.line_length = *i as usize,
            ("check", ConfigValue::Bool(b)) => mode.check = *b,
            ("diff", ConfigValue::Bool(b)) => mode.diff = *b,
            ("exclude", ConfigValue::Array(items)) => mode.exclude = items.clone(),
            ("exclude_root", ConfigValue::Str(s)) => mode.exclude_root = Some(PathBuf::from(s)),
            ("encoding", ConfigValue::Str(s)) => mode.encoding = s.clone(),
            ("fast", ConfigValue::Bool(b)) => mode.fast = *b,
            ("single_process", ConfigValue::Bool(b)) => mode.single_process = *b,
            ("no_jinjafmt", ConfigValue::Bool(b)) => mode.no_jinjafmt = *b,
            ("reset_cache", ConfigValue::Bool(b)) => mode.reset_cache = *b,
            ("verbose", ConfigValue::Bool(b)) => mode.verbose = *b,
            ("quiet", ConfigValue::Bool(b)) => mode.quiet = *b,
            ("no_progressbar", ConfigValue::Bool(b)) => mode.no_progressbar = *b,
            ("no_color", ConfigValue::Bool(b)) => mode.no_color = *b,
            ("force_color", ConfigValue::Bool(b)) => mode.force_color = *b,
            _ => return Err(mismatch()),
        }
    }
    Ok(())
}
