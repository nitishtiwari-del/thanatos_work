//! Rendering query results in the output formats the CLI supports.

use crate::db::value::{PyValue, Value};
use crate::output::json;
use crate::output::tabulate::tabulate;
use crate::pycsv::{write_row, Dialect};

/// A value in a result row. `Strings` covers the Python lists that the
/// `tables` and `views` commands put in their rows.
#[derive(Clone, Debug)]
pub enum Cell {
    Sql(Value),
    Strings(Vec<String>),
}

impl Cell {
    pub fn text(value: impl Into<String>) -> Cell {
        Cell::Sql(Value::Text(value.into()))
    }

    pub fn int(value: i64) -> Cell {
        Cell::Sql(Value::Int(value))
    }

    /// How `str()` renders this value, used by the CSV writer and tabulate.
    fn as_value(&self) -> Value {
        match self {
            Cell::Sql(v) => v.clone(),
            Cell::Strings(items) => Value::Text(py_list_repr(items)),
        }
    }
}

fn py_list_repr(items: &[String]) -> String {
    format!(
        "[{}]",
        items
            .iter()
            .map(|i| crate::pytext::py_repr(i))
            .collect::<Vec<_>>()
            .join(", ")
    )
}

#[derive(Default, Clone)]
pub struct OutputOptions {
    pub nl: bool,
    pub arrays: bool,
    pub csv: bool,
    pub tsv: bool,
    pub no_headers: bool,
    pub table: bool,
    pub fmt: Option<String>,
    pub json_cols: bool,
}

/// `maybe_json(value)` - treat strings that look like JSON as JSON.
fn maybe_json(value: &Value) -> Option<PyValue> {
    let text = match value {
        Value::Text(s) => s,
        _ => return None,
    };
    let stripped = text.trim();
    if !(stripped.starts_with('{') || stripped.starts_with('[')) {
        return None;
    }
    crate::pyjson::loads(stripped).ok()
}

fn serialize_cell(cell: &Cell, json_cols: bool, out: &mut String) {
    let value = match cell {
        Cell::Strings(items) => {
            out.push_str(&json::dumps(&PyValue::List(
                items.iter().map(|i| PyValue::Str(i.clone())).collect(),
            )));
            return;
        }
        Cell::Sql(value) => value,
    };
    if json_cols {
        if let Some(parsed) = maybe_json(value) {
            out.push_str(&json::dumps(&parsed));
            return;
        }
    }
    json::write_sql_value(value, out);
}

/// `output_rows()` from cli.py
pub fn output_rows(
    headers: &[String],
    rows: &[Vec<Cell>],
    nl: bool,
    arrays: bool,
    json_cols: bool,
) -> Vec<String> {
    let mut lines: Vec<String> = Vec::new();
    for (i, row) in rows.iter().enumerate() {
        let is_last = i + 1 == rows.len();
        let first = i == 0;
        let mut serialized = String::new();
        if arrays {
            serialized.push('[');
            for (j, value) in row.iter().enumerate() {
                if j > 0 {
                    serialized.push_str(", ");
                }
                serialize_cell(value, json_cols, &mut serialized);
            }
            serialized.push(']');
        } else {
            // dict(zip(headers, row)): a repeated column name keeps its first
            // position but takes the last value.
            let mut pairs: indexmap::IndexMap<String, &Cell> = indexmap::IndexMap::new();
            for (j, value) in row.iter().enumerate() {
                let key = headers.get(j).cloned().unwrap_or_default();
                pairs.insert(key, value);
            }
            serialized.push('{');
            for (j, (key, value)) in pairs.iter().enumerate() {
                if j > 0 {
                    serialized.push_str(", ");
                }
                serialized.push_str(&json::dumps(&PyValue::Str(key.clone())));
                serialized.push_str(": ");
                serialize_cell(value, json_cols, &mut serialized);
            }
            serialized.push('}');
        }
        let firstchar = if nl {
            ""
        } else if first {
            "["
        } else {
            " "
        };
        let maybecomma = if !nl && !is_last { "," } else { "" };
        let lastchar = if is_last && !nl { "]" } else { "" };
        lines.push(format!(
            "{}{}{}{}",
            firstchar, serialized, maybecomma, lastchar
        ));
    }
    if lines.is_empty() {
        lines.push("[]".to_string());
    }
    lines
}

/// Python's `str()` of a value, which is what `csv.writer` writes.
pub fn value_to_csv_field(value: &Value) -> String {
    match value {
        Value::Null => String::new(),
        Value::Int(i) => i.to_string(),
        Value::BigInt(digits) => digits.clone(),
        Value::Real(f) => json::py_float_repr(*f),
        Value::Text(s) => s.clone(),
        Value::Blob(b) => {
            let mut out = String::from("b'");
            for byte in b {
                match *byte {
                    b'\\' => out.push_str("\\\\"),
                    b'\'' => out.push_str("\\'"),
                    b'\n' => out.push_str("\\n"),
                    b'\r' => out.push_str("\\r"),
                    b'\t' => out.push_str("\\t"),
                    0x20..=0x7e => out.push(*byte as char),
                    other => out.push_str(&format!("\\x{:02x}", other)),
                }
            }
            out.push('\'');
            out
        }
    }
}

/// Render a result set in whichever format the options select.
pub fn render(headers: &[String], rows: &[Vec<Cell>], options: &OutputOptions) -> String {
    if options.table || options.fmt.is_some() {
        let fmt = options.fmt.clone().unwrap_or_else(|| "simple".to_string());
        let values: Vec<Vec<Value>> = rows
            .iter()
            .map(|row| row.iter().map(|c| c.as_value()).collect())
            .collect();
        let mut out = tabulate(&values, headers, &fmt);
        out.push('\n');
        return out;
    }
    if options.csv || options.tsv {
        let dialect = if options.tsv {
            Dialect::excel_tab()
        } else {
            Dialect::excel()
        };
        let mut out = String::new();
        if !options.no_headers {
            out.push_str(&write_row(headers, &dialect));
        }
        for row in rows {
            let fields: Vec<String> = row
                .iter()
                .map(|c| value_to_csv_field(&c.as_value()))
                .collect();
            out.push_str(&write_row(&fields, &dialect));
        }
        return out;
    }
    let mut out = String::new();
    for line in output_rows(
        headers,
        rows,
        options.nl,
        options.arrays,
        options.json_cols,
    ) {
        out.push_str(&line);
        out.push('\n');
    }
    out
}
