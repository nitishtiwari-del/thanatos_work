//! Patterns shared by more than one ruleset.

use crate::rule::group;

pub const NEWLINE: &str = r"\r?\n";

pub fn eol() -> String {
    group(&[NEWLINE, r"$"])
}

/// The start of any jinja tag.
pub const JINJA_START: &str = r"(\{[{%#])";

/// Strings and quoted identifiers.
pub fn sql_quoted_exp() -> String {
    group(&[
        // tripled single quotes (optionally raw/bytes).  The body cannot be
        // a lazy .*? -- that closes on the first ''' it can reach, so
        // `select '''' || 'x' || ''''` would be read as a triple-quoted
        // string starting at the first quote and ending three quotes later,
        // stranding a lone quote that nothing can lex.  Matching quote runs
        // explicitly, and refusing a closer that is itself followed by
        // another quote, makes this alternative decline rather than mis-close.
        r"(rb?|b|br)?'''(?:[^'](?:[^']|'(?!''))*)?'''(?!')",
        // tripled double quotes follow the same quote-run rule.
        r#"(rb?|b|br)?"""(?:[^"](?:[^"]|"(?!""))*)?"""(?!")"#,
        // possibly escaped double quotes
        r#"(rb?|b|br|u&|@)?"([^"\\]*(\\.[^"\\]*|""[^"\\]*)*)""#,
        // possibly escaped single quotes
        r"(rb?|b|br|u&|x)?'([^'\\]*(\\.[^'\\]*|''[^'\\]*)*)'",
        // pg dollar-delimited strings
        r"\$(?P<tag>\w*)\$.*?\$(?P=tag)\$",
        // possibly escaped backtick
        r"`([^`\\]*(\\.[^`\\]*)*)`",
    ])
}

/// A lookahead that matches the start of any comment.
pub const SQL_COMMENT_START: &str = r"(?=--|#|//|/\*)";

pub fn sql_comment() -> String {
    group(&[
        r"--[^\r\n]*",
        r"#[^\r\n]*",
        // snowflake's js-style double-slash comment
        r"//[^\r\n]*",
        // simple block comment
        r"/\*[^*]*\*+(?:[^/*][^*]*\*+)*/",
    ])
}

pub const CREATE_FUNCTION: &str = r"create(\s+or\s+replace)?(\s+temp(orary)?)?(\s+secure)?(\s+external)?(\s+table)?\s+function(\s+if\s+not\s+exists)?";
pub const ALTER_DROP_FUNCTION: &str = r"(alter|drop)\s+function(\s+if\s+exists)?";

pub const CREATE_WAREHOUSE: &str = r"create(\s+or\s+replace)?\s+warehouse(\s+if\s+not\s+exists)?";
pub const ALTER_WAREHOUSE: &str = r"alter\s+warehouse(\s+if\s+exists)?";

pub fn create_clonable() -> String {
    format!(
        r"create(\s+or\s+replace)?\s+{}(\s+if\s+not\s+exists)?",
        group(&[
            r"database",
            r"schema",
            r"table",
            r"stage",
            r"file\s+format",
            r"sequence",
            r"stream",
            r"task",
        ])
    )
}

pub const PRAGMA_SET_CALL: &str = r"(pragma|set|call)";
