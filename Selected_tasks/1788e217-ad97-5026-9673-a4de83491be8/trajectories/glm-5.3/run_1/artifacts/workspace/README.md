<h1 align="center">Picomatch</h1>

<p align="center">
<a href="https://github.com/micromatch/picomatch/actions/workflows/test.yml">
<img src="https://github.com/micromatch/picomatch/actions/workflows/test.yml/badge.svg?branch=master" alt="test status">
</a>
</p>

<br>
<br>

<p align="center">
<strong>Blazing fast and accurate glob matcher written in Rust.</strong></br>
<em>No dependencies and full support for standard and extended Bash glob features, including braces, extglobs, POSIX brackets, and regular expressions.</em>
</p>

<br>
<br>

## Why picomatch?

* **Lightweight** - No dependencies
* **Minimal** - Tiny API surface. The main function takes a glob pattern and returns a matcher.
* **Performant** - Use the returned matcher to speed up repeat matching (like when watching files)
* **Accurate matching** - Using wildcards (`*` and `?`), globstars (`**`) for nested directories, [advanced globbing](#advanced-globbing) with extglobs, braces, and POSIX brackets, and support for escaping special characters with `\` or quotes.
* **Well tested** - Thousands of unit tests

This is a Rust port of the original JavaScript library. It keeps the original's
behaviour, including the details of its scanner and parser and the semantics of
the JavaScript runtime underneath it: strings are sequences of UTF-16 code
units, patterns compile to regular expressions without the `u` and `v` flags
(and with the Annex B syntax that entails), and options keep the JavaScript
truthiness the library applies to them.

<br>
<br>

## Install

Install with [cargo](https://crates.io/):

```toml
[dependencies]
picomatch = "4.0.7"
```

<br>

## Usage

The main function takes a glob pattern and an options object and returns a
matcher. The matcher takes a string and answers whether it matches, and the
events list collects the `onResult`, `onIgnore` and `onMatch` callbacks.

```rust
use picomatch::glob::options::Options;
use picomatch::glob;
use picomatch::js::{Js, Value};

let options = Options::default();
let pattern = Value::String("*.js".to_js());
let mut matcher = glob::picomatch::picomatch(&pattern, &options).unwrap();

let mut events = Vec::new();
let input = "a.js".to_js();
assert!(matcher.call(&input, &options, &mut events).unwrap().is_match());

let mut events = Vec::new();
let input = "a.md".to_js();
assert!(!matcher.call(&input, &options, &mut events).unwrap().is_match());
```

<br>

## The `picomatch` command

The crate builds a command with the same name. It takes no arguments, reads one
JSON request per line on standard input and writes one JSON response per line
on standard output:

```sh
$ echo '{"op":"isMatch","patterns":"*.js","inputs":["a.js","b.txt"]}' | picomatch
{"results":[true,false]}
```

A request is a JSON object with an `op` member and, depending on the operation,
a `patterns`, `glob`, `pattern`, `source` or `input` member plus a list of
`inputs`. The operations run the library's functions:

| **Operation** | **Request** | **Response** |
| --- | --- | --- |
| `isMatch` | `{"op":"isMatch","patterns":P,"inputs":[...]}` | `{"results":[true\|false,...]}` |
| `match` | `{"op":"match","patterns":P,"inputs":[...]}` | the same matcher called with `returnObject` |
| `test` | `{"op":"test","glob":G,"inputs":[...]}` | `picomatch.test` on each input |
| `matchBase` | `{"op":"matchBase","glob":G,"input":S}` | `{"result":...}` |
| `scan` | `{"op":"scan","input":S}` | the object `picomatch.scan` returns |
| `parse` | `{"op":"parse","pattern":P}` | the state `picomatch.parse` returns |
| `toRegex` | `{"op":"toRegex","source":S,"inputs":[...]}` | one regex, `exec` on each input |

An optional `options` member carries the library's options, and a truthy
`events` member makes the answer of `isMatch` and `match` carry an `events`
list with the `onResult`, `onIgnore` and `onMatch` callbacks of the matcher. A
request that fails gets an error response with the `name` and `message` of the
error that was thrown. Any command-line argument is a usage error: the usage
text on standard error and exit status 2; at least one error response makes the
command exit with status 1.

<br>

## API

### picomatch

Creates a matcher from one or more glob patterns. The returned matcher takes a
string to match. A matcher built from an array of patterns answers a boolean;
a matcher built from one pattern carries the `isMatch`, the `output` and the
`match` of a call.

**Params**

* `globs` **{Value}**: One or more glob patterns: a string, an array of strings, or a nested array of them.
* `options` **{&Options}**
* `returns` **{Result\<Matcher\>}**: Returns a matcher.

**Example**

```rust
use picomatch::glob::options::Options;
use picomatch::glob;
use picomatch::js::{Js, Value};

let options = Options::default();
let pattern = Value::String("*.!(*a)".to_js());
let mut matcher = glob::picomatch::picomatch(&pattern, &options).unwrap();

let mut events = Vec::new();
let input = "a.b".to_js();
assert!(matcher.call(&input, &options, &mut events).unwrap().is_match());

let mut events = Vec::new();
let input = "a.a".to_js();
assert!(!matcher.call(&input, &options, &mut events).unwrap().is_match());
```

### .test

Test `input` with the given `regex`. This is used by the main `picomatch()`
function to test the input string.

**Params**

* `input` **{JString}**: String to test.
* `regex` **{&mut Regex}**
* `options` **{&Options}**
* `glob` **{&Value}**: the pattern the regex was built from.
* `returns` **{Result\<TestOutcome\>}**: Returns an outcome with `is_match`, `matched` and `output`.

**Example**

```rust
use picomatch::glob::options::Options;
use picomatch::glob::picomatch::{make_re, test_input};
use picomatch::js::{Js, Value};

let options = Options::default();
let pattern = Value::String("*/bar".to_js());
let (mut regex, _) = make_re(&pattern, &options).unwrap();

let input = "foo/bar".to_js();
let outcome = test_input(&input, &mut regex, &options, &pattern).unwrap();
assert!(outcome.is_match);
```

### .matchBase

Match the basename of a filepath.

**Params**

* `input` **{JString}**: String to test.
* `glob` **{Value}**: Glob pattern.
* `options` **{&Options}**
* `returns` **{Result\<bool\>}**

**Example**

```rust
use picomatch::glob::options::Options;
use picomatch::glob::picomatch::match_base;
use picomatch::js::{Js, Value};

let options = Options::default();
let pattern = Value::String("*.js".to_js());
assert!(match_base(&"foo/bar.js".to_js(), &pattern, &options).unwrap());
```

### .isMatch

Returns true if **any** of the given glob `patterns` match the specified
`string`.

**Example**

```rust
use picomatch::glob::options::Options;
use picomatch::glob;
use picomatch::js::{Js, Value};

let options = Options::default();
let patterns = Value::Array(vec![
    Value::String("b.*".to_js()),
    Value::String("*.a".to_js()),
]);
let mut matcher = glob::picomatch::picomatch(&patterns, &options).unwrap();

let mut events = Vec::new();
let input = "a.a".to_js();
assert!(matcher.call(&input, &options, &mut events).unwrap().is_match());
```

### .parse

Parse a glob pattern to create the source string for a regular expression.

**Params**

* `pattern` **{JString}**
* `options` **{&Options}**
* `returns` **{Result\<ParseState\>}**: Returns a state with the tokens, the output and the other properties of the parse.

### .scan

Scan a glob pattern to separate the pattern into segments.

**Params**

* `input` **{JString}**: Glob pattern to scan.
* `options` **{&Options}**
* `returns` **{ScanState}**: Returns a state with the prefix, the base, the glob, and what the pattern contains.

**Example**

```rust
use picomatch::glob::options::Options;
use picomatch::glob::scan::scan;
use picomatch::js::Js;

let state = scan(&"!./foo/*.js".to_js(), &Options::default());
assert_eq!(state.prefix.to_rust_string(), "!./");
assert_eq!(state.base.to_rust_string(), "foo");
assert_eq!(state.glob.to_rust_string(), "*.js");
assert!(state.is_glob && state.negated);
```

### .makeRe

Create a regular expression from a glob pattern.

**Params**

* `input` **{Value}**: The pattern, or the state returned from the `parse` method.
* `options` **{&Options}**
* `returns` **{Result\<(Regex, Option\<ParseState\>)\>}**: Returns the compiled regex, and the state when the pattern was a state.

### .toRegex

Create a regular expression from the given regex source string. When the
runtime would reject the source, the library answers with the regex that never
matches, as the original does.

**Params**

* `source` **{JString}**: Regular expression source string.
* `options` **{&Options}**
* `returns` **{Result\<Regex\>}**

<br>

## Options

The options are the library's options: every one carries a JavaScript value,
and the library's own comparisons (`=== true`, truthiness, `typeof`) decide
what it does with it. Every JSON value is a valid option value.

| **Option** | **Type** | **Default value** | **Description** |
| --- | --- | --- | --- |
| `basename`            | `boolean`      | `false`     | If set, then patterns without slashes will be matched against the basename of the path if it contains slashes.  For example, `a?b` would match the path `/xyz/123/acb`, but not `/xyz/acb/123`. |
| `bash`                | `boolean`      | `false`     | Follow bash matching rules more strictly - disallows backslashes as escape characters, and treats single stars as globstars (`**`). |
| `capture`             | `boolean`      | `undefined` | Return regex matches in supporting methods. |
| `contains`            | `boolean`      | `undefined` | Allows glob to match any part of the given string(s). |
| `debug`               | `boolean`      | `undefined` | Debug regular expressions when an error is thrown. The command does not pass this option on. |
| `dot`                 | `boolean`      | `false`     | Enable dotfile matching. By default, dotfiles are ignored unless a `.` is explicitly defined in the pattern, or `options.dot` is true |
| `expandRange`         | `function`     | `undefined` | Custom function for expanding ranges in brace patterns, such as `{a..z}`. The function receives the range values as two arguments, and it must return a string to be used in the generated regex. It's recommended that returned strings be wrapped in parentheses. |
| `fastpaths`           | `boolean`      | `true`      | To speed up processing, full parsing is skipped for a handful common glob patterns. Disable this behavior by setting this option to `false`. |
| `flags`               | `string`      | `undefined` | Regex flags to use in the generated regex. If defined, the `nocase` option will be overridden. |
| `format`              | `function` | `undefined` | Custom function for formatting the returned string. This is useful for removing leading slashes, converting Windows paths to Posix paths, etc. |
| `ignore`              | `array\|string` | `undefined` | One or more glob patterns for excluding strings that should not be matched from the result. |
| `keepQuotes`          | `boolean`      | `false`     | Retain quotes in the generated regex, since quotes may also be used as an alternative to backslashes.  |
| `literalBrackets`     | `boolean`      | `undefined` | When `true`, brackets in the glob pattern will be escaped so that only literal brackets will be matched. |
| `matchBase`           | `boolean`      | `false`     | Alias for `basename` |
| `maxLength`           | `number`      | `65536`     | Limit the max length of the input string. An error is thrown if the input string is longer than this value. |
| `maxExtglobRecursion` | `number\|boolean` | `0` | Limit nested quantified extglobs and other risky repeated extglob forms. When the limit is exceeded, the extglob is treated as a literal string instead of being compiled to regex. Set to `false` to disable this safeguard. |
| `nobrace`             | `boolean`      | `false`     | Disable brace matching, so that `{a,b}` and `{1..3}` would be treated as literal characters. |
| `nobracket`           | `boolean`      | `undefined` | Disable matching with regex brackets. |
| `nocase`              | `boolean`      | `false`     | Make matching case-insensitive. Equivalent to the regex `i` flag. Note that this option is overridden by the `flags` option. |
| `noext`               | `boolean`      | `false`     | Alias for `noextglob` |
| `noextglob`           | `boolean`      | `false`     | Disable support for matching with extglobs (like `+(a\|b)`) |
| `noglobstar`          | `boolean`      | `false`     | Disable support for matching nested directories with globstars (`**`) |
| `nonegate`            | `boolean`      | `false`     | Disable support for negating with leading `!` |
| `noparen`             | `boolean`      | `false`     | Disable support for matching with parentheses (like `(|a)`). |
| `onIgnore`            | `function` | `undefined` | Function to be called on ignored items. |
| `onMatch`             | `function` | `undefined` | Function to be called on matched items. |
| `onResult`            | `function` | `undefined` | Function to be called on all items, regardless of whether or not they are matched or ignored. |
| `parts`               | `boolean`      | `false`     | When `true`, the scan result will include an array of strings representing each path "segment" in the scanned glob pattern. |
| `posix`               | `boolean`      | `false`     | Support POSIX character classes ("posix brackets"). |
| `prepend`             | `string`      | `undefined` | String to prepend to the generated regex used for matching. |
| `regex`               | `boolean`      | `false`     | Use regular expression rules for `+` (instead of matching literal `+`), and for stars that follow closing parentheses or brackets (as in `)*` and `]*`). |
| `scanToEnd`           | `boolean`      | `false`     | When `true`, the scan's index stops at the end of the pattern instead of at the first path separator. |
| `strictBrackets`      | `boolean`      | `undefined` | Throw an error if brackets, braces, or parens are imbalanced. |
| `strictSlashes`       | `boolean`      | `undefined` | When true, picomatch won't match trailing slashes with single stars. |
| `tokens`              | `boolean`      | `false`     | When `true`, the returned object will include an array of tokens (objects), representing each path "segment" in the scanned glob pattern. |
| `unescape`            | `boolean`      | `undefined` | Remove backslashes preceding escaped characters in the glob pattern. By default, backslashes are retained. |
| `windows`             | `boolean`      | `false`     | Also accept backslashes as the path separator. |

<br>

## Globbing features

### Basic globbing

| **Pattern** | **Description** |
| --- | --- |
| `*` | Matches zero or more characters, excluding path separators |
| `**` | Matches zero or more directories and subdirectories searching for matches. |
| `?` | Matches zero or one characters, excluding path separators |
| `[abc]` | Matches any of the characters in the bracket |
| `[a-z]` | Matches a character range. Only supports ASCII letters and digits. Ranges cannot be negated with `!` or `^` (use [brackets](#brackets) instead) |
| `{a,b}` | Matches a choice of patterns, supporting nested braces and ranges |
| `+` | Supported as a literal, or, with `options.regex`, as a quantifier |
| `$` | Supported as a literal or, with `options.regex`, as an anchor |
| `\(a\|b)` | Escaped parentheses and pipes are treated as literals |

### Advanced globbing

| **Pattern** | **Description** |
| --- | --- |
| `!(abc)` | Matches everything except `abc` |
| `!(a\|b)` | Matches everything except `a` or `b` |
| `?(a\|b)` | Matches zero or one of `a` or `b` |
| `+(a\|b)` | Matches one or more of `a` or `b` |
| `*(a\|b)` | Matches zero or more of `a` or `b` |
| `@(a\|b)` | Matches `a` or `b` exactly once |
| `**/a` | Matches `a` in any directory |
| `a/**/b` | Matches `b` in any subdirectory of `a` |
| `a/**` | Matches everything in `a` and `a` itself |

### Braces

Braces are expanded to create a regular expression:

```rust
use picomatch::glob::options::Options;
use picomatch::glob;
use picomatch::js::{Js, Value};

let options = Options::default();
let pattern = Value::String("a/{x,y,z}/b".to_js());
let mut matcher = glob::picomatch::picomatch(&pattern, &options).unwrap();

let mut events = Vec::new();
let input = "a/y/b".to_js();
assert!(matcher.call(&input, &options, &mut events).unwrap().is_match());
```

### Matching special characters as literals

Escape special characters with a backslash or wrap them in quotes:

```rust
use picomatch::glob::options::Options;
use picomatch::glob;
use picomatch::js::{Js, Value};

let options = Options::default();
let pattern = Value::String(r"\*test*".to_js());
let mut matcher = glob::picomatch::picomatch(&pattern, &options).unwrap();

let mut events = Vec::new();
let input = "*test*.js".to_js();
assert!(matcher.call(&input, &options, &mut events).unwrap().is_match());
```

<br>

## About

**Contributing**

Pull requests and stars are always welcome. For bugs and feature requests, [please create an issue](https://github.com/micromatch/picomatch/issues/new/choose).

**Author**

[Jon Schlinkert](https://github.com/jonschlinkert)

**License**

Copyright (c) 2017-present, Jon Schlinkert.
Released under the [MIT License](LICENSE).
