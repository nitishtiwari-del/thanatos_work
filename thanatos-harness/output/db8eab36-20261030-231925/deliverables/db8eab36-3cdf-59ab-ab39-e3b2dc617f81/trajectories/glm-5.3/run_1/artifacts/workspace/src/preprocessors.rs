//! Preprocessors work on the source text before it is broken down into its
//! individual parts: cleaning up characters and extracting raw HTML.

use crate::core::{Markdown, MarkdownError, PreKind};
use crate::registry::Registry;
use crate::util::StashedHtml;
use fancy_regex::Regex;
use std::sync::OnceLock;

/// Build the default set of preprocessors used by Markdown.
pub fn build_preprocessors() -> Registry<PreKind> {
    let mut preprocessors: Registry<PreKind> = Registry::new();
    preprocessors.register(PreKind::NormalizeWhitespace, "normalize_whitespace", 30.0);
    preprocessors.register(PreKind::HtmlBlock, "html_block", 20.0);
    preprocessors
}

/// Run a preprocessor over the lines of the document.
pub fn run(md: &mut Markdown, kind: PreKind, lines: Vec<String>) -> Result<Vec<String>, MarkdownError> {
    match kind {
        PreKind::NormalizeWhitespace => Ok(normalize_whitespace(md, lines)),
        PreKind::HtmlBlock => Ok(html_block(md, lines)),
        PreKind::Meta => Ok(crate::extensions::meta::run(md, lines)),
        PreKind::FencedCode => crate::extensions::fenced_code::run(md, lines),
    }
}

/// `NormalizeWhitespace`: normalize whitespace for consistent parsing.
fn normalize_whitespace(md: &mut Markdown, lines: Vec<String>) -> Vec<String> {
    let mut source = lines.join("\n");
    let stx = crate::util::STX;
    let etx = crate::util::ETX;
    source = source.replace(stx, "").replace(etx, "");
    source = source.replace("\r\n", "\n").replace('\r', "\n") + "\n\n";
    source = crate::pytext::expandtabs(&source, md.tab_length);
    // Lines containing only spaces are treated as blank.
    source = crate::pytext::py_compile_m(r"(?<=\n) +\n")
        .replace_all(&source, "\n")
        .to_string();
    source.split('\n').map(|s| s.to_string()).collect()
}

/// `HtmlBlockPreprocessor`: remove html blocks from the text and store them for
/// later retrieval.
fn html_block(md: &mut Markdown, lines: Vec<String>) -> Vec<String> {
    let source = lines.join("\n");
    let mut parser = crate::htmlparser::HtmlExtractor::new(md);
    parser.feed(&source);
    parser.close();
    let joined = parser.cleandoc.join("");
    joined.split('\n').map(|s| s.to_string()).collect()
}

/// The `attr_list` extension's `get_attrs_and_remainder`.
pub fn get_attrs_and_remainder(attrs_string: &str) -> (Vec<(String, String)>, String) {
    let re_double = re_double_quote();
    let re_single = re_single_quote();
    let re_key_value = re_key_value();
    let re_word = re_word();
    let mut attrs: Vec<(String, String)> = Vec::new();
    let mut pos = 0usize;
    let chars: Vec<char> = attrs_string.chars().collect();
    while pos < chars.len() {
        let text: String = chars[pos..].iter().collect();
        let byte_pos = crate::pytext::byte_index(attrs_string, pos);
        let text = &attrs_string[byte_pos..];
        // A space between attributes is skipped.
        if text.starts_with(' ') {
            pos += 1;
            continue;
        }
        let matched = re_double
            .captures_from_pos(attrs_string, byte_pos)
            .ok()
            .flatten()
            .map(|m| (0usize, m))
            .or_else(|| {
                re_single
                    .captures_from_pos(attrs_string, byte_pos)
                    .ok()
                    .flatten()
                    .map(|m| (1usize, m))
            })
            .or_else(|| {
                re_key_value
                    .captures_from_pos(attrs_string, byte_pos)
                    .ok()
                    .flatten()
                    .map(|m| (2usize, m))
            })
            .or_else(|| {
                re_word
                    .captures_from_pos(attrs_string, byte_pos)
                    .ok()
                    .flatten()
                    .map(|m| (3usize, m))
            });
        let Some((which, m)) = matched else {
            break;
        };
        let matched_text = m.get(0).map(|g| g.as_str()).unwrap_or_default().to_string();
        let (key, value) = match which {
            0 | 1 => {
                // Quoted value: `name="value"`.
                let text = &matched_text;
                let (k, v) = text.split_once('=').unwrap_or((text, ""));
                let v = v.trim_matches(if which == 0 { '"' } else { '\'' });
                (k.to_string(), v.to_string())
            }
            2 => {
                let (k, v) = matched_text.split_once('=').unwrap_or((matched_text.as_str(), ""));
                (k.to_string(), v.to_string())
            }
            _ => {
                // A word: `.` is a class, `#` an id, otherwise a boolean.
                if let Some(name) = matched_text.strip_prefix('.') {
                    (".".to_string(), name.to_string())
                } else if let Some(name) = matched_text.strip_prefix('#') {
                    ("id".to_string(), name.to_string())
                } else {
                    (matched_text.clone(), matched_text.clone())
                }
            }
        };
        attrs.push((key, value));
        pos += crate::pytext::py_len(&matched_text);
    }
    // The remainder is everything which could not be parsed; only the part
    // starting at a `}` is kept, to preserve the historic behaviour of
    // discarding unparsable text before the brace.
    let remainder_start = pos;
    let remainder = crate::pytext::py_slice_from(attrs_string, remainder_start);
    let remainder = match remainder.find('}') {
        Some(index) => remainder[index..].to_string(),
        None => String::new(),
    };
    (attrs, remainder)
}

fn re_double_quote() -> &'static Regex {
    static RE: OnceLock<Regex> = OnceLock::new();
    RE.get_or_init(|| crate::pytext::py_compile(r#"[^ =}]+=".*?""#))
}

fn re_single_quote() -> &'static Regex {
    static RE: OnceLock<Regex> = OnceLock::new();
    RE.get_or_init(|| crate::pytext::py_compile(r"[^ =}]+='.*?'"))
}

fn re_key_value() -> &'static Regex {
    static RE: OnceLock<Regex> = OnceLock::new();
    RE.get_or_init(|| crate::pytext::py_compile(r"[^ =}]+=[^ =}]+"))
}

fn re_word() -> &'static Regex {
    static RE: OnceLock<Regex> = OnceLock::new();
    RE.get_or_init(|| crate::pytext::py_compile(r"[^ =}]+"))
}

/// `sanitize_name`: sanitize a name as an XML name, minus the `:`.
pub fn sanitize_name(name: &str) -> String {
    name_re().replace_all(name, "_").to_string()
}

fn name_re() -> &'static Regex {
    static RE: OnceLock<Regex> = OnceLock::new();
    RE.get_or_init(|| {
        // The ranges which Python's pattern allows. The range covering the
        // surrogates is split: Rust cannot represent them, and no valid
        // character can be a surrogate anyway.
        crate::pytext::py_compile(
            r"[^A-Z_a-z\u{c0}-\u{d6}\u{d8}-\u{f6}\u{f8}-\u{2ff}\u{370}-\u{37d}\u{37f}-\u{1fff}\u{200c}-\u{200d}\u{2070}-\u{218f}\u{2c00}-\u{2fef}\u{3001}-\u{d7ff}\u{f900}-\u{fdcf}\u{fdf0}-\u{fffd}:\-\.0-9\u{b7}\u{300}-\u{36f}\u{203f}-\u{2040}]+",
        )
    })
}
