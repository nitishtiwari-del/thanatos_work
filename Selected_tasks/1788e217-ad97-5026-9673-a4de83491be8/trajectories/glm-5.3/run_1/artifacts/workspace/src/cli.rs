// SPDX-License-Identifier: MIT
// Copyright (c) 2017-present, Jon Schlinkert.

//! The command-line front end of the library, the port of the reference
//! command: it reads one JSON request per line on standard input and writes
//! one JSON response per line on standard output.

use crate::glob;
use crate::js::{self, JString, Js, Value};

const USAGE: &str = concat!(
    "usage: picomatch < requests.jsonl\n",
    "\n",
    "Reads one JSON request per line on standard input and writes one JSON response per line.\n",
    "Requests: {\"op\":\"isMatch\",\"patterns\":P,\"inputs\":[...]}, {\"op\":\"match\",\"patterns\":P,\"inputs\":[...]},\n",
    "          {\"op\":\"test\",\"glob\":G,\"inputs\":[...]}, {\"op\":\"matchBase\",\"glob\":G,\"input\":S},\n",
    "          {\"op\":\"scan\",\"input\":S}, {\"op\":\"parse\",\"pattern\":P}, {\"op\":\"toRegex\",\"source\":S,\"inputs\":[...]}\n",
    "with optional \"options\" and \"events\".\n",
);

/// The options the command hands to the library, one per option of the
/// reference's `buildOptions`.
const PLAIN_OPTIONS: [&str; 31] = [
    "basename",
    "bash",
    "capture",
    "contains",
    "dot",
    "fastpaths",
    "flags",
    "ignore",
    "keepQuotes",
    "literalBrackets",
    "matchBase",
    "maxExtglobRecursion",
    "maxLength",
    "nobrace",
    "nobracket",
    "nocase",
    "noext",
    "noextglob",
    "noglobstar",
    "nonegate",
    "noparen",
    "parts",
    "posix",
    "prepend",
    "regex",
    "scanToEnd",
    "strictBrackets",
    "strictSlashes",
    "tokens",
    "unescape",
    "windows",
];

fn js(s: &str) -> JString {
    s.to_js()
}

/// An error the command reports: the `name` and `message` of the thrown error.
#[derive(Debug)]
pub struct ResponseError {
    pub name: JString,
    pub message: JString,
}

impl ResponseError {
    fn from_json(error: js::json::JsonError) -> ResponseError {
        ResponseError {
            name: js("SyntaxError"),
            message: error.message,
        }
    }

    fn from_lib(error: glob::errors::JsError) -> ResponseError {
        ResponseError {
            name: js(error.name),
            message: error.message,
        }
    }
}

/// The command: reads the requests, answers them, and returns the exit status.
pub fn run() -> i32 {
    let mut input = String::new();
    if std::io::Read::read_to_string(&mut std::io::stdin(), &mut input).is_err() {
        return 1;
    }

    let mut out = String::new();
    let mut failed = false;
    for line in input.split('\n') {
        if line.is_empty() {
            continue;
        }
        let response = match js::json_parse(&line.to_js()) {
            Ok(request) => handle(&request).map_err(ResponseError::from_lib),
            Err(error) => Err(ResponseError::from_json(error)),
        };
        let response = match response {
            Ok(value) => value,
            Err(error) => {
                failed = true;
                Value::Object(vec![(
                    js("error"),
                    Value::Object(vec![
                        (js("name"), Value::String(error.name)),
                        (js("message"), Value::String(error.message)),
                    ]),
                )])
            }
        };
        let line = js::json_stringify(&response).unwrap_or_else(|| js("null"));
        out.push_str(&line.to_rust_string());
        out.push('\n');
    }

    use std::io::Write;
    let stdout = std::io::stdout();
    let mut lock = stdout.lock();
    let _ = lock.write_all(out.as_bytes());
    let _ = lock.flush();

    if failed {
        1
    } else {
        0
    }
}

/// `handle(request)`: the response of one request.
fn handle(request: &Value) -> glob::errors::Result<Value> {
    if !request.is_object() {
        return Err(glob::errors::JsError {
            name: "RequestError",
            message: js("a request must be a JSON object"),
        });
    }

    let wants_events = request.get("events").map(Value::is_truthy).unwrap_or(false);
    let mut options = build_options(&request.get_or_undefined("options"), wants_events)?;
    if wants_events {
        options.events = true;
    }

    let op = request.get_or_undefined("op");
    let Value::String(op) = &op else {
        let described = stringify_op(&op);
        return Err(glob::errors::JsError {
            name: "RequestError",
            message: {
                let mut m = js("unknown op: ");
                m.push_js(&described);
                m
            },
        });
    };

    match op.to_rust_string().as_str() {
        "isMatch" => {
            let inputs = input_list(request)?;
            let patterns = request.get_or_undefined("patterns");
            let mut matcher = glob::picomatch::picomatch(&patterns, &options)?;
            let mut events: Vec<Value> = Vec::new();
            let mut results = Vec::new();
            for input in inputs {
                let outcome = matcher.call(&input_string(&input)?, &options, &mut events)?;
                results.push(match outcome {
                    glob::picomatch::CallOutcome::Bool(b) => Value::Bool(b),
                    glob::picomatch::CallOutcome::Object { is_match, .. } => Value::Bool(is_match),
                });
            }
            Ok(with_events(
                vec![(js("results"), Value::Array(results))],
                wants_events,
                events,
            ))
        }
        "match" => {
            let inputs = input_list(request)?;
            let patterns = request.get_or_undefined("patterns");
            let mut matcher = glob::picomatch::picomatch(&patterns, &options)?;
            let mut events: Vec<Value> = Vec::new();
            let mut results = Vec::new();
            for input in inputs {
                let input = input_string(&input)?;
                let outcome = matcher.call(&input, &options, &mut events)?;
                results.push(match outcome {
                    glob::picomatch::CallOutcome::Bool(b) => Value::Bool(b),
                    glob::picomatch::CallOutcome::Object {
                        is_match,
                        output,
                        matched,
                    } => {
                        let mut members: Vec<(JString, Value)> =
                            vec![(js("isMatch"), Value::Bool(is_match))];
                        members.push((js("output"), Value::String(output)));
                        members.push((js("match"), matched.unwrap_or(Value::Undefined)));
                        Value::Object(members)
                    }
                });
            }
            Ok(with_events(
                vec![(js("results"), Value::Array(results))],
                wants_events,
                events,
            ))
        }
        "test" => {
            let inputs = input_list(request)?;
            let glob_value = request.get_or_undefined("glob");
            let (mut regex, _) = glob::picomatch::make_re(&glob_value, &options)?;
            let mut results = Vec::new();
            for input in inputs {
                let input = input_string(&input)?;
                let outcome =
                    glob::picomatch::test_input(&input, &mut regex, &options, &glob_value)?;
                let mut members: Vec<(JString, Value)> =
                    vec![(js("isMatch"), Value::Bool(outcome.is_match))];
                members.push((js("output"), Value::String(outcome.output)));
                members.push((js("match"), outcome.matched.unwrap_or(Value::Undefined)));
                results.push(Value::Object(members));
            }
            Ok(Value::Object(vec![(js("results"), Value::Array(results))]))
        }
        "matchBase" => {
            let input = string_member(request, "input")?;
            let glob_value = request.get_or_undefined("glob");
            let result = glob::picomatch::match_base(&input, &glob_value, &options)?;
            Ok(Value::Object(vec![(js("result"), Value::Bool(result))]))
        }
        "scan" => {
            let input = string_member(request, "input")?;
            let state = glob::scan::scan(&input, &options);
            Ok(state.to_value())
        }
        "parse" => {
            let pattern = request.get_or_undefined("pattern");
            let states = parse_pattern(&pattern, &options)?;
            match states {
                ParseStates::One(state) => Ok(state.public_value()),
                ParseStates::Many(list) => Ok(Value::Object(vec![(
                    js("states"),
                    Value::Array(list.iter().map(public_state).collect()),
                )])),
            }
        }
        "toRegex" => {
            let inputs = input_list(request)?;
            let source = string_member(request, "source")?;
            let mut regex = glob::picomatch::to_regex(&source, &options)?;
            let mut results = Vec::new();
            for input in inputs {
                let input =
                    string_member(&Value::Object(vec![(js("input"), input.clone())]), "input")?;
                let matched = regex
                    .exec(input.as_units())
                    .map(|result| describe_exec(&result, input.as_units(), &regex))
                    .unwrap_or(Value::Null);
                results.push(matched);
            }
            Ok(Value::Object(vec![(js("results"), Value::Array(results))]))
        }
        other => {
            let mut message = js("unknown op: ");
            message.push_js(&json_stringify_value(&Value::String(js(other))));
            Err(glob::errors::JsError {
                name: "RequestError",
                message,
            })
        }
    }
}

/// The states of a `parse` request: one, or the states of an array of
/// patterns, one entry per pattern.
enum ParseStates {
    One(glob::parse::ParseState),
    Many(Vec<ParseStates>),
}

/// `picomatch.parse(pattern, options)`: a state, or the states of an array of
/// patterns, in which a nested array keeps its own nesting.
fn parse_pattern(
    pattern: &Value,
    options: &glob::options::Options,
) -> Result<ParseStates, glob::errors::JsError> {
    let mut fastpaths_false = options.clone();
    fastpaths_false.fastpaths = Some(Value::Bool(false));
    if let Value::Array(patterns) = pattern {
        let mut states = Vec::new();
        for p in patterns {
            states.push(parse_pattern(p, options)?);
        }
        return Ok(ParseStates::Many(states));
    }
    match pattern {
        Value::String(s) => Ok(ParseStates::One(glob::parse::parse(s, &fastpaths_false)?)),
        _ => Err(glob::errors::JsError::type_error("Expected a string")),
    }
}

/// `publicState` of the reference command: the state without its regular
/// expression source, and an array of states as `Object.entries` leaves it.
fn public_state(states: &ParseStates) -> Value {
    match states {
        ParseStates::One(state) => state.public_value(),
        // The states of a nested array are reported as they are: the reference
        // maps `publicState` over the top array, and `Object.entries` copies
        // the nested states without reducing them.
        ParseStates::Many(list) => Value::Object(
            list.iter()
                .enumerate()
                .map(|(i, state)| (js(&i.to_string()), public_state_raw(state)))
                .collect(),
        ),
    }
}

fn public_state_raw(states: &ParseStates) -> Value {
    match states {
        ParseStates::One(state) => state.raw_value(),
        ParseStates::Many(list) => Value::Array(list.iter().map(public_state_raw).collect()),
    }
}

/// `describeMatch` of a `RegExp.prototype.exec` result.
fn describe_exec(
    result: &crate::regex::MatchResult,
    input: &[u16],
    regex: &crate::regex::Regex,
) -> Value {
    let mut captures: Vec<Value> = Vec::with_capacity(result.captures.len());
    for capture in &result.captures {
        captures.push(match capture {
            Some((a, b)) => Value::String(JString::from_units(&input[*a..*b])),
            None => Value::Undefined,
        });
    }
    let mut members: Vec<(JString, Value)> = Vec::new();
    members.push((js("captures"), Value::Array(captures)));
    members.push((js("index"), Value::Number(result.index as f64)));
    if regex.has_named_groups() {
        let mut groups: Vec<(JString, Value)> = Vec::new();
        for (name, number) in &regex.names {
            let value = result
                .captures
                .get(*number)
                .copied()
                .flatten()
                .map(|(a, b)| Value::String(JString::from_units(&input[a..b])))
                .unwrap_or(Value::Undefined);
            groups.push((js(name), value));
        }
        members.push((js("groups"), Value::Object(groups)));
    }
    Value::Object(members)
}

/// `withEvents(response, events)`.
fn with_events(members: Vec<(JString, Value)>, wants_events: bool, events: Vec<Value>) -> Value {
    let mut members = members;
    if wants_events {
        members.push((js("events"), Value::Array(events)));
    }
    Value::Object(members)
}

/// `buildOptions(spec, events)`.
fn build_options(spec: &Value, wants_events: bool) -> glob::errors::Result<glob::options::Options> {
    let options = glob::options::Options::default();
    if spec.is_undefined() && !wants_events {
        return Ok(options);
    }
    if !spec.is_undefined() && !spec.is_object() {
        return Err(glob::errors::JsError {
            name: "RequestError",
            message: js("options must be an object"),
        });
    }

    let mut options = glob::options::Options::default();
    if !spec.is_undefined() {
        for key in PLAIN_OPTIONS {
            if spec.has_own(key) {
                let value = spec.get(key).cloned().unwrap_or(Value::Undefined);
                set_option(&mut options, key, value);
            }
        }
        if spec.has_own("format") {
            let value = spec.get("format").cloned().unwrap_or(Value::Undefined);
            options.format = match &value {
                Value::String(s) if s.eq_str("slashes") => Some(glob::options::Format::Slashes),
                Value::String(s) if s.eq_str("lower") => Some(glob::options::Format::Lower),
                _ => {
                    return Err(glob::errors::JsError {
                        name: "RequestError",
                        message: js("format must be \"slashes\" or \"lower\""),
                    })
                }
            };
        }
        if spec.has_own("expandRange") {
            let value = spec.get("expandRange").cloned().unwrap_or(Value::Undefined);
            options.expand_range = match &value {
                Value::String(s) if s.eq_str("group") => Some(glob::options::ExpandRange::Group),
                Value::String(s) if s.eq_str("alternate") => {
                    Some(glob::options::ExpandRange::Alternate)
                }
                _ => {
                    return Err(glob::errors::JsError {
                        name: "RequestError",
                        message: js("expandRange must be \"group\" or \"alternate\""),
                    })
                }
            };
        }
    }
    Ok(options)
}

fn set_option(options: &mut glob::options::Options, key: &str, value: Value) {
    match key {
        "basename" => options.basename = Some(value),
        "bash" => options.bash = Some(value),
        "capture" => options.capture = Some(value),
        "contains" => options.contains = Some(value),
        "dot" => options.dot = Some(value),
        "fastpaths" => options.fastpaths = Some(value),
        "flags" => options.flags = Some(value),
        "ignore" => options.ignore = Some(value),
        "keepQuotes" => options.keep_quotes = Some(value),
        "literalBrackets" => options.literal_brackets = Some(value),
        "matchBase" => options.match_base = Some(value),
        "maxExtglobRecursion" => options.max_extglob_recursion = Some(value),
        "maxLength" => options.max_length = Some(value),
        "nobrace" => options.nobrace = Some(value),
        "nobracket" => options.nobracket = Some(value),
        "nocase" => options.nocase = Some(value),
        "noext" => options.noext = Some(value),
        "noextglob" => options.noextglob = Some(value),
        "noglobstar" => options.noglobstar = Some(value),
        "nonegate" => options.nonegate = Some(value),
        "noparen" => options.noparen = Some(value),
        "parts" => options.parts = Some(value),
        "posix" => options.posix = Some(value),
        "prepend" => options.prepend = Some(value),
        "regex" => options.regex = Some(value),
        "scanToEnd" => options.scan_to_end = Some(value),
        "strictBrackets" => options.strict_brackets = Some(value),
        "strictSlashes" => options.strict_slashes = Some(value),
        "tokens" => options.tokens = Some(value),
        "unescape" => options.unescape = Some(value),
        "windows" => options.windows = Some(value),
        _ => {}
    }
}

/// `inputList(request)`.
fn input_list(request: &Value) -> glob::errors::Result<Vec<Value>> {
    match request.get("inputs") {
        Some(Value::Array(items)) => Ok(items.clone()),
        _ => Err(glob::errors::JsError {
            name: "RequestError",
            message: js("inputs must be an array"),
        }),
    }
}

/// `stringMember(request, name)`.
fn string_member(request: &Value, name: &str) -> glob::errors::Result<JString> {
    match request.get(name) {
        Some(Value::String(s)) => Ok(s.clone()),
        _ => {
            let mut message = js(name);
            message.push_str(" must be a string");
            Err(glob::errors::JsError {
                name: "RequestError",
                message,
            })
        }
    }
}

/// The input of a matcher call: it must be a string, as `picomatch.test`
/// requires.
fn input_string(value: &Value) -> glob::errors::Result<JString> {
    match value {
        Value::String(s) => Ok(s.clone()),
        _ => Err(glob::errors::JsError::type_error(
            "Expected input to be a string",
        )),
    }
}

/// `JSON.stringify(request.op)`, as the `unknown op` message shows it.
fn stringify_op(op: &Value) -> JString {
    match op {
        Value::Undefined => js("undefined"),
        _ => js::json_stringify(op).unwrap_or_else(|| js("undefined")),
    }
}

/// `JSON.stringify` of a value, used in error messages.
fn json_stringify_value(value: &Value) -> JString {
    js::json_stringify(value).unwrap_or_else(|| js("undefined"))
}

/// The `main` of the command: the usage text and the exit status.
pub fn main() -> i32 {
    let args: Vec<String> = std::env::args().collect();
    if args.len() > 1 {
        eprint!("{USAGE}");
        return 2;
    }
    run()
}
