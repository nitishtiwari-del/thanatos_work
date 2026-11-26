//! Tokens are the basic elements of SQL syntax; we only care about a small
//! number of token types, which correspond to query structure and therefore
//! formatting.

use std::fmt;

#[derive(Clone, Copy, Debug, PartialEq, Eq, Hash)]
pub enum TokenType {
    FmtOff,
    FmtOn,
    Data,
    /// `{% ... %}`
    JinjaStatement,
    /// `{{ ... }}`
    JinjaExpression,
    /// `{% if ... %}`
    JinjaBlockStart,
    /// `{% endif %}`
    JinjaBlockEnd,
    /// `{% else %}`
    JinjaBlockKeyword,
    QuotedName,
    Comment,
    CommentStart,
    CommentEnd,
    Semicolon,
    StatementStart,
    StatementEnd,
    Star,
    Number,
    BracketOpen,
    BracketClose,
    DoubleColon,
    Colon,
    Operator,
    WordOperator,
    On,
    BooleanOperator,
    Comma,
    Dot,
    Newline,
    /// Unterminated keyword
    UntermKeyword,
    SetOperator,
    Name,
}

impl TokenType {
    pub fn is_jinja_statement(self) -> bool {
        matches!(
            self,
            TokenType::JinjaStatement
                | TokenType::JinjaBlockStart
                | TokenType::JinjaBlockKeyword
                | TokenType::JinjaBlockEnd
        )
    }

    pub fn is_jinja(self) -> bool {
        self.is_jinja_statement() || self == TokenType::JinjaExpression
    }

    pub fn is_opening_bracket(self) -> bool {
        matches!(self, TokenType::BracketOpen | TokenType::StatementStart)
    }

    pub fn divides_queries(self) -> bool {
        matches!(self, TokenType::Semicolon | TokenType::SetOperator)
    }

    pub fn does_not_set_prev_sql_context(self) -> bool {
        self.is_jinja_statement() || self == TokenType::Newline
    }

    pub fn is_always_operator(self) -> bool {
        matches!(
            self,
            TokenType::Operator
                | TokenType::WordOperator
                | TokenType::On
                | TokenType::BooleanOperator
                | TokenType::DoubleColon
                | TokenType::Semicolon
        )
    }

    pub fn is_never_preceded_by_space(self) -> bool {
        matches!(
            self,
            TokenType::BracketClose
                | TokenType::Colon
                | TokenType::DoubleColon
                | TokenType::Comma
                | TokenType::Dot
                | TokenType::Newline
        )
    }

    pub fn is_preceded_by_space_except_after_open_bracket(self) -> bool {
        matches!(
            self,
            TokenType::UntermKeyword
                | TokenType::StatementStart
                | TokenType::StatementEnd
                | TokenType::WordOperator
                | TokenType::BooleanOperator
                | TokenType::On
        )
    }

    pub fn is_possible_name(self) -> bool {
        matches!(
            self,
            TokenType::QuotedName | TokenType::Name | TokenType::Star | TokenType::JinjaExpression
        )
    }

    pub fn is_always_lowercased(self) -> bool {
        matches!(
            self,
            TokenType::UntermKeyword
                | TokenType::BracketOpen
                | TokenType::StatementStart
                | TokenType::StatementEnd
                | TokenType::WordOperator
                | TokenType::On
                | TokenType::BooleanOperator
                | TokenType::SetOperator
                | TokenType::Number
        )
    }

    pub fn is_equivalent_in_output(self) -> bool {
        !matches!(self, TokenType::Newline | TokenType::Comment)
    }

    fn name(self) -> &'static str {
        match self {
            TokenType::FmtOff => "FMT_OFF",
            TokenType::FmtOn => "FMT_ON",
            TokenType::Data => "DATA",
            TokenType::JinjaStatement => "JINJA_STATEMENT",
            TokenType::JinjaExpression => "JINJA_EXPRESSION",
            TokenType::JinjaBlockStart => "JINJA_BLOCK_START",
            TokenType::JinjaBlockEnd => "JINJA_BLOCK_END",
            TokenType::JinjaBlockKeyword => "JINJA_BLOCK_KEYWORD",
            TokenType::QuotedName => "QUOTED_NAME",
            TokenType::Comment => "COMMENT",
            TokenType::CommentStart => "COMMENT_START",
            TokenType::CommentEnd => "COMMENT_END",
            TokenType::Semicolon => "SEMICOLON",
            TokenType::StatementStart => "STATEMENT_START",
            TokenType::StatementEnd => "STATEMENT_END",
            TokenType::Star => "STAR",
            TokenType::Number => "NUMBER",
            TokenType::BracketOpen => "BRACKET_OPEN",
            TokenType::BracketClose => "BRACKET_CLOSE",
            TokenType::DoubleColon => "DOUBLE_COLON",
            TokenType::Colon => "COLON",
            TokenType::Operator => "OPERATOR",
            TokenType::WordOperator => "WORD_OPERATOR",
            TokenType::On => "ON",
            TokenType::BooleanOperator => "BOOLEAN_OPERATOR",
            TokenType::Comma => "COMMA",
            TokenType::Dot => "DOT",
            TokenType::Newline => "NEWLINE",
            TokenType::UntermKeyword => "UNTERM_KEYWORD",
            TokenType::SetOperator => "SET_OPERATOR",
            TokenType::Name => "NAME",
        }
    }
}

impl fmt::Display for TokenType {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        write!(f, "TokenType.{}", self.name())
    }
}

/// Representation of a syntactic element. Tokens always reference their
/// position in the source query (as byte offsets), and contain the text of
/// the element and the whitespace that preceded it.
#[derive(Clone, Debug, PartialEq, Eq)]
pub struct Token {
    pub token_type: TokenType,
    pub prefix: String,
    pub token: String,
    pub spos: usize,
    pub epos: usize,
}

impl Token {
    pub fn new(
        token_type: TokenType,
        prefix: impl Into<String>,
        token: impl Into<String>,
        spos: usize,
        epos: usize,
    ) -> Self {
        Token {
            token_type,
            prefix: prefix.into(),
            token: token.into(),
            spos,
            epos,
        }
    }

    /// Constructs a Token based on a regex match in a source string, and a type.
    pub fn from_match(source_string: &str, m: &crate::rule::Match, token_type: TokenType) -> Self {
        let pos = m.start;
        let (spos, epos) = m.group;
        Token {
            token_type,
            prefix: source_string[pos..spos].to_string(),
            token: source_string[spos..epos].to_string(),
            spos: pos,
            epos,
        }
    }
}
