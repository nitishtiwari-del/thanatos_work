//! The `memory` command: query files loaded into an in-memory database.

use std::collections::HashMap;
use std::path::Path;

use crate::cli::parse::Matches;
use crate::cli::Error;
use crate::commands::analyze::analyze_db;
use crate::commands::common::{check_no_load_extension, echo, open_db, output_options, unsupported};
use crate::commands::insert::{rows_from_file, track_types, DetectedFormat};
use crate::commands::query::execute_query;
use crate::db::table::{InsertOptions, PkChange, Table, TransformSpec};
use crate::db::value::{PyValue, Record, Value};
use crate::db::Database;

fn format_from_suffix(name: &str) -> Option<DetectedFormat> {
    match name.to_uppercase().as_str() {
        "CSV" => Some(DetectedFormat::Csv),
        "TSV" => Some(DetectedFormat::Tsv),
        "JSON" => Some(DetectedFormat::Json),
        "NL" => Some(DetectedFormat::Nl),
        _ => None,
    }
}

pub fn memory(matches: &Matches) -> Result<(), Error> {
    check_no_load_extension(matches)?;
    if !matches.multi("functions").is_empty() {
        return Err(unsupported("--functions"));
    }
    let db = Database::memory()?;

    let mut paths = matches.args("paths");
    let mut sql = Some(matches.arg("sql").to_string());
    let dump = matches.flag("dump");
    let save = matches.opt("save").map(|s| s.to_string());
    let schema = matches.flag("schema");
    let analyze = matches.flag("analyze");
    if (dump || save.is_some() || schema || analyze) && paths.is_empty() {
        paths = vec![sql.take().unwrap_or_default()];
    }

    let encoding = matches.opt("encoding").map(|s| s.to_string());
    let no_detect_types = matches.flag("no_detect_types");
    let flatten = matches.flag("flatten");

    let mut stem_counts: HashMap<String, usize> = HashMap::new();
    for (i, path) in paths.iter().enumerate() {
        let mut path = path.clone();
        let mut format = None;
        if let Some(pos) = path.rfind(':') {
            if let Some(f) = format_from_suffix(&path[pos + 1..]) {
                format = Some(f);
                path = path[..pos].to_string();
            }
        }
        let (data, file_table) = if path == "-" || path == "stdin" {
            (
                crate::commands::input::read_input(&crate::cli::parse::FileArg::Stdin)?,
                "stdin".to_string(),
            )
        } else {
            let stem = Path::new(&path)
                .file_stem()
                .map(|s| s.to_string_lossy().into_owned())
                .unwrap_or_else(|| path.clone());
            let count = stem_counts.get(&stem).copied().unwrap_or(0);
            let file_table = if count > 0 {
                format!("{}_{}", stem, count)
            } else {
                stem.clone()
            };
            stem_counts.insert(stem, count.max(1) + 1);
            let data = std::fs::read(&path)
                .map_err(|e| Error::fail(format!("{}: {}", path, e)))?;
            (data, file_table)
        };

        let (mut records, format_used) = rows_from_file(&data, format, encoding.as_deref())?;
        if flatten {
            records = records.iter().map(flatten_record).collect();
        }
        let detect = matches!(format_used, DetectedFormat::Csv | DetectedFormat::Tsv)
            && !no_detect_types;
        let types = if detect {
            Some(track_types(&records))
        } else {
            None
        };

        let table = Table::new(&db, &file_table);
        let options = InsertOptions {
            alter: true,
            ..Default::default()
        };
        table.insert_all(records, &options)?;
        if let Some(types) = types {
            if table.exists()? {
                let spec = TransformSpec {
                    types,
                    pk: PkChange::Keep,
                    ..Default::default()
                };
                table.transform(&spec)?;
            }
        }

        let mut view_names = vec![format!("t{}", i + 1)];
        if i == 0 {
            view_names.push("t".to_string());
        }
        for view_name in view_names {
            if !db.view_exists(&view_name)? && !db.table_exists(&view_name)? {
                db.create_view(&view_name, &format!("select * from [{}]", file_table))?;
            }
        }
    }

    if analyze {
        return analyze_db(&db, &[], &[], false, 10, false, false);
    }
    if dump {
        for line in db.iterdump()? {
            echo(&line);
        }
        return Ok(());
    }
    if schema {
        echo(&db.schema()?);
        return Ok(());
    }
    if let Some(save) = save {
        let db2 = open_db(&save)?;
        for line in db.iterdump()? {
            db2.execute(&line)?;
        }
        return Ok(());
    }

    for pair in matches.multi_tuple("attach") {
        if pair.len() == 2 {
            let resolved = std::fs::canonicalize(&pair[1])
                .map(|p| p.to_string_lossy().into_owned())
                .unwrap_or_else(|_| pair[1].clone());
            db.execute(&format!(
                "ATTACH DATABASE '{}' AS [{}];",
                resolved, pair[0]
            ))?;
        }
    }

    let mut params: HashMap<String, Value> = HashMap::new();
    for pair in matches.multi_tuple("param") {
        if pair.len() == 2 {
            params.insert(pair[0].clone(), Value::Text(pair[1].clone()));
        }
    }
    execute_query(
        &db,
        &sql.unwrap_or_default(),
        &params,
        matches.flag("raw"),
        matches.flag("raw_lines"),
        &output_options(matches),
    )
}

fn flatten_record(record: &Record) -> Record {
    let mut out = Record::new();
    fn walk(prefix: &str, record: &Record, out: &mut Record) {
        for (key, value) in record {
            let name = if prefix.is_empty() {
                key.clone()
            } else {
                format!("{}_{}", prefix, key)
            };
            match value {
                PyValue::Dict(inner) => walk(&name, inner, out),
                other => {
                    out.insert(name, other.clone());
                }
            }
        }
    }
    walk("", record, &mut out);
    out
}
