//! Helpers that reproduce the behaviour of the Python string and path
//! operations that sqlfmt's output depends on.

/// True for the characters Python's `str.isspace()` accepts: the ones Rust
/// calls whitespace, plus the four ASCII separator controls.
pub fn is_python_space(c: char) -> bool {
    c.is_whitespace() || ('\u{1c}'..='\u{1f}').contains(&c)
}

/// Python's `str.strip()`.
pub fn py_strip(s: &str) -> &str {
    s.trim_matches(is_python_space)
}

/// Python's `str.rstrip()`.
pub fn py_strip_end(s: &str) -> &str {
    s.trim_end_matches(is_python_space)
}

/// Python's `str.split()`, which splits on runs of whitespace and discards
/// the empty strings at either end.
pub fn py_split_whitespace(s: &str) -> impl Iterator<Item = &str> {
    s.split(is_python_space).filter(|part| !part.is_empty())
}

/// True if `c` is a line boundary for Python's `str.splitlines`.
fn is_line_boundary(c: char) -> bool {
    matches!(
        c,
        '\n' | '\r'
            | '\u{0b}'
            | '\u{0c}'
            | '\u{1c}'
            | '\u{1d}'
            | '\u{1e}'
            | '\u{85}'
            | '\u{2028}'
            | '\u{2029}'
    )
}

/// Splits `s` at line boundaries, like Python's `str.splitlines(keepends=True)`.
pub fn splitlines_keepends(s: &str) -> Vec<&str> {
    let mut lines = Vec::new();
    let mut start = 0;
    let mut chars = s.char_indices().peekable();
    while let Some((i, c)) = chars.next() {
        if is_line_boundary(c) {
            let mut end = i + c.len_utf8();
            if c == '\r' {
                if let Some((j, '\n')) = chars.peek().copied() {
                    end = j + 1;
                    chars.next();
                }
            }
            lines.push(&s[start..end]);
            start = end;
        }
    }
    if start < s.len() {
        lines.push(&s[start..]);
    }
    lines
}

/// Splits `s` at line boundaries, like Python's `str.splitlines()`.
pub fn splitlines(s: &str) -> Vec<&str> {
    splitlines_keepends(s)
        .into_iter()
        .map(|line| line.trim_end_matches(is_line_boundary))
        .collect()
}

/// The number of characters before the byte offset `pos`; the positions the
/// original reports in error messages are character offsets.
pub fn char_pos(s: &str, pos: usize) -> usize {
    s[..pos].chars().count()
}

/// The first `n` characters of `s`, like Python's `s[:n]`.
pub fn char_prefix(s: &str, n: usize) -> &str {
    match s.char_indices().nth(n) {
        Some((i, _)) => &s[..i],
        None => s,
    }
}

/// Python's `repr()` of a bytes object.
pub fn bytes_repr(bytes: &[u8]) -> String {
    let quote = if bytes.contains(&b'\'') && !bytes.contains(&b'"') {
        '"'
    } else {
        '\''
    };
    let mut out = String::with_capacity(bytes.len() + 3);
    out.push('b');
    out.push(quote);
    for &b in bytes {
        match b {
            b'\t' => out.push_str("\\t"),
            b'\n' => out.push_str("\\n"),
            b'\r' => out.push_str("\\r"),
            b'\\' => out.push_str("\\\\"),
            b if b == quote as u8 => {
                out.push('\\');
                out.push(quote);
            }
            0x20..=0x7e => out.push(b as char),
            b => out.push_str(&format!("\\x{b:02x}")),
        }
    }
    out.push(quote);
    out
}

/// Translates newlines the way Python's universal newlines mode does when it
/// reads a text file or stdin.
pub fn translate_newlines(s: &str) -> String {
    if !s.contains('\r') {
        return s.to_string();
    }
    let mut out = String::with_capacity(s.len());
    let mut chars = s.chars().peekable();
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

/// Converts the stop index of a Python slice, which may be negative or out of
/// range, to an index into a sequence of `len` elements.
pub fn slice_index(len: usize, stop: i64) -> usize {
    if stop < 0 {
        len.saturating_sub(stop.unsigned_abs() as usize)
    } else {
        (stop as usize).min(len)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn splits_lines_like_python() {
        assert_eq!(
            vec!["a\n", "b\r\n", "c\r", "d"],
            splitlines_keepends("a\nb\r\nc\rd")
        );
        assert_eq!(vec!["a", "b", "c", "d"], splitlines("a\nb\r\nc\rd"));
        assert_eq!(vec!["\n"], splitlines_keepends("\n"));
        assert!(splitlines_keepends("").is_empty());
        // python also splits on these
        assert_eq!(
            vec!["a\u{0b}", "b\u{85}", "c"],
            splitlines_keepends("a\u{0b}b\u{85}c")
        );
    }

    #[test]
    fn counts_characters_not_bytes() {
        assert_eq!(2, char_pos("a‽b", 4));
        assert_eq!("a‽", char_prefix("a‽b", 2));
        assert_eq!("a‽b", char_prefix("a‽b", 25));
    }

    #[test]
    fn reprs_bytes_like_python() {
        assert_eq!("b'select 1'", bytes_repr(b"select 1"));
        assert_eq!("b'\\n\\t\\\\'", bytes_repr(b"\n\t\\"));
        assert_eq!("b'select \\xc3 1'", bytes_repr(b"select \xc3 1"));
        assert_eq!("b\"it's\"", bytes_repr(b"it's"));
    }

    #[test]
    fn translates_newlines_like_universal_newlines_mode() {
        assert_eq!("a\nb\nc\n", translate_newlines("a\r\nb\rc\n"));
        assert_eq!("a\nb\n", translate_newlines("a\nb\n"));
    }

    #[test]
    fn converts_python_slice_indices() {
        assert_eq!(3, slice_index(10, 3));
        assert_eq!(10, slice_index(10, 25));
        assert_eq!(7, slice_index(10, -3));
        assert_eq!(0, slice_index(10, -25));
    }
}
