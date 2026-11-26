//! Python-compatible text and regex helpers.
//!
//! Python's `re` dialect and string methods differ from Rust's in a number of
//! ways that matter for byte-exact compatibility with the original
//! implementation, so the pieces that are needed live here.

use fancy_regex::Regex;

/// Compile a Python-flavoured regular expression, translating the few
/// constructs that `fancy-regex` handles differently.
pub fn py_compile(pattern: &str) -> Regex {
    let translated = translate(pattern);
    Regex::new(&translated).unwrap_or_else(|e| panic!("bad regex {pattern:?}: {e}"))
}

/// Compile a pattern with `re.MULTILINE` semantics (`^` and `$` match at
/// line boundaries).
pub fn py_compile_m(pattern: &str) -> Regex {
    py_compile(&format!("(?m){pattern}"))
}

/// Compile a pattern with `re.DOTALL` semantics (`.` matches newlines).
pub fn py_compile_s(pattern: &str) -> Regex {
    py_compile(&format!("(?s){pattern}"))
}

/// Compile a pattern with `re.DOTALL | re.MULTILINE` semantics.
pub fn py_compile_ms(pattern: &str) -> Regex {
    py_compile(&format!("(?ms){pattern}"))
}

/// Translate a Python regular expression into one `fancy-regex` accepts.
///
/// Python and `fancy-regex` agree on almost everything used by this crate.
/// The one construct that needs rewriting is `(?<!^)` (and its positive
/// counterpart `(?<=^)`), which asserts on the absolute start of the string
/// rather than on a character: Python only matches the zero-width `^` at
/// position 0, so `(?<!^)` is equivalent to "there is a character before this
/// position" and `(?<=^)` to "this is the start of the string".
fn translate(pattern: &str) -> String {
    if !pattern.contains("(?<") && !pattern.contains("(?P=") {
        return pattern.to_string();
    }
    let mut out = String::with_capacity(pattern.len());
    let bytes: Vec<char> = pattern.chars().collect();
    let mut i = 0;
    while i < bytes.len() {
        let rest: String = bytes[i..].iter().collect();
        if rest.starts_with("(?<!^)") {
            // Not at the very start of the string: some character precedes.
            out.push_str("(?<![\\s\\S])");
            i += 6;
        } else if rest.starts_with("(?<=^)") {
            out.push_str("\\A");
            i += 6;
        } else {
            out.push(bytes[i]);
            i += 1;
        }
    }
    out
}

/// Python `str.split` with a separator: `sep` is matched literally.
pub fn py_split(text: &str, sep: &str) -> Vec<String> {
    text.split(sep).map(|s| s.to_string()).collect()
}

/// Python `str.rsplit` with a separator, limited to `n` splits. The pieces are
/// returned in their original order, exactly as Python returns them.
pub fn py_rsplitn(text: &str, sep: &str, n: usize) -> Vec<String> {
    let mut parts: Vec<String> = text.rsplitn(n + 1, sep).map(|s| s.to_string()).collect();
    parts.reverse();
    parts
}

/// Python `str.startswith`.
pub fn starts_with(text: &str, prefix: &str) -> bool {
    text.starts_with(prefix)
}

/// Python `str.lstrip` with an explicit character set.
pub fn lstrip(text: &str, chars: &str) -> String {
    text.trim_start_matches(|c| chars.contains(c)).to_string()
}

/// Python `str.rstrip` with an explicit character set.
pub fn rstrip(text: &str, chars: &str) -> String {
    text.trim_end_matches(|c| chars.contains(c)).to_string()
}

/// Python `str.strip` with an explicit character set.
pub fn strip(text: &str, chars: &str) -> String {
    text.trim_matches(|c| chars.contains(c)).to_string()
}

/// Python `str.strip()` with the default whitespace set.
pub fn strip_ws(text: &str) -> String {
    // Python's default strip set is the Unicode whitespace characters, which
    // for this crate's purposes is the set matched by Rust's `char::is_whitespace`
    // plus the characters Python treats as whitespace that Rust does not.
    text.trim_matches(is_py_whitespace).to_string()
}

/// Python `str.isspace()`: the characters Python considers whitespace.
pub fn is_py_whitespace(c: char) -> bool {
    matches!(
        c,
        '\t' | '\n'
            | '\x0b'
            | '\x0c'
            | '\r'
            | '\x1c'
            | '\x1d'
            | '\x1e'
            | '\x1f'
            | ' '
            | '\u{85}'
            | '\u{a0}'
            | '\u{1680}'
            | '\u{2000}'..='\u{200a}'
            | '\u{2028}'
            | '\u{2029}'
            | '\u{202f}'
            | '\u{205f}'
            | '\u{3000}'
    )
}

/// Python `str.capitalize`: the first character is upper-cased (which may
/// expand to more than one character) and the rest are lower-cased.
pub fn capitalize(text: &str) -> String {
    let mut out = String::with_capacity(text.len());
    for (i, c) in text.chars().enumerate() {
        if i == 0 {
            out.extend(c.to_uppercase());
        } else {
            out.extend(c.to_lowercase());
        }
    }
    out
}

/// The character index of a byte offset, as Python counts positions.
///
/// Python strings are sequences of code points, while regular expressions in
/// Rust report byte offsets; every offset which the original code uses as an
/// index has to be converted.
pub fn char_index(text: &str, byte_index: usize) -> usize {
    if text.is_ascii() {
        byte_index
    } else {
        text[..byte_index].chars().count()
    }
}

/// The byte offset of a character index.
pub fn byte_index(text: &str, char_index: usize) -> usize {
    if text.is_ascii() {
        char_index
    } else {
        match text.char_indices().nth(char_index) {
            Some((index, _)) => index,
            None => text.len(),
        }
    }
}

/// Python `text[start:end]`, indexing by characters.
pub fn py_slice(text: &str, start: usize, end: usize) -> String {
    let len = text.chars().count();
    let start = start.min(len);
    let end = end.min(len);
    if start >= end {
        return String::new();
    }
    if text.is_ascii() {
        return text[start..end].to_string();
    }
    let start_byte = byte_index(text, start);
    let end_byte = byte_index(text, end);
    text[start_byte..end_byte].to_string()
}

/// Python `text[start:]`, indexing by characters.
pub fn py_slice_from(text: &str, start: usize) -> String {
    let len = text.chars().count();
    py_slice(text, start, len)
}

/// The character at a Python index, if it is within the string.
pub fn py_char(text: &str, index: usize) -> Option<char> {
    text.chars().nth(index)
}

/// The number of characters in a string.
pub fn py_len(text: &str) -> usize {
    if text.is_ascii() {
        text.len()
    } else {
        text.chars().count()
    }
}

/// Python `str.startswith` with a list of prefixes.
pub fn startswith_any(text: &str, prefixes: &[&str]) -> bool {
    prefixes.iter().any(|p| text.starts_with(p))
}

/// Python `str.rstrip()`: strip trailing whitespace.
pub fn rstrip_ws(text: &str) -> String {
    text.trim_end_matches(is_py_whitespace).to_string()
}

/// Python `str.lstrip()`: strip leading whitespace.
pub fn lstrip_ws(text: &str) -> String {
    text.trim_start_matches(is_py_whitespace).to_string()
}

/// Python `str.expandtabs(tabsize)`.
pub fn expandtabs(text: &str, tabsize: usize) -> String {
    if !text.contains('\t') {
        return text.to_string();
    }
    let mut out = String::with_capacity(text.len());
    let mut column = 0usize;
    for c in text.chars() {
        if c == '\t' {
            if tabsize > 0 {
                let spaces = tabsize - column % tabsize;
                for _ in 0..spaces {
                    out.push(' ');
                }
                column += spaces;
            }
        } else {
            out.push(c);
            if c == '\n' || c == '\r' {
                column = 0;
            } else {
                column += 1;
            }
        }
    }
    out
}
