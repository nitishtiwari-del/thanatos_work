//! Pattern fragments shared by several rule sets.

use crate::rule::{group, EOS};

pub const NEWLINE: &str = r"\r?\n";

pub fn eol() -> String {
    group(&[NEWLINE, EOS])
}

pub fn jinja_start() -> String {
    group(&[r"\{[{%#]"])
}

pub fn sql_quoted_exp() -> String {
    group(&[
        // tripled single quotes (optionally raw/bytes).
        //
        // The body cannot be a lazy .*? — that closes on the FIRST ''' it can
        // reach, so `select '''' || 'x' || ''''` is read as a triple-quoted
        // string starting at the first quote and ending three quotes later,
        // stranding a lone quote that nothing can lex. Matching quote runs
        // explicitly, and refusing a closer that is itself followed by another
        // quote, makes the alternative decline rather than mis-close, so the
        // escaped-single-quote alternative below gets its turn. [^'] rather
        // than [^'\r\n] because these patterns match newlines with `.` and
        // multi-line triple-quoted strings must keep matching.
        r"(rb?|b|br)?'''(?:[^'](?:[^']|'(?!''))*)?'''(?!')",
        // tripled double quotes follow the same quote-run rule as single quotes.
        r#"(rb?|b|br)?"""(?:[^"](?:[^"]|"(?!""))*)?"""(?!")"#,
        // possibly escaped double quotes
        r#"(rb?|b|br|u&|@)?"([^"\\]*(\\.[^"\\]*|""[^"\\]*)*)""#,
        // possibly escaped single quotes
        r"(rb?|b|br|u&|x)?'([^'\\]*(\\.[^'\\]*|''[^'\\]*)*)'",
        // pg dollar-delimited strings
        r"\$(?<tag>\w*)\$.*?\$\k<tag>\$",
        // possibly escaped backtick
        r"`([^`\\]*(\\.[^`\\]*)*)`",
    ])
}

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

pub const CREATE_FUNCTION: &str = concat!(
    r"create(\s+or\s+replace)?(\s+temp(orary)?)?(\s+secure)?",
    r"(\s+external)?(\s+table)?",
    r"\s+function(\s+if\s+not\s+exists)?",
);

pub const ALTER_DROP_FUNCTION: &str = r"(alter|drop)\s+function(\s+if\s+exists)?";

pub const CREATE_WAREHOUSE: &str = r"create(\s+or\s+replace)?\s+warehouse(\s+if\s+not\s+exists)?";
pub const ALTER_WAREHOUSE: &str = r"alter\s+warehouse(\s+if\s+exists)?";

pub fn create_clonable() -> String {
    format!(
        "{}{}{}",
        r"create(\s+or\s+replace)?\s+",
        group(&[
            r"database",
            r"schema",
            r"table",
            r"stage",
            r"file\s+format",
            r"sequence",
            r"stream",
            r"task",
        ]),
        r"(\s+if\s+not\s+exists)?",
    )
}

pub fn pragma_set_call() -> String {
    group(&[r"pragma", r"set", r"call"])
}
