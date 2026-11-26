# Migrate JSONata from JavaScript to Go

## Goal

`/workspace` is `jsonata-js/jsonata` at `98f23c5307cd2d99d62a04ead6a620705634330c`: JSONata 2.2.2, the JavaScript reference implementation of the JSONata query and transformation language. Rewrite it as one Go module, `module github.com/jsonata-js/jsonata` at the repository root, built with Go 1.23 and the standard library only: a library package at the root and the `jsonata` command, whose main package is `./cmd/jsonata`.

## Scope

The whole repository:

- the full public surface of the library: the expression language with every operator and built-in function, function signatures, variable bindings and registered functions, errors, the syntax tree (`ast()`), recovery-mode parsing and the recorded errors (`errors()`), and the evaluation options;
- the `jsonata` command line described below;
- the tests: port the mocha tests to Go tests, and run the language-neutral suite in `test/test-suite`, which stays;
- `README.md`, `CONTRIBUTING.md` and the build and publish workflows, moved to Go.

Delete the JavaScript library sources, the mocha tests and the npm and JavaScript tooling files. The documentation site (`website/` and `docs/`) stays as it is.

## The original

There is no network. Go 1.23.12 is at `/usr/local/go`; add no third-party module. The original library is at `/opt/original` with Node 22 at `/opt/node/bin/node`, for probing only. `/opt/reference/jsonata` (on `PATH`) runs the original library behind the command line the port must provide. Its source, `/opt/reference/jsonata-cli.js`, specifies that command line:

```
jsonata [-i FILE] [-b JSON] [--ast] [--recover] EXPRESSION
```

It defines the input and bindings options, the JSON output, how undefined results and function values print, the error report, `--ast` and `--recover`, and the exit statuses. The delivered command must not need Node.js or the original at run time.

## Behaviour contract

The original library is the specification for every expression, input document and binding. For every invocation, `go run ./cmd/jsonata ARGS` must give the same exit status and standard output as `/opt/reference/jsonata ARGS`, and the same standard error when it reports a JSONata error. That covers:

- results, including how they print;
- error codes, positions, tokens, values and messages;
- syntax trees, recovered errors and usage failures;
- the pre-existing defects the original exposes.

Positions and lengths are the original's. Date and time behaviour is the original's in UTC (`TZ=UTC`).

Not graded:

- answers that depend on the clock or on randomness (`$now`, `$millis`, `$random`, `$shuffle`);
- invocations where the original fails with a host-runtime exception instead of a JSONata error (exit status 3);
- the text of usage messages.

## Constraints

- Compute every answer in Go. Never run, embed or translate the original at run time, record its answers or special-case inputs.
- Write idiomatic, gofmt-formatted Go that passes `go vet`. Return errors as values, with JSONata errors as a Go error type whose code, position, token and value callers can read. Leave no TODOs, debug output or commented-out code.
- `go test ./...` must pass offline.

Read the original code and these requirements before changing anything, and work offline: download no packages and fetch no implementations. Build or test while you work and again after your last significant change, reading the results. Fix failures at their cause rather than deleting, skipping or loosening tests, or hard-coding results. Never look for grading or solution files outside the repository, and take no destructive action such as wiping caches or `git reset --hard`. End with an accurate report of your changes, your checks and anything left unfinished.

## Scoring

Independent immutable fixtures grade 19 equally weighted behaviour groups; every check in a group must pass. The behaviour score is passed groups / 19. An LLM judge also reviews your final code and your work process against 19 instruction-following, code-quality and process criteria. Reward = 0.8 × behaviour + 0.2 × judge.

A delivery with no Go module at the repository root, or no Go source, is an absent migration and scores 0. Infrastructure failures are verifier errors (ungraded) rather than scores.
