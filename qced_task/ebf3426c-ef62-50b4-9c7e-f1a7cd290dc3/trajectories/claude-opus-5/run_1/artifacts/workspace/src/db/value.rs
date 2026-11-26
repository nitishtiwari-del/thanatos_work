//! SQLite values, the Python-ish values that come out of JSON and CSV input,
//! and the type guessing rules that `sqlite_utils` applies to them.

use indexmap::{IndexMap, IndexSet};
use rusqlite::types::{ToSqlOutput, ValueRef};
use rusqlite::ToSql;

/// A value as stored in SQLite.
#[derive(Clone, Debug, PartialEq)]
pub enum Value {
    Null,
    Int(i64),
    Real(f64),
    Text(String),
    Blob(Vec<u8>),
    /// A Python integer too large for SQLite, kept so that the error message
    /// can report it.
    BigInt(String),
}

impl Value {
    pub fn from_ref(value: ValueRef<'_>) -> Value {
        match value {
            ValueRef::Null => Value::Null,
            ValueRef::Integer(i) => Value::Int(i),
            ValueRef::Real(f) => Value::Real(f),
            ValueRef::Text(t) => Value::Text(String::from_utf8_lossy(t).into_owned()),
            ValueRef::Blob(b) => Value::Blob(b.to_vec()),
        }
    }

    pub fn as_i64(&self) -> Option<i64> {
        match self {
            Value::Int(i) => Some(*i),
            _ => None,
        }
    }

    pub fn as_str(&self) -> Option<&str> {
        match self {
            Value::Text(s) => Some(s),
            _ => None,
        }
    }
}

impl ToSql for Value {
    fn to_sql(&self) -> rusqlite::Result<ToSqlOutput<'_>> {
        Ok(match self {
            Value::Null => ToSqlOutput::Borrowed(ValueRef::Null),
            Value::Int(i) => ToSqlOutput::Owned(rusqlite::types::Value::Integer(*i)),
            Value::Real(f) => ToSqlOutput::Owned(rusqlite::types::Value::Real(*f)),
            Value::Text(s) => ToSqlOutput::Borrowed(ValueRef::Text(s.as_bytes())),
            Value::Blob(b) => ToSqlOutput::Borrowed(ValueRef::Blob(b)),
            Value::BigInt(_) => {
                return Err(rusqlite::Error::ToSqlConversionFailure(Box::new(
                    std::io::Error::other("Python int too large to convert to SQLite INTEGER"),
                )))
            }
        })
    }
}

/// A value as produced by the JSON/CSV readers, mirroring the Python object
/// model closely enough for the type detection rules.
#[derive(Clone, Debug, PartialEq)]
pub enum PyValue {
    None,
    Bool(bool),
    Int(i64),
    /// An integer that does not fit in 64 bits.
    BigInt(String),
    Float(f64),
    Str(String),
    Bytes(Vec<u8>),
    List(Vec<PyValue>),
    Dict(IndexMap<String, PyValue>),
}

#[derive(Clone, Copy, Debug, PartialEq, Eq, Hash, PartialOrd, Ord)]
pub enum PyType {
    None,
    Bool,
    Int,
    Float,
    Str,
    Bytes,
    Container,
}

/// The SQLite column type a Python type maps to (`COLUMN_TYPE_MAPPING`).
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum ColType {
    Integer,
    Float,
    Text,
    Blob,
}

impl ColType {
    pub fn sql(&self) -> &'static str {
        match self {
            ColType::Integer => "INTEGER",
            ColType::Float => "FLOAT",
            ColType::Text => "TEXT",
            ColType::Blob => "BLOB",
        }
    }

    pub fn parse(name: &str) -> Option<ColType> {
        match name.to_ascii_uppercase().as_str() {
            "INTEGER" | "INT" => Some(ColType::Integer),
            "FLOAT" => Some(ColType::Float),
            "TEXT" | "STR" => Some(ColType::Text),
            "BLOB" | "BYTES" => Some(ColType::Blob),
            _ => None,
        }
    }
}

pub type Record = IndexMap<String, PyValue>;

impl PyValue {
    pub fn py_type(&self) -> PyType {
        match self {
            PyValue::None => PyType::None,
            PyValue::Bool(_) => PyType::Bool,
            PyValue::Int(_) | PyValue::BigInt(_) => PyType::Int,
            PyValue::Float(_) => PyType::Float,
            PyValue::Str(_) => PyType::Str,
            PyValue::Bytes(_) => PyType::Bytes,
            PyValue::List(_) | PyValue::Dict(_) => PyType::Container,
        }
    }

    /// `sqlite_utils.db.jsonify_if_needed`
    pub fn to_sql_value(&self) -> Value {
        match self {
            PyValue::None => Value::Null,
            PyValue::Bool(b) => Value::Int(i64::from(*b)),
            PyValue::Int(i) => Value::Int(*i),
            PyValue::BigInt(digits) => Value::BigInt(digits.clone()),
            PyValue::Float(f) => Value::Real(*f),
            PyValue::Str(s) => Value::Text(s.clone()),
            PyValue::Bytes(b) => Value::Blob(b.clone()),
            PyValue::List(_) | PyValue::Dict(_) => {
                Value::Text(crate::output::json::dumps_compact_unicode(self))
            }
        }
    }
}

/// `sqlite_utils.utils.types_for_column_types`
pub fn type_for_column_types(types: &IndexSet<PyType>) -> ColType {
    let mut types: IndexSet<PyType> = types.clone();
    if types.len() > 1 {
        types.shift_remove(&PyType::None);
    }
    if types.len() == 1 && types.contains(&PyType::None) {
        return ColType::Text;
    }
    if types.len() == 1 {
        return match types.iter().next().unwrap() {
            PyType::Int | PyType::Bool => ColType::Integer,
            PyType::Float => ColType::Float,
            PyType::Bytes => ColType::Blob,
            // Containers are stored as JSON text.
            _ => ColType::Text,
        };
    }
    let subset_of = |allowed: &[PyType]| types.iter().all(|t| allowed.contains(t));
    if subset_of(&[PyType::Int, PyType::Bool]) {
        ColType::Integer
    } else if subset_of(&[PyType::Int, PyType::Float, PyType::Bool]) {
        ColType::Float
    } else if subset_of(&[PyType::Bytes, PyType::Str]) {
        ColType::Blob
    } else {
        ColType::Text
    }
}

/// `sqlite_utils.utils.suggest_column_types`
pub fn suggest_column_types(records: &[Record]) -> IndexMap<String, ColType> {
    let mut all: IndexMap<String, IndexSet<PyType>> = IndexMap::new();
    for record in records {
        for (key, value) in record {
            all.entry(key.clone()).or_default().insert(value.py_type());
        }
    }
    all.into_iter()
        .map(|(key, types)| (key, type_for_column_types(&types)))
        .collect()
}

/// `sqlite_utils.utils.column_affinity`
pub fn column_affinity(column_type: &str) -> ColType {
    let t = column_type.to_ascii_uppercase();
    let t = t.trim();
    if t.is_empty() {
        // sqlite-utils differs from the SQLite spec here on purpose.
        return ColType::Text;
    }
    if t.contains("INT") {
        return ColType::Integer;
    }
    if t.contains("CHAR") || t.contains("CLOB") || t.contains("TEXT") {
        return ColType::Text;
    }
    if t.contains("BLOB") {
        return ColType::Blob;
    }
    ColType::Float
}

/// `sqlite_utils.utils.ValueTracker`, used by `--detect-types`.
#[derive(Default)]
pub struct ValueTracker {
    could_be_integer: bool,
    could_be_float: bool,
}

impl ValueTracker {
    pub fn new() -> ValueTracker {
        ValueTracker {
            could_be_integer: true,
            could_be_float: true,
        }
    }

    pub fn evaluate(&mut self, value: &PyValue) {
        let text = match value {
            PyValue::Str(s) => s.clone(),
            PyValue::None => return,
            other => format!("{:?}", other),
        };
        // Python treats empty strings as "no information".
        if text.is_empty() {
            return;
        }
        if !self.could_be_integer && !self.could_be_float {
            return;
        }
        if self.could_be_integer && py_int(&text).is_none() {
            self.could_be_integer = false;
        }
        if self.could_be_float && py_float(&text).is_none() {
            self.could_be_float = false;
        }
    }

    pub fn guessed_type(&self) -> &'static str {
        if self.could_be_integer {
            "integer"
        } else if self.could_be_float {
            "float"
        } else {
            "text"
        }
    }
}

/// Python's `int(str)`.
pub fn py_int(value: &str) -> Option<i64> {
    let trimmed = value.trim_matches(|c: char| c.is_whitespace());
    if trimmed.is_empty() {
        return None;
    }
    let mut cleaned = String::new();
    let mut prev_underscore = false;
    for (i, c) in trimmed.chars().enumerate() {
        if c == '_' {
            // Underscores must sit between digits.
            if i == 0 || prev_underscore {
                return None;
            }
            prev_underscore = true;
            continue;
        }
        prev_underscore = false;
        cleaned.push(c);
    }
    if prev_underscore {
        return None;
    }
    let (sign, digits) = match cleaned.strip_prefix('-') {
        Some(rest) => (-1i64, rest.to_string()),
        None => (1i64, cleaned.trim_start_matches('+').to_string()),
    };
    if digits.is_empty() || !digits.chars().all(|c| c.is_ascii_digit()) {
        return None;
    }
    digits.parse::<i64>().ok().map(|v| sign * v)
}

/// Python's `float(str)`.
pub fn py_float(value: &str) -> Option<f64> {
    let trimmed = value.trim_matches(|c: char| c.is_whitespace());
    if trimmed.is_empty() {
        return None;
    }
    let cleaned: String = trimmed.chars().filter(|c| *c != '_').collect();
    let lower = cleaned.to_ascii_lowercase();
    let (sign, body) = match lower.strip_prefix('-') {
        Some(rest) => (-1.0, rest),
        None => (1.0, lower.strip_prefix('+').unwrap_or(&lower)),
    };
    match body {
        "inf" | "infinity" => return Some(sign * f64::INFINITY),
        "nan" => return Some(f64::NAN),
        _ => {}
    }
    // Rust accepts the same decimal syntax as Python apart from these.
    if body.is_empty()
        || body.starts_with(|c: char| c == 'e' || c == 'E')
        || body.contains("0x")
    {
        return None;
    }
    if !body
        .chars()
        .all(|c| c.is_ascii_digit() || c == '.' || c == 'e' || c == '+' || c == '-')
    {
        return None;
    }
    body.parse::<f64>().ok().map(|v| sign * v)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn python_int_parsing() {
        assert_eq!(py_int(" 12 "), Some(12));
        assert_eq!(py_int("1_0"), Some(10));
        assert_eq!(py_int("1.5"), None);
        assert_eq!(py_int("+3"), Some(3));
        assert_eq!(py_int(""), None);
    }

    #[test]
    fn python_float_parsing() {
        assert_eq!(py_float("1.5"), Some(1.5));
        assert_eq!(py_float("1e5"), Some(100000.0));
        assert_eq!(py_float("abc"), None);
        assert!(py_float("nan").unwrap().is_nan());
    }

    #[test]
    fn affinity_rules() {
        assert_eq!(column_affinity("INTEGER"), ColType::Integer);
        assert_eq!(column_affinity("VARCHAR(10)"), ColType::Text);
        assert_eq!(column_affinity(""), ColType::Text);
        assert_eq!(column_affinity("REAL"), ColType::Float);
    }
}
