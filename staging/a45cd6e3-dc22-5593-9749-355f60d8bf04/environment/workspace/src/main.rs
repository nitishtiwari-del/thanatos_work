//! Replay front door for the cedarsvc agent model.
//!
//! Reads a newline-delimited log of requests, dispatches each through the
//! Rocket 0.5 router model against one shared in-memory store, and prints the
//! outcome. The replay keeps every request on identical store state, so the
//! writeback effect of a create is observable in the next line.
//!
//! Exit contract:
//!     0  log fully replayed
//!     2  usage error (unknown subcommand, unknown flag)
//!     3  malformed replay line; stderr names the one-based line number
//!     4  input path could not be read

use std::io::{self, Read, Write};
use std::process::ExitCode;

mod agent;

use agent::error;
use agent::router::{self, Body, Reply, Request};
use agent::store::PolicyStore;
use minijson::ObjectExt;

struct Options {
    command: String,
    format: String,
    token: Option<String>,
    paths: Vec<String>,
}

fn parse_args(argv: &[String]) -> Result<Options, u8> {
    let mut opts = Options {
        command: String::new(),
        format: "json".to_string(),
        token: None,
        paths: Vec::new(),
    };
    let mut i = 0;
    while i < argv.len() {
        let token = &argv[i];
        if token == "--format" {
            i += 1;
            if i >= argv.len() || (argv[i] != "json" && argv[i] != "text") {
                return Err(2);
            }
            opts.format = argv[i].clone();
        } else if token == "--token" {
            i += 1;
            if i >= argv.len() {
                return Err(2);
            }
            opts.token = Some(argv[i].clone());
        } else if token.starts_with('-') {
            return Err(2);
        } else if opts.command.is_empty() {
            opts.command = token.clone();
        } else {
            opts.paths.push(token.clone());
        }
        i += 1;
    }
    if opts.command != "replay" && opts.command != "routes" {
        return Err(2);
    }
    Ok(opts)
}

/// A line of the replay log is a tiny JSON object with method, path and an
/// optional body and authorization. Parsing is hand-rolled and std-only; a line
/// that is not a JSON object, or is missing method or path, is a malformed
/// replay line (exit 3), distinct from a malformed request BODY (status 400).
struct Parsed {
    method: String,
    path: String,
    authorized_field: Option<bool>,
    body: Body,
}

fn parse_line(raw: &str) -> Option<Parsed> {
    let value = minijson::parse(raw)?;
    let object = value.as_object()?;
    let method = object.field("method")?.as_string()?;
    let path = object.field("path")?.as_string()?;
    let authorized_field = object.field("authorized").and_then(|v| v.as_bool());
    let body = match object.field("body") {
        None => Body::None,
        Some(minijson::Value::Object(fields)) => {
            match fields.iter().find(|(k, _)| k == "id") {
                Some((_, minijson::Value::String(id))) => Body::Object { id: id.clone() },
                _ => Body::Malformed,
            }
        }
        Some(_) => Body::Malformed,
    };
    Some(Parsed {
        method,
        path,
        authorized_field,
        body,
    })
}

fn read_payload(paths: &[String]) -> Result<String, u8> {
    if paths.is_empty() {
        let mut buffer = String::new();
        let _ = io::stdin().read_to_string(&mut buffer);
        return Ok(buffer);
    }
    let mut buffer = String::new();
    for path in paths {
        match std::fs::read_to_string(path) {
            Ok(text) => buffer.push_str(&text),
            Err(_) => {
                let mut stderr = io::stderr();
                let _ = writeln!(stderr, "cedarsvc: cannot read {path}");
                return Err(4);
            }
        }
    }
    Ok(buffer)
}

fn run() -> Result<(), u8> {
    let argv: Vec<String> = std::env::args().skip(1).collect();
    let opts = parse_args(&argv)?;

    if opts.command == "routes" {
        let mut stdout = io::stdout();
        let _ = writeln!(stdout, "GET /policies/<id>");
        let _ = writeln!(stdout, "POST /policies");
        return Ok(());
    }

    let payload = read_payload(&opts.paths)?;
    let mut store = PolicyStore::new();
    let mut replies: Vec<Reply> = Vec::new();

    for (offset, raw) in payload.split('\n').enumerate() {
        let line_number = offset + 1;
        if raw.trim().is_empty() {
            continue;
        }
        let parsed = match parse_line(raw) {
            Some(parsed) => parsed,
            None => {
                let mut stderr = io::stderr();
                let _ = writeln!(
                    stderr,
                    "cedarsvc: malformed replay line at line {line_number}: not a request object"
                );
                return Err(3);
            }
        };
        // The agent authenticates against a configured token. When a token is
        // configured, a line is authorized only if it declares authorized:true.
        // When no token is configured the guard passes unconditionally. This is
        // the ApiKey::validate_matching_header contract.
        let authorized = match &opts.token {
            None => true,
            Some(_) => parsed.authorized_field.unwrap_or(false),
        };
        let request = Request {
            method: parsed.method,
            path: parsed.path,
            authorized,
            body: parsed.body,
        };
        replies.push(router::dispatch(&request, &mut store));
    }

    let mut stdout = io::stdout();
    if opts.format == "text" {
        for reply in &replies {
            let _ = writeln!(stdout, "{} {}", reply.status, reply.body);
        }
    } else {
        let mut out = String::new();
        out.push('[');
        for (i, reply) in replies.iter().enumerate() {
            if i > 0 {
                out.push(',');
            }
            out.push_str("{\"status\":");
            out.push_str(&reply.status.to_string());
            out.push_str(",\"body\":");
            error::push_json_string(&mut out, &reply.body);
            out.push('}');
        }
        out.push(']');
        let _ = writeln!(stdout, "{out}");
    }
    Ok(())
}

fn main() -> ExitCode {
    match run() {
        Ok(()) => ExitCode::from(0),
        Err(code) => ExitCode::from(code),
    }
}

/// A std-only JSON reader sufficient for the replay log: objects, strings,
/// booleans, numbers and arrays, enough to decide object-ness and read the
/// method, path, authorized and body.id fields. It deliberately does not depend
/// on serde, because the verifier's cargo cache carries none.
mod minijson {
    pub enum Value {
        Null,
        Bool(bool),
        Number(f64),
        String(String),
        Array(Vec<Value>),
        Object(Vec<(String, Value)>),
    }

    impl Value {
        pub fn as_object(&self) -> Option<&Vec<(String, Value)>> {
            match self {
                Value::Object(fields) => Some(fields),
                _ => None,
            }
        }
        pub fn as_string(&self) -> Option<String> {
            match self {
                Value::String(s) => Some(s.clone()),
                _ => None,
            }
        }
        pub fn as_bool(&self) -> Option<bool> {
            match self {
                Value::Bool(b) => Some(*b),
                _ => None,
            }
        }
    }

    pub trait ObjectExt {
        fn field(&self, key: &str) -> Option<&Value>;
    }

    impl ObjectExt for Vec<(String, Value)> {
        fn field(&self, key: &str) -> Option<&Value> {
            self.iter().find(|(k, _)| k == key).map(|(_, v)| v)
        }
    }

    pub fn parse(input: &str) -> Option<Value> {
        let bytes: Vec<char> = input.chars().collect();
        let mut pos = 0;
        skip_ws(&bytes, &mut pos);
        let value = parse_value(&bytes, &mut pos)?;
        skip_ws(&bytes, &mut pos);
        if pos != bytes.len() {
            return None;
        }
        Some(value)
    }

    fn skip_ws(bytes: &[char], pos: &mut usize) {
        while *pos < bytes.len() && bytes[*pos].is_whitespace() {
            *pos += 1;
        }
    }

    fn parse_value(bytes: &[char], pos: &mut usize) -> Option<Value> {
        skip_ws(bytes, pos);
        if *pos >= bytes.len() {
            return None;
        }
        match bytes[*pos] {
            '{' => parse_object(bytes, pos),
            '[' => parse_array(bytes, pos),
            '"' => parse_string(bytes, pos).map(Value::String),
            't' | 'f' => parse_bool(bytes, pos),
            'n' => parse_null(bytes, pos),
            _ => parse_number(bytes, pos),
        }
    }

    fn parse_object(bytes: &[char], pos: &mut usize) -> Option<Value> {
        *pos += 1;
        let mut fields = Vec::new();
        skip_ws(bytes, pos);
        if *pos < bytes.len() && bytes[*pos] == '}' {
            *pos += 1;
            return Some(Value::Object(fields));
        }
        loop {
            skip_ws(bytes, pos);
            let key = parse_string(bytes, pos)?;
            skip_ws(bytes, pos);
            if *pos >= bytes.len() || bytes[*pos] != ':' {
                return None;
            }
            *pos += 1;
            let value = parse_value(bytes, pos)?;
            fields.push((key, value));
            skip_ws(bytes, pos);
            if *pos >= bytes.len() {
                return None;
            }
            match bytes[*pos] {
                ',' => {
                    *pos += 1;
                }
                '}' => {
                    *pos += 1;
                    return Some(Value::Object(fields));
                }
                _ => return None,
            }
        }
    }

    fn parse_array(bytes: &[char], pos: &mut usize) -> Option<Value> {
        *pos += 1;
        let mut items = Vec::new();
        skip_ws(bytes, pos);
        if *pos < bytes.len() && bytes[*pos] == ']' {
            *pos += 1;
            return Some(Value::Array(items));
        }
        loop {
            let value = parse_value(bytes, pos)?;
            items.push(value);
            skip_ws(bytes, pos);
            if *pos >= bytes.len() {
                return None;
            }
            match bytes[*pos] {
                ',' => {
                    *pos += 1;
                }
                ']' => {
                    *pos += 1;
                    return Some(Value::Array(items));
                }
                _ => return None,
            }
        }
    }

    fn parse_string(bytes: &[char], pos: &mut usize) -> Option<String> {
        if *pos >= bytes.len() || bytes[*pos] != '"' {
            return None;
        }
        *pos += 1;
        let mut out = String::new();
        while *pos < bytes.len() {
            let ch = bytes[*pos];
            *pos += 1;
            match ch {
                '"' => return Some(out),
                '\\' => {
                    if *pos >= bytes.len() {
                        return None;
                    }
                    let esc = bytes[*pos];
                    *pos += 1;
                    match esc {
                        '"' => out.push('"'),
                        '\\' => out.push('\\'),
                        'n' => out.push('\n'),
                        't' => out.push('\t'),
                        '/' => out.push('/'),
                        _ => return None,
                    }
                }
                c => out.push(c),
            }
        }
        None
    }

    fn parse_bool(bytes: &[char], pos: &mut usize) -> Option<Value> {
        let rest: String = bytes[*pos..].iter().collect();
        if rest.starts_with("true") {
            *pos += 4;
            Some(Value::Bool(true))
        } else if rest.starts_with("false") {
            *pos += 5;
            Some(Value::Bool(false))
        } else {
            None
        }
    }

    fn parse_null(bytes: &[char], pos: &mut usize) -> Option<Value> {
        let rest: String = bytes[*pos..].iter().collect();
        if rest.starts_with("null") {
            *pos += 4;
            Some(Value::Null)
        } else {
            None
        }
    }

    fn parse_number(bytes: &[char], pos: &mut usize) -> Option<Value> {
        let start = *pos;
        while *pos < bytes.len()
            && (bytes[*pos].is_ascii_digit()
                || bytes[*pos] == '-'
                || bytes[*pos] == '+'
                || bytes[*pos] == '.'
                || bytes[*pos] == 'e'
                || bytes[*pos] == 'E')
        {
            *pos += 1;
        }
        if start == *pos {
            return None;
        }
        let text: String = bytes[start..*pos].iter().collect();
        text.parse::<f64>().ok().map(Value::Number)
    }
}
