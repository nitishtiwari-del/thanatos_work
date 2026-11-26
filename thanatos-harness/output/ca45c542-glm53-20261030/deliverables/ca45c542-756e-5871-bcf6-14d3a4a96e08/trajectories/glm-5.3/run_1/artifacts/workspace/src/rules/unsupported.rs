//! Rules for statements that sqlfmt does not format.

use std::sync::LazyLock;

use crate::rule::{group, sorted_by_priority, Action, Rule};
use crate::rules::common::{sql_quoted_exp, JINJA_START, NEWLINE, SQL_COMMENT_START};
use crate::rules::core::ALWAYS;
use crate::tokens::TokenType as T;

pub static UNSUPPORTED: LazyLock<Vec<Rule>> = LazyLock::new(|| {
    let mut rules = ALWAYS.to_vec();
    rules.extend(vec![
        // quoted names need to be lexed as DATA, so they are not formatted.
        // quoted names are otherwise in ALWAYS (so we don't lex them as
        // comments etc.) so this rule needs to have a higher priority than the
        // quoted_name rule in ALWAYS
        Rule::new(
            "quoted_name_in_unsupported",
            199,
            &sql_quoted_exp(),
            Action::AddNodeToBuffer(T::Data),
        ),
        Rule::new(
            "unsupported_line",
            1000,
            // a semicolon inside a string literal does not terminate the line,
            // so quoted expressions have to be consumed whole before we look
            // for the terminator.  Similarly, a semicolon inside a comment
            // doesn't terminate an expression, so we need to stop lexing at
            // the start of a comment to let the higher-priority comment rule
            // consume that comment.
            &format!(
                r"{}{}{}",
                group(&[&format!(r"(?:{}|[^;\n])+?", sql_quoted_exp())]),
                group(&[r"\s*"]),
                group(&[r";", NEWLINE, SQL_COMMENT_START, JINJA_START, r"$"]),
            ),
            Action::HandleReservedKeyword(Box::new(Action::AddNodeToBuffer(T::Data))),
        ),
    ]);
    sorted_by_priority(rules)
});
