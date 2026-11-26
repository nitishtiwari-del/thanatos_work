//! Creates nodes from tokens, which is where most of the formatting of an
//! individual token happens.

use crate::error::{bracket_error, Result};
use crate::line::Line;
use crate::node::{Node, NodeArena, NodeId};
use crate::pyutil::{is_python_space, py_split_whitespace};
use crate::tokens::{Token, TokenType};

const NO_SPACE: &str = "";
const SPACE: &str = " ";

#[derive(Clone, Copy, Debug)]
pub struct NodeManager {
    pub case_sensitive_names: bool,
}

impl NodeManager {
    pub fn new(case_sensitive_names: bool) -> Self {
        NodeManager {
            case_sensitive_names,
        }
    }

    /// Create a Node from a Token. For the Node to be properly formatted, the
    /// call must also include a reference to the previous Node in the query
    /// (either on the same or previous Line), unless it is the first Node in
    /// the query.
    ///
    /// The Node's depth and whitespace are calculated when it is created (this
    /// does most of the formatting of the Node). Node values are lowercased if
    /// they are simple names, keywords, or statements.
    pub fn create_node(
        &self,
        arena: &mut NodeArena,
        token: Token,
        previous_node: Option<NodeId>,
    ) -> Result<NodeId> {
        let (open_brackets, open_jinja_blocks) =
            self.open_brackets(arena, &token, previous_node)?;
        let formatting_disabled = self.disable_formatting(arena, &token, previous_node);
        let (prefix, value) = if !formatting_disabled.is_empty() {
            (token.prefix.clone(), token.token.clone())
        } else {
            let (prev_token, extra_whitespace) = arena.previous_token_of(previous_node);
            (
                self.whitespace(&token, prev_token, extra_whitespace)
                    .to_string(),
                self.standardize_value(&token),
            )
        };

        Ok(arena.alloc(Node {
            token,
            previous_node,
            prefix,
            value,
            open_brackets,
            open_jinja_blocks,
            formatting_disabled,
        }))
    }

    /// Raise a bracket error if token is a closing bracket, but it does not
    /// match the token in the last_bracket node.
    fn raise_on_mismatched_bracket(
        &self,
        arena: &NodeArena,
        token: &Token,
        last_bracket: NodeId,
    ) -> Result<()> {
        let last_bracket = arena.get(last_bracket);
        let last_bracket_value = last_bracket.value.to_lowercase();
        let expected = match last_bracket_value.as_str() {
            "{" => Some("}"),
            "(" => Some(")"),
            "[" => Some("]"),
            "case" => Some("end"),
            "array<" | "map<" | "table<" | "struct<" => Some(">"),
            _ => None,
        };
        let matches = last_bracket.token.token_type.is_opening_bracket()
            && expected == Some(token.token.to_lowercase().as_str());
        if matches {
            Ok(())
        } else {
            bracket_error(format!(
                "Closing bracket '{}' found at {} does not match last opened bracket \
                 '{}' found at {}.",
                token.token, token.spos, last_bracket.value, last_bracket.token.spos
            ))
        }
    }

    /// Compare the value of token to the start_tag to determine whether token
    /// closes start_tag.
    fn raise_on_mismatched_jinja_tags(
        &self,
        arena: &NodeArena,
        token: &Token,
        start_tag: NodeId,
    ) -> Result<()> {
        let start_tag = arena.get(start_tag);
        let lowered = token.token.to_lowercase();
        let matches = if lowered.contains("endif") {
            ["if", "elif", "else"]
                .iter()
                .any(|s| start_tag.value.contains(s))
        } else if lowered.contains("endfor") {
            ["for", "else"].iter().any(|s| start_tag.value.contains(s))
        } else {
            let end_text: String = lowered
                .chars()
                .filter(|c| !matches!(c, '{' | '}' | '%' | '-') && !is_python_space(*c))
                .collect();
            let start_value = end_text.replace("end", "");
            start_tag.value.contains(&start_value)
        };
        if matches {
            Ok(())
        } else {
            bracket_error(format!(
                "Closing jinja tag '{}' found at pos {} does not match last opened \
                 tag '{}' found at pos {}.",
                token.token, token.spos, start_tag.value, start_tag.token.spos
            ))
        }
    }

    /// Uses the previous_node and the contents of the current token to compute
    /// the depth of the new node. Returns the open brackets and open jinja
    /// blocks for the new node.
    #[allow(clippy::type_complexity)]
    fn open_brackets(
        &self,
        arena: &NodeArena,
        token: &Token,
        previous_node: Option<NodeId>,
    ) -> Result<(Vec<NodeId>, Vec<NodeId>)> {
        let mut open_brackets: Vec<NodeId> = Vec::new();
        let mut open_jinja_blocks: Vec<NodeId> = Vec::new();

        if let Some(prev_id) = previous_node {
            let prev = arena.get(prev_id);
            open_brackets = prev.open_brackets.clone();
            open_jinja_blocks = prev.open_jinja_blocks.clone();

            // add the previous node to the list of open brackets or jinja blocks
            if prev.is_unterm_keyword() || prev.is_opening_bracket() {
                open_brackets.push(prev_id);
            } else if prev.is_opening_jinja_block() {
                open_jinja_blocks.push(prev_id);
            }
        }

        // if the token should reduce the depth of the node, pop the last
        // item(s) off open_brackets or open_jinja_blocks
        match token.token_type {
            TokenType::UntermKeyword | TokenType::SetOperator => {
                if open_brackets
                    .last()
                    .is_some_and(|b| arena.get(*b).is_unterm_keyword())
                {
                    open_brackets.pop();
                }
            }
            TokenType::BracketClose | TokenType::StatementEnd => {
                let mut last_bracket = match open_brackets.pop() {
                    Some(b) => b,
                    None => {
                        return bracket_error(format!(
                            "Closing bracket '{}' found at {} before bracket was opened.",
                            token.token, token.spos
                        ))
                    }
                };
                if arena.get(last_bracket).is_unterm_keyword() {
                    last_bracket = match open_brackets.pop() {
                        Some(b) => b,
                        None => {
                            return bracket_error(format!(
                                "Closing bracket '{}' found at {} before bracket was opened.",
                                token.token, token.spos
                            ))
                        }
                    };
                }
                self.raise_on_mismatched_bracket(arena, token, last_bracket)?;
            }
            TokenType::JinjaBlockEnd => match open_jinja_blocks.pop() {
                Some(start_tag) => self.raise_on_mismatched_jinja_tags(arena, token, start_tag)?,
                None => {
                    return bracket_error(format!(
                        "Closing bracket '{}' found at {} before bracket was opened.",
                        token.token, token.spos
                    ))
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
    /// the prefix of the Node.
    ///
    /// Most tokens should be prefixed by a simple space. Other cases are
    /// outlined below; the branches are kept separate, even where two of them
    /// produce the same prefix, because each documents a different case.
    #[allow(clippy::if_same_then_else)]
    fn whitespace(
        &self,
        token: &Token,
        previous_token: Option<&Token>,
        extra_whitespace: bool,
    ) -> &'static str {
        let prev_type = previous_token.map(|t| t.token_type);
        // tokens that are never preceded by a space
        if token.token_type.is_never_preceded_by_space() {
            NO_SPACE
        }
        // no spaces after an open bracket or a cast operator (::)
        else if matches!(
            prev_type,
            Some(TokenType::BracketOpen) | Some(TokenType::DoubleColon)
        ) {
            NO_SPACE
        }
        // always a space before a keyword
        else if token
            .token_type
            .is_preceded_by_space_except_after_open_bracket()
        {
            SPACE
        }
        // names preceded by dots or colons are namespaced identifiers. No space.
        else if token.token_type.is_possible_name()
            && matches!(prev_type, Some(TokenType::Dot) | Some(TokenType::Colon))
        {
            NO_SPACE
        }
        // numbers preceded by colons are simple slices. No Space
        else if token.token_type == TokenType::Number && prev_type == Some(TokenType::Colon) {
            NO_SPACE
        }
        // open brackets that contain `<` are bq type definitions like `array<`
        // in `array<int64>` and require a space, unless the preceding token is
        // also an open bracket
        else if token.token_type == TokenType::BracketOpen && token.token.contains('<') {
            if previous_token.is_some() && prev_type != Some(TokenType::BracketOpen) {
                SPACE
            } else {
                NO_SPACE
            }
        }
        // open brackets that follow names are function calls or array indexes.
        // open brackets that follow closing brackets are array indexes.
        // open brackets that follow open brackets are just nested brackets.
        // No Space.
        else if token.token_type == TokenType::BracketOpen
            && matches!(
                prev_type,
                Some(TokenType::Name)
                    | Some(TokenType::QuotedName)
                    | Some(TokenType::BracketOpen)
                    | Some(TokenType::BracketClose)
            )
        {
            NO_SPACE
        }
        // open square brackets that follow colons are escaped databricks
        // variant cols
        else if token.token_type == TokenType::BracketOpen
            && token.token == "["
            && prev_type == Some(TokenType::Colon)
        {
            NO_SPACE
        }
        // need a space before any other open bracket
        else if token.token_type == TokenType::BracketOpen {
            SPACE
        }
        // we don't know what a jinja expression will evaluate to, so we have
        // to respect the original text
        else if token.token_type.is_jinja() {
            if !token.prefix.is_empty() || extra_whitespace {
                SPACE
            } else {
                NO_SPACE
            }
        } else if prev_type == Some(TokenType::JinjaExpression) {
            if !token.prefix.is_empty() || extra_whitespace {
                SPACE
            } else {
                NO_SPACE
            }
        } else {
            SPACE
        }
    }

    /// Tokens that are words (not symbols) and aren't jinja or comments should
    /// be lowercased and have any internal whitespace replaced with a single
    /// space.
    fn standardize_value(&self, token: &Token) -> String {
        if token.token_type.is_always_lowercased() {
            py_split_whitespace(&token.token.to_lowercase())
                .collect::<Vec<_>>()
                .join(" ")
        } else if token.token_type == TokenType::Name && !self.case_sensitive_names {
            token.token.to_lowercase()
        } else {
            token.token.clone()
        }
    }

    /// Manage the formatting_disabled property for the node to be created from
    /// the token and previous node.
    fn disable_formatting(
        &self,
        arena: &NodeArena,
        token: &Token,
        previous_node: Option<NodeId>,
    ) -> Vec<Token> {
        let mut formatting_disabled = previous_node
            .map(|p| arena.get(p).formatting_disabled.clone())
            .unwrap_or_default();

        if matches!(token.token_type, TokenType::FmtOff | TokenType::Data) {
            formatting_disabled.push(token.clone());
        }

        if !formatting_disabled.is_empty()
            && previous_node.is_some_and(|p| {
                matches!(
                    arena.get(p).token.token_type,
                    TokenType::FmtOn | TokenType::Data
                )
            })
        {
            formatting_disabled.pop();
        }

        formatting_disabled
    }

    /// Create a new NEWLINE token and append it to the end of line.
    pub fn append_newline(&self, arena: &mut NodeArena, line: &mut Line) -> Result<()> {
        let previous_node = if !line.nodes.is_empty() {
            line.nodes.last().copied()
        } else {
            line.previous_node
        };

        let spos = previous_node
            .map(|p| arena.get(p).token.epos)
            .unwrap_or_default();

        let nl = Token::new(TokenType::Newline, "", "\n", spos, spos);
        let node = self.create_node(arena, nl, previous_node)?;
        line.nodes.push(node);
        Ok(())
    }
}
