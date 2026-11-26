//! Filesystem behaviour: paths, directory traversal and file contents.
//!
//! CPython's directory listings come back in filesystem order; the toolbox's
//! recorded behaviour expects them sorted by name, so every listing here is
//! returned in ascending byte order of the entry names.  `os.walk`, `glob`
//! and `pathlib` traversal follow CPython 3.12 on top of that ordering, and
//! text files are read and written the way Python's text mode does (universal
//! newlines, UTF-8 with `errors` handling).

use std::collections::VecDeque;
use std::fs;
use std::io::{self, Write};
use std::path::PathBuf;

/// A directory entry, classified the way `os.scandir` does (symlinked
/// directories count as directories).
#[derive(Debug, Clone)]
pub struct Entry {
    pub name: String,
    pub path: String,
    pub is_dir: bool,
    pub is_symlink: bool,
}

/// `os.scandir`, with entries in ascending byte order of their names.
pub fn scandir_sorted(dir: &str) -> io::Result<Vec<Entry>> {
    let dir = if dir.is_empty() { "." } else { dir };
    let mut out = Vec::new();
    for entry in fs::read_dir(dir)? {
        let entry = entry?;
        let name = entry.file_name().to_string_lossy().into_owned();
        let path = entry.path().to_string_lossy().into_owned();
        let ft = entry.file_type().ok();
        let is_symlink = ft.as_ref().map(|t| t.is_symlink()).unwrap_or(false);
        let is_dir = ft.as_ref().map(|t| t.is_dir()).unwrap_or(false);
        out.push(Entry { name, path, is_dir, is_symlink });
    }
    out.sort_by(|a, b| a.name.as_bytes().cmp(b.name.as_bytes()));
    Ok(out)
}

/// `os.listdir`, in ascending byte order.
pub fn listdir_sorted(dir: &str) -> io::Result<Vec<String>> {
    Ok(scandir_sorted(dir)?.into_iter().map(|e| e.name).collect())
}

/// One step of an `os.walk` traversal.
#[derive(Debug, Clone)]
pub struct WalkItem {
    pub root: String,
    pub dirs: Vec<String>,
    pub files: Vec<String>,
}

/// `os.walk(top)` with `topdown=True` and `followlinks=False`.
///
/// Symlinks to directories are reported in `dirs` but never descended into.
/// Directory errors are ignored, like `os.walk` without an `onerror` hook.
pub fn walk(top: &str) -> Vec<WalkItem> {
    let mut out = Vec::new();
    let mut stack = vec![top.to_string()];
    while let Some(current) = stack.pop() {
        let entries = match scandir_sorted(&current) {
            Ok(entries) => entries,
            Err(_) => continue,
        };
        let mut dirs = Vec::new();
        let mut files = Vec::new();
        for e in entries {
            // `entry.is_dir()` follows symlinks, so a link to a directory is
            // listed among the directories; it is just not descended into.
            let dir = fs::metadata(&e.path).map(|m| m.is_dir()).unwrap_or(false);
            if dir {
                dirs.push(e.name);
            } else {
                files.push(e.name);
            }
        }
        out.push(WalkItem { root: current.clone(), dirs: dirs.clone(), files });
        for dirname in dirs.iter().rev() {
            let new_path = join(&current, dirname);
            if !is_link(&new_path) {
                stack.push(new_path);
            }
        }
    }
    out
}

/// `os.walk(top)` with `topdown=False`: children are reported before their
/// parent, and each directory's listing is in ascending byte order.
pub fn walk_bottom_up(top: &str) -> Vec<WalkItem> {
    fn recurse(dir: &str, out: &mut Vec<WalkItem>) {
        let entries = match scandir_sorted(dir) {
            Ok(entries) => entries,
            Err(_) => return,
        };
        let mut dirs = Vec::new();
        let mut files = Vec::new();
        for e in entries {
            let dir_path = fs::metadata(&e.path).map(|m| m.is_dir()).unwrap_or(false);
            if dir_path {
                dirs.push(e.name.clone());
            } else {
                files.push(e.name);
            }
        }
        for dirname in &dirs {
            let child = join(dir, dirname);
            if !is_link(&child) {
                recurse(&child, out);
            }
        }
        out.push(WalkItem { root: dir.to_string(), dirs, files });
    }
    let mut out = Vec::new();
    recurse(top, &mut out);
    out
}

/// `shutil.which(cmd)`: the first executable of that name on `PATH`.
pub fn which(cmd: &str) -> Option<String> {
    // A slash means the name is a path already, which `which` only checks.
    if cmd.contains('/') {
        return if is_executable(cmd) { Some(cmd.to_string()) } else { None };
    }
    let path = std::env::var("PATH").unwrap_or_default();
    for dir in path.split(':') {
        if dir.is_empty() {
            continue;
        }
        let candidate = format!("{dir}/{cmd}");
        if is_executable(&candidate) {
            return Some(candidate);
        }
    }
    None
}

/// Whether a path names a file any user may execute.
fn is_executable(p: &str) -> bool {
    use std::os::unix::fs::PermissionsExt;
    match std::fs::metadata(p) {
        Ok(m) => m.is_file() && m.permissions().mode() & 0o111 != 0,
        Err(_) => false,
    }
}

/// `os.getcwd()`.
pub fn getcwd() -> String {
    std::env::current_dir()
        .map(|p| p.to_string_lossy().into_owned())
        .unwrap_or_else(|_| ".".to_string())
}

/// A Python-style `OSError` message such as
/// `[Errno 2] No such file or directory: 'path'`.
pub fn oserror_message(errno: i32, message: &str, path: &str) -> String {
    format!("[Errno {errno}] {message}: '{path}'")
}

/// `FileNotFoundError` for a missing path.
pub fn err_noent(path: &str) -> io::Error {
    io::Error::other(oserror_message(2, "No such file or directory", path))
}

/// `IsADirectoryError`.
pub fn err_isdir(path: &str) -> io::Error {
    io::Error::other(oserror_message(21, "Is a directory", path))
}

/// `NotADirectoryError`.
pub fn err_notdir(path: &str) -> io::Error {
    io::Error::other(oserror_message(20, "Not a directory", path))
}

/// `os.path.join` for POSIX paths.
pub fn join(a: &str, b: &str) -> String {
    if b.starts_with('/') {
        return b.to_string();
    }
    if a.is_empty() {
        return b.to_string();
    }
    if a.ends_with('/') {
        format!("{a}{b}")
    } else {
        format!("{a}/{b}")
    }
}

/// Joins any number of path components.
pub fn join_all(parts: &[&str]) -> String {
    let mut out = String::new();
    for p in parts {
        out = join(&out, p);
    }
    out
}

/// `os.path.exists` (follows symlinks, false on error).
pub fn exists(p: &str) -> bool {
    fs::metadata(p).is_ok()
}

/// `os.path.lexists` (true for broken symlinks as well).
pub fn lexists(p: &str) -> bool {
    fs::symlink_metadata(p).is_ok()
}

/// `os.path.isfile`.
pub fn is_file(p: &str) -> bool {
    fs::metadata(p).map(|m| m.is_file()).unwrap_or(false)
}

/// `os.path.isdir`.
pub fn is_dir(p: &str) -> bool {
    fs::metadata(p).map(|m| m.is_dir()).unwrap_or(false)
}

/// `os.path.islink`.
pub fn is_link(p: &str) -> bool {
    fs::symlink_metadata(p)
        .map(|m| m.file_type().is_symlink())
        .unwrap_or(false)
}

/// `os.path.getsize`.
pub fn getsize(p: &str) -> io::Result<u64> {
    fs::metadata(p).map(|m| m.len())
}

/// `os.stat().st_mtime`, as seconds since the epoch.
pub fn mtime(p: &str) -> io::Result<f64> {
    let meta = fs::metadata(p)?;
    Ok(modified_of(&meta))
}

fn modified_of(meta: &fs::Metadata) -> f64 {
    meta.modified()
        .ok()
        .and_then(|t| t.duration_since(std::time::UNIX_EPOCH).ok())
        .map(|d| d.as_secs_f64())
        .unwrap_or(0.0)
}

/// `os.makedirs(..., exist_ok=True)`.
pub fn makedirs(p: &str) -> io::Result<()> {
    fs::create_dir_all(p)
}

/// `os.remove`.
pub fn remove(p: &str) -> io::Result<()> {
    let meta = fs::symlink_metadata(p).map_err(|_| err_noent(p))?;
    if meta.is_dir() {
        return Err(err_isdir(p));
    }
    fs::remove_file(p)
}

/// `shutil.rmtree`, returning an error if the tree cannot be removed.
pub fn rmtree(p: &str) -> io::Result<()> {
    let meta = fs::symlink_metadata(p).map_err(|_| err_noent(p))?;
    if !meta.is_dir() {
        return Err(err_notdir(p));
    }
    for entry in scandir_sorted(p)? {
        if entry.is_symlink {
            fs::remove_file(&entry.path)?;
        } else if entry.is_dir {
            rmtree(&entry.path)?;
        } else {
            fs::remove_file(&entry.path)?;
        }
    }
    fs::remove_dir(p)
}

/// Best-effort `shutil.rmtree`, ignoring errors (`ignore_errors=True`).
pub fn rmtree_best_effort(p: &str) {
    let _ = rmtree(p);
}

/// `shutil.copy2` (content plus permissions and timestamps).
pub fn copy2(src: &str, dst: &str) -> io::Result<()> {
    let meta = fs::symlink_metadata(src).map_err(|_| err_noent(src))?;
    if meta.is_dir() {
        return Err(err_isdir(src));
    }
    fs::copy(src, dst)?;
    fs::set_permissions(dst, meta.permissions())?;
    let atime = meta
        .accessed()
        .ok()
        .and_then(|t| t.duration_since(std::time::UNIX_EPOCH).ok())
        .map(|d| d.as_secs_f64())
        .unwrap_or(0.0);
    set_file_times(dst, atime, modified_of(&meta))
}

/// Appends text to a file the way `open(path, "a")` plus `write` does,
/// creating it when missing.
pub fn append_text(p: &str, s: &str) -> io::Result<()> {
    use std::io::Write as _;
    let mut f = fs::OpenOptions::new().create(true).append(true).open(p)?;
    f.write_all(s.as_bytes())?;
    Ok(())
}

/// `os.utime(path, (atime, mtime))`.
pub fn set_file_times(p: &str, atime: f64, mtime: f64) -> io::Result<()> {
    // utimensat needs a writable handle unless the process owns the file,
    // so try to open for writing first and fall back to a read-only handle.
    let f = fs::OpenOptions::new()
        .write(true)
        .open(p)
        .or_else(|_| fs::File::open(p))?;
    let at = system_time(atime);
    let mt = system_time(mtime);
    f.set_times(std::fs::FileTimes::new().set_accessed(at).set_modified(mt))?;
    Ok(())
}

fn system_time(t: f64) -> std::time::SystemTime {
    if t >= 0.0 {
        std::time::SystemTime::UNIX_EPOCH
            .checked_add(std::time::Duration::from_secs_f64(t))
            .unwrap_or(std::time::UNIX_EPOCH)
    } else {
        std::time::SystemTime::UNIX_EPOCH
            .checked_sub(std::time::Duration::from_secs_f64(-t))
            .unwrap_or(std::time::UNIX_EPOCH)
    }
}

/// `shutil.copytree(src, dst)`: recursive copy of a directory tree.
///
/// `dirs_exist_ok` allows copying into an existing destination.  Symlinks are
/// followed, as `copytree` does by default.
pub fn copytree(src: &str, dst: &str, dirs_exist_ok: bool) -> io::Result<()> {
    if !is_dir(src) {
        return Err(err_notdir(src));
    }
    if !dirs_exist_ok && exists(dst) {
        return Err(io::Error::other(format!("[Errno 17] File exists: '{dst}'")));
    }
    makedirs(dst)?;
    for entry in scandir_sorted(src)? {
        let target = join(dst, &entry.name);
        if entry.is_dir {
            copytree(&entry.path, &target, true)?;
        } else {
            copy2(&entry.path, &target)?;
        }
    }
    Ok(())
}

/// `os.rename`: replaces an existing target on POSIX.
pub fn rename(old: &str, new: &str) -> io::Result<()> {
    fs::rename(old, new)
}

/// `os.chmod`.
pub fn chmod(p: &str, mode: u32) -> io::Result<()> {
    #[cfg(unix)]
    {
        use std::os::unix::fs::PermissionsExt;
        fs::set_permissions(p, fs::Permissions::from_mode(mode))?;
    }
    #[cfg(not(unix))]
    {
        let _ = mode;
    }
    Ok(())
}

/// `os.utime(path, None)`: set both times to now.
pub fn utime_now(p: &str) -> io::Result<()> {
    let now = std::time::SystemTime::now()
        .duration_since(std::time::UNIX_EPOCH)
        .map(|d| d.as_secs_f64())
        .unwrap_or(0.0);
    set_file_times(p, now, now)
}

/// `os.utime(path, (t, t))`.
pub fn utime(p: &str, t: f64) -> io::Result<()> {
    set_file_times(p, t, t)
}

/// Decodes bytes as UTF-8, optionally with Python's `errors='ignore'`.
pub fn decode_utf8(data: &[u8], ignore_errors: bool) -> Result<String, String> {
    if !ignore_errors {
        return String::from_utf8(data.to_vec()).map_err(|e| {
            format!(
                "'utf-8' codec can't decode byte in position {}: invalid start byte",
                e.utf8_error().valid_up_to()
            )
        });
    }
    let mut out = String::with_capacity(data.len());
    let mut rest = data;
    loop {
        match std::str::from_utf8(rest) {
            Ok(s) => {
                out.push_str(s);
                return Ok(out);
            }
            Err(e) => {
                let valid = e.valid_up_to();
                out.push_str(std::str::from_utf8(&rest[..valid]).unwrap_or(""));
                // Python's 'ignore' skips the invalid sequence and retries.
                let skip = e.error_len().unwrap_or(rest.len() - valid).max(1);
                if valid + skip > rest.len() {
                    return Ok(out);
                }
                rest = &rest[valid + skip..];
            }
        }
    }
}

/// Reads a file the way `open(path, "r")` does: UTF-8 with universal newlines.
pub fn read_text(p: &str) -> io::Result<String> {
    let data = fs::read(p)?;
    let s = decode_utf8(&data, false).map_err(io::Error::other)?;
    Ok(universal_newlines(&s))
}

/// Reads a file as text with `errors="ignore"`.
pub fn read_text_ignore(p: &str) -> io::Result<String> {
    let data = fs::read(p)?;
    let s = decode_utf8(&data, true).map_err(io::Error::other)?;
    Ok(universal_newlines(&s))
}

/// Translates `\r\n` and `\r` line endings to `\n` (universal newlines).
pub fn universal_newlines(s: &str) -> String {
    if s.contains('\r') {
        s.replace("\r\n", "\n").replace('\r', "\n")
    } else {
        s.to_string()
    }
}

/// The lines a text-mode file yields, without their terminator.
///
/// File iteration splits only on the (normalised) newline, so unlike
/// `str.splitlines` no other line boundary counts, and a final newline ends the
/// last line rather than starting an empty one.
pub fn file_lines(text: &str) -> Vec<String> {
    if text.is_empty() {
        return Vec::new();
    }
    let mut lines: Vec<String> = text.split('\n').map(String::from).collect();
    if lines.last().is_some_and(|l| l.is_empty()) {
        lines.pop();
    }
    lines
}

/// `readlines()`: the lines of a text-mode file with their terminators kept.
pub fn file_lines_raw(text: &str) -> Vec<String> {
    let lines = file_lines(text);
    if text.is_empty() {
        return Vec::new();
    }
    let mut out = Vec::new();
    for line in lines {
        out.push(format!("{line}\n"));
    }
    // A text that does not end in a newline keeps its last line as-is.
    if !text.ends_with('\n') {
        if let Some(last) = out.last_mut() {
            last.pop();
        }
    }
    out
}

/// Reads raw bytes.
pub fn read_bytes(p: &str) -> io::Result<Vec<u8>> {
    fs::read(p)
}

/// Writes a file in text mode (newline translation is the identity here).
pub fn write_text(p: &str, s: &str) -> io::Result<()> {
    let mut f = fs::File::create(p)?;
    f.write_all(s.as_bytes())
}

/// Writes raw bytes.
pub fn write_bytes(p: &str, data: &[u8]) -> io::Result<()> {
    let mut f = fs::File::create(p)?;
    f.write_all(data)
}

/// `os.path.basename`.
pub fn basename(p: &str) -> String {
    let trimmed = p.trim_end_matches('/');
    if trimmed.is_empty() {
        return String::new();
    }
    match trimmed.rsplit('/').next() {
        Some(s) => s.to_string(),
        None => String::new(),
    }
}

/// `os.path.dirname`.
pub fn dirname(p: &str) -> String {
    match p.rfind('/') {
        Some(0) => "/".to_string(),
        Some(i) => p[..i].to_string(),
        None => String::new(),
    }
}

/// `os.path.splitext` -> `(root, extension)` with the leading dot.
pub fn splitext(p: &str) -> (String, String) {
    let sep_index = p.rfind('/').map(|i| i as i64).unwrap_or(-1);
    let dot_index = p.rfind('.').map(|i| i as i64).unwrap_or(-1);
    if dot_index > sep_index {
        // Skip the basename's leading dots: they are not an extension.
        let mut filename_index = sep_index + 1;
        let bytes = p.as_bytes();
        while filename_index < p.len() as i64 && bytes[filename_index as usize] == b'.' {
            filename_index += 1;
        }
        if filename_index < dot_index {
            return (
                p[..dot_index as usize].to_string(),
                p[dot_index as usize..].to_string(),
            );
        }
    }
    (p.to_string(), String::new())
}

/// `os.path.abspath`.
pub fn abspath(p: &str) -> String {
    let cwd = std::env::current_dir()
        .map(|c| c.to_string_lossy().into_owned())
        .unwrap_or_else(|_| ".".to_string());
    let joined = if p.starts_with('/') {
        p.to_string()
    } else {
        join(&cwd, p)
    };
    normpath(&joined)
}

/// `os.path.normpath` for POSIX paths.
pub fn normpath(p: &str) -> String {
    let absolute = p.starts_with('/');
    let mut parts: Vec<&str> = Vec::new();
    for comp in p.split('/') {
        match comp {
            "" | "." => {}
            ".." => {
                if let Some(last) = parts.last() {
                    if *last != ".." {
                        parts.pop();
                        continue;
                    }
                }
                if !absolute {
                    parts.push("..");
                }
            }
            other => parts.push(other),
        }
    }
    let joined = parts.join("/");
    if absolute {
        format!("/{joined}")
    } else if joined.is_empty() {
        ".".to_string()
    } else {
        joined
    }
}

/// `os.path.relpath(path, start)`.
pub fn relpath(p: &str, start: &str) -> String {
    let target = abspath(p);
    let base = abspath(start);
    let target_parts: Vec<&str> = target.split('/').filter(|c| !c.is_empty()).collect();
    let base_parts: Vec<&str> = base.split('/').filter(|c| !c.is_empty()).collect();
    let mut common = 0;
    while common < target_parts.len()
        && common < base_parts.len()
        && target_parts[common] == base_parts[common]
    {
        common += 1;
    }
    let mut out: Vec<String> = Vec::new();
    for _ in common..base_parts.len() {
        out.push("..".to_string());
    }
    out.extend(target_parts[common..].iter().map(|s| (*s).to_string()));
    if out.is_empty() {
        ".".to_string()
    } else {
        out.join("/")
    }
}

/// `os.path.realpath` / `Path.resolve()` (`strict=False`).
pub fn resolve(p: &str) -> String {
    let abs = abspath(p);
    match PathBuf::from(&abs).canonicalize() {
        Ok(resolved) => resolved.to_string_lossy().into_owned(),
        Err(_) => abs,
    }
}

fn has_wildcards(s: &str) -> bool {
    s.contains('*') || s.contains('?') || s.contains('[')
}

/// `glob.glob`: the `glob` module's matching, where wildcards skip hidden
/// files and literal components must exist.
pub fn glob_glob(pattern: &str) -> Vec<String> {
    // An absolute pattern is absolute from its first component on, so the
    // literal components are checked where the pattern says they are.
    let absolute = pattern.starts_with('/');
    let mut current: Vec<String> = if absolute {
        vec!["/".to_string()]
    } else {
        vec![String::new()]
    };
    let trailing_slash = pattern.ends_with('/');
    for comp in pattern.split('/') {
        if comp.is_empty() {
            continue;
        }
        let mut next: Vec<String> = Vec::new();
        if has_wildcards(comp) {
            for base in &current {
                let dir = if base.is_empty() { ".".to_string() } else { base.clone() };
                if let Ok(entries) = scandir_sorted(&dir) {
                    for e in entries {
                        // The glob module never matches hidden names.
                        if e.name.starts_with('.') {
                            continue;
                        }
                        if glob_match(comp, &e.name) {
                            next.push(join(base, &e.name));
                        }
                    }
                }
            }
        } else {
            for base in &current {
                let joined = join(base, comp);
                if lexists(&joined) {
                    next.push(joined);
                }
            }
        }
        current = next;
    }
    if trailing_slash {
        current = current.into_iter().map(|p| format!("{p}/")).collect();
    }
    current
}

/// Shell-style matching with `*`, `?` and `[...]`, as `fnmatch` does on POSIX.
pub fn glob_match(pattern: &str, name: &str) -> bool {
    let re = fnmatch_regex(pattern);
    crate::py::pyregex::matches(&re, name)
}

/// `fnmatch.filter`: keeps the entries matching the pattern, in order.
pub fn fnmatch_filter(names: &[String], pattern: &str) -> Vec<String> {
    let re = fnmatch_regex(pattern);
    names
        .iter()
        .filter(|n| crate::py::pyregex::matches(&re, n))
        .cloned()
        .collect()
}

/// Builds the anchored regex `fnmatch.translate` produces for a pattern.
fn fnmatch_regex(pattern: &str) -> String {
    let mut re = String::from("(?s:");
    let mut chars = pattern.chars().peekable();
    while let Some(c) = chars.next() {
        match c {
            '*' => re.push_str(".*"),
            '?' => re.push('.'),
            '[' => {
                let mut class = String::new();
                let mut negated = false;
                if matches!(chars.peek(), Some('!') | Some('^')) {
                    negated = true;
                    chars.next();
                }
                // A ']' right after '[' is a literal member.
                let mut first = true;
                if chars.peek() == Some(&']') {
                    class.push_str("\\]");
                    chars.next();
                    first = false;
                }
                let mut closed = false;
                for inner in chars.by_ref() {
                    if inner == ']' && !first {
                        closed = true;
                        break;
                    }
                    first = false;
                    class.push_str(&crate::py::pyregex::escape(&inner.to_string()));
                }
                if !closed {
                    re.push_str("\\[");
                    if negated {
                        re.push('!');
                    }
                    re.push_str(&class);
                } else {
                    re.push('[');
                    if negated {
                        re.push('^');
                    }
                    re.push_str(&class);
                    re.push(']');
                }
            }
            c => re.push_str(&crate::py::pyregex::escape(&c.to_string())),
        }
    }
    re.push_str(")\\Z");
    re
}

/// `pathlib.Path` semantics over a normalised POSIX path string.
#[derive(Debug, Clone, PartialEq, Eq, PartialOrd, Ord, Hash)]
pub struct PyPath {
    value: String,
}

impl PyPath {
    /// Constructs a path the way `pathlib.Path` parses a string (dropping
    /// empty and `.` components).
    pub fn new(s: &str) -> Self {
        let absolute = s.starts_with('/');
        let parts: Vec<&str> = s
            .split('/')
            .filter(|c| !c.is_empty() && *c != ".")
            .collect();
        if parts.is_empty() {
            return PyPath { value: ".".to_string() };
        }
        let value = if absolute {
            format!("/{}", parts.join("/"))
        } else {
            parts.join("/")
        };
        PyPath { value }
    }

    /// The path string, as `str(path)` prints it.
    pub fn as_str(&self) -> &str {
        &self.value
    }

    /// The last component of the path, which `pathlib` leaves empty for `.`
    /// and for a filesystem root.
    pub fn name(&self) -> String {
        if self.value == "." || self.value == "/" {
            return String::new();
        }
        basename(&self.value)
    }

    /// `Path.parent`.
    pub fn parent(&self) -> PyPath {
        PyPath::new(&dirname(&self.value))
    }

    /// `Path.suffix`, including the leading dot.
    pub fn suffix(&self) -> String {
        splitext(&self.name()).1
    }

    /// `Path.stem`: the final component without its suffix.
    pub fn stem(&self) -> String {
        splitext(&self.name()).0
    }

    /// `Path.with_suffix`: replaces the suffix (empty removes it).
    pub fn with_suffix(&self, suffix: &str) -> PyPath {
        let stem = self.stem();
        let parent = dirname(&self.value);
        PyPath::new(&join(&parent, &format!("{stem}{suffix}")))
    }

    /// The `/` operator: appends a component, normalising like `pathlib`.
    pub fn join(&self, other: &str) -> PyPath {
        PyPath::new(&join(&self.value, other))
    }

    /// The components of the path, like `Path.parts`.
    pub fn parts(&self) -> Vec<String> {
        let mut out = Vec::new();
        if self.value.starts_with('/') {
            out.push("/".to_string());
        }
        out.extend(self.value.split('/').filter(|c| !c.is_empty()).map(String::from));
        out
    }

    /// `Path.exists`.
    pub fn exists(&self) -> bool {
        exists(&self.value)
    }

    /// `Path.is_dir`.
    pub fn is_dir(&self) -> bool {
        is_dir(&self.value)
    }

    /// `Path.is_file`.
    pub fn is_file(&self) -> bool {
        is_file(&self.value)
    }

    /// `Path.is_symlink`.
    pub fn is_symlink(&self) -> bool {
        is_link(&self.value)
    }

    /// `Path.stat().st_size`.
    pub fn size(&self) -> io::Result<u64> {
        getsize(&self.value)
    }

    /// `Path.stat().st_mtime`.
    pub fn mtime(&self) -> io::Result<f64> {
        mtime(&self.value)
    }

    /// `Path.resolve()`.
    pub fn resolve(&self) -> PyPath {
        PyPath { value: resolve(&self.value) }
    }

    /// `Path.absolute()`.
    pub fn absolute(&self) -> PyPath {
        PyPath { value: abspath(&self.value) }
    }

    /// `Path.read_text(errors=...)`.
    pub fn read_text(&self, ignore_errors: bool) -> io::Result<String> {
        if ignore_errors {
            read_text_ignore(&self.value)
        } else {
            read_text(&self.value)
        }
    }

    /// `Path.read_bytes`.
    pub fn read_bytes(&self) -> io::Result<Vec<u8>> {
        read_bytes(&self.value)
    }

    /// `Path.write_text`.
    pub fn write_text(&self, s: &str) -> io::Result<()> {
        write_text(&self.value, s)
    }

    /// `Path.mkdir(parents=..., exist_ok=...)`.
    pub fn mkdir(&self, parents: bool, exist_ok: bool) -> io::Result<()> {
        if self.is_dir() {
            if exist_ok {
                return Ok(());
            }
            return Err(io::Error::other(format!("File exists: '{}'", self.value)));
        }
        if self.exists() {
            return Err(io::Error::other(format!("File exists: '{}'", self.value)));
        }
        if parents {
            makedirs(&self.value)
        } else {
            fs::create_dir(&self.value)
        }
    }

    /// `Path.iterdir`, in ascending byte order of names.
    pub fn iterdir(&self) -> io::Result<Vec<PyPath>> {
        Ok(scandir_sorted(&self.value)?
            .into_iter()
            .map(|e| self.join(&e.name))
            .collect())
    }

    /// `Path.glob(pattern)` (no `**` support; no tool uses it).
    pub fn glob(&self, pattern: &str) -> Vec<PyPath> {
        let mut current = vec![self.clone()];
        for comp in pattern.split('/').filter(|c| !c.is_empty()) {
            let mut next = Vec::new();
            for base in &current {
                if !has_wildcards(comp) {
                    let candidate = base.join(comp);
                    if lexists(candidate.as_str()) {
                        next.push(candidate);
                    }
                    continue;
                }
                if let Ok(entries) = scandir_sorted(base.as_str()) {
                    for e in entries {
                        if glob_match(comp, &e.name) {
                            next.push(base.join(&e.name));
                        }
                    }
                }
            }
            current = next;
        }
        current
    }

    /// `Path.rglob(pattern)`: the pattern matches in every directory under
    /// this path, in `pathlib`'s own traversal order.
    pub fn rglob(&self, pattern: &str) -> Vec<PyPath> {
        let mut out = Vec::new();
        for dir in self.rglob_directories() {
            if let Ok(entries) = scandir_sorted(dir.as_str()) {
                for e in entries {
                    if glob_match(pattern, &e.name) {
                        out.push(dir.join(&e.name));
                    }
                }
            }
        }
        out
    }

    /// The directories `rglob` visits: this path first, then every directory
    /// breadth first, which is the order `pathlib`'s own recursive selector
    /// walks in.
    pub fn rglob_directories(&self) -> Vec<PyPath> {
        let mut out = vec![self.clone()];
        let mut queue: VecDeque<PyPath> = VecDeque::new();
        queue.push_back(self.clone());
        while let Some(dir) = queue.pop_front() {
            // `Path.walk` ignores unreadable directories, as `on_error=None` does.
            let Ok(entries) = scandir_sorted(dir.as_str()) else {
                continue;
            };
            for entry in entries {
                if !entry.is_dir {
                    continue;
                }
                let child = dir.join(&entry.name);
                out.push(child.clone());
                queue.push_back(child);
            }
        }
        out
    }

    /// `Path.relative_to(base)`.
    pub fn relative_to(&self, base: &PyPath) -> io::Result<PyPath> {
        let target = self.absolute();
        let start = base.absolute();
        let target_parts = target.parts();
        let start_parts = start.parts();
        if target_parts.len() < start_parts.len()
            || target_parts[..start_parts.len()] != start_parts[..]
        {
            return Err(io::Error::other(format!(
                "'{}' is not in the subpath of '{}'",
                self.value, base.value
            )));
        }
        let rel = target_parts[start_parts.len()..].join("/");
        Ok(PyPath::new(if rel.is_empty() { "." } else { &rel }))
    }
}

impl std::fmt::Display for PyPath {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        f.write_str(&self.value)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn splitext_matches_python() {
        assert_eq!(splitext("a/b.txt"), ("a/b".into(), ".txt".into()));
        assert_eq!(splitext("a/.hidden"), ("a/.hidden".into(), "".into()));
        assert_eq!(splitext("a/x."), ("a/x".into(), ".".into()));
        assert_eq!(splitext("archive.tar.gz"), ("archive.tar".into(), ".gz".into()));
        assert_eq!(splitext(".."), ("..".into(), "".into()));
        assert_eq!(splitext("a.b/c.d"), ("a.b/c".into(), ".d".into()));
    }

    #[test]
    fn normpath_and_abspath() {
        assert_eq!(normpath("a/./b//c"), "a/b/c");
        assert_eq!(normpath("./x"), "x");
        assert_eq!(normpath(".."), "..");
        assert_eq!(normpath("/.."), "/");
    }

    #[test]
    fn pypath_normalisation() {
        assert_eq!(PyPath::new("./addons").as_str(), "addons");
        assert_eq!(PyPath::new("").as_str(), ".");
        assert_eq!(PyPath::new("addons/").as_str(), "addons");
        assert_eq!(PyPath::new("/a//b").as_str(), "/a/b");
        let p = PyPath::new("addons/x.pbo");
        assert_eq!(p.name(), "x.pbo");
        assert_eq!(p.suffix(), ".pbo");
        assert_eq!(p.stem(), "x");
        assert_eq!(p.with_suffix(".pbo.bisign").as_str(), "addons/x.pbo.bisign");
        assert_eq!(PyPath::new(".hidden").suffix(), "");
    }

    #[test]
    fn fnmatch_matching() {
        assert!(glob_match("*.sqf", "fn_test.sqf"));
        assert!(!glob_match("*.sqf", "fn_test.cpp"));
        assert!(glob_match("fn_?*.sqf", "fn_abc.sqf"));
        assert!(!glob_match("s_*_l00.paa", "S_001_002_L00.PAA"));
    }
}
