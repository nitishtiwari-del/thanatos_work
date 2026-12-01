# jsdiff

A text differencing library and command line tool, written in Rust.

Based on the algorithm proposed in
["An O(ND) Difference Algorithm and its Variations" (Myers, 1986)](http://www.xmailserver.org/diff2.pdf),
and a port of [jsdiff](https://github.com/kpdecker/jsdiff), whose behaviour — including the exact
edit scripts it chooses among equally short ones, its JavaScript string and regular expression
semantics, and its error messages — it reproduces.

## Installation

```bash
cargo install --path .
```

This builds the `jsdiff` command and installs it. The library is available as the crate `jsdiff`
for use from Rust code.

## Getting started

### The `jsdiff` command

The command takes no arguments. It reads JSON requests from standard input, one per line, and
writes one JSON response per line to standard output:

```bash
$ jsdiff < requests.jsonl
{"changes":[{"count":1,"added":false,"removed":false,"value":"New "},...]}
```

A request is a JSON object with an `op` member naming the operation and the members that
operation reads:

```json
{"op": "diffLines", "old": "line\nold value\nline", "new": "line\nnew value\nline"}
```

Any other command line argument is a usage error: the usage text on standard error, nothing on
standard output, exit status 2. A request that fails — a line that is not JSON, an invalid
request, or an error the library throws — gets the response
`{"error": {"name": ..., "message": ...}}` and makes the command exit with status 1 once every
request has been answered.

### Usage from Rust

jsdiff's diff functions all take an old text and a new text and perform three steps:

1. Split both texts into arrays of "tokens". What constitutes a token varies; in `diff_chars`,
   each character is a token, while in `diff_lines`, each line is a token.

2. Find the smallest set of single-token *insertions* and *deletions* needed to transform the
   first array of tokens into the second.

   This step depends upon having some notion of a token from the old array being "equal" to one
   from the new array, and this notion of equality affects the results. For instance, by default
   `diffChars("Foo", "FOOD")` will require two deletions (`o`, `o`) and three insertions (`O`, `O`,
   `D`), but with `ignoreCase` set `o` and `O` are considered equal and only one insertion (of a
   `D`) is needed.

3. Return a vector representing the transformation computed in the previous step as a series of
   [change objects](#change-objects). The vector is ordered from the start of the input to the
   end, and each change object represents *inserting* one or more tokens, *deleting* one or more
   tokens, or *keeping* one or more tokens.

```rust
use jsdiff::{diff_chars, diff::Options};

let changes = diff_chars(
    &"New Value.".into(),
    &"New ValueMoreData.".into(),
    &Options::new(None),
).unwrap().unwrap();
for change in changes {
    println!("{:?}", change);
}
```

Because the library reproduces JavaScript semantics, strings are sequences of UTF-16 code units
(the `JsString` type), values are `JsValue`s, and options keep the JavaScript values the caller
passed, so that they can be tested with truthiness and converted as JavaScript converts them.

## API

* `diff_chars(old, new, options)` - diffs two blocks of text, treating each character as a token.
    ("Characters" here means Unicode code points.)
* `diff_words(old, new, options)` - diffs two blocks of text, treating each word and each
    punctuation mark as a token. Whitespace is ignored when computing the diff (but preserved as
    far as possible in the final change objects).
* `diff_words_with_space(old, new, options)` - the same, but treating whitespace runs as tokens.
* `diff_lines(old, new, options)` - diffs two blocks of text, treating each line as a token.
* `diff_trimmed_lines(old, new, options)` - the same, but ignoring leading and trailing
    whitespace when comparing lines.
* `diff_sentences(old, new, options)` - diffs two blocks of text, treating each sentence as a
    token.
* `diff_css(old, new, options)` - diffs two blocks of text, treating each CSS token as a token.
* `diff_json(old, new, options)` - diffs two JSON values by canonicalising them and diffing their
    `JSON.stringify(value, null, '  ')` serialisations, line by line.
* `diff_arrays(old, new, options)` - diffs two arrays of values, treating equal values as equal
    tokens.
* `canonicalize(value)` - creates a deep copy of a JSON value with the object keys in canonical
    order: array-index keys first in ascending order, then the rest in enumeration order.
* `structured_patch(old_file_name, new_file_name, old, new, old_header, new_header, options)` -
    creates a structured patch (hunks of `@@`-prefixed, `-`/`+`/` `-prefixed lines).
* `create_two_files_patch(...)` and `create_patch(...)` - create a unified diff as text.
* `format_patch(patch, header_options)` - turns a structured patch (or an array of them) back into
    unified diff text.
* `parse_patch(patch)` - parses unified diff text (Git's extended headers included) into
    structured patches.
* `apply_patch(source, patch, options)` - applies a patch to text; `None` when a hunk does not fit.
* `apply_patches(patch, options, load)` - applies a multi-file patch, loading each file with the
    given closure.
* `reverse_patch(patch)` and `reverse_patches(patches)` - create the inverse of a patch, so that
    applying it to the new text yields the old text.
* `convert_changes_to_dmp(changes)` - converts change objects to the diff-match-patch format.
* `convert_changes_to_xml(changes)` - converts change objects to a human-readable XML form.

### Universal `options`

Certain options are read by *every* function that calculates a diff (including `diff_chars`,
`diff_lines` etc. as well as `structured_patch`, `create_patch`, and `create_two_files_patch`):

* `maxEditLength`: a number specifying the maximum edit distance to consider between the old and
    new texts. Use this to limit the computational cost of diffing large, very different texts by
    giving up early if the cost will be huge. The functions return `None` (and the command answers
    `null`) when the max edit length was reached.
* `oneChangePerToken`: if true, the change objects returned contain one change object per token
    (e.g. one per line for `diff_lines`), instead of runs of consecutive tokens that are all
    added / all removed / all conserved being combined into a single change object.

The functions for the line diff also read `ignoreCase`, `ignoreWhitespace`, `ignoreNewlineAtEof`,
`newlineIsToken` and `stripTrailingCr`; see the source for the exact semantics, which follow
jsdiff. Note that `newlineIsToken` may not be used with the patch-generation functions.

### Change objects

Many of the functions above return change objects. These consist of the following fields:

* `value`: the concatenated content of all the tokens represented by this change object - i.e.
    generally the text that is either added, deleted, or common, as a single string. In cases where
    tokens are considered common but are non-identical (e.g. because an option like `ignoreCase`
    was used), the value from the *new* string is provided here.
* `added`: true if the value was inserted into the new string, otherwise false
* `removed`: true if the value was removed from the old string, otherwise false
* `count`: how many tokens (e.g. chars for `diff_chars`, lines for `diff_lines`) the value in the
    change object consists of

(Change objects where `added` and `removed` are both false represent content that is common to the
old and new strings.)

## Examples

Creating a patch and applying it through the command:

```bash
$ echo '{"op":"createPatch","fileName":"test","old":"line\nline\n","new":"line\nline2\n"}' | jsdiff
{"patch":"Index: test\n===================================================================\n--- test\n+++ test\n@@ -1,2 +1,2 @@\n line\n-line\n+line2\n"}
```

Parsing a patch, applying it to a file, and reversing it, all through the command:

```bash
$ printf '%s\n' \
  '{"op":"parsePatch","patch":"@@ -1 +1 @@\n-a\n+b\n"}' \
  '{"op":"applyPatch","source":"a\n","patch":"@@ -1 +1 @@\n-a\n+b\n"}' \
  '{"op":"reversePatch","patch":"@@ -1 +1 @@\n-a\n+b\n"}' \
  | jsdiff
```

## Compatibility

The library is a port of jsdiff v9.0.0, and reproduces its behaviour exactly, including its
pre-existing defects and the JavaScript semantics it relies upon (UTF-16 strings, JavaScript
regular expressions, `ToNumber` conversion of option values, and the property order of the JSON
values `diffJson` and `canonicalize` work on). This means the results it returns are the results
jsdiff returns on Node.js, not those a "cleaner" implementation might produce.

## License

See [LICENSE](https://github.com/kpdecker/jsdiff/blob/master/LICENSE).

## Deviations from the published Myers diff algorithm

jsdiff deviates from the published algorithm in a couple of ways that don't affect results but do
affect performance, and this port keeps both deviations, since they affect which shortest edit
script is found:

* jsdiff keeps track of the diff for each diagonal using a linked list of change objects for each
  diagonal, rather than the historical array of furthest-reaching D-paths on each diagonal
  contemplated on page 8 of Myers's paper.
* jsdiff skips considering diagonals where the furthest-reaching D-path would go off the edge of
  the edit graph. This dramatically reduces the time cost (from quadratic to linear) in cases
  where the new text just appends or truncates content at the end of the old text.
