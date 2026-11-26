# Repository notes: golang-gin-realworld-example-app

This module is the RealWorld Conduit API. It was migrated from Echo v4.1.16 to
gin v1.12.0 (+ `gin-contrib/cors` v1.7.8, `gin-swagger` v1.6.1) while keeping
the HTTP interface byte-for-byte identical. Storage is GORM over
`./realworld.db` (SQLite, opened in the working directory); swagger documents
are served from `docs/` via `/swagger/*any`.

## Environment constraints

* No network: `GOPROXY=off`. Only the module cache `/go/pkg/mod` is available, so
  `go get`/`go mod tidy` fail; `go.mod`/`go.sum` must be edited by hand.
* Toolchain is fixed (go1.25.x). `go.mod` must not request a different toolchain
  and no `go.work` may be added.
* gin v1.12.0 requires `go 1.25.0` in go.mod.
* Building shows a harmless pre-existing cgo warning from `mattn/go-sqlite3`.

## Where the old framework's behaviour lives now

Echo defaults that are NOT provided by gin and therefore live in this repo:

* `utils.WriteJSON` — Echo's `c.JSON` semantics: `json.Encoder` (HTML-escaped,
  trailing `\n`), `?pretty` → 2-space indent, Content-Type
  `application/json; charset=UTF-8`.
* `router.Handler` — Echo's `Pre(RemoveTrailingSlash())`: drops exactly ONE
  trailing slash (rewrites `URL.Path` + `RequestURI`, not `URL.RawPath`) before
  routing. gin routes before running middleware, so this wraps the engine in
  `main.go` instead of being a middleware. gin's `RemoveExtraSlash` is NOT
  equivalent (it also collapses `//` and `/.`, which Echo 404s).
* `router.NotFound` / `router.MethodNotAllowed` — Echo's `{"message":"Not Found"}`
  / `{"message":"Method Not Allowed"}` JSON answers, with status-only responses
  for HEAD (Echo writes `NoContent` for HEAD).
* `handler/routes.go` `registerUnanswered` — Echo's `Group.Use` registers
  `Any("")` + `Any("/*")` around `NotFoundHandler` for every group WITH
  middleware, so unhandled methods on those groups still run the JWT middleware
  (401/403 before a 404). gin needs explicit routes for that; `routeMethods` is
  Echo's 11-method list (incl. PROPFIND/REPORT).
* `handler/request.go` `bindJSON` — Echo v4.1.16's `DefaultBinder`: an EMPTY body
  is not an error (later Echo versions answer "request body can't be empty";
  v4.1.16 does NOT), non-JSON Content-Type → "Unsupported Media Type", JSON
  decode errors reported verbatim.

## Known deliberate behaviour differences vs the Echo build

* `PUT|DELETE /api/articles/feed`: Echo answers 405 (static route beats the
  `:slug` param route across methods); gin matches `PUT|DELETE
  /api/articles/:slug` and answers 401. gin's per-method routing trees cannot
  express Echo's precedence without special-casing the `/feed` path.
* Swagger UI assets/templates differ (echo-swagger vs gin-swagger);
  `/swagger/doc.json` itself is byte-identical.
* Requests without an `Origin` header: gin-contrib/cors omits `Vary`/ACAO that
  Echo's CORS middleware always set.

## Tests

`go test ./...` — the handler tests drive the full gin engine through
`e.ServeHTTP` (routing + middleware included) and use `db.TestDB()`
(`./../realworld_test.db`, relative to the `handler` package). Each test calls
`tearDown()` then `setup()`.
