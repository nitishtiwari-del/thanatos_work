//! Reading records from CSV, TSV, JSON and newline-delimited JSON input.

pub mod sniff;

use crate::db::insert::{Cell, PyType, Record};
use crate::db::Value;
use crate::json::{self, Json};
use base64::Engine as _;
use indexmap::IndexMap;

/// `sqlite_utils.utils.Format`.
#[derive(Clone, Copy, Debug, PartialEq)]
pub enum Format {
    Csv,
    Tsv,
    Json,
    Nl,
}

impl Format {
    pub fn from_suffix(suffix: &str) -> Option<Format> {
        match suffix.to_uppercase().as_str() {
            "CSV" => Some(Format::Csv),
            "TSV" => Some(Format::Tsv),
            "JSON" => Some(Format::Json),
            "NL" => Some(Format::Nl),
            _ => None,
        }
    }
}

/// The CSV dialect settings that matter for reading.
#[derive(Clone, Copy)]
pub struct Dialect {
    pub delimiter: char,
    pub quotechar: char,
    /// When false, a quote inside a quoted field simply ends the quoted part
    /// instead of escaping another quote. `csv.Sniffer` infers this.
    pub doublequote: bool,
}

impl Dialect {
    pub fn excel() -> Dialect {
        Dialect {
            delimiter: ',',
            quotechar: '"',
            doublequote: true,
        }
    }
    pub fn excel_tab() -> Dialect {
        Dialect {
            delimiter: '\t',
            ..Dialect::excel()
        }
    }
}

/// Python's `csv.reader`, which differs from most CSV parsers in how it treats
/// quote characters in the middle of an unquoted field.
pub fn read_csv(text: &str, dialect: Dialect) -> Vec<Vec<String>> {
    let chars: Vec<char> = text.chars().collect();
    let mut rows: Vec<Vec<String>> = Vec::new();
    let mut row: Vec<String> = Vec::new();
    let mut field = String::new();
    let mut i = 0usize;
    let mut in_quotes = false;
    let mut field_started = false;
    let mut any_content = false;
    while i < chars.len() {
        let c = chars[i];
        if in_quotes {
            if c == dialect.quotechar {
                if dialect.doublequote && chars.get(i + 1) == Some(&dialect.quotechar) {
                    field.push(dialect.quotechar);
                    i += 2;
                    continue;
                }
                // The rest of the field is read unquoted.
                in_quotes = false;
                i += 1;
                continue;
            }
            field.push(c);
            i += 1;
            continue;
        }
        if c == dialect.quotechar && !field_started {
            in_quotes = true;
            field_started = true;
            any_content = true;
            i += 1;
            continue;
        }
        if c == dialect.delimiter {
            row.push(std::mem::take(&mut field));
            field_started = false;
            any_content = true;
            i += 1;
            continue;
        }
        if c == '\r' || c == '\n' {
            if c == '\r' && chars.get(i + 1) == Some(&'\n') {
                i += 1;
            }
            i += 1;
            // A completely blank line yields an empty row, as Python's reader
            // does; otherwise the pending field completes the row.
            if any_content || !row.is_empty() {
                row.push(std::mem::take(&mut field));
                rows.push(std::mem::take(&mut row));
            } else {
                rows.push(Vec::new());
                field.clear();
            }
            field_started = false;
            any_content = false;
            continue;
        }
        field.push(c);
        field_started = true;
        any_content = true;
        i += 1;
    }
    if any_content || !field.is_empty() || !row.is_empty() {
        row.push(field);
        rows.push(row);
    }
    rows
}

/// Decode bytes using the named encoding, defaulting to UTF-8 with a BOM
/// allowance (Python's `utf-8-sig`).
pub fn decode(bytes: &[u8], encoding: Option<&str>) -> Result<String, String> {
    let name = encoding.unwrap_or("utf-8-sig");
    let normalized = name.to_lowercase().replace('_', "-");
    match normalized.as_str() {
        "utf-8-sig" | "utf8-sig" => {
            let body = bytes.strip_prefix(&[0xef, 0xbb, 0xbf]).unwrap_or(bytes);
            decode_utf8(body)
        }
        "utf-8" | "utf8" | "u8" | "utf" => decode_utf8(bytes),
        // Python's latin-1 maps bytes straight onto U+0000..U+00FF, which is
        // not the same as the Web's windows-1252.
        "latin-1" | "latin1" | "latin" | "iso-8859-1" | "iso8859-1" | "l1" | "8859"
        | "cp819" => Ok(bytes.iter().map(|b| *b as char).collect()),
        other => match encoding_rs::Encoding::for_label(other.as_bytes()) {
            Some(enc) => {
                let (text, _, had_errors) = enc.decode(bytes);
                if had_errors {
                    Err(format!(
                        "'{}' codec can't decode bytes: invalid data",
                        other
                    ))
                } else {
                    Ok(text.into_owned())
                }
            }
            None => Err(format!("unknown encoding: {}", name)),
        },
    }
}

/// Decode UTF-8, reporting failures the way Python's codec does.
fn decode_utf8(bytes: &[u8]) -> Result<String, String> {
    match std::str::from_utf8(bytes) {
        Ok(text) => Ok(text.to_string()),
        Err(e) => {
            let position = e.valid_up_to();
            let byte = bytes.get(position).copied().unwrap_or(0);
            let reason = if e.error_len().is_none() {
                "unexpected end of data"
            } else if matches!(byte, 0x80..=0xc1 | 0xf5..=0xff) {
                "invalid start byte"
            } else {
                "invalid continuation byte"
            };
            Err(format!(
                "'utf-8' codec can't decode byte 0x{:02x} in position {}: {}",
                byte, position, reason
            ))
        }
    }
}

/// Convert a JSON value to the cell that would be inserted for it.
pub fn json_to_cell(value: &Json) -> Cell {
    match value {
        Json::Null => Cell::null(),
        Json::Bool(b) => Cell {
            value: Value::Int(if *b { 1 } else { 0 }),
            pytype: PyType::Bool,
        },
        Json::Int(i) => Cell {
            value: Value::Int(*i),
            pytype: PyType::Int,
        },
        Json::BigInt(s) => Cell {
            // Values beyond i64 cannot be stored; keep the text so the
            // resulting error comes from SQLite rather than silently wrapping.
            value: Value::Text(s.clone()),
            pytype: PyType::Int,
        },
        Json::Float(f) => Cell {
            value: Value::Real(*f),
            pytype: PyType::Float,
        },
        Json::Str(s) => Cell {
            value: Value::Text(s.clone()),
            pytype: PyType::Str,
        },
        // `jsonify_if_needed` stores containers as JSON text.
        Json::Array(_) | Json::Object(_) => Cell {
            value: Value::Text(json::dumps_ensure_unicode(value)),
            pytype: PyType::Str,
        },
    }
}

/// Build a record from a JSON object, applying the base64 decoding.
pub fn record_from_json(object: &IndexMap<String, Json>) -> Record {
    let mut record = Record::new();
    for (key, value) in object {
        match value {
            Json::Object(map)
                if map.get("$base64") == Some(&Json::Bool(true))
                    && matches!(map.get("encoded"), Some(Json::Str(_))) =>
            {
                let encoded = match map.get("encoded") {
                    Some(Json::Str(s)) => s.clone(),
                    _ => String::new(),
                };
                match base64::engine::general_purpose::STANDARD.decode(&encoded) {
                    Ok(bytes) => record.insert(key.clone(), Cell::blob(bytes)),
                    Err(_) => record.insert(key.clone(), json_to_cell(value)),
                };
            }
            other => {
                record.insert(key.clone(), json_to_cell(other));
            }
        }
    }
    record
}

/// `flatten`: `{"a": {"b": 1}}` becomes `{"a_b": 1}`.
pub fn flatten(object: &IndexMap<String, Json>) -> IndexMap<String, Json> {
    let mut out: IndexMap<String, Json> = IndexMap::new();
    for (key, value) in object {
        match value {
            Json::Object(inner) => {
                for (key2, value2) in flatten(inner) {
                    out.insert(format!("{}_{}", key, key2), value2);
                }
            }
            other => {
                out.insert(key.clone(), other.clone());
            }
        }
    }
    out
}

/// `sqlite_utils.utils.TypeTracker`.
#[derive(Default)]
pub struct TypeTracker {
    /// Per column: whether it could still be an integer, and a float.
    trackers: IndexMap<String, (bool, bool)>,
}

impl TypeTracker {
    pub fn evaluate(&mut self, record: &Record) {
        for (key, cell) in record {
            let entry = self.trackers.entry(key.clone()).or_insert((true, true));
            let text = match &cell.value {
                Value::Text(s) => s.clone(),
                Value::Null => continue,
                _ => continue,
            };
            // The original skips falsey values entirely.
            if text.is_empty() {
                continue;
            }
            if !entry.0 && !entry.1 {
                continue;
            }
            if entry.0 && !py_int_parses(&text) {
                entry.0 = false;
            }
            if entry.1 && !py_float_parses(&text) {
                entry.1 = false;
            }
        }
    }

    /// `{column: type}` with the names `transform(types=...)` expects.
    pub fn types(&self) -> IndexMap<String, String> {
        self.trackers
            .iter()
            .map(|(k, (is_int, is_float))| {
                let t = if *is_int {
                    "INTEGER"
                } else if *is_float {
                    "FLOAT"
                } else {
                    "TEXT"
                };
                (k.clone(), t.to_string())
            })
            .collect()
    }
}

/// Python's `int(value)` for a string.
fn py_int_parses(text: &str) -> bool {
    let t = text.trim();
    if t.is_empty() {
        return false;
    }
    // Python allows underscores between digits.
    let body = t.strip_prefix(['+', '-']).unwrap_or(t);
    if body.is_empty() || body.starts_with('_') || body.ends_with('_') {
        return false;
    }
    let mut previous_underscore = false;
    for c in body.chars() {
        if c == '_' {
            if previous_underscore {
                return false;
            }
            previous_underscore = true;
            continue;
        }
        if !c.is_ascii_digit() {
            return false;
        }
        previous_underscore = false;
    }
    true
}

/// Python's `float(value)` for a string.
fn py_float_parses(text: &str) -> bool {
    let t = text.trim();
    if t.is_empty() {
        return false;
    }
    let lower = t.to_lowercase();
    let body = lower.strip_prefix(['+', '-']).unwrap_or(&lower);
    if matches!(body, "inf" | "infinity" | "nan") {
        return true;
    }
    let cleaned: String = t.chars().filter(|c| *c != '_').collect();
    // Rust accepts the same decimal syntax as Python apart from the special
    // values handled above; hexadecimal floats are rejected by both.
    cleaned.parse::<f64>().is_ok() && !cleaned.to_lowercase().contains('x')
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn csv_reader_without_doublequote_keeps_literal_quotes() {
        let dialect = Dialect {
            delimiter: ' ',
            quotechar: '"',
            doublequote: false,
        };
        let rows = read_csv("\"x\"\"y\",2\n", dialect);
        assert_eq!(rows[0], vec!["x\"y\",2"]);
    }

    #[test]
    fn csv_reader_emits_empty_rows_for_blank_lines() {
        let rows = read_csv("a,b\n\n1,2\n", Dialect::excel());
        assert_eq!(rows.len(), 3);
        assert!(rows[1].is_empty());
    }

    #[test]
    fn csv_reader_handles_quotes_and_newlines() {
        let rows = read_csv("a,b\n\"1,2\",\"x\ny\"\n", Dialect::excel());
        assert_eq!(rows[0], vec!["a", "b"]);
        assert_eq!(rows[1], vec!["1,2", "x\ny"]);
    }

    #[test]
    fn csv_reader_ignores_trailing_newline() {
        let rows = read_csv("a,b\n1,2\n", Dialect::excel());
        assert_eq!(rows.len(), 2);
    }

    #[test]
    fn int_and_float_detection_matches_python() {
        assert!(py_int_parses(" 3 "));
        assert!(py_int_parses("1_0"));
        assert!(!py_int_parses("3.0"));
        assert!(py_float_parses("3.0"));
        assert!(py_float_parses("inf"));
        assert!(!py_float_parses("abc"));
    }

    #[test]
    fn flatten_nests_keys() {
        let inner = json::loads("{\"a\": {\"b\": 1}}").unwrap();
        if let Json::Object(map) = inner {
            let flat = flatten(&map);
            assert!(flat.contains_key("a_b"));
        } else {
            panic!("expected an object");
        }
    }
}
