// SPDX-License-Identifier: MIT
// Copyright (c) 2017-present, Jon Schlinkert.

//! The picomatch command: it reads one JSON request per line on standard input
//! and writes one JSON response per line on standard output.

use std::cell::RefCell;
use std::io::{Read, Write};
use std::process::ExitCode;
use std::rc::Rc;

use picomatch::error::{Error, Result};
use picomatch::js::json;
use picomatch::js::string::{js, JsString};
use picomatch::js::value::{Object, Value};
use picomatch::matcher::{self, Match, MatchResult, Patterns};
use picomatch::options::{self, Callback, CallbackInfo, Invalid, Options};
use picomatch::regex::Captures;
use picomatch::{parse, scan};

const USAGE: &str = concat!(
    "usage: picomatch < requests.jsonl\n",
    "\n",
    "Reads one JSON request per line on standard input and writes one JSON response per line.\n",
    "Requests: {\"op\":\"isMatch\",\"patterns\":P,\"inputs\":[...]}, {\"op\":\"match\",\"patterns\":P,\"inputs\":[...]},\n",
    "          {\"op\":\"test\",\"glob\":G,\"inputs\":[...]}, {\"op\":\"matchBase\",\"glob\":G,\"input\":S},\n",
    "          {\"op\":\"scan\",\"input\":S}, {\"op\":\"parse\",\"pattern\":P}, {\"op\":\"toRegex\",\"source\":S,\"inputs\":[...]}\n",
    "with optional \"options\" and \"events\".\n"
);

/// The stack the requests are served on: patterns may nest deeply, and so may
/// the backtracking of the regular expressions they compile to.
const STACK_SIZE: usize = 512 * 1024 * 1024;

fn main() -> ExitCode {
    if std::env::args_os().count() > 1 {
        eprint!("{USAGE}");
        return ExitCode::from(2);
    }

    let mut input = Vec::new();
    if let Err(error) = std::io::stdin().read_to_end(&mut input) {
        eprintln!("picomatch: {error}");
        return ExitCode::from(2);
    }

    let worker = std::thread::Builder::new()
        .stack_size(STACK_SIZE)
        .spawn(move || serve(&input));
    let (output, failed) = match worker.map(|worker| worker.join()) {
        Ok(Ok(answer)) => answer,
        _ => {
            eprintln!("picomatch: a request could not be served");
            return ExitCode::from(2);
        }
    };

    let mut stdout = std::io::stdout();
    if stdout.write_all(&output).is_err() || stdout.flush().is_err() {
        return ExitCode::from(2);
    }
    if failed {
        ExitCode::from(1)
    } else {
        ExitCode::SUCCESS
    }
}

/// Answers every request of the input, and tells whether any of them failed.
fn serve(input: &[u8]) -> (Vec<u8>, bool) {
    let input = JsString::from(String::from_utf8_lossy(input).as_ref());
    let mut output = JsString::new();
    let mut failed = false;
    for line in input.split(0x0a) {
        if line.is_empty() {
            continue;
        }
        let response = json::parse(&line)
            .map_err(|error| Error {
                name: "SyntaxError",
                message: error.message,
            })
            .and_then(|request| handle(&request));
        let response = match response {
            Ok(response) => response,
            Err(error) => {
                failed = true;
                let mut member = Object::new();
                member.set("name", Value::string(error.name));
                member.set("message", Value::Str(error.message));
                let mut carrier = Object::new();
                carrier.set("error", Value::Obj(member));
                Value::Obj(carrier)
            }
        };
        if let Some(line) = response.stringify() {
            output.push_js(&line);
        }
        output.push_str("\n");
    }
    (output.to_utf8().into_bytes(), failed)
}

fn request_error(message: String) -> Error {
    Error {
        name: "RequestError",
        message: JsString::from(message),
    }
}

/// The options handed to the library as they are, with the library's own
/// truthiness and comparisons.
fn build_options(spec: Option<&Value>, events: Option<&Events>) -> Result<Options> {
    let mut options = match spec {
        Some(spec) => options::from_value(spec).map_err(|invalid| {
            request_error(
                match invalid {
                    Invalid::NotAnObject => "options must be an object",
                    Invalid::Format => "format must be \"slashes\" or \"lower\"",
                    Invalid::ExpandRange => "expandRange must be \"group\" or \"alternate\"",
                }
                .to_string(),
            )
        })?,
        None => Options::default(),
    };

    if let Some(events) = events {
        options.on_result = Some(events.logger("result"));
        options.on_ignore = Some(events.logger("ignore"));
        options.on_match = Some(events.logger("match"));
    }

    Ok(options)
}

/// The operation a request asks for, when it names one.
fn op_name(op: Option<&Value>) -> Option<String> {
    op?.as_string().map(JsString::to_utf8)
}

/// The list the `events` member of a request asks for: `onResult`, `onIgnore`
/// and `onMatch` each append one entry to it.
#[derive(Clone, Default)]
struct Events {
    entries: Rc<RefCell<Vec<Value>>>,
}

impl Events {
    fn logger(&self, kind: &'static str) -> Callback {
        let entries = Rc::clone(&self.entries);
        Rc::new(move |info: &CallbackInfo| {
            entries.borrow_mut().push(Value::Arr(vec![
                Value::string(kind),
                Value::Str(info.input.clone()),
                Value::Bool(info.is_match),
                Value::Str(info.output.clone()),
            ]));
        })
    }

    fn into_value(self) -> Value {
        Value::Arr(self.entries.borrow().clone())
    }
}

/// The match of a regular expression as `{"captures":[...],"index":N}`, plus
/// `groups` when the pattern has named groups. A capture that took no part is
/// null.
fn describe_captures(
    input: &JsString,
    captures: &Captures,
    group_names: &[(JsString, usize)],
) -> Value {
    let span = |index: usize| match captures.get(index).copied().flatten() {
        Some((start, end)) => Value::Str(input.slice(start, end)),
        None => Value::Undefined,
    };
    let mut out = Object::new();
    out.set(
        "captures",
        Value::Arr((0..captures.len()).map(span).collect()),
    );
    out.set(
        "index",
        Value::number(captures[0].map_or(0, |(start, _)| start)),
    );
    if !group_names.is_empty() {
        let mut groups = Object::new();
        for (name, index) in group_names {
            groups.set_js(name.clone(), span(*index));
        }
        out.set("groups", Value::Obj(groups));
    }
    Value::Obj(out)
}

fn describe_match(input: &JsString, matched: &Match, group_names: &[(JsString, usize)]) -> Value {
    match matched {
        Match::Undefined => Value::Undefined,
        Match::True => Value::Bool(true),
        Match::Bool(value) => Value::Bool(*value),
        Match::Exec(None) => Value::Null,
        Match::Exec(Some(captures)) => describe_captures(input, captures, group_names),
    }
}

/// One result of a matcher called with `returnObject`: the three members of the
/// result object that do not expose the compiled regular expression.
fn describe(result: &MatchResult) -> Value {
    match result {
        MatchResult::Boolean(value) => Value::Bool(*value),
        MatchResult::Result(outcome) => {
            let mut out = Object::new();
            out.set("isMatch", Value::Bool(outcome.is_match));
            out.set("output", Value::Str(outcome.output.clone()));
            out.set(
                "match",
                describe_match(&outcome.output, &outcome.matched, &outcome.group_names),
            );
            Value::Obj(out)
        }
    }
}

fn input_list(request: &Object) -> Result<&Vec<Value>> {
    match request.get("inputs") {
        Some(Value::Arr(inputs)) => Ok(inputs),
        _ => Err(request_error("inputs must be an array".to_string())),
    }
}

fn string_member(request: &Object, name: &str) -> Result<JsString> {
    match request.get(name) {
        Some(Value::Str(value)) => Ok(value.clone()),
        _ => Err(request_error(format!("{name} must be a string"))),
    }
}

/// A matcher only takes strings.
fn as_input(value: &Value) -> Result<&JsString> {
    match value {
        Value::Str(value) => Ok(value),
        _ => Err(Error::type_error("Expected input to be a string")),
    }
}

/// The glob of a request, which `makeRe` needs as a non-empty string.
fn glob_member(request: &Object) -> Result<JsString> {
    match request.get("glob") {
        Some(Value::Str(glob)) if !glob.is_empty() => Ok(glob.clone()),
        _ => Err(Error::type_error("Expected a non-empty string")),
    }
}

fn with_events(response: Value, events: Option<Events>) -> Value {
    match (response, events) {
        (Value::Obj(mut response), Some(events)) => {
            response.set("events", events.into_value());
            Value::Obj(response)
        }
        (response, _) => response,
    }
}

fn results(results: Vec<Value>) -> Value {
    let mut response = Object::new();
    response.set("results", Value::Arr(results));
    Value::Obj(response)
}

fn handle(request: &Value) -> Result<Value> {
    let request = match request {
        Value::Obj(request) => request,
        _ => return Err(request_error("a request must be a JSON object".to_string())),
    };
    let events = match request.get("events") {
        Some(value) if value.truthy() => Some(Events::default()),
        _ => None,
    };
    let options = build_options(request.get("options"), events.as_ref())?;
    let op = request.get("op");

    match op_name(op).as_deref() {
        Some("isMatch") => {
            let inputs = input_list(request)?;
            let patterns = patterns_of(request)?;
            let mut matcher = matcher::matcher(&patterns, &options)?;
            let mut answers = Vec::with_capacity(inputs.len());
            for input in inputs {
                answers.push(Value::Bool(matcher.is_match(as_input(input)?)?));
            }
            Ok(with_events(results(answers), events))
        }
        Some("match") => {
            let inputs = input_list(request)?;
            let patterns = patterns_of(request)?;
            let mut matcher = matcher::matcher(&patterns, &options)?;
            let mut answers = Vec::with_capacity(inputs.len());
            for input in inputs {
                let result = matcher.match_result(as_input(input)?)?;
                answers.push(describe(&result));
            }
            Ok(with_events(results(answers), events))
        }
        Some("test") => {
            let inputs = input_list(request)?;
            let glob = glob_member(request)?;
            let mut regex = matcher::make_re(&glob, &options)?;
            let posix = options.windows.truthy();
            let mut answers = Vec::with_capacity(inputs.len());
            for input in inputs {
                let input = as_input(input)?;
                let outcome = matcher::test(input, &mut regex, &options, Some(&glob), posix)?;
                let mut result = Object::new();
                result.set("isMatch", Value::Bool(outcome.is_match));
                result.set("output", Value::Str(outcome.output.clone()));
                result.set(
                    "match",
                    describe_match(&outcome.output, &outcome.matched, &outcome.group_names),
                );
                answers.push(Value::Obj(result));
            }
            Ok(results(answers))
        }
        Some("matchBase") => {
            let input = string_member(request, "input")?;
            let glob = glob_member(request)?;
            let result = matcher::match_base(&input, &glob, &options)?;
            let mut response = Object::new();
            response.set("result", Value::Bool(result));
            Ok(Value::Obj(response))
        }
        Some("scan") => {
            let input = string_member(request, "input")?;
            Ok(scan::scan(&input, &options))
        }
        Some("parse") => match request.get("pattern") {
            Some(Value::Arr(patterns)) => {
                let mut states = Vec::with_capacity(patterns.len());
                for pattern in patterns {
                    states.push(parse_one(pattern, &options)?);
                }
                let mut response = Object::new();
                response.set("states", Value::Arr(states));
                Ok(Value::Obj(response))
            }
            pattern => parse_one(pattern.unwrap_or(&Value::Undefined), &options),
        },
        Some("toRegex") => {
            let inputs = input_list(request)?;
            let source = string_member(request, "source")?;
            let mut regex = matcher::to_regex(&source, &options);
            let names = regex.regex().group_names().to_vec();
            let mut answers = Vec::with_capacity(inputs.len());
            for input in inputs {
                let input = match input {
                    Value::Str(input) => input,
                    _ => return Err(request_error("input must be a string".to_string())),
                };
                answers.push(match regex.exec(input) {
                    Some(captures) => describe_captures(input, &captures, &names),
                    None => Value::Null,
                });
            }
            Ok(results(answers))
        }
        _ => {
            let text = match op.unwrap_or(&Value::Undefined).stringify() {
                Some(text) => text,
                None => js("undefined"),
            };
            Err(request_error(format!("unknown op: {text}")))
        }
    }
}

fn patterns_of(request: &Object) -> Result<Patterns> {
    matcher::patterns_from(request.get("patterns").unwrap_or(&Value::Undefined))
}

fn parse_one(pattern: &Value, options: &Options) -> Result<Value> {
    match pattern {
        Value::Str(pattern) => {
            let state = parse::parse(pattern, &options.without_fastpaths())?;
            Ok(state.to_value())
        }
        _ => Err(Error::type_error("Expected a string")),
    }
}
