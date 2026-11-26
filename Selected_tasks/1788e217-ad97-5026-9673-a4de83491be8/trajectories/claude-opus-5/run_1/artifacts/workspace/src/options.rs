// SPDX-License-Identifier: MIT
// Copyright (c) 2017-present, Jon Schlinkert.

//! The options that shape matching. They keep the values they were given: the
//! library tests some of them with `=== true` and others for truthiness.

use std::rc::Rc;

use crate::js::string::JsString;
use crate::js::value::Value;
use crate::utils;

/// The two formats a caller may ask for.
#[derive(Clone, Copy, PartialEq, Eq, Debug)]
pub enum Format {
    Slashes,
    Lower,
}

impl Format {
    pub fn apply(&self, input: &JsString) -> JsString {
        match self {
            Format::Slashes => {
                let slashes = utils::replace_all_units(input, 0x5c, "/");
                if slashes.starts_with("./") {
                    slashes.slice_from(2)
                } else {
                    slashes
                }
            }
            Format::Lower => input.to_lower_case(),
        }
    }
}

/// The two brace range expansions a caller may ask for.
#[derive(Clone, Copy, PartialEq, Eq, Debug)]
pub enum ExpandRange {
    Group,
    Alternate,
}

impl ExpandRange {
    /// The function is called with the values of the range and the options
    /// after them, so a range of fewer than two values hands the options object
    /// to the function in place of a value it is missing.
    pub fn apply(&self, args: &[JsString]) -> JsString {
        let argument = |index: usize| match args.get(index) {
            Some(value) => value.clone(),
            None if index == args.len() => JsString::from("[object Object]"),
            None => JsString::from("undefined"),
        };
        let (first, second) = (argument(0), argument(1));
        let mut out = JsString::new();
        match self {
            ExpandRange::Group => {
                out += "([";
                out += &first;
                out += "-";
                out += &second;
                out += "])";
            }
            ExpandRange::Alternate => {
                out += "(";
                out += &first;
                out += "|";
                out += &second;
                out += ")";
            }
        }
        out
    }
}

/// What a matcher reports to `onResult`, `onIgnore` and `onMatch`.
pub struct CallbackInfo<'a> {
    pub input: &'a JsString,
    pub is_match: bool,
    pub output: &'a JsString,
}

pub type Callback = Rc<dyn Fn(&CallbackInfo)>;

/// The options object. Every member holds the value it was given, `undefined`
/// when it was not given at all.
#[derive(Clone, Default)]
pub struct Options {
    pub basename: Value,
    pub bash: Value,
    pub capture: Value,
    pub contains: Value,
    pub dot: Value,
    pub fastpaths: Value,
    pub flags: Value,
    pub ignore: Value,
    pub keep_quotes: Value,
    pub literal_brackets: Value,
    pub match_base: Value,
    pub max_extglob_recursion: Value,
    pub max_length: Value,
    pub nobrace: Value,
    pub nobracket: Value,
    pub nocase: Value,
    pub noext: Value,
    pub noextglob: Value,
    pub noglobstar: Value,
    pub nonegate: Value,
    pub noparen: Value,
    pub parts: Value,
    pub posix: Value,
    pub prepend: Value,
    pub regex: Value,
    pub scan_to_end: Value,
    pub strict_brackets: Value,
    pub strict_slashes: Value,
    pub tokens: Value,
    pub unescape: Value,
    pub windows: Value,
    pub format: Option<Format>,
    pub expand_range: Option<ExpandRange>,
    pub on_result: Option<Callback>,
    pub on_ignore: Option<Callback>,
    pub on_match: Option<Callback>,
}

/// Where to put the value of one of the options that keep what they are given.
type Slot = fn(&mut Options) -> &mut Value;

/// Why an object cannot be used as options.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Invalid {
    NotAnObject,
    Format,
    ExpandRange,
}

/// The options an object asks for. Every member keeps the value it was given;
/// the two function valued options are chosen by name.
pub fn from_value(spec: &Value) -> Result<Options, Invalid> {
    let spec = match spec {
        Value::Obj(spec) => spec,
        _ => return Err(Invalid::NotAnObject),
    };
    let mut options = Options::default();
    let plain: [(&str, Slot); 31] = [
        ("basename", |options| &mut options.basename),
        ("bash", |options| &mut options.bash),
        ("capture", |options| &mut options.capture),
        ("contains", |options| &mut options.contains),
        ("dot", |options| &mut options.dot),
        ("fastpaths", |options| &mut options.fastpaths),
        ("flags", |options| &mut options.flags),
        ("ignore", |options| &mut options.ignore),
        ("keepQuotes", |options| &mut options.keep_quotes),
        ("literalBrackets", |options| &mut options.literal_brackets),
        ("matchBase", |options| &mut options.match_base),
        ("maxExtglobRecursion", |options| {
            &mut options.max_extglob_recursion
        }),
        ("maxLength", |options| &mut options.max_length),
        ("nobrace", |options| &mut options.nobrace),
        ("nobracket", |options| &mut options.nobracket),
        ("nocase", |options| &mut options.nocase),
        ("noext", |options| &mut options.noext),
        ("noextglob", |options| &mut options.noextglob),
        ("noglobstar", |options| &mut options.noglobstar),
        ("nonegate", |options| &mut options.nonegate),
        ("noparen", |options| &mut options.noparen),
        ("parts", |options| &mut options.parts),
        ("posix", |options| &mut options.posix),
        ("prepend", |options| &mut options.prepend),
        ("regex", |options| &mut options.regex),
        ("scanToEnd", |options| &mut options.scan_to_end),
        ("strictBrackets", |options| &mut options.strict_brackets),
        ("strictSlashes", |options| &mut options.strict_slashes),
        ("tokens", |options| &mut options.tokens),
        ("unescape", |options| &mut options.unescape),
        ("windows", |options| &mut options.windows),
    ];
    for (name, slot) in plain {
        if let Some(value) = spec.get(name) {
            *slot(&mut options) = value.clone();
        }
    }
    if let Some(format) = spec.get("format") {
        options.format = match name_of(format).as_deref() {
            Some("slashes") => Some(Format::Slashes),
            Some("lower") => Some(Format::Lower),
            _ => return Err(Invalid::Format),
        };
    }
    if let Some(expand_range) = spec.get("expandRange") {
        options.expand_range = match name_of(expand_range).as_deref() {
            Some("group") => Some(ExpandRange::Group),
            Some("alternate") => Some(ExpandRange::Alternate),
            _ => return Err(Invalid::ExpandRange),
        };
    }
    Ok(options)
}

/// The name a value stands for when it chooses one of the functions an option
/// may hold.
fn name_of(value: &Value) -> Option<String> {
    value.as_string().map(JsString::to_utf8)
}

impl Options {
    /// `{ ...options, fastpaths: false }`
    pub fn without_fastpaths(&self) -> Options {
        let mut options = self.clone();
        options.fastpaths = Value::Bool(false);
        options
    }

    /// `{ ...options, ignore: null, onMatch: null, onResult: null }`
    pub fn for_ignore(&self) -> Options {
        let mut options = self.clone();
        options.ignore = Value::Null;
        options.on_match = None;
        options.on_result = None;
        options
    }

    /// `Math.min(MAX_LENGTH, options.maxLength)` when it is a number.
    pub fn max_length(&self) -> f64 {
        let limit = crate::constants::MAX_LENGTH as f64;
        match self.max_length.as_number() {
            Some(value) if value.is_nan() => f64::NAN,
            Some(value) => limit.min(value),
            None => limit,
        }
    }
}
