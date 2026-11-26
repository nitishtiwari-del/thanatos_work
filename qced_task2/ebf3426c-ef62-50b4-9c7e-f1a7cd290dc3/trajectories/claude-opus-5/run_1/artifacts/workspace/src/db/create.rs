//! `CREATE TABLE` generation, ported from `Database.create_table_sql`.

use super::{Database, Error, Result, Table};
use indexmap::{IndexMap, IndexSet};

/// A foreign key to declare on a new table.
#[derive(Clone, Debug)]
pub struct NewForeignKey {
    pub column: String,
    pub other_table: String,
    pub other_column: String,
}

/// The arguments of `Database.create_table_sql`.
#[derive(Default)]
pub struct CreateOptions {
    /// Primary key: empty for none, one entry for a single column key.
    pub pk: Vec<String>,
    pub foreign_keys: Vec<NewForeignKey>,
    pub column_order: Option<Vec<String>>,
    pub not_null: IndexSet<String>,
    /// Column defaults; `None` means "declared but with no default".
    pub defaults: IndexMap<String, Option<String>>,
    pub if_not_exists: bool,
    pub strict: bool,
}

impl Database {
    /// `Database.create_table_sql`.
    pub fn create_table_sql(
        &self,
        name: &str,
        columns: &IndexMap<String, String>,
        options: &CreateOptions,
    ) -> Result<String> {
        if columns.is_empty() {
            return Err(Error::new("Tables must have at least one column"));
        }
        for column in columns.keys() {
            if column.contains('[') || column.contains(']') {
                return Err(Error::new("'[' and ']' cannot be used in column names"));
            }
        }
        let mut foreign_keys_by_column: IndexMap<String, &NewForeignKey> = IndexMap::new();
        for fk in &options.foreign_keys {
            foreign_keys_by_column.insert(fk.column.clone(), fk);
        }

        let mut column_items: Vec<(String, String)> = columns
            .iter()
            .map(|(k, v)| (k.clone(), v.clone()))
            .collect();
        if let Some(order) = &options.column_order {
            // A stable sort by position in `column_order`, with everything
            // unlisted sorting to 999 as in the original.
            let key = |name: &String| -> usize {
                order.iter().position(|c| c == name).unwrap_or(999)
            };
            column_items.sort_by_key(|(n, _)| key(n));
        }

        // Soundness check: foreign keys must point at existing columns.
        for fk in &options.foreign_keys {
            if fk.other_table == name && columns.contains_key(&fk.other_column) {
                continue;
            }
            if fk.other_column != "rowid" {
                let other = Table {
                    db: self,
                    name: fk.other_table.clone(),
                };
                let found = other
                    .columns()?
                    .iter()
                    .any(|c| c.name == fk.other_column);
                if !found {
                    return Err(Error::new(format!(
                        "No such column: {}.{}",
                        fk.other_table, fk.other_column
                    )));
                }
            }
        }

        let single_pk: Option<String> = if options.pk.len() == 1 {
            Some(options.pk[0].clone())
        } else {
            None
        };
        if let Some(pk) = &single_pk {
            if !column_items.iter().any(|(n, _)| n == pk) {
                column_items.insert(0, (pk.clone(), "INTEGER".to_string()));
            }
        }

        let mut column_defs: Vec<String> = Vec::new();
        for (column_name, column_type) in &column_items {
            let mut extras: Vec<String> = Vec::new();
            if Some(column_name) == single_pk.as_ref() {
                extras.push("PRIMARY KEY".to_string());
            }
            if options.not_null.contains(column_name) {
                extras.push("NOT NULL".to_string());
            }
            if let Some(Some(default)) = options.defaults.get(column_name) {
                extras.push(format!(
                    "DEFAULT {}",
                    self.quote_default_value(default)?
                ));
            }
            if let Some(fk) = foreign_keys_by_column.get(column_name) {
                extras.push(format!(
                    "REFERENCES [{}]([{}])",
                    fk.other_table, fk.other_column
                ));
            }
            // STRICT tables do not accept FLOAT, so it becomes REAL.
            let type_str = if options.strict && column_type == "FLOAT" {
                "REAL"
            } else {
                column_type.as_str()
            };
            column_defs.push(format!(
                "   [{}] {}{}",
                column_name,
                type_str,
                if extras.is_empty() {
                    String::new()
                } else {
                    format!(" {}", extras.join(" "))
                }
            ));
        }
        let extra_pk = if single_pk.is_none() && options.pk.len() > 1 {
            format!(
                ",\n   PRIMARY KEY ({})",
                options
                    .pk
                    .iter()
                    .map(|p| format!("[{}]", p))
                    .collect::<Vec<_>>()
                    .join(", ")
            )
        } else {
            String::new()
        };
        Ok(format!(
            "CREATE TABLE {}[{}] (\n{}{}\n){};\n        ",
            if options.if_not_exists {
                "IF NOT EXISTS "
            } else {
                ""
            },
            name,
            column_defs.join(",\n"),
            extra_pk,
            if options.strict { " STRICT" } else { "" }
        ))
    }

    /// `Database.create_table`, without the `transform=` branch.
    pub fn create_table(
        &self,
        name: &str,
        columns: &IndexMap<String, String>,
        options: &CreateOptions,
    ) -> Result<()> {
        let sql = self.create_table_sql(name, columns, options)?;
        self.execute(&sql)
    }
}
