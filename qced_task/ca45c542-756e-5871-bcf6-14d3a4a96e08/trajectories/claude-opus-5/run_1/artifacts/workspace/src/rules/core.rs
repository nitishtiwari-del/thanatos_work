//! Rules that apply to every rule set (ALWAYS), and the rules for lexing
//! ordinary SQL expressions (CORE).

use crate::actions::Action;
use crate::rule::{group, Rule, EOS};
use crate::rules::common::{eol, jinja_start, sql_comment, sql_quoted_exp, NEWLINE};
use crate::rules::RuleSet;
use crate::tokens::TokenType;

pub fn always() -> Vec<Rule> {
    vec![
        Rule::new(
            "fmt_off",
            0,
            format!("{}{}", group(&[r"(--|#) ?fmt: ?off ?"]), eol()),
            Action::AddNodeToBuffer(TokenType::FmtOff),
        ),
        Rule::new(
            "fmt_on",
            1,
            format!("{}{}", group(&[r"(--|#) ?fmt: ?on ?"]), eol()),
            Action::AddNodeToBuffer(TokenType::FmtOn),
        ),
        // These match just the start of jinja tags, which allows the parser to
        // deal with nesting in a more powerful way than regex allows
        Rule::new(
            "jinja_start",
            120,
            jinja_start(),
            Action::LexRuleset(RuleSet::Jinja),
        ),
        // we should never match the end of a jinja tag by itself
        Rule::new(
            "jinja_end",
            130,
            group(&[r"[#}%]\}"]),
            Action::RaiseSqlfmtBracketError,
        ),
        Rule::new(
            "quoted_name",
            200,
            sql_quoted_exp(),
            Action::AddNodeToBuffer(TokenType::QuotedName),
        ),
        Rule::new("comment", 300, sql_comment(), Action::AddCommentToBuffer),
        Rule::new(
            "comment_start",
            310,
            group(&[r"/\*"]),
            Action::HandlePotentiallyNestedTokens {
                start_name: "comment_start",
                end_name: "comment_end",
                token_type: TokenType::Comment,
            },
        ),
        Rule::new(
            "comment_end",
            320,
            group(&[r"\*/"]),
            Action::RaiseSqlfmtBracketError,
        ),
        Rule::new("semicolon", 350, group(&[r";"]), Action::HandleSemicolon),
        Rule::new("newline", 9000, group(&[NEWLINE]), Action::HandleNewline),
    ]
}

pub fn core() -> Vec<Rule> {
    let mut rules = always();
    rules.extend([
        Rule::new(
            // see https://github.com/tconbeer/sqlfmt/issues/461
            "pg_operator",
            299, // comments are 300
            group(&[r"#(>>?|-|#)"]),
            Action::AddNodeToBuffer(TokenType::Operator),
        ),
        Rule::new(
            // see https://spark.apache.org/docs/latest/sql-ref-literals.html#integral-literal-syntax
            "spark_int_literals",
            400,
            group(&[r"(\+|-)?\d+(l|s|y)"]),
            Action::HandleNumber,
        ),
        Rule::new(
            // the (bd|d|f) groups add support for Spark fractional literals
            // https://spark.apache.org/docs/latest/sql-ref-literals.html#fractional-literals-syntax
            "number",
            401,
            group(&[
                r"0x[0-9a-f]+",
                r"0o[0-7]+",
                r"0b[0-1]+",
                r"(\+|-)?\d+(_\d+)*(\.\d*(_\d+)*)?(e(\+|-)?\d+)?(bd|d|f)?",
                r"(\+|-)?\.\d+(_\d+)*(e(\+|-)?\d+)?(bd|d|f)?",
            ]),
            Action::HandleNumber,
        ),
        Rule::new(
            "star",
            410,
            group(&[r"\*"]),
            Action::AddNodeToBuffer(TokenType::Star),
        ),
        Rule::new(
            "double_colon",
            420,
            group(&[r"::"]),
            Action::AddNodeToBuffer(TokenType::DoubleColon),
        ),
        Rule::new(
            "walrus",
            421,
            group(&[r":="]),
            Action::AddNodeToBuffer(TokenType::Operator),
        ),
        Rule::new(
            "colon",
            430,
            group(&[r":"]),
            Action::AddNodeToBuffer(TokenType::Colon),
        ),
        Rule::new(
            "comma",
            440,
            group(&[r","]),
            Action::AddNodeToBuffer(TokenType::Comma),
        ),
        Rule::new(
            "dot",
            450,
            group(&[r"\."]),
            Action::AddNodeToBuffer(TokenType::Dot),
        ),
        Rule::new(
            "bracket_open",
            500,
            group(&[
                r"\[",
                r"\(",
                r"\{",
                // bq/athena uses angle brackets for type definitions for
                // compound types
                r"(array|map|table|struct)\s*<",
            ]),
            Action::AddNodeToBuffer(TokenType::BracketOpen),
        ),
        Rule::new(
            "bracket_close",
            510,
            group(&[r"\]", r"\)", r"\}"]),
            Action::AddNodeToBuffer(TokenType::BracketClose),
        ),
        Rule::new(
            "other_identifiers",
            600,
            group(&[
                r"@\w+",             // stages
                r"metadata\$\w+",    // Snowflake metadata columns
                r"\$\d+",            // pg placeholders
                r"\$\w+",            // variables
                r"%(\([^%()]+\))?s", // psycopg placeholders
                r"\?\d+",            // bun placeholders
            ]),
            Action::AddNodeToBuffer(TokenType::Name),
        ),
        Rule::new(
            "angle_bracket_close",
            790,
            group(&[r">"]),
            Action::HandleClosingAngleBracket,
        ),
        Rule::new(
            "operator",
            800,
            group(&[
                r"\|\|?\/",           // square or cube root ||/
                r"~=",                // geo compare
                r"!?~{1,2}\*?",       // posix like/not like
                r"\?(=|!|<=|<!)",     // regex lookahead/behind
                r"\?(-\||\|\||-|\|)", // regex lookahead/behind
                r"@-@",               // length operator
                r"@@@?",              // center point operator; also text match
                r"<->",               // distance operator
                r"<=>",               // null-safe equals (mysql)
                r"@>",                // contains
                r"<@",                // contained by
                r"<>",
                r"\|?>>=?",
                r"<<(=|\|)?",
                r"=>",
                r"->>?",     // json extraction
                r"\?(&|\|)", // pg json contains keys
                r"&&",
                r"&<\|?", // not extends
                r"\|?&>", // not extends
                r"<\^",   // below
                r">\^",   // above
                r"\?#",   // intersect
                r"\|\|",
                r"-\|-",
                r"[*+?]?\?",          // regex greedy/non-greedy, also ?
                r"!!",                // negate text match
                r"%%",                // psycopg escaped mod operator
                r"[+\-*/%&|^=<>!]=?", // singles
            ]),
            Action::AddNodeToBuffer(TokenType::Operator),
        ),
        Rule::new(
            "name",
            5000,
            group(&[r"\w+"]),
            Action::AddNodeToBuffer(TokenType::Name),
        ),
    ]);
    rules
}

/// The terminator used by keyword rules: a non-word character, or the end of
/// the source string.
pub fn word_boundary() -> String {
    group(&[r"\W", EOS])
}
