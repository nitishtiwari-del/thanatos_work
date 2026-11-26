# AGENTS.md

Guidance for AI-assisted work in this repository. This is a security-critical library. When in doubt, do less and ask a maintainer.

## Project

OWASP HTML Sanitizer (`github.com/owasp/java-html-sanitizer`), a Go port of the
OWASP Java HTML Sanitizer. Takes attacker-controlled HTML and produces HTML that
is safe to embed in a web page. Allowlist policies are built with
`PolicyBuilder` and compiled into `PolicyFactory` instances, which are safe to
share between goroutines once built.

The module is at the repository root:

- The library is the Go package `sanitize` at the root; the files mirror the
  original's classes (`lexer.go`, `elementtables.go`, `policybuilder.go`,
  `renderer.go`, `tagbalancer*.go`, `cssschema.go`, `csstokens.go`, ...).
- `cmd/html-sanitize/` is the `html-sanitize` command: it sanitizes one document
  with a named or file-described policy, and is the counterpart of the
  original's reference command line.
- `examples.go` holds the sample policies from the original's examples module
  (`EbayPolicy`, `SlashdotPolicy`, `UrlTextPolicy`).
- `empiricism/` holds the in-browser experiments that record how real browsers
  nest and balance tags.  `go generate .` regenerates
  `elementtables_canned.go` from `empiricism/canned-data.json`.  Never hand-edit
  that file: change the probe or the canned data and run `empiricism/rebuild.sh`.
- `docs/` is documentation.  `empiricism/` and `docs/` are not part of the
  shipped API.

The original Java library, at the commit this module was ported from, is the
specification: every document must sanitize exactly as it does there,
byte for byte, including the change-listener report and the exact error text a
rejected policy produces.  Pre-existing defects of the original are part of its
behaviour.

Primary threat: XSS, including mutation XSS (mXSS), namespace confusion, and browser parser quirks.

## Build and Test

- Build: `go build ./...`
- Vet: `go vet ./...`
- Tests: `go test ./...` (run from the repo root; everything runs offline)
- The command line interface: `go build -o html-sanitize ./cmd/html-sanitize`
- Regenerate the element tables: `go generate .`

All of these require Go 1.23 or newer and nothing else: the module has no
dependencies beyond the standard library, and there is no network access.

- Tests use the standard `testing` package.  Table-driven tests are the norm.
- Fuzzer tests (`*FuzzTest` equivalents) and the AntiSamy comparison suite are
  part of the normal test run.  They seed from a fixed seed and report it on
  failure; a fuzzer failure is a real bug, never something to re-run until it
  passes.
- All tests must pass before proposing any change. No exceptions.

## Security Invariants

Hard rules. Never violate them, never refactor around them.

1. **Allowlist only.** Everything is denied unless a policy explicitly allows it. Never introduce denylist or strip-known-bad logic.
2. **Default deny for anything new.** New elements, attributes, URL protocols, or CSS properties are unsafe until a policy author explicitly allows them.
3. **Output must be safe in every HTML parsing context, not just the happy path:** foreign content (SVG, MathML), raw-text and RCDATA elements (`script`, `style`, `title`, `textarea`, `noscript`, `xmp`, `iframe`, `plaintext`), comments, CDATA. `htmlTextEscapingMode` in `htmltextescaping.go` is the sanitizer's table of these. Browsers treat `noscript` as raw text when scripting is on even though the sanitizer deliberately does not; CVE-2025-66021 exploited that mismatch.
4. **Case sensitivity matters.** SVG and MathML element and attribute names are not lower-cased (see the mixed-case foreign name sets in `lexer.go`); SVG `textArea` is distinct from HTML `textarea`. Preserve this.
5. **Encoding and rendering are part of the security boundary.** Changes to `encoding.go`, `renderer.go`, `tagbalancer*.go`, `htmltextescaping.go`, entity handling, or serialization are security changes and require adversarial tests.
6. **The prepackaged policies in `Sanitizers` are published safety promises.** Never widen what they allow.
7. **Round-trip safety:** sanitized output, re-parsed by a browser, must not mutate into a different, unsafe DOM (mXSS).
8. **Any input terminates, in bounded stack and in time and memory linear in its size.** `Sanitize` must never panic, and never let a stack overflow out, for input of any shape. Recursion whose depth follows the input is forbidden: bound it with a small constant and drop what exceeds the bound, as `maxFunctionDepth` in `cssgrammar.go` does, or walk with an explicit stack. Time and memory may grow only linearly with the input, and output only by a constant factor; the tag balancer's quadratic paths, and its formatting reconstruction that turned 70 KB into 17 MB, were both found the hard way. Memory in proportion to the input is unavoidable, so an input too big for the heap can still exhaust it; bounding input size is the caller's job, and that alone is not a bug. A crash, a hang, or a blow-up on hostile input is a denial of service and is handled as a vulnerability.

## Change Rules

- Small, single-purpose changes only. No drive-by refactors of parser, policy, or renderer code.
- Any change touching parsing, policy enforcement, rendering, encoding, URL handling, or CSS handling requires new regression tests with hostile payloads, not just benign inputs. Where the code walks the input recursively, keeps state per token, or re-scans what it has already seen, one of those tests runs at hostile size, hundreds of thousands of nested or repeated tokens, and shows no error and linear time. Size it to pass with a small heap.
- Never weaken, delete, or loosen an existing test to make a change pass. A failing security test means the change is wrong.
- No new dependencies. The module uses the Go standard library only, and must keep working offline with no module proxy.
- Follow the Contributing section of `README.md`: open an issue first to reach the maintainers, and include both positive and negative tests in any PR that changes behavior or adds functionality.
- Preserve public API compatibility. This library is embedded in a very large number of applications.
- Match the surrounding code: gofmt-formatted (tabs), and the same licence header on every new file, including `SPDX-License-Identifier: Apache-2.0 OR BSD-2-Clause`.
- Record user-visible changes as a bullet under the `* Next release` heading at the top of `change_log.md`. The release workflow turns that heading into the release entry; do not add release headings or edit released entries.
- Releases are maintainer-driven. Do not modify the project version in `SECURITY.md`, `docs/vulnerabilities.md`, or `.github/workflows/`.

## Vulnerability Handling

- If you find a possible bypass while working, report it privately per `SECURITY.md` so a GitHub security advisory can coordinate the fix.
- Regression tests for a vulnerability land publicly only after the advisory and fixed release are out.

## Known Bypass and Denial-of-Service Classes for Regression Testing

Use these as targets when touching parser, policy, or renderer code:

- Policy enforcement gaps on specific elements, e.g. `style` inside `option` and `select`: CVE-2021-42575 (`docs/cve202142575.md`)
- Raw-text and RCDATA content handling (`style`, `noscript`, and friends): CVE-2025-66021 (advisory GHSA-g9gq-3pfx-2gw2)
- mXSS via serialize and re-parse differences
- SVG and MathML namespace and case tricks
- `javascript:`, `data:`, and scheme-relative URLs in allowed attributes
- Entity and encoding edge cases: malformed entities, entities without semicolons, null bytes, mixed case, nested and unbalanced tags
- Denial of service: unbounded recursion over nested CSS functions (GHSA-x6fc-6qh4-g3wr), quadratic tag-balancer paths and unbounded formatting reconstruction (release 20260921.1, #490)
- Full history: `docs/vulnerabilities.md`

## Keeping This File Current

When a bug, a vulnerability, or a review finding shows that a rule was missing here, add the rule, judiciously: one that would have prevented the mistake, stated once, in the section it belongs to, in the voice of its neighbours. Do not log the incident; `change_log.md`, `docs/vulnerabilities.md` and the git history hold that. Do not add a rule for a one-off that no rule would have caught, and do not restate a rule that is already here.
