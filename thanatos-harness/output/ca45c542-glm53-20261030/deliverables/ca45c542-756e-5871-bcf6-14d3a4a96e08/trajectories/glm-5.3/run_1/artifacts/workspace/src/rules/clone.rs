//! Rules for statements that CREATE or ALTER a clone of another object.

use std::sync::LazyLock;

use crate::rule::{group, sorted_by_priority, Action, Rule};
use crate::rules::common::create_clonable;
use crate::rules::core::CORE;
use crate::tokens::TokenType as T;

pub static CLONE: LazyLock<Vec<Rule>> = LazyLock::new(|| {
    let mut rules = CORE.to_vec();
    rules.extend(vec![
        Rule::new(
            "unterm_keyword",
            1300,
            &format!(
                r"{}{}",
                group(&[&create_clonable(), r"clone"]),
                group(&[r"\W", r"$"])
            ),
            Action::HandleReservedKeyword(Box::new(Action::AddNodeToBuffer(T::UntermKeyword))),
        ),
        Rule::new(
            "word_operator",
            1500,
            &format!(r"{}{}", group(&[r"at", r"before"]), group(&[r"\W", r"$"])),
            Action::HandleReservedKeyword(Box::new(Action::AddNodeToBuffer(T::WordOperator))),
        ),
    ]);
    sorted_by_priority(rules)
});
