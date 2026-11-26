# Repository notes

RealWorld (Conduit) API implemented with **Gin** on top of **GORM/SQLite**.

## Layout

| Path                     | Role                                                              |
| ------------------------ | ----------------------------------------------------------------- |
| `main.go`                | wires storage, router and swagger, listens on `ADDR`              |
| `router/`                | `gin.Engine` construction, CORS, pre-routing request rewriting    |
| `router/middleware/`     | JWT authentication                                                |
| `handler/`               | route registration, request binding, handlers, response shapes    |
| `store/`, `model/`       | GORM persistence and entities                                     |
| `user/`, `article/`      | storage interfaces                                                |
| `utils/`                 | JSON rendering, body binding, validation, error payloads          |
| `docs/`                  | generated swagger document, served under `/swagger/*any`           |

## Response conventions

Clients depend on byte-exact responses, so JSON is never written with
`gin.Context.JSON`. `utils.JSON` renders through a streaming
`encoding/json` encoder, which leaves the encoder's trailing newline in the
body, and sets `Content-Type: application/json; charset=UTF-8`. A `pretty`
query parameter indents the payload with two spaces.

`utils.Status` produces the bare `{"message": "..."}` payload for the answers
the router itself gives (404, 405), and answers a `HEAD` request with the
status only.

## Routing conventions

* `ADDR` selects the listen address; it falls back to `0.0.0.0:8585`.
* Trailing slashes are stripped by `router.Handler` *before* routing, so the
  engine has `RedirectTrailingSlash` and `RedirectFixedPath` off. Gin
  middleware cannot do this, because the handler chain is resolved from the
  route tree before any middleware runs.
* `UseRawPath` is on and `UnescapePathValues` off: paths are matched, and path
  parameters reported, exactly as the client spelled them.
* `HandleMethodNotAllowed` is on, and `handler.Register` installs the
  `NoRoute`/`NoMethod` answers. Routes living under an authenticated group
  (`/api/user`, `/api/profiles`, `/api/articles`) are declared there as
  `guardedPrefix` values, so an unknown path below such a group is screened by
  the group middleware before being reported as not found.

## Binding and validation

`utils.Bind` dispatches on `Content-Type` to gin's JSON, XML and form binders.
A request without a body is accepted as-is, an undecodable body yields a
`utils.HTTPError` describing the problem, and validation runs afterwards
through `utils.Validate` (`gopkg.in/go-playground/validator.v9`, `validate`
tags).

## Working offline

The image has `GOPROXY=off` and a populated module cache. To resolve modules
(for instance `go mod tidy`) point the proxy at the cache instead:

```bash
GOFLAGS=-mod=mod GOSUMDB=off GOPROXY=file:///go/pkg/mod/cache/download go mod tidy
```

`github.com/gin-gonic/gin` is pinned at `v1.12.0` and
`github.com/gin-contrib/cors` at `v1.7.8`.

## Tests

`go test ./...` drives the real router over `httptest` (see
`handler/handler_test.go`); the fixtures live in a throwaway SQLite file that
`db.TestDB`/`db.DropTestDB` manage.
