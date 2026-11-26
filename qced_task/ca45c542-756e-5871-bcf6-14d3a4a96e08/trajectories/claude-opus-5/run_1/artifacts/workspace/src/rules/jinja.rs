//! Rules for lexing jinja tags and the data inside jinja data blocks.

use crate::actions::Action;
use crate::rule::{group, Rule, EOS};
use crate::rules::common::NEWLINE;
use crate::rules::RuleSet;
use crate::tokens::TokenType;

pub const SET_PATTERN: &str = r"\{%-?\s*set\s+[^=]+?-?%\}";
pub const ENDSET_PATTERN: &str = r"\{%-?\s*endset\s*-?%\}";
pub const CALL_PATTERN: &str = r"\{%-?\s*call(\(.*?\))?\s+\w+.*?-?%\}";
pub const ENDCALL_PATTERN: &str = r"\{%-?\s*endcall\s*-?%\}";

pub fn jinja_data() -> Vec<Rule> {
    vec![
        Rule::new(
            "jinja_set_block_start",
            100,
            group(&[SET_PATTERN]),
            Action::HandleJinjaDataBlockStart {
                new_ruleset: None,
                raises: false,
            },
        ),
        Rule::new(
            "jinja_set_block_end",
            101,
            group(&[ENDSET_PATTERN]),
            Action::HandleJinjaBlockEnd {
                reset_sql_depth: true,
            },
        ),
        Rule::new(
            "jinja_call_block_start",
            261,
            group(&[CALL_PATTERN]),
            Action::HandleJinjaDataBlockStart {
                new_ruleset: None,
                raises: false,
            },
        ),
        Rule::new(
            "jinja_call_block_end",
            265,
            group(&[ENDCALL_PATTERN]),
            Action::HandleJinjaBlockEnd {
                reset_sql_depth: true,
            },
        ),
        Rule::new(
            "jinja_newline",
            500,
            group(&[NEWLINE]),
            Action::HandleNewline,
        ),
        Rule::new(
            "jinja_data",
            600,
            format!(
                "{}{}{}",
                group(&[r".*?"]),
                r"\s*",
                group(&[
                    SET_PATTERN,
                    ENDSET_PATTERN,
                    CALL_PATTERN,
                    ENDCALL_PATTERN,
                    EOS,
                ]),
            ),
            Action::AddNodeToBuffer(TokenType::Data),
        ),
    ]
}

pub fn jinja() -> Vec<Rule> {
    vec![
        Rule::new(
            "jinja_comment",
            0,
            group(&[r"\{\#.*?\#\}"]),
            Action::AddJinjaCommentToBuffer,
        ),
        Rule::new(
            "jinja_set_block_start",
            100,
            group(&[SET_PATTERN]),
            Action::HandleJinjaDataBlockStart {
                new_ruleset: Some(RuleSet::JinjaData),
                raises: true,
            },
        ),
        Rule::new(
            "jinja_set_block_end",
            101,
            group(&[ENDSET_PATTERN]),
            Action::RaiseSqlfmtBracketError,
        ),
        Rule::new(
            "jinja_if_block_start",
            200,
            group(&[r"\{%-?\s*if.*?-?%\}"]),
            Action::HandleJinjaBlockStart,
        ),
        Rule::new(
            "jinja_elif_block_start",
            201,
            group(&[r"\{%-?\s*elif\s+\w+.*?-?%\}"]),
            Action::HandleJinjaBlockKeyword,
        ),
        Rule::new(
            "jinja_else_block_start",
            202,
            group(&[r"\{%-?\s*else\s*-?%\}"]),
            Action::HandleJinjaBlockKeyword,
        ),
        Rule::new(
            "jinja_if_block_end",
            203,
            group(&[r"\{%-?\s*endif\s*-?%\}"]),
            Action::HandleJinjaBlockEnd {
                reset_sql_depth: false,
            },
        ),
        Rule::new(
            "jinja_for_block_start",
            210,
            group(&[r"\{%-?\s*for\s+.*?-?%\}"]),
            Action::HandleJinjaBlockStart,
        ),
        Rule::new(
            "jinja_for_block_end",
            211,
            group(&[r"\{%-?\s*endfor\s*-?%\}"]),
            Action::HandleJinjaBlockEnd {
                reset_sql_depth: false,
            },
        ),
        Rule::new(
            "jinja_macro_block_start",
            220,
            group(&[r"\{%-?\s*macro\s+\w+.*?-?%\}"]),
            Action::HandleJinjaBlockStart,
        ),
        Rule::new(
            "jinja_macro_block_end",
            221,
            group(&[r"\{%-?\s*endmacro\s*-?%\}"]),
            Action::HandleJinjaBlockEnd {
                reset_sql_depth: true,
            },
        ),
        Rule::new(
            "jinja_test_block_start",
            230,
            group(&[r"\{%-?\s*test\s+\w+.*?-?%\}"]),
            Action::HandleJinjaBlockStart,
        ),
        Rule::new(
            "jinja_test_block_end",
            231,
            group(&[r"\{%-?\s*endtest\s*-?%\}"]),
            Action::HandleJinjaBlockEnd {
                reset_sql_depth: true,
            },
        ),
        Rule::new(
            "jinja_snapshot_block_start",
            240,
            group(&[r"\{%-?\s*snapshot\s+\w+.*?-?%\}"]),
            Action::HandleJinjaBlockStart,
        ),
        Rule::new(
            "jinja_snapshot_block_end",
            241,
            group(&[r"\{%-?\s*endsnapshot\s*-?%\}"]),
            Action::HandleJinjaBlockEnd {
                reset_sql_depth: true,
            },
        ),
        Rule::new(
            "jinja_materialization_block_start",
            250,
            group(&[r"\{%-?\s*materialization\s+\w+\s*,.*?-?%\}"]),
            Action::HandleJinjaBlockStart,
        ),
        Rule::new(
            "jinja_materialization_block_end",
            251,
            group(&[r"\{%-?\s*endmaterialization\s*-?%\}"]),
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
            group(&[r"\{%-?\s*call\s+(noop_)?statement\(.*?\)\s*-?%\}"]),
            Action::HandleJinjaBlockStart,
        ),
        // call blocks that call other macros may contain SQL or arbitrary text
        // or data, so we need to parse the whole block as DATA so we don't
        // format it
        Rule::new(
            "jinja_call_block_start",
            261,
            group(&[CALL_PATTERN]),
            Action::HandleJinjaDataBlockStart {
                new_ruleset: Some(RuleSet::JinjaData),
                raises: true,
            },
        ),
        Rule::new(
            "jinja_call_block_end",
            265,
            group(&[ENDCALL_PATTERN]),
            Action::HandleJinjaBlockEnd {
                reset_sql_depth: true,
            },
        ),
        Rule::new(
            "jinja_statement_start",
            500,
            group(&[r"\{%-?"]),
            Action::HandleJinja {
                start_name: "jinja_statement_start",
                end_name: "jinja_statement_end",
                token_type: TokenType::JinjaStatement,
            },
        ),
        Rule::new(
            "jinja_expression_start",
            510,
            group(&[r"\{\{-?"]),
            Action::HandleJinja {
                start_name: "jinja_expression_start",
                end_name: "jinja_expression_end",
                token_type: TokenType::JinjaExpression,
            },
        ),
        Rule::new(
            "jinja_statement_end",
            600,
            group(&[r"-?%\}"]),
            Action::RaiseSqlfmtBracketError,
        ),
        Rule::new(
            "jinja_expression_end",
            610,
            group(&[r"-?\}\}"]),
            Action::RaiseSqlfmtBracketError,
        ),
    ]
}
