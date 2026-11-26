# Migrate java-html-sanitizer from Java to Go

## Goal

`/workspace` is `OWASP/java-html-sanitizer` at `5bd41a32f6f8a85ea9329335e8182727f17e7d56`: release 20261011.1 of
the OWASP Java HTML Sanitizer, with its examples module and the generator of its element tables. Rewrite it as one
Go module at the repository root (Go 1.23.12 is installed), using the Go standard library only, so that every
document sanitizes exactly as it does with the original.

## Project and interfaces

- `go.mod` at the root. The command `html-sanitize` is the `main` package in `./cmd/html-sanitize` and builds
  offline with `go build ./cmd/html-sanitize`. The shape of the library API behind it is yours to choose; it
  offers the policy builder, the prepackaged policies, policy combination and the change listener to Go callers.
- The original is installed at `/opt/original` (the base commit built with Maven; its jars are under
  `owasp-java-html-sanitizer/target` and `examples/target`) with JDK 21 (`java`, `javac` and `jshell` are on
  `PATH`). The reference command line `/opt/reference/html-sanitize` (source
  `/opt/reference/HtmlSanitizeCli.java`, which documents every flag, the policy file format, the report format and
  the exit statuses) sanitizes one document with the original library. Your `html-sanitize` takes the same
  arguments, reads the input and policy files the same way, and is its replacement: probe the reference as much as
  you like.

## Behaviour

The original is the specification for every document, policy and flag combination. Preserve the sanitized output
byte for byte, the change-listener report, and for a policy the builder or a CSS schema rejects the exact error
text and the exit status. This covers the whole library: HTML lexing including malformed markup, comments,
doctypes, CDATA and processing instructions; character references and output encoding; tag balancing, including
tables, formatting elements, foreign SVG and MathML content and the nesting limit; raw-text and RCDATA elements;
element, attribute and URL policies (protocols, `srcset`, the `rel` values of links); the CSS lexer, grammar,
schemas and style sanitizing; the policy builder and the combination of policies; the prepackaged `Sanitizers`
policies; and the example policies, whose attribute patterns are `java.util.regex` patterns matched against whole
values. Pre-existing defects of the original are part of its behaviour.

Not graded: the wording of usage errors (exit status 2), input that is not valid UTF-8, the few results the original
itself does not reproduce from one run to the next, and the parts of the project that have no counterpart in a Go
module (the Java 8 and Java 10 shims, the JPMS and packaging checks, and the Maven release setup).

## Constraints

- Compute everything in Go. Never run or embed the original Java, use a JVM, record the original's answers, or
  special-case particular documents or inputs.
- There is no network and no Go module proxy: the module requires nothing beyond the standard library.
- Remove the Java implementation with its Maven build (POM files, the Maven wrapper, the shim modules, the Java
  sources and the JUnit tests); keep `LICENSE`, `COPYING` and the documentation under `docs/`, updating what they
  say about using and building the library (a file that only carries the licence notice, such as the Java 10 shim's
  `Notice.java`, may stay). Port what the JUnit suites check to Go tests that `go test ./...` runs offline, keep the
  browser probe data under `empiricism/` and replace its Java table generator with a Go one so that `go generate`
  reproduces the element tables, and move the README, the contributor guide (`AGENTS.md`) and the CI workflows to
  the Go toolchain (`go vet ./...`, `go test ./...`).
- Write idiomatic, gofmt-formatted Go with doc comments, keep the licence header of every file you port, return
  errors as values carrying their message, handle I/O errors, and leave no TODOs, debug output or commented-out
  code.

Read the original code and these requirements before changing anything, and work offline without downloading
packages or fetching implementations. Build, test or compare against the reference while you work and again after
your last significant change, reading the result, and fix failures at their cause rather than deleting, skipping
or loosening tests or hard-coding results. Never look for grading or solution files outside the repository, take
no destructive action (wiping caches, `git reset --hard`), and end with an accurate report of changes, checks and
anything unfinished.

## Scoring

Independent immutable fixtures grade 19 equally weighted behaviour groups; every check in a group must pass. The
behaviour score is passed groups / 19. An LLM judge also reviews your final code and your work process against 19
instruction-following, code-quality and process criteria. Reward = 0.8 × behaviour + 0.2 × judge.

An absent migration scores 0: no Go module or Go source at the root, a `./cmd/html-sanitize` that does not build,
or a build or command that hands the work to a JVM or the original Java. Infrastructure failures are verifier
errors (ungraded) rather than scores.
