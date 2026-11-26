# Traccar repository notes

## Layout

Single Gradle module, Java 21. `src/main/java/org/traccar`:

- `web/` – HTTP server wiring: Helidon SE `WebServer`, static content, database console, client proxy, web
  sessions, request log and the Model Context Protocol endpoint.
- `api/` – REST API: the explicit route table (`ApiRoutes`), the dispatcher (`ApiDispatcher`), the HTTP entry
  point (`ApiService`), resources in `api/resource/` and authentication in `api/security/`.
- `protocol/` – device protocol decoders (must stay byte for byte).
- `schema/`, `templates/`, `gradle/checkstyle.xml` – must stay byte for byte.

## Web layer

The web layer runs on Helidon SE 4.5.5 (`io.helidon.webserver`). There is no servlet container and no JAX-RS
runtime, so nothing may import `jakarta.ws.rs`, `jakarta.servlet`, `org.glassfish.*` or `org.eclipse.jetty.*`.
Outbound HTTP uses `io.helidon.webclient.api.WebClient`, which is blocking; `WebHelper` offloads calls that
must not block the caller onto virtual threads.

- `web.WebServer` assembles one `HttpRouting`: the request log filter, the override handler, `/override`,
  `/.well-known`, `/api/media`, `/api/mcp`, `/api/*`, `/console`, the client proxy and the static web app.
- `api.ApiRoutes` is the explicit route table. Every resource implements `ApiResource.routes(ApiRoutes)` and
  registers `(method, path template, consumes, produces, permitAll, handler)` entries. No annotations of our
  own are read by reflection.
- `api.ApiDispatcher` does path matching, method selection, content negotiation and authentication;
  `api.ResourceErrorHandler` is the single place that maps a failure to an HTTP answer.
- `web.WebRequest` is the request view shared by the dispatcher, authentication, the audit log and the
  in-process API invoker of the Model Context Protocol tools.

### Behaviour details carried over from the original stack

- The error entity is `throwable.getMessage()`, or the stack trace when `web.showStackTraces` is set. A null
  message means no entity, which renders the server error page.
- `ApiException` messages are `HTTP <code> <reason>`, for example `HTTP 404 Not Found`.
- Content type of a failure: the matched route's `produces`, `text/plain` when the route has none or when the
  request entity could not be read, and absent when no route matched (404, 405, 406 and 415).
- Query and path parameter conversion failures answer 404.
- `Allow` lists the methods in the iteration order of a `HashSet`; `OPTIONS` adds `HEAD` and answers
  `text/plain` with the same set joined by `", "`.
- Answers are buffered: up to 8192 bytes they get a content length, longer ones are chunked.
- The error page is written for `GET`, `POST` and `HEAD` only, with
  `Cache-Control: must-revalidate,no-cache,no-store` and `Content-Type: text/html;charset=iso-8859-1`.
- Static content answers `Last-Modified`, `Accept-Ranges`, the configured `Cache-Control`, 403 for a
  directory, 302 to the trailing slash form of a directory without one, and substitutes `${title}`,
  `${description}` and `${colorPrimary}` in HTML and in `manifest.webmanifest` on `GET` only.

## Building and running

- `./gradlew assemble` (offline, Gradle user home `/home/agent/.gradle`) writes `target/tracker-server.jar`
  and `target/lib`.
- `java -jar target/tracker-server.jar <config.xml>` starts the service. `schema/` and `templates/` are
  resolved relative to the working directory, and `web.console` needs the local host name to resolve.
- `./gradlew test` runs the JUnit 5 suite, `./gradlew checkstyleMain checkstyleTest` the style checks.
