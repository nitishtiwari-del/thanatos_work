//! `insert`, `upsert`, `bulk` and `insert-files`.

use super::{click, open_db, reject_load_extension};
use crate::cli::{CliError, CliResult, Matches};
use crate::db::insert::{Cell, InsertOptions, PyType, Record};
use crate::db::transform::TransformOptions;
use crate::db::Value;
use crate::input::{self, Dialect};
use crate::json::Json;
use crate::output;
use indexmap::{IndexMap, IndexSet};
use md5::Md5;
use sha2::{Digest, Sha256};
use std::io::Read;

/// The hint the original prints when the input is not valid UTF-8.
const UNICODE_ERROR: &str = "{}\n\nThe input you provided uses a character encoding other than \
utf-8.\n\nYou can fix this by passing the --encoding= option with the encoding of the \
file.\n\nIf you do not know the encoding, running 'file filename.csv' may tell you.\n\nIt's often \
worth trying: --encoding=latin-1";

fn unicode_error(detail: &str) -> CliError {
    CliError::exception(UNICODE_ERROR.replacen("{}", detail, 1))
}

/// Read the `FILE` argument, which may be `-` for standard input.
fn read_input(path: &str) -> CliResult<Vec<u8>> {
    if path == "-" {
        let mut buffer = Vec::new();
        std::io::stdin()
            .read_to_end(&mut buffer)
            .map_err(|e| CliError::exception(e.to_string()))?;
        Ok(buffer)
    } else {
        std::fs::read(path).map_err(|e| {
            CliError::usage(format!(
                "Invalid value for 'FILE': '{}': {}",
                path,
                match e.kind() {
                    std::io::ErrorKind::NotFound => "No such file or directory".to_string(),
                    std::io::ErrorKind::PermissionDenied => "Permission denied".to_string(),
                    _ => e.to_string(),
                }
            ))
        })
    }
}

/// `file_progress`: with a non-interactive stdout, `click.progressbar` writes
/// its label - an empty string - once, and nothing else. Reading from standard
/// input shows no progress bar at all.
fn show_file_progress(file_argument: &str, silent: bool) {
    if silent || file_argument == "-" {
        return;
    }
    println!();
}

/// Shared by `insert`, `upsert` and `bulk`: turn the input into records.
struct Parsed {
    records: Vec<Record>,
    detected_types: Option<IndexMap<String, String>>,
}

fn parse_input(m: &Matches, detect_types: bool) -> CliResult<Parsed> {
    let mut csv = m.flag("csv");
    let tsv = m.flag("tsv");
    let nl = m.flag("nl");
    let delimiter = m.value("delimiter");
    let quotechar = m.value("quotechar");
    let sniff = m.flag("sniff");
    let no_headers = m.flag("no_headers");
    let flatten = m.flag("flatten");
    let empty_null = m.flag("empty_null");
    let encoding = m.value("encoding");
    // Any CSV-specific option implies CSV input.
    if (delimiter.is_some() || quotechar.is_some() || sniff || no_headers) && !tsv {
        csv = true;
    }
    if [nl, csv, tsv].iter().filter(|f| **f).count() >= 2 {
        return Err(CliError::exception("Use just one of --nl, --csv or --tsv"));
    }
    if (csv || tsv) && flatten {
        return Err(CliError::exception(
            "--flatten cannot be used with --csv or --tsv",
        ));
    }
    if empty_null && !(csv || tsv) {
        return Err(CliError::exception(
            "--empty-null can only be used with --csv or --tsv",
        ));
    }
    if encoding.is_some() && !(csv || tsv) {
        return Err(CliError::exception(
            "--encoding must be used with --csv or --tsv",
        ));
    }
    if m.value("convert").is_some() {
        return Err(CliError::exception(
            "--convert requires a Python interpreter, which this build does not embed",
        ));
    }
    if !m.values("imports").is_empty() {
        return Err(CliError::exception(
            "--import requires a Python interpreter, which this build does not embed",
        ));
    }

    let file_argument = m.arg("file").unwrap_or_default();
    let bytes = read_input(file_argument)?;
    show_file_progress(file_argument, m.flag("silent"));
    let mut records: Vec<Record> = Vec::new();
    let mut tracker = input::TypeTracker::default();
    let lines = m.flag("lines");
    let text_mode = m.flag("text");

    if csv || tsv {
        let text = input::decode(&bytes, encoding).map_err(|e| unicode_error(&e))?;
        let mut dialect = if tsv {
            Dialect::excel_tab()
        } else {
            Dialect::excel()
        };
        if sniff {
            let head: String = text.chars().take(2048).collect();
            dialect = input::sniff::sniff(&head)
                .ok_or_else(|| CliError::exception("Could not determine delimiter"))?;
        }
        if let Some(d) = delimiter {
            if let Some(c) = d.chars().next() {
                dialect.delimiter = c;
            }
        }
        if let Some(q) = quotechar {
            if let Some(c) = q.chars().next() {
                dialect.quotechar = c;
            }
        }
        let table = input::read_csv(&text, dialect);
        let (headers, body): (Vec<String>, &[Vec<String>]) = match table.split_first() {
            Some((first, rest)) => {
                if no_headers {
                    (
                        (1..=first.len())
                            .map(|i| format!("untitled_{}", i))
                            .collect(),
                        &table[..],
                    )
                } else {
                    (first.clone(), rest)
                }
            }
            None => (Vec::new(), &[]),
        };
        for row in body {
            let mut record = Record::new();
            // `zip` stops at the shorter of the two sequences.
            for (header, value) in headers.iter().zip(row.iter()) {
                let cell = if empty_null && value.is_empty() {
                    Cell::null()
                } else {
                    Cell::text(value)
                };
                record.insert(header.clone(), cell);
            }
            records.push(record);
        }
        if detect_types {
            for record in &records {
                tracker.evaluate(record);
            }
        }
    } else if lines {
        let text = input::decode(&bytes, None).map_err(|e| unicode_error(&e))?;
        for line in text.split('\n') {
            // The final newline does not produce a record.
            if line.is_empty() && text.ends_with('\n') {
                continue;
            }
            let mut record = Record::new();
            record.insert("line".to_string(), Cell::text(line.trim()));
            records.push(record);
        }
    } else if text_mode {
        let text = input::decode(&bytes, None).map_err(|e| unicode_error(&e))?;
        let mut record = Record::new();
        record.insert("text".to_string(), Cell::text(text));
        records.push(record);
    } else {
        let text = input::decode(&bytes, None).map_err(|e| unicode_error(&e))?;
        let values: Vec<Json> = if nl {
            let mut out = Vec::new();
            for line in text.split('\n') {
                if line.trim().is_empty() {
                    continue;
                }
                out.push(crate::json::loads(line).map_err(json_error)?);
            }
            out
        } else {
            match crate::json::loads(&text).map_err(json_error)? {
                Json::Array(items) => items,
                other => vec![other],
            }
        };
        for value in &values {
            match value {
                Json::Object(map) => {
                    let map = if flatten {
                        input::flatten(map)
                    } else {
                        map.clone()
                    };
                    records.push(input::record_from_json(&map));
                }
                other => {
                    return Err(CliError::exception(format!(
                        "Rows must all be dictionaries, got: {}",
                        python_repr_of_json(other)
                    )))
                }
            }
        }
    }

    if let Some(stop_after) = m.int_value("stop_after") {
        if stop_after >= 0 {
            records.truncate(stop_after as usize);
        }
    }

    Ok(Parsed {
        records,
        detected_types: if detect_types {
            Some(tracker.types())
        } else {
            None
        },
    })
}

fn json_error(e: crate::json::JsonError) -> CliError {
    CliError::exception(format!(
        "Invalid JSON - use --csv for CSV or --tsv for TSV files\n\nJSON error: {}",
        e
    ))
}

/// Python's `repr()` of a decoded JSON value, used in the "must be
/// dictionaries" message.
fn python_repr_of_json(value: &Json) -> String {
    match value {
        Json::Null => "None".to_string(),
        Json::Bool(true) => "True".to_string(),
        Json::Bool(false) => "False".to_string(),
        Json::Int(i) => i.to_string(),
        Json::BigInt(s) => s.clone(),
        Json::Float(f) => crate::pyfloat::repr_float(*f),
        Json::Str(s) => output::py_repr_str(s),
        Json::Array(items) => format!(
            "[{}]",
            items
                .iter()
                .map(python_repr_of_json)
                .collect::<Vec<_>>()
                .join(", ")
        ),
        Json::Object(map) => format!(
            "{{{}}}",
            map.iter()
                .map(|(k, v)| format!("{}: {}", output::py_repr_str(k), python_repr_of_json(v)))
                .collect::<Vec<_>>()
                .join(", ")
        ),
    }
}

/// `insert` and, with `upsert == true`, `upsert`.
pub fn insert(m: &Matches, upsert: bool) -> CliResult<()> {
    // The original connects to the database before validating its options,
    // which creates the file even when the command then fails.
    let db = open_db(m.arg("path").unwrap_or_default())?;
    reject_load_extension(m)?;
    let detect_types = m.flag("detect_types");
    let parsed = parse_input(m, detect_types)?;
    let table_name = m.arg("table").unwrap_or_default();
    let pk: Vec<String> = m.values("pk").iter().map(|s| s.to_string()).collect();
    let not_null: IndexSet<String> = m.values("not_null").iter().map(|s| s.to_string()).collect();
    let mut defaults: IndexMap<String, Option<String>> = IndexMap::new();
    for pair in m.tuples("default") {
        defaults.insert(pair[0].clone(), Some(pair[1].clone()));
    }
    let options = InsertOptions {
        pk,
        batch_size: m.int_value("batch_size").unwrap_or(100).max(1) as usize,
        alter: m.flag("alter"),
        ignore: m.flag("ignore"),
        replace: m.flag("replace"),
        truncate: m.flag("truncate"),
        upsert,
        analyze: m.flag("analyze"),
        strict: m.flag("strict"),
        not_null,
        defaults,
        ..Default::default()
    };
    let table = db.table(table_name);
    match table.insert_all(parsed.records, &options) {
        Ok(()) => {}
        Err(e) => return Err(insert_error(e)),
    }
    if let Some(types) = parsed.detected_types {
        let options = TransformOptions {
            types,
            ..Default::default()
        };
        table.transform(&options).map_err(click)?;
    }
    Ok(())
}

/// Reproduce the extra guidance the original adds to insert failures: either
/// the `--alter` hint, or the statement and parameters it found in the
/// traceback.
fn insert_error(e: crate::db::Error) -> CliError {
    if e.message.contains("has no column named") {
        return CliError::exception(format!(
            "{}\n\nTry using --alter to add additional columns",
            e.message
        ));
    }
    match (&e.sql, &e.params) {
        (Some(sql), Some(params)) => CliError::exception(format!(
            "{}\n\nsql = {}\nparameters = {}",
            e.message,
            sql,
            if params.is_empty() {
                "None".to_string()
            } else {
                py_repr_params(params)
            }
        )),
        _ => CliError::exception(e.message),
    }
}

/// Python's `repr()` of the parameter list passed to `cursor.execute`.
fn py_repr_params(params: &[Value]) -> String {
    format!(
        "[{}]",
        params
            .iter()
            .map(|v| match v {
                Value::Null => "None".to_string(),
                Value::Int(i) => i.to_string(),
                Value::Real(f) => crate::pyfloat::repr_float(*f),
                Value::Text(s) => output::py_repr_str(s),
                Value::Blob(b) => output::py_repr_bytes(b),
            })
            .collect::<Vec<_>>()
            .join(", ")
    )
}

pub fn bulk(m: &Matches) -> CliResult<()> {
    let db = open_db(m.arg("path").unwrap_or_default())?;
    reject_load_extension(m)?;
    if !m.values("functions").is_empty() {
        return Err(CliError::exception(
            "--functions requires a Python interpreter, which this build does not embed",
        ));
    }
    let parsed = parse_input(m, false)?;
    let sql = m.arg("sql").unwrap_or_default();
    for record in &parsed.records {
        let params: Vec<(String, Value)> = record
            .iter()
            .map(|(k, c)| (k.clone(), c.value.clone()))
            .collect();
        db.execute_named(sql, &params).map_err(click)?;
    }
    Ok(())
}

/// The column definitions `insert-files` understands, in declaration order.
const FILE_COLUMNS: &[&str] = &[
    "name",
    "path",
    "fullpath",
    "sha256",
    "md5",
    "mode",
    "content",
    "mtime",
    "ctime",
    "mtime_int",
    "ctime_int",
    "mtime_iso",
    "ctime_iso",
    "size",
    "stem",
    "suffix",
    "content_text",
];

/// The subset supported when reading from standard input.
const STDIN_COLUMNS: &[&str] = &[
    "name",
    "path",
    "content",
    "content_text",
    "sha256",
    "md5",
    "size",
];

pub fn insert_files(m: &Matches) -> CliResult<()> {
    reject_load_extension(m)?;
    let text_mode = m.flag("text");
    let mut column_defs: Vec<String> = m.values("column").iter().map(|s| s.to_string()).collect();
    let mut pks: Vec<String> = m.values("pks").iter().map(|s| s.to_string()).collect();
    if column_defs.is_empty() {
        column_defs = if text_mode {
            vec![
                "path:path".to_string(),
                "content_text:content_text".to_string(),
                "size:size".to_string(),
            ]
        } else {
            vec![
                "path:path".to_string(),
                "content:content".to_string(),
                "size:size".to_string(),
            ]
        };
        if pks.is_empty() {
            pks = vec!["path".to_string()];
        }
    }

    // Expand directories into their files.
    let mut paths: Vec<String> = Vec::new();
    for entry in m.arg_list("file_or_dir") {
        if entry == "-" {
            paths.push("-".to_string());
            continue;
        }
        let path = std::path::Path::new(entry);
        if path.is_dir() {
            collect_files(entry, &mut paths).map_err(|e| CliError::exception(e.to_string()))?;
        } else if path.is_file() {
            paths.push(entry.to_string());
        }
    }

    // `progressbar` writes its empty label once when stdout is not a terminal.
    if !m.flag("silent") {
        println!();
    }
    let db = open_db(m.arg("path").unwrap_or_default())?;

    let mut stdin_data: Option<Vec<u8>> = None;
    let encoding = m.value("encoding");
    let name_override = m.value("name");
    let mut records: Vec<Record> = Vec::new();
    for path in &paths {
        let mut record = Record::new();
        let available: &[&str] = if path == "-" {
            if stdin_data.is_none() {
                let mut buffer = Vec::new();
                std::io::stdin()
                    .read_to_end(&mut buffer)
                    .map_err(|e| CliError::exception(e.to_string()))?;
                stdin_data = Some(buffer);
            }
            STDIN_COLUMNS
        } else {
            FILE_COLUMNS
        };
        for coldef in &column_defs {
            let (colname, coltype) = match coldef.rsplit_once(':') {
                Some((a, b)) => (a, b),
                None => (coldef.as_str(), coldef.as_str()),
            };
            if !available.contains(&coltype) {
                return Err(CliError::exception(format!(
                    "'{}' is not a valid column definition - options are {}",
                    coltype,
                    available.join(", ")
                )));
            }
            let cell = if path == "-" {
                stdin_cell(coltype, stdin_data.as_deref().unwrap_or(&[]), name_override, encoding)?
            } else {
                file_cell(coltype, path, encoding)?
            };
            record.insert(colname.to_string(), cell);
            // `--name` overrides the value of a `name` column.
            if coltype == "name" {
                if let Some(name) = name_override {
                    record.insert(colname.to_string(), Cell::text(name));
                }
            }
        }
        records.push(record);
    }

    let options = InsertOptions {
        pk: pks,
        alter: m.flag("alter"),
        replace: m.flag("replace"),
        upsert: m.flag("upsert"),
        ..Default::default()
    };
    db.table(m.arg("table").unwrap_or_default())
        .insert_all(records, &options)
        .map_err(click)
}

/// `pathlib.Path.rglob("*")`: list the entries of the directory, then of each
/// of its subdirectories depth first, each in the order the filesystem
/// reports them.
fn collect_files(dir: &str, out: &mut Vec<String>) -> std::io::Result<()> {
    let mut directories: Vec<String> = Vec::new();
    collect_directories(dir, &mut directories)?;
    for directory in &directories {
        for entry in std::fs::read_dir(directory)? {
            let entry = entry?;
            if entry.path().is_file() {
                out.push(join_path(directory, &entry.file_name().to_string_lossy()));
            }
        }
    }
    Ok(())
}

fn collect_directories(dir: &str, out: &mut Vec<String>) -> std::io::Result<()> {
    out.push(dir.to_string());
    for entry in std::fs::read_dir(dir)? {
        let entry = entry?;
        if entry.path().is_dir() {
            collect_directories(
                &join_path(dir, &entry.file_name().to_string_lossy()),
                out,
            )?;
        }
    }
    Ok(())
}

/// `pathlib` drops `.` components, so `Path(".") / "x"` is just `x`.
fn join_path(dir: &str, name: &str) -> String {
    let normalized = normalize_path(dir);
    if normalized.is_empty() {
        name.to_string()
    } else {
        format!("{}/{}", normalized, name)
    }
}

fn normalize_path(path: &str) -> String {
    let absolute = path.starts_with('/');
    let parts: Vec<&str> = path
        .split('/')
        .filter(|p| !p.is_empty() && *p != ".")
        .collect();
    let joined = parts.join("/");
    if absolute {
        format!("/{}", joined)
    } else {
        joined
    }
}

fn stdin_cell(
    coltype: &str,
    data: &[u8],
    name_override: Option<&str>,
    encoding: Option<&str>,
) -> CliResult<Cell> {
    Ok(match coltype {
        "name" | "path" => Cell::text(name_override.unwrap_or("-")),
        "content" => Cell::blob(data.to_vec()),
        "content_text" => {
            let text = input::decode(data, Some(encoding.unwrap_or("utf-8")))
                .map_err(|e| unicode_error(&format!("Could not read file '-' as text\n\n{}", e)))?;
            Cell::text(text)
        }
        "sha256" => Cell::text(hex(&Sha256::digest(data))),
        "md5" => Cell::text(hex(&Md5::digest(data))),
        "size" => Cell::int(data.len() as i64),
        other => {
            return Err(CliError::exception(format!(
                "'{}' is not a valid column definition",
                other
            )))
        }
    })
}

fn file_cell(coltype: &str, path: &str, encoding: Option<&str>) -> CliResult<Cell> {
    let p = std::path::Path::new(path);
    let read_bytes = || -> CliResult<Vec<u8>> {
        std::fs::read(p).map_err(|e| CliError::exception(e.to_string()))
    };
    let metadata = || -> CliResult<std::fs::Metadata> {
        std::fs::metadata(p).map_err(|e| CliError::exception(e.to_string()))
    };
    Ok(match coltype {
        "name" => Cell::text(
            p.file_name()
                .map(|s| s.to_string_lossy().into_owned())
                .unwrap_or_default(),
        ),
        "path" => Cell::text(path),
        "fullpath" => Cell::text(
            std::fs::canonicalize(p)
                .map(|q| q.to_string_lossy().into_owned())
                .unwrap_or_else(|_| path.to_string()),
        ),
        "stem" => Cell::text(
            p.file_stem()
                .map(|s| s.to_string_lossy().into_owned())
                .unwrap_or_default(),
        ),
        "suffix" => Cell::text(
            p.extension()
                .map(|s| format!(".{}", s.to_string_lossy()))
                .unwrap_or_default(),
        ),
        "sha256" => Cell::text(hex(&Sha256::digest(read_bytes()?))),
        "md5" => Cell::text(hex(&Md5::digest(read_bytes()?))),
        "content" => Cell::blob(read_bytes()?),
        "content_text" => {
            let bytes = read_bytes()?;
            let text = input::decode(&bytes, encoding).map_err(|e| {
                let full = std::fs::canonicalize(p)
                    .map(|q| q.to_string_lossy().into_owned())
                    .unwrap_or_else(|_| path.to_string());
                unicode_error(&format!("Could not read file '{}' as text\n\n{}", full, e))
            })?;
            Cell::text(text)
        }
        "size" => Cell::int(metadata()?.len() as i64),
        "mode" => Cell::int(file_mode(&metadata()?) as i64),
        "mtime" => Cell {
            value: Value::Real(mtime(&metadata()?)),
            pytype: PyType::Float,
        },
        "ctime" => Cell {
            value: Value::Real(ctime(&metadata()?)),
            pytype: PyType::Float,
        },
        "mtime_int" => Cell::int(mtime(&metadata()?) as i64),
        "ctime_int" => Cell::int(ctime(&metadata()?) as i64),
        "mtime_iso" => Cell::text(iso_utc(mtime(&metadata()?))),
        "ctime_iso" => Cell::text(iso_utc(ctime(&metadata()?))),
        other => {
            return Err(CliError::exception(format!(
                "'{}' is not a valid column definition",
                other
            )))
        }
    })
}

fn hex(bytes: &[u8]) -> String {
    bytes.iter().map(|b| format!("{:02x}", b)).collect()
}

#[cfg(unix)]
fn file_mode(metadata: &std::fs::Metadata) -> u32 {
    use std::os::unix::fs::MetadataExt;
    metadata.mode()
}

#[cfg(not(unix))]
fn file_mode(_metadata: &std::fs::Metadata) -> u32 {
    0
}

fn mtime(metadata: &std::fs::Metadata) -> f64 {
    metadata
        .modified()
        .ok()
        .and_then(|t| t.duration_since(std::time::UNIX_EPOCH).ok())
        .map(|d| d.as_secs_f64())
        .unwrap_or(0.0)
}

#[cfg(unix)]
fn ctime(metadata: &std::fs::Metadata) -> f64 {
    use std::os::unix::fs::MetadataExt;
    metadata.ctime() as f64 + metadata.ctime_nsec() as f64 / 1e9
}

#[cfg(not(unix))]
fn ctime(metadata: &std::fs::Metadata) -> f64 {
    mtime(metadata)
}

/// `datetime.fromtimestamp(ts, timezone.utc).replace(tzinfo=None).isoformat()`.
fn iso_utc(timestamp: f64) -> String {
    let seconds = timestamp.floor() as i64;
    // Python rounds the fractional part to microseconds.
    let micros = ((timestamp - seconds as f64) * 1_000_000.0).round() as i64;
    let (micros, seconds) = if micros >= 1_000_000 {
        (micros - 1_000_000, seconds + 1)
    } else {
        (micros, seconds)
    };
    let days = seconds.div_euclid(86_400);
    let secs_of_day = seconds.rem_euclid(86_400);
    let (year, month, day) = civil_from_days(days);
    let base = format!(
        "{:04}-{:02}-{:02}T{:02}:{:02}:{:02}",
        year,
        month,
        day,
        secs_of_day / 3600,
        (secs_of_day % 3600) / 60,
        secs_of_day % 60
    );
    if micros == 0 {
        base
    } else {
        format!("{}.{:06}", base, micros)
    }
}

/// Howard Hinnant's `civil_from_days`, for days since the Unix epoch.
fn civil_from_days(days: i64) -> (i64, u32, u32) {
    let z = days + 719_468;
    let era = if z >= 0 { z } else { z - 146_096 } / 146_097;
    let doe = z - era * 146_097;
    let yoe = (doe - doe / 1460 + doe / 36_524 - doe / 146_096) / 365;
    let y = yoe + era * 400;
    let doy = doe - (365 * yoe + yoe / 4 - yoe / 100);
    let mp = (5 * doy + 2) / 153;
    let d = doy - (153 * mp + 2) / 5 + 1;
    let m = if mp < 10 { mp + 3 } else { mp - 9 };
    (if m <= 2 { y + 1 } else { y }, m as u32, d as u32)
}

#[cfg(test)]
mod tests {
    use super::iso_utc;

    #[test]
    fn iso_timestamps_match_python() {
        assert_eq!(iso_utc(0.0), "1970-01-01T00:00:00");
        assert_eq!(iso_utc(1_700_000_000.0), "2023-11-14T22:13:20");
        assert_eq!(iso_utc(1_700_000_000.5), "2023-11-14T22:13:20.500000");
    }
}
