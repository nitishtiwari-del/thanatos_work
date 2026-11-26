//! Formats the contents of jinja tags.
//!
//! The original program formats the code between the curlies with black, if
//! black is installed; in an environment without black it only normalizes
//! the whitespace inside single-line tags.  This port has no python code
//! formatter, so it behaves like the original program in an environment
//! without black: every jinja tag is split into its parts and single-line
//! tags are re-rendered with single spaces around the code.  The
//! `--no-jinjafmt` option is still accepted.

use std::sync::LazyLock;

use fancy_regex::Regex;

use crate::line::Line;
use crate::node::{NodeId, NodeTable};
use crate::query::Query;

/// Matches the verb of a jinja tag, e.g. the `set` in `{% set my_var=4 %}`.
static VERB_PROGRAM: LazyLock<Regex> = LazyLock::new(|| {
    Regex::new(r"(?is)\s*(set|do|for|if|elif|else|test|macro|materialization|call)\s+").unwrap()
});

/// A simple representation of a jinja tag.
///
/// "verb" is one of {set, do, for, if, elif, else, test, macro,
/// materialization, call}.  For example, `{%- set my_var=4 %}` is split into
/// its parts: (opening_marker, verb, code, closing_marker) = (`{%-`, `set `,
/// `my_var=4`, `%}`).
#[derive(Debug, Clone, PartialEq, Eq)]
struct JinjaTag {
    source_string: String,
    opening_marker: String,
    verb: String,
    code: String,
    closing_marker: String,
}

impl JinjaTag {
    /// Takes a jinja statement or expression as a string and returns a
    /// JinjaTag (basically a tuple of its parts).
    fn from_string(source_string: &str) -> Self {
        let opening_marker_len = if source_string.as_bytes()[2] == b'-' {
            3
        } else {
            2
        };
        let opening_marker = source_string[..opening_marker_len].to_owned();
        let closing_marker_len = if source_string.as_bytes()[source_string.len() - 3] == b'-' {
            3
        } else {
            2
        };
        let closing_marker = source_string[source_string.len() - closing_marker_len..].to_owned();

        let after_opening = &source_string[opening_marker_len..];
        // the original program matches the verb at the start of the code
        let (verb, verb_len) = match VERB_PROGRAM
            .captures_input(fancy_regex::RegexInput::new(after_opening).anchored(true))
            .ok()
            .flatten()
        {
            Some(captures) => {
                let whole = captures.get(0).expect("whole match");
                let verb = captures
                    .get(1)
                    .map(|m| m.as_str().to_lowercase())
                    .unwrap_or_default();
                (verb, whole.as_str().len())
            }
            None => (String::new(), 0),
        };

        let code_pos = opening_marker_len + verb_len;
        let code = source_string[code_pos..source_string.len() - closing_marker_len]
            .trim()
            .to_owned();

        // a tag with a verb and code renders the verb with a single trailing
        // space; a tag with only a verb, or only code, does not
        let verb = if !verb.is_empty() && !code.is_empty() {
            format!("{verb} ")
        } else {
            verb
        };

        Self {
            source_string: source_string.to_owned(),
            opening_marker,
            verb,
            code,
            closing_marker,
        }
    }

    /// The rendered jinja tag.  Tags whose code spans multiple lines are
    /// rendered exactly as they were written, since reflowing multiline
    /// python is the job of the code formatter.
    fn render(&self) -> String {
        if self.code.contains('\n') {
            self.source_string.clone()
        } else {
            format!(
                "{} {}{} {}",
                self.opening_marker, self.verb, self.code, self.closing_marker
            )
        }
    }
}

/// Formats all jinja tags on a line, by normalizing the whitespace inside
/// single-line tags.
#[derive(Debug, Default)]
pub struct JinjaFormatter;

impl JinjaFormatter {
    pub fn new() -> Self {
        Self
    }

    /// Format each jinja tag in a line, in turn.
    pub fn format_line(
        &self,
        query: &mut Query,
        line: Line,
    ) -> crate::exception::MergeResult<Vec<Line>> {
        if !line.formatting_disabled.is_empty() || !line.contains_jinja(&query.nodes) {
            return Ok(vec![line]);
        }
        for &node in &line.nodes {
            self.format_jinja_node(&mut query.nodes, node);
        }
        Ok(vec![line])
    }

    /// Format a single jinja tag.  No-ops for nodes that are not jinja.
    fn format_jinja_node(&self, table: &mut NodeTable, node: NodeId) {
        if !table.is_jinja(node) {
            return;
        }
        let tag = JinjaTag::from_string(&table.get(node).value);
        table.get_mut(node).value = tag.render();
    }
}
