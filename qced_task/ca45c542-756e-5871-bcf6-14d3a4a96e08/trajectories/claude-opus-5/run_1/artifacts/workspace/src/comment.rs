//! Comments wrap a COMMENT token and provide the properties and methods used
//! in formatting and printing the query.

use std::sync::OnceLock;

use crate::node::{NodeArena, NodeId};
use crate::pyutil::{is_python_space, py_strip, py_strip_end, slice_index};
use crate::rule::Program;
use crate::tokens::{Token, TokenType};

fn comment_marker() -> &'static Program {
    static MARKER: OnceLock<Program> = OnceLock::new();
    MARKER.get_or_init(|| Program::new(r"(--|#|//|/\*|\{#-?)([^\S\n]*)"))
}

/// A Comment wraps a token (of type COMMENT), and provides a number of
/// properties and methods that are used in formatting and printing the query.
#[derive(Clone, Debug)]
pub struct Comment {
    pub token: Token,
    pub is_standalone: bool,
    pub previous_node: Option<NodeId>,
}

impl Comment {
    pub fn new(token: Token, is_standalone: bool, previous_node: Option<NodeId>) -> Self {
        Comment {
            token,
            is_standalone,
            previous_node,
        }
    }

    /// The contents of the comment token, without preceding whitespace, with
    /// a single space between the marker and the comment text.
    pub fn render(&self, arena: &NodeArena) -> String {
        if self.is_multiline() || self.formatting_disabled(arena) || self.is_databricks_query_hint()
        {
            self.token.token.clone()
        } else {
            let (marker, comment_text) = self.comment_parts();
            if comment_text.is_empty() {
                marker
            } else {
                format!("{marker} {comment_text}")
            }
        }
    }

    fn rendered_len(&self, arena: &NodeArena) -> usize {
        self.render(arena).chars().count()
    }

    /// For a comment, returns the comment's marker, which is the symbol or
    /// symbols that indicate that the rest of the token is a comment; e.g.,
    /// "--" or "#", and the position of the comment's text, which is the first
    /// non-whitespace character after the marker.
    fn get_marker(&self) -> (String, usize) {
        let caps = comment_marker()
            .match_at(&self.token.token, 0)
            .expect("comment token does not match comment marker");
        // the program's first group is the marker; the second is the
        // whitespace that follows it
        let marker_end = caps.group.1;
        let text_offset = caps.end;
        (self.token.token[..marker_end].to_string(), text_offset)
    }

    /// Rewrites the comment marker to the standard `--`.
    fn rewrite_marker(marker: String) -> String {
        if marker == "//" {
            "--".to_string()
        } else {
            marker
        }
    }

    /// For a comment, returns the comment's marker and its contents (without
    /// leading whitespace).
    fn comment_parts(&self) -> (String, String) {
        let (marker, skipchars) = self.get_marker();
        let comment_text = self.token.token[skipchars..].to_string();
        (Self::rewrite_marker(marker), comment_text)
    }

    /// Returns True if this Comment contains newlines.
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

    pub fn body(&self) -> String {
        if self.is_multiline() {
            py_strip(&self.token.token).to_string()
        } else {
            py_strip(&self.comment_parts().1).to_string()
        }
    }

    /// Comment formatting is only disabled if there is an explicit FMT_OFF
    /// token (i.e., not if node formatting is disabled due to DATA nodes).
    pub fn formatting_disabled(&self, arena: &NodeArena) -> bool {
        match self.previous_node {
            None => false,
            Some(id) => arena
                .get(id)
                .formatting_disabled
                .iter()
                .any(|t| t.token_type == TokenType::FmtOff),
        }
    }

    /// Comments should preserve their original (token) indentation if they
    /// have formatting disabled, OR if they are in a run of DATA tokens.
    ///
    /// Newlines in runs of DATA tokens won't themselves have formatting
    /// disabled, so it's insufficient to check the previous token.
    fn should_preserve_indentation(&self, arena: &NodeArena) -> bool {
        if self.formatting_disabled(arena) {
            return true;
        }
        let Some(prev) = self.previous_node else {
            return false;
        };
        let prev = arena.get(prev);
        prev.is_newline()
            && prev
                .previous_node
                .is_some_and(|p| arena.get(p).token.token_type == TokenType::Data)
    }

    /// Renders a comment as an inline comment, assuming it'll fit.
    pub fn render_inline(&self, arena: &NodeArena) -> String {
        let prefix = if self.formatting_disabled(arena) {
            self.token.prefix.as_str()
        } else {
            "  "
        };
        format!("{}{}", prefix, self.render(arena))
    }

    /// For a Comment, returns the string for properly formatting this Comment
    /// as a standalone comment (on its own line).
    pub fn render_standalone(&self, arena: &NodeArena, max_length: i64, prefix: &str) -> String {
        let prefix = if self.should_preserve_indentation(arena) {
            self.token.prefix.as_str()
        } else {
            prefix
        };
        let prefix_len = prefix.chars().count() as i64;

        let fits = self.rendered_len(arena) as i64 + prefix_len <= max_length;
        let rendered = if self.formatting_disabled(arena) || self.is_multiline() || fits {
            format!("{}{}", prefix, self.render(arena))
        } else {
            // split long standalone comments onto multiple lines
            let (marker, comment_text) = self.comment_parts();
            if marker == "--" || marker == "#" {
                let available_length = max_length - prefix_len - marker.chars().count() as i64 - 2;
                let mut rendered = String::new();
                for txt in Self::split_before(&comment_text, available_length) {
                    rendered.push_str(prefix);
                    rendered.push_str(&marker);
                    rendered.push(' ');
                    rendered.push_str(py_strip(&txt));
                    rendered.push('\n');
                }
                rendered
            } else {
                // block-style or jinja comment. Don't wrap long lines for now
                format!("{}{}", prefix, self.render(arena))
            }
        };

        format!("{}\n", rendered.trim_end_matches('\n'))
    }

    /// When rendering very long comments, we try to split them at the desired
    /// line length and wrap them onto multiple lines. This method takes the
    /// contents of a comment (without the marker) and a maximum length, and
    /// splits the original text at whitespace.
    ///
    /// The maximum length can be negative (for a very short configured line
    /// length), in which case it counts back from the end of the text, like a
    /// negative Python slice index.
    fn split_before(text: &str, max_length: i64) -> Vec<String> {
        static JINJA: OnceLock<Program> = OnceLock::new();
        let jinja = JINJA.get_or_init(|| Program::new(r".*(\{\{.*?\}\}|\{%.*?%\}).*"));

        let mut splits: Vec<String> = Vec::new();
        let mut remainder: Vec<char> = text.chars().collect();
        loop {
            let text: String = remainder.iter().collect();
            if (remainder.len() as i64) < max_length || jinja.is_match_at(&text, 0) {
                // jinja comments are not split
                splits.push(py_strip_end(&text).to_string());
                return splits;
            }
            let head = &remainder[..slice_index(remainder.len(), max_length)];
            match head.iter().rposition(|c| is_python_space(*c)) {
                Some(idx) => {
                    let split_at = idx + 1;
                    let line: String = remainder[..split_at].iter().collect();
                    splits.push(py_strip_end(&line).to_string());
                    remainder = remainder[split_at..].to_vec();
                }
                None => {
                    // no spaces in the comment
                    splits.push(py_strip_end(&text).to_string());
                    return splits;
                }
            }
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn comment(text: &str) -> Comment {
        Comment::new(
            Token::new(TokenType::Comment, "", text, 0, text.len()),
            true,
            None,
        )
    }

    #[test]
    fn renders_a_comment_with_a_single_space_after_the_marker() {
        let arena = NodeArena::new();
        assert_eq!("-- hello", comment("--hello").render(&arena));
        assert_eq!("-- hello", comment("--     hello").render(&arena));
        assert_eq!("# hello", comment("#hello").render(&arena));
        // the js-style marker is rewritten
        assert_eq!("-- hello", comment("//hello").render(&arena));
        assert_eq!("--", comment("--").render(&arena));
    }

    #[test]
    fn renders_the_body_without_whitespace() {
        assert_eq!("hello there", comment("--  hello there  ").body());
    }

    #[test]
    fn wraps_a_long_comment_at_whitespace() {
        let arena = NodeArena::new();
        let long = comment("-- one two three four five six seven eight nine ten");
        assert_eq!(
            "-- one two three\n-- four five six\n-- seven eight\n-- nine ten\n",
            long.render_standalone(&arena, 20, "")
        );
    }

    #[test]
    fn does_not_wrap_a_comment_that_contains_jinja() {
        let arena = NodeArena::new();
        let jinja = comment("-- a very long comment with {{ jinja }} in it, which is not split");
        assert_eq!(
            "-- a very long comment with {{ jinja }} in it, which is not split\n",
            jinja.render_standalone(&arena, 20, "")
        );
    }

    #[test]
    fn splits_text_with_a_negative_available_length() {
        // a very short configured line length makes the available length
        // negative, which counts back from the end of the text
        assert_eq!(
            vec!["one two", "three four"],
            Comment::split_before("one two three four", -5)
        );
    }
}
