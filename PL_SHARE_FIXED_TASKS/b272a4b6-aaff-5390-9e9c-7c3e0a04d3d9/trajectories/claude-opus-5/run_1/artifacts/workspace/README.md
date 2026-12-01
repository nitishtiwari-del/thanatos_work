# jsdiff

A text differencing library in Rust, ported from the JavaScript
[jsdiff](https://github.com/kpdecker/jsdiff) (version 9.0.0).

Based on the algorithm proposed in
["An O(ND) Difference Algorithm and its Variations" (Myers, 1986)](http://www.xmailserver.org/diff2.pdf).

The crate contains the diff engine and the diff functions for characters, words, lines, sentences,
CSS, JSON and arrays, the patch functions that create, format, parse, apply and reverse unified
diffs, the converters to the diff-match-patch and XML formats, and the `jsdiff` command that
answers JSON-lines requests with the results of all of them.

This is a faithful translation of the JavaScript original: the results, down to which of the
equally short edit scripts is chosen and how the change objects are grouped, are the same, and so
are the semantics the original rests on. See [JavaScript semantics](#javascript-semantics) below.

## Building

```bash
cargo build --release    # the library and the `jsdiff` command
cargo test               # the test suite
```

The crate has no dependencies.

## Getting started

jsdiff's diff functions all take an old text and a new text and perform three steps:

1. Split both texts into arrays of "tokens". What constitutes a token varies; in `diff_chars`,
   each character is a token, while in `diff_lines`, each line is a token.

2. Find the smallest set of single-token *insertions* and *deletions* needed to transform the first
   array of tokens into the second.

   This step depends upon having some notion of a token from the old array being "equal" to one
   from the new array, and this notion of equality affects the results. Usually two tokens are
   equal if they are the same text, but some of the diff functions use an alternative notion of
   equality or have options to configure it. For instance, by default `diff_chars("Foo", "FOOD")`
   will require two deletions (`o`, `o`) and three insertions (`O`, `O`, `D`), but with
   `ignoreCase` it will require just one insertion (of a `D`).

3. Return a list of [change objects](#change-objects) representing the transformation computed in
   the previous step. The list is ordered from the start of the input to the end, and each change
   object represents *inserting* one or more tokens, *deleting* one or more tokens, or *keeping*
   one or more tokens.

```rust
use jsdiff::diff::character::diff_chars;
use jsdiff::js::string::JsStr;
use jsdiff::options::Options;

let changes =
    diff_chars(&JsStr::from("beep boop"), &JsStr::from("beep boob blah"), &Options::new())
        .unwrap()  // the diff may fail, where the JavaScript original throws
        .unwrap(); // and may give up, when `maxEditLength` is reached
for change in &changes {
    let mark = if change.added {
        '+'
    } else if change.removed {
        '-'
    } else {
        ' '
    };
    println!("{mark}{}", change.value);
}
```

## API

### Diffs

Every diff function takes the two inputs and an [`Options`](src/options.rs) object, and returns
`Result<Option<Vec<Change<V>>>, JsError>`: `Err` for the errors the original throws, `Ok(None)`
where the original returns `undefined` because it gave up after `maxEditLength` edits, and
`Ok(Some(changes))` otherwise.

* `diff::character::diff_chars` - treats each character as a token. ("Characters" here means
  Unicode code points, as `Array.from` gives them.)

  Options: `ignoreCase`.

* `diff::word::diff_words` - treats each word and each punctuation mark as a token. Whitespace is
  ignored when computing the diff (but preserved as far as possible in the final change objects).

  Options: `ignoreCase`.

* `diff::word::diff_words_with_space` - treats each word, punctuation mark, newline, or run of
  (non-newline) whitespace as a token.

* `diff::line::diff_lines` - treats each line as a token.

  Options: `stripTrailingCr`, `newlineIsToken`, `ignoreNewlineAtEof`, `ignoreWhitespace`,
  `ignoreCase`.

* `diff::line::diff_trimmed_lines` - `diff_lines` with `ignoreWhitespace` turned on; kept for
  backwards compatibility with old versions of the library.

* `diff::sentence::diff_sentences` - treats each sentence, and the whitespace between each pair of
  sentences, as a token. The characters `.`, `!`, and `?`, when followed by whitespace, are treated
  as marking the end of a sentence.

* `diff::css::diff_css` - compares CSS tokens.

* `diff::json::diff_json` - diffs two JSON-serializable values by first serializing them to
  prettily-formatted JSON and then treating each line of the JSON as a token. Object properties are
  ordered alphabetically in the serialized JSON, so the order of properties in the values being
  compared doesn't affect the result.

  Options: `undefinedReplacement`.

* `diff::array::diff_arrays` - diffs two arrays of values, comparing each item for strict equality.

* `diff::json::canonicalize` - the key sorting `diff_json` applies before serializing.

All of them also take `oneChangePerToken` (one change object per token, instead of runs of
consecutive tokens being combined into one) and `maxEditLength` (give up beyond that many edits).

### Change objects

A [`Change<V>`](src/diff/base.rs) has:

* `count`: how many tokens the change object consists of,
* `added`: `true` if the value was inserted into the new string,
* `removed`: `true` if the value was removed from the old string,
* `value`: the content of all the tokens of the change object - a string for the text diffs, a list
  of values for `diff_arrays`. Where tokens are considered equal but are non-identical (e.g.
  because `ignoreCase` was used), the value from the *new* string is provided.

### Patches

* `patch::create::structured_patch` - computes a line diff of two texts and returns it as a
  [`Patch`](src/patch/mod.rs): the file names, the headers and a list of hunks.

  Options: `context` (how many lines of context each hunk has, 4 by default), `ignoreWhitespace`,
  `stripTrailingCr`, `maxEditLength`.

* `patch::create::format_patch`, `patch::create::format_patches` - serialize a patch, or an array
  of them, to unified diff format. Which headers are written is decided by the `HeaderOptions`
  argument; `INCLUDE_HEADERS`, `FILE_HEADERS_ONLY` and `OMIT_HEADERS` are the three usual choices.
  A patch with `isGit` set is formatted the way Git does, with a `diff --git` header and the
  extended headers its other members call for.

* `patch::create::create_two_files_patch`, `patch::create::create_patch` - `structured_patch`
  followed by `format_patch`, for two file names or for one.

* `patch::parse::parse_patch` - parses unified diff format, including Git's dialect of it, into a
  list of patches. A patch parsed from a Git diff may carry `isRename`, `isCopy`, `isCreate`,
  `isDelete`, `isBinary`, `oldMode` and `newMode` as well.

* `patch::apply::apply_patch` - applies a patch to a text, hunk by hunk, looking for the place
  where each hunk fits.

  Options: `fuzzFactor` (how many lines of context may mismatch, 0 by default),
  `autoConvertLineEndings` (convert the patch's line endings to the file's, on by default).

* `patch::apply::apply_patches` - applies the patches of a multi-file patch, loading and storing
  the files through a `PatchesHandler`.

* `patch::reverse::reverse_patch`, `patch::reverse::reverse_patches` - the patch that undoes the
  given patch.

* `patch::line_endings` - `unix_to_win`, `win_to_unix`, `is_unix` and `is_win` on patches.

### Converters

* `convert::dmp::convert_changes_to_dmp` - the format of Google's
  [diff-match-patch](https://github.com/google/diff-match-patch) library.
* `convert::xml::convert_changes_to_xml` - insertions in `<ins>`, deletions in `<del>`.

## The `jsdiff` command

The command takes no arguments, reads one JSON request per line of standard input and writes one
JSON response per line of standard output, in order. Its exit status is 0 when every request
succeeded, 1 when at least one response was an error, and 2 for a usage error.

```console
$ echo '{"op":"diffChars","old":"abc","new":"abd","format":"xml"}' | jsdiff
{"changes":"ab<del>c</del><ins>d</ins>"}
```

A request is an object with an `op` member naming the operation and the members that operation
reads; any other member is ignored, and an absent member counts as not given:

| `op`                  | reads                                                                          | answers |
| --------------------- | ------------------------------------------------------------------------------ | ------- |
| `diffChars`           | `old`, `new` (strings), `options`, `format`                                    | `{"changes": ...}` |
| `diffWords`           | the same                                                                       | `{"changes": ...}` |
| `diffWordsWithSpace`  | the same                                                                       | `{"changes": ...}` |
| `diffLines`           | the same                                                                       | `{"changes": ...}` |
| `diffTrimmedLines`    | the same                                                                       | `{"changes": ...}` |
| `diffSentences`       | the same                                                                       | `{"changes": ...}` |
| `diffCss`             | the same                                                                       | `{"changes": ...}` |
| `diffJson`            | `old`, `new` (any values), `options`, `format`                                 | `{"changes": ...}` |
| `diffArrays`          | `old`, `new` (arrays), `options`, `format`                                     | `{"changes": ...}` |
| `canonicalize`        | `value`                                                                        | `{"value": ...}` |
| `structuredPatch`     | `oldFileName`, `newFileName`, `old`, `new`, `oldHeader`, `newHeader`, `options` | `{"patch": ...}` |
| `createTwoFilesPatch` | the same                                                                       | `{"patch": text}` |
| `createPatch`         | `fileName`, `old`, `new`, `oldHeader`, `newHeader`, `options`                   | `{"patch": text}` |
| `formatPatch`         | `patch` (a patch or an array of them), `headerOptions`                         | `{"patch": text}` |
| `parsePatch`          | `patch` (string)                                                               | `{"patches": [...]}` |
| `applyPatch`          | `source` (string), `patch` (text, a patch or an array), `options`              | `{"result": text or false}` |
| `applyPatches`        | `patch` (text or an array of patches), `files`, `options`                      | `{"results": [...], "error": ...}` |
| `reversePatch`        | `patch` (text, a patch or an array)                                            | `{"patch": ...}` |

`format` is `changes` (the default), `dmp` or `xml`. `headerOptions` (also accepted as
`options.headerOptions`) is an object or one of the names `INCLUDE_HEADERS`, `FILE_HEADERS_ONLY`
and `OMIT_HEADERS`. `files` is an object whose members are the contents of the files
`applyPatches` patches, keyed by the old file name of each patch. `changes` is `null` for a diff
that gave up after `maxEditLength`.

A request that fails is answered with `{"error": {"name": ..., "message": ...}}`; the name is
`RequestError` for a malformed request, and otherwise the name of the error the library or the
runtime raised.

## JavaScript semantics

The library computes what the JavaScript original computes, which means it works with JavaScript's
notion of a string, a number and an object:

* strings are sequences of UTF-16 code units ([`js::string::JsStr`](src/js/string.rs)), so lengths,
  indices, slices and comparisons count code units and lone surrogates survive, while the
  character diff and the word tokenizers work on code points;
* the character classes are JavaScript's: `\s` is JavaScript white space and line terminators, and
  `\w` and `\d` are ASCII;
* `ignoreCase` lowercases with the Unicode default case conversion, the final sigma included;
* option values keep the JavaScript value they were given ([`options::Options`](src/options.rs)):
  the library tests them for truthiness and converts them with `ToNumber` where it does arithmetic,
  so hunk line counts are `f64`s that may be fractional, infinite or NaN, and are printed as
  JavaScript prints numbers;
* `diff_json` and `canonicalize` work on JavaScript values ([`js::value::Value`](src/js/value.rs)),
  enumerating array-index keys first, treating an assignment to `__proto__` as setting a prototype,
  and serializing with `JSON.stringify(value, null, '  ')`;
* quoted file names are encoded and decoded as `TextEncoder` and `TextDecoder` do;
* the command parses its requests as `JSON.parse` does and writes its responses as
  `JSON.stringify` does, including the wording of the syntax errors ([`js::json`](src/js/json.rs));
* the errors the library and the runtime raise keep their names and messages
  ([`js::error::JsError`](src/js/error.rs)).

Nothing in the crate panics or uses `unsafe`; every failure is a `Result`.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md).

## License

BSD-3-Clause, Kevin Decker. See [LICENSE](LICENSE).
