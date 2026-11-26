# Repository notes

A JWT authentication service on Node.js 24 (ES modules, no framework). It was migrated from
Java/Spring Boot, and the HTTP behaviour of that service is the specification: paths, token
format and lifetimes, status codes, response headers, validation rules and the OpenAPI document
are all meant to match it exactly.

## Layout

- `src/main.js` — entry point: load configuration, seed the demo users, listen.
- `src/app.js` — wiring and the request pipeline: request-target validation, the security filter
  chain, the dispatcher.
- `src/web/` — the HTTP plumbing that the servlet container and Spring MVC used to provide
  (`requestPath`, `mediaType`, `pathPattern`, `json`, `dispatcher`, `servletResponse`).
- `src/security/`, `src/service/`, `src/repository/`, `src/model/`, `src/dto/`,
  `src/controller/`, `src/exception/`, `src/openapi/` — one module per class of the original.

`npm start` runs the service, `npm test` runs the ported integration suite
(`test/userController.test.js`, same test names as the Java suite).

## Behaviour worth knowing before changing anything

These are the non-obvious parts of the original that the port reproduces deliberately. They look
like bugs; they are not.

1. **Error responses have an empty body.** Every rejection went through
   `HttpServletResponse#sendError`, which dispatches to the `/error` page — and that dispatch is
   blocked, because the authorization check on it runs with an already-cleared security context.
   The status is preserved, the body stays empty and no `Content-Type` is sent. The reason
   phrases passed to `sendError` are therefore never observable.
2. **Framework-level failures are 500, not 4xx.** The controller advice declared
   `@ExceptionHandler(Exception.class)`, which takes precedence over Spring MVC's own exception
   resolvers. An unsupported method, an unsupported or unacceptable media type, a missing request
   parameter, an unreadable or absent body and a request with no handler at all are all reported
   as 500. Only `@Valid` failures (400), `CustomException` (401/404/422) and a role check (403)
   have their own status.
3. **Anonymous requests to anything non-public are 403**, from the entry point of a security
   configuration without a login mechanism — including unknown paths, which never reach the
   dispatcher.
4. **`/v3/api-docs.yaml` needs authentication.** The public pattern is `/v3/api-docs/**`, and
   `api-docs.yaml` is a single path segment, so it is not matched by it.
5. **Paths are matched on the parsed path**: segments are percent-decoded and stripped of path
   parameters, so `/users/%6De` and `/users/me;x=y` reach `/users/me`. There is no
   trailing-slash tolerance and no collapsing of repeated slashes, so `/users/me/` and
   `/users//me` do not. The access-token filter, by contrast, compares the *raw* URI, so
   `/users/refresh;x=y` is filtered even though `/users/refresh` is not.
6. **The container rejects some targets before any application code runs**: an encoded solidus,
   a backslash, a malformed percent-escape, a non-ASCII byte, a path that normalizes above the
   root — all bare 400s without the usual response headers. `TRACE` is a bare 405.
7. **A signup that omits `appUserRoles` stores the user and then fails with a 500**, because
   building the access token dereferences the missing role list. A duplicate e-mail fails with a
   500 and stores nothing, but still consumes an id — ids come from an identity counter, and a
   rejected insert leaves a gap.
8. **Blank checks use Java's `String#trim`**, which strips characters up to U+0020 and nothing
   above it: a username of four non-breaking spaces is *not* blank.
9. **A `String` return value is written with whatever content type the client asked for** (the
   string converter supports `*/*`), with `;charset=UTF-8` appended unless that type is JSON.
   `DELETE /users/x` is `text/plain;charset=UTF-8` by default and `application/json` — with the
   same unquoted body — when `Accept` says so.
10. **Response headers**: the security headers (`X-Content-Type-Options`, `X-XSS-Protection`,
    `Cache-Control`, `Pragma`, `Expires`, `X-Frame-Options: SAMEORIGIN`) are on every response
    the filter chain produced, including rejections. The status line carries no reason phrase and
    the keep-alive timeout is advertised as 60 seconds, as the container did.
11. **`/error` is still mapped** and answers a request addressed to it directly — under any
    method, with 500 and the error attributes (or the fallback HTML page for a client that asks
    for `text/html`). It is only unreachable as an error *dispatch*, per point 1.
12. **CORS is not configured**, so a pre-flight request (`OPTIONS` plus `Origin` plus
    `Access-Control-Request-Method`) that gets past authorization is answered with
    `403 Invalid CORS request` — a plain body, not an error dispatch.

## Configuration

`JWT_SECRET`, `JWT_EXPIRE_MS`, `JWT_REFRESH_EXPIRE_MS` and `SERVER_PORT`, each also readable
under its canonical property name (`SECURITY_JWT_TOKEN_SECRET_KEY`,
`SECURITY_JWT_TOKEN_EXPIRE_LENGTH`, `SECURITY_JWT_REFRESH_TOKEN_EXPIRE_LENGTH`, `SERVER_PORT`),
which wins over the short form. Numbers are parsed like Spring's `NumberUtils.parseNumber`
(trimmed, `0x`/`#` hexadecimal, otherwise decimal); an empty or unparsable token lifetime aborts
start-up with a non-zero exit, while an empty `SERVER_PORT` falls back to 8080.

## Dependencies

Only `bcryptjs` and `swagger-ui-dist`. Everything else — HTTP, crypto, JWT, JSON, YAML — is the
platform or in `src/`. Installs must work offline from the npm cache, so adding a dependency
means making sure it is in that cache; `.npmrc` disables install scripts.
