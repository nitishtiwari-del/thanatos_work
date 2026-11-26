//! The `expr` command: compiles and runs one expression of the expr language
//! against a JSON environment and prints the result, the type of the checked
//! expression, or the error.

use std::io::{Read, Write};
use std::process::ExitCode;
use std::rc::Rc;

use expr::govalue::StringMap;
use expr::types::Kind;
use expr::{gojson, gotime, Config};

const EXIT_COMPILE: u8 = 1;
const EXIT_USAGE: u8 = 2;
const EXIT_RUN: u8 = 3;
const EXIT_OUTPUT: u8 = 4;

const USAGE: &str = "usage: expr [flags] EXPRESSION
  -allow-undefined
    \tallow undefined variables (they evaluate to nil)
  -as kind
    \texpected result kind: any, bool, int, int64, float64 or a reflect kind name
  -check
    \tonly compile; print the type of the expression
  -disable names
    \tdisable builtin names (comma-separated, repeatable; all disables every builtin)
  -disable-if
    \ttreat if and else as identifiers
  -enable names
    \tre-enable builtin names after -disable (comma-separated, repeatable)
  -env object
    \tenvironment as a JSON object
  -env-file file
    \tread the environment from file (- for standard input)
  -file file
    \tread the expression from file (- for standard input)
  -max-nodes nodes
    \tmaximum number of AST nodes (0 means no limit)
  -no-optimize
    \tdisable the optimizer
  -no-short-circuit
    \tevaluate both operands of and/or
  -output format
    \tresult format: value, typed or json (default \"value\")
  -timezone name
    \ttime zone name used by date() and now()
  -warn-on-any
    \treject results of unknown type (needs -as)
";

fn main() -> ExitCode {
    let args: Vec<String> = std::env::args().skip(1).collect();
    let stdout = std::io::stdout();
    let stderr = std::io::stderr();
    let code = run(&args, &mut stdout.lock(), &mut stderr.lock());
    ExitCode::from(code)
}

/// The parsed command line.
#[derive(Default)]
struct Flags {
    env: String,
    env_file: String,
    expr_file: String,
    allow_undefined: bool,
    as_kind: String,
    warn_on_any: bool,
    no_optimize: bool,
    no_short_circuit: bool,
    disable_if: bool,
    disabled: Vec<String>,
    enabled: Vec<String>,
    timezone: String,
    max_nodes: u64,
    check: bool,
    output: String,
    arguments: Vec<String>,
    /// The names of the flags that appeared on the command line.
    set: Vec<String>,
}

impl Flags {
    fn is_set(&self, name: &str) -> bool {
        self.set.iter().any(|n| n == name)
    }
}

/// A flag parsing failure, reported like Go's `flag` package does.
struct FlagError(String);

fn parse_flags(args: &[String]) -> Result<Flags, FlagError> {
    let mut flags = Flags {
        output: "value".to_string(),
        ..Flags::default()
    };
    let mut i = 0usize;
    while i < args.len() {
        let arg = &args[i];
        if arg == "--" {
            i += 1;
            break;
        }
        if arg.len() < 2 || !arg.starts_with('-') {
            break;
        }
        // Go's flag package consumes at most two leading minuses.
        let minuses = if arg.starts_with("--") { 2 } else { 1 };
        let name = &arg[minuses..];
        if name.is_empty() || name.starts_with('-') || name.starts_with('=') {
            return Err(FlagError(format!("bad flag syntax: {arg}")));
        }
        let (name, inline) = match name.split_once('=') {
            Some((name, value)) => (name.to_string(), Some(value.to_string())),
            None => (name.to_string(), None),
        };
        i += 1;

        let boolean = matches!(
            name.as_str(),
            "allow-undefined"
                | "warn-on-any"
                | "no-optimize"
                | "no-short-circuit"
                | "disable-if"
                | "check"
        );
        if name == "help" || name == "h" {
            return Err(FlagError(String::new()));
        }
        if boolean {
            let value = match inline {
                None => true,
                Some(value) => parse_bool(&value).ok_or_else(|| {
                    FlagError(format!(
                        "invalid boolean value {:?} for -{name}: parse error",
                        value
                    ))
                })?,
            };
            match name.as_str() {
                "allow-undefined" => flags.allow_undefined = value,
                "warn-on-any" => flags.warn_on_any = value,
                "no-optimize" => flags.no_optimize = value,
                "no-short-circuit" => flags.no_short_circuit = value,
                "disable-if" => flags.disable_if = value,
                _ => flags.check = value,
            }
            flags.set.push(name);
            continue;
        }

        let known = matches!(
            name.as_str(),
            "env"
                | "env-file"
                | "file"
                | "as"
                | "disable"
                | "enable"
                | "timezone"
                | "max-nodes"
                | "output"
        );
        if !known {
            return Err(FlagError(format!("flag provided but not defined: -{name}")));
        }
        let value = match inline {
            Some(value) => value,
            None => match args.get(i) {
                Some(value) => {
                    i += 1;
                    value.clone()
                }
                None => {
                    return Err(FlagError(format!("flag needs an argument: -{name}")));
                }
            },
        };
        match name.as_str() {
            "env" => flags.env = value,
            "env-file" => flags.env_file = value,
            "file" => flags.expr_file = value,
            "as" => flags.as_kind = value,
            "timezone" => flags.timezone = value,
            "output" => flags.output = value,
            "max-nodes" => {
                flags.max_nodes = parse_uint(&value).ok_or_else(|| {
                    FlagError(format!(
                        "invalid value {:?} for flag -max-nodes: parse error",
                        value
                    ))
                })?;
            }
            "disable" | "enable" => {
                let mut names = Vec::new();
                for part in value.split(',') {
                    if part.is_empty() {
                        return Err(FlagError(format!(
                            "invalid value {:?} for flag -{name}: empty builtin name",
                            value
                        )));
                    }
                    names.push(part.to_string());
                }
                if name == "disable" {
                    flags.disabled.extend(names);
                } else {
                    flags.enabled.extend(names);
                }
            }
            _ => unreachable!("unhandled flag"),
        }
        flags.set.push(name);
    }
    flags.arguments = args[i..].to_vec();
    Ok(flags)
}

fn parse_bool(value: &str) -> Option<bool> {
    match value {
        "1" | "t" | "T" | "true" | "TRUE" | "True" => Some(true),
        "0" | "f" | "F" | "false" | "FALSE" | "False" => Some(false),
        _ => None,
    }
}

fn parse_uint(value: &str) -> Option<u64> {
    if value.is_empty() || !value.bytes().all(|c| c.is_ascii_digit()) {
        return None;
    }
    value.parse().ok()
}

fn run(args: &[String], stdout: &mut impl Write, stderr: &mut impl Write) -> u8 {
    let flags = match parse_flags(args) {
        Ok(flags) => flags,
        Err(FlagError(message)) => {
            if message.is_empty() {
                let _ = write!(stderr, "{USAGE}");
                return 0;
            }
            let _ = writeln!(stderr, "{message}");
            let _ = write!(stderr, "{USAGE}");
            return EXIT_USAGE;
        }
    };

    let mut usage = |message: String| -> u8 {
        let _ = writeln!(stderr, "expr: {message}");
        let _ = write!(stderr, "{USAGE}");
        EXIT_USAGE
    };

    match flags.output.as_str() {
        "value" | "typed" | "json" => {}
        other => {
            return usage(format!("invalid output format {:?}", other));
        }
    }
    if flags.is_set("env") && flags.is_set("env-file") {
        return usage("-env and -env-file cannot be used together".to_string());
    }
    if flags.env_file == "-" && flags.expr_file == "-" {
        return usage("standard input can be read only once".to_string());
    }

    let input = if flags.is_set("file") {
        if !flags.arguments.is_empty() {
            return usage(format!("unexpected argument {:?}", flags.arguments[0]));
        }
        match read_input(&flags.expr_file) {
            Ok(data) => String::from_utf8_lossy(&data).into_owned(),
            Err(message) => {
                let _ = writeln!(stderr, "expr: cannot read expression: {message}");
                return EXIT_USAGE;
            }
        }
    } else {
        match flags.arguments.len() {
            0 => return usage("missing expression".to_string()),
            1 => flags.arguments[0].clone(),
            _ => return usage("too many arguments".to_string()),
        }
    };

    let mut env: Option<Rc<StringMap>> = None;
    if flags.is_set("env") || flags.is_set("env-file") {
        let data = if flags.is_set("env-file") {
            match read_input(&flags.env_file) {
                Ok(data) => data,
                Err(message) => {
                    let _ = writeln!(stderr, "expr: invalid environment: {message}");
                    return EXIT_USAGE;
                }
            }
        } else {
            flags.env.clone().into_bytes()
        };
        match gojson::decode_env(&String::from_utf8_lossy(&data)) {
            Ok(map) => env = Some(Rc::new(map)),
            Err(message) => {
                let _ = writeln!(stderr, "expr: invalid environment: {message}");
                return EXIT_USAGE;
            }
        }
    }

    let mut config = Config::new();
    if let Some(env) = &env {
        config.with_env(env.clone());
    }
    if flags.allow_undefined {
        config.strict = false;
    }
    if flags.is_set("as") {
        match kind_for(&flags.as_kind) {
            Some(expect) => {
                config.expect = expect;
                config.expect_any = true;
            }
            None => {
                // Option building failures do not print the usage text.
                let _ = writeln!(stderr, "expr: unknown kind {:?}", flags.as_kind);
                return EXIT_USAGE;
            }
        }
    }
    if flags.warn_on_any {
        if config.expect == Kind::Invalid {
            // The Go option panics, which the command turns into an error.
            let _ = writeln!(
                stderr,
                "WarnOnAny() works only with combination with AsInt(), AsBool(), etc. options"
            );
            return EXIT_COMPILE;
        }
        config.expect_any = false;
    }
    if flags.no_optimize {
        config.optimize = false;
    }
    if flags.no_short_circuit {
        config.short_circuit = false;
    }
    if flags.disable_if {
        config.disable_if_operator = true;
    }
    for name in &flags.disabled {
        if name == "all" {
            config.disabled = expr::builtin::names()
                .into_iter()
                .map(|name| name.to_string())
                .collect();
        } else {
            config.disabled.push(name.clone());
        }
    }
    for name in &flags.enabled {
        config.disabled.retain(|disabled| disabled != name);
    }
    if flags.is_set("timezone") {
        match gotime::load_location(&flags.timezone) {
            Ok(location) => config.timezone = Some(location),
            Err(message) => {
                let _ = writeln!(stderr, "expr: {message}");
                return EXIT_USAGE;
            }
        }
    }
    if flags.is_set("max-nodes") {
        config.max_nodes = flags.max_nodes;
    }

    let program = match expr::compile(&input, &config) {
        Ok(program) => program,
        Err(err) => {
            let _ = writeln!(stderr, "{err}");
            return EXIT_COMPILE;
        }
    };
    if flags.check {
        let _ = writeln!(stdout, "{}", program.node_type);
        return 0;
    }

    let out = match expr::run(&program, env.as_ref()) {
        Ok(value) => value,
        Err(err) => {
            let _ = writeln!(stderr, "{err}");
            return EXIT_RUN;
        }
    };

    match flags.output.as_str() {
        "typed" => {
            let _ = writeln!(stdout, "{} {}", out.type_name(), out.format());
        }
        "json" => match gojson::marshal(&out) {
            Ok(text) => {
                let _ = writeln!(stdout, "{text}");
            }
            Err(message) => {
                let _ = writeln!(stderr, "{message}");
                return EXIT_OUTPUT;
            }
        },
        _ => {
            let _ = writeln!(stdout, "{}", out.format());
        }
    }
    0
}

fn read_input(name: &str) -> Result<Vec<u8>, String> {
    if name == "-" {
        let mut data = Vec::new();
        return std::io::stdin()
            .read_to_end(&mut data)
            .map(|_| data)
            .map_err(|err| err.to_string());
    }
    std::fs::read(name).map_err(|err| go_file_error(name, &err))
}

/// The text of a Go `*PathError`, which the command prints as is. Reading a
/// directory fails during the read, so Go names that operation instead.
fn go_file_error(name: &str, err: &std::io::Error) -> String {
    match err.kind() {
        std::io::ErrorKind::NotFound => format!("open {name}: no such file or directory"),
        std::io::ErrorKind::PermissionDenied => format!("open {name}: permission denied"),
        std::io::ErrorKind::IsADirectory => format!("read {name}: is a directory"),
        _ => format!("open {name}: {err}"),
    }
}

/// Resolves the `-as` flag the way `cmd/expr` does.
fn kind_for(name: &str) -> Option<Kind> {
    match name {
        "any" => Some(Kind::Invalid),
        "bool" => Some(Kind::Bool),
        "int" => Some(Kind::Int),
        "int64" => Some(Kind::Int64),
        "float64" => Some(Kind::Float64),
        _ => Kind::ORDERED
            .iter()
            .copied()
            .find(|kind| kind.name() == name)
            .or_else(|| {
                if name == Kind::UnsafePointer.name() {
                    Some(Kind::UnsafePointer)
                } else {
                    None
                }
            }),
    }
}
