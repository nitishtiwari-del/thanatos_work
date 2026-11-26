//! Rules for simple PRAGMA, SET, and CALL statements.

use std::sync::LazyLock;

use crate::rule::{group, sorted_by_priority, Action, Rule};
use crate::rules::common::PRAGMA_SET_CALL;
use crate::rules::core::CORE;
use crate::tokens::TokenType as T;

pub static PRAGMA: LazyLock<Vec<Rule>> = LazyLock::new(|| {
    let mut rules = CORE.to_vec();
    rules.extend(vec![Rule::new(
        "unterm_keyword",
        1300,
        &format!(r"{}{}", group(&[PRAGMA_SET_CALL]), group(&[r"\W", r"$"])),
        Action::HandleReservedKeyword(Box::new(Action::AddNodeToBuffer(T::UntermKeyword))),
    )]);
    sorted_by_priority(rules)
});
