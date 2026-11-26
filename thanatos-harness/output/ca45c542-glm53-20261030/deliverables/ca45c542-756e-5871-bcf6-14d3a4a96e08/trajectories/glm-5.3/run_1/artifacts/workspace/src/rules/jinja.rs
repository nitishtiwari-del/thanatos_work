//! Rules for lexing jinja tags.

use std::sync::LazyLock;

use crate::rule::{group, group_owned, sorted_by_priority, Action, Rule, RulesetId};
use crate::rules::common::NEWLINE;
use crate::tokens::TokenType as T;

/// Patterns for the jinja tags that open and close blocks that can contain
/// arbitrary data.
fn jinja_set_pattern() -> String {
    r"\{%-?\s*set\s+[^=]+?-?%\}".to_string()
}

fn jinja_endset_pattern() -> String {
    r"\{%-?\s*endset\s*-?%\}".to_string()
}

fn jinja_call_pattern() -> String {
    r"\{%-?\s*call(\(.*?\))?\s+\w+.*?-?%\}".to_string()
}

fn jinja_endcall_pattern() -> String {
    r"\{%-?\s*endcall\s*-?%\}".to_string()
}

fn shared_patterns() -> Vec<String> {
    vec![
        jinja_set_pattern(),
        jinja_endset_pattern(),
        jinja_call_pattern(),
        jinja_endcall_pattern(),
    ]
}

/// The shared patterns, plus the end of the input, which terminates a run of
/// jinja data.
fn shared_patterns_with_end() -> Vec<String> {
    let mut patterns = shared_patterns();
    patterns.push(r"$".to_owned());
    patterns
}

/// Rules for the contents of a jinja block that can contain arbitrary data.
pub static JINJA_DATA: LazyLock<Vec<Rule>> = LazyLock::new(|| {
    sorted_by_priority(vec![
        Rule::new(
            "jinja_set_block_start",
            100,
            &group(&[&jinja_set_pattern()]),
            Action::HandleJinjaDataBlockStart {
                new_ruleset: RulesetId::Current,
                raises: false,
            },
        ),
        Rule::new(
            "jinja_set_block_end",
            101,
            &group(&[&jinja_endset_pattern()]),
            Action::HandleJinjaBlockEnd {
                reset_sql_depth: true,
            },
        ),
        Rule::new(
            "jinja_call_block_start",
            261,
            &group(&[&jinja_call_pattern()]),
            Action::HandleJinjaDataBlockStart {
                new_ruleset: RulesetId::Current,
                raises: false,
            },
        ),
        Rule::new(
            "jinja_call_block_end",
            265,
            &group(&[&jinja_endcall_pattern()]),
            Action::HandleJinjaBlockEnd {
                reset_sql_depth: true,
            },
        ),
        Rule::new(
            "jinja_newline",
            500,
            &group(&[NEWLINE]),
            Action::HandleNewline,
        ),
        Rule::new(
            "jinja_data",
            600,
            &format!(
                r"{}\s*{}",
                group(&[r".*?"]),
                group_owned(&shared_patterns_with_end())
            ),
            Action::AddNodeToBuffer(T::Data),
        ),
    ])
});

/// Rules for lexing the start of jinja tags.
pub static JINJA: LazyLock<Vec<Rule>> = LazyLock::new(|| {
    sorted_by_priority(vec![
        Rule::new(
            "jinja_comment",
            0,
            &group(&[r"\{\#.*?\#\}"]),
            Action::AddJinjaCommentToBuffer,
        ),
        Rule::new(
            "jinja_set_block_start",
            100,
            &group(&[&jinja_set_pattern()]),
            Action::HandleJinjaDataBlockStart {
                new_ruleset: RulesetId::JinjaData,
                raises: true,
            },
        ),
        Rule::new(
            "jinja_set_block_end",
            101,
            &group(&[&jinja_endset_pattern()]),
            Action::RaiseSqlfmtBracketError,
        ),
        Rule::new(
            "jinja_if_block_start",
            200,
            &group(&[r"\{%-?\s*if.*?-?%\}"]),
            Action::HandleJinjaBlockStart,
        ),
        Rule::new(
            "jinja_elif_block_start",
            201,
            &group(&[r"\{%-?\s*elif\s+\w+.*?-?%\}"]),
            Action::HandleJinjaBlockKeyword,
        ),
        Rule::new(
            "jinja_else_block_start",
            202,
            &group(&[r"\{%-?\s*else\s*-?%\}"]),
            Action::HandleJinjaBlockKeyword,
        ),
        Rule::new(
            "jinja_if_block_end",
            203,
            &group(&[r"\{%-?\s*endif\s*-?%\}"]),
            Action::HandleJinjaBlockEnd {
                reset_sql_depth: false,
            },
        ),
        Rule::new(
            "jinja_for_block_start",
            210,
            &group(&[r"\{%-?\s*for\s+.*?-?%\}"]),
            Action::HandleJinjaBlockStart,
        ),
        Rule::new(
            "jinja_for_block_end",
            211,
            &group(&[r"\{%-?\s*endfor\s*-?%\}"]),
            Action::HandleJinjaBlockEnd {
                reset_sql_depth: false,
            },
        ),
        Rule::new(
            "jinja_macro_block_start",
            220,
            &group(&[r"\{%-?\s*macro\s+\w+.*?-?%\}"]),
            Action::HandleJinjaBlockStart,
        ),
        Rule::new(
            "jinja_macro_block_end",
            221,
            &group(&[r"\{%-?\s*endmacro\s*-?%\}"]),
            Action::HandleJinjaBlockEnd {
                reset_sql_depth: true,
            },
        ),
        Rule::new(
            "jinja_test_block_start",
            230,
            &group(&[r"\{%-?\s*test\s+\w+.*?-?%\}"]),
            Action::HandleJinjaBlockStart,
        ),
        Rule::new(
            "jinja_test_block_end",
            231,
            &group(&[r"\{%-?\s*endtest\s*-?%\}"]),
            Action::HandleJinjaBlockEnd {
                reset_sql_depth: true,
            },
        ),
        Rule::new(
            "jinja_snapshot_block_start",
            240,
            &group(&[r"\{%-?\s*snapshot\s+\w+.*?-?%\}"]),
            Action::HandleJinjaBlockStart,
        ),
        Rule::new(
            "jinja_snapshot_block_end",
            241,
            &group(&[r"\{%-?\s*endsnapshot\s*-?%\}"]),
            Action::HandleJinjaBlockEnd {
                reset_sql_depth: true,
            },
        ),
        Rule::new(
            "jinja_materialization_block_start",
            250,
            &group(&[r"\{%-?\s*materialization\s+\w+\s*,.*?-?%\}"]),
            Action::HandleJinjaBlockStart,
        ),
        Rule::new(
            "jinja_materialization_block_end",
            251,
            &group(&[r"\{%-?\s*endmaterialization\s*-?%\}"]),
            Action::HandleJinjaBlockEnd {
                reset_sql_depth: true,
            },
        ),
        // call blocks that are used to call dbt's statement macro are
        // guaranteed to contain SQL, so we can parse them like ordinary jinja
        // blocks, and format the contents
        Rule::new(
            "jinja_call_statement_block_start",
            260,
            &group(&[r"\{%-?\s*call\s+(noop_)?statement\(.*?\)\s*-?%\}"]),
            Action::HandleJinjaBlockStart,
        ),
        // call blocks that call other macros may contain SQL or arbitrary
        // text or data, so we need to parse the whole block as DATA so we
        // don't format it
        Rule::new(
            "jinja_call_block_start",
            261,
            &group(&[&jinja_call_pattern()]),
            Action::HandleJinjaDataBlockStart {
                new_ruleset: RulesetId::JinjaData,
                raises: true,
            },
        ),
        Rule::new(
            "jinja_call_block_end",
            265,
            &group(&[&jinja_endcall_pattern()]),
            Action::HandleJinjaBlockEnd {
                reset_sql_depth: true,
            },
        ),
        Rule::new(
            "jinja_statement_start",
            500,
            &group(&[r"\{%-?"]),
            Action::HandleJinja {
                start_name: "jinja_statement_start",
                end_name: "jinja_statement_end",
                token_type: T::JinjaStatement,
            },
        ),
        Rule::new(
            "jinja_expression_start",
            510,
            &group(&[r"\{\{-?"]),
            Action::HandleJinja {
                start_name: "jinja_expression_start",
                end_name: "jinja_expression_end",
                token_type: T::JinjaExpression,
            },
        ),
        Rule::new(
            "jinja_statement_end",
            600,
            &group(&[r"-?%\}"]),
            Action::RaiseSqlfmtBracketError,
        ),
        Rule::new(
            "jinja_expression_end",
            610,
            &group(&[r"-?\}\}"]),
            Action::RaiseSqlfmtBracketError,
        ),
    ])
});
