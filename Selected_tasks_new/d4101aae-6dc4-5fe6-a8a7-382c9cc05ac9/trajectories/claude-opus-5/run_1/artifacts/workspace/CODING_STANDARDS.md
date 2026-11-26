# Coding standards

Rules for code in this repository.

## Language and style

- Node.js 20+ and the Node standard library only: no runtime dependencies, no build step.
- CommonJS modules (`require`/`module.exports`), `"use strict"` at the top of every file.
- `const`/`let` (never `var`), strict equality, `node:` prefixed standard library imports.
- Line length 120.
- Production code returns or throws errors; it never swallows them silently.

## Documentation

- JSDoc on every exported function, class and method, documenting parameters and the return value.
- Comments explain *why*, not *what*; no commented-out code, TODOs or stubs.

## Tests

- `node:test` tests under `tests/`, mirroring the `src/` layout, named `*.test.js`.
- Tests use the real code paths: no mocking of the modules under test.
- Filesystem tests work in a temporary directory and clean up after themselves.

## Before committing

```bash
npm test
```

## Compatibility

The command is a port of the original Python implementation and must keep its
observable behaviour: the same output, the same file changes and the same SCM
effects. The `src/py/`, `src/rich/`, `src/click/` and `src/tomlkit/` directories
exist for that reason, and changes there should preserve the semantics of the
library they model rather than special-case a particular input.
