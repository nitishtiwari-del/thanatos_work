//! A port of Python's `glob.glob(pattern, recursive=True)`, which is what the
//! original passes the `--exclude` patterns to.
//!
//! The crates that implement glob matching differ from Python in ways that
//! matter here: Python's `**` matches files as well as directories, and a
//! pattern that ends in `**` also matches the directory itself.

use std::path::{Path, PathBuf};

/// Expands a glob pattern, returning the paths that exist, in the order
/// Python yields them.
pub fn glob(pattern: &str) -> Vec<String> {
    let mut results: Vec<String> = Vec::new();
    iglob(pattern, false, &mut results);
    // a pattern that starts with `**` yields the empty string first, which
    // Python drops
    if pattern.starts_with("**") {
        results.retain(|r| !r.is_empty());
    }
    results
}

fn has_magic(s: &str) -> bool {
    s.contains('*') || s.contains('?') || s.contains('[')
}

fn is_recursive(pattern: &str) -> bool {
    pattern == "**"
}

fn is_hidden(name: &str) -> bool {
    name.starts_with('.')
}

/// Python's `os.path.split`.
fn split(path: &str) -> (&str, &str) {
    match path.rfind('/') {
        None => ("", path),
        Some(i) => {
            let (head, tail) = (&path[..=i], &path[i + 1..]);
            // a head of only separators keeps them; otherwise they are stripped
            let trimmed = head.trim_end_matches('/');
            if trimmed.is_empty() {
                (head, tail)
            } else {
                (trimmed, tail)
            }
        }
    }
}

/// Python's `os.path.join` for two components.
fn join(head: &str, tail: &str) -> String {
    if head.is_empty() {
        tail.to_string()
    } else if head.ends_with('/') {
        format!("{head}{tail}")
    } else {
        format!("{head}/{tail}")
    }
}

fn iglob(pathname: &str, dironly: bool, out: &mut Vec<String>) {
    let (dirname, basename) = split(pathname);

    if !has_magic(pathname) {
        if !basename.is_empty() {
            if Path::new(pathname).symlink_metadata().is_ok() {
                out.push(pathname.to_string());
            }
        } else if Path::new(dirname).is_dir() {
            // patterns ending with a slash match only directories
            out.push(pathname.to_string());
        }
        return;
    }

    if dirname.is_empty() {
        if is_recursive(basename) {
            glob2("", basename, dironly, out);
        } else {
            glob1("", basename, dironly, out);
        }
        return;
    }

    let dirs: Vec<String> = if dirname != pathname && has_magic(dirname) {
        let mut dirs = Vec::new();
        iglob(dirname, true, &mut dirs);
        dirs
    } else {
        vec![dirname.to_string()]
    };

    for dir in dirs {
        let mut names: Vec<String> = Vec::new();
        if has_magic(basename) {
            if is_recursive(basename) {
                glob2(&dir, basename, dironly, &mut names);
            } else {
                glob1(&dir, basename, dironly, &mut names);
            }
        } else {
            glob0(&dir, basename, &mut names);
        }
        for name in names {
            out.push(join(&dir, &name));
        }
    }
}

/// Lists the entries of a directory, like Python's `_listdir`.
fn listdir(dirname: &str, dironly: bool) -> Vec<String> {
    let dirname = if dirname.is_empty() { "." } else { dirname };
    let Ok(entries) = std::fs::read_dir(dirname) else {
        return Vec::new();
    };
    entries
        .filter_map(|entry| entry.ok())
        .filter(|entry| !dironly || entry.path().is_dir())
        .map(|entry| entry.file_name().to_string_lossy().to_string())
        .collect()
}

/// Matches the entries of a directory against a pattern, like `_glob1`.
fn glob1(dirname: &str, pattern: &str, dironly: bool, out: &mut Vec<String>) {
    let names = listdir(dirname, dironly);
    let pattern_is_hidden = is_hidden(pattern);
    let matcher = glob::Pattern::new(pattern).ok();
    for name in names {
        if !pattern_is_hidden && is_hidden(&name) {
            continue;
        }
        let matched = match &matcher {
            Some(matcher) => matcher.matches(&name),
            // Python's fnmatch treats an unterminated class as a literal
            None => name == pattern,
        };
        if matched {
            out.push(name);
        }
    }
}

/// Checks for a literal name in a directory, like `_glob0`.
fn glob0(dirname: &str, basename: &str, out: &mut Vec<String>) {
    if basename.is_empty() {
        if Path::new(dirname).is_dir() {
            out.push(basename.to_string());
        }
    } else if Path::new(&join(dirname, basename))
        .symlink_metadata()
        .is_ok()
    {
        out.push(basename.to_string());
    }
}

/// Expands `**`, like `_glob2`: the directory itself, then everything below it.
fn glob2(dirname: &str, _pattern: &str, dironly: bool, out: &mut Vec<String>) {
    out.push(String::new());
    rlistdir(dirname, dironly, out);
}

fn rlistdir(dirname: &str, dironly: bool, out: &mut Vec<String>) {
    for name in listdir(dirname, dironly) {
        if is_hidden(&name) {
            continue;
        }
        let path = if dirname.is_empty() {
            name.clone()
        } else {
            join(dirname, &name)
        };
        out.push(name.clone());
        let mut children: Vec<String> = Vec::new();
        rlistdir(&path, dironly, &mut children);
        for child in children {
            out.push(join(&name, &child));
        }
    }
}

/// Normalizes a glob result the way `pathlib.Path` does, so that it can be
/// compared with the paths sqlfmt discovered.
pub fn normalize(path: &str) -> PathBuf {
    Path::new(path).components().collect()
}

#[cfg(test)]
mod tests {
    use super::*;

    fn tree() -> tempfile::TempDir {
        let tmp = tempfile::tempdir().expect("temp dir");
        let root = tmp.path();
        std::fs::create_dir_all(root.join("target/compiled")).expect("dirs");
        std::fs::create_dir_all(root.join(".hidden")).expect("dirs");
        for relpath in [
            "a.sql",
            "b.txt",
            ".dotfile.sql",
            "target/e.sql",
            "target/compiled/f.sql",
            ".hidden/g.sql",
        ] {
            std::fs::write(root.join(relpath), "select 1\n").expect("file");
        }
        tmp
    }

    fn expand(tmp: &tempfile::TempDir, pattern: &str) -> Vec<String> {
        let root = tmp.path().to_string_lossy().to_string();
        let mut matches: Vec<String> = glob(&format!("{root}/{pattern}"))
            .iter()
            .map(|p| {
                normalize(p)
                    .strip_prefix(&root)
                    .expect("match is under the root")
                    .to_string_lossy()
                    .to_string()
            })
            .collect();
        matches.sort();
        matches
    }

    #[test]
    fn matches_files_in_a_directory() {
        let tmp = tree();
        assert_eq!(vec!["a.sql", "b.txt", "target"], expand(&tmp, "*"));
        assert_eq!(vec!["a.sql"], expand(&tmp, "*.sql"));
        assert_eq!(vec!["a.sql"], expand(&tmp, "?.sql"));
    }

    #[test]
    fn matches_hidden_files_only_when_asked() {
        let tmp = tree();
        assert_eq!(vec![".dotfile.sql", ".hidden"], expand(&tmp, ".*"));
    }

    #[test]
    fn expands_the_recursive_wildcard_to_files_and_directories() {
        let tmp = tree();
        assert_eq!(
            vec![
                "target",
                "target/compiled",
                "target/compiled/f.sql",
                "target/e.sql"
            ],
            expand(&tmp, "target/**")
        );
        assert_eq!(
            vec!["target/compiled", "target/compiled/f.sql", "target/e.sql"],
            expand(&tmp, "target/**/*")
        );
    }

    #[test]
    fn matches_nothing_when_the_pattern_does_not_exist() {
        let tmp = tree();
        assert!(expand(&tmp, "nope/*").is_empty());
        assert!(expand(&tmp, "nope.sql").is_empty());
    }
}
