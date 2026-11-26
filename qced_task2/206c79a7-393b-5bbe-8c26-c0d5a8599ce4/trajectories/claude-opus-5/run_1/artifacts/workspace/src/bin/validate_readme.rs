//! Command-line entry point of the README validator.

use std::env;
use std::fs;
use std::path::{Path, PathBuf};
use std::process::{Command, ExitCode};

use validate_readme::{check_links, validate_churn, validate_text};

const PROGRAM: &str = "validate_readme";
const USAGE: &str = "usage: validate_readme [-h] [--check-links] [--base BASE] [readme]";
const HELP: &str = "positional arguments:
  readme

options:
  -h, --help     show this help message and exit
  --check-links
  --base BASE    Git revision used to enforce weekly churn limits";

/// The command line of the validator.
struct Arguments {
    readme: PathBuf,
    check_links: bool,
    base: Option<String>,
}

fn main() -> ExitCode {
    let arguments = match parse_arguments(env::args().skip(1)) {
        Ok(Some(arguments)) => arguments,
        Ok(None) => {
            println!("{USAGE}\n\n{HELP}");
            return ExitCode::SUCCESS;
        }
        Err(message) => {
            eprintln!("{USAGE}\n{PROGRAM}: error: {message}");
            return ExitCode::from(2);
        }
    };
    match validate(&arguments) {
        Ok(true) => ExitCode::FAILURE,
        Ok(false) => ExitCode::SUCCESS,
        Err(message) => {
            eprintln!("{PROGRAM}: error: {message}");
            ExitCode::FAILURE
        }
    }
}

/// Parse the command line, returning `None` when the help was requested.
fn parse_arguments(mut raw: impl Iterator<Item = String>) -> Result<Option<Arguments>, String> {
    let mut readme = None;
    let mut check_links = false;
    let mut base = None;
    while let Some(argument) = raw.next() {
        match argument.as_str() {
            "-h" | "--help" => return Ok(None),
            "--check-links" => check_links = true,
            "--base" => {
                base = Some(
                    raw.next()
                        .ok_or_else(|| "argument --base: expected one argument".to_string())?,
                );
            }
            _ if argument.starts_with("--base=") => {
                base = Some(argument["--base=".len()..].to_string());
            }
            _ if readme.is_none() && !argument.starts_with('-') => {
                readme = Some(PathBuf::from(argument));
            }
            _ => return Err(format!("unrecognized arguments: {argument}")),
        }
    }
    Ok(Some(Arguments {
        readme: readme.unwrap_or_else(|| PathBuf::from("README.md")),
        check_links,
        base,
    }))
}

/// Validate the README and report whether it has errors.
fn validate(arguments: &Arguments) -> Result<bool, String> {
    let text = fs::read_to_string(&arguments.readme)
        .map_err(|error| format!("{}: {error}", arguments.readme.display()))?;
    let mut validation = validate_text(&text);
    if arguments.check_links {
        let (errors, warnings) = check_links(&validation.resources);
        validation.errors.extend(errors);
        validation.warnings.extend(warnings);
    }
    if let Some(base) = arguments.base.as_deref().filter(|base| !base.is_empty()) {
        let base_text = read_base_text(base, &arguments.readme)?;
        validation.errors.extend(validate_churn(&base_text, &text));
    }

    for warning in &validation.warnings {
        eprintln!("WARNING: {warning}");
    }
    for error in &validation.errors {
        eprintln!("ERROR: {error}");
    }
    println!(
        "Validated {} resources with {} errors and {} warnings.",
        validation.resources.len(),
        validation.errors.len(),
        validation.warnings.len()
    );
    Ok(!validation.errors.is_empty())
}

/// Read the README as it stands in the given git revision.
fn read_base_text(base: &str, readme: &Path) -> Result<String, String> {
    let revision = format!("{base}:{}", readme.to_string_lossy());
    let output = Command::new("git")
        .args(["show", &revision])
        .output()
        .map_err(|error| format!("cannot run git show {revision}: {error}"))?;
    if !output.status.success() {
        return Err(format!(
            "git show {revision} failed: {}",
            String::from_utf8_lossy(&output.stderr).trim()
        ));
    }
    Ok(String::from_utf8_lossy(&output.stdout).into_owned())
}
