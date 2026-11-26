//! `sqlite-utils` command line tool.

mod cli;
mod commands;
mod db;
mod input;
mod json;
mod output;
mod pyfloat;
mod pywrap;

use cli::spec::{group_help_page, usage_error_text};
use cli::{specs, CliError};
use std::io::Write;

pub const VERSION: &str = "3.39.1";
const PROG: &str = "sqlite-utils";

fn main() {
    let args: Vec<String> = std::env::args().skip(1).collect();
    let code = run(&args);
    // Flush explicitly: `process::exit` does not run destructors.
    let _ = std::io::stdout().flush();
    std::process::exit(code);
}

fn run(args: &[String]) -> i32 {
    let mut tokens: Vec<String> = args.to_vec();
    // `DefaultGroup(default_if_no_args=True)`.
    if tokens.is_empty() {
        tokens.push("query".to_string());
    }

    // The group parses its own options first. It uses
    // `ignore_unknown_options=True` and does not allow interspersed arguments,
    // so option processing stops at the first non-option token and unknown
    // options are passed through to the subcommand.
    let mut leading: Vec<String> = Vec::new();
    let mut index = 0usize;
    let mut want_help = false;
    let mut want_version = false;
    while index < tokens.len() {
        let token = tokens[index].clone();
        if token == "--" {
            index += 1;
            break;
        }
        if !(token.starts_with('-') && token.chars().count() > 1) {
            break;
        }
        index += 1;
        if token == "--help" {
            want_help = true;
        } else if token == "--version" {
            want_version = true;
        } else if token.starts_with("--") {
            leading.push(token);
        } else {
            // A bundle of short options; `-h` is the only one the group knows.
            let mut unknown = String::new();
            for c in token.chars().skip(1) {
                if c == 'h' {
                    want_help = true;
                } else {
                    unknown.push(c);
                }
            }
            if !unknown.is_empty() {
                leading.push(format!("-{}", unknown));
            }
        }
    }
    if want_help {
        print!("{}", group_help_page(PROG, specs::ALL, "query"));
        return 0;
    }
    if want_version {
        println!("{}, version {}", PROG, VERSION);
        return 0;
    }

    let mut rest = leading;
    rest.extend_from_slice(&tokens[index..]);

    // `DefaultGroup.get_command` falls back to `query` for anything that is
    // not a known command name, passing the unrecognised token along.
    let (cmd, cmd_args): (&cli::CommandSpec, Vec<String>) = match rest.first() {
        Some(name) => match specs::find(name) {
            Some(cmd) => (cmd, rest[1..].to_vec()),
            None => (&specs::QUERY, rest.clone()),
        },
        None => (&specs::QUERY, Vec::new()),
    };
    let prog = format!("{} {}", PROG, cmd.name);

    match cli::parse::parse(cmd, &cmd_args) {
        Ok(None) => {
            print!("{}", cmd.help_page(&prog));
            0
        }
        Ok(Some(matches)) => match commands::dispatch(cmd.name, &matches) {
            Ok(()) => 0,
            Err(err) => report(&err, cmd, &prog),
        },
        Err(err) => report(&err, cmd, &prog),
    }
}

fn report(err: &CliError, cmd: &cli::CommandSpec, prog: &str) -> i32 {
    let _ = std::io::stdout().flush();
    match err {
        CliError::Usage(message) => {
            eprint!("{}", usage_error_text(&cmd.usage(prog), prog, message));
            2
        }
        CliError::Exception(message) => {
            eprintln!("Error: {}", message);
            1
        }
    }
}
