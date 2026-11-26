//! The `analyze-tables` command and the column statistics it prints.

use indexmap::IndexMap;

use crate::cli::parse::Matches;
use crate::cli::Error;
use crate::commands::common::{check_no_load_extension, echo, open_db};
use crate::db::table::{InsertOptions, Table};
use crate::db::value::{PyValue, Record, Value};
use crate::db::{Database, DbResult};

struct ColumnDetails {
    table: String,
    column: String,
    total_rows: i64,
    num_null: i64,
    num_blank: i64,
    num_distinct: i64,
    most_common: Option<Vec<(Value, i64)>>,
    least_common: Option<Vec<(Value, i64)>>,
}

/// Python's ordering of the `(count, value)` pairs.
fn pair_key(pair: &(Value, i64)) -> (i64, ValueOrd) {
    (pair.1, ValueOrd(pair.0.clone()))
}

#[derive(PartialEq)]
struct ValueOrd(Value);

impl Eq for ValueOrd {}

impl PartialOrd for ValueOrd {
    fn partial_cmp(&self, other: &Self) -> Option<std::cmp::Ordering> {
        Some(self.cmp(other))
    }
}

impl Ord for ValueOrd {
    fn cmp(&self, other: &Self) -> std::cmp::Ordering {
        use std::cmp::Ordering;
        match (&self.0, &other.0) {
            // BigInt never reaches the database, so its ordering only has
            // to be consistent.
            (Value::BigInt(a), Value::BigInt(b)) => a.cmp(b),
            (Value::BigInt(_), _) => Ordering::Greater,
            (_, Value::BigInt(_)) => Ordering::Less,
            (Value::Null, Value::Null) => Ordering::Equal,
            (Value::Null, _) => Ordering::Less,
            (_, Value::Null) => Ordering::Greater,
            (Value::Int(a), Value::Int(b)) => a.cmp(b),
            (Value::Real(a), Value::Real(b)) => a.partial_cmp(b).unwrap_or(Ordering::Equal),
            (Value::Int(a), Value::Real(b)) => {
                (*a as f64).partial_cmp(b).unwrap_or(Ordering::Equal)
            }
            (Value::Real(a), Value::Int(b)) => {
                a.partial_cmp(&(*b as f64)).unwrap_or(Ordering::Equal)
            }
            (Value::Text(a), Value::Text(b)) => a.cmp(b),
            (Value::Blob(a), Value::Blob(b)) => a.cmp(b),
            (Value::Text(_), _) => Ordering::Greater,
            (_, Value::Text(_)) => Ordering::Less,
            (Value::Blob(_), _) => Ordering::Greater,
            (_, Value::Blob(_)) => Ordering::Less,
        }
    }
}

fn truncate(value: &Value, limit: usize) -> Value {
    match value {
        Value::Text(s) => {
            if s.chars().count() > limit {
                Value::Text(format!("{}...", s.chars().take(limit).collect::<String>()))
            } else {
                value.clone()
            }
        }
        other => other.clone(),
    }
}

#[allow(clippy::too_many_arguments)]
fn analyze_column(
    db: &Database,
    table: &str,
    column: &str,
    common_limit: i64,
    total_rows: i64,
    most_common: bool,
    least_common: bool,
) -> DbResult<ColumnDetails> {
    let num_null = db
        .scalar(
            &format!("select count(*) from [{}] where [{}] is null", table, column),
            &[],
        )?
        .and_then(|v| v.as_i64())
        .unwrap_or(0);
    let num_blank = db
        .scalar(
            &format!("select count(*) from [{}] where [{}] = ''", table, column),
            &[],
        )?
        .and_then(|v| v.as_i64())
        .unwrap_or(0);
    let num_distinct = db
        .scalar(
            &format!("select count(distinct [{}]) from [{}]", column, table),
            &[],
        )?
        .and_then(|v| v.as_i64())
        .unwrap_or(0);
    let mut most_common_results: Option<Vec<(Value, i64)>> = None;
    let mut least_common_results: Option<Vec<(Value, i64)>> = None;
    if num_distinct == 1 {
        let value = db
            .scalar(&format!("select [{}] from [{}] limit 1", column, table), &[])?
            .unwrap_or(Value::Null);
        most_common_results = Some(vec![(truncate(&value, 80), total_rows)]);
    } else if num_distinct != total_rows {
        if most_common {
            if num_null == total_rows {
                most_common_results = Some(vec![(Value::Null, total_rows)]);
            } else {
                let (_, rows) = db.query(
                    &format!(
                        "select [{}], count(*) from [{}] group by [{}] order by count(*) desc, [{}] limit {}",
                        column, table, column, column, common_limit
                    ),
                    &[],
                )?;
                let mut results: Vec<(Value, i64)> = rows
                    .into_iter()
                    .map(|r| (truncate(&r[0], 80), r[1].as_i64().unwrap_or(0)))
                    .collect();
                results.sort_by(|a, b| pair_key(b).cmp(&pair_key(a)));
                most_common_results = Some(results);
            }
        }
        if least_common {
            if num_distinct <= common_limit {
                least_common_results = None;
            } else {
                let (_, rows) = db.query(
                    &format!(
                        "select [{}], count(*) from [{}] group by [{}] order by count(*), [{}] desc limit {}",
                        column, table, column, column, common_limit
                    ),
                    &[],
                )?;
                let mut results: Vec<(Value, i64)> = rows
                    .into_iter()
                    .map(|r| (truncate(&r[0], 80), r[1].as_i64().unwrap_or(0)))
                    .collect();
                results.sort_by(|a, b| pair_key(a).cmp(&pair_key(b)));
                least_common_results = Some(results);
            }
        }
    }
    Ok(ColumnDetails {
        table: table.to_string(),
        column: column.to_string(),
        total_rows,
        num_null,
        num_blank,
        num_distinct,
        most_common: most_common_results,
        least_common: least_common_results,
    })
}

fn render_common(title: &str, values: &Option<Vec<(Value, i64)>>) -> String {
    match values {
        None => String::new(),
        Some(values) => {
            let mut lines = vec![title.to_string()];
            for (value, count) in values {
                lines.push(format!("    {}: {}", count, str_of(value)));
            }
            lines.join("\n")
        }
    }
}

/// Python's `str()` of a value read from SQLite.
fn str_of(value: &Value) -> String {
    match value {
        Value::Null => "None".to_string(),
        Value::Int(i) => i.to_string(),
        Value::Real(f) => crate::output::json::py_float_repr(*f),
        Value::Text(s) => s.clone(),
        Value::Blob(b) => String::from_utf8_lossy(b).into_owned(),
        Value::BigInt(digits) => digits.clone(),
    }
}

pub fn analyze_tables(matches: &Matches) -> Result<(), Error> {
    check_no_load_extension(matches)?;
    let db = open_db(matches.arg("path"))?;
    analyze_db(
        &db,
        &matches.args("tables"),
        &matches.multi("columns"),
        matches.flag("save"),
        matches.opt_int("common_limit").unwrap_or(10),
        matches.flag("no_most"),
        matches.flag("no_least"),
    )
}

pub fn analyze_db(
    db: &Database,
    tables: &[String],
    columns: &[String],
    save: bool,
    common_limit: i64,
    no_most: bool,
    no_least: bool,
) -> Result<(), Error> {
    let tables: Vec<String> = if tables.is_empty() {
        db.table_names(false, false)?
    } else {
        tables.to_vec()
    };
    let mut todo: Vec<(String, String)> = Vec::new();
    let mut table_counts: IndexMap<String, i64> = IndexMap::new();
    let mut seen_columns: Vec<String> = Vec::new();
    for table in &tables {
        table_counts.insert(table.clone(), Table::new(db, table).count()?);
        for column in db.columns(table)? {
            if columns.is_empty() || columns.contains(&column.name) {
                todo.push((table.clone(), column.name.clone()));
                if !seen_columns.contains(&column.name) {
                    seen_columns.push(column.name.clone());
                }
            }
        }
    }
    if !columns.is_empty() {
        let mut missing: Vec<String> = columns
            .iter()
            .filter(|c| !seen_columns.contains(c))
            .cloned()
            .collect();
        missing.sort();
        missing.dedup();
        if !missing.is_empty() {
            return Err(Error::fail(format!(
                "These columns were not found: {}",
                missing.join(", ")
            )));
        }
    }

    let total = todo.len();
    for (i, (table, column)) in todo.iter().enumerate() {
        let details = analyze_column(
            db,
            table,
            column,
            common_limit,
            *table_counts.get(table).unwrap_or(&0),
            !no_most,
            !no_least,
        )?;
        if save {
            save_details(db, &details)?;
        }
        let most_common_rendered = if details.num_null != details.total_rows {
            render_common("\n\n  Most common:", &details.most_common)
        } else {
            String::new()
        };
        let least_common_rendered = render_common("\n\n  Least common:", &details.least_common);
        let text = format!(
            "{table}.{column}: ({i}/{total})\n\n  Total rows: {total_rows}\n  Null rows: {num_null}\n  Blank rows: {num_blank}\n\n  Distinct values: {num_distinct}{most_common_rendered}{least_common_rendered}\n",
            table = details.table,
            column = details.column,
            i = i + 1,
            total = total,
            total_rows = details.total_rows,
            num_null = details.num_null,
            num_blank = details.num_blank,
            num_distinct = details.num_distinct,
            most_common_rendered = most_common_rendered,
            least_common_rendered = least_common_rendered
        );
        echo(&text);
    }
    Ok(())
}

fn save_details(db: &Database, details: &ColumnDetails) -> Result<(), Error> {
    let mut record = Record::new();
    record.insert(
        "table".to_string(),
        PyValue::Str(details.table.clone()),
    );
    record.insert(
        "column".to_string(),
        PyValue::Str(details.column.clone()),
    );
    record.insert("total_rows".to_string(), PyValue::Int(details.total_rows));
    record.insert("num_null".to_string(), PyValue::Int(details.num_null));
    record.insert("num_blank".to_string(), PyValue::Int(details.num_blank));
    record.insert(
        "num_distinct".to_string(),
        PyValue::Int(details.num_distinct),
    );
    record.insert(
        "most_common".to_string(),
        common_as_json(&details.most_common),
    );
    record.insert(
        "least_common".to_string(),
        common_as_json(&details.least_common),
    );
    let table = Table::new(db, "_analyze_tables_");
    let options = InsertOptions {
        pk: vec!["table".to_string(), "column".to_string()],
        replace: true,
        ..Default::default()
    };
    table.insert_all(vec![record], &options)?;
    Ok(())
}

/// The lists are stored as JSON, which is what `jsonify_if_needed` does.
fn common_as_json(values: &Option<Vec<(Value, i64)>>) -> PyValue {
    match values {
        None => PyValue::None,
        Some(values) => PyValue::List(
            values
                .iter()
                .map(|(value, count)| {
                    PyValue::List(vec![
                        match value {
                            Value::Null => PyValue::None,
                            Value::Int(i) => PyValue::Int(*i),
                            Value::Real(f) => PyValue::Float(*f),
                            Value::Text(s) => PyValue::Str(s.clone()),
                            Value::Blob(b) => PyValue::Bytes(b.clone()),
                            Value::BigInt(digits) => PyValue::BigInt(digits.clone()),
                        },
                        PyValue::Int(*count),
                    ])
                })
                .collect(),
        ),
    }
}
