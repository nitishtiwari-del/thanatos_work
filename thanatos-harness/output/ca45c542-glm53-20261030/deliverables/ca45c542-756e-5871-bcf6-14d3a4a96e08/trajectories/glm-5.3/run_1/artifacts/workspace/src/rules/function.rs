//! Rules for statements that CREATE, ALTER, or DROP a function.

use std::sync::LazyLock;

use crate::rule::{group, sorted_by_priority, Action, Rule};
use crate::rules::common::{ALTER_DROP_FUNCTION, CREATE_FUNCTION};
use crate::rules::core::CORE;
use crate::tokens::TokenType as T;

pub static FUNCTION: LazyLock<Vec<Rule>> = LazyLock::new(|| {
    let mut rules = CORE.to_vec();
    rules.extend(vec![
        Rule::new(
            "function_as",
            1100,
            &format!(r"{}{}", group(&[r"as"]), group(&[r"\W", r"$"])),
            Action::HandleReservedKeyword(Box::new(Action::HandleDdlAs)),
        ),
        Rule::new(
            "word_operator",
            1200,
            &format!(
                r"{}{}",
                group(&[r"to", r"from", r"runtime_version"]),
                group(&[r"\W", r"$"])
            ),
            Action::HandleReservedKeyword(Box::new(Action::AddNodeToBuffer(T::WordOperator))),
        ),
        Rule::new(
            "unterm_keyword",
            1300,
            &format!(
                r"{}{}",
                group(&[
                    CREATE_FUNCTION,
                    ALTER_DROP_FUNCTION,
                    r"language",
                    r"transform",
                    r"immutable",
                    r"stable",
                    r"volatile",
                    r"(not\s+)?leakproof",
                    r"volatile",
                    r"called\s+on\s+null\s+input",
                    r"returns\s+null\s+on\s+null\s+input",
                    r"return(s)?(?!\s+null)",
                    r"strict",
                    r"(external\s+)?security\s+(invoker|definer)",
                    r"parallel\s+(unsafe|restricted|safe)",
                    r"cost",
                    r"rows",
                    r"support",
                    // snowflake
                    r"((un)?set\s+)?comment",
                    r"imports",
                    r"packages",
                    r"handler",
                    r"target_path",
                    r"(not\s+)?null",
                    // snowflake external functions
                    &format!(
                        r"((un)?set\s+)?{}",
                        group(&[
                            r"api_integration",
                            r"headers",
                            r"context_headers",
                            r"max_batch_rows",
                            r"compression",
                            r"request_translator",
                            r"response_translator",
                        ])
                    ),
                    // bq
                    r"options",
                    r"remote\s+with\s+connection",
                    // ALTER
                    r"rename\s+to",
                    r"owner\s+to",
                    r"set\s+schema",
                    r"(no\s+)?depends\s+on\s+extension",
                    r"cascade",
                    r"restrict",
                    // alter snowflake
                    r"(un)?set\s+secure",
                    // pg catchall for set
                    r"(re)?set(\s+all)?",
                ]),
                group(&[r"\W", r"$"])
            ),
            Action::HandleReservedKeyword(Box::new(Action::AddNodeToBuffer(T::UntermKeyword))),
        ),
    ]);
    sorted_by_priority(rules)
});
