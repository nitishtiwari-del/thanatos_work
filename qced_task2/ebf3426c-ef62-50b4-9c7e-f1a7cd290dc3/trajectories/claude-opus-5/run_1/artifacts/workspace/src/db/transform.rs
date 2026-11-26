//! `Table.transform`, `Table.transform_sql` and `Table.extract`.

use super::create::{CreateOptions, NewForeignKey};
use super::{Error, Result, Table, Value};
use indexmap::{IndexMap, IndexSet};

/// What should happen to the table's primary key.
#[derive(Clone, Debug, Default)]
pub enum PkChange {
    /// Click's `DEFAULT` sentinel: keep the existing primary key.
    #[default]
    Keep,
    /// Remove the primary key, turning the table back into a rowid table.
    Remove,
    Set(Vec<String>),
}

#[derive(Default)]
pub struct TransformOptions {
    pub types: IndexMap<String, String>,
    pub rename: IndexMap<String, String>,
    pub drop: IndexSet<String>,
    pub pk: PkChange,
    /// `true` adds `NOT NULL`, `false` removes it.
    pub not_null: IndexMap<String, bool>,
    pub defaults: Option<IndexMap<String, Option<String>>>,
    pub drop_foreign_keys: Option<Vec<String>>,
    pub add_foreign_keys: Option<Vec<(String, String, String)>>,
    pub column_order: Option<Vec<String>>,
    /// Suffix for the temporary table name; random when absent.
    pub tmp_suffix: Option<String>,
    pub keep_table: Option<String>,
}

/// 12 hexadecimal characters, as `os.urandom(6).hex()` produces.
fn random_suffix() -> String {
    use std::io::Read;
    let mut bytes = [0u8; 6];
    let read_ok = std::fs::File::open("/dev/urandom")
        .and_then(|mut f| f.read_exact(&mut bytes))
        .is_ok();
    if !read_ok {
        // Fall back to the clock if /dev/urandom is unavailable.
        let nanos = std::time::SystemTime::now()
            .duration_since(std::time::UNIX_EPOCH)
            .map(|d| d.as_nanos())
            .unwrap_or(0);
        for (i, b) in bytes.iter_mut().enumerate() {
            *b = ((nanos >> (i * 8)) & 0xff) as u8;
        }
    }
    bytes.iter().map(|b| format!("{:02x}", b)).collect()
}

impl Table<'_> {
    /// `Table.transform_sql`.
    pub fn transform_sql(&self, options: &TransformOptions) -> Result<Vec<String>> {
        let existing_columns = self.columns()?;
        let rename = &options.rename;
        let renamed = |name: &str| -> String {
            rename
                .get(name)
                .cloned()
                .unwrap_or_else(|| name.to_string())
        };

        // Foreign keys: the existing ones (minus any dropped, with renames
        // applied) plus any new ones.
        let mut create_table_foreign_keys: Vec<NewForeignKey> = Vec::new();
        for fk in self.foreign_keys()? {
            let dropped = options
                .drop_foreign_keys
                .as_ref()
                .map(|d| d.contains(&fk.column))
                .unwrap_or(false);
            if !dropped {
                create_table_foreign_keys.push(NewForeignKey {
                    column: renamed(&fk.column),
                    other_table: fk.other_table.clone(),
                    other_column: fk.other_column.clone(),
                });
            }
        }
        if let Some(add) = &options.add_foreign_keys {
            for (column, other_table, other_column) in add {
                create_table_foreign_keys.push(NewForeignKey {
                    column: renamed(column),
                    other_table: other_table.clone(),
                    other_column: other_column.clone(),
                });
            }
        }

        let suffix = options
            .tmp_suffix
            .clone()
            .unwrap_or_else(random_suffix);
        let new_table_name = format!("{}_new_{}", self.name, suffix);

        let current_column_pairs = self.columns_dict()?;
        let mut new_column_pairs: IndexMap<String, String> = IndexMap::new();
        let mut copy_from_to: IndexMap<String, String> = IndexMap::new();
        for (name, affinity) in &current_column_pairs {
            if options.drop.contains(name) {
                continue;
            }
            let new_type = options
                .types
                .get(name)
                .cloned()
                .unwrap_or_else(|| affinity.clone());
            let new_name = renamed(name);
            new_column_pairs.insert(new_name.clone(), new_type);
            copy_from_to.insert(name.clone(), new_name);
        }

        let pk: Vec<String> = match &options.pk {
            PkChange::Keep => {
                let mut pks: Vec<(i64, String)> = existing_columns
                    .iter()
                    .filter(|c| c.is_pk > 0)
                    .map(|c| (c.is_pk, renamed(&c.name)))
                    .collect();
                pks.sort_by_key(|(i, _)| *i);
                pks.into_iter().map(|(_, n)| n).collect()
            }
            PkChange::Remove => Vec::new(),
            PkChange::Set(names) => names.clone(),
        };

        let mut create_table_not_null: IndexSet<String> = existing_columns
            .iter()
            .filter(|c| c.notnull && !options.drop.contains(&c.name))
            .map(|c| renamed(&c.name))
            .collect();
        for (key, value) in &options.not_null {
            let key = renamed(key);
            if !*value {
                create_table_not_null.shift_remove(&key);
            } else {
                create_table_not_null.insert(key);
            }
        }

        let mut create_table_defaults: IndexMap<String, Option<String>> = existing_columns
            .iter()
            .filter(|c| c.default_value.is_some() && !options.drop.contains(&c.name))
            .map(|c| (renamed(&c.name), c.default_value.clone()))
            .collect();
        if let Some(defaults) = &options.defaults {
            for (c, v) in defaults {
                create_table_defaults.insert(renamed(c), v.clone());
            }
        }

        let column_order = options
            .column_order
            .as_ref()
            .map(|order| order.iter().map(|c| renamed(c)).collect::<Vec<String>>());

        let mut sqls: Vec<String> = Vec::new();
        let create = CreateOptions {
            pk,
            foreign_keys: create_table_foreign_keys,
            column_order,
            not_null: create_table_not_null,
            defaults: create_table_defaults,
            if_not_exists: false,
            strict: self.is_strict()?,
        };
        sqls.push(
            self.db
                .create_table_sql(&new_table_name, &new_column_pairs, &create)?
                .trim()
                .to_string(),
        );

        let mut old_cols: Vec<String> = Vec::new();
        let mut new_cols: Vec<String> = Vec::new();
        for (from, to) in &copy_from_to {
            old_cols.push(from.clone());
            new_cols.push(to.clone());
        }
        // The rowid is copied too, so that references stay valid.
        if !new_cols.iter().any(|c| c == "rowid") {
            new_cols.insert(0, "rowid".to_string());
            old_cols.insert(0, "rowid".to_string());
        }
        sqls.push(format!(
            "INSERT INTO [{}] ({})\n   SELECT {} FROM [{}];",
            new_table_name,
            new_cols
                .iter()
                .map(|c| format!("[{}]", c))
                .collect::<Vec<_>>()
                .join(", "),
            old_cols
                .iter()
                .map(|c| format!("[{}]", c))
                .collect::<Vec<_>>()
                .join(", "),
            self.name
        ));
        match &options.keep_table {
            Some(keep) => sqls.push(format!(
                "ALTER TABLE [{}] RENAME TO [{}];",
                self.name, keep
            )),
            None => sqls.push(format!("DROP TABLE [{}];", self.name)),
        }
        sqls.push(format!(
            "ALTER TABLE [{}] RENAME TO [{}];",
            new_table_name, self.name
        ));

        // Re-create the indexes that were not generated by the primary key.
        for index in self.indexes()? {
            if index.origin == "pk" {
                continue;
            }
            let index_sql = self.db.scalar(
                "SELECT sql FROM sqlite_master WHERE type = 'index' AND name = ?",
                &[Value::Text(index.name.clone())],
            )?;
            let index_sql = match index_sql {
                Value::Text(s) => s,
                _ => {
                    return Err(Error::new(format!(
                        "Index '{}' on table '{}' does not have a CREATE INDEX statement. You \
must manually drop this index prior to running this transformation and manually recreate the new \
index after running this transformation.",
                        index.name, self.name
                    )))
                }
            };
            if options.keep_table.is_some() {
                sqls.push(format!("DROP INDEX IF EXISTS [{}];", index.name));
            }
            for col in &index.columns {
                if options.rename.contains_key(col) || options.drop.contains(col) {
                    return Err(Error::new(format!(
                        "Index '{}' column '{}' is not in updated table '{}'. You must manually \
drop this index prior to running this transformation and manually recreate the new index after \
running this transformation. The original index sql statement is: `{}`. No changes have been \
applied to this table.",
                        index.name, col, self.name, index_sql
                    )));
                }
            }
            sqls.push(index_sql);
        }
        Ok(sqls)
    }

    /// `Table.transform`.
    pub fn transform(&self, options: &TransformOptions) -> Result<()> {
        if !self.exists()? {
            return Err(Error::new("Cannot transform a table that doesn't exist yet"));
        }
        let sqls = self.transform_sql(options)?;
        let foreign_keys_were_on = self
            .db
            .scalar("PRAGMA foreign_keys", &[])?
            .as_i64()
            .unwrap_or(0)
            != 0;
        if foreign_keys_were_on {
            self.db.execute("PRAGMA foreign_keys=0;")?;
        }
        let run = || -> Result<()> {
            self.db.execute("BEGIN")?;
            for sql in &sqls {
                if let Err(e) = self.db.execute(sql) {
                    let _ = self.db.execute("ROLLBACK");
                    return Err(e);
                }
            }
            if foreign_keys_were_on {
                if let Err(e) = self.db.execute("PRAGMA foreign_key_check;") {
                    let _ = self.db.execute("ROLLBACK");
                    return Err(e);
                }
            }
            self.db.execute("COMMIT")
        };
        let result = run();
        if foreign_keys_were_on {
            self.db.execute("PRAGMA foreign_keys=1;")?;
        }
        result
    }

    /// `Table.extract`.
    pub fn extract(
        &self,
        columns: &[String],
        other_table: Option<&str>,
        fk_column: Option<&str>,
        rename: &IndexMap<String, String>,
    ) -> Result<()> {
        let columns_dict = self.columns_dict()?;
        if !columns.iter().all(|c| columns_dict.contains_key(c)) {
            return Err(Error::new(format!(
                "Invalid columns {} for table with columns {}",
                crate::output::py_repr_str_list(columns),
                crate::output::py_repr_str_list(
                    &columns_dict.keys().cloned().collect::<Vec<String>>()
                )
            )));
        }
        let renamed = |c: &String| -> String {
            rename.get(c).cloned().unwrap_or_else(|| c.clone())
        };
        let table = other_table
            .map(str::to_string)
            .unwrap_or_else(|| columns.join("_"));
        let fk_column = fk_column
            .map(str::to_string)
            .unwrap_or_else(|| format!("{}_id", table));
        let magic_lookup_column = format!("{}_{}", fk_column, random_suffix());

        let lookup_columns_definition: IndexMap<String, String> = columns_dict
            .iter()
            .filter(|(col, _)| columns.contains(col))
            .map(|(col, typ)| (renamed(col), typ.clone()))
            .collect();
        let lookup_table = self.db.table(&table);
        if lookup_table.exists()? {
            let existing = lookup_table.columns_dict()?;
            let ok = lookup_columns_definition
                .iter()
                .all(|(k, v)| existing.get(k) == Some(v));
            if !ok {
                return Err(Error::new(format!(
                    "Lookup table {} already exists but does not have columns {}",
                    table,
                    crate::output::py_repr_str_map(&lookup_columns_definition)
                )));
            }
        } else {
            let mut create_columns: IndexMap<String, String> = IndexMap::new();
            create_columns.insert("id".to_string(), "INTEGER".to_string());
            for (k, v) in &lookup_columns_definition {
                create_columns.insert(k.clone(), v.clone());
            }
            let create = CreateOptions {
                pk: vec!["id".to_string()],
                ..Default::default()
            };
            self.db.create_table(&table, &create_columns, &create)?;
        }
        let lookup_columns: Vec<String> = columns.iter().map(renamed).collect();
        lookup_table.create_index(
            &lookup_columns
                .iter()
                .map(|c| (c.clone(), false))
                .collect::<Vec<_>>(),
            None,
            true,
            true,
            false,
            false,
        )?;
        self.db.execute(&format!(
            "INSERT OR IGNORE INTO [{}] ({}) SELECT DISTINCT {} FROM [{}]",
            table,
            lookup_columns
                .iter()
                .map(|c| format!("[{}]", c))
                .collect::<Vec<_>>()
                .join(", "),
            columns
                .iter()
                .map(|c| format!("[{}]", c))
                .collect::<Vec<_>>()
                .join(", "),
            self.name
        ))?;

        self.add_column(&magic_lookup_column, Some("INTEGER"), None, None, None)?;
        self.db.execute(&format!(
            "UPDATE [{}] SET [{}] = (SELECT id FROM [{}] WHERE {})",
            self.name,
            magic_lookup_column,
            table,
            columns
                .iter()
                .map(|column| format!(
                    "[{}].[{}] IS [{}].[{}]",
                    self.name,
                    column,
                    table,
                    renamed(column)
                ))
                .collect::<Vec<_>>()
                .join(" AND ")
        ))?;

        let mut column_order: Vec<String> = Vec::new();
        for c in self.columns()? {
            if columns.contains(&c.name) {
                if !column_order.contains(&magic_lookup_column) {
                    column_order.push(magic_lookup_column.clone());
                }
            } else if c.name == magic_lookup_column {
                continue;
            } else {
                column_order.push(c.name.clone());
            }
        }

        let mut rename_map: IndexMap<String, String> = IndexMap::new();
        rename_map.insert(magic_lookup_column.clone(), fk_column.clone());
        let options = TransformOptions {
            drop: columns.iter().cloned().collect(),
            rename: rename_map,
            column_order: Some(column_order),
            ..Default::default()
        };
        self.transform(&options)?;
        self.add_foreign_key(&fk_column, Some(&table), Some("id"), false)
    }
}
