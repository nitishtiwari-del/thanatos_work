//! Command line entry point of the README validator.
//!
//! `validate_readme [README] [--check-links] [--base REV]` validates a curated
//! README, optionally checks every link over HTTP and enforces the weekly churn
//! limits against a git revision. Warnings and errors go to stderr, the summary
//! line to stdout, and the exit status is 1 when the document has errors, 0 when
//! it is clean and 2 for usage problems, like argparse.

use std::io::Read;
use std::path::{Path, PathBuf};
use std::process::{Command, Stdio};

use validate_readme::{check_links, validate_churn, validate_text};

const PROGRAM: &str = "validate_readme";
const USAGE: &str = "usage: validate_readme [-h] [--check-links] [--base BASE] [readme]";

struct Arguments {
    readme: PathBuf,
    check_links: bool,
    base: Option<String>,
}

fn main() {
    let arguments = match parse_arguments(std::env::args().skip(1)) {
        Ok(Some(arguments)) => arguments,
        Ok(None) => {
            print!("{}", help_text());
            return;
        }
        Err(message) => {
            eprintln!("{USAGE}");
            eprintln!("{PROGRAM}: error: {message}");
            std::process::exit(2);
        }
    };
    // `Path` keeps no trailing slash and collapses `.` components and repeated
    // separators, and both the file access and the git revision use that form.
    let readme_path = PathBuf::from(posix_path(&arguments.readme));
    let readme = match read_text(&readme_path) {
        Ok(text) => text,
        Err(message) => {
            eprintln!("{PROGRAM}: {message}");
            std::process::exit(1);
        }
    };
    let validation = validate_text(&readme);
    let mut errors = validation.errors;
    let mut warnings = validation.warnings;
    if arguments.check_links {
        let (link_errors, link_warnings) = check_links(&validation.resources);
        errors.extend(link_errors);
        warnings.extend(link_warnings);
    }
    if let Some(revision) = arguments.base.as_deref().filter(|revision| !revision.is_empty()) {
        let base_text = match git_show(revision, &readme_path) {
            Ok(text) => text,
            Err(message) => {
                eprintln!("{PROGRAM}: {message}");
                std::process::exit(1);
            }
        };
        errors.extend(validate_churn(&base_text, &readme));
    }

    for warning in &warnings {
        eprintln!("WARNING: {warning}");
    }
    for error in &errors {
        eprintln!("ERROR: {error}");
    }
    println!(
        "Validated {} resources with {} errors and {} warnings.",
        validation.resources.len(),
        errors.len(),
        warnings.len()
    );
    if errors.is_empty() {
        std::process::exit(0);
    }
    std::process::exit(1);
}

/// One registered command line option, as argparse knows it.
#[derive(Clone, Copy)]
enum Kind {
    Help,
    CheckLinks,
    Base,
}

/// The registered options in argparse's insertion order, which the
/// "ambiguous option" message spells out, with their canonical names, which the
/// argument errors use.
const OPTIONS: [(&str, Kind); 4] = [
    ("-h", Kind::Help),
    ("--help", Kind::Help),
    ("--check-links", Kind::CheckLinks),
    ("--base", Kind::Base),
];

fn canonical_name(kind: Kind) -> &'static str {
    match kind {
        Kind::Help => "-h/--help",
        Kind::CheckLinks => "--check-links",
        Kind::Base => "--base",
    }
}

/// One command line token once argparse has classified it.
enum Token {
    Separator,
    Positional(String),
    Option { kind: Kind, argument: Option<String> },
    Unrecognized(String),
}

/// Parses the command line the way argparse does. `Ok(None)` means `--help`.
fn parse_arguments(
    arguments: impl IntoIterator<Item = String>,
) -> Result<Option<Arguments>, String> {
    let mut tokens: Vec<Token> = Vec::new();
    let mut positionals: Vec<String> = Vec::new();
    let mut extras: Vec<String> = Vec::new();
    let mut check_links = false;
    let mut base: Option<String> = None;
    let mut after_separator = false;

    for argument in arguments {
        if argument == "--" && !after_separator {
            after_separator = true;
            tokens.push(Token::Separator);
            continue;
        }
        tokens.push(if after_separator {
            Token::Positional(argument)
        } else {
            classify(&argument)?
        });
    }

    let mut index = 0;
    while index < tokens.len() {
        match &tokens[index] {
            Token::Separator => index += 1,
            Token::Positional(value) => {
                if positionals.is_empty() {
                    positionals.push(value.clone());
                } else {
                    extras.push(value.clone());
                }
                index += 1;
            }
            Token::Unrecognized(value) => {
                extras.push(value.clone());
                index += 1;
            }
            Token::Option { kind, argument } => {
                index += 1;
                match kind {
                    Kind::Help => {
                        if let Some(value) = argument {
                            // A single-dash option with an explicit argument
                            // continues the cluster: the first `-h` has already
                            // run, so the next character decides whether the
                            // rest is another option or a rejected argument.
                            if !value.is_empty()
                                && value
                                    .chars()
                                    .next()
                                    .is_some_and(|ch| exact_option(&format!("-{ch}")).is_some())
                            {
                                return Ok(None);
                            }
                            return Err(format!(
                                "argument {}: ignored explicit argument '{}'",
                                canonical_name(Kind::Help),
                                value
                            ));
                        }
                        return Ok(None);
                    }
                    Kind::CheckLinks => {
                        if let Some(value) = argument {
                            return Err(format!(
                                "argument {}: ignored explicit argument '{}'",
                                canonical_name(Kind::CheckLinks),
                                value
                            ));
                        }
                        check_links = true;
                    }
                    Kind::Base => match argument {
                        Some(value) => base = Some(value.clone()),
                        None => {
                            // argparse's argument pattern for an option allows
                            // no `--` in between, so the value is the next token.
                            let Some(Token::Positional(value)) = tokens.get(index) else {
                                return Err(format!(
                                    "argument {}: expected one argument",
                                    canonical_name(Kind::Base)
                                ));
                            };
                            base = Some(value.clone());
                            index += 1;
                        }
                    },
                }
            }
        }
    }
    if !extras.is_empty() {
        return Err(format!("unrecognized arguments: {}", extras.join(" ")));
    }
    Ok(Some(Arguments {
        readme: positionals
            .first()
            .cloned()
            .map_or_else(|| PathBuf::from("README.md"), PathBuf::from),
        check_links,
        base,
    }))
}

/// Classifies one token as argparse's `_parse_optional` does: an exact option,
/// an option with an explicit argument, a positional, or an unknown option.
fn classify(token: &str) -> Result<Token, String> {
    if token.is_empty() || !token.starts_with('-') {
        return Ok(Token::Positional(token.to_string()));
    }
    if let Some(kind) = exact_option(token) {
        return Ok(Token::Option { kind, argument: None });
    }
    if token.len() == 1 {
        return Ok(Token::Positional(token.to_string()));
    }
    if let Some(eq) = token.find('=') {
        if let Some(kind) = exact_option(&token[..eq]) {
            let value = token[eq + 1..].to_string();
            return Ok(Token::Option { kind, argument: Some(value) });
        }
    }
    // Prefix matching, mirroring `_get_option_tuples`. A long option keeps the
    // text before `=` as its prefix; a short option is its first two characters
    // with the rest as the explicit argument.
    let (long, prefix, explicit) = match token.as_bytes()[1] {
        b'-' => match token.find('=') {
            Some(eq) => (true, &token[..eq], Some(token[eq + 1..].to_string())),
            None => (true, token, None),
        },
        _ => (false, &token[..2], Some(token[2..].to_string())),
    };
    let matches: Vec<(&str, Kind, Option<String>)> = OPTIONS
        .iter()
        .filter(|(option, _)| {
            if long {
                option.starts_with(prefix)
            } else {
                *option == prefix || option.starts_with(token)
            }
        })
        .map(|(option, kind)| (*option, *kind, explicit.clone()))
        .collect();
    if matches.len() > 1 {
        let names: Vec<&str> = matches.iter().map(|(option, _, _)| *option).collect();
        return Err(format!(
            "ambiguous option: {token} could match {}",
            names.join(", ")
        ));
    }
    if let Some((_, kind, argument)) = matches.first() {
        return Ok(Token::Option { kind: *kind, argument: argument.clone() });
    }
    // A negative number or a token holding a space is a positional after all.
    if is_negative_number(token) || token.contains(' ') {
        return Ok(Token::Positional(token.to_string()));
    }
    Ok(Token::Unrecognized(token.to_string()))
}

/// Matches the option strings registered with the parser.
fn exact_option(token: &str) -> Option<Kind> {
    OPTIONS
        .iter()
        .find(|(option, _)| *option == token)
        .map(|(_, kind)| *kind)
}

/// argparse treats `-3` and `-1.5` as positionals, not options.
fn is_negative_number(token: &str) -> bool {
    let digits = &token[1..];
    let all_digits = |text: &str| !text.is_empty() && text.bytes().all(|byte| byte.is_ascii_digit());
    if all_digits(digits) {
        return true;
    }
    digits
        .split_once('.')
        .is_some_and(|(left, right)| all_digits(left) && all_digits(right))
}

fn help_text() -> String {
    format!(
        "{USAGE}\n\npositional arguments:\n  readme\n\noptions:\n  -h, --help     show this help message and exit\n  --check-links\n  --base BASE    Git revision used to enforce weekly churn limits\n"
    )
}

/// Reads a document as UTF-8, the way `Path.read_text(encoding='utf-8')` does.
fn read_text(path: &Path) -> Result<String, String> {
    let shown = path.display().to_string();
    let mut file = std::fs::File::open(path).map_err(|error| errno_message(&error, &shown))?;
    let mut bytes = Vec::new();
    file.read_to_end(&mut bytes).map_err(|error| errno_message(&error, &shown))?;
    String::from_utf8(bytes).map_err(|error| format!("'utf-8' codec can't decode byte: {}", error.utf8_error()))
}

/// Formats an I/O failure the way CPython's `OSError` prints it.
fn errno_message(error: &std::io::Error, path: &str) -> String {
    match error.raw_os_error() {
        Some(code) => format!("[Errno {code}] {}: {path}", strerror(error)),
        None => format!("{}: {path}", error),
    }
}

/// Rust renders `io::Error` as "<message> (os error N)"; CPython keeps the bare
/// `strerror` text, so the suffix is stripped.
fn strerror(error: &std::io::Error) -> String {
    let message = error.to_string();
    match error.raw_os_error() {
        Some(code) => {
            let suffix = format!(" (os error {code})");
            message.strip_suffix(&suffix).unwrap_or(&message).to_string()
        }
        None => message,
    }
}

/// Runs `git show REV:README` and returns its output, mirroring the
/// `subprocess.run(..., check=True, capture_output=True, text=True)` call.
fn git_show(revision: &str, readme: &Path) -> Result<String, String> {
    let path = posix_path(readme);
    let argument = format!("{revision}:{path}");
    let output = Command::new("git")
        .arg("show")
        .arg(&argument)
        .stdout(Stdio::piped())
        .stderr(Stdio::piped())
        .output()
        .map_err(|error| errno_message(&error, "git"))?;
    if !output.status.success() {
        let detail = String::from_utf8_lossy(&output.stderr);
        return Err(format!(
            "Command '['git', 'show', '{argument}']' returned {}: {}",
            output.status,
            detail.trim_end()
        ));
    }
    String::from_utf8(output.stdout).map_err(|error| format!("invalid UTF-8 in git output: {}", error.utf8_error()))
}

/// Mirrors `PurePath.as_posix()`: an empty path becomes `.`, redundant slashes
/// and `.` components collapse, a trailing slash is dropped (except on the root)
/// and exactly two leading slashes are preserved.
fn posix_path(path: &Path) -> String {
    let text = path.to_string_lossy();
    if text.is_empty() {
        return ".".to_string();
    }
    let root = if let Some(rest) = text.strip_prefix("//") {
        if rest.starts_with('/') { "/" } else { "//" }
    } else if text.starts_with('/') {
        "/"
    } else {
        ""
    };
    let components: Vec<&str> = text[root.len()..]
        .split('/')
        .filter(|component| !component.is_empty() && *component != ".")
        .collect();
    let body = components.join("/");
    if body.is_empty() {
        if root.is_empty() {
            return ".".to_string();
        }
        return root.to_string();
    }
    format!("{root}{body}")
}
