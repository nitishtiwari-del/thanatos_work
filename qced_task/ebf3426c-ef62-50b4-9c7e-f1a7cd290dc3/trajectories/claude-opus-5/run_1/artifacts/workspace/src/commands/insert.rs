//! `insert`, `upsert`, `bulk` and the shared import machinery.

use indexmap::{IndexMap, IndexSet};

use crate::cli::parse::{FileArg, Matches};
use crate::cli::Error;
use crate::commands::common::{check_no_load_extension, open_db, unsupported};
use crate::commands::input::{decode, normalize_newlines, read_input, text_lines};
use crate::db::table::{InsertOptions, PkChange, Table, TransformSpec};
use crate::db::value::{ColType, PyValue, Record, ValueTracker};
use crate::db::Database;
use crate::pycsv::{read_all, sniff, Dialect};
use crate::pyjson;

const UNICODE_ERROR: &str = "{}\n\nThe input you provided uses a character encoding other than utf-8.\n\nYou can fix this by passing the --encoding= option with the encoding of the file.\n\nIf you do not know the encoding, running 'file filename.csv' may tell you.\n\nIt's often worth trying: --encoding=latin-1";

pub struct ImportFlags {
    pub flatten: bool,
    pub nl: bool,
    pub csv: bool,
    pub tsv: bool,
    pub empty_null: bool,
    pub lines: bool,
    pub text: bool,
    pub delimiter: Option<String>,
    pub quotechar: Option<String>,
    pub sniff: bool,
    pub no_headers: bool,
    pub encoding: Option<String>,
}

impl ImportFlags {
    pub fn from_matches(matches: &Matches) -> ImportFlags {
        ImportFlags {
            flatten: matches.flag("flatten"),
            nl: matches.flag("nl"),
            csv: matches.flag("csv"),
            tsv: matches.flag("tsv"),
            empty_null: matches.flag("empty_null"),
            lines: matches.flag("lines"),
            text: matches.flag("text"),
            delimiter: matches.opt("delimiter").map(|s| s.to_string()),
            quotechar: matches.opt("quotechar").map(|s| s.to_string()),
            sniff: matches.flag("sniff"),
            no_headers: matches.flag("no_headers"),
            encoding: matches.opt("encoding").map(|s| s.to_string()),
        }
    }
}

fn check_unsupported_import_options(matches: &Matches) -> Result<(), Error> {
    if matches.opt("convert").is_some() {
        return Err(unsupported("--convert"));
    }
    if !matches.multi("imports").is_empty() {
        return Err(unsupported("--import"));
    }
    Ok(())
}

/// The option checks `insert_upsert_implementation` performs before it reads
/// anything.
pub fn validate_flags(flags: &mut ImportFlags) -> Result<(), Error> {
    if (flags.delimiter.is_some()
        || flags.quotechar.is_some()
        || flags.sniff
        || flags.no_headers)
        && !flags.tsv
    {
        flags.csv = true;
    }
    if u8::from(flags.nl) + u8::from(flags.csv) + u8::from(flags.tsv) >= 2 {
        return Err(Error::fail("Use just one of --nl, --csv or --tsv"));
    }
    if (flags.csv || flags.tsv) && flags.flatten {
        return Err(Error::fail("--flatten cannot be used with --csv or --tsv"));
    }
    if flags.empty_null && !(flags.csv || flags.tsv) {
        return Err(Error::fail(
            "--empty-null can only be used with --csv or --tsv",
        ));
    }
    if flags.encoding.is_some() && !(flags.csv || flags.tsv) {
        return Err(Error::fail("--encoding must be used with --csv or --tsv"));
    }
    Ok(())
}

/// `file_progress()` shows a progress bar. Because standard output is not a
/// terminal the bar is hidden, but Click still echoes its (empty) label once.
pub fn show_progress_bar(file: &FileArg, silent: bool) {
    if silent {
        return;
    }
    if let FileArg::Path(_) = file {
        crate::commands::common::echo("");
    }
}

/// Append the failing statement to an error, like the original does by
/// inspecting the traceback for `sql` and `parameters` variables.
pub fn with_sql_context(err: &crate::db::DbError) -> String {
    match &err.context {
        Some((sql, params)) => format!(
            "{}\n\nsql = {}\nparameters = {}",
            err.message,
            sql,
            match params {
                Some(params) => crate::db::table::py_params_repr(params),
                None => "None".to_string(),
            }
        ),
        None => err.message.clone(),
    }
}

/// Read the rows to insert, as `insert_upsert_implementation` does once its
/// options have been validated by [`validate_flags`].
pub fn import_records(
    file: &FileArg,
    flags: &ImportFlags,
    stop_after: Option<i64>,
    detect_types: bool,
) -> Result<(Vec<Record>, Option<Vec<(String, String)>>), Error> {
    let encoding = flags
        .encoding
        .clone()
        .unwrap_or_else(|| "utf-8-sig".to_string());

    let data = read_input(file)?;
    let text = match decode(&data, &encoding) {
        Ok(text) => text,
        Err(err) => {
            return Err(Error::fail(UNICODE_ERROR.replacen("{}", &err.message, 1)))
        }
    };

    let mut records: Vec<Record> = Vec::new();
    let mut types: Option<Vec<(String, String)>> = None;

    if flags.csv || flags.tsv {
        let mut dialect = if flags.sniff {
            let sample: String = text.chars().take(2048).collect();
            sniff(&sample).unwrap_or_else(Dialect::excel)
        } else if flags.tsv {
            Dialect::excel_tab()
        } else {
            Dialect::excel()
        };
        if let Some(delimiter) = &flags.delimiter {
            if let Some(c) = delimiter.chars().next() {
                dialect.delimiter = c;
            }
        }
        if let Some(quotechar) = &flags.quotechar {
            if let Some(c) = quotechar.chars().next() {
                dialect.quotechar = c;
            }
        }
        let rows = read_all(&normalize_newlines(&text), &dialect);
        let mut iter = rows.into_iter();
        let first_row = match iter.next() {
            Some(row) => row,
            None => return Ok((Vec::new(), None)),
        };
        let headers: Vec<String>;
        let mut data_rows: Vec<Vec<String>> = Vec::new();
        if flags.no_headers {
            headers = (1..=first_row.len())
                .map(|i| format!("untitled_{}", i))
                .collect();
            data_rows.push(first_row);
        } else {
            headers = first_row;
        }
        data_rows.extend(iter);

        let mut trackers: IndexMap<String, ValueTracker> = IndexMap::new();
        for row in data_rows {
            let mut record = Record::new();
            for (header, cell) in headers.iter().zip(row.into_iter()) {
                let value = if flags.empty_null && cell.is_empty() {
                    PyValue::None
                } else {
                    PyValue::Str(cell)
                };
                record.insert(header.clone(), value);
            }
            if detect_types {
                for (key, value) in &record {
                    trackers
                        .entry(key.clone())
                        .or_insert_with(ValueTracker::new)
                        .evaluate(value);
                }
            }
            records.push(record);
            if let Some(limit) = stop_after {
                if records.len() as i64 >= limit {
                    break;
                }
            }
        }
        if detect_types {
            types = Some(
                trackers
                    .iter()
                    .map(|(k, t)| (k.clone(), t.guessed_type().to_string()))
                    .collect(),
            );
        }
    } else if flags.lines {
        for line in text_lines(&text) {
            let mut record = Record::new();
            record.insert(
                "line".to_string(),
                PyValue::Str(line.trim_matches(char::is_whitespace).to_string()),
            );
            records.push(record);
            if let Some(limit) = stop_after {
                if records.len() as i64 >= limit {
                    break;
                }
            }
        }
    } else if flags.text {
        let mut record = Record::new();
        record.insert("text".to_string(), PyValue::Str(text.clone()));
        records.push(record);
    } else if flags.nl {
        for line in text_lines(&text) {
            if line.trim().is_empty() {
                continue;
            }
            let value = pyjson::loads(&line).map_err(|e| {
                Error::fail(format!(
                    "Invalid JSON - use --csv for CSV or --tsv for TSV files\n\nJSON error: {}",
                    e
                ))
            })?;
            records.push(as_record(value)?);
            if let Some(limit) = stop_after {
                if records.len() as i64 >= limit {
                    break;
                }
            }
        }
    } else {
        let value = pyjson::loads(&text).map_err(|e| {
            Error::fail(format!(
                "Invalid JSON - use --csv for CSV or --tsv for TSV files\n\nJSON error: {}",
                e
            ))
        })?;
        let items = match value {
            PyValue::List(items) => items,
            other => vec![other],
        };
        for item in items {
            let mut record = as_record(item)?;
            if flags.flatten {
                record = flatten_record(&record);
            }
            records.push(record);
            if let Some(limit) = stop_after {
                if records.len() as i64 >= limit {
                    break;
                }
            }
        }
    }

    // Apply {"$base64": true, "encoded": ...} decoding
    for record in records.iter_mut() {
        decode_base64_values(record);
    }

    Ok((records, types))
}

/// `verify_is_dict`
fn as_record(value: PyValue) -> Result<Record, Error> {
    match value {
        PyValue::Dict(map) => Ok(map),
        other => Err(Error::fail(format!(
            "Rows must all be dictionaries, got: {}",
            py_value_repr(&other)
        ))),
    }
}

fn py_value_repr(value: &PyValue) -> String {
    match value {
        PyValue::None => "None".to_string(),
        PyValue::Bool(b) => if *b { "True" } else { "False" }.to_string(),
        PyValue::Int(i) => i.to_string(),
        PyValue::BigInt(digits) => digits.clone(),
        PyValue::Float(f) => crate::output::json::py_float_repr(*f),
        PyValue::Str(s) => crate::pytext::py_repr(s),
        PyValue::Bytes(b) => format!("{:?}", b),
        PyValue::List(items) => format!(
            "[{}]",
            items.iter().map(py_value_repr).collect::<Vec<_>>().join(", ")
        ),
        PyValue::Dict(items) => format!(
            "{{{}}}",
            items
                .iter()
                .map(|(k, v)| format!("{}: {}", crate::pytext::py_repr(k), py_value_repr(v)))
                .collect::<Vec<_>>()
                .join(", ")
        ),
    }
}

/// `sqlite_utils.utils.flatten`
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

/// `decode_base64_values`
fn decode_base64_values(record: &mut Record) {
    let keys: Vec<String> = record
        .iter()
        .filter(|(_, value)| match value {
            PyValue::Dict(inner) => {
                matches!(inner.get("$base64"), Some(PyValue::Bool(true)))
                    && inner.contains_key("encoded")
            }
            _ => false,
        })
        .map(|(key, _)| key.clone())
        .collect();
    for key in keys {
        if let Some(PyValue::Dict(inner)) = record.get(&key) {
            if let Some(PyValue::Str(encoded)) = inner.get("encoded") {
                if let Some(decoded) = crate::output::json::base64_decode(encoded) {
                    record.insert(key, PyValue::Bytes(decoded));
                }
            }
        }
    }
}

fn insert_options(matches: &Matches, upsert: bool) -> InsertOptions {
    let mut defaults: IndexMap<String, String> = IndexMap::new();
    for pair in matches.multi_tuple("default") {
        defaults.insert(pair[0].clone(), pair[1].clone());
    }
    InsertOptions {
        pk: matches.multi("pk"),
        batch_size: matches.opt_int("batch_size").unwrap_or(100).max(1) as usize,
        alter: matches.flag("alter"),
        ignore: matches.flag("ignore"),
        replace: matches.flag("replace"),
        truncate: matches.flag("truncate"),
        upsert,
        analyze: matches.flag("analyze"),
        strict: matches.flag("strict"),
        not_null: matches.multi("not_null").into_iter().collect::<IndexSet<_>>(),
        defaults,
        columns: IndexMap::new(),
    }
}

pub fn insert(matches: &Matches) -> Result<(), Error> {
    insert_or_upsert(matches, false)
}

pub fn upsert(matches: &Matches) -> Result<(), Error> {
    insert_or_upsert(matches, true)
}

fn insert_or_upsert(matches: &Matches, upsert: bool) -> Result<(), Error> {
    check_no_load_extension(matches)?;
    check_unsupported_import_options(matches)?;
    // The original opens the database before it looks at the input, so the
    // file is created even when the import fails.
    let db = open_db(matches.arg("path"))?;
    let mut flags = ImportFlags::from_matches(matches);
    let detect_types = matches.flag("detect_types");
    // Click's `if stop_after:` treats zero as "no limit".
    let stop_after = matches.opt_int("stop_after").filter(|value| *value != 0);
    validate_flags(&mut flags)?;
    show_progress_bar(&matches.file(), matches.flag("silent"));
    let (records, types) = import_records(&matches.file(), &flags, stop_after, detect_types)?;

    let table_name = matches.arg("table");
    let table = Table::new(&db, table_name);
    let options = insert_options(matches, upsert);

    match table.insert_all(records, &options) {
        Ok(()) => {}
        Err(err) => {
            if err.message.contains("has no column named") {
                return Err(Error::fail(format!(
                    "{}\n\nTry using --alter to add additional columns",
                    err.message
                )));
            }
            return Err(Error::fail(with_sql_context(&err)));
        }
    }

    if let Some(types) = types {
        let spec = TransformSpec {
            types: types
                .into_iter()
                .filter_map(|(k, v)| ColType::parse(&v).map(|t| (k, t)))
                .collect(),
            pk: PkChange::Keep,
            ..Default::default()
        };
        table.transform(&spec)?;
    }
    Ok(())
}

pub fn bulk(matches: &Matches) -> Result<(), Error> {
    check_no_load_extension(matches)?;
    check_unsupported_import_options(matches)?;
    if !matches.multi("functions").is_empty() {
        return Err(unsupported("--functions"));
    }
    let db = open_db(matches.arg("path"))?;
    let mut flags = ImportFlags::from_matches(matches);
    validate_flags(&mut flags)?;
    show_progress_bar(&matches.file(), false);
    let (records, _) = import_records(&matches.file(), &flags, None, false)?;
    let sql = matches.arg("sql");
    let batch_size = matches.opt_int("batch_size").unwrap_or(100).max(1) as usize;

    for chunk in records.chunks(batch_size) {
        db.execute("BEGIN;").ok();
        for record in chunk {
            if let Err(err) = execute_with_record(&db, sql, record) {
                let _ = db.execute("ROLLBACK;");
                return Err(Error::fail(err.message));
            }
        }
        db.execute("COMMIT;").ok();
    }
    Ok(())
}

fn execute_with_record(
    db: &Database,
    sql: &str,
    record: &Record,
) -> Result<(), crate::db::DbError> {
    let mut params = std::collections::HashMap::new();
    for (key, value) in record {
        params.insert(key.clone(), value.to_sql_value());
    }
    let mut stmt = db.conn.prepare(sql)?;
    crate::db::bind_named(&mut stmt, &params)?;
    stmt.raw_execute()?;
    Ok(())
}

/// Rows loaded from a file whose format was detected, as `rows_from_file` does.
pub enum DetectedFormat {
    Csv,
    Tsv,
    Json,
    Nl,
}

pub fn rows_from_file(
    data: &[u8],
    format: Option<DetectedFormat>,
    encoding: Option<&str>,
) -> Result<(Vec<Record>, DetectedFormat), Error> {
    match format {
        Some(DetectedFormat::Json) => {
            let text = decode_or_fail(data, encoding.unwrap_or("utf-8"))?;
            let value = pyjson::loads(&text).map_err(Error::fail)?;
            let items = match value {
                PyValue::List(items) => items,
                PyValue::Dict(map) => vec![PyValue::Dict(map)],
                _ => return Err(Error::fail("JSON must be a list or a dictionary")),
            };
            let mut records = Vec::new();
            for item in items {
                records.push(as_record(item)?);
            }
            Ok((records, DetectedFormat::Json))
        }
        Some(DetectedFormat::Nl) => {
            let text = decode_or_fail(data, encoding.unwrap_or("utf-8"))?;
            let mut records = Vec::new();
            for line in text_lines(&text) {
                if line.trim().is_empty() {
                    continue;
                }
                let value = pyjson::loads(&line).map_err(Error::fail)?;
                records.push(as_record(value)?);
            }
            Ok((records, DetectedFormat::Nl))
        }
        Some(DetectedFormat::Csv) | Some(DetectedFormat::Tsv) => {
            let tsv = matches!(format, Some(DetectedFormat::Tsv));
            let dialect = if tsv {
                Dialect::excel_tab()
            } else {
                Dialect::excel()
            };
            let records = read_csv_records(data, encoding, &dialect)?;
            Ok((
                records,
                if tsv {
                    DetectedFormat::Tsv
                } else {
                    DetectedFormat::Csv
                },
            ))
        }
        None => {
            // The format is detected from the first 2048 bytes, stripped.
            let first_bytes = &data[..std::cmp::min(2048, data.len())];
            let start = first_bytes
                .iter()
                .position(|b| !b.is_ascii_whitespace())
                .unwrap_or(first_bytes.len());
            let end = first_bytes
                .iter()
                .rposition(|b| !b.is_ascii_whitespace())
                .map(|p| p + 1)
                .unwrap_or(start);
            let trimmed: &[u8] = &first_bytes[start..end];
            if trimmed.starts_with(b"[") || trimmed.starts_with(b"{") {
                return rows_from_file(data, Some(DetectedFormat::Json), encoding);
            }
            let sample = decode_or_fail(trimmed, encoding.unwrap_or("utf-8-sig"))?;
            let dialect = sniff(&sample).unwrap_or_else(Dialect::excel);
            let is_tsv = dialect.delimiter == '\t';
            let records = read_csv_records(data, encoding, &dialect)?;
            Ok((
                records,
                if is_tsv {
                    DetectedFormat::Tsv
                } else {
                    DetectedFormat::Csv
                },
            ))
        }
    }
}

fn decode_or_fail(data: &[u8], encoding: &str) -> Result<String, Error> {
    decode(data, encoding).map_err(|e| Error::fail(e.message))
}

/// `csv.DictReader` over the decoded file.
fn read_csv_records(
    data: &[u8],
    encoding: Option<&str>,
    dialect: &Dialect,
) -> Result<Vec<Record>, Error> {
    let text = decode_or_fail(data, encoding.unwrap_or("utf-8-sig"))?;
    let rows = read_all(&normalize_newlines(&text), dialect);
    let mut iter = rows.into_iter();
    let headers = match iter.next() {
        Some(row) => row,
        None => return Ok(Vec::new()),
    };
    let mut records = Vec::new();
    for row in iter {
        // DictReader skips completely blank lines.
        if row.is_empty() {
            continue;
        }
        let mut record = Record::new();
        for (i, header) in headers.iter().enumerate() {
            let value = match row.get(i) {
                Some(cell) => PyValue::Str(cell.clone()),
                None => PyValue::None,
            };
            record.insert(header.clone(), value);
        }
        if row.len() > headers.len() {
            let extras: Vec<String> = row[headers.len()..].to_vec();
            return Err(Error::fail(format!(
                "Row {} contained these extra values: {}",
                py_record_repr(&record),
                py_list_repr(&extras)
            )));
        }
        records.push(record);
    }
    Ok(records)
}

fn py_record_repr(record: &Record) -> String {
    format!(
        "{{{}}}",
        record
            .iter()
            .map(|(k, v)| format!("{}: {}", crate::pytext::py_repr(k), py_value_repr(v)))
            .collect::<Vec<_>>()
            .join(", ")
    )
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

/// Used by `memory` to turn tracked types into a transform.
pub fn track_types(records: &[Record]) -> IndexMap<String, ColType> {
    let mut trackers: IndexMap<String, ValueTracker> = IndexMap::new();
    for record in records {
        for (key, value) in record {
            trackers
                .entry(key.clone())
                .or_insert_with(ValueTracker::new)
                .evaluate(value);
        }
    }
    trackers
        .into_iter()
        .filter_map(|(k, t)| ColType::parse(t.guessed_type()).map(|c| (k, c)))
        .collect()
}
