//! The precedence of operators, which determines how the merger groups the
//! lines of a query.

use std::sync::OnceLock;

use crate::node::{NodeArena, NodeId};
use crate::rule::Program;
use crate::tokens::TokenType;

#[derive(Clone, Copy, Debug, PartialEq, Eq, PartialOrd, Ord)]
pub enum OperatorPrecedence {
    DoubleColon = 0,
    As = 1,
    SquareBrackets = 2,
    OtherTight = 3,
    Exponent = 4,
    Multiplication = 5,
    Addition = 6,
    Other = 7,
    Membership = 8,
    Comparators = 9,
    Presence = 10,
    BoolNot = 11,
    BoolAnd = 12,
    BoolOr = 13,
    On = 14,
}

impl OperatorPrecedence {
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

    pub fn from_node(arena: &NodeArena, id: NodeId) -> OperatorPrecedence {
        let node = arena.get(id);
        match node.token.token_type {
            TokenType::DoubleColon => OperatorPrecedence::DoubleColon,
            TokenType::BracketOpen => OperatorPrecedence::SquareBrackets,
            TokenType::On => OperatorPrecedence::On,
            TokenType::Star => OperatorPrecedence::Multiplication,
            TokenType::BooleanOperator => Self::from_boolean(arena, id),
            TokenType::Operator => Self::from_operator(&node.value),
            TokenType::WordOperator => Self::from_word_operator(&node.value),
            _ => OperatorPrecedence::Other,
        }
    }

    fn from_operator(value: &str) -> OperatorPrecedence {
        match value {
            "+" | "-" => OperatorPrecedence::Addition,
            "/" | "%" | "%%" => OperatorPrecedence::Multiplication,
            "^" => OperatorPrecedence::Exponent,
            "=" | "==" | "!=" | "<>" | "<=" | ">=" | ">" | "<" => OperatorPrecedence::Comparators,
            "~" | "~*" | "!~" | "!~*" | "~~" | "~~*" | "!~~" | "!~~*" => {
                OperatorPrecedence::Membership
            }
            _ => OperatorPrecedence::Other,
        }
    }

    fn from_word_operator(value: &str) -> OperatorPrecedence {
        struct Patterns {
            tiers: Vec<(OperatorPrecedence, Vec<Program>)>,
        }
        static PATTERNS: OnceLock<Patterns> = OnceLock::new();
        let patterns = PATTERNS.get_or_init(|| {
            let mapping: Vec<(OperatorPrecedence, Vec<&str>)> = vec![
                (OperatorPrecedence::As, vec![r"as"]),
                (
                    OperatorPrecedence::OtherTight,
                    vec![
                        r"exclude",
                        r"replace",
                        r"except",
                        r"over",
                        r"within\s+group",
                        r"filter",
                        r"using",
                    ],
                ),
                (
                    OperatorPrecedence::Membership,
                    vec![
                        r"(not\s+)?between",
                        r"(not\s+)?in",
                        r"(not\s+)?i?like(\s+any)?",
                        r"(not\s+)?similar\s+to",
                        r"(not\s+)?rlike",
                        r"(not\s+)?regexp",
                    ],
                ),
                (
                    OperatorPrecedence::Presence,
                    vec![r"is(\s+not)?", r"isnull", r"notnull"],
                ),
            ];
            Patterns {
                tiers: mapping
                    .into_iter()
                    .map(|(precedence, patterns)| {
                        (
                            precedence,
                            patterns
                                .into_iter()
                                .map(|p| Program::new(&format!(r"({p})(?=\n?\z)")))
                                .collect(),
                        )
                    })
                    .collect(),
            }
        });

        for (precedence, programs) in &patterns.tiers {
            if programs.iter().any(|p| p.is_match_at(value, 0)) {
                return *precedence;
            }
        }
        OperatorPrecedence::Other
    }

    fn from_boolean(arena: &NodeArena, id: NodeId) -> OperatorPrecedence {
        if arena.is_the_and_after_the_between_operator(id) {
            return OperatorPrecedence::OtherTight;
        }
        match arena.get(id).value.as_str() {
            "and" => OperatorPrecedence::BoolAnd,
            "or" => OperatorPrecedence::BoolOr,
            "not" => OperatorPrecedence::BoolNot,
            _ => OperatorPrecedence::BoolAnd,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::mode::Mode;

    /// The precedence of the first node on each line of a formatted query.
    fn precedences(source: &str) -> Vec<OperatorPrecedence> {
        let mode = Mode::default();
        let mut analyzer = mode.dialect.initialize_analyzer(mode.line_length);
        let query = analyzer.parse_query(source).expect("query parses");
        query
            .nodes()
            .into_iter()
            .filter(|id| analyzer.arena.is_operator(*id))
            .map(|id| OperatorPrecedence::from_node(&analyzer.arena, id))
            .collect()
    }

    #[test]
    fn ranks_operators() {
        assert_eq!(
            vec![
                OperatorPrecedence::As,
                OperatorPrecedence::Addition,
                OperatorPrecedence::Multiplication,
                OperatorPrecedence::Comparators,
                OperatorPrecedence::BoolAnd,
                OperatorPrecedence::Membership,
                OperatorPrecedence::BoolAnd,
                OperatorPrecedence::DoubleColon,
                OperatorPrecedence::Presence,
            ],
            precedences(
                "select a as b, c + d, e * f where g = 1 and h in (2) and i::int is null\n"
            )
        );
    }

    #[test]
    fn the_and_of_a_between_binds_tightly() {
        assert_eq!(
            vec![
                OperatorPrecedence::Membership,
                OperatorPrecedence::OtherTight
            ],
            precedences("select a between 1 and 2\n")
        );
    }

    #[test]
    fn tiers_are_ordered_from_tight_to_loose() {
        let tiers = OperatorPrecedence::tiers();
        for pair in tiers.windows(2) {
            assert!(pair[0] < pair[1]);
        }
    }
}
