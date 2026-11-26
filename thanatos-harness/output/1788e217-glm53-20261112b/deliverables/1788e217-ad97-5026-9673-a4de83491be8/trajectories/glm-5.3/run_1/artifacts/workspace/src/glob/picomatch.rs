// SPDX-License-Identifier: MIT
// Copyright (c) 2017-present, Jon Schlinkert.

//! `lib/picomatch.js`: the matcher functions, the compiled regular
//! expressions and the operations the command runs on them.

use super::errors::{JsError, Result};
use super::options::{Format, Options};
use super::parse::{self, ParseState};
use super::utils;
use crate::js::{JString, Js, Value};
use crate::regex::Regex;

fn js(s: &str) -> JString {
    s.to_js()
}

/// A compiled pattern: a single regular expression, or the children of an
/// array of patterns.
pub enum MatcherKind {
    Single(Regex),
    Array(Vec<Matcher>),
}

/// A matcher built by `picomatch(glob, options)`.
pub struct Matcher {
    /// The pattern value, for the literal comparison of `picomatch.test`.
    pub glob: Value,
    pub kind: MatcherKind,
    pub ignore: Option<Box<Matcher>>,
}

impl Matcher {
    /// `matcher(input, returnObject)`: the answer of one call, with the
    /// `onResult`, `onIgnore` and `onMatch` events appended to `events`.
    pub fn call(
        &mut self,
        input: &JString,
        options: &Options,
        events: &mut Vec<Value>,
    ) -> Result<CallOutcome> {
        let glob = self.glob.clone();
        let (regex, ignore) = match &mut self.kind {
            MatcherKind::Single(regex) => (regex, self.ignore.as_deref_mut()),
            MatcherKind::Array(children) => {
                // The array matcher answers a boolean whichever way it is
                // called: its children never see `returnObject`, but they do
                // fire their own result, ignore and match events.
                let mut matched = false;
                for child in children.iter_mut() {
                    if child.call(input, options, events)?.is_match() {
                        matched = true;
                        break;
                    }
                }
                return Ok(CallOutcome::Bool(matched));
            }
        };

        let test = test_input(input, regex, options, &glob)?;
        let output = test.output.clone();
        let is_match = test.is_match;
        let mut result = CallOutcome::Object {
            is_match,
            output: output.clone(),
            matched: test.matched,
        };

        if options.events {
            events.push(Value::Array(vec![
                Value::String(js("result")),
                Value::String(input.clone()),
                Value::Bool(is_match),
                Value::String(output.clone()),
            ]));
        }

        if !is_match {
            return Ok(result);
        }

        if let Some(ignore) = ignore {
            let mut ignored_events = Vec::new();
            if ignore.call(input, options, &mut ignored_events)?.is_match() {
                if options.events {
                    events.push(Value::Array(vec![
                        Value::String(js("ignore")),
                        Value::String(input.clone()),
                        Value::Bool(true),
                        Value::String(output.clone()),
                    ]));
                }
                if let CallOutcome::Object { is_match, .. } = &mut result {
                    *is_match = false;
                }
                return Ok(result);
            }
        }

        if options.events {
            events.push(Value::Array(vec![
                Value::String(js("match")),
                Value::String(input.clone()),
                Value::Bool(true),
                Value::String(output.clone()),
            ]));
        }
        Ok(result)
    }
}

/// One call of a matcher on an input, as the command reports it.
pub enum CallOutcome {
    Bool(bool),
    Object {
        is_match: bool,
        output: JString,
        /// The `match` member: absent for an empty input, a boolean for a
        /// literal match or `matchBase`, the captures for a regular expression.
        matched: Option<Value>,
    },
}

impl CallOutcome {
    /// The `isMatch` of the answer.
    pub fn is_match(&self) -> bool {
        match self {
            CallOutcome::Bool(b) => *b,
            CallOutcome::Object { is_match, .. } => *is_match,
        }
    }
}

/// The result of `picomatch.test(input, regex, options, { glob, posix })`.
pub struct TestOutcome {
    pub is_match: bool,
    /// The `match` member as the command reports it.
    pub matched: Option<Value>,
    pub output: JString,
}

/// `picomatch.test`.
pub fn test_input(
    input: &JString,
    regex: &mut Regex,
    options: &Options,
    glob: &Value,
) -> Result<TestOutcome> {
    if input.is_empty() {
        return Ok(TestOutcome {
            is_match: false,
            matched: None,
            output: js(""),
        });
    }

    // `const format = opts.format || (posix ? utils.toPosixSlashes : null)`
    // where the CLI's `slashes` format is not the same function as
    // `utils.toPosixSlashes`: the named one replaces every backslash and
    // strips a leading `./`, the fallback leaves backslashes before the
    // special characters alone.
    let named_format = options.format;
    let posix_slashes = named_format.is_none() && options.windows();

    let mut matched = glob.strict_equals(&Value::String(input.clone()));
    let mut output = if matched && (named_format.is_some() || posix_slashes) {
        apply_format(named_format, posix_slashes, input)
    } else {
        input.clone()
    };

    if !matched {
        output = if named_format.is_some() || posix_slashes {
            apply_format(named_format, posix_slashes, input)
        } else {
            input.clone()
        };
        matched = glob.strict_equals(&Value::String(output.clone()));
    }

    let matched_value = if !matched || options.capture_truthy() {
        if options.match_base_or_basename_is_true() {
            let windows = options.windows();
            let base_matched = match_base_regex(input, regex, windows);
            matched = base_matched;
            Some(Value::Bool(base_matched))
        } else {
            let result = regex.exec(output.as_units());
            matched = result.is_some();
            Some(match result {
                Some(result) => describe_exec(&result, output.as_units(), regex),
                None => Value::Null,
            })
        }
    } else {
        Some(Value::Bool(matched))
    };

    Ok(TestOutcome {
        is_match: matched,
        matched: matched_value,
        output,
    })
}

/// `describeMatch` of a `RegExp.prototype.exec` result: the captures, the
/// index and the named groups, in the order the reference reports them.
fn describe_exec(result: &crate::regex::MatchResult, input: &[u16], regex: &Regex) -> Value {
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

/// The `format` option as the reference's front end chooses it: the named
/// format replaces every backslash and strips a leading `./`; the `windows`
/// fallback is `utils.toPosixSlashes`, which leaves backslashes before the
/// special characters alone.
fn apply_format(format: Option<Format>, posix_slashes: bool, input: &JString) -> JString {
    match format {
        Some(Format::Slashes) => utils::strip_leading_dot_slash(&utils::replace_backslashes(input)),
        Some(Format::Lower) => input.to_lower_case(),
        Some(Format::StripDotSlash) => utils::strip_leading_dot_slash(input),
        None if posix_slashes => utils::to_posix_slashes(input),
        None => input.clone(),
    }
}

/// `picomatch.matchBase(input, glob, options, posix)` on a compiled regex:
/// a basename without a segment is `undefined`, and `RegExp.test` reads it as
/// the string "undefined".
fn match_base_regex(input: &JString, regex: &mut Regex, windows: bool) -> bool {
    let base = utils::basename(input, windows).unwrap_or_else(|| js("undefined"));
    regex.is_match(base.as_units())
}

/// `picomatch.matchBase(input, glob, options)`.
pub fn match_base(input: &JString, glob: &Value, options: &Options) -> Result<bool> {
    let windows = options.windows();
    let (mut regex, _) = make_re(glob, options)?;
    let base = utils::basename(input, windows).unwrap_or_else(|| js("undefined"));
    Ok(regex.is_match(base.as_units()))
}

/// `picomatch.makeRe(input, options, returnOutput, returnState)`.
pub fn make_re(input: &Value, options: &Options) -> Result<(Regex, Option<ParseState>)> {
    let Some(pattern) = input.as_string() else {
        return Err(JsError::type_error("Expected a non-empty string"));
    };
    if pattern.is_empty() {
        return Err(JsError::type_error("Expected a non-empty string"));
    }

    let mut fast_output: Option<JString> = None;
    if options.fastpaths_not_false() && matches!(pattern.unit(0), Some(0x2E) | Some(0x2A)) {
        fast_output = parse::fastpaths(pattern, options)?;
    }
    let state = match fast_output {
        Some(out) if !out.is_empty() => fast_state(out),
        _ => parse::parse(pattern, options)?,
    };
    compile_re(&state, options, true)
}

/// `{ negated: false, fastpaths: true, output }`: the state `makeRe` seeds
/// from the fast paths.
fn fast_state(output: JString) -> ParseState {
    ParseState {
        input: js(""),
        index: -1,
        start: 0,
        dot: false,
        consumed: js(""),
        output,
        prefix: js(""),
        backtrack: false,
        negated: false,
        negated_extglob: None,
        brackets: 0,
        braces: 0,
        parens: 0,
        quotes: 0,
        globstar: false,
        tokens: Vec::new(),
        live: 0,
    }
}

/// `picomatch.compileRe(state, options, returnOutput, returnState)`.
pub fn compile_re(
    state: &ParseState,
    options: &Options,
    return_state: bool,
) -> Result<(Regex, Option<ParseState>)> {
    let source = re_source(state, options);
    let regex = to_regex(&source, options)?;
    let state = if return_state {
        Some(state.clone())
    } else {
        None
    };
    Ok((regex, state))
}

/// The source `picomatch.compileRe` builds from a parse state.
pub fn re_source(state: &ParseState, options: &Options) -> JString {
    let prepend = if options.contains_truthy() { "" } else { "^" };
    let append = if options.contains_truthy() { "" } else { "$" };
    let mut source = js(prepend);
    source.push_str("(?:");
    source.push_js(&state.output);
    source.push_str(")");
    source.push_str(append);
    if state.negated {
        let mut negated = js("^(?!");
        negated.push_js(&source);
        negated.push_str(").*$");
        source = negated;
    }
    source
}

/// `picomatch.toRegex(source, options)`.
pub fn to_regex(source: &JString, options: &Options) -> Result<Regex> {
    let flags = options.regex_flags();
    match Regex::new(source.as_units(), &flags) {
        Ok(regex) => Ok(regex),
        // The reference swallows the error and answers with `/$^/`.
        Err(_) => Regex::new(&[0x24, 0x5E], "")
            .map_err(|_| JsError::syntax_error(js("Invalid regular expression"))),
    }
}

/// `picomatch(glob, options, returnState)`.
pub fn picomatch(glob: &Value, options: &Options) -> Result<Matcher> {
    if let Value::Array(globs) = glob {
        let mut children = Vec::with_capacity(globs.len());
        for g in globs {
            children.push(picomatch(g, options)?);
        }
        return Ok(Matcher {
            glob: glob.clone(),
            kind: MatcherKind::Array(children),
            ignore: None,
        });
    }

    let is_state = glob.is_object()
        && glob.get("tokens").map(|t| t.is_truthy()).unwrap_or(false)
        && glob.get("input").map(|i| i.is_truthy()).unwrap_or(false);

    if glob.strict_equals(&Value::String(js(""))) || !(matches!(glob, Value::String(_)) || is_state)
    {
        return Err(JsError::type_error(
            "Expected pattern to be a non-empty string",
        ));
    }

    let (regex, _) = if is_state {
        let state = state_from_value(glob);
        compile_re(&state, options, false)?
    } else {
        make_re(glob, options)?
    };

    let ignore = if options.ignore_truthy() {
        let mut ignore_opts = options.clone();
        ignore_opts.ignore = Some(Value::Null);
        ignore_opts.events = false;
        let ignored = options.get("ignore");
        Some(Box::new(picomatch(&ignored, &ignore_opts)?))
    } else {
        None
    };

    Ok(Matcher {
        glob: glob.clone(),
        kind: MatcherKind::Single(regex),
        ignore,
    })
}

/// The state a state-shaped pattern carries, as `picomatch.compileRe` reads
/// it: the output as a string and the negation.
fn state_from_value(value: &Value) -> ParseState {
    let negated = matches!(value.get("negated"), Some(Value::Bool(true)));
    let output = value.get("output").cloned().unwrap_or(Value::Undefined);
    ParseState {
        output: output.to_js_string(),
        negated,
        live: 0,
        tokens: Vec::new(),
        ..fast_state(js(""))
    }
}
