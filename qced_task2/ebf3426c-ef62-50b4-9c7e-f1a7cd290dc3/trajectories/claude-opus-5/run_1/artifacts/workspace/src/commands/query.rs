//! Commands that run a SQL query and print the result.

use super::{click, echo_lines, open_db, output_format, params, reject_load_extension, render};
use crate::cli::{CliError, CliResult, Matches};
use crate::db::fts::quote_fts;
use crate::db::insert::{InsertOptions, Record};
use crate::db::transform::TransformOptions;
use crate::db::{Database, Error, Rows, Value};
use crate::input::{self, Format};
use crate::output::OutputFormat;
use indexmap::IndexMap;
use std::io::Read;

/// `_execute_query`.
fn execute_query(
    db: &Database,
    sql: &str,
    query_params: &[(String, Value)],
    fmt: &OutputFormat,
    raw: bool,
    raw_lines: bool,
) -> CliResult<()> {
    let rows = run_query(db, sql, query_params).map_err(click)?;
    render(&rows, fmt, raw, raw_lines)
}

/// Statements whose `rowcount` Python's sqlite3 reports; everything else gets
/// `-1`.
fn is_dml(sql: &str) -> bool {
    let trimmed = sql.trim_start();
    let word: String = trimmed
        .chars()
        .take_while(|c| c.is_alphabetic())
        .collect::<String>()
        .to_lowercase();
    matches!(word.as_str(), "insert" | "update" | "delete" | "replace")
}

/// Run a statement, producing either its rows or a `rows_affected` count.
pub fn run_query(
    db: &Database,
    sql: &str,
    query_params: &[(String, Value)],
) -> Result<Rows, Error> {
    let returns_rows = {
        let stmt = db.conn.prepare(sql)?;
        stmt.column_count() > 0
    };
    if returns_rows {
        db.query_named(sql, query_params)
    } else {
        let changes = db.execute_named(sql, query_params)?;
        let count = if is_dml(sql) { changes as i64 } else { -1 };
        Ok(Rows {
            headers: vec!["rows_affected".to_string()],
            rows: vec![vec![Value::Int(count)]],
        })
    }
}

/// Register `rank_bm25`, which FTS4 searches order by.
pub fn register_fts4_bm25(db: &Database) -> CliResult<()> {
    use rusqlite::functions::FunctionFlags;
    db.conn
        .create_scalar_function(
            "rank_bm25",
            1,
            FunctionFlags::SQLITE_UTF8 | FunctionFlags::SQLITE_DETERMINISTIC,
            |ctx| {
                let raw: Vec<u8> = ctx.get(0)?;
                Ok(crate::commands::query::rank_bm25(&raw))
            },
        )
        .map_err(|e| click(Error::from(e)))
}

/// `sqlite_fts4.rank_bm25`, called with `matchinfo(table, 'pcnalx')`.
pub fn rank_bm25(raw: &[u8]) -> Option<f64> {
    if raw.is_empty() {
        return None;
    }
    let values: Vec<u32> = raw
        .chunks_exact(4)
        .map(|c| u32::from_ne_bytes([c[0], c[1], c[2], c[3]]))
        .collect();
    if values.len() < 3 {
        return None;
    }
    let phrase_count = values[0] as usize;
    let column_count = values[1] as usize;
    let total_row_count = values[2] as f64;
    let a_start = 3usize;
    let l_start = a_start + column_count;
    let x_start = l_start + column_count;
    if values.len() < x_start + 3 * column_count * phrase_count {
        return None;
    }
    // How much multiple matches in the same document increase the score, and
    // how much document length affects it.
    let k = 1.2f64;
    let b = 0.75f64;
    let mut score = 0.0f64;
    for phrase_index in 0..phrase_count {
        for column_index in 0..column_count {
            let average_num_tokens = values[a_start + column_index] as f64;
            let num_tokens = values[l_start + column_index] as f64;
            let d = if average_num_tokens == 0.0 {
                0.0
            } else {
                1.0 - b + (b * (num_tokens / average_num_tokens))
            };
            let base = x_start + 3 * (phrase_index * column_count + column_index);
            let term_frequency = values[base] as f64;
            let docs_with_hits = values[base + 2] as f64;
            let idf = ((total_row_count - docs_with_hits + 0.5) / (docs_with_hits + 0.5))
                .ln()
                .max(0.0);
            let denom = term_frequency + (k * d);
            let rhs = if denom == 0.0 {
                0.0
            } else {
                (term_frequency * (k + 1.0)) / denom
            };
            score += idf * rhs;
        }
    }
    Some(-score)
}

pub fn query(m: &Matches) -> CliResult<()> {
    reject_load_extension(m)?;
    if !m.values("functions").is_empty() {
        return Err(CliError::exception(
            "--functions requires a Python interpreter, which this build does not embed",
        ));
    }
    let db = open_db(m.arg("path").unwrap_or_default())?;
    for attach in m.tuples("attach") {
        db.attach(&attach[0], &attach[1]).map_err(click)?;
    }
    register_fts4_bm25(&db)?;
    execute_query(
        &db,
        m.arg("sql").unwrap_or_default(),
        &params(m),
        &output_format(m),
        m.flag("raw"),
        m.flag("raw_lines"),
    )
}

pub fn rows(m: &Matches) -> CliResult<()> {
    reject_load_extension(m)?;
    let columns = m.values("column");
    let column_sql = if columns.is_empty() {
        "*".to_string()
    } else {
        columns
            .iter()
            .map(|c| format!("[{}]", c))
            .collect::<Vec<_>>()
            .join(", ")
    };
    let mut sql = format!(
        "select {} from [{}]",
        column_sql,
        m.arg("dbtable").unwrap_or_default()
    );
    if let Some(where_clause) = m.value("where") {
        sql.push_str(" where ");
        sql.push_str(where_clause);
    }
    if let Some(order) = m.value("order") {
        sql.push_str(" order by ");
        sql.push_str(order);
    }
    // The original uses a truthiness test, so a limit or offset of 0 is
    // ignored.
    if let Some(limit) = m.int_value("limit") {
        if limit != 0 {
            sql.push_str(&format!(" limit {}", limit));
        }
    }
    if let Some(offset) = m.int_value("offset") {
        if offset != 0 {
            sql.push_str(&format!(" offset {}", offset));
        }
    }
    let db = open_db(m.arg("path").unwrap_or_default())?;
    register_fts4_bm25(&db)?;
    execute_query(&db, &sql, &params(m), &output_format(m), false, false)
}

pub fn triggers(m: &Matches) -> CliResult<()> {
    reject_load_extension(m)?;
    let db = open_db(m.arg("path").unwrap_or_default())?;
    let mut sql =
        "select name, tbl_name as [table], sql from sqlite_master where type = 'trigger'"
            .to_string();
    let tables = m.arg_list("tables");
    if !tables.is_empty() {
        let quoted: Vec<String> = tables
            .iter()
            .map(|t| sql_quote(t))
            .collect();
        sql.push_str(&format!(" and [table] in ({})", quoted.join(", ")));
    }
    register_fts4_bm25(&db)?;
    execute_query(&db, &sql, &[], &output_format(m), false, false)
}

pub fn indexes(m: &Matches) -> CliResult<()> {
    reject_load_extension(m)?;
    let db = open_db(m.arg("path").unwrap_or_default())?;
    let mut sql = "\n    select\n      sqlite_master.name as \"table\",\n      indexes.name as \
index_name,\n      xinfo.*\n    from sqlite_master\n      join pragma_index_list(sqlite_master.name) \
indexes\n      join pragma_index_xinfo(index_name) xinfo\n    where\n      sqlite_master.type = \
'table'\n    "
        .to_string();
    let tables = m.arg_list("tables");
    if !tables.is_empty() {
        let quoted: Vec<String> = tables.iter().map(|t| sql_quote(t)).collect();
        sql.push_str(&format!(
            " and sqlite_master.name in ({})",
            quoted.join(", ")
        ));
    }
    if !m.flag("aux") {
        sql.push_str(" and xinfo.key = 1");
    }
    register_fts4_bm25(&db)?;
    execute_query(&db, &sql, &[], &output_format(m), false, false)
}

/// `Database.quote` for a literal used in generated SQL.
fn sql_quote(value: &str) -> String {
    format!("'{}'", value.replace('\'', "''"))
}

pub fn search(m: &Matches) -> CliResult<()> {
    reject_load_extension(m)?;
    let dbtable = m.arg("dbtable").unwrap_or_default();
    let db = open_db(m.arg("path").unwrap_or_default())?;
    let table = db.table(dbtable);
    if !table.exists().map_err(click)? {
        return Err(CliError::exception(format!(
            "Table '{}' does not exist",
            dbtable
        )));
    }
    if table.detect_fts().map_err(click)?.is_none() {
        return Err(CliError::exception(format!(
            "Table '{}' is not configured for full-text search",
            dbtable
        )));
    }
    let columns: Vec<String> = m.values("column").iter().map(|s| s.to_string()).collect();
    if !columns.is_empty() {
        let table_columns = table.columns_dict().map_err(click)?;
        for c in &columns {
            if !table_columns.contains_key(c) {
                // The original's message is missing its closing quote.
                return Err(CliError::exception(format!(
                    "Table '{}' has no column '{}",
                    dbtable, c
                )));
            }
        }
    }
    let sql = table
        .search_sql(&columns, m.value("order"), m.int_value("limit"), None)
        .map_err(click)?;
    if m.flag("show_sql") {
        echo_lines(&[sql]);
        return Ok(());
    }
    let mut q = m.arg("q").unwrap_or_default().to_string();
    if m.flag("quote") {
        q = quote_fts(&q);
    }
    register_fts4_bm25(&db)?;
    let result = execute_query(
        &db,
        &sql,
        &[("query".to_string(), Value::Text(q))],
        &output_format(m),
        false,
        false,
    );
    match result {
        Err(CliError::Exception(message))
            if message.contains("malformed MATCH expression")
                || message.contains("unterminated string") =>
        {
            Err(CliError::exception(format!(
                "{}\n\nTry running this again with the --quote option",
                message
            )))
        }
        other => other,
    }
}

pub fn memory(m: &Matches) -> CliResult<()> {
    reject_load_extension(m)?;
    if !m.values("functions").is_empty() {
        return Err(CliError::exception(
            "--functions requires a Python interpreter, which this build does not embed",
        ));
    }
    let db = Database::memory().map_err(click)?;
    let mut paths: Vec<String> = m.arg_list("paths").iter().map(|s| s.to_string()).collect();
    let mut sql: Option<String> = m.arg("sql").map(str::to_string);
    let dump = m.flag("dump");
    let save = m.value("save");
    let schema = m.flag("schema");
    let analyze = m.flag("analyze");
    // With these options and no paths, the SQL argument is really a path.
    if (dump || save.is_some() || schema || analyze) && paths.is_empty() {
        if let Some(s) = sql.take() {
            paths.push(s);
        }
    }

    let mut stem_counts: IndexMap<String, usize> = IndexMap::new();
    for (i, path) in paths.iter().enumerate() {
        let mut path = path.clone();
        let mut format: Option<Format> = None;
        if let Some((head, suffix)) = path.rsplit_once(':') {
            if let Some(f) = Format::from_suffix(suffix) {
                format = Some(f);
                path = head.to_string();
            }
        }
        let (bytes, file_table) = if path == "-" || path == "stdin" {
            let mut buffer = Vec::new();
            std::io::stdin()
                .read_to_end(&mut buffer)
                .map_err(|e| CliError::exception(e.to_string()))?;
            (buffer, "stdin".to_string())
        } else {
            let stem = std::path::Path::new(&path)
                .file_stem()
                .map(|s| s.to_string_lossy().into_owned())
                .unwrap_or_else(|| path.clone());
            let table = match stem_counts.get(&stem) {
                Some(n) => format!("{}_{}", stem, n),
                None => stem.clone(),
            };
            let next = stem_counts.get(&stem).copied().unwrap_or(1) + 1;
            stem_counts.insert(stem, next);
            let bytes = std::fs::read(&path).map_err(|e| {
                CliError::exception(format!("{}: {}", path, io_message(&e)))
            })?;
            (bytes, table)
        };
        let (records, format_used) =
            rows_from_file(&bytes, format, m.value("encoding"), m.flag("flatten"))?;
        let mut tracker = input::TypeTracker::default();
        let detect_types =
            matches!(format_used, Format::Csv | Format::Tsv) && !m.flag("no_detect_types");
        if detect_types {
            for record in &records {
                tracker.evaluate(record);
            }
        }
        let options = InsertOptions {
            alter: true,
            ..Default::default()
        };
        db.table(&file_table)
            .insert_all(records, &options)
            .map_err(click)?;
        if detect_types {
            let options = TransformOptions {
                types: tracker.types(),
                ..Default::default()
            };
            db.table(&file_table).transform(&options).map_err(click)?;
        }
        // Convenience views t / t1 / t2.
        let mut view_names = vec![format!("t{}", i + 1)];
        if i == 0 {
            view_names.push("t".to_string());
        }
        for view_name in view_names {
            let exists = db.table(&view_name).exists().map_err(click)?
                || db.is_view(&view_name).map_err(click)?;
            if !exists {
                db.create_view(&view_name, &format!("select * from [{}]", file_table))
                    .map_err(click)?;
            }
        }
    }

    if analyze {
        return super::stats::analyze(&db, &[], &[], false, 10, false, false);
    }
    if dump {
        echo_lines(&db.iterdump().map_err(click)?);
        return Ok(());
    }
    if schema {
        echo_lines(&[db.schema().map_err(click)?]);
        return Ok(());
    }
    if let Some(target) = save {
        let db2 = open_db(target)?;
        for line in db.iterdump().map_err(click)? {
            db2.execute(&line).map_err(click)?;
        }
        return Ok(());
    }

    for attach in m.tuples("attach") {
        db.attach(&attach[0], &attach[1]).map_err(click)?;
    }
    register_fts4_bm25(&db)?;
    execute_query(
        &db,
        sql.as_deref().unwrap_or_default(),
        &params(m),
        &output_format(m),
        m.flag("raw"),
        m.flag("raw_lines"),
    )
}

fn io_message(e: &std::io::Error) -> String {
    match e.kind() {
        std::io::ErrorKind::NotFound => "No such file or directory".to_string(),
        std::io::ErrorKind::PermissionDenied => "Permission denied".to_string(),
        _ => e.to_string(),
    }
}

/// `sqlite_utils.utils.rows_from_file`.
pub fn rows_from_file(
    bytes: &[u8],
    format: Option<Format>,
    encoding: Option<&str>,
    flatten: bool,
) -> CliResult<(Vec<Record>, Format)> {
    // The format is detected from the first few bytes; a sniffed CSV dialect
    // is then used to read the whole file.
    let mut sniffed: Option<input::Dialect> = None;
    let format = match format {
        Some(f) => f,
        None => {
            let head: Vec<u8> = bytes.iter().copied().take(2048).collect();
            let trimmed = String::from_utf8_lossy(&head).trim().to_string();
            if trimmed.starts_with('[') || trimmed.starts_with('{') {
                Format::Json
            } else {
                let dialect = input::sniff::sniff(&trimmed)
                    .ok_or_else(|| CliError::exception("Could not determine delimiter"))?;
                sniffed = Some(dialect);
                if dialect.delimiter == '\t' {
                    Format::Tsv
                } else {
                    Format::Csv
                }
            }
        }
    };
    let records = match format {
        Format::Json | Format::Nl => {
            let text = input::decode(bytes, encoding).map_err(CliError::exception)?;
            let mut records: Vec<Record> = Vec::new();
            if format == Format::Nl {
                for line in text.lines() {
                    if line.trim().is_empty() {
                        continue;
                    }
                    let value = crate::json::loads(line)
                        .map_err(|e| CliError::exception(e.to_string()))?;
                    records.push(record_for(&value, flatten)?);
                }
            } else {
                let value = crate::json::loads(&text)
                    .map_err(|e| CliError::exception(e.to_string()))?;
                match value {
                    crate::json::Json::Array(items) => {
                        for item in &items {
                            records.push(record_for(item, flatten)?);
                        }
                    }
                    crate::json::Json::Object(_) => {
                        records.push(record_for(&value, flatten)?);
                    }
                    _ => {
                        return Err(CliError::exception("JSON must be a list or a dictionary"))
                    }
                }
            }
            records
        }
        Format::Csv | Format::Tsv => {
            let text = input::decode(bytes, encoding).map_err(CliError::exception)?;
            let dialect = match sniffed {
                Some(dialect) => dialect,
                None if format == Format::Tsv => input::Dialect::excel_tab(),
                None => input::Dialect::excel(),
            };
            let table = input::read_csv(&text, dialect);
            let mut records: Vec<Record> = Vec::new();
            if let Some((headers, body)) = table.split_first() {
                for row in body {
                    // `csv.DictReader` skips blank lines.
                    if row.is_empty() {
                        continue;
                    }
                    let mut record = Record::new();
                    for (index, header) in headers.iter().enumerate() {
                        // `csv.DictReader` fills missing values with None.
                        match row.get(index) {
                            Some(value) => {
                                record.insert(header.clone(), crate::db::insert::Cell::text(value))
                            }
                            None => record
                                .insert(header.clone(), crate::db::insert::Cell::null()),
                        };
                    }
                    if row.len() > headers.len() {
                        // `_extra_key_strategy` reports the row as a dict.
                        let rendered = headers
                            .iter()
                            .enumerate()
                            .map(|(i, h)| {
                                format!(
                                    "{}: {}",
                                    crate::output::py_repr_str(h),
                                    crate::output::py_repr_str(
                                        row.get(i).map(|s| s.as_str()).unwrap_or("")
                                    )
                                )
                            })
                            .collect::<Vec<_>>()
                            .join(", ");
                        return Err(CliError::exception(format!(
                            "Row {{{}}} contained these extra values: {}",
                            rendered,
                            crate::output::py_repr_str_list(&row[headers.len()..].to_vec())
                        )));
                    }
                    records.push(record);
                }
            }
            records
        }
    };
    Ok((records, format))
}

fn record_for(value: &crate::json::Json, flatten: bool) -> CliResult<Record> {
    match value {
        crate::json::Json::Object(map) => {
            let map = if flatten {
                input::flatten(map)
            } else {
                map.clone()
            };
            Ok(input::record_from_json(&map))
        }
        other => Err(CliError::exception(format!(
            "Rows must all be dictionaries, got: {}",
            crate::json::dumps(other)
        ))),
    }
}
