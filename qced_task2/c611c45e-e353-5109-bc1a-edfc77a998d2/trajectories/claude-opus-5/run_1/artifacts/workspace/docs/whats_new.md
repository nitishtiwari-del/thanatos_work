---
id: whats-new
title: 🆕 What's New in v3
sidebar_position: 2
---

Fiber v3 is a major release: it changes the signature of a handler, splits the
startup configuration out of `fiber.Config`, replaces the `*Parser` methods
with one extensible binder and moves the HTTP client and the static file server
into packages of their own.

This page lists every change that is visible from the outside, so that a v2
application can be ported mechanically.

## Module path

```bash
go get github.com/gofiber/fiber/v3
```

```go
import "github.com/gofiber/fiber/v3"
```

Go 1.24 or higher is required. The `github.com/gofiber/fiber/v2/utils` package
is gone; its successor is the standalone module
[`github.com/gofiber/utils/v2`](https://github.com/gofiber/utils).

## Handlers take an interface

`fiber.Ctx` is an interface in v3 and `*fiber.DefaultCtx` is the implementation
the framework ships with:

```go
// v2
app.Get("/", func(c *fiber.Ctx) error { return c.SendString("hi") })

// v3
app.Get("/", func(c fiber.Ctx) error { return c.SendString("hi") })
```

An application can provide its own context by embedding `*fiber.DefaultCtx` and
registering it with `App.NewCtxFunc`:

```go
type customCtx struct {
    fiber.DefaultCtx
}

func (c *customCtx) Params(key string, defaultValue ...string) string {
    // ...
    return c.DefaultCtx.Params(key, defaultValue...)
}

app.NewCtxFunc(func(app *fiber.App) fiber.CustomCtx {
    return &customCtx{DefaultCtx: *fiber.NewDefaultCtx(app)}
})
```

## Route registration

`Add` takes a list of methods, and the method helpers take one required handler
followed by the middleware that runs before it:

```go
// v2
app.Add(fiber.MethodGet, "/", handler)
app.Get("/", mw1, mw2, handler)

// v3
app.Add([]string{fiber.MethodGet}, "/", handler)
app.Get("/", handler, mw1, mw2)
```

`Router.Route` returns a builder instead of taking a callback:

```go
// v2
app.Route("/api", func(r fiber.Router) {
    r.Get("/", list)
    r.Post("/", create)
})

// v3
app.Route("/api").Get(list).Post(create)
```

`App.Mount` and `Group.Mount` are gone; `Use` mounts a sub app:

```go
// v2
app.Mount("/admin", adminApp)

// v3
app.Use("/admin", adminApp)
```

`App.Static` and the `filesystem` middleware are gone; serving files is the job
of the `static` middleware:

```go
// v2
app.Static("/", "./public")

// v3
app.Get("/*", static.New("./public"))
```

## Config

Everything that only matters while the server starts or stops moved to
`ListenConfig`:

| v2 `fiber.Config`       | v3                                   |
|-------------------------|--------------------------------------|
| `Prefork`               | `ListenConfig.EnablePrefork`         |
| `Network`               | `ListenConfig.ListenerNetwork`       |
| `DisableStartupMessage` | `ListenConfig.DisableStartupMessage` |
| `EnablePrintRoutes`     | `ListenConfig.EnablePrintRoutes`     |

The remaining changes:

| v2                           | v3                                            |
|------------------------------|-----------------------------------------------|
| `EnableTrustedProxyCheck`    | `TrustProxy`                                  |
| `TrustedProxies`             | `TrustProxyConfig.Proxies`                    |
| `CompressedFileSuffix`       | `CompressedFileSuffixes` (one per algorithm)  |
| `ETag`                       | removed, use the `etag` middleware            |
| `ReduceMemoryUsage`          | removed                                       |
| —                            | `XMLDecoder`, `CBOREncoder`, `CBORDecoder`    |
| —                            | `MsgPackEncoder`, `MsgPackDecoder`            |
| —                            | `StructValidator`                             |

`App.Config` is a method in v3, not a field.

## Listening

The `Listen`, `ListenTLS`, `ListenTLSWithCertificate`, `ListenMutualTLS` and
`ListenMutualTLSWithCertificate` family collapsed into `Listen` and `Listener`,
both of which take an optional `ListenConfig`:

```go
// v2
app.ListenTLS(":443", "cert.pem", "cert.key")

// v3
app.Listen(":443", fiber.ListenConfig{
    CertFile:    "cert.pem",
    CertKeyFile: "cert.key",
})
```

`ListenConfig` also covers graceful shutdown (`GracefulContext`,
`ShutdownTimeout`, `OnShutdownSuccess`, `OnShutdownError`), access to the
listener (`ListenerAddrFunc`), the TLS config (`TLSConfigFunc`) and the app
(`BeforeServeFunc`).

## Binding

`Ctx.Bind()` replaces the `*Parser` methods and is extensible through
`App.RegisterCustomBinder`:

| v2                     | v3                     |
|------------------------|------------------------|
| `Ctx.BodyParser`       | `Ctx.Bind().Body`      |
| `Ctx.QueryParser`      | `Ctx.Bind().Query`     |
| `Ctx.ReqHeaderParser`  | `Ctx.Bind().Header`    |
| `Ctx.CookieParser`     | `Ctx.Bind().Cookie`    |
| `Ctx.ParamsParser`     | `Ctx.Bind().URI`       |
| —                      | `Ctx.Bind().RespHeader`|
| —                      | `Ctx.Bind().All`       |

Binding errors are returned to the caller by default. `Must()` answers a failed
binding with `400 Bad Request` through the error handler instead:

```go
if err := c.Bind().Body(&out); err != nil {
    return err
}

return c.Bind().Must().JSON(&out)
```

`SetParserDecoder` moved to `binder.SetParserDecoder`.

## Context

| v2                      | v3                                     |
|-------------------------|----------------------------------------|
| `Ctx.Context()`         | `Ctx.RequestCtx()`                     |
| `Ctx.UserContext()`     | `Ctx.Context()`                        |
| `Ctx.SetUserContext()`  | `Ctx.SetContext()`                     |
| `Ctx.Protocol()`        | `Ctx.Scheme()`                         |
| `Ctx.Format(body)`      | `Ctx.AutoFormat(body)`                 |
| `Ctx.Bind(vars)`        | `Ctx.ViewBind(vars)`                   |
| `Ctx.Redirect(to, code)`| `Ctx.Redirect().Status(code).To(to)`   |
| `Ctx.RedirectToRoute`   | `Ctx.Redirect().Route()`               |
| `Ctx.RedirectBack`      | `Ctx.Redirect().Back()`                |
| `Ctx.ParamsInt`         | `fiber.Params[int](c, key)`            |
| `Ctx.QueryInt`          | `fiber.Query[int](c, key)`             |
| `Ctx.QueryBool`         | `fiber.Query[bool](c, key)`            |
| `Ctx.QueryFloat`        | `fiber.Query[float64](c, key)`         |
| `Ctx.AllParams`         | `Ctx.Bind().URI(&out)`                 |
| `Ctx.SendFile(f, bool)` | `Ctx.SendFile(f, fiber.SendFile{})`    |

New in v3: `Ctx.Host`, `Ctx.Protocol` (the HTTP version), `Ctx.Format` with
per-media-type handlers, `Ctx.CBOR`, `Ctx.MsgPack`, `Ctx.SendStreamWriter`,
`Ctx.Drop`, `Ctx.End` and the generic `fiber.Locals`, `fiber.Params`,
`fiber.Query`, `fiber.GetReqHeader` and `fiber.Convert` helpers.

## State

`App.State` is an application wide key/value store for the dependencies that
handlers share:

```go
app.State().Set("db", db)

app.Get("/", func(c fiber.Ctx) error {
    db := fiber.MustGetState[*sql.DB](c.App().State(), "db")
    // ...
})
```

## Hooks

`OnShutdown`, which ran after the shutdown, was split in two so that an
application can react before the server stops accepting connections:

```go
app.Hooks().OnPreShutdown(func() error { return nil })
app.Hooks().OnPostShutdown(func(err error) error { return err })
```

## Testing

`App.Test` takes a `TestConfig` instead of a number of milliseconds:

```go
// v2
app.Test(req, 3000)

// v3
app.Test(req, fiber.TestConfig{Timeout: 3 * time.Second})
```

## Storage

`fiber.Storage` gained a context aware variant of every operation
(`GetWithContext`, `SetWithContext`, `DeleteWithContext`,
`ResetWithContext`), so that middleware can propagate deadlines to the store.

## Client

The client moved from the root package to `github.com/gofiber/fiber/v3/client`
and the agent was replaced by a request builder:

```go
// v2
agent := fiber.Get("https://example.com")
code, body, errs := agent.String()

// v3
resp, err := client.New().Get("https://example.com")
defer resp.Close()
body := resp.String()
```

## Middleware

* `filesystem` and `monitor` were removed; use `static` for the former.
* `static` is new and replaces `App.Static`.
* `timeout.New(handler, duration)` and `timeout.NewWithContext` collapsed into
  `timeout.New(handler, timeout.Config{Timeout: ...})`; the racy variant of v2
  is gone.
* `cors.Config.AllowOrigins`, `AllowMethods`, `AllowHeaders` and
  `ExposeHeaders` are `[]string` instead of comma separated strings.
* `healthcheck.New` serves one probe, configured with `Config.Probe`, on the
  route it is registered on:

  ```go
  app.Get(healthcheck.DefaultLivenessEndpoint, healthcheck.New())
  app.Get(healthcheck.DefaultReadinessEndpoint, healthcheck.New(healthcheck.Config{
      Probe: func(c fiber.Ctx) bool { return db.Ping() == nil },
  }))
  ```

* `requestid.Config.ContextKey` is gone; read the ID with
  `requestid.FromContext(c)`.
* The `logger` tag `${protocol}` now logs the HTTP version; `${scheme}` logs
  http or https.

## Removed constants

The deprecated `MIMEApplicationJavaScript` and
`MIMEApplicationJavaScriptCharsetUTF8` aliases were dropped in favour of the
`MIMETextJavaScript` constants, and `ConstraintGuid` is spelled
`ConstraintGUID`.
