<h1 align="center">Picomatch</h1>

<p align="center">
<strong>Blazing fast and accurate glob matcher, written in Rust.</strong></br>
<em>No dependencies and full support for standard and extended Bash glob features, including braces, extglobs, POSIX brackets, and regular expressions.</em>
</p>

## Why picomatch?

* **Lightweight** - No dependencies, only the Rust standard library.
* **Minimal** - Tiny API surface. The main entry point takes a glob pattern and answers a matcher.
* **Performant** - Keep the matcher around to speed up repeat matching (like when watching files).
* **Accurate matching** - Using wildcards (`*` and `?`), globstars (`**`) for nested directories,
  [advanced globbing](#advanced-globbing) with extglobs, braces, and POSIX brackets, and support for
  escaping special characters with `\` or quotes.
* **Well tested** - Thousands of unit tests, ported from the JavaScript library this crate comes from.

## Table of Contents

- [Install](#install)
- [Usage](#usage)
- [API](#api)
- [The picomatch command](#the-picomatch-command)
- [Options](#options)
  * [Picomatch options](#picomatch-options)
  * [Scan options](#scan-options)
- [Globbing features](#globbing-features)
  * [Basic globbing](#basic-globbing)
  * [Advanced globbing](#advanced-globbing)
  * [Braces](#braces)
  * [Matching special characters as literals](#matching-special-characters-as-literals)
- [JavaScript semantics](#javascript-semantics)
- [Development](#development)
- [About](#about)

## Install

With [Cargo](https://doc.rust-lang.org/cargo/):

```sh
cargo add picomatch
```

## Usage

Strings are JavaScript strings, sequences of UTF-16 code units: `js` makes one out of a Rust string
slice, and `to_utf8` turns one back.

```rust
use picomatch::js::string::js;
use picomatch::matcher::Patterns;
use picomatch::Options;

let pattern = Patterns::One(js("*.js"));
let mut is_match = picomatch::matcher(&pattern, &Options::default()).unwrap();

assert!(!is_match.is_match(&js("abcd")).unwrap());
assert!(is_match.is_match(&js("a.js")).unwrap());
assert!(!is_match.is_match(&js("a.md")).unwrap());
assert!(!is_match.is_match(&js("a/b.js")).unwrap());
```

A matcher may be built from more than one pattern, and answers true when any of them matches:

```rust
use picomatch::js::string::js;
use picomatch::matcher::Patterns;
use picomatch::Options;

let patterns = Patterns::Many(vec![Patterns::One(js("b.*")), Patterns::One(js("*.a"))]);
let mut is_match = picomatch::matcher(&patterns, &Options::default()).unwrap();

assert!(is_match.is_match(&js("a.a")).unwrap());
```

## API

| **Item** | **Description** |
| --- | --- |
| `picomatch::matcher(patterns, options)` | A matcher over one or more glob patterns. Call `is_match` for an answer, or `match_result` for the result object. |
| `matcher::is_match(input, patterns, options)` | True when **any** of the given patterns matches the input. |
| `matcher::test(input, regex, options, glob, posix)` | Tests one input against a compiled pattern, as the matcher does. |
| `matcher::match_base(input, glob, options)` | Matches the basename of a path. |
| `matcher::make_re(glob, options)` | The regular expression a glob compiles to. |
| `matcher::make_re_source(glob, options)` | The source of that regular expression. |
| `matcher::compile_re(state, options)` | The regular expression the state of a parse compiles to. |
| `matcher::to_regex(source, options)` | A regular expression from a source string. A source the dialect rejects answers a pattern that never matches. |
| `matcher::parse_glob(pattern, options)` | The tokens and the regular expression source of a glob. |
| `picomatch::scan(input, options)` | Splits a glob into its leading non glob part and its pattern. |

Every operation that can fail answers a `Result` with an `Error` that carries the name and the
message of the error the JavaScript library throws.

## The picomatch command

The crate also builds a `picomatch` command that answers JSON lines requests: it reads standard
input as UTF-8, treats every non-empty line as one request, and writes one JSON response line per
request, in order. Its exit status is 0 when every request succeeded, 1 when at least one response
was an error, and 2 for a usage error.

```sh
$ echo '{"op":"isMatch","patterns":"*.js","inputs":["a.js","a.md"]}' | picomatch
{"results":[true,false]}
```

| **Request** | **Response** |
| --- | --- |
| `{"op":"isMatch","patterns":P,"inputs":[...]}` | `{"results":[true,false,...]}` |
| `{"op":"match","patterns":P,"inputs":[...]}` | `results` holds `isMatch`, `output` and `match` for every input |
| `{"op":"test","glob":G,"inputs":[...]}` | one regular expression, tested against every input |
| `{"op":"matchBase","glob":G,"input":S}` | `{"result":true}` |
| `{"op":"scan","input":S}` | the state of the scan |
| `{"op":"parse","pattern":P}` | the tokens and the counters of the parse |
| `{"op":"toRegex","source":S,"inputs":[...]}` | the match of the regular expression for every input |

Every request may also carry `"options"`, an object of the options below, and `"events"`, which adds
the calls of the `onResult`, `onIgnore` and `onMatch` callbacks to the response. A request that
fails answers `{"error":{"name":NAME,"message":MESSAGE}}`.

## Options

### Picomatch options

The options keep the values they are given: the library tests some of them for being exactly `true`
and others for being truthy, the way the JavaScript library does.

| **Option** | **Type** | **Default value** | **Description** |
| --- | --- | --- | --- |
| `basename`            | `boolean`      | `false`     | If set, then patterns without slashes will be matched against the basename of the path if it contains slashes.  For example, `a?b` would match the path `/xyz/123/acb`, but not `/xyz/acb/123`. |
| `bash`                | `boolean`      | `false`     | Follow bash matching rules more strictly - disallows backslashes as escape characters, and treats single stars as globstars (`**`). |
| `capture`             | `boolean`      | `undefined` | Return regex matches in supporting methods. |
| `contains`            | `boolean`      | `undefined` | Allows glob to match any part of the given string(s). |
| `dot`                 | `boolean`      | `false`     | Enable dotfile matching. By default, dotfiles are ignored unless a `.` is explicitly defined in the pattern, or `options.dot` is true. |
| `expandRange`         | `function`     | `undefined` | How to expand the ranges of a brace pattern, such as `{a..z}`: `group` for `([a-z])` and `alternate` for `(a\|z)`. |
| `fastpaths`           | `boolean`      | `true`      | To speed up processing, full parsing is skipped for a handful common glob patterns. Disable this behavior by setting this option to `false`. |
| `flags`               | `string`       | `undefined` | Regex flags to use in the generated regex. If defined, the `nocase` option will be overridden. |
| `format`              | `function`     | `undefined` | How to format the string before matching it: `slashes` turns backslashes into slashes and strips a leading `./`, `lower` lowercases it. |
| `ignore`              | `array\|string` | `undefined` | One or more glob patterns for excluding strings that should not be matched from the result. |
| `keepQuotes`          | `boolean`      | `false`     | Retain quotes in the generated regex, since quotes may also be used as an alternative to backslashes. |
| `literalBrackets`     | `boolean`      | `undefined` | When `true`, brackets in the glob pattern will be escaped so that only literal brackets will be matched. |
| `matchBase`           | `boolean`      | `false`     | Alias for `basename`. |
| `maxLength`           | `number`       | `65536`     | Limit the max length of the input string. An error is thrown if the input string is longer than this value. |
| `maxExtglobRecursion` | `number\|boolean` | `0` | Limit nested quantified extglobs and other risky repeated extglob forms. When the limit is exceeded, the extglob is treated as a literal string instead of being compiled to regex. Set to `false` to disable this safeguard. |
| `nobrace`             | `boolean`      | `false`     | Disable brace matching, so that `{a,b}` and `{1..3}` would be treated as literal characters. |
| `nobracket`           | `boolean`      | `undefined` | Disable matching with regex brackets. |
| `nocase`              | `boolean`      | `false`     | Make matching case-insensitive. Equivalent to the regex `i` flag. Note that this option is overridden by the `flags` option. |
| `noext`               | `boolean`      | `false`     | Alias for `noextglob`. |
| `noextglob`           | `boolean`      | `false`     | Disable support for matching with extglobs (like `+(a\|b)`). |
| `noglobstar`          | `boolean`      | `false`     | Disable support for matching nested directories with globstars (`**`). |
| `nonegate`            | `boolean`      | `false`     | Disable support for negating with leading `!`. |
| `onIgnore`            | `function`     | `undefined` | Called on ignored items. |
| `onMatch`             | `function`     | `undefined` | Called on matched items. |
| `onResult`            | `function`     | `undefined` | Called on all items, regardless of whether or not they are matched or ignored. |
| `posix`               | `boolean`      | `false`     | Support POSIX character classes ("posix brackets"). |
| `prepend`             | `string`       | `undefined` | String to prepend to the generated regex used for matching. |
| `regex`               | `boolean`      | `false`     | Use regular expression rules for `+` (instead of matching literal `+`), and for stars that follow closing parentheses or brackets (as in `)*` and `]*`). |
| `strictBrackets`      | `boolean`      | `undefined` | Throw an error if brackets, braces, or parens are imbalanced. |
| `strictSlashes`       | `boolean`      | `undefined` | When true, picomatch won't match trailing slashes with single stars. |
| `unescape`            | `boolean`      | `undefined` | Remove backslashes preceding escaped characters in the glob pattern. By default, backslashes are retained. |
| `windows`             | `boolean`      | `false`     | Also accept backslashes as the path separator. |

### Scan options

In addition to the main picomatch options, the following options may also be used with `scan`.

| **Option** | **Type** | **Default value** | **Description** |
| --- | --- | --- | --- |
| `tokens` | `boolean` | `false` | When `true`, the state will include an array of tokens, representing each path "segment" in the scanned glob pattern. |
| `parts` | `boolean` | `false` | When `true`, the state will include an array of strings representing each path "segment" in the scanned glob pattern. This is automatically enabled when `options.tokens` is true. |
| `scanToEnd` | `boolean` | `false` | When `true`, the scan does not stop at the first glob character. |

```sh
$ echo '{"op":"scan","input":"!./foo/*.js","options":{"tokens":true}}' | picomatch
{"prefix":"!./","input":"!./foo/*.js","start":3,"base":"foo","glob":"*.js","isBrace":false,
 "isBracket":false,"isGlob":true,"isExtglob":false,"isGlobstar":false,"negated":true,
 "negatedExtglob":false,"maxDepth":2,"tokens":[{"value":"!./","depth":0,"isGlob":false,
 "negated":true,"isPrefix":true},{"value":"foo","depth":1,"isGlob":false},{"value":"*.js",
 "depth":1,"isGlob":true}],"slashes":[2,6],"parts":["foo","*.js"]}
```

## Globbing features

### Basic globbing

| **Character** | **Description** |
| --- | --- |
| `*` | Matches any character zero or more times, excluding path separators. Does _not match_ path separators or hidden files or directories ("dotfiles"), unless explicitly enabled by setting the `dot` option to `true`. |
| `**` | Matches any character zero or more times, including path separators. Note that `**` will only match path separators (`/`, and `\\` with the `windows` option) when they are the only characters in a path segment. Thus, `foo**/bar` is equivalent to `foo*/bar`, and `foo/a**b/bar` is equivalent to `foo/a*b/bar`, and _more than two_ consecutive stars in a glob path segment are regarded as _a single star_. Thus, `foo/***/bar` is equivalent to `foo/*/bar`. |
| `?` | Matches any character excluding path separators one time. Does _not match_ path separators or leading dots. |
| `[abc]` | Matches any characters inside the brackets. For example, `[abc]` would match the characters `a`, `b` or `c`, and nothing else. |

#### Matching behavior vs. Bash

Picomatch's matching features and expected results in unit tests are based on Bash's unit tests and
the Bash 4.3 specification, with the following exceptions:

* Bash will match `foo/bar/baz` with `*`. Picomatch only matches nested directories with `**`.
* Bash greedily matches with negated extglobs. For example, Bash 4.3 says that `!(foo)*` should
  match `foo` and `foobar`, since the trailing `*` backtracks to match the preceding pattern. This
  is very memory-inefficient, and IMHO, also incorrect. Picomatch would return `false` for both
  `foo` and `foobar`.

### Advanced globbing

#### Extglobs

| **Pattern** | **Description** |
| --- | --- |
| `@(pattern)` | Match _only one_ consecutive occurrence of `pattern` |
| `*(pattern)` | Match _zero or more_ consecutive occurrences of `pattern` |
| `+(pattern)` | Match _one or more_ consecutive occurrences of `pattern` |
| `?(pattern)` | Match _zero or **one**_ consecutive occurrences of `pattern` |
| `!(pattern)` | Match _anything but_ `pattern` |

```sh
# *(pattern) matches ZERO or more of "pattern"
$ echo '{"op":"isMatch","patterns":"a*(z)","inputs":["a","az","azzz"]}' | picomatch
{"results":[true,true,true]}

# +(pattern) matches ONE or more of "pattern"
$ echo '{"op":"isMatch","patterns":"a+(z)","inputs":["a","az","azzz"]}' | picomatch
{"results":[false,true,true]}

# nested extglobs are supported
$ echo '{"op":"isMatch","patterns":"!(!(foo)).!(!(bar))","inputs":["foo.bar"]}' | picomatch
{"results":[true]}

# risky quantified extglobs are treated literally by default, and the limit can be raised
$ echo '{"op":"isMatch","patterns":"+(+(a))","inputs":["aaa"],"options":{"maxExtglobRecursion":1}}' | picomatch
{"results":[true]}
```

#### POSIX brackets

POSIX classes are disabled by default. Enable this feature by setting the `posix` option to true.
The following named POSIX bracket expressions are supported:

* `[:alnum:]` - Alphanumeric characters, equivalent to `[a-zA-Z0-9]`.
* `[:alpha:]` - Alphabetical characters, equivalent to `[a-zA-Z]`.
* `[:ascii:]` - ASCII characters, equivalent to `[\x00-\x7F]`.
* `[:blank:]` - Space and tab characters, equivalent to `[ \t]`.
* `[:cntrl:]` - Control characters, equivalent to `[\x00-\x1F\x7F]`.
* `[:digit:]` - Numerical digits, equivalent to `[0-9]`.
* `[:graph:]` - Graph characters, equivalent to `[\x21-\x7E]`.
* `[:lower:]` - Lowercase letters, equivalent to `[a-z]`.
* `[:print:]` - Print characters, equivalent to `[\x20-\x7E ]`.
* `[:punct:]` - Punctuation and symbols.
* `[:space:]` - Extended space characters, equivalent to `[ \t\r\n\v\f]`.
* `[:upper:]` - Uppercase letters, equivalent to `[A-Z]`.
* `[:word:]` -  Word characters (letters, numbers and underscores), equivalent to `[A-Za-z0-9_]`.
* `[:xdigit:]` - Hexadecimal digits, equivalent to `[A-Fa-f0-9]`.

See the [Bash Reference Manual](https://www.gnu.org/software/bash/manual/html_node/Pattern-Matching.html)
for more information.

### Braces

Picomatch only does
[brace expansion](https://www.gnu.org/software/bash/manual/html_node/Brace-Expansion.html) of
comma-delimited lists (e.g. `a/{b,c}/d`).

### Matching special characters as literals

If you wish to match the following special characters in a filepath, and you want to use these
characters in your glob pattern, they must be escaped with backslashes or quotes: ``$^*+?()[]``.

## JavaScript semantics

This crate is a port of the JavaScript library, and it keeps the behaviour of the JavaScript
runtime the library was written against:

* strings are sequences of UTF-16 code units, lone surrogates included, and `?`, `[^/]`, lengths
  and indices count code units;
* a glob compiles to a regular expression of the dialect of JavaScript's `RegExp` without the `u`
  flag, Annex B syntax included, which `picomatch::regex` implements: the pattern grammar, the
  backtracking order of the specification and its case folding;
* the options keep the values they are given, with the truthiness of JavaScript;
* the command reads and writes JSON the way `JSON.parse` and `JSON.stringify` do, down to the
  messages of a syntax error and the way a number is printed.

## Development

```sh
cargo build --release   # the library and the picomatch command
cargo test              # the unit tests and the ported test suite
cargo fmt --check       # the formatting
cargo clippy --all-targets
```

## About

### Author

**Jon Schlinkert**

* [GitHub Profile](https://github.com/jonschlinkert)
* [LinkedIn Profile](https://linkedin.com/in/jonschlinkert)

### License

Copyright © 2017-present, [Jon Schlinkert](https://github.com/jonschlinkert).
Released under the [MIT License](LICENSE).
