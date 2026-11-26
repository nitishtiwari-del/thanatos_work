//! The public api: format strings and files, and discover the files to
//! format.

use std::collections::HashSet;
use std::io::Read;
use std::path::{Path, PathBuf};

use crate::cache::{self, Cache};
use crate::encoding::{self, Encoding};
use crate::exception::{FatalError, LexError, SqlfmtError};
use crate::mode::Mode;
use crate::query::Query;
use crate::query_formatter::QueryFormatter;
use crate::report::{Report, SqlFormatResult, STDIN_PATH};

/// The result of a call to the api.
pub type ApiResult<T> = Result<T, ApiError>;

#[derive(Debug)]
pub enum ApiError {
    /// An error caused by errors in user code, which is reported to the user.
    Sqlfmt(SqlfmtError),
    /// An error that the original program does not catch, which stops the
    /// program.
    Fatal(FatalError),
}

impl std::fmt::Display for ApiError {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        match self {
            Self::Sqlfmt(e) => write!(f, "{e}"),
            Self::Fatal(e) => write!(f, "{e}"),
        }
    }
}

impl From<SqlfmtError> for ApiError {
    fn from(e: SqlfmtError) -> Self {
        Self::Sqlfmt(e)
    }
}

impl From<FatalError> for ApiError {
    fn from(e: FatalError) -> Self {
        Self::Fatal(e)
    }
}

impl From<crate::exception::MergeError> for ApiError {
    fn from(e: crate::exception::MergeError) -> Self {
        match e {
            crate::exception::MergeError::Sqlfmt(e) => Self::Sqlfmt(e),
            crate::exception::MergeError::CannotMerge => Self::Fatal(FatalError::new(
                "a line that cannot be merged escaped the merger; this is a bug",
            )),
        }
    }
}

impl From<LexError> for ApiError {
    fn from(e: LexError) -> Self {
        match e {
            LexError::Sqlfmt(e) => Self::Sqlfmt(e),
            LexError::Fatal(e) => Self::Fatal(e),
            LexError::ControlFlow(_) => Self::Fatal(FatalError::new(
                "a control-flow error escaped the formatter; this is a bug",
            )),
        }
    }
}

/// Takes a raw query string and a mode as input, returns the formatted query
/// as a string, or raises an error if the string cannot be formatted.
///
/// If mode.fast is false, also performs a safety check to ensure no tokens
/// are dropped from the original input.
pub fn format_string(source_string: &str, mode: &Mode) -> ApiResult<String> {
    let dialect = mode.dialect()?;
    let mut analyzer = dialect.initialize_analyzer(mode.line_length);
    let query = analyzer.parse_query(source_string)?;
    let result = format_query(&query, mode)?;

    if !mode.fast && !mode.check && !mode.diff {
        perform_safety_check(&mut analyzer, &query, &result)?;
    }

    Ok(result)
}

/// Formats an already-parsed query.
fn format_query(query: &Query, mode: &Mode) -> ApiResult<String> {
    let dialect = mode.dialect()?;
    let mut query = query.clone();
    let formatter = QueryFormatter::new(dialect.case_sensitive_names(), mode.line_length);
    formatter.format(&mut query)?;
    Ok(query.render())
}

/// Raises an error if re-lexing the result produces a different set of tokens
/// or comments than the raw query.
///
/// The original program runs this check on the result of every format that it
/// does not trust; it is public so that tests can exercise it directly.
pub fn perform_safety_check(
    analyzer: &mut crate::analyzer::Analyzer,
    raw_query: &Query,
    result: &str,
) -> ApiResult<()> {
    let raw_token_types: Vec<crate::tokens::TokenType> = raw_query
        .tokens()
        .into_iter()
        .map(|t| t.token_type)
        .collect();
    let raw_comment_bodies: Vec<String> = raw_query
        .comments()
        .iter()
        .map(|c| c.body(&raw_query.nodes))
        .collect();
    safety_check(analyzer, &raw_token_types, &raw_comment_bodies, result)
}

/// Runs sqlfmt on all files in the collection of paths, using the specified
/// mode.
///
/// Modifies sql files in place, by default.  Check or diff mode do not modify
/// files, they only create a report.
///
/// Returns a report that can be queried or printed.
pub fn run(files: &[PathBuf], mode: &Mode) -> ApiResult<Report> {
    let mut cache: Cache = if mode.reset_cache {
        cache::clear_cache();
        Cache::new()
    } else {
        cache::load_cache()
    };

    let results = format_many(files, &mut cache, mode)?;

    let report = Report::new(results.clone());

    if !mode.check && !mode.diff {
        update_source_files(&results)?;
    }
    cache::write_cache(&cache, &results, mode).ok();
    Ok(report)
}

/// Takes a list of paths (files or directories) and a mode as an input, and
/// returns paths to individual files that match the input paths (or are
/// contained in its directories) and are not excluded by the mode's exclude
/// glob.
pub fn get_matching_paths(paths: &[PathBuf], mode: &Mode) -> Vec<PathBuf> {
    let include_set = get_included_paths(paths, mode);
    let mut exclude_set: HashSet<PathBuf> = HashSet::new();

    if !mode.exclude.is_empty() {
        for s in &mode.exclude {
            if Path::new(s).is_absolute() {
                exclude_set.extend(glob_paths(s));
            } else {
                let exclude_root = mode.exclude_root.clone().unwrap_or_else(current_dir);
                exclude_set.extend(glob_paths(&exclude_root.join(s).display().to_string()));
            }
        }
    }

    include_set.difference(&exclude_set).cloned().collect()
}

/// Returns the paths to the sql files that sqlfmt formats.
fn get_included_paths(paths: &[PathBuf], mode: &Mode) -> HashSet<PathBuf> {
    let mut include_set: HashSet<PathBuf> = HashSet::new();
    for p in paths {
        if p.as_os_str() == STDIN_PATH || (p.is_file() && mode.matches_extension(p)) {
            include_set.insert(p.clone());
        } else if p.is_dir() {
            let mut children: Vec<PathBuf> = Vec::new();
            if let Ok(entries) = std::fs::read_dir(p) {
                for entry in entries.flatten() {
                    children.push(entry.path());
                }
            }
            // sort the children so that discovery is deterministic
            children.sort();
            include_set.extend(get_included_paths(&children, mode));
        }
    }
    include_set
}

/// Expands a glob pattern into the paths it matches.
fn glob_paths(pattern: &str) -> Vec<PathBuf> {
    let options = glob::MatchOptions {
        case_sensitive: true,
        require_literal_separator: false,
        require_literal_leading_dot: true,
    };
    match glob::glob_with(pattern, options) {
        Ok(paths) => paths.filter_map(Result::ok).collect(),
        Err(_) => Vec::new(),
    }
}

fn current_dir() -> PathBuf {
    std::env::current_dir().unwrap_or_else(|_| PathBuf::from("."))
}

/// Runs sqlfmt on all files in a collection of paths, using the specified
/// mode.
///
/// Returns a list of results.  Does not write formatted queries back to disk.
fn format_many(
    paths: &[PathBuf],
    cache: &mut Cache,
    mode: &Mode,
) -> ApiResult<Vec<SqlFormatResult>> {
    let mut results: Vec<SqlFormatResult> = Vec::new();
    let mut cache_misses: Vec<PathBuf> = Vec::new();
    for path in paths {
        if cache::check_cache(cache, path) {
            results.push(SqlFormatResult {
                source_path: path.clone(),
                source_string: String::new(),
                formatted_string: String::new(),
                encoding: String::new(),
                utf_bom: String::new(),
                exception: None,
                from_cache: true,
            });
        } else {
            cache_misses.push(path.clone());
        }
    }

    if cache_misses.len() > 1 && !mode.single_process {
        // the original program formats every path in this branch, including
        // the paths that were found in the cache
        for path in paths {
            results.push(format_one(path, mode)?);
        }
    } else {
        for path in cache_misses {
            results.push(format_one(&path, mode)?);
        }
    }

    Ok(results)
}

/// Runs format_string on the contents of a single file (found at path).
/// Handles potential user errors in formatted code, and returns a result.
fn format_one(path: &Path, mode: &Mode) -> ApiResult<SqlFormatResult> {
    let (source, encoding_name, utf_bom) = read_path_or_stdin(path, mode)?;
    match format_string(&source, mode) {
        Ok(formatted) => Ok(SqlFormatResult {
            source_path: path.to_path_buf(),
            source_string: source,
            formatted_string: formatted,
            encoding: encoding_name,
            utf_bom,
            exception: None,
            from_cache: false,
        }),
        Err(ApiError::Sqlfmt(e)) => Ok(SqlFormatResult {
            source_path: path.to_path_buf(),
            source_string: source,
            formatted_string: String::new(),
            encoding: encoding_name,
            utf_bom,
            exception: Some(e),
            from_cache: false,
        }),
        Err(other) => Err(other),
    }
}

/// Overwrites the contents of each result's source path with the result's
/// formatted string.
///
/// No-ops for unchanged files, results without a source path, and empty files.
fn update_source_files(results: &[SqlFormatResult]) -> ApiResult<()> {
    for res in results {
        if res.has_changed()
            && res.source_path.as_os_str() != STDIN_PATH
            && !res.formatted_string.is_empty()
        {
            write_file(&res.source_path, &res.formatted_string, &res.encoding)?;
        }
    }
    Ok(())
}

/// Writes text to a file, using the encoding's byte-order mark.
fn write_file(path: &Path, text: &str, encoding_name: &str) -> ApiResult<()> {
    let encoding = Encoding::lookup(encoding_name).map_err(FatalError::new)?;
    let bytes = encoding.encode(text);
    std::fs::write(path, bytes).map_err(|e| {
        ApiError::Fatal(FatalError::new(format!(
            "could not write to {}: {e}",
            path.display()
        )))
    })
}

/// If passed a path, reads the file and returns its contents, the encoding
/// used to read the file, and the utf BOM (or an empty string).
///
/// If passed the path "-", reads stdin.
fn read_path_or_stdin(path: &Path, mode: &Mode) -> ApiResult<(String, String, String)> {
    let encoding_name = normalize_encoding_name(if mode.encoding.eq_ignore_ascii_case("inherit") {
        preferred_encoding()
    } else {
        mode.encoding.clone()
    });

    if path.as_os_str() == STDIN_PATH {
        // the original program does not apply the --encoding option to stdin;
        // it reads stdin with the system codec, which escapes bytes that it
        // cannot decode
        let mut bytes: Vec<u8> = Vec::new();
        std::io::stdin()
            .read_to_end(&mut bytes)
            .map_err(|e| ApiError::Fatal(FatalError::new(e.to_string())))?;
        let source = translate_newlines(&encoding::decode_stdin(&bytes));
        return Ok((source, encoding_name, String::new()));
    }

    let encoding =
        Encoding::lookup(&encoding_name).map_err(|e| ApiError::Fatal(FatalError::new(e)))?;
    let bytes = std::fs::read(path).map_err(|e| {
        ApiError::Fatal(FatalError::new(format!(
            "could not read {}: {e}",
            path.display()
        )))
    })?;
    let source = encoding.decode(&bytes).map_err(|e| {
        ApiError::Fatal(FatalError::new(
            encoding::decode_error(path, &encoding_name, &e).to_string(),
        ))
    })?;

    let mut source = translate_newlines(&source);
    let mut detected_bom = String::new();
    if encoding.detects_bom() {
        for b in encoding.bom_strings() {
            if source.starts_with(b) {
                detected_bom = (*b).to_owned();
                source = source[b.len()..].to_owned();
                break;
            }
        }
    }

    Ok((source, encoding_name, detected_bom))
}

/// Normalizes an encoding name the way the original program does.
fn normalize_encoding_name(name: String) -> String {
    name.to_lowercase().replace('-', "_")
}

/// The encoding that the system uses by default, which the `--encoding
/// inherit` option selects.
///
/// Python reports the codeset of the current locale; for the C and POSIX
/// locales, python enables its utf-8 mode, so the answer is utf-8 either
/// way.
fn preferred_encoding() -> String {
    let locale = ["LC_ALL", "LC_CTYPE", "LANG"]
        .iter()
        .find_map(|key| std::env::var(key).ok())
        .filter(|value| !value.is_empty())
        .unwrap_or_else(|| "C.UTF-8".to_owned());
    match locale.split('.').nth(1) {
        Some(codeset) => codeset.to_owned(),
        None => "UTF-8".to_owned(),
    }
}

/// Translates all line endings to a single newline, the way python's
/// universal newlines do.
fn translate_newlines(s: &str) -> String {
    s.replace("\r\n", "\n").replace('\r', "\n")
}

/// Raises an error if re-lexing the result produces a different set of tokens
/// than the original.
fn safety_check(
    analyzer: &mut crate::analyzer::Analyzer,
    raw_token_types: &[crate::tokens::TokenType],
    raw_comment_bodies: &[String],
    result: &str,
) -> ApiResult<()> {
    let result_query = analyzer.parse_query(result)?;

    let filtered_raw_tokens: Vec<_> = raw_token_types
        .iter()
        .copied()
        .filter(|t| t.is_equivalent_in_output())
        .collect();
    let filtered_result_tokens: Vec<_> = result_query
        .tokens()
        .into_iter()
        .filter(|t| t.token_type.is_equivalent_in_output())
        .map(|t| t.token_type)
        .collect();

    if filtered_raw_tokens != filtered_result_tokens {
        let raw_len = filtered_raw_tokens.len();
        let result_len = filtered_result_tokens.len();
        let mut mismatch_pos = 0;
        let mut mismatch_raw = "None".to_owned();
        let mut mismatch_res = "None".to_owned();
        for (i, (raw, res)) in filtered_raw_tokens
            .iter()
            .zip(filtered_result_tokens.iter())
            .enumerate()
        {
            if raw != res {
                mismatch_pos = i;
                mismatch_raw = format!("{raw:?}");
                mismatch_res = format!("{res:?}");
                break;
            }
        }
        return Err(ApiError::Sqlfmt(SqlfmtError::Equivalence(format!(
            "There was a problem formatting your query that caused the safety check to fail. \
             Please open an issue. Raw query was {raw_len} tokens; formatted query was \
             {result_len} tokens. First mismatching token at position {mismatch_pos}: raw: \
             {mismatch_raw}; result: {mismatch_res}."
        ))));
    }

    let stripped_raw: String = raw_comment_bodies
        .iter()
        .flat_map(|c| c.split_whitespace())
        .collect();
    let result_comment_bodies: Vec<String> = result_query
        .comments()
        .iter()
        .map(|c| c.body(&result_query.nodes))
        .collect();
    let stripped_res: String = result_comment_bodies
        .iter()
        .flat_map(|c| c.split_whitespace())
        .collect();

    if stripped_raw != stripped_res {
        let raw_len = stripped_raw.chars().count();
        let result_len = stripped_res.chars().count();
        let mut mismatch_pos = 0;
        let mut mismatch_raw = String::new();
        let mut mismatch_res = String::new();
        for (i, (raw, res)) in stripped_raw.chars().zip(stripped_res.chars()).enumerate() {
            if raw != res {
                mismatch_pos = i;
                mismatch_raw = stripped_raw.chars().skip(i).take(25).collect();
                mismatch_res = stripped_res.chars().skip(i).take(25).collect();
                break;
            }
        }
        return Err(ApiError::Sqlfmt(SqlfmtError::Equivalence(format!(
            "There was a problem formatting your query that caused the safety check to fail. \
             Please open an issue. Raw query had {raw_len} comment characters; formatted query \
             had {result_len} comment characters. First mismatching character at position \
             {mismatch_pos}: raw: {mismatch_raw}; result: {mismatch_res}."
        ))));
    }

    Ok(())
}
