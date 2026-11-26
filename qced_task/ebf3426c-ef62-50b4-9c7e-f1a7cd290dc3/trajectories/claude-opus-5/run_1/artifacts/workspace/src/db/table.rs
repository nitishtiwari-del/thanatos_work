//! Table level operations: creating tables, inserting rows, transforming,
//! full-text search and the rest of `sqlite_utils.db.Table`.

use indexmap::{IndexMap, IndexSet};

use super::value::{suggest_column_types, ColType, Record, Value};
use super::{Column, Database, DbError, DbResult, ErrKind, ForeignKey};

pub const SQLITE_MAX_VARS: usize = 999;

/// A column name that should be indexed in descending order.
#[derive(Clone, Debug)]
pub struct IndexColumn {
    pub name: String,
    pub desc: bool,
}

#[derive(Default, Clone)]
pub struct CreateOptions {
    pub pk: Vec<String>,
    pub not_null: IndexSet<String>,
    pub defaults: IndexMap<String, String>,
    pub foreign_keys: Vec<ForeignKey>,
    pub column_order: Vec<String>,
    pub strict: bool,
    pub if_not_exists: bool,
}

pub struct Table<'a> {
    pub db: &'a Database,
    pub name: String,
}

impl<'a> Table<'a> {
    pub fn new(db: &'a Database, name: &str) -> Table<'a> {
        Table {
            db,
            name: name.to_string(),
        }
    }

    pub fn exists(&self) -> DbResult<bool> {
        self.db.table_exists(&self.name)
    }

    pub fn columns(&self) -> DbResult<Vec<Column>> {
        self.db.columns(&self.name)
    }

    pub fn columns_dict(&self) -> DbResult<IndexMap<String, ColType>> {
        self.db.columns_dict(&self.name)
    }

    pub fn count(&self) -> DbResult<i64> {
        Ok(self
            .db
            .scalar(&format!("select count(*) from [{}]", self.name), &[])?
            .and_then(|v| v.as_i64())
            .unwrap_or(0))
    }

    pub fn schema(&self) -> DbResult<String> {
        Ok(self.db.object_schema(&self.name)?.unwrap_or_default())
    }

    pub fn is_strict(&self) -> DbResult<bool> {
        let schema = self.schema()?;
        let suffix = schema.rsplit(')').next().unwrap_or("").trim().to_uppercase();
        Ok(suffix.split(',').any(|bit| bit.trim() == "STRICT"))
    }

    /// `Table.virtual_table_using`
    pub fn virtual_table_using(&self) -> DbResult<Option<String>> {
        let schema = self.schema()?;
        Ok(parse_virtual_table_using(&schema))
    }

    pub fn drop(&self, ignore: bool) -> DbResult<()> {
        match self.db.execute(&format!("DROP TABLE [{}]", self.name)) {
            Ok(()) => Ok(()),
            Err(err) => {
                if ignore && err.kind == ErrKind::Operational {
                    Ok(())
                } else {
                    Err(err)
                }
            }
        }
    }

    /// `db.create_table_sql(...)`
    pub fn create_table_sql(
        &self,
        columns: &IndexMap<String, ColType>,
        options: &CreateOptions,
    ) -> DbResult<String> {
        for name in columns.keys() {
            if name.contains('[') || name.contains(']') {
                return Err(DbError::new(
                    "'[' and ']' cannot be used in column names",
                ));
            }
        }
        let mut column_items: Vec<(String, ColType)> =
            columns.iter().map(|(k, v)| (k.clone(), *v)).collect();
        if !options.column_order.is_empty() {
            let key = |name: &String| {
                options
                    .column_order
                    .iter()
                    .position(|c| c == name)
                    .unwrap_or(999)
            };
            column_items.sort_by_key(|(name, _)| key(name));
        }

        // Soundness check that foreign keys point at existing columns.
        for fk in &options.foreign_keys {
            if fk.other_table == self.name && columns.contains_key(&fk.other_column) {
                continue;
            }
            if fk.other_column != "rowid"
                && !self
                    .db
                    .columns(&fk.other_table)?
                    .iter()
                    .any(|c| c.name == fk.other_column)
            {
                return Err(DbError::new(format!(
                    "No such column: {}.{}",
                    fk.other_table, fk.other_column
                )));
            }
        }

        let single_pk: Option<String> = if options.pk.len() == 1 {
            Some(options.pk[0].clone())
        } else {
            None
        };
        if let Some(pk) = &single_pk {
            if !column_items.iter().any(|(name, _)| name == pk) {
                column_items.insert(0, (pk.clone(), ColType::Integer));
            }
        }

        let fks_by_column: IndexMap<String, &ForeignKey> = options
            .foreign_keys
            .iter()
            .map(|fk| (fk.column.clone(), fk))
            .collect();

        let mut column_defs: Vec<String> = Vec::new();
        for (column_name, column_type) in &column_items {
            let mut extras: Vec<String> = Vec::new();
            if Some(column_name) == single_pk.as_ref() {
                extras.push("PRIMARY KEY".to_string());
            }
            if options.not_null.contains(column_name) {
                extras.push("NOT NULL".to_string());
            }
            if let Some(default) = options.defaults.get(column_name) {
                extras.push(format!(
                    "DEFAULT {}",
                    self.db.quote_default_value(default)?
                ));
            }
            if let Some(fk) = fks_by_column.get(column_name) {
                extras.push(format!(
                    "REFERENCES [{}]([{}])",
                    fk.other_table, fk.other_column
                ));
            }
            let mut type_str = column_type.sql().to_string();
            if options.strict && type_str == "FLOAT" {
                type_str = "REAL".to_string();
            }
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
            "CREATE TABLE {if_not_exists}[{table}] (\n{columns_sql}{extra_pk}\n){strict};\n        ",
            if_not_exists = if options.if_not_exists {
                "IF NOT EXISTS "
            } else {
                ""
            },
            table = self.name,
            columns_sql = column_defs.join(",\n"),
            extra_pk = extra_pk,
            strict = if options.strict { " STRICT" } else { "" }
        ))
    }

    pub fn create(
        &self,
        columns: &IndexMap<String, ColType>,
        options: &CreateOptions,
    ) -> DbResult<()> {
        let sql = self.create_table_sql(columns, options)?;
        self.db.execute(&sql)
    }

    pub fn add_column(
        &self,
        col_name: &str,
        col_type: Option<ColType>,
        fk: Option<&str>,
        fk_col: Option<&str>,
        not_null_default: Option<&str>,
    ) -> DbResult<()> {
        let mut fk_col_type: Option<String> = None;
        let mut fk_col = fk_col.map(|s| s.to_string());
        if let Some(fk) = fk {
            if !self.db.table_exists(fk)? {
                return Err(DbError::new(format!("table '{}' does not exist", fk)));
            }
            match &fk_col {
                Some(col) => {
                    if !self.db.columns_dict(fk)?.contains_key(col) {
                        return Err(DbError::new(format!(
                            "table '{}' has no column {}",
                            fk, col
                        )));
                    }
                }
                None => {
                    let pks: Vec<Column> = self
                        .db
                        .columns(fk)?
                        .into_iter()
                        .filter(|c| c.is_pk != 0)
                        .collect();
                    if let Some(first) = pks.first() {
                        fk_col = Some(first.name.clone());
                        fk_col_type = Some(first.ty.clone());
                    } else {
                        fk_col = Some("rowid".to_string());
                        fk_col_type = Some("INTEGER".to_string());
                    }
                }
            }
        }
        let col_type = col_type.unwrap_or(ColType::Text);
        let not_null_sql = match not_null_default {
            Some(default) => format!(
                " NOT NULL DEFAULT {}",
                self.db.quote_default_value(default)?
            ),
            None => String::new(),
        };
        let sql = format!(
            "ALTER TABLE [{}] ADD COLUMN [{}] {}{};",
            self.name,
            col_name,
            fk_col_type.unwrap_or_else(|| col_type.sql().to_string()),
            not_null_sql
        );
        self.db.execute(&sql)?;
        if let Some(fk) = fk {
            self.add_foreign_key(col_name, Some(fk), fk_col.as_deref(), false)?;
        }
        Ok(())
    }

    pub fn add_missing_columns(&self, records: &[Record]) -> DbResult<()> {
        let needed = suggest_column_types(records);
        let current: Vec<String> = self
            .columns_dict()?
            .keys()
            .map(|c| c.to_lowercase())
            .collect();
        for (col_name, col_type) in needed {
            if !current.contains(&col_name.to_lowercase()) {
                self.add_column(&col_name, Some(col_type), None, None, None)?;
            }
        }
        Ok(())
    }

    pub fn guess_foreign_table(&self, column: &str) -> DbResult<String> {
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
        let existing: IndexMap<String, String> = self
            .db
            .table_names(false, false)?
            .into_iter()
            .map(|t| (t.to_lowercase(), t))
            .collect();
        for table in &possibilities {
            if let Some(found) = existing.get(table) {
                return Ok(found.clone());
            }
        }
        Err(DbError::new(format!(
            "No obvious foreign key table for column '{}' - tried {}",
            column,
            py_list_repr(&possibilities)
        )))
    }

    pub fn guess_foreign_column(&self, other_table: &str) -> DbResult<String> {
        let pks: Vec<Column> = self
            .db
            .columns(other_table)?
            .into_iter()
            .filter(|c| c.is_pk != 0)
            .collect();
        if pks.len() != 1 {
            return Err(DbError::new(format!(
                "Could not detect single primary key for table '{}'",
                other_table
            )));
        }
        Ok(pks[0].name.clone())
    }

    pub fn add_foreign_key(
        &self,
        column: &str,
        other_table: Option<&str>,
        other_column: Option<&str>,
        ignore: bool,
    ) -> DbResult<()> {
        if !self.columns_dict()?.contains_key(column) {
            return Err(DbError::new(format!("No such column: {}", column)));
        }
        let other_table = match other_table {
            Some(t) => t.to_string(),
            None => self.guess_foreign_table(column)?,
        };
        let other_column = match other_column {
            Some(c) => c.to_string(),
            None => self.guess_foreign_column(&other_table)?,
        };
        if other_column != "rowid"
            && !self
                .db
                .columns(&other_table)?
                .iter()
                .any(|c| c.name == other_column)
        {
            return Err(DbError::new(format!(
                "No such column: {}.{}",
                other_table, other_column
            )));
        }
        let existing = self.db.foreign_keys(&self.name)?;
        if existing.iter().any(|fk| {
            fk.column == column && fk.other_table == other_table && fk.other_column == other_column
        }) {
            if ignore {
                return Ok(());
            }
            return Err(DbError::new(format!(
                "Foreign key already exists for {} => {}.{}",
                column, other_table, other_column
            )));
        }
        add_foreign_keys(
            self.db,
            &[ForeignKey {
                table: self.name.clone(),
                column: column.to_string(),
                other_table,
                other_column,
            }],
        )
    }

    pub fn create_index(
        &self,
        columns: &[IndexColumn],
        index_name: Option<&str>,
        unique: bool,
        if_not_exists: bool,
        find_unique_name: bool,
        analyze: bool,
    ) -> DbResult<()> {
        let index_name = match index_name {
            Some(name) => name.to_string(),
            None => format!(
                "idx_{}_{}",
                self.name.replace(' ', "_"),
                columns
                    .iter()
                    .map(|c| c.name.clone())
                    .collect::<Vec<_>>()
                    .join("_")
            ),
        };
        let columns_sql = columns
            .iter()
            .map(|c| {
                if c.desc {
                    format!("[{}] desc", c.name)
                } else {
                    format!("[{}]", c.name)
                }
            })
            .collect::<Vec<_>>()
            .join(", ");

        let mut suffix: Option<u32> = None;
        let created_index_name;
        loop {
            let name = match suffix {
                Some(n) => format!("{}_{}", index_name, n),
                None => index_name.clone(),
            };
            let sql = format!(
                "CREATE {unique}INDEX {if_not_exists}[{index_name}]\n    ON [{table_name}] ({columns});",
                index_name = name,
                table_name = self.name,
                columns = columns_sql,
                unique = if unique { "UNIQUE " } else { "" },
                if_not_exists = if if_not_exists { "IF NOT EXISTS " } else { "" }
            );
            match self.db.execute(&sql) {
                Ok(()) => {
                    created_index_name = name;
                    break;
                }
                Err(err) => {
                    if find_unique_name
                        && err.message.starts_with("index ")
                        && err.message.ends_with(" already exists")
                    {
                        suffix = Some(suffix.map(|s| s + 1).unwrap_or(2));
                        continue;
                    }
                    return Err(err);
                }
            }
        }
        if analyze {
            self.db.analyze(Some(&created_index_name))?;
        }
        Ok(())
    }

    /// `Table.transform_sql`
    #[allow(clippy::too_many_arguments)]
    pub fn transform_sql(&self, spec: &TransformSpec) -> DbResult<Vec<String>> {
        let mut create_table_foreign_keys: Vec<ForeignKey> = Vec::new();
        for fk in self.db.foreign_keys(&self.name)? {
            if !spec.drop_foreign_keys.contains(&fk.column) {
                create_table_foreign_keys.push(ForeignKey {
                    table: fk.table,
                    column: spec.rename.get(&fk.column).cloned().unwrap_or(fk.column),
                    other_table: fk.other_table,
                    other_column: fk.other_column,
                });
            }
        }
        for fk in &spec.add_foreign_keys {
            create_table_foreign_keys.push(ForeignKey {
                table: self.name.clone(),
                column: spec
                    .rename
                    .get(&fk.column)
                    .cloned()
                    .unwrap_or_else(|| fk.column.clone()),
                other_table: fk.other_table.clone(),
                other_column: fk.other_column.clone(),
            });
        }

        let new_table_name = format!("{}_new_{}", self.name, random_suffix());
        let current_column_pairs = self.columns_dict()?;
        let mut new_column_pairs: IndexMap<String, ColType> = IndexMap::new();
        let mut copy_from_to: IndexMap<String, String> = IndexMap::new();
        for (name, _) in current_column_pairs.iter() {
            copy_from_to.insert(name.clone(), name.clone());
        }
        for (name, ty) in current_column_pairs.iter() {
            let ty = spec.types.get(name).copied().unwrap_or(*ty);
            if spec.drop.contains(name) {
                copy_from_to.shift_remove(name);
                continue;
            }
            let new_name = spec.rename.get(name).cloned().unwrap_or_else(|| name.clone());
            new_column_pairs.insert(new_name.clone(), ty);
            copy_from_to.insert(name.clone(), new_name);
        }

        let pk: Vec<String> = match &spec.pk {
            PkChange::Keep => self
                .columns()?
                .into_iter()
                .filter(|c| c.is_pk != 0)
                .map(|c| {
                    spec.rename
                        .get(&c.name)
                        .cloned()
                        .unwrap_or_else(|| c.name.clone())
                })
                .collect(),
            PkChange::None => Vec::new(),
            PkChange::Set(pks) => pks.clone(),
        };

        let mut create_table_not_null: IndexSet<String> = self
            .columns()?
            .into_iter()
            .filter(|c| c.notnull && !spec.drop.contains(&c.name))
            .map(|c| {
                spec.rename
                    .get(&c.name)
                    .cloned()
                    .unwrap_or_else(|| c.name.clone())
            })
            .collect();
        for (key, value) in &spec.not_null {
            let key = spec.rename.get(key).cloned().unwrap_or_else(|| key.clone());
            if !*value {
                create_table_not_null.shift_remove(&key);
            } else {
                create_table_not_null.insert(key);
            }
        }

        let mut create_table_defaults: IndexMap<String, String> = IndexMap::new();
        for column in self.columns()? {
            if let Some(default) = &column.default_value {
                if !spec.drop.contains(&column.name) {
                    let name = spec
                        .rename
                        .get(&column.name)
                        .cloned()
                        .unwrap_or_else(|| column.name.clone());
                    create_table_defaults.insert(name, default.clone());
                }
            }
        }
        for (column, value) in &spec.defaults {
            let name = spec
                .rename
                .get(column)
                .cloned()
                .unwrap_or_else(|| column.clone());
            match value {
                Some(v) => {
                    create_table_defaults.insert(name, v.clone());
                }
                None => {
                    create_table_defaults.shift_remove(&name);
                }
            }
        }

        let column_order: Vec<String> = spec
            .column_order
            .iter()
            .map(|c| spec.rename.get(c).cloned().unwrap_or_else(|| c.clone()))
            .collect();

        let new_table = Table::new(self.db, &new_table_name);
        let options = CreateOptions {
            pk,
            not_null: create_table_not_null,
            defaults: create_table_defaults,
            foreign_keys: create_table_foreign_keys,
            column_order,
            strict: self.is_strict()?,
            if_not_exists: false,
        };
        let mut sqls: Vec<String> = Vec::new();
        sqls.push(
            new_table
                .create_table_sql(&new_column_pairs, &options)?
                .trim()
                .to_string(),
        );

        let mut new_cols: Vec<String> = Vec::new();
        let mut old_cols: Vec<String> = Vec::new();
        for (from, to) in &copy_from_to {
            old_cols.push(from.clone());
            new_cols.push(to.clone());
        }
        if !new_cols.iter().any(|c| c == "rowid") {
            new_cols.insert(0, "rowid".to_string());
            old_cols.insert(0, "rowid".to_string());
        }
        sqls.push(format!(
            "INSERT INTO [{new_table}] ({new_cols})\n   SELECT {old_cols} FROM [{old_table}];",
            new_table = new_table_name,
            old_table = self.name,
            old_cols = old_cols
                .iter()
                .map(|c| format!("[{}]", c))
                .collect::<Vec<_>>()
                .join(", "),
            new_cols = new_cols
                .iter()
                .map(|c| format!("[{}]", c))
                .collect::<Vec<_>>()
                .join(", ")
        ));
        match &spec.keep_table {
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

        for index in self.db.indexes(&self.name)? {
            if index.origin == "pk" {
                continue;
            }
            let index_sql = self
                .db
                .scalar(
                    "SELECT sql FROM sqlite_master WHERE type = 'index' AND name = ?;",
                    &[Value::Text(index.name.clone())],
                )?
                .and_then(|v| v.as_str().map(|s| s.to_string()));
            let index_sql = match index_sql {
                Some(sql) => sql,
                None => {
                    return Err(DbError::new(format!(
                        "Index '{}' on table '{}' does not have a CREATE INDEX statement. \
                         You must manually drop this index prior to running this transformation \
                         and manually recreate the new index after running this transformation.",
                        index.name, self.name
                    )))
                }
            };
            if spec.keep_table.is_some() {
                sqls.push(format!("DROP INDEX IF EXISTS [{}];", index.name));
            }
            for col in &index.columns {
                if spec.rename.contains_key(col) || spec.drop.contains(col) {
                    return Err(DbError::new(format!(
                        "Index '{}' column '{}' is not in updated table '{}'. \
                         You must manually drop this index prior to running this transformation \
                         and manually recreate the new index after running this transformation. \
                         The original index sql statement is: `{}`. No changes have been applied to this table.",
                        index.name, col, self.name, index_sql
                    )));
                }
            }
            sqls.push(index_sql);
        }
        Ok(sqls)
    }

    pub fn transform(&self, spec: &TransformSpec) -> DbResult<()> {
        let sqls = self.transform_sql(spec)?;
        let pragma_foreign_keys_was_on = self
            .db
            .scalar("PRAGMA foreign_keys", &[])?
            .and_then(|v| v.as_i64())
            .unwrap_or(0)
            != 0;
        if pragma_foreign_keys_was_on {
            self.db.execute("PRAGMA foreign_keys=0;")?;
        }
        let result = (|| -> DbResult<()> {
            self.db.execute("BEGIN;")?;
            for sql in &sqls {
                if let Err(err) = self.db.execute(sql) {
                    let _ = self.db.execute("ROLLBACK;");
                    return Err(err);
                }
            }
            if pragma_foreign_keys_was_on {
                if let Err(err) = self.db.execute("PRAGMA foreign_key_check;") {
                    let _ = self.db.execute("ROLLBACK;");
                    return Err(err);
                }
            }
            self.db.execute("COMMIT;")
        })();
        if pragma_foreign_keys_was_on {
            self.db.execute("PRAGMA foreign_keys=1;")?;
        }
        result
    }

    /// `Table.insert_all`
    #[allow(clippy::too_many_arguments)]
    pub fn insert_all(&self, records: Vec<Record>, options: &InsertOptions) -> DbResult<()> {
        let records = fix_square_braces(records);
        if records.is_empty() {
            return Ok(());
        }
        let num_columns = records[0].len();
        if num_columns > SQLITE_MAX_VARS {
            return Err(DbError::new(format!(
                "Rows can have a maximum of {} columns",
                SQLITE_MAX_VARS
            )));
        }
        let batch_size = std::cmp::max(
            1,
            std::cmp::min(options.batch_size, SQLITE_MAX_VARS / num_columns.max(1)),
        );
        if options.truncate && self.exists()? {
            self.db.execute(&format!("DELETE FROM [{}];", self.name))?;
        }

        let mut all_columns: Vec<String> = Vec::new();
        let mut first = true;
        for chunk in records.chunks(batch_size) {
            if first {
                if !self.exists()? {
                    let mut column_types = suggest_column_types(chunk);
                    for (name, ty) in &options.columns {
                        column_types.insert(name.clone(), *ty);
                    }
                    let create_options = CreateOptions {
                        pk: options.pk.clone(),
                        not_null: options.not_null.clone(),
                        defaults: options.defaults.clone(),
                        foreign_keys: Vec::new(),
                        column_order: Vec::new(),
                        strict: options.strict,
                        if_not_exists: false,
                    };
                    self.create(&column_types, &create_options)?;
                }
                let mut set: Vec<String> = Vec::new();
                for record in chunk {
                    for key in record.keys() {
                        if !set.contains(key) {
                            set.push(key.clone());
                        }
                    }
                }
                set.sort();
                all_columns = set;
            } else {
                for record in chunk {
                    for key in record.keys() {
                        if !all_columns.contains(key) {
                            all_columns.push(key.clone());
                        }
                    }
                }
            }
            first = false;
            self.insert_chunk(chunk, &all_columns, options)?;
        }
        if options.analyze {
            self.db.analyze(Some(&self.name))?;
        }
        Ok(())
    }

    fn build_queries_and_params(
        &self,
        chunk: &[Record],
        all_columns: &[String],
        options: &InsertOptions,
    ) -> Vec<(String, Vec<Value>)> {
        let mut values: Vec<Vec<Value>> = Vec::new();
        for record in chunk {
            let mut record_values = Vec::with_capacity(all_columns.len());
            for key in all_columns {
                let value = record
                    .get(key)
                    .map(|v| v.to_sql_value())
                    .unwrap_or(Value::Null);
                record_values.push(value);
            }
            values.push(record_values);
        }

        let mut queries_and_params: Vec<(String, Vec<Value>)> = Vec::new();
        if options.upsert {
            let pks = &options.pk;
            for record_values in &values {
                let record: IndexMap<&String, &Value> =
                    all_columns.iter().zip(record_values.iter()).collect();
                let mut placeholders: Vec<String> = pks.clone();
                placeholders.extend(options.not_null.iter().cloned());
                let sql = format!(
                    "INSERT OR IGNORE INTO [{table}]({cols}) VALUES({placeholders});",
                    table = self.name,
                    cols = placeholders
                        .iter()
                        .map(|p| format!("[{}]", p))
                        .collect::<Vec<_>>()
                        .join(", "),
                    placeholders = placeholders
                        .iter()
                        .map(|_| "?".to_string())
                        .collect::<Vec<_>>()
                        .join(", ")
                );
                let mut params: Vec<Value> = pks
                    .iter()
                    .map(|pk| {
                        record
                            .get(pk)
                            .map(|v| (*v).clone())
                            .unwrap_or(Value::Null)
                    })
                    .collect();
                params.extend(
                    options
                        .not_null
                        .iter()
                        .map(|_| Value::Text(String::new())),
                );
                queries_and_params.push((sql, params));

                let set_cols: Vec<&String> =
                    all_columns.iter().filter(|c| !pks.contains(c)).collect();
                if !set_cols.is_empty() {
                    let sql2 = format!(
                        "UPDATE [{table}] SET {pairs} WHERE {wheres}",
                        table = self.name,
                        pairs = set_cols
                            .iter()
                            .map(|col| format!("[{}] = ?", col))
                            .collect::<Vec<_>>()
                            .join(", "),
                        wheres = pks
                            .iter()
                            .map(|pk| format!("[{}] = ?", pk))
                            .collect::<Vec<_>>()
                            .join(" AND ")
                    );
                    let mut params: Vec<Value> = set_cols
                        .iter()
                        .map(|col| {
                            record
                                .get(*col)
                                .map(|v| (*v).clone())
                                .unwrap_or(Value::Null)
                        })
                        .collect();
                    params.extend(pks.iter().map(|pk| {
                        record
                            .get(pk)
                            .map(|v| (*v).clone())
                            .unwrap_or(Value::Null)
                    }));
                    queries_and_params.push((sql2, params));
                }
            }
        } else {
            let or_what = if options.replace {
                "OR REPLACE "
            } else if options.ignore {
                "OR IGNORE "
            } else {
                ""
            };
            let row_placeholders = format!(
                "({})",
                all_columns
                    .iter()
                    .map(|_| "?".to_string())
                    .collect::<Vec<_>>()
                    .join(", ")
            );
            let sql = format!(
                "INSERT {or_what}INTO [{table}] ({columns}) VALUES {rows};",
                or_what = or_what,
                table = self.name,
                columns = all_columns
                    .iter()
                    .map(|c| format!("[{}]", c))
                    .collect::<Vec<_>>()
                    .join(", "),
                rows = std::iter::repeat(row_placeholders)
                    .take(chunk.len())
                    .collect::<Vec<_>>()
                    .join(", ")
            );
            let flat: Vec<Value> = values.into_iter().flatten().collect();
            queries_and_params.push((sql, flat));
        }
        queries_and_params
    }

    fn insert_chunk(
        &self,
        chunk: &[Record],
        all_columns: &[String],
        options: &InsertOptions,
    ) -> DbResult<()> {
        let queries_and_params = self.build_queries_and_params(chunk, all_columns, options);
        for (query, params) in queries_and_params {
            match self.execute_insert(&query, &params) {
                Ok(()) => {}
                Err(err) => {
                    if options.alter && err.message.contains(" column") {
                        self.add_missing_columns(chunk)?;
                        self.execute_insert(&query, &params)?;
                    } else if err.message == "too many SQL variables" {
                        let half = chunk.len() / 2;
                        self.insert_chunk(&chunk[..half], all_columns, options)?;
                        self.insert_chunk(&chunk[half..], all_columns, options)?;
                    } else {
                        return Err(err);
                    }
                }
            }
        }
        Ok(())
    }

    fn execute_insert(&self, query: &str, params: &[Value]) -> DbResult<()> {
        self.db.execute_with(query, params).map(|_| ())
    }

}

/// Which primary key a transform should end up with.
#[derive(Clone, Debug)]
pub enum PkChange {
    Keep,
    None,
    Set(Vec<String>),
}

#[derive(Clone)]
pub struct TransformSpec {
    pub types: IndexMap<String, ColType>,
    pub rename: IndexMap<String, String>,
    pub drop: IndexSet<String>,
    pub pk: PkChange,
    pub not_null: IndexMap<String, bool>,
    pub defaults: IndexMap<String, Option<String>>,
    pub drop_foreign_keys: Vec<String>,
    pub add_foreign_keys: Vec<ForeignKey>,
    pub column_order: Vec<String>,
    pub keep_table: Option<String>,
}

impl Default for TransformSpec {
    fn default() -> Self {
        TransformSpec {
            types: IndexMap::new(),
            rename: IndexMap::new(),
            drop: IndexSet::new(),
            pk: PkChange::Keep,
            not_null: IndexMap::new(),
            defaults: IndexMap::new(),
            drop_foreign_keys: Vec::new(),
            add_foreign_keys: Vec::new(),
            column_order: Vec::new(),
            keep_table: None,
        }
    }
}

#[derive(Clone)]
pub struct InsertOptions {
    pub pk: Vec<String>,
    pub batch_size: usize,
    pub alter: bool,
    pub ignore: bool,
    pub replace: bool,
    pub truncate: bool,
    pub upsert: bool,
    pub analyze: bool,
    pub strict: bool,
    pub not_null: IndexSet<String>,
    pub defaults: IndexMap<String, String>,
    pub columns: IndexMap<String, ColType>,
}

impl Default for InsertOptions {
    fn default() -> Self {
        InsertOptions {
            pk: Vec::new(),
            batch_size: 100,
            alter: false,
            ignore: false,
            replace: false,
            truncate: false,
            upsert: false,
            analyze: false,
            strict: false,
            not_null: IndexSet::new(),
            defaults: IndexMap::new(),
            columns: IndexMap::new(),
        }
    }
}

/// `db.add_foreign_keys(...)`
pub fn add_foreign_keys(db: &Database, foreign_keys: &[ForeignKey]) -> DbResult<()> {
    let mut to_create: Vec<ForeignKey> = Vec::new();
    for fk in foreign_keys {
        if !db.table_exists(&fk.table)? {
            if db.view_exists(&fk.table)? {
                return Err(DbError::new(format!(
                    "Must be a table, not a view: {}",
                    fk.table
                )));
            }
            return Err(DbError::new(format!("No such table: {}", fk.table)));
        }
        if !db.columns_dict(&fk.table)?.contains_key(&fk.column) {
            return Err(DbError::new(format!(
                "No such column: {} in {}",
                fk.column, fk.table
            )));
        }
        if !db.table_exists(&fk.other_table)? && !db.view_exists(&fk.other_table)? {
            return Err(DbError::new(format!(
                "No such other_table: {}",
                fk.other_table
            )));
        }
        if fk.other_column != "rowid"
            && !db
                .columns_dict(&fk.other_table)?
                .contains_key(&fk.other_column)
        {
            return Err(DbError::new(format!(
                "No such other_column: {} in {}",
                fk.other_column, fk.other_table
            )));
        }
        let existing = db.foreign_keys(&fk.table)?;
        if !existing.iter().any(|e| {
            e.column == fk.column
                && e.other_table == fk.other_table
                && e.other_column == fk.other_column
        }) {
            to_create.push(fk.clone());
        }
    }

    let mut by_table: IndexMap<String, Vec<ForeignKey>> = IndexMap::new();
    for fk in to_create {
        by_table.entry(fk.table.clone()).or_default().push(fk);
    }
    for (table, fks) in by_table {
        let spec = TransformSpec {
            add_foreign_keys: fks,
            ..Default::default()
        };
        Table::new(db, &table).transform(&spec)?;
    }
    db.vacuum()
}

/// `fix_square_braces` - column names cannot contain square brackets.
fn fix_square_braces(records: Vec<Record>) -> Vec<Record> {
    records
        .into_iter()
        .map(|record| {
            if record.keys().any(|k| k.contains('[') || k.contains(']')) {
                record
                    .into_iter()
                    .map(|(k, v)| (k.replace(['[', ']'], "_"), v))
                    .collect()
            } else {
                record
            }
        })
        .collect()
}

/// `os.urandom(6).hex()` - the suffix only needs to be unique.
pub fn random_suffix() -> String {
    use std::time::{SystemTime, UNIX_EPOCH};
    let nanos = SystemTime::now()
        .duration_since(UNIX_EPOCH)
        .map(|d| d.subsec_nanos() as u64 ^ d.as_secs())
        .unwrap_or(0);
    let pid = std::process::id() as u64;
    let mut state = nanos
        .wrapping_mul(6364136223846793005)
        .wrapping_add(pid.wrapping_mul(1442695040888963407));
    let mut out = String::new();
    for _ in 0..6 {
        state = state
            .wrapping_mul(6364136223846793005)
            .wrapping_add(1442695040888963407);
        out.push_str(&format!("{:02x}", (state >> 33) as u8));
    }
    out
}

/// Python's `repr()` of a list of strings.
fn py_list_repr(values: &[String]) -> String {
    format!(
        "[{}]",
        values
            .iter()
            .map(|v| crate::pytext::py_repr(v))
            .collect::<Vec<_>>()
            .join(", ")
    )
}

/// Python's `repr()` of the parameter list passed to `execute()`.
pub fn py_params_repr(values: &[Value]) -> String {
    format!(
        "[{}]",
        values
            .iter()
            .map(|v| match v {
                Value::Null => "None".to_string(),
                Value::Int(i) => i.to_string(),
                Value::Real(f) => crate::output::json::py_float_repr(*f),
                Value::Text(s) => crate::pytext::py_repr(s),
                Value::Blob(b) => format!("{:?}", b),
                Value::BigInt(digits) => digits.clone(),
            })
            .collect::<Vec<_>>()
            .join(", ")
    )
}

/// Parse `CREATE VIRTUAL TABLE ... USING xxx` out of a schema.
fn parse_virtual_table_using(schema: &str) -> Option<String> {
    let mut rest = schema.trim_start();
    for keyword in ["CREATE", "VIRTUAL", "TABLE"] {
        if rest.len() < keyword.len() || !rest[..keyword.len()].eq_ignore_ascii_case(keyword) {
            return None;
        }
        rest = rest[keyword.len()..].trim_start();
    }
    // Skip the (possibly quoted) table name.
    let mut chars = rest.char_indices();
    let (_, first) = chars.next()?;
    let end = match first {
        '\'' | '"' | '`' => {
            let close = first;
            let mut idx = None;
            let mut iter = rest.char_indices().skip(1).peekable();
            while let Some((i, c)) = iter.next() {
                if c == close {
                    if iter.peek().map(|(_, n)| *n) == Some(close) {
                        iter.next();
                        continue;
                    }
                    idx = Some(i + c.len_utf8());
                    break;
                }
            }
            idx?
        }
        '[' => rest.find(']')? + 1,
        _ => rest
            .find(|c: char| c.is_whitespace())
            .unwrap_or(rest.len()),
    };
    rest = rest[end..].trim_start();
    if rest.len() >= 13 && rest[..13].eq_ignore_ascii_case("IF NOT EXISTS") {
        rest = rest[13..].trim_start();
    }
    if rest.len() < 5 || !rest[..5].eq_ignore_ascii_case("USING") {
        return None;
    }
    rest = rest[5..].trim_start();
    let word: String = rest
        .chars()
        .take_while(|c| c.is_alphanumeric() || *c == '_')
        .collect();
    if word.is_empty() {
        None
    } else {
        Some(word.to_uppercase())
    }
}
