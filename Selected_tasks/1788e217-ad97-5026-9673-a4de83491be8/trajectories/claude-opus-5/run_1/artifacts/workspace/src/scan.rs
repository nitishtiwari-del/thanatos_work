// SPDX-License-Identifier: MIT
// Copyright (c) 2017-present, Jon Schlinkert.

//! Scanning a glob: where its leading non glob part ends and its pattern begins.

use crate::constants::*;
use crate::js::string::JsString;
use crate::js::value::{Object, Value};
use crate::options::Options;
use crate::utils;

fn is_path_separator(code: Option<u16>) -> bool {
    code == Some(CHAR_FORWARD_SLASH) || code == Some(CHAR_BACKWARD_SLASH)
}

/// A code unit is truthy unless it is NUL, and reading past the end of a string
/// gives no code unit at all.
fn truthy(code: Option<u16>) -> bool {
    matches!(code, Some(code) if code != 0)
}

/// Where the scanner stands in the input.
struct Cursor<'a> {
    input: &'a JsString,
    length: isize,
    index: isize,
    code: Option<u16>,
    prev: Option<u16>,
}

impl Cursor<'_> {
    fn at(&self, index: isize) -> Option<u16> {
        if index < 0 {
            return None;
        }
        self.input.at(index as usize)
    }

    fn eos(&self) -> bool {
        self.index >= self.length
    }

    fn peek(&self) -> Option<u16> {
        self.at(self.index + 1)
    }

    /// `advance()`: moves on and answers the code unit it lands on. The scanner
    /// keeps `code` as it is, so that a loop that reads into another variable
    /// goes on comparing `code` against the character it entered on.
    fn advance(&mut self) -> Option<u16> {
        self.prev = self.code;
        self.index += 1;
        self.at(self.index)
    }

    /// `code = advance()`
    fn read(&mut self) -> Option<u16> {
        self.code = self.advance();
        self.code
    }
}

fn new_token() -> Object {
    let mut token = Object::new();
    token.set("value", Value::Str(JsString::new()));
    token.set("depth", Value::number(0));
    token.set("isGlob", Value::Bool(false));
    token
}

fn mark_backslashes(backslashes: &mut bool, token: &mut Object) {
    *backslashes = true;
    token.set("backslashes", Value::Bool(true));
}

fn set_depth(token: &mut Object) {
    if token.get("isPrefix").map(Value::is_true) != Some(true) {
        let globstar = token.get("isGlobstar").is_some_and(Value::truthy);
        token.set(
            "depth",
            Value::Num(if globstar { f64::INFINITY } else { 1.0 }),
        );
    }
}

/// Quickly scans a glob pattern and returns an object with a handful of useful
/// properties, like `isGlob`, `base` (the leading non-glob, if it exists),
/// `glob` (the actual pattern), `negated` (true if the path starts with `!` but
/// not with `!(`) and `negatedExtglob` (true if the path starts with `!(`).
pub fn scan(input: &JsString, opts: &Options) -> Value {
    let scan_to_end = opts.parts.is_true() || opts.tokens.is_true() || opts.scan_to_end.is_true();
    let mut slashes: Vec<usize> = Vec::new();
    let mut tokens: Vec<Object> = Vec::new();
    let mut parts: Vec<JsString> = Vec::new();

    let mut cursor = Cursor {
        input,
        length: input.len() as isize - 1,
        index: -1,
        code: None,
        prev: None,
    };
    let mut start: isize = 0;
    let mut last_index: isize = 0;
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
    let mut braces = 0;
    let mut token = new_token();

    while cursor.index < cursor.length {
        cursor.read();

        if cursor.code == Some(CHAR_BACKWARD_SLASH) {
            mark_backslashes(&mut backslashes, &mut token);
            cursor.read();

            if cursor.code == Some(CHAR_LEFT_CURLY_BRACE) {
                brace_escaped = true;
            }
            continue;
        }

        if brace_escaped || cursor.code == Some(CHAR_LEFT_CURLY_BRACE) {
            braces += 1;

            while !cursor.eos() && truthy(cursor.read()) {
                if cursor.code == Some(CHAR_BACKWARD_SLASH) {
                    mark_backslashes(&mut backslashes, &mut token);
                    cursor.advance();
                    continue;
                }

                if cursor.code == Some(CHAR_LEFT_CURLY_BRACE) {
                    braces += 1;
                    continue;
                }

                if !brace_escaped
                    && cursor.code == Some(CHAR_DOT)
                    && cursor.read() == Some(CHAR_DOT)
                {
                    is_brace = true;
                    token.set("isBrace", Value::Bool(true));
                    is_glob = true;
                    token.set("isGlob", Value::Bool(true));
                    finished = true;

                    if scan_to_end {
                        continue;
                    }

                    break;
                }

                if !brace_escaped && cursor.code == Some(CHAR_COMMA) {
                    is_brace = true;
                    token.set("isBrace", Value::Bool(true));
                    is_glob = true;
                    token.set("isGlob", Value::Bool(true));
                    finished = true;

                    if scan_to_end {
                        continue;
                    }

                    break;
                }

                if cursor.code == Some(CHAR_RIGHT_CURLY_BRACE) {
                    braces -= 1;

                    if braces == 0 {
                        brace_escaped = false;
                        is_brace = true;
                        token.set("isBrace", Value::Bool(true));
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

        if cursor.code == Some(CHAR_FORWARD_SLASH) {
            slashes.push(cursor.index as usize);
            tokens.push(std::mem::replace(&mut token, new_token()));

            if finished {
                continue;
            }
            if cursor.prev == Some(CHAR_DOT) && cursor.index == start + 1 {
                start += 2;
                continue;
            }

            last_index = cursor.index + 1;
            continue;
        }

        if !opts.noext.is_true() {
            let is_extglob_char = cursor.code == Some(CHAR_PLUS)
                || cursor.code == Some(CHAR_AT)
                || cursor.code == Some(CHAR_ASTERISK)
                || cursor.code == Some(CHAR_QUESTION_MARK)
                || cursor.code == Some(CHAR_EXCLAMATION_MARK);

            if is_extglob_char && cursor.peek() == Some(CHAR_LEFT_PARENTHESES) {
                is_glob = true;
                token.set("isGlob", Value::Bool(true));
                is_extglob = true;
                token.set("isExtglob", Value::Bool(true));
                finished = true;
                if cursor.code == Some(CHAR_EXCLAMATION_MARK) && cursor.index == start {
                    negated_extglob = true;
                }

                if scan_to_end {
                    let mut parens = 0;

                    while !cursor.eos() && truthy(cursor.read()) {
                        if cursor.code == Some(CHAR_BACKWARD_SLASH) {
                            mark_backslashes(&mut backslashes, &mut token);
                            cursor.advance();
                            continue;
                        }

                        if cursor.code == Some(CHAR_LEFT_PARENTHESES) {
                            parens += 1;
                            continue;
                        }

                        if cursor.code == Some(CHAR_RIGHT_PARENTHESES) {
                            parens -= 1;
                            if parens == 0 {
                                finished = true;
                                break;
                            }
                        }
                    }
                    continue;
                }
                break;
            }
        }

        if cursor.code == Some(CHAR_ASTERISK) {
            if cursor.prev == Some(CHAR_ASTERISK) {
                is_globstar = true;
                token.set("isGlobstar", Value::Bool(true));
            }
            is_glob = true;
            token.set("isGlob", Value::Bool(true));
            finished = true;

            if scan_to_end {
                continue;
            }
            break;
        }

        if cursor.code == Some(CHAR_QUESTION_MARK) {
            is_glob = true;
            token.set("isGlob", Value::Bool(true));
            finished = true;

            if scan_to_end {
                continue;
            }
            break;
        }

        if cursor.code == Some(CHAR_LEFT_SQUARE_BRACKET) {
            loop {
                if cursor.eos() {
                    break;
                }
                let next = cursor.advance();
                if !truthy(next) {
                    break;
                }
                if next == Some(CHAR_BACKWARD_SLASH) {
                    mark_backslashes(&mut backslashes, &mut token);
                    cursor.advance();
                    continue;
                }

                if next == Some(CHAR_RIGHT_SQUARE_BRACKET) {
                    is_bracket = true;
                    token.set("isBracket", Value::Bool(true));
                    is_glob = true;
                    token.set("isGlob", Value::Bool(true));
                    finished = true;
                    break;
                }
            }

            if scan_to_end {
                continue;
            }

            break;
        }

        if !opts.nonegate.is_true()
            && cursor.code == Some(CHAR_EXCLAMATION_MARK)
            && cursor.index == start
        {
            negated = true;
            token.set("negated", Value::Bool(true));
            start += 1;
            continue;
        }

        if !opts.noparen.is_true() && cursor.code == Some(CHAR_LEFT_PARENTHESES) {
            is_glob = true;
            token.set("isGlob", Value::Bool(true));

            if scan_to_end {
                let mut parens = 1;

                while !cursor.eos() && truthy(cursor.read()) {
                    if cursor.code == Some(CHAR_BACKWARD_SLASH) {
                        mark_backslashes(&mut backslashes, &mut token);
                        cursor.advance();
                        continue;
                    }

                    if cursor.code == Some(CHAR_LEFT_PARENTHESES) {
                        parens += 1;
                        continue;
                    }

                    if cursor.code == Some(CHAR_RIGHT_PARENTHESES) {
                        parens -= 1;
                        if parens == 0 {
                            finished = true;
                            break;
                        }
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

    if opts.noext.is_true() {
        is_extglob = false;
        is_glob = false;
    }

    let mut str = input.clone();
    let mut base = str.clone();
    let mut prefix = JsString::new();
    let mut glob = JsString::new();

    if start > 0 {
        prefix = str.slice(0, start as usize);
        str = str.slice_from(start as usize);
        last_index -= start;
    }

    if !base.is_empty() && is_glob && last_index > 0 {
        base = str.slice(0, last_index as usize);
        glob = str.slice_from(last_index as usize);
    } else if is_glob {
        base = JsString::new();
        glob = str.clone();
    } else {
        base = str.clone();
    }

    if !base.is_empty() && base != "/" && base != str && is_path_separator(base.at(base.len() - 1))
    {
        base = base.slice(0, base.len() - 1);
    }

    if opts.unescape.is_true() {
        if !glob.is_empty() {
            glob = utils::remove_backslashes(&glob);
        }

        if !base.is_empty() && backslashes {
            base = utils::remove_backslashes(&base);
        }
    }

    let mut max_depth: Option<f64> = None;

    if opts.tokens.is_true() {
        max_depth = Some(0.0);
        if !is_path_separator(cursor.code) {
            tokens.push(token);
        }
    }

    let with_parts = opts.parts.is_true() || opts.tokens.is_true();
    if with_parts {
        let mut prev_index: Option<isize> = None;

        for idx in 0..slashes.len() {
            let n = prev_index.map_or(start, |prev_index| prev_index + 1);
            let i = slashes[idx] as isize;
            let value = input.slice(n as usize, i as usize);
            if opts.tokens.truthy() {
                if idx == 0 && start != 0 {
                    tokens[idx].set("isPrefix", Value::Bool(true));
                    tokens[idx].set("value", Value::Str(prefix.clone()));
                } else {
                    tokens[idx].set("value", Value::Str(value.clone()));
                }
                set_depth(&mut tokens[idx]);
                max_depth = Some(max_depth.unwrap_or(f64::NAN) + depth_of(&tokens[idx]));
            }
            if i >= start {
                parts.push(value);
                prev_index = Some(i);
            }
        }

        let n = prev_index.map_or(start, |prev_index| prev_index + 1);
        let value = input.slice_from(n as usize);
        parts.push(value.clone());

        if opts.tokens.truthy() && prev_index.is_some_and(|index| index != 0) {
            let prev_index = prev_index.unwrap_or(0);
            if prev_index + 1 < input.len() as isize {
                let last = tokens.len() - 1;
                tokens[last].set("value", Value::Str(value));
                set_depth(&mut tokens[last]);
                max_depth = Some(max_depth.unwrap_or(f64::NAN) + depth_of(&tokens[last]));
            }
        }
    }

    let mut state = Object::new();
    state.set("prefix", Value::Str(prefix));
    state.set("input", Value::Str(input.clone()));
    state.set("start", Value::Num(start as f64));
    state.set("base", Value::Str(base));
    state.set("glob", Value::Str(glob));
    state.set("isBrace", Value::Bool(is_brace));
    state.set("isBracket", Value::Bool(is_bracket));
    state.set("isGlob", Value::Bool(is_glob));
    state.set("isExtglob", Value::Bool(is_extglob));
    state.set("isGlobstar", Value::Bool(is_globstar));
    state.set("negated", Value::Bool(negated));
    state.set("negatedExtglob", Value::Bool(negated_extglob));
    if let Some(max_depth) = max_depth {
        state.set("maxDepth", Value::Num(max_depth));
    }
    if opts.tokens.is_true() {
        state.set(
            "tokens",
            Value::Arr(tokens.into_iter().map(Value::Obj).collect()),
        );
    }
    if with_parts {
        state.set(
            "slashes",
            Value::Arr(slashes.iter().map(|&index| Value::number(index)).collect()),
        );
        state.set(
            "parts",
            Value::Arr(parts.into_iter().map(Value::Str).collect()),
        );
    }
    Value::Obj(state)
}

fn depth_of(token: &Object) -> f64 {
    token
        .get("depth")
        .and_then(Value::as_number)
        .unwrap_or(f64::NAN)
}

#[cfg(test)]
mod tests {
    use super::scan;
    use crate::js::string::js;
    use crate::js::value::Value;
    use crate::options::Options;

    fn scanned(input: &str, options: &Options) -> String {
        scan(&js(input), options)
            .stringify()
            .expect("the state is an object")
            .to_utf8()
    }

    #[test]
    fn separates_the_base_from_the_glob() {
        let options = Options::default();
        let state = scan(&js("foo/bar/*.js"), &options);
        if let Value::Obj(state) = &state {
            assert_eq!(state.get("base"), Some(&Value::string("foo/bar")));
            assert_eq!(state.get("glob"), Some(&Value::string("*.js")));
            assert_eq!(state.get("isGlob"), Some(&Value::Bool(true)));
        } else {
            panic!("the state should be an object");
        }
    }

    #[test]
    fn keeps_the_key_order_of_the_state() {
        assert_eq!(
            scanned("a/*", &Options::default()),
            "{\"prefix\":\"\",\"input\":\"a/*\",\"start\":0,\"base\":\"a\",\"glob\":\"*\",\
             \"isBrace\":false,\"isBracket\":false,\"isGlob\":true,\"isExtglob\":false,\
             \"isGlobstar\":false,\"negated\":false,\"negatedExtglob\":false}"
        );
    }
}
