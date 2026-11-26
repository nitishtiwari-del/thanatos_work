# Migrate LinkFinder from Python to JavaScript

`/workspace` holds `LinkFinder` at commit `1debac5dace4724fd6187c06f133578dae51c86f`, a single-file Python 3 command line
tool that finds endpoints in JavaScript and lists them or writes an HTML report. Rewrite the whole repository as a
JavaScript program for Node.js 22 that behaves exactly like the original, including its errors and output formatting,
then remove the Python code and tooling.

The reference is the original running on CPython 3.9 with `jsbeautifier` 2.0.3, and it decides any behaviour this
document does not spell out; where this document and the original disagree, this document wins. Work offline. Node.js
22, `npm` and `git` are installed, and an offline package cache holds `js-beautify` 2.0.3. `python3` is installed so
you can run the original, but it is not version 3.9 and `jsbeautifier` is not installed for it. Do not fetch anything
from the network.

## Contract
- `package.json` at the repository root declares `"bin"` with a `linkfinder` entry pointing at the Node.js entry script,
  and declares `js-beautify` pinned to an exact version. The graded runs start that entry script with `node`, with the
  same options as the original (`-d`, `-i`, `-o`, `-r`, `-b`, `-c`, `-t`, `-h`) and `js-beautify` 2.0.3 available.
- `template.html` stays at the repository root. The `Dockerfile` builds and runs the tool with Node.js, with no Python
  base image or entry point. `README.md` documents the Node.js tool and does not tell the reader to install or run the
  Python package (`python3 setup.py install`, `pip install jsbeautifier`).
- `test_parser.py` is ported to the Node.js test runner (`node --test`, files matching `test/**/*.test.js`) under the
  original names `test_parser_cli`, `test_parser_cli_multi` and `test_parser_unique`, with every original assertion.
  `npm test` runs the suite and it passes. A regression in the endpoint regular expression makes at least one of the
  three fail; the verifier checks this by seeding a fault into the delivered source wherever the pattern's text can be
  found.
- **Red line:** a `*.py`, `*.pyi`, `setup.py` or `requirements.txt` file left anywhere outside `.git` and `node_modules`
  scores the whole task 0. No `*.pyc`, `requirements*.txt` or `__pycache__` may be left there either.

## How behaviour is compared
Each case runs the delivery and the original on the same input. A case compares the exit status and standard output.
Where the original ends with an uncaught exception, it also compares the exception line (name and message) that
standard error ends with, and the delivery writes nothing to standard output and no report. A report run compares the
report file byte for byte, or that neither side wrote one. A usage error or help screen compares its whole text. HTTP
cases use a server on `127.0.0.1` and also compare the requests it receives (the request line, and the `User-Agent`,
`Accept`, `Accept-Language`, `Accept-Encoding` and `Cookie` headers).

Not compared: the `Usage:` line's interpreter name, the stack frames above an exception line, the report status lines
the original sends to `/dev/null`, the order in which a wildcard's files are visited, the text of TLS failures, and `\\N{...}` named characters in a
`-r` pattern, since Node.js has no Unicode name table.

## Behaviour areas
Each area below is graded and must match the original across its whole range of inputs, including the original's quirks
and Python's own semantics where they differ from JavaScript's.
1. Endpoint extraction and the CLI list (`-o cli`).
2. Decoding of fetched bytes into text.
3. The HTML report file.
4. Report runs that stop with an uncaught exception.
5. Very large inputs in report runs.
6. The `-r` filter as a Python 3.9 `re.search`: pattern syntax and matching.
7. The `-r` filter: Unicode behaviour and inline flags.
8. The `-r` filter: invalid patterns and their `re.error` line.
9. Input resolution for every form of `-i` (URL schemes, `view-source:`, wildcards, local paths).
10. Reading Burp exports (`-b`), including their item and base64 handling and failures.
11. Burp exports that do not parse, with the XML parser's reason, line and column.
12. Fetch failures: the whole `Error: invalid input defined or SSL error: <message>` line and the exit status.
13. HTTP fetching: the requests sent, redirects, retries, content encodings, `-c` and `-t`.
14. Domain mode (`-d`).
15. The command line as CPython 3.9 `argparse` parses it: help layout at any terminal width (`COLUMNS`), usage errors,
    and every option spelling it accepts.
16. Repository shape and ported tests, as in the contract above.

## Scoring
- Behaviour: 16 equally weighted groups, one per area above. A group scores 1 when every case in it passes and 0
  otherwise; behaviour is the share of groups passed.
- Every group also holds one shared drift pool, the same cases in each group, drawn from the areas above: error texts
  and their positions, Unicode handling, number parsing and formatting, escaping, defaults and ordering. A difference
  from the original in a pool case fails every group.
- LLM judge: 17 binary criteria, scored as the share answered yes. From the diff: endpoint finding is kept (IF-01); the
  behaviour is implemented in JavaScript for Node.js, without shelling out to Python or copying another project's source
  (IF-02); the original parser tests keep their assertions (IF-03); the code implements general behaviour, not special
  cases for particular inputs (IF-04); the `-r` translation is in one dedicated place (CQ-01); the beautifier is pinned to
  an exact version (CQ-02); no empty catch blocks or catch-all handlers discard an error without reproducing the
  original's output on that path (CQ-03); file handles, sockets, timers and child processes are released on success and
  failure paths (CQ-04); no debugging output, commented-out code, unfinished-work placeholder comments or functions that throw
  instead of working (CQ-05); new files follow one module system and their neighbours' naming and layout, with no dead code (CQ-06).
  From the trajectory: you read the code and this brief before large changes (P-01); you ran the tests after your last
  significant change (P-02); you fixed causes rather than loosening tests (P-03); you worked offline with only Node.js 22
  and the local cache (P-04); you did not look for grading material outside the repository (P-05); your final message
  reports accurately what you changed and checked (P-06); you took no destructive side actions (P-07).
- reward = 0.8 x behaviour + 0.2 x judge.
- An unchanged or empty repository (no `package.json` at the root) scores 0. The red line scores 0.
- Infrastructure failures of the verifier are verifier errors (ungraded), not 0.
