//! The `insert-files` command.

use std::os::unix::fs::MetadataExt;
use std::path::{Path, PathBuf};

use crate::cli::parse::Matches;
use crate::cli::Error;
use crate::commands::common::{check_no_load_extension, open_db};
use crate::commands::input::decode;
use crate::db::table::{InsertOptions, Table};
use crate::db::value::{PyValue, Record};

const UNICODE_ERROR: &str = "{}\n\nThe input you provided uses a character encoding other than utf-8.\n\nYou can fix this by passing the --encoding= option with the encoding of the file.\n\nIf you do not know the encoding, running 'file filename.csv' may tell you.\n\nIt's often worth trying: --encoding=latin-1";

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

const STDIN_COLUMNS: &[&str] = &[
    "name",
    "path",
    "content",
    "content_text",
    "sha256",
    "md5",
    "size",
];

pub fn insert_files(matches: &Matches) -> Result<(), Error> {
    check_no_load_extension(matches)?;
    let mut columns = matches.multi("column");
    let mut pks = matches.multi("pks");
    let text_mode = matches.flag("text");
    if columns.is_empty() {
        columns = if text_mode {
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
    let name_override = matches.opt("name");
    let encoding = matches.opt("encoding");

    let mut paths: Vec<(Option<PathBuf>, PathBuf)> = Vec::new();
    for f_or_d in matches.args("file_or_dir") {
        if f_or_d == "-" {
            paths.push((None, PathBuf::from("-")));
            continue;
        }
        let path = PathBuf::from(&f_or_d);
        if path.is_dir() {
            for subpath in rglob_files(&path)? {
                let relative = subpath
                    .strip_prefix(&path)
                    .map(|p| p.to_path_buf())
                    .unwrap_or_else(|_| subpath.clone());
                paths.push((Some(subpath), relative));
            }
        } else if path.is_file() {
            paths.push((Some(path.clone()), path));
        }
    }

    // The hidden progress bar still echoes its empty label once.
    if !matches.flag("silent") {
        crate::commands::common::echo("");
    }

    // The database is opened before the rows are built, so the file exists
    // even when a column definition turns out to be invalid.
    let db = open_db(matches.arg("path"))?;

    let mut records: Vec<Record> = Vec::new();
    let mut stdin_data: Option<Vec<u8>> = None;
    for (path, _relative) in &paths {
        let mut record = Record::new();
        for coldef in &columns {
            let (colname, coltype) = match coldef.rfind(':') {
                Some(pos) => (coldef[..pos].to_string(), coldef[pos + 1..].to_string()),
                None => (coldef.clone(), coldef.clone()),
            };
            let valid = match path {
                Some(_) => FILE_COLUMNS.contains(&coltype.as_str()),
                None => STDIN_COLUMNS.contains(&coltype.as_str()),
            };
            if !valid {
                let options: Vec<&str> = match path {
                    Some(_) => FILE_COLUMNS.to_vec(),
                    None => STDIN_COLUMNS.to_vec(),
                };
                return Err(Error::fail(format!(
                    "'{}' is not a valid column definition - options are {}",
                    coltype,
                    options.join(", ")
                )));
            }
            let value = match path {
                Some(path) => file_value(path, &coltype, encoding)?,
                None => {
                    if stdin_data.is_none() {
                        stdin_data = Some(crate::commands::input::read_input(
                            &crate::cli::parse::FileArg::Stdin,
                        )?);
                    }
                    stdin_value(
                        stdin_data.as_ref().unwrap(),
                        &coltype,
                        name_override,
                        encoding,
                    )?
                }
            };
            record.insert(colname.clone(), value);
            if coltype == "name" {
                if let Some(name) = name_override {
                    record.insert(colname, PyValue::Str(name.to_string()));
                }
            }
        }
        records.push(record);
    }

    let table = Table::new(&db, matches.arg("table"));
    let options = InsertOptions {
        pk: pks,
        alter: matches.flag("alter"),
        replace: matches.flag("replace"),
        upsert: matches.flag("upsert"),
        ..Default::default()
    };
    table.insert_all(records, &options)?;
    Ok(())
}

/// `path.rglob("*")` filtered to files: every directory is listed in turn,
/// starting with `dir` itself, and each contributes its entries in directory
/// order.
fn rglob_files(dir: &Path) -> Result<Vec<PathBuf>, Error> {
    let mut directories: Vec<PathBuf> = Vec::new();
    iterate_directories(dir, &mut directories)?;
    let mut files: Vec<PathBuf> = Vec::new();
    for directory in &directories {
        for entry in read_dir_paths(directory)? {
            if entry.is_file() {
                files.push(entry);
            }
        }
    }
    Ok(files)
}

fn iterate_directories(dir: &Path, out: &mut Vec<PathBuf>) -> Result<(), Error> {
    out.push(dir.to_path_buf());
    for entry in read_dir_paths(dir)? {
        if entry.is_dir() {
            iterate_directories(&entry, out)?;
        }
    }
    Ok(())
}

/// Entries of a directory, named the way `pathlib` would name them: a `.`
/// parent contributes nothing to the child path.
fn read_dir_paths(dir: &Path) -> Result<Vec<PathBuf>, Error> {
    let mut out = Vec::new();
    let entries = std::fs::read_dir(dir)
        .map_err(|e| Error::fail(format!("{}: {}", dir.display(), e)))?;
    for entry in entries {
        let entry = entry.map_err(|e| Error::fail(e.to_string()))?;
        let name = entry.file_name();
        if dir == Path::new(".") {
            out.push(PathBuf::from(name));
        } else {
            out.push(dir.join(name));
        }
    }
    Ok(out)
}

fn file_value(path: &Path, coltype: &str, encoding: Option<&str>) -> Result<PyValue, Error> {
    let read_bytes = || -> Result<Vec<u8>, Error> {
        std::fs::read(path).map_err(|e| Error::fail(format!("{}: {}", path.display(), e)))
    };
    let meta = || -> Result<std::fs::Metadata, Error> {
        std::fs::metadata(path).map_err(|e| Error::fail(format!("{}: {}", path.display(), e)))
    };
    Ok(match coltype {
        "name" => PyValue::Str(
            path.file_name()
                .map(|n| n.to_string_lossy().into_owned())
                .unwrap_or_default(),
        ),
        "path" => PyValue::Str(path.to_string_lossy().into_owned()),
        "fullpath" => PyValue::Str(
            std::fs::canonicalize(path)
                .map(|p| p.to_string_lossy().into_owned())
                .unwrap_or_else(|_| path.to_string_lossy().into_owned()),
        ),
        "sha256" => {
            use sha2::{Digest, Sha256};
            let mut hasher = Sha256::new();
            hasher.update(read_bytes()?);
            PyValue::Str(format!("{:x}", hasher.finalize()))
        }
        "md5" => {
            use md5::{Digest, Md5};
            let mut hasher = Md5::new();
            hasher.update(read_bytes()?);
            PyValue::Str(format!("{:x}", hasher.finalize()))
        }
        "mode" => PyValue::Int(meta()?.mode() as i64),
        "content" => PyValue::Bytes(read_bytes()?),
        "content_text" => {
            let data = read_bytes()?;
            match decode(&data, encoding.unwrap_or("utf-8")) {
                Ok(text) => PyValue::Str(text),
                Err(err) => {
                    let resolved = std::fs::canonicalize(path)
                        .map(|p| p.to_string_lossy().into_owned())
                        .unwrap_or_else(|_| path.to_string_lossy().into_owned());
                    return Err(Error::fail(UNICODE_ERROR.replacen(
                        "{}",
                        &format!(
                            "Could not read file '{}' as text\n\n{}",
                            resolved, err.message
                        ),
                        1,
                    )));
                }
            }
        }
        "mtime" => PyValue::Float(mtime(&meta()?)),
        "ctime" => PyValue::Float(ctime(&meta()?)),
        "mtime_int" => PyValue::Int(mtime(&meta()?) as i64),
        "ctime_int" => PyValue::Int(ctime(&meta()?) as i64),
        "mtime_iso" => PyValue::Str(iso_timestamp(mtime(&meta()?))),
        "ctime_iso" => PyValue::Str(iso_timestamp(ctime(&meta()?))),
        "size" => PyValue::Int(meta()?.len() as i64),
        "stem" => PyValue::Str(
            path.file_stem()
                .map(|n| n.to_string_lossy().into_owned())
                .unwrap_or_default(),
        ),
        "suffix" => PyValue::Str(
            path.extension()
                .map(|n| format!(".{}", n.to_string_lossy()))
                .unwrap_or_default(),
        ),
        _ => PyValue::None,
    })
}

fn stdin_value(
    data: &[u8],
    coltype: &str,
    name: Option<&str>,
    encoding: Option<&str>,
) -> Result<PyValue, Error> {
    Ok(match coltype {
        "name" | "path" => PyValue::Str(name.unwrap_or("-").to_string()),
        "content" => PyValue::Bytes(data.to_vec()),
        "content_text" => match decode(data, encoding.unwrap_or("utf-8")) {
            Ok(text) => PyValue::Str(text),
            Err(err) => return Err(Error::fail(err.message)),
        },
        "sha256" => {
            use sha2::{Digest, Sha256};
            let mut hasher = Sha256::new();
            hasher.update(data);
            PyValue::Str(format!("{:x}", hasher.finalize()))
        }
        "md5" => {
            use md5::{Digest, Md5};
            let mut hasher = Md5::new();
            hasher.update(data);
            PyValue::Str(format!("{:x}", hasher.finalize()))
        }
        "size" => PyValue::Int(data.len() as i64),
        _ => PyValue::None,
    })
}

fn mtime(meta: &std::fs::Metadata) -> f64 {
    meta.mtime() as f64 + meta.mtime_nsec() as f64 / 1_000_000_000.0
}

fn ctime(meta: &std::fs::Metadata) -> f64 {
    meta.ctime() as f64 + meta.ctime_nsec() as f64 / 1_000_000_000.0
}

/// `datetime.fromtimestamp(ts, timezone.utc).replace(tzinfo=None).isoformat()`
fn iso_timestamp(timestamp: f64) -> String {
    let secs = timestamp.floor() as i64;
    let micros = ((timestamp - secs as f64) * 1_000_000.0).round() as i64;
    let days = secs.div_euclid(86400);
    let seconds_of_day = secs.rem_euclid(86400);
    let (year, month, day) = civil_from_days(days);
    let hour = seconds_of_day / 3600;
    let minute = (seconds_of_day % 3600) / 60;
    let second = seconds_of_day % 60;
    if micros > 0 {
        format!(
            "{:04}-{:02}-{:02}T{:02}:{:02}:{:02}.{:06}",
            year, month, day, hour, minute, second, micros
        )
    } else {
        format!(
            "{:04}-{:02}-{:02}T{:02}:{:02}:{:02}",
            year, month, day, hour, minute, second
        )
    }
}

/// Days since the Unix epoch to a civil date (Howard Hinnant's algorithm).
fn civil_from_days(days: i64) -> (i64, i64, i64) {
    let z = days + 719468;
    let era = if z >= 0 { z } else { z - 146096 } / 146097;
    let doe = z - era * 146097;
    let yoe = (doe - doe / 1460 + doe / 36524 - doe / 146096) / 365;
    let y = yoe + era * 400;
    let doy = doe - (365 * yoe + yoe / 4 - yoe / 100);
    let mp = (5 * doy + 2) / 153;
    let d = doy - (153 * mp + 2) / 5 + 1;
    let m = if mp < 10 { mp + 3 } else { mp - 9 };
    (if m <= 2 { y + 1 } else { y }, m, d)
}
