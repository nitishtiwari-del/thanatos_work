//! Full-text search: `enable-fts`, `disable-fts`, `populate-fts`,
//! `rebuild-fts`, `optimize` and the SQL used by `search`.

use std::collections::HashMap;

use crate::cli::parse::Matches;
use crate::cli::Error;
use crate::commands::common::{check_no_load_extension, open_db};
use crate::db::table::Table;
use crate::db::value::Value;
use crate::db::{Database, DbResult};

/// `Table.detect_fts()`
pub fn detect_fts(db: &Database, table: &str) -> DbResult<Option<String>> {
    let sql = "SELECT name FROM sqlite_master\n    WHERE rootpage = 0\n    AND (\n        sql LIKE :like\n        OR sql LIKE :like2\n        OR (\n            tbl_name = :table\n            AND sql LIKE '%VIRTUAL TABLE%USING FTS%'\n        )\n    )";
    let mut params = HashMap::new();
    params.insert(
        "like".to_string(),
        Value::Text(format!("%VIRTUAL TABLE%USING FTS%content=[{}]%", table)),
    );
    params.insert(
        "like2".to_string(),
        Value::Text(format!("%VIRTUAL TABLE%USING FTS%content=\"{}\"%", table)),
    );
    params.insert("table".to_string(), Value::Text(table.to_string()));
    let (_, rows) = db.query_named(sql, &params)?;
    Ok(rows
        .first()
        .and_then(|r| r.first())
        .and_then(|v| v.as_str().map(|s| s.to_string())))
}

/// `Table.search_sql()`
pub fn search_sql(
    db: &Database,
    table: &str,
    columns: &[String],
    order_by: Option<&str>,
    limit: Option<i64>,
) -> DbResult<String> {
    let original = if table == "original" {
        "original_"
    } else {
        "original"
    };
    let mut columns_sql = "*".to_string();
    let mut columns_with_prefix_sql = format!("[{}].*", original);
    if !columns.is_empty() {
        columns_sql = columns
            .iter()
            .map(|c| format!("[{}]", c))
            .collect::<Vec<_>>()
            .join(",\n        ");
        columns_with_prefix_sql = columns
            .iter()
            .map(|c| format!("[{}].[{}]", original, c))
            .collect::<Vec<_>>()
            .join(",\n    ");
    }
    let fts_table = match detect_fts(db, table)? {
        Some(fts_table) => fts_table,
        None => {
            return Err(crate::db::DbError::new(format!(
                "Full-text search is not configured for table '{}'",
                table
            )))
        }
    };
    let virtual_table_using = Table::new(db, &fts_table).virtual_table_using()?;
    let rank_implementation = if virtual_table_using.as_deref() == Some("FTS5") {
        format!("[{}].rank", fts_table)
    } else {
        format!("rank_bm25(matchinfo([{}], 'pcnalx'))", fts_table)
    };
    let mut limit_offset = String::new();
    if let Some(limit) = limit {
        limit_offset.push_str(&format!(" limit {}", limit));
    }
    Ok(format!(
        "with {original} as (\n    select\n        rowid,\n        {columns}\n    from [{dbtable}]\n)\nselect\n    {columns_with_prefix}\nfrom\n    [{original}]\n    join [{fts_table}] on [{original}].rowid = [{fts_table}].rowid\nwhere\n    [{fts_table}] match :query\norder by\n    {order_by}\n{limit_offset}",
        original = original,
        columns = columns_sql,
        dbtable = table,
        columns_with_prefix = columns_with_prefix_sql,
        fts_table = fts_table,
        order_by = order_by.map(|s| s.to_string()).unwrap_or(rank_implementation),
        limit_offset = limit_offset.trim()
    )
    .trim()
    .to_string())
}

fn create_fts_sql(
    table: &str,
    columns: &[String],
    fts_version: &str,
    tokenize: Option<&str>,
) -> String {
    format!(
        "CREATE VIRTUAL TABLE [{table}_fts] USING {fts_version} (\n    {columns},{tokenize}\n    content=[{table}]\n)",
        table = table,
        columns = columns
            .iter()
            .map(|c| format!("[{}]", c))
            .collect::<Vec<_>>()
            .join(", "),
        fts_version = fts_version,
        tokenize = match tokenize {
            Some(t) => format!("\n    tokenize='{}',", t),
            None => String::new(),
        }
    )
}

pub fn populate_fts_sql(table: &str, columns: &[String]) -> String {
    let cols = columns
        .iter()
        .map(|c| format!("[{}]", c))
        .collect::<Vec<_>>()
        .join(", ");
    format!(
        "INSERT INTO [{table}_fts] (rowid, {columns})\n    SELECT rowid, {columns} FROM [{table}];",
        table = table,
        columns = cols
    )
}

pub fn enable_fts(matches: &Matches) -> Result<(), Error> {
    check_no_load_extension(matches)?;
    let fts4 = matches.flag("fts4");
    let fts5 = matches.flag("fts5");
    if fts4 && fts5 {
        eprintln!("Can only use one of --fts4 or --fts5");
        return Ok(());
    }
    let fts_version = if fts4 { "FTS4" } else { "FTS5" };
    let db = open_db(matches.arg("path"))?;
    let table = matches.arg("table").to_string();
    let columns = matches.args("column");
    let tokenize = matches.opt("tokenize");
    let create_triggers = matches.flag("create_triggers");
    let replace = matches.flag("replace");

    let create_sql = create_fts_sql(&table, &columns, fts_version, tokenize);
    let fts_name = format!("{}_fts", table);
    let mut should_recreate = false;
    if replace && db.table_exists(&fts_name)? {
        let fts_schema = db.object_schema(&fts_name)?.unwrap_or_default();
        if fts_schema != create_sql {
            should_recreate = true;
        }
        let expected: Vec<String> = ["_ai", "_ad", "_au"]
            .iter()
            .map(|s| format!("{}{}", table, s))
            .collect();
        let existing = table_triggers(&db, &table)?;
        let has_triggers = expected.iter().all(|t| existing.contains(t));
        if has_triggers != create_triggers {
            should_recreate = true;
        }
        if !should_recreate {
            return Ok(());
        }
    }
    if should_recreate {
        disable_fts_for(&db, &table)?;
    }

    db.execute(&create_sql)?;
    db.execute(&populate_fts_sql(&table, &columns))?;

    if create_triggers {
        let cols = columns
            .iter()
            .map(|c| format!("[{}]", c))
            .collect::<Vec<_>>()
            .join(", ");
        let old_cols = columns
            .iter()
            .map(|c| format!("old.[{}]", c))
            .collect::<Vec<_>>()
            .join(", ");
        let new_cols = columns
            .iter()
            .map(|c| format!("new.[{}]", c))
            .collect::<Vec<_>>()
            .join(", ");
        let triggers = format!(
            "CREATE TRIGGER [{table}_ai] AFTER INSERT ON [{table}] BEGIN\n  INSERT INTO [{table}_fts] (rowid, {columns}) VALUES (new.rowid, {new_cols});\nEND;\nCREATE TRIGGER [{table}_ad] AFTER DELETE ON [{table}] BEGIN\n  INSERT INTO [{table}_fts] ([{table}_fts], rowid, {columns}) VALUES('delete', old.rowid, {old_cols});\nEND;\nCREATE TRIGGER [{table}_au] AFTER UPDATE ON [{table}] BEGIN\n  INSERT INTO [{table}_fts] ([{table}_fts], rowid, {columns}) VALUES('delete', old.rowid, {old_cols});\n  INSERT INTO [{table}_fts] (rowid, {columns}) VALUES (new.rowid, {new_cols});\nEND;",
            table = table,
            columns = cols,
            old_cols = old_cols,
            new_cols = new_cols
        );
        db.execute(&triggers)?;
    }
    Ok(())
}

fn table_triggers(db: &Database, table: &str) -> DbResult<Vec<String>> {
    let (_, rows) = db.query(
        "select name from sqlite_master where type = 'trigger' and tbl_name = ?",
        &[Value::Text(table.to_string())],
    )?;
    Ok(rows
        .into_iter()
        .filter_map(|r| r.into_iter().next())
        .filter_map(|v| v.as_str().map(|s| s.to_string()))
        .collect())
}

pub fn disable_fts_for(db: &Database, table: &str) -> DbResult<()> {
    let fts_table = detect_fts(db, table)?;
    if let Some(fts_table) = &fts_table {
        Table::new(db, fts_table).drop(false)?;
    }
    let like = format!(
        "% INSERT INTO [{}]%",
        fts_table.unwrap_or_else(|| "None".to_string())
    );
    let sql = "SELECT name FROM sqlite_master\n    WHERE type = 'trigger'\n    AND sql LIKE ?";
    let (_, rows) = db.query(sql, &[Value::Text(like)])?;
    for row in rows {
        if let Some(name) = row[0].as_str() {
            db.execute(&format!("DROP TRIGGER IF EXISTS [{}]", name))?;
        }
    }
    Ok(())
}

pub fn disable_fts(matches: &Matches) -> Result<(), Error> {
    check_no_load_extension(matches)?;
    let db = open_db(matches.arg("path"))?;
    disable_fts_for(&db, matches.arg("table"))?;
    Ok(())
}

pub fn populate_fts(matches: &Matches) -> Result<(), Error> {
    check_no_load_extension(matches)?;
    let db = open_db(matches.arg("path"))?;
    let table = matches.arg("table");
    db.execute(&populate_fts_sql(table, &matches.args("column")))?;
    Ok(())
}

pub fn rebuild_fts(matches: &Matches) -> Result<(), Error> {
    check_no_load_extension(matches)?;
    let db = open_db(matches.arg("path"))?;
    let mut tables = matches.args("tables");
    if tables.is_empty() {
        tables = db.table_names(true, false)?;
        tables.extend(db.table_names(false, true)?);
    }
    for table in tables {
        let fts_table = detect_fts(&db, &table)?.unwrap_or(table);
        db.execute(&format!(
            "INSERT INTO [{table}]([{table}]) VALUES('rebuild');",
            table = fts_table
        ))?;
    }
    Ok(())
}

pub fn optimize(matches: &Matches) -> Result<(), Error> {
    check_no_load_extension(matches)?;
    let db = open_db(matches.arg("path"))?;
    let mut tables = matches.args("tables");
    if tables.is_empty() {
        tables = db.table_names(true, false)?;
        tables.extend(db.table_names(false, true)?);
    }
    for table in tables {
        if let Some(fts_table) = detect_fts(&db, &table)? {
            db.execute(&format!(
                "INSERT INTO [{table}] ([{table}]) VALUES (\"optimize\");",
                table = fts_table
            ))?;
        }
    }
    if !matches.flag("no_vacuum") {
        db.vacuum()?;
    }
    Ok(())
}
