//! Tokens are the basic elements of SQL syntax.

/// The type of a [`Token`].  We only care about a small number of token types,
/// which correspond to query structure and therefore formatting.
#[derive(Debug, Clone, Copy, PartialEq, Eq, Hash, PartialOrd, Ord)]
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
    /// An unterminated keyword.
    UntermKeyword,
    SetOperator,
    Name,
}

impl TokenType {
    pub fn is_jinja_statement(self) -> bool {
        matches!(
            self,
            Self::JinjaStatement
                | Self::JinjaBlockStart
                | Self::JinjaBlockKeyword
                | Self::JinjaBlockEnd
        )
    }

    pub fn is_jinja(self) -> bool {
        self.is_jinja_statement() || self == Self::JinjaExpression
    }

    pub fn is_opening_bracket(self) -> bool {
        matches!(self, Self::BracketOpen | Self::StatementStart)
    }

    pub fn divides_queries(self) -> bool {
        matches!(self, Self::Semicolon | Self::SetOperator)
    }

    pub fn does_not_set_prev_sql_context(self) -> bool {
        self.is_jinja_statement() || self == Self::Newline
    }

    pub fn is_always_operator(self) -> bool {
        matches!(
            self,
            Self::Operator
                | Self::WordOperator
                | Self::On
                | Self::BooleanOperator
                | Self::DoubleColon
                | Self::Semicolon
        )
    }

    pub fn is_never_preceded_by_space(self) -> bool {
        matches!(
            self,
            Self::BracketClose
                | Self::Colon
                | Self::DoubleColon
                | Self::Comma
                | Self::Dot
                | Self::Newline
        )
    }

    pub fn is_preceded_by_space_except_after_open_bracket(self) -> bool {
        matches!(
            self,
            Self::UntermKeyword
                | Self::StatementStart
                | Self::StatementEnd
                | Self::WordOperator
                | Self::BooleanOperator
                | Self::On
        )
    }

    pub fn is_possible_name(self) -> bool {
        matches!(
            self,
            Self::QuotedName | Self::Name | Self::Star | Self::JinjaExpression
        )
    }

    pub fn is_always_lowercased(self) -> bool {
        matches!(
            self,
            Self::UntermKeyword
                | Self::BracketOpen
                | Self::StatementStart
                | Self::StatementEnd
                | Self::WordOperator
                | Self::On
                | Self::BooleanOperator
                | Self::SetOperator
                | Self::Number
        )
    }

    pub fn is_equivalent_in_output(self) -> bool {
        !matches!(self, Self::Newline | Self::Comment)
    }
}

/// Representation of a syntactic element.  Tokens always reference their
/// position in the source query, and contain the full text of the line from
/// the source query.  Tokens are immutable, but some operations replace
/// tokens in order to update their type, prefix, or text in the formatted
/// result.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Token {
    pub token_type: TokenType,
    pub prefix: String,
    pub token: String,
    pub spos: usize,
    pub epos: usize,
}

impl Token {
    /// Constructs a token from a regex match in a source string, and a type.
    ///
    /// `match_start` is the start of the whole match, `spos`/`epos` delimit
    /// the token text (capturing group 1).
    pub fn from_match(
        token_type: TokenType,
        prefix: &str,
        token_text: &str,
        spos: usize,
        epos: usize,
    ) -> Self {
        Self {
            token_type,
            prefix: prefix.to_owned(),
            token: token_text.to_owned(),
            spos,
            epos,
        }
    }
}
