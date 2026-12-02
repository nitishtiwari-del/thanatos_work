// Command line front door for clapchain, ported onto the Rust 1.85 / edition
// 2024 terminal link. The behaviour, weight fold, iteration tag, ratio, overflow
// form, lossy width, ledger line and exit contract are pinned to the source
// contract.
//
// Exit contract:
//   0  the stream replayed (a deprecated option warns on stderr, still exits 0)
//   2  usage error (unknown flag, unknown subcommand) or a malformed plan line
//   3  a plan requests an option REMOVED at the terminal link; stderr names it
//   4  input path could not be read

mod codec;
mod links;
mod weigh;

use links::apply_chain;
use std::io::{Read, Write};
use weigh::{fold_weights, lossy_width, overflow_form, render_ratio};

struct Options {
    format: String,
    command: String,
    paths: Vec<String>,
}

struct Malformed {
    line: usize,
    reason: String,
}

const REMOVED_AT_TERMINAL: &[&str] = &["allow_mut_from_ref"];

fn parse_args(argv: &[String]) -> Option<Options> {
    let mut opts = Options {
        format: "line".to_string(),
        command: String::new(),
        paths: Vec::new(),
    };
    let mut i = 0;
    while i < argv.len() {
        let token = &argv[i];
        if token == "--format" {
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
    if opts.command != "replay" && opts.command != "chain" {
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
                    let _ = writeln!(std::io::stderr(), "clapchain: cannot read {}", path);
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

struct Observable {
    sum: i64,
    iter_tag: String,
    ratio: String,
    overflow: String,
    width: usize,
    deprecations: Vec<String>,
    ledger: Vec<String>,
}

enum PlanResult {
    Removed(String),
    Observed(Observable),
}

fn observe(plan: &codec::Object) -> PlanResult {
    for key in &plan.keys {
        if REMOVED_AT_TERMINAL.contains(&key.as_str()) {
            return PlanResult::Removed(key.clone());
        }
    }

    let request_ref_fold = matches!(plan.get("ref_fold"), Some(codec::Value::Bool(true)));
    let state = apply_chain(request_ref_fold);

    let weights: Vec<i64> = match plan.get_arr("weights") {
        Some(items) => items
            .iter()
            .map(|v| match v {
                codec::Value::Num(n) => *n as i64,
                _ => 0,
            })
            .collect(),
        None => Vec::new(),
    };
    let (sum, iter_tag) = fold_weights(&weights, &state);

    let numer = plan.get_num("numer").unwrap_or(0.0);
    let denom = plan.get_num("denom").unwrap_or(1.0);
    let ratio = render_ratio(numer, denom);

    let overflow = overflow_form(sum, &state).to_string();

    let value = plan.get_str("value").unwrap_or_default();
    let bad_escapes = plan.get_num("bad_escapes").unwrap_or(0.0) as usize;
    let width = lossy_width(&value, bad_escapes);

    PlanResult::Observed(Observable {
        sum,
        iter_tag: iter_tag.to_string(),
        ratio,
        overflow,
        width,
        deprecations: state.deprecations,
        ledger: state.ledger,
    })
}

struct Request {
    body: codec::Object,
}

fn parse_requests(payload: &str) -> Result<Vec<Request>, Malformed> {
    let mut requests: Vec<Request> = Vec::new();
    for (offset, raw) in payload.split('\n').enumerate() {
        let line = offset + 1;
        if raw.trim().is_empty() {
            continue;
        }
        let object = match codec::parse_object(raw) {
            Err(()) => {
                return Err(Malformed { line, reason: "plan line is not valid json".to_string() })
            }
            Ok(None) => {
                return Err(Malformed { line, reason: "plan line is not an object".to_string() })
            }
            Ok(Some(obj)) => obj,
        };
        requests.push(Request { body: object });
    }
    Ok(requests)
}

fn render_line(obs: &Observable) -> String {
    format!(
        "sum={} iter={} ratio={} overflow={} width={}",
        obs.sum, obs.iter_tag, obs.ratio, obs.overflow, obs.width
    )
}

fn run() -> i32 {
    let argv: Vec<String> = std::env::args().skip(1).collect();
    let opts = match parse_args(&argv) {
        Some(o) => o,
        None => return 2,
    };

    if opts.command == "chain" {
        println!("{}", links::CHAIN.join(","));
        return 0;
    }

    let payload = match read_payload(&opts) {
        ReadResult::Unreadable => return 4,
        ReadResult::Ok(p) => p,
    };

    let requests = match parse_requests(&payload) {
        Err(bad) => {
            let _ = writeln!(
                std::io::stderr(),
                "clapchain: malformed plan at line {}: {}",
                bad.line,
                bad.reason
            );
            return 2;
        }
        Ok(r) => r,
    };

    let mut out: Vec<String> = Vec::new();
    let mut last_ledger: Option<Vec<String>> = None;
    for request in &requests {
        match observe(&request.body) {
            PlanResult::Removed(key) => {
                let _ = writeln!(
                    std::io::stderr(),
                    "clapchain: option removed at terminal link: {}",
                    key
                );
                return 3;
            }
            PlanResult::Observed(obs) => {
                for dep in &obs.deprecations {
                    let _ = writeln!(
                        std::io::stderr(),
                        "clapchain: deprecated option honoured: {}",
                        dep
                    );
                }
                if opts.format == "json" {
                    out.push(format!(
                        "{{\"sum\":{},\"iter\":\"{}\",\"ratio\":\"{}\",\"overflow\":\"{}\",\"width\":{}}}",
                        obs.sum, obs.iter_tag, obs.ratio, obs.overflow, obs.width
                    ));
                } else {
                    out.push(render_line(&obs));
                }
                last_ledger = Some(obs.ledger.clone());
            }
        }
    }

    let ledger_text = match last_ledger {
        None => "none".to_string(),
        Some(l) => l.join("|"),
    };
    out.push(format!("ledger={}", ledger_text));

    let text = out.join("\n");
    if !text.is_empty() {
        println!("{}", text);
    }
    0
}

fn main() {
    std::process::exit(run());
}
