# LinkFinder (Node.js)

LinkFinder finds endpoints in JavaScript files. It was a single Python 3 script
and is now a Node.js 22 program that behaves the same way.

## Layout

- `linkfinder.js` — entry point (`bin: linkfinder`): command line, input loop,
  CLI listing, HTML report, `-d` recursion.
- `lib/parser.js` — the endpoint regular expression, context extraction and
  duplicate removal (`parserFile`, the counterpart of `parser_file`).
- `lib/pyre.js` — a port of CPython 3.9's `sre` parser: it validates `-r`
  patterns with Python's error messages and positions and translates them to
  JavaScript regular expressions.
- `lib/pyargparse.js` — the part of Python 3.9 `argparse` needed to reproduce
  the help screen (heading `optional arguments:`) and usage errors.
- `lib/pyxml.js` — an ElementTree/expat compatible XML reader for Burp exports,
  including expat's error reasons and line/column numbers.
- `lib/input.js` — input resolution (URL, `view-source:`, Burp, glob, file) and
  fetching; `lib/report.js` — HTML escaping and the report; `lib/errors.js` —
  the Python exceptions the original lets escape.

## Behaviour notes

- The original has no top level exception handler: an invalid `-r` pattern, a
  malformed Burp export and an endpoint that ends the beautified file all end
  the run with a traceback. `PythonError` carries the Python exception name so
  the last line of stderr matches, and the exit status is 1.
- `-r` is only compiled when an endpoint is filtered, so a file without
  endpoints never reports a bad pattern. `pyre.search` keeps that laziness.
- Python's `glob` returns matches in directory order; `fs.readdirSync` sorts,
  so `lib/input.js` reads directories with `fs.opendirSync`.
- `html_save` in the original writes its messages to the null device, so the
  port stays silent on stdout when it saves a report.

## Testing

- `npm test` runs `node --test test/**/*.test.js`; `test/parser.test.js` is the
  port of the original `test_parser.py`.
- The port was developed against the original by running both over generated
  corpora and comparing stdout, stderr, exit status and report bytes. Running
  the original needs `jsbeautifier`; a stub that shells out to `js-beautify`
  keeps the beautified text identical on both sides.
