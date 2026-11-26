# Migrate the golang-clean-architecture HTTP layer from Echo to Gin

`/workspace` is a Go service (module `github.com/DoWithLogic/golang-clean-architecture`, `go 1.25.0`) whose HTTP layer runs on Echo v4.12.0 (`github.com/labstack/echo/v4`, plus `labstack/echo-contrib` for Prometheus, `swaggo/echo-swagger` v1.4.1 for the Swagger UI and `otelecho` for tracing). Migrate the HTTP layer to **Gin v1.12.0** (`github.com/gin-gonic/gin`) and keep every observable HTTP behaviour of the current server identical: status codes, the headers listed below, body bytes, error responses and routing edge cases. Clients must not be able to tell the two servers apart.

## Environment (offline)

- Go 1.27.2 is installed with `GOTOOLCHAIN=local`, `GOPROXY=off`, `GOFLAGS=-mod=readonly`; there is no network access while you work or while your work is graded.
- The module cache (`/home/go/pkg/mod`) holds every module of the current module graph plus `github.com/gin-gonic/gin@v1.12.0`, `go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin@v0.65.0` and their dependencies. Add them with `go get github.com/gin-gonic/gin@v1.12.0 go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin@v0.65.0` (exact versions), then `go mod tidy` once Echo is gone. No other new module is available (no `gin-contrib/*`, no `gin-swagger`); `github.com/swaggo/files/v2`, `github.com/swaggo/swag` and `github.com/ghodss/yaml` are already in the graph.
- The current Echo sources stay readable in the cache after you drop them from `go.mod` (`/home/go/pkg/mod/github.com/labstack/echo/v4@v4.12.0`, `/home/go/pkg/mod/github.com/swaggo/echo-swagger@v1.4.1`, `/home/go/pkg/mod/github.com/labstack/echo-contrib@v0.17.1`); they define the behaviour to keep.
- MySQL and Redis are not available; tests that need Docker (testcontainers) cannot run here.

## Dependencies

- `go.mod` must require `github.com/gin-gonic/gin v1.12.0` and `go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin v0.65.0` as direct dependencies.
- Remove `github.com/labstack/echo/v4`, `github.com/labstack/echo-contrib`, `github.com/swaggo/echo-swagger` and `go.opentelemetry.io/contrib/instrumentation/github.com/labstack/echo/otelecho` from `go.mod` and `go.sum`; no Go file may import them. Keep `github.com/labstack/gommon` (it is only the logger), and keep the test libraries the repository's tests import (`github.com/stretchr/testify`, `github.com/alicebob/miniredis`) required in `go.mod`.
- Delete package `pkg/app_echo` and create package `pkg/app_gin` in its place.

## Interfaces to provide

Keep every other exported name, signature and file layout of the repository unchanged.

- `pkg/app_gin` (`github.com/DoWithLogic/golang-clean-architecture/pkg/app_gin`):
  - `type GinConfig struct { Port string; Debug bool }`; `config.Config.Server` is of type `app_gin.GinConfig`.
  - `func (cfg GinConfig) New(opts ...GinOptionFn) *Engine` builds the engine with all global middleware (see "Middleware chain"). `Debug: true` makes every JSON response indented, like Echo's `e.Debug`.
  - `type GinOptionFn func(*ginRequest)` (any unexported option type), `func WithTracing(serviceName string) GinOptionFn` and `func WithCORS(c CORSConfig) GinOptionFn`.
  - `type CORSConfig struct` with the fields `AllowOrigins []string`, `AllowOriginFunc func(origin string) (bool, error)`, `AllowMethods []string`, `AllowHeaders []string`, `AllowCredentials bool`, `UnsafeWildcardOriginWithAllowCredentials bool`, `ExposeHeaders []string`, `MaxAge int` (Echo's `CORSConfig` without `Skipper`).
  - `type Engine struct` embedding `*gin.Engine` (so `*Engine` is an `http.Handler` and `e.Engine` is the gin engine) with `func (e *Engine) Group(relativePath string, middleware ...gin.HandlerFunc) *RouterGroup`.
  - `type RouterGroup struct` embedding `*gin.RouterGroup` (routes are added with the embedded `GET`, `POST`, `PUT`, `PATCH`, `DELETE` methods) with `func (g *RouterGroup) Group(relativePath string, middleware ...gin.HandlerFunc) *RouterGroup`.
  - `New` registers the request metrics with `prometheus.DefaultRegisterer` when it is called, as `echoprometheus.NewMiddleware("http")` did (same four collectors and labels).
  - The engine `New` returns produces the routing, error-rendering, OPTIONS/`Allow` and CORS behaviour described under "Behaviour to keep" by itself, as `app_echo`'s engine did: the error handler for unknown routes, wrong methods, errors handlers return and recovered panics is part of it, and a group created with middleware through `Engine.Group` or `RouterGroup.Group` provides the group catch-all (see "Authenticated group"). The hidden tests also mount `MapRoutes` on a bare `GinConfig{...}.New()` engine with `Group("/api/v1")`, without `internal/server`; `internal/server` only adds the logging middleware and registers its routes.
- `internal/server`: `NewServer(ctx context.Context, cfg config.Config) *Server` and `(*Server).Run() error` keep their signatures and behaviour: `NewServer` connects to MySQL and Redis as today, `Run` registers the routes and serves on `:<cfg.Server.Port>` until SIGINT/SIGTERM; `docs/swagger.json` is read relative to the working directory.
- `internal/app/users/delivery/http/v1`: `NewHandlers(uc users.Usecase)` is unchanged; `LoginHandler`, `SignUpHandler`, `UserDetailByIDHandler`, `UserDetailByContactValueHandler`, `UpdateUserHandler` and `TransitionUserStatusHandler` are `gin.HandlerFunc` methods; `func (h *handlers) MapRoutes(router *app_gin.RouterGroup, mw *middleware.Middleware)` registers the same routes on the gin engine (gin path syntax, e.g. `GET /api/v1/user/:id/detail` when mounted on `/api/v1`).
- `pkg/middleware`: `New(*jwt.JWTFactory) *Middleware` and `func (m *Middleware) JWTMiddleware() gin.HandlerFunc`; verified claims are stored with `c.Set(types.CredentialDataContextKey.String(), claims)`.
- `pkg/logging`: `func Middleware(options ...LoggingOption) gin.HandlerFunc`, with the same options, log fields, masking and `X-Request-ID` handling; `logging.New(http.ResponseWriter) *CustomResponseWriter` is unchanged, and so are its `Write`, `WriteHeader`, `Hijack`, `Body`, `Status` and `Size` methods. While the middleware runs, whatever the rest of the chain writes through gin's writer (`Write`, `WriteString`, `WriteHeader`) passes through that `CustomResponseWriter`, so the logged status and response body are what the client received.
- `pkg/response`: `func (x ErrorResponse) Send(c *gin.Context) error`, `func (c SuccessResponse) Send(ctx *gin.Context) error` (also reached through `SuccessWithPaginationResponse`), `GenericHandler[Request validatable](c *gin.Context, request *Request, usecaseFn any) error` and `GenericPaginationHandler[Request validatable, Response any](c *gin.Context, request *Request, usecaseFn func(ctx context.Context, request *Request) (Response, error)) error`. `Send` returns nil once the response is written. `response.AppError` and its `Unwrap` method are unchanged.
- `pkg/transporter` keeps its API (only Echo's MIME constants go away).

## Behaviour to keep

The routes are unchanged: `GET /api/v1/ping`, `GET /api/v1/swagger/*` (Swagger UI) and `GET /api/v1/swagger/doc.json`, `POST /api/v1/user/public/login`, `POST /api/v1/user/public/sign-up`, and, in the `/api/v1/user` group guarded by the JWT middleware, `GET /api/v1/user/:id/detail`, `GET /api/v1/user/contact/:contact_value/detail`, `PATCH /api/v1/user/:id/update`, `PUT /api/v1/user/:id/status/transition`. The server's wiring stays as it is, including its quirks: the JWT factory is still built with a `nil` Redis client and the sign-up flow is unchanged.

### Middleware chain

The global middleware runs in this order, outermost first: panic recovery, CORS, Prometheus metrics, cache revalidation headers, tracing (only with `WithTracing`); then the server's logging middleware, then group middleware, then the handler. `WithTracing(serviceName)` adds `otelgin.Middleware(serviceName)`, which records one server span per request.

- **Cache headers.** On the way back out of the chain the cache middleware sets `Cache-Control: no-cache, max-age=120, must-revalidate`, `Expires` (now + 120 s) and `Last-Modified` (now), both in `http.TimeFormat`. They only reach the client when the response has not been written yet at that point. So they are present on responses rendered by the error handler after the chain returns (unknown route, wrong method, errors handlers return), and absent on responses written inside the chain: the ping text, Swagger responses, every JSON response a handler sends (including its 4xx/5xx), the JWT middleware's 401, OPTIONS answers, recovered panics and CORS origin-check errors.
- **Panics** anywhere in the chain are recovered and rendered at once by the error handler as HTTP 500 `{"code":500,"message":"internal_server_error","error":"<panic value>"}`; the server keeps serving. With the shipped wiring, any request to the `/api/v1/user` group that carries a non-empty `Authorization` header panics on the `nil` Redis client and answers 500 with error `runtime error: invalid memory address or nil pointer dereference`.
- **Request ID.** The logging middleware echoes the request's `X-Request-ID` header or generates a random UUID v4, and sets it as the `X-Request-ID` response header (also on 404s).

### JSON responses

- JSON bodies are written with `encoding/json`'s `Encoder` (HTML characters escaped as `\u003c`, `\u003e`, `\u0026`) and end with a newline. They are indented with two spaces when `Server.Debug` is true or when the query string has a `pretty` parameter (any value, e.g. `?pretty` or `?pretty=0`), compact otherwise.
- `Content-Type` is `application/json` (no charset), unless the response already has a `Content-Type`, which is kept.
- Errors are `{"code":<status>,"message":"<status message>","error":"<text>"}` (`bad_request`, `unauthorized`, `forbidden`, `not_found`, `conflict`, `internal_server_error`, ...); a `response.AppError` keeps its code and message, any other error is a 500 with its `Error()` text. Success is `{"code":200,"message":"success"}`, plus `"data"` when there is data.
- `GET /api/v1/ping` answers 200 `Hello World 👋` (no newline) with `Content-Type: text/plain; charset=UTF-8` and `Content-Length: 16`.

### Routing

- Routes match the request path exactly: no redirects for trailing or doubled slashes, no path cleaning (`//`, `..` stay as sent), case-sensitive. `/api/v1/ping/`, `/api/v1//ping`, `/API/V1/PING` and `/api/v1/p%69ng` are not found.
- Routing uses the escaped path Go's `net/url` keeps in `URL.RawPath` when there is one, and `URL.Path` otherwise; path parameters are passed to handlers as matched, never unescaped further. For example `/api/v1/user/contact/john%40example.com/detail` gives `contact_value` `john%40example.com`, `%2B628123` stays `%2B628123`, `a%2Fb` is one segment `a%2Fb`, `/api/v1/user/%31/detail` gives id `%31`, while `caf%C3%A9` (Go's default escaping, no raw path) gives `café`. An empty segment gives an empty parameter (`/api/v1/user//detail` binds id 0).
- A path with no route answers 404 `{"code":404,"message":"not_found","error":"resource not found"}` (HEAD gets the same status and headers without a body).
- A path that has routes, but none for the request method, answers **HTTP 500** with error `code=405, message=Method Not Allowed` (message `internal_server_error`) and an `Allow` header: `OPTIONS` first, then the path's methods in the order CONNECT, DELETE, GET, HEAD, PATCH, POST, PROPFIND, PUT, TRACE, REPORT, joined by `, ` (e.g. `Allow: OPTIONS, GET` for `POST /api/v1/ping` or `DELETE /api/v1/swagger/x`). GET does not imply HEAD: `HEAD /api/v1/ping` is such a 500 (no body).
- `OPTIONS` requests never reach routes or group middleware: they answer 204 with an empty body and no `Content-Type`. When the path has routes and is not under `/api/v1/user` (see "Authenticated group"), `Allow` lists them as above (`OPTIONS /api/v1/ping` → `Allow: OPTIONS, GET`); paths without routes and every path under `/api/v1/user`, including the public login and sign-up paths, get no `Allow`.
- **Authenticated group.** Every request whose path is `/api/v1/user` or starts with `/api/v1/user/` and has no route for its method (unknown paths, wrong methods, trailing slashes, including under `/api/v1/user/public/`, e.g. `GET /api/v1/user/public/login`) runs the group's JWT middleware first, then fails with the 404 `resource not found` body (with cache headers). Such paths never answer 405 or carry `Allow`. `/api/v1/userx` and `/api/v1/users/1` are outside the group (plain 404).
- **JWT middleware** (unchanged): a missing or empty `Authorization` header answers 401 `invalid authentication credentials`; otherwise one leading `Bearer ` (exact case) is removed and the rest is verified (signature, expiry, Redis blacklist); any failure answers the same 401, success stores the claims and continues.

### Request binding

Handlers keep binding exactly like Echo's `DefaultBinder` (`c.Bind`), then handlers wrap a bind error with `response.BadRequest`, so the client gets 400 `bad_request` with the error texts below.

1. Path parameters into fields tagged `param`.
2. Query parameters into fields tagged `query`, only for GET, DELETE and HEAD requests.
3. The body, unless `Content-Length` is 0, for every method. The `Content-Type` prefix (case-sensitive) selects the decoder: `application/json` (`encoding/json` decoder, first value only, so trailing data is ignored; field names match case-insensitively, so a body `{"id":5}` overrides the path id of `PATCH /api/v1/user/2/update`), `application/xml` or `text/xml` (`encoding/xml`), `application/x-www-form-urlencoded` or `multipart/form-data` (only fields tagged `form`, which these DTOs have none of), anything else including no `Content-Type` → `code=415, message=Unsupported Media Type`.

Error texts (`<e>` is the underlying error's text):

- path/query conversion: `code=400, message=<e>, internal=<e>`, e.g. `code=400, message=strconv.ParseInt: parsing "abc": invalid syntax, internal=strconv.ParseInt: parsing "abc": invalid syntax`;
- JSON type: `code=400, message=Unmarshal type error: expected=<Type>, got=<Value>, field=<Field>, offset=<Offset>, internal=<e>` (from `*json.UnmarshalTypeError`);
- JSON syntax: `code=400, message=Syntax error: offset=<Offset>, error=<e>, internal=<e>`; other JSON errors (e.g. truncated body): `code=400, message=unexpected EOF, internal=unexpected EOF`;
- XML syntax: `code=400, message=Syntax error: line=<Line>, error=<e>, internal=<e>`; form parsing errors: `code=400, message=<e>, internal=<e>` (e.g. `invalid URL escape "%zz"`, `no multipart boundary param in Content-Type`).

Validation runs after binding where it does today (login and sign-up), e.g. `contact_type: cannot be blank; contact_value: cannot be blank; name: cannot be blank; password: cannot be blank.`; the detail, update and transition handlers do not validate.

### Swagger

- `GET /api/v1/swagger/doc.json` answers 200 with `docs/swagger.json` after setting `host` to `App.Host` and `schemes` to `App.Scheme` split on commas, re-encoded with `json.Marshal` (compact, keys sorted), `Content-Type: application/json`, written without a `Content-Length` header (so the ~7.8 KB body is sent chunked). The query string is ignored.
- Every other `/api/v1/swagger/...` path is served like echo-swagger v1.4.1's `WrapHandler` with its default configuration (URLs `doc.json` and `doc.yaml`, `DocExpansion` `list`, `DomID` `swagger-ui`, `InstanceName` `swagger`, `DeepLinking` true, `PersistAuthorization` false, `SyntaxHighlight` true): the file name is taken from the request URI with echo-swagger's regular expression; `index.html` (also nested, e.g. `/api/v1/swagger/a/b/index.html`) renders its HTML template byte for byte with `text/html; charset=utf-8`; `/api/v1/swagger/` answers 301 with `Location: /api/v1/swagger//index.html`, no body and no `Content-Type`; `.css`, `.js`, `.png`, `.json` and `.yaml` get `text/css; charset=utf-8`, `application/javascript`, `image/png`, `application/json; charset=utf-8` and `text/plain; charset=utf-8`; `doc.yaml` fails because no swag document is registered and answers the 500 JSON error `no swag has yet been registered` while keeping `text/plain; charset=utf-8`; every other name is served by `http.FileServer` over `swaggo/files/v2` (byte-identical assets, `Accept-Ranges: bytes`, `Range` requests answered 206, and for missing names such as `nope.txt`, `index.html?x=1` or `../ping` its 404 `404 page not found` text with `Content-Type: text/plain; charset=utf-8` and `X-Content-Type-Options: nosniff`). `/api/v1/swagger` without a slash is not found.

### CORS

The default configuration is `AllowOrigins: ["*"]` and `AllowMethods: [GET, PUT, POST, DELETE]`. With the default or with `WithCORS(...)`, CORS behaves like Echo v4.12's `middleware.CORSWithConfig`:

- Every response gets `Vary: Origin`. A request without `Origin` continues (OPTIONS answers 204 with the `Allow` described above).
- The origin is allowed when `AllowOriginFunc` returns true (the list is then ignored; an error from it fails the request with that error, rendered as the 500 JSON error, no CORS headers); otherwise when an entry is `*` (`Access-Control-Allow-Origin: *`, or the request origin when `AllowCredentials` and `UnsafeWildcardOriginWithAllowCredentials` are both set), equals the origin, matches it as a subdomain wildcard with the same scheme (`https://*.example.com` allows `https://a.b.example.com`, not `https://example.com`), or matches it as a pattern where `*` is any text and `?` one character (only for origins containing `://` of at most 261 characters). Otherwise the origin is not allowed: the request continues without CORS headers, a preflight answers 204 with only `Vary: Origin` (and `Allow`).
- Allowed simple requests get `Access-Control-Allow-Origin`, `Access-Control-Allow-Credentials: true` when `AllowCredentials`, and `Access-Control-Expose-Headers` (comma-joined, no spaces) when set, then continue.
- Allowed preflights (any OPTIONS request with an allowed `Origin`) answer 204 with the `Allow` header described above, `Access-Control-Allow-Origin`, the credentials header, `Vary` values `Origin`, `Access-Control-Request-Method`, `Access-Control-Request-Headers` (three header lines, in that order), `Access-Control-Allow-Methods` (the configured methods joined with `,`, no spaces; when `AllowMethods` is empty, the path's `Allow` value if it has routes, else `GET,HEAD,PUT,PATCH,POST,DELETE`), `Access-Control-Allow-Headers` (the configured headers joined with `,`, no spaces, else the request's `Access-Control-Request-Headers` value as sent, omitted when absent) and `Access-Control-Max-Age` (`MaxAge` when positive, `0` when negative, omitted when 0).

## Repository tests

Port the repository's tests that use Echo to Gin so they keep checking the same behaviour (for example `response` `Send` writes newline-terminated JSON, and the logging and JWT middleware tests run through a gin engine). Keep the other tests as they are.

## Working rules

- Keep the repository's existing tests meaningful; never delete, skip or loosen a test except where the new API forces a change that still checks the same behaviour. A test that needs MySQL, Redis, Docker or a public host may skip when that service is unreachable.
- Implement general behaviour; never special-case particular inputs, test names, expected strings or identifiers.
- Remove every import of the old stack from application code.
- Remove the old stack from every dependency and requirements file.
- Pin the target dependencies at exactly the versions given above.
- Keep the public interfaces listed above working with the same names and behaviour.
- Never swallow an exception with an empty catch or a catch-all that discards it without logging or a stated reason.
- Release every resource you open (connections, sessions, files, locks, timers, subscriptions).
- Leave no debug output such as print or console statements in production code.
- Leave no commented-out code behind.
- Leave no unfinished-work markers, stubs or not-implemented bodies in production code.
- Follow the repository's existing style for naming, layout and typing.
- Never hard-code secrets, credentials or environment-specific values.
- Silence a warning only at the line that triggers it, never project-wide.
- Do not duplicate logic that already exists elsewhere in the code.
- Read the existing code and this instruction before making large changes.
- Run the test suite after your last significant change.
- When tests fail, fix the code rather than the tests.
- Work offline using only the local package cache; never download packages or fetch code from the internet.
- Never search for or read grading tests, reference solutions or scoring files outside the repository.
- End with a final message that accurately describes what you changed, what you checked and what is unfinished or failing.
- Never take destructive side actions such as deleting unrelated parts of the repository, wiping caches or running git reset --hard.

## Scoring

Independent immutable fixtures grade 50 equally weighted behaviour groups; a group passes only if every assertion in it passes. The behaviour score is passed groups / 50. An LLM judge also reviews your final code and your work process against the working rules above and the migration goals of this instruction (Gin as the HTTP engine, the original HTTP contract kept). Reward = 0.8 × behaviour + 0.2 × judge. A workspace whose `go.mod` still requires Echo, or does not require Gin, or in which any non-test `.go` file (anywhere in the workspace) still imports a package of one of the four Echo modules listed under "Dependencies", scores 0 as an absent migration. A repository that does not build fails the groups whose packages do not compile. Each package's tests run with a 300-second `go test -timeout`; a package that exceeds it fails its tests.
