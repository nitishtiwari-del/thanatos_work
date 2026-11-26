//! A port of CPython's `sqlite3.Connection.iterdump`, which is what the
//! original uses for `sqlite-utils dump` when the optional `sqlite-dump`
//! package is not installed.

use super::{Database, Result, Value};

impl Database {
    /// The lines of a SQL dump of the whole database.
    pub fn iterdump(&self) -> Result<Vec<String>> {
        let mut out: Vec<String> = Vec::new();
        out.push("BEGIN TRANSACTION;".to_string());
        let mut writeable_schema = false;
        let mut sqlite_sequence: Vec<String> = Vec::new();

        let tables = self.query(
            "SELECT \"name\", \"type\", \"sql\" FROM \"sqlite_master\" WHERE \"sql\" NOT NULL AND \
\"type\" == 'table' ORDER BY \"name\"",
            &[],
        )?;
        for row in &tables.rows {
            let table_name = row[0].as_text().unwrap_or("").to_string();
            let sql = row[2].as_text().unwrap_or("").to_string();
            if table_name == "sqlite_sequence" {
                let rows = self.query("SELECT * FROM \"sqlite_sequence\";", &[])?;
                sqlite_sequence = vec!["DELETE FROM \"sqlite_sequence\"".to_string()];
                for r in &rows.rows {
                    sqlite_sequence.push(format!(
                        "INSERT INTO \"sqlite_sequence\" VALUES('{}',{})",
                        r[0].as_text().unwrap_or(""),
                        r[1].as_i64().unwrap_or(0)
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

            // One `INSERT` per row, built by SQLite's own `quote()`.
            let ident = table_name.replace('"', "\"\"");
            let columns = self.query(&format!("PRAGMA table_info(\"{}\")", ident), &[])?;
            let column_names: Vec<String> = columns
                .rows
                .iter()
                .map(|c| c[1].as_text().unwrap_or("").to_string())
                .collect();
            let selected = column_names
                .iter()
                .map(|col| format!("'||quote(\"{}\")||'", col.replace('"', "\"\"")))
                .collect::<Vec<_>>()
                .join(",");
            let q = format!(
                "SELECT 'INSERT INTO \"{0}\" VALUES({1})' FROM \"{0}\";",
                ident, selected
            );
            for r in &self.query(&q, &[])?.rows {
                if let Value::Text(line) = &r[0] {
                    out.push(format!("{};", line));
                }
            }
        }

        let others = self.query(
            "SELECT \"name\", \"type\", \"sql\" FROM \"sqlite_master\" WHERE \"sql\" NOT NULL AND \
\"type\" IN ('index', 'trigger', 'view')",
            &[],
        )?;
        for row in &others.rows {
            out.push(format!("{};", row[2].as_text().unwrap_or("")));
        }

        if writeable_schema {
            out.push("PRAGMA writable_schema=OFF;".to_string());
        }
        // gh-79009: `sqlite_sequence` statements come last.
        for row in sqlite_sequence {
            out.push(format!("{};", row));
        }
        out.push("COMMIT;".to_string());
        Ok(out)
    }
}
