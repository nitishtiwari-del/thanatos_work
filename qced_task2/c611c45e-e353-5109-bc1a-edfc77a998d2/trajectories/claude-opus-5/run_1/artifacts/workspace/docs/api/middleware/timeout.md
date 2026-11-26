---
id: timeout
---

# Timeout

Timeout wraps a `fiber.Handler` and gives it a request context that is
cancelled once the configured duration elapsed. A handler that reports the
cancellation — by returning `context.DeadlineExceeded` or one of
`Config.Errors` — is answered with `408 Request Timeout` through the
centralized [ErrorHandler](https://docs.gofiber.io/guide/error-handling).

The middleware does not cancel a long running execution on its own: the wrapped
handler has to pass `c.Context()` down to the operations it performs and honour
the cancellation.

:::info
Fiber v2 shipped two constructors: `New`, which ran the handler in its own
goroutine and raced with it, and `NewWithContext`. Only the context based
variant survived, under the name `New`.
:::

## Signatures

```go
func New(handler fiber.Handler, config ...Config) fiber.Handler
```

## Examples

```go
import (
  "context"
  "time"

  "github.com/gofiber/fiber/v3"
  "github.com/gofiber/fiber/v3/middleware/timeout"
)

func main() {
  app := fiber.New()

  app.Get("/slow", timeout.New(slow, timeout.Config{Timeout: 2 * time.Second}))

  log.Fatal(app.Listen(":3000"))
}

func slow(c fiber.Ctx) error {
  // The context is cancelled once the timeout elapsed
  if err := work(c.Context()); err != nil {
    return err
  }

  return c.SendString("done")
}
```

Errors that are not `context.DeadlineExceeded` but still mean "out of time",
such as a driver specific error, can be listed in `Config.Errors`:

```go
var ErrSlowQuery = errors.New("slow query")

app.Get("/", timeout.New(handler, timeout.Config{
  Timeout: time.Second,
  Errors:  []error{ErrSlowQuery},
}))
```

## Config

| Property  | Type                    | Description                                                                  | Default                        |
|:----------|:------------------------|:-----------------------------------------------------------------------------|:-------------------------------|
| Next      | `func(fiber.Ctx) bool`  | Function to skip this middleware when returned true.                         | `nil`                          |
| Timeout   | `time.Duration`         | Deadline of the request. Zero or less disables the middleware.               | `0`                            |
| Errors    | `[]error`               | Additional errors that are treated as a timeout.                             | `nil`                          |
| OnTimeout | `fiber.Handler`         | Handler that produces the response when the timeout was exceeded.            | returns `fiber.ErrRequestTimeout` |
