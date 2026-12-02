//! Command line front door for bufkit.
//!
//! Exit contract:
//!     0  success
//!     2  usage error (unknown flag, unknown subcommand, bad --limit)
//!     3  malformed record; stderr names the one-based line number
//!     4  input path could not be read

mod aggregate;
mod json;

use aggregate::{rank, summarise, Plan, Record};
use json::Value;
use std::io::{Read, Write};

const REQUIRED_FIELDS: [&str; 4] = ["label", "offset", "content", "ts"];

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

/// render_float renders a float the way `format!("{}", v)` does: shortest
/// round-trip, dropping the trailing ".0" on a whole value. Java's
/// Double.toString keeps the ".0", so the port has to strip it.
fn render_float(v: f64) -> String {
    format!("{}", v)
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
    if opts.command != "summarise" && opts.command != "rank" && opts.command != "verify" {
        return None;
    }
    Some(opts)
}

enum ReadResult {
    Ok(Vec<Record>),
    Bad(Malformed),
    Unreadable,
}

fn read_records(opts: &Options) -> ReadResult {
    let payload = if !opts.paths.is_empty() {
        let mut chunks = String::new();
        for path in &opts.paths {
            match std::fs::read_to_string(path) {
                Ok(blob) => chunks.push_str(&blob),
                Err(_) => {
                    let _ = writeln!(std::io::stderr(), "bufkit: cannot read {}", path);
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
        let decoded = match json::parse(raw) {
            Ok(value) => value,
            Err(_) => {
                return ReadResult::Bad(Malformed {
                    line,
                    reason: "not valid json".to_string(),
                })
            }
        };
        let object = match decoded {
            Value::Object(obj) => obj,
            _ => {
                return ReadResult::Bad(Malformed {
                    line,
                    reason: "record is not an object".to_string(),
                })
            }
        };
        for field in REQUIRED_FIELDS.iter() {
            if !object.contains_key(field) {
                return ReadResult::Bad(Malformed {
                    line,
                    reason: format!("missing field {}", field),
                });
            }
        }
        let ts = match object.get("ts") {
            Some(Value::Str(s)) => s.clone(),
            Some(Value::Number(n)) => render_float(*n),
            Some(Value::Bool(b)) => b.to_string(),
            Some(Value::Null) => "null".to_string(),
            _ => String::new(),
        };
        if !opts.since.is_empty() && ts < opts.since {
            continue;
        }
        let seg_offset = match object.get("offset") {
            Some(Value::Number(n)) => *n as i64,
            _ => 0,
        };
        let content = match object.get("content") {
            Some(Value::Str(s)) => s.clone(),
            _ => String::new(),
        };
        let label = match object.get("label") {
            Some(Value::Str(s)) => s.clone(),
            _ => String::new(),
        };
        records.push(Record {
            label,
            offset: seg_offset,
            content,
            ts,
        });
    }
    ReadResult::Ok(records)
}

fn quote(s: &str) -> String {
    let mut sb = String::new();
    sb.push('"');
    for c in s.chars() {
        if c == '"' || c == '\\' {
            sb.push('\\');
            sb.push(c);
        } else {
            sb.push(c);
        }
    }
    sb.push('"');
    sb
}

/// marshal_plan writes the plan in first-seen label order. Handing the map to a
/// serialiser would sort or randomise the keys and lose the source's order.
fn marshal_plan(plan: &Plan) -> String {
    let mut buf = String::new();
    buf.push('{');
    for (i, label) in plan.order.iter().enumerate() {
        if i > 0 {
            buf.push(',');
        }
        let body = &plan.body[label];
        buf.push_str(&quote(label));
        buf.push_str(":{\"count\":");
        buf.push_str(&body.count.to_string());
        buf.push_str(",\"bucket\":");
        buf.push_str(&body.bucket.to_string());
        buf.push_str(",\"mean\":");
        buf.push_str(&render_float(body.mean));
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
        buf.push_str("{\"label\":");
        buf.push_str(&quote(&row.label));
        buf.push_str(",\"bucket\":");
        buf.push_str(&row.bucket.to_string());
        buf.push('}');
    }
    buf.push(']');
    buf
}

fn render_text(plan: &Plan) -> String {
    let mut lines: Vec<String> = Vec::new();
    for label in &plan.order {
        let body = &plan.body[label];
        let lanes: Vec<String> = body.lanes.iter().map(|l| l.to_string()).collect();
        lines.push(format!(
            "{} count={} bucket={} mean={} lanes={}",
            label,
            body.count,
            body.bucket,
            render_float(body.mean),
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
                "bufkit: malformed record at line {}: {}",
                bad.line,
                bad.reason
            );
            return 3;
        }
        ReadResult::Ok(records) => records,
    };

    let plan = summarise(&records);

    match opts.command.as_str() {
        "verify" => {
            println!("{}", records.len());
            return 0;
        }
        "rank" => {
            println!("{}", marshal_rank(&plan, opts.limit));
            return 0;
        }
        _ => {}
    }

    if opts.format == "text" {
        let text = render_text(&plan);
        if !text.is_empty() {
            println!("{}", text);
        }
        return 0;
    }

    println!("{}", marshal_plan(&plan));
    0
}

fn main() {
    std::process::exit(run());
}
