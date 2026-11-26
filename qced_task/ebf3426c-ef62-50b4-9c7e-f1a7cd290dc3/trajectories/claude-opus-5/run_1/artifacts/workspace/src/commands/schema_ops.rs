//! Commands that change the schema: creating and dropping tables, views and
//! indexes, foreign keys, `transform` and `extract`.

use indexmap::{IndexMap, IndexSet};

use crate::cli::parse::Matches;
use crate::cli::Error;
use crate::commands::common::{check_no_load_extension, echo, open_db};
use crate::db::table::{
    add_foreign_keys as db_add_foreign_keys, random_suffix, CreateOptions, IndexColumn, PkChange,
    Table, TransformSpec,
};
use crate::db::value::{ColType, Value};
use crate::db::{Database, DbResult, ErrKind, ForeignKey};

const VALID_COLUMN_TYPES: &str = "('INTEGER', 'TEXT', 'FLOAT', 'BLOB')";

pub fn create_database(matches: &Matches) -> Result<(), Error> {
    if matches.flag("init_spatialite") {
        return Err(crate::commands::common::unsupported("--init-spatialite"));
    }
    check_no_load_extension(matches)?;
    let db = open_db(matches.arg("path"))?;
    if matches.flag("enable_wal") {
        db.enable_wal()?;
    }
    db.vacuum()?;
    Ok(())
}

pub fn create_table(matches: &Matches) -> Result<(), Error> {
    check_no_load_extension(matches)?;
    let db = open_db(matches.arg("path"))?;
    let name = matches.arg("table").to_string();
    let columns = matches.args("columns");
    if columns.len() % 2 == 1 {
        return Err(Error::fail(
            "columns must be an even number of 'name' 'type' pairs",
        ));
    }
    let mut coltypes: IndexMap<String, ColType> = IndexMap::new();
    for pair in columns.chunks(2) {
        let ctype = match ColType::parse(&pair[1]) {
            Some(t) if is_valid_column_type(&pair[1]) => t,
            _ => {
                return Err(Error::fail(format!(
                    "column types must be one of {}",
                    VALID_COLUMN_TYPES
                )))
            }
        };
        coltypes.insert(pair[0].clone(), ctype);
    }

    let pks = matches.multi("pks");
    let ignore = matches.flag("ignore");
    let replace = matches.flag("replace");
    let transform = matches.flag("transform");
    let exists = db.table_exists(&name)?;
    if exists && !ignore && !replace && !transform {
        return Err(Error::fail(format!(
            "Table \"{}\" already exists. Use --replace to delete and replace it.",
            name
        )));
    }

    let not_null: IndexSet<String> = matches.multi("not_null").into_iter().collect();
    let mut defaults: IndexMap<String, String> = IndexMap::new();
    for pair in matches.multi_tuple("default") {
        defaults.insert(pair[0].clone(), pair[1].clone());
    }
    let mut foreign_keys: Vec<ForeignKey> = Vec::new();
    for triple in matches.multi_tuple("fk") {
        foreign_keys.push(ForeignKey {
            table: name.clone(),
            column: triple[0].clone(),
            other_table: triple[1].clone(),
            other_column: triple[2].clone(),
        });
    }

    let table = Table::new(&db, &name);
    if exists {
        if ignore {
            return Ok(());
        }
        if replace {
            table.drop(false)?;
        }
    }
    if transform && db.table_exists(&name)? {
        if !not_null.is_empty() {
            return Err(Error::fail(
                "not_null must be a dict or a set or None when transforming a table",
            ));
        }
        let existing_columns = table.columns_dict()?;
        let missing: Vec<(String, ColType)> = coltypes
            .iter()
            .filter(|(c, _)| !existing_columns.contains_key(*c))
            .map(|(c, t)| (c.clone(), *t))
            .collect();
        let columns_to_drop: IndexSet<String> = existing_columns
            .keys()
            .filter(|c| !coltypes.contains_key(*c))
            .cloned()
            .collect();
        for (col_name, col_type) in &missing {
            table.add_column(col_name, Some(*col_type), None, None, None)?;
        }
        // The original compares a dict of SQL type names against a dict of
        // Python types, so a transform is always performed here.
        let spec = TransformSpec {
            types: coltypes.clone(),
            drop: columns_to_drop,
            pk: pk_change(&pks),
            defaults: defaults
                .iter()
                .map(|(k, v)| (k.clone(), Some(v.clone())))
                .collect(),
            ..Default::default()
        };
        table.transform(&spec)?;
        return Ok(());
    }

    let options = CreateOptions {
        pk: pks,
        not_null,
        defaults,
        foreign_keys,
        column_order: Vec::new(),
        strict: matches.flag("strict"),
        if_not_exists: false,
    };
    table.create(&coltypes, &options)?;
    Ok(())
}

/// `create-table --transform` always passes the requested primary key, so an
/// empty `--pk` removes the existing one.
fn pk_change(pks: &[String]) -> PkChange {
    PkChange::Set(pks.to_vec())
}

fn is_valid_column_type(name: &str) -> bool {
    matches!(
        name.to_uppercase().as_str(),
        "INTEGER" | "TEXT" | "FLOAT" | "BLOB"
    )
}

/// `db[name].drop()` - a name that belongs to a view drops the view, which is
/// why `drop-table` can drop views and `drop-view` can drop tables.
fn drop_object(db: &Database, name: &str, ignore: bool) -> DbResult<()> {
    let sql = if db.view_exists(name)? {
        format!("DROP VIEW [{}]", name)
    } else {
        format!("DROP TABLE [{}]", name)
    };
    match db.execute(&sql) {
        Ok(()) => Ok(()),
        Err(err) if ignore && err.kind == ErrKind::Operational => Ok(()),
        Err(err) => Err(err),
    }
}

pub fn drop_table(matches: &Matches) -> Result<(), Error> {
    check_no_load_extension(matches)?;
    let db = open_db(matches.arg("path"))?;
    let name = matches.arg("table");
    match drop_object(&db, name, matches.flag("ignore")) {
        Ok(()) => Ok(()),
        Err(err) if err.kind == ErrKind::Operational => Err(Error::fail(format!(
            "Table \"{}\" does not exist",
            name
        ))),
        Err(err) => Err(err.into()),
    }
}

pub fn create_view(matches: &Matches) -> Result<(), Error> {
    check_no_load_extension(matches)?;
    let db = open_db(matches.arg("path"))?;
    let view = matches.arg("view");
    if db.view_exists(view)? {
        if matches.flag("ignore") {
            return Ok(());
        } else if matches.flag("replace") {
            db.execute(&format!("DROP VIEW [{}]", view))?;
        } else {
            return Err(Error::fail(format!(
                "View \"{}\" already exists. Use --replace to delete and replace it.",
                view
            )));
        }
    }
    db.create_view(view, matches.arg("select"))?;
    Ok(())
}

pub fn drop_view(matches: &Matches) -> Result<(), Error> {
    check_no_load_extension(matches)?;
    let db = open_db(matches.arg("path"))?;
    let view = matches.arg("view");
    match drop_object(&db, view, matches.flag("ignore")) {
        Ok(()) => Ok(()),
        Err(err) if err.kind == ErrKind::Operational => {
            Err(Error::fail(format!("View \"{}\" does not exist", view)))
        }
        Err(err) => Err(err.into()),
    }
}

pub fn create_index(matches: &Matches) -> Result<(), Error> {
    check_no_load_extension(matches)?;
    let db = open_db(matches.arg("path"))?;
    let table = Table::new(&db, matches.arg("table"));
    let columns: Vec<IndexColumn> = matches
        .args("column")
        .into_iter()
        .map(|col| match col.strip_prefix('-') {
            Some(name) => IndexColumn {
                name: name.to_string(),
                desc: true,
            },
            None => IndexColumn {
                name: col,
                desc: false,
            },
        })
        .collect();
    table.create_index(
        &columns,
        matches.opt("name"),
        matches.flag("unique"),
        matches.flag("if_not_exists"),
        false,
        matches.flag("analyze"),
    )?;
    Ok(())
}

pub fn add_column(matches: &Matches) -> Result<(), Error> {
    check_no_load_extension(matches)?;
    let db = open_db(matches.arg("path"))?;
    let table = Table::new(&db, matches.arg("table"));
    let col_type = matches.arg_opt("col_type").and_then(ColType::parse);
    match table.add_column(
        matches.arg("col_name"),
        col_type,
        matches.opt("fk"),
        matches.opt("fk_col"),
        matches.opt("not_null_default"),
    ) {
        Ok(()) => Ok(()),
        Err(err) if err.kind == ErrKind::Operational => {
            if matches.flag("ignore") {
                Ok(())
            } else {
                Err(Error::fail(err.message))
            }
        }
        Err(err) => Err(err.into()),
    }
}

pub fn add_foreign_key(matches: &Matches) -> Result<(), Error> {
    check_no_load_extension(matches)?;
    let db = open_db(matches.arg("path"))?;
    let table = Table::new(&db, matches.arg("table"));
    table.add_foreign_key(
        matches.arg("column"),
        matches.arg_opt("other_table"),
        matches.arg_opt("other_column"),
        matches.flag("ignore"),
    )?;
    Ok(())
}

pub fn add_foreign_keys(matches: &Matches) -> Result<(), Error> {
    check_no_load_extension(matches)?;
    let db = open_db(matches.arg("path"))?;
    let values = matches.args("foreign_key");
    if values.len() % 4 != 0 {
        return Err(Error::fail(
            "Each foreign key requires four values: table, column, other_table, other_column",
        ));
    }
    let fks: Vec<ForeignKey> = values
        .chunks(4)
        .map(|c| ForeignKey {
            table: c[0].clone(),
            column: c[1].clone(),
            other_table: c[2].clone(),
            other_column: c[3].clone(),
        })
        .collect();
    db_add_foreign_keys(&db, &fks)?;
    Ok(())
}

pub fn index_foreign_keys(matches: &Matches) -> Result<(), Error> {
    check_no_load_extension(matches)?;
    let db = open_db(matches.arg("path"))?;
    for table_name in db.table_names(false, false)? {
        let table = Table::new(&db, &table_name);
        let existing: Vec<String> = db
            .indexes(&table_name)?
            .into_iter()
            .filter(|i| i.columns.len() == 1)
            .map(|i| i.columns[0].clone())
            .collect();
        for fk in db.foreign_keys(&table_name)? {
            if !existing.contains(&fk.column) {
                table.create_index(
                    &[IndexColumn {
                        name: fk.column.clone(),
                        desc: false,
                    }],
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

pub fn rename_table(matches: &Matches) -> Result<(), Error> {
    check_no_load_extension(matches)?;
    let db = open_db(matches.arg("path"))?;
    let table = matches.arg("table");
    match db.rename_table(table, matches.arg("new_name")) {
        Ok(()) => Ok(()),
        Err(err) if err.kind == ErrKind::Operational => {
            if matches.flag("ignore") {
                Ok(())
            } else {
                Err(Error::fail(format!(
                    "Table \"{}\" could not be renamed. {}",
                    table, err.message
                )))
            }
        }
        Err(err) => Err(err.into()),
    }
}

pub fn duplicate(matches: &Matches) -> Result<(), Error> {
    check_no_load_extension(matches)?;
    let db = open_db(matches.arg("path"))?;
    let name = matches.arg("table");
    let table = Table::new(&db, name);
    if !table.exists()? {
        if matches.flag("ignore") {
            return Ok(());
        }
        return Err(Error::fail(format!("Table \"{}\" does not exist", name)));
    }
    db.execute(&format!(
        "CREATE TABLE [{}] AS SELECT * FROM [{}];",
        matches.arg("new_table"),
        name
    ))?;
    Ok(())
}

pub fn transform(matches: &Matches) -> Result<(), Error> {
    check_no_load_extension(matches)?;
    let db = open_db(matches.arg("path"))?;
    let table = Table::new(&db, matches.arg("table"));

    let mut types: IndexMap<String, ColType> = IndexMap::new();
    for pair in matches.multi_tuple("type") {
        match ColType::parse(&pair[1]) {
            Some(t) if is_valid_column_type(&pair[1]) => {
                types.insert(pair[0].clone(), t);
            }
            _ => {
                return Err(Error::fail(format!(
                    "column types must be one of {}",
                    VALID_COLUMN_TYPES
                )))
            }
        }
    }

    let mut not_null: IndexMap<String, bool> = IndexMap::new();
    for column in matches.multi("not_null") {
        not_null.insert(column, true);
    }
    for column in matches.multi("not_null_false") {
        not_null.insert(column, false);
    }

    let mut defaults: IndexMap<String, Option<String>> = IndexMap::new();
    for pair in matches.multi_tuple("default") {
        defaults.insert(pair[0].clone(), Some(pair[1].clone()));
    }
    for column in matches.multi("default_none") {
        defaults.insert(column, None);
    }

    let pk_values = matches.multi("pk");
    let pk = if !pk_values.is_empty() {
        PkChange::Set(pk_values)
    } else if matches.flag("pk_none") {
        PkChange::None
    } else {
        PkChange::Keep
    };

    let mut rename: IndexMap<String, String> = IndexMap::new();
    for pair in matches.multi_tuple("rename") {
        rename.insert(pair[0].clone(), pair[1].clone());
    }

    let add_fks: Vec<ForeignKey> = matches
        .multi_tuple("add_foreign_keys")
        .into_iter()
        .map(|t| ForeignKey {
            table: matches.arg("table").to_string(),
            column: t[0].clone(),
            other_table: t[1].clone(),
            other_column: t[2].clone(),
        })
        .collect();

    let spec = TransformSpec {
        types,
        rename,
        drop: matches.multi("drop").into_iter().collect(),
        pk,
        not_null,
        defaults,
        drop_foreign_keys: matches.multi("drop_foreign_keys"),
        add_foreign_keys: add_fks,
        column_order: matches.multi("column_order"),
        keep_table: None,
    };

    if matches.flag("sql") {
        for line in table.transform_sql(&spec)? {
            echo(&line);
        }
    } else {
        table.transform(&spec)?;
    }
    Ok(())
}

pub fn extract(matches: &Matches) -> Result<(), Error> {
    check_no_load_extension(matches)?;
    let db = open_db(matches.arg("path"))?;
    let table_name = matches.arg("table").to_string();
    let columns = matches.args("columns");
    let mut rename: IndexMap<String, String> = IndexMap::new();
    for pair in matches.multi_tuple("rename") {
        rename.insert(pair[0].clone(), pair[1].clone());
    }
    extract_columns(
        &db,
        &table_name,
        &columns,
        matches.opt("other_table"),
        matches.opt("fk_column"),
        &rename,
    )?;
    Ok(())
}

/// `Table.extract()`
fn extract_columns(
    db: &Database,
    table_name: &str,
    columns: &[String],
    other_table: Option<&str>,
    fk_column: Option<&str>,
    rename: &IndexMap<String, String>,
) -> DbResult<()> {
    let table = Table::new(db, table_name);
    let columns_dict = table.columns_dict()?;
    if !columns.iter().all(|c| columns_dict.contains_key(c)) {
        return Err(crate::db::DbError::new(format!(
            "Invalid columns {} for table with columns {}",
            py_tuple_repr(columns),
            py_list_repr(&columns_dict.keys().cloned().collect::<Vec<_>>())
        )));
    }
    let lookup_table_name = match other_table {
        Some(t) => t.to_string(),
        None => columns.join("_"),
    };
    let lookup_table = Table::new(db, &lookup_table_name);
    let fk_column = match fk_column {
        Some(c) => c.to_string(),
        None => format!("{}_id", lookup_table_name),
    };
    let magic_lookup_column = format!("{}_{}", fk_column, random_suffix());

    let lookup_columns_definition: IndexMap<String, ColType> = columns_dict
        .iter()
        .filter(|(col, _)| columns.contains(col))
        .map(|(col, typ)| {
            (
                rename.get(col).cloned().unwrap_or_else(|| col.clone()),
                *typ,
            )
        })
        .collect();

    if lookup_table.exists()? {
        let existing = lookup_table.columns_dict()?;
        let subset = lookup_columns_definition
            .iter()
            .all(|(k, v)| existing.get(k) == Some(v));
        if !subset {
            return Err(crate::db::DbError::new(format!(
                "Lookup table {} already exists but does not have columns {}",
                lookup_table_name,
                py_dict_repr(&lookup_columns_definition)
            )));
        }
    } else {
        let mut create_columns: IndexMap<String, ColType> = IndexMap::new();
        create_columns.insert("id".to_string(), ColType::Integer);
        for (k, v) in &lookup_columns_definition {
            create_columns.insert(k.clone(), *v);
        }
        let options = CreateOptions {
            pk: vec!["id".to_string()],
            ..Default::default()
        };
        lookup_table.create(&create_columns, &options)?;
    }

    let lookup_columns: Vec<String> = columns
        .iter()
        .map(|col| rename.get(col).cloned().unwrap_or_else(|| col.clone()))
        .collect();
    lookup_table.create_index(
        &lookup_columns
            .iter()
            .map(|c| IndexColumn {
                name: c.clone(),
                desc: false,
            })
            .collect::<Vec<_>>(),
        None,
        true,
        true,
        false,
        false,
    )?;
    db.execute(&format!(
        "INSERT OR IGNORE INTO [{lookup_table}] ({lookup_columns}) SELECT DISTINCT {table_cols} FROM [{table}]",
        lookup_table = lookup_table_name,
        lookup_columns = lookup_columns
            .iter()
            .map(|c| format!("[{}]", c))
            .collect::<Vec<_>>()
            .join(", "),
        table_cols = columns
            .iter()
            .map(|c| format!("[{}]", c))
            .collect::<Vec<_>>()
            .join(", "),
        table = table_name
    ))?;

    table.add_column(&magic_lookup_column, Some(ColType::Integer), None, None, None)?;

    let wheres: Vec<String> = columns
        .iter()
        .map(|column| {
            format!(
                "[{table}].[{column}] IS [{lookup_table}].[{lookup_column}]",
                table = table_name,
                lookup_table = lookup_table_name,
                column = column,
                lookup_column = rename.get(column).cloned().unwrap_or_else(|| column.clone())
            )
        })
        .collect();
    db.execute(&format!(
        "UPDATE [{table}] SET [{magic}] = (SELECT id FROM [{lookup_table}] WHERE {where_clause})",
        table = table_name,
        magic = magic_lookup_column,
        lookup_table = lookup_table_name,
        where_clause = wheres.join(" AND ")
    ))?;

    let mut column_order: Vec<String> = Vec::new();
    for c in table.columns()? {
        if columns.contains(&c.name) && !column_order.contains(&magic_lookup_column) {
            column_order.push(magic_lookup_column.clone());
        } else if c.name == magic_lookup_column {
            continue;
        } else {
            column_order.push(c.name.clone());
        }
    }

    let mut rename_magic: IndexMap<String, String> = IndexMap::new();
    rename_magic.insert(magic_lookup_column.clone(), fk_column.clone());
    let spec = TransformSpec {
        drop: columns.iter().cloned().collect(),
        rename: rename_magic,
        column_order,
        ..Default::default()
    };
    table.transform(&spec)?;

    table.add_foreign_key(&fk_column, Some(&lookup_table_name), Some("id"), false)?;
    Ok(())
}

fn py_list_repr(items: &[String]) -> String {
    format!(
        "[{}]",
        items
            .iter()
            .map(|i| crate::pytext::py_repr(i))
            .collect::<Vec<_>>()
            .join(", ")
    )
}

fn py_tuple_repr(items: &[String]) -> String {
    if items.len() == 1 {
        return format!("({},)", crate::pytext::py_repr(&items[0]));
    }
    format!(
        "({})",
        items
            .iter()
            .map(|i| crate::pytext::py_repr(i))
            .collect::<Vec<_>>()
            .join(", ")
    )
}

fn py_dict_repr(items: &IndexMap<String, ColType>) -> String {
    format!(
        "{{{}}}",
        items
            .iter()
            .map(|(k, v)| format!(
                "{}: {}",
                crate::pytext::py_repr(k),
                match v {
                    ColType::Integer => "<class 'int'>",
                    ColType::Float => "<class 'float'>",
                    ColType::Text => "<class 'str'>",
                    ColType::Blob => "<class 'bytes'>",
                }
            ))
            .collect::<Vec<_>>()
            .join(", ")
    )
}

pub fn vacuum(matches: &Matches) -> Result<(), Error> {
    let db = open_db(matches.arg("path"))?;
    db.vacuum()?;
    Ok(())
}

pub fn analyze(matches: &Matches) -> Result<(), Error> {
    let db = open_db(matches.arg("path"))?;
    let names = matches.args("names");
    if names.is_empty() {
        db.analyze(None)?;
    } else {
        for name in names {
            db.analyze(Some(&name))?;
        }
    }
    Ok(())
}

pub fn enable_wal(matches: &Matches) -> Result<(), Error> {
    check_no_load_extension(matches)?;
    for path in matches.args("path") {
        let db = open_db(&path)?;
        db.enable_wal()?;
    }
    Ok(())
}

pub fn disable_wal(matches: &Matches) -> Result<(), Error> {
    check_no_load_extension(matches)?;
    for path in matches.args("path") {
        let db = open_db(&path)?;
        db.disable_wal()?;
    }
    Ok(())
}

const COUNTS_TABLE_CREATE_SQL: &str = "CREATE TABLE IF NOT EXISTS [_counts](\n   [table] TEXT PRIMARY KEY,\n   count INTEGER DEFAULT 0\n);";

fn enable_counts_for(db: &Database, table: &str) -> DbResult<()> {
    let quoted = db.quote(table)?;
    let sql = format!(
        "{create_counts_table}\nCREATE TRIGGER IF NOT EXISTS [{table}_counts_insert] AFTER INSERT ON [{table}]\nBEGIN\n    INSERT OR REPLACE INTO [_counts]\n    VALUES (\n        {table_quoted},\n        COALESCE(\n            (SELECT count FROM [_counts] WHERE [table] = {table_quoted}),\n        0\n        ) + 1\n    );\nEND;\nCREATE TRIGGER IF NOT EXISTS [{table}_counts_delete] AFTER DELETE ON [{table}]\nBEGIN\n    INSERT OR REPLACE INTO [_counts]\n    VALUES (\n        {table_quoted},\n        COALESCE(\n            (SELECT count FROM [_counts] WHERE [table] = {table_quoted}),\n        0\n        ) - 1\n    );\nEND;\nINSERT OR REPLACE INTO _counts VALUES ({table_quoted}, (select count(*) from [{table}]));",
        create_counts_table = COUNTS_TABLE_CREATE_SQL,
        table = table,
        table_quoted = quoted
    );
    db.execute(&sql)
}

pub fn enable_counts(matches: &Matches) -> Result<(), Error> {
    check_no_load_extension(matches)?;
    let db = open_db(matches.arg("path"))?;
    let tables = matches.args("tables");
    if tables.is_empty() {
        db.execute(COUNTS_TABLE_CREATE_SQL)?;
        for name in db.table_names(false, false)? {
            let table = Table::new(&db, &name);
            if table.virtual_table_using()?.is_none() && name != "_counts" {
                enable_counts_for(&db, &name)?;
            }
        }
    } else {
        let mut bad: Vec<String> = Vec::new();
        for table in &tables {
            if !db.table_exists(table)? {
                bad.push(table.clone());
            }
        }
        if !bad.is_empty() {
            return Err(Error::fail(format!(
                "Invalid tables: {}",
                py_list_repr(&bad)
            )));
        }
        for table in &tables {
            enable_counts_for(&db, table)?;
        }
    }
    Ok(())
}

pub fn reset_counts(matches: &Matches) -> Result<(), Error> {
    check_no_load_extension(matches)?;
    let db = open_db(matches.arg("path"))?;
    let mut tables: Vec<String> = Vec::new();
    for name in db.table_names(false, false)? {
        let triggers = db.query(
            "select name from sqlite_master where type = 'trigger' and tbl_name = ?",
            &[Value::Text(name.clone())],
        )?;
        let names: Vec<String> = triggers
            .1
            .into_iter()
            .filter_map(|r| r[0].as_str().map(|s| s.to_string()))
            .collect();
        let wanted = [
            format!("{}_counts_insert", name),
            format!("{}_counts_delete", name),
        ];
        if wanted.iter().all(|w| names.contains(w)) {
            tables.push(name);
        }
    }
    db.execute(COUNTS_TABLE_CREATE_SQL)?;
    db.execute("delete from [_counts]")?;
    for table in tables {
        let count = Table::new(&db, &table).count()?;
        let quoted = db.quote(&table)?;
        db.execute(&format!(
            "INSERT INTO [_counts] ([count], [table]) VALUES ({}, {});",
            count, quoted
        ))?;
    }
    Ok(())
}
