//! Implementations of the individual commands.

pub mod analyze;
pub mod common;
pub mod fts;
pub mod input;
pub mod insert;
pub mod insert_files;
pub mod memory;
pub mod query;
pub mod schema_ops;
pub mod specs;

use crate::cli::parse::Matches;
use crate::cli::Error;
use common::unsupported;

pub fn dispatch(name: &str, matches: &Matches) -> Result<(), Error> {
    match name {
        "add-column" => schema_ops::add_column(matches),
        "add-foreign-key" => schema_ops::add_foreign_key(matches),
        "add-foreign-keys" => schema_ops::add_foreign_keys(matches),
        "analyze" => schema_ops::analyze(matches),
        "analyze-tables" => analyze::analyze_tables(matches),
        "bulk" => insert::bulk(matches),
        "create-database" => schema_ops::create_database(matches),
        "create-index" => schema_ops::create_index(matches),
        "create-table" => schema_ops::create_table(matches),
        "create-view" => schema_ops::create_view(matches),
        "disable-fts" => fts::disable_fts(matches),
        "disable-wal" => schema_ops::disable_wal(matches),
        "drop-table" => schema_ops::drop_table(matches),
        "drop-view" => schema_ops::drop_view(matches),
        "dump" => query::dump(matches),
        "duplicate" => schema_ops::duplicate(matches),
        "enable-counts" => schema_ops::enable_counts(matches),
        "enable-fts" => fts::enable_fts(matches),
        "enable-wal" => schema_ops::enable_wal(matches),
        "extract" => schema_ops::extract(matches),
        "index-foreign-keys" => schema_ops::index_foreign_keys(matches),
        "indexes" => query::indexes(matches),
        "insert" => insert::insert(matches),
        "insert-files" => insert_files::insert_files(matches),
        "memory" => memory::memory(matches),
        "optimize" => fts::optimize(matches),
        "populate-fts" => fts::populate_fts(matches),
        "query" => query::query(matches),
        "rebuild-fts" => fts::rebuild_fts(matches),
        "rename-table" => schema_ops::rename_table(matches),
        "reset-counts" => schema_ops::reset_counts(matches),
        "rows" => query::rows(matches),
        "schema" => query::schema(matches),
        "search" => query::search(matches),
        "tables" => query::tables(matches, false),
        "transform" => schema_ops::transform(matches),
        "triggers" => query::triggers(matches),
        "upsert" => insert::upsert(matches),
        "vacuum" => schema_ops::vacuum(matches),
        "views" => query::tables(matches, true),
        // Commands that run Python code or load native extensions are out of
        // scope for this port.
        "convert" => Err(unsupported("convert")),
        "install" => Err(unsupported("install")),
        "uninstall" => Err(unsupported("uninstall")),
        "plugins" => Err(unsupported("plugins")),
        "add-geometry-column" => Err(unsupported("add-geometry-column")),
        "create-spatial-index" => Err(unsupported("create-spatial-index")),
        other => Err(Error::fail(format!("Unknown command: {}", other))),
    }
}
