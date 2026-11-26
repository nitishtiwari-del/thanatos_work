//! Implementations of the individual commands.

mod inspect;
mod insert;
mod mutate;
mod query;
mod stats;
mod unsupported;

use crate::cli::{CliError, CliResult, Matches};
use crate::db::{Database, Rows, Value};
use crate::output::{self, tabulate, CsvWriter, OutputFormat};
use std::io::Write;

/// Run the named command.
pub fn dispatch(name: &str, m: &Matches) -> CliResult<()> {
    match name {
        "tables" => inspect::tables(m, false),
        "views" => inspect::tables(m, true),
        "schema" => inspect::schema(m),
        "dump" => inspect::dump(m),
        "vacuum" => inspect::vacuum(m),
        "analyze" => inspect::analyze(m),
        "optimize" => inspect::optimize(m),
        "rebuild-fts" => inspect::rebuild_fts(m),
        "enable-wal" => inspect::enable_wal(m),
        "disable-wal" => inspect::disable_wal(m),
        "enable-counts" => inspect::enable_counts(m),
        "reset-counts" => inspect::reset_counts(m),
        "index-foreign-keys" => inspect::index_foreign_keys(m),
        "triggers" => query::triggers(m),
        "indexes" => query::indexes(m),
        "query" => query::query(m),
        "memory" => query::memory(m),
        "rows" => query::rows(m),
        "search" => query::search(m),
        "create-database" => mutate::create_database(m),
        "create-table" => mutate::create_table(m),
        "create-index" => mutate::create_index(m),
        "create-view" => mutate::create_view(m),
        "drop-table" => mutate::drop_table(m),
        "drop-view" => mutate::drop_view(m),
        "duplicate" => mutate::duplicate(m),
        "rename-table" => mutate::rename_table(m),
        "add-column" => mutate::add_column(m),
        "add-foreign-key" => mutate::add_foreign_key(m),
        "add-foreign-keys" => mutate::add_foreign_keys(m),
        "transform" => mutate::transform(m),
        "extract" => mutate::extract(m),
        "enable-fts" => mutate::enable_fts(m),
        "populate-fts" => mutate::populate_fts(m),
        "disable-fts" => mutate::disable_fts(m),
        "insert" => insert::insert(m, false),
        "upsert" => insert::insert(m, true),
        "bulk" => insert::bulk(m),
        "insert-files" => insert::insert_files(m),
        "analyze-tables" => stats::analyze_tables(m),
        "convert" => unsupported::convert(m),
        "install" | "uninstall" => unsupported::pip(name),
        "plugins" => unsupported::plugins(),
        "add-geometry-column" => unsupported::add_geometry_column(m),
        "create-spatial-index" => unsupported::create_spatial_index(m),
        other => Err(CliError::exception(format!("Unknown command: {}", other))),
    }
}

/// Map a `sqlite_utils.db` error onto a `ClickException`.
pub fn click(e: crate::db::Error) -> CliError {
    CliError::Exception(e.message)
}

/// Collect the output options a command was given.
pub fn output_format(m: &Matches) -> OutputFormat {
    OutputFormat {
        nl: m.flag("nl"),
        arrays: m.flag("arrays"),
        csv: m.flag("csv"),
        tsv: m.flag("tsv"),
        no_headers: m.flag("no_headers"),
        table: m.flag("table"),
        fmt: m.value("fmt").map(str::to_string),
        json_cols: m.flag("json_cols"),
    }
}

/// `--load-extension` and the other options that need a Python interpreter or
/// a native extension are out of scope for this implementation.
pub fn reject_load_extension(m: &Matches) -> CliResult<()> {
    if !m.values("load_extension").is_empty() {
        return Err(CliError::exception(
            "--load-extension is not supported by this build",
        ));
    }
    Ok(())
}

pub fn open_db(path: &str) -> CliResult<Database> {
    Database::open(path).map_err(click)
}

/// Print lines with `click.echo`, which appends a newline to each.
pub fn echo_lines(lines: &[String]) {
    let stdout = std::io::stdout();
    let mut out = stdout.lock();
    for line in lines {
        let _ = writeln!(out, "{}", line);
    }
}

/// Convert a SQLite value into the cell `tabulate` would receive.
fn tabulate_cell(value: &Value) -> tabulate::Cell {
    match value {
        Value::Null => tabulate::Cell::Null,
        Value::Int(i) => tabulate::Cell::Int(*i),
        Value::Real(f) => tabulate::Cell::Float(*f),
        Value::Text(s) => tabulate::Cell::Str(s.clone()),
        Value::Blob(b) => tabulate::Cell::Bytes(b.clone()),
    }
}

/// Render a result set in the requested format, as `_execute_query` does.
pub fn render(rows: &Rows, fmt: &OutputFormat, raw: bool, raw_lines: bool) -> CliResult<()> {
    let stdout = std::io::stdout();
    let mut out = stdout.lock();
    if raw {
        if let Some(row) = rows.rows.first() {
            match &row[0] {
                Value::Blob(b) => {
                    let _ = out.write_all(b);
                }
                other => {
                    let _ = write!(out, "{}", py_str(other));
                }
            }
        }
        return Ok(());
    }
    if raw_lines {
        // The original writes binary values straight to `sys.stdout.buffer`
        // but non-binary ones through the text layer, whose own buffer is only
        // flushed when the process exits. The result is that all binary values
        // appear before all text ones.
        let mut text = String::new();
        for row in &rows.rows {
            match &row[0] {
                Value::Blob(b) => {
                    let _ = out.write_all(b);
                    let _ = out.write_all(b"\n");
                }
                other => {
                    text.push_str(&py_str(other));
                    text.push('\n');
                }
            }
        }
        let _ = out.write_all(text.as_bytes());
        return Ok(());
    }
    if fmt.fmt.is_some() || fmt.table {
        let name = fmt.fmt.clone().unwrap_or_else(|| "simple".to_string());
        let cells: Vec<Vec<tabulate::Cell>> = rows
            .rows
            .iter()
            .map(|r| r.iter().map(tabulate_cell).collect())
            .collect();
        let rendered = tabulate::tabulate(&cells, &rows.headers, &name);
        let _ = writeln!(out, "{}", rendered);
        return Ok(());
    }
    if fmt.csv || fmt.tsv {
        let mut writer = CsvWriter::new(fmt.tsv);
        if !fmt.no_headers {
            let headers: Vec<Option<String>> =
                rows.headers.iter().map(|h| Some(h.clone())).collect();
            writer.write_row(&headers);
        }
        for row in &rows.rows {
            let cells: Vec<Option<String>> = row.iter().map(output::csv_cell).collect();
            writer.write_row(&cells);
        }
        let _ = out.write_all(writer.into_string().as_bytes());
        return Ok(());
    }
    let lines = output::output_rows(&rows.rows, &rows.headers, fmt.nl, fmt.arrays, fmt.json_cols);
    for line in lines {
        let _ = writeln!(out, "{}", line);
    }
    Ok(())
}

/// Python's `str()` of a SQLite value.
pub fn py_str(value: &Value) -> String {
    match value {
        Value::Null => "None".to_string(),
        Value::Int(i) => i.to_string(),
        Value::Real(f) => crate::pyfloat::repr_float(*f),
        Value::Text(s) => s.clone(),
        Value::Blob(b) => output::py_repr_bytes(b),
    }
}

/// Collect `-p name value` pairs.
pub fn params(m: &Matches) -> Vec<(String, Value)> {
    m.tuples("param")
        .into_iter()
        .map(|t| (t[0].clone(), Value::Text(t[1].clone())))
        .collect()
}
