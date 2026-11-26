//! Port of the `tabulate` package as used by `--table` and `--fmt`.
//!
//! Only the defaults the CLI uses are supported: `floatfmt="g"`, `intfmt=""`,
//! `missingval=""`, numbers aligned on the decimal point and strings aligned
//! left. The optional `wcwidth` package is not installed for the original
//! program, so widths are measured in Unicode code points.

use crate::db::value::Value;

#[derive(Clone, Copy, PartialEq, Eq, Debug)]
enum ColType {
    None,
    Bool,
    Int,
    Float,
    Bytes,
    Str,
}

#[derive(Clone, Copy, PartialEq, Eq, Debug)]
/// Only the alignments this tool can produce: numbers are aligned on the
/// decimal point, strings to the left, and the "pretty" format centres both.
enum Align {
    Left,
    Center,
    Decimal,
}

#[derive(Clone)]
enum LineFmt {
    None,
    Simple {
        begin: &'static str,
        fill: &'static str,
        sep: &'static str,
        end: &'static str,
    },
    PipeColons,
    GridColons,
    HtmlBegin,
    LatexBegin {
        booktabs: bool,
        longtable: bool,
    },
    AsciidocAbove,
}

#[derive(Clone)]
enum RowFmt {
    Simple {
        begin: &'static str,
        sep: &'static str,
        end: &'static str,
    },
    MediaWiki(&'static str),
    Textile,
    Html {
        tag: &'static str,
        raw: bool,
    },
    Moin {
        tag: &'static str,
        header: &'static str,
    },
    Latex {
        escape: bool,
    },
    Asciidoc {
        is_header: bool,
    },
}

struct TableFormat {
    lineabove: LineFmt,
    linebelowheader: LineFmt,
    linebetweenrows: LineFmt,
    linebelow: LineFmt,
    headerrow: RowFmt,
    datarow: RowFmt,
    padding: usize,
    with_header_hide: &'static [&'static str],
}

/// Every format name `tabulate.tabulate_formats` lists, in sorted order.
pub const TABLE_FORMATS: &[&str] = &[
    "asciidoc",
    "colon_grid",
    "double_grid",
    "double_outline",
    "fancy_grid",
    "fancy_outline",
    "github",
    "grid",
    "heavy_grid",
    "heavy_outline",
    "html",
    "jira",
    "latex",
    "latex_booktabs",
    "latex_longtable",
    "latex_raw",
    "mediawiki",
    "mixed_grid",
    "mixed_outline",
    "moinmoin",
    "orgtbl",
    "outline",
    "pipe",
    "plain",
    "presto",
    "pretty",
    "psql",
    "rounded_grid",
    "rounded_outline",
    "rst",
    "simple",
    "simple_grid",
    "simple_outline",
    "textile",
    "tsv",
    "unsafehtml",
    "youtrack",
];

fn grid(
    above: (&'static str, &'static str, &'static str, &'static str),
    belowheader: (&'static str, &'static str, &'static str, &'static str),
    between: Option<(&'static str, &'static str, &'static str, &'static str)>,
    below: (&'static str, &'static str, &'static str, &'static str),
    row: (&'static str, &'static str, &'static str),
) -> TableFormat {
    TableFormat {
        lineabove: LineFmt::Simple {
            begin: above.0,
            fill: above.1,
            sep: above.2,
            end: above.3,
        },
        linebelowheader: LineFmt::Simple {
            begin: belowheader.0,
            fill: belowheader.1,
            sep: belowheader.2,
            end: belowheader.3,
        },
        linebetweenrows: match between {
            Some(b) => LineFmt::Simple {
                begin: b.0,
                fill: b.1,
                sep: b.2,
                end: b.3,
            },
            None => LineFmt::None,
        },
        linebelow: LineFmt::Simple {
            begin: below.0,
            fill: below.1,
            sep: below.2,
            end: below.3,
        },
        headerrow: RowFmt::Simple {
            begin: row.0,
            sep: row.1,
            end: row.2,
        },
        datarow: RowFmt::Simple {
            begin: row.0,
            sep: row.1,
            end: row.2,
        },
        padding: 1,
        with_header_hide: &[],
    }
}

fn table_format(name: &str) -> TableFormat {
    match name {
        "plain" => TableFormat {
            lineabove: LineFmt::None,
            linebelowheader: LineFmt::None,
            linebetweenrows: LineFmt::None,
            linebelow: LineFmt::None,
            headerrow: RowFmt::Simple {
                begin: "",
                sep: "  ",
                end: "",
            },
            datarow: RowFmt::Simple {
                begin: "",
                sep: "  ",
                end: "",
            },
            padding: 0,
            with_header_hide: &[],
        },
        "grid" => grid(
            ("+", "-", "+", "+"),
            ("+", "=", "+", "+"),
            Some(("+", "-", "+", "+")),
            ("+", "-", "+", "+"),
            ("|", "|", "|"),
        ),
        "simple_grid" => grid(
            ("┌", "─", "┬", "┐"),
            ("├", "─", "┼", "┤"),
            Some(("├", "─", "┼", "┤")),
            ("└", "─", "┴", "┘"),
            ("│", "│", "│"),
        ),
        "rounded_grid" => grid(
            ("╭", "─", "┬", "╮"),
            ("├", "─", "┼", "┤"),
            Some(("├", "─", "┼", "┤")),
            ("╰", "─", "┴", "╯"),
            ("│", "│", "│"),
        ),
        "heavy_grid" => grid(
            ("┏", "━", "┳", "┓"),
            ("┣", "━", "╋", "┫"),
            Some(("┣", "━", "╋", "┫")),
            ("┗", "━", "┻", "┛"),
            ("┃", "┃", "┃"),
        ),
        "mixed_grid" => grid(
            ("┍", "━", "┯", "┑"),
            ("┝", "━", "┿", "┥"),
            Some(("├", "─", "┼", "┤")),
            ("┕", "━", "┷", "┙"),
            ("│", "│", "│"),
        ),
        "double_grid" => grid(
            ("╔", "═", "╦", "╗"),
            ("╠", "═", "╬", "╣"),
            Some(("╠", "═", "╬", "╣")),
            ("╚", "═", "╩", "╝"),
            ("║", "║", "║"),
        ),
        "fancy_grid" => grid(
            ("╒", "═", "╤", "╕"),
            ("╞", "═", "╪", "╡"),
            Some(("├", "─", "┼", "┤")),
            ("╘", "═", "╧", "╛"),
            ("│", "│", "│"),
        ),
        "colon_grid" => TableFormat {
            linebelowheader: LineFmt::GridColons,
            ..grid(
                ("+", "-", "+", "+"),
                ("+", "-", "+", "+"),
                Some(("+", "-", "+", "+")),
                ("+", "-", "+", "+"),
                ("|", "|", "|"),
            )
        },
        "outline" => grid(
            ("+", "-", "+", "+"),
            ("+", "=", "+", "+"),
            None,
            ("+", "-", "+", "+"),
            ("|", "|", "|"),
        ),
        "simple_outline" => grid(
            ("┌", "─", "┬", "┐"),
            ("├", "─", "┼", "┤"),
            None,
            ("└", "─", "┴", "┘"),
            ("│", "│", "│"),
        ),
        "rounded_outline" => grid(
            ("╭", "─", "┬", "╮"),
            ("├", "─", "┼", "┤"),
            None,
            ("╰", "─", "┴", "╯"),
            ("│", "│", "│"),
        ),
        "heavy_outline" => grid(
            ("┏", "━", "┳", "┓"),
            ("┣", "━", "╋", "┫"),
            None,
            ("┗", "━", "┻", "┛"),
            ("┃", "┃", "┃"),
        ),
        "mixed_outline" => grid(
            ("┍", "━", "┯", "┑"),
            ("┝", "━", "┿", "┥"),
            None,
            ("┕", "━", "┷", "┙"),
            ("│", "│", "│"),
        ),
        "double_outline" => grid(
            ("╔", "═", "╦", "╗"),
            ("╠", "═", "╬", "╣"),
            None,
            ("╚", "═", "╩", "╝"),
            ("║", "║", "║"),
        ),
        "fancy_outline" => grid(
            ("╒", "═", "╤", "╕"),
            ("╞", "═", "╪", "╡"),
            None,
            ("╘", "═", "╧", "╛"),
            ("│", "│", "│"),
        ),
        "github" => TableFormat {
            linebelow: LineFmt::None,
            with_header_hide: &["lineabove"],
            ..grid(
                ("|", "-", "|", "|"),
                ("|", "-", "|", "|"),
                None,
                ("|", "-", "|", "|"),
                ("|", "|", "|"),
            )
        },
        "pipe" => TableFormat {
            lineabove: LineFmt::PipeColons,
            linebelowheader: LineFmt::PipeColons,
            linebelow: LineFmt::None,
            with_header_hide: &["lineabove"],
            ..grid(
                ("|", "-", "|", "|"),
                ("|", "-", "|", "|"),
                None,
                ("|", "-", "|", "|"),
                ("|", "|", "|"),
            )
        },
        "orgtbl" => TableFormat {
            lineabove: LineFmt::None,
            linebelow: LineFmt::None,
            ..grid(
                ("|", "-", "+", "|"),
                ("|", "-", "+", "|"),
                None,
                ("|", "-", "+", "|"),
                ("|", "|", "|"),
            )
        },
        "jira" => TableFormat {
            lineabove: LineFmt::None,
            linebelowheader: LineFmt::None,
            linebetweenrows: LineFmt::None,
            linebelow: LineFmt::None,
            headerrow: RowFmt::Simple {
                begin: "||",
                sep: "||",
                end: "||",
            },
            datarow: RowFmt::Simple {
                begin: "|",
                sep: "|",
                end: "|",
            },
            padding: 1,
            with_header_hide: &[],
        },
        "presto" => TableFormat {
            lineabove: LineFmt::None,
            linebelowheader: LineFmt::Simple {
                begin: "",
                fill: "-",
                sep: "+",
                end: "",
            },
            linebetweenrows: LineFmt::None,
            linebelow: LineFmt::None,
            headerrow: RowFmt::Simple {
                begin: "",
                sep: "|",
                end: "",
            },
            datarow: RowFmt::Simple {
                begin: "",
                sep: "|",
                end: "",
            },
            padding: 1,
            with_header_hide: &[],
        },
        "pretty" => grid(
            ("+", "-", "+", "+"),
            ("+", "-", "+", "+"),
            None,
            ("+", "-", "+", "+"),
            ("|", "|", "|"),
        ),
        "psql" => grid(
            ("+", "-", "+", "+"),
            ("|", "-", "+", "|"),
            None,
            ("+", "-", "+", "+"),
            ("|", "|", "|"),
        ),
        "rst" => TableFormat {
            lineabove: LineFmt::Simple {
                begin: "",
                fill: "=",
                sep: "  ",
                end: "",
            },
            linebelowheader: LineFmt::Simple {
                begin: "",
                fill: "=",
                sep: "  ",
                end: "",
            },
            linebetweenrows: LineFmt::None,
            linebelow: LineFmt::Simple {
                begin: "",
                fill: "=",
                sep: "  ",
                end: "",
            },
            headerrow: RowFmt::Simple {
                begin: "",
                sep: "  ",
                end: "",
            },
            datarow: RowFmt::Simple {
                begin: "",
                sep: "  ",
                end: "",
            },
            padding: 0,
            with_header_hide: &[],
        },
        "mediawiki" => TableFormat {
            lineabove: LineFmt::Simple {
                begin: "{| class=\"wikitable\" style=\"text-align: left;\"",
                fill: "",
                sep: "",
                end: "\n|+ <!-- caption -->\n|-",
            },
            linebelowheader: LineFmt::Simple {
                begin: "|-",
                fill: "",
                sep: "",
                end: "",
            },
            linebetweenrows: LineFmt::Simple {
                begin: "|-",
                fill: "",
                sep: "",
                end: "",
            },
            linebelow: LineFmt::Simple {
                begin: "|}",
                fill: "",
                sep: "",
                end: "",
            },
            headerrow: RowFmt::MediaWiki("!"),
            datarow: RowFmt::MediaWiki("|"),
            padding: 0,
            with_header_hide: &[],
        },
        "moinmoin" => TableFormat {
            lineabove: LineFmt::None,
            linebelowheader: LineFmt::None,
            linebetweenrows: LineFmt::None,
            linebelow: LineFmt::None,
            headerrow: RowFmt::Moin {
                tag: "||",
                header: "'''",
            },
            datarow: RowFmt::Moin {
                tag: "||",
                header: "",
            },
            padding: 1,
            with_header_hide: &[],
        },
        "youtrack" => TableFormat {
            lineabove: LineFmt::None,
            linebelowheader: LineFmt::None,
            linebetweenrows: LineFmt::None,
            linebelow: LineFmt::None,
            headerrow: RowFmt::Simple {
                begin: "|| ",
                sep: " || ",
                end: " || ",
            },
            datarow: RowFmt::Simple {
                begin: "| ",
                sep: " | ",
                end: " |",
            },
            padding: 1,
            with_header_hide: &[],
        },
        "html" | "unsafehtml" => TableFormat {
            lineabove: LineFmt::HtmlBegin,
            linebelowheader: LineFmt::None,
            linebetweenrows: LineFmt::None,
            linebelow: LineFmt::Simple {
                begin: "</tbody>\n</table>",
                fill: "",
                sep: "",
                end: "",
            },
            headerrow: RowFmt::Html {
                tag: "th",
                raw: name == "unsafehtml",
            },
            datarow: RowFmt::Html {
                tag: "td",
                raw: name == "unsafehtml",
            },
            padding: 0,
            with_header_hide: &["lineabove"],
        },
        "latex" | "latex_raw" | "latex_booktabs" | "latex_longtable" => {
            let booktabs = name == "latex_booktabs";
            let longtable = name == "latex_longtable";
            TableFormat {
                lineabove: LineFmt::LatexBegin {
                    booktabs,
                    longtable,
                },
                linebelowheader: LineFmt::Simple {
                    begin: if booktabs {
                        "\\midrule"
                    } else if longtable {
                        "\\hline\n\\endhead"
                    } else {
                        "\\hline"
                    },
                    fill: "",
                    sep: "",
                    end: "",
                },
                linebetweenrows: LineFmt::None,
                linebelow: LineFmt::Simple {
                    begin: if booktabs {
                        "\\bottomrule\n\\end{tabular}"
                    } else if longtable {
                        "\\hline\n\\end{longtable}"
                    } else {
                        "\\hline\n\\end{tabular}"
                    },
                    fill: "",
                    sep: "",
                    end: "",
                },
                headerrow: RowFmt::Latex {
                    escape: name != "latex_raw",
                },
                datarow: RowFmt::Latex {
                    escape: name != "latex_raw",
                },
                padding: 1,
                with_header_hide: &[],
            }
        }
        "tsv" => TableFormat {
            lineabove: LineFmt::None,
            linebelowheader: LineFmt::None,
            linebetweenrows: LineFmt::None,
            linebelow: LineFmt::None,
            headerrow: RowFmt::Simple {
                begin: "",
                sep: "\t",
                end: "",
            },
            datarow: RowFmt::Simple {
                begin: "",
                sep: "\t",
                end: "",
            },
            padding: 0,
            with_header_hide: &[],
        },
        "textile" => TableFormat {
            lineabove: LineFmt::None,
            linebelowheader: LineFmt::None,
            linebetweenrows: LineFmt::None,
            linebelow: LineFmt::None,
            headerrow: RowFmt::Simple {
                begin: "|_. ",
                sep: "|_.",
                end: "|",
            },
            datarow: RowFmt::Textile,
            padding: 1,
            with_header_hide: &[],
        },
        "asciidoc" => TableFormat {
            lineabove: LineFmt::AsciidocAbove,
            linebelowheader: LineFmt::None,
            linebetweenrows: LineFmt::None,
            linebelow: LineFmt::Simple {
                begin: "|====",
                fill: "",
                sep: "",
                end: "",
            },
            headerrow: RowFmt::Asciidoc { is_header: true },
            datarow: RowFmt::Asciidoc { is_header: false },
            padding: 1,
            with_header_hide: &["lineabove"],
        },
        // "simple" and anything unknown
        _ => TableFormat {
            lineabove: LineFmt::Simple {
                begin: "",
                fill: "-",
                sep: "  ",
                end: "",
            },
            linebelowheader: LineFmt::Simple {
                begin: "",
                fill: "-",
                sep: "  ",
                end: "",
            },
            linebetweenrows: LineFmt::None,
            linebelow: LineFmt::Simple {
                begin: "",
                fill: "-",
                sep: "  ",
                end: "",
            },
            headerrow: RowFmt::Simple {
                begin: "",
                sep: "  ",
                end: "",
            },
            datarow: RowFmt::Simple {
                begin: "",
                sep: "  ",
                end: "",
            },
            padding: 0,
            with_header_hide: &["lineabove", "linebelow"],
        },
    }
}

/// Formats where a multiline cell is folded into several output lines.
const MULTILINE_FORMATS: &[&str] = &[
    "plain",
    "simple",
    "grid",
    "simple_grid",
    "rounded_grid",
    "heavy_grid",
    "mixed_grid",
    "double_grid",
    "fancy_grid",
    "colon_grid",
    "pipe",
    "orgtbl",
    "jira",
    "presto",
    "pretty",
    "psql",
    "rst",
    "github",
    "outline",
    "simple_outline",
    "rounded_outline",
    "heavy_outline",
    "mixed_outline",
    "double_outline",
    "fancy_outline",
];

fn width(s: &str) -> usize {
    s.chars().count()
}

fn multiline_width(s: &str) -> usize {
    s.split(['\r', '\n']).map(width).max().unwrap_or(0)
}

fn pad_left(w: usize, s: &str) -> String {
    let fmt = w.saturating_sub(width(s));
    format!("{}{}", " ".repeat(fmt), s)
}

fn pad_right(w: usize, s: &str) -> String {
    let fmt = w.saturating_sub(width(s));
    format!("{}{}", s, " ".repeat(fmt))
}

fn pad_both(w: usize, s: &str) -> String {
    let total = w.saturating_sub(width(s));
    let left = total / 2;
    format!("{}{}{}", " ".repeat(left), s, " ".repeat(total - left))
}

/// Python's `format(value, "g")`.
pub fn format_g(value: f64) -> String {
    if value.is_nan() {
        return "nan".to_string();
    }
    if value.is_infinite() {
        return if value > 0.0 { "inf" } else { "-inf" }.to_string();
    }
    let precision = 6usize;
    if value == 0.0 {
        return if value.is_sign_negative() {
            "-0".to_string()
        } else {
            "0".to_string()
        };
    }
    let exponent = {
        let formatted = format!("{:e}", value);
        let (_, exp) = formatted.split_once('e').unwrap();
        exp.parse::<i32>().unwrap()
    };
    if exponent < -4 || exponent >= precision as i32 {
        let mantissa = format!("{:.*e}", precision - 1, value);
        let (mantissa, exp) = mantissa.split_once('e').unwrap();
        let mantissa = strip_trailing_zeros(mantissa);
        let exp: i32 = exp.parse().unwrap();
        format!(
            "{}e{}{:02}",
            mantissa,
            if exp < 0 { "-" } else { "+" },
            exp.abs()
        )
    } else {
        let decimals = (precision as i32 - 1 - exponent).max(0) as usize;
        strip_trailing_zeros(&format!("{:.*}", decimals, value))
    }
}

fn strip_trailing_zeros(s: &str) -> String {
    if !s.contains('.') {
        return s.to_string();
    }
    let trimmed = s.trim_end_matches('0');
    trimmed.trim_end_matches('.').to_string()
}

/// `_isnumber` for strings.
fn is_number_str(s: &str) -> bool {
    match crate::db::value::py_float(s) {
        Some(v) => {
            let lower = s.trim().to_lowercase();
            !(v.is_infinite() || v.is_nan())
                || lower == "inf"
                || lower == "-inf"
                || lower == "nan"
        }
        None => false,
    }
}

fn is_int_str(s: &str) -> bool {
    crate::db::value::py_int(s).is_some()
}

fn cell_type(value: &Value) -> ColType {
    match value {
        Value::Null => ColType::None,
        Value::Int(_) | Value::BigInt(_) => ColType::Int,
        Value::Real(_) => ColType::Float,
        Value::Blob(_) => ColType::Bytes,
        Value::Text(s) => {
            if s.is_empty() {
                ColType::None
            } else if s == "True" || s == "False" {
                ColType::Bool
            } else if is_int_str(s) {
                ColType::Int
            } else if is_number_str(s) {
                ColType::Float
            } else {
                ColType::Str
            }
        }
    }
}

fn rank(t: ColType) -> usize {
    match t {
        ColType::None => 0,
        ColType::Bool => 1,
        ColType::Int => 2,
        ColType::Float => 3,
        ColType::Bytes => 4,
        ColType::Str => 5,
    }
}

fn unrank(r: usize) -> ColType {
    match r {
        0 => ColType::None,
        1 => ColType::Bool,
        2 => ColType::Int,
        3 => ColType::Float,
        4 => ColType::Bytes,
        _ => ColType::Str,
    }
}

fn column_type(values: &[&Value]) -> ColType {
    let mut acc = ColType::Bool;
    for value in values {
        acc = unrank(std::cmp::max(rank(acc), rank(cell_type(value))));
    }
    acc
}

/// `_format(val, valtype, "g", "", "")`
fn format_value(value: &Value, valtype: ColType) -> String {
    match value {
        Value::Null => return String::new(),
        Value::Text(s) if s.is_empty() => return String::new(),
        Value::Blob(b) if b.is_empty() => return String::new(),
        _ => {}
    }
    match valtype {
        ColType::Str => value_to_str(value),
        ColType::Int => value_to_str(value),
        ColType::Bytes => match value {
            Value::Blob(b) => match std::str::from_utf8(b) {
                Ok(s) if b.iter().all(|c| c.is_ascii()) => s.to_string(),
                _ => bytes_repr(b),
            },
            other => value_to_str(other),
        },
        ColType::Float => {
            let as_float = match value {
                Value::Real(f) => Some(*f),
                Value::Int(i) => Some(*i as f64),
                Value::Text(s) => crate::db::value::py_float(&s.replace(',', "")),
                _ => None,
            };
            match as_float {
                Some(f) => format_g(f),
                None => value_to_str(value),
            }
        }
        _ => value_to_str(value),
    }
}

fn value_to_str(value: &Value) -> String {
    match value {
        Value::Null => "None".to_string(),
        Value::Int(i) => i.to_string(),
        Value::BigInt(digits) => digits.clone(),
        Value::Real(f) => crate::output::json::py_float_repr(*f),
        Value::Text(s) => s.clone(),
        Value::Blob(b) => bytes_repr(b),
    }
}

fn bytes_repr(value: &[u8]) -> String {
    let mut out = String::from("b'");
    for b in value {
        match *b {
            b'\\' => out.push_str("\\\\"),
            b'\'' => out.push_str("\\'"),
            b'\n' => out.push_str("\\n"),
            b'\r' => out.push_str("\\r"),
            b'\t' => out.push_str("\\t"),
            0x20..=0x7e => out.push(*b as char),
            other => out.push_str(&format!("\\x{:02x}", other)),
        }
    }
    out.push('\'');
    out
}

/// `_afterpoint`
fn afterpoint(s: &str) -> i32 {
    if is_number_str(s) {
        if is_int_str(s) {
            return -1;
        }
        let pos = s.rfind('.');
        let pos = match pos {
            Some(p) => Some(p),
            None => s.to_lowercase().rfind('e'),
        };
        match pos {
            Some(p) => (s.chars().count() - s[..p].chars().count() - 1) as i32,
            None => -1,
        }
    } else {
        -1
    }
}

fn align_column(
    strings: &[String],
    alignment: Align,
    minwidth: usize,
    is_multiline: bool,
) -> Vec<String> {
    let mut strings: Vec<String> = strings.to_vec();
    let padfn: fn(usize, &str) -> String = match alignment {
        Align::Center => {
            strings = strings.iter().map(|s| s.trim().to_string()).collect();
            pad_both
        }
        Align::Decimal => {
            let decimals: Vec<i32> = strings.iter().map(|s| afterpoint(s)).collect();
            let maxdecimals = decimals.iter().copied().max().unwrap_or(0);
            strings = strings
                .iter()
                .zip(decimals.iter())
                .map(|(s, d)| format!("{}{}", s, " ".repeat((maxdecimals - d).max(0) as usize)))
                .collect();
            pad_left
        }
        Align::Left => {
            strings = strings.iter().map(|s| s.trim().to_string()).collect();
            pad_right
        }
    };
    let widths: Vec<usize> = if is_multiline {
        strings.iter().map(|s| multiline_width(s)).collect()
    } else {
        strings.iter().map(|s| width(s)).collect()
    };
    let maxwidth = std::cmp::max(widths.iter().copied().max().unwrap_or(0), minwidth);
    if is_multiline {
        strings
            .iter()
            .map(|ms| {
                ms.split('\n')
                    .map(|s| padfn(maxwidth, s))
                    .collect::<Vec<_>>()
                    .join("\n")
            })
            .collect()
    } else {
        strings.iter().map(|s| padfn(maxwidth, s)).collect()
    }
}

fn align_header(header: &str, alignment: Align, w: usize, is_multiline: bool) -> String {
    if is_multiline {
        return header
            .split(['\r', '\n'])
            .map(|h| align_header(h, alignment, w, false))
            .collect::<Vec<_>>()
            .join("\n");
    }
    match alignment {
        Align::Left => pad_right(w, header),
        Align::Center => pad_both(w, header),
        _ => pad_left(w, header),
    }
}

fn build_simple_row(cells: &[String], begin: &str, sep: &str, end: &str) -> String {
    let joined = format!("{}{}{}", begin, cells.join(sep), end);
    joined.trim_end().to_string()
}

fn html_escape(s: &str) -> String {
    s.replace('&', "&amp;")
        .replace('<', "&lt;")
        .replace('>', "&gt;")
        .replace('"', "&quot;")
        .replace('\'', "&#x27;")
}

fn latex_escape(s: &str) -> String {
    let mut out = String::new();
    for c in s.chars() {
        match c {
            '&' => out.push_str("\\&"),
            '%' => out.push_str("\\%"),
            '$' => out.push_str("\\$"),
            '#' => out.push_str("\\#"),
            '_' => out.push_str("\\_"),
            '^' => out.push_str("\\^{}"),
            '{' => out.push_str("\\{"),
            '}' => out.push_str("\\}"),
            '~' => out.push_str("\\textasciitilde{}"),
            '\\' => out.push_str("\\textbackslash{}"),
            '<' => out.push_str("\\ensuremath{<}"),
            '>' => out.push_str("\\ensuremath{>}"),
            c => out.push(c),
        }
    }
    out
}

fn build_row(
    cells: &[String],
    colwidths: &[usize],
    colaligns: &[Align],
    fmt: &RowFmt,
) -> Option<String> {
    match fmt {
        RowFmt::Simple { begin, sep, end } => Some(build_simple_row(cells, begin, sep, end)),
        RowFmt::MediaWiki(separator) => {
            let values: Vec<String> = cells
                .iter()
                .zip(colaligns.iter())
                .map(|(c, a)| {
                    let attr = match a {
                        Align::Left => "",
                        Align::Decimal => "style=\"text-align: right;\"| ",
                        Align::Center => "style=\"text-align: center;\"| ",
                    };
                    format!(" {}{} ", attr, c)
                })
                .collect();
            let colsep = format!("{}{}", separator, separator);
            Some(
                format!("{}{}", separator, values.join(&colsep))
                    .trim_end()
                    .to_string(),
            )
        }
        RowFmt::Textile => {
            let mut cells = cells.to_vec();
            if let Some(first) = cells.first_mut() {
                first.push(' ');
            }
            let values: Vec<String> = colaligns
                .iter()
                .zip(cells.iter())
                .map(|(a, v)| {
                    let prefix = match a {
                        Align::Left => "<.",
                        Align::Decimal => ">.",
                        Align::Center => "=.",
                    };
                    format!("{}{}", prefix, v)
                })
                .collect();
            Some(format!("|{}|", values.join("|")))
        }
        RowFmt::Html { tag, raw } => {
            let values: Vec<String> = cells
                .iter()
                .zip(colaligns.iter())
                .map(|(c, a)| {
                    let attr = match a {
                        Align::Left => "",
                        Align::Decimal => " style=\"text-align: right;\"",
                        Align::Center => " style=\"text-align: center;\"",
                    };
                    let content = if *raw { c.clone() } else { html_escape(c) };
                    format!("<{0}{1}>{2}</{0}>", tag, attr, content)
                })
                .collect();
            let rowhtml = format!("<tr>{}</tr>", values.join("").trim_end());
            Some(if *tag == "th" {
                format!("<table>\n<thead>\n{}\n</thead>\n<tbody>", rowhtml)
            } else {
                rowhtml
            })
        }
        RowFmt::Moin { tag, header } => {
            let values: Vec<String> = cells
                .iter()
                .zip(colaligns.iter())
                .map(|(c, a)| {
                    let attr = match a {
                        Align::Left => "",
                        Align::Decimal => "<style=\"text-align: right;\">",
                        Align::Center => "<style=\"text-align: center;\">",
                    };
                    format!("{}{} {} ", tag, attr, format!("{}{}{}", header, c, header))
                })
                .collect();
            Some(format!("{}||", values.join("")))
        }
        RowFmt::Latex { escape } => {
            let escaped: Vec<String> = cells
                .iter()
                .map(|c| if *escape { latex_escape(c) } else { c.clone() })
                .collect();
            Some(build_simple_row(&escaped, "", "&", "\\\\"))
        }
        RowFmt::Asciidoc { is_header } => {
            let data_line = format!("|{}", cells.join("|"));
            if *is_header {
                Some(format!(
                    "{}\n{}",
                    asciidoc_header_line(true, colwidths, colaligns),
                    data_line
                ))
            } else {
                Some(data_line)
            }
        }
    }
}

fn asciidoc_header_line(is_header: bool, colwidths: &[usize], colaligns: &[Align]) -> String {
    let specifiers: Vec<String> = colwidths
        .iter()
        .zip(colaligns.iter())
        .map(|(w, a)| {
            let align = match a {
                Align::Left => "<",
                Align::Decimal => ">",
                Align::Center => "^",
            };
            format!("{}{}", align, w)
        })
        .collect();
    let mut header_list = vec![format!("cols=\"{}\"", specifiers.join(","))];
    if is_header {
        header_list.push("options=\"header\"".to_string());
    }
    format!("[{}]\n|====", header_list.join(","))
}

fn build_line(colwidths: &[usize], colaligns: &[Align], fmt: &LineFmt) -> Option<String> {
    match fmt {
        LineFmt::None => None,
        LineFmt::Simple {
            begin,
            fill,
            sep,
            end,
        } => {
            let cells: Vec<String> = colwidths.iter().map(|w| fill.repeat(*w)).collect();
            Some(build_simple_row(&cells, begin, sep, end))
        }
        LineFmt::PipeColons => {
            let segments: Vec<String> = colaligns
                .iter()
                .zip(colwidths.iter())
                .map(|(a, w)| match a {
                    Align::Decimal => format!("{}:", "-".repeat(w.saturating_sub(1))),
                    Align::Center => format!(":{}:", "-".repeat(w.saturating_sub(2))),
                    Align::Left => format!(":{}", "-".repeat(w.saturating_sub(1))),
                })
                .collect();
            Some(format!("|{}|", segments.join("|")))
        }
        LineFmt::GridColons => {
            let segments: Vec<String> = colwidths
                .iter()
                .zip(colaligns.iter())
                .map(|(w, a)| match a {
                    Align::Decimal => format!("{}:", "=".repeat(w.saturating_sub(1))),
                    Align::Center => format!(":{}:", "=".repeat(w.saturating_sub(2))),
                    Align::Left => format!(":{}", "=".repeat(w.saturating_sub(1))),
                })
                .collect();
            Some(format!("+{}+", segments.join("+")))
        }
        LineFmt::HtmlBegin => Some("<table>\n<tbody>".to_string()),
        LineFmt::LatexBegin {
            booktabs,
            longtable,
        } => {
            let columns: String = colaligns
                .iter()
                .map(|a| match a {
                    Align::Left => "l",
                    Align::Decimal => "r",
                    Align::Center => "c",
                })
                .collect();
            Some(format!(
                "{}{}{}\n{}",
                if *longtable {
                    "\\begin{longtable}{"
                } else {
                    "\\begin{tabular}{"
                },
                columns,
                "}",
                if *booktabs { "\\toprule" } else { "\\hline" }
            ))
        }
        LineFmt::AsciidocAbove => Some(asciidoc_header_line(false, colwidths, colaligns)),
    }
}

fn pad_row(cells: &[String], padding: usize) -> Vec<String> {
    if cells.is_empty() {
        return Vec::new();
    }
    let pad = " ".repeat(padding);
    cells
        .iter()
        .map(|c| format!("{}{}{}", pad, c, pad))
        .collect()
}

/// `tabulate(rows, headers=headers, tablefmt=name)`
pub fn tabulate(rows: &[Vec<Value>], headers: &[String], name: &str) -> String {
    let name = if TABLE_FORMATS.contains(&name) {
        name
    } else {
        "simple"
    };
    let fmt = table_format(name);

    // "pretty" disables number parsing and centres everything.
    let pretty = name == "pretty";
    let min_padding = if pretty { 0 } else { 2 };
    let (numalign, stralign) = if pretty {
        (Align::Center, Align::Center)
    } else {
        (Align::Decimal, Align::Left)
    };
    let colon_grid = name == "colon_grid";

    let ncols = std::cmp::max(
        rows.iter().map(|r| r.len()).max().unwrap_or(0),
        headers.len(),
    );
    let mut headers: Vec<String> = headers.to_vec();
    let rst = name == "rst";
    let mut rows: Vec<Vec<Value>> = rows.to_vec();
    if rst {
        // Empty values in the first column of RST tables are escaped.
        for row in rows.iter_mut() {
            if let Some(first) = row.first_mut() {
                if matches!(first, Value::Text(s) if s.trim().is_empty()) {
                    *first = Value::Text("..".to_string());
                }
            }
        }
        if let Some(first) = headers.first_mut() {
            if first.trim().is_empty() {
                *first = "..".to_string();
            }
        }
    }

    let is_multiline = MULTILINE_FORMATS.contains(&name)
        && (headers.iter().any(|h| h.contains('\n') || h.contains('\r'))
            || rows.iter().flatten().any(|v| match v {
                Value::Text(s) => s.contains('\n') || s.contains('\r'),
                _ => false,
            }));

    // Columns of values, padded with NULL where rows are short.
    let null = Value::Null;
    let mut cols: Vec<Vec<&Value>> = Vec::new();
    for i in 0..ncols {
        cols.push(rows.iter().map(|r| r.get(i).unwrap_or(&null)).collect());
    }

    let coltypes: Vec<ColType> = cols
        .iter()
        .map(|c| if pretty { ColType::Str } else { column_type(c) })
        .collect();
    let formatted: Vec<Vec<String>> = cols
        .iter()
        .zip(coltypes.iter())
        .map(|(c, ct)| c.iter().map(|v| format_value(v, *ct)).collect())
        .collect();

    let mut aligns: Vec<Align> = coltypes
        .iter()
        .map(|ct| {
            if matches!(ct, ColType::Int | ColType::Float) {
                numalign
            } else {
                stralign
            }
        })
        .collect();
    if colon_grid {
        aligns = vec![Align::Left; ncols];
    }
    let aligns_for_data: Vec<Align> = if colon_grid {
        vec![Align::Left; ncols]
    } else {
        aligns.clone()
    };

    let mut minwidths: Vec<usize> = if !headers.is_empty() {
        headers.iter().map(|h| width(h) + min_padding).collect()
    } else {
        vec![0; ncols]
    };
    while minwidths.len() < ncols {
        minwidths.push(0);
    }

    let aligned: Vec<Vec<String>> = formatted
        .iter()
        .zip(aligns_for_data.iter())
        .zip(minwidths.iter())
        .map(|((c, a), minw)| align_column(c, *a, *minw, is_multiline))
        .collect();

    let header_aligns: Vec<Align> = if colon_grid {
        vec![Align::Left; ncols]
    } else {
        aligns.clone()
    };

    let out_headers: Vec<String>;
    if !headers.is_empty() {
        minwidths = minwidths
            .iter()
            .zip(aligned.iter())
            .map(|(minw, c)| {
                std::cmp::max(
                    *minw,
                    c.iter()
                        .map(|cl| if is_multiline { multiline_width(cl) } else { width(cl) })
                        .max()
                        .unwrap_or(0),
                )
            })
            .collect();
        out_headers = headers
            .iter()
            .zip(header_aligns.iter())
            .zip(minwidths.iter())
            .map(|((h, a), minw)| align_header(h, *a, *minw, is_multiline))
            .collect();
    } else {
        minwidths = aligned
            .iter()
            .map(|c| {
                c.iter()
                    .map(|cl| if is_multiline { multiline_width(cl) } else { width(cl) })
                    .max()
                    .unwrap_or(0)
            })
            .collect();
        out_headers = Vec::new();
    }

    let out_rows: Vec<Vec<String>> = (0..rows.len())
        .map(|i| aligned.iter().map(|c| c[i].clone()).collect())
        .collect();

    format_table(
        &fmt,
        &out_headers,
        &header_aligns,
        &out_rows,
        &minwidths,
        &aligns_for_data,
        is_multiline,
    )
}

#[allow(clippy::too_many_arguments)]
fn format_table(
    fmt: &TableFormat,
    headers: &[String],
    header_aligns: &[Align],
    rows: &[Vec<String>],
    colwidths: &[usize],
    colaligns: &[Align],
    is_multiline: bool,
) -> String {
    let mut lines: Vec<String> = Vec::new();
    let hidden: &[&str] = if !headers.is_empty() {
        fmt.with_header_hide
    } else {
        &[]
    };
    let pad = fmt.padding;
    let padded_widths: Vec<usize> = colwidths.iter().map(|w| w + 2 * pad).collect();

    let append_row = |lines: &mut Vec<String>,
                      cells: &[String],
                      aligns: &[Align],
                      rowfmt: &RowFmt| {
        if is_multiline {
            let colwidths: Vec<usize> = padded_widths.iter().map(|w| w - 2 * pad).collect();
            let cells_lines: Vec<Vec<String>> = cells
                .iter()
                .map(|c| c.split('\n').map(|s| s.to_string()).collect())
                .collect();
            let nlines = cells_lines.iter().map(|c| c.len()).max().unwrap_or(0);
            let padded: Vec<Vec<String>> = cells_lines
                .iter()
                .zip(colwidths.iter())
                .map(|(cl, w)| {
                    let mut cl = cl.clone();
                    while cl.len() < nlines {
                        cl.push(" ".repeat(*w));
                    }
                    cl
                })
                .collect();
            for i in 0..nlines {
                let line_cells: Vec<String> = padded.iter().map(|cl| cl[i].clone()).collect();
                let padded_ln = pad_row(&line_cells, pad);
                if let Some(line) = build_row(&padded_ln, &colwidths, aligns, rowfmt) {
                    lines.push(line);
                }
            }
        } else {
            let padded_ln = pad_row(cells, pad);
            if let Some(line) = build_row(&padded_ln, &padded_widths, aligns, rowfmt) {
                lines.push(line);
            }
        }
    };

    if !matches!(fmt.lineabove, LineFmt::None) && !hidden.contains(&"lineabove") {
        if let Some(line) = build_line(&padded_widths, colaligns, &fmt.lineabove) {
            lines.push(line);
        }
    }

    if !headers.is_empty() {
        append_row(&mut lines, headers, header_aligns, &fmt.headerrow);
        if !matches!(fmt.linebelowheader, LineFmt::None) && !hidden.contains(&"linebelowheader") {
            if let Some(line) = build_line(&padded_widths, colaligns, &fmt.linebelowheader) {
                lines.push(line);
            }
        }
    }

    if !rows.is_empty()
        && !matches!(fmt.linebetweenrows, LineFmt::None)
        && !hidden.contains(&"linebetweenrows")
    {
        for row in &rows[..rows.len() - 1] {
            append_row(&mut lines, row, colaligns, &fmt.datarow);
            if let Some(line) = build_line(&padded_widths, colaligns, &fmt.linebetweenrows) {
                lines.push(line);
            }
        }
        append_row(&mut lines, &rows[rows.len() - 1], colaligns, &fmt.datarow);
    } else {
        for row in rows {
            append_row(&mut lines, row, colaligns, &fmt.datarow);
        }
    }

    if !matches!(fmt.linebelow, LineFmt::None) && !hidden.contains(&"linebelow") {
        if let Some(line) = build_line(&padded_widths, colaligns, &fmt.linebelow) {
            lines.push(line);
        }
    }

    if !headers.is_empty() || !rows.is_empty() {
        lines.join("\n")
    } else {
        String::new()
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn format_g_matches_python() {
        assert_eq!(format_g(4.0), "4");
        assert_eq!(format_g(5.5), "5.5");
        assert_eq!(format_g(0.000001), "1e-06");
        assert_eq!(format_g(123456789.0), "1.23457e+08");
    }

    #[test]
    fn simple_table() {
        let rows = vec![
            vec![Value::Int(1), Value::Text("Cleo".into())],
            vec![Value::Int(2), Value::Text("Pancakes".into())],
        ];
        let headers = vec!["id".to_string(), "name".to_string()];
        assert_eq!(
            tabulate(&rows, &headers, "simple"),
            "  id  name\n----  --------\n   1  Cleo\n   2  Pancakes"
        );
    }
}
