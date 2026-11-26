---
id: requestid
---

# RequestID

RequestID middleware for [Fiber](https://github.com/gofiber/fiber) that adds an identifier to the response.

## Signatures

```go
func New(config ...Config) fiber.Handler
```

## Examples

Import the middleware package that is part of the Fiber web framework

```go
import (
  "github.com/gofiber/fiber/v3"
  "github.com/gofiber/fiber/v3/middleware/requestid"
)
```

After you initiate your Fiber app, you can use the following possibilities:

```go
// Initialize default config
app.Use(requestid.New())

// Or extend your config for customization
app.Use(requestid.New(requestid.Config{
    Header:    "X-Custom-Header",
    Generator: func() string {
        return "static-id"
    },
}))
```

## Reading the request ID

The middleware stores the ID under a private key, so it cannot collide with the
locals of other packages. Read it back with `FromContext`:

```go
app.Get("/", func(c fiber.Ctx) error {
    return c.SendString(requestid.FromContext(c))
})
```

:::info
Fiber v2 exposed the locals key through `Config.ContextKey`, which has been
removed in favour of `FromContext`.
:::

## Config

| Property   | Type                    | Description                                                         | Default        |
|:-----------|:------------------------|:--------------------------------------------------------------------|:---------------|
| Next       | `func(fiber.Ctx) bool`  | Next defines a function to skip this middleware when returned true. | `nil`          |
| Header     | `string`                | Header is the header key where to get/set the unique request ID.    | "X-Request-ID" |
| Generator  | `func() string`         | Generator defines a function to generate the unique identifier.     | utils.UUID     |

## Default Config
The default config uses a fast UUID generator which will expose the number of
requests made to the server. To conceal this value for better privacy, use the
`utils.UUIDv4` generator.

```go
var ConfigDefault = Config{
	Next:      nil,
	Header:    fiber.HeaderXRequestID,
	Generator: utils.UUID,
}
```
