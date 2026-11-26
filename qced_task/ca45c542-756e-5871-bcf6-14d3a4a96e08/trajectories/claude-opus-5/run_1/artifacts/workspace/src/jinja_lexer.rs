//! Just enough of jinja's lexer to tell whether a candidate jinja expression
//! is terminated by its own `}}`.
//!
//! Jinja expressions can contain nested dictionaries whose braces look like
//! the end of the expression; e.g., `{{ {'a': {'b': 1}} }}`. Jinja's lexer
//! tracks bracket balance, and only treats `}}` as the end of an expression
//! when brackets are balanced, so the analyzer uses it to check candidate
//! tokens.

use std::sync::OnceLock;

use crate::error::{fatal, Result};
use crate::pyutil::translate_newlines;
use crate::rule::Program;

struct Patterns {
    variable_end: Program,
    whitespace: Program,
    float: Program,
    integer: Program,
    name: Program,
    string: Program,
}

fn patterns() -> &'static Patterns {
    static PATTERNS: OnceLock<Patterns> = OnceLock::new();
    PATTERNS.get_or_init(|| Patterns {
        variable_end: Program::new(r"(\-\}\}\s*|\}\})"),
        whitespace: Program::new(r"(\s+)"),
        float: Program::new(r"((?<!\.)(\d+_)*\d+((\.(\d+_)*\d+)?e[+\-]?(\d+_)*\d+|\.(\d+_)*\d+))"),
        integer: Program::new(r"(0b(_?[0-1])+|0o(_?[0-7])+|0x(_?[\da-f])+|[1-9](_?\d)*|0(_?0)*)"),
        // jinja's name pattern is Python's \w plus combining marks
        name: Program::new(r"((?:\w|\p{M})+)"),
        string: Program::new(r#"('([^'\\]*(?:\\.[^'\\]*)*)'|"([^"\\]*(?:\\.[^"\\]*)*)")"#),
    })
}

/// Jinja's operators, longest first, so that `//` wins over `/`.
const OPERATORS: [&str; 26] = [
    "//", "**", "==", "!=", ">=", "<=", "+", "-", "/", "*", "%", "~", "[", "]", "(", ")", "{", "}",
    ">", "<", "=", ".", ":", "|", ",", ";",
];

/// True if the final token of `source` (which must start with a jinja
/// expression marker) is jinja's `variable_end` token.
pub fn ends_with_variable_end(source: &str) -> Result<bool> {
    let p = patterns();
    let source = translate_newlines(source);
    let source = source.as_str();

    // the root rule consumes the `{{`, along with any whitespace control
    let mut pos = match source.strip_prefix("{{") {
        Some(rest) => 2 + usize::from(rest.starts_with('-') || rest.starts_with('+')),
        None => return Ok(false),
    };

    let mut balancing_stack: Vec<char> = Vec::new();

    while pos < source.len() {
        if balancing_stack.is_empty() {
            if let Some(m) = p.variable_end.match_at(source, pos) {
                // the expression is closed; it is only the final token if
                // nothing follows it
                return Ok(m.end == source.len());
            }
        }
        if let Some(m) = p
            .whitespace
            .match_at(source, pos)
            .or_else(|| p.float.match_at(source, pos))
            .or_else(|| p.integer.match_at(source, pos))
            .or_else(|| p.name.match_at(source, pos))
            .or_else(|| p.string.match_at(source, pos))
        {
            pos = m.end;
            continue;
        }
        match next_operator(&source[pos..]) {
            Some(op) => {
                let c = op.chars().next().expect("operator is never empty");
                match c {
                    '{' => balancing_stack.push('}'),
                    '(' => balancing_stack.push(')'),
                    '[' => balancing_stack.push(']'),
                    '}' | ')' | ']' => match balancing_stack.pop() {
                        Some(expected) if expected == c => {}
                        Some(expected) => {
                            return fatal(format!("unexpected '{c}', expected '{expected}'"))
                        }
                        None => return fatal(format!("unexpected '{c}'")),
                    },
                    _ => {}
                }
                pos += op.len();
            }
            None => {
                let unexpected = source[pos..].chars().next().unwrap_or_default();
                return fatal(format!("unexpected char {unexpected:?} at {pos}"));
            }
        }
    }

    Ok(false)
}

fn next_operator(tail: &str) -> Option<&'static str> {
    OPERATORS.into_iter().find(|op| tail.starts_with(op))
}
