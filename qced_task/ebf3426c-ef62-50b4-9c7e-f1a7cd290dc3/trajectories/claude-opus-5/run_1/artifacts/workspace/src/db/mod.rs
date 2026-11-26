//! The SQLite layer: a port of the parts of `sqlite_utils.db` that the
//! command line interface uses.

pub mod bm25;
pub mod table;
pub mod value;

use std::collections::HashMap;

use indexmap::IndexMap;
use rusqlite::Connection;

use value::{ColType, Value};

/// Mirrors the distinction Python's `sqlite3` makes, which the CLI relies on
/// when it decides whether to turn an error into a nice message.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum ErrKind {
    Operational,
    Integrity,
    Other,
}

#[derive(Clone, Debug)]
pub struct DbError {
    pub message: String,
    pub kind: ErrKind,
    /// The statement and parameters that failed. The `insert` command appends
    /// these to its error message, like the original does by digging them out
    /// of the traceback.
    pub context: Option<(String, Option<Vec<Value>>)>,
}

impl DbError {
    pub fn new(message: impl Into<String>) -> DbError {
        DbError {
            message: message.into(),
            kind: ErrKind::Operational,
            context: None,
        }
    }

    pub fn with_context(mut self, sql: &str, params: Option<&[Value]>) -> DbError {
        if self.context.is_none() {
            self.context = Some((sql.to_string(), params.map(|p| p.to_vec())));
        }
        self
    }
}

impl std::fmt::Display for DbError {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        write!(f, "{}", self.message)
    }
}

impl From<rusqlite::Error> for DbError {
    fn from(err: rusqlite::Error) -> DbError {
        let kind = match &err {
            rusqlite::Error::SqliteFailure(e, _) => match e.code {
                rusqlite::ErrorCode::ConstraintViolation => ErrKind::Integrity,
                _ => ErrKind::Operational,
            },
            rusqlite::Error::SqlInputError { .. } => ErrKind::Operational,
            _ => ErrKind::Other,
        };
        let message = match &err {
            rusqlite::Error::SqliteFailure(_, Some(msg)) => msg.clone(),
            // rusqlite adds the statement and an offset; Python reports just
            // the SQLite message.
            rusqlite::Error::SqlInputError { msg, .. } => msg.clone(),
            other => other.to_string(),
        };
        DbError {
            message,
            kind,
            context: None,
        }
    }
}

pub type DbResult<T> = Result<T, DbError>;

pub struct Database {
    pub conn: Connection,
}

/// A column as described by `PRAGMA table_info`.
#[derive(Clone, Debug)]
pub struct Column {
    pub name: String,
    pub ty: String,
    pub notnull: bool,
    pub default_value: Option<String>,
    pub is_pk: i64,
}

#[derive(Clone, Debug, PartialEq)]
pub struct ForeignKey {
    pub table: String,
    pub column: String,
    pub other_table: String,
    pub other_column: String,
}

#[derive(Clone, Debug)]
pub struct Index {
    pub name: String,
    pub origin: String,
    pub columns: Vec<String>,
}

impl Database {
    pub fn open(path: &str) -> DbResult<Database> {
        let conn = Connection::open(path)?;
        let db = Database { conn };
        db.conn.execute_batch("PRAGMA recursive_triggers=on;")?;
        Ok(db)
    }

    pub fn memory() -> DbResult<Database> {
        let conn = Connection::open_in_memory()?;
        let db = Database { conn };
        db.conn.execute_batch("PRAGMA recursive_triggers=on;")?;
        Ok(db)
    }

    pub fn execute(&self, sql: &str) -> DbResult<()> {
        self.conn
            .execute_batch(sql)
            .map_err(|e| DbError::from(e).with_context(sql, None))?;
        Ok(())
    }

    pub fn execute_with(&self, sql: &str, params: &[Value]) -> DbResult<usize> {
        let run = || -> Result<usize, rusqlite::Error> {
            let mut stmt = self.conn.prepare(sql)?;
            stmt.execute(rusqlite::params_from_iter(params.iter()))
        };
        run().map_err(|e| DbError::from(e).with_context(sql, Some(params)))
    }

    /// Run a query and collect the column names and rows.
    pub fn query(&self, sql: &str, params: &[Value]) -> DbResult<(Vec<String>, Vec<Vec<Value>>)> {
        let mut stmt = self.conn.prepare(sql)?;
        let headers: Vec<String> = stmt.column_names().iter().map(|s| s.to_string()).collect();
        let count = headers.len();
        let mut rows_out: Vec<Vec<Value>> = Vec::new();
        let mut rows = stmt.query(rusqlite::params_from_iter(params.iter()))?;
        while let Some(row) = rows.next()? {
            let mut out = Vec::with_capacity(count);
            for i in 0..count {
                out.push(Value::from_ref(row.get_ref(i)?));
            }
            rows_out.push(out);
        }
        Ok((headers, rows_out))
    }

    /// Run a query with `:name` parameters.
    pub fn query_named(
        &self,
        sql: &str,
        params: &HashMap<String, Value>,
    ) -> DbResult<(Vec<String>, Vec<Vec<Value>>)> {
        let mut stmt = self.conn.prepare(sql)?;
        let headers: Vec<String> = stmt.column_names().iter().map(|s| s.to_string()).collect();
        let count = headers.len();
        bind_named(&mut stmt, params)?;
        let mut rows_out: Vec<Vec<Value>> = Vec::new();
        let mut rows = stmt.raw_query();
        while let Some(row) = rows.next()? {
            let mut out = Vec::with_capacity(count);
            for i in 0..count {
                out.push(Value::from_ref(row.get_ref(i)?));
            }
            rows_out.push(out);
        }
        Ok((headers, rows_out))
    }

    pub fn query_one(&self, sql: &str, params: &[Value]) -> DbResult<Option<Vec<Value>>> {
        let (_, rows) = self.query(sql, params)?;
        Ok(rows.into_iter().next())
    }

    pub fn scalar(&self, sql: &str, params: &[Value]) -> DbResult<Option<Value>> {
        Ok(self
            .query_one(sql, params)?
            .and_then(|row| row.into_iter().next()))
    }

    pub fn table_names(&self, fts4: bool, fts5: bool) -> DbResult<Vec<String>> {
        let mut wheres = vec!["type = 'table'".to_string()];
        if fts4 {
            wheres.push("sql like '%USING FTS4%'".to_string());
        }
        if fts5 {
            wheres.push("sql like '%USING FTS5%'".to_string());
        }
        let sql = format!(
            "select name from sqlite_master where {}",
            wheres.join(" AND ")
        );
        let (_, rows) = self.query(&sql, &[])?;
        Ok(rows
            .into_iter()
            .filter_map(|r| r.into_iter().next())
            .filter_map(|v| v.as_str().map(|s| s.to_string()))
            .collect())
    }

    pub fn view_names(&self) -> DbResult<Vec<String>> {
        let (_, rows) = self.query("select name from sqlite_master where type = 'view'", &[])?;
        Ok(rows
            .into_iter()
            .filter_map(|r| r.into_iter().next())
            .filter_map(|v| v.as_str().map(|s| s.to_string()))
            .collect())
    }

    pub fn schema(&self) -> DbResult<String> {
        let (_, rows) = self.query("select sql from sqlite_master where sql is not null", &[])?;
        let mut sqls: Vec<String> = Vec::new();
        for row in rows {
            if let Some(Value::Text(mut sql)) = row.into_iter().next() {
                if !sql.trim_end().ends_with(';') {
                    sql.push(';');
                }
                sqls.push(sql);
            }
        }
        Ok(sqls.join("\n"))
    }

    /// `db.quote(value)` - uses SQLite itself to escape the string.
    pub fn quote(&self, value: &str) -> DbResult<String> {
        let result = self.scalar("SELECT quote(?)", &[Value::Text(value.to_string())])?;
        Ok(match result {
            Some(Value::Text(s)) => s,
            _ => String::new(),
        })
    }

    pub fn quote_default_value(&self, value: &str) -> DbResult<String> {
        let starts_quoted = (value.starts_with('\'') && value.ends_with('\''))
            || (value.starts_with('"') && value.ends_with('"'));
        if starts_quoted && value.len() >= 2 {
            return Ok(value.to_string());
        }
        let upper = value.to_uppercase();
        if upper == "CURRENT_TIME" || upper == "CURRENT_DATE" || upper == "CURRENT_TIMESTAMP" {
            return Ok(value.to_string());
        }
        if value.ends_with(')') {
            return Ok(format!("({})", value));
        }
        self.quote(value)
    }

    /// `db.quote_fts(query)`
    pub fn quote_fts(&self, query: &str) -> String {
        let mut query = query.to_string();
        if query.matches('"').count() % 2 == 1 {
            query.push('"');
        }
        let bits = split_fts(&query);
        bits.iter()
            .filter(|b| !b.is_empty() && *b != "\"\"")
            .map(|bit| {
                if bit.starts_with('"') {
                    bit.clone()
                } else {
                    format!("\"{}\"", bit)
                }
            })
            .collect::<Vec<_>>()
            .join(" ")
    }

    pub fn columns(&self, table: &str) -> DbResult<Vec<Column>> {
        let (_, rows) = self.query(&format!("PRAGMA table_info([{}])", table), &[])?;
        Ok(rows
            .into_iter()
            .map(|row| Column {
                name: row[1].as_str().unwrap_or("").to_string(),
                ty: row[2].as_str().unwrap_or("").to_string(),
                notnull: row[3].as_i64().unwrap_or(0) != 0,
                default_value: match &row[4] {
                    Value::Null => None,
                    Value::Text(s) => Some(s.clone()),
                    Value::Int(i) => Some(i.to_string()),
                    Value::Real(f) => Some(crate::output::json::py_float_repr(*f)),
                    Value::Blob(_) | Value::BigInt(_) => None,
                },
                is_pk: row[5].as_i64().unwrap_or(0),
            })
            .collect())
    }

    pub fn columns_dict(&self, table: &str) -> DbResult<IndexMap<String, ColType>> {
        Ok(self
            .columns(table)?
            .into_iter()
            .map(|c| (c.name.clone(), value::column_affinity(&c.ty)))
            .collect())
    }

    pub fn foreign_keys(&self, table: &str) -> DbResult<Vec<ForeignKey>> {
        let (_, rows) = self.query(&format!("PRAGMA foreign_key_list([{}])", table), &[])?;
        Ok(rows
            .into_iter()
            .map(|row| ForeignKey {
                table: table.to_string(),
                column: row[3].as_str().unwrap_or("").to_string(),
                other_table: row[2].as_str().unwrap_or("").to_string(),
                other_column: row[4].as_str().unwrap_or("").to_string(),
            })
            .collect())
    }

    pub fn indexes(&self, table: &str) -> DbResult<Vec<Index>> {
        let (headers, rows) = self.query(&format!("PRAGMA index_list(\"{}\")", table), &[])?;
        let idx = |name: &str| headers.iter().position(|h| h == name);
        let mut out = Vec::new();
        for row in rows {
            let name = row[idx("name").unwrap()].as_str().unwrap_or("").to_string();
            let quoted = if name.starts_with('"') {
                name.clone()
            } else {
                format!("\"{}\"", name)
            };
            let (_, cols) = self.query(&format!("PRAGMA index_info({})", quoted), &[])?;
            let columns: Vec<String> = cols
                .into_iter()
                .map(|c| c[2].as_str().unwrap_or("").to_string())
                .collect();
            out.push(Index {
                name,
                // This column is missing on older versions of SQLite.
                origin: idx("origin")
                    .map(|i| row[i].as_str().unwrap_or("c").to_string())
                    .unwrap_or_else(|| "c".to_string()),
                columns,
            });
        }
        Ok(out)
    }

    pub fn journal_mode(&self) -> DbResult<String> {
        Ok(self
            .scalar("PRAGMA journal_mode;", &[])?
            .and_then(|v| v.as_str().map(|s| s.to_string()))
            .unwrap_or_default())
    }

    pub fn enable_wal(&self) -> DbResult<()> {
        if self.journal_mode()? != "wal" {
            self.execute("PRAGMA journal_mode=wal;")?;
        }
        Ok(())
    }

    pub fn disable_wal(&self) -> DbResult<()> {
        if self.journal_mode()? != "delete" {
            self.execute("PRAGMA journal_mode=delete;")?;
        }
        Ok(())
    }

    pub fn vacuum(&self) -> DbResult<()> {
        self.execute("VACUUM;")
    }

    pub fn analyze(&self, name: Option<&str>) -> DbResult<()> {
        let sql = match name {
            Some(name) => format!("ANALYZE [{}]", name),
            None => "ANALYZE".to_string(),
        };
        self.execute(&sql)
    }

    pub fn table_exists(&self, name: &str) -> DbResult<bool> {
        Ok(self.table_names(false, false)?.iter().any(|t| t == name))
    }

    pub fn view_exists(&self, name: &str) -> DbResult<bool> {
        Ok(self.view_names()?.iter().any(|t| t == name))
    }

    /// The schema of a single table or view.
    pub fn object_schema(&self, name: &str) -> DbResult<Option<String>> {
        let row = self.query_one(
            "select sql from sqlite_master where name = ?",
            &[Value::Text(name.to_string())],
        )?;
        Ok(row.and_then(|r| r.into_iter().next()).and_then(|v| match v {
            Value::Text(s) => Some(s),
            _ => None,
        }))
    }

    pub fn create_view(&self, name: &str, sql: &str) -> DbResult<()> {
        self.execute(&format!("CREATE VIEW {} AS {}", name, sql))
    }

    pub fn rename_table(&self, name: &str, new_name: &str) -> DbResult<()> {
        self.execute(&format!("ALTER TABLE [{}] RENAME TO [{}]", name, new_name))
    }

    /// Port of Python's `sqlite3.Connection.iterdump`.
    pub fn iterdump(&self) -> DbResult<Vec<String>> {
        let mut out: Vec<String> = Vec::new();
        out.push("BEGIN TRANSACTION;".to_string());
        let mut writeable_schema = false;
        let mut sqlite_sequence: Vec<String> = Vec::new();
        let (_, rows) = self.query(
            "SELECT \"name\", \"type\", \"sql\" FROM \"sqlite_master\" \
             WHERE \"sql\" NOT NULL AND \"type\" == 'table' ORDER BY \"name\"",
            &[],
        )?;
        for row in rows {
            let table_name = row[0].as_str().unwrap_or("").to_string();
            let sql = row[2].as_str().unwrap_or("").to_string();
            if table_name == "sqlite_sequence" {
                let (_, seq_rows) = self.query("SELECT * FROM \"sqlite_sequence\";", &[])?;
                sqlite_sequence = vec!["DELETE FROM \"sqlite_sequence\"".to_string()];
                for seq in seq_rows {
                    sqlite_sequence.push(format!(
                        "INSERT INTO \"sqlite_sequence\" VALUES('{}',{})",
                        seq[0].as_str().unwrap_or(""),
                        match &seq[1] {
                            Value::Int(i) => i.to_string(),
                            Value::Text(s) => s.clone(),
                            Value::Real(f) => crate::output::json::py_float_repr(*f),
                            _ => "NULL".to_string(),
                        }
                    ));
                }
                continue;
            } else if table_name == "sqlite_stat1" {
                out.push("ANALYZE \"sqlite_master\";".to_string());
            } else if table_name.starts_with("sqlite_") {
                continue;
            } else if sql.starts_with("CREATE VIRTUAL TABLE") {
                if !writeable_schema {
                    writeable_schema = true;
                    out.push("PRAGMA writable_schema=ON;".to_string());
                }
                out.push(format!(
                    "INSERT INTO sqlite_master(type,name,tbl_name,rootpage,sql)VALUES('table','{0}','{0}',0,'{1}');",
                    table_name.replace('\'', "''"),
                    sql.replace('\'', "''")
                ));
            } else {
                out.push(format!("{};", sql));
            }

            let ident = table_name.replace('"', "\"\"");
            let (_, info) = self.query(&format!("PRAGMA table_info(\"{}\")", ident), &[])?;
            let column_names: Vec<String> = info
                .iter()
                .map(|r| r[1].as_str().unwrap_or("").to_string())
                .collect();
            let selects = column_names
                .iter()
                .map(|col| format!("'||quote(\"{}\")||'", col.replace('"', "\"\"")))
                .collect::<Vec<_>>()
                .join(",");
            let query = format!(
                "SELECT 'INSERT INTO \"{0}\" VALUES({1})' FROM \"{0}\";",
                ident, selects
            );
            let (_, data) = self.query(&query, &[])?;
            for row in data {
                out.push(format!("{};", row[0].as_str().unwrap_or("")));
            }
        }

        let (_, rows) = self.query(
            "SELECT \"name\", \"type\", \"sql\" FROM \"sqlite_master\" \
             WHERE \"sql\" NOT NULL AND \"type\" IN ('index', 'trigger', 'view')",
            &[],
        )?;
        for row in rows {
            out.push(format!("{};", row[2].as_str().unwrap_or("")));
        }
        if writeable_schema {
            out.push("PRAGMA writable_schema=OFF;".to_string());
        }
        out.extend(sqlite_sequence.into_iter().map(|s| format!("{};", s)));
        out.push("COMMIT;".to_string());
        Ok(out)
    }
}

/// Bind `:name` parameters, ignoring any that the statement does not use.
pub fn bind_named(
    stmt: &mut rusqlite::Statement<'_>,
    params: &HashMap<String, Value>,
) -> DbResult<()> {
    let count = stmt.parameter_count();
    for i in 1..=count {
        let name = stmt.parameter_name(i).map(|n| n.to_string());
        match name {
            Some(name) => {
                let key = name
                    .trim_start_matches([':', '@', '$'])
                    .to_string();
                match params.get(&key) {
                    Some(value) => stmt.raw_bind_parameter(i, value)?,
                    None => {
                        return Err(DbError::new(format!(
                            "You did not supply a value for binding parameter {}.",
                            name
                        )))
                    }
                }
            }
            None => stmt.raw_bind_parameter(i, Value::Null)?,
        }
    }
    Ok(())
}

/// `re.split(r'\s+|(".*?")', query)` - keeps the quoted groups.
fn split_fts(query: &str) -> Vec<String> {
    let chars: Vec<char> = query.chars().collect();
    let mut out: Vec<String> = Vec::new();
    let mut current = String::new();
    let mut i = 0;
    while i < chars.len() {
        if chars[i].is_whitespace() {
            out.push(std::mem::take(&mut current));
            while i < chars.len() && chars[i].is_whitespace() {
                i += 1;
            }
            continue;
        }
        if chars[i] == '"' {
            if let Some(end) = chars[i + 1..].iter().position(|c| *c == '"') {
                let end = i + 1 + end;
                out.push(std::mem::take(&mut current));
                out.push(chars[i..=end].iter().collect());
                i = end + 1;
                continue;
            }
        }
        current.push(chars[i]);
        i += 1;
    }
    out.push(current);
    out
}
