# Chhoto URL — repository notes

Self-hosted URL shortener. The server in `backend/` is a **Go** rewrite of the original Rust
(actix-web) server; `frontend/` is a static SPA served by the server; `site/` is the project
website. Configuration is environment variables only (see `README.md` and `docs/`), the DB is
SQLite (default `/data/urls.sqlite`, override with `CHHOTO_DB_URL`), and the server serves
`./frontend/` relative to its working directory.

## Reference behaviour

A release build of the original Rust server lives at `/opt/original/chhoto-url`; use it to
compare behaviour (probe scripts used during the rewrite are in `/tmp/probe`, baselines in
`/tmp/run`). The Go server must answer every request byte-identically (modulo log output, the
`Date` header, session cookie values, ETag inode parts, compressed body bytes and clock values).

### HTTP layer (actix-http reimplementation)
* Headers are written lowercase; response order is irrelevant (the original randomises it).
* Request limits: max **96 headers** (more → `431`), request-target length **≤ 65534**
  (longer → `400`), request payload **≤ 262144 bytes** for routes that read the body
  (more → `413` with body `payload reached size limit`, `text/plain; charset=utf-8`).
* Parse errors (bad method/version/target, bad/duplicate/negative `Content-Length`,
  `Content-Length` + `Transfer-Encoding`, invalid UTF-8 in the target) → `400` with an
  **empty body and no content-type**.
* `Expect: 100-continue` → interim `HTTP/1.1 100 Continue` response (sent even for GET, and
  before a `413`); not sent when the request itself fails to parse.
* Non-UTF-8 request bodies on body-reading routes → `400` body `Can not decode body`
  (`text/plain; charset=utf-8`).
* HTTP/1.0 requests are answered `HTTP/1.0`; keep-alive only when requested. `connection:
  close` is added when the client asked for it or the connection is being closed.
* Errors from the app (including the `413`) pass through the middleware; protocol-level
  `400`/`431` do not.

### Compression (actix `Compress`)
* Supported: `br`, `gzip`, `deflate`, `zstd`. Negotiation: highest q wins; ties resolved
  `br > zstd > gzip > deflate`. `identity` and `*` participate: if identity's q (explicit,
  else `*`'s q, else absent) is strictly greater than the best compressible q → no compression.
* If the request has `Accept-Encoding` and **nothing** is acceptable (identity explicitly
  unacceptable via `identity;q=0` or `*;q=0` and no compressible encoding with q>0) →
  `406 Not Acceptable`, body `br, gzip, deflate, zstd`, `vary: Accept-Encoding`, no content-type.
* q grammar: optional `+`, integer digits (value ≤ 1, leading zeros fine), optional `.` and
  1–3 fraction digits; more than 3 fraction digits, values > 1, other characters → the whole
  list entry is ignored. Whitespace around tokens is trimmed, tabs included.
* Compressed responses: `content-encoding`, `transfer-encoding: chunked`, `vary:
  accept-encoding`, no content-length. The gzip member is written as its own first chunk (10
  bytes), the rest as the second. Levels, to match the original's sizes: gzip **level 1**
  (XFL 4), deflate level 1 (zlib wrapper, header `78 01` — the original's `deflate` **is**
  zlib-wrapped), brotli quality 3, zstd level 2 (klauspost `SpeedFastest+1`).
* **Not** compressed: empty-body responses (redirects, `304`, `416`, `431`, protocol `400`),
  and responses that already have a content-encoding. A `206` from a range request gets
  `content-encoding: identity` whenever the request had an `Accept-Encoding` header at all.
* HEAD responses are compressed (headers only, no body at all — not even the chunk terminator).

### Sessions (actix-session 0.11, cookie store)
* Cookie `id`; attributes `HttpOnly; SameSite=Strict; Path=/; Max-Age=604800` (no `Secure`).
* A session is re-written when it was **modified**: `insert` always marks it, and so does
  `remove` **even when the key was absent** (so `DELETE /api/logout` with a valid but empty
  session cookie answers `401 You don't seem to be logged in.` **and** a fresh cookie).
* A modified session that is empty **and** came with no valid cookie gets **no** cookie (which
  is why `DELETE /api/logout` with no or a bogus cookie answers 401 without one).
* `whoami`/other read-only routes never re-write the cookie.

### Authentication quirks
* The API key check runs whenever the **header is present**, an empty value
  included: `X-API-Key: ` with a configured key answers `401 API validation failed.`
  (`text/plain`) on `/api/all` and the JSON reason on `/api/new`, exactly like a
  wrong key; a missing header is what answers `Unauthorized` / `Not logged in!`.
* With `CHHOTO_HASH_ALGORITHM=Argon2` the configured password and API key are
  read as PHC strings at the first **use**: a request carrying an `X-API-Key`
  header (a configured key required) or a login (a configured password required)
  **panics the original's worker** on a hash that does not read. The reply is
  never written; afterwards the process lives on but answers nothing at all —
  connections are accepted and held. The Go server replicates that by stopping
  its worker (a recovered panic marks the server broken) instead of dying.

### Protocol errors on a live connection
* The bare `400`/`431` error reply says `connection: close` **only when nothing was answered on
  that connection yet**; after a successful request the same reply omits the header (the
  connection still closes). Leftover bytes after a body are parsed as a new request: junk that
  cannot begin a method token (space, tab, `"`, `}` …) is answered immediately, valid-token
  junk waits for the line to end.
* A **repeated `Content-Length`, even with the same value twice**, is a protocol `400`
  (empty body, `connection: close` on a fresh connection). Different values were always refused.
* The **`CONNECT` method always ends the connection**: the reply carries
  `connection: close` (whatever the target form) and it is the last response on it.
* A **chunked body that is framed wrongly** — a chunk size that is not hex, a **trailer after
  the last chunk** (actix supports none, so `0\r\nX: 1\r\n\r\n` fails), or EOF inside it —
  makes the body extractor fail with an **application level** `400`, body
  `payload reached EOF before completing: None`, `text/plain; charset=utf-8`, middleware
  applied (so the cache-control header is there), and the connection ends: a request pipelined
  after it is never answered. A **length framed body cut short by EOF** answers the same `400`.
  A valid chunked body keeps the connection alive and is answered normally.

### Routing (the model the original actually uses)
Resources in registration order: `/{shortlink}` GET, `/api/edit` PUT, `/api/all` GET,
`/api/siteurl` GET, `/api/version` GET, `/api/getconfig` GET, `/api/new` POST,
`/api/del/{shortlink}` DELETE, `/api/login` POST, `/api/logout` DELETE, `/api/expand` POST,
`/api/whoami` GET — then (frontend enabled) `Redirect /admin/manage` (any method → `307` to
`/admin/manage/`, query dropped), `Files /admin/manage/` → `./frontend/`, `Files /` →
landing-or-frontend (GET+HEAD) — then the default service (`error404`).
* The path is split on raw `/` and **each segment is percent-decoded** (invalid escapes stay
  literal, `%2F` never splits a segment); fixed segments compare decoded, captured params are
  decoded (`/%74est1` resolves the link `test1`, `/api/%76ersion` hits the version route).
* A resource that matched the path but refuses the method **declines** (the request goes on
  to the next service), it does not answer `405` itself. The `405` with body `Request did not
  meet this resource's requirements.` (`text/plain; charset=utf-8`) comes from **actix-files**:
  the mounted file service answers any method but GET/HEAD with it, before it even looks for the
  file. With the frontend disabled (no file service registered) every unmatched request, any
  method included, reaches the default service and is answered with the 404 page.
* HEAD matches the file service (headers without a body) but **not** the `#[get]` API routes
  (so `HEAD /api/version` → the 404 page via the default service).
* HEAD does **not** match the `#[get]` routes (falls through to Files/default, e.g.
  `HEAD /api/version` → the 404 page, `HEAD /test1` → 404 page); Files accepts HEAD and serves
  headers without a body.
* Repeated slashes anywhere in the path are collapsed (`NormalizePath` MergeOnly), in place.
* Single-segment paths always hit `/{shortlink}` first: `/index.html`, `/static/script.js`'s
  first segment, `/page.txt` all resolve through the DB lookup and then the 404 page, even when
  the file exists in the served directory.
* Body extractors run **before** the Auth extractor on `/api/new`, `/api/expand`, `/api/edit`
  (so bad UTF-8 → `400 Can not decode body` even without an API key); `/api/login` runs auth
  first.
* Query parse failures → `Query deserialize error: <serde msg>` with `text/plain; charset=utf-8`
  (`invalid digit found in string`, `cannot parse integer from empty string`, `number too large
  to fit in target type`, ``duplicate field `page_no` ``); the app's own checks answer
  `Invalid page_no was supplied!` / `Invalid filter was supplied!` / `Invalid page_after was
  supplied!` with `text/plain` (no charset). `page_size<=0` and unknown params are ignored.
* The 404 page is `./frontend/static/404.html` as a NamedFile with status 404 (full conditional
  and range handling applies to it too); if it cannot be opened the io error's Display becomes
  the body (`No such file or directory (os error 2)`) with `text/plain; charset=utf-8` and the
  404 status.

### Static files (actix-files)
* The tail below the mount is decoded **once per segment** (`%252f` stays `%2f`, so such a file
  is simply missing, not a `400`). A segment starting (after decoding) with `.` or `*` → `400`
  body `segment started with invalid character: ('.'|'*')`; a decoded `/` inside a segment →
  `400` body `segment contained invalid character ('/')`; `..` pops (clamped at the mount root);
  empty segments are skipped. The mount itself also matches decoded segments
  (`/admin/manag%65/` reaches the admin mount).
* A directory serves its index file **only when the request path ends with `/`**; a directory
  request without the trailing slash falls through to the default 404 page even when the index
  exists. Missing index/file → the default `404` page.
* Headers: `etag` = `"{inode:x}:{size:x}:{mtime_sec:x}:{mtime_nsec:x}"`, `last-modified`
  (GMT), `accept-ranges: bytes`, `content-disposition: inline; filename="…"` (attachment for
  non-text/image/audio/video types except application/{json,javascript,wasm,xhtml+xml};
  `"` inside the name is backslash-escaped), `content-type` from the extension (see
  `internal/files/mime.go`).
* Conditional: `If-Match` is checked **first** and compared **strongly** (a list must hold the
  exact etag; a weak `W/"…"` form fails, as does an empty header) → `412` with the file headers,
  `content-length: 0` and no body. `If-None-Match` compares **weakly** (`W/` is stripped) and
  `*` matches only when the whole header value is `*` (`"a", *` does **not** match);
  otherwise `If-Modified-Since` ≥ mtime → `304`, which has **no content-length at all**.
  `If-Unmodified-Since` is ignored. A ranged request that also matches gets the 304 with the
  already-added `content-range`.
* Ranges: the header value is trimmed, must start with `bytes=` and is split on `,`. Empty
  (whitespace only) specs are **skipped**; a spec that does not parse at all (no dash, a
  non-number, an inverted `5-2`, a huge number) invalidates the **whole** header → `416`.
  Ranges that name no byte of the file (`start >= size`, a `0` suffix, an empty file) are
  skipped too; the **first usable** range is served (206, or 200 when it covers the whole file
  — `bytes=0-38892` on a 38893-byte file answers 200). A header that yields no range at all —
  an empty value, a wrong unit, a comma list of empties — answers `416` with
  `content-range: bytes */N` and an empty body. A `206` carries `content-encoding: identity`
  whenever the request had an `Accept-Encoding` header at all.
* The error page (`error404`) builds the NamedFile reply first and **then forces the status**,
  so a range or conditional request to a missing path still answers `404` (with the range or
  conditional headers, and an empty body when the file said `304`).
* `location` on redirects is the **raw** longlink from the DB (spaces included).
