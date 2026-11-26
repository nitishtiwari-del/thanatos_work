# TRUTH — docker-ddns-server: Echo v4 → Gin 1.10

Private notes for graders and QC. Never shipped to the agent.

## QC remediation (2026-11-20)

A delivery-gate QC pass corrected a grouping defect and grounded the scored behaviours in
`instruction.md`. Only `tests/config.json`, `instruction.md` and this `TRUTH.md` were touched; nothing
under `trajectories/`, and no other `tests/` file, was changed.

- **Four cross-cutting tests de-gated.** `TestStaticMissingFileFallsBackToCatchAllRedirect`,
  `TestStaticDirectoryRequestsAnswerNotFound`, `TestTrailingSlashVariantsUseRouterRedirects` and
  `TestCNameEmptyFormTargetFallsBackToQuery` previously sat in all 25 groups, so a single fault in any
  one of them failed every group and zeroed the whole `0.8` `test_outputs` share
  (`test_outputs.py:344`, `groups[key] = not failed`). Each is now re-homed into exactly one owning
  group: the two static tests into `static_assets`, the trailing-slash test into `route_table`, and
  the cname-form test into `cname_target_resolution`. Still 25 groups, still all 53 tests scored.
- **Group descriptions corrected.** The now-false "Also guards cross-cutting router invariants the
  migration must preserve everywhere: …" sentence was stripped from all 25 group descriptions, and a
  targeted sentence was added to the three new owners.
- **`test_ids` completed 23 → 53** so `missing_tests` (`test_outputs.py:349`) reports the full set;
  `test_ids` feeds only that list and cannot affect reward.
- **`instruction.md` groundings.** Six smallest-possible additions ground behaviours the brief
  previously left unstated: (1) Gin's default trailing-slash `301` redirects (`/admin`→`/admin/`,
  `/admin/hosts/`→`/admin/hosts`, `/update/`→`/update`, body containing `Moved Permanently`) and
  leaving `RedirectTrailingSlash`/`RedirectFixedPath` at the engine default; (2) static directory
  requests answering `404` with no listing, `/static/css` answering `301` with `Location: css/`, and
  the assets mounted through `router.Static` rather than a hand-rolled
  `http.FileServer`/`http.StripPrefix` handler; (3) a missing static file falling through to the
  no-route handler's `301` to `./admin/`; (4) the Basic scheme token compared case-insensitively
  (`strings.EqualFold`), lowercase `basic` accepted, standard base64 decode, split on the first colon
  only; (5) the "never JSON" claim replaced so the five normal `UpdateIP` outcomes answer plain text
  with a trailing newline while the failed-database-save branch answers `badrequest` through `c.JSON`,
  matching judge criterion TS-32; (6) the debug-output rule scoped to NEW output, explicitly
  preserving the pre-existing `fmt.Printf("record delete request: %s", …)` DNS-delete notice that
  judge criterion TS-34 rewards.
- **Delivered rollout artifacts left untouched.** `trajectories/claude-opus-5/run_1`'s recorded
  `reward.json`, `final_score.md` and `native-summary.json` (reward `0.1593`) were deliberately NOT
  regenerated and still reflect the PRE-fix grouping. That rollout passed 52/53 tests — its one
  failure being `TestTrailingSlashVariantsUseRouterRedirects` — and under the old all-25-groups
  tripwire scored 0/25 groups → `test_outputs` 0.0 → reward `0.1593` (judge ≈ 0.797). Under the fixed
  grouping the identical diff fails only `route_table`, scoring 24/25 groups → `test_outputs` 0.96 →
  reward `0.9273`.

## Provenance

| | |
|---|---|
| Fork | https://github.com/Zahgon/docker-ddns-server |
| Parent (upstream) | https://github.com/benjaminbear/docker-ddns-server |
| Base commit (`metadata.base_commit`) | `6cc20a66e51f1782a9c392488458738099f5f94f` |
| Reference / golden commit (`metadata.golden_commit`, `metadata.reference_commit`) | `1397e530c942cada34cb4f9a6a3e4f7efe538d4a` — the Echo → Gin migration |
| Ahead commits | 1 (the single migration commit above) |
| Patch stats | 10 files changed, 514 insertions(+), 226 deletions(-) |
| Module location | `dyndns/` — `go.mod`/`go.sum` are **not** at the repository root (`metadata.repo_subdir = "dyndns"`) |
| Licence | upstream; `LICENSE` untouched by the gold patch |

`solution/fix.patch` is the squashed `git diff base..reference`, applied verbatim by
`solution/solve.sh` with `git apply`. It is the authentic upstream fork commit; it was not edited for
this task.

## What the reference fix does, per area

**Module manifest.** `dyndns/go.mod` drops `github.com/labstack/echo/v4 v4.12.0` and
`github.com/labstack/gommon v0.4.2` from the direct requirements and adds
`github.com/gin-gonic/gin v1.10.1`. Gin's graph brings twenty new indirect requirements
(`bytedance/sonic`, `bytedance/sonic/loader`, `cloudwego/base64x`, `cloudwego/iasm`,
`gin-contrib/sse`, `goccy/go-json`, `json-iterator/go`, `klauspost/cpuid/v2`,
`modern-go/concurrent`, `modern-go/reflect2`, `pelletier/go-toml/v2`, `twitchyliquid64/golang-asm`,
`ugorji/go/codec v1.3.2`, `golang.org/x/arch`, `google.golang.org/protobuf`, `gopkg.in/yaml.v3`) and
bumps four shared ones (`golang.org/x/crypto` 0.22.0→0.23.0, `golang.org/x/net` 0.24.0→0.25.0,
`golang.org/x/sys` 0.19.0→0.20.0, `golang.org/x/text` 0.14.0→0.15.0). Echo-only indirects
(`golang-jwt/jwt`, `mattn/go-colorable`, `valyala/bytebufferpool`, `valyala/fasttemplate`,
`golang.org/x/time`) disappear. `dyndns/go.sum` is regenerated to match. The module path
`github.com/benjaminbear/docker-ddns-server/dyndns` and the `go 1.22` directive are unchanged.

**Router (`dyndns/main.go`).** The biggest structural change: route construction moves out of `main`
into `setupRouter(h *handler.Handler, authAdmin bool) *gin.Engine`, so the router can be built in a
test without starting a listener. `echo.New()` becomes `gin.New()` with `gin.Logger()` and
`gin.Recovery()` (Echo's engine installed a recovery handler by default and `middleware.Logger()` was
explicit). `e.Renderer = echoview.New(...)` becomes `router.HTMLRender = ginview.New(...)` with the
identical `goview.Config`. `e.Validator` has no Gin equivalent and moves into the handler package.
`e.Logger.SetLevel`/`e.Logger.Fatal` become the standard library `log.Fatal`.

The gold patch adds a small `redirect(c *gin.Context, code int, url string)` helper, because this is
a genuine behavioural difference between the frameworks: Echo's `c.Redirect` wrote the `Location`
header verbatim, while Gin's `c.Redirect` delegates to `http.Redirect`, which resolves a relative
target against the request URL and appends an HTML body. The helper sets the header and
`c.AbortWithStatus(code)`, so `GET /` still answers `301` with `Location: ./admin/` and an empty
body.

Echo's catch-all `groupPublic.GET("*", ...)` on the `/` group becomes `router.GET("/", ...)` plus
`router.NoRoute(...)`, both pointing at the same `redirectToAdmin` closure — Gin's router rejects a
wildcard that conflicts with the registered `/admin` tree, so the fallback has to be the no-route
handler.

**Handler plumbing (`dyndns/handler/handler.go`).** Three Echo facilities are rebuilt here:

- `middleware.BasicAuth(h.AuthenticateAdmin)` becomes the package's own `basicAuth(authFunc)` returning a `gin.HandlerFunc`, with `parseBasicAuth` (prefix check, base64 decode, `SplitN(..., ":", 2)`) and `basicAuthChallenge` (sets `WWW-Authenticate: Basic realm="Restricted"`, `c.AbortWithStatus(401)`). It is exposed as `(*Handler).BasicAuthAdmin()` and `(*Handler).BasicAuthUpdate()`.
- `e.Validator` becomes a package-level `defaultValidator` plus `(*Handler).Validate(i interface{}) error`, so the handlers keep calling one validation entry point.
- `AuthenticateAdmin`/`AuthenticateUpdate` change signature from `(username, password string, c echo.Context) (bool, error)` to the same with `*gin.Context`, and `c.Set("updateHost", host)` keeps handing the authenticated host to `UpdateIP`.

`log.Println` from the standard library replaces the Echo instance logger throughout.

**Handlers (`host.go`, `cname.go`, `log.go`).** Every handler changes from
`func(c echo.Context) error` to `func(c *gin.Context)`. Because Gin handlers return nothing, each
`return c.JSON(...)` becomes `c.JSON(...)` followed by `return`, and the `UNAUTHORIZED` guard at the
top of each handler now writes the 401 envelope and returns instead of returning an error. `c.Bind`
becomes `c.ShouldBind` (Gin's `c.Bind` would additionally write a 400 and abort, which would change
the response body). `c.Render(code, "listhosts", map[string]interface{}{...})` becomes
`c.HTML(code, "listhosts", gin.H{...})`. `c.String`, `c.JSON`, `c.Param` and `c.QueryParam`→`c.Query`
map across directly, and `c.Request()` becomes the `c.Request` field.

`CreateCName` carries the one subtle data-access difference: Echo's `c.FormValue("target_id")` read
the posted form and fell back to the query string, while Gin's `c.PostForm` only reads the body, so
the gold patch reads `c.PostForm("target_id")` and falls back to `c.Query("target_id")` explicitly.

`UpdateIP` switches from `c.Get("updateHost")` (Echo, single return) to Gin's
`value, exists := c.Get("updateHost")` and keeps all five plain-text outcomes (`badauth`,
`badrequest`, `notfqdn`, `dnserr`, `good`) byte-for-byte, trailing newlines included.

**nswrapper.** `dyndns/nswrapper/ip.go` and `dyndns/nswrapper/update.go` only swap
`github.com/labstack/gommon/log` for the standard library `log` and `log.Info(...)` for
`log.Println(...)`. No other behaviour changes; `nsupdate` is still shelled out to.

**Tests.** The gold commit adds `dyndns/main_test.go` (+107 lines): `newTestRouter` chdirs into a
`t.TempDir()` so `InitDB`'s relative `database/ddns.db` path is harmless, then builds the router
through `setupRouter`, and four tests cover `/ping`, the root redirect, the no-route redirect and the
basic-auth challenge on `/admin/` and `/update`. `dyndns/ipparser/ipparser_test.go` is untouched and
still passes.

## Files changed

`solution/fix.patch` against `6cc20a66`: 13 files, +616 / −283. The upstream gin port
(`1397e530`) touched 10 of them; the delivered patch also renames `dyndns/handler/log.go` to
`dyndns/handler/logs.go` and adds a repository-root `go.mod` plus `doc.go`.

| File | +/− |
|---|---|
| `doc.go` | 8 (added) |
| `dyndns/go.mod` | 32 |
| `dyndns/go.sum` | 84 |
| `dyndns/handler/cname.go` | 94 |
| `dyndns/handler/handler.go` | 95 |
| `dyndns/handler/host.go` | 209 |
| `dyndns/handler/log.go` | 66 (deleted) |
| `dyndns/handler/logs.go` | 75 (added) |
| `dyndns/main.go` | 110 |
| `dyndns/main_test.go` | 107 (added) |
| `dyndns/nswrapper/ip.go` | 4 |
| `dyndns/nswrapper/update.go` | 7 |
| `go.mod` | 8 (added) |
The only removal is `dyndns/handler/log.go`, whose contents move to `dyndns/handler/logs.go`
in the same package. `deployment/Dockerfile` is *not* touched by the gold patch — it builds with
`go mod tidy && go build && go test -v` and is stack-agnostic, so it keeps working. Judge criterion
IF-08 is therefore satisfied by "nothing needed changing", which the judge is asked to read off the
diff; the hidden suite does not test it.

## How verification works

**Hidden suite origin.** The verifier-owned suite in `tests/config.json` `files` is **not** the
reference commit's `dyndns/main_test.go`. It is two files written for this task,
`dyndns/verifier_routes_test.go` (17 tests) and `dyndns/verifier_migration_test.go` (6 tests), both
in `package main` so they can call `setupRouter` directly. Restoring the gold test file therefore
does not auto-pass anything: the hidden suite is strictly broader (it covers the HTML pages, the
logout redirect, static files, host create/update/validation, identifier errors, cname target
resolution, all four DynDNS endpoints, the full route table and the manifest/source contract), and
its helper and test names do not collide with the gold's.

`verifier_routes_test.go` builds its router through a shared `newVerifierRouter(t, authAdmin)` that
links the repository's `views` and `static` trees into a `t.TempDir()` before chdir-ing there, so
both `InitDB`'s relative database path and `goview`'s relative template root resolve. Admin
authentication uses a verifier-owned htpasswd entry
(`verifier-admin:{SHA}4gqNnVgMGhAATMhxquLuyJliRXg=`, password `verifier-secret`) fed through
`DDNS_ADMIN_LOGIN`, which `go-htpasswd`'s `DefaultSystems` accepts.

**Totals.** 53 tests in 25 equally weighted groups. A group passes only when every one of its tests
passes, so `test_outputs` = passing groups / 25, and `reward = 0.8 * test_outputs + 0.2 * judge`.

**Runner.** `tests/test_outputs.py` drives the Go toolchain rather than pytest. It copies the
submission to a scratch tree, deletes **every** `*_test.go` under `dyndns/` that is not one of the
two verifier-owned files (a stale Echo-era test file in `package main` would otherwise break
compilation of the whole test binary, and a planted one could rewrite outcomes), writes the hidden
files, then runs `qc.build_cmd` (`go build ./...`) and `qc.test_cmd`
(`go test -count=1 -json -timeout 180s ./...`) from `dyndns/`. The `-json` event stream is folded
into one outcome per top-level test, keyed `<package dir relative to the tree>::<TestName>` — so
`dyndns::TestPingAnswersOKJSON` — with Go subtests collapsed onto their parent. `replace_dirs` is
empty: this repository has no test directory to replace, the per-file purge does the work.

Before building, the runner also rejects a submission whose `legacy_patterns`
(`github.com/labstack/echo`, `github.com/labstack/gommon`, `goview/supports/echoview`,
`echo.Context`, `middleware.BasicAuth(`) still appear in a non-test module source, and one whose
`go.mod` does not require `github.com/gin-gonic/gin` at exactly `v1.10.1`.

**Test env.** `CI=1`, `TZ=UTC`, `GIN_MODE=test`, `CGO_ENABLED=1`, `GOFLAGS=-mod=mod`, `GOPROXY=off`,
`GOSUMDB=off`, `GOTOOLCHAIN=local`, `GOPATH=/opt/go`, `GOMODCACHE=/opt/gomodcache`,
`GOCACHE=/opt/gocache`, `VERIFIER_BUILD_TIMEOUT=900`, `VERIFIER_BOOT_TIMEOUT=180`.
`CGO_ENABLED=1` is mandatory, not cosmetic: `gorm.io/driver/sqlite` is backed by the cgo package
`mattn/go-sqlite3`, and with `CGO_ENABLED=0` the module compiles but `InitDB` fails at run time and
every HTTP test fails. The suite opens no socket (`httptest.NewRecorder` only) and reaches no DNS
server.

**No nsupdate in the image.** `bind9-utils`/`dnsutils` are deliberately **not** installed. The hidden
suite never drives a code path that shells out to `/usr/bin/nsupdate`: hosts are created without an
`Ip`, host updates leave IP and TTL untouched, and the cname cases are discriminated by the
duplicate-hostname check and the target lookup, both of which fire before `nswrapper.UpdateRecord`.
That keeps the graded outcomes independent of whether a DNS server answers.

**Absent rule.** A workspace is "unmigrated" (reward exactly 0.0, judge skipped) when any of:
`dyndns/go.mod` is missing or still requires `github.com/labstack/echo` or
`github.com/labstack/gommon`; `dyndns/go.mod` does not mention `github.com/gin-gonic/gin`;
`dyndns/go.sum` is missing or does not pin Gin; `dyndns/main.go`, `dyndns/handler/handler.go`,
`dyndns/handler/host.go`, `dyndns/handler/cname.go` or `dyndns/handler/logs.go` is missing or still
imports Echo; `dyndns/main.go` still calls `echo.New` or names `echo.Context`;
`dyndns/nswrapper/ip.go` or `dyndns/nswrapper/update.go` is missing or still logs through
`labstack/gommon`. All of the file-content rules fire on the untouched base commit; none fires on the
gold.

**Expected probes.** Oracle (gold patch applied) = 25/25 groups, `test_outputs` 1.0; nop (untouched
base commit) = 0.0 via the absent rule. Verified locally with the reference commit checked out, the
hidden suite files planted and the image-equivalent offline module cache: 53/53 tests pass, 25/25
groups pass, `go build ./...` and `go test ./...` succeed with `GOPROXY=off`.

## Pitfalls an agent is likely to hit

1. **Gin downgrades Gin.** `go mod tidy` after a naive `go get github.com/gin-gonic/gin@v1.10.1` resolves the `github.com/ugorji/go` vs `github.com/ugorji/go/codec` ambiguity by silently picking `gin v1.4.0`. The working recipe is to drop the two Echo requirements first, then ask for `gin@v1.10.1` **and** `github.com/ugorji/go/codec@v1.3.2` together. `instruction.md` publishes the full indirect pin set for exactly this reason, and group `migration_manifest` asserts the exact version.
2. **`c.Redirect` is not a drop-in.** Gin's `c.Redirect` rewrites a relative `Location` into an absolute URL and writes an HTML body; group `root_redirect` asserts the literal `./admin/` and an empty body.
3. **The catch-all route.** Registering Gin's `router.GET("/*any", ...)` alongside `/admin/...` panics on a wildcard conflict. `router.NoRoute` is the answer, and group `unmatched_route_redirect` covers it.
4. **`c.Bind` vs `c.ShouldBind`.** Gin's `c.Bind` writes its own 400 and aborts, which changes the error body the handlers are supposed to produce. Groups `host_form_validation` and `host_create` assert the `{"message":...}` envelope.
5. **No `e.Validator`.** Gin has no router-level validator hook, so `h.Validate` has to own a `validator.New()`; `TestHandlerExposesGinMiddlewareAndValidator` asserts it still accepts and rejects by `validate` tags.
6. **No `middleware.BasicAuth` with a custom authenticator.** Gin's `gin.BasicAuth` only takes a static account map and sends a different challenge realm. Group `basic_auth_challenge` asserts `Basic realm="Restricted"` for the absent, malformed, undecodable, separator-less and wrong-password cases.
7. **`c.PostForm` has no query fallback.** Echo's `c.FormValue` read the form first and fell back to the query string; group `cname_target_resolution` posts `target_id` once in the body and once only in the query string and requires both to resolve.
8. **Handlers no longer return.** Translating `return c.JSON(...)` into a bare `c.JSON(...)` without a `return` lets execution fall through into the rest of the handler, producing two writes. Every error-path group catches this.
9. **`c.Get` has two return values.** `UpdateIP`'s `updateHost` lookup must handle `exists` as well as the type assertion, otherwise an unauthenticated call panics instead of answering `badauth`.
10. **Template keys.** `goview` is driven through `HTMLRender`, not `c.HTML` with a Go `html/template` name; the template names and data keys must stay identical or group `admin_html_pages` fails to render the master layout.
11. **Turning CGO off.** A submission that adds `CGO_ENABLED=0` to make a static binary breaks the SQLite driver at run time; every HTTP group fails even though `go build` succeeds.
12. **Leaving Echo in `go.mod`.** Removing the imports but leaving `github.com/labstack/echo/v4` in the requirements scores 0.0 via the absent rule.

## Deliverables

| ID | Deliverable | Graded by |
|---|---|---|
| D1 | `GET /ping` unguarded, `200`, `{"message":"OK"}`, JSON content type | test group `health_check` |
| D2 | `GET /` answers `301` with a verbatim relative `Location: ./admin/` and an empty body | test group `root_redirect` |
| D3 | Unmatched paths fall back to the same `301` to `./admin/` | test group `unmatched_route_redirect` |
| D4 | Every guarded route answers `401` with `Basic realm="Restricted"` for absent, malformed, undecodable, separator-less and wrong credentials | test group `basic_auth_challenge` |
| D5 | Matching htpasswd credentials are accepted, set `AuthAdmin` and carry no challenge header | test group `admin_auth_accepted` |
| D6 | With no `DDNS_ADMIN_LOGIN`, `ParseEnvs` disables auth and the admin routes serve unguarded | test group `admin_auth_disabled` |
| D7 | All eight admin UI routes render their `goview` template through the master layout | test group `admin_html_pages` |
| D8 | `GET /admin/logout` answers `302` to `../`, or to `DDNS_LOGOUT_URL` verbatim | test group `logout_redirect` |
| D9 | `/static/...` serves the static tree without credentials | test group `static_assets` |
| D10 | `POST /admin/hosts/add` binds the form, stores the host, answers `200` JSON; duplicates answer `400` `hostname already exists` | test group `host_create` |
| D11 | Host forms breaking the `validate` tags answer `400` with the JSON error envelope | test group `host_form_validation` |
| D12 | `POST /admin/hosts/edit/:id` applies the submitted values and answers `200` JSON without touching DNS when IP and TTL are unchanged | test group `host_update` |
| D13 | `:id` routes answer `400` with the JSON envelope for non-numeric and unknown ids | test group `host_id_errors` |
| D14 | `POST /admin/cnames/add` resolves `target_id` from form then query, distinguishes a missing target from a duplicate hostname, and validates the cname | test group `cname_target_resolution` |
| D15 | `/update`, `/nic/update`, `/v2/update`, `/v3/update` share one authenticated handler with plain-text bodies and log every attempt | test group `dyndns_update_endpoints` |
| D16 | `setupRouter` registers the complete Echo-era route table with the same methods and `:id` parameter names | test group `route_table` |
| D17 | `dyndns/go.mod` requires `gin v1.10.1` directly, `go.sum` pins it, the Echo stack is gone, module path and `go 1.22` unchanged | test group `migration_manifest` |
| D18 | No source references echo/gommon/echoview, handlers take `*gin.Context`, `main.go` builds a `*gin.Engine`, and the handler package exposes its `gin.HandlerFunc` guards and validator | test group `migration_sources` |
| D19 | `DeleteHost` removes the host row and its dependent rows in one transaction even when the trailing DNS cleanup fails, so the hostname is reusable immediately | test group `host_persistence` |
| D20 | `UpdateIP` answers `400` `badauth` when the authenticated host is missing from the request context, and `400` `notfqdn` with the exact logged message for a hostname that is not the authenticated host, each recorded as a log row | test group `updateip_auth_context` |
| D21 | `UpdateIP` resolves the caller IP from `X-Real-Ip`/`X-Forwarded-For` before `RemoteAddr`, substitutes it when `myip` is invalid, and answers `400` `badrequest` with the exact logged message when no usable IP remains | test group `updateip_caller_ip_resolution` |
| D22 | Caller IP resolution skips private-subnet addresses in forwarding headers and records the right-most public address on the log row | test group `updateip_private_address_filtering` |
| D23 | `DateEqual` compares calendar days and `ClearLogs` purges entries older than the configured interval while refreshing the last-cleared stamp | test group `log_maintenance` |
| D24 | The logs page renders only the 30 most recent entries, ordered by creation time descending | test group `log_page_retention` |
| D25 | The per-host log page shows only the requested host's entries and keeps the DNS error message text visible | test group `log_page_scope` |
