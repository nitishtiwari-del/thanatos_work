//! The command line interface.
//!
//! The original is built on click, so this module reproduces the parts of
//! click that are visible to a user of sqlfmt: the option syntax, the
//! `SQLFMT_*` environment variables, the order options are converted in, and
//! the text of usage errors and the help message.

use std::collections::BTreeSet;
use std::path::{Path, PathBuf};

use crate::api;
use crate::config::load_config_file;
use crate::diff;
use crate::error::{Error, FatalError};
use crate::help;
use crate::mode::Mode;
use crate::report::stdin_path;

const PROG: &str = "sqlfmt";
const VERSION: &str = env!("CARGO_PKG_VERSION");
const USAGE: &str = "Usage: sqlfmt [OPTIONS] [FILES]...";

const HELP_TEXT: &str = "\
sqlfmt formats your dbt SQL files so you don't have to.

The FILES argument can be one or many paths to sql files (or directories), or \
use \"-\" to use stdin.

Exit codes: 0 indicates success, 1 indicates failed check, 2 indicates a \
handled exception caused by errors in one or more user code files.

https://sqlfmt.com for documentation and more information.";

const BOOL_STATES: &str = ", 0, 1, f, false, n, no, off, on, t, true, y, yes";

/// What an option expects after its name.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
enum Kind {
    Flag,
    Text,
    /// A repeatable option; its environment value is split on whitespace.
    MultipleText,
    Integer,
    Choice(&'static [&'static str]),
    /// A path that must exist.
    File,
}

struct OptionSpec {
    name: &'static str,
    short: Option<&'static str>,
    long: &'static str,
    /// The off switch of a `--fast / --safe` style flag.
    secondary: Option<&'static str>,
    kind: Kind,
    envvar: Option<&'static str>,
    help: &'static str,
}

impl OptionSpec {
    /// The hint click uses to refer to this option in error messages.
    fn error_hint(&self) -> String {
        match self.short {
            Some(short) => format!("'{short}' / '{}'", self.long),
            None => format!("'{}'", self.long),
        }
    }

    /// The left column of the help message.
    fn help_name(&self) -> String {
        let mut name = match self.short {
            Some(short) => format!("{short}, {}", self.long),
            None => self.long.to_string(),
        };
        if let Some(secondary) = self.secondary {
            name.push_str(" / ");
            name.push_str(secondary);
        }
        match self.kind {
            Kind::Text | Kind::MultipleText => name.push_str(" TEXT"),
            Kind::Integer => name.push_str(" INTEGER"),
            Kind::Choice(choices) => name.push_str(&format!(" [{}]", choices.join("|"))),
            Kind::File => name.push_str(" FILE"),
            Kind::Flag => {}
        }
        name
    }

    fn takes_value(&self) -> bool {
        !matches!(self.kind, Kind::Flag)
    }
}

const OPTIONS: &[OptionSpec] = &[
    OptionSpec {
        name: "version",
        short: None,
        long: "--version",
        secondary: None,
        kind: Kind::Flag,
        envvar: None,
        help: "Show the version and exit.",
    },
    OptionSpec {
        name: "check",
        short: None,
        long: "--check",
        secondary: None,
        kind: Kind::Flag,
        envvar: Some("SQLFMT_CHECK"),
        help: "Fail with an exit code of 1 if source files are not formatted to spec. \
               Do not write formatted queries to files.",
    },
    OptionSpec {
        name: "diff",
        short: None,
        long: "--diff",
        secondary: None,
        kind: Kind::Flag,
        envvar: Some("SQLFMT_DIFF"),
        help: "Print a diff of any formatting changes to stdout. Fails like --check on \
               any changes. Do not write formatted queries to files.",
    },
    OptionSpec {
        name: "exclude",
        short: None,
        long: "--exclude",
        secondary: None,
        kind: Kind::MultipleText,
        envvar: Some("SQLFMT_EXCLUDE"),
        help: "A string that is passed to glob.glob as a pathname; any matching files \
               returned by glob will be excluded from FILES and not formatted. Note \
               that glob is relative to the current working directory when sqlfmt is \
               called. To exclude multiple globs, repeat the --exclude option.",
    },
    OptionSpec {
        name: "encoding",
        short: None,
        long: "--encoding",
        secondary: None,
        kind: Kind::Text,
        envvar: Some("SQLFMT_ENCODING"),
        help: "The encoding to use when reading and writing .sql files. Defaults to \
               utf-8. Set to 'inherit' to read the system default encoding. utf \
               encodings will detect and preserve the BOM if one is present.",
    },
    OptionSpec {
        name: "fast",
        short: None,
        long: "--fast",
        secondary: Some("--safe"),
        kind: Kind::Flag,
        envvar: Some("SQLFMT_FAST"),
        help: "By default, sqlfmt re-processes the output it produces in order to run a \
               safety check and ensure that all tokens from the input are present in \
               the output. This can add 15-20% to the processing time for new files. To \
               disable this safety check, use the --fast option. To force the safety \
               check, use --safe.",
    },
    OptionSpec {
        name: "single_process",
        short: None,
        long: "--single-process",
        secondary: None,
        kind: Kind::Flag,
        envvar: Some("SQLFMT_SINGLE_PROCESS"),
        help: "Run sqlfmt in a single process, even when formatting multiple files. If \
               not set, defaults to multiprocessing using as many cores as possible.",
    },
    OptionSpec {
        name: "reset_cache",
        short: Some("-k"),
        long: "--reset-cache",
        secondary: None,
        kind: Kind::Flag,
        envvar: Some("SQLFMT_RESET_CACHE"),
        help: "Clear the sqlfmt cache before running, effectively forcing sqlfmt to \
               operate on every file. Will slow down runs.",
    },
    OptionSpec {
        name: "no_jinjafmt",
        short: None,
        long: "--no-jinjafmt",
        secondary: None,
        kind: Kind::Flag,
        envvar: Some("SQLFMT_NO_JINJAFMT"),
        help: "Do not format jinja tags (the code between the curlies). Only necessary \
               to specify this flag if sqlfmt was installed with the jinjafmt extra, \
               or if black was already available in this environment.",
    },
    OptionSpec {
        name: "line_length",
        short: Some("-l"),
        long: "--line-length",
        secondary: None,
        kind: Kind::Integer,
        envvar: Some("SQLFMT_LINE_LENGTH"),
        help: "The maximum line length allowed in output files. Default is 88.",
    },
    OptionSpec {
        name: "verbose",
        short: Some("-v"),
        long: "--verbose",
        secondary: None,
        kind: Kind::Flag,
        envvar: Some("SQLFMT_VERBOSE"),
        help: "Prints more information to stderr.",
    },
    OptionSpec {
        name: "quiet",
        short: Some("-q"),
        long: "--quiet",
        secondary: None,
        kind: Kind::Flag,
        envvar: Some("SQLFMT_QUIET"),
        help: "Stop emitting all non-critical output. Error messages will still be \
               emitted (which can silenced by 2>/dev/null).",
    },
    OptionSpec {
        name: "no_progressbar",
        short: None,
        long: "--no-progressbar",
        secondary: None,
        kind: Kind::Flag,
        envvar: Some("SQLFMT_NO_PROGRESSBAR"),
        help: "Never prints a progressbar to stderr.",
    },
    OptionSpec {
        name: "no_color",
        short: None,
        long: "--no-color",
        secondary: None,
        kind: Kind::Flag,
        envvar: Some("SQLFMT_NO_COLOR"),
        help: "Removes color codes from all output, including diffs. Alternatively, set \
               the NO_COLOR environment variable. See https://no-color.org/ for more \
               details.",
    },
    OptionSpec {
        name: "force_color",
        short: None,
        long: "--force-color",
        secondary: None,
        kind: Kind::Flag,
        envvar: Some("SQLFMT_FORCE_COLOR"),
        help: "sqlfmt output is colorized by default. However, if you have the NO_COLOR \
               env var set, and still want sqlfmt to colorize output, you can use \
               --force-color to override the env var.",
    },
    OptionSpec {
        name: "dialect_name",
        short: Some("-d"),
        long: "--dialect",
        secondary: None,
        kind: Kind::Choice(&["polyglot", "clickhouse"]),
        envvar: Some("SQLFMT_DIALECT"),
        help: "The SQL dialect for the target files. Nearly all dialects are supported \
               by the default polyglot dialect. Select the ClickHouse dialect to \
               respect case sensitivity in function, field, and alias names.",
    },
    OptionSpec {
        name: "config_path",
        short: None,
        long: "--config",
        secondary: None,
        kind: Kind::File,
        envvar: Some("SQLFMT_CONFIG"),
        help: "A path to a `pyproject.toml` file. Options passed at the command line \
               will override settings in this file.",
    },
    OptionSpec {
        name: "help",
        short: None,
        long: "--help",
        secondary: None,
        kind: Kind::Flag,
        envvar: None,
        help: "Show this message and exit.",
    },
];

fn index_of(name: &str) -> usize {
    OPTIONS
        .iter()
        .position(|spec| spec.name == name)
        .expect("option is declared")
}

/// A usage error, which click reports with an exit status of 2.
#[derive(Debug)]
pub struct UsageError {
    message: String,
    /// click only prints the usage preamble for errors that know the context.
    show_usage: bool,
}

impl UsageError {
    fn new(message: String) -> Self {
        UsageError {
            message,
            show_usage: true,
        }
    }

    fn bare(message: String) -> Self {
        UsageError {
            message,
            show_usage: false,
        }
    }

    fn show(&self) {
        if self.show_usage {
            eprintln!("{USAGE}\nTry 'sqlfmt --help' for help.\n");
        }
        eprintln!("Error: {}", self.message);
    }
}

type UsageResult<T> = std::result::Result<T, UsageError>;

/// Where a value came from. Values that did not come from the defaults
/// override the settings in the config file.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
enum Source {
    CommandLine,
    Environment,
}

/// A raw option value, before it is converted to the option's type.
#[derive(Debug)]
struct RawValue {
    value: String,
    source: Source,
}

/// The values collected from the command line and the environment.
#[derive(Debug)]
struct ParsedArgs {
    values: Vec<Vec<RawValue>>,
    /// The options that were given on the command line, in the order they
    /// appeared, which is the order click processes them in.
    order: Vec<usize>,
    files: Vec<String>,
}

impl ParsedArgs {
    fn new() -> Self {
        ParsedArgs {
            values: OPTIONS.iter().map(|_| Vec::new()).collect(),
            order: Vec::new(),
            files: Vec::new(),
        }
    }

    fn push(&mut self, index: usize, value: RawValue) {
        if value.source == Source::CommandLine && !self.order.contains(&index) {
            self.order.push(index);
        }
        self.values[index].push(value);
    }

    fn is_set(&self, index: usize) -> bool {
        !self.values[index].is_empty()
    }
}

/// A converted option value.
#[derive(Clone, Debug)]
enum Value {
    Flag(bool),
    Text(String),
    Multiple(Vec<String>),
    Integer(i64),
    Path(PathBuf),
}

/// The converted values of the options that were set.
#[derive(Debug)]
struct Converted {
    values: Vec<Option<Value>>,
}

impl Converted {
    fn new() -> Self {
        Converted {
            values: OPTIONS.iter().map(|_| None).collect(),
        }
    }

    fn get(&self, name: &str) -> Option<&Value> {
        self.values[index_of(name)].as_ref()
    }

    /// Applies the options to a Mode, on top of the config file's settings.
    fn apply(&self, mode: &mut Mode) {
        for (index, value) in self.values.iter().enumerate() {
            let Some(value) = value else { continue };
            match (OPTIONS[index].name, value) {
                ("check", Value::Flag(v)) => mode.check = *v,
                ("diff", Value::Flag(v)) => mode.diff = *v,
                ("fast", Value::Flag(v)) => mode.fast = *v,
                ("single_process", Value::Flag(v)) => mode.single_process = *v,
                ("reset_cache", Value::Flag(v)) => mode.reset_cache = *v,
                ("no_jinjafmt", Value::Flag(v)) => mode.no_jinjafmt = *v,
                ("verbose", Value::Flag(v)) => mode.verbose = *v,
                ("quiet", Value::Flag(v)) => mode.quiet = *v,
                ("no_progressbar", Value::Flag(v)) => mode.no_progressbar = *v,
                ("no_color", Value::Flag(v)) => mode.no_color = *v,
                ("force_color", Value::Flag(v)) => mode.force_color = *v,
                ("encoding", Value::Text(v)) => mode.encoding = v.clone(),
                ("dialect_name", Value::Text(v)) => mode.dialect_name = v.clone(),
                ("line_length", Value::Integer(v)) => mode.line_length = *v,
                ("exclude", Value::Multiple(v)) => mode.exclude = v.clone(),
                _ => {}
            }
        }
    }
}

fn find_long(opt: &str) -> Option<(usize, bool)> {
    OPTIONS.iter().enumerate().find_map(|(i, spec)| {
        if spec.long == opt {
            Some((i, true))
        } else if spec.secondary == Some(opt) {
            Some((i, false))
        } else {
            None
        }
    })
}

fn find_short(opt: &str) -> Option<usize> {
    OPTIONS.iter().position(|spec| spec.short == Some(opt))
}

fn long_option_names() -> Vec<String> {
    let mut names = Vec::new();
    for spec in OPTIONS {
        names.push(spec.long.to_string());
        if let Some(secondary) = spec.secondary {
            names.push(secondary.to_string());
        }
    }
    names
}

/// Parses the command line the way click's parser does.
fn parse_args(args: &[String]) -> UsageResult<ParsedArgs> {
    let mut parsed = ParsedArgs::new();
    let mut rargs: Vec<String> = args.to_vec();
    let mut only_files = false;

    while !rargs.is_empty() {
        let arg = rargs.remove(0);
        if only_files {
            parsed.files.push(arg);
        } else if arg == "--" {
            only_files = true;
        } else if arg.starts_with('-') && arg.chars().count() > 1 {
            process_opt(&arg, &mut rargs, &mut parsed)?;
        } else {
            parsed.files.push(arg);
        }
    }

    Ok(parsed)
}

fn process_opt(arg: &str, rargs: &mut Vec<String>, parsed: &mut ParsedArgs) -> UsageResult<()> {
    let (long_opt, explicit_value) = match arg.split_once('=') {
        Some((opt, value)) => (opt, Some(value.to_string())),
        None => (arg, None),
    };

    match find_long(long_opt) {
        Some((index, is_primary)) => {
            let spec = &OPTIONS[index];
            let value = if spec.takes_value() {
                match explicit_value {
                    Some(value) => value,
                    None => take_value(long_opt, rargs)?,
                }
            } else {
                is_primary.to_string()
            };
            parsed.push(
                index,
                RawValue {
                    value,
                    source: Source::CommandLine,
                },
            );
            Ok(())
        }
        // click only falls back to short options for single-dash arguments
        None if arg.starts_with("--") => Err(no_such_option(arg)),
        None => process_short_opts(arg, rargs, parsed),
    }
}

fn process_short_opts(
    arg: &str,
    rargs: &mut Vec<String>,
    parsed: &mut ParsedArgs,
) -> UsageResult<()> {
    let chars: Vec<char> = arg.chars().collect();
    let mut i = 1;
    while i < chars.len() {
        let opt = format!("-{}", chars[i]);
        i += 1;
        let Some(index) = find_short(&opt) else {
            return Err(UsageError::new(format!("No such option '{opt}'.")));
        };
        let value = if OPTIONS[index].takes_value() {
            if i < chars.len() {
                // any characters left in the argument are the value
                rargs.insert(0, chars[i..].iter().collect());
                i = chars.len();
            }
            take_value(&opt, rargs)?
        } else {
            true.to_string()
        };
        parsed.push(
            index,
            RawValue {
                value,
                source: Source::CommandLine,
            },
        );
    }
    Ok(())
}

fn take_value(opt: &str, rargs: &mut Vec<String>) -> UsageResult<String> {
    if rargs.is_empty() {
        return Err(UsageError::bare(format!(
            "Option '{opt}' requires an argument."
        )));
    }
    Ok(rargs.remove(0))
}

fn no_such_option(opt: &str) -> UsageError {
    let names = long_option_names();
    let mut possibilities = diff::get_close_matches(opt, &names, 3, 0.6);
    let message = format!("No such option '{opt}'.");
    if possibilities.is_empty() {
        return UsageError::new(message);
    }
    possibilities.sort();
    let quoted: Vec<String> = possibilities.iter().map(|p| format!("'{p}'")).collect();
    let suggestion = if quoted.len() == 1 {
        format!("Did you mean {}?", quoted[0])
    } else {
        format!("(Did you mean one of: {}?)", quoted.join(", "))
    };
    UsageError::new(format!("{message} {suggestion}"))
}

/// Reads the values of the options that were not given on the command line
/// from the environment.
fn apply_environment(parsed: &mut ParsedArgs) {
    for (index, spec) in OPTIONS.iter().enumerate() {
        if parsed.is_set(index) {
            continue;
        }
        let Some(envvar) = spec.envvar else { continue };
        let Ok(value) = std::env::var(envvar) else {
            continue;
        };
        // click treats an empty environment variable as unset
        if value.is_empty() {
            continue;
        }
        let values = if spec.kind == Kind::MultipleText {
            // a repeatable option splits its environment value on whitespace
            value.split_whitespace().map(String::from).collect()
        } else {
            vec![value]
        };
        for value in values {
            parsed.push(
                index,
                RawValue {
                    value,
                    source: Source::Environment,
                },
            );
        }
    }
}

/// click's `BoolParamType.str_to_bool`.
fn str_to_bool(value: &str) -> Option<bool> {
    match value.trim().to_lowercase().as_str() {
        "1" | "yes" | "true" | "on" | "t" | "y" => Some(true),
        "0" | "no" | "false" | "off" | "f" | "n" | "" => Some(false),
        _ => None,
    }
}

/// Python's `int()`, for the strings click hands it.
fn parse_integer(value: &str) -> Option<i64> {
    let trimmed = value.trim();
    let (negative, digits) = match trimmed.strip_prefix('-') {
        Some(rest) => (true, rest),
        None => (false, trimmed.strip_prefix('+').unwrap_or(trimmed)),
    };
    if digits.is_empty() || digits.starts_with('_') || digits.ends_with('_') {
        return None;
    }
    let mut number = String::new();
    let mut last_was_underscore = false;
    for c in digits.chars() {
        if c == '_' {
            if last_was_underscore {
                return None;
            }
            last_was_underscore = true;
            continue;
        }
        if !c.is_ascii_digit() {
            return None;
        }
        last_was_underscore = false;
        number.push(c);
    }
    let number = number.parse::<i64>().ok()?;
    Some(if negative { -number } else { number })
}

fn invalid_value(spec: &OptionSpec, message: String) -> UsageError {
    UsageError::new(format!(
        "Invalid value for {}: {message}",
        spec.error_hint()
    ))
}

/// Converts the raw values of an option to its type, reporting the errors
/// click reports.
fn convert_option(index: usize, raws: &[RawValue]) -> UsageResult<Value> {
    let spec = &OPTIONS[index];
    let last = raws.last().expect("the option has at least one value");
    match spec.kind {
        Kind::Flag => {
            // a flag on the command line is already a boolean; an environment
            // variable is converted like any other boolean
            if last.source == Source::CommandLine {
                return Ok(Value::Flag(last.value == "true"));
            }
            match str_to_bool(&last.value) {
                Some(flag) => Ok(Value::Flag(flag)),
                None => Err(invalid_value(
                    spec,
                    format!(
                        "'{}' is not a valid boolean. Recognized values: {BOOL_STATES}",
                        last.value
                    ),
                )),
            }
        }
        Kind::Text => Ok(Value::Text(last.value.clone())),
        Kind::MultipleText => Ok(Value::Multiple(
            raws.iter().map(|raw| raw.value.clone()).collect(),
        )),
        Kind::Integer => match parse_integer(&last.value) {
            Some(value) => Ok(Value::Integer(value)),
            None => Err(invalid_value(
                spec,
                format!("'{}' is not a valid integer.", last.value),
            )),
        },
        Kind::Choice(choices) => {
            let value = last.value.to_lowercase();
            if choices.contains(&value.as_str()) {
                Ok(Value::Text(value))
            } else {
                let quoted: Vec<String> = choices.iter().map(|c| format!("'{c}'")).collect();
                Err(invalid_value(
                    spec,
                    format!("'{}' is not one of {}.", last.value, quoted.join(", ")),
                ))
            }
        }
        Kind::File => {
            let resolved = resolve_path(Path::new(&last.value));
            if !resolved.exists() {
                return Err(invalid_value(
                    spec,
                    format!("File '{}' does not exist.", last.value),
                ));
            }
            if resolved.is_dir() {
                return Err(invalid_value(
                    spec,
                    format!("File '{}' is a directory.", last.value),
                ));
            }
            Ok(Value::Path(resolved))
        }
    }
}

/// click's `resolve_path`, which calls `os.path.realpath`.
fn resolve_path(path: &Path) -> PathBuf {
    match path.canonicalize() {
        Ok(resolved) => resolved,
        Err(_) => {
            let joined = if path.is_absolute() {
                path.to_path_buf()
            } else {
                std::env::current_dir().unwrap_or_default().join(path)
            };
            normalize(&joined)
        }
    }
}

/// Removes `.` and `..` components without touching the filesystem.
fn normalize(path: &Path) -> PathBuf {
    let mut out = PathBuf::new();
    for component in path.components() {
        match component {
            std::path::Component::CurDir => {}
            std::path::Component::ParentDir => {
                out.pop();
            }
            other => out.push(other),
        }
    }
    out
}

/// Converts the FILES argument, like click's Path type with `allow_dash`.
fn convert_files(files: &[String]) -> UsageResult<Vec<PathBuf>> {
    let mut paths = Vec::new();
    for value in files {
        if value == "-" {
            paths.push(stdin_path());
            continue;
        }
        let resolved = resolve_path(Path::new(value));
        if !resolved.exists() {
            return Err(UsageError::new(format!(
                "Invalid value for '[FILES]...': Path '{value}' does not exist."
            )));
        }
        paths.push(resolved);
    }
    Ok(paths)
}

/// The help message click prints for `--help`.
pub fn help_message() -> String {
    let mut out = String::new();
    out.push_str(USAGE);
    out.push_str("\n\n");
    out.push_str(&help::wrap_paragraphs(HELP_TEXT, help::WIDTH - 2, "  "));
    out.push_str("\n\nOptions:\n");
    let rows: Vec<(String, &str)> = OPTIONS
        .iter()
        .map(|spec| (spec.help_name(), spec.help))
        .collect();
    out.push_str(&help::write_definitions(&rows));
    out
}

/// Prints a nice welcome message for new users who might accidentally enter
/// `$ sqlfmt` without any arguments.
fn show_welcome_message() {
    let art = concat!(
        "\n               _  __           _\n",
        "              | |/ _|         | |\n",
        "     ___  __ _| | |_ _ __ ___ | |_\n",
        "    / __|/ _` | |  _| '_ ` _ \\| __|\n",
        "    \\__ \\ (_| | | | | | | | | | |_\n",
        "    |___/\\__, |_|_| |_| |_| |_|\\__|\n",
        "            | |\n",
        "            |_|",
    );
    eprintln!("{art}");
    let message = concat!(
        "\n    sqlfmt formats your dbt SQL files so you don't have to.\n",
        "    For more information, visit https://sqlfmt.com\n",
        "\n    To get started, try:\n    ",
    );
    eprintln!("{message}");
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
        let padding = " ".repeat(margin - cmd.chars().count());
        eprintln!("    {cmd}{padding} {desc}");
    }
    eprintln!("\n");
}

enum CliError {
    Usage(UsageError),
    Fatal(FatalError),
}

impl From<UsageError> for CliError {
    fn from(e: UsageError) -> Self {
        CliError::Usage(e)
    }
}

impl From<Error> for CliError {
    fn from(e: Error) -> Self {
        match e {
            Error::Fatal(e) => CliError::Fatal(e),
            Error::Sqlfmt(e) => CliError::Fatal(FatalError::new(e.to_string())),
        }
    }
}

/// Runs the command line, returning the exit status.
pub fn run(args: &[String]) -> i32 {
    match try_run(args) {
        Ok(exit_code) => exit_code,
        Err(CliError::Usage(e)) => {
            e.show();
            2
        }
        Err(CliError::Fatal(e)) => {
            eprintln!("{e}");
            1
        }
    }
}

fn try_run(args: &[String]) -> std::result::Result<i32, CliError> {
    let mut parsed = parse_args(args)?;

    // eager options are processed first, in the order they were given
    for index in &parsed.order {
        match OPTIONS[*index].name {
            "help" => {
                print!("{}", help_message());
                return Ok(0);
            }
            "version" => {
                println!("{PROG}, version {VERSION}");
                return Ok(0);
            }
            _ => {}
        }
    }

    apply_environment(&mut parsed);

    // click converts the options that were given on the command line first,
    // in order, then the arguments, then the options it read from the
    // environment
    let mut converted = Converted::new();
    for index in &parsed.order {
        converted.values[*index] = Some(convert_option(*index, &parsed.values[*index])?);
    }
    let files = convert_files(&parsed.files)?;
    for index in 0..OPTIONS.len() {
        if converted.values[index].is_none() && parsed.is_set(index) {
            converted.values[index] = Some(convert_option(index, &parsed.values[index])?);
        }
    }

    if files.is_empty() {
        show_welcome_message();
        return Ok(0);
    }

    let config_path = match converted.get("config_path") {
        Some(Value::Path(path)) => Some(path.clone()),
        _ => None,
    };
    let config = load_config_file(&files, config_path.as_deref())?;

    let mut mode = Mode::default();
    config.apply(&mut mode);
    converted.apply(&mut mode);
    mode.resolve_dialect()?;

    let matched_files: BTreeSet<PathBuf> = api::get_matching_paths(&files, &mode);
    let report = api::run(&matched_files, &mode)?;
    report.display_report();

    let exit_code = if report.number_errored() > 0 {
        2
    } else if (mode.check || mode.diff) && report.number_changed() > 0 {
        1
    } else {
        0
    };
    Ok(exit_code)
}
