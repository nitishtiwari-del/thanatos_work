//! SQLite access layer, a port of the parts of `sqlite_utils.db` the command
//! line tool uses.

pub mod create;
pub mod dump;
pub mod fts;
pub mod insert;
pub mod transform;

use indexmap::IndexMap;
use rusqlite::types::ValueRef;
use rusqlite::Connection;
use std::fmt;
use std::path::Path;

/// The maximum number of bound variables in one statement, as assumed by the
/// original (`SQLITE_MAX_VARS`).
pub const SQLITE_MAX_VARS: usize = 999;

pub const COUNTS_TABLE: &str = "_counts";

/// A value read from or written to SQLite.
#[derive(Clone, Debug, PartialEq)]
pub enum Value {
    Null,
    Int(i64),
    Real(f64),
    Text(String),
    Blob(Vec<u8>),
}

impl Value {
    pub fn as_i64(&self) -> Option<i64> {
        match self {
            Value::Int(i) => Some(*i),
            _ => None,
        }
    }

    pub fn as_text(&self) -> Option<&str> {
        match self {
            Value::Text(s) => Some(s),
            _ => None,
        }
    }
}

impl rusqlite::ToSql for Value {
    fn to_sql(&self) -> rusqlite::Result<rusqlite::types::ToSqlOutput<'_>> {
        use rusqlite::types::{ToSqlOutput, ValueRef as VR};
        Ok(match self {
            Value::Null => ToSqlOutput::Borrowed(VR::Null),
            Value::Int(i) => ToSqlOutput::Borrowed(VR::Integer(*i)),
            Value::Real(f) => ToSqlOutput::Borrowed(VR::Real(*f)),
            Value::Text(s) => ToSqlOutput::Borrowed(VR::Text(s.as_bytes())),
            Value::Blob(b) => ToSqlOutput::Borrowed(VR::Blob(b)),
        })
    }
}

fn value_from_ref(v: ValueRef<'_>) -> Value {
    match v {
        ValueRef::Null => Value::Null,
        ValueRef::Integer(i) => Value::Int(i),
        ValueRef::Real(f) => Value::Real(f),
        ValueRef::Text(t) => Value::Text(String::from_utf8_lossy(t).into_owned()),
        ValueRef::Blob(b) => Value::Blob(b.to_vec()),
    }
}

/// An error carrying the message SQLite (or the original tool) would report.
#[derive(Debug)]
pub struct Error {
    pub message: String,
    /// The statement being executed, if any. The original finds these in the
    /// traceback and appends them to insert failures.
    pub sql: Option<String>,
    pub params: Option<Vec<Value>>,
}

impl fmt::Display for Error {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        f.write_str(&self.message)
    }
}

impl Error {
    pub fn new(message: impl Into<String>) -> Self {
        Error {
            message: message.into(),
            sql: None,
            params: None,
        }
    }

    /// Record the statement this error came from.
    fn with_statement(mut self, sql: &str, params: Option<Vec<Value>>) -> Self {
        if self.sql.is_none() {
            self.sql = Some(sql.to_string());
            self.params = Some(params.unwrap_or_default());
        }
        self
    }
}

impl From<rusqlite::Error> for Error {
    fn from(e: rusqlite::Error) -> Self {
        // Python's sqlite3 exposes SQLite's own error message; rusqlite keeps
        // it in the second field of `SqliteFailure`.
        let message = match &e {
            rusqlite::Error::SqliteFailure(_, Some(msg)) => msg.clone(),
            // rusqlite adds the statement and an offset; Python reports only
            // SQLite's message.
            rusqlite::Error::SqlInputError { msg, .. } => msg.clone(),
            other => other.to_string(),
        };
        Error::new(message)
    }
}

pub type Result<T> = std::result::Result<T, Error>;

/// A column as reported by `PRAGMA table_info`.
#[derive(Clone, Debug)]
pub struct Column {
    pub name: String,
    pub ctype: String,
    pub notnull: bool,
    pub default_value: Option<String>,
    pub is_pk: i64,
}

#[derive(Clone, Debug)]
pub struct ForeignKey {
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

/// Rows returned by a query, with their column names.
pub struct Rows {
    pub headers: Vec<String>,
    pub rows: Vec<Vec<Value>>,
}

/// A wrapper around a SQLite connection.
pub struct Database {
    pub conn: Connection,
}

impl Database {
    pub fn open(path: &str) -> Result<Database> {
        let conn = Connection::open(Path::new(path))?;
        let db = Database { conn };
        db.execute("PRAGMA recursive_triggers=on;")?;
        Ok(db)
    }

    pub fn memory() -> Result<Database> {
        let conn = Connection::open_in_memory()?;
        let db = Database { conn };
        db.execute("PRAGMA recursive_triggers=on;")?;
        Ok(db)
    }

    /// Execute one or more statements with no parameters.
    pub fn execute(&self, sql: &str) -> Result<()> {
        self.conn
            .execute_batch(sql)
            .map_err(|e| Error::from(e).with_statement(sql, None))?;
        Ok(())
    }

    /// Execute a single statement, returning the number of changed rows.
    pub fn execute_one(&self, sql: &str, params: &[Value]) -> Result<usize> {
        let run = || -> std::result::Result<usize, rusqlite::Error> {
            let mut stmt = self.conn.prepare(sql)?;
            let refs: Vec<&dyn rusqlite::ToSql> =
                params.iter().map(|v| v as &dyn rusqlite::ToSql).collect();
            stmt.execute(refs.as_slice())
        };
        run().map_err(|e| Error::from(e).with_statement(sql, Some(params.to_vec())))
    }

    /// Run a query, returning all rows and the column names.
    pub fn query(&self, sql: &str, params: &[Value]) -> Result<Rows> {
        let mut stmt = self.conn.prepare(sql)?;
        let headers: Vec<String> = stmt
            .column_names()
            .into_iter()
            .map(|s| s.to_string())
            .collect();
        let refs: Vec<&dyn rusqlite::ToSql> =
            params.iter().map(|v| v as &dyn rusqlite::ToSql).collect();
        let column_count = headers.len();
        let mut out: Vec<Vec<Value>> = Vec::new();
        let mut cursor = stmt.query(refs.as_slice())?;
        while let Some(row) = cursor.next()? {
            let mut values = Vec::with_capacity(column_count);
            for i in 0..column_count {
                values.push(value_from_ref(row.get_ref(i)?));
            }
            out.push(values);
        }
        Ok(Rows { headers, rows: out })
    }

    fn bind_named(
        stmt: &mut rusqlite::Statement<'_>,
        params: &[(String, Value)],
    ) -> Result<()> {
        let count = stmt.parameter_count();
        for i in 1..=count {
            let name = stmt
                .parameter_name(i)
                .map(|n| n.trim_start_matches([':', '@', '$']).to_string());
            let value = match &name {
                Some(n) => params
                    .iter()
                    .find(|(k, _)| k == n)
                    .map(|(_, v)| v.clone())
                    .ok_or_else(|| {
                        Error::new(format!(
                            "You did not supply a value for binding parameter :{}.",
                            n
                        ))
                    })?,
                None => Value::Null,
            };
            stmt.raw_bind_parameter(i, value)?;
        }
        Ok(())
    }

    /// Run a query whose parameters are bound by name.
    pub fn query_named(&self, sql: &str, params: &[(String, Value)]) -> Result<Rows> {
        let mut stmt = self.conn.prepare(sql)?;
        let headers: Vec<String> = stmt
            .column_names()
            .into_iter()
            .map(|s| s.to_string())
            .collect();
        Self::bind_named(&mut stmt, params)?;
        let column_count = headers.len();
        let mut rows: Vec<Vec<Value>> = Vec::new();
        let mut cursor = stmt.raw_query();
        while let Some(row) = cursor.next()? {
            let mut values = Vec::with_capacity(column_count);
            for i in 0..column_count {
                values.push(value_from_ref(row.get_ref(i)?));
            }
            rows.push(values);
        }
        Ok(Rows { headers, rows })
    }

    /// Execute a statement with named parameters, returning rows changed.
    pub fn execute_named(&self, sql: &str, params: &[(String, Value)]) -> Result<usize> {
        let mut stmt = self.conn.prepare(sql)?;
        Self::bind_named(&mut stmt, params)?;
        Ok(stmt.raw_execute()?)
    }

    pub fn scalar(&self, sql: &str, params: &[Value]) -> Result<Value> {
        let rows = self.query(sql, params)?;
        Ok(rows
            .rows
            .into_iter()
            .next()
            .and_then(|r| r.into_iter().next())
            .unwrap_or(Value::Null))
    }

    pub fn attach(&self, alias: &str, filepath: &str) -> Result<()> {
        let resolved = std::fs::canonicalize(filepath)
            .map(|p| p.to_string_lossy().into_owned())
            .unwrap_or_else(|_| absolute_path(filepath));
        self.execute(&format!("ATTACH DATABASE '{}' AS [{}];", resolved, alias))
    }

    /// `SELECT quote(?)`: let SQLite escape the value.
    pub fn quote(&self, value: &str) -> Result<String> {
        let v = self.scalar("SELECT quote(?)", &[Value::Text(value.to_string())])?;
        Ok(v.as_text().unwrap_or("").to_string())
    }

    pub fn quote_default_value(&self, value: &str) -> Result<String> {
        let wrapped = |c: char| value.starts_with(c) && value.ends_with(c);
        if wrapped('\'') || wrapped('"') {
            return Ok(value.to_string());
        }
        if matches!(
            value.to_uppercase().as_str(),
            "CURRENT_TIME" | "CURRENT_DATE" | "CURRENT_TIMESTAMP"
        ) {
            return Ok(value.to_string());
        }
        if value.ends_with(')') {
            return Ok(format!("({})", value));
        }
        self.quote(value)
    }

    pub fn table_names(&self, fts4: bool, fts5: bool) -> Result<Vec<String>> {
        let mut where_parts = vec!["type = 'table'".to_string()];
        if fts4 {
            where_parts.push("sql like '%USING FTS4%'".to_string());
        }
        if fts5 {
            where_parts.push("sql like '%USING FTS5%'".to_string());
        }
        let sql = format!(
            "select name from sqlite_master where {}",
            where_parts.join(" AND ")
        );
        Ok(self
            .query(&sql, &[])?
            .rows
            .iter()
            .filter_map(|r| r[0].as_text().map(str::to_string))
            .collect())
    }

    pub fn view_names(&self) -> Result<Vec<String>> {
        Ok(self
            .query("select name from sqlite_master where type = 'view'", &[])?
            .rows
            .iter()
            .filter_map(|r| r[0].as_text().map(str::to_string))
            .collect())
    }

    pub fn schema(&self) -> Result<String> {
        let rows = self.query("select sql from sqlite_master where sql is not null", &[])?;
        let mut sqls: Vec<String> = Vec::new();
        for row in &rows.rows {
            let mut sql = row[0].as_text().unwrap_or("").to_string();
            if !sql.trim_end().ends_with(';') {
                sql.push(';');
            }
            sqls.push(sql);
        }
        Ok(sqls.join("\n"))
    }

    pub fn journal_mode(&self) -> Result<String> {
        Ok(self
            .scalar("PRAGMA journal_mode;", &[])?
            .as_text()
            .unwrap_or("")
            .to_string())
    }

    pub fn enable_wal(&self) -> Result<()> {
        if self.journal_mode()? != "wal" {
            self.execute("PRAGMA journal_mode=wal;")?;
        }
        Ok(())
    }

    pub fn disable_wal(&self) -> Result<()> {
        if self.journal_mode()? != "delete" {
            self.execute("PRAGMA journal_mode=delete;")?;
        }
        Ok(())
    }

    pub fn vacuum(&self) -> Result<()> {
        self.execute("VACUUM;")
    }

    pub fn analyze(&self, name: Option<&str>) -> Result<()> {
        match name {
            Some(n) => self.execute(&format!("ANALYZE [{}]", n)),
            None => self.execute("ANALYZE"),
        }
    }

    pub fn rename_table(&self, name: &str, new_name: &str) -> Result<()> {
        self.execute(&format!("ALTER TABLE [{}] RENAME TO [{}]", name, new_name))
    }

    pub fn create_view(&self, name: &str, sql: &str) -> Result<()> {
        self.execute(&format!("CREATE VIEW {} AS {}", name, sql))
    }

    pub fn table(&self, name: &str) -> Table<'_> {
        Table {
            db: self,
            name: name.to_string(),
        }
    }

    pub fn is_view(&self, name: &str) -> Result<bool> {
        Ok(self.view_names()?.iter().any(|v| v == name))
    }

    /// `db.index_foreign_keys()`.
    pub fn index_foreign_keys(&self) -> Result<()> {
        for table_name in self.table_names(false, false)? {
            let table = self.table(&table_name);
            let existing: Vec<String> = table
                .indexes()?
                .into_iter()
                .filter(|i| i.columns.len() == 1)
                .map(|i| i.columns[0].clone())
                .collect();
            for fk in table.foreign_keys()? {
                if !existing.contains(&fk.column) {
                    table.create_index(
                        &[(fk.column.clone(), false)],
                        None,
                        false,
                        false,
                        true,
                        false,
                    )?;
                }
            }
        }
        Ok(())
    }

    /// `db.add_foreign_keys()`.
    pub fn add_foreign_keys(
        &self,
        foreign_keys: &[(String, String, String, String)],
    ) -> Result<()> {
        let mut to_create: Vec<(String, String, String, String)> = Vec::new();
        for (table, column, other_table, other_column) in foreign_keys {
            if !self.table(table).exists()? {
                return Err(Error::new(format!("No such table: {}", table)));
            }
            if self.is_view(table)? {
                return Err(Error::new(format!(
                    "Must be a table, not a view: {}",
                    table
                )));
            }
            let table_obj = self.table(table);
            if !table_obj.columns_dict()?.contains_key(column) {
                return Err(Error::new(format!("No such column: {} in {}", column, table)));
            }
            if !self.table(other_table).exists()? && !self.is_view(other_table)? {
                return Err(Error::new(format!("No such other_table: {}", other_table)));
            }
            if other_column != "rowid"
                && !self
                    .table(other_table)
                    .columns_dict()?
                    .contains_key(other_column)
            {
                return Err(Error::new(format!(
                    "No such other_column: {} in {}",
                    other_column, other_table
                )));
            }
            let exists = table_obj.foreign_keys()?.iter().any(|fk| {
                &fk.column == column
                    && &fk.other_table == other_table
                    && &fk.other_column == other_column
            });
            if !exists {
                to_create.push((
                    table.clone(),
                    column.clone(),
                    other_table.clone(),
                    other_column.clone(),
                ));
            }
        }
        let mut by_table: IndexMap<String, Vec<(String, String, String)>> = IndexMap::new();
        for (table, column, other_table, other_column) in to_create {
            by_table
                .entry(table)
                .or_default()
                .push((column, other_table, other_column));
        }
        for (table, add) in by_table {
            let options = transform::TransformOptions {
                add_foreign_keys: Some(add),
                ..Default::default()
            };
            self.table(&table).transform(&options)?;
        }
        self.vacuum()
    }

    /// `db.enable_counts()`.
    pub fn enable_counts(&self) -> Result<()> {
        self.ensure_counts_table()?;
        for name in self.table_names(false, false)? {
            let table = self.table(&name);
            if table.virtual_table_using()?.is_none() && name != COUNTS_TABLE {
                table.enable_counts()?;
            }
        }
        Ok(())
    }

    pub fn ensure_counts_table(&self) -> Result<()> {
        self.execute(&counts_table_create_sql())
    }

    /// `db.reset_counts()`.
    pub fn reset_counts(&self) -> Result<()> {
        let mut rows: Vec<(String, i64)> = Vec::new();
        for name in self.table_names(false, false)? {
            let table = self.table(&name);
            if table.has_counts_triggers()? {
                rows.push((name.clone(), table.count()?));
            }
        }
        self.ensure_counts_table()?;
        self.execute(&format!("delete from [{}]", COUNTS_TABLE))?;
        for (name, count) in rows {
            self.execute_one(
                &format!(
                    "INSERT INTO [{}] ([count], [table]) VALUES (?, ?)",
                    COUNTS_TABLE
                ),
                &[Value::Int(count), Value::Text(name)],
            )?;
        }
        Ok(())
    }
}

pub fn counts_table_create_sql() -> String {
    format!(
        "CREATE TABLE IF NOT EXISTS [{}](\n   [table] TEXT PRIMARY KEY,\n   count INTEGER DEFAULT 0\n);",
        COUNTS_TABLE
    )
}

fn absolute_path(path: &str) -> String {
    let p = Path::new(path);
    if p.is_absolute() {
        p.to_string_lossy().into_owned()
    } else {
        std::env::current_dir()
            .map(|d| d.join(p).to_string_lossy().into_owned())
            .unwrap_or_else(|_| path.to_string())
    }
}

/// A table (or view) in a database.
pub struct Table<'a> {
    pub db: &'a Database,
    pub name: String,
}

impl<'a> Table<'a> {
    pub fn exists(&self) -> Result<bool> {
        Ok(self.db.table_names(false, false)?.contains(&self.name))
    }

    pub fn columns(&self) -> Result<Vec<Column>> {
        let rows = self
            .db
            .query(&format!("PRAGMA table_info([{}])", self.name), &[])?;
        Ok(rows
            .rows
            .iter()
            .map(|r| Column {
                name: r[1].as_text().unwrap_or("").to_string(),
                ctype: r[2].as_text().unwrap_or("").to_string(),
                notnull: r[3].as_i64().unwrap_or(0) != 0,
                default_value: match &r[4] {
                    Value::Null => None,
                    Value::Text(s) => Some(s.clone()),
                    Value::Int(i) => Some(i.to_string()),
                    Value::Real(f) => Some(crate::pyfloat::repr_float(*f)),
                    Value::Blob(_) => Some(String::new()),
                },
                is_pk: r[5].as_i64().unwrap_or(0),
            })
            .collect())
    }

    /// `{column_name: affinity}` using the original's affinity rules.
    pub fn columns_dict(&self) -> Result<IndexMap<String, String>> {
        let mut out = IndexMap::new();
        for c in self.columns()? {
            out.insert(c.name.clone(), column_affinity(&c.ctype).to_string());
        }
        Ok(out)
    }

    pub fn pks(&self) -> Result<Vec<String>> {
        let mut pk_columns: Vec<(i64, String)> = self
            .columns()?
            .into_iter()
            .filter(|c| c.is_pk > 0)
            .map(|c| (c.is_pk, c.name))
            .collect();
        pk_columns.sort_by_key(|(i, _)| *i);
        let names: Vec<String> = pk_columns.into_iter().map(|(_, n)| n).collect();
        if names.is_empty() {
            Ok(vec!["rowid".to_string()])
        } else {
            Ok(names)
        }
    }

    pub fn schema(&self) -> Result<String> {
        match self.db.scalar(
            "select sql from sqlite_master where name = ?",
            &[Value::Text(self.name.clone())],
        )? {
            Value::Text(s) => Ok(s),
            _ => Err(Error::new(format!("No such table: {}", self.name))),
        }
    }

    pub fn count(&self) -> Result<i64> {
        Ok(self
            .db
            .scalar(&format!("select count(*) from [{}]", self.name), &[])?
            .as_i64()
            .unwrap_or(0))
    }

    pub fn foreign_keys(&self) -> Result<Vec<ForeignKey>> {
        let rows = self
            .db
            .query(&format!("PRAGMA foreign_key_list([{}])", self.name), &[])?;
        Ok(rows
            .rows
            .iter()
            .map(|r| ForeignKey {
                column: r[3].as_text().unwrap_or("").to_string(),
                other_table: r[2].as_text().unwrap_or("").to_string(),
                other_column: r[4].as_text().unwrap_or("").to_string(),
            })
            .collect())
    }

    pub fn indexes(&self) -> Result<Vec<Index>> {
        let rows = self
            .db
            .query(&format!("PRAGMA index_list(\"{}\")", self.name), &[])?;
        let name_idx = rows.headers.iter().position(|h| h == "name").unwrap_or(1);
        let origin_idx = rows.headers.iter().position(|h| h == "origin");
        let mut out = Vec::new();
        for r in &rows.rows {
            let index_name = r[name_idx].as_text().unwrap_or("").to_string();
            let quoted = if index_name.starts_with('"') {
                index_name.clone()
            } else {
                format!("\"{}\"", index_name)
            };
            let columns: Vec<String> = self
                .db
                .query(&format!("PRAGMA index_info({})", quoted), &[])?
                .rows
                .iter()
                .filter_map(|c| c[2].as_text().map(str::to_string))
                .collect();
            let origin = origin_idx
                .and_then(|i| r[i].as_text())
                .unwrap_or("c")
                .to_string();
            out.push(Index {
                name: index_name,
                origin,
                columns,
            });
        }
        Ok(out)
    }

    pub fn triggers(&self) -> Result<Vec<(String, String)>> {
        let rows = self.db.query(
            "select name, sql from sqlite_master where type = 'trigger' and tbl_name = ?",
            &[Value::Text(self.name.clone())],
        )?;
        Ok(rows
            .rows
            .iter()
            .map(|r| {
                (
                    r[0].as_text().unwrap_or("").to_string(),
                    r[1].as_text().unwrap_or("").to_string(),
                )
            })
            .collect())
    }

    pub fn virtual_table_using(&self) -> Result<Option<String>> {
        match self.schema() {
            Ok(s) => Ok(parse_virtual_table_using(&s)),
            Err(_) => Ok(None),
        }
    }

    /// Is this a `STRICT` table?
    pub fn is_strict(&self) -> Result<bool> {
        let schema = self.schema()?;
        let suffix = schema
            .rsplit(')')
            .next()
            .unwrap_or("")
            .trim()
            .to_uppercase();
        Ok(suffix.split(',').any(|bit| bit.trim() == "STRICT"))
    }

    pub fn default_values(&self) -> Result<IndexMap<String, String>> {
        let mut out = IndexMap::new();
        for c in self.columns()? {
            if let Some(d) = c.default_value {
                out.insert(c.name.clone(), decode_default_value(&d));
            }
        }
        Ok(out)
    }

    pub fn drop(&self, ignore: bool) -> Result<()> {
        match self.db.execute(&format!("DROP TABLE [{}]", self.name)) {
            Ok(()) => Ok(()),
            Err(e) if ignore => {
                let _ = e;
                Ok(())
            }
            Err(e) => Err(e),
        }
    }

    pub fn drop_view(&self, ignore: bool) -> Result<()> {
        match self.db.execute(&format!("DROP VIEW [{}]", self.name)) {
            Ok(()) => Ok(()),
            Err(e) if ignore => {
                let _ = e;
                Ok(())
            }
            Err(e) => Err(e),
        }
    }

    pub fn duplicate(&self, new_name: &str) -> Result<()> {
        if !self.exists()? {
            return Err(Error::new(format!("Table {} does not exist", self.name)));
        }
        self.db.execute(&format!(
            "CREATE TABLE [{}] AS SELECT * FROM [{}];",
            new_name, self.name
        ))
    }

    pub fn analyze(&self) -> Result<()> {
        self.db.analyze(Some(&self.name))
    }

    /// `table.create_index()`.
    pub fn create_index(
        &self,
        columns: &[(String, bool)],
        index_name: Option<&str>,
        unique: bool,
        if_not_exists: bool,
        find_unique_name: bool,
        analyze: bool,
    ) -> Result<()> {
        let base_name = match index_name {
            Some(n) => n.to_string(),
            None => format!(
                "idx_{}_{}",
                self.name.replace(' ', "_"),
                columns
                    .iter()
                    .map(|(c, _)| c.clone())
                    .collect::<Vec<_>>()
                    .join("_")
            ),
        };
        let columns_sql: Vec<String> = columns
            .iter()
            .map(|(c, desc)| {
                if *desc {
                    format!("[{}] desc", c)
                } else {
                    format!("[{}]", c)
                }
            })
            .collect();
        let mut suffix: Option<u32> = None;
        loop {
            let created = match suffix {
                Some(s) => format!("{}_{}", base_name, s),
                None => base_name.clone(),
            };
            let sql = format!(
                "CREATE {}INDEX {}[{}]\n    ON [{}] ({});",
                if unique { "UNIQUE " } else { "" },
                if if_not_exists { "IF NOT EXISTS " } else { "" },
                created,
                self.name,
                columns_sql.join(", ")
            );
            match self.db.execute(&sql) {
                Ok(()) => {
                    if analyze {
                        self.db.analyze(Some(&created))?;
                    }
                    return Ok(());
                }
                Err(e) => {
                    if find_unique_name
                        && e.message.starts_with("index ")
                        && e.message.ends_with(" already exists")
                    {
                        suffix = Some(suffix.map(|s| s + 1).unwrap_or(2));
                        continue;
                    }
                    return Err(e);
                }
            }
        }
    }

    /// `table.add_column()`.
    pub fn add_column(
        &self,
        col_name: &str,
        col_type: Option<&str>,
        fk: Option<&str>,
        fk_col: Option<&str>,
        not_null_default: Option<&str>,
    ) -> Result<()> {
        let mut fk_col_type: Option<String> = None;
        let mut fk_col = fk_col.map(str::to_string);
        if let Some(fk) = fk {
            if !self.db.table_names(false, false)?.contains(&fk.to_string()) {
                return Err(Error::new(format!("table '{}' does not exist", fk)));
            }
            match &fk_col {
                Some(col) => {
                    if !self.db.table(fk).columns_dict()?.contains_key(col) {
                        return Err(Error::new(format!(
                            "table '{}' has no column {}",
                            fk, col
                        )));
                    }
                }
                None => {
                    let pks: Vec<Column> = self
                        .db
                        .table(fk)
                        .columns()?
                        .into_iter()
                        .filter(|c| c.is_pk > 0)
                        .collect();
                    if let Some(first) = pks.first() {
                        fk_col = Some(first.name.clone());
                        fk_col_type = Some(first.ctype.clone());
                    } else {
                        fk_col = Some("rowid".to_string());
                        fk_col_type = Some("INTEGER".to_string());
                    }
                }
            }
        }
        let resolved_type = match &fk_col_type {
            Some(t) => t.clone(),
            None => normalize_column_type(col_type.unwrap_or("str"))?.to_string(),
        };
        let not_null_sql = match not_null_default {
            Some(d) => format!(" NOT NULL DEFAULT {}", self.db.quote_default_value(d)?),
            None => String::new(),
        };
        self.db.execute(&format!(
            "ALTER TABLE [{}] ADD COLUMN [{}] {}{};",
            self.name, col_name, resolved_type, not_null_sql
        ))?;
        if let Some(fk) = fk {
            self.add_foreign_key(col_name, Some(fk), fk_col.as_deref(), false)?;
        }
        Ok(())
    }

    /// `table.guess_foreign_table()`.
    pub fn guess_foreign_table(&self, column: &str) -> Result<String> {
        let column = column.to_lowercase();
        let mut possibilities = vec![column.clone()];
        if let Some(stripped) = column.strip_suffix("_id") {
            possibilities.push(stripped.to_string());
            if !stripped.ends_with('s') {
                possibilities.push(format!("{}s", stripped));
            }
        } else if !column.ends_with('s') {
            possibilities.push(format!("{}s", column));
        }
        let existing = self.db.table_names(false, false)?;
        for candidate in &possibilities {
            if let Some(found) = existing.iter().find(|t| t.to_lowercase() == *candidate) {
                return Ok(found.clone());
            }
        }
        Err(Error::new(format!(
            "No obvious foreign key table for column '{}' - tried {}",
            column,
            crate::output::py_repr_str_list(&possibilities)
        )))
    }

    pub fn guess_foreign_column(&self, other_table: &str) -> Result<String> {
        let pks: Vec<Column> = self
            .db
            .table(other_table)
            .columns()?
            .into_iter()
            .filter(|c| c.is_pk > 0)
            .collect();
        if pks.len() != 1 {
            return Err(Error::new(format!(
                "Could not detect single primary key for table '{}'",
                other_table
            )));
        }
        Ok(pks[0].name.clone())
    }

    /// `table.add_foreign_key()`.
    pub fn add_foreign_key(
        &self,
        column: &str,
        other_table: Option<&str>,
        other_column: Option<&str>,
        ignore: bool,
    ) -> Result<()> {
        if !self.columns_dict()?.contains_key(column) {
            return Err(Error::new(format!("No such column: {}", column)));
        }
        let other_table = match other_table {
            Some(t) => t.to_string(),
            None => self.guess_foreign_table(column)?,
        };
        let other_column = match other_column {
            Some(c) => c.to_string(),
            None => self.guess_foreign_column(&other_table)?,
        };
        let other_columns = self.db.table(&other_table).columns()?;
        if !other_columns.iter().any(|c| c.name == other_column) && other_column != "rowid" {
            return Err(Error::new(format!(
                "No such column: {}.{}",
                other_table, other_column
            )));
        }
        let already = self.foreign_keys()?.iter().any(|fk| {
            fk.column == column && fk.other_table == other_table && fk.other_column == other_column
        });
        if already {
            if ignore {
                return Ok(());
            }
            return Err(Error::new(format!(
                "Foreign key already exists for {} => {}.{}",
                column, other_table, other_column
            )));
        }
        self.db.add_foreign_keys(&[(
            self.name.clone(),
            column.to_string(),
            other_table,
            other_column,
        )])
    }

    /// `table.enable_counts()`.
    pub fn enable_counts(&self) -> Result<()> {
        let table_quoted = self.db.quote(&self.name)?;
        let sql = format!(
            "{create}
CREATE TRIGGER IF NOT EXISTS [{table}{counts}_insert] AFTER INSERT ON [{table}]
BEGIN
    INSERT OR REPLACE INTO [{counts}]
    VALUES (
        {quoted},
        COALESCE(
            (SELECT count FROM [{counts}] WHERE [table] = {quoted}),
        0
        ) + 1
    );
END;
CREATE TRIGGER IF NOT EXISTS [{table}{counts}_delete] AFTER DELETE ON [{table}]
BEGIN
    INSERT OR REPLACE INTO [{counts}]
    VALUES (
        {quoted},
        COALESCE(
            (SELECT count FROM [{counts}] WHERE [table] = {quoted}),
        0
        ) - 1
    );
END;
INSERT OR REPLACE INTO _counts VALUES ({quoted}, (select count(*) from [{table}]));",
            create = counts_table_create_sql(),
            counts = COUNTS_TABLE,
            table = self.name,
            quoted = table_quoted
        );
        self.db.execute(&sql)
    }

    pub fn has_counts_triggers(&self) -> Result<bool> {
        let names: Vec<String> = self.triggers()?.into_iter().map(|(n, _)| n).collect();
        Ok(["insert", "delete"]
            .iter()
            .all(|suffix| names.contains(&format!("{}{}_{}", self.name, COUNTS_TABLE, suffix))))
    }
}

/// `_virtual_table_using_re`: the `USING ...` clause of a virtual table.
fn parse_virtual_table_using(schema: &str) -> Option<String> {
    let mut rest = schema.trim_start();
    for keyword in ["CREATE", "VIRTUAL", "TABLE"] {
        if !rest.to_uppercase().starts_with(keyword) {
            return None;
        }
        rest = rest[keyword.len()..].trim_start();
    }
    // Skip the (possibly quoted) table name.
    let chars: Vec<char> = rest.chars().collect();
    let mut i = 0usize;
    match chars.first() {
        Some(&q @ ('\'' | '"' | '`')) => {
            i = 1;
            while i < chars.len() {
                if chars[i] == q {
                    if chars.get(i + 1) == Some(&q) {
                        i += 2;
                        continue;
                    }
                    i += 1;
                    break;
                }
                i += 1;
            }
        }
        Some('[') => {
            i = 1;
            while i < chars.len() && chars[i] != ']' {
                i += 1;
            }
            i += 1;
        }
        _ => {
            while i < chars.len() && !chars[i].is_whitespace() {
                i += 1;
            }
        }
    }
    let tail: String = chars[i.min(chars.len())..].iter().collect();
    let mut rest = tail.trim_start().to_string();
    if rest.to_uppercase().starts_with("IF NOT EXISTS") {
        rest = rest["IF NOT EXISTS".len()..].trim_start().to_string();
    }
    if !rest.to_uppercase().starts_with("USING") {
        return None;
    }
    let after = rest["USING".len()..].trim_start().to_string();
    let word: String = after
        .chars()
        .take_while(|c| c.is_alphanumeric() || *c == '_')
        .collect();
    if word.is_empty() {
        None
    } else {
        Some(word.to_uppercase())
    }
}

/// `sqlite_utils.utils.column_affinity`, expressed as a SQLite type name.
pub fn column_affinity(column_type: &str) -> &'static str {
    let t = column_type.to_uppercase().trim().to_string();
    if t.is_empty() {
        // The original differs from the SQLite spec here and returns TEXT.
        return "TEXT";
    }
    if t.contains("INT") {
        return "INTEGER";
    }
    if t.contains("CHAR") || t.contains("CLOB") || t.contains("TEXT") {
        return "TEXT";
    }
    if t.contains("BLOB") {
        return "BLOB";
    }
    // REAL / FLOA / DOUB and the NUMERIC default both map to FLOAT.
    "FLOAT"
}

/// Map one of the type names the CLI accepts to a SQLite type name.
pub fn normalize_column_type(name: &str) -> Result<&'static str> {
    Ok(match name {
        "TEXT" | "text" | "str" => "TEXT",
        "INTEGER" | "integer" | "int" => "INTEGER",
        "FLOAT" | "float" => "FLOAT",
        "BLOB" | "blob" | "bytes" => "BLOB",
        other => return Err(Error::new(format!("Unknown column type: {}", other))),
    })
}

/// `_decode_default_value`, rendered back as a string for display.
pub fn decode_default_value(value: &str) -> String {
    if value.len() >= 2 && value.starts_with('\'') && value.ends_with('\'') {
        return value[1..value.len() - 1].to_string();
    }
    value.to_string()
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn affinity_rules_match_the_original() {
        assert_eq!(column_affinity(""), "TEXT");
        assert_eq!(column_affinity("INTEGER"), "INTEGER");
        assert_eq!(column_affinity("varchar(10)"), "TEXT");
        assert_eq!(column_affinity("BLOB"), "BLOB");
        assert_eq!(column_affinity("REAL"), "FLOAT");
        assert_eq!(column_affinity("NUMERIC"), "FLOAT");
    }

    #[test]
    fn detects_virtual_table_type() {
        assert_eq!(
            parse_virtual_table_using("CREATE VIRTUAL TABLE [t_fts] USING FTS5 (name)"),
            Some("FTS5".to_string())
        );
        assert_eq!(
            parse_virtual_table_using("CREATE TABLE t (id integer)"),
            None
        );
    }
}
