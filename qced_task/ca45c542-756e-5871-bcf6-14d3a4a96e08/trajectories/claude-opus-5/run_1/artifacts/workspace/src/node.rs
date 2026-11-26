//! Nodes wrap lexed tokens and add the calculated properties that formatting
//! depends on.
//!
//! Nodes refer to each other (a node knows the node that precedes it, and the
//! nodes for the brackets and jinja blocks that are open at its position), and
//! some of those properties are mutated while a query is formatted. They are
//! therefore owned by a [`NodeArena`] and referred to by [`NodeId`].

use crate::tokens::{Token, TokenType};

#[derive(Clone, Copy, Debug, PartialEq, Eq, Hash, PartialOrd, Ord)]
pub struct NodeId(u32);

/// A Node wraps a lexed Token, but adds many calculated properties that
/// simplify formatting, including:
///
/// `previous_node`: the Node that immediately precedes this Node in the query
///
/// `prefix`: the calculated whitespace (0 or 1 spaces) that should precede
/// this Node when formatted
///
/// `value`: the properly-capitalized token contents for the formatted query
///
/// `open_brackets` and `open_jinja_blocks`: the Nodes that precede this Node
/// and refer to open brackets (keywords and parens) or jinja blocks (e.g.,
/// `{% if foo %}`) that increase the syntax depth (and therefore printed
/// indentation) of this Node
///
/// `formatting_disabled`: the FMT_OFF (or DATA) tokens that precede this node
/// and prevent it from being formatted
#[derive(Clone, Debug)]
pub struct Node {
    pub token: Token,
    pub previous_node: Option<NodeId>,
    pub prefix: String,
    pub value: String,
    pub open_brackets: Vec<NodeId>,
    pub open_jinja_blocks: Vec<NodeId>,
    pub formatting_disabled: Vec<Token>,
}

impl Node {
    /// The formatted text of this Node.
    pub fn rendered(&self) -> String {
        format!("{}{}", self.prefix, self.value)
    }

    /// The length of this printed Node, including prefix whitespace, after
    /// formatting.
    pub fn rendered_len(&self) -> usize {
        self.prefix.chars().count() + self.value.chars().count()
    }

    /// A Node's depth is a key characteristic that determines its indentation
    /// in the formatted query. We use a tuple to track SQL and jinja depth
    /// separately, since SQL depth can change within jinja blocks.
    pub fn depth(&self) -> (usize, usize) {
        (self.open_brackets.len(), self.open_jinja_blocks.len())
    }

    /// True for Nodes representing unterminated SQL keywords, like select,
    /// from, where.
    pub fn is_unterm_keyword(&self) -> bool {
        self.token.token_type == TokenType::UntermKeyword
    }

    pub fn is_comma(&self) -> bool {
        self.token.token_type == TokenType::Comma
    }

    pub fn divides_queries(&self) -> bool {
        self.token.token_type.divides_queries()
    }

    pub fn is_opening_bracket(&self) -> bool {
        self.token.token_type.is_opening_bracket()
    }

    pub fn is_closing_bracket(&self) -> bool {
        matches!(
            self.token.token_type,
            TokenType::BracketClose | TokenType::StatementEnd
        )
    }

    pub fn is_opening_jinja_block(&self) -> bool {
        matches!(
            self.token.token_type,
            TokenType::JinjaBlockStart | TokenType::JinjaBlockKeyword
        )
    }

    pub fn is_jinja(&self) -> bool {
        self.token.token_type.is_jinja()
    }

    pub fn is_closing_jinja_block(&self) -> bool {
        self.token.token_type == TokenType::JinjaBlockEnd
    }

    pub fn is_jinja_block_keyword(&self) -> bool {
        self.token.token_type == TokenType::JinjaBlockKeyword
    }

    pub fn is_jinja_statement(&self) -> bool {
        self.token.token_type.is_jinja_statement()
    }

    pub fn is_boolean_operator(&self) -> bool {
        self.token.token_type == TokenType::BooleanOperator
    }

    /// True if this node is a WORD_OPERATOR with the value "between".
    pub fn is_the_between_operator(&self) -> bool {
        self.token.token_type == TokenType::WordOperator && self.value == "between"
    }

    pub fn is_newline(&self) -> bool {
        self.token.token_type == TokenType::Newline
    }

    pub fn is_multiline_jinja(&self) -> bool {
        self.token.token_type.is_jinja() && self.value.contains('\n')
    }

    pub fn formatting_disabled(&self) -> bool {
        !self.formatting_disabled.is_empty()
    }
}

/// Owns every Node created while a query is lexed and formatted.
#[derive(Debug, Default)]
pub struct NodeArena {
    nodes: Vec<Node>,
}

impl NodeArena {
    pub fn new() -> Self {
        NodeArena::default()
    }

    pub fn alloc(&mut self, node: Node) -> NodeId {
        self.nodes.push(node);
        NodeId((self.nodes.len() - 1) as u32)
    }

    pub fn get(&self, id: NodeId) -> &Node {
        &self.nodes[id.0 as usize]
    }

    pub fn get_mut(&mut self, id: NodeId) -> &mut Node {
        &mut self.nodes[id.0 as usize]
    }

    /// Returns the node holding the token of `prev_node`, unless `prev_node`
    /// is a newline or jinja statement, in which case it recurses. The second
    /// element is True if any node was skipped.
    pub fn previous_token(&self, prev_node: Option<NodeId>) -> (Option<NodeId>, bool) {
        let mut current = prev_node;
        let mut skipped = false;
        while let Some(id) = current {
            let node = self.get(id);
            if node.token.token_type.does_not_set_prev_sql_context() {
                skipped = true;
                current = node.previous_node;
            } else {
                return (Some(id), skipped);
            }
        }
        (None, skipped)
    }

    /// Like [`NodeArena::previous_token`], but returns the token itself.
    pub fn previous_token_of(&self, prev_node: Option<NodeId>) -> (Option<&Token>, bool) {
        let (id, skipped) = self.previous_token(prev_node);
        (id.map(|i| &self.get(i).token), skipped)
    }

    /// Node is an opening square bracket ("[") that follows a token that could
    /// be a name. Alternatively, node is an open paren ("(") that follows a
    /// closing angle bracket.
    pub fn is_bracket_operator(&self, id: NodeId) -> bool {
        let node = self.get(id);
        if node.token.token_type != TokenType::BracketOpen {
            return false;
        }
        let (prev_token, _) = self.previous_token_of(node.previous_node);
        let Some(prev_token) = prev_token else {
            return false;
        };
        if node.value == "[" {
            matches!(
                prev_token.token_type,
                TokenType::Name | TokenType::QuotedName | TokenType::BracketClose
            )
        } else {
            // BQ struct literals have parens that follow closing angle brackets
            node.value == "("
                && prev_token.token_type == TokenType::BracketClose
                && prev_token.token.contains('>')
        }
    }

    pub fn is_operator(&self, id: NodeId) -> bool {
        let node = self.get(id);
        node.token.token_type.is_always_operator()
            || self.is_multiplication_star(id)
            || self.is_bracket_operator(id)
    }

    /// A lexed TokenType::Star token can be the "all fields" shorthand or the
    /// multiplication operator. Returns true iff this Node is a multiplication
    /// operator.
    pub fn is_multiplication_star(&self, id: NodeId) -> bool {
        let node = self.get(id);
        if node.token.token_type != TokenType::Star {
            return false;
        }
        let (prev_token, _) = self.previous_token_of(node.previous_node);
        match prev_token {
            None => false,
            Some(prev_token) => !matches!(
                prev_token.token_type,
                TokenType::UntermKeyword | TokenType::Comma | TokenType::Dot
            ),
        }
    }

    /// True if this node has a preceding "between" operator at the same depth.
    pub fn has_preceding_between_operator(&self, id: NodeId) -> bool {
        let depth = self.get(id).depth();
        let mut prev = self
            .get(id)
            .previous_node
            .and_then(|p| self.get(p).previous_node);
        while let Some(p) = prev {
            let node = self.get(p);
            if node.depth() < depth {
                break;
            }
            if node.depth() == depth && node.is_the_between_operator() {
                return true;
            } else if node.depth() == depth && node.is_boolean_operator() {
                break;
            } else {
                prev = node.previous_node;
            }
        }
        false
    }

    /// True if this node is a BOOLEAN_OPERATOR with the value "and"
    /// immediately following a "between" operator.
    pub fn is_the_and_after_the_between_operator(&self, id: NodeId) -> bool {
        let node = self.get(id);
        if !node.is_boolean_operator() || node.value != "and" {
            false
        } else {
            self.has_preceding_between_operator(id)
        }
    }
}
