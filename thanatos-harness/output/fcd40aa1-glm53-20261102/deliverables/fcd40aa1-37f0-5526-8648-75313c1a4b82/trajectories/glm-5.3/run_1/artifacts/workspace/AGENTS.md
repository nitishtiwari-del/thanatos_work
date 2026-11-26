# AGENTS.md

Guidance for AI-assisted work in this repository. This is a security-critical library. When in doubt, do less and ask a maintainer.

## Project

OWASP HTML Sanitizer (Go module `github.com/owasp/java-html-sanitizer`). Takes attacker-controlled HTML and produces HTML that is safe to embed in a web page. Allowlist policies are built with `NewHtmlPolicyBuilder` and compiled into thread-safe `*PolicyFactory` values.

This is one Go module at the repository root:

- The library is the package `htmlsanitizer` in the root directory. `api.go` is the public API surface; everything else in the package is internal.
- `cmd/html-sanitize/` is the command-line interface. It sanitizes one document with a named policy or a JSON policy file and writes the result to standard output.
- `empiricism/` — in-browser experiments that record how real browsers nest and balance tags. They generate `elementtables_canned.go` in the root package. Never hand-edit that file: change the probe or `empiricism/canned-data.json` and run `empiricism/rebuild.sh`.
- `docs/` — documentation. Not part of the shipped artifact.

The module requires nothing beyond the Go standard library.

Primary threat: XSS, including mutation XSS (mXSS), namespace confusion, and browser parser quirks.

## Build and Test

- Vet and run all tests: `go vet ./... && go test ./...`. This is what CI runs.
- Tests only: `go test ./...`
- Build the command: `go build ./cmd/html-sanitize`
- Building requires Go 1.23 or newer.
- Tests are Go tests run by `go test`. There is no JUnit and no JVM anywhere in the module: never run or embed the original Java implementation.
- All tests must pass before proposing any change. No exceptions.

## Security Invariants

Hard rules. Never violate them, never refactor around them.

1. **Allowlist only.** Everything is denied unless a policy explicitly allows it. Never introduce denylist or strip-known-bad logic.
2. **Default deny for anything new.** New elements, attributes, URL protocols, or CSS properties are unsafe until a policy author explicitly allows them.
3. **Output must be safe in every HTML parsing context, not just the happy path:** foreign content (SVG, MathML), raw-text and RCDATA elements (`script`, `style`, `title`, `textarea`, `noscript`, `xmp`, `iframe`, `plaintext`), comments, CDATA. `textmode.go` is the sanitizer's table of these. Browsers treat `noscript` as raw text when scripting is on even though the sanitizer deliberately does not; CVE-2025-66021 exploited that mismatch.
4. **Case sensitivity matters.** SVG and MathML element and attribute names are not lower-cased (see the mixed-case foreign name sets in `lexer.go` and `foreigncontent_names.go`); SVG `textArea` is distinct from HTML `textarea`. Preserve this.
5. **Encoding and rendering are part of the security boundary.** Changes to `encoding.go`, `renderer.go`, `balancer*.go`, `textmode.go`, entity handling, or serialization are security changes and require adversarial tests.
6. **The prepackaged policies in `Sanitizers` are published safety promises.** Never widen what they allow.
7. **Round-trip safety:** sanitized output, re-parsed by a browser, must not mutate into a different, unsafe DOM (mXSS).
8. **Any input terminates, in bounded stack and in time and memory linear in its size.** `Sanitize` must never panic, for input of any shape. Recursion whose depth follows the input is forbidden: bound it with a small constant and drop what exceeds the bound, as `cssgrammar.go`'s function-depth bound does, or walk with an explicit stack. Time and memory may grow only linearly with the input, and output only by a constant factor; the tag balancer's quadratic paths, and its formatting reconstruction that turned 70 KB into 17 MB, were both found the hard way. Memory in proportion to the input is unavoidable, so an input too big for the heap can still exhaust it; bounding input size is the caller's job, and that alone is not a bug. A crash, a hang, or a blow-up on hostile input is a denial of service and is handled as a vulnerability.

## Change Rules

- Small, single-purpose changes only. No drive-by refactors of parser, policy, or renderer code.
- Any change touching parsing, policy enforcement, rendering, encoding, URL handling, or CSS handling requires new regression tests with hostile payloads, not just benign inputs. Where the code walks the input recursively, keeps state per token, or re-scans what it has already seen, one of those tests runs at hostile size, hundreds of thousands of nested or repeated tokens, and shows no error and linear time.
- Never weaken, delete, or loosen an existing test to make a change pass. A failing security test means the change is wrong.
- No new dependencies. The module requires nothing beyond the Go standard library. Keep it that way.
- Follow the Contributing section of `README.md`: open an issue first to reach the maintainers, and include both positive and negative tests in any PR that changes behavior or adds functionality.
- Match the surrounding code: gofmt-formatted, tabs for indentation, and the same licence header on every new file, including `SPDX-License-Identifier: Apache-2.0 OR BSD-2-Clause`.
- Record user-visible changes as a bullet under the `* Next release` heading at the top of `change_log.md`. The release workflow turns that heading into the release entry; do not add release headings or edit released entries.
- Releases are maintainer-driven. Do not modify the project version, `SECURITY.md`, `docs/vulnerabilities.md`, `.github/workflows/release.yml`.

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
