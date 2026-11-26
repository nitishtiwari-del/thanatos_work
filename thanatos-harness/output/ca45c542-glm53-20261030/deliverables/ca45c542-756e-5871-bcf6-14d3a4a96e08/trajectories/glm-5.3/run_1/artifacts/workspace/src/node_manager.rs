//! Creates nodes from tokens, calculating their depth and whitespace.

use crate::analyzer::char_pos;
use crate::exception::SqlfmtError;
use crate::line::Line;
use crate::node::{Node, NodeId, NodeTable};
use crate::tokens::{Token, TokenType};

/// Creates nodes, computing their depth and prefix.
pub struct NodeManager {
    case_sensitive_names: bool,
}

impl NodeManager {
    pub fn new(case_sensitive_names: bool) -> Self {
        Self {
            case_sensitive_names,
        }
    }

    /// Creates a node from a token.  For the node to be properly formatted,
    /// the call must also include the id of the previous node in the query
    /// (either on the same or a previous line), unless it is the first node
    /// in the query.
    ///
    /// The node's depth and whitespace are calculated when it is created.
    /// Node values are lowercased if they are simple names, keywords, or
    /// statements.
    pub fn create_node(
        &self,
        table: &mut NodeTable,
        source: &str,
        token: Token,
        previous_node: Option<NodeId>,
    ) -> Result<NodeId, SqlfmtError> {
        let (open_brackets, open_jinja_blocks) =
            self.open_brackets(table, source, &token, previous_node)?;
        let formatting_disabled = self.disable_formatting(table, &token, previous_node);
        let (prefix, value) = if !formatting_disabled.is_empty() {
            (token.prefix.clone(), token.token.clone())
        } else {
            let (prev_token, extra_whitespace) = table.get_previous_token(previous_node);
            let prefix = self.whitespace(&token, prev_token.as_ref(), extra_whitespace);
            let value = self.standardize_value(&token);
            (prefix, value)
        };

        Ok(table.push(Node::new(
            token,
            previous_node,
            prefix,
            value,
            open_brackets,
            open_jinja_blocks,
            formatting_disabled,
        )))
    }

    /// Raises an error if `token` is a closing bracket that does not match
    /// the token in the `last_bracket` node.
    fn raise_on_mismatched_bracket(
        &self,
        source: &str,
        token: &Token,
        last_bracket_value: &str,
        last_bracket_type: TokenType,
        last_bracket_spos: usize,
    ) -> Result<(), SqlfmtError> {
        let expected = match last_bracket_value.to_lowercase().as_str() {
            "{" => Some("}"),
            "(" => Some(")"),
            "[" => Some("]"),
            "case" => Some("end"),
            "array<" => Some(">"),
            "map<" => Some(">"),
            "table<" => Some(">"),
            "struct<" => Some(">"),
            _ => None,
        };
        let matching = expected.filter(|_| {
            matches!(
                last_bracket_type,
                TokenType::BracketOpen | TokenType::StatementStart
            )
        });
        let brackets_match = matching
            .map(|expected| expected == token.token.to_lowercase())
            .unwrap_or(false);
        if !brackets_match {
            return Err(SqlfmtError::Bracket(format!(
                "Closing bracket '{}' found at {} does not match last opened bracket '{}' found \
                 at {}.",
                token.token,
                char_pos(source, token.spos),
                last_bracket_value,
                char_pos(source, last_bracket_spos)
            )));
        }
        Ok(())
    }

    /// Compares the value of token to the start_tag to determine whether
    /// token closes start_tag.
    fn raise_on_mismatched_jinja_tags(
        &self,
        source: &str,
        token: &Token,
        start_tag_value: &str,
        start_tag_spos: usize,
    ) -> Result<(), SqlfmtError> {
        let token_lower = token.token.to_lowercase();
        let matched = if token_lower.contains("endif") {
            ["if", "elif", "else"]
                .iter()
                .any(|s| start_tag_value.contains(s))
        } else if token_lower.contains("endfor") {
            ["for", "else"].iter().any(|s| start_tag_value.contains(s))
        } else {
            let end_text: String = token_lower
                .chars()
                .filter(|c| !"{}%-".contains(*c) && !c.is_whitespace())
                .collect();
            let start_value = end_text.replace("end", "");
            start_tag_value.contains(&start_value)
        };
        if !matched {
            return Err(SqlfmtError::Bracket(format!(
                "Closing jinja tag '{}' found at pos {} does not match last opened tag '{}' \
                 found at pos {}.",
                token.token,
                char_pos(source, token.spos),
                start_tag_value,
                char_pos(source, start_tag_spos)
            )));
        }
        Ok(())
    }

    /// Uses the previous node and the contents of the current token to
    /// compute the depth of the new node.  Returns the open brackets and the
    /// open jinja blocks.
    fn open_brackets(
        &self,
        table: &mut NodeTable,
        source: &str,
        token: &Token,
        previous_node: Option<NodeId>,
    ) -> Result<(Vec<NodeId>, Vec<NodeId>), SqlfmtError> {
        let mut open_brackets;
        let mut open_jinja_blocks;

        match previous_node {
            None => {
                open_brackets = Vec::new();
                open_jinja_blocks = Vec::new();
            }
            Some(prev) => {
                let prev_node = table.get(prev);
                open_brackets = prev_node.open_brackets.clone();
                open_jinja_blocks = prev_node.open_jinja_blocks.clone();
                // add the previous node to the list of open brackets or
                // jinja blocks
                if table.is_unterm_keyword(prev) || table.is_opening_bracket(prev) {
                    open_brackets.push(prev);
                } else if table.is_opening_jinja_block(prev) {
                    open_jinja_blocks.push(prev);
                }
            }
        }

        // if the token should reduce the depth of the node, pop the last
        // item(s) off open_brackets or open_jinja_blocks
        match token.token_type {
            TokenType::UntermKeyword | TokenType::SetOperator => {
                if matches!(open_brackets.last(), Some(&b) if table.is_unterm_keyword(b)) {
                    open_brackets.pop();
                }
            }
            TokenType::BracketClose | TokenType::StatementEnd => {
                let last_bracket = open_brackets.pop();
                let last_bracket = match last_bracket {
                    Some(b) if table.is_unterm_keyword(b) => open_brackets.pop(),
                    other => other,
                };
                match last_bracket {
                    None => {
                        return Err(SqlfmtError::Bracket(format!(
                            "Closing bracket '{}' found at {} before bracket was opened.",
                            token.token,
                            char_pos(source, token.spos)
                        )));
                    }
                    Some(b) => {
                        let (value, spos, token_type) = {
                            let node = table.get(b);
                            (node.value.clone(), node.token.spos, node.token.token_type)
                        };
                        self.raise_on_mismatched_bracket(source, token, &value, token_type, spos)?;
                    }
                }
            }
            TokenType::JinjaBlockEnd => match open_jinja_blocks.pop() {
                None => {
                    return Err(SqlfmtError::Bracket(format!(
                        "Closing bracket '{}' found at {} before bracket was opened.",
                        token.token,
                        char_pos(source, token.spos)
                    )));
                }
                Some(start_tag) => {
                    let (value, spos) = {
                        let node = table.get(start_tag);
                        (node.value.clone(), node.token.spos)
                    };
                    self.raise_on_mismatched_jinja_tags(source, token, &value, spos)?;
                }
            },
            // if we hit a semicolon, reset open_brackets, since we're about to
            // start a new query
            TokenType::Semicolon => open_brackets = Vec::new(),
            _ => {}
        }

        Ok((open_brackets, open_jinja_blocks))
    }

    /// Returns the proper whitespace before the token literal, to be set as
    /// the prefix of the node.
    fn whitespace(
        &self,
        token: &Token,
        previous_token: Option<&Token>,
        extra_whitespace: bool,
    ) -> String {
        const NO_SPACE: &str = "";
        const SPACE: &str = " ";

        // tokens that are never preceded by a space
        if token.token_type.is_never_preceded_by_space() {
            return NO_SPACE.to_owned();
        }
        let prev_type = previous_token.map(|t| t.token_type);
        // no spaces after an open bracket or a cast operator (::)
        if matches!(
            prev_type,
            Some(TokenType::BracketOpen | TokenType::DoubleColon)
        ) {
            return NO_SPACE.to_owned();
        }
        // always a space before a keyword
        if token
            .token_type
            .is_preceded_by_space_except_after_open_bracket()
        {
            return SPACE.to_owned();
        }
        // names preceded by dots or colons are namespaced identifiers
        if token.token_type.is_possible_name()
            && matches!(prev_type, Some(TokenType::Dot | TokenType::Colon))
        {
            return NO_SPACE.to_owned();
        }
        // numbers preceded by colons are simple slices
        if token.token_type == TokenType::Number && prev_type == Some(TokenType::Colon) {
            return NO_SPACE.to_owned();
        }
        // open brackets that contain `<` are bq type definitions like
        // `array<` in `array<int64>` and require a space, unless the
        // preceding token is also an open bracket
        if token.token_type == TokenType::BracketOpen && token.token.contains('<') {
            if prev_type.is_some_and(|t| t != TokenType::BracketOpen) {
                return SPACE.to_owned();
            }
            return NO_SPACE.to_owned();
        }
        // open brackets that follow names are function calls or array
        // indexes; open brackets that follow closing brackets are array
        // indexes; open brackets that follow open brackets are just nested
        // brackets.
        if token.token_type == TokenType::BracketOpen
            && matches!(
                prev_type,
                Some(
                    TokenType::Name
                        | TokenType::QuotedName
                        | TokenType::BracketOpen
                        | TokenType::BracketClose
                )
            )
        {
            return NO_SPACE.to_owned();
        }
        // open square brackets that follow colons are escaped databricks
        // variant cols
        if token.token_type == TokenType::BracketOpen
            && token.token == "["
            && prev_type == Some(TokenType::Colon)
        {
            return NO_SPACE.to_owned();
        }
        // need a space before any other open bracket
        if token.token_type == TokenType::BracketOpen {
            return SPACE.to_owned();
        }
        // we don't know what a jinja expression will evaluate to, so we have
        // to respect the original text
        if token.token_type.is_jinja() {
            if !token.prefix.is_empty() || extra_whitespace {
                return SPACE.to_owned();
            }
            return NO_SPACE.to_owned();
        }
        if prev_type == Some(TokenType::JinjaExpression) {
            if !token.prefix.is_empty() || extra_whitespace {
                return SPACE.to_owned();
            }
            return NO_SPACE.to_owned();
        }
        SPACE.to_owned()
    }

    /// Tokens that are words (not symbols) and aren't jinja or comments are
    /// lowercased and have any internal whitespace replaced with a single
    /// space.
    fn standardize_value(&self, token: &Token) -> String {
        if token.token_type.is_always_lowercased() {
            token
                .token
                .to_lowercase()
                .split_whitespace()
                .collect::<Vec<_>>()
                .join(" ")
        } else if token.token_type == TokenType::Name && !self.case_sensitive_names {
            token.token.to_lowercase()
        } else {
            token.token.clone()
        }
    }

    /// Manages the formatting_disabled property for the node to be created
    /// from the token and previous node.
    fn disable_formatting(
        &self,
        table: &NodeTable,
        token: &Token,
        previous_node: Option<NodeId>,
    ) -> Vec<TokenType> {
        let mut formatting_disabled = match previous_node {
            Some(prev) => table.get(prev).formatting_disabled.clone(),
            None => Vec::new(),
        };

        if matches!(token.token_type, TokenType::FmtOff | TokenType::Data) {
            formatting_disabled.push(token.token_type);
        }

        if !formatting_disabled.is_empty() {
            if let Some(prev) = previous_node {
                let prev_type = table.get(prev).token.token_type;
                if matches!(prev_type, TokenType::FmtOn | TokenType::Data) {
                    formatting_disabled.pop();
                }
            }
        }

        formatting_disabled
    }

    /// Creates a new NEWLINE token and appends it to the end of line.
    pub fn append_newline(
        &self,
        table: &mut NodeTable,
        source: &str,
        line: &mut Line,
    ) -> Result<(), SqlfmtError> {
        let mut previous_node: Option<NodeId> = None;
        let mut previous_token: Option<Token> = None;
        if let Some(last) = line.nodes.last() {
            previous_node = Some(*last);
            previous_token = Some(table.get(*last).token.clone());
        } else if let Some(prev) = line.previous_node {
            previous_node = Some(prev);
            previous_token = Some(table.get(prev).token.clone());
        }

        let spos = previous_token.as_ref().map_or(0, |t| t.epos);

        let nl = Token {
            token_type: TokenType::Newline,
            prefix: String::new(),
            token: "\n".to_owned(),
            spos,
            epos: spos,
        };

        let node = self.create_node(table, source, nl, previous_node)?;
        line.nodes.push(node);
        Ok(())
    }
}
