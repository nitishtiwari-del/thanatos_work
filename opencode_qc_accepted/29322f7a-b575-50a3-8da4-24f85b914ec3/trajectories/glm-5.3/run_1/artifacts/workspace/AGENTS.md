// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

# Chhoto URL — Go rewrite notes (task memory)

Task: rewrite the Rust (actix-web) server in `backend/` as Go, byte-identical HTTP behaviour vs
`/opt/original/chhoto-url` (Rust v7.5.0). See `docs/` + README for env vars.

## Reference behaviour (probed against the original, mostly verified)

### HTTP/1.x wire protocol (actix-http h1)
- Status line `HTTP/1.1` (or `HTTP/1.0` for 1.0 requests). Header names lowercase.
- Header write order: content-length, connection, <handler headers in map order>, date. (order is
  NOT deterministic in original — graders must parse; `date` not graded.)
- Request parsing: bare LF accepted as line ending; leading empty lines skipped; request line must
  be exactly 3 tokens (`method SP uri SP version`), method must be a valid RFC7230 token, version
  exactly `HTTP/1.1`/`HTTP/1.0`; URI max **65534** bytes (longer → 400); `#fragment` stripped;
  absolute-form URI uses its path. Max **96 headers** (97 → 431). No total header size limit (100KB
  value OK). Multiple Host headers allowed; non-ASCII header values allowed.
- Parse errors → `400 Bad Request`, `content-length: 0`, `connection: close`, no content-type.
- 431 likewise (empty body).
- Body: Content-Length must be valid digits (optional surrounding spaces ok, no 0x/-1/abc);
  duplicate CL → 400; TE:chunked + CL → 400; TE anything else → 400 (incl. duplicate TE chunked);
  trailers after chunked body → 400 `payload reached EOF before completing: None` (43B, text/plain;
  charset=utf-8); bad chunk size → same error. Chunk extensions (`2;x=y`) OK.
- Payload limit **262144** bytes → `413 Payload Too Large`, body `payload reached size limit` (26B),
  `content-type: text/plain; charset=utf-8`, `connection: close`. Applies when handler reads body
  (chunked too). Route that ignores body (e.g. POST /api/whoami) → no 413.
- `Expect: 100-continue` → server writes `HTTP/1.1 100 Continue\r\n\r\n` then response (also before a
  413!). Handler never reading body → no 100 sent.
- Keep-alive: 1.1 default keep-alive; `Connection: close` → `connection: close` header + close.
  1.0 default close (no header); 1.0 + `keep-alive` → `connection: keep-alive` + keep open.
  The WHOLE Connection header value (trimmed, case-insensitive) must equal `close`/`upgrade`/
  `keep-alive`; otherwise default for the version. `upgrade` → response `connection: upgrade` +
  CLOSE after response.
- Client request timeout 5s (no/partial request) → `408 Request Timeout`, content-length 0,
  connection: close. Idle keep-alive close after 5s (silent).
- No HTTP/2: `PRI * HTTP/2.0` → 400 (bad version).
- Pipelining supported; unread body of a handled request is drained/discarded (next request still
  parsed correctly).

### Response details
- Handlers set headers in lowercase as observed: `content-type`, `location`, `etag`,
  `last-modified`, `content-disposition`, `accept-ranges`, `content-range`, `cache-control`,
  `vary: accept-encoding` (lowercase a-e!) for compression, `set-cookie`.
- 406 from compress: `vary: Accept-Encoding` (canonical!) body `br, gzip, deflate, zstd` (23B),
  content-length 23, NO content-type.
- Files/NamedFile 200: etag `"{ino:x}:{size:x}:{mtime_sec:x}:{dev:x}"`, last-modified,
  content-disposition `inline|attachment; filename="..."`, accept-ranges: bytes, content-type from
  extension (mime_guess 2.x table; `text/*` + charset=utf-8 EXCEPT text/javascript;
  application/javascript gets charset; text/xml NO charset; text/markdown NO charset;
  text/x-yaml NO charset; application/json NO charset).
  Content-Disposition: inline for text/*, image/*, video/*, audio/*, application/{javascript,wasm};
  attachment otherwise (incl. application/json!).
- 304 (If-None-Match matches etag, `*` counts; or If-Modified-Since ≤ mtime): no content-length, no
  body, keeps etag & last-modified, no content-type/accept-ranges/content-disposition.
  HEAD/GET only. Also 304 for the default-service 404 page.
- 206 with valid single Range (bytes=..., suffix `bytes=-N`, open-ended `bytes=N-`); ignores
  If-Range; ignores invalid/multi ranges (serves 200 full); 416 (`content-range: bytes */size`,
  content-length: 0) when start ≥ size; on 206: content-encoding: identity + no vary (compress
  middleware skips partial responses but still tags identity), content-range: bytes a-b/size.
- HEAD → same headers as GET incl. etag etc.; body omitted. For compressed HEAD: transfer-encoding:
  chunked + content-encoding + vary, no body.
- Static path handling (actix-files): tail after mount, percent-decoded; split on '/'; empty segments
  skipped; segment starting with '.' and != ".." → 400 `segment started with invalid character:
  ('.')` (45B, text/plain; charset=utf-8); `..` pops (clamped at mount root); else push. Directory →
  index.html lookup, missing → default service (404 page). Trailing slash on a file OK.
  `/static/.hidden` → 400; `/static/..` → 200 (dir); `/` → index.
- Routing: NormalizePath MergeOnly first (merge consecutive slashes anywhere, keep one trailing).
  Routes: GET /{shortlink} (single non-empty segment), GET /api/all, /api/siteurl, /api/version,
  /api/whoami, /api/getconfig; POST /api/new, /api/expand, /api/login; PUT /api/edit;
  DELETE /api/logout, /api/del/{shortlink}. Files mounts: `/` (frontend or custom landing);
  with custom landing also `/admin/manage/` → ./frontend/ + 307 `/admin/manage` → `/admin/manage/`
  (any method). Files only accepts GET/HEAD else 405 `Request did not meet this resource's
  requirements.` (50B, text/plain; charset=utf-8). If no Files mount (disable_frontend) unmatched →
  default service 404 page for ANY method (no 405). Default service (404 page) is GET-scoped but is
  called for any method when Files isn't there (404.html with 404 status).
- Compress middleware (actix-http): negotiation from ALL Accept-Encoding headers; split on ',',
  trim elements, skip empties; each element `name[;q=...]`: params trimmed before `=`; value must be
  `q`/`Q` + `=` + value; q value must be ≤ 5 chars, parse as Rust f32, and 0.001 ≤ q ≤ 1.0; else the
  ELEMENT is dropped (not whole header). A third element (`;x=1;q=0.5`) or a param without `=` →
  element dropped. Recognized: br, gzip, deflate, zstd, identity, `*` (case-insensitive names).
  Selection: max q among listed acceptable encodings, tie-break br > zstd > gzip > deflate >
  identity; duplicates of the same name each count (max wins). If no listed acceptable compression
  encoding: identity (no compression) unless identity was explicitly excluded (q=0) or `*;q=0` →
  406. Selected non-identity + non-empty body + no content-range → compress: add content-encoding,
  `vary: accept-encoding`, drop content-length, chunked. Identity selected → nothing added.
  Empty body → nothing added. 206/416 → no compression (416 adds nothing; 206 adds
  `content-encoding: identity`).
- Sessions: cookie name `id`, value opaque; `HttpOnly; SameSite=Strict; Path=/; Max-Age=604800`.
  Issued when session modified (login inserts `chhoto-url-auth` = "chhoto-url-auth;<expiry+7d>";
  logout removes the key). Even a failed logout (no session data) rewrites the cookie (remove marks
  modified). Bogus cookie → treated as empty session, no rewrite. Session validity requires the
  token text == "chhoto-url-auth" and now < expiry (expiry embedded in the session VALUE, so
  controlled by us; the cookie TTL is 7 days).
- DefaultHeaders middleware: if CHHOTO_CACHE_CONTROL_HEADER set (trimmed, non-empty) every app
  response gets `cache-control: <value>` (incl. Files errors and default service). Low-level errors
  (400/408/413/431) don't.
- Log middleware: output not graded.

### Handlers (status/content-type/body)
- GET /api/whoami → 200 text/plain: admin (ValidAPIKey|ValidSession), public if public_mode else
  nobody.
- GET /api/siteurl → 200 text/plain site_url or "unset". No auth.
- GET /api/version → 200 text/plain `Chhoto URL v7.5.0`.
- GET /api/getconfig → ValidSession|ValidAPIKey or public_mode → 200 application/json BackendConfig
  field order: version, site_url, allow_capital_letters, public_mode, public_mode_expiry_delay,
  allowed_protocols, slug_style, slug_length, try_longer_slug, frontend_page_size. Else 401 json of
  auth result.
- GET /api/all: Auth::None → 401 text/plain `Unauthorized`; InvalidAPIKey → 401 text/plain reason;
  else 200 application/json array of rows (shortlink, longlink, hits, expiry_time, notes; null → 0
  / ""). Helper errors: page_after empty → 400 `Invalid page_after was supplied!`; page_no ≤ 0 → 400
  `Invalid page_no was supplied!`; filter invalid → 400 `Invalid filter was supplied!`;
  Query<GetReqParams> extraction errors → 400 `Query deserialize error: <serde msg>` text/plain;
  charset=utf-8 (duplicate field, invalid digit, number too large, cannot parse integer from empty
  string). page_size ≤ 0 → ignored (None). Defaults: size = 10 if page_no/page_after given else -1
  (all), offset = (page_no-1)*size.
- POST /api/new: ValidAPIKey → single object/array of results (200 OK for array; single: 200
  created/400 bad/500); shorturl = site_url or http://localhost[:port]/<shortlink>; expiry_time
  from delay. InvalidAPIKey → 401 json reason. ValidSession → 201 text/plain shortlink /
  409 text/plain reason / 500 text/plain `Something went wrong when adding the link.`;
  None → public_mode ? same as ValidSession(with public expiry delay) : 401 text/plain
  `Not logged in!`. JSON parse error → 400 `Invalid request!` (or `An empty array of links was
  provided!` for []); per-item: `Invalid shortlink!`, `Invalid longlink!`, `Invalid notes!`,
  `Short URL is already in use!`.
- POST /api/expand: ValidAPIKey → 200 json LinkInfo / 400 json error; ValidSession → 401 json
  `This route needs API auth.`; None|InvalidAPIKey → 401 json result.
- POST /api/login: ValidSession → 200 body `Already authorized.` NO content-type!; password check
  (None algorithm: exact match; Argon2: PHC verify, invalid hash → PANIC → process aborts!);
  api_key set → wrong pass 401 json `Wrong password!`, right → 200 json `Correct password!` +
  set-cookie; no api_key → wrong 401 text/plain `Wrong password!`, right 200 text/plain
  `Correct password!` + set-cookie. No password configured → always authorized (session inserted).
- PUT /api/edit: ValidAPIKey|ValidSession → 201 json `Edit was successful.` / 400 json reason /
  500 json `Something went wrong when editing the link.`; None|InvalidAPIKey → 401 json result.
  Body JSON must have shortlink, longlink, reset_hits (bool, required); expiry_time, notes optional.
  Parse error → 400 json `Malformed request!`. expiry_time must be > 0 else ignored; notes "" → NULL.
- DELETE /api/logout: 200 text/plain `Logged out!` (+set-cookie) if session had the key else 401
  text/plain `You don't seem to be logged in.` (+set-cookie).
- DELETE /api/del/{shortlink}: ValidAPIKey → 200 json `Deleted {shortlink}` / 404 json `The
  shortlink was not found, and could not be deleted.` / 500 json; InvalidAPIKey → 401 json;
  ValidSession → 200 text/plain `Deleted {shortlink}` / 404 text/plain `Not found!`;
  None → 401 body `Not logged in!` (NO content-type!). Invalid shortlink → 400 json `The shortlink
  is invalid.` (session: 404 text/plain `Not found!`).
- String body extractor errors: invalid UTF-8 → 400 `Can not decode body` (19B) text/plain;
  charset=utf-8.

### Config (env)
- New name preferred over legacy; legacy fallback when the new name is UNSET (NotPresent). Values:
  CHHOTO_DB_URL/db_url (trim, non-empty; default: migrate /urls.sqlite → /data/urls.sqlite, create
  /data dir), CHHOTO_LISTEN_ADDRESS/listen_address (default 0.0.0.0), CHHOTO_LISTEN_PORT/port
  (u16, default 4567; invalid → panic 134), CHHOTO_CACHE_CONTROL_HEADER (trim, non-empty),
  CHHOTO_DISABLE_FRONTEND == "True", CHHOTO_API_KEY/api_key, CHHOTO_PUBLIC_MODE == "Enable",
  CHHOTO_PUBLIC_MODE_EXPIRY_DELAY (>0 i64), CHHOTO_REDIRECT_METHOD == "TEMPORARY",
  CHHOTO_EXTRA_PROTOCOLS (split on , and space, alphanumeric only; NOTE: uses `var` not the
  wrapper), CHHOTO_PASSWORD/password (trim, non-empty; empty → None), CHHOTO_HASH_ALGORITHM ==
  "Argon2", CHHOTO_SITE_URL/site_url (trim, non-empty; strip one layer of matching quotes —
  quirk: only checks first char if quote + first==last; for `"` strips regardless!),
  CHHOTO_SLUG_LENGTH (usize ≥ 4 else 8), CHHOTO_TRY_LONGER_SLUG == "True",
  CHHOTO_SLUG_STYLE == "UID" else Pair, CHHOTO_ALLOW_CAPITAL_LETTERS == "True",
  CHHOTO_SQLITE_USE_JAL/..USE_WAL_MODE == "True", CHHOTO_SQLITE_ENSURE_ACID != "False",
  CHHOTO_CUSTOM_LANDING_DIRECTORY (trim, non-empty), CHHOTO_FRONTEND_PAGE_SIZE (u16 ≥ 1 else 10;
  `var` only, no legacy).
- Startup failures (panic → exit 134): bad port, unopenable/invalid DB, migration failure
  (e.g. user_version==2 → duplicate notes column), wrong application_id (must be 1667786868 =
  b"chht" big-endian) unless 0 or (urls+fts exist and user_version>1 → then must match).

### Database
- rusqlite; two connections: reader (read-only) + writer (mutex). journal_mode/synchronous set per
  config; user_version 4; application_id set; FTS5 trigram remove_diacritics 2 + triggers; index
  idx_short_url (unique), idx_expiry_time. Backups (not graded). Clean-up hourly. Hits worker: batch
  500ms or 500 distinct links; reset removes pending.
- Queries as in queries.rs (exact SQL matters for behaviour).

## Go implementation plan
Packages under backend/: config, database (open/init/queries/hits), httpserver (h1 wire protocol:
request parse incl. limits, body reader with 262144 limit, chunked, 100-continue, response writer,
date header), middleware (normalize path, compress negotiation, session cookie store, default
headers), files (NamedFile semantics), api handlers, json helpers matching serde semantics,
urlparse (WHATWG-ish validator for longlinks), slug (pair/uid lists), argon2 (PHC parse/verify,
invalid → crash like panic).

Build: `go build -o chhoto-url .` in backend/ — but code organized in packages; main package at
backend/ root. Deps from local module cache: modernc.org/sqlite, x/crypto (argon2),
github.com/klauspost/compress (zstd), github.com/andybalholm/brotli — gzip/deflate via stdlib
compress/gzip+compress/flate (matches "encoding chosen + decoded content" grading).

## Session 2 findings (verified by probing, 2026-11-14)

### NormalizePath (MergeOnly)
Collapse every run of 2+ `/` into a single `/` (nothing else). Verified: `//api/whoami`→whoami,
`/api//whoami` & `/api///whoami`→whoami, `/j1//`,`/j1///`,`/j1//x`,`/j1/x//`→404.html, `//`,`///`→index,
`/?query`→index, `/j1//?q=1`→404.html, `/api/whoami//`→404.html (single trailing slash preserved).
Query is untouched; fragments were already stripped by the URI parser.

### Authority-form URI
Target with no `/`, no `scheme://`: whole target = authority (chars `!$&'()*+,-.0-9:;=@A-Z_a-z~`,
empty invalid, `/`,`?`,`#`,`%`,`"`,` ` etc invalid) → path `/` → index.html. `x.com`, `x.com:80`,
`a:b`, `mailto:x`, `..`, `X`, `:` → 200 index. `x.com:80/a`, `x.com/a`, `a:b/c`, `./a`, `a//b/c`
→ 400. `x.com?q=1`, `x.com#f`, `host:80?` → 400. `#f`,`?`,`a%20b` → 400.
Scheme forms: `1a://b/c` OK (digits first allowed), `a_b://` 400 (`_` invalid), `a.://`,`a-://`,
`a+1://` OK; `http:///a` 400 (empty authority); `http://x.com/a b` 400 (space ends the URI token);
`http://x%20y` 400 (`%` invalid in authority).

### Method/URI/header char sets (probed byte-by-byte)
- Method chars: `!*+-.0-9A-Z^_\`a-z|~` (i.e. RFC token minus `#$%&'`). `GETX`→405, `GET#`→400.
- Header name chars: RFC7230 token (`!#$%&'*+-.0-9A-Z^_\`a-z|~`).
- Header value bytes: HTAB,SP,0x21–0x7e,0x80–0xff OK; 0x00–0x08,0x0b,0x0c,0x0e–0x1f,0x7f → 400; CR
  inside a value → 400 (only as the line terminator). Leading/trailing SP/HTAB trimmed.
- obs-fold (continuation line starting SP/HTAB) → 400. Line without colon → 400. Empty name → 400.
- Duplicate Content-Length (even identical) → 400. TE must be exactly `chunked` (case-insens.,
  surrounding WS trimmed); a second TE → 400; TE+CL → 400; `chunked, gzip` → 400; empty → 400.

### Connection management
- Payload consumed fully (handler read to EOF) → keep-alive; unread body → response gets
  `connection: close` and the connection closes immediately (GET + CL:100 with full body → close).
- GET + CL:300000 (never read) → 200 (not 413) + close. GET + CL:100 partially sent → 200 + close.
- Pipelining after a consumed body works (both CL and chunked).
- `Connection: upgrade` → `connection: upgrade` echoed, then closed. Comma lists → default.
- 1.0 keep-alive → `connection: keep-alive` (and chunked TE is still used for 1.0!).
- 408 only for the FIRST request timing out; later idle timeouts close silently; partial data on a
  later request waits forever (no 408 in 30s).

### Routing/405
- 405 body: `Request did not meet this resource's requirements.` (50B, text/plain; charset=utf-8)
  for ANY path+method that matches no route while the frontend is enabled (actix-files guard).
- Frontend disabled (no Files service): EVERY unmatched request (GET/HEAD/POST/PUT, any path) →
  404.html with 404. The default service ignores the method.
- `{shortlink}` (1 segment) is matched BEFORE Files: GET /index.html, /favicon.ico, /script.js →
  404.html (link lookup miss), NOT the file.
- Redirect service (/admin/manage): matches ALL methods → 307 to /admin/manage/, CL:0.

### Files (actix-files NamedFile)
- 200: content-length, content-type (mime table), etag `"{ino:x}:{size:x}:{mtime_sec:x}:{dev:x}"`,
  last-modified (RFC1123), accept-ranges: bytes, content-disposition `inline; filename="NAME"`.
- 304 (If-None-Match exact or W/…, or If-Modified-Since incl. future): same file headers (etag,
  last-modified, accept-ranges, content-disposition, content-type) but NO content-length.
- 206 (Range bytes=a-b): content-range `bytes a-b/size`, content-length = len, same other headers.
- 416 (bad range or unsatisfiable): content-range `bytes */size`, CL:0, other file headers.
- Dir without index_file (e.g. `/static/`, `/`) → hmm `/` serves index.html (index_file set on the
  root mount), `/static/` → 404.html.
- Dot-prefixed segment (`.hidden`, `..hidden`) → 400 `segment started with invalid character: ('.')`
  except `..` which pops lexically and clamps at the mount root.
- `/static/../Cargo.toml` → 404.html (clamped to frontend/, no such file).
- cache-control (DefaultHeaders) is added to EVERY response incl. 404.html, 304, 405, API, login.

### Sessions
- Login with correct password (api key configured) → 200 JSON {"success":true,"error":false,
  reason":"Correct password!"} + `set-cookie: id=…; HttpOnly; SameSite=Strict; Path=/; Max-Age=604800`.
- No api key configured → text/plain `Correct password!` (CT text/plain).
- Valid session + login again → 200 `Already authorized.` (CL:19, NO content-type), no set-cookie.
- Session read (whoami/getconfig/files/redirect) → NO set-cookie (no renewal on access).
- Logout without a session → 401 text/plain `You don't seem to be logged in.` (46B).
- Logout with a session → 200 text/plain `Logged out!` + new (short) cookie value.
- Tampered/invalid cookie value → treated as no session. Two `id` cookies → no session.

## Session-3 findings (parse level, headers, ranges) — CRITICAL

### `HeaderValue::to_str()` semantics (http crate)
`to_str()` requires the value to be PURE ASCII (any byte >= 0x80 → error). Where actix/chhoto
reads a header as a string, a non-ASCII value behaves as "absent/invalid":
- `X-API-Key: k<é>` → treated as NO api key → Auth::None (401 "Unauthorized" on /api/all).
- `Accept-Encoding: g<é>zip` → no compression at all (identity), even if `gzip` appears validly
  elsewhere in the value. Response 200 uncompressed.
- `If-None-Match: <é>` → ignored → 200 full body.
- `Cookie: id=<é>` → unparseable → no session.
- `Host: <é>` → ignored (Host unused).
- `Range: bytes=0-0,<é>` → actix-files to_str() fails → **400 Bad Request, CL:0, WITH the file
  headers** (etag/last-modified/accept-ranges/content-disposition/content-type) and NO
  content-range. Same for invalid UTF-8 bytes in the value (also non-ASCII → same 400).
- Non-ASCII in a header NAME (e.g. `X-é: 1`) → 400 at parse level (no content-type).
- Header VALUE bytes: allowed = 0x09 (tab), 0x20-0x7E, 0x80-0xFF. REJECTED (parse-level 400,
  CL:0, no content-type): 0x00-0x08, 0x0B, 0x0C, 0x0E-0x1F, 0x7F. (CRLF ends lines.)

### obs-fold (continuation lines) → 400 at parse level
`X-Long: a\r\n b\r\n` (a line starting with SP or TAB after a header line) → 400 Bad Request,
CL:0, no content-type. httparse rejects obs-fold. Also `X-Long\r\n : a\r\n` → 400.

### Range header (actix-files + http-range 0.1.5) — exact rules
- Value must be pure ASCII else 400 (see above).
- Must start with `bytes=` (case-sensitive) else → 416 with `content-range: bytes */size`.
- Rest split on `,`; each spec is trimmed of spaces AND tabs; empty specs are SKIPPED.
- Each spec: `start-end`, `start-`, `-suffix`; parts trimmed individually (e.g. `- 1` → suffix 1).
  Digits must be ASCII (0-9) with optional leading zeros; `+1` invalid. Non-digit → INVALID RANGE
  → 416 (whole header fails). start > end → INVALID → 416. spec without `-` → invalid → 416.
- Out-of-bounds (start >= size, suffix covering everything, `-0`) → NOT an error: that spec
  contributes no range. If NO spec yields a range → 416 (`bytes */size`).
- The FIRST spec that yields a range wins (`0-0,2-3` → 0-0; `2-3,0-0` → 2-3; `-1,-2` → 9558-).
- If the winning range covers the WHOLE file (offset 0 and length == size) → status **200**
  (not 206) but STILL with `content-range: bytes 0-(size-1)/size` and CL = size.
  Cases: `0-`, `-<size or more>`, `0-<size-1 or more>`, `0-999999`.
- Else → 206, content-range `bytes a-b/size`, CL = length.
- Examples (size 9559): `0-0`→206 len1 `0-0`; `-100`→206 len100 `9459-9558`; `-999999`→200
  `0-9558` full; `-9558`→206 len 9558 `1-9558`; `999999-`→416; `9559-9559`→416;
  `9558-9558`→206; `01-02`→206 `1-2`; `3-1`→416; `-0`→416; `abc`→416; `bytes`→416;
  `items=0-1`→416; `BYTES=0-0`→416; `bytes = 0-0`→416; `bytes=0-0;2-3`→416 (spec `0-0;2-3`).

### If-None-Match (actix-files) — exact rules
- Pure ASCII required (else ignored → 200).
- If the ENTIRE value equals `*` → 304.
- Else split on `,`; trim each item; an optional `W/` prefix is stripped (weak comparison);
  compare the rest to the file's ETag string (e.g. `"3425a683:2557:6af85c9e:d9f6674"`); any
  match → 304. `*` inside a list does NOT match. A malformed item (no closing quote) is just
  skipped (e.g. `"x", etag` → 304; `etag` missing quote → 200).
- If-None-Match (any value present, even non-matching) TAKES PRECEDENCE over If-Modified-Since:
  if if-none-match is present but doesn't match → 200 (If-Modified-Since is not consulted).
- If-Range is IGNORED entirely (Range applies regardless).

### If-Modified-Since
- Parsed as an HTTP date (RFC 7231 IMF-fixdate). Invalid → 200 full body.
- Multiple dates (`A, B`) → parse fails → 200. Empty value → 200.
- If the parsed date >= file mtime (second precision) → 304 (including future dates).
- If-Modified-Since only consulted when If-None-Match is absent.

### Content-Type (actix-web `String` body extractor — /api/new, /api/expand, /api/edit, /api/login)
- No Content-Type → OK (utf-8 assumed).
- Must parse as a MIME type (mime crate): `type "/" subtype [; params]`.
  - Valid: `text/plain`, `text/` (empty subtype OK!), `application/json;` (trailing `;` OK),
    `APPLICATION/JSON`, `*/*`, `text/*`, `a=b; c=d`, `charset="utf-8"`, `; charset=utf-8`,
    leading/trailing spaces around the whole value.
  - INVALID → 400 `could not parse content type` (28B, content-type: text/plain; charset=utf-8):
    `text` (no slash), `text//plain`, `application/json ; charset=utf-8` (space before `;`),
    `application/json; a` (param without `=`), non-ASCII.
- Charset param: `utf-8`/`UTF-8` → utf-8 decode; empty (`charset=`) → 400 `unknown content
  encoding` (23B, text/plain; charset=utf-8); other charsets (iso-8859-1) → accepted (decoded).
- Body must be UTF-8 for the string extractor (else 400) — charset utf-8 assumed.

### Chunked decode errors
- `zz\r\n` as a chunk size → 400 `payload reached EOF before completing: None` (43B, CT
  text/plain; charset=utf-8). (My server said "Can not decode body" — FIX.)
