// SPDX-License-Identifier: MIT
// Copyright (c) 2017-present, Jon Schlinkert.

//! The options of the library. Any JSON value may be given for each of them,
//! and the library's own JavaScript truthiness and comparisons decide: this
//! type carries the values untouched and answers the exact questions the
//! JavaScript code asks.

use crate::js::Value;

/// The options the command hands to the library, one field per option of the
/// reference's `buildOptions`.
#[derive(Clone, Debug, Default)]
pub struct Options {
    pub basename: Option<Value>,
    pub bash: Option<Value>,
    pub capture: Option<Value>,
    pub contains: Option<Value>,
    pub dot: Option<Value>,
    pub fastpaths: Option<Value>,
    pub flags: Option<Value>,
    pub ignore: Option<Value>,
    pub keep_quotes: Option<Value>,
    pub literal_brackets: Option<Value>,
    pub match_base: Option<Value>,
    pub max_extglob_recursion: Option<Value>,
    pub max_length: Option<Value>,
    pub nobrace: Option<Value>,
    pub nobracket: Option<Value>,
    pub nocase: Option<Value>,
    pub noext: Option<Value>,
    pub noextglob: Option<Value>,
    pub noglobstar: Option<Value>,
    pub nonegate: Option<Value>,
    pub noparen: Option<Value>,
    pub parts: Option<Value>,
    pub posix: Option<Value>,
    pub prepend: Option<Value>,
    pub regex: Option<Value>,
    pub scan_to_end: Option<Value>,
    pub strict_brackets: Option<Value>,
    pub strict_slashes: Option<Value>,
    pub tokens: Option<Value>,
    pub unescape: Option<Value>,
    pub windows: Option<Value>,
    /// The `format` option, one of the two formats the command chooses by name.
    pub format: Option<Format>,
    /// The `expandRange` option, chosen by name.
    pub expand_range: Option<ExpandRange>,
    /// Whether the request asked for the `onResult`/`onIgnore`/`onMatch`
    /// callbacks; the command sets the three together.
    pub events: bool,
}

/// The `format` option. The command chooses `slashes` and `lower` by name; the
/// library's own tests also use a format that only strips a leading `./`.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Format {
    /// `slashes`: `str.replace(/\\/g, '/').replace(/^\.\//, '')`.
    Slashes,
    /// `lower`: `str.toLowerCase()`.
    Lower,
    /// `str.replace(/^\.\//, '')`.
    StripDotSlash,
}

/// The `expandRange` option. The command chooses `group` and `alternate` by
/// name; the library's own tests also use the expansion of the `fill-range`
/// helper they pass to `expandRange`.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum ExpandRange {
    /// `group`: `([a-b])`.
    Group,
    /// `alternate`: `(a|b)`.
    Alternate,
    /// `(${fill(a, b, { toRegex: true })})` of the library's tests: the numeric
    /// range as the alternation of character classes that the `to-regex-range`
    /// helper builds, wrapped in a group.
    FillRange,
}

impl Options {
    /// The value of an option by its JavaScript name, for the few places that
    /// pass an option on to a recursive call.
    pub fn get(&self, name: &str) -> Value {
        match name {
            "basename" => self.basename.clone().unwrap_or(Value::Undefined),
            "bash" => self.bash.clone().unwrap_or(Value::Undefined),
            "capture" => self.capture.clone().unwrap_or(Value::Undefined),
            "contains" => self.contains.clone().unwrap_or(Value::Undefined),
            "dot" => self.dot.clone().unwrap_or(Value::Undefined),
            "fastpaths" => self.fastpaths.clone().unwrap_or(Value::Undefined),
            "flags" => self.flags.clone().unwrap_or(Value::Undefined),
            "ignore" => self.ignore.clone().unwrap_or(Value::Undefined),
            "keepQuotes" => self.keep_quotes.clone().unwrap_or(Value::Undefined),
            "literalBrackets" => self.literal_brackets.clone().unwrap_or(Value::Undefined),
            "matchBase" => self.match_base.clone().unwrap_or(Value::Undefined),
            "maxExtglobRecursion" => self
                .max_extglob_recursion
                .clone()
                .unwrap_or(Value::Undefined),
            "maxLength" => self.max_length.clone().unwrap_or(Value::Undefined),
            "nobrace" => self.nobrace.clone().unwrap_or(Value::Undefined),
            "nobracket" => self.nobracket.clone().unwrap_or(Value::Undefined),
            "nocase" => self.nocase.clone().unwrap_or(Value::Undefined),
            "noext" => self.noext.clone().unwrap_or(Value::Undefined),
            "noextglob" => self.noextglob.clone().unwrap_or(Value::Undefined),
            "noglobstar" => self.noglobstar.clone().unwrap_or(Value::Undefined),
            "nonegate" => self.nonegate.clone().unwrap_or(Value::Undefined),
            "noparen" => self.noparen.clone().unwrap_or(Value::Undefined),
            "parts" => self.parts.clone().unwrap_or(Value::Undefined),
            "posix" => self.posix.clone().unwrap_or(Value::Undefined),
            "prepend" => self.prepend.clone().unwrap_or(Value::Undefined),
            "regex" => self.regex.clone().unwrap_or(Value::Undefined),
            "scanToEnd" => self.scan_to_end.clone().unwrap_or(Value::Undefined),
            "strictBrackets" => self.strict_brackets.clone().unwrap_or(Value::Undefined),
            "strictSlashes" => self.strict_slashes.clone().unwrap_or(Value::Undefined),
            "tokens" => self.tokens.clone().unwrap_or(Value::Undefined),
            "unescape" => self.unescape.clone().unwrap_or(Value::Undefined),
            "windows" => self.windows.clone().unwrap_or(Value::Undefined),
            _ => Value::Undefined,
        }
    }

    /// `opts.windows` with the default of the library's entry point: on a
    /// non-Windows platform the default is `false`.
    pub fn windows(&self) -> bool {
        match &self.windows {
            Some(v) => v.is_truthy(),
            None => false,
        }
    }

    /// `options === undefined`.
    pub fn is_absent(&self) -> bool {
        self.is_empty()
    }

    fn is_empty(&self) -> bool {
        self.basename.is_none()
            && self.bash.is_none()
            && self.capture.is_none()
            && self.contains.is_none()
            && self.dot.is_none()
            && self.fastpaths.is_none()
            && self.flags.is_none()
            && self.ignore.is_none()
            && self.keep_quotes.is_none()
            && self.literal_brackets.is_none()
            && self.match_base.is_none()
            && self.max_extglob_recursion.is_none()
            && self.max_length.is_none()
            && self.nobrace.is_none()
            && self.nobracket.is_none()
            && self.nocase.is_none()
            && self.noext.is_none()
            && self.noextglob.is_none()
            && self.noglobstar.is_none()
            && self.nonegate.is_none()
            && self.noparen.is_none()
            && self.parts.is_none()
            && self.posix.is_none()
            && self.prepend.is_none()
            && self.regex.is_none()
            && self.scan_to_end.is_none()
            && self.strict_brackets.is_none()
            && self.strict_slashes.is_none()
            && self.tokens.is_none()
            && self.unescape.is_none()
            && self.windows.is_none()
            && self.format.is_none()
            && self.expand_range.is_none()
            && !self.events
    }

    // --- The questions the JavaScript code asks, exactly -------------------

    /// `opts.dot === true` (the `state.dot` value).
    pub fn dot_is_true(&self) -> bool {
        self.dot.as_ref().map(Value::is_true).unwrap_or(false)
    }

    /// `opts.dot` in a boolean context.
    pub fn dot_truthy(&self) -> bool {
        self.dot.as_ref().map(Value::is_truthy).unwrap_or(false)
    }

    /// `opts.bash === true`.
    pub fn bash_is_true(&self) -> bool {
        self.bash.as_ref().map(Value::is_true).unwrap_or(false)
    }

    /// `opts.bash` in a boolean context.
    pub fn bash_truthy(&self) -> bool {
        self.bash.as_ref().map(Value::is_truthy).unwrap_or(false)
    }

    /// `opts.capture` in a boolean context.
    pub fn capture_truthy(&self) -> bool {
        self.capture.as_ref().map(Value::is_truthy).unwrap_or(false)
    }

    /// `opts.contains === true`.
    pub fn contains_is_true(&self) -> bool {
        self.contains.as_ref().map(Value::is_true).unwrap_or(false)
    }

    /// `opts.contains` in a boolean context.
    pub fn contains_truthy(&self) -> bool {
        self.contains
            .as_ref()
            .map(Value::is_truthy)
            .unwrap_or(false)
    }

    /// `opts.fastpaths !== false`.
    pub fn fastpaths_not_false(&self) -> bool {
        self.fastpaths
            .as_ref()
            .map(|v| !v.strict_equals(&Value::Bool(false)))
            .unwrap_or(true)
    }

    /// `opts.noextglob !== true`, with the minimatch option `noext` applied
    /// first: a boolean `noext` overwrites `noextglob`.
    pub fn noextglob_not_true(&self) -> bool {
        let effective = if self.noext_is_boolean() {
            self.noext.as_ref()
        } else {
            self.noextglob.as_ref()
        };
        effective
            .map(|v| !v.strict_equals(&Value::Bool(true)))
            .unwrap_or(true)
    }

    /// `typeof opts.noext === 'boolean'` → `opts.noextglob = opts.noext`.
    pub fn noext_is_boolean(&self) -> bool {
        self.noext
            .as_ref()
            .map(|v| matches!(v, Value::Bool(_)))
            .unwrap_or(false)
    }

    /// `opts.nonegate !== true`.
    pub fn nonegate_not_true(&self) -> bool {
        self.nonegate
            .as_ref()
            .map(|v| !v.strict_equals(&Value::Bool(true)))
            .unwrap_or(true)
    }

    /// `opts.noparen !== true`.
    pub fn noparen_not_true(&self) -> bool {
        self.noparen
            .as_ref()
            .map(|v| !v.strict_equals(&Value::Bool(true)))
            .unwrap_or(true)
    }

    /// `opts.nobrace === true`.
    pub fn nobrace_is_true(&self) -> bool {
        self.nobrace.as_ref().map(Value::is_true).unwrap_or(false)
    }

    /// `opts.nobrace !== true`.
    pub fn nobrace_not_true(&self) -> bool {
        self.nobrace
            .as_ref()
            .map(|v| !v.strict_equals(&Value::Bool(true)))
            .unwrap_or(true)
    }

    /// `opts.nobracket === true`.
    pub fn nobracket_is_true(&self) -> bool {
        self.nobracket.as_ref().map(Value::is_true).unwrap_or(false)
    }

    /// `opts.strictBrackets === true`.
    pub fn strict_brackets_is_true(&self) -> bool {
        self.strict_brackets
            .as_ref()
            .map(Value::is_true)
            .unwrap_or(false)
    }

    /// `opts.strictSlashes !== true`.
    pub fn strict_slashes_not_true(&self) -> bool {
        self.strict_slashes
            .as_ref()
            .map(|v| !v.strict_equals(&Value::Bool(true)))
            .unwrap_or(true)
    }

    /// `opts.strictSlashes` in a boolean context.
    pub fn strict_slashes_truthy(&self) -> bool {
        self.strict_slashes
            .as_ref()
            .map(Value::is_truthy)
            .unwrap_or(false)
    }

    /// `opts.literalBrackets === true`.
    pub fn literal_brackets_is_true(&self) -> bool {
        self.literal_brackets
            .as_ref()
            .map(Value::is_true)
            .unwrap_or(false)
    }

    /// `opts.literalBrackets !== true`.
    pub fn literal_brackets_not_true(&self) -> bool {
        !self.literal_brackets_is_true()
    }

    /// `opts.literalBrackets === false`.
    pub fn literal_brackets_is_false(&self) -> bool {
        self.literal_brackets
            .as_ref()
            .map(|v| v.strict_equals(&Value::Bool(false)))
            .unwrap_or(false)
    }

    /// `opts.posix !== false`.
    pub fn posix_not_false(&self) -> bool {
        self.posix
            .as_ref()
            .map(|v| !v.strict_equals(&Value::Bool(false)))
            .unwrap_or(true)
    }

    /// `opts.unescape === true`.
    pub fn unescape_is_true(&self) -> bool {
        self.unescape.as_ref().map(Value::is_true).unwrap_or(false)
    }

    /// `opts.keepQuotes === true`.
    pub fn keep_quotes_is_true(&self) -> bool {
        self.keep_quotes
            .as_ref()
            .map(Value::is_true)
            .unwrap_or(false)
    }

    /// `opts.regex === false`.
    pub fn regex_is_false(&self) -> bool {
        self.regex
            .as_ref()
            .map(|v| v.strict_equals(&Value::Bool(false)))
            .unwrap_or(false)
    }

    /// `opts.regex === true`.
    pub fn regex_is_true(&self) -> bool {
        self.regex.as_ref().map(Value::is_true).unwrap_or(false)
    }

    /// `opts.noglobstar === true`.
    pub fn noglobstar_is_true(&self) -> bool {
        self.noglobstar
            .as_ref()
            .map(Value::is_true)
            .unwrap_or(false)
    }

    /// `opts.matchBase === true || opts.basename === true`.
    pub fn match_base_or_basename_is_true(&self) -> bool {
        self.match_base
            .as_ref()
            .map(Value::is_true)
            .unwrap_or(false)
            || self.basename.as_ref().map(Value::is_true).unwrap_or(false)
    }

    /// `opts.ignore` in a boolean context.
    pub fn ignore_truthy(&self) -> bool {
        self.ignore.as_ref().map(Value::is_truthy).unwrap_or(false)
    }

    /// `opts.flags || (opts.nocase ? 'i' : '')`.
    pub fn regex_flags(&self) -> String {
        // `opts.flags || (opts.nocase ? 'i' : '')`: the truthy value as a
        // string, whatever its type, and `new RegExp` rejects the invalid ones.
        let flags = self.flags.as_ref().unwrap_or(&Value::Undefined);
        if flags.is_truthy() {
            return flags.to_js_string().to_rust_string();
        }
        if self.nocase.as_ref().map(Value::is_truthy).unwrap_or(false) {
            return "i".to_string();
        }
        String::new()
    }

    /// `typeof opts.maxLength === 'number' ? Math.min(MAX_LENGTH, opts.maxLength) : MAX_LENGTH`.
    pub fn max_length(&self, default: f64) -> f64 {
        match &self.max_length {
            Some(Value::Number(n)) => default.min(*n),
            _ => default,
        }
    }

    /// `opts.prepend || ''`.
    pub fn prepend_or_empty(&self) -> Option<crate::js::JString> {
        match &self.prepend {
            Some(v) if v.is_truthy() => Some(v.to_js_string()),
            _ => None,
        }
    }
}
