//! Command line front door for semverkit, a Cargo-flavour semver tool.
//!
//! Exit contract:
//!     0  success
//!     2  usage error (unknown flag, unknown subcommand, wrong arity)
//!     3  malformed version or requirement; stderr names the offending input
//!     4  input path could not be read

mod identifier;
mod req;
mod version;

use core::cmp::Ordering;
use std::io::{Read, Write};
use std::process::exit;

use req::VersionReq;
use version::Version;

struct Options {
    command: String,
    args: Vec<String>,
    path: String,
}

fn parse_args(argv: &[String]) -> Options {
    let mut opts = Options { command: String::new(), args: Vec::new(), path: String::new() };
    let mut i = 0;
    while i < argv.len() {
        let token = &argv[i];
        if token == "--path" {
            i += 1;
            if i >= argv.len() {
                exit(2);
            }
            opts.path = argv[i].clone();
        } else if token.starts_with("--") {
            exit(2);
        } else if opts.command.is_empty() {
            opts.command = token.clone();
        } else {
            opts.args.push(token.clone());
        }
        i += 1;
    }
    if !matches!(opts.command.as_str(), "parse" | "compare" | "match" | "sort") {
        exit(2);
    }
    opts
}

fn read_stdin() -> String {
    let mut buffer = String::new();
    let _ = std::io::stdin().read_to_string(&mut buffer);
    buffer
}

fn read_path(path: &str) -> String {
    match std::fs::read_to_string(path) {
        Ok(text) => text,
        Err(_) => {
            let _ = writeln!(std::io::stderr(), "semverkit: cannot read {}", path);
            exit(4);
        }
    }
}

fn lines_of(payload: &str) -> Vec<String> {
    payload
        .split('\n')
        .map(|line| line.trim())
        .filter(|line| !line.is_empty())
        .map(|line| line.to_string())
        .collect()
}

fn parse_or_die(text: &str) -> Version {
    match Version::parse(text) {
        Ok(version) => version,
        Err(err) => {
            let _ = writeln!(std::io::stderr(), "semverkit: invalid version {}: {}", text, err.reason);
            exit(3);
        }
    }
}

fn main() {
    let argv: Vec<String> = std::env::args().skip(1).collect();
    let opts = parse_args(&argv);
    let payload = if opts.path.is_empty() { read_stdin() } else { read_path(&opts.path) };
    let lines = lines_of(&payload);

    match opts.command.as_str() {
        "parse" => {
            // Echo the canonical render of every input version, one per line.
            let mut out = String::new();
            for line in &lines {
                let version = parse_or_die(line);
                out.push_str(&version.render());
                out.push('\n');
            }
            let _ = std::io::stdout().write_all(out.as_bytes());
        }
        "compare" => {
            // Compare the two stdin versions by precedence; print -1, 0 or 1.
            if lines.len() != 2 {
                let _ = writeln!(std::io::stderr(), "semverkit: compare needs exactly two versions");
                exit(2);
            }
            let left = parse_or_die(&lines[0]);
            let right = parse_or_die(&lines[1]);
            let token = match left.cmp_precedence(&right) {
                Ordering::Less => "-1",
                Ordering::Equal => "0",
                Ordering::Greater => "1",
            };
            let _ = writeln!(std::io::stdout(), "{}", token);
        }
        "match" => {
            // First arg is the requirement; each stdin line is a version. Print
            // true or false per line.
            if opts.args.len() != 1 {
                let _ = writeln!(std::io::stderr(), "semverkit: match needs exactly one requirement argument");
                exit(2);
            }
            let req = match VersionReq::parse(&opts.args[0]) {
                Ok(req) => req,
                Err(err) => {
                    let _ = writeln!(std::io::stderr(), "semverkit: invalid requirement {}: {}", opts.args[0], err.reason);
                    exit(3);
                }
            };
            let mut out = String::new();
            for line in &lines {
                let version = parse_or_die(line);
                out.push_str(if req.matches(&version) { "true" } else { "false" });
                out.push('\n');
            }
            let _ = std::io::stdout().write_all(out.as_bytes());
        }
        "sort" => {
            // Stable sort every stdin version ascending by precedence, then
            // render each. A stable sort keeps build-metadata-only ties in
            // first-seen order.
            let mut versions: Vec<Version> = lines.iter().map(|line| parse_or_die(line)).collect();
            versions.sort_by(|a, b| a.cmp_precedence(b));
            let mut out = String::new();
            for version in &versions {
                out.push_str(&version.render());
                out.push('\n');
            }
            let _ = std::io::stdout().write_all(out.as_bytes());
        }
        _ => exit(2),
    }
}
