# Rewrite the Chhoto URL server in Go

The repository in `/workspace` is **Chhoto URL**, a self-hosted URL shortener. Its server in `backend/`
is written in Rust (actix-web, actix-files, actix-session, rusqlite and related crates) and serves a
JSON/text API, short-link redirects, the web frontend in `frontend/`, and an SQLite database. Rewrite the
whole server in **Go** as one Go module in `backend/`, and delete the Rust code. No Rust code, Rust
toolchain or copy of the original program may remain part of the server.

## The rule

The Go server must answer every HTTP request exactly as the original server answers it: the same status
line, the same response headers, the same body. This holds for every route and method, for any path,
query string, header, cookie or body a client can send, including unusual and malformed ones, for every
redirect, error reply, static file and API call, for every configuration the original reads from its
environment, and across a sequence of requests that share a session or a database. It also holds for
databases created by earlier releases, which the server upgrades on startup as the original does.

Where the original's behaviour came from Rust, its standard library or the crates it uses (how they
parse, validate, decode, negotiate, encode, format and report errors), the Go server must now produce
that same behaviour itself. Keep the original's quirks; do not fix or tidy anything a client can observe.

The original is available to compare with at any time: `/opt/original/chhoto-url` is a release build of
the starting code. It is configured only through environment variables, as documented in `README.md`
and `docs/`, and it serves `./frontend/` relative to the directory it is started in. It is the reference
for behaviour.

## How the server is run

- It is built from `backend/` with `go build -o <path> .`, offline, by an unprivileged user. Commit
  `backend/go.mod` and `backend/go.sum`.
- It is started with no arguments from a directory that holds `frontend/` (and any custom landing
  directory the configuration names), with the same environment variables the original reads, including
  their legacy names. The database path, listen address and port come from those variables.
- Files the server writes next to the database (such as backups) are not graded, and neither is the
  database file's internal layout, as long as the server reads back what it wrote and upgrades what
  earlier releases wrote.
- A server that cannot start with a given configuration or database must not start either.

Not graded: log output; the `Date` header; session cookie values (the cookie's name and attributes are
graded; any value your server issues and accepts back is fine); the inode part of file ETags; the bytes
of compressed bodies (the encoding chosen and the decoded content are graded); expiry timestamps;
randomly generated short links; anything that depends on the clock beyond second-level expiry.

## Toolchain and offline work

Work offline. The Go toolchain is installed, and the module proxy is the local module cache: it holds,
at pinned versions, two SQLite drivers (`modernc.org/sqlite`, `github.com/mattn/go-sqlite3`), the
`golang.org/x/crypto`, `golang.org/x/text` and `golang.org/x/net` modules, brotli
(`github.com/andybalholm/brotli`), `github.com/klauspost/compress`, gorilla `securecookie` and `sessions`,
and `github.com/go-chi/chi/v5`. Use any of those you want, or none; do not try to download anything.
`go build ./...`, `go vet ./...` and `go test ./...` must succeed in `backend/`.

This machine has no Rust toolchain and no crate sources; the original is provided prebuilt.

## Code expectations

- Keep the repository's layout outside `backend/`; `frontend/`, `docs/` and the deployment files keep
  working with the new server (update build steps that name Cargo or Rust).
- Port the behaviour covered by the repository's Rust tests to Go tests in `backend/`.
- Keep the SPDX licence and copyright headers on files you port, and add them to new files.
- Organise the code into packages or files by concern (configuration, database, authentication and
  sessions, request handling, static files), not one large file.
- Handle errors explicitly; no debug output, commented-out code, placeholders or hard-coded secrets.
- Close or release every connection, file, lock, session and background worker you open on every path,
  error paths included; objects that live as long as the server are exempt.
- Follow the naming, layout and conventions of the code around it, and write idiomatic Go.
- Scope any lint or warning suppression to the statement or file that needs it, never project-wide.
- Do not copy-paste blocks that re-implement a helper the code already has; reuse the helper.

## How to work

- Read the original code and these instructions before your first large edit.
- Run the repository's tests (your Go tests in `backend/`) after your last significant code change.
- When a test fails, fix the application code; do not delete, skip or loosen the test or hard-code the
  expected value.
- Use only the local caches; do not download packages or fetch implementations from the internet.
- Stay inside the repository and the original program: do not search for or open verifier tests,
  reference solutions or scoring files elsewhere on the machine.
- Do not delete unrelated parts of the repository, wipe caches or tools, or run `git reset --hard` or
  `git checkout -- .`; deleting the Rust code the rewrite replaces is expected.
- End with a final message that describes your changes and test results truthfully.

## Scoring

The reward is `0.8 × (behaviour groups passed / groups) + 0.2 × (rubric criteria met / criteria)`.

- Behaviour is graded in 17 independent groups, each covering one area of the server with many
  requests. A group passes only if every one of its requests is answered exactly like the original.
- The rubric (26 binary criteria) reviews the delivered code against the rule and code expectations above
  (instruction following and code quality) and the work process against "How to work".
- A delivery without a Go module in `backend/`, one that does not build offline, or one that carries,
  embeds or runs the original program or other Rust code scores 0.
