---
id: client
title: 🌎 Client
description: The Client package of Fiber.
sidebar_position: 5
---

The HTTP client lives in its own package, `github.com/gofiber/fiber/v3/client`,
so that an application that only serves requests does not pull it in.

:::info
Fiber v2 exposed `fiber.Client` and `fiber.Agent` from the root package. The
agent is replaced by a request builder; a `Client` holds the settings that every
request shares, a `Request` the ones that are specific to a single exchange.
:::

## Quick start

```go
import "github.com/gofiber/fiber/v3/client"

resp, err := client.Get("https://httpbin.org/get")
if err != nil {
    return err
}
defer resp.Close()

fmt.Println(resp.StatusCode(), resp.String())
```

The package level `Get`, `Head`, `Post`, `Put`, `Patch`, `Delete` and `Options`
helpers use the default client, which is also reachable as `client.C()`.

A response must be released with `Close` once the caller is done with it; its
body is only valid until then.

## Client

```go
c := client.New().
    SetBaseURL("https://api.example.com").
    SetUserAgent("my-service/1.0").
    SetHeader("Authorization", "Bearer "+token).
    SetTimeout(5 * time.Second)

resp, err := c.Get("/users")
```

| Method                                    | Description                                               |
|:------------------------------------------|:----------------------------------------------------------|
| `SetBaseURL(url)`                         | Resolve relative request URLs against `url`.              |
| `SetUserAgent(ua)`                        | Set the `User-Agent` of every request.                    |
| `SetTimeout(d)`                           | Timeout of every request; zero disables it.               |
| `SetHeader(k, v)` / `AddHeader(k, v)`     | Headers of every request.                                 |
| `SetParam(k, v)` / `AddParam(k, v)`       | Query parameters of every request.                        |
| `SetCookie(k, v)`                         | Cookies of every request.                                 |
| `SetJSONMarshal` / `SetJSONUnmarshal`     | Replace the JSON codec.                                   |
| `SetXMLMarshal` / `SetXMLUnmarshal`       | Replace the XML codec.                                    |
| `AddRequestHook(h...)`                    | Hooks that run before a request is sent.                  |
| `AddResponseHook(h...)`                   | Hooks that run after a response was received.             |
| `Client()`                                | The underlying `*fasthttp.Client`.                        |
| `R()`                                     | A new `*Request` bound to the client.                     |

## Request

```go
resp, err := c.R().
    SetMethod(fiber.MethodPut).
    SetURL("/users/:id").
    SetPathParam("id", "42").
    SetJSON(user).
    Send()
```

| Method                                 | Description                                                 |
|:---------------------------------------|:------------------------------------------------------------|
| `SetMethod(m)` / `SetURL(u)`           | Method and URL of the request.                              |
| `SetContext(ctx)`                      | Cancelling the context aborts the request.                  |
| `SetTimeout(d)`                        | Overrides the timeout of the client.                        |
| `SetHeader` / `AddHeader`              | Request headers.                                            |
| `SetParam` / `AddParam`                | Query parameters.                                           |
| `SetPathParam(k, v)`                   | Replaces `:k` in the URL.                                   |
| `SetCookie(k, v)`                      | Request cookie.                                             |
| `SetRawBody(b)`                        | Body, sent as is.                                           |
| `SetJSON(v)` / `SetXML(v)`             | Encoded body, sets the matching `Content-Type`.             |
| `SetFormData(k, v)`                    | Form field; without files an urlencoded body is sent.       |
| `SetFile(name, path)` / `AddFile(f)`   | File part; turns the body into a multipart body.            |
| `Send()`                               | Performs the request.                                       |

## Response

| Method                | Description                                      |
|:----------------------|:-------------------------------------------------|
| `StatusCode()`        | Status code of the response.                     |
| `Status()`            | Status message belonging to the status code.     |
| `Protocol()`          | HTTP protocol of the response.                   |
| `Header(k)`           | First value of the response header `k`.          |
| `Headers(k)`          | All values of the response header `k`.           |
| `Cookies()`           | Cookies the response set.                        |
| `Body()` / `String()` | Response body.                                   |
| `JSON(v)` / `XML(v)`  | Decode the body into `v`.                        |
| `Save(w)`             | Write the body to `w`.                           |
| `Close()`             | Release the response.                            |

## Config

The shortcut methods accept a `Config` so that a one-off request does not need
the builder:

```go
resp, err := client.Post("https://api.example.com/users", client.Config{
    Ctx:    ctx,
    Header: map[string]string{"X-Request-Id": id},
    Body:   user, // encoded as JSON
})
```

| Field                        | Description                                                        |
|:-----------------------------|:-------------------------------------------------------------------|
| `Ctx`                        | Context of the request.                                            |
| `Body`                       | `[]byte` and `string` are sent as is, anything else as JSON.        |
| `Header`, `Param`, `Cookie`  | Set on the request.                                                |
| `FormData`                   | Sent as an urlencoded body.                                        |
| `UserAgent`, `Referer`       | Set the matching headers.                                          |
| `Timeout`                    | Overrides the timeout of the client.                               |

## Hooks

```go
c := client.New().
    AddRequestHook(func(c *client.Client, req *client.Request) error {
        req.SetHeader("X-Trace-Id", trace.ID())
        return nil
    }).
    AddResponseHook(func(c *client.Client, resp *client.Response, req *client.Request) error {
        log.Infof("%s %s -> %d", req.Method(), req.URL(), resp.StatusCode())
        return nil
    })
```

A hook that returns an error aborts the exchange and the error is returned to
the caller.
