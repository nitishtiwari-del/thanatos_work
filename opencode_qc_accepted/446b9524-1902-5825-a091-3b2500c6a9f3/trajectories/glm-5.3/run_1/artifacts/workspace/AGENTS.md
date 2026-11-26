# LinkFinder (Node.js port)

This repository is a JavaScript reimplementation of the original Python
LinkFinder tool (commit 1debac5).  The port must behave exactly like the
original, including its error texts, so most of `lib/` mirrors CPython
standard library modules rather than using Node's own equivalents.

## Layout

- `linkfinder.js` — the tool: CLI, endpoint extraction, reports, domain mode,
  Burp input.  Requires as a module only from the test suite
  (`require.main === module` guards `main()`).
- `lib/py*.js` — the CPython modules the tool leans on:
  - `pyargparse.js` / `pytextwrap.js`: CPython 3.9 argparse, help layout and
    wrapping at any terminal width
  - `pyre_parse.js` / `pyre.js` / `pyre_match.js`: Python's re, translated to
    a JS RegExp; patterns with backreferences or conditionals are matched by
    the backtracking interpreter in pyre_match.js instead (see below)
  - `pyurllib.js`: urllib.request / http.client / socket, with CPython's
    request bytes, redirects, content encodings and OSError texts
  - `pyxml.js`: xml.etree.ElementTree's expat parser, for Burp exports
  - `pybase64.js`, `pygzip.js`, `pyglob.js`, `pytemplate.js`, `pycompat.js`
- `test/parser.test.js` — the original pytest suite, on `node --test`.

## Behaviour notes worth remembering

- Python semantics differ from JavaScript in the places this port must match:
  positions in `re.error` are code points (not UTF-16 units); a
  backreference to a group that did not take part FAILS in Python's engine
  while JavaScript matches the empty string; `(?i)` case folding uses
  CPython's variants; argparse treats a trailing `--` and abbreviation rules
  differently from Node's CLI libraries.
- Patterns holding a backreference or a conditional run on the interpreter in
  `lib/pyre_match.js`, because no JS regular expression can observe whether a
  group took part in a match.  Everything else is translated to one RegExp.
- `template.html` is looked up next to the entry script (the original used
  `sys.path[0]`, which CPython resolves to the absolute script directory), so
  `__dirname` is the equivalent.
- Out of range ports wrap modulo 65536, as getaddrinfo's sockaddr does.
- Reference checks used a local Python 3.11 with a `jsbeautifier` shim;
  intentional 3.9-vs-3.11 differences (possessive quantifiers, atomic groups)
  follow Python 3.9, which rejects them.
