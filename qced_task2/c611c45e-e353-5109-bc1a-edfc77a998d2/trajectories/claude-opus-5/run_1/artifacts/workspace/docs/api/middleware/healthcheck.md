---
id: healthcheck
---

# Health Check

Health check handler for [Fiber](https://github.com/gofiber/fiber). It answers
a probe with `200 OK` while the probe function reports healthy and with
`503 Service Unavailable` once it does not.

:::info
Fiber v2 configured the liveness and the readiness probe, including their
endpoints, in a single middleware. In v3 one handler serves one probe and the
endpoint is simply the route the handler is registered on, so the number and the
naming of the probes is a matter of routing.
:::

Only `GET` and `HEAD` requests are probed; any other method is passed on to the
next handler.

## Signatures

```go
func New(config ...Config) fiber.Handler
```

The endpoints the Kubernetes style probes are conventionally served on are
available as constants. They are not registered automatically:

```go
const (
    DefaultLivenessEndpoint  = "/livez"
    DefaultReadinessEndpoint = "/readyz"
    DefaultStartupEndpoint   = "/startupz"
)
```

## Examples

```go
import (
  "github.com/gofiber/fiber/v3"
  "github.com/gofiber/fiber/v3/middleware/healthcheck"
)

func main() {
  app := fiber.New()

  // Liveness: the process is up
  app.Get(healthcheck.DefaultLivenessEndpoint, healthcheck.New())

  // Readiness: the dependencies are reachable
  app.Get(healthcheck.DefaultReadinessEndpoint, healthcheck.New(healthcheck.Config{
    Probe: func(c fiber.Ctx) bool {
      return db.PingContext(c.Context()) == nil
    },
  }))

  // Any other route works just as well
  app.Get("/healthz", healthcheck.New())

  log.Fatal(app.Listen(":3000"))
}
```

## Config

| Property | Type                    | Description                                                     | Default                              |
|:---------|:------------------------|:----------------------------------------------------------------|:-------------------------------------|
| Next     | `func(fiber.Ctx) bool`  | Function to skip this middleware when returned true.            | `nil`                                |
| Probe    | `HealthChecker`         | Reports whether the probed aspect of the application is healthy.| `func(fiber.Ctx) bool { return true }` |
