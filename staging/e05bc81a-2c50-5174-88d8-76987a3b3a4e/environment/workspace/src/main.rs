// Command line front door for clapchain, standing in for the clap v3.2.25 parser
// carried across the Rust 1.56.1/2021 -> 1.65/2021 -> 1.75/2021 -> 1.85/2024
// toolchain-and-edition chain.
//
// Invocation:
//   clapchain [--format FORMAT] <replay|chain> [PATH...]
//
// It reads a parse-plan stream (one JSON plan object per non-blank line), carries
// each plan through the full ordered chain, and prints one observable line per
// plan followed by a final ledger line. The observable line names the weight
// fold and its iteration tag, the rendered ratio, the overflow form, and the
// lossy display width; the ledger line is the composed terminal state after the
// FULL sequence.
//
// Exit contract:
//   0  the stream replayed (a deprecated option warns on stderr, still exits 0)
//   2  usage error (unknown flag, unknown subcommand) or a malformed plan line
//   3  a plan requests an option REMOVED at the terminal link; stderr names it
//   4  input path could not be read

mod chain;
mod fold;
mod json;

use chain::apply_chain;
use fold::{fold_weights, lossy_width, overflow_form, render_ratio};
use std::io::{Read, Write};

struct Options {
    format: String,
    command: String,
    paths: Vec<String>,
}

struct Malformed {
    line: usize,
    reason: String,
}

// Keys the edition-2024 terminal link no longer accepts. Requesting one is a
// REMOVAL, not a deprecation, and exits 3.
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

// Build the terminal observable for one plan. Returns a removal marker when the
// plan requests a key removed at the terminal link, otherwise the composed
// observable after the full ordered chain.
fn observe(plan: &json::Object) -> PlanResult {
    for key in &plan.keys {
        if REMOVED_AT_TERMINAL.contains(&key.as_str()) {
            return PlanResult::Removed(key.clone());
        }
    }

    let request_ref_fold = matches!(plan.get("ref_fold"), Some(json::Value::Bool(true)));
    let state = apply_chain(request_ref_fold);

    // Weights: a one-level array of numbers, folded to their sum with the
    // terminal iteration tag.
    let weights: Vec<i64> = match plan.get_arr("weights") {
        Some(items) => items
            .iter()
            .map(|v| match v {
                json::Value::Num(n) => *n as i64,
                _ => 0,
            })
            .collect(),
        None => Vec::new(),
    };
    let (sum, iter_tag) = fold_weights(&weights, &state);

    // Ratio: numer/denom rendered to one decimal with round-half-to-even.
    let numer = plan.get_num("numer").unwrap_or(0.0);
    let denom = plan.get_num("denom").unwrap_or(1.0);
    let ratio = render_ratio(numer, denom);

    // Overflow form for the composed terminal toolchain.
    let overflow = overflow_form(sum, &state).to_string();

    // Lossy display width over a decoded value plus any recorded bad escapes.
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
    body: json::Object,
}

fn parse_requests(payload: &str) -> Result<Vec<Request>, Malformed> {
    let mut requests: Vec<Request> = Vec::new();
    for (offset, raw) in payload.split('\n').enumerate() {
        let line = offset + 1;
        if raw.trim().is_empty() {
            continue;
        }
        let object = match json::parse_object(raw) {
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
        println!("{}", chain::CHAIN.join(","));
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
