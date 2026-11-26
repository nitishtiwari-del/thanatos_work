//! Loads the `[tool.sqlfmt]` section of a `pyproject.toml` file.

use std::path::{Path, PathBuf};

use crate::error::{fatal, Result};
use crate::mode::{Mode, FIELD_NAMES};
use crate::report::stdin_path;

/// The options a config file can set. Every field is optional; options passed
/// at the command line override the ones set here.
#[derive(Clone, Debug, Default)]
pub struct Config {
    pub dialect_name: Option<String>,
    pub line_length: Option<i64>,
    pub check: Option<bool>,
    pub diff: Option<bool>,
    pub exclude: Option<Vec<String>>,
    pub exclude_root: Option<PathBuf>,
    pub encoding: Option<String>,
    pub fast: Option<bool>,
    pub single_process: Option<bool>,
    pub no_jinjafmt: Option<bool>,
    pub reset_cache: Option<bool>,
    pub verbose: Option<bool>,
    pub quiet: Option<bool>,
    pub no_progressbar: Option<bool>,
    pub no_color: Option<bool>,
    pub force_color: Option<bool>,
}

impl Config {
    /// Applies the config file's options to a Mode.
    pub fn apply(&self, mode: &mut Mode) {
        macro_rules! apply {
            ($($field:ident),*) => {
                $(if let Some(value) = self.$field.clone() {
                    mode.$field = value;
                })*
            };
        }
        apply!(
            dialect_name,
            line_length,
            check,
            diff,
            exclude,
            encoding,
            fast,
            single_process,
            no_jinjafmt,
            reset_cache,
            verbose,
            quiet,
            no_progressbar,
            no_color,
            force_color
        );
        if self.exclude_root.is_some() {
            mode.exclude_root = self.exclude_root.clone();
        }
    }
}

/// `files` is a list of resolved, absolute paths (like the ones passed from
/// the CLI). This finds a pyproject.toml file in the common parent directory
/// of files (or in the common parent's parents).
///
/// If config_path is provided, searching for a config via files is skipped
/// entirely.
pub fn load_config_file(files: &[PathBuf], config_path: Option<&Path>) -> Result<Config> {
    let found: Option<PathBuf>;
    let config_path = match config_path {
        Some(p) => Some(p.to_path_buf()),
        None => {
            let common_parents = get_common_parents(files);
            found = find_config_file(&common_parents);
            found.clone()
        }
    };

    load_config_from_path(config_path.as_deref())
}

/// For a list of absolute paths, returns the paths to search for a config
/// file: the most specific common parent of files, and its parents.
fn get_common_parents(files: &[PathBuf]) -> Vec<PathBuf> {
    let mut common_parents: Option<Vec<PathBuf>> = None;
    for p in files {
        if p == &stdin_path() {
            break;
        }
        let mut parents: Vec<PathBuf> = p.ancestors().skip(1).map(|a| a.to_path_buf()).collect();
        if p.is_dir() {
            parents.push(p.clone());
        }
        common_parents = Some(match common_parents {
            None => parents,
            Some(common) => common.into_iter().filter(|c| parents.contains(c)).collect(),
        });
    }

    // the root directory is the lowest (i.e. most specific) common parent
    // among all of the files passed to sqlfmt
    let root_dir = common_parents
        .unwrap_or_default()
        .into_iter()
        .max_by_key(|p| path_parts(p));
    let root_dir = match root_dir {
        Some(root_dir) => root_dir,
        // if there are no common parents (e.g., stdin), just use the cwd
        None => std::env::current_dir().unwrap_or_default(),
    };

    let mut search_paths = vec![root_dir.clone()];
    search_paths.extend(root_dir.ancestors().skip(1).map(|a| a.to_path_buf()));
    search_paths
}

fn path_parts(path: &Path) -> Vec<String> {
    path.components()
        .map(|c| c.as_os_str().to_string_lossy().to_string())
        .collect()
}

/// Given an ordered list of directories, returns the path to a pyproject.toml
/// file in the lowest (most specific) directory.
fn find_config_file(search_paths: &[PathBuf]) -> Option<PathBuf> {
    search_paths
        .iter()
        .map(|p| p.join("pyproject.toml"))
        .find(|f| f.exists())
}

/// Loads a toml file located at config path. Returns the contents under the
/// `[tool.sqlfmt]` section.
fn load_config_from_path(config_path: Option<&Path>) -> Result<Config> {
    let Some(config_path) = config_path else {
        return Ok(Config::default());
    };

    let contents = match std::fs::read_to_string(config_path) {
        Ok(contents) => contents,
        Err(e) => {
            return fatal(format!(
                "sqlfmt encountered an error: Error opening pyproject.toml config file \
                 at {}. {e}",
                config_path.display()
            ))
        }
    };
    let table: toml::Value = match contents.parse() {
        Ok(table) => table,
        Err(e) => {
            return fatal(format!(
                "sqlfmt encountered an error: Error decoding pyproject.toml config file \
                 at {}. Check for invalid TOML. {e}",
                config_path.display()
            ))
        }
    };

    let raw_config = table
        .get("tool")
        .and_then(|tool| tool.get("sqlfmt"))
        .and_then(|sqlfmt| sqlfmt.as_table())
        .cloned()
        .unwrap_or_default();

    let mut config = Config::default();
    let mut has_exclude = false;
    let mut has_exclude_root = false;

    for (key, value) in raw_config.iter() {
        let key = key.to_lowercase();
        let key = if key == "dialect" {
            "dialect_name".to_string()
        } else if FIELD_NAMES.contains(&key.as_str()) {
            key
        } else {
            return fatal(format!(
                "sqlfmt encountered an error: Config file contains key {key}, which is \
                 not a supported option. Must be one of {}",
                format_field_names()
            ));
        };
        match key.as_str() {
            "dialect_name" => config.dialect_name = Some(as_string(&key, value)?),
            "line_length" => config.line_length = Some(as_integer(&key, value)?),
            "encoding" => config.encoding = Some(as_string(&key, value)?),
            "exclude" => {
                has_exclude = true;
                config.exclude = Some(as_string_list(&key, value)?);
            }
            "exclude_root" => {
                has_exclude_root = true;
                config.exclude_root = Some(PathBuf::from(as_string(&key, value)?));
            }
            "check" => config.check = Some(as_bool(&key, value)?),
            "diff" => config.diff = Some(as_bool(&key, value)?),
            "fast" => config.fast = Some(as_bool(&key, value)?),
            "single_process" => config.single_process = Some(as_bool(&key, value)?),
            "no_jinjafmt" => config.no_jinjafmt = Some(as_bool(&key, value)?),
            "reset_cache" => config.reset_cache = Some(as_bool(&key, value)?),
            "verbose" => config.verbose = Some(as_bool(&key, value)?),
            "quiet" => config.quiet = Some(as_bool(&key, value)?),
            "no_progressbar" => config.no_progressbar = Some(as_bool(&key, value)?),
            "no_color" => config.no_color = Some(as_bool(&key, value)?),
            "force_color" => config.force_color = Some(as_bool(&key, value)?),
            other => {
                return fatal(format!(
                    "sqlfmt encountered an error: Config file contains key {other}, \
                     which is not a supported option. Must be one of {}",
                    format_field_names()
                ))
            }
        }
    }

    if has_exclude && !has_exclude_root {
        config.exclude_root = config_path.parent().map(|p| p.to_path_buf());
    }

    Ok(config)
}

fn format_field_names() -> String {
    let quoted: Vec<String> = FIELD_NAMES.iter().map(|f| format!("'{f}'")).collect();
    format!("[{}]", quoted.join(", "))
}

fn as_string(key: &str, value: &toml::Value) -> Result<String> {
    match value.as_str() {
        Some(s) => Ok(s.to_string()),
        None => fatal(format!("TypeError: config option {key} must be a string")),
    }
}

fn as_bool(key: &str, value: &toml::Value) -> Result<bool> {
    match value.as_bool() {
        Some(b) => Ok(b),
        None => fatal(format!("TypeError: config option {key} must be a boolean")),
    }
}

fn as_integer(key: &str, value: &toml::Value) -> Result<i64> {
    match value.as_integer() {
        Some(i) => Ok(i),
        None => fatal(format!("TypeError: config option {key} must be an integer")),
    }
}

fn as_string_list(key: &str, value: &toml::Value) -> Result<Vec<String>> {
    let Some(values) = value.as_array() else {
        return fatal(format!(
            "TypeError: config option {key} must be a list of strings"
        ));
    };
    values.iter().map(|v| as_string(key, v)).collect()
}

#[cfg(test)]
mod tests {
    use super::*;

    fn config_dir() -> PathBuf {
        Path::new(env!("CARGO_MANIFEST_DIR")).join("tests/data/config")
    }

    fn load(name: &str) -> Result<Config> {
        load_config_from_path(Some(&config_dir().join(name)))
    }

    #[test]
    fn loads_a_valid_config_file() {
        let config = load("valid_sqlfmt_config.toml").expect("config loads");
        assert_eq!(Some(100), config.line_length);
        assert_eq!(Some(true), config.check);
        assert_eq!(None, config.diff);
    }

    #[test]
    fn accepts_the_dialect_alias() {
        for name in ["dialect_config.toml", "dialect_name_config.toml"] {
            let config = load(name).expect("config loads");
            assert_eq!(Some("clickhouse".to_string()), config.dialect_name);
        }
    }

    #[test]
    fn sets_the_exclude_root_to_the_config_directory() {
        let config = load("exclude_config.toml").expect("config loads");
        assert_eq!(
            Some(vec![
                "target/**/*".to_string(),
                "dbt_packages/**/*".to_string()
            ]),
            config.exclude
        );
        assert_eq!(Some(config_dir()), config.exclude_root);
    }

    #[test]
    fn rejects_unsupported_keys_and_invalid_toml() {
        assert!(load("invalid_key_config.toml").is_err());
        assert!(load("invalid_toml_config.toml").is_err());
    }

    #[test]
    fn applies_the_config_to_a_mode() {
        let config = load("valid_sqlfmt_config.toml").expect("config loads");
        let mut mode = Mode::default();
        config.apply(&mut mode);
        assert_eq!(100, mode.line_length);
        assert!(mode.check);
    }

    #[test]
    fn finds_the_config_file_in_a_parent_directory() {
        let search_paths = get_common_parents(&[config_dir().join("valid_sqlfmt_config.toml")]);
        assert_eq!(config_dir(), search_paths[0]);
        assert!(search_paths.len() > 1);
    }
}
