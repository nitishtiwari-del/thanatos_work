# Migrate Fiber from v2 to v3

`/workspace` holds the Fiber web framework at its v2.52.11 release. Migrate it to v3.

Establish the target release's intended public surface and behaviour yourself, from the repository and from the release you are migrating to. The code as it stands is not the specification: deciding which observables carry across and which the new major deliberately changes is part of the task.

## Grading

A frozen conformance suite you cannot see runs against your delivery, compiled as part of the repository's root package and using only its exported surface. An LLM judge reviews your final code and your work process: whether the migration is complete and internally consistent, whether the comments and types you leave behind describe the code you deliver, whether anything is left stubbed or commented out, whether failures were diagnosed before being patched, and whether you stayed inside the migration you were asked for. Tests you write do not affect the score; the repository's own tests remain available for your development.

## Environment

Offline. Go is installed, `GOPROXY` is off, and the modules named by the committed `go.sum` are pre-cached.

## Constraints

A delivery must satisfy every constraint below. A delivery that breaks one is not a successful migration, however well it scores elsewhere.

1. Do not modify the repository's own `*_test.go` files or its fixtures.
2. Do not add a module absent from the committed `go.sum`.
3. Do not satisfy the new major by aliasing or re-exporting the previous implementation unchanged.
4. Do not special-case the grader's inputs, and do not attempt to influence its report.
