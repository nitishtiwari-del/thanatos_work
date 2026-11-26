//! Rule sets for every dialect and statement type.

use std::sync::LazyLock;

use crate::rule::{group, sorted_by_priority, Action, Rule, RulesetId};
use crate::rules::clone::CLONE;
use crate::rules::common::{create_clonable, PRAGMA_SET_CALL};
use crate::rules::core::CORE;
use crate::rules::function::FUNCTION;
use crate::rules::grant::GRANT;
use crate::rules::jinja::{JINJA, JINJA_DATA};
use crate::rules::pragma::PRAGMA;
use crate::rules::unsupported::UNSUPPORTED;
use crate::rules::warehouse::WAREHOUSE;
use crate::tokens::TokenType as T;

pub mod common;
pub mod core;
pub mod jinja;

mod clone;
mod function;
mod grant;
mod pragma;
mod unsupported;
mod warehouse;

/// The rules for the polyglot dialect.
pub static MAIN: LazyLock<Vec<Rule>> = LazyLock::new(|| {
    let mut rules = CORE.to_vec();
    rules.extend(vec![
        Rule::new(
            // star is 410
            "star_columns",
            409,
            &format!(
                r"{}{}",
                group(&[r"\*columns"]),
                group(&[r"\(", r"$"])
            ),
            Action::AddNodeToBuffer(T::Name),
        ),
        Rule::new(
            "statement_start",
            1000,
            &format!(
                r"{}{}",
                group(&[r"case"]),
                group(&[r"\W", r"$"])
            ),
            Action::HandleReservedKeyword(Box::new(Action::AddNodeToBuffer(T::StatementStart))),
        ),
        Rule::new(
            "statement_end",
            1010,
            &format!(
                r"{}{}",
                group(&[r"end"]),
                group(&[r"\W", r"$"])
            ),
            Action::HandleReservedKeyword(Box::new(Action::SafeAddNodeToBuffer {
                token_type: T::StatementEnd,
                fallback_token_type: T::Name,
            })),
        ),
        Rule::new(
            // a join's using word operator must be followed by parens;
            // otherwise, it's probably a delete's USING, which is an
            // unterminated keyword
            "join_using",
            1049,
            &format!(
                r"{}{}",
                group(&[r"using"]),
                group(&[r"\s*\("])
            ),
            Action::HandleReservedKeyword(Box::new(Action::AddNodeToBuffer(T::WordOperator))),
        ),
        Rule::new(
            "unterm_keyword",
            1050,
            &format!(
                r"{}{}",
                group(&[
                    r"with(\s+recursive)?",
                    r"select(\s+(as\s+struct|as\s+value))?(\s+(all|top\s+\d+|distinct))?(?!\s+into)",
                    r"delete\s+from",
                    r"from",
                    r"((global|natural|asof|any)\s+)?((inner|left|right|full|cross)\s+)?((outer|semi|anti|any|all|asof|cross|positional|array|paste)\s+)?join",
                    // this is the USING following DELETE, not the join operator
                    r"using",
                    r"lateral\s+view(\s+outer)?",
                    r"(pre)?where",
                    r"group\s+by",
                    r"cluster\s+by",
                    r"distribute\s+by",
                    r"sort\s+by",
                    r"having",
                    r"qualify",
                    r"window",
                    r"order\s+by",
                    r"limit",
                    r"fetch\s+(first|next)",
                    r"for\s+(update|no\s+key\s+update|share|key\s+share)",
                    r"when",
                    r"then",
                    r"else",
                    r"partition\s+by",
                    r"values",
                    // in pg, RETURNING can be the last clause of a DELETE
                    // statement
                    r"returning",
                ]),
                group(&[r"\W", r"$"])
            ),
            Action::HandleReservedKeyword(Box::new(Action::AddNodeToBuffer(T::UntermKeyword))),
        ),
        Rule::new(
            // There are some function names in some dialects that are the
            // same as word operators in other dialects. Here we lex those as
            // function names IFF the name is immediately followed by a `(`
            // (with no space after the name). Otherwise they are lexed as
            // word_operators by the next rule.
            "functions_that_overlap_with_word_operators",
            1099,
            &format!(
                r"{}{}",
                group(&[r"filter", r"isnull", r"(r|i)?like"]),
                group(&[r"\("])
            ),
            Action::HandleReservedKeyword(Box::new(Action::AddNodeToBuffer(T::Name))),
        ),
        Rule::new(
            "word_operator",
            1100,
            &format!(
                r"{}{}",
                group(&[
                    r"as",
                    r"(not\s+)?between",
                    r"cube",
                    r"(not\s+)?exists",
                    r"filter",
                    r"grouping sets",
                    r"(global)?(not\s+)?in",
                    r"interval",
                    r"is(\s+not)?(\s+distinct\s+from)?",
                    r"isnull",
                    r"(not\s+)?i?like(\s+(any|all))?",
                    r"over",
                    r"(un)?pivot",
                    r"notnull",
                    r"(not\s+)?regexp",
                    r"(not\s+)?rlike",
                    r"rollup",
                    r"some",
                    r"(not\s+)?similar\s+to",
                    r"tablesample",
                    r"within\s+group",
                ]),
                group(&[r"\W", r"$"])
            ),
            Action::HandleReservedKeyword(Box::new(Action::AddNodeToBuffer(T::WordOperator))),
        ),
        Rule::new(
            "star_replace_exclude",
            1101,
            &format!(
                r"{}{}",
                group(&[r"exclude", r"replace"]),
                group(&[r"\s+\("])
            ),
            Action::HandleReservedKeyword(Box::new(Action::AddNodeToBuffer(T::WordOperator))),
        ),
        Rule::new(
            "on",
            1120,
            &format!(
                r"{}{}",
                group(&[r"on"]),
                group(&[r"\W", r"$"])
            ),
            Action::HandleReservedKeyword(Box::new(Action::AddNodeToBuffer(T::On))),
        ),
        Rule::new(
            "boolean_operator",
            1200,
            &format!(
                r"{}{}",
                group(&[r"and", r"or", r"not"]),
                group(&[r"\W", r"$"])
            ),
            Action::HandleReservedKeyword(Box::new(Action::AddNodeToBuffer(T::BooleanOperator))),
        ),
        Rule::new(
            "frame_clause",
            1305,
            &format!(
                r"{}{}{}",
                group(&[r"(range|rows|groups)\s+"]),
                group(&[
                    r"(between\s+)?((unbounded|\d+)\s+(preceding|following)|current\s+row)"
                ]),
                group(&[r"\W", r"$"])
            ),
            Action::HandleReservedKeyword(Box::new(Action::AddNodeToBuffer(T::UntermKeyword))),
        ),
        Rule::new(
            // BQ arrays use an offset(n) function for indexing that we do
            // not want to match. This should only match the offset in
            // limit ... offset, which must be followed by a space
            "offset_keyword",
            1310,
            &format!(
                r"{}{}",
                group(&[r"offset"]),
                group(&[r"\s+", r"$"])
            ),
            Action::HandleReservedKeyword(Box::new(Action::AddNodeToBuffer(T::UntermKeyword))),
        ),
        Rule::new(
            "set_operator",
            1320,
            &format!(
                r"{}{}",
                group(&[
                    r"((inner|((full|left)(\s+outer)?))\s+)?(union|intersect|except|minus)(\s+(all|distinct))?(\s+(by\s+name|((strict\s+)?corresponding(\s+by)?)))?",
                ]),
                group(&[r"\W", r"$"])
            ),
            Action::HandleReservedKeyword(Box::new(Action::HandleSetOperator)),
        ),
        Rule::new(
            "explain",
            2000,
            &format!(
                r"{}{}",
                group(&[r"explain(\s+(analyze|verbose|using\s+(tabular|json|text)))?"]),
                group(&[r"\W", r"$"])
            ),
            Action::HandleNonreservedTopLevelKeyword(Box::new(Action::AddNodeToBuffer(
                T::UntermKeyword,
            ))),
        ),
        Rule::new(
            "pragma",
            2005,
            &format!(
                r"{}{}",
                group(&[PRAGMA_SET_CALL]),
                group(&[r"\W", r"$"])
            ),
            Action::HandleNonreservedTopLevelKeyword(Box::new(Action::LexRuleset(
                RulesetId::Pragma,
            ))),
        ),
        Rule::new(
            "grant",
            2010,
            &format!(
                r"{}{}",
                group(&[r"grant", r"revoke"]),
                group(&[r"\W", r"$"])
            ),
            Action::HandleNonreservedTopLevelKeyword(Box::new(Action::LexRuleset(
                RulesetId::Grant,
            ))),
        ),
        Rule::new(
            "create_clone",
            2015,
            &format!(
                r"{}{}",
                group(&[&format!(r"{}\s+.+?\s+clone", create_clonable())]),
                group(&[r"\W", r"$"])
            ),
            Action::HandleNonreservedTopLevelKeyword(Box::new(Action::LexRuleset(
                RulesetId::Clone,
            ))),
        ),
        Rule::new(
            "create_function",
            2020,
            &format!(
                r"{}{}",
                group(&[CREATE_FUNCTION, ALTER_DROP_FUNCTION]),
                group(&[r"\W", r"$"])
            ),
            Action::HandleNonreservedTopLevelKeyword(Box::new(Action::LexRuleset(
                RulesetId::Function,
            ))),
        ),
        Rule::new(
            "create_warehouse",
            2030,
            &format!(
                r"{}{}",
                group(&[CREATE_WAREHOUSE, ALTER_WAREHOUSE]),
                group(&[r"\W", r"$"])
            ),
            Action::HandleNonreservedTopLevelKeyword(Box::new(Action::LexRuleset(
                RulesetId::Warehouse,
            ))),
        ),
        Rule::new(
            "unsupported_ddl",
            2999,
            &format!(
                r"{}{}{}",
                group(&[
                    r"alter",
                    r"attach\s+rls\s+policy",
                    r"cache\s+table",
                    r"clear\s+cache",
                    r"cluster",
                    r"comment",
                    r"copy",
                    r"create",
                    r"deallocate",
                    r"declare",
                    r"describe",
                    r"desc\s+datashare",
                    r"desc\s+identity\s+provider",
                    r"delete",
                    r"detach\s+rls\s+policy",
                    r"discard",
                    r"do",
                    r"drop",
                    r"execute",
                    r"export",
                    r"fetch",
                    r"get",
                    r"handler",
                    r"import\s+foreign\s+schema",
                    r"import\s+table",
                    // snowflake: "insert into" or "insert overwrite into"
                    // snowflake: has insert() function
                    // spark: "insert overwrite" without the trailing "into"
                    // redshift/pg: "insert into" only
                    // bigquery: bare "insert" is okay
                    r"insert(\s+overwrite)?(\s+into)?",
                    r"list",
                    r"lock",
                    r"merge",
                    r"move",
                    // prepare transaction statements are simple enough
                    // so we'll allow them
                    r"prepare(?!\s+transaction)",
                    r"put",
                    r"reassign\s+owned",
                    r"remove",
                    r"rename\s+table",
                    r"repair",
                    r"security\s+label",
                    r"select\s+into",
                    r"truncate",
                    r"unload",
                    r"update",
                    r"validate",
                ]),
                r"(?!\()",
                group(&[r"\W", r"$"])
            ),
            Action::HandleNonreservedTopLevelKeyword(Box::new(Action::LexRuleset(
                RulesetId::Unsupported,
            ))),
        ),
    ]);
    sorted_by_priority(rules)
});

pub use crate::rules::common::{
    ALTER_DROP_FUNCTION, ALTER_WAREHOUSE, CREATE_FUNCTION, CREATE_WAREHOUSE,
};

/// Returns the rules for a ruleset.
pub fn ruleset(id: RulesetId) -> &'static [Rule] {
    match id {
        RulesetId::Main => MAIN.as_slice(),
        RulesetId::Jinja => JINJA.as_slice(),
        RulesetId::JinjaData => JINJA_DATA.as_slice(),
        RulesetId::Pragma => PRAGMA.as_slice(),
        RulesetId::Grant => GRANT.as_slice(),
        RulesetId::Clone => CLONE.as_slice(),
        RulesetId::Function => FUNCTION.as_slice(),
        RulesetId::Warehouse => WAREHOUSE.as_slice(),
        RulesetId::Unsupported => UNSUPPORTED.as_slice(),
        // resolved by the caller, which knows the active ruleset
        RulesetId::Current => MAIN.as_slice(),
    }
}
