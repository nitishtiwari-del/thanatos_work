---
id: static
---

# Static

Static serves the files below a root directory or an `fs.FS`.

:::info
It replaces `App.Static` and the `filesystem` middleware of Fiber v2, which both
built the file server into the router. In v3 serving files is a middleware, so it
composes with everything else: it can be mounted under a prefix, wrapped in
authentication, or used as the last handler of a route.
:::

## Signatures

```go
func New(root string, cfg ...Config) fiber.Handler
```

## Examples

```go
import (
  "github.com/gofiber/fiber/v3"
  "github.com/gofiber/fiber/v3/middleware/static"
)

func main() {
  app := fiber.New()

  // Serve ./public at the root of the application
  app.Get("/*", static.New("./public"))

  // Serve ./public under a prefix
  app.Use("/assets", static.New("./public"))

  // Serve a single file
  app.Get("/favicon.ico", static.New("./public/favicon.ico"))

  log.Fatal(app.Listen(":3000"))
}
```

An `embed.FS`, or any other `fs.FS`, is served by passing it in the config:

```go
//go:embed public
var embedded embed.FS

app.Get("/*", static.New("public", static.Config{FS: embedded}))
```

A request for a file that does not exist is passed on to the next handler,
unless `Config.NotFoundHandler` is set:

```go
app.Use(static.New("./public", static.Config{
  NotFoundHandler: func(c fiber.Ctx) error {
    return c.Status(fiber.StatusNotFound).SendString("not here")
  },
}))
```

## Config

| Property        | Type                    | Description                                                                     | Default                 |
|:----------------|:------------------------|:--------------------------------------------------------------------------------|:------------------------|
| Next            | `func(fiber.Ctx) bool`  | Function to skip this middleware when returned true.                            | `nil`                   |
| FS              | `fs.FS`                 | File system to serve the files from, for example an `embed.FS`.                  | `nil`                   |
| ModifyResponse  | `fiber.Handler`         | Runs after the file was written and may alter the response.                      | `nil`                   |
| NotFoundHandler | `fiber.Handler`         | Handles requests for files that do not exist.                                    | `nil`                   |
| IndexNames      | `[]string`              | Index files to look for in a directory.                                          | `[]string{"index.html"}`|
| CacheDuration   | `time.Duration`         | Expiration of inactive file handlers; a negative value disables the cache.       | `10 * time.Second`      |
| MaxAge          | `int`                   | `max-age` in seconds of the `Cache-Control` header set on the file response.      | `0`                     |
| Compress        | `bool`                  | Cache compressed variants of the files and serve them when the client accepts them. | `false`              |
| ByteRange       | `bool`                  | Enable byte range requests.                                                      | `false`                 |
| Browse          | `bool`                  | Enable directory browsing.                                                       | `false`                 |
| Download        | `bool`                  | Set `Content-Disposition: attachment` on the file response.                       | `false`                 |
