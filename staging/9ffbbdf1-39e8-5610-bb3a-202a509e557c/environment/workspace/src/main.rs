// Command line front door for jsonchain, the offline Rust edition-chain
// replayer.
//
// Invocation:
//   jsonchain [--apply LINK] [--format FORMAT] <replay|links> [PATH...]
//
// It reads a migration-record stream (one JSON object per non-blank line), folds
// each record forward through the whole pinned edition chain, and prints one
// terminal line per surviving key followed by a final accumulated-state line. The
// terminal key line is the key, a space, and the compact-JSON terminal state.
//
// Exit contract:
//   0  the stream replayed
//   2  usage error (unknown flag, unknown subcommand)
//   3  a record line is not a JSON object; stderr names the one-based line
//   4  input path could not be read
//   5  a migration step named with --apply is out of chain order; stderr names it

mod fold;
mod json;
mod links;

use std::io::{Read, Write};

struct Options {
    apply: Vec<String>,
    format: String,
    command: String,
    paths: Vec<String>,
}

struct Malformed {
    line: usize,
    reason: String,
}

fn parse_args(argv: &[String]) -> Option<Options> {
    let mut opts = Options {
        apply: Vec::new(),
        format: "line".to_string(),
        command: String::new(),
        paths: Vec::new(),
    };
    let mut i = 0;
    while i < argv.len() {
        let token = &argv[i];
        if token == "--apply" {
            i += 1;
            if i >= argv.len() {
                return None;
            }
            opts.apply.push(argv[i].clone());
        } else if token == "--format" {
            i += 1;
            if i >= argv.len() || (argv[i] != "line" && argv[i] != "json") {
                return None;
            }
            opts.format = argv[i].clone();
        } else if token.starts_with('-') {
            return None;
        } else if opts.command.is_empty() {
            opts.command = token.clone();
        } else {
            opts.paths.push(token.clone());
        }
        i += 1;
    }
    if opts.command != "replay" && opts.command != "links" {
        return None;
    }
    Some(opts)
}

// A migration step named with --apply must name chain links in CHAIN order.
// The chain is folded forward; naming 1.75 before 1.56 is a step applied out of
// order, which the source contract exits 5 for.
fn check_order(applied: &[String]) -> Result<(), String> {
    let mut seen: i64 = -1;
    for link in applied {
        match links::index_of(link) {
            None => return Err(link.clone()),
            Some(position) => {
                if position as i64 <= seen {
                    return Err(link.clone());
                }
                seen = position as i64;
            }
        }
    }
    Ok(())
}

enum ReadResult {
    Ok(String),
    Unreadable,
}

fn read_payload(opts: &Options) -> ReadResult {
    if !opts.paths.is_empty() {
        let mut chunks = String::new();
        for path in &opts.paths {
            match std::fs::read_to_string(path) {
                Ok(blob) => chunks.push_str(&blob),
                Err(_) => {
                    let _ = writeln!(std::io::stderr(), "jsonchain: cannot read {}", path);
                    return ReadResult::Unreadable;
                }
            }
        }
        ReadResult::Ok(chunks)
    } else {
        let mut blob = String::new();
        let _ = std::io::stdin().read_to_string(&mut blob);
        ReadResult::Ok(blob)
    }
}

fn parse_records(payload: &str) -> Result<Vec<(String, json::Object)>, Malformed> {
    let mut records: Vec<(String, json::Object)> = Vec::new();
    for (offset, raw) in payload.split('\n').enumerate() {
        let line = offset + 1;
        if raw.trim().is_empty() {
            continue;
        }
        let object = match json::parse_object(raw) {
            Err(()) => {
                return Err(Malformed { line, reason: "record line is not valid json".to_string() })
            }
            Ok(None) => {
                return Err(Malformed { line, reason: "record line is not an object".to_string() })
            }
            Ok(Some(obj)) => obj,
        };
        let key = match object.get_str("key") {
            Some(k) => k,
            None => {
                return Err(Malformed { line, reason: "missing field key".to_string() })
            }
        };
        if object.get("elems").is_none() {
            return Err(Malformed { line, reason: "missing field elems".to_string() });
        }
        records.push((key, object));
    }
    Ok(records)
}

fn esc(s: &str) -> String {
    let mut out = String::new();
    for c in s.chars() {
        match c {
            '"' => out.push_str("\\\""),
            '\\' => out.push_str("\\\\"),
            _ => out.push(c),
        }
    }
    out
}

fn render(state: &fold::State, fmt: &str) -> String {
    let mut lines: Vec<String> = Vec::new();
    if fmt == "json" {
        let mut body = String::from("{\"terminal\":{");
        for (i, key) in state.order.iter().enumerate() {
            let position = state.keys.iter().rposition(|k| k == key).unwrap();
            let t = &state.terminals[position];
            if i > 0 {
                body.push(',');
            }
            body.push_str(&format!(
                "\"{}\":{{\"owned\":{},\"render\":\"{}\"}}",
                esc(key),
                t.owned,
                esc(&t.render)
            ));
        }
        body.push_str(&format!(
            "}},\"drops\":{},\"fold\":{},\"total\":\"{}\"}}",
            state.drops,
            state.fold,
            fold::render_f64(state.total)
        ));
        return body;
    }
    for key in &state.order {
        let position = state.keys.iter().rposition(|k| k == key).unwrap();
        let t = &state.terminals[position];
        lines.push(format!(
            "{} {{\"owned\":{},\"render\":\"{}\"}}",
            key,
            t.owned,
            esc(&t.render)
        ));
    }
    lines.push(format!("drops={}", state.drops));
    lines.push(format!("fold={}", state.fold));
    lines.push(format!("total={}", fold::render_f64(state.total)));
    lines.join("\n")
}

fn run() -> i32 {
    let argv: Vec<String> = std::env::args().skip(1).collect();
    let opts = match parse_args(&argv) {
        Some(o) => o,
        None => return 2,
    };

    if opts.command == "links" {
        let names: Vec<String> = links::CHAIN
            .iter()
            .map(|l| format!("{} {}", l.toolchain, l.edition))
            .collect();
        println!("{}", names.join("\n"));
        return 0;
    }

    if let Err(link) = check_order(&opts.apply) {
        let _ = writeln!(
            std::io::stderr(),
            "jsonchain: migration step out of order at link {}",
            link
        );
        return 5;
    }

    let payload = match read_payload(&opts) {
        ReadResult::Unreadable => return 4,
        ReadResult::Ok(p) => p,
    };

    let records = match parse_records(&payload) {
        Err(bad) => {
            let _ = writeln!(
                std::io::stderr(),
                "jsonchain: malformed record at line {}: {}",
                bad.line,
                bad.reason
            );
            return 3;
        }
        Ok(r) => r,
    };

    let state = fold::fold(&records);
    let text = render(&state, &opts.format);
    if !text.is_empty() {
        println!("{}", text);
    }
    0
}

fn main() {
    std::process::exit(run());
}
