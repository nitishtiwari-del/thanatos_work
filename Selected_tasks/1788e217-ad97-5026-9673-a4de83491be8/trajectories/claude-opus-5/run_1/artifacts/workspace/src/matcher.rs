// SPDX-License-Identifier: MIT
// Copyright (c) 2017-present, Jon Schlinkert.

//! Matchers: turning globs into regular expressions and testing strings against
//! them.

use crate::error::{Error, Result};
use crate::js::string::{js, JsString};
use crate::js::value::Value;
use crate::options::{CallbackInfo, Options};
use crate::parse::{self, State};
use crate::regex::{Captures, RegExpObject, Regex};
use crate::utils;

/// One or more glob patterns, as the library takes them.
#[derive(Clone, Debug, PartialEq)]
pub enum Patterns {
    One(JsString),
    Many(Vec<Patterns>),
}

/// The patterns a value stands for: a string, or an array of them.
pub fn patterns_from(value: &Value) -> Result<Patterns> {
    match value {
        Value::Str(pattern) => Ok(Patterns::One(pattern.clone())),
        Value::Arr(items) => items
            .iter()
            .map(patterns_from)
            .collect::<Result<Vec<Patterns>>>()
            .map(Patterns::Many),
        _ => Err(Error::type_error(
            "Expected pattern to be a non-empty string",
        )),
    }
}

/// What the matcher found: the `match` member of a result, which is the match of
/// the regular expression, or `true` when the input is the pattern itself.
#[derive(Debug)]
pub enum Match {
    Undefined,
    True,
    Bool(bool),
    Exec(Option<Captures>),
}

impl Match {
    /// `Boolean(match)`
    pub fn is_match(&self) -> bool {
        match self {
            Match::Undefined => false,
            Match::True => true,
            Match::Bool(value) => *value,
            Match::Exec(captures) => captures.is_some(),
        }
    }
}

/// What testing one input against one glob answers. `is_match` is the answer of
/// the matcher, which an ignore pattern can turn down after the fact, while
/// `matched` stays what the regular expression found.
pub struct Outcome {
    pub is_match: bool,
    pub matched: Match,
    pub output: JsString,
    /// The names of the capture groups of the pattern, for a match that ran it.
    pub group_names: Vec<(JsString, usize)>,
}

/// A matcher over one glob, or over a list of them.
pub enum Matcher {
    One(Box<GlobMatcher>),
    Many(Vec<Matcher>),
}

/// A matcher over one glob.
pub struct GlobMatcher {
    glob: JsString,
    options: Options,
    posix: bool,
    regex: RegExpObject,
    state: Option<State>,
    ignore: Option<Box<Matcher>>,
}

/// Creates a matcher from one or more glob patterns. The matcher takes a string
/// to match and answers whether it is a match.
pub fn matcher(glob: &Patterns, options: &Options) -> Result<Matcher> {
    match glob {
        Patterns::Many(globs) => {
            let mut matchers = Vec::with_capacity(globs.len());
            for glob in globs {
                matchers.push(matcher(glob, options)?);
            }
            Ok(Matcher::Many(matchers))
        }
        Patterns::One(glob) => {
            if glob.is_empty() {
                return Err(Error::type_error(
                    "Expected pattern to be a non-empty string",
                ));
            }

            let posix = options.windows.truthy();
            let (regex, state) = make_re_with_state(glob, options)?;

            let ignore = if options.ignore.truthy() {
                let patterns = patterns_from(&options.ignore)?;
                Some(Box::new(matcher(&patterns, &options.for_ignore())?))
            } else {
                None
            };

            Ok(Matcher::One(Box::new(GlobMatcher {
                glob: glob.clone(),
                options: options.clone(),
                posix,
                regex,
                state,
                ignore,
            })))
        }
    }
}

/// What a matcher called with `returnObject` answers: a matcher over a list of
/// globs answers a boolean even then.
pub enum MatchResult {
    Boolean(bool),
    Result(Outcome),
}

impl Matcher {
    /// The parse state of a matcher over a single glob.
    pub fn state(&self) -> Option<&State> {
        match self {
            Matcher::One(matcher) => matcher.state.as_ref(),
            Matcher::Many(_) => None,
        }
    }

    /// `matcher(input)`
    pub fn is_match(&mut self, input: &JsString) -> Result<bool> {
        match self {
            Matcher::Many(matchers) => {
                for matcher in matchers {
                    if matcher.is_match(input)? {
                        return Ok(true);
                    }
                }
                Ok(false)
            }
            Matcher::One(matcher) => matcher.run(input).map(|result| result.is_match),
        }
    }

    /// `matcher(input, true)`
    pub fn match_result(&mut self, input: &JsString) -> Result<MatchResult> {
        match self {
            Matcher::Many(_) => self.is_match(input).map(MatchResult::Boolean),
            Matcher::One(matcher) => matcher.run(input).map(MatchResult::Result),
        }
    }
}

impl GlobMatcher {
    fn run(&mut self, input: &JsString) -> Result<Outcome> {
        let mut result = test(
            input,
            &mut self.regex,
            &self.options,
            Some(&self.glob),
            self.posix,
        )?;

        let report = |callback: &Option<crate::options::Callback>, result: &Outcome| {
            if let Some(callback) = callback {
                callback(&CallbackInfo {
                    input,
                    is_match: result.is_match,
                    output: &result.output,
                });
            }
        };

        report(&self.options.on_result, &result);

        if !result.is_match {
            return Ok(result);
        }

        if let Some(ignore) = &mut self.ignore {
            if ignore.is_match(input)? {
                report(&self.options.on_ignore, &result);
                result.is_match = false;
                return Ok(result);
            }
        }

        report(&self.options.on_match, &result);
        Ok(result)
    }
}

/// Test `input` with the given `regex`. This is used by the matcher to test the
/// input string.
pub fn test(
    input: &JsString,
    regex: &mut RegExpObject,
    options: &Options,
    glob: Option<&JsString>,
    posix: bool,
) -> Result<Outcome> {
    if input.is_empty() {
        return Ok(Outcome {
            is_match: false,
            matched: Match::Undefined,
            output: JsString::new(),
            group_names: Vec::new(),
        });
    }

    let format = |value: &JsString| match options.format {
        Some(format) => Some(format.apply(value)),
        None if posix => Some(utils::to_posix_slashes(value)),
        None => None,
    };

    let mut literal = glob == Some(input);
    let mut output = if literal {
        format(input).unwrap_or_else(|| input.clone())
    } else {
        input.clone()
    };

    if !literal {
        output = format(input).unwrap_or_else(|| input.clone());
        literal = glob == Some(&output);
    }

    let mut matched = Match::True;
    if !literal || options.capture.is_true() {
        matched = if options.match_base.is_true() || options.basename.is_true() {
            Match::Bool(match_base_regex(input, regex, posix))
        } else {
            Match::Exec(regex.exec(&output))
        };
    }

    Ok(Outcome {
        is_match: matched.is_match(),
        matched,
        output,
        group_names: regex.regex().group_names().to_vec(),
    })
}

/// Match the basename of a filepath.
pub fn match_base(input: &JsString, glob: &JsString, options: &Options) -> Result<bool> {
    let posix = options.windows.truthy();
    let mut regex = make_re(glob, options)?;
    Ok(match_base_regex(input, &mut regex, posix))
}

fn match_base_regex(input: &JsString, regex: &mut RegExpObject, posix: bool) -> bool {
    // The basename of the empty path is `undefined`, which the runtime turns
    // into a string before the pattern sees it.
    let basename = utils::basename(input, posix).unwrap_or_else(|| js("undefined"));
    regex.test(&basename)
}

/// Returns true if **any** of the given glob `patterns` match the specified
/// string.
pub fn is_match(input: &JsString, patterns: &Patterns, options: &Options) -> Result<bool> {
    matcher(patterns, options)?.is_match(input)
}

/// Parse a glob pattern to create the source string for a regular expression.
pub fn parse_glob(pattern: &JsString, options: &Options) -> Result<State> {
    parse::parse(pattern, &options.without_fastpaths())
}

/// Compile a regular expression from the state the parser returned.
pub fn compile_re(state: &State, options: &Options) -> RegExpObject {
    compile_source(&state.output, state.negated, options)
}

fn compile_source(output: &JsString, negated: bool, options: &Options) -> RegExpObject {
    to_regex(&regex_source(output, negated, options), options)
}

/// The source of the regular expression the output of the parser compiles to.
fn regex_source(output: &JsString, negated: bool, options: &Options) -> JsString {
    let prepend = if options.contains.truthy() { "" } else { "^" };
    let append = if options.contains.truthy() { "" } else { "$" };

    let mut source = js(prepend);
    source += "(?:";
    source += output;
    source += ")";
    source += append;
    if negated {
        let mut negated = js("^(?!");
        negated += &source;
        negated += ").*$";
        source = negated;
    }
    source
}

/// The source of the regular expression a glob compiles to.
pub fn make_re_source(input: &JsString, options: &Options) -> Result<JsString> {
    let (output, negated) = compiled_output(input, options)?;
    Ok(regex_source(&output, negated, options))
}

/// Create a regular expression from a glob pattern.
pub fn make_re(input: &JsString, options: &Options) -> Result<RegExpObject> {
    make_re_with_state(input, options).map(|(regex, _)| regex)
}

fn make_re_with_state(
    input: &JsString,
    options: &Options,
) -> Result<(RegExpObject, Option<State>)> {
    let (state, fastpath) = parsed(input, options)?;
    match (state, fastpath) {
        (Some(state), _) => {
            let regex = compile_re(&state, options);
            Ok((regex, Some(state)))
        }
        (None, output) => Ok((compile_source(&output, false, options), None)),
    }
}

/// The output of a glob and whether it is negated, from the fast path when one
/// of them applies and from the parser otherwise.
fn compiled_output(input: &JsString, options: &Options) -> Result<(JsString, bool)> {
    let (state, fastpath) = parsed(input, options)?;
    Ok(match state {
        Some(state) => (state.output, state.negated),
        None => (fastpath, false),
    })
}

fn parsed(input: &JsString, options: &Options) -> Result<(Option<State>, JsString)> {
    if input.is_empty() {
        return Err(Error::type_error("Expected a non-empty string"));
    }

    let mut output = None;
    if !options.fastpaths.is_false() && matches!(input.at(0), Some(0x2e) | Some(0x2a)) {
        output = parse::fastpaths(input, options)?;
    }

    match output {
        Some(output) => Ok((None, output)),
        None => Ok((Some(parse::parse(input, options)?), JsString::new())),
    }
}

/// Create a regular expression from the given regex source string. A source the
/// runtime rejects answers a pattern that never matches.
pub fn to_regex(source: &JsString, options: &Options) -> RegExpObject {
    let flags = if options.flags.truthy() {
        options.flags.to_js_string()
    } else if options.nocase.truthy() {
        js("i")
    } else {
        JsString::new()
    };
    match Regex::new(source, &flags) {
        Ok(regex) => RegExpObject::new(regex),
        Err(_) => RegExpObject::new(
            Regex::new(&js("$^"), &JsString::new()).expect("the pattern is valid"),
        ),
    }
}
