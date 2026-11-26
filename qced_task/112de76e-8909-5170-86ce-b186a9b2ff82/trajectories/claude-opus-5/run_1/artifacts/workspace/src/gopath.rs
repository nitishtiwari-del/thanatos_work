/*
Copyright 2017 Google Inc. All rights reserved.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

//! Path manipulation compatible with Go's `path/filepath` package, whose exact
//! behaviour is observable in error messages and in the paths written by the
//! `-m` option.

/// The shortest path name equivalent to `path` by purely lexical processing,
/// like Go's `filepath.Clean`.
pub fn clean(path: &str) -> String {
    if path.is_empty() {
        return ".".to_string();
    }
    let bytes = path.as_bytes();
    let rooted = bytes[0] == b'/';
    let n = bytes.len();

    let mut out: Vec<u8> = Vec::with_capacity(n);
    let mut r = 0;
    let mut dotdot = 0;
    if rooted {
        out.push(b'/');
        r = 1;
        dotdot = 1;
    }

    while r < n {
        if bytes[r] == b'/' {
            // Empty path element.
            r += 1;
        } else if bytes[r] == b'.' && (r + 1 == n || bytes[r + 1] == b'/') {
            // `.` element.
            r += 1;
        } else if bytes[r] == b'.' && bytes[r + 1] == b'.' && (r + 2 == n || bytes[r + 2] == b'/') {
            // `..` element: remove to the last separator.
            r += 2;
            if out.len() > dotdot {
                // Can backtrack.
                out.pop();
                while out.len() > dotdot && *out.last().expect("non-empty output") != b'/' {
                    out.pop();
                }
                if out.len() > dotdot {
                    out.pop();
                }
            } else if !rooted {
                // Cannot backtrack, but not rooted, so append a `..` element.
                if !out.is_empty() {
                    out.push(b'/');
                }
                out.extend_from_slice(b"..");
                dotdot = out.len();
            }
        } else {
            // Real path element.  Add a slash if needed.
            if (rooted && out.len() != 1) || (!rooted && !out.is_empty()) {
                out.push(b'/');
            }
            // Copy the element.
            while r < n && bytes[r] != b'/' {
                out.push(bytes[r]);
                r += 1;
            }
        }
    }

    if out.is_empty() {
        return ".".to_string();
    }
    String::from_utf8(out).expect("path elements are copied verbatim")
}

/// Joins any number of path elements into a single path, like Go's
/// `filepath.Join`.
pub fn join(elements: &[&str]) -> String {
    for (i, e) in elements.iter().enumerate() {
        if !e.is_empty() {
            return clean(&elements[i..].join("/"));
        }
    }
    String::new()
}

/// Splits a path immediately following the final separator, like Go's
/// `filepath.Split`.  The directory part contains the trailing separator.
pub fn split(path: &str) -> (&str, &str) {
    match path.rfind('/') {
        Some(i) => (&path[..i + 1], &path[i + 1..]),
        None => ("", path),
    }
}

/// All but the last element of a path, like Go's `filepath.Dir`.
pub fn dir(path: &str) -> String {
    let (dir, _) = split(path);
    clean(dir)
}

/// Whether the path is absolute.
pub fn is_abs(path: &str) -> bool {
    path.starts_with('/')
}

/// The path relative to the root directory, i.e. Go's
/// `filepath.Rel("/", path)` for an absolute path.
pub fn rel_from_root(path: &str) -> String {
    let cleaned = clean(path);
    match cleaned.strip_prefix('/') {
        Some("") => ".".to_string(),
        Some(rest) => rest.to_string(),
        None => cleaned,
    }
}

/// Splits a list of paths joined by the OS-specific separator, like Go's
/// `filepath.SplitList`.
pub fn split_list(list: &str) -> Vec<&str> {
    if list.is_empty() {
        return Vec::new();
    }
    list.split(':').collect()
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn clean_matches_go() {
        for (path, want) in [
            ("", "."),
            (".", "."),
            ("testdata", "testdata"),
            ("testdata/", "testdata"),
            ("testdata/.", "testdata"),
            ("testdata/..", "."),
            ("a/b/../c", "a/c"),
            ("../a", "../a"),
            ("/../a", "/a"),
            ("a//b", "a/b"),
            ("/", "/"),
            ("./../a/b/../c/", "../a/c"),
        ] {
            assert_eq!(clean(path), want, "cleaning {:?}", path);
        }
    }

    #[test]
    fn join_matches_go() {
        assert_eq!(join(&["testdata/", "."]), "testdata");
        assert_eq!(join(&["", "foo"]), "foo");
        assert_eq!(join(&["a", "b", "c"]), "a/b/c");
        assert_eq!(join(&["a/", "/b"]), "a/b");
        assert_eq!(join(&["", ""]), "");
    }

    #[test]
    fn split_matches_go() {
        assert_eq!(split("a/b/c"), ("a/b/", "c"));
        assert_eq!(split("c"), ("", "c"));
        assert_eq!(split("/c"), ("/", "c"));
    }
}
