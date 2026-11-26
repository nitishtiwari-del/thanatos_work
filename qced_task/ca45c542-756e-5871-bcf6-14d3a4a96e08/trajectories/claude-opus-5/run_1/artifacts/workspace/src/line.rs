//! A Line is a collection of Nodes and Comments that should be printed
//! together, on a single line.

use crate::comment::Comment;
use crate::node::{NodeArena, NodeId};
use crate::pyutil::{py_strip_end, splitlines};
use crate::tokens::{Token, TokenType};

const INDENT: &str = "    ";

#[derive(Clone, Debug, Default)]
pub struct Line {
    /// last node of prior line, if any
    pub previous_node: Option<NodeId>,
    pub nodes: Vec<NodeId>,
    pub comments: Vec<Comment>,
    pub formatting_disabled: Vec<Token>,
}

impl Line {
    /// Creates and returns a new line from a list of Nodes. Useful for line
    /// splitting and merging.
    pub fn from_nodes(
        arena: &NodeArena,
        previous_node: Option<NodeId>,
        nodes: Vec<NodeId>,
        comments: Vec<Comment>,
    ) -> Line {
        let formatting_disabled = if let (Some(first), Some(last)) = (nodes.first(), nodes.last()) {
            let mut disabled = arena.get(*first).formatting_disabled.clone();
            disabled.extend(arena.get(*last).formatting_disabled.iter().cloned());
            disabled
        } else {
            previous_node
                .map(|p| arena.get(p).formatting_disabled.clone())
                .unwrap_or_default()
        };
        Line {
            previous_node,
            nodes,
            comments,
            formatting_disabled,
        }
    }

    pub fn formatting_disabled(&self) -> bool {
        !self.formatting_disabled.is_empty()
    }

    /// A Line is printed in one of three ways:
    /// 1. Blank lines are just bare newlines, with no other whitespace
    /// 2. Lines where formatting is disabled must use the original lexed
    ///    token, and print exactly what we lexed
    /// 3. Concatenate all Nodes and prepend the correct amount of whitespace
    ///    for indentation
    ///
    /// Does not include any Comments; for those, use
    /// [`Line::render_with_comments`].
    pub fn render(&self, arena: &NodeArena) -> String {
        if self.is_blank_line(arena) {
            "\n".to_string()
        } else if self.formatting_disabled() {
            self.nodes
                .iter()
                .map(|n| {
                    let token = &arena.get(*n).token;
                    format!("{}{}", token.prefix, token.token)
                })
                .collect()
        } else {
            let contents: String = self
                .nodes
                .iter()
                .map(|n| arena.get(*n).rendered())
                .collect();
            format!("{}{}", self.prefix(arena), contents.trim_start_matches(' '))
        }
    }

    /// The length of the longest rendered line (a Line can contain a
    /// multiline token).
    pub fn rendered_len(&self, arena: &NodeArena) -> usize {
        splitlines(&self.render(arena))
            .iter()
            .map(|s| s.chars().count())
            .max()
            .unwrap_or(0)
    }

    /// The brackets open at the start of this Line.
    pub fn open_brackets(&self, arena: &NodeArena) -> Vec<NodeId> {
        if let Some(first) = self.nodes.first() {
            arena.get(*first).open_brackets.clone()
        } else if let Some(prev) = self.previous_node {
            arena.get(prev).open_brackets.clone()
        } else {
            Vec::new()
        }
    }

    /// The jinja blocks open at the start of this Line.
    pub fn open_jinja_blocks(&self, arena: &NodeArena) -> Vec<NodeId> {
        if let Some(first) = self.nodes.first() {
            arena.get(*first).open_jinja_blocks.clone()
        } else if let Some(prev) = self.previous_node {
            arena.get(prev).open_jinja_blocks.clone()
        } else {
            Vec::new()
        }
    }

    /// The depth of the start of this line.
    pub fn depth(&self, arena: &NodeArena) -> (usize, usize) {
        if self.nodes.is_empty() {
            (0, 0)
        } else {
            (
                self.open_brackets(arena).len(),
                self.open_jinja_blocks(arena).len(),
            )
        }
    }

    /// The whitespace to be printed at the start of this Line for proper
    /// indentation.
    pub fn prefix(&self, arena: &NodeArena) -> String {
        let depth = self.depth(arena);
        INDENT.repeat(depth.0 + depth.1)
    }

    /// Returns a string that represents the properly-formatted Line,
    /// including associated comments.
    pub fn render_with_comments(&self, arena: &NodeArena, max_length: i64) -> String {
        let content = self.render(arena);
        let content = py_strip_end(&content);
        let mut rendered_lines: Vec<String> = Vec::new();
        let mut inline_comments: Vec<String> = Vec::new();
        let prefix = self.prefix(arena);
        for comment in &self.comments {
            if comment.is_multiline() || comment.is_standalone {
                rendered_lines.push(comment.render_standalone(arena, max_length, &prefix));
            } else {
                inline_comments.push(comment.render_inline(arena));
            }
        }

        if !inline_comments.is_empty() {
            rendered_lines.push(format!("{}{}\n", content, inline_comments.concat()));
        }
        // if content is empty AND we've already rendered a standalone or
        // multiline comment, skip rendering the line itself, since that just
        // adds a duplicate newline.
        else if !content.is_empty() || self.comments.is_empty() {
            rendered_lines.push(self.render(arena));
        }

        rendered_lines.concat()
    }

    pub fn tokens(&self, arena: &NodeArena) -> Vec<Token> {
        self.nodes
            .iter()
            .map(|n| arena.get(*n).token.clone())
            .collect()
    }

    pub fn previous_token_is_comma(&self, arena: &NodeArena) -> bool {
        let (token, _) = arena.previous_token_of(self.previous_node);
        token.is_some_and(|t| t.token_type == TokenType::Comma)
    }

    pub fn is_blank_line(&self, arena: &NodeArena) -> bool {
        self.nodes.len() == 1 && arena.get(self.nodes[0]).is_newline() && self.comments.is_empty()
    }

    pub fn starts_with_unterm_keyword(&self, arena: &NodeArena) -> bool {
        self.nodes
            .first()
            .is_some_and(|n| arena.get(*n).is_unterm_keyword())
    }

    pub fn starts_with_operator(&self, arena: &NodeArena) -> bool {
        self.nodes.first().is_some_and(|n| arena.is_operator(*n))
    }

    pub fn starts_with_comma(&self, arena: &NodeArena) -> bool {
        self.nodes.first().is_some_and(|n| arena.get(*n).is_comma())
    }

    pub fn starts_with_jinja_statement(&self, arena: &NodeArena) -> bool {
        self.nodes
            .first()
            .is_some_and(|n| arena.get(*n).is_jinja_statement())
    }

    pub fn starts_with_bracket_operator(&self, arena: &NodeArena) -> bool {
        self.nodes
            .first()
            .is_some_and(|n| arena.is_bracket_operator(*n))
    }

    pub fn contains_unterm_keyword(&self, arena: &NodeArena) -> bool {
        self.nodes.iter().any(|n| arena.get(*n).is_unterm_keyword())
    }

    pub fn contains_operator(&self, arena: &NodeArena) -> bool {
        self.nodes.iter().any(|n| arena.is_operator(*n))
    }

    pub fn contains_jinja(&self, arena: &NodeArena) -> bool {
        self.nodes.iter().any(|n| arena.get(*n).is_jinja())
    }

    pub fn is_standalone_jinja_statement(&self, arena: &NodeArena) -> bool {
        self.is_standalone_if(arena, self.starts_with_jinja_statement(arena))
    }

    pub fn is_standalone_operator(&self, arena: &NodeArena) -> bool {
        self.is_standalone_if(
            arena,
            self.starts_with_operator(arena) && !self.starts_with_bracket_operator(arena),
        )
    }

    pub fn is_standalone_comma(&self, arena: &NodeArena) -> bool {
        self.is_standalone_if(arena, self.starts_with_comma(arena))
    }

    fn is_standalone_if(&self, arena: &NodeArena, starts_with_type: bool) -> bool {
        if self.nodes.len() == 1 && starts_with_type {
            true
        } else {
            self.nodes.len() == 2 && starts_with_type && arena.get(self.nodes[1]).is_newline()
        }
    }

    /// Returns true if the rendered length of the line is strictly greater
    /// than max_length.
    pub fn is_too_long(&self, arena: &NodeArena, max_length: i64) -> bool {
        self.rendered_len(arena) as i64 > max_length
    }

    /// Returns true for a line with an explicit bracket like ")" or "]" that
    /// matches a bracket on a preceding line. False for unterminated keywords
    /// or any lines with matched brackets.
    pub fn closes_bracket_from_previous_line(&self, arena: &NodeArena) -> bool {
        let Some(prev) = self.previous_node else {
            return false;
        };
        let prev_open = &arena.get(prev).open_brackets;
        if prev_open.is_empty() || self.nodes.is_empty() {
            return false;
        }
        let last_explicit = prev_open
            .iter()
            .rev()
            .find(|b| arena.get(**b).is_opening_bracket());
        match last_explicit {
            None => false,
            Some(b) => !arena
                .get(*self.nodes.last().unwrap())
                .open_brackets
                .contains(b),
        }
    }

    /// Returns true if the previous line is inside a jinja block, but not
    /// after a jinja block keyword, like `{% else %}`/`{% elif %}`.
    pub fn previous_line_has_open_jinja_blocks_not_keywords(&self, arena: &NodeArena) -> bool {
        match self.previous_node {
            None => false,
            Some(prev) => match arena.get(prev).open_jinja_blocks.last() {
                None => false,
                Some(last) => !arena.get(*last).is_jinja_block_keyword(),
            },
        }
    }

    /// Returns true for a line that contains `{% endif %}`, `{% endfor %}`,
    /// etc. where the matching `{% if %}`, etc. is on a previous line.
    pub fn closes_jinja_block_from_previous_line(&self, arena: &NodeArena) -> bool {
        let Some(last_node) = self.nodes.last() else {
            return false;
        };
        let Some(prev) = self.previous_node else {
            return false;
        };
        let Some(prev_last_block) = arena.get(prev).open_jinja_blocks.last() else {
            return false;
        };
        let last_blocks = &arena.get(*last_node).open_jinja_blocks;
        !last_blocks.contains(prev_last_block)
            && (last_blocks.is_empty()
                || !arena
                    .get(*last_blocks.last().unwrap())
                    .is_jinja_block_keyword())
    }

    /// Returns true for a line that contains `{% endif %}`, `{% endfor %}`,
    /// etc. where the matching `{% if %}`, etc. is on a previous line.
    /// Returns False for `{% else %}`/`{% elif %}` or an `{% endif %}` that
    /// follows an `{% else %}`/`{% endif %}`.
    pub fn closes_simple_jinja_block_from_previous_line(&self, arena: &NodeArena) -> bool {
        self.previous_line_has_open_jinja_blocks_not_keywords(arena)
            && self.closes_jinja_block_from_previous_line(arena)
    }

    /// Returns True iff the Nodes in this Line open a new explicit bracket and
    /// do not also close that bracket.
    pub fn opens_new_bracket(&self, arena: &NodeArena) -> bool {
        let Some(last) = self.nodes.last() else {
            return false;
        };
        match arena.get(*last).open_brackets.last() {
            None => false,
            Some(b) => arena.get(*b).is_opening_bracket() && !self.open_brackets(arena).contains(b),
        }
    }

    pub fn starts_new_segment(
        &self,
        arena: &NodeArena,
        prev_segment_depth: (usize, usize),
    ) -> bool {
        let depth = self.depth(arena);
        if depth <= prev_segment_depth || depth.1 < prev_segment_depth.1 {
            // if this line starts with a closing bracket, we want to include
            // that closing bracket in the same segment as the first line.
            !((self.closes_bracket_from_previous_line(arena)
                || self.closes_simple_jinja_block_from_previous_line(arena)
                || self.is_blank_line(arena))
                && depth == prev_segment_depth)
        } else {
            false
        }
    }
}
