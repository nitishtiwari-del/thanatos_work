//! The rule sets for statements that the main rules hand off to: clone,
//! function, grant, pragma, warehouse and unsupported DDL.

use crate::actions::Action;
use crate::rule::EOS;
use crate::rule::{group, Rule};
use crate::rules::common::{
    create_clonable, jinja_start, pragma_set_call, sql_quoted_exp, ALTER_DROP_FUNCTION,
    ALTER_WAREHOUSE, CREATE_FUNCTION, CREATE_WAREHOUSE, NEWLINE, SQL_COMMENT_START,
};
use crate::rules::core::{always, core, word_boundary};
use crate::tokens::TokenType;

fn keyword(action: Action) -> Action {
    Action::HandleReservedKeyword(Box::new(action))
}

pub fn clone() -> Vec<Rule> {
    let mut rules = core();
    rules.extend([
        Rule::new(
            "unterm_keyword",
            1300,
            format!(
                "{}{}",
                group(&[&create_clonable(), r"clone"]),
                word_boundary()
            ),
            keyword(Action::AddNodeToBuffer(TokenType::UntermKeyword)),
        ),
        Rule::new(
            "word_operator",
            1500,
            format!("{}{}", group(&[r"at", r"before"]), word_boundary()),
            keyword(Action::AddNodeToBuffer(TokenType::WordOperator)),
        ),
    ]);
    rules
}

pub fn function() -> Vec<Rule> {
    let mut rules = core();
    rules.extend([
        Rule::new(
            "function_as",
            1100,
            format!("{}{}", group(&[r"as"]), word_boundary()),
            keyword(Action::HandleDdlAs),
        ),
        Rule::new(
            "word_operator",
            1200,
            format!(
                "{}{}",
                group(&[
                    r"to",
                    r"from",
                    // snowflake
                    r"runtime_version",
                ]),
                word_boundary()
            ),
            keyword(Action::AddNodeToBuffer(TokenType::WordOperator)),
        ),
        Rule::new(
            "unterm_keyword",
            1300,
            format!(
                "{}{}",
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
                word_boundary()
            ),
            keyword(Action::AddNodeToBuffer(TokenType::UntermKeyword)),
        ),
    ]);
    rules
}

pub fn grant() -> Vec<Rule> {
    let mut rules = core();
    rules.push(Rule::new(
        "unterm_keyword",
        1300,
        format!(
            "{}{}",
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
            word_boundary()
        ),
        keyword(Action::AddNodeToBuffer(TokenType::UntermKeyword)),
    ));
    rules
}

/// Covers simple PRAGMA, SET, and CALL statements, e.g.:
/// `PRAGMA database_list;`, `PRAGMA storage_info('table_name');`,
/// `CALL pragma_storage_info('table_name');`,
/// `SET default_collation = 'nocase';`
pub fn pragma() -> Vec<Rule> {
    let mut rules = core();
    rules.push(Rule::new(
        "unterm_keyword",
        1300,
        format!("{}{}", group(&[&pragma_set_call()]), word_boundary()),
        keyword(Action::AddNodeToBuffer(TokenType::UntermKeyword)),
    ));
    rules
}

pub fn warehouse() -> Vec<Rule> {
    let mut rules = core();
    rules.push(Rule::new(
        "unterm_keyword",
        1300,
        format!(
            "{}{}",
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
            word_boundary()
        ),
        keyword(Action::AddNodeToBuffer(TokenType::UntermKeyword)),
    ));
    rules
}

pub fn unsupported() -> Vec<Rule> {
    let mut rules = always();
    rules.extend([
        // quoted names need to be lexed as DATA, so they are not formatted.
        // quoted names are otherwise in ALWAYS, (so we don't lex them as
        // comments etc.) so this rule needs to have a higher priority than the
        // quoted_name rule in ALWAYS
        Rule::new(
            "quoted_name_in_unsupported",
            199,
            sql_quoted_exp(),
            Action::AddNodeToBuffer(TokenType::Data),
        ),
        Rule::new(
            "unsupported_line",
            1000,
            // a semicolon inside a string literal does not terminate the line,
            // so quoted expressions have to be consumed whole before we look
            // for the terminator. Similarly, a semicolon inside a comment
            // doesn't terminate an expression, so we need to stop lexing at
            // the start of a comment to let the higher-priority comment rule
            // consume that comment.
            format!(
                "{}{}{}",
                group(&[&format!(r"(?:{}|[^;\n])+?", sql_quoted_exp())]),
                group(&[r"\s*"]),
                group(&[r";", NEWLINE, SQL_COMMENT_START, &jinja_start(), EOS])
            ),
            keyword(Action::AddNodeToBuffer(TokenType::Data)),
        ),
    ]);
    rules
}
