//! A Query is a collection of Lines, the corresponding raw source string, and
//! the desired line length.

use crate::line::Line;
use crate::node::{NodeArena, NodeId};
use crate::tokens::Token;

#[derive(Clone, Debug)]
pub struct Query {
    pub source_string: String,
    pub line_length: i64,
    pub lines: Vec<Line>,
}

impl Query {
    pub fn new(source_string: String, line_length: i64) -> Self {
        Query {
            source_string,
            line_length,
            lines: Vec::new(),
        }
    }

    pub fn tokens(&self, arena: &NodeArena) -> Vec<Token> {
        self.lines
            .iter()
            .flat_map(|line| line.tokens(arena))
            .collect()
    }

    pub fn nodes(&self) -> Vec<NodeId> {
        self.lines
            .iter()
            .flat_map(|line| line.nodes.iter().copied())
            .collect()
    }

    pub fn render(&self, arena: &NodeArena) -> String {
        self.lines
            .iter()
            .map(|line| line.render_with_comments(arena, self.line_length))
            .collect()
    }
}
