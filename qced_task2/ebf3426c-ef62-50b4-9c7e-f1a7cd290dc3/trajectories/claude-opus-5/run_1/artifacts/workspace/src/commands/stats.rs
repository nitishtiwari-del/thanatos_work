//! `analyze-tables`, a port of `_analyze` and `Table.analyze_column`.

use super::{click, open_db, reject_load_extension};
use crate::cli::{CliError, CliResult, Matches};
use crate::db::insert::{Cell, InsertOptions, Record};
use crate::db::{Database, Value};
use crate::json::Json;
use std::cmp::Ordering;
use std::io::Write;

/// `sqlite_utils.db.ColumnDetails`.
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

pub fn analyze_tables(m: &Matches) -> CliResult<()> {
    reject_load_extension(m)?;
    let db = open_db(m.arg("path").unwrap_or_default())?;
    let tables: Vec<String> = m.arg_list("tables").iter().map(|s| s.to_string()).collect();
    let columns: Vec<String> = m.values("columns").iter().map(|s| s.to_string()).collect();
    analyze(
        &db,
        &tables,
        &columns,
        m.flag("save"),
        m.int_value("common_limit").unwrap_or(10),
        m.flag("no_most"),
        m.flag("no_least"),
    )
}

/// `_analyze`.
pub fn analyze(
    db: &Database,
    tables: &[String],
    columns: &[String],
    save: bool,
    common_limit: i64,
    no_most: bool,
    no_least: bool,
) -> CliResult<()> {
    let tables: Vec<String> = if tables.is_empty() {
        db.table_names(false, false).map_err(click)?
    } else {
        tables.to_vec()
    };
    let mut todo: Vec<(String, String)> = Vec::new();
    let mut table_counts: Vec<(String, i64)> = Vec::new();
    let mut seen_columns: Vec<String> = Vec::new();
    for table in &tables {
        table_counts.push((table.clone(), db.table(table).count().map_err(click)?));
        for column in db.table(table).columns().map_err(click)? {
            if columns.is_empty() || columns.contains(&column.name) {
                todo.push((table.clone(), column.name.clone()));
                if !seen_columns.contains(&column.name) {
                    seen_columns.push(column.name.clone());
                }
            }
        }
    }
    if !columns.is_empty() {
        let mut missing: Vec<&String> = columns
            .iter()
            .filter(|c| !seen_columns.contains(c))
            .collect();
        if !missing.is_empty() {
            missing.sort();
            let names: Vec<String> = missing.iter().map(|s| (*s).clone()).collect();
            return Err(CliError::exception(format!(
                "These columns were not found: {}",
                names.join(", ")
            )));
        }
    }

    let stdout = std::io::stdout();
    let mut out = stdout.lock();
    let total = todo.len();
    for (index, (table, column)) in todo.iter().enumerate() {
        let total_rows = table_counts
            .iter()
            .find(|(t, _)| t == table)
            .map(|(_, c)| *c)
            .unwrap_or(0);
        let details = analyze_column(
            db,
            table,
            column,
            common_limit,
            total_rows,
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
        let block = format!(
            "{table}.{column}: ({i}/{total})\n\n  Total rows: {total_rows}\n  Null rows: \
{num_null}\n  Blank rows: {num_blank}\n\n  Distinct values: \
{num_distinct}{most_common}{least_common}\n",
            table = details.table,
            column = details.column,
            i = index + 1,
            total = total,
            total_rows = details.total_rows,
            num_null = details.num_null,
            num_blank = details.num_blank,
            num_distinct = details.num_distinct,
            most_common = most_common_rendered,
            least_common = least_common_rendered
        );
        let _ = writeln!(out, "{}", block);
    }
    Ok(())
}

/// `_render_common`.
fn render_common(title: &str, values: &Option<Vec<(Value, i64)>>) -> String {
    match values {
        None => String::new(),
        Some(values) => {
            let mut lines = vec![title.to_string()];
            for (value, count) in values {
                lines.push(format!("    {}: {}", count, super::py_str(value)));
            }
            lines.join("\n")
        }
    }
}

/// `Table.analyze_column`.
fn analyze_column(
    db: &Database,
    table: &str,
    column: &str,
    common_limit: i64,
    total_rows: i64,
    most_common: bool,
    least_common: bool,
) -> CliResult<ColumnDetails> {
    let num_null = db
        .scalar(
            &format!(
                "select count(*) from [{}] where [{}] is null",
                table, column
            ),
            &[],
        )
        .map_err(click)?
        .as_i64()
        .unwrap_or(0);
    let num_blank = db
        .scalar(
            &format!("select count(*) from [{}] where [{}] = ''", table, column),
            &[],
        )
        .map_err(click)?
        .as_i64()
        .unwrap_or(0);
    let num_distinct = db
        .scalar(
            &format!("select count(distinct [{}]) from [{}]", column, table),
            &[],
        )
        .map_err(click)?
        .as_i64()
        .unwrap_or(0);
    let mut most_common_results: Option<Vec<(Value, i64)>> = None;
    let mut least_common_results: Option<Vec<(Value, i64)>> = None;
    if num_distinct == 1 {
        let value = db
            .scalar(&format!("select [{}] from [{}] limit 1", column, table), &[])
            .map_err(click)?;
        most_common_results = Some(vec![(truncate(value), total_rows)]);
    } else if num_distinct != total_rows {
        if most_common {
            if num_null == total_rows {
                // Optimisation: if every row is null there is nothing to group.
                most_common_results = Some(vec![(Value::Null, total_rows)]);
            } else {
                let rows = db
                    .query(
                        &format!(
                            "select [{c}], count(*) from [{t}] group by [{c}] order by count(*) \
desc, [{c}] limit {limit}",
                            c = column,
                            t = table,
                            limit = common_limit
                        ),
                        &[],
                    )
                    .map_err(click)?;
                let mut values: Vec<(Value, i64)> = rows
                    .rows
                    .iter()
                    .map(|r| (truncate(r[0].clone()), r[1].as_i64().unwrap_or(0)))
                    .collect();
                values.sort_by(|a, b| compare_pair(b, a));
                most_common_results = Some(values);
            }
        }
        if least_common {
            if num_distinct <= common_limit {
                // They would just be the most common values in reverse order.
                least_common_results = None;
            } else {
                let rows = db
                    .query(
                        &format!(
                            "select [{c}], count(*) from [{t}] group by [{c}] order by count(*), \
[{c}] desc limit {limit}",
                            c = column,
                            t = table,
                            limit = common_limit
                        ),
                        &[],
                    )
                    .map_err(click)?;
                let mut values: Vec<(Value, i64)> = rows
                    .rows
                    .iter()
                    .map(|r| (truncate(r[0].clone()), r[1].as_i64().unwrap_or(0)))
                    .collect();
                values.sort_by(compare_pair);
                least_common_results = Some(values);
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

/// `(count, value)` ordering, as the original sorts on.
fn compare_pair(a: &(Value, i64), b: &(Value, i64)) -> Ordering {
    a.1.cmp(&b.1).then_with(|| compare_value(&a.0, &b.0))
}

fn compare_value(a: &Value, b: &Value) -> Ordering {
    match (a, b) {
        (Value::Text(x), Value::Text(y)) => x.cmp(y),
        (Value::Int(x), Value::Int(y)) => x.cmp(y),
        (Value::Real(x), Value::Real(y)) => x.partial_cmp(y).unwrap_or(Ordering::Equal),
        (Value::Int(x), Value::Real(y)) => (*x as f64).partial_cmp(y).unwrap_or(Ordering::Equal),
        (Value::Real(x), Value::Int(y)) => x.partial_cmp(&(*y as f64)).unwrap_or(Ordering::Equal),
        _ => Ordering::Equal,
    }
}

/// `value_truncate=80`.
///
/// Numbers are returned unchanged; everything else is passed through `str()`
/// first, so a null becomes the string `"None"` - a quirk the original shares.
fn truncate(value: Value) -> Value {
    match value {
        Value::Int(_) | Value::Real(_) => value,
        other => {
            let text = super::py_str(&other);
            if text.chars().count() > 80 {
                Value::Text(format!("{}...", text.chars().take(80).collect::<String>()))
            } else {
                Value::Text(text)
            }
        }
    }
}

/// `db["_analyze_tables_"].insert(details, pk=("table", "column"), replace=True)`.
fn save_details(db: &Database, details: &ColumnDetails) -> CliResult<()> {
    let mut record = Record::new();
    record.insert("table".to_string(), Cell::text(&details.table));
    record.insert("column".to_string(), Cell::text(&details.column));
    record.insert("total_rows".to_string(), Cell::int(details.total_rows));
    record.insert("num_null".to_string(), Cell::int(details.num_null));
    record.insert("num_blank".to_string(), Cell::int(details.num_blank));
    record.insert("num_distinct".to_string(), Cell::int(details.num_distinct));
    record.insert(
        "most_common".to_string(),
        common_cell(&details.most_common),
    );
    record.insert(
        "least_common".to_string(),
        common_cell(&details.least_common),
    );
    let options = InsertOptions {
        pk: vec!["table".to_string(), "column".to_string()],
        replace: true,
        ..Default::default()
    };
    db.table("_analyze_tables_")
        .insert_all(vec![record], &options)
        .map_err(click)
}

fn common_cell(values: &Option<Vec<(Value, i64)>>) -> Cell {
    match values {
        None => Cell::null(),
        Some(values) => {
            let json = Json::Array(
                values
                    .iter()
                    .map(|(value, count)| {
                        Json::Array(vec![
                            crate::output::value_to_json(value),
                            Json::Int(*count),
                        ])
                    })
                    .collect(),
            );
            Cell::text(crate::json::dumps_ensure_unicode(&json))
        }
    }
}
