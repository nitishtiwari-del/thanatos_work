//! A Query is a collection of Lines, the corresponding raw source string, and
//! the desired line length.

use crate::comment::Comment;
use crate::line::Line;
use crate::node::{NodeId, NodeTable};
use crate::tokens::Token;

#[derive(Debug, Clone, Default)]
pub struct Query {
    pub source_string: String,
    pub line_length: usize,
    pub lines: Vec<Line>,
    pub nodes: NodeTable,
}

impl Query {
    pub fn new(source_string: String, line_length: usize) -> Self {
        Self {
            source_string,
            line_length,
            lines: Vec::new(),
            nodes: NodeTable::new(),
        }
    }

    /// Every token in this query, in order.
    pub fn tokens(&self) -> Vec<Token> {
        self.lines
            .iter()
            .flat_map(|line| {
                line.nodes
                    .iter()
                    .map(|id| self.nodes.get(*id).token.clone())
            })
            .collect()
    }

    /// Every node id in this query, in order.
    pub fn node_ids(&self) -> Vec<NodeId> {
        self.lines
            .iter()
            .flat_map(|line| line.nodes.iter().copied())
            .collect()
    }

    /// Every comment in this query, in order.
    pub fn comments(&self) -> Vec<&Comment> {
        self.lines
            .iter()
            .flat_map(|line| line.comments.iter())
            .collect()
    }

    /// The properly-formatted query, including comments.
    pub fn render(&self) -> String {
        self.lines
            .iter()
            .map(|line| line.render_with_comments(&self.nodes, self.line_length))
            .collect()
    }
}
