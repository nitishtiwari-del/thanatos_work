# Repository notes

`docker-ddns-server` is a self hosted dynamic dns service. The go module in `dyndns/` serves the
admin ui, a json management api and a DynDNS2 compatible update endpoint, and pushes the records
into a local bind instance by calling `nsupdate`.

## Stack

- Web framework: **gin v1.10.1** (`setupRouter` in `dyndns/main.go` builds the engine, `main` only
  wires the handler into it).
- Templates: `goview` through the `ginview` adapter, master layout `views/layouts/master.html`.
- Validation: the `handler` package owns the validator, handlers validate through `h.Validate`,
  gin has no router level validator hook.
- Basic auth: `handler.BasicAuthAdmin` / `handler.BasicAuthUpdate` are own middlewares built over
  `AuthenticateAdmin` / `AuthenticateUpdate`, gin has no basic auth with a custom authenticator.
- Persistence: `gorm` with the cgo backed sqlite driver, so `CGO_ENABLED=1` is required.

## Build and test

```
cd dyndns && go build ./...
cd dyndns && go test ./...
```

The tests render the real templates and serve the real static files, so they have to run with
`dyndns/` as working directory. `nsupdate` is not available in the test environment, which means
every path that reaches the dns server ends in `dnserr`.

## Behaviour that is easy to break

- `GET /` and the no route fallback answer `301` with the literal location `./admin/`, and
  `/admin/logout` answers `302` with `../` or `DDNS_LOGOUT_URL`. The location is written verbatim,
  gin's `c.Redirect` would expand it and add a html body, so `main.redirect` sets the header and
  aborts with the status instead.
- `RedirectTrailingSlash` is off, a path that only differs in its trailing slash has to end up in
  the no route fallback instead of being redirected to itself.
- The update endpoints answer plain text (`badauth`, `badrequest`, `notfqdn`, `dnserr`, `good`),
  every outcome writes a `model.Log` row, and the authenticated host travels from the auth
  middleware to the handler in the request context key `updateHost`.
- Without `DDNS_ADMIN_LOGIN` the admin routes are served unguarded (`ParseEnvs` returns
  `adminAuth == false` and sets `AuthAdmin`/`DisableAdminAuth`), but every handler still checks
  `h.AuthAdmin`.
