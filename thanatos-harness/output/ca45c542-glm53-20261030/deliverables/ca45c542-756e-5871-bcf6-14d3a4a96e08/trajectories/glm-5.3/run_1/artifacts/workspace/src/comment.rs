//! A Comment wraps a token (of type COMMENT) and knows how to render itself.

use std::sync::LazyLock;

use fancy_regex::Regex;

use crate::node::{NodeId, NodeTable};
use crate::tokens::{Token, TokenType};

/// Matches a comment's marker, and the whitespace that follows it.
static COMMENT_MARKER: LazyLock<Regex> =
    LazyLock::new(|| Regex::new(r"(--|#|//|/\*|\{#-?)([^\S\n]*)").unwrap());

/// A comment that contains a jinja tag is never split across lines.
static JINJA_SPLIT: LazyLock<Regex> =
    LazyLock::new(|| Regex::new(r".*({{.*?}}|{%.*?%}).*").unwrap());

#[derive(Debug, Clone)]
pub struct Comment {
    pub token: Token,
    pub is_standalone: bool,
    pub previous_node: Option<NodeId>,
}

impl Comment {
    pub fn new(token: Token, is_standalone: bool, previous_node: Option<NodeId>) -> Self {
        Self {
            token,
            is_standalone,
            previous_node,
        }
    }

    /// The contents of the comment token, without preceding whitespace, with
    /// a single space between the marker and the comment text.
    pub fn rendered(&self, table: &NodeTable) -> String {
        if self.is_multiline() || self.formatting_disabled(table) || self.is_databricks_query_hint()
        {
            self.token.token.clone()
        } else {
            let (marker, comment_text) = self.comment_parts().expect("comment marker");
            if !comment_text.is_empty() {
                format!("{marker} {comment_text}")
            } else {
                marker
            }
        }
    }

    /// The length of the rendered comment.
    pub fn len(&self, table: &NodeTable) -> usize {
        self.rendered(table).chars().count()
    }

    /// For a comment, returns a tuple of the comment's marker (rewritten to
    /// the standard `--` where needed) and its contents (without leading
    /// whitespace).
    fn comment_parts(&self) -> Option<(String, String)> {
        // the original program matches the marker at the start of the comment
        let captures = COMMENT_MARKER
            .captures_input(fancy_regex::RegexInput::new(self.token.token.as_str()).anchored(true))
            .ok()??;
        let marker_end = captures.get(1)?.end();
        let text_offset = captures.get(2)?.end();
        let marker = self._rewrite_marker(&self.token.token[..marker_end]);
        let comment_text = self.token.token[text_offset..].to_owned();
        Some((marker, comment_text))
    }

    /// Rewrites the comment marker `//` to the standard `--`.
    fn _rewrite_marker(&self, marker: &str) -> String {
        if marker == "//" {
            "--".to_owned()
        } else {
            marker.to_owned()
        }
    }

    pub fn is_multiline(&self) -> bool {
        self.token.token.contains('\n')
    }

    pub fn is_c_style(&self) -> bool {
        self.token.token.starts_with("/*")
    }

    pub fn is_databricks_query_hint(&self) -> bool {
        self.token.token.starts_with("/*+")
    }

    pub fn is_inline(&self) -> bool {
        !self.is_standalone && !self.is_multiline() && !self.is_c_style()
    }

    /// The body of the comment, without the marker or surrounding whitespace.
    pub fn body(&self, _table: &NodeTable) -> String {
        if self.is_multiline() {
            self.token.token.trim().to_owned()
        } else {
            self.comment_parts()
                .expect("comment marker")
                .1
                .trim()
                .to_owned()
        }
    }

    /// Comment formatting is only disabled if there is an explicit FMT_OFF
    /// token (not if node formatting is disabled due to DATA nodes).
    pub fn formatting_disabled(&self, table: &NodeTable) -> bool {
        match self.previous_node {
            None => false,
            Some(prev) => table
                .get(prev)
                .formatting_disabled
                .contains(&TokenType::FmtOff),
        }
    }

    /// Comments should preserve their original (token) indentation if they
    /// have formatting disabled, or if they are in a run of DATA tokens.
    pub fn should_preserve_indentation(&self, table: &NodeTable) -> bool {
        if self.formatting_disabled(table) {
            return true;
        }
        match self.previous_node {
            Some(prev) if table.is_newline(prev) => match table.get(prev).previous_node {
                Some(prevprev) => table.get(prevprev).token.token_type == TokenType::Data,
                None => false,
            },
            _ => false,
        }
    }

    /// Renders a comment as an inline comment, assuming it'll fit.
    pub fn render_inline(&self, table: &NodeTable) -> String {
        let prefix = if self.formatting_disabled(table) {
            self.token.prefix.clone()
        } else {
            "  ".to_owned()
        };
        format!("{prefix}{}", self.rendered(table))
    }

    /// Renders a comment as a standalone comment (on its own line).
    pub fn render_standalone(&self, table: &NodeTable, max_length: usize, prefix: &str) -> String {
        let mut prefix = prefix.to_owned();
        if self.should_preserve_indentation(table) {
            prefix = self.token.prefix.clone();
        }

        let rendered = if self.formatting_disabled(table)
            || self.is_multiline()
            || self.len(table) + prefix.chars().count() <= max_length
        {
            format!("{prefix}{}", self.rendered(table))
        } else {
            // split long standalone comments onto multiple lines
            match self.comment_parts() {
                Some((marker, comment_text)) if marker == "--" || marker == "#" => {
                    let available_length = max_length
                        .saturating_sub(prefix.chars().count() + marker.chars().count() + 2);
                    let lines = Comment::split_before(&comment_text, available_length);
                    lines
                        .iter()
                        .map(|txt| format!("{prefix}{marker} {}\n", txt.trim()))
                        .collect::<String>()
                }
                _ => {
                    // block-style or jinja comment. Don't wrap long lines for now
                    format!("{prefix}{}", self.rendered(table))
                }
            }
        };
        format!("{}\n", rendered.trim_end_matches('\n'))
    }

    /// When rendering very long comments, we try to split them at the
    /// desired line length and wrap them onto multiple lines.  Splits the
    /// contents of a comment (without the marker) at whitespace, at most
    /// `max_length` characters per line.
    fn split_before(text: &str, max_length: usize) -> Vec<String> {
        let mut results = Vec::new();
        Self::_split_before(text, max_length, &mut results);
        results
    }

    fn _split_before(text: &str, max_length: usize, out: &mut Vec<String>) {
        if text.chars().count() < max_length {
            out.push(text.trim_end().to_owned());
            return;
        }
        // jinja comments are not split.  The original matches this pattern
        // anchored at the start of the text, so a jinja tag on a later line
        // does not prevent splitting.
        let is_jinja = JINJA_SPLIT
            .is_match_input(fancy_regex::RegexInput::new(text).anchored(true))
            .unwrap_or(false);
        if is_jinja {
            out.push(text.trim_end().to_owned());
            return;
        }
        // split at the last whitespace before max_length
        let chars: Vec<char> = text.chars().collect();
        let limit = max_length.min(chars.len());
        for idx in 0..limit {
            let char_idx = limit - 1 - idx;
            if chars[char_idx].is_whitespace() {
                let split_at = max_length - idx;
                let byte_index = chars_to_byte(&chars, split_at);
                out.push(text[..byte_index].trim_end().to_owned());
                let tail = &text[byte_index..];
                Self::_split_before(tail, max_length, out);
                return;
            }
        }
        // no spaces in the comment
        out.push(text.trim_end().to_owned());
    }
}

/// Converts a character index into a byte index for a slice of chars.
fn chars_to_byte(chars: &[char], index: usize) -> usize {
    chars[..index].iter().map(|c| c.len_utf8()).sum()
}
