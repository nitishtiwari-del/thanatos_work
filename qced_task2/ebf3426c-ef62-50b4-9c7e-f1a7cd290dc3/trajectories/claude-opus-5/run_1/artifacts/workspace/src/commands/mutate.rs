//! Commands that change the schema of a database.

use super::{click, echo_lines, open_db, reject_load_extension};
use crate::cli::{CliError, CliResult, Matches};
use crate::db::create::{CreateOptions, NewForeignKey};
use crate::db::transform::{PkChange, TransformOptions};
use crate::db::Database;
use indexmap::{IndexMap, IndexSet};

/// `VALID_COLUMN_TYPES`, as the original renders it in its error message.
const VALID_COLUMN_TYPES_REPR: &str = "('INTEGER', 'TEXT', 'FLOAT', 'BLOB')";

fn valid_column_type(value: &str) -> Option<&'static str> {
    match value.to_uppercase().as_str() {
        "INTEGER" => Some("INTEGER"),
        "TEXT" => Some("TEXT"),
        "FLOAT" => Some("FLOAT"),
        "BLOB" => Some("BLOB"),
        _ => None,
    }
}

pub fn create_database(m: &Matches) -> CliResult<()> {
    if m.flag("init_spatialite") {
        return Err(CliError::exception(
            "--init-spatialite requires the SpatiaLite extension, which this build cannot load",
        ));
    }
    reject_load_extension(m)?;
    let db = open_db(m.arg("path").unwrap_or_default())?;
    if m.flag("enable_wal") {
        db.enable_wal().map_err(click)?;
    }
    db.vacuum().map_err(click)
}

pub fn create_table(m: &Matches) -> CliResult<()> {
    reject_load_extension(m)?;
    let db = open_db(m.arg("path").unwrap_or_default())?;
    let table = m.arg("table").unwrap_or_default();
    let columns = m.arg_list("columns");
    if columns.len() % 2 == 1 {
        return Err(CliError::exception(
            "columns must be an even number of 'name' 'type' pairs",
        ));
    }
    let mut coltypes: IndexMap<String, String> = IndexMap::new();
    for pair in columns.chunks(2) {
        let ctype = valid_column_type(pair[1]).ok_or_else(|| {
            CliError::exception(format!(
                "column types must be one of {}",
                VALID_COLUMN_TYPES_REPR
            ))
        })?;
        coltypes.insert(pair[0].to_string(), ctype.to_string());
    }
    let pks: Vec<String> = m.values("pks").iter().map(|s| s.to_string()).collect();
    let not_null: IndexSet<String> = m.values("not_null").iter().map(|s| s.to_string()).collect();
    let mut defaults: IndexMap<String, Option<String>> = IndexMap::new();
    for pair in m.tuples("default") {
        defaults.insert(pair[0].clone(), Some(pair[1].clone()));
    }
    let foreign_keys: Vec<NewForeignKey> = m
        .tuples("fk")
        .into_iter()
        .map(|t| NewForeignKey {
            column: t[0].clone(),
            other_table: t[1].clone(),
            other_column: t[2].clone(),
        })
        .collect();

    let ignore = m.flag("ignore");
    let replace = m.flag("replace");
    let transform_existing = m.flag("transform");
    let exists = db.table(table).exists().map_err(click)?;
    if exists && !ignore && !replace && !transform_existing {
        return Err(CliError::exception(format!(
            "Table \"{}\" already exists. Use --replace to delete and replace it.",
            table
        )));
    }
    if exists {
        if ignore {
            return Ok(());
        }
        if replace {
            db.table(table).drop(false).map_err(click)?;
        }
    }
    if transform_existing && db.table(table).exists().map_err(click)? {
        return transform_to_match(&db, table, &coltypes, &pks, &not_null, &defaults);
    }
    let options = CreateOptions {
        pk: pks,
        foreign_keys,
        column_order: None,
        not_null,
        defaults,
        if_not_exists: false,
        strict: m.flag("strict"),
    };
    db.create_table(table, &coltypes, &options).map_err(click)
}

/// The `transform=True` branch of `Database.create_table`.
fn transform_to_match(
    db: &Database,
    name: &str,
    columns: &IndexMap<String, String>,
    pk: &[String],
    not_null: &IndexSet<String>,
    defaults: &IndexMap<String, Option<String>>,
) -> CliResult<()> {
    let table = db.table(name);
    let existing_columns = table.columns_dict().map_err(click)?;
    let missing: Vec<(String, String)> = columns
        .iter()
        .filter(|(k, _)| !existing_columns.contains_key(*k))
        .map(|(k, v)| (k.clone(), v.clone()))
        .collect();
    let columns_to_drop: Vec<String> = existing_columns
        .keys()
        .filter(|c| !columns.contains_key(*c))
        .cloned()
        .collect();
    for (col_name, col_type) in &missing {
        table
            .add_column(col_name, Some(col_type), None, None, None)
            .map_err(click)?;
    }
    let mut should_transform =
        !missing.is_empty() || !columns_to_drop.is_empty() || *columns != existing_columns;
    let current_pks = table.pks().map_err(click)?;
    if !pk.is_empty() && current_pks != pk {
        should_transform = true;
    }
    let current_not_null: IndexSet<String> = table
        .columns()
        .map_err(click)?
        .into_iter()
        .filter(|c| c.notnull)
        .map(|c| c.name)
        .collect();
    if current_not_null != *not_null {
        should_transform = true;
    }
    let current_defaults = table.default_values().map_err(click)?;
    let wanted_defaults: IndexMap<String, String> = defaults
        .iter()
        .filter_map(|(k, v)| v.clone().map(|v| (k.clone(), v)))
        .collect();
    if !defaults.is_empty() && wanted_defaults != current_defaults {
        should_transform = true;
    }
    if should_transform {
        let options = TransformOptions {
            types: columns.clone(),
            drop: columns_to_drop.into_iter().collect(),
            not_null: not_null.iter().map(|c| (c.clone(), true)).collect(),
            defaults: Some(defaults.clone()),
            pk: if pk.is_empty() {
                PkChange::Keep
            } else {
                PkChange::Set(pk.to_vec())
            },
            ..Default::default()
        };
        table.transform(&options).map_err(click)?;
    }
    Ok(())
}

pub fn create_index(m: &Matches) -> CliResult<()> {
    reject_load_extension(m)?;
    let db = open_db(m.arg("path").unwrap_or_default())?;
    // A leading `-` marks a descending column.
    let columns: Vec<(String, bool)> = m
        .arg_list("column")
        .iter()
        .map(|c| match c.strip_prefix('-') {
            Some(rest) => (rest.to_string(), true),
            None => (c.to_string(), false),
        })
        .collect();
    db.table(m.arg("table").unwrap_or_default())
        .create_index(
            &columns,
            m.value("name"),
            m.flag("unique"),
            m.flag("if_not_exists"),
            false,
            m.flag("analyze"),
        )
        .map_err(click)
}

pub fn create_view(m: &Matches) -> CliResult<()> {
    reject_load_extension(m)?;
    let db = open_db(m.arg("path").unwrap_or_default())?;
    let view = m.arg("view").unwrap_or_default();
    if db.view_names().map_err(click)?.contains(&view.to_string()) {
        if m.flag("ignore") {
            return Ok(());
        }
        if m.flag("replace") {
            db.table(view).drop_view(false).map_err(click)?;
        } else {
            return Err(CliError::exception(format!(
                "View \"{}\" already exists. Use --replace to delete and replace it.",
                view
            )));
        }
    }
    db.create_view(view, m.arg("select").unwrap_or_default())
        .map_err(click)
}

pub fn drop_table(m: &Matches) -> CliResult<()> {
    reject_load_extension(m)?;
    let db = open_db(m.arg("path").unwrap_or_default())?;
    let table = m.arg("table").unwrap_or_default();
    db.table(table).drop(m.flag("ignore")).map_err(|_| {
        CliError::exception(format!("Table \"{}\" does not exist", table))
    })
}

pub fn drop_view(m: &Matches) -> CliResult<()> {
    reject_load_extension(m)?;
    let db = open_db(m.arg("path").unwrap_or_default())?;
    let view = m.arg("view").unwrap_or_default();
    db.table(view).drop_view(m.flag("ignore")).map_err(|_| {
        CliError::exception(format!("View \"{}\" does not exist", view))
    })
}

pub fn duplicate(m: &Matches) -> CliResult<()> {
    reject_load_extension(m)?;
    let db = open_db(m.arg("path").unwrap_or_default())?;
    let table = m.arg("table").unwrap_or_default();
    if !db.table(table).exists().map_err(click)? {
        if m.flag("ignore") {
            return Ok(());
        }
        return Err(CliError::exception(format!(
            "Table \"{}\" does not exist",
            table
        )));
    }
    db.table(table)
        .duplicate(m.arg("new_table").unwrap_or_default())
        .map_err(click)
}

pub fn rename_table(m: &Matches) -> CliResult<()> {
    reject_load_extension(m)?;
    let db = open_db(m.arg("path").unwrap_or_default())?;
    let table = m.arg("table").unwrap_or_default();
    match db.rename_table(table, m.arg("new_name").unwrap_or_default()) {
        Ok(()) => Ok(()),
        Err(e) => {
            if m.flag("ignore") {
                Ok(())
            } else {
                Err(CliError::exception(format!(
                    "Table \"{}\" could not be renamed. {}",
                    table, e.message
                )))
            }
        }
    }
}

pub fn add_column(m: &Matches) -> CliResult<()> {
    reject_load_extension(m)?;
    let db = open_db(m.arg("path").unwrap_or_default())?;
    let col_type = m.arg("col_type");
    let result = db.table(m.arg("table").unwrap_or_default()).add_column(
        m.arg("col_name").unwrap_or_default(),
        col_type,
        m.value("fk"),
        m.value("fk_col"),
        m.value("not_null_default"),
    );
    match result {
        Ok(()) => Ok(()),
        Err(e) => {
            if m.flag("ignore") {
                Ok(())
            } else {
                Err(CliError::exception(e.message))
            }
        }
    }
}

pub fn add_foreign_key(m: &Matches) -> CliResult<()> {
    reject_load_extension(m)?;
    let db = open_db(m.arg("path").unwrap_or_default())?;
    db.table(m.arg("table").unwrap_or_default())
        .add_foreign_key(
            m.arg("column").unwrap_or_default(),
            m.arg("other_table"),
            m.arg("other_column"),
            m.flag("ignore"),
        )
        .map_err(click)
}

pub fn add_foreign_keys(m: &Matches) -> CliResult<()> {
    reject_load_extension(m)?;
    let db = open_db(m.arg("path").unwrap_or_default())?;
    let values = m.arg_list("foreign_key");
    if values.len() % 4 != 0 {
        return Err(CliError::exception(
            "Each foreign key requires four values: table, column, other_table, other_column",
        ));
    }
    let tuples: Vec<(String, String, String, String)> = values
        .chunks(4)
        .map(|c| {
            (
                c[0].to_string(),
                c[1].to_string(),
                c[2].to_string(),
                c[3].to_string(),
            )
        })
        .collect();
    db.add_foreign_keys(&tuples).map_err(click)
}

pub fn transform(m: &Matches) -> CliResult<()> {
    reject_load_extension(m)?;
    let db = open_db(m.arg("path").unwrap_or_default())?;
    let mut types: IndexMap<String, String> = IndexMap::new();
    for pair in m.tuples("type") {
        let ctype = valid_column_type(&pair[1]).ok_or_else(|| {
            CliError::exception(format!(
                "column types must be one of {}",
                VALID_COLUMN_TYPES_REPR
            ))
        })?;
        types.insert(pair[0].clone(), ctype.to_string());
    }
    let mut not_null: IndexMap<String, bool> = IndexMap::new();
    for column in m.values("not_null") {
        not_null.insert(column.to_string(), true);
    }
    for column in m.values("not_null_false") {
        not_null.insert(column.to_string(), false);
    }
    let mut defaults: IndexMap<String, Option<String>> = IndexMap::new();
    for pair in m.tuples("default") {
        defaults.insert(pair[0].clone(), Some(pair[1].clone()));
    }
    for column in m.values("default_none") {
        defaults.insert(column.to_string(), None);
    }
    let pk_values: Vec<String> = m.values("pk").iter().map(|s| s.to_string()).collect();
    let pk = if !pk_values.is_empty() {
        PkChange::Set(pk_values)
    } else if m.flag("pk_none") {
        PkChange::Remove
    } else {
        PkChange::Keep
    };
    let column_order: Vec<String> = m
        .values("column_order")
        .iter()
        .map(|s| s.to_string())
        .collect();
    let drop_foreign_keys: Vec<String> = m
        .values("drop_foreign_keys")
        .iter()
        .map(|s| s.to_string())
        .collect();
    let add_foreign_keys: Vec<(String, String, String)> = m
        .tuples("add_foreign_keys")
        .into_iter()
        .map(|t| (t[0].clone(), t[1].clone(), t[2].clone()))
        .collect();
    let options = TransformOptions {
        types,
        rename: m
            .tuples("rename")
            .into_iter()
            .map(|t| (t[0].clone(), t[1].clone()))
            .collect(),
        drop: m.values("drop").iter().map(|s| s.to_string()).collect(),
        pk,
        not_null,
        defaults: Some(defaults),
        drop_foreign_keys: if drop_foreign_keys.is_empty() {
            None
        } else {
            Some(drop_foreign_keys)
        },
        add_foreign_keys: if add_foreign_keys.is_empty() {
            None
        } else {
            Some(add_foreign_keys)
        },
        column_order: if column_order.is_empty() {
            None
        } else {
            Some(column_order)
        },
        tmp_suffix: None,
        keep_table: None,
    };
    let table = db.table(m.arg("table").unwrap_or_default());
    if m.flag("sql") {
        echo_lines(&table.transform_sql(&options).map_err(click)?);
        Ok(())
    } else {
        table.transform(&options).map_err(click)
    }
}

pub fn extract(m: &Matches) -> CliResult<()> {
    reject_load_extension(m)?;
    let db = open_db(m.arg("path").unwrap_or_default())?;
    let columns: Vec<String> = m
        .arg_list("columns")
        .iter()
        .map(|s| s.to_string())
        .collect();
    let rename: IndexMap<String, String> = m
        .tuples("rename")
        .into_iter()
        .map(|t| (t[0].clone(), t[1].clone()))
        .collect();
    db.table(m.arg("table").unwrap_or_default())
        .extract(
            &columns,
            m.value("other_table"),
            m.value("fk_column"),
            &rename,
        )
        .map_err(click)
}

pub fn enable_fts(m: &Matches) -> CliResult<()> {
    reject_load_extension(m)?;
    let fts4 = m.flag("fts4");
    let fts5 = m.flag("fts5");
    if fts4 && fts5 {
        eprintln!("Can only use one of --fts4 or --fts5");
        return Ok(());
    }
    let fts_version = if fts4 { "FTS4" } else { "FTS5" };
    let db = open_db(m.arg("path").unwrap_or_default())?;
    let columns: Vec<String> = m.arg_list("column").iter().map(|s| s.to_string()).collect();
    db.table(m.arg("table").unwrap_or_default())
        .enable_fts(
            &columns,
            fts_version,
            m.flag("create_triggers"),
            m.value("tokenize"),
            m.flag("replace"),
        )
        .map_err(click)
}

pub fn populate_fts(m: &Matches) -> CliResult<()> {
    reject_load_extension(m)?;
    let db = open_db(m.arg("path").unwrap_or_default())?;
    let columns: Vec<String> = m.arg_list("column").iter().map(|s| s.to_string()).collect();
    db.table(m.arg("table").unwrap_or_default())
        .populate_fts(&columns)
        .map_err(click)
}

pub fn disable_fts(m: &Matches) -> CliResult<()> {
    reject_load_extension(m)?;
    let db = open_db(m.arg("path").unwrap_or_default())?;
    db.table(m.arg("table").unwrap_or_default())
        .disable_fts()
        .map_err(click)
}
