//! The entry points that the command line uses: formatting a string, and
//! running sqlfmt over a collection of paths.

use std::collections::BTreeSet;
use std::io::Read;
use std::path::{Path, PathBuf};

use crate::cache::{self, Cache};
use crate::encoding::{self, Codec};
use crate::error::{fatal, Error, Result, SqlfmtError};
use crate::mode::Mode;
use crate::pyglob;
use crate::pyutil::{py_split_whitespace, translate_newlines};
use crate::query_formatter::QueryFormatter;
use crate::report::{stdin_path, Report, SqlFormatResult};

/// Takes a raw query string and a mode as input, returns the formatted query
/// as a string, or an error if the string cannot be formatted.
///
/// If mode.fast is False, also performs a safety check to ensure no tokens are
/// dropped from the original input.
pub fn format_string(source_string: &str, mode: &Mode) -> Result<String> {
    let mut analyzer = mode.dialect.initialize_analyzer(mode.line_length);
    let raw_query = analyzer.parse_query(source_string)?;
    let formatter = QueryFormatter::new(mode);
    let formatted_query = formatter.format(&mut analyzer.arena, &raw_query)?;
    let result = formatted_query.render(&analyzer.arena);

    if !mode.fast && !mode.check && !mode.diff {
        let raw_tokens = raw_query.tokens(&analyzer.arena);
        let raw_comments: Vec<String> = raw_query
            .lines
            .iter()
            .flat_map(|line| line.comments.iter())
            .map(|comment| comment.body())
            .collect();
        perform_safety_check(&mut analyzer, &raw_tokens, &raw_comments, &result)?;
    }

    Ok(result)
}

/// Runs sqlfmt on all files in a collection of paths, using the specified
/// Mode.
///
/// Modifies sql files in place, by default. Check or diff Mode do not modify
/// files, they only create a Report.
pub fn run<'a>(files: &BTreeSet<PathBuf>, mode: &'a Mode) -> Result<Report<'a>> {
    let mut cache = if mode.reset_cache {
        cache::clear_cache();
        Cache::new()
    } else {
        cache::load_cache()
    };

    let results = format_many(files, &cache, mode)?;

    if !(mode.check || mode.diff) {
        update_source_files(&results)?;
    }
    cache::write_cache(&mut cache, &results, mode);

    Ok(Report::new(results, mode))
}

/// Takes a list of paths (files or directories) and a mode as an input, and
/// returns paths to individual files that match the input paths (or are
/// contained in its directories) and are not excluded by the mode's exclude
/// globs.
pub fn get_matching_paths(paths: &[PathBuf], mode: &Mode) -> BTreeSet<PathBuf> {
    let include_set = get_included_paths(paths.iter().cloned(), mode);
    let mut exclude_set: BTreeSet<PathBuf> = BTreeSet::new();

    for s in &mode.exclude {
        let pattern = if Path::new(s).is_absolute() {
            s.clone()
        } else {
            let exclude_root = mode
                .exclude_root
                .clone()
                .unwrap_or_else(|| std::env::current_dir().unwrap_or_default());
            exclude_root.join(s).to_string_lossy().to_string()
        };
        exclude_set.extend(pyglob::glob(&pattern).iter().map(|p| pyglob::normalize(p)));
    }

    include_set.difference(&exclude_set).cloned().collect()
}

/// Takes a list of absolute paths (files or directories) and a mode as an
/// input, and returns paths to individual files that match the input paths (or
/// are contained in its directories).
fn get_included_paths(paths: impl Iterator<Item = PathBuf>, mode: &Mode) -> BTreeSet<PathBuf> {
    let mut include_set = BTreeSet::new();
    for p in paths {
        let is_sql_file = p.is_file()
            && mode
                .sql_extensions
                .iter()
                .any(|ext| p.to_string_lossy().ends_with(ext));
        if p == stdin_path() || is_sql_file {
            include_set.insert(p);
        } else if p.is_dir() {
            let children = match std::fs::read_dir(&p) {
                Ok(entries) => entries.filter_map(|e| e.ok()).map(|e| e.path()).collect(),
                Err(_) => Vec::new(),
            };
            include_set.extend(get_included_paths(children.into_iter(), mode));
        }
    }
    include_set
}

/// Runs sqlfmt on all files in a collection of paths, using the specified
/// mode. Does not write formatted Queries back to disk.
fn format_many(
    paths: &BTreeSet<PathBuf>,
    cache: &Cache,
    mode: &Mode,
) -> Result<Vec<SqlFormatResult>> {
    let mut results: Vec<SqlFormatResult> = Vec::new();
    let mut cache_misses: Vec<&PathBuf> = Vec::new();
    for path in paths {
        if cache::check_cache(cache, path) {
            results.push(SqlFormatResult::new(
                path.clone(),
                String::new(),
                String::new(),
                String::new(),
                None,
                true,
            ));
        } else {
            cache_misses.push(path);
        }
    }

    // When there is more than one cache miss and multiprocessing is enabled,
    // the original formats every path it was given, not just the misses, so
    // files that were served from the cache are also reported as formatted.
    // Its worker processes also have no standard input.
    if cache_misses.len() > 1 && !mode.single_process {
        for path in paths {
            results.push(format_one(path, mode, Stdin::Empty)?);
        }
    } else {
        for path in cache_misses {
            results.push(format_one(path, mode, Stdin::Readable)?);
        }
    }

    Ok(results)
}

/// Runs format_string on the contents of a single file (found at path).
/// Handles potential user errors in formatted code.
fn format_one(path: &Path, mode: &Mode, stdin: Stdin) -> Result<SqlFormatResult> {
    // the original reads the file outside the block that catches the errors
    // it reports per file, so a file that cannot be decoded aborts the run
    let (source, encoding) = read_path_or_stdin(path, mode, stdin)?;
    match format_string(&source, mode) {
        Ok(formatted) => Ok(SqlFormatResult::new(
            path.to_path_buf(),
            source,
            formatted,
            encoding,
            None,
            false,
        )),
        Err(Error::Sqlfmt(e)) => Ok(SqlFormatResult::new(
            path.to_path_buf(),
            source,
            String::new(),
            encoding,
            Some(e),
            false,
        )),
        Err(e) => Err(e),
    }
}

/// Overwrites file contents at result.source_path with
/// result.formatted_string.
///
/// No-ops for unchanged files, results without a source path, and empty files.
fn update_source_files(results: &[SqlFormatResult]) -> Result<()> {
    for res in results {
        if res.has_changed() && res.source_path != stdin_path() && !res.formatted_string.is_empty()
        {
            let codec = Codec::lookup(&res.encoding)?;
            let bytes = codec.encode(&res.formatted_string);
            if std::fs::write(&res.source_path, bytes).is_err() {
                return fatal(format!(
                    "OSError: could not write to {}",
                    res.source_path.display()
                ));
            }
        }
    }
    Ok(())
}

/// Whether standard input can still be read. The original formats files in
/// worker processes whose standard input is empty.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
enum Stdin {
    Readable,
    Empty,
}

/// Reads the file at `path`, or standard input for `-`. Returns the contents
/// and the encoding used to read them.
fn read_path_or_stdin(path: &Path, mode: &Mode, stdin: Stdin) -> Result<(String, String)> {
    let encoding = if mode.encoding.to_lowercase() == "inherit" {
        encoding::normalize_name(&preferred_encoding())
    } else {
        encoding::normalize_name(&mode.encoding)
    };

    if path == stdin_path() {
        if stdin == Stdin::Empty {
            return Ok((String::new(), encoding));
        }
        let mut bytes = Vec::new();
        if std::io::stdin().read_to_end(&mut bytes).is_err() {
            return fatal("OSError: could not read from stdin");
        }
        // todo: customize encoding of stdin
        let source = match String::from_utf8(bytes) {
            Ok(source) => source,
            Err(_) => return fatal("UnicodeDecodeError: could not decode stdin"),
        };
        return Ok((translate_newlines(&source), encoding));
    }

    let codec = Codec::lookup(&encoding)?;
    let bytes = match std::fs::read(path) {
        Ok(bytes) => bytes,
        Err(_) => {
            return fatal(format!("OSError: could not read {}", path.display()));
        }
    };
    let decoded = match codec.decode(&bytes) {
        Ok(decoded) => decoded,
        Err(e) => {
            return Err(Error::Fatal(encoding::unicode_error(
                path, &encoding, &bytes, &e,
            )))
        }
    };
    let mut source = translate_newlines(&decoded);

    if encoding.starts_with("utf") && encoding != "utf_8_sig" {
        for bom in Codec::boms(&encoding) {
            let Ok(decoded_bom) = codec.decode(bom) else {
                continue;
            };
            if !decoded_bom.is_empty() && source.starts_with(&decoded_bom) {
                source = source[decoded_bom.len()..].to_string();
                break;
            }
        }
    }

    Ok((source, encoding))
}

/// The encoding `locale.getpreferredencoding()` would return.
fn preferred_encoding() -> String {
    for key in ["LC_ALL", "LC_CTYPE", "LANG"] {
        if let Ok(value) = std::env::var(key) {
            if value.is_empty() {
                continue;
            }
            return match value.split('.').nth(1) {
                Some(codeset) => codeset.to_string(),
                None if value == "C" || value == "POSIX" => "UTF-8".to_string(),
                None => "UTF-8".to_string(),
            };
        }
    }
    "UTF-8".to_string()
}

/// Returns an error if re-lexing the result produces a different set of tokens
/// than the original.
fn perform_safety_check(
    analyzer: &mut crate::analyzer::Analyzer,
    raw_tokens: &[crate::tokens::Token],
    raw_comments: &[String],
    result: &str,
) -> Result<()> {
    let result_query = analyzer.parse_query(result)?;
    let filtered_raw_tokens: Vec<crate::tokens::TokenType> = raw_tokens
        .iter()
        .map(|t| t.token_type)
        .filter(|t| t.is_equivalent_in_output())
        .collect();
    let filtered_result_tokens: Vec<crate::tokens::TokenType> = result_query
        .tokens(&analyzer.arena)
        .iter()
        .map(|t| t.token_type)
        .filter(|t| t.is_equivalent_in_output())
        .collect();

    if filtered_raw_tokens != filtered_result_tokens {
        let raw_len = filtered_raw_tokens.len();
        let result_len = filtered_result_tokens.len();
        let mut mismatch_pos = 0;
        let mut mismatch_raw = String::new();
        let mut mismatch_res = String::new();
        for i in 0..raw_len.max(result_len) {
            let raw = filtered_raw_tokens.get(i);
            let res = filtered_result_tokens.get(i);
            if raw != res {
                mismatch_pos = i;
                mismatch_raw = raw.map_or("None".to_string(), |t| t.to_string());
                mismatch_res = res.map_or("None".to_string(), |t| t.to_string());
                break;
            }
        }
        return Err(Error::Sqlfmt(SqlfmtError::Equivalence(format!(
            "There was a problem formatting your query that caused the safety check \
             to fail. Please open an issue. Raw query was {raw_len} tokens; formatted \
             query was {result_len} tokens. First mismatching token at position \
             {mismatch_pos}: raw: {mismatch_raw}; result: {mismatch_res}."
        ))));
    }

    let result_comments: Vec<String> = result_query
        .lines
        .iter()
        .flat_map(|line| line.comments.iter())
        .map(|comment| comment.body())
        .collect();
    let stripped_raw = strip_whitespace(raw_comments);
    let stripped_res = strip_whitespace(&result_comments);

    if stripped_raw != stripped_res {
        let raw_chars: Vec<char> = stripped_raw.chars().collect();
        let res_chars: Vec<char> = stripped_res.chars().collect();
        let raw_len = raw_chars.len();
        let result_len = res_chars.len();
        let mut mismatch_pos = 0;
        let mut mismatch_raw = String::new();
        let mut mismatch_res = String::new();
        for i in 0..raw_len.max(result_len) {
            let raw = raw_chars.get(i);
            let res = res_chars.get(i);
            // CPython compares these characters by identity, and only
            // latin-1 characters are interned, so any character outside that
            // range compares unequal to itself
            let is_mismatch = raw != res || raw.is_some_and(|c| (*c as u32) >= 256);
            if is_mismatch {
                mismatch_pos = i;
                mismatch_raw = raw_chars.iter().skip(i).take(25).collect();
                mismatch_res = res_chars.iter().skip(i).take(25).collect();
                break;
            }
        }
        return Err(Error::Sqlfmt(SqlfmtError::Equivalence(format!(
            "There was a problem formatting your query that caused the safety check \
             to fail. Please open an issue. Raw query had {raw_len} comment \
             characters; formatted query had {result_len} comment characters. First \
             mismatching character at position {mismatch_pos}: raw: {mismatch_raw}; \
             result: {mismatch_res}."
        ))));
    }

    Ok(())
}

fn strip_whitespace(comments: &[String]) -> String {
    comments
        .iter()
        .flat_map(|c| py_split_whitespace(c))
        .collect::<Vec<_>>()
        .concat()
}
