//! Formats the jinja tags on a Line.
//!
//! Formatting the python code between the curlies requires black, which is an
//! optional extra (`jinjafmt`) of the original and is not part of this port.
//! Without black, formatting a tag normalizes the whitespace around its
//! markers, its verb and its code, and leaves multiline tags alone.

use std::sync::OnceLock;

use crate::line::Line;
use crate::node::{NodeArena, NodeId};
use crate::pyutil::py_strip;
use crate::rule::Program;

/// A simple representation of a jinja tag.
///
/// "verb" is one of {set, do, for, if, elif, else, test, macro,
/// materialization, call}.
///
/// For example, "{%- set my_var=4 %}" is split into its parts:
/// `(opening_marker, verb, code, closing_marker)`
/// = `("{%-", "set", "my_var=4", "%}")`
#[derive(Clone, Debug)]
pub struct JinjaTag {
    pub source_string: String,
    pub opening_marker: String,
    pub verb: String,
    pub code: String,
    pub closing_marker: String,
}

impl JinjaTag {
    /// Takes a jinja statement or expression as a string and returns a
    /// JinjaTag (basically a tuple of its parts).
    pub fn from_string(source_string: &str) -> JinjaTag {
        static VERB: OnceLock<Program> = OnceLock::new();
        let verb_program = VERB.get_or_init(|| {
            Program::new(r"\s*(set|do|for|if|elif|else|test|macro|materialization|call)\s+")
        });

        let chars: Vec<char> = source_string.chars().collect();
        let opening_marker: String = if chars.get(2) == Some(&'-') {
            chars[..3].iter().collect()
        } else {
            chars[..2.min(chars.len())].iter().collect()
        };
        let closing_marker: String = if chars.len() >= 3 && chars[chars.len() - 3] == '-' {
            chars[chars.len() - 3..].iter().collect()
        } else {
            chars[chars.len().saturating_sub(2)..].iter().collect()
        };

        let code_start = opening_marker.len();
        let code_end = source_string.len() - closing_marker.len();

        let (verb, verb_len) = match verb_program.match_at(source_string, code_start) {
            Some(m) => (
                source_string[m.group.0..m.group.1].to_lowercase(),
                m.end - code_start,
            ),
            None => (String::new(), 0),
        };

        let code = py_strip(&source_string[code_start + verb_len..code_end]).to_string();

        let verb = if !verb.is_empty() && !code.is_empty() {
            format!("{verb} ")
        } else {
            verb
        };

        JinjaTag {
            source_string: source_string.to_string(),
            opening_marker,
            verb,
            code,
            closing_marker,
        }
    }

    pub fn is_multiline_tag(&self) -> bool {
        self.code.contains('\n')
    }

    pub fn render(&self) -> String {
        if self.is_multiline_tag() {
            self.source_string.clone()
        } else {
            format!(
                "{} {}{} {}",
                self.opening_marker, self.verb, self.code, self.closing_marker
            )
        }
    }
}

/// Formats every jinja tag on a line, by mutating the line's jinja nodes.
pub fn format_line(arena: &mut NodeArena, line: &Line) {
    if line.formatting_disabled() || !line.contains_jinja(arena) {
        return;
    }
    for node in &line.nodes {
        format_jinja_node(arena, *node);
    }
}

/// Format a single jinja tag. No-ops for nodes that are not jinja.
fn format_jinja_node(arena: &mut NodeArena, id: NodeId) {
    if !arena.get(id).is_jinja() {
        return;
    }
    let tag = JinjaTag::from_string(&arena.get(id).value);
    arena.get_mut(id).value = tag.render();
}

#[cfg(test)]
mod tests {
    use super::*;

    fn parts(source: &str) -> (String, String, String, String) {
        let tag = JinjaTag::from_string(source);
        (tag.opening_marker, tag.verb, tag.code, tag.closing_marker)
    }

    #[test]
    fn splits_a_tag_into_its_parts() {
        assert_eq!(
            ("{%-".into(), "set ".into(), "my_var=4".into(), "%}".into()),
            parts("{%- set my_var=4 %}")
        );
        assert_eq!(
            ("{{".into(), String::new(), "foo".into(), "}}".into()),
            parts("{{foo}}")
        );
        assert_eq!(
            ("{%".into(), String::new(), "endif".into(), "-%}".into()),
            parts("{% endif -%}")
        );
    }

    #[test]
    fn normalizes_the_whitespace_of_a_tag() {
        assert_eq!("{{ foo }}", JinjaTag::from_string("{{foo}}").render());
        assert_eq!("{{ foo }}", JinjaTag::from_string("{{   foo   }}").render());
        assert_eq!(
            "{%- set my_var = 4 -%}",
            JinjaTag::from_string("{%-set my_var = 4-%}").render()
        );
    }

    #[test]
    fn leaves_a_multiline_tag_alone() {
        let source = "{{\n    config(\n        a=1\n    )\n}}";
        assert_eq!(source, JinjaTag::from_string(source).render());
    }
}
