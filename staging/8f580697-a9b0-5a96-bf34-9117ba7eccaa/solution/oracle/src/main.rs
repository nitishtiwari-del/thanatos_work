// Command line front door for dotplan, ported from the Python source.
//
// Invocation:
//   dotplan [--since TS] [--format FORMAT] <plan|rank|verify> [PATH...]
//
// Exit contract:
//   0  success
//   2  usage error (unknown flag, unknown subcommand, bad --limit)
//   3  malformed record; stderr names the one-based line number
//   4  input path could not be read

mod directives;
mod json;

use directives::{plan, rank, Plan, Record};
use json::Value;
use std::io::{Read, Write};

const REQUIRED_FIELDS: [&str; 4] = ["target", "weight", "score", "ts"];

struct Options {
    since: String,
    format: String,
    limit: i64,
    command: String,
    paths: Vec<String>,
}

struct Malformed {
    line: usize,
    reason: String,
}

// py_float renders a float the way CPython's repr does: shortest round-trip,
// but a whole value keeps its trailing ".0" where Rust would drop it.
fn py_float(v: f64) -> String {
    let s = format!("{}", v);
    if !s.contains(['.', 'e', 'E', 'n', 'N']) {
        format!("{}.0", s)
    } else {
        s
    }
}

fn json_escape(s: &str) -> String {
    let mut out = String::from("\"");
    for c in s.chars() {
        match c {
            '"' => out.push_str("\\\""),
            '\\' => out.push_str("\\\\"),
            '\n' => out.push_str("\\n"),
            '\t' => out.push_str("\\t"),
            '\r' => out.push_str("\\r"),
            c if (c as u32) < 0x20 => out.push_str(&format!("\\u{:04x}", c as u32)),
            c => out.push(c),
        }
    }
    out.push('"');
    out
}

fn parse_args(argv: &[String]) -> Option<Options> {
    let mut opts = Options {
        since: String::new(),
        format: "json".to_string(),
        limit: 3,
        command: String::new(),
        paths: Vec::new(),
    };
    let mut i = 0;
    while i < argv.len() {
        let token = &argv[i];
        if token == "--since" {
            i += 1;
            if i >= argv.len() {
                return None;
            }
            opts.since = argv[i].clone();
        } else if token == "--format" {
            i += 1;
            if i >= argv.len() || (argv[i] != "json" && argv[i] != "text") {
                return None;
            }
            opts.format = argv[i].clone();
        } else if token == "--limit" {
            i += 1;
            if i >= argv.len() {
                return None;
            }
            match argv[i].parse::<i64>() {
                Ok(n) => opts.limit = n,
                Err(_) => return None,
            }
        } else if token.starts_with('-') {
            return None;
        } else if opts.command.is_empty() {
            opts.command = token.clone();
        } else {
            opts.paths.push(token.clone());
        }
        i += 1;
    }
    if opts.command != "plan" && opts.command != "rank" && opts.command != "verify" {
        return None;
    }
    Some(opts)
}

enum ReadResult {
    Ok(Vec<Record>),
    Bad(Malformed),
    Unreadable,
}

// A ts is stringified with str(record["ts"]) in the source. For the probe set
// every ts is a string, so the string branch is the one measured; the others
// round out the match so a numeric or boolean ts would not panic.
fn value_to_ts(value: &Value) -> String {
    match value {
        Value::Str(s) => s.clone(),
        Value::Bool(b) => {
            if *b {
                "True".to_string()
            } else {
                "False".to_string()
            }
        }
        Value::Null => "None".to_string(),
        Value::Num(n) => py_float(*n),
    }
}

fn read_records(opts: &Options) -> ReadResult {
    let payload = if !opts.paths.is_empty() {
        let mut chunks = String::new();
        for path in &opts.paths {
            match std::fs::read_to_string(path) {
                Ok(blob) => chunks.push_str(&blob),
                Err(_) => {
                    let _ = writeln!(std::io::stderr(), "dotplan: cannot read {}", path);
                    return ReadResult::Unreadable;
                }
            }
        }
        chunks
    } else {
        let mut blob = String::new();
        let _ = std::io::stdin().read_to_string(&mut blob);
        blob
    };

    let mut records: Vec<Record> = Vec::new();
    for (offset, raw) in payload.split('\n').enumerate() {
        let line = offset + 1;
        if raw.trim().is_empty() {
            continue;
        }
        let object = match json::parse_object(raw) {
            Err(()) => {
                return ReadResult::Bad(Malformed {
                    line,
                    reason: "not valid json".to_string(),
                })
            }
            Ok(None) => {
                return ReadResult::Bad(Malformed {
                    line,
                    reason: "record is not an object".to_string(),
                })
            }
            Ok(Some(obj)) => obj,
        };
        for field in REQUIRED_FIELDS.iter() {
            if !object.contains(field) {
                return ReadResult::Bad(Malformed {
                    line,
                    reason: format!("missing field {}", field),
                });
            }
        }
        let ts = object.get("ts").map(value_to_ts).unwrap_or_default();
        if !opts.since.is_empty() && ts < opts.since {
            continue;
        }
        let weight = match object.get("weight") {
            Some(Value::Num(n)) => *n as i64,
            _ => 0,
        };
        let score = match object.get("score") {
            Some(Value::Num(n)) => *n,
            _ => 0.0,
        };
        let target = match object.get("target") {
            Some(Value::Str(s)) => s.clone(),
            _ => String::new(),
        };
        records.push(Record {
            target,
            weight,
            score,
            ts,
        });
    }
    ReadResult::Ok(records)
}

// marshal_plan writes the plan in first-seen target order. Handing the map to a
// serialiser would sort or randomise the keys and lose the source's order.
fn marshal_plan(plan: &Plan) -> String {
    let mut buf = String::new();
    buf.push('{');
    for (i, target) in plan.order.iter().enumerate() {
        if i > 0 {
            buf.push(',');
        }
        buf.push_str(&json_escape(target));
        let body = &plan.body[target];
        buf.push_str(":{\"count\":");
        buf.push_str(&body.count.to_string());
        buf.push_str(",\"bucket\":");
        buf.push_str(&body.bucket.to_string());
        buf.push_str(",\"mean\":");
        buf.push_str(&py_float(body.mean));
        buf.push_str(",\"lanes\":[");
        for (j, lane) in body.lanes.iter().enumerate() {
            if j > 0 {
                buf.push(',');
            }
            buf.push_str(&lane.to_string());
        }
        buf.push_str("]}");
    }
    buf.push('}');
    buf
}

fn marshal_rank(plan: &Plan, limit: i64) -> String {
    let rows = rank(plan, limit);
    let mut buf = String::new();
    buf.push('[');
    for (i, row) in rows.iter().enumerate() {
        if i > 0 {
            buf.push(',');
        }
        buf.push_str("{\"target\":");
        buf.push_str(&json_escape(&row.target));
        buf.push_str(",\"bucket\":");
        buf.push_str(&row.bucket.to_string());
        buf.push('}');
    }
    buf.push(']');
    buf
}

fn render_text(plan: &Plan) -> String {
    let mut lines: Vec<String> = Vec::new();
    for target in &plan.order {
        let body = &plan.body[target];
        let lanes: Vec<String> = body.lanes.iter().map(|l| l.to_string()).collect();
        lines.push(format!(
            "{} count={} bucket={} mean={:.1} lanes={}",
            target,
            body.count,
            body.bucket,
            body.mean,
            lanes.join(",")
        ));
    }
    lines.join("\n")
}

fn run() -> i32 {
    let argv: Vec<String> = std::env::args().skip(1).collect();
    let opts = match parse_args(&argv) {
        Some(o) => o,
        None => return 2,
    };

    let records = match read_records(&opts) {
        ReadResult::Unreadable => return 4,
        ReadResult::Bad(bad) => {
            let _ = writeln!(
                std::io::stderr(),
                "dotplan: malformed record at line {}: {}",
                bad.line,
                bad.reason
            );
            return 3;
        }
        ReadResult::Ok(records) => records,
    };

    let planned = plan(&records);

    match opts.command.as_str() {
        "verify" => {
            println!("{}", records.len());
            return 0;
        }
        "rank" => {
            println!("{}", marshal_rank(&planned, opts.limit));
            return 0;
        }
        _ => {}
    }

    if opts.format == "text" {
        let text = render_text(&planned);
        if !text.is_empty() {
            println!("{}", text);
        }
        return 0;
    }

    println!("{}", marshal_plan(&planned));
    0
}

fn main() {
    std::process::exit(run());
}
