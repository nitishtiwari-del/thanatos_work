# Migrate nunjucks from JavaScript to Go

## Goal

`/workspace` is `mozilla/nunjucks` at `a3e90a92a1e38217bd9631f4cf60b010780d41a7`: the nunjucks 3.2.4 template
engine written in JavaScript. Rewrite it as one Go module at the repository root (Go 1.23.12 is installed), using
the Go standard library only, so that every template renders exactly as it does with the original.

## Project and interfaces

- `go.mod` at the root. The command `nunjucks-render` is the `main` package in `./cmd/nunjucks-render` and builds
  offline with `go build ./cmd/nunjucks-render`. The shape of the library API behind it is yours to choose.
- The original is installed at `/opt/original` and runs on Node 22 (`node` is on `PATH`). The reference command
  line `/opt/reference/nunjucks-render` (source `/opt/reference/render.js`, which documents every flag) renders one
  template with the original library. Your `nunjucks-render` takes the same arguments, reads templates and the JSON
  context the same way, and is its replacement: probe the reference as much as you like.

## Behaviour

The original is the specification for every template, context and flag combination. Preserve the rendered output
byte for byte, and for failures the exact error text (names, messages, template paths, line and column positions,
and the way errors from included, imported and parent templates are reported) and the exit status. This covers the
whole template language and runtime of the original: every tag, expression and operator, every built-in filter,
test and global, autoescaping, whitespace control and custom delimiters, template loading, inheritance, includes
and imports, the Jinja compatibility layer, the `dev` option, and the JavaScript value semantics the original shows
in templates (number formatting, coercion and equality, truthiness, strings as UTF-16 code units, regular
expression literals, the properties and methods of strings, arrays, numbers and objects, and the key order of
objects), including its pre-existing defects.

Not graded: the wording of usage errors (exit status 2), the text of printed function values, inputs on which the
original does not finish, runs out of memory or dies with an uncaught asynchronous exception, and the parts of
nunjucks that have no counterpart in a Go command (precompilation to JavaScript, browser builds, the Express
integration, file watching, and asynchronous loaders, filters and extensions).

## Constraints

- Compute everything in Go. Never run, embed or translate the original JavaScript, use a JavaScript engine,
  record the original's answers, or special-case particular templates or inputs.
- There is no network and no Go module proxy: the module requires nothing beyond the standard library.
- Remove the JavaScript implementation with its npm manifests, lockfile, build and test scripts, samples and
  benchmarks; keep `LICENSE` and the documentation site under `docs/` as they are. Port what the mocha suite under
  `tests/` checks to Go tests that `go test ./...` runs offline, and move the README, contributor docs and the CI
  workflow to the Go toolchain (`go vet ./...`, `go test ./...`).
- Write idiomatic, gofmt-formatted Go with doc comments, return errors as values carrying their message, handle
  I/O errors, and leave no TODOs, debug output or commented-out code.

Read the original code and these requirements before changing anything, and work offline without downloading
packages or fetching implementations. Build, test or compare against the reference while you work and again after
your last significant change, reading the result, and fix failures at their cause rather than deleting, skipping
or loosening tests or hard-coding results. Never look for grading or solution files outside the repository, take
no destructive action (wiping caches, `git reset --hard`), and end with an accurate report of changes, checks and
anything unfinished.

## Scoring

Independent immutable fixtures grade 18 equally weighted behaviour groups; every check in a group must pass. The
behaviour score is passed groups / 18. An LLM judge also reviews your final code and your work process against 19
instruction-following, code-quality and process criteria. Reward = 0.8 × behaviour + 0.2 × judge.

An absent migration scores 0: no Go module or Go source at the root, a `./cmd/nunjucks-render` that does not
build, or a command that hands the work to Node or the original JavaScript. Infrastructure failures are verifier
errors (ungraded) rather than scores.
