// SPDX-License-Identifier: MIT
// Copyright (c) 2017-present, Jon Schlinkert.

//! The pattern scanner, ported from `lib/scan.js`.

use crate::js::{JString, Js, Value};

fn js(s: &str) -> JString {
    s.to_js()
}

/// One token of the scanner, with its members in the order the JavaScript
/// code creates them, so that serialisation matches the reference.
#[derive(Clone, Debug, Default)]
pub struct ScanToken {
    /// The members in insertion order.
    pub members: Vec<(JString, Value)>,
    pub value: JString,
    pub depth: f64,
    pub is_glob: bool,
    pub is_globstar: bool,
    pub is_prefix: bool,
}

impl ScanToken {
    fn new() -> ScanToken {
        ScanToken {
            members: vec![
                (js("value"), Value::String(JString::new())),
                (js("depth"), Value::Number(0.0)),
                (js("isGlob"), Value::Bool(false)),
            ],
            value: JString::new(),
            depth: 0.0,
            is_glob: false,
            is_globstar: false,
            is_prefix: false,
        }
    }

    /// The first assignment of a member fixes its position.
    fn set(&mut self, key: &str, value: Value) {
        let key = js(key);
        if let Some(slot) = self.members.iter_mut().find(|(k, _)| *k == key) {
            slot.1 = value;
        } else {
            self.members.push((key, value));
        }
    }

    fn set_bool(&mut self, key: &str, value: bool) {
        self.set(key, Value::Bool(value));
        match key {
            "isGlob" => self.is_glob = value,
            "isGlobstar" => self.is_globstar = value,
            "isPrefix" => self.is_prefix = value,
            _ => {}
        }
    }

    /// The token as a JavaScript object, in insertion order.
    pub fn to_value(&self) -> Value {
        Value::Object(self.members.clone())
    }
}

/// The scanner's state, `picomatch.scan(input, options)`'s result.
#[derive(Clone, Debug)]
pub struct ScanState {
    pub prefix: JString,
    pub input: JString,
    pub start: usize,
    pub base: JString,
    pub glob: JString,
    pub is_brace: bool,
    pub is_bracket: bool,
    pub is_glob: bool,
    pub is_extglob: bool,
    pub is_globstar: bool,
    pub negated: bool,
    pub negated_extglob: bool,
    pub max_depth: Option<f64>,
    pub tokens: Option<Vec<ScanToken>>,
    pub slashes: Option<Vec<usize>>,
    pub parts: Option<Vec<JString>>,
}

impl ScanState {
    /// The state as the JavaScript object the library returns, with its
    /// members in the order the reference creates them.
    pub fn to_value(&self) -> Value {
        let mut members: Vec<(JString, Value)> =
            vec![(js("prefix"), Value::String(self.prefix.clone()))];
        members.push((js("input"), Value::String(self.input.clone())));
        members.push((js("start"), Value::Number(self.start as f64)));
        members.push((js("base"), Value::String(self.base.clone())));
        members.push((js("glob"), Value::String(self.glob.clone())));
        members.push((js("isBrace"), Value::Bool(self.is_brace)));
        members.push((js("isBracket"), Value::Bool(self.is_bracket)));
        members.push((js("isGlob"), Value::Bool(self.is_glob)));
        members.push((js("isExtglob"), Value::Bool(self.is_extglob)));
        members.push((js("isGlobstar"), Value::Bool(self.is_globstar)));
        members.push((js("negated"), Value::Bool(self.negated)));
        members.push((js("negatedExtglob"), Value::Bool(self.negated_extglob)));
        if let Some(max_depth) = self.max_depth {
            members.push((js("maxDepth"), Value::Number(max_depth)));
        }
        if let Some(tokens) = &self.tokens {
            members.push((
                js("tokens"),
                Value::Array(tokens.iter().map(ScanToken::to_value).collect()),
            ));
        }
        if let Some(slashes) = &self.slashes {
            members.push((
                js("slashes"),
                Value::Array(slashes.iter().map(|&s| Value::Number(s as f64)).collect()),
            ));
        }
        if let Some(parts) = &self.parts {
            members.push((
                js("parts"),
                Value::Array(parts.iter().map(|p| Value::String(p.clone())).collect()),
            ));
        }
        Value::Object(members)
    }
}

/// `isPathSeparator(code)`.
fn is_path_separator(code: u16) -> bool {
    code == 0x2F || code == 0x5C
}

/// `depth(token)`: the depth of a part token.
fn depth_of(token: &mut ScanToken) -> f64 {
    if !token.is_prefix {
        token.depth = if token.is_globstar {
            f64::INFINITY
        } else {
            1.0
        };
    }
    token.set("depth", Value::Number(token.depth));
    token.depth
}

/// The `scan` options the scanner asks about.
struct ScanOpts<'a> {
    parts: Option<&'a Value>,
    tokens: Option<&'a Value>,
    scan_to_end: Option<&'a Value>,
    noext: Option<&'a Value>,
    nonegate: Option<&'a Value>,
    noparen: Option<&'a Value>,
    unescape: Option<&'a Value>,
}

/// `picomatch.scan(input, options)`.
pub fn scan(input: &JString, options: &crate::glob::Options) -> ScanState {
    let opts = ScanOpts {
        parts: options.parts.as_ref(),
        tokens: options.tokens.as_ref(),
        scan_to_end: options.scan_to_end.as_ref(),
        noext: options.noext.as_ref(),
        nonegate: options.nonegate.as_ref(),
        noparen: options.noparen.as_ref(),
        unescape: options.unescape.as_ref(),
    };
    let truthy = |v: Option<&Value>| v.map(Value::is_truthy).unwrap_or(false);
    let strict_true = |v: Option<&Value>| v.map(Value::is_true).unwrap_or(false);

    let units = input.as_units();
    let length = input.len().wrapping_sub(1);
    let scan_to_end =
        strict_true(opts.parts) || strict_true(opts.tokens) || strict_true(opts.scan_to_end);
    let mut slashes: Vec<usize> = Vec::new();
    let mut tokens: Vec<ScanToken> = Vec::new();

    let mut str_units: Vec<u16> = units.to_vec();
    let mut index: i64 = -1;
    let mut start: usize = 0;
    let mut last_index: i64 = 0;
    let mut is_brace = false;
    let mut is_bracket = false;
    let mut is_glob = false;
    let mut is_extglob = false;
    let mut is_globstar = false;
    let mut brace_escaped = false;
    let mut backslashes = false;
    let mut negated = false;
    let mut negated_extglob = false;
    let mut finished = false;
    let mut braces: i64 = 0;
    let mut prev: u16 = 0;
    let mut code: u16 = 0;
    let mut token = ScanToken::new();

    // eos() is `index >= length`; peek() is `str.charCodeAt(index + 1)`.
    let eos = |index: i64| index >= length as i64;
    let peek_from = |units: &[u16], index: i64| -> u16 {
        let at = (index + 1) as usize;
        if at < units.len() {
            units[at]
        } else {
            0
        }
    };
    let advance = |units: &[u16], index: &mut i64, prev: &mut u16, code: &mut u16| {
        *prev = *code;
        *index += 1;
        *code = units.get(*index as usize).copied().unwrap_or(0);
    };

    while index < length as i64 {
        advance(&str_units, &mut index, &mut prev, &mut code);
        let mut value = code;

        if value == 0x5C {
            // '\\'
            backslashes = true;
            token.set_bool("backslashes", true);
            advance(&str_units, &mut index, &mut prev, &mut value);
            code = value;
            if code == 0x7B {
                // '{'
                brace_escaped = true;
            }
            continue;
        }

        if brace_escaped || code == 0x7B {
            braces += 1;
            while !eos(index) {
                advance(&str_units, &mut index, &mut prev, &mut value);
                code = value;
                if code == 0 {
                    break;
                }
                if code == 0x5C {
                    backslashes = true;
                    token.set_bool("backslashes", true);
                    advance(&str_units, &mut index, &mut prev, &mut value);
                    code = value;
                    continue;
                }
                if code == 0x7B {
                    braces += 1;
                    continue;
                }
                if !brace_escaped && code == 0x2E {
                    // '.'
                    advance(&str_units, &mut index, &mut prev, &mut value);
                    code = value;
                    if code == 0x2E {
                        is_brace = true;
                        token.set_bool("isBrace", true);
                        is_glob = true;
                        token.set_bool("isGlob", true);
                        finished = true;
                        if scan_to_end {
                            continue;
                        }
                        break;
                    }
                    // The advance is not undone in the reference: the code
                    // that was read stays consumed, and the checks below run
                    // for it in the same iteration.
                }
                if !brace_escaped && code == 0x2C {
                    // ','
                    is_brace = true;
                    token.set_bool("isBrace", true);
                    is_glob = true;
                    token.set_bool("isGlob", true);
                    finished = true;
                    if scan_to_end {
                        continue;
                    }
                    break;
                }
                if code == 0x7D {
                    // '}'
                    braces -= 1;
                    if braces == 0 {
                        brace_escaped = false;
                        is_brace = true;
                        token.set_bool("isBrace", true);
                        finished = true;
                        break;
                    }
                }
            }
            if scan_to_end {
                continue;
            }
            break;
        }

        if code == 0x2F {
            // '/'
            slashes.push(index as usize);
            tokens.push(std::mem::take(&mut token));
            token = ScanToken::new();
            if finished {
                continue;
            }
            if prev == 0x2E && index as usize == start + 1 {
                start += 2;
                continue;
            }
            last_index = index + 1;
            continue;
        }

        if !strict_true(opts.noext) {
            let is_extglob_char =
                code == 0x2B || code == 0x40 || code == 0x2A || code == 0x3F || code == 0x21;
            if is_extglob_char && peek_from(&str_units, index) == 0x28 {
                // '('
                is_glob = true;
                token.set_bool("isGlob", true);
                is_extglob = true;
                token.set_bool("isExtglob", true);
                finished = true;
                if code == 0x21 && index as usize == start {
                    negated_extglob = true;
                }
                if scan_to_end {
                    let mut parens: i64 = 0;
                    while !eos(index) {
                        advance(&str_units, &mut index, &mut prev, &mut value);
                        code = value;
                        if code == 0 {
                            break;
                        }
                        if code == 0x5C {
                            backslashes = true;
                            token.set_bool("backslashes", true);
                            advance(&str_units, &mut index, &mut prev, &mut value);
                            code = value;
                            continue;
                        }
                        if code == 0x28 {
                            parens += 1;
                            continue;
                        }
                        if code == 0x29 && {
                            parens -= 1;
                            parens == 0
                        } {
                            finished = true;
                            break;
                        }
                    }
                    continue;
                }
                break;
            }
        }

        if code == 0x2A {
            // '*'
            if prev == 0x2A {
                is_globstar = true;
                token.set_bool("isGlobstar", true);
            }
            is_glob = true;
            token.set_bool("isGlob", true);
            finished = true;
            if scan_to_end {
                continue;
            }
            break;
        }

        if code == 0x3F {
            // '?'
            is_glob = true;
            token.set_bool("isGlob", true);
            finished = true;
            if scan_to_end {
                continue;
            }
            break;
        }

        if code == 0x5B {
            // '['
            while !eos(index) {
                advance(&str_units, &mut index, &mut prev, &mut value);
                code = value;
                if code == 0 {
                    break;
                }
                if code == 0x5C {
                    backslashes = true;
                    token.set_bool("backslashes", true);
                    advance(&str_units, &mut index, &mut prev, &mut value);
                    code = value;
                    continue;
                }
                if code == 0x5D {
                    // ']'
                    is_bracket = true;
                    token.set_bool("isBracket", true);
                    is_glob = true;
                    token.set_bool("isGlob", true);
                    finished = true;
                    break;
                }
            }
            if scan_to_end {
                continue;
            }
            break;
        }

        if !strict_true(opts.nonegate) && code == 0x21 && index as usize == start {
            // '!'
            negated = true;
            token.set_bool("negated", true);
            start += 1;
            continue;
        }

        if !strict_true(opts.noparen) && code == 0x28 {
            // '('
            is_glob = true;
            token.set_bool("isGlob", true);
            if scan_to_end {
                let mut parens: i64 = 1;
                while !eos(index) {
                    advance(&str_units, &mut index, &mut prev, &mut value);
                    code = value;
                    if code == 0 {
                        break;
                    }
                    if code == 0x5C {
                        backslashes = true;
                        token.set_bool("backslashes", true);
                        advance(&str_units, &mut index, &mut prev, &mut value);
                        code = value;
                        continue;
                    }
                    if code == 0x28 {
                        parens += 1;
                        continue;
                    }
                    if code == 0x29 && {
                        parens -= 1;
                        parens == 0
                    } {
                        finished = true;
                        break;
                    }
                }
                continue;
            }
            break;
        }

        if is_glob {
            finished = true;
            if scan_to_end {
                continue;
            }
            break;
        }
    }

    if strict_true(opts.noext) {
        is_extglob = false;
        is_glob = false;
    }

    let mut base = JString::from_units(&str_units);
    let mut prefix = JString::new();
    let mut glob = JString::new();

    if start > 0 {
        prefix = input.slice(0, Some(start as i32));
        str_units = units[start..].to_vec();
        last_index -= start as i64;
    }

    let str_len = str_units.len() as i64;
    if !base.is_empty() && is_glob && last_index > 0 {
        base = JString::from_units(&str_units[..last_index as usize]);
        glob = JString::from_units(&str_units[last_index as usize..]);
    } else if is_glob {
        base = JString::new();
        glob = JString::from_units(&str_units);
    } else {
        base = JString::from_units(&str_units);
    }

    let str_now = JString::from_units(&str_units);
    if !base.is_empty()
        && !base.eq_str("/")
        && base != str_now
        && is_path_separator(base.code_at(base.len() - 1))
    {
        base = base.slice(0, Some(-1));
    }

    if strict_true(opts.unescape) {
        if !glob.is_empty() {
            glob = super::utils::remove_backslashes(&glob);
        }
        if !base.is_empty() && backslashes {
            base = super::utils::remove_backslashes(&base);
        }
    }

    let mut state = ScanState {
        prefix,
        input: input.clone(),
        start,
        base,
        glob,
        is_brace,
        is_bracket,
        is_glob,
        is_extglob,
        is_globstar,
        negated,
        negated_extglob,
        max_depth: None,
        tokens: None,
        slashes: None,
        parts: None,
    };
    let _ = str_len;

    if strict_true(opts.tokens) {
        state.max_depth = Some(0.0);
        if !is_path_separator(code) {
            tokens.push(token);
        }
        state.tokens = Some(tokens.clone());
    }

    if strict_true(opts.parts) || strict_true(opts.tokens) {
        let mut prev_index: Option<usize> = None;
        let mut parts: Vec<JString> = Vec::new();
        let mut tokens = tokens;
        let mut max_depth = 0.0f64;

        for idx in 0..slashes.len() {
            let n = match prev_index {
                Some(p) => p + 1,
                None => start,
            };
            let i = slashes[idx];
            let value = input.slice(n as i32, Some(i as i32));
            if truthy(opts.tokens) {
                if idx == 0 && start != 0 {
                    tokens[idx].is_prefix = true;
                    tokens[idx].set("isPrefix", Value::Bool(true));
                    tokens[idx].set("value", Value::String(state.prefix.clone()));
                } else {
                    tokens[idx].set("value", Value::String(value.clone()));
                }
                let depth = depth_of(&mut tokens[idx]);
                max_depth += depth;
            }
            if i >= start {
                parts.push(value);
                prev_index = Some(i);
            }
        }

        let n = match prev_index {
            Some(p) => p + 1,
            None => start,
        };
        let value = input.slice(n as i32, None);
        parts.push(value.clone());

        if truthy(opts.tokens) {
            if let Some(p) = prev_index {
                if p != 0 && p + 1 < input.len() {
                    let last = tokens.len() - 1;
                    tokens[last].set("value", Value::String(value.clone()));
                    let depth = depth_of(&mut tokens[last]);
                    max_depth += depth;
                }
            }
        }

        state.slashes = Some(slashes);
        state.parts = Some(parts);
        if truthy(opts.tokens) {
            state.tokens = Some(tokens);
            state.max_depth = Some(max_depth);
        }
    }

    state
}
