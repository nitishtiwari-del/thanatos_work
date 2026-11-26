//! The rules for the main lexing loop: ordinary SQL statements.

use crate::actions::Action;
use crate::rule::{group, Rule, EOS};
use crate::rules::common::{
    create_clonable, pragma_set_call, ALTER_DROP_FUNCTION, ALTER_WAREHOUSE, CREATE_FUNCTION,
    CREATE_WAREHOUSE,
};
use crate::rules::core::{core, word_boundary};
use crate::rules::RuleSet;
use crate::tokens::TokenType;

fn keyword(action: Action) -> Action {
    Action::HandleReservedKeyword(Box::new(action))
}

fn top_level_keyword(action: Action) -> Action {
    Action::HandleNonreservedTopLevelKeyword(Box::new(action))
}

pub fn main() -> Vec<Rule> {
    let mut rules = core();
    rules.extend([
        Rule::new(
            "star_columns",
            409, // star is 410
            format!("{}{}", group(&[r"\*columns"]), group(&[r"\(", EOS])),
            Action::AddNodeToBuffer(TokenType::Name),
        ),
        Rule::new(
            "statement_start",
            1000,
            format!("{}{}", group(&[r"case"]), word_boundary()),
            keyword(Action::AddNodeToBuffer(TokenType::StatementStart)),
        ),
        Rule::new(
            "statement_end",
            1010,
            format!("{}{}", group(&[r"end"]), word_boundary()),
            keyword(Action::SafeAddNodeToBuffer {
                token_type: TokenType::StatementEnd,
                fallback_token_type: TokenType::Name,
            }),
        ),
        Rule::new(
            // a join's using word operator must be followed by parens;
            // otherwise, it's probably a delete's USING, which is an
            // unterminated keyword
            "join_using",
            1049,
            format!("{}{}", group(&[r"using"]), group(&[r"\s*\("])),
            keyword(Action::AddNodeToBuffer(TokenType::WordOperator)),
        ),
        Rule::new(
            "unterm_keyword",
            1050,
            format!(
                "{}{}",
                group(&[
                    r"with(\s+recursive)?",
                    concat!(
                        r"select(\s+(as\s+struct|as\s+value))?",
                        r"(\s+(all|top\s+\d+|distinct))?",
                        // select into is ddl that needs additional handling
                        r"(?!\s+into)",
                    ),
                    r"delete\s+from",
                    r"from",
                    concat!(
                        r"((global|natural|asof|any)\s+)?",
                        r"((inner|left|right|full|cross)\s+)?",
                        r"((outer|semi|anti|any|all|asof|cross|positional|array|paste)\s+)?join",
                    ),
                    // this is the USING following DELETE, not the join
                    // operator (see above)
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
                word_boundary()
            ),
            keyword(Action::AddNodeToBuffer(TokenType::UntermKeyword)),
        ),
        Rule::new(
            // There are some function names in some dialects that are the same
            // as word operators in other dialects. Here we lex those as
            // function names IFF the name is immediately followed by a `(`
            // (with no space after the name. Otherwise they are lexed as
            // word_operators by the next rule.
            "functions_that_overlap_with_word_operators",
            1099,
            format!(
                "{}{}",
                group(&[r"filter", r"isnull", r"(r|i)?like"]),
                group(&[r"\("])
            ),
            keyword(Action::AddNodeToBuffer(TokenType::Name)),
        ),
        Rule::new(
            "word_operator",
            1100,
            format!(
                "{}{}",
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
                word_boundary()
            ),
            keyword(Action::AddNodeToBuffer(TokenType::WordOperator)),
        ),
        Rule::new(
            "star_replace_exclude",
            1101,
            format!("{}{}", group(&[r"exclude", r"replace"]), group(&[r"\s+\("])),
            keyword(Action::AddNodeToBuffer(TokenType::WordOperator)),
        ),
        Rule::new(
            "on",
            1120,
            format!("{}{}", group(&[r"on"]), word_boundary()),
            keyword(Action::AddNodeToBuffer(TokenType::On)),
        ),
        Rule::new(
            "boolean_operator",
            1200,
            format!("{}{}", group(&[r"and", r"or", r"not"]), word_boundary()),
            keyword(Action::AddNodeToBuffer(TokenType::BooleanOperator)),
        ),
        Rule::new(
            "frame_clause",
            1305,
            format!(
                "{}{}{}",
                group(&[r"(range|rows|groups)\s+"]),
                group(&[r"(between\s+)?((unbounded|\d+)\s+(preceding|following)|current\s+row)"]),
                word_boundary()
            ),
            keyword(Action::AddNodeToBuffer(TokenType::UntermKeyword)),
        ),
        Rule::new(
            // BQ arrays use an offset(n) function for indexing that we do not
            // want to match. This should only match the offset in
            // limit ... offset, which must be followed by a space
            "offset_keyword",
            1310,
            format!("{}{}", group(&[r"offset"]), group(&[r"\s+", EOS])),
            keyword(Action::AddNodeToBuffer(TokenType::UntermKeyword)),
        ),
        Rule::new(
            "set_operator",
            1320,
            format!(
                "{}{}",
                group(&[concat!(
                    r"((inner|((full|left)(\s+outer)?))\s+)?",
                    r"(union|intersect|except|minus)",
                    r"(\s+(all|distinct))?",
                    r"(\s+(by\s+name|((strict\s+)?corresponding(\s+by)?)))?",
                )]),
                word_boundary()
            ),
            keyword(Action::HandleSetOperator),
        ),
        Rule::new(
            "explain",
            2000,
            format!(
                "{}{}",
                group(&[r"explain(\s+(analyze|verbose|using\s+(tabular|json|text)))?"]),
                word_boundary()
            ),
            top_level_keyword(Action::AddNodeToBuffer(TokenType::UntermKeyword)),
        ),
        Rule::new(
            "pragma",
            2005,
            format!("{}{}", group(&[&pragma_set_call()]), word_boundary()),
            top_level_keyword(Action::LexRuleset(RuleSet::Pragma)),
        ),
        Rule::new(
            "grant",
            2010,
            format!("{}{}", group(&[r"grant", r"revoke"]), word_boundary()),
            top_level_keyword(Action::LexRuleset(RuleSet::Grant)),
        ),
        Rule::new(
            "create_clone",
            2015,
            format!(
                "{}{}",
                group(&[&format!(r"{}\s+.+?\s+clone", create_clonable())]),
                word_boundary()
            ),
            top_level_keyword(Action::LexRuleset(RuleSet::Clone)),
        ),
        Rule::new(
            "create_function",
            2020,
            format!(
                "{}{}",
                group(&[CREATE_FUNCTION, ALTER_DROP_FUNCTION]),
                word_boundary()
            ),
            top_level_keyword(Action::LexRuleset(RuleSet::Function)),
        ),
        Rule::new(
            "create_warehouse",
            2030,
            format!(
                "{}{}",
                group(&[CREATE_WAREHOUSE, ALTER_WAREHOUSE]),
                word_boundary()
            ),
            top_level_keyword(Action::LexRuleset(RuleSet::Warehouse)),
        ),
        Rule::new(
            "unsupported_ddl",
            2999,
            format!(
                "{}{}{}",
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
                    // prepare transaction statements are simple enough so
                    // we'll allow them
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
                word_boundary()
            ),
            top_level_keyword(Action::LexRuleset(RuleSet::Unsupported)),
        ),
    ]);
    rules
}
