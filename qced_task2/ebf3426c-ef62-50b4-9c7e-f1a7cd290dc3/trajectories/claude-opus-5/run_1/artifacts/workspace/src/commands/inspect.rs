//! Commands that inspect or maintain a database without changing its rows.

use super::{click, echo_lines, open_db, output_format, reject_load_extension};
use crate::cli::{CliError, CliResult, Matches};
use crate::json::Json;
use crate::output::{self, tabulate, CsvWriter};
use std::io::Write;

/// One cell of the `tables` / `views` output, which may hold a list.
enum OutCell {
    Text(String),
    Int(i64),
    List(Vec<String>),
}

impl OutCell {
    fn to_json(&self) -> Json {
        match self {
            OutCell::Text(s) => Json::Str(s.clone()),
            OutCell::Int(i) => Json::Int(*i),
            OutCell::List(items) => {
                Json::Array(items.iter().map(|i| Json::Str(i.clone())).collect())
            }
        }
    }

    fn to_tabulate(&self) -> tabulate::Cell {
        match self {
            OutCell::Text(s) => tabulate::Cell::Str(s.clone()),
            OutCell::Int(i) => tabulate::Cell::Int(*i),
            OutCell::List(items) => {
                tabulate::Cell::Str(output::py_repr_str_list(items))
            }
        }
    }

    fn to_csv(&self) -> Option<String> {
        match self {
            OutCell::Text(s) => Some(s.clone()),
            OutCell::Int(i) => Some(i.to_string()),
            OutCell::List(items) => Some(items.join("\n")),
        }
    }
}

/// `tables` and, with `views == true`, `views`.
pub fn tables(m: &Matches, views: bool) -> CliResult<()> {
    reject_load_extension(m)?;
    let fmt = output_format(m);
    let path = m.arg("path").unwrap_or_default();
    let db = open_db(path)?;
    let counts = m.flag("counts");
    let with_columns = m.flag("columns");
    let with_schema = m.flag("schema");

    let mut headers: Vec<String> = vec![if views { "view" } else { "table" }.to_string()];
    if counts {
        headers.push("count".to_string());
    }
    if with_columns {
        headers.push("columns".to_string());
    }
    if with_schema {
        headers.push("schema".to_string());
    }

    let names = if views {
        db.view_names().map_err(click)?
    } else {
        db.table_names(m.flag("fts4"), m.flag("fts5")).map_err(click)?
    };
    let mut rows: Vec<Vec<OutCell>> = Vec::new();
    for name in &names {
        let table = db.table(name);
        let mut row: Vec<OutCell> = vec![OutCell::Text(name.clone())];
        if counts {
            row.push(OutCell::Int(table.count().map_err(click)?));
        }
        if with_columns {
            let cols: Vec<String> = table
                .columns()
                .map_err(click)?
                .into_iter()
                .map(|c| c.name)
                .collect();
            row.push(OutCell::List(cols));
        }
        if with_schema {
            row.push(OutCell::Text(table.schema().map_err(click)?));
        }
        rows.push(row);
    }

    let stdout = std::io::stdout();
    let mut out = stdout.lock();
    if fmt.table || fmt.fmt.is_some() {
        let name = fmt.fmt.clone().unwrap_or_else(|| "simple".to_string());
        let cells: Vec<Vec<tabulate::Cell>> = rows
            .iter()
            .map(|r| r.iter().map(|c| c.to_tabulate()).collect())
            .collect();
        let rendered = tabulate::tabulate(&cells, &headers, &name);
        let _ = writeln!(out, "{}", rendered);
    } else if fmt.csv || fmt.tsv {
        let mut writer = CsvWriter::new(fmt.tsv);
        if !fmt.no_headers {
            writer.write_row(&headers.iter().map(|h| Some(h.clone())).collect::<Vec<_>>());
        }
        for row in &rows {
            writer.write_row(&row.iter().map(|c| c.to_csv()).collect::<Vec<_>>());
        }
        let _ = out.write_all(writer.into_string().as_bytes());
    } else {
        let json_rows: Vec<Vec<Json>> = rows
            .iter()
            .map(|r| r.iter().map(|c| c.to_json()).collect())
            .collect();
        let lines = output::output_rows_json(&json_rows, &headers, fmt.nl, fmt.arrays);
        for line in lines {
            let _ = writeln!(out, "{}", line);
        }
    }
    Ok(())
}

pub fn schema(m: &Matches) -> CliResult<()> {
    reject_load_extension(m)?;
    let db = open_db(m.arg("path").unwrap_or_default())?;
    let tables = m.arg_list("tables");
    if tables.is_empty() {
        echo_lines(&[db.schema().map_err(click)?]);
    } else {
        for table in tables {
            echo_lines(&[db.table(table).schema().map_err(click)?]);
        }
    }
    Ok(())
}

pub fn dump(m: &Matches) -> CliResult<()> {
    reject_load_extension(m)?;
    let db = open_db(m.arg("path").unwrap_or_default())?;
    echo_lines(&db.iterdump().map_err(click)?);
    Ok(())
}

pub fn vacuum(m: &Matches) -> CliResult<()> {
    let db = open_db(m.arg("path").unwrap_or_default())?;
    db.vacuum().map_err(click)
}

pub fn analyze(m: &Matches) -> CliResult<()> {
    let db = open_db(m.arg("path").unwrap_or_default())?;
    let names = m.arg_list("names");
    if names.is_empty() {
        db.analyze(None).map_err(click)
    } else {
        for name in names {
            db.analyze(Some(name)).map_err(click)?;
        }
        Ok(())
    }
}

/// The FTS tables of a database, used when no table names are given.
fn fts_tables(db: &crate::db::Database) -> CliResult<Vec<String>> {
    let mut names = db.table_names(true, false).map_err(click)?;
    names.extend(db.table_names(false, true).map_err(click)?);
    Ok(names)
}

pub fn optimize(m: &Matches) -> CliResult<()> {
    reject_load_extension(m)?;
    let db = open_db(m.arg("path").unwrap_or_default())?;
    let mut tables: Vec<String> = m.arg_list("tables").iter().map(|s| s.to_string()).collect();
    if tables.is_empty() {
        tables = fts_tables(&db)?;
    }
    for table in &tables {
        db.table(table).optimize().map_err(click)?;
    }
    if !m.flag("no_vacuum") {
        db.vacuum().map_err(click)?;
    }
    Ok(())
}

pub fn rebuild_fts(m: &Matches) -> CliResult<()> {
    reject_load_extension(m)?;
    let db = open_db(m.arg("path").unwrap_or_default())?;
    let mut tables: Vec<String> = m.arg_list("tables").iter().map(|s| s.to_string()).collect();
    if tables.is_empty() {
        tables = fts_tables(&db)?;
    }
    for table in &tables {
        db.table(table).rebuild_fts().map_err(click)?;
    }
    Ok(())
}

pub fn enable_wal(m: &Matches) -> CliResult<()> {
    reject_load_extension(m)?;
    for path in m.arg_list("path") {
        open_db(path)?.enable_wal().map_err(click)?;
    }
    Ok(())
}

pub fn disable_wal(m: &Matches) -> CliResult<()> {
    reject_load_extension(m)?;
    for path in m.arg_list("path") {
        open_db(path)?.disable_wal().map_err(click)?;
    }
    Ok(())
}

pub fn enable_counts(m: &Matches) -> CliResult<()> {
    reject_load_extension(m)?;
    let db = open_db(m.arg("path").unwrap_or_default())?;
    let tables = m.arg_list("tables");
    if tables.is_empty() {
        return db.enable_counts().map_err(click);
    }
    let mut bad: Vec<String> = Vec::new();
    for table in &tables {
        if !db.table(table).exists().map_err(click)? {
            bad.push(table.to_string());
        }
    }
    if !bad.is_empty() {
        return Err(CliError::exception(format!(
            "Invalid tables: {}",
            output::py_repr_str_list(&bad)
        )));
    }
    for table in &tables {
        db.table(table).enable_counts().map_err(click)?;
    }
    Ok(())
}

pub fn reset_counts(m: &Matches) -> CliResult<()> {
    reject_load_extension(m)?;
    let db = open_db(m.arg("path").unwrap_or_default())?;
    db.reset_counts().map_err(click)
}

pub fn index_foreign_keys(m: &Matches) -> CliResult<()> {
    reject_load_extension(m)?;
    let db = open_db(m.arg("path").unwrap_or_default())?;
    db.index_foreign_keys().map_err(click)
}
