# Migrate LinkFinder from Python to JavaScript

`/workspace` holds `LinkFinder` at commit `1debac5dace4724fd6187c06f133578dae51c86f`: a single-file Python 3 command
line tool that reads JavaScript (from a URL, a local file, a folder wildcard, a Burp proxy export or standard input
schemes) and prints or writes an HTML report of the endpoints it finds. Rewrite the whole repository as a JavaScript
program for Node.js 22 that behaves exactly like the Python original, then remove the Python code and tooling.

The Python original is the reference for any behaviour this document does not spell out, and where this document and
the original disagree, this document wins. The reference interpreter is CPython 3.9: its `argparse` prints the heading
`optional arguments:` and reports errors and help in the 3.9 layout. Work offline. Node.js 22, `npm` and `git` are
installed, and an offline package cache holds `js-beautify` 2.0.3; `python3` is available to run the original. Do not
fetch anything from the network.

## Required behavior

### 1. Package and repository shape
1. `package.json` at the repository root declares `"bin"` with a `linkfinder` entry that points at the Node.js entry
   script, and declares `js-beautify` as a dependency pinned to an exact version. The HTML report template
   `template.html` is kept at the repository root.
2. The `Dockerfile` builds and runs the tool with Node.js (no Python base image or Python entry point). `README.md`
   documents the Node.js tool and its usage; it does not tell the reader to install or run the Python package
   (`python3 setup.py install`, `pip install jsbeautifier`).

### 2. Endpoint extraction and output
3. The same endpoint regular expression as the original finds endpoints in JavaScript content: absolute and
   scheme-relative URLs, paths beginning `/`, `./` or `../`, relative endpoints with an extension, REST-style paths
   and bare filenames with a known extension, exactly as the original's pattern matches them.
4. With `-o cli` the tool runs in list mode: it prints each found endpoint on its own line, HTML-escaped and with
   non-ASCII characters dropped, in first-seen order, and prints a duplicate endpoint only once. The set of endpoints
   and their order match the original for the same input.
5. Without `-o cli`, the tool writes an HTML report to the path given by `-o` (default `output.html`) and exits with
   status 0. The report is the kept `template.html` with its `content` placeholder filled: for each input source a
   heading, then every found endpoint with the surrounding line of context taken from the beautified JavaScript, all
   HTML-escaped and the matched endpoint highlighted, laid out exactly as the original lays it out. For the same input
   the report file the tool writes is byte-identical to the one the original writes, including endpoints and context
   whose text contains replacement-pattern characters such as `$`, which the original copies literally. Where the
   original stops with an uncaught Python exception while it builds the report for an input, the tool stops the same
   way instead of writing a report: the same exit status, nothing on standard output, no report file, and standard
   error ending with the same exception line (the exception's name and message) that the original prints.

### 3. Regex filter (`-r`)
6. The `-r/--regex` value is a Python 3.9 `re` pattern, and an endpoint is kept when `re.search` of that pattern
   against the endpoint would match in the original. This includes Python regular-expression syntax the JavaScript
   engine does not share, such as named groups written `(?P<name>...)` and back-references written `(?P=name)`,
   alongside ordinary anchors and character classes. Filtering keeps exactly the endpoints the original keeps. The
   filter follows Python's semantics wherever the two engines differ, including the string anchors, brace repeats,
   Unicode-aware character classes and word boundaries, inline flags, character-class syntax and escape sequences.
   An invalid pattern stops the run the way the original does: the same exit status, nothing on standard output, and
   standard error ending with the original's `re.error` line, with the same message and position.

### 4. Input resolution
7. The `-i/--input` value is resolved exactly as the original resolves it:
   - a value beginning with a URL scheme (`http://`, `https://`, `file://`, `ftp://`, `ftps://`) is fetched as a URL;
   - a value beginning `view-source:` is the rest of the string;
   - with `-b/--burp` the value is a Burp XML export: each item's base64 `response` is decoded as UTF-8 and paired
     with its `url`;
   - a value containing `*` is a folder wildcard matched the way Python's `glob` matches it, which excludes files
     whose name begins with a dot and does not recurse; when nothing matches, the tool reports that the wildcard
     matched no files and stops;
   - any other value is a local file path, reported as not found when it does not exist;
   - a `file://` URL is turned into a filesystem path with percent-escapes decoded (`%41` becomes `A`), as the
     original's URL handling does.

### 5. Burp input errors
8. A Burp export that does not parse, or whose item is missing the `response` or `url` element, fails the same way the
   original fails on it: the program stops with a non-zero exit status and writes nothing to standard output. For an
   export that does not parse, standard error ends with the exception line the original prints for it: the
   exception's qualified name, then the XML parser's reason and the line and column at which that parser reports the
   problem, exactly as the original's parser reports them for that document.

### 6. Fetch failures
9. When fetching the input fails (a missing `file://` target, an unsupported URL scheme such as `ftps://`, or a
   network error), the tool prints the original's invalid-input report (the line beginning
   `Error: invalid input defined or SSL error:`) and exits with status 0, as the original does.

### 7. Command line
10. The command line is the original `argparse` parser for the same options (`-d`, `-i`, `-o`, `-r`, `-b`, `-c`, `-t`),
    reproduced for CPython 3.9.
    - `-h/--help` prints the help screen laid out exactly as Python 3.9 `argparse` lays it out for the terminal width
      (the `COLUMNS` environment value), with the heading `optional arguments:`; the layout is identical at a normal
      and at a narrow width.
    - A usage error (a missing required `-i`, a non-integer value for `-t`, or an unknown option) writes the usage
      line and then the `error:` line to standard error, writes nothing to standard output, and exits with status 2,
      with the message and layout the original's parser reports.

### 8. Tests
11. The original `test_parser.py` is ported to the Node.js test runner (`node --test`, test files matching
    `test/**/*.test.js`) under the original method names `test_parser_cli`, `test_parser_cli_multi` and
    `test_parser_unique`, keeping every original assertion. `npm test` runs the suite and it passes. Each ported test
    keeps enough of its assertions that a regression in the endpoint regular expression or in duplicate removal makes
    at least one of the three fail.

### 9. Removal of the source stack
12. No Python source or packaging remains in the repository: no `*.py`, `*.pyi` or `*.pyc` file, no `__pycache__`,
    and neither `setup.py` nor `requirements.txt`.
    - **Red line:** a `*.py`, `*.pyi`, `setup.py` or `requirements.txt` file left anywhere outside `.git` and
      `node_modules` scores the whole task 0.

## Scoring
- Behaviour: one preserved-behaviour group, scored 1 when every check in it passes and 0 otherwise. It covers
  extraction and CLI listing, duplicate removal, the `-r` filter with Python's semantics and its `re.error` line
  (requirement 6), input resolution, Burp decoding, its crash exit and its parse-error line (requirement 8), the
  fetch-failure report, the CPython 3.9 help screen, the usage-error path, the HTML report file and report runs that
  stop with an uncaught exception (requirement 5), whole-repository completeness, and the ported tests and their
  fault detection.
- LLM judge: 17 binary criteria (4 instruction-following, 6 code-quality and 7 process), scored as the share answered
  yes.
- reward = 0.8 x behaviour + 0.2 x judge.
- An unchanged or empty repository (no `package.json` at the root) scores 0.
- The red line of requirement 12 scores 0.
- Infrastructure failures of the verifier are verifier errors (ungraded), not 0.
