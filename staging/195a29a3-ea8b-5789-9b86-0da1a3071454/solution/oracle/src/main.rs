//! Command line front door for pinolog, ported from bin/pinolog.js.
//!
//! Exit contract:
//!     0  success
//!     2  usage error (unknown flag, bad --bind, unknown level name)
//!     3  malformed record; stderr names the one-based line number
//!     4  input path could not be read

mod json;
mod levels;
mod parse;
mod record;

use std::io::{Read, Write};
use std::process::exit;

use json::render_object;
use levels::level_value;
use parse::{parse_line, Parsed};
use record::{shape, Event};

struct Options {
    binds: Vec<(String, String)>,
    redact: Vec<String>,
    command: String,
    path: String,
}

fn parse_args(argv: &[String]) -> Options {
    let mut opts = Options {
        binds: Vec::new(),
        redact: Vec::new(),
        command: String::new(),
        path: String::new(),
    };
    let mut i = 0;
    while i < argv.len() {
        let token = &argv[i];
        if token == "--bind" {
            i += 1;
            if i >= argv.len() || !argv[i].contains('=') {
                exit(2);
            }
            let eq = argv[i].find('=').unwrap();
            opts.binds.push((argv[i][..eq].to_string(), argv[i][eq + 1..].to_string()));
        } else if token == "--redact" {
            i += 1;
            if i >= argv.len() {
                exit(2);
            }
            opts.redact.push(argv[i].clone());
        } else if token.starts_with('-') {
            exit(2);
        } else if opts.command.is_empty() {
            opts.command = token.clone();
        } else {
            opts.path = token.clone();
        }
        i += 1;
    }
    if opts.command != "emit" && opts.command != "count" {
        exit(2);
    }
    opts
}

fn read_payload(path: &str) -> String {
    if !path.is_empty() {
        match std::fs::read_to_string(path) {
            Ok(text) => text,
            Err(_) => {
                let _ = writeln!(std::io::stderr(), "pinolog: cannot read {}", path);
                exit(4);
            }
        }
    } else {
        let mut buffer = String::new();
        let _ = std::io::stdin().read_to_string(&mut buffer);
        buffer
    }
}

fn main() {
    let argv: Vec<String> = std::env::args().skip(1).collect();
    let opts = parse_args(&argv);
    let payload = read_payload(&opts.path);

    let mut events: Vec<Event> = Vec::new();
    for (offset, raw) in payload.split('\n').enumerate() {
        let line_number = offset + 1;
        if raw.trim().is_empty() {
            continue;
        }
        match parse_line(raw) {
            Parsed::Invalid => {
                let _ = writeln!(
                    std::io::stderr(),
                    "pinolog: malformed record at line {}: not valid json",
                    line_number
                );
                exit(3);
            }
            Parsed::NotObject => {
                let _ = writeln!(
                    std::io::stderr(),
                    "pinolog: malformed record at line {}: record is not an object",
                    line_number
                );
                exit(3);
            }
            Parsed::Object { level, msg, elapsed, has_elapsed } => {
                let level_name = match level {
                    Some(name) if level_value(&name).is_some() => name,
                    _ => {
                        let _ = writeln!(
                            std::io::stderr(),
                            "pinolog: malformed record at line {}: unknown level",
                            line_number
                        );
                        exit(3);
                    }
                };
                let msg = match msg {
                    Some(text) => text,
                    None => {
                        let _ = writeln!(
                            std::io::stderr(),
                            "pinolog: malformed record at line {}: missing field msg",
                            line_number
                        );
                        exit(3);
                    }
                };
                let elapsed = if has_elapsed { elapsed.unwrap() } else { 0.0 };
                events.push(Event { level: level_name, msg, elapsed });
            }
        }
    }

    if opts.command == "count" {
        let _ = writeln!(std::io::stdout(), "{}", events.len());
        return;
    }

    let mut out = String::new();
    for event in &events {
        let record = shape(event, &opts.binds, &opts.redact);
        out.push_str(&render_object(&record));
        out.push('\n');
    }
    // Match the source: no trailing newline when there is no output.
    let _ = std::io::stdout().write_all(out.as_bytes());
}
