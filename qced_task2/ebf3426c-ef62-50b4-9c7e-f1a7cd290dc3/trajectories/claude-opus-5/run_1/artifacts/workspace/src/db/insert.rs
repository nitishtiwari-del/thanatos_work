//! Row insertion, ported from `Table.insert_all` and its helpers.

use super::create::{CreateOptions, NewForeignKey};
use super::{Error, Result, Table, Value, SQLITE_MAX_VARS};
use indexmap::{IndexMap, IndexSet};
use std::collections::BTreeSet;

/// The Python type a value had before it reached SQLite. The original derives
/// column types from these, and distinguishes `bool` from `int`.
#[derive(Clone, Copy, Debug, PartialEq, Eq, PartialOrd, Ord)]
pub enum PyType {
    None,
    Bool,
    Int,
    Float,
    Str,
    Bytes,
}

/// One value of one record.
#[derive(Clone, Debug)]
pub struct Cell {
    pub value: Value,
    pub pytype: PyType,
}

impl Cell {
    pub fn text(s: impl Into<String>) -> Cell {
        Cell {
            value: Value::Text(s.into()),
            pytype: PyType::Str,
        }
    }
    pub fn null() -> Cell {
        Cell {
            value: Value::Null,
            pytype: PyType::None,
        }
    }
    pub fn int(i: i64) -> Cell {
        Cell {
            value: Value::Int(i),
            pytype: PyType::Int,
        }
    }
    pub fn blob(b: Vec<u8>) -> Cell {
        Cell {
            value: Value::Blob(b),
            pytype: PyType::Bytes,
        }
    }
}

/// A record to insert: an ordered mapping of column name to value.
pub type Record = IndexMap<String, Cell>;

/// `sqlite_utils.utils.types_for_column_types` for a single column.
fn type_for_types(types: &BTreeSet<PyType>) -> &'static str {
    let mut types = types.clone();
    if types.len() > 1 {
        types.remove(&PyType::None);
    }
    if types.len() == 1 {
        return match types.iter().next().unwrap() {
            PyType::None => "TEXT",
            PyType::Bool | PyType::Int => "INTEGER",
            PyType::Float => "FLOAT",
            PyType::Str => "TEXT",
            PyType::Bytes => "BLOB",
        };
    }
    let subset_of = |allowed: &[PyType]| types.iter().all(|t| allowed.contains(t));
    if subset_of(&[PyType::Int, PyType::Bool]) {
        return "INTEGER";
    }
    if subset_of(&[PyType::Int, PyType::Float, PyType::Bool]) {
        return "FLOAT";
    }
    if subset_of(&[PyType::Bytes, PyType::Str]) {
        return "BLOB";
    }
    "TEXT"
}

/// `sqlite_utils.utils.suggest_column_types`.
pub fn suggest_column_types(records: &[Record]) -> IndexMap<String, String> {
    let mut all: IndexMap<String, BTreeSet<PyType>> = IndexMap::new();
    for record in records {
        for (key, cell) in record {
            all.entry(key.clone()).or_default().insert(cell.pytype);
        }
    }
    all.into_iter()
        .map(|(k, types)| (k, type_for_types(&types).to_string()))
        .collect()
}

/// `fix_square_braces`: `[` and `]` cannot appear in column names.
pub fn fix_square_braces(records: Vec<Record>) -> Vec<Record> {
    records
        .into_iter()
        .map(|record| {
            if record.keys().any(|k| k.contains('[') || k.contains(']')) {
                record
                    .into_iter()
                    .map(|(k, v)| (k.replace('[', "_").replace(']', "_"), v))
                    .collect()
            } else {
                record
            }
        })
        .collect()
}

/// Options for `Table.insert_all`.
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
    pub defaults: IndexMap<String, Option<String>>,
    pub foreign_keys: Vec<NewForeignKey>,
    /// Column types that override the detected ones.
    pub columns: IndexMap<String, String>,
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
            foreign_keys: Vec::new(),
            columns: IndexMap::new(),
        }
    }
}

impl Table<'_> {
    /// `Table.insert_all`.
    pub fn insert_all(&self, records: Vec<Record>, options: &InsertOptions) -> Result<()> {
        let records = fix_square_braces(records);
        let first_record = match records.first() {
            Some(r) => r,
            None => return Ok(()),
        };
        let num_columns = first_record.len();
        if num_columns > SQLITE_MAX_VARS {
            return Err(Error::new(format!(
                "Rows can have a maximum of {} columns",
                SQLITE_MAX_VARS
            )));
        }
        if num_columns == 0 {
            // The original divides by the column count here and so fails
            // before it creates the table.
            return Err(Error::new("Rows must have at least one column"));
        }
        let batch_size = options
            .batch_size
            .min(SQLITE_MAX_VARS / num_columns)
            .max(1);

        if options.truncate && self.exists()? {
            self.db
                .execute(&format!("DELETE FROM [{}];", self.name))?;
        }

        let mut all_columns: Vec<String> = Vec::new();
        let mut first = true;
        for chunk in records.chunks(batch_size) {
            if first {
                if !self.exists()? {
                    let mut column_types = suggest_column_types(chunk);
                    for (k, v) in &options.columns {
                        column_types.insert(k.clone(), v.clone());
                    }
                    let create = CreateOptions {
                        pk: options.pk.clone(),
                        foreign_keys: options.foreign_keys.clone(),
                        column_order: None,
                        not_null: options.not_null.clone(),
                        defaults: options.defaults.clone(),
                        if_not_exists: false,
                        strict: options.strict,
                    };
                    self.db.create_table(&self.name, &column_types, &create)?;
                }
                // The original sorts the first chunk's columns alphabetically.
                let mut names: Vec<String> = chunk
                    .iter()
                    .flat_map(|r| r.keys().cloned())
                    .collect::<IndexSet<String>>()
                    .into_iter()
                    .collect();
                names.sort();
                all_columns = names;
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
            self.analyze()?;
        }
        Ok(())
    }

    fn insert_chunk(
        &self,
        chunk: &[Record],
        all_columns: &[String],
        options: &InsertOptions,
    ) -> Result<()> {
        let queries = build_insert_queries(&self.name, chunk, all_columns, options);
        for (query, params) in &queries {
            match self.db.execute_one(query, params) {
                Ok(_) => {}
                Err(e) => {
                    if options.alter && e.message.contains(" column") {
                        self.add_missing_columns(chunk)?;
                        self.db.execute_one(query, params)?;
                    } else if e.message == "too many SQL variables" && chunk.len() > 1 {
                        let mid = chunk.len() / 2;
                        self.insert_chunk(&chunk[..mid], all_columns, options)?;
                        self.insert_chunk(&chunk[mid..], all_columns, options)?;
                        return Ok(());
                    } else {
                        return Err(e);
                    }
                }
            }
        }
        Ok(())
    }

    /// `Table.add_missing_columns`.
    pub fn add_missing_columns(&self, records: &[Record]) -> Result<()> {
        let needed = suggest_column_types(records);
        let current: Vec<String> = self
            .columns_dict()?
            .keys()
            .map(|c| c.to_lowercase())
            .collect();
        for (name, ctype) in needed {
            if !current.contains(&name.to_lowercase()) {
                self.add_column(&name, Some(&ctype), None, None, None)?;
            }
        }
        Ok(())
    }
}

/// `Table.build_insert_queries_and_params`.
fn build_insert_queries(
    table: &str,
    chunk: &[Record],
    all_columns: &[String],
    options: &InsertOptions,
) -> Vec<(String, Vec<Value>)> {
    let values: Vec<Vec<Value>> = chunk
        .iter()
        .map(|record| {
            all_columns
                .iter()
                .map(|key| {
                    record
                        .get(key)
                        .map(|c| c.value.clone())
                        .unwrap_or(Value::Null)
                })
                .collect()
        })
        .collect();

    if options.upsert {
        let pks = &options.pk;
        let mut out: Vec<(String, Vec<Value>)> = Vec::new();
        for record_values in &values {
            let lookup: IndexMap<&String, &Value> =
                all_columns.iter().zip(record_values.iter()).collect();
            let mut placeholders: Vec<String> = pks.clone();
            // Not-null columns must be populated too, or `INSERT OR IGNORE`
            // would silently skip the row.
            placeholders.extend(options.not_null.iter().cloned());
            let sql = format!(
                "INSERT OR IGNORE INTO [{}]({}) VALUES({});",
                table,
                placeholders
                    .iter()
                    .map(|p| format!("[{}]", p))
                    .collect::<Vec<_>>()
                    .join(", "),
                placeholders
                    .iter()
                    .map(|_| "?")
                    .collect::<Vec<_>>()
                    .join(", ")
            );
            let mut params: Vec<Value> = pks
                .iter()
                .map(|p| lookup.get(p).map(|v| (*v).clone()).unwrap_or(Value::Null))
                .collect();
            for _ in options.not_null.iter() {
                params.push(Value::Text(String::new()));
            }
            out.push((sql, params));
            let set_cols: Vec<&String> =
                all_columns.iter().filter(|c| !pks.contains(c)).collect();
            if !set_cols.is_empty() {
                let sql2 = format!(
                    "UPDATE [{}] SET {} WHERE {}",
                    table,
                    set_cols
                        .iter()
                        .map(|c| format!("[{}] = ?", c))
                        .collect::<Vec<_>>()
                        .join(", "),
                    pks.iter()
                        .map(|p| format!("[{}] = ?", p))
                        .collect::<Vec<_>>()
                        .join(" AND ")
                );
                let mut params2: Vec<Value> = set_cols
                    .iter()
                    .map(|c| lookup.get(*c).map(|v| (*v).clone()).unwrap_or(Value::Null))
                    .collect();
                params2.extend(
                    pks.iter()
                        .map(|p| lookup.get(p).map(|v| (*v).clone()).unwrap_or(Value::Null)),
                );
                out.push((sql2, params2));
            }
        }
        return out;
    }

    let or_what = if options.replace {
        "OR REPLACE "
    } else if options.ignore {
        "OR IGNORE "
    } else {
        ""
    };
    let row_placeholders = format!(
        "({})",
        all_columns.iter().map(|_| "?").collect::<Vec<_>>().join(", ")
    );
    let sql = format!(
        "INSERT {}INTO [{}] ({}) VALUES {};",
        or_what,
        table,
        all_columns
            .iter()
            .map(|c| format!("[{}]", c))
            .collect::<Vec<_>>()
            .join(", "),
        chunk
            .iter()
            .map(|_| row_placeholders.clone())
            .collect::<Vec<_>>()
            .join(", ")
    );
    let flat: Vec<Value> = values.into_iter().flatten().collect();
    vec![(sql, flat)]
}

#[cfg(test)]
mod tests {
    use super::*;

    fn types(values: &[PyType]) -> &'static str {
        let set: BTreeSet<PyType> = values.iter().copied().collect();
        type_for_types(&set)
    }

    #[test]
    fn column_types_match_the_original() {
        assert_eq!(types(&[PyType::None]), "TEXT");
        assert_eq!(types(&[PyType::Bool]), "INTEGER");
        assert_eq!(types(&[PyType::Int, PyType::None]), "INTEGER");
        assert_eq!(types(&[PyType::Int, PyType::Float]), "FLOAT");
        assert_eq!(types(&[PyType::Bytes, PyType::Str]), "BLOB");
        assert_eq!(types(&[PyType::Int, PyType::Str]), "TEXT");
    }

    #[test]
    fn square_braces_are_replaced() {
        let mut record = Record::new();
        record.insert("a[b]".to_string(), Cell::int(1));
        let fixed = fix_square_braces(vec![record]);
        assert!(fixed[0].contains_key("a_b_"));
    }
}
