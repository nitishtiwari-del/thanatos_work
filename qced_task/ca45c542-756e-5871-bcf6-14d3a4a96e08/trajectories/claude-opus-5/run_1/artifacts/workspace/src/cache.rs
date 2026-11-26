//! A per-user cache of the files sqlfmt has already formatted.
//!
//! The cache maps the resolved path of a file to its modification time and
//! size; when both still match, the file does not need to be formatted again.

use std::collections::BTreeMap;
use std::path::{Path, PathBuf};
use std::time::UNIX_EPOCH;

use crate::mode::Mode;
use crate::report::{stdin_path, SqlFormatResult};

/// (modified time in whole seconds, nanoseconds, file size). The original
/// stores the modified time as a float; integers avoid the rounding that
/// comes with serializing and parsing floats.
pub type CacheInfo = (u64, u32, u64);
pub type Cache = BTreeMap<PathBuf, CacheInfo>;

const VERSION: &str = env!("CARGO_PKG_VERSION");

/// The path to the cache file on disk.
pub fn get_cache_file() -> PathBuf {
    let cache_dir = dirs::cache_dir()
        .unwrap_or_else(|| PathBuf::from(".cache"))
        .join("sqlfmt");
    cache_dir.join(format!("cache-{VERSION}.json"))
}

/// Returns a Cache by loading it from disk; an unreadable or unparseable cache
/// is treated as an empty one.
pub fn load_cache() -> Cache {
    let Ok(contents) = std::fs::read_to_string(get_cache_file()) else {
        return Cache::new();
    };
    let Ok(raw) = serde_json::from_str::<BTreeMap<String, CacheInfo>>(&contents) else {
        return Cache::new();
    };
    raw.into_iter()
        .map(|(path, info)| (PathBuf::from(path), info))
        .collect()
}

/// Returns True if the path is in the cache and the cached stats match the
/// file on disk.
pub fn check_cache(cache: &Cache, p: &Path) -> bool {
    if p == stdin_path() || cache.is_empty() {
        return false;
    }
    let Ok(path) = p.canonicalize() else {
        return false;
    };
    match cache.get(&path) {
        None => false,
        Some(cached) => get_cache_info(&path).is_some_and(|info| info == *cached),
    }
}

/// Updates cache with results, then dumps cache to disk.
pub fn write_cache(cache: &mut Cache, results: &[SqlFormatResult], mode: &Mode) {
    let cache_file = get_cache_file();
    if let Some(parent) = cache_file.parent() {
        let _ = std::fs::create_dir_all(parent);
    }
    for path in cache_keys_for_updates(results, mode) {
        if let Some(info) = get_cache_info(&path) {
            cache.insert(path, info);
        }
    }
    let raw: BTreeMap<String, CacheInfo> = cache
        .iter()
        .map(|(path, info)| (path.to_string_lossy().to_string(), *info))
        .collect();
    if let Ok(contents) = serde_json::to_string(&raw) {
        let _ = std::fs::write(cache_file, contents);
    }
}

/// Deletes the cache file on disk, if it exists.
pub fn clear_cache() {
    let _ = std::fs::remove_file(get_cache_file());
}

/// Returns the (modified time, file size) for the path; this tuple is
/// persisted to the cache, and we check the files on disk against this cached
/// value to determine if we need to format the file again.
fn get_cache_info(path: &Path) -> Option<CacheInfo> {
    let metadata = path.canonicalize().and_then(|p| p.metadata()).ok()?;
    let mtime = metadata.modified().ok()?.duration_since(UNIX_EPOCH).ok()?;
    Some((mtime.as_secs(), mtime.subsec_nanos(), metadata.len()))
}

/// Takes the results of a sqlfmt run and returns the paths to the files that
/// should be updated in the cache.
fn cache_keys_for_updates(results: &[SqlFormatResult], mode: &Mode) -> Vec<PathBuf> {
    results
        .iter()
        .filter(|res| res.source_path != stdin_path() && should_update_cache(res, mode))
        .filter_map(|res| res.source_path.canonicalize().ok())
        .collect()
}

/// Takes a single result and returns True if that result indicates that the
/// associated file should be updated in the cache.
fn should_update_cache(result: &SqlFormatResult, mode: &Mode) -> bool {
    if result.has_error() || result.from_cache {
        false
    } else if !result.has_changed() {
        true
    } else {
        !(mode.check || mode.diff)
    }
}
