# LinkFinder (Node.js)

LinkFinder finds endpoints in JavaScript and prints them (`-o cli`) or writes an
HTML report. It is a port of the original single file Python 3 tool, and it is
meant to behave exactly like that original did on CPython 3.9 with
`jsbeautifier` 2.0.3 — including its quirks, its error texts and its exit codes.

## Layout

- `linkfinder.js` — entry point (`bin`), mirrors the structure of the Python
  script: `parser_error`, `parser_input`, `cli_output`, `html_save`,
  `check_url` and the main loop.
- `src/parser.js` — the endpoint regex (`regexStr`, verbose, byte for byte the
  Python one) plus `parserFile`/`getContext`.
- `src/pyregex.js` — the only place where Python regular expressions are
  translated. A port of CPython 3.9's `sre_parse` for parsing and errors, and a
  renderer that emits an equivalent JavaScript pattern.
- `src/argparse.js`, `src/textwrap.js` — CPython 3.9 `argparse` (help layout,
  usage errors, option spellings) and the `textwrap` it uses.
- `src/request.js` — `urllib.request.urlopen` over http(s), file and ftp.
- `src/xml.js`, `src/base64.js`, `src/pyopen.js` — Burp export reading: expat
  style XML errors, `binascii` base64 behaviour and `open(..., "r").read()`.
- `src/pyutil.js`, `src/pypath.js`, `src/pyerror.js`, `src/io.js` — small
  CPython building blocks (`repr`, `int()`, `html.escape`, `os.path`, `glob`,
  exceptions carrying a Python type name, unbuffered writes).

## Behaviour worth remembering

- Exit codes: normal 0, `parser_error` 0 (`sys.exit()` with no argument),
  argparse errors 2, uncaught exceptions 1.
- `getContext` indexes the beautified text with Python semantics, so a match
  that ends at the very end of the content raises
  `IndexError: string index out of range`. Report runs hit this often.
- `parserFile` measures the 1,000,000 character threshold in code points.
- `-r` is only compiled once an endpoint has been found, so an invalid pattern
  stays silent when nothing matched.
- `send_request` retries once; the body is only read after the retry, so a
  short body does not cause a second request.
- The redirect bookkeeping lives on the request object, so the retry keeps
  counting and stops earlier than a fresh run would.
- `Content-Encoding: deflate` raises `AttributeError` in the original, and so
  does this port.
- In domain mode with a report, the `url` variable is overwritten by the last
  endpoint; the `<h1>File:` heading shows that double escaped value.
- `html_save` runs with standard output pointing at `/dev/null`, so nothing it
  reports is observable.

## Testing

- `npm test` runs the ported parser tests (`node --test`, `test/*.test.js`).
- The original can be compared against directly: copy `linkfinder.py` out of
  git history into a scratch directory together with a `jsbeautifier` stub that
  shells out to `js-beautify`, then run both programs on the same input and
  compare stdout, exit status, the last stderr line and the report file.

## Known deviations

- CPython 3.11 (the interpreter available here) differs from the 3.9 reference
  for: atomic groups/possessive quantifiers (3.11 only), global inline flags
  not at the start (an error in 3.11, a warning in 3.9), and
  `TypeError: string indices must be integers` (3.11 appends `, not 'str'`).
  The port follows 3.9.
- `\N{...}` in a `-r` pattern cannot be resolved: Node.js has no Unicode name
  table.
- Conditional group references `(?(1)yes|no)` have no JavaScript equivalent.
- A malformed chunked body or a folded (`"\n "` continued) cookie value are
  reported differently, because Node's HTTP client refuses to produce them.
