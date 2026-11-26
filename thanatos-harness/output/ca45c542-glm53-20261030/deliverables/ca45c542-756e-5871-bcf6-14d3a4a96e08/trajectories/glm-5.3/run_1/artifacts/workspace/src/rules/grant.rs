//! Rules for GRANT and REVOKE statements.

use std::sync::LazyLock;

use crate::rule::{group, sorted_by_priority, Action, Rule};
use crate::rules::core::CORE;
use crate::tokens::TokenType as T;

pub static GRANT: LazyLock<Vec<Rule>> = LazyLock::new(|| {
    let mut rules = CORE.to_vec();
    rules.extend(vec![Rule::new(
        "unterm_keyword",
        1300,
        &format!(
            r"{}{}",
            group(&[
                r"grant",
                r"revoke(\s+grant\s+option\s+for)?",
                r"on",
                r"to",
                r"from",
                r"with\s+grant\s+option",
                r"granted\s+by",
                r"cascade",
                r"restrict",
            ]),
            group(&[r"\W", r"$"])
        ),
        Action::HandleReservedKeyword(Box::new(Action::AddNodeToBuffer(T::UntermKeyword))),
    )]);
    sorted_by_priority(rules)
});
