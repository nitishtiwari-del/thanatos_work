// Command line front door for newsreplay, ported onto the axum 0.7 app. The
// invocation contract, the response-line shape and the persisted-EFFECT line are
// pinned to the actix source contract.
//
// Invocation:
//   newsreplay [--base PATH] [--format FORMAT] <replay|routes> [PATH...]
//
// Exit contract:
//   0  the stream replayed
//   2  usage error
//   3  a request line is not a JSON object; stderr names the one-based line
//   4  input path could not be read

mod axum_app;
mod json;

use axum_app::{dispatch, Store};
use std::io::{Read, Write};

struct Options {
    base: String,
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
        base: String::new(),
        format: "line".to_string(),
        command: String::new(),
        paths: Vec::new(),
    };
    let mut i = 0;
    while i < argv.len() {
        let token = &argv[i];
        if token == "--base" {
            i += 1;
            if i >= argv.len() {
                return None;
            }
            opts.base = argv[i].clone();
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
    if opts.command != "replay" && opts.command != "routes" {
        return None;
    }
    Some(opts)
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
                    let _ = writeln!(std::io::stderr(), "newsreplay: cannot read {}", path);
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

struct Request {
    method: String,
    path: String,
    body: json::Object,
}

fn parse_requests(payload: &str, base: &str) -> Result<Vec<Request>, Malformed> {
    let mut requests: Vec<Request> = Vec::new();
    for (offset, raw) in payload.split('\n').enumerate() {
        let line = offset + 1;
        if raw.trim().is_empty() {
            continue;
        }
        let object = match json::parse_object(raw) {
            Err(()) => {
                return Err(Malformed { line, reason: "request line is not valid json".to_string() })
            }
            Ok(None) => {
                return Err(Malformed { line, reason: "request line is not an object".to_string() })
            }
            Ok(Some(obj)) => obj,
        };
        let method = object.get_str("method").unwrap_or_else(|| "GET".to_string());
        let path_field = object.get_str("path").unwrap_or_else(|| "/".to_string());
        let path = format!("{}{}", base, path_field);
        let body = match object.get_obj("body") {
            Some(o) => o.clone(),
            None => json::Object { keys: Vec::new(), vals: Vec::new() },
        };
        requests.push(Request { method, path, body });
    }
    Ok(requests)
}

fn render_line(status: u16, body: &str, allow: &Option<String>, location: &Option<String>, flash: &Option<String>) -> String {
    let mut line = format!("{} {}", status, body);
    if let Some(a) = allow {
        line.push_str(&format!(" allow={}", a));
    }
    if let Some(l) = location {
        line.push_str(&format!(" location={}", l));
    }
    if let Some(f) = flash {
        line.push_str(&format!(" flash={}", f));
    }
    line
}

fn run() -> i32 {
    let argv: Vec<String> = std::env::args().skip(1).collect();
    let opts = match parse_args(&argv) {
        Some(o) => o,
        None => return 2,
    };

    if opts.command == "routes" {
        let mut names: Vec<&str> = axum_app::ROUTES.iter().map(|(r, _)| *r).collect();
        names.sort();
        println!("{}", names.join("\n"));
        return 0;
    }

    let payload = match read_payload(&opts) {
        ReadResult::Unreadable => return 4,
        ReadResult::Ok(p) => p,
    };

    let requests = match parse_requests(&payload, &opts.base) {
        Err(bad) => {
            let _ = writeln!(
                std::io::stderr(),
                "newsreplay: malformed request at line {}: {}",
                bad.line,
                bad.reason
            );
            return 3;
        }
        Ok(r) => r,
    };

    let mut store = Store::new();
    let mut out: Vec<String> = Vec::new();
    for request in &requests {
        let response = dispatch(&mut store, &request.method, &request.path, &request.body);
        if opts.format == "json" {
            let mut obj = format!("{{\"status\":{}", response.status);
            if let Some(a) = &response.allow {
                obj.push_str(&format!(",\"allow\":\"{}\"", a));
            }
            if let Some(l) = &response.location {
                obj.push_str(&format!(",\"location\":\"{}\"", l));
            }
            obj.push('}');
            out.push(obj);
        } else {
            out.push(render_line(response.status, &response.body, &response.allow, &response.location, &response.flash));
        }
    }

    out.push(format!(
        "effect subs={} tokens={} queue={} idem={} flash={} session={}",
        store.subscriptions,
        store.tokens,
        store.queue,
        store.idempotency.len(),
        store.flash,
        store.session
    ));

    let text = out.join("\n");
    if !text.is_empty() {
        println!("{}", text);
    }
    0
}

fn main() {
    std::process::exit(run());
}
