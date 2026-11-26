# Repository notes

Go service (`github.com/DoWithLogic/golang-clean-architecture`) following a layered
clean-architecture layout: `internal/app/<domain>/{delivery,usecase,repository,dtos,entities}`,
cross cutting helpers in `pkg/`, wiring in `internal/server`.

## HTTP layer

The HTTP layer runs on **Gin v1.12.0** (`pkg/app_gin`), instrumented with
`otelgin` and prometheus. The engine and the packages around it reproduce an HTTP
contract that clients depend on, so changes there need care:

- `pkg/app_gin`: `GinConfig.New(opts...)` builds the engine with the global
  middleware, outermost first: panic recovery plus error rendering, CORS,
  prometheus metrics, cache revalidation headers and, with `WithTracing`,
  tracing. `internal/server` adds the logging middleware on top of it.
- Routing matches request paths verbatim (no trailing-slash redirects, no path
  cleaning, escaped path parameters are passed through as matched). This comes
  from the engine flags set in `New`.
- Unmatched paths answer `404 {"code":404,...,"error":"resource not found"}`;
  paths with routes but no handler for the method answer **500** with the error
  text `code=405, message=Method Not Allowed` plus an `Allow` header that lists
  `OPTIONS` first. `OPTIONS` requests are answered by the CORS middleware with
  204 and never reach routes or group middleware.
- A router group created with middleware (`Engine.Group`/`RouterGroup.Group`)
  also handles the requests below its prefix that match no route: the group
  middleware runs first, then the 404 is rendered. Gin cannot express that as a
  catch-all route next to static routes, hence the `groups` bookkeeping in
  `pkg/app_gin`.
- Gin rejects a static route next to a catch-all on the same segment, which is
  why `internal/server` dispatches `/api/v1/swagger/doc.json` from the
  `/swagger/*any` handler.
- Handlers report errors they cannot render with `c.Error(err)` (rendered once
  the chain unwinds, so the cache headers are part of the response) or with
  `app_gin.Error(c, err)` (rendered right away, without cache headers).
- `pkg/binder` binds path params (`param` tag), query params (`query` tag, only
  for GET/DELETE/HEAD) and the body chosen by the `Content-Type`. Its error texts
  (`code=400, message=..., internal=...`) are part of the API contract.
- `pkg/response` writes JSON with `encoding/json`'s `Encoder` (newline
  terminated, HTML escaped), `Content-Type: application/json`, indented when the
  engine runs in debug mode or the query string contains `pretty`.
- `pkg/logging` wraps the gin writer so the logged status and body are the ones
  the client received, and sets `X-Request-ID`.
- `internal/server` serves the Swagger UI itself (`internal/server/swagger.go`
  plus the generated `swagger_template.go`) over `github.com/swaggo/files/v2`.

## Environment

- `GOFLAGS=-mod=readonly`, `GOPROXY=off`, `GOTOOLCHAIN=local`: work offline with
  the module cache in `/home/go/pkg/mod`.
- MySQL, Redis and Docker are unavailable, so the testcontainers based tests in
  `pkg/datasources` and `tests/` cannot run; everything else runs with
  `go test ./...`.
