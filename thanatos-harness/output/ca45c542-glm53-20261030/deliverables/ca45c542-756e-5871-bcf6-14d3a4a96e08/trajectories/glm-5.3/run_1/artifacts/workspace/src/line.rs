//! A Line is a collection of Nodes and Comments that should be printed
//! together, on a single line.

use crate::comment::Comment;
use crate::node::{NodeId, NodeTable};
use crate::tokens::TokenType;

#[derive(Debug, Clone, Default)]
pub struct Line {
    /// The id of the last node of the prior line, if any.
    pub previous_node: Option<NodeId>,
    pub nodes: Vec<NodeId>,
    pub comments: Vec<Comment>,
    pub formatting_disabled: Vec<TokenType>,
}

impl Line {
    /// A line is printed in one of three ways:
    ///
    /// 1. Blank lines are just bare newlines, with no other whitespace
    /// 2. Lines where formatting is disabled must use the original lexed
    ///    token, and print exactly what we lexed
    /// 3. Concatenate all nodes and prepend the correct amount of whitespace
    ///    for indentation
    ///
    /// Does not include any comments; for those, use
    /// [`Line::render_with_comments`].
    pub fn render(&self, table: &NodeTable) -> String {
        if self.is_blank_line(table) {
            "\n".to_owned()
        } else if !self.formatting_disabled.is_empty() {
            self.nodes
                .iter()
                .map(|id| {
                    let node = table.get(*id);
                    format!("{}{}", node.token.prefix, node.token.token)
                })
                .collect()
        } else {
            let rendered: String = self
                .nodes
                .iter()
                .map(|id| table.get(*id).rendered())
                .collect();
            format!("{}{}", self.prefix(table), rendered.trim_start_matches(' '))
        }
    }

    /// The length of the longest line in this line's rendering.
    pub fn len(&self, table: &NodeTable) -> usize {
        self.render(table)
            .split('\n')
            .map(|s| s.chars().count())
            .max()
            .unwrap_or(0)
    }

    /// The brackets open at the start of this line.
    pub fn open_brackets(&self, table: &NodeTable) -> Vec<NodeId> {
        match self.nodes.first() {
            Some(id) => table.get(*id).open_brackets.clone(),
            None => match self.previous_node {
                Some(id) => table.get(id).open_brackets.clone(),
                None => Vec::new(),
            },
        }
    }

    /// The jinja blocks open at the start of this line.
    pub fn open_jinja_blocks(&self, table: &NodeTable) -> Vec<NodeId> {
        match self.nodes.first() {
            Some(id) => table.get(*id).open_jinja_blocks.clone(),
            None => match self.previous_node {
                Some(id) => table.get(id).open_jinja_blocks.clone(),
                None => Vec::new(),
            },
        }
    }

    /// The depth of the start of this line.
    pub fn depth(&self, table: &NodeTable) -> (usize, usize) {
        if !self.nodes.is_empty() {
            (
                self.open_brackets(table).len(),
                self.open_jinja_blocks(table).len(),
            )
        } else {
            (0, 0)
        }
    }

    /// Returns the whitespace to be printed at the start of this line for
    /// proper indentation.
    pub fn prefix(&self, table: &NodeTable) -> String {
        const INDENT: &str = "    ";
        let depth = self.depth(table);
        INDENT.repeat(depth.0 + depth.1)
    }

    /// Returns a string that represents the properly-formatted line,
    /// including associated comments.
    pub fn render_with_comments(&self, table: &NodeTable, max_length: usize) -> String {
        let content = self.render(table).trim_end().to_owned();
        let mut rendered_lines: Vec<String> = Vec::new();
        let mut inline_comments: Vec<String> = Vec::new();

        for comment in &self.comments {
            if comment.is_multiline() || comment.is_standalone {
                rendered_lines.push(comment.render_standalone(
                    table,
                    max_length,
                    &self.prefix(table),
                ));
            } else {
                inline_comments.push(comment.render_inline(table));
            }
        }

        if !inline_comments.is_empty() {
            rendered_lines.push(format!("{content}{}\n", inline_comments.join("")));
        }
        // if content is empty AND we've already rendered a standalone or
        // multiline comment, skip rendering the line itself, since that just
        // adds a duplicate newline.
        else if !content.is_empty() || self.comments.is_empty() {
            rendered_lines.push(self.render(table));
        }

        rendered_lines.join("")
    }

    /// Creates and returns a new line from a list of node ids.  Useful for
    /// line splitting and merging.
    pub fn from_nodes(
        table: &NodeTable,
        previous_node: Option<NodeId>,
        nodes: Vec<NodeId>,
        comments: Vec<Comment>,
    ) -> Self {
        let formatting_disabled = match (nodes.first(), nodes.last()) {
            (Some(first), Some(last)) => {
                let mut disabled = table.get(*first).formatting_disabled.clone();
                disabled.extend(table.get(*last).formatting_disabled.iter().copied());
                disabled
            }
            _ => match previous_node {
                Some(prev) => table.get(prev).formatting_disabled.clone(),
                None => Vec::new(),
            },
        };
        Self {
            previous_node,
            nodes,
            comments,
            formatting_disabled,
        }
    }

    /// The ids of the nodes of this line.
    pub fn tokens(&self) -> &[NodeId] {
        &self.nodes
    }

    pub fn previous_token_is_comma(&self, table: &NodeTable) -> bool {
        let (token, _) = table.get_previous_token(self.previous_node);
        match token {
            Some(t) => t.token_type == TokenType::Comma,
            None => false,
        }
    }

    pub fn is_blank_line(&self, table: &NodeTable) -> bool {
        self.nodes.len() == 1 && table.is_newline(self.nodes[0]) && self.comments.is_empty()
    }

    pub fn starts_with_unterm_keyword(&self, table: &NodeTable) -> bool {
        match self.nodes.first() {
            Some(id) => table.is_unterm_keyword(*id),
            None => false,
        }
    }

    pub fn starts_with_operator(&self, table: &NodeTable) -> bool {
        match self.nodes.first() {
            Some(id) => table.is_operator(*id),
            None => false,
        }
    }

    pub fn starts_with_comma(&self, table: &NodeTable) -> bool {
        match self.nodes.first() {
            Some(id) => table.is_comma(*id),
            None => false,
        }
    }

    pub fn starts_with_jinja_statement(&self, table: &NodeTable) -> bool {
        match self.nodes.first() {
            Some(id) => table.is_jinja_statement(*id),
            None => false,
        }
    }

    pub fn starts_with_bracket_operator(&self, table: &NodeTable) -> bool {
        match self.nodes.first() {
            Some(id) => table.is_bracket_operator(*id),
            None => false,
        }
    }

    pub fn contains_unterm_keyword(&self, table: &NodeTable) -> bool {
        self.nodes.iter().any(|id| table.is_unterm_keyword(*id))
    }

    pub fn contains_operator(&self, table: &NodeTable) -> bool {
        self.nodes.iter().any(|id| table.is_operator(*id))
    }

    pub fn contains_jinja(&self, table: &NodeTable) -> bool {
        self.nodes.iter().any(|id| table.is_jinja(*id))
    }

    pub fn is_standalone_jinja_statement(&self, table: &NodeTable) -> bool {
        self.is_standalone_if(table, self.starts_with_jinja_statement(table))
    }

    pub fn is_standalone_operator(&self, table: &NodeTable) -> bool {
        self.is_standalone_if(
            table,
            self.starts_with_operator(table) && !self.starts_with_bracket_operator(table),
        )
    }

    pub fn is_standalone_comma(&self, table: &NodeTable) -> bool {
        self.is_standalone_if(table, self.starts_with_comma(table))
    }

    fn is_standalone_if(&self, table: &NodeTable, starts_with_type: bool) -> bool {
        if self.nodes.len() == 1 && starts_with_type {
            return true;
        }
        if self.nodes.len() == 2 && starts_with_type && table.is_newline(self.nodes[1]) {
            return true;
        }
        false
    }

    /// Returns true if the rendered length of the line is strictly greater
    /// than max_length.
    pub fn is_too_long(&self, table: &NodeTable, max_length: usize) -> bool {
        self.len(table) > max_length
    }

    /// Returns true for a line with an explicit bracket like ")" or "]" that
    /// matches a bracket on a preceding line.  False for unterminated
    /// keywords or any lines with matched brackets.
    pub fn closes_bracket_from_previous_line(&self, table: &NodeTable) -> bool {
        if let Some(previous_node) = self.previous_node {
            let open_brackets = &table.get(previous_node).open_brackets;
            if !open_brackets.is_empty() && !self.nodes.is_empty() {
                let explicit_brackets: Vec<NodeId> = open_brackets
                    .iter()
                    .copied()
                    .filter(|b| table.is_opening_bracket(*b))
                    .collect();
                if let Some(last_explicit) = explicit_brackets.last() {
                    let last_open = table
                        .get(*self.nodes.last().expect("nodes"))
                        .open_brackets
                        .clone();
                    return !last_open.contains(last_explicit);
                }
            }
        }
        false
    }

    /// Returns true if the previous line is inside a jinja block, but not
    /// after a jinja block keyword, like {% else %}/{% elif %}.
    pub fn previous_line_has_open_jinja_blocks_not_keywords(&self, table: &NodeTable) -> bool {
        match self.previous_node {
            Some(previous_node) => {
                let open_jinja_blocks = &table.get(previous_node).open_jinja_blocks;
                !open_jinja_blocks.is_empty()
                    && !table.is_jinja_block_keyword(
                        *open_jinja_blocks.last().expect("open jinja blocks"),
                    )
            }
            None => false,
        }
    }

    /// Returns true for a line that contains {% endif %}, {% endfor %}, etc.
    /// where the matching {% if %}, etc. is on a previous line.
    pub fn closes_jinja_block_from_previous_line(&self, table: &NodeTable) -> bool {
        if self.nodes.is_empty() {
            return false;
        }
        let Some(previous_node) = self.previous_node else {
            return false;
        };
        let prev_jinja_blocks = &table.get(previous_node).open_jinja_blocks;
        if prev_jinja_blocks.is_empty() {
            return false;
        }
        let last_node = table.get(*self.nodes.last().expect("nodes"));
        if last_node
            .open_jinja_blocks
            .contains(prev_jinja_blocks.last().expect("open jinja blocks"))
        {
            return false;
        }
        match last_node.open_jinja_blocks.last() {
            None => true,
            Some(last) => !table.is_jinja_block_keyword(*last),
        }
    }

    /// Returns true for a line that contains {% endif %}, {% endfor %}, etc.
    /// where the matching {% if %}, etc. is on a previous line.  Returns
    /// false for {% else %}/{% elif %} or an {% endif %} that follows an
    /// {% else %}/{% endif %}.
    pub fn closes_simple_jinja_block_from_previous_line(&self, table: &NodeTable) -> bool {
        self.previous_line_has_open_jinja_blocks_not_keywords(table)
            && self.closes_jinja_block_from_previous_line(table)
    }

    /// Returns true iff the nodes in this line open a new explicit bracket
    /// and do not also close that bracket.
    pub fn opens_new_bracket(&self, table: &NodeTable) -> bool {
        let Some(last) = self.nodes.last() else {
            return false;
        };
        let last_node = table.get(*last);
        let Some(b) = last_node.open_brackets.last() else {
            return false;
        };
        table.is_opening_bracket(*b) && !self.open_brackets(table).contains(b)
    }

    pub fn starts_new_segment(
        &self,
        table: &NodeTable,
        prev_segment_depth: (usize, usize),
    ) -> bool {
        let depth = self.depth(table);
        if depth <= prev_segment_depth || depth.1 < prev_segment_depth.1 {
            // if this line starts with a closing bracket, we want to include
            // that closing bracket in the same segment as the first line.
            if (self.closes_bracket_from_previous_line(table)
                || self.closes_simple_jinja_block_from_previous_line(table)
                || self.is_blank_line(table))
                && depth == prev_segment_depth
            {
                return false;
            }
            return true;
        }
        false
    }
}
