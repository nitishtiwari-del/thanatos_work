---
id: app
title: 🚀 App
description: The app instance conventionally denotes the Fiber application.
sidebar_position: 2
---

import RoutingHandler from './../partials/routing/handler.md';

## Static files

`App.Static` and the `fiber.Static` config were removed; files are served by
the [static](./middleware/static.md) middleware.

```go title="Example"
app.Get("/*", static.New("./public", static.Config{
  Compress:      true,
  ByteRange:     true,
  Browse:        true,
  IndexNames:    []string{"john.html"},
  CacheDuration: 10 * time.Second,
  MaxAge:        3600,
}))
```

## Route Handlers

<RoutingHandler />

## Mounting a sub app

`App.Mount` was removed; `Use` attaches another Fiber instance as a sub router.

```go title="Signature"
func (app *App) Use(args ...any) Router
```

```go title="Examples"
func main() {
    app := fiber.New()
    micro := fiber.New()
    app.Use("/john", micro) // GET /john/doe -> 200 OK

    micro.Get("/doe", func(c fiber.Ctx) error {
        return c.SendStatus(fiber.StatusOK)
    })

    log.Fatal(app.Listen(":3000"))
}
```

## MountPath

The `MountPath` property contains one or more path patterns on which a sub-app was mounted.

```go title="Signature"
func (app *App) MountPath() string
```

```go title="Examples"
func main() {
	app := fiber.New()
	one := fiber.New()
	two := fiber.New()
	three := fiber.New()

	two.Use("/three", three)
	one.Use("/two", two)
	app.Use("/one", one)
  
	one.MountPath()   // "/one"
	two.MountPath()   // "/one/two"
	three.MountPath() // "/one/two/three"
	app.MountPath()   // ""
}
```

:::caution
Mounting order is important for MountPath. If you want to get mount paths properly, you should start mounting from the deepest app.
:::

## Group

You can group routes by creating a `*Group` struct.

```go title="Signature"
func (app *App) Group(prefix string, handlers ...Handler) Router
```

```go title="Examples"
func main() {
  app := fiber.New()

  api := app.Group("/api", handler)  // /api

  v1 := api.Group("/v1", handler)   // /api/v1
  v1.Get("/list", handler)          // /api/v1/list
  v1.Get("/user", handler)          // /api/v1/user

  v2 := api.Group("/v2", handler)   // /api/v2
  v2.Get("/list", handler)          // /api/v2/list
  v2.Get("/user", handler)          // /api/v2/user

  log.Fatal(app.Listen(":3000"))
}
```

## Route

`Route` returns a builder in which the path takes priority over the HTTP
method. In Fiber v2 it took a callback that received a `Router`.

```go title="Signature"
func (app *App) Route(path string) Register
```

```go title="Examples"
func main() {
  app := fiber.New()

  app.Route("/test").Get(handler).Post(handler) // GET and POST /test

  app.Route("/test").Route("/foo").Get(handler) // GET /test/foo

  log.Fatal(app.Listen(":3000"))
}
```

## Server

Server returns the underlying [fasthttp server](https://godoc.org/github.com/valyala/fasthttp#Server)

```go title="Signature"
func (app *App) Server() *fasthttp.Server
```

```go title="Examples"
func main() {
    app := fiber.New()

    app.Server().MaxConnsPerIP = 1

    // ...
}
```

## Server Shutdown

Shutdown gracefully shuts down the server without interrupting any active connections. Shutdown works by first closing all open listeners and then waits indefinitely for all connections to return to idle before shutting down.

ShutdownWithTimeout will forcefully close any active connections after the timeout expires.

ShutdownWithContext shuts down the server including by force if the context's deadline is exceeded.

```go
func (app *App) Shutdown() error
func (app *App) ShutdownWithTimeout(timeout time.Duration) error
func (app *App) ShutdownWithContext(ctx context.Context) error
```

## HandlersCount

This method returns the amount of registered handlers.

```go title="Signature"
func (app *App) HandlersCount() uint32
```

## Stack

This method returns the original router stack

```go title="Signature"
func (app *App) Stack() [][]*Route
```

```go title="Examples"
var handler = func(c fiber.Ctx) error { return nil }

func main() {
    app := fiber.New()

    app.Get("/john/:age", handler)
    app.Post("/register", handler)

    data, _ := json.MarshalIndent(app.Stack(), "", "  ")
    fmt.Println(string(data))

    app.Listen(":3000")
}
```

```javascript title="Result"
[
  [
    {
      "method": "GET",
      "path": "/john/:age",
      "params": [
        "age"
      ]
    }
  ],
  [
    {
      "method": "HEAD",
      "path": "/john/:age",
      "params": [
        "age"
      ]
    }
  ],
  [
    {
      "method": "POST",
      "path": "/register",
      "params": null
    }
  ]
]
```

## Name

This method assigns the name of latest created route.

```go title="Signature"
func (app *App) Name(name string) Router
```

```go title="Examples"
var handler = func(c fiber.Ctx) error { return nil }

func main() {
    app := fiber.New()

    app.Get("/", handler)
    app.Name("index")

    app.Get("/doe", handler).Name("home")

    app.Trace("/tracer", handler).Name("tracert")

    app.Delete("/delete", handler).Name("delete")

    a := app.Group("/a")
    a.Name("fd.")

    a.Get("/test", handler).Name("test")

    data, _ := json.MarshalIndent(app.Stack(), "", "  ")
    fmt.Print(string(data))

    app.Listen(":3000")

}
```

```javascript title="Result"
[
  [
    {
      "method": "GET",
      "name": "index",
      "path": "/",
      "params": null
    },
    {
      "method": "GET",
      "name": "home",
      "path": "/doe",
      "params": null
    },
    {
      "method": "GET",
      "name": "fd.test",
      "path": "/a/test",
      "params": null
    }
  ],
  [
    {
      "method": "HEAD",
      "name": "",
      "path": "/",
      "params": null
    },
    {
      "method": "HEAD",
      "name": "",
      "path": "/doe",
      "params": null
    },
    {
      "method": "HEAD",
      "name": "",
      "path": "/a/test",
      "params": null
    }
  ],
  null,
  null,
  [
    {
      "method": "DELETE",
      "name": "delete",
      "path": "/delete",
      "params": null
    }
  ],
  null,
  null,
  [
    {
      "method": "TRACE",
      "name": "tracert",
      "path": "/tracer",
      "params": null
    }
  ],
  null
]
```

## GetRoute

This method gets the route by name.

```go title="Signature"
func (app *App) GetRoute(name string) Route
```

```go title="Examples"
var handler = func(c fiber.Ctx) error { return nil }

func main() {
    app := fiber.New()

    app.Get("/", handler).Name("index")
    
    data, _ := json.MarshalIndent(app.GetRoute("index"), "", "  ")
	fmt.Print(string(data))


	app.Listen(":3000")

}
```

```javascript title="Result"
{
  "method": "GET",
  "name": "index",
  "path": "/",
  "params": null
}
```

## GetRoutes

This method gets all routes.

```go title="Signature"
func (app *App) GetRoutes(filterUseOption ...bool) []Route
```

When filterUseOption equal to true, it will filter the routes registered by the middleware.
```go title="Examples"
func main() {
	app := fiber.New()
	app.Post("/", func (c fiber.Ctx) error {
		return c.SendString("Hello, World!")
	}).Name("index")
	data, _ := json.MarshalIndent(app.GetRoutes(true), "", "  ")
	fmt.Print(string(data))
}
```

```javascript title="Result"
[
    {
        "method": "POST",
        "name": "index",
        "path": "/",
        "params": null
    }
]
```

## Config

Config returns the app config as value \( read-only \).

```go title="Signature"
func (app *App) Config() Config
```

## Handler

Handler returns the server handler that can be used to serve custom \*fasthttp.RequestCtx requests.

```go title="Signature"
func (app *App) Handler() fasthttp.RequestHandler
```

## Listen

Listen serves HTTP requests from the given address. The optional
`ListenConfig` carries everything that only matters while the server starts or
stops; in Fiber v2 those settings were spread over `fiber.Config` and the
`ListenTLS`, `ListenTLSWithCertificate`, `ListenMutualTLS` and
`ListenMutualTLSWithCertificate` methods, all of which were removed.

```go title="Signature"
func (app *App) Listen(addr string, config ...ListenConfig) error
```

```go title="Examples"
// Listen on port :8080
app.Listen(":8080")

// Custom host
app.Listen("127.0.0.1:8080")

// Prefork, without the startup message
app.Listen(":8080", fiber.ListenConfig{
  EnablePrefork:         true,
  DisableStartupMessage: true,
})
```

### TLS

A TLS listener is set up as soon as `CertFile` and `CertKeyFile` are given:

```go title="Examples"
app.Listen(":443", fiber.ListenConfig{
  CertFile:    "./cert.pem",
  CertKeyFile: "./cert.key",
})
```

Client certificates are required as soon as `CertClientFile` is given, which
replaces `ListenMutualTLS`:

```go title="Examples"
app.Listen(":443", fiber.ListenConfig{
  CertFile:       "./cert.pem",
  CertKeyFile:    "./cert.key",
  CertClientFile: "./ca-chain-cert.pem",
})
```

Both default to the following config; use `TLSConfigFunc` to adjust it.

```go title="Default \*tls.Config"
&tls.Config{
    MinVersion:     tls.VersionTLS12,
    Certificates:   []tls.Certificate{cert},
    GetCertificate: tlsHandler.GetClientInfo,
    // with CertClientFile
    ClientAuth: tls.RequireAndVerifyClientCert,
    ClientCAs:  clientCertPool,
}
```

### Graceful shutdown

```go title="Examples"
ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
defer cancel()

app.Listen(":3000", fiber.ListenConfig{
  GracefulContext:   ctx,
  ShutdownTimeout:   10 * time.Second,
  OnShutdownSuccess: func() { log.Info("bye") },
})
```

## Listener

You can pass your own [`net.Listener`](https://pkg.go.dev/net/#Listener) using the `Listener` method. This method can be used to enable **TLS/HTTPS** with a custom tls.Config.

```go title="Signature"
func (app *App) Listener(ln net.Listener, config ...ListenConfig) error
```

```go title="Examples"
ln, _ := net.Listen("tcp", ":3000")

cer, _:= tls.LoadX509KeyPair("server.crt", "server.key")

ln = tls.NewListener(ln, &tls.Config{Certificates: []tls.Certificate{cer}})

app.Listener(ln)
```

## Test

Testing your application is done with the **Test** method. Use this method for creating `_test.go` files or when you need to debug your routing logic.

The default timeout is `1s`; set `TestConfig.Timeout` to `0` to disable it. In Fiber v2 the timeout was passed as a number of milliseconds.

```go title="Signature"
func (app *App) Test(req *http.Request, config ...TestConfig) (*http.Response, error)
```

```go title="TestConfig"
type TestConfig struct {
    // Maximum duration a test may run before it is aborted. Zero disables it.
    // Default: time.Second
    Timeout time.Duration

    // Return os.ErrDeadlineExceeded once Timeout is exceeded, instead of the
    // partial response.
    // Default: true
    FailOnTimeout bool
}
```

```go title="Examples"
// Create route with GET method for test:
app.Get("/", func(c fiber.Ctx) error {
  fmt.Println(c.BaseURL())              // => http://google.com
  fmt.Println(c.Get("X-Custom-Header")) // => hi

  return c.SendString("hello, World!")
})

// http.Request
req := httptest.NewRequest("GET", "http://google.com", nil)
req.Header.Set("X-Custom-Header", "hi")

// http.Response
resp, _ := app.Test(req, fiber.TestConfig{Timeout: 3 * time.Second})

// Do something with results:
if resp.StatusCode == fiber.StatusOK {
  body, _ := io.ReadAll(resp.Body)
  fmt.Println(string(body)) // => Hello, World!
}
```

## Hooks

Hooks is a method to return [hooks](../guide/hooks.md) property.

```go title="Signature"
func (app *App) Hooks() *Hooks
```