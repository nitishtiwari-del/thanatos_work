//! Rendering of query results in the formats the tool supports.

pub mod tabulate;

use crate::db::Value;
use crate::json::{self, Json};
use crate::pyfloat::repr_float;
use base64::Engine as _;
use indexmap::IndexMap;

/// The output format selected by the command line flags.
pub struct OutputFormat {
    pub nl: bool,
    pub arrays: bool,
    pub csv: bool,
    pub tsv: bool,
    pub no_headers: bool,
    pub table: bool,
    pub fmt: Option<String>,
    pub json_cols: bool,
}

/// `json_binary`: binary values become `{"$base64": true, "encoded": "..."}`.
pub fn value_to_json(value: &Value) -> Json {
    match value {
        Value::Null => Json::Null,
        Value::Int(i) => Json::Int(*i),
        Value::Real(f) => Json::Float(*f),
        Value::Text(s) => Json::Str(s.clone()),
        Value::Blob(b) => {
            let mut map = IndexMap::new();
            map.insert("$base64".to_string(), Json::Bool(true));
            map.insert(
                "encoded".to_string(),
                Json::Str(base64::engine::general_purpose::STANDARD.encode(b)),
            );
            Json::Object(map)
        }
    }
}

/// `maybe_json`: treat strings that parse as JSON objects or arrays as JSON.
fn maybe_json(value: &Value) -> Json {
    if let Value::Text(s) = value {
        let stripped = s.trim();
        if stripped.starts_with('{') || stripped.starts_with('[') {
            if let Ok(parsed) = json::loads(stripped) {
                return parsed;
            }
        }
    }
    value_to_json(value)
}

/// `output_rows`: the lines of JSON output for a result set.
pub fn output_rows(
    rows: &[Vec<Value>],
    headers: &[String],
    nl: bool,
    arrays: bool,
    json_cols: bool,
) -> Vec<String> {
    let converted: Vec<Vec<Json>> = rows
        .iter()
        .map(|row| {
            row.iter()
                .map(|v| if json_cols { maybe_json(v) } else { value_to_json(v) })
                .collect()
        })
        .collect();
    output_rows_json(&converted, headers, nl, arrays)
}

/// `output_rows` for values that are already JSON.
pub fn output_rows_json(
    rows: &[Vec<Json>],
    headers: &[String],
    nl: bool,
    arrays: bool,
) -> Vec<String> {
    let mut out: Vec<String> = Vec::new();
    for (index, row) in rows.iter().enumerate() {
        let is_last = index + 1 == rows.len();
        let values: Vec<Json> = row.clone();
        let data = if arrays {
            Json::Array(values)
        } else {
            let mut map: IndexMap<String, Json> = IndexMap::new();
            for (header, value) in headers.iter().zip(values.into_iter()) {
                map.insert(header.clone(), value);
            }
            Json::Object(map)
        };
        let first_char = if nl {
            ""
        } else if index == 0 {
            "["
        } else {
            " "
        };
        let maybe_comma = if !nl && !is_last { "," } else { "" };
        let last_char = if is_last && !nl { "]" } else { "" };
        out.push(format!(
            "{}{}{}{}",
            first_char,
            json::dumps(&data),
            maybe_comma,
            last_char
        ));
    }
    if out.is_empty() {
        out.push("[]".to_string());
    }
    out
}

/// `str()` of a value as Python's `csv` module would write it.
pub fn csv_cell(value: &Value) -> Option<String> {
    match value {
        // The csv writer writes `None` as an empty, unquoted field.
        Value::Null => None,
        Value::Int(i) => Some(i.to_string()),
        Value::Real(f) => Some(repr_float(*f)),
        Value::Text(s) => Some(s.clone()),
        Value::Blob(b) => Some(py_repr_bytes(b)),
    }
}

/// Python's `csv.writer` with the `excel` or `excel-tab` dialect.
pub struct CsvWriter {
    delimiter: char,
    out: String,
}

impl CsvWriter {
    pub fn new(tsv: bool) -> CsvWriter {
        CsvWriter {
            delimiter: if tsv { '\t' } else { ',' },
            out: String::new(),
        }
    }

    pub fn write_row(&mut self, cells: &[Option<String>]) {
        let single_empty =
            cells.len() == 1 && cells[0].as_deref().map(str::is_empty).unwrap_or(false);
        let mut parts: Vec<String> = Vec::with_capacity(cells.len());
        for cell in cells {
            match cell {
                None => parts.push(String::new()),
                Some(text) => {
                    let needs_quotes = single_empty
                        || text.chars().any(|c| {
                            c == self.delimiter || c == '"' || c == '\r' || c == '\n'
                        });
                    if needs_quotes {
                        parts.push(format!("\"{}\"", text.replace('"', "\"\"")));
                    } else {
                        parts.push(text.clone());
                    }
                }
            }
        }
        self.out.push_str(&parts.join(&self.delimiter.to_string()));
        self.out.push_str("\r\n");
    }

    pub fn into_string(self) -> String {
        self.out
    }
}

/// Python's `repr()` of a `bytes` object, which is what `str()` produces too.
pub fn py_repr_bytes(bytes: &[u8]) -> String {
    let mut out = String::from("b'");
    for b in bytes {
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

/// Python's `repr()` of a string.
pub fn py_repr_str(value: &str) -> String {
    let use_double = value.contains('\'') && !value.contains('"');
    let quote = if use_double { '"' } else { '\'' };
    let mut out = String::new();
    out.push(quote);
    for c in value.chars() {
        match c {
            '\\' => out.push_str("\\\\"),
            '\n' => out.push_str("\\n"),
            '\r' => out.push_str("\\r"),
            '\t' => out.push_str("\\t"),
            c if c == quote => {
                out.push('\\');
                out.push(c);
            }
            c if (c as u32) < 0x20 => out.push_str(&format!("\\x{:02x}", c as u32)),
            c => out.push(c),
        }
    }
    out.push(quote);
    out
}

/// Python's `repr()` of a list of strings.
pub fn py_repr_str_list(values: &[String]) -> String {
    format!(
        "[{}]",
        values
            .iter()
            .map(|v| py_repr_str(v))
            .collect::<Vec<_>>()
            .join(", ")
    )
}

/// Python's `repr()` of a dict of strings to type names.
pub fn py_repr_str_map(values: &IndexMap<String, String>) -> String {
    format!(
        "{{{}}}",
        values
            .iter()
            .map(|(k, v)| format!("{}: {}", py_repr_str(k), python_type_repr(v)))
            .collect::<Vec<_>>()
            .join(", ")
    )
}

/// How the original renders a column type in error messages.
fn python_type_repr(sqlite_type: &str) -> String {
    match sqlite_type {
        "INTEGER" => "<class 'int'>".to_string(),
        "FLOAT" => "<class 'float'>".to_string(),
        "BLOB" => "<class 'bytes'>".to_string(),
        _ => "<class 'str'>".to_string(),
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn json_rows_wrap_in_brackets() {
        let headers = vec!["id".to_string()];
        let rows = vec![vec![Value::Int(1)], vec![Value::Int(2)]];
        let lines = output_rows(&rows, &headers, false, false, false);
        assert_eq!(lines, vec!["[{\"id\": 1},", " {\"id\": 2}]"]);
    }

    #[test]
    fn empty_result_is_an_empty_list() {
        let lines = output_rows(&[], &["id".to_string()], false, false, false);
        assert_eq!(lines, vec!["[]"]);
    }

    #[test]
    fn csv_quotes_only_when_needed() {
        let mut writer = CsvWriter::new(false);
        writer.write_row(&[Some("a".into()), Some("b,c".into()), None]);
        assert_eq!(writer.into_string(), "a,\"b,c\",\r\n");
    }

    #[test]
    fn bytes_repr_matches_python() {
        assert_eq!(py_repr_bytes(b"ab\x00"), "b'ab\\x00'");
    }
}
