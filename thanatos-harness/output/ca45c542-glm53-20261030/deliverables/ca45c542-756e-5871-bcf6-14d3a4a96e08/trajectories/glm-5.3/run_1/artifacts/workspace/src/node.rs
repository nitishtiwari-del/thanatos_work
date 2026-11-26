//! A Node wraps a lexed Token, and adds calculated properties that
//! simplify formatting.

use crate::tokens::{Token, TokenType};

/// The id of a node in the node table.
pub type NodeId = usize;

/// A node, with the ids of the nodes that precede it and the nodes that open
/// brackets or jinja blocks around it.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Node {
    pub token: Token,
    pub previous_node: Option<NodeId>,
    pub prefix: String,
    pub value: String,
    pub open_brackets: Vec<NodeId>,
    pub open_jinja_blocks: Vec<NodeId>,
    /// The types of the tokens that disable formatting for this node.
    pub formatting_disabled: Vec<TokenType>,
}

impl Node {
    pub fn new(
        token: Token,
        previous_node: Option<NodeId>,
        prefix: String,
        value: String,
        open_brackets: Vec<NodeId>,
        open_jinja_blocks: Vec<NodeId>,
        formatting_disabled: Vec<TokenType>,
    ) -> Self {
        Self {
            token,
            previous_node,
            prefix,
            value,
            open_brackets,
            open_jinja_blocks,
            formatting_disabled,
        }
    }

    /// The formatted text of this node, including its prefix.
    pub fn rendered(&self) -> String {
        format!("{}{}", self.prefix, self.value)
    }

    /// The depth of a node is a key characteristic that determines its
    /// indentation in the formatted query.  We use a pair to track SQL and
    /// jinja depth separately, since SQL depth can change within jinja
    /// blocks.
    pub fn depth(&self) -> (usize, usize) {
        (self.open_brackets.len(), self.open_jinja_blocks.len())
    }
}

/// The table of nodes for a query.  Nodes reference each other by id, which
/// lets lines, segments, and the formatter share and mutate the same nodes.
#[derive(Debug, Default, Clone)]
pub struct NodeTable {
    pub nodes: Vec<Node>,
}

impl NodeTable {
    pub fn new() -> Self {
        Self::default()
    }

    pub fn clear(&mut self) {
        self.nodes.clear();
    }

    pub fn get(&self, id: NodeId) -> &Node {
        &self.nodes[id]
    }

    pub fn get_mut(&mut self, id: NodeId) -> &mut Node {
        &mut self.nodes[id]
    }

    pub fn push(&mut self, node: Node) -> NodeId {
        self.nodes.push(node);
        self.nodes.len() - 1
    }

    /// Returns the token of the previous node, unless that node is a newline
    /// or a jinja statement, in which case it recurses.
    pub fn get_previous_token(&self, id: Option<NodeId>) -> (Option<Token>, bool) {
        match id {
            None => (None, false),
            Some(id) => {
                let node = self.get(id);
                if node.token.token_type.does_not_set_prev_sql_context() {
                    let (prev, _) = self.get_previous_token(node.previous_node);
                    (prev, true)
                } else {
                    (Some(node.token.clone()), false)
                }
            }
        }
    }

    pub fn is_unterm_keyword(&self, id: NodeId) -> bool {
        self.get(id).token.token_type == TokenType::UntermKeyword
    }

    pub fn is_comma(&self, id: NodeId) -> bool {
        self.get(id).token.token_type == TokenType::Comma
    }

    pub fn divides_queries(&self, id: NodeId) -> bool {
        self.get(id).token.token_type.divides_queries()
    }

    pub fn is_opening_bracket(&self, id: NodeId) -> bool {
        self.get(id).token.token_type.is_opening_bracket()
    }

    pub fn is_closing_bracket(&self, id: NodeId) -> bool {
        matches!(
            self.get(id).token.token_type,
            TokenType::BracketClose | TokenType::StatementEnd
        )
    }

    pub fn is_opening_jinja_block(&self, id: NodeId) -> bool {
        matches!(
            self.get(id).token.token_type,
            TokenType::JinjaBlockStart | TokenType::JinjaBlockKeyword
        )
    }

    pub fn is_jinja(&self, id: NodeId) -> bool {
        self.get(id).token.token_type.is_jinja()
    }

    pub fn is_closing_jinja_block(&self, id: NodeId) -> bool {
        self.get(id).token.token_type == TokenType::JinjaBlockEnd
    }

    pub fn is_jinja_block_keyword(&self, id: NodeId) -> bool {
        self.get(id).token.token_type == TokenType::JinjaBlockKeyword
    }

    pub fn is_jinja_statement(&self, id: NodeId) -> bool {
        self.get(id).token.token_type.is_jinja_statement()
    }

    pub fn is_newline(&self, id: NodeId) -> bool {
        self.get(id).token.token_type == TokenType::Newline
    }

    pub fn is_multiline_jinja(&self, id: NodeId) -> bool {
        let node = self.get(id);
        node.token.token_type.is_jinja() && node.value.contains('\n')
    }

    pub fn is_boolean_operator(&self, id: NodeId) -> bool {
        self.get(id).token.token_type == TokenType::BooleanOperator
    }

    pub fn is_formatting_disabled(&self, id: NodeId) -> bool {
        !self.get(id).formatting_disabled.is_empty()
    }

    /// A node is a bracket operator if it is an opening square bracket that
    /// follows a token that could be a name, or an open paren that follows a
    /// closing angle bracket.
    pub fn is_bracket_operator(&self, id: NodeId) -> bool {
        let node = self.get(id);
        if node.token.token_type != TokenType::BracketOpen {
            return false;
        }
        let (prev_token, _) = self.get_previous_token(node.previous_node);
        match prev_token {
            None => false,
            Some(prev_token) => {
                if node.value == "[" {
                    matches!(
                        prev_token.token_type,
                        TokenType::Name | TokenType::QuotedName | TokenType::BracketClose
                    )
                } else {
                    // BQ struct literals have parens that follow closing
                    // angle brackets
                    node.value == "("
                        && prev_token.token_type == TokenType::BracketClose
                        && prev_token.token.contains('>')
                }
            }
        }
    }

    pub fn is_operator(&self, id: NodeId) -> bool {
        self.get(id).token.token_type.is_always_operator()
            || self.is_multiplication_star(id)
            || self.is_bracket_operator(id)
    }

    /// A lexed star can be the "all fields" shorthand or the multiplication
    /// operator.  Returns true iff this node is a multiplication operator.
    pub fn is_multiplication_star(&self, id: NodeId) -> bool {
        let node = self.get(id);
        if node.token.token_type != TokenType::Star {
            return false;
        }
        let (prev_token, _) = self.get_previous_token(node.previous_node);
        match prev_token {
            None => false,
            Some(prev_token) => !matches!(
                prev_token.token_type,
                TokenType::UntermKeyword | TokenType::Comma | TokenType::Dot
            ),
        }
    }

    /// True if this node is a WORD_OPERATOR with the value "between".
    pub fn is_the_between_operator(&self, id: NodeId) -> bool {
        let node = self.get(id);
        node.token.token_type == TokenType::WordOperator && node.value == "between"
    }

    /// True if this node has a preceding "between" operator at the same depth.
    pub fn has_preceding_between_operator(&self, id: NodeId) -> bool {
        let depth = self.get(id).depth();
        let mut prev = match self.get(id).previous_node {
            Some(p) => self.get(p).previous_node,
            None => None,
        };
        while let Some(p) = prev {
            let node_depth = self.get(p).depth();
            if node_depth < depth {
                break;
            }
            if node_depth == depth {
                if self.is_the_between_operator(p) {
                    return true;
                }
                if self.is_boolean_operator(p) {
                    break;
                }
            }
            prev = self.get(p).previous_node;
        }
        false
    }

    /// True if this node is a BOOLEAN_OPERATOR with the value "and"
    /// immediately following a "between" operator.
    pub fn is_the_and_after_the_between_operator(&self, id: NodeId) -> bool {
        if !self.is_boolean_operator(id) || self.get(id).value != "and" {
            return false;
        }
        self.has_preceding_between_operator(id)
    }

    /// The length of the printed node, including prefix whitespace.
    pub fn len(&self, id: NodeId) -> usize {
        self.get(id).rendered().chars().count()
    }
}
