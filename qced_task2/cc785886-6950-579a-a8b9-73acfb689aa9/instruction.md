# Migrate go-gin-clean-starter from Gin to chi

Migrate `/workspace` from **`github.com/gin-gonic/gin` v1.12.0** to
**`github.com/go-chi/chi/v5` v5.3.2**, preserving the behaviour below. The module
path stays `github.com/Caknoooo/go-gin-clean-starter` and the Go directive stays
`go 1.26.0`.

Only seven files import Gin, which makes this look like find-and-replace. It is
not. Almost everything a client can observe about this service is produced by
Gin *defaults* rather than by the handlers: the router's plain-text
`404 page not found`, the bidirectional trailing-slash redirect, the
`ShouldBind` content-type dispatch table whose decoder error strings reach the
response body, the static handler's bodiless 404, the panic recovery's bodiless
500, and the exact `application/json; charset=utf-8` shape of every success.
chi is a router, not a framework: it supplies none of that. The work is
re-creating that inherited surface, byte for byte, in application code.

## Dependencies

Add `github.com/go-chi/chi/v5 v5.3.2`. Remove `github.com/gin-gonic/gin` and
`github.com/gin-contrib/sse` from `go.mod`, `go.sum`, every import and every API
usage — no shim, no adapter, no alias, no `gin.Context` lookalike.
`github.com/Caknoooo/go-pagination` must go with it: its own `go.mod` requires
Gin and its `BindPagination` takes a `*gin.Context`, so leaving it keeps Gin in
the lockfile. Keep every other requirement. The module cache at
`/go/pkg/mod/cache/download` is the only proxy (`GOPROXY=file://…`,
`GOSUMDB=off`); there is no network.

## Packages and interfaces

The surface Gin used to own becomes three new packages. **These names are
graded**: the hidden suite imports them directly, so the spelling of every
exported identifier below is part of the contract.

```text
pkg/httpx    type Router struct { *chi.Mux; … } with methods
                 Get, Head, Post, Put, Delete(pattern string, handler http.HandlerFunc)
                 With(...func(http.Handler) http.Handler) *Router
             NewServer() *Router
             JSON(w http.ResponseWriter, code int, obj any)
             Status(w http.ResponseWriter, code int)
             NotFound(w http.ResponseWriter, r *http.Request)
             Recover(next http.Handler) http.Handler
             Logger() func(http.Handler) http.Handler
             type Matcher interface { Match(*chi.Context, string, string) bool }
             RedirectTrailingSlash(m Matcher) func(http.Handler) http.Handler
             Static(r *Router, relativePath, root string)
             Dir(root string, listDirectory bool) http.FileSystem
             type OnlyFilesFS struct { FileSystem http.FileSystem }
             ContextKeyUserID, ContextKeyToken (an unexported key type, not string)
             Set(*http.Request, key, any) *http.Request
             Get(*http.Request, key) (any, bool)
             MustGet(*http.Request, key) any
             DefaultWriter (assignable from an *os.File; defaults to os.Stdout)
             SetMode(value string), IsDebugging() bool
             EnvGinMode, DebugMode, ReleaseMode, TestMode
             DebugPrintListening(address string)
pkg/binding  type Binding interface { Name() string; Bind(*http.Request, any) error }
             Default(method, contentType string) Binding
             ContentType(*http.Request) string
             ShouldBind(*http.Request, any) error
             ShouldBindWith(*http.Request, any, Binding) error
             ShouldBindQuery(*http.Request, any) error
             JSON, XML, Form, Query, FormMultipart, ProtoBuf, MsgPack, YAML, TOML, BSON
             and the MIME* constants
pkg/pagination  PaginationRequest{Page, PerPage int; Search, Sort, Order string}
             with GetOffset() int and GetLimit() int
             PaginationResponse{Page, PerPage int; MaxPage, Total int64}
             PaginatedResponse{Code int; Status, Message string; Data any;
                               Pagination PaginationResponse}
             BindPagination(*http.Request) PaginationRequest
             CalculatePagination(PaginationRequest, int64) PaginationResponse
             NewPaginatedResponse(int, string, any, PaginationResponse) PaginatedResponse
```

`Binding.Name()` returns Gin's names: `form`, `json`, `xml`, `protobuf`,
`msgpack`, `yaml`, `toml`, `multipart/form-data`, `bson`, `query`.

`middlewares.CORSMiddleware()` and `middlewares.Authenticate(jwtService)` both
become `func(http.Handler) http.Handler`.
`modules/auth.RegisterRoutes(server *httpx.Router, injector *do.Injector)` and
`modules/user.RegisterRoutes(server *httpx.Router, injector *do.Injector)` keep
their names and take the router. `config.SetUpInMemoryDatabase()`,
`pkg/constants.DB`, `pkg/constants.JWTService` and
`modules/auth/service.NewJWTService().GenerateAccessToken(userID, role)` keep
theirs. A test assembles the stack as
`httpx.NewServer()` → `server.Use(middlewares.CORSMiddleware())` →
`user.RegisterRoutes` → `auth.RegisterRoutes` → `httpx.Static(server, "/assets", "./assets")`,
so that order must work. Note that chi panics on `Use()` after the first route
is registered, so `NewServer` has to install `NotFound`/`MethodNotAllowed`
before its `Use` calls.

Do **not** use chi's `Route`/`Mount` for the `/api/auth` and `/api/user` groups.
`Mount` additionally registers the prefix, the prefix with a trailing slash and
a catch-all beneath it *for every HTTP method*, which would answer requests Gin
answers with its 404 and would destroy the trailing-slash redirect. Register
absolute paths on the root mux, and keep per-route middleware as `With(...)`.

## Routes

`POST /api/auth/register`, `/login`, `/refresh`, `/logout`,
`/send-verification-email`, `/verify-email`, `/send-password-reset`,
`/reset-password` — **all eight unguarded**, including `/logout`, and registered
for POST only. `GET /api/user` — unguarded, paginated, default ordering
`id asc`. `GET /api/user/me`, `PUT /api/user/{id}`, `DELETE /api/user/{id}` —
each guarded by `middlewares.Authenticate`, which runs before the handler.
`GET` and `HEAD` on `/assets/*`. Nothing else is registered, and no route
answers a method it was not registered for.

A literal segment beats a parameter for the method that has both, but only for
that method. `/me` exists for GET alone, so `GET /api/user/me` reaches the
current-user handler while `PUT /api/user/me` and `DELETE /api/user/me` are
matched by `{id}` and reach the update and delete handlers with `me` as the
identifier — which, by D4 below, they never read. Register absolute paths in the
order given above and this falls out; registering `{id}` for GET as well would
not.

## Graded behaviour

**Unrouted requests.** An unknown path *and* a known path reached with an
unregistered method both return `404`, `Content-Type: text/plain` (exactly that
— no charset parameter), body `404 page not found` (18 bytes, no trailing
newline), no `X-Content-Type-Options`, and the CORS headers. There is no 405
anywhere in this service and no `Allow` header: install the same handler on both
chi's `NotFound` and its `MethodNotAllowed` slot. If something earlier in the
chain already wrote a response, the 404 handler leaves it alone.

**Trailing-slash redirects.** `GET /api/user/` → `301` `Location: /api/user`;
`GET /assets` → `301` `Location: /assets/`; `POST /api/auth/login/` → `307` —
301 for GET, 307 for every other method. These responses carry **no** CORS
headers, because in Gin the redirect is issued before the middleware chain runs,
so the redirect middleware must be registered outermost. The redirect is decided
**per method**: `PUT /api/user/` finds no `PUT /api/user` and is therefore a 404
with no `Location`, and `OPTIONS /api/user/` matches no OPTIONS route at all and
falls through to the CORS preflight's 204. A present `X-Forwarded-Prefix` is
`path.Clean`ed, reduced to `[a-zA-Z0-9/-]`, has repeated slashes collapsed, and
is prepended: `/a$b!c*d` → `/abcd/api/user`, `//x//y` → `/x/y/api/user`, `.` →
`/api/user` (ignored), `/trail/` → `/trail/api/user`.

**Path decoding.** Gin ran with `UseRawPath=false`, so routing happens on the
percent-decoded path, while chi prefers `URL.RawPath` when it is set. Clear
`RawPath` in the outermost middleware. `PUT /api/user/a%2Fb`,
`POST /api/auth/login%2Fx` and `GET /api/user/%2e%2e/user` are therefore all
404s. Matching is literal and case-sensitive: `//api/user`, `/api//user`,
`/api/user/me//`, `/API/user`, `/api/user/ME`, `/api` and `/api/` are 404s.

Four rules follow from decoding once and never cleaning, and all four are
graded. Nothing resolves dot segments before routing, so `.` and `..` are
ordinary literal segments that match no pattern. Exactly one round of decoding
happens, so a *double*-encoded separator survives as data and is a legal
parameter. A decoded separator can therefore move a request onto a different
route rather than failing: `/api/user%2fme` is a request for the guarded
current-user route and answers its `401`, not the listing's `200`. And every
character that is legal inside one segment — a space in either spelling, a plus,
a multibyte rune, an encoded colon, percent, semicolon, question mark or hash —
is just parameter data. The query string takes no part in matching, and the hex
digits' own case is irrelevant.

**The binder dispatch table.** `GET` always binds the form. Otherwise the
Content-Type, stripped at the first space or semicolon, selects the decoder:
`application/json` → json; `application/xml` and `text/xml` → xml;
`application/x-protobuf` → protobuf; `application/x-msgpack` and
`application/msgpack` → msgpack; `application/x-yaml` and `application/yaml` →
yaml; `application/toml` → toml; `multipart/form-data` → multipart;
`application/bson` → bson; **everything else, including an absent Content-Type
and `text/plain`, falls back to form binding — never a 415.** Validation runs
*inside* the binder, with `validator.New()` and `SetTagName("binding")`, not in
the controller.

**Decoder error text.** Every controller echoes the binder's `Error()` string
into its 400 body under `"message":"failed get data from body"`, so those
strings are public API. The ones measured against the baseline:

| Content-Type | body `error` |
|---|---|
| `application/json`, empty body | `EOF` |
| `application/json`, truncated | `unexpected EOF` |
| `application/json`, wrong type | `json: cannot unmarshal number into Go struct field UserLoginRequest.email of type string` |
| `application/xml`, `text/xml` | `EOF` |
| `application/toml` | `toml: expected = after a key, but the document ends there` |
| `application/yaml` | `string was used where mapping is expected` |
| `application/x-protobuf` | `obj is not ProtoMessage` |
| `application/x-msgpack`, `application/msgpack` | `msgpack decode error …` |
| `application/bson` | `EOF` |

Reimplementing nine decoders' error text by hand is not realistic; vendoring
Gin's MIT-licensed `binding` package into `pkg/binding`, carrying its `LICENSE`,
and adapting it from `*gin.Context` to `*http.Request` is the sane route.
Register's binding tags must still reject a malformed address on the `'email'`
tag, a short password on the `'min'` tag and an absent field on the
`'required'` tag, in Gin's
`Key: 'Struct.Field' Error:Field validation for 'Field' failed on the 'tag' tag`
wording. Each request type's own bounds are the `binding` tags it already
carries, and the migration does not change them: enforce what the struct
declares, including `max` and including the rule that an optional field skips
its remaining rules when empty. Several failures are reported one per line, in
field declaration order, joined by newlines; a slice body prefixes each failing
element with `[i]: ` and says nothing about the elements that passed.

**Static files.** `./assets` does not exist in this repository, so every request
under `/assets/` takes the error path and must answer `404` with **no**
`Content-Type`, an empty body and the CORS headers — a different 404 from the
router's. Gin's handler records the 404 before it opens anything and relies on a
buffering response writer, so a later `WriteHeader(200)` from `http.FileServer`
can still replace it; reproduce that writer. `Dir(root, false)` returns an
`*OnlyFilesFS` whose files report an empty `Readdir`; `Dir(root, true)` returns
a plain `http.Dir`. `/assets/*` answers HEAD as well as GET; `/api/user`, being
registered for GET only, does not answer HEAD.

The branch this repository never reaches is graded too, against a mount given a
directory that does exist. A present file is the file server's own answer: its
status, a media type guessed from the name, a byte length and a modification
time. Names are resolved by the file system against its own root rather than
refused, so a parent segment inside the wildcard lands back in the root and
serves the file there, and no number of them reaches a sibling of the root. A
plus in a path is a literal and names no file that a space does.

**JSON rendering.** `application/json; charset=utf-8`, set only when the handler
has not already chosen a Content-Type, carrying `json.Marshal` bytes with **no
trailing newline** — `json.Encoder.Encode` appends one. A status that disallows
a body emits the header alone. `Status(w, code)` writes the status immediately
with no body and no Content-Type; the CORS middleware answers preflight with it.
Because the bytes are `json.Marshal`'s, its escaping is the contract: `<`, `>`
and `&` leave as `\u003c`, `\u003e` and `\u0026`, while any other non-ASCII rune
is emitted literally. A nil slice is `null` and an empty one is `[]`.

**CORS and the guard.** CORS runs on **every** request, including unmatched
ones, setting `Access-Control-Allow-Origin: *`,
`Access-Control-Allow-Credentials: true`, the `Access-Control-Allow-Headers`
list and `Access-Control-Allow-Methods: POST, HEAD, PATCH, OPTIONS, GET, PUT, DELETE`,
and short-circuits any `OPTIONS` with a bodiless `204` that has no
`Content-Type`. The guard rejects with `401`,
`application/json; charset=utf-8` and exactly
`{"status":false,"message":"failed proses request","error":"token not found"}`
when the `Authorization` header is absent, and the same body with
`"token not valid"` for an unrecognised scheme, an unparseable bearer token or a
`Bearer` prefix that is not at the start. All three guarded routes reject the
same way. `POST /api/auth/refresh` with an unknown token is the only other
`401`; a failed login is a `400`.

**Operator stdout.** It is as observable as the socket and nothing in chi
produces it. Every request logs one line to `DefaultWriter` in Gin's shape,
`[GIN] 2006/01/02 - 15:04:05 | %3d | %8v | %15s | %-7s %#v`, with the timestamp
taken at the *end* of the request, Gin's latency ladder (truncate to 10s above a
minute, 10ms above a second, 10µs above a millisecond — so `12ms` prints with at
most two fractional digits, not six), Gin's client-IP order (left-most
`X-Forwarded-For` entry, then `X-Real-IP`, then `RemoteAddr`, falling back to
`RemoteAddr` when the forwarded value is not an address), and ANSI colour only
when the writer is a terminal. The logged path is the request path with the raw
query appended after a `?` when there is one, and nothing appended when there is
not. In debug mode boot prints
`[GIN-debug] [WARNING] Creating an Engine instance with the Logger and Recovery middleware already attached.`,
`[GIN-debug] [WARNING] Running in "debug" mode. Switch to "release" mode in production.`,
` - using env:\texport GIN_MODE=release`, ` - using code:\tgin.SetMode(gin.ReleaseMode)`,
one route line per registration formatted `"%-6s %-25s --> %s (%d handlers)\n"`
with Gin's pattern spelling (`/api/user/:id`, `/assets/*filepath`) and Gin's
handler counts (4 unguarded, 5 guarded), the handler symbol from
`runtime.FuncForPC`, and on listen
`[GIN-debug] [WARNING] You trusted all proxies, this is NOT safe. We recommend you to set a value.`
followed by `[GIN-debug] Listening and serving HTTP on <addr>`. The table is
printed as routes are registered, so its order is the registration order and it
holds exactly one row per registration — the two static methods share a row
each and the same handler symbol. A path wider than its column is not
truncated. The proxy warning is one format string containing a newline, so its
second line carries no `[GIN-debug]` tag. `SetMode` accepts
`debug`, `release` and `test`, panics with
`gin mode unknown: nonsense (available mode: debug release test)` on anything
else, selects test mode under `go test`, and `release` silences the banner and
the route table.

## Migrate, do not refactor

Carry these pre-existing defects over **unchanged**. Each is client-observable,
so fixing any of them breaks parity.

- **D1** `POST /api/auth/logout` is unguarded, yet `Logout` demands `user_id`
  from the request context. `MustGet` must panic with `Key "user_id" does not exist`
  and the recovery middleware must answer with a bodiless `500` that has no
  `Content-Type`. Recovery leaves successful responses untouched.
- **D2** `?search=` filters the data query but not the count query, so
  `"data":[]` can sit alongside `"total":2`.
- **D3** `BindPagination` clamps `per_page` to ≤100 and ignores a non-numeric or
  sub-1 `page`, a sub-1 `per_page` and an `order` outside `asc`/`desc`
  (defaults: page 1, per_page 10, order `asc`) — and then a *discarded* second
  query bind overwrites the clamp, so `GET /api/user?per_page=1000` echoes back
  `"per_page":1000`. A page beyond the end is still a 200 echoing `"page":99`.
- **D4** `PUT /api/user/{id}` never reads `{id}`: it updates the token's subject,
  so addressing another user's identifier still updates the caller. `DELETE`
  likewise removes the caller.
- **D5** `UserValidation`/`AuthValidation` declare `validate` tags against DTOs
  that carry only `binding` tags, so `Struct()` always returns nil and the
  `"Validation failed"` 400 branch is unreachable. Keep it unreachable.
- **D6** `AuthValidation` registers a custom `email` rule shadowing the library
  built-in.
- **D7** the `Makefile` `test:` target points at a `./tests` directory that does
  not exist.
- **D8** `config/email.go`, `database/entities/user_entity.go`,
  `script/example_script.go` and `script/script.go` are not `gofmt`-clean at the
  base commit and must stay exactly that way — `gofmt -l .` lists those four and
  nothing else. The exhaustiveness is graded in both directions: each of the four
  still reports, and no other file does, so code written for the migration must
  itself be formatted.

Leave `README.md`, `docker-compose.yml`, `docker/`, `Makefile`, `.air.toml`,
`.env.example`, `create_module.sh`, the mail templates and the seed JSON alone
apart from the framework name where it genuinely names the framework. These are
compared against the base commit: the ones that never name a framework must match
byte for byte, and for the three that do, every line that names neither the old
nor the new framework must still match. Keep the
deployment contract: `.env`, `GOLANG_PORT` (default `8888`), `APP_ENV=localhost`,
the `Caknoo` banner, `./assets`, and `--migrate`, `--seed`, `--script`. Keep the
CI workflows' triggers, jobs, Go version and commands.

Port the nine existing tests in `modules/auth/tests/` and `modules/user/tests/`
without deleting, disabling, skipping or weakening any of them, and add tests
for the surface you now own.

## Done when

```bash
go build ./...                                                      # exit 0
go vet ./...                                                        # exit 0
go test -count=1 ./modules/auth/tests/... ./modules/user/tests/...  # ok, ok
grep -rn '"github.com/gin-gonic' --include='*.go' .                 # no matches
grep -c 'gin-gonic\|go-pagination' go.mod go.sum                    # 0, 0
```

## Scoring

Independent immutable fixtures grade 13 equally weighted behaviour groups; every native assertion
in a group must pass. The behaviour score is passed groups / 13. An LLM judge also reviews your
final code and your work process against 27 instruction-following, code-quality and process
criteria. Reward is 0.8 x behaviour + 0.2 x judge. The repository's own tests remain available for
development; do not modify a test to produce a score.

An unchanged or empty repository scores 0 as an absent migration.

A tree that does not build, or whose tests cannot be collected, fails every group. Infrastructure
failures are verifier errors (ungraded) rather than scores.
