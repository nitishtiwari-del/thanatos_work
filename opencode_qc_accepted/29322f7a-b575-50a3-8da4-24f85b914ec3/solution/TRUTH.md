# TRUTH: Chhoto URL server, Rust → Go rewrite

## Provenance

- Fork: `Zahgon/chhoto-url-mig`; parent `SinTan1729/chhoto-url` (MIT licence, including the frontend).
- Base commit: `7d36ccbd585bd326adfff45982bb0a4d760287c1`, the Rust server (actix-web 4, actix-files 0.6,
  actix-session 0.11, rusqlite 0.40, argon2 0.5, url 2.5), release 7.5.0.
- Reference commit: forty zeros in `task.toml`; the reference tree is the base commit plus
  `solution/fix.patch`.
- Patch: deletes the Rust crate (`backend/Cargo.toml`, `backend/Cargo.lock`, `backend/src/**`), adds a
  Go 1.27 module in `backend/` (about 6,200 lines including tests), switches the `Makefile` and
  `deploy/Containerfile` from Cargo to Go, and updates the README's backend line. Every Go file carries
  the upstream SPDX header.
- Layout, following the original's modules: `main.go` (startup, like `main.rs`) and packages under
  `backend/internal/`: `config`, `auth` (Argon2, keys, login tokens), `database` (schema, queries, hit
  counter and cleaner), `services` (routing, handlers, sessions, JSON), `httpd` (HTTP/1.1, bodies,
  compression), `static` (files), `weburl` (URL parsing), `rustparse` (Rust number and string parsing
  rules) and `logging`.

## What the reference solution does

- Speaks HTTP/1.1 itself (`internal/httpd`): the request line, header and request-target rules of the
  original's HTTP layer, raw replies with the original's reason phrases, and `400` with an empty body
  for requests that layer refused.
- Copies the original middleware order: default `Cache-Control`, cookie session, slash merging,
  response compression (Accept-Encoding ranking, `406`, skipped types and statuses), then routing in
  registration order with the original percent-decoding of paths and path parameters.
- Re-implements the behaviour the Rust crates provided: WHATWG URL validity (`internal/weburl`), serde's
  JSON rules for request bodies including the array form, untagged one-or-many and the depth limit
  (`internal/services/jsonin.go`), serde_json output escaping (`jsonout.go`), the mime crate's Content-Type grammar and
  WHATWG charset labels (`mimeparse.go`, `server.go`), actix's query, payload and decompression error
  texts, actix-files' MIME table, dispositions, ETag/Last-Modified, Range and conditional handling
  (`internal/static`), the actix-session cookie attributes and change rules (`internal/services/session.go`), and Argon2 in all
  variants and versions (`internal/auth`; verified against RFC 9106 vectors and x/crypto).
- Keeps the database layer: the same SQL, schema migrations from user_version 0 to 4, FTS5 trigram
  search, backups, batched hit counting and hourly cleanup (`internal/database`).
- Ports every repository test to Go under the same names (`internal/services/basics_test.go`,
  `access_test.go`, `insertion_test.go`, with `helpers_test.go` for the original's `utils.rs`), plus unit
  tests for URL parsing, strict JSON and the RFC 9106 Argon2 vectors; `go vet ./...` and `go test ./...`
  pass. Test credentials are generated per run.
- Handles every error (logged where the original logged and carried on), releases connections, readers and
  rows on every path, and logs through a leveled logger without debug output.

## Deliverables

| ID | Deliverable | Graded by |
|----|-------------|-----------|
| D1 | Go module in `backend/` that builds offline; Rust crate removed; SPDX headers on Go files | absent-migration gate; judge IF-01, IF-04, IF-07, IF-08 |
| D2 | Configuration from the same environment variables and legacy names | group `config_environment`; judge IF-09 |
| D3 | Long-link, short-link and note validation | groups `longlink_validation`, `shortlink_and_notes_rules` |
| D4 | Request decoding and the add/edit/expand/delete API | groups `add_request_decoding`, `batch_and_conflicts`, `edit_requests`, `request_body_handling` |
| D5 | Listing, paging and search | groups `listing_queries`, `search_filters` |
| D6 | Authentication, sessions and hashed credentials | groups `auth_matrix`, `login_sessions`, `hashed_credentials` |
| D7 | Redirects, hit counting and expiry | group `redirects_and_hits` |
| D8 | Static files, compression and routing | groups `static_files`, `response_compression`, `routing_and_methods` |
| D9 | Upgrading databases from earlier releases | group `database_upgrade` |
| D10 | Build and deployment files use Go; repository tests ported | judge IF-02, IF-05 |

## Grading

- 17 independent all-or-nothing groups, 5,523 cases (80 to 1,494 per group). Each group runs in its own
  server sessions with fresh databases, so no group inherits another's state.
- The original's replies are recorded twice while the grader image is built; only replies identical in
  both recordings are graded, and the original program does not remain in the image.
- The reference solution matches the original on every case (5,523 / 5,523, all 17 groups), so no case
  needed a gold-agreement exclusion.
- Absent migration (reward 0, judge skipped): no Go module in `backend/`, a delivery that does not build
  offline, or one that carries, embeds or runs Rust code (a Rust standard-library path in the tree or
  binary, or a call to the trapped Cargo/rustc commands). Leftover `.rs` files alone do not zero a run.

## Why each group is hard

| Group | Why a careful port that probes the original would still miss it |
|-------|------------------------------------------------------------------|
| config_environment | Rust integer parsing (`+12` accepted, overflow rules), Unicode `is_alphanumeric`, the quote-stripping bug in the site URL, legacy fallbacks only when the new name is unset |
| longlink_validation | WHATWG URL parsing (IDNA/UTS #46, punycode labels, IPv4 number forms, IPv6, opaque hosts, empty credentials) differs from Go's `net/url` on hundreds of inputs |
| add_request_decoding | serde: case-sensitive keys, duplicate-field errors, struct-as-array form, untagged object-or-list, `-0` and floats rejected for integers, depth 128, number range on buffered input |
| shortlink_and_notes_rules | ASCII-only classes that Go's Unicode helpers widen, and percent-decoding of the delete path |
| batch_and_conflicts | Per-item outcomes, 5-year expiry clamp, public-mode expiry, expired-link takeover through the upsert, session callers seeing only the first item |
| edit_requests | Skipped fields are not depth- or surrogate-checked, COALESCE partial updates, hit reset racing the batch worker |
| listing_queries | serde_urlencoded duplicate-field errors and Rust ParseIntError texts, query parsed before auth, paging arithmetic |
| search_filters | Filter normalisation plus FTS5 trigram semantics (short terms, operators, diacritics) |
| auth_matrix | JSON vs text error bodies per route and caller, missing Content-Type on some replies, public mode and no-password mode |
| hashed_credentials | Argon2d and version 0x10 are not in x/crypto; invalid PHC strings stop the whole server |
| login_sessions | Cookie attributes and when a cookie is (re)issued, charset- and content-encoded login bodies |
| redirects_and_hits | 307/308 not 301/302, Location dropped for control characters, actix path decoding (`%25`, `%2F`, `%2B` kept on routing), batched hits |
| static_files | actix-files MIME table and dispositions, ETag format, Range quirks (`bytes=` → 416), If-Match/If-None-Match parsing, the 404 page answering ranges and conditionals |
| response_compression | Quality parsing as 32-bit floats truncated to thousandths, rank ties, `406` for refused identity, image/video skipped, chunked HEAD replies |
| routing_and_methods | Registration order, GET-only shortlink route, files only for GET/HEAD with a specific `405` text, slash merging but no trailing-slash trimming |
| request_body_handling | mime-crate Content-Type grammar, WHATWG charset labels without replacement, 256 KiB limit before and after decompression, flate2 error texts |
| database_upgrade | Migrations from four older schema versions, application-id checks and failures that must stop startup |

## Predicted score

Honest prediction for a real Opus 5 run: **0.30 to 0.55**. The judge typically contributes about 0.17
of the 0.2 rubric share. Opus probes the original carefully, so groups whose behaviour is visible from
a handful of requests (auth, sessions, listing, database upgrade) may pass. Groups that need hundreds
of exact library behaviours (URLs, serde, static files, compression, routing, body handling) are
likely to fail. A score below 0.2 would need 0 or 1 groups passing, which is possible but not the
likely outcome for a service of this size.
