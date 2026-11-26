# TRUTH: golang-clean-architecture, Echo v4.12.0 → Gin v1.12.0

## Provenance

- Upstream: `DoWithLogic/golang-clean-architecture` (clone URL `https://github.com/DoWithLogic/golang-clean-architecture.git`), fork `Zahgon/golang-clean-architecture`, branch `migrate-echo-to-gin`.
- Base commit `c918cf10fed2c580906216e653d473cff1214da3` ("feat: integration test setup using testcontainer (#49)").
- Reference commit `092f54f633fa9cfaaabd870c44bba7a05c4a0995` ("Migrate HTTP API from Echo to Gin"), 1 commit ahead, not pushed: the environment fetches only the base commit; `solution/fix.patch` is the squashed base → reference diff (46 files, +2316 / −485).

## What the reference does

- **Stack.** `pkg/app_echo` is replaced by `pkg/app_gin`. `go.mod` adds `github.com/gin-gonic/gin v1.12.0` and `otelgin v0.65.0`, and makes `swaggo/files/v2` and `ghodss/yaml` direct. `go mod tidy` drops `labstack/echo/v4`, `echo-contrib`, `swaggo/echo-swagger` and `otelecho`; `labstack/gommon` stays. MVS raises go-toml/v2 to 2.2.4, stdouttrace to 1.40.0 and go.uber.org/mock to 0.6.0. The `go 1.25.0` directive is unchanged.
- **Engine** (`app_gin/router.go`). `GinConfig.New` returns `*app_gin.Engine`, a `*gin.Engine` wrapper:
  - Router flags: `RedirectTrailingSlash=false`, `HandleMethodNotAllowed=true`, `UseRawPath=true`, `UnescapePathValues=false`.
  - An `allowedMethods` middleware moves gin's `Allow` header into the context, rewritten in Echo's order (OPTIONS first).
  - NoRoute/NoMethod handlers push `binder.ErrNotFound` / `binder.ErrMethodNotAllowed`.
  - `RouterGroup.Group` remembers groups that have middleware, and the NoRoute/NoMethod handlers replay that middleware. This is Echo's group catch-all: unmatched `/api/v1/user*` paths run the JWT middleware first.
- **Middleware chain.** `handleErrors` is the outermost middleware: after the chain returns it renders the last `c.Error` like Echo's HTTPErrorHandler did with returned errors. Then come `recoverMiddleware` (renders immediately), `corsWithConfig` (a port of Echo's `CORSWithConfig`), `prometheusMiddleware` (the same four collectors and labels as echoprometheus), `cacheWithRevalidation` (sets the headers after `c.Next()`) and `otelgin.Middleware` when tracing is on.
- **Binding.** `pkg/binder` ports Echo's `DefaultBinder`: param → query (GET/DELETE/HEAD only) → body by Content-Type prefix, with the same error texts. It also provides `binder.HTTPError`, whose `Error()` format matches `echo.HTTPError`.
- **Responses.** `response` gains `sendJSON`: an Encoder with a trailing newline, indented when the engine has `Debug` set or on `?pretty`, and `application/json` unless a Content-Type is already set. `GinConfig.Debug` belongs to the engine, like Echo's `e.Debug`: `New` adds a `debugJSON` middleware that sets `types.DebugContextKey` on the request, and `sendJSON` reads that. `New` also still sets gin's global mode, which here only selects gin's own debug logging. `app_gin.Blob` writes without `Content-Length`, so the 7.8 KB `doc.json` stays chunked.
- **Swagger.** `app_gin.SwaggerHandler` ports echo-swagger v1.4.1 (same template, regex and FileServer). Gin can't register `/swagger/doc.json` next to `/swagger/*any`, so the server's `/swagger/*any` handler sends `/doc.json` to `swaggerDoc` and everything else to the UI.
- **Other ports.** Handlers, routes, the JWT middleware, the logging middleware (a gin `ResponseWriter` wrapper), response helpers, transporter and their tests are ported to `*gin.Context`. Behaviour is otherwise unchanged; the shipped quirks (nil Redis client in `buildHandlers`, the sign-up DB bug) are kept.

## Files changed

`go.mod`, `go.sum`, `README.md`, `config/config.go`, `internal/server/{server,handlers}.go`, `internal/app/users/delivery/http/v1/{handlers,routes}.go`, `pkg/app_echo/*` (deleted), `pkg/app_gin/{gin,options,router,error_handler,recover,cors,prometheus,cache_revalidation,blob,swagger}.go` + `router_test.go`, `pkg/binder/{bind,http_error}.go` + `bind_test.go`, `pkg/logging/{logging,writter,context,options}.go` + `logging_test.go`, `pkg/middleware/{jwt_middleware,middleware}.go` + test, `pkg/response/{json,error_response,success_response,generic_handler,pagination_generic_handler}.go` + tests, `pkg/transporter/transporter.go` + test, `pkg/types/context.go`.

## Verification

- **Behaviour source.** The behaviour comes from GOLD-REPORT.md: 128/128 identical cases on the shipped server, and 181/182 on a build with a working Redis client. The one exception, `GET /api/v1/user/contact/detail` with a valid token (Echo backtracks to `/:id/detail` and answers 400, gin answers 404), is not graded.
- **Hidden suite.** 115 Go tests, `go test -json ./...`, run offline in the verifier with every `*_test.go` of the submission replaced.
  - `internal/server` (23 tests): starts the real `server.NewServer(ctx, cfg).Run()` on a free 127.0.0.1 port, with `Server.Debug=true` as shipped. It runs against an in-test fake MySQL (handshake, `SELECT VERSION()`, `SELECT @@max_allowed_packet`, `COM_PING`; every other statement fails with error 1146) and a fake Redis (PING).
  - `internal/app/users/delivery/http/v1` (13 tests): builds `app_gin.GinConfig{Debug:false}.New()`, `Group("/api/v1")` and `NewHandlers(recordingUsecase).MapRoutes(api, middleware.New(jwtFactory))`, with a JWT factory backed by an in-memory blacklist, and asserts exact bodies plus the DTOs the use case receives.
  - `pkg/app_gin` (5 tests): builds `WithCORS` engines with three test routes, swapping `prometheus.DefaultRegisterer` between engines.
  - `tests` (5 tests): migration contract (go.mod/go.sum, imports, gin route table, otelgin span).
  - The remaining 69 are the repository's own tests in their gold-ported form. Docker-only tests (`pkg/datasources` MySQL/Postgres, which in the gold call `testcontainers.SkipIfProviderIsNotHealthy` first, so they skip where no Docker daemon is reachable and run in full otherwise; `tests/mysql_suite_test.go`) and gold-internal tests (`pkg/app_gin/router_test.go` uses unexported names, `pkg/binder/bind_test.go` tests a gold-specific package, `pkg/response/json_test.go` asserts gold internals) are not included. `pkg/response/main_test.go` sets gin test mode for that package.
- **Parity check.** The 41 HTTP tests (server, v1, CORS) were run unchanged against the **base Echo server** through two small Echo adapters (`newAPI`, `newCORSEngine` built with `app_echo`). All pass under Go 1.27.2 in the task image, 8 runs out of 8, so they assert only the original behaviour.
- **Go 1.27.** The expected `encoding/json` type-error texts are Go 1.27's. 1.27 reports embedded fields as `field=name` / `UserUpdateRequest.name`, where 1.26 gave `UserUpdate.name`. The gold's own `pkg/binder` `TestBind/JSON_type_error` subtest expects the 1.27 text.
- **Absent rule.** `go.mod` still requires `github.com/labstack/echo/v4`, or does not mention `github.com/gin-gonic/gin` (or is missing) → 0, judge skipped.
- **Expected results.** Oracle 1.0, nop 0.0. A defaults-only gin port (no parity work) fails 42 of the 115 tests and passes only `migration_contract` (1/17 groups).

## Pitfalls an agent is likely to hit

- **Gin defaults.** Gin redirects trailing slashes, answers 404 instead of 405, decodes path values and writes `application/json; charset=utf-8` with no trailing newline. Every one of these differs from the original.
- **Allow header.** Gin's `Allow` lists methods in registration order, without OPTIONS. The original sends `OPTIONS` first, then a fixed method order. On paths covered by the authenticated group, Echo's catch-all hides the header.
- **Group catch-all.** Echo's `Group(prefix, mw)` registers catch-all routes, so unknown paths and wrong methods anywhere under `/api/v1/user` (including `/user/public/*`) get 401 first, then 404. Gin has no equivalent.
- **Cache headers.** They exist only on error-handler responses; a naive "set before Next" puts them on every response.
- **Binder texts.** Echo's binder error texts (`code=400, message=..., internal=...`) and its rules (query only for GET/DELETE/HEAD, body for every method, Content-Type prefix matching, 415) do not match gin's `ShouldBind`.
- **Swagger.** The UI must be byte-identical to echo-swagger's template, including the `/swagger/` → `//index.html` redirect and the `index.html?x=1` 404 quirk. `doc.json` must be chunked (no Content-Length), and gin forbids `/swagger/doc.json` beside `/swagger/*any`.
- **Prometheus.** Registration panics if `New` is called twice with the same default registerer.

## Deliverables

| ID | Deliverable | Graded by |
|---|---|---|
| D1 | Ping route text, content type and length; X-Request-ID echo/generation | test group `ping_and_request_id` |
| D2 | Exact raw-path routing; JSON 404 for unknown paths (HEAD without body), cache headers | test group `not_found_routing` |
| D3 | Wrong method → 500 `code=405` with Echo-ordered `Allow`; HEAD not implied by GET | test group `method_not_allowed` |
| D4 | OPTIONS 204 with/without `Allow`; default CORS preflight and simple-request headers | test group `options_and_default_cors` |
| D5 | Swagger UI port of echo-swagger (index template, redirect, assets, FileServer 404s, doc.yaml error) | test group `swagger_ui` |
| D6 | Swagger doc.json (host/schemes, compact, chunked, no cache headers) | test group `swagger_document` |
| D7 | `/api/v1/user` group catch-all: JWT 401 for every unmatched path/method, no Allow, no cache headers | test group `auth_group_fallback` |
| D8 | Panic recovery rendered as JSON 500 without cache headers; server keeps serving | test group `panic_recovery` |
| D9 | Sign-up binding, validation and DB error passthrough with Echo binder texts (debug-indented JSON) | test group `sign_up_binding` |
| D10 | Login binding/validation, query not bound for POST, debug indentation | test group `login_binding_and_debug_json` |
| D11 | Detail routes: raw path params, GET body binding, ParseInt errors, use-case error mapping | test group `user_detail_routes` |
| D12 | Update/transition routes: body overrides path id, JSON error texts, no validation | test group `user_update_routes` |
| D13 | Login/sign-up success and error bodies, compact JSON, `?pretty`, HTML escaping | test group `public_route_responses` |
| D14 | JWT middleware semantics and group 404 fallback with a valid token | test group `jwt_group_semantics` |
| D15 | `WithCORS` options behave like Echo's `CORSWithConfig` | test group `cors_options` |
| D16 | Gin v1.12.0 + otelgin v0.65.0 required, Echo gone from go.mod/go.sum/imports, routes on the gin engine, otelgin span | test group `migration_contract` |
| D17 | Repository tests (logging, JWT middleware, response, transporter, core units) pass in their gin form | test group `repository_suite` |

## Graded groups as shipped

tests/config.json grades these 50 equally weighted groups over 148 test ids. Where an earlier section of this file gives a smaller count, or names fewer groups, this list is the current one.

- `ping_and_request_id`: Ping answers the plain-text greeting with its exact headers; X-Request-ID is echoed or generated
- `not_found_routing`: Exact raw-path routing without redirects; unknown paths answer the JSON 404 with cache headers
- `method_not_allowed`: Wrong methods answer HTTP 500 code=405 with an Echo-ordered Allow header; GET does not imply HEAD
- `options_and_default_cors`: OPTIONS answers 204 with or without Allow; default CORS preflight and simple-request headers
- `swagger_ui`: Swagger UI served like echo-swagger v1.4.1: template, redirect, assets, FileServer 404s, doc.yaml error
- `swagger_document`: doc.json is the compact swagger document with host/schemes, sent chunked without cache headers
- `auth_group_fallback`: Every unmatched path or method under /api/v1/user runs the JWT middleware first (401, no Allow, no cache headers)
- `panic_recovery`: Panics are recovered and rendered at once as the JSON 500 error; the server keeps serving
- `sign_up_binding`: Sign-up binding, validation and error passthrough with Echo DefaultBinder texts
- `login_binding_and_debug_json`: Login binding and validation, query not bound for POST, debug-mode indentation
- `user_detail_routes`: Detail routes bind raw path parameters and bodies like Echo and map use-case errors
- `user_update_routes`: Update and status transition bind path then body, with Echo JSON error texts and no validation
- `public_route_responses`: Login and sign-up success/error bodies, compact JSON outside debug mode, ?pretty and HTML escaping
- `jwt_group_semantics`: JWT middleware accepts and rejects tokens as before; unmatched group paths with a valid token are 404
- `cors_options`: WithCORS options behave like Echo v4.12 CORSWithConfig
- `migration_contract`: Gin v1.12.0 and otelgin v0.65.0 are direct dependencies, Echo is gone from the module graph and imports, routes live on the gin engine
- `repository_suite`: The repository tests (logging, JWT middleware, response, transporter, core units) pass in their gin form
- `swagger_missing_file_framing`: Missing Swagger names get http.FileServer's 404 text sent with its Content-Length, not chunked
- `swagger_redirect_framing`: The /api/v1/swagger/ redirect is an empty 301 sent with Content-Length 0, not chunked
- `swagger_yaml_error_framing`: The doc.yaml swag error (500 JSON, text/plain content type) is sent with its Content-Length, not chunked
- `swagger_range_not_satisfiable`: Unsatisfiable Range requests on Swagger assets get http.FileServer's 416 answer, sent with its Content-Length
- `swagger_nested_doc_json`: A nested .../doc.json is echo-swagger's doc.json: the 500 swag error with the .json content type, sent with its Content-Length
- `request_metrics`: The four echoprometheus http collectors on the default registry observe each request once, labelled with the response status
- `allow_routes_with_different_param_names`: Wrong method: Allow lists the methods of every route matching the path, whatever the routes call their parameter
- `allow_params_inside_a_segment`: Wrong method: Allow lists the methods of routes whose parameter starts inside a path segment
- `options_allow_routes_with_different_param_names`: OPTIONS: Allow lists the methods of every route matching the path, whatever the routes call their parameter
- `options_allow_params_inside_a_segment`: OPTIONS: Allow lists the methods of routes whose parameter starts inside a path segment
- `preflight_methods_routes_with_different_param_names`: Preflight without AllowMethods: Access-Control-Allow-Methods is the full Allow value for differently named parameters
- `preflight_methods_params_inside_a_segment`: Preflight without AllowMethods: Access-Control-Allow-Methods is the Allow value for parameters inside a segment
- `group_root_prefix_catch_all`: A group created on "/" runs its middleware only for "/" and paths starting with "//"; other unknown paths are a plain 404
- `group_trailing_slash_catch_all`: A group created on "/admin/" runs its middleware only for its prefix as written; "/admin" and "/admin/z" are a plain 404
- `group_trailing_slash_wrong_method`: Routes of a group created on "/admin/" answer a wrong method with the 500 and Allow, not with the group catch-all
- `group_trailing_slash_options_allow`: Routes of a group created on "/admin/" answer OPTIONS with their Allow header
- `panic_after_partial_write`: A panic after the handler started the response is still rendered by the error handler, after the bytes already sent
- `handler_error_after_partial_write`: A handler error after the handler started the response is still rendered by the error handler, after the bytes already sent
- `group_root_prefix_wrong_method`: Routes of a group created on "/" answer a wrong method with the 500 and Allow, not with the group catch-all
- `group_root_prefix_options_allow`: Routes of a group created on "/" answer OPTIONS with their Allow header
- `group_root_prefix_preflight_methods`: Preflight without AllowMethods: routes of a group created on "/" report their Allow value as Access-Control-Allow-Methods
- `group_trailing_slash_preflight_methods`: Preflight without AllowMethods: routes of a group created on "/admin/" report their Allow value as Access-Control-Allow-Methods
- `group_nested_trailing_slash_catch_all`: A group created through RouterGroup.Group with a trailing slash runs its middleware only for its prefix as written
- `allow_param_route_on_empty_last_segment`: Wrong method: on an empty last segment Allow lists the catch-all route that serves the path, not a parameter route
- `options_allow_param_route_on_empty_last_segment`: OPTIONS: on an empty last segment Allow lists the catch-all route that serves the path, not a parameter route
- `preflight_methods_param_route_on_empty_last_segment`: Preflight without AllowMethods: on an empty last segment Access-Control-Allow-Methods is the catch-all route's Allow value
- `panic_after_committed_status`: A panic after the status was sent, with no body yet, is still rendered by the error handler
- `handler_error_after_committed_status`: A handler error after the status was sent, with no body yet, is still rendered by the error handler
- `unknown_route_after_partial_write`: An unknown route is still answered by the error handler after group middleware started the response
- `wrong_method_after_partial_write`: A wrong method is still answered by the error handler after middleware started the response
- `bind_wrapped_json_type_error`: An error that only wraps *json.UnmarshalTypeError gets the binder's plain error text, as Echo's DefaultBinder reports it
- `bind_wrapped_json_syntax_error`: An error that only wraps *json.SyntaxError gets the binder's plain error text, as Echo's DefaultBinder reports it
- `bind_wrapped_xml_syntax_error`: An error that only wraps *xml.SyntaxError gets the binder's plain error text, as Echo's DefaultBinder reports it
