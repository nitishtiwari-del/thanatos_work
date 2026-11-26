//! `query`, `rows`, `search`, `triggers`, `indexes`, `tables`, `views`,
//! `schema` and `dump`.

use std::collections::HashMap;

use crate::cli::parse::Matches;
use crate::cli::Error;
use crate::commands::common::{
    check_no_load_extension, echo, open_db, output_options, write_bytes, write_out,
};
use crate::db::value::Value;
use crate::db::{Database, DbResult};
use crate::output::rows::{render, value_to_csv_field, Cell, OutputOptions};

/// Does this statement make `cursor.rowcount` meaningful? Python's sqlite3
/// only sets it for DML.
fn is_dml(sql: &str) -> bool {
    let mut rest = sql.trim_start();
    // Skip any leading comments, like pysqlite does.
    loop {
        if let Some(stripped) = rest.strip_prefix("--") {
            match stripped.find('\n') {
                Some(pos) => rest = stripped[pos + 1..].trim_start(),
                None => return false,
            }
        } else if let Some(stripped) = rest.strip_prefix("/*") {
            match stripped.find("*/") {
                Some(pos) => rest = stripped[pos + 2..].trim_start(),
                None => return false,
            }
        } else {
            break;
        }
    }
    let word: String = rest
        .chars()
        .take_while(|c| c.is_alphabetic())
        .collect::<String>()
        .to_lowercase();
    matches!(word.as_str(), "insert" | "update" | "delete" | "replace")
}

pub fn execute_query(
    db: &Database,
    sql: &str,
    params: &HashMap<String, Value>,
    raw: bool,
    raw_lines: bool,
    options: &OutputOptions,
) -> Result<(), Error> {
    // db.register_fts4_bm25() - needed to order FTS4 search results.
    crate::db::bm25::register(&db.conn).map_err(|e| Error::fail(e.to_string()))?;
    let mut stmt = db.conn.prepare(sql).map_err(|e| {
        let err: crate::db::DbError = e.into();
        Error::fail(err.message)
    })?;
    if stmt.column_count() == 0 {
        let rowcount: i64 = {
            let result = (|| -> DbResult<usize> {
                crate::db::bind_named(&mut stmt, params)?;
                stmt.raw_execute()?;
                Ok(db.conn.changes() as usize)
            })();
            match result {
                Ok(changes) => {
                    if is_dml(sql) {
                        changes as i64
                    } else {
                        -1
                    }
                }
                Err(err) => return Err(Error::fail(err.message)),
            }
        };
        let headers = vec!["rows_affected".to_string()];
        let rows = vec![vec![Cell::int(rowcount)]];
        write_out(&render(&headers, &rows, options));
        return Ok(());
    }

    let (headers, rows) = db
        .query_named(sql, params)
        .map_err(|e| Error::fail(e.message))?;

    if raw {
        if let Some(first) = rows.first() {
            match &first[0] {
                Value::Blob(data) => write_bytes(data),
                other => write_out(&value_to_csv_field_str(other)),
            }
        }
        return Ok(());
    }
    if raw_lines {
        for row in &rows {
            match &row[0] {
                Value::Blob(data) => {
                    write_bytes(data);
                    write_bytes(b"\n");
                }
                other => {
                    write_out(&value_to_csv_field_str(other));
                    write_out("\n");
                }
            }
        }
        return Ok(());
    }

    let cells: Vec<Vec<Cell>> = rows
        .into_iter()
        .map(|row| row.into_iter().map(Cell::Sql).collect())
        .collect();
    write_out(&render(&headers, &cells, options));
    Ok(())
}

/// Python's `str(value)` for a single value.
fn value_to_csv_field_str(value: &Value) -> String {
    match value {
        Value::Null => "None".to_string(),
        other => value_to_csv_field(other),
    }
}

fn params_from(matches: &Matches) -> HashMap<String, Value> {
    let mut params = HashMap::new();
    for pair in matches.multi_tuple("param") {
        if pair.len() == 2 {
            params.insert(pair[0].clone(), Value::Text(pair[1].clone()));
        }
    }
    params
}

pub fn query(matches: &Matches) -> Result<(), Error> {
    check_no_load_extension(matches)?;
    if !matches.multi("functions").is_empty() {
        return Err(crate::commands::common::unsupported("--functions"));
    }
    let db = open_db(matches.arg("path"))?;
    for pair in matches.multi_tuple("attach") {
        if pair.len() == 2 {
            attach(&db, &pair[0], &pair[1])?;
        }
    }
    let params = params_from(matches);
    execute_query(
        &db,
        matches.arg("sql"),
        &params,
        matches.flag("raw"),
        matches.flag("raw_lines"),
        &output_options(matches),
    )
}

fn attach(db: &Database, alias: &str, path: &str) -> Result<(), Error> {
    let resolved = std::fs::canonicalize(path)
        .map(|p| p.to_string_lossy().into_owned())
        .unwrap_or_else(|_| {
            let cwd = std::env::current_dir().unwrap_or_default();
            cwd.join(path).to_string_lossy().into_owned()
        });
    db.execute(&format!(
        "ATTACH DATABASE '{}' AS [{}];",
        resolved, alias
    ))?;
    Ok(())
}

pub fn rows(matches: &Matches) -> Result<(), Error> {
    check_no_load_extension(matches)?;
    let columns = matches.multi("column");
    let columns_sql = if columns.is_empty() {
        "*".to_string()
    } else {
        columns
            .iter()
            .map(|c| format!("[{}]", c))
            .collect::<Vec<_>>()
            .join(", ")
    };
    let mut sql = format!("select {} from [{}]", columns_sql, matches.arg("dbtable"));
    if let Some(where_clause) = matches.opt("where") {
        sql.push_str(&format!(" where {}", where_clause));
    }
    if let Some(order) = matches.opt("order") {
        sql.push_str(&format!(" order by {}", order));
    }
    if let Some(limit) = matches.opt_int("limit") {
        if limit != 0 {
            sql.push_str(&format!(" limit {}", limit));
        }
    }
    if let Some(offset) = matches.opt_int("offset") {
        if offset != 0 {
            sql.push_str(&format!(" offset {}", offset));
        }
    }
    let db = open_db(matches.arg("path"))?;
    let params = params_from(matches);
    execute_query(&db, &sql, &params, false, false, &output_options(matches))
}

pub fn triggers(matches: &Matches) -> Result<(), Error> {
    check_no_load_extension(matches)?;
    let db = open_db(matches.arg("path"))?;
    let mut sql =
        "select name, tbl_name as [table], sql from sqlite_master where type = 'trigger'"
            .to_string();
    let tables = matches.args("tables");
    if !tables.is_empty() {
        let memory = Database::memory()?;
        let quoted: Vec<String> = tables
            .iter()
            .map(|t| memory.quote(t))
            .collect::<DbResult<Vec<String>>>()?;
        sql.push_str(&format!(" and [table] in ({})", quoted.join(", ")));
    }
    execute_query(
        &db,
        &sql,
        &HashMap::new(),
        false,
        false,
        &output_options(matches),
    )
}

pub fn indexes(matches: &Matches) -> Result<(), Error> {
    check_no_load_extension(matches)?;
    let db = open_db(matches.arg("path"))?;
    let mut sql = "
    select
      sqlite_master.name as \"table\",
      indexes.name as index_name,
      xinfo.*
    from sqlite_master
      join pragma_index_list(sqlite_master.name) indexes
      join pragma_index_xinfo(index_name) xinfo
    where
      sqlite_master.type = 'table'
    "
    .to_string();
    let tables = matches.args("tables");
    if !tables.is_empty() {
        let memory = Database::memory()?;
        let quoted: Vec<String> = tables
            .iter()
            .map(|t| memory.quote(t))
            .collect::<DbResult<Vec<String>>>()?;
        sql.push_str(&format!(
            " and sqlite_master.name in ({})",
            quoted.join(", ")
        ));
    }
    if !matches.flag("aux") {
        sql.push_str(" and xinfo.key = 1");
    }
    execute_query(
        &db,
        &sql,
        &HashMap::new(),
        false,
        false,
        &output_options(matches),
    )
}

pub fn schema(matches: &Matches) -> Result<(), Error> {
    check_no_load_extension(matches)?;
    let db = open_db(matches.arg("path"))?;
    let tables = matches.args("tables");
    if tables.is_empty() {
        echo(&db.schema()?);
    } else {
        for table in tables {
            match db.object_schema(&table)? {
                Some(sql) => echo(&sql),
                // The original raises an uncaught TypeError here.
                None => return Err(Error::fail(format!("no such table: {}", table))),
            }
        }
    }
    Ok(())
}

pub fn dump(matches: &Matches) -> Result<(), Error> {
    check_no_load_extension(matches)?;
    let db = open_db(matches.arg("path"))?;
    for line in db.iterdump()? {
        echo(&line);
    }
    Ok(())
}

pub fn tables(matches: &Matches, views: bool) -> Result<(), Error> {
    check_no_load_extension(matches)?;
    let db = open_db(matches.arg("path"))?;
    let counts = matches.flag("counts");
    let columns = matches.flag("columns");
    let schema_flag = matches.flag("schema");
    let options = output_options(matches);

    let mut headers = vec![if views { "view" } else { "table" }.to_string()];
    if counts {
        headers.push("count".to_string());
    }
    if columns {
        headers.push("columns".to_string());
    }
    if schema_flag {
        headers.push("schema".to_string());
    }

    let items = if views {
        db.view_names()?
    } else {
        db.table_names(matches.flag("fts4"), matches.flag("fts5"))?
    };

    let mut rows: Vec<Vec<Cell>> = Vec::new();
    for name in items {
        let mut row = vec![Cell::text(name.clone())];
        if counts {
            let count = db
                .scalar(&format!("select count(*) from [{}]", name), &[])?
                .and_then(|v| v.as_i64())
                .unwrap_or(0);
            row.push(Cell::int(count));
        }
        if columns {
            let cols: Vec<String> = db.columns(&name)?.into_iter().map(|c| c.name).collect();
            if options.csv {
                row.push(Cell::text(cols.join("\n")));
            } else {
                row.push(Cell::Strings(cols));
            }
        }
        if schema_flag {
            row.push(Cell::text(db.object_schema(&name)?.unwrap_or_default()));
        }
        rows.push(row);
    }

    write_out(&render(&headers, &rows, &options));
    Ok(())
}

pub fn search(matches: &Matches) -> Result<(), Error> {
    check_no_load_extension(matches)?;
    let db = open_db(matches.arg("path"))?;
    let dbtable = matches.arg("dbtable");
    let table = crate::db::table::Table::new(&db, dbtable);
    if !table.exists()? {
        return Err(Error::fail(format!(
            "Table '{}' does not exist",
            dbtable
        )));
    }
    let fts_table = crate::commands::fts::detect_fts(&db, dbtable)?;
    if fts_table.is_none() {
        return Err(Error::fail(format!(
            "Table '{}' is not configured for full-text search",
            dbtable
        )));
    }
    let columns = matches.multi("column");
    if !columns.is_empty() {
        let table_columns = table.columns_dict()?;
        for c in &columns {
            if !table_columns.contains_key(c) {
                return Err(Error::fail(format!(
                    "Table '{}' has no column '{}",
                    dbtable, c
                )));
            }
        }
    }
    let sql = crate::commands::fts::search_sql(
        &db,
        dbtable,
        &columns,
        matches.opt("order"),
        matches.opt_int("limit"),
    )?;
    if matches.flag("show_sql") {
        echo(&sql);
        return Ok(());
    }
    let mut q = matches.arg("q").to_string();
    if matches.flag("quote") {
        q = db.quote_fts(&q);
    }
    let mut params = HashMap::new();
    params.insert("query".to_string(), Value::Text(q));
    match execute_query(&db, &sql, &params, false, false, &output_options(matches)) {
        Ok(()) => Ok(()),
        Err(err) => {
            let message = match &err {
                Error::Exception { message, .. } => message.clone(),
                _ => return Err(err),
            };
            if message.contains("malformed MATCH expression")
                || message.contains("unterminated string")
            {
                Err(Error::fail(format!(
                    "{}\n\nTry running this again with the --quote option",
                    message
                )))
            } else {
                Err(err)
            }
        }
    }
}
