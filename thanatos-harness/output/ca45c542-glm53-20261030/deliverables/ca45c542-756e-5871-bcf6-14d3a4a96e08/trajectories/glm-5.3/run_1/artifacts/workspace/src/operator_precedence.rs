//! The precedence of operators, which determines the hierarchy of merging.

use std::sync::LazyLock;

use fancy_regex::Regex;

use crate::node::{NodeId, NodeTable};
use crate::tokens::TokenType as T;

/// Operators have a priority that determines a sort of hierarchy: if we
/// can't merge a whole run of operators, we increase the priority to create
/// shorter runs that can be merged.
#[derive(Debug, Clone, Copy, PartialEq, Eq, PartialOrd, Ord)]
pub enum OperatorPrecedence {
    DoubleColon,
    As,
    SquareBrackets,
    OtherTight,
    Exponent,
    Multiplication,
    Addition,
    Other,
    Membership,
    Comparators,
    Presence,
    BoolNot,
    BoolAnd,
    BoolOr,
    On,
}

/// The tiers of operator precedence that the merger uses, in ascending order
/// of precedence value.
pub fn tiers() -> Vec<OperatorPrecedence> {
    vec![
        OperatorPrecedence::OtherTight,
        OperatorPrecedence::Exponent,
        OperatorPrecedence::Multiplication,
        OperatorPrecedence::Other,
        OperatorPrecedence::Comparators,
        OperatorPrecedence::BoolNot,
        OperatorPrecedence::On,
    ]
}

impl OperatorPrecedence {
    /// The precedence of an operator node.
    pub fn from_node(table: &NodeTable, node: NodeId) -> Self {
        debug_assert!(
            table.is_operator(node),
            "internal error! node is not an operator"
        );
        let token_type = table.get(node).token.token_type;
        match token_type {
            T::DoubleColon => Self::DoubleColon,
            T::BracketOpen => Self::SquareBrackets,
            T::On => Self::On,
            T::Star => Self::Multiplication,
            T::BooleanOperator => Self::from_boolean(table, node),
            T::Operator => Self::from_operator(table, node),
            T::WordOperator => Self::from_word_operator(table, node),
            _ => Self::Other,
        }
    }

    fn from_operator(table: &NodeTable, node: NodeId) -> Self {
        let value = table.get(node).value.as_str();
        match value {
            "+" | "-" => Self::Addition,
            "/" | "%" | "%%" => Self::Multiplication,
            "^" => Self::Exponent,
            "=" | "==" | "!=" | "<>" | "<=" | ">=" | ">" | "<" => Self::Comparators,
            "~" | "~*" | "!~" | "!~*" | "~~" | "~~*" | "!~~" | "!~~*" => Self::Membership,
            _ => Self::Other,
        }
    }

    fn from_word_operator(table: &NodeTable, node: NodeId) -> Self {
        let value = &table.get(node).value;
        // as
        if WORD_OPERATOR_AS.iter().any(|prog| matches(prog, value)) {
            return Self::As;
        }
        // exclude, replace, except, over, within group, filter, using
        if WORD_OPERATOR_TIGHT.iter().any(|prog| matches(prog, value)) {
            return Self::OtherTight;
        }
        // (not )?between, in, like, similar to, rlike, regexp
        if WORD_OPERATOR_MEMBERSHIP
            .iter()
            .any(|prog| matches(prog, value))
        {
            return Self::Membership;
        }
        // is(not)?, isnull, notnull
        if WORD_OPERATOR_PRESENCE
            .iter()
            .any(|prog| matches(prog, value))
        {
            return Self::Presence;
        }
        Self::Other
    }

    fn from_boolean(table: &NodeTable, node: NodeId) -> Self {
        if table.is_the_and_after_the_between_operator(node) {
            return Self::OtherTight;
        }
        match table.get(node).value.as_str() {
            "and" => Self::BoolAnd,
            "or" => Self::BoolOr,
            "not" => Self::BoolNot,
            _ => Self::BoolAnd,
        }
    }
}

fn compile(pattern: &str) -> Regex {
    Regex::new(&format!("(?i){pattern}$")).expect("word operator pattern")
}

/// Matches a word operator value against a program, anchored at the start of
/// the value, the way the original program matches them.
fn matches(program: &Regex, value: &str) -> bool {
    program
        .is_match_input(fancy_regex::RegexInput::new(value).anchored(true))
        .unwrap_or(false)
}

/// The word operators that are treated as `as`.
static WORD_OPERATOR_AS: LazyLock<Vec<Regex>> = LazyLock::new(|| vec![compile(r"as")]);

/// The word operators that are tightly bound to the preceding line.
static WORD_OPERATOR_TIGHT: LazyLock<Vec<Regex>> = LazyLock::new(|| {
    [
        r"exclude",
        r"replace",
        r"except",
        r"over",
        r"within\s+group",
        r"filter",
        r"using",
    ]
    .iter()
    .map(|p| compile(p))
    .collect()
});

/// The membership word operators.
static WORD_OPERATOR_MEMBERSHIP: LazyLock<Vec<Regex>> = LazyLock::new(|| {
    [
        r"(not\s+)?between",
        r"(not\s+)?in",
        r"(not\s+)?i?like(\s+(any|all))?",
        r"(not\s+)?similar\s+to",
        r"(not\s+)?rlike",
        r"(not\s+)?regexp",
    ]
    .iter()
    .map(|p| compile(p))
    .collect()
});

/// The presence word operators.
static WORD_OPERATOR_PRESENCE: LazyLock<Vec<Regex>> = LazyLock::new(|| {
    [r"is(\s+not)?", r"isnull", r"notnull"]
        .iter()
        .map(|p| compile(p))
        .collect()
});
