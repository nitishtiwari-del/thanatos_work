//! The sqlfmt command line interface.
//!
//! The original program is built on a python cli library; this module
//! implements the same interface: the same options, environment variables,
//! help text, error messages, and exit statuses.

use std::path::{Path, PathBuf};

use crate::api::{self, ApiError};
use crate::config;
use crate::difflib::get_close_matches;
use crate::exception::FatalError;
use crate::mode::Mode;
use crate::report::{echo, STDIN_PATH};

/// The version of sqlfmt, which the --version option prints.
pub const VERSION: &str = "0.32.0";

/// The name that the program is invoked as.
const PROG_NAME: &str = "sqlfmt";

/// The maximum width of the first column of the options list, and the number
/// of spaces between the columns.
const COL_MAX: usize = 30;
const COL_SPACING: usize = 2;

/// The width of the help text: the terminal width, clamped to 80 columns,
/// less two.
const WIDTH: usize = 78;

/// The help text of the sqlfmt command, which the --help option prints.
const HELP: &str = "sqlfmt formats your dbt SQL files so you don't have to.\n\nThe FILES \
                     argument can be one or many paths to sql files (or directories), or use \
                     \"-\" to use stdin.\n\nExit codes: 0 indicates success, 1 indicates failed \
                     check, 2 indicates a handled exception caused by errors in one or more \
                     user code files.\n\nhttps://sqlfmt.com for documentation and more \
                     information.";

/// The kind of value that an option takes.
#[derive(Debug, Clone, PartialEq, Eq)]
enum ParamKind {
    /// A boolean flag, which takes no value.
    Flag,
    /// A boolean flag pair, whose secondary name sets the opposite value.
    FlagPair,
    Int,
    Choice(&'static [&'static str]),
    Text,
    /// A path that must exist.
    Path,
}

/// A command line option.
struct OptionSpec {
    /// The name of the field of the mode that this option sets.
    name: &'static str,
    /// The primary option names, in the order they are declared.
    opts: &'static [&'static str],
    /// The secondary option names: the "off" half of a flag pair.
    secondary_opts: &'static [&'static str],
    envvar: Option<&'static str>,
    kind: ParamKind,
    help: &'static str,
    /// The term for this option in the help text.
    term: &'static str,
    /// The hint for this option in error messages.
    hint: &'static str,
    /// Whether an option can be passed more than once.
    multiple: bool,
}

impl OptionSpec {
    /// True if this option takes a value on the command line.
    fn takes_value(&self) -> bool {
        !matches!(self.kind, ParamKind::Flag | ParamKind::FlagPair)
    }

    /// The flag's value when it is passed with its primary name.
    fn flag_value(&self, opt_name: &str) -> bool {
        !self.secondary_opts.contains(&opt_name)
    }
}

/// The options of the sqlfmt command, in the order they are declared.
const OPTIONS: &[OptionSpec] = &[
    OptionSpec {
        name: "version",
        opts: &["--version"],
        secondary_opts: &[],
        envvar: None,
        kind: ParamKind::Flag,
        help: "Show the version and exit.",
        term: "--version",
        hint: "'--version'",
        multiple: false,
    },
    OptionSpec {
        name: "check",
        opts: &["--check"],
        secondary_opts: &[],
        envvar: Some("SQLFMT_CHECK"),
        kind: ParamKind::Flag,
        help: "Fail with an exit code of 1 if source files are not formatted to spec. Do not \
               write formatted queries to files.",
        term: "--check",
        hint: "'--check'",
        multiple: false,
    },
    OptionSpec {
        name: "diff",
        opts: &["--diff"],
        secondary_opts: &[],
        envvar: Some("SQLFMT_DIFF"),
        kind: ParamKind::Flag,
        help: "Print a diff of any formatting changes to stdout. Fails like --check on any \
               changes. Do not write formatted queries to files.",
        term: "--diff",
        hint: "'--diff'",
        multiple: false,
    },
    OptionSpec {
        name: "exclude",
        opts: &["--exclude"],
        secondary_opts: &[],
        envvar: Some("SQLFMT_EXCLUDE"),
        kind: ParamKind::Text,
        help: "A string that is passed to glob.glob as a pathname; any matching files returned \
               by glob will be excluded from FILES and not formatted. Note that glob is \
               relative to the current working directory when sqlfmt is called. To exclude \
               multiple globs, repeat the --exclude option.",
        term: "--exclude TEXT",
        hint: "'--exclude'",
        multiple: true,
    },
    OptionSpec {
        name: "encoding",
        opts: &["--encoding"],
        secondary_opts: &[],
        envvar: Some("SQLFMT_ENCODING"),
        kind: ParamKind::Text,
        help: "The encoding to use when reading and writing .sql files. Defaults to utf-8. Set \
               to 'inherit' to read the system default encoding. utf encodings will detect and \
               preserve the BOM if one is present.",
        term: "--encoding TEXT",
        hint: "'--encoding'",
        multiple: false,
    },
    OptionSpec {
        name: "fast",
        opts: &["--fast"],
        secondary_opts: &["--safe"],
        envvar: Some("SQLFMT_FAST"),
        kind: ParamKind::FlagPair,
        help: "By default, sqlfmt re-processes the output it produces in order to run a safety \
               check and ensure that all tokens from the input are present in the output. This \
               can add 15-20% to the processing time for new files. To disable this safety \
               check, use the --fast option. To force the safety check, use --safe.",
        term: "--fast / --safe",
        hint: "'--fast' / '--safe'",
        multiple: false,
    },
    OptionSpec {
        name: "single_process",
        opts: &["--single-process"],
        secondary_opts: &[],
        envvar: Some("SQLFMT_SINGLE_PROCESS"),
        kind: ParamKind::Flag,
        help: "Run sqlfmt in a single process, even when formatting multiple files. If not set, \
               defaults to multiprocessing using as many cores as possible.",
        term: "--single-process",
        hint: "'--single-process'",
        multiple: false,
    },
    OptionSpec {
        name: "reset_cache",
        opts: &["-k", "--reset-cache"],
        secondary_opts: &[],
        envvar: Some("SQLFMT_RESET_CACHE"),
        kind: ParamKind::Flag,
        help: "Clear the sqlfmt cache before running, effectively forcing sqlfmt to operate on \
               every file. Will slow down runs.",
        term: "-k, --reset-cache",
        hint: "'-k' / '--reset-cache'",
        multiple: false,
    },
    OptionSpec {
        name: "no_jinjafmt",
        opts: &["--no-jinjafmt"],
        secondary_opts: &[],
        envvar: Some("SQLFMT_NO_JINJAFMT"),
        kind: ParamKind::Flag,
        help: "Do not format jinja tags (the code between the curlies). Only necessary to \
               specify this flag if sqlfmt was installed with the jinjafmt extra, or if black \
               was already available in this environment.",
        term: "--no-jinjafmt",
        hint: "'--no-jinjafmt'",
        multiple: false,
    },
    OptionSpec {
        name: "line_length",
        opts: &["-l", "--line-length"],
        secondary_opts: &[],
        envvar: Some("SQLFMT_LINE_LENGTH"),
        kind: ParamKind::Int,
        help: "The maximum line length allowed in output files. Default is 88.",
        term: "-l, --line-length INTEGER",
        hint: "'-l' / '--line-length'",
        multiple: false,
    },
    OptionSpec {
        name: "verbose",
        opts: &["-v", "--verbose"],
        secondary_opts: &[],
        envvar: Some("SQLFMT_VERBOSE"),
        kind: ParamKind::Flag,
        help: "Prints more information to stderr.",
        term: "-v, --verbose",
        hint: "'-v' / '--verbose'",
        multiple: false,
    },
    OptionSpec {
        name: "quiet",
        opts: &["-q", "--quiet"],
        secondary_opts: &[],
        envvar: Some("SQLFMT_QUIET"),
        kind: ParamKind::Flag,
        help: "Stop emitting all non-critical output. Error messages will still be emitted \
               (which can silenced by 2>/dev/null).",
        term: "-q, --quiet",
        hint: "'-q' / '--quiet'",
        multiple: false,
    },
    OptionSpec {
        name: "no_progressbar",
        opts: &["--no-progressbar"],
        secondary_opts: &[],
        envvar: Some("SQLFMT_NO_PROGRESSBAR"),
        kind: ParamKind::Flag,
        help: "Never prints a progressbar to stderr.",
        term: "--no-progressbar",
        hint: "'--no-progressbar'",
        multiple: false,
    },
    OptionSpec {
        name: "no_color",
        opts: &["--no-color"],
        secondary_opts: &[],
        envvar: Some("SQLFMT_NO_COLOR"),
        kind: ParamKind::Flag,
        help: "Removes color codes from all output, including diffs. Alternatively, set the \
               NO_COLOR environment variable. See https://no-color.org/ for more details.",
        term: "--no-color",
        hint: "'--no-color'",
        multiple: false,
    },
    OptionSpec {
        name: "force_color",
        opts: &["--force-color"],
        secondary_opts: &[],
        envvar: Some("SQLFMT_FORCE_COLOR"),
        kind: ParamKind::Flag,
        help: "sqlfmt output is colorized by default. However, if you have the NO_COLOR env var \
               set, and still want sqlfmt to colorize output, you can use --force-color to \
               override the env var.",
        term: "--force-color",
        hint: "'--force-color'",
        multiple: false,
    },
    OptionSpec {
        name: "dialect_name",
        opts: &["-d", "--dialect"],
        secondary_opts: &[],
        envvar: Some("SQLFMT_DIALECT"),
        kind: ParamKind::Choice(&["polyglot", "clickhouse"]),
        help: "The SQL dialect for the target files. Nearly all dialects are supported by the \
               default polyglot dialect. Select the ClickHouse dialect to respect case \
               sensitivity in function, field, and alias names.",
        term: "-d, --dialect [polyglot|clickhouse]",
        hint: "'-d' / '--dialect'",
        multiple: false,
    },
    OptionSpec {
        name: "config_path",
        opts: &["--config"],
        secondary_opts: &[],
        envvar: Some("SQLFMT_CONFIG"),
        kind: ParamKind::Path,
        help: "A path to a `pyproject.toml` file. Options passed at the command line will \
               override settings in this file.",
        term: "--config FILE",
        hint: "'--config'",
        multiple: false,
    },
    OptionSpec {
        name: "help",
        opts: &["--help"],
        secondary_opts: &[],
        envvar: None,
        kind: ParamKind::Flag,
        help: "Show this message and exit.",
        term: "--help",
        hint: "'--help'",
        multiple: false,
    },
];

/// The value of a single option.
#[derive(Debug, Clone, PartialEq, Eq)]
enum ParamValue {
    Flag(bool),
    Int(i64),
    Text(String),
    List(Vec<String>),
}

/// The parsed command line.
#[derive(Debug, Default)]
struct ParsedParams {
    /// The values of the options, in the order that the parser collected
    /// them.
    values: Vec<(&'static str, ParamValue)>,
    /// The names of the options that the user passed on the command line.
    from_command_line: Vec<&'static str>,
    files: Vec<PathBuf>,
}

/// An error that the cli reports to the user.
struct UsageError {
    message: String,
    /// Whether the usage block is printed before the message.
    show_usage: bool,
    /// What the program does with the error.
    kind: UsageErrorKind,
}

/// What the program does with an error from the parser.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
enum UsageErrorKind {
    /// Print the message and exit with status 2.
    Error,
    /// Print the help text and exit successfully.
    Help,
    /// Print the version and exit successfully.
    Version,
}

impl UsageError {
    fn new(message: String, show_usage: bool) -> Self {
        Self {
            message,
            show_usage,
            kind: UsageErrorKind::Error,
        }
    }
}

/// The usage line for the sqlfmt command.
fn usage() -> String {
    "Usage: sqlfmt [OPTIONS] [FILES]...".to_owned()
}

/// The usage block, with the hint that follows it.
fn usage_hint() -> String {
    format!("{}\nTry '{PROG_NAME} --help' for help.\n", usage())
}

/// The help text for the sqlfmt command.
fn help_text() -> String {
    let mut out = String::new();
    out.push_str(&usage());
    out.push_str("\n\n");

    // the description, re-wrapped with a two-space indent
    for paragraph in HELP.split("\n\n") {
        out.push_str(&crate::textwrap::fill(paragraph, WIDTH, "  ", "  "));
        out.push_str("\n\n");
    }

    // the options
    out.push_str("Options:\n");
    let max_width = OPTIONS
        .iter()
        .map(|spec| spec.term.chars().count())
        .max()
        .unwrap_or(0);
    let first_col = max_width.min(COL_MAX) + COL_SPACING;
    // the help column is indented two spaces past the option column, because
    // the options are in an indented section
    let help_col = first_col + 2;
    for spec in OPTIONS {
        out.push_str("  ");
        out.push_str(spec.term);
        let help_width = WIDTH.saturating_sub(help_col).max(10);
        let lines = if spec.term.chars().count() <= first_col - COL_SPACING {
            let pad = " ".repeat(first_col - spec.term.chars().count());
            out.push_str(&pad);
            crate::textwrap::wrap(spec.help, help_width, "", "")
        } else {
            // the term is too long for the column, so the help starts on the
            // next line
            out.push('\n');
            out.push_str(&" ".repeat(help_col));
            crate::textwrap::wrap(spec.help, help_width, "", "")
        };
        if let Some(first) = lines.first() {
            out.push_str(first);
            out.push('\n');
        }
        for line in lines.iter().skip(1) {
            out.push_str(&" ".repeat(help_col));
            out.push_str(line);
            out.push('\n');
        }
    }

    out.trim_end_matches('\n').to_owned()
}

/// Parses the arguments that the program was called with, excluding the name
/// of the program itself.
fn parse_args(args: &[String]) -> Result<ParsedParams, UsageError> {
    let mut params = ParsedParams::default();
    // the args that the options have not consumed
    let mut largs: Vec<String> = Vec::new();
    let mut rargs: Vec<String> = args.to_vec();

    while !rargs.is_empty() {
        let arg = rargs.remove(0);
        if arg == "--" {
            break;
        }
        if arg.starts_with('-') && arg.chars().count() > 1 {
            process_opts(&arg, &mut rargs, &mut params)?;
        } else {
            largs.push(arg);
        }
    }

    // the remaining args are the files
    largs.extend(rargs);
    for arg in largs {
        let resolved = resolve_path(&arg);
        if resolved.as_os_str() != STDIN_PATH && !resolved.exists() {
            return Err(UsageError::new(
                format!("Invalid value for '[FILES]...': Path '{arg}' does not exist."),
                true,
            ));
        }
        params.files.push(resolved);
    }

    // apply the values from the environment for the options that the user did
    // not pass on the command line
    for spec in OPTIONS {
        if params.from_command_line.contains(&spec.name) {
            continue;
        }
        if let Some(values) = env_values(spec) {
            for value in values {
                process_value(spec, "", Some(value), false, &mut params)?;
            }
        }
    }

    Ok(params)
}

/// Handles an argument that starts with an option prefix.
fn process_opts(
    arg: &str,
    rargs: &mut Vec<String>,
    params: &mut ParsedParams,
) -> Result<(), UsageError> {
    // long option handling happens in two parts: the first part is supporting
    // explicitly attached values, like --encoding=utf-16
    let (long_opt, explicit_value) = match arg.split_once('=') {
        Some((opt, value)) => (opt.to_owned(), Some(value.to_owned())),
        None => (arg.to_owned(), None),
    };

    match match_long_opt(&long_opt, explicit_value, rargs, params)? {
        MatchResult::Matched => Ok(()),
        // the long option matching failed, and we need to try the short
        // options; however, if we have a two character option prefix (like
        // --foo), we do not dispatch to the short option code and instead
        // raise the no option error
        MatchResult::NoMatch if !arg.starts_with("--") => process_short_opts(arg, rargs, params),
        MatchResult::NoMatch => {
            let mut message = format!("No such option '{long_opt}'.");
            let possibilities = get_close_matches(&long_opt, &long_option_names());
            if !possibilities.is_empty() {
                message.push(' ');
                message.push_str(&format_possibilities(&possibilities));
            }
            Err(UsageError::new(message, true))
        }
    }
}

enum MatchResult {
    Matched,
    NoMatch,
}

/// Tries to match `arg` against the long names of the options.
fn match_long_opt(
    arg: &str,
    explicit_value: Option<String>,
    rargs: &mut Vec<String>,
    params: &mut ParsedParams,
) -> Result<MatchResult, UsageError> {
    let spec = match OPTIONS.iter().find(|spec| {
        spec.opts
            .iter()
            .chain(spec.secondary_opts.iter())
            .any(|o| *o == arg)
    }) {
        Some(spec) => spec,
        None => return Ok(MatchResult::NoMatch),
    };

    let takes_value = spec.takes_value();
    let mut value = None;
    if takes_value {
        if let Some(explicit) = explicit_value {
            rargs.insert(0, explicit);
        }
        if rargs.is_empty() {
            return Err(UsageError::new(
                format!("Option '{arg}' requires an argument."),
                false,
            ));
        }
        value = Some(rargs.remove(0));
    } else if explicit_value.is_some() {
        return Err(UsageError::new(
            format!("Option '{arg}' does not take a value."),
            false,
        ));
    }

    process_value(spec, arg, value, true, params)?;
    Ok(MatchResult::Matched)
}

/// Processes a string of short options, like "-vk".
fn process_short_opts(
    arg: &str,
    rargs: &mut Vec<String>,
    params: &mut ParsedParams,
) -> Result<(), UsageError> {
    let chars: Vec<char> = arg.chars().skip(1).collect();
    let mut i = 0;
    for ch in chars {
        i += 1;
        let opt = format!("-{ch}");
        let spec = match OPTIONS.iter().find(|spec| {
            spec.opts
                .iter()
                .chain(spec.secondary_opts.iter())
                .any(|o| *o == opt)
        }) {
            Some(spec) => spec,
            None => {
                // the original program does not suggest options for short
                // option names
                return Err(UsageError::new(format!("No such option '{opt}'."), true));
            }
        };
        let mut value = None;
        if spec.takes_value() {
            // any characters left in arg are the value
            let rest: String = arg.chars().skip(i).collect();
            if !rest.is_empty() {
                rargs.insert(0, rest);
                i = arg.chars().count();
            }
            if rargs.is_empty() {
                return Err(UsageError::new(
                    format!("Option '{opt}' requires an argument."),
                    false,
                ));
            }
            value = Some(rargs.remove(0));
        }
        process_value(spec, &opt, value, true, params)?;
    }
    Ok(())
}

/// Records the value of an option, after converting it to the option's type.
fn process_value(
    spec: &OptionSpec,
    opt_name: &str,
    value: Option<String>,
    from_command_line: bool,
    params: &mut ParsedParams,
) -> Result<(), UsageError> {
    if spec.name == "help" {
        // the help option is eager: it stops parsing and prints the help text
        return Err(UsageError {
            message: String::new(),
            show_usage: false,
            kind: UsageErrorKind::Help,
        });
    }
    if spec.name == "version" {
        // the version option is eager: it stops parsing and prints the version
        return Err(UsageError {
            message: String::new(),
            show_usage: false,
            kind: UsageErrorKind::Version,
        });
    }

    let value = match (&spec.kind, value) {
        (ParamKind::Flag, value) => match value.as_deref() {
            // a flag passed with no value is on
            None => ParamValue::Flag(true),
            Some(value) => match bool_from_str(value) {
                Some(b) => ParamValue::Flag(b),
                None => {
                    return Err(UsageError::new(
                        format!(
                            "Invalid value for {}: '{value}' is not a valid boolean. \
                             Recognized values: , 0, 1, f, false, n, no, off, on, t, true, y, yes",
                            spec.hint
                        ),
                        true,
                    ))
                }
            },
        },
        (ParamKind::FlagPair, value) => match value.as_deref() {
            // a flag pair is passed with one of its names; the name decides the
            // value, and the value can also come from the environment
            None => ParamValue::Flag(spec.flag_value(opt_name)),
            Some(value) => match bool_from_str(value) {
                Some(b) => ParamValue::Flag(b),
                None => {
                    return Err(UsageError::new(
                        format!(
                            "Invalid value for {}: '{value}' is not a valid boolean. \
                             Recognized values: , 0, 1, f, false, n, no, off, on, t, true, y, yes",
                            spec.hint
                        ),
                        true,
                    ))
                }
            },
        },
        (ParamKind::Int, Some(value)) => match value.parse::<i64>() {
            Ok(i) => ParamValue::Int(i),
            Err(_) => {
                return Err(UsageError::new(
                    format!(
                        "Invalid value for {}: '{value}' is not a valid integer.",
                        spec.hint
                    ),
                    true,
                ))
            }
        },
        (ParamKind::Choice(choices), Some(value)) => {
            match choices.iter().find(|c| c.eq_ignore_ascii_case(&value)) {
                Some(choice) => ParamValue::Text((*choice).to_owned()),
                None => {
                    return Err(UsageError::new(
                        format!(
                            "Invalid value for {}: '{value}' is not one of {}.",
                            spec.hint,
                            choices
                                .iter()
                                .map(|c| format!("'{c}'"))
                                .collect::<Vec<_>>()
                                .join(", ")
                        ),
                        true,
                    ))
                }
            }
        }
        (ParamKind::Text, Some(value)) if spec.multiple => {
            // an option that can be passed more than once collects all of its
            // values
            match params
                .values
                .iter_mut()
                .find(|(name, _)| *name == spec.name)
            {
                Some((_, ParamValue::List(items))) => items.push(value),
                _ => params
                    .values
                    .push((spec.name, ParamValue::List(vec![value]))),
            }
            if from_command_line {
                params.from_command_line.push(spec.name);
            }
            return Ok(());
        }
        (ParamKind::Text, Some(value)) => ParamValue::Text(value),
        (ParamKind::Path, Some(value)) => {
            let p = resolve_path(&value);
            if !p.exists() {
                return Err(UsageError::new(
                    format!(
                        "Invalid value for {}: File '{value}' does not exist.",
                        spec.hint
                    ),
                    true,
                ));
            }
            ParamValue::Text(p.display().to_string())
        }
        (kind, value) => {
            return Err(UsageError::new(
                format!("internal error: unexpected value {value:?} for {kind:?}"),
                false,
            ))
        }
    };
    params.values.push((spec.name, value));
    if from_command_line {
        params.from_command_line.push(spec.name);
    }
    Ok(())
}

/// The names of every option, for the "did you mean" suggestions.
fn long_option_names() -> Vec<String> {
    OPTIONS
        .iter()
        .flat_map(|spec| {
            spec.opts
                .iter()
                .chain(spec.secondary_opts.iter())
                .filter(|o| o.starts_with("--"))
                .map(|o| o.to_string())
                .collect::<Vec<String>>()
        })
        .collect()
}

/// Formats the possibilities for an unknown option.
///
/// The possibilities are sorted, the way the original program formats them.
fn format_possibilities(possibilities: &[String]) -> String {
    let mut sorted = possibilities.to_vec();
    sorted.sort();
    let joined = sorted
        .iter()
        .map(|p| format!("'{p}'"))
        .collect::<Vec<_>>()
        .join(", ");
    if possibilities.len() == 1 {
        format!("Did you mean {joined}?")
    } else {
        format!("(Did you mean one of: {joined}?)")
    }
}

/// Resolves a path, making it absolute and resolving symlinks.
fn resolve_path(path: &str) -> PathBuf {
    if path == STDIN_PATH {
        return PathBuf::from(STDIN_PATH);
    }
    match std::fs::canonicalize(path) {
        Ok(p) => p,
        Err(_) => {
            let p = Path::new(path);
            if p.is_absolute() {
                PathBuf::from(path)
            } else {
                std::env::current_dir()
                    .unwrap_or_else(|_| PathBuf::from("."))
                    .join(path)
            }
        }
    }
}

/// Converts a string to a boolean the way the original program does: with the
/// boolean states that its cli library accepts.
fn bool_from_str(value: &str) -> Option<bool> {
    match value.to_lowercase().as_str() {
        "1" | "yes" | "true" | "on" | "t" | "y" => Some(true),
        "0" | "no" | "false" | "off" | "f" | "n" => Some(false),
        // the absence of a value is false
        "" => Some(false),
        _ => None,
    }
}

/// The values from the environment for an option, split for the options that
/// take more than one value.
fn env_values(spec: &OptionSpec) -> Option<Vec<String>> {
    let envvar = spec.envvar?;
    let value = std::env::var(envvar).ok()?;
    if value.is_empty() {
        return None;
    }
    if spec.multiple {
        Some(value.split_whitespace().map(|s| s.to_owned()).collect())
    } else {
        Some(vec![value])
    }
}

/// The errors that stop the sqlfmt command.
enum CliError {
    Usage(UsageError),
    Fatal(FatalError),
}

impl From<FatalError> for CliError {
    fn from(e: FatalError) -> Self {
        Self::Fatal(e)
    }
}

impl std::fmt::Display for CliError {
    /// The message of a fatal error.  The program does not print it, because
    /// the original program's traceback is not compared; it is available to
    /// library callers and tests.
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        match self {
            Self::Fatal(e) => write!(f, "{e}"),
            Self::Usage(e) => write!(f, "{}", e.message),
        }
    }
}

/// The sqlfmt command.  Returns the program's exit status.
pub fn sqlfmt<I: IntoIterator<Item = String>>(args: I) -> i32 {
    let args: Vec<String> = args.into_iter().collect();
    match try_sqlfmt(&args) {
        Ok(code) => code,
        Err(CliError::Usage(e)) => {
            if e.show_usage {
                echo(&usage_hint(), true, true);
            }
            match e.kind {
                UsageErrorKind::Error => {
                    echo(&format!("Error: {}", e.message), true, true);
                    2
                }
                UsageErrorKind::Help => {
                    echo(&help_text(), false, true);
                    0
                }
                UsageErrorKind::Version => {
                    echo(&format!("{PROG_NAME}, version {VERSION}"), false, true);
                    0
                }
            }
        }
        Err(CliError::Fatal(_)) => 1,
    }
}

fn try_sqlfmt(args: &[String]) -> Result<i32, CliError> {
    let params = parse_args(args).map_err(CliError::Usage)?;

    if params.files.is_empty() {
        show_welcome_message();
        return Ok(0);
    }

    // the resolved --config path, if the user passed one
    let config_path = params
        .values
        .iter()
        .find(|(name, _)| *name == "config_path")
        .map(|(_, value)| match value {
            ParamValue::Text(path) => PathBuf::from(path),
            _ => PathBuf::new(),
        });

    // load the config file, then apply the options that the user passed
    let config = config::load_config_file(&params.files, config_path.as_deref())?;
    let mut mode = Mode::new();
    config::apply_config(&mut mode, &config)?;
    for (name, value) in &params.values {
        if *name == "config_path" {
            continue;
        }
        match value {
            ParamValue::Flag(b) => set_flag(&mut mode, name, *b),
            ParamValue::Int(i) if *name == "line_length" => mode.line_length = *i as usize,
            ParamValue::Text(s) => set_text(&mut mode, name, s),
            ParamValue::List(items) if *name == "exclude" => mode.exclude = items.clone(),
            _ => {}
        }
    }

    let matched_files = api::get_matching_paths(&params.files, &mode);
    let report = match api::run(&matched_files, &mode) {
        Ok(report) => report,
        Err(ApiError::Fatal(e)) => return Err(CliError::Fatal(e)),
        // an error here means that sqlfmt could not even start; the api
        // reports errors in user code through the report
        Err(ApiError::Sqlfmt(e)) => return Err(CliError::Fatal(FatalError::new(e.to_string()))),
    };
    report.display_report(&mode);

    if report.number_errored() > 0 {
        Ok(2)
    } else if (mode.check || mode.diff) && report.number_changed() > 0 {
        Ok(1)
    } else {
        Ok(0)
    }
}

/// Sets a boolean field of the mode.
fn set_flag(mode: &mut Mode, name: &str, value: bool) {
    match name {
        "check" => mode.check = value,
        "diff" => mode.diff = value,
        "fast" => mode.fast = value,
        "single_process" => mode.single_process = value,
        "reset_cache" => mode.reset_cache = value,
        "no_jinjafmt" => mode.no_jinjafmt = value,
        "verbose" => mode.verbose = value,
        "quiet" => mode.quiet = value,
        "no_progressbar" => mode.no_progressbar = value,
        "no_color" => mode.no_color = value,
        "force_color" => mode.force_color = value,
        _ => {}
    }
}

/// Sets a string field of the mode.
fn set_text(mode: &mut Mode, name: &str, value: &str) {
    match name {
        "dialect_name" => mode.dialect_name = value.to_owned(),
        "encoding" => mode.encoding = value.to_owned(),
        _ => {}
    }
}

/// Prints a nice welcome message for new users who might accidentally enter
/// `$ sqlfmt` without any arguments.
fn show_welcome_message() {
    let art = r"
               _  __           _
              | |/ _|         | |
     ___  __ _| | |_ _ __ ___ | |_
    / __|/ _` | |  _| '_ ` _ \| __|
    \__ \ (_| | | | | | | | | | |_
    |___/\__, |_|_| |_| |_| |_|\__|
            | |
            |_|";
    echo(art, true, true);
    let message = "\n    sqlfmt formats your dbt SQL files so you don't have to.\n    For more \
                   information, visit https://sqlfmt.com\n\n    To get started, try:\n    ";
    echo(message, true, true);

    let commands = [
        (
            "sqlfmt .",
            "format all files nested in the current dir (note the '.')",
        ),
        ("sqlfmt path/to/file.sql", "format file.sql only"),
        (
            "sqlfmt . --check",
            "check formatting of all files, exit with code 1 on changes",
        ),
        (
            "sqlfmt . --diff",
            "print diff resulting from formatting all files",
        ),
        (
            "sqlfmt -",
            "format text received through stdin, write result to stdout",
        ),
        (
            "sqlfmt --help",
            "show more options and other usage information",
        ),
    ];
    let margin = commands
        .iter()
        .map(|(cmd, _)| cmd.chars().count())
        .max()
        .unwrap_or(0);
    for (cmd, desc) in commands {
        let styled_cmd = crate::report::style(
            &format!("{cmd:<margin$}"),
            Some(crate::report::Color::White),
            Some(crate::report::Color::BrightBlack),
            true,
        );
        echo(&format!("    {styled_cmd} {desc}"), true, true);
    }
    echo("\n", true, true);
}
