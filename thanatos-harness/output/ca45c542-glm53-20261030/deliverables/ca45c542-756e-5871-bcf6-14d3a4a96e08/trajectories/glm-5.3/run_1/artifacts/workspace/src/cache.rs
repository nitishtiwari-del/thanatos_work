//! The per-user cache of formatted files.

use std::collections::BTreeMap;
use std::path::{Path, PathBuf};

use crate::mode::Mode;
use crate::report::SqlFormatResult;

/// The version of sqlfmt, which keys the cache file so that a new version
/// starts with a fresh cache.
pub const SQLFMT_VERSION: &str = "0.32.0";

/// The cache: a map from a resolved file path to its (modified time, size).
pub type Cache = BTreeMap<String, (f64, u64)>;

/// Returns the path to the cache file on disk.
pub fn get_cache_file() -> PathBuf {
    cache_dir().join(format!("cache-{SQLFMT_VERSION}.pickle"))
}

/// Returns the directory that holds the cache file: `$XDG_CACHE_HOME/sqlfmt`
/// or `~/.cache/sqlfmt`.
fn cache_dir() -> PathBuf {
    if let Some(dir) = std::env::var_os("XDG_CACHE_HOME") {
        if !dir.is_empty() {
            return PathBuf::from(dir).join("sqlfmt");
        }
    }
    home_cache_dir().join("sqlfmt")
}

/// The user's cache directory, following the XDG base directory spec.
fn home_cache_dir() -> PathBuf {
    std::env::var_os("HOME")
        .filter(|home| !home.is_empty())
        .map(PathBuf::from)
        .map(|home| home.join(".cache"))
        .unwrap_or_else(std::env::temp_dir)
}

/// Returns a cache by loading it from disk.
///
/// A cache that cannot be read (because it does not exist, or because it was
/// written by another version of sqlfmt) is empty.
pub fn load_cache() -> Cache {
    let cache_file = get_cache_file();
    let contents = match std::fs::read_to_string(&cache_file) {
        Ok(contents) => contents,
        Err(_) => return Cache::new(),
    };
    parse_cache(&contents)
}

/// Parses the contents of a cache file.  Lines that cannot be parsed are
/// ignored, which is how the original program treats an unreadable cache.
fn parse_cache(contents: &str) -> Cache {
    let mut cache = Cache::new();
    for line in contents.lines() {
        let line = line.strip_prefix('\u{1}').unwrap_or(line);
        let mut parts = line.rsplitn(3, '\u{2}');
        let (Some(size), Some(mtime), Some(path)) = (parts.next(), parts.next(), parts.next())
        else {
            continue;
        };
        let (Ok(mtime), Ok(size)) = (mtime.parse::<f64>(), size.parse::<u64>()) else {
            continue;
        };
        cache.insert(path.to_owned(), (mtime, size));
    }
    cache
}

/// Returns true if the path is in the cache and the cached stats match the
/// file on disk.
pub fn check_cache(cache: &Cache, p: &Path) -> bool {
    if p.as_os_str() == "-" || cache.is_empty() {
        return false;
    }
    let path = match resolve(p) {
        Some(path) => path,
        None => return false,
    };
    match cache.get(&path) {
        Some(cached) => get_cache_info(&path)
            .map(|info| info == *cached)
            .unwrap_or(false),
        None => false,
    }
}

/// Updates the cache with the results, then writes the cache to disk.
pub fn write_cache(cache: &Cache, results: &[SqlFormatResult], mode: &Mode) -> std::io::Result<()> {
    let cache_file = get_cache_file();
    if let Some(parent) = cache_file.parent() {
        std::fs::create_dir_all(parent)?;
    }
    let mut new_cache = cache.clone();
    for path in gen_cache_keys_for_updates(results, mode) {
        if let Some(info) = get_cache_info(&path) {
            new_cache.insert(path, info);
        }
    }
    std::fs::write(cache_file, render_cache(&new_cache))
}

/// Renders the cache as a stable, line-based text file.
fn render_cache(cache: &Cache) -> String {
    cache
        .iter()
        .map(|(path, (mtime, size))| format!("{path}\u{2}{mtime}\u{2}{size}\n"))
        .collect()
}

/// Deletes the cache file on disk, if it exists.
pub fn clear_cache() {
    let p = get_cache_file();
    if p.exists() {
        let _ = std::fs::remove_file(p);
    }
}

/// Resolves a path, following symlinks, and returns it as a string.
fn resolve(p: &Path) -> Option<String> {
    std::fs::canonicalize(p)
        .ok()
        .map(|p| p.to_string_lossy().into_owned())
}

/// Returns a tuple of (modified_time, size) for the path; this tuple is
/// persisted to the cache, and we check the files on disk against this cached
/// value to determine if we need to format the file again.
fn get_cache_info(path: &str) -> Option<(f64, u64)> {
    let metadata = std::fs::metadata(path).ok()?;
    let mtime = metadata
        .modified()
        .ok()?
        .duration_since(std::time::UNIX_EPOCH)
        .ok()?
        .as_secs_f64();
    Some((mtime, metadata.len()))
}

/// Takes the results of a sqlfmt run and yields the paths to files that
/// should be updated in the cache.
fn gen_cache_keys_for_updates<'a>(
    results: &'a [SqlFormatResult],
    mode: &'a Mode,
) -> impl Iterator<Item = String> + 'a {
    results
        .iter()
        .filter(|res| res.source_path.as_os_str() != "-" && should_update_cache(res, mode))
        .filter_map(|res| resolve(&res.source_path))
}

/// Takes a single result and returns true if it indicates that the associated
/// file should be updated in the cache.
fn should_update_cache(result: &SqlFormatResult, mode: &Mode) -> bool {
    if result.has_error() || result.from_cache {
        false
    } else if !result.has_changed() {
        true
    } else {
        !(mode.check || mode.diff)
    }
}
