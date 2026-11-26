//! Rules for statements that CREATE or ALTER a Snowflake warehouse.

use std::sync::LazyLock;

use crate::rule::{group, sorted_by_priority, Action, Rule};
use crate::rules::common::{ALTER_WAREHOUSE, CREATE_WAREHOUSE};
use crate::rules::core::CORE;
use crate::tokens::TokenType as T;

pub static WAREHOUSE: LazyLock<Vec<Rule>> = LazyLock::new(|| {
    let mut rules = CORE.to_vec();
    rules.extend(vec![Rule::new(
        "unterm_keyword",
        1300,
        &format!(
            r"{}{}",
            group(&[
                CREATE_WAREHOUSE,
                ALTER_WAREHOUSE,
                // objectProperties
                &format!(
                    r"(with\s+|(un)?set\s+)?{}",
                    group(&[
                        r"warehouse_type",
                        r"warehouse_size",
                        r"max_cluster_count",
                        r"min_cluster_count",
                        r"scaling_policy",
                        r"auto_suspend",
                        r"auto_resume",
                        r"initially_suspended",
                        r"resource_monitor",
                        r"comment",
                        r"enable_query_acceleration",
                        r"query_acceleration_max_scale_factor",
                        r"tag",
                    ])
                ),
                // objectParams
                &format!(
                    r"(set\s+)?{}",
                    group(&[
                        r"max_concurrency_level",
                        r"statement_queued_timeout_in_seconds",
                        r"statement_timeout_in_seconds",
                    ])
                ),
                // alter
                r"suspend",
                r"resume(\s+if\s+suspended)?",
                r"abort\s+all\s+queries",
                r"rename\s+to",
            ]),
            group(&[r"\W", r"$"])
        ),
        Action::HandleReservedKeyword(Box::new(Action::AddNodeToBuffer(T::UntermKeyword))),
    )]);
    sorted_by_priority(rules)
});
