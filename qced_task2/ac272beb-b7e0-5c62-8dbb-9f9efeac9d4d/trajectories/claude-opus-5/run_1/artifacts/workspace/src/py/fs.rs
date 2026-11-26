//! Filesystem primitives that reproduce the traversal and text-IO semantics the
//! original Python tools relied on.
//!
//! Directory listings are returned in ascending byte order of the entry names,
//! which is the order the reference behaviour of the Python implementation used.

use std::fs;
use std::io;
use std::os::unix::ffi::OsStrExt;
use std::path::{Component, Path, PathBuf};

/// A directory entry, mirroring what `os.scandir` hands out.
pub struct Entry {
    pub name: String,
    pub path: PathBuf,
    is_symlink: bool,
}

impl Entry {
    /// True when the entry resolves to a directory, following symbolic links,
    /// like `os.DirEntry.is_dir()`.
    pub fn is_dir(&self) -> bool {
        self.path.metadata().map(|m| m.is_dir()).unwrap_or(false)
    }

    /// True when the entry resolves to a regular file, following symbolic links.
    pub fn is_file(&self) -> bool {
        self.path.metadata().map(|m| m.is_file()).unwrap_or(false)
    }

    /// True when the entry itself is a symbolic link.
    pub fn is_symlink(&self) -> bool {
        self.is_symlink
    }
}

/// Lists a directory in ascending byte order of the entry names.
pub fn scandir(dir: &Path) -> io::Result<Vec<Entry>> {
    let mut entries: Vec<(Vec<u8>, Entry)> = Vec::new();
    for item in fs::read_dir(dir)? {
        let item = item?;
        let raw = item.file_name();
        let bytes = raw.as_bytes().to_vec();
        let name = raw.to_string_lossy().into_owned();
        let is_symlink = item.file_type().map(|t| t.is_symlink()).unwrap_or(false);
        entries.push((
            bytes,
            Entry {
                name,
                path: dir.join(&raw),
                is_symlink,
            },
        ));
    }
    entries.sort_by(|a, b| a.0.cmp(&b.0));
    Ok(entries.into_iter().map(|(_, e)| e).collect())
}

/// Lists the names in a directory in ascending byte order, like `os.listdir`.
pub fn listdir(dir: &Path) -> io::Result<Vec<String>> {
    Ok(scandir(dir)?.into_iter().map(|e| e.name).collect())
}

/// One `os.walk` triple: the directory, its sub-directory names and its file names.
pub struct WalkItem {
    pub root: PathBuf,
    pub dirs: Vec<String>,
    pub files: Vec<String>,
}

/// Reproduces `os.walk(top)` with the default top-down, non-link-following
/// behaviour, silently ignoring directories that cannot be read.
pub fn walk(top: &Path) -> Vec<WalkItem> {
    let mut out = Vec::new();
    let mut stack = vec![top.to_path_buf()];
    while let Some(dir) = stack.pop() {
        let entries = match scandir(&dir) {
            Ok(e) => e,
            Err(_) => continue,
        };
        let mut dirs = Vec::new();
        let mut files = Vec::new();
        for entry in entries {
            if entry.is_dir() {
                dirs.push(entry.name);
            } else {
                files.push(entry.name);
            }
        }
        // Recurse into real sub-directories only, in listing order.
        let children: Vec<PathBuf> = dirs
            .iter()
            .map(|d| dir.join(d))
            .filter(|p| !p.symlink_metadata().map(|m| m.is_symlink()).unwrap_or(true))
            .collect();
        out.push(WalkItem {
            root: dir,
            dirs,
            files,
        });
        for child in children.into_iter().rev() {
            stack.push(child);
        }
    }
    out
}

/// Every directory `pathlib`'s `**` wildcard visits, in `pathlib`'s own order.
fn iterate_directories(root: &Path) -> Vec<PathBuf> {
    let mut out = vec![root.to_path_buf()];
    for item in walk(root) {
        for name in &item.dirs {
            out.push(item.root.join(name));
        }
    }
    out
}

/// Matches one path component against an `fnmatch`-style pattern.
pub fn fnmatch(name: &str, pattern: &str) -> bool {
    let n: Vec<char> = name.chars().collect();
    let p: Vec<char> = pattern.chars().collect();
    fnmatch_at(&n, 0, &p, 0)
}

fn fnmatch_at(name: &[char], ni: usize, pat: &[char], pi: usize) -> bool {
    if pi == pat.len() {
        return ni == name.len();
    }
    match pat[pi] {
        '*' => (ni..=name.len()).any(|skip| fnmatch_at(name, skip, pat, pi + 1)),
        '?' => ni < name.len() && fnmatch_at(name, ni + 1, pat, pi + 1),
        '[' => {
            if ni >= name.len() {
                return false;
            }
            let mut j = pi + 1;
            let negate = j < pat.len() && (pat[j] == '!' || pat[j] == '^');
            if negate {
                j += 1;
            }
            let start = j;
            let mut matched = false;
            while j < pat.len() && (j == start || pat[j] != ']') {
                if j + 2 < pat.len() && pat[j + 1] == '-' && pat[j + 2] != ']' {
                    if name[ni] >= pat[j] && name[ni] <= pat[j + 2] {
                        matched = true;
                    }
                    j += 3;
                } else {
                    if name[ni] == pat[j] {
                        matched = true;
                    }
                    j += 1;
                }
            }
            if j >= pat.len() {
                // Unterminated class: the '[' is a literal character.
                return name[ni] == '[' && fnmatch_at(name, ni + 1, pat, pi + 1);
            }
            matched != negate && fnmatch_at(name, ni + 1, pat, j + 1)
        }
        c => ni < name.len() && name[ni] == c && fnmatch_at(name, ni + 1, pat, pi + 1),
    }
}

fn has_magic(part: &str) -> bool {
    part.contains('*') || part.contains('?') || part.contains('[')
}

/// Reproduces `pathlib.Path.glob(pattern)`, including its visiting order.
pub fn glob(root: &Path, pattern: &str) -> Vec<PathBuf> {
    let parts: Vec<&str> = pattern.split('/').filter(|p| !p.is_empty()).collect();
    let mut current = vec![root.to_path_buf()];
    for (index, part) in parts.iter().enumerate() {
        let dir_only = index + 1 < parts.len();
        let mut next = Vec::new();
        for base in &current {
            if *part == "**" {
                next.extend(iterate_directories(base));
            } else if has_magic(part) {
                let entries = match scandir(base) {
                    Ok(e) => e,
                    Err(_) => continue,
                };
                for entry in entries {
                    if dir_only && !entry.is_dir() {
                        continue;
                    }
                    if fnmatch(&entry.name, part) {
                        next.push(entry.path);
                    }
                }
            } else {
                let candidate = base.join(part);
                if candidate.symlink_metadata().is_ok() {
                    next.push(candidate);
                }
            }
        }
        current = next;
    }
    current
}

/// Reproduces `pathlib.Path.rglob(pattern)`.
pub fn rglob(root: &Path, pattern: &str) -> Vec<PathBuf> {
    glob(root, &format!("**/{pattern}"))
}

/// Decodes bytes the way Python's UTF-8 text mode does, optionally dropping
/// undecodable bytes (`errors='ignore'`), and applies universal newlines.
pub fn decode_text(data: &[u8], ignore_errors: bool) -> io::Result<String> {
    let text = match std::str::from_utf8(data) {
        Ok(s) => s.to_string(),
        Err(_) if ignore_errors => decode_ignoring_errors(data),
        Err(_) => {
            return Err(io::Error::new(
                io::ErrorKind::InvalidData,
                "invalid utf-8 input",
            ))
        }
    };
    Ok(universal_newlines(&text))
}

/// Drops invalid UTF-8 bytes instead of replacing them, like `errors='ignore'`.
fn decode_ignoring_errors(data: &[u8]) -> String {
    let mut out = String::new();
    let mut rest = data;
    loop {
        match std::str::from_utf8(rest) {
            Ok(s) => {
                out.push_str(s);
                return out;
            }
            Err(err) => {
                let valid = err.valid_up_to();
                out.push_str(std::str::from_utf8(&rest[..valid]).unwrap_or_default());
                let skip = err.error_len().unwrap_or(rest.len() - valid);
                rest = &rest[valid + skip..];
            }
        }
    }
}

/// Translates `\r\n` and lone `\r` into `\n`, as Python's text mode does.
pub fn universal_newlines(text: &str) -> String {
    if !text.contains('\r') {
        return text.to_string();
    }
    let mut out = String::with_capacity(text.len());
    let mut chars = text.chars().peekable();
    while let Some(c) = chars.next() {
        if c == '\r' {
            if chars.peek() == Some(&'\n') {
                chars.next();
            }
            out.push('\n');
        } else {
            out.push(c);
        }
    }
    out
}

/// Reads a file as text, mirroring `open(path).read()`.
pub fn read_text(path: &Path) -> io::Result<String> {
    decode_text(&fs::read(path)?, false)
}

/// Reads a file as text, mirroring `read_text(errors='ignore')`.
pub fn read_text_lossy(path: &Path) -> io::Result<String> {
    decode_text(&fs::read(path)?, true)
}

/// `os.path.basename` on a string path.
pub fn basename(path: &str) -> String {
    match path.rfind('/') {
        Some(i) => path[i + 1..].to_string(),
        None => path.to_string(),
    }
}

/// `os.path.dirname` on a string path.
pub fn dirname(path: &str) -> String {
    match path.rfind('/') {
        Some(0) => "/".to_string(),
        Some(i) => path[..i].to_string(),
        None => String::new(),
    }
}

/// `os.path.join` for two string components.
pub fn join(base: &str, name: &str) -> String {
    if name.starts_with('/') {
        name.to_string()
    } else if base.is_empty() || base.ends_with('/') {
        format!("{base}{name}")
    } else {
        format!("{base}/{name}")
    }
}

/// Parses a path string the way `pathlib.PurePath` does, dropping empty and
/// `.` components so that `Path(".") / "addons"` becomes `addons`.
pub fn py_path(text: &str) -> PathBuf {
    let absolute = text.starts_with('/');
    let parts: Vec<&str> = text
        .split('/')
        .filter(|p| !p.is_empty() && *p != ".")
        .collect();
    if absolute {
        PathBuf::from(format!("/{}", parts.join("/")))
    } else if parts.is_empty() {
        PathBuf::from(".")
    } else {
        PathBuf::from(parts.join("/"))
    }
}

/// Joins like `pathlib`'s `/` operator, which also drops `.` components.
pub fn py_join(base: &Path, child: &str) -> PathBuf {
    if child.starts_with('/') {
        return py_path(child);
    }
    py_path(&format!("{}/{child}", base.to_string_lossy()))
}

/// `pathlib.PurePath.name`: the final component, empty for a bare root.
pub fn path_name(path: &Path) -> String {
    match path.components().next_back() {
        Some(Component::Normal(name)) => name.to_string_lossy().into_owned(),
        _ => String::new(),
    }
}

/// `pathlib.PurePath.suffix`: the final dot-suffix of the name, if any.
pub fn path_suffix(path: &Path) -> String {
    suffix_of(&path_name(path))
}

/// The `pathlib` suffix rule applied to a bare file name.
pub fn suffix_of(name: &str) -> String {
    match name.rfind('.') {
        Some(i) if i > 0 => name[i..].to_string(),
        _ => String::new(),
    }
}

/// `pathlib.PurePath.stem`: the name without its final suffix.
pub fn path_stem(path: &Path) -> String {
    let name = path_name(path);
    match name.rfind('.') {
        Some(i) if i > 0 => name[..i].to_string(),
        _ => name,
    }
}

/// `os.path.splitext`: splits a file name into its root and extension.
pub fn splitext(name: &str) -> (String, String) {
    let leading = name.len() - name.trim_start_matches('.').len();
    match name[leading..].rfind('.') {
        Some(i) => {
            let cut = leading + i;
            (name[..cut].to_string(), name[cut..].to_string())
        }
        None => (name.to_string(), String::new()),
    }
}

/// `pathlib.PurePath.parts` as plain strings.
pub fn path_parts(path: &Path) -> Vec<String> {
    path.components()
        .map(|c| match c {
            Component::RootDir => "/".to_string(),
            other => other.as_os_str().to_string_lossy().into_owned(),
        })
        .collect()
}

/// Renders a path the way Python's `str(Path(...))` would.
pub fn path_str(path: &Path) -> String {
    let s = path.to_string_lossy().into_owned();
    if s.is_empty() {
        ".".to_string()
    } else {
        s
    }
}

/// `pathlib.PurePath.relative_to`, returning `None` when unrelated.
pub fn relative_to(path: &Path, base: &Path) -> Option<PathBuf> {
    let goal = normalised_parts(path);
    let anchor = normalised_parts(base);
    if goal.len() < anchor.len() || goal[..anchor.len()] != anchor[..] {
        return None;
    }
    let rest = &goal[anchor.len()..];
    if rest.is_empty() {
        Some(PathBuf::from("."))
    } else {
        Some(PathBuf::from(rest.join("/")))
    }
}

/// The components `pathlib` keeps for a path, with `.` yielding none.
fn normalised_parts(path: &Path) -> Vec<String> {
    let normalised = py_path(&path.to_string_lossy());
    if normalised == Path::new(".") {
        return Vec::new();
    }
    path_parts(&normalised)
}

/// The user's home directory as `os.path.expanduser("~")` resolves it.
pub fn home_dir() -> String {
    std::env::var("HOME").unwrap_or_default()
}

/// True when the path exists, following symbolic links.
pub fn exists(path: &Path) -> bool {
    path.metadata().is_ok()
}

/// True when the path is an existing directory, following symbolic links.
pub fn is_dir(path: &Path) -> bool {
    path.metadata().map(|m| m.is_dir()).unwrap_or(false)
}

/// True when the path is an existing regular file, following symbolic links.
pub fn is_file(path: &Path) -> bool {
    path.metadata().map(|m| m.is_file()).unwrap_or(false)
}

/// `os.path.abspath`: joins against the working directory and normalises.
pub fn abspath(path: &Path) -> PathBuf {
    let joined = if path.is_absolute() {
        path.to_path_buf()
    } else {
        std::env::current_dir()
            .unwrap_or_else(|_| PathBuf::from("/"))
            .join(path)
    };
    normpath(&joined)
}

/// `os.path.normpath`: collapses `.`, `..` and duplicated separators lexically.
pub fn normpath(path: &Path) -> PathBuf {
    let text = path.to_string_lossy();
    let absolute = text.starts_with('/');
    let mut stack: Vec<&str> = Vec::new();
    for part in text.split('/') {
        match part {
            "" | "." => {}
            ".." => {
                if let Some(last) = stack.last() {
                    if *last != ".." {
                        stack.pop();
                        continue;
                    }
                }
                if !absolute {
                    stack.push("..");
                }
            }
            other => stack.push(other),
        }
    }
    let joined = stack.join("/");
    if absolute {
        PathBuf::from(format!("/{joined}"))
    } else if joined.is_empty() {
        PathBuf::from(".")
    } else {
        PathBuf::from(joined)
    }
}

/// `os.path.relpath(path)` against the working directory.
pub fn relpath_from_cwd(path: &Path) -> PathBuf {
    let cwd = std::env::current_dir().unwrap_or_else(|_| PathBuf::from("/"));
    let target = abspath(path);
    let base: Vec<String> = path_parts(&cwd);
    let goal: Vec<String> = path_parts(&target);
    let common = base
        .iter()
        .zip(goal.iter())
        .take_while(|(a, b)| a == b)
        .count();
    let mut parts: Vec<String> = vec!["..".to_string(); base.len() - common];
    parts.extend(goal[common..].iter().cloned());
    if parts.is_empty() {
        PathBuf::from(".")
    } else {
        PathBuf::from(parts.join("/"))
    }
}
