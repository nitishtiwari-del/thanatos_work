// SPDX-License-Identifier: MIT
// Copyright (c) 2017-present, Jon Schlinkert.

//! The shared harness of the ported JavaScript test suite: it builds the
//! library options from the tables of the generated test files, calls the
//! library the way the JavaScript tests call it, and compares the answers
//! the way `assert` does.
//!
//! Every test target compiles this module and uses its own subset of the
//! harness, so unused helpers are allowed.

#![allow(dead_code)]

use picomatch::glob;
use picomatch::glob::options::{ExpandRange, Format, Options};
use picomatch::glob::picomatch::CallOutcome;
use picomatch::js::{JString, Js, Value};

/// A pattern list: a single pattern or several, as `picomatch.isMatch`
/// takes them.
pub enum Pat {
    S(&'static str),
    M(&'static [&'static str]),
}

/// An option value of a test table: a boolean, a number, a string, an array,
/// or `null`.
pub enum V {
    B(bool),
    N(f64),
    S(&'static str),
    A(&'static [V]),
    Nul,
}

/// One `assert(isMatch(input, pattern, options))` of the JavaScript tests.
pub struct Case {
    pub input: &'static str,
    pub patterns: Pat,
    pub options: &'static [(&'static str, V)],
    pub expected: bool,
}

fn value(v: &V) -> Value {
    match v {
        V::B(b) => Value::Bool(*b),
        V::N(n) => Value::Number(*n),
        V::S(s) => Value::String(s.to_js()),
        V::A(items) => Value::Array(items.iter().map(value).collect()),
        V::Nul => Value::Null,
    }
}

fn show(rows: &'static [(&'static str, V)]) -> String {
    let shown: Vec<String> = rows
        .iter()
        .map(|(name, v)| {
            format!(
                "{}: {}",
                name,
                picomatch::js::json_stringify(&value(v))
                    .map(|s| s.to_rust_string())
                    .unwrap()
            )
        })
        .collect();
    format!("{{{}}}", shown.join(", "))
}

/// The library options of a table row, by JavaScript option name. Option
/// names the library does not know are ignored, as the library ignores them.
pub fn options(rows: &'static [(&'static str, V)]) -> Options {
    let mut options = Options::default();
    for (name, v) in rows {
        match *name {
            "basename" => options.basename = Some(value(v)),
            "bash" => options.bash = Some(value(v)),
            "capture" => options.capture = Some(value(v)),
            "contains" => options.contains = Some(value(v)),
            "dot" => options.dot = Some(value(v)),
            "fastpaths" => options.fastpaths = Some(value(v)),
            "flags" => options.flags = Some(value(v)),
            "ignore" => options.ignore = Some(value(v)),
            "keepQuotes" => options.keep_quotes = Some(value(v)),
            "literalBrackets" => options.literal_brackets = Some(value(v)),
            "matchBase" => options.match_base = Some(value(v)),
            "maxExtglobRecursion" => options.max_extglob_recursion = Some(value(v)),
            "maxLength" => options.max_length = Some(value(v)),
            "nobrace" => options.nobrace = Some(value(v)),
            "nobracket" => options.nobracket = Some(value(v)),
            "nocase" => options.nocase = Some(value(v)),
            "noext" => options.noext = Some(value(v)),
            "noextglob" => options.noextglob = Some(value(v)),
            "noglobstar" => options.noglobstar = Some(value(v)),
            "nonegate" => options.nonegate = Some(value(v)),
            "noparen" => options.noparen = Some(value(v)),
            "parts" => options.parts = Some(value(v)),
            "posix" => options.posix = Some(value(v)),
            "prepend" => options.prepend = Some(value(v)),
            "regex" => options.regex = Some(value(v)),
            "scanToEnd" => options.scan_to_end = Some(value(v)),
            "strictBrackets" => options.strict_brackets = Some(value(v)),
            "strictSlashes" => options.strict_slashes = Some(value(v)),
            "tokens" => options.tokens = Some(value(v)),
            "unescape" => options.unescape = Some(value(v)),
            "windows" => options.windows = Some(value(v)),
            "format" => {
                if let V::S(name) = v {
                    options.format = match *name {
                        "slashes" => Some(Format::Slashes),
                        "lower" => Some(Format::Lower),
                        "stripdot" => Some(Format::StripDotSlash),
                        _ => None,
                    };
                }
            }
            "expandRange" => {
                if let V::S(name) = v {
                    options.expand_range = match *name {
                        "group" => Some(ExpandRange::Group),
                        "alternate" => Some(ExpandRange::Alternate),
                        "fill" => Some(ExpandRange::FillRange),
                        _ => None,
                    };
                }
            }
            _ => {}
        }
    }
    options
}

fn patterns_value(patterns: &Pat) -> Value {
    match patterns {
        Pat::S(p) => Value::String(p.to_js()),
        Pat::M(list) => Value::Array(list.iter().map(|p| Value::String(p.to_js())).collect()),
    }
}

/// `assert(isMatch(input, patterns, options))`: the matcher of the patterns
/// over the input.
pub fn run_case(case: &Case) {
    let options = options(case.options);
    let patterns = patterns_value(&case.patterns);
    let input = case.input.to_js();
    let matched = glob::picomatch::picomatch(&patterns, &options)
        .and_then(|mut matcher| {
            let mut events = Vec::new();
            matcher
                .call(&input, &options, &mut events)
                .map(|outcome| outcome.is_match())
        })
        .unwrap_or(false);
    assert_eq!(
        matched,
        case.expected,
        "isMatch({:?}, {}, {})",
        case.input,
        picomatch::js::json_stringify(&patterns_value(&case.patterns))
            .map(|s| s.to_rust_string())
            .unwrap(),
        show(case.options)
    );
}

/// The `match(fixtures, pattern, options)` helper of `test/support/match.js`:
/// the `output` of every matching input, collected in first-seen order.
#[allow(clippy::too_many_arguments)]
pub fn check_match_outputs(
    inputs: &[&'static str],
    patterns: &Pat,
    rows: &'static [(&'static str, V)],
    expected: &[&'static str],
    sorted: bool,
) {
    let options = options(rows);
    let patterns = patterns_value(patterns);
    let mut seen: Vec<JString> = Vec::new();
    if let Ok(mut matcher) = glob::picomatch::picomatch(&patterns, &options) {
        for input in inputs {
            let input = input.to_js();
            let mut events = Vec::new();
            if let Ok(CallOutcome::Object {
                is_match: true,
                output,
                ..
            }) = matcher.call(&input, &options, &mut events)
            {
                if !seen.iter().any(|s| s.as_units() == output.as_units()) {
                    seen.push(output);
                }
            }
        }
    }
    let mut got: Vec<String> = seen.iter().map(|s| s.to_rust_string()).collect();
    let mut want: Vec<String> = expected.iter().map(|s| (*s).to_string()).collect();
    if sorted {
        // the tests' `equal` helper sorts both sides before comparing
        got.sort();
        want.sort();
    }
    assert_eq!(
        got,
        want,
        "match([..], {}, {})",
        picomatch::js::json_stringify(&patterns)
            .map(|s| s.to_rust_string())
            .unwrap(),
        show(rows)
    );
}

/// `assert.deepStrictEqual(both(pattern), [base, glob])`.
pub fn check_both(input: &str, rows: &'static [(&'static str, V)], base: &str, glob: &str) {
    let options = options(rows);
    let state = glob::scan::scan(&input.to_js(), &options);
    assert_eq!(
        (
            state.base.to_rust_string(),
            state.glob.to_rust_string(),
            show(rows)
        ),
        (base.to_string(), glob.to_string(), show(rows)),
        "both({:?})",
        input
    );
}

/// `assert.strictEqual(base(pattern), expected)`.
pub fn check_base(input: &str, rows: &'static [(&'static str, V)], expected: &str) {
    let options = options(rows);
    let state = glob::scan::scan(&input.to_js(), &options);
    assert_eq!(
        state.base.to_rust_string(),
        expected.to_string(),
        "base({:?}), {}",
        input,
        show(rows)
    );
}

/// `assert.deepStrictEqual(scan(pattern), state)`: the states are compared
/// through the object the library returns.
pub fn check_state(input: &str, rows: &'static [(&'static str, V)], expected_json: &str) {
    let options = options(rows);
    let state = glob::scan::scan(&input.to_js(), &options);
    let want = picomatch::js::json_parse(&expected_json.to_js()).expect("the expected state");
    let got = state.to_value();
    assert!(
        deep_equal(&got, &want),
        "scan({:?}) is {}, expected {}",
        input,
        picomatch::js::json_stringify(&got)
            .map(|s| s.to_rust_string())
            .unwrap(),
        expected_json
    );
}

/// `assert.deepStrictEqual`: objects compare by member regardless of order,
/// arrays element by element, numbers and strings by value.
pub fn deep_equal(a: &Value, b: &Value) -> bool {
    match (a, b) {
        (Value::Undefined, Value::Undefined) => true,
        (Value::Null, Value::Null) => true,
        (Value::Bool(x), Value::Bool(y)) => x == y,
        (Value::Number(x), Value::Number(y)) => x == y,
        (Value::String(x), Value::String(y)) => x.as_units() == y.as_units(),
        (Value::Array(x), Value::Array(y)) => {
            x.len() == y.len() && x.iter().zip(y).all(|(x, y)| deep_equal(x, y))
        }
        (Value::Object(x), Value::Object(y)) => {
            x.len() == y.len()
                && x.iter().all(|(k, v)| {
                    y.iter()
                        .any(|(k2, v2)| k.as_units() == k2.as_units() && deep_equal(v, v2))
                })
        }
        _ => false,
    }
}

/// `assertParts(pattern, parts)` of `test/api.scan.js`: the parts of a scan
/// with `parts: true`, with the assertion's own options on top.
pub fn check_parts(input: &str, rows: &'static [(&'static str, V)], expected: &[&str]) {
    let mut options = options(rows);
    options.parts = Some(Value::Bool(true));
    let state = glob::scan::scan(&input.to_js(), &options);
    let got: Vec<String> = state
        .parts
        .unwrap_or_default()
        .iter()
        .map(|s| s.to_rust_string())
        .collect();
    let want: Vec<String> = expected.iter().map(|s| (*s).to_string()).collect();
    assert_eq!(got, want, "parts({:?})", input);
}

/// `assertTokens(tokens, [[type, value], ...])`: `picomatch.parse` always
/// disables the fast paths.
pub fn check_tokens(pattern: &str, rows: &'static [(&'static str, V)], expected: &[(&str, &str)]) {
    let mut options = options(rows);
    options.fastpaths = Some(Value::Bool(false));
    let state = glob::parse::parse(&pattern.to_js(), &options).expect("parse");
    let got: Vec<(String, String)> = state
        .tokens
        .iter()
        .map(|token| (token.kind.to_string(), token.value.to_rust_string()))
        .collect();
    let want: Vec<(String, String)> = expected
        .iter()
        .map(|(kind, value)| ((*kind).to_string(), (*value).to_string()))
        .collect();
    assert_eq!(got, want, "tokens of parse({:?})", pattern);
}

/// `assert.throws(() => makeRe(pattern, options), /message/)`.
pub fn check_make_re_error(pattern: &str, rows: &'static [(&'static str, V)], message: &str) {
    let options = options(rows);
    let error = glob::picomatch::make_re(&Value::String(pattern.to_js()), &options)
        .err()
        .expect("makeRe should throw");
    assert!(
        error.message.to_rust_string().contains(message),
        "makeRe({:?}) threw {:?}, expected /{}/",
        pattern,
        error.message.to_rust_string(),
        message
    );
}

/// `assert.throws(() => parse(pattern, options), /message/)`.
pub fn check_parse_error(pattern: &str, rows: &'static [(&'static str, V)], message: &str) {
    let options = options(rows);
    let error = glob::parse::parse(&pattern.to_js(), &options).expect_err("parse should throw");
    assert!(
        error.message.to_rust_string().contains(message),
        "parse({:?}) threw {:?}, expected /{}/",
        pattern,
        error.message.to_rust_string(),
        message
    );
}

/// `assert.throws(() => scan(input, options), /message/)`: the length of the
/// input is what the library validates.
pub fn check_scan_error(input: &str, rows: &'static [(&'static str, V)], message: &str) {
    let options = options(rows);
    let error = glob::picomatch::make_re(&Value::String(input.to_js()), &options)
        .err()
        .expect("scan should throw");
    assert!(
        error.message.to_rust_string().contains(message),
        "scan({:?}) threw {:?}, expected /{}/",
        input,
        error.message.to_rust_string(),
        message
    );
}

/// `assert.throws(() => isMatch(input, patterns, options), /message/)`.
pub fn check_is_match_error(
    input: &str,
    patterns: Pat,
    rows: &'static [(&'static str, V)],
    message: &str,
) {
    let options = options(rows);
    let error = glob::picomatch::picomatch(&patterns_value(&patterns), &options).err();
    if error.is_none() {
        panic!("isMatch should throw: {}", input);
    }
    let error = error.unwrap();
    assert!(
        error.message.to_rust_string().contains(message),
        "isMatch({:?}) threw {:?}, expected /{}/",
        input,
        error.message.to_rust_string(),
        message
    );
}
