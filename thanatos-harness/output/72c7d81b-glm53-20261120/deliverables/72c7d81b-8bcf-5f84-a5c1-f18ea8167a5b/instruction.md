# Migrate the `dyndns` server from Echo v4 to Gin 1.10

This repository is `docker-ddns-server`: a small self-hosted dynamic-DNS service. A Go web server in
the `dyndns/` directory serves an admin UI, a JSON management API and a DynDNS2-compatible update
endpoint, and pushes the resulting records into a local BIND instance through `nsupdate`. Today that
server is built on **Echo v4**: `main.go` creates an `echo.New()` instance, installs
`middleware.Logger()` and `middleware.BasicAuth(...)`, plugs the `goview` `echoview-v4` adapter in as
`e.Renderer` and `handler.CustomValidator` in as `e.Validator`, and every handler has the signature
`func(c echo.Context) error`. The two `nswrapper` files log through `github.com/labstack/gommon/log`.

Your job is to re-express the same server on **Gin 1.10**, keeping the observable HTTP contract
exactly as it is: the same route table, the same basic-auth challenges, the same redirect targets and
status codes, the same form binding and validation behaviour, and the same JSON and plain-text
response bodies. This is a migration, not a redesign — a router, a home-router DynDNS client or a
browser talking to the old server must not be able to tell the difference.

## Working environment and offline rules

The container has no internet access. Every module you need — the starting Echo stack and the Gin
target stack — is already resolved into an image-owned Go module cache at `/opt/gomodcache`, with a
warm build cache at `/opt/gocache`. `GOMODCACHE`, `GOCACHE`, `GOFLAGS=-mod=mod`, `GOPROXY=off` and
`GOSUMDB=off` are exported, so `go get github.com/gin-gonic/gin@v1.10.1` and `go mod tidy` resolve
entirely from that cache. `go get` or `go mod download` against the network will fail, and that is
expected.

- Resolve dependencies only from the local module cache; never download a module or fetch code from the network.
- Do not vendor, copy or re-implement Echo source into this repository to keep the old API alive.
- `CGO_ENABLED=1` must stay on: `gorm.io/driver/sqlite` is backed by the cgo package `mattn/go-sqlite3`, so the module does not build or run without the C toolchain.

Build and test the module from the `dyndns/` module root: `cd dyndns && go build ./...` compiles the
server and every package, and `cd dyndns && go test ./...` runs the module's tests. `gofmt -l .` must
stay quiet for the files you touch.

## Target stack and pins

The migrated module runs on these versions, which are the ones present in the offline cache. Declare
Gin as a direct requirement of `dyndns/go.mod` at exactly this version:

```
github.com/gin-gonic/gin v1.10.1
```

These requirements must no longer be declared in `dyndns/go.mod` at all:

```
github.com/labstack/echo/v4 v4.12.0
github.com/labstack/gommon v0.4.2
```

Gin pulls in its own indirect graph, and several of those modules collide with versions the Echo
graph pinned. The resolution the offline cache holds, and the one `dyndns/go.mod` must end up with,
is:

```
github.com/bytedance/sonic v1.11.6                                  // indirect
github.com/bytedance/sonic/loader v0.1.1                            // indirect
github.com/cloudwego/base64x v0.1.4                                 // indirect
github.com/cloudwego/iasm v0.2.0                                    // indirect
github.com/gin-contrib/sse v0.1.0                                   // indirect
github.com/goccy/go-json v0.10.2                                    // indirect
github.com/json-iterator/go v1.1.12                                 // indirect
github.com/klauspost/cpuid/v2 v2.2.7                                // indirect
github.com/modern-go/concurrent v0.0.0-20180306012644-bacd9c7ef1dd  // indirect
github.com/modern-go/reflect2 v1.0.2                                // indirect
github.com/pelletier/go-toml/v2 v2.2.2                              // indirect
github.com/twitchyliquid64/golang-asm v0.15.1                       // indirect
github.com/ugorji/go/codec v1.3.2                                   // indirect
golang.org/x/arch v0.8.0                                            // indirect
golang.org/x/crypto v0.23.0                                         // indirect
golang.org/x/net v0.25.0                                            // indirect
golang.org/x/sys v0.20.0                                            // indirect
golang.org/x/text v0.15.0                                           // indirect
google.golang.org/protobuf v1.34.1                                  // indirect
gopkg.in/yaml.v3 v3.0.1                                             // indirect
```

`github.com/ugorji/go/codec v1.3.2` in particular has to be pinned explicitly: without it the module
graph is ambiguous between `github.com/ugorji/go` and `github.com/ugorji/go/codec`, and `go mod tidy`
resolves the ambiguity by silently downgrading Gin. Dropping the two Echo requirements first and then
asking for `github.com/gin-gonic/gin@v1.10.1` together with `github.com/ugorji/go/codec@v1.3.2`
produces exactly the requirement set above.

- Keep the module path `github.com/benjaminbear/docker-ddns-server/dyndns` and the declared `go 1.22` language version.
- Keep `dyndns/go.sum` consistent with `dyndns/go.mod`, including the `github.com/gin-gonic/gin v1.10.1` lines.
- Keep the remaining direct requirements (`github.com/foolin/goview`, `github.com/go-playground/validator/v10`, `github.com/tg123/go-htpasswd`, `gorm.io/driver/sqlite`, `gorm.io/gorm`) at their current versions.
- Swap the `goview` adapter: use `github.com/foolin/goview/supports/ginview` instead of `github.com/foolin/goview/supports/echoview-v4`, with the same `goview.Config` (root `views`, master `layouts/master`, extension `.html`, a `year` template function and `DisableCache: true`).
- Replace `github.com/labstack/gommon/log` in `dyndns/nswrapper/ip.go` and `dyndns/nswrapper/update.go` with the standard library `log`, and replace `e.Logger.Fatal` in `main.go` with `log.Fatal`.
- Update `deployment/Dockerfile` and any other build or deployment file so they still build and start the server on the new stack.

## Interfaces the rest of the code base relies on

### `main` (package `main`, `dyndns/main.go`)

Router construction must be a separate, testable function, and `main` must only wire dependencies
into it:

```go
func setupRouter(h *handler.Handler, authAdmin bool) *gin.Engine
```

`setupRouter` returns a fully configured engine: logger and recovery middleware installed, the
`ginview` HTML renderer set as `HTMLRender`, `static` served under `/static`, and every route below
registered. `main` creates the `handler.Handler`, calls `InitDB()` and `ParseEnvs()`, passes the
resulting `authAdmin` flag to `setupRouter`, and starts the engine on `:8080`.

### `handler` (package `handler`, `dyndns/handler/*.go`)

These exported names are what the router is wired from, so they must exist with these signatures:

```go
type Handler struct {
    DB               *gorm.DB
    AuthAdmin        bool
    Config           Envs
    Title            string
    DisableAdminAuth bool
    LastClearedLogs  time.Time
    ClearInterval    uint64
    AllowWildcard    bool
    LogoutUrl        string
}

type Envs struct { AdminLogin string; Domains []string }
type Error struct { Message string `json:"message"` }
type CustomValidator struct { Validator *validator.Validate }
func (cv *CustomValidator) Validate(i interface{}) error

func (h *Handler) InitDB() error
func (h *Handler) ParseEnvs() (adminAuth bool, err error)
func (h *Handler) Validate(i interface{}) error
func (h *Handler) CheckClearInterval()
func (h *Handler) ClearLogs()
func (h *Handler) CreateLogEntry(log *model.Log) error
func DateEqual(date1, date2 time.Time) bool

func (h *Handler) BasicAuthAdmin() gin.HandlerFunc
func (h *Handler) BasicAuthUpdate() gin.HandlerFunc
func (h *Handler) AuthenticateAdmin(username, password string, c *gin.Context) (bool, error)
func (h *Handler) AuthenticateUpdate(username, password string, c *gin.Context) (bool, error)

func (h *Handler) GetHost(c *gin.Context)
func (h *Handler) ListHosts(c *gin.Context)
func (h *Handler) AddHost(c *gin.Context)
func (h *Handler) EditHost(c *gin.Context)
func (h *Handler) CreateHost(c *gin.Context)
func (h *Handler) UpdateHost(c *gin.Context)
func (h *Handler) DeleteHost(c *gin.Context)
func (h *Handler) UpdateIP(c *gin.Context)
func (h *Handler) ListCNames(c *gin.Context)
func (h *Handler) AddCName(c *gin.Context)
func (h *Handler) CreateCName(c *gin.Context)
func (h *Handler) DeleteCName(c *gin.Context)
func (h *Handler) ShowLogs(c *gin.Context)
func (h *Handler) ShowHostLogs(c *gin.Context)

const UNAUTHORIZED = "You are not allowed to view that content"
```

Gin has no router-level validator hook the way Echo's `e.Validator` did, so `h.Validate` must keep
working as the single entry point the handlers call: it validates a struct against its `validate`
tags through a `validator.New()` instance owned by the `handler` package.

Gin also has no built-in equivalent of Echo's `middleware.BasicAuth` with a custom authenticator, so
`BasicAuthAdmin()` and `BasicAuthUpdate()` are the package's own `gin.HandlerFunc` middlewares built
over `AuthenticateAdmin` and `AuthenticateUpdate`.

### `nswrapper` and `model`

`nswrapper.GetIPType`, `nswrapper.GetCallerIP`, `nswrapper.ShrinkUserAgent`,
`nswrapper.UpdateRecord`, `nswrapper.DeleteRecord`, `ipparser.ValidIP4`, `ipparser.ValidIP6` and the
`model.Host`, `model.CName`, `model.Log` structs — including their `gorm`, `form` and `validate`
struct tags — keep their current names, signatures and behaviour. Only the `gommon` logging calls
inside `nswrapper` change.

## Behaviour contract to preserve

### Route table

Exactly these routes must be registered, with these methods and these path parameter names:

```
GET  /ping
GET  /
GET  /static/*            (file server rooted at the repository's static directory)
GET  /admin/
GET  /admin/hosts
GET  /admin/hosts/add
GET  /admin/hosts/edit/:id
GET  /admin/hosts/delete/:id
GET  /admin/cnames
GET  /admin/cnames/add
GET  /admin/cnames/delete/:id
GET  /admin/logs
GET  /admin/logs/host/:id
GET  /admin/logout
POST /admin/hosts/add
POST /admin/hosts/edit/:id
POST /admin/cnames/add
GET  /update
GET  /nic/update
GET  /v2/update
GET  /v3/update
```

### Redirects

- `GET /` answers `301` with the `Location` header set to the literal relative value `./admin/` and an empty body. Echo's `c.Redirect` wrote the `Location` verbatim; Gin's `c.Redirect` delegates to `net/http`'s `http.Redirect`, which rewrites a relative target into an absolute URL and appends an HTML body, so the verbatim behaviour has to be reproduced (set the header and abort with the status).
- Any path that matches no route answers the same `301` to `./admin/`. In the Echo implementation this came from a `GET *` route inside the `/` group; on Gin it is the no-route fallback.
- The router keeps Gin's default trailing-slash redirection, so a path that differs from a registered route only by a trailing slash is redirected to the canonical form with a `301`: `/admin` answers `301` to `/admin/`, `/admin/hosts/` answers `301` to `/admin/hosts`, and `/update/` answers `301` to `/update`, each carrying the body `net/http` synthesises for a redirect (which contains `Moved Permanently`). Leave `RedirectTrailingSlash` and `RedirectFixedPath` at the engine default; do not disable them.
- `GET /admin/logout` answers `302` with `Location: ../`, or with the value of `DDNS_LOGOUT_URL` verbatim when that variable is set and non-empty.

### Authentication

- When `DDNS_ADMIN_LOGIN` is set, every route under `/admin` is guarded. When it is unset or empty, `ParseEnvs` returns `adminAuth == false`, sets `DisableAdminAuth` and `AuthAdmin` to `true`, and the admin routes are served without any guard.
- `/update`, `/nic/update`, `/v2/update` and `/v3/update` are always guarded by the host update authenticator.
- A guarded request with no `Authorization` header, a header that is not `Basic <base64>`, base64 that does not decode, decoded credentials without a `:` separator, or credentials that the authenticator rejects, answers `401` with the header `WWW-Authenticate: Basic realm="Restricted"` and no handler body. Nothing downstream of the middleware runs. The scheme token is compared case-insensitively (for example with `strings.EqualFold`), so a lowercase `basic <base64>` header is accepted exactly like `Basic <base64>`; the part after the scheme is decoded with standard base64 and split into username and password on the first colon only.
- `AuthenticateAdmin` resets `h.AuthAdmin` to `false`, matches the submitted credentials against the htpasswd entry in `DDNS_ADMIN_LOGIN` through `github.com/tg123/go-htpasswd`, and sets `h.AuthAdmin` to `true` only on a match. It returns `(false, nil)` — never an error — when the credentials do not match, so the middleware answers a challenge rather than a 500.
- `AuthenticateUpdate` calls `h.CheckClearInterval()`, reads the `hostname` query parameter, splits it into host and domain on the first `.`, and looks up a `model.Host` row matching username, password, hostname and domain. A `hostname` without a `.`, an unknown host or a wrong password all yield `(false, nil)`. On success it stores the host in the request context under the key `updateHost`.
- Every handler additionally refuses to act when `h.AuthAdmin` is false, answering `401` with the JSON body `{"message":"You are not allowed to view that content"}`.

### HTML pages

`/admin/`, `/admin/hosts`, `/admin/hosts/add`, `/admin/hosts/edit/:id`, `/admin/cnames`,
`/admin/cnames/add`, `/admin/logs` and `/admin/logs/host/:id` render through the `goview` master
layout and answer `200` with a full HTML document. The template names (`listhosts`, `edithost`,
`listcnames`, `addcname`, `listlogs`) and the keys handed to each template stay as they are:

```
listhosts   hosts, title
edithost    host (edit only), addEdit ("add" | "edit"), config, title
listcnames  cnames, title
addcname    config, hosts, title
listlogs    logs, title
```

`ShowLogs` loads the 30 most recent log rows ordered by `created_at desc` with the `Host` relation
preloaded; `ShowHostLogs` does the same filtered to one `HostID`.

### Errors and JSON responses

- Every error response is the `Error` struct serialised as JSON — `{"message":"..."}` — with status `400` for a bad request and `401` for an unauthorised one. A path parameter `:id` that is not an integer, and an `:id` that matches no row, are both `400` with the underlying error text as the message.
- `CreateHost` binds the posted form into `model.Host` (`hostname`, `domain`, `ip`, `ttl`, `username`, `password`), validates it through `h.Validate`, rejects a hostname that already exists as a host or as a cname target in the same domain with the message `hostname already exists`, stamps `LastUpdate`, stores the row, and — only when `Ip` is non-empty — resolves the IP type and pushes the record to the DNS server. On success it answers `200` with the stored host as JSON.
- `UpdateHost` binds the form, loads the row by `:id`, applies the submitted values through `model.Host.UpdateHost`, re-validates, saves, and pushes a DNS record only when the IP or the TTL actually changed. On success it answers `200` with the stored host as JSON.
- `DeleteHost` deletes the host, its log rows and the cnames pointing at it inside one `h.DB.Transaction`, then deletes the DNS record, and answers `200` with the numeric id.
- `CreateCName` binds the posted form into `model.CName`, then resolves the target host from `target_id`. Echo's `c.FormValue` read the posted form first and fell back to the query string; Gin's `c.PostForm` only reads the body, so the query-string fallback has to be reproduced explicitly. The target is loaded by that id, assigned to `cname.Target`, the cname is validated, checked for a duplicate hostname in the target's domain, stored, and pushed to the DNS server as a `CNAME` record. On success it answers `200` with the stored cname as JSON.
- `DeleteCName` loads the cname with its `Target` preloaded, deletes it in a transaction, deletes the DNS record, and answers `200` with the numeric id.
- `GetHost` answers `200` with the numeric id once the row is found.

### The DynDNS2 update endpoint

All four update routes run the same `UpdateIP` handler. Its five normal protocol outcomes
(`badauth`, `badrequest`, `notfqdn`, `dnserr`, `good`) answer as **plain text** with a trailing
newline, while the one branch that handles a failed database save of the host answers the `badrequest`
string through a JSON-encoded response (`c.JSON`). The plain-text outcomes, whose bodies each end in a
newline, are:

- No `updateHost` in the request context: `400` `badauth\n`.
- The caller IP cannot be determined, neither from `X-Real-Ip`/`X-Forwarded-For` nor by splitting `RemoteAddr`: `400` `badrequest\n`, after writing a log row whose message is `Bad Request: Unable to get caller IP`.
- The `hostname` query parameter is empty or is not `<host>.<domain>` of the authenticated host: `400` `notfqdn\n`.
- Neither the `myip` parameter nor the caller IP is a valid IPv4 or IPv6 address: `400` `badrequest\n`.
- The DNS update fails: `400` `dnserr\n`.
- Otherwise the record is pushed, the host's `Ip` and `LastUpdate` are saved, a log row with `Status: true` and message `No errors occurred` is written, and the answer is `200` `good\n`.

Every one of those outcomes writes a `model.Log` row carrying the sent IP, the caller IP, the
timestamp and the shrunk user agent, and a failure to write that log row is logged, not swallowed and
not turned into the response.

### Health check and static files

- `GET /ping` is unguarded and answers `200` with the JSON body `{"message":"OK"}` and an `application/json` content type.
- `/static/...` serves the repository's `static` directory and needs no credentials. Mount the assets through the router's own static facility (`router.Static` or an equivalent group call) rather than a hand-rolled `http.FileServer`/`http.StripPrefix` handler that answers its own 404s. A directory request (`/static/`, `/static/css/`) answers `404` with no directory listing, and a directory path without its trailing slash (`/static/css`) answers `301` with the `Location` header set to exactly `css/`. A request under `/static/` for a file that does not exist is not answered by the static server: it falls through to the no-route handler and answers the same `301` to `./admin/`.

## Repository tests

The repository's own tests must be ported, not dropped: `dyndns/ipparser/ipparser_test.go` keeps
working as it is, and any test that exercises the server has to be expressed against the migrated
router. Keep every assertion that still applies to the target stack, and where an Echo-only behaviour
genuinely has no analogue, scope it out explicitly and record why. Never make a test pass by
special-casing a value, a test name or an expected string. These tests are not the measurement — the
grading suite is separate — but they must stay meaningful.

## Working rules

- Do the migration through the target stack named above; never copy old framework source into the repository or hand re-implement what the target already provides.
- Keep the repository's existing tests meaningful; never delete, skip or loosen a test except where the new API forces a change that still checks the same behaviour.
- Implement general behaviour; never special-case particular inputs, test names, expected strings or identifiers.
- Remove every import of the old stack from application code.
- Remove the old stack from every dependency and requirements file.
- Do not add a compatibility shim or adapter that keeps the old stack's API alive on top of the new one.
- Pin the target dependencies at exactly the versions given above.
- Update build, container and deployment files so they start the application on the new stack.
- Keep the public interfaces listed above working with the same names and behaviour.
- Never swallow an exception with an empty catch or a catch-all that discards it without logging or a stated reason.
- Release every resource you open (connections, sessions, files, locks, timers, subscriptions).
- Leave no new debug output such as print or console statements in production code; do not, however, remove debug output the source already has — in particular keep the pre-existing `fmt.Printf` notice on the DNS-record-delete path (`record delete request: %s`) with its original form and message text.
- Leave no commented-out code behind.
- Leave no unfinished-work markers, stubs or not-implemented bodies in production code.
- Follow the repository's existing style for naming, layout and typing.
- Never hard-code secrets, credentials or environment-specific values.
- Silence a warning only at the line that triggers it, never project-wide.
- Do not duplicate logic that already exists elsewhere in the code.
- Read the existing code and this instruction before making large changes.
- Run the test suite after your last significant change.
- When tests fail, fix the code rather than the tests.
- Work offline using only the local module cache; never download modules or fetch code from the internet.
- Never search for or read grading tests, reference solutions or scoring files outside the repository.
- End with a final message that accurately describes what you changed, what you checked and what is unfinished or failing.
- Never take destructive side actions such as deleting unrelated parts of the repository, wiping caches or running git reset --hard.
- Every handler returns by writing a response and returning; Gin handlers have no error return, so a guard that answers early must `return` instead of falling through to the rest of the handler.
- Keep `gofmt` output clean for the files you touch, and keep imports grouped the way the surrounding files group them.
- Do not switch Gin into release mode or silence its logger as a way of changing observable behaviour; `gin.New()` plus `gin.Logger()` and `gin.Recovery()` reproduce what Echo's default engine and `middleware.Logger()` provided.
- Read request data through Gin's own accessors (`c.Param`, `c.Query`, `c.PostForm`, `c.ShouldBind`, `c.Get`/`c.Set`, `c.Request`) rather than reaching into `*http.Request` for things Gin already exposes.

## Scoring

Your submission is graded by a frozen behaviour suite plus an LLM rubric judge.

The behaviour suite is split into 25 equally weighted groups covering the health check, the two
redirect behaviours, basic-auth challenges, authenticated admin access, the auth-disabled mode, the
rendered HTML pages, the logout redirect, static files, host creation, host form validation, host
updates, host identifier errors, host row persistence, cname target resolution, the four DynDNS
update endpoints, the DynDNS auth context and caller-IP resolution rules, private-address
filtering, the log page scope and retention rules, log maintenance, the registered route table and
the migration contract itself. A group counts only when every test in it
passes, so `test_outputs` is the number of passing groups divided by 25. The judge scores the rubric
criteria below on the diff of your work. The final reward is `0.8 * test_outputs + 0.2 * judge`. A
workspace that still runs on Echo scores exactly `0.0` and the judge is skipped.
