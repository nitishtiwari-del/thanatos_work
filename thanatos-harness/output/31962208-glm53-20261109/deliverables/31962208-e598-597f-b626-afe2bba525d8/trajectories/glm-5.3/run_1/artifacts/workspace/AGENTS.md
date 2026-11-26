# Repository notes

This is the RealWorld ("Conduit") example backend, ported from Spring Boot 2.6 to Micronaut 4
(platform `io.micronaut.platform:micronaut-platform:4.10.22`) on Netty. No Spring, DGS,
mybatis-spring or servlet artifact is referenced anywhere; the launcher is
`build/install/realworld/bin/realworld` from `./gradlew --offline installDist`.

## Layout

- `io.spring.api` — the REST controllers of the original, unchanged in shape. They take an
  `ApiRequest` and answer an `ApiResult` instead of Spring's annotations.
- `io.spring.api.http` — the request handling the original's container, security chain, CORS
  processor and MVC framework did implicitly: `ApiFilter` (one Netty filter for every request),
  `SecurityChain` (the JWT token and the 401/403 answers), `Router`/`ApiDispatcher` (routing and
  the single place exceptions become HTTP answers), `BodyReader`, `Negotiator` (the `Accept`
  handling), `ErrorPages` (Boot's JSON error document and its whitelabel page), `Cors`,
  `FirewallCustomizer` (the request targets Tomcat refused).
- `io.spring.graphql` — the same schema served by graphql-java instead of DGS: `GraphqlController`
  (the DGS transport: GET/POST, JSON, form and `application/graphql` bodies), the original's data
  fetchers and mutations behind them, `GraphQLCustomizeExceptionHandler` for their failures.
- `io.spring.infrastructure.mybatis` — plain MyBatis: `MyBatisSessions` runs every mapper call in
  its own session the way the original's template did; the XML mappers are unchanged.
- `io.spring.core`, `io.spring.application` — the domain, unchanged except where a framework
  annotation had to go (the validators take their repositories through a `MethodValidator`).

## Behaviour contract

The running original is the authority, not the RealWorld spec. Answers must match its status
codes, headers, JSON members and order, the whitelabel page and the GraphQL error documents.
Differences that are exempt by design: JWT strings, generated ids and timestamps, the order of a
`tagList`, the order of the entries in a validation error map, the `Allow` header's order (it
came from a hash set of Spring's enum values, so it differs between two runs of the original),
class-loader names inside exception messages, the exception class name before
`: Required header '…' was not provided`, and the column number in a JSON parse-error location.

## Build

- `./gradlew --offline installDist` builds the launcher; `./gradlew --offline test` runs the
  suite (the original's tests, adapted to Micronaut test, plus `HttpRequestHandlingTest` for the
  request handling the frameworks did).
- `gradle.properties` gives the Gradle JVM the `--add-exports` flags google-java-format needs on
  JDK 17; spotless formats with `./gradlew --offline spotlessJavaApply`.
- The service reads `SERVER_PORT` (default 8080) and migrates the SQLite `dev.db` in its working
  directory at startup through Flyway. The original's keys `jwt.secret`, `jwt.sessionTime` and
  `image.default` are unchanged.

## Negotiation and request bodies (verified against the running original)

`Accept`, through `Negotiator`:

- The header is parsed like Spring's `MediaType.parseMediaTypes`: entries split on commas, empty
  ones skipped, a parameter without `=` ignored, and one entry the parser refuses (no slash, a bad
  token, an unparsable `q`, an unknown or empty charset) fails the whole header, which the
  original answered with an empty 406 (no content type, no error page).
- An accepted type is picked over the producible ones (`application/json`, `application/*+json`)
  like Spring's `writeWithMessageConverters`: every compatible pair yields the more specific of
  the accepted type and the producible one carrying the accepted quality, the list is sorted by
  specificity then quality, the first concrete type wins, and its `q` parameter is dropped from
  the answer's content type. A plain `*/*` (no parameters) skips the selection and the answer is
  the converter's own `application/json`.
- The picked type's other parameters are written back verbatim (`foo=bar`, the charset's exact
  spelling), and the answer's body is encoded in the picked charset.
- A charset is only writable in Jackson's JSON encodings by canonical name: UTF-8, US-ASCII,
  UTF-16BE, UTF-16LE, UTF-32BE and UTF-32LE. Anything else (ISO-8859-1, UTF-16, UTF-32) fails the
  write, so the success answer is an empty 406 and an error page keeps its status but writes no
  content.
- The error page picks its HTML form whenever an accepted type names text html or a text wildcard
  subtype (whatever its quality), but never through a plain `*/*`; its content type is always
  `text/html;charset=UTF-8`.

`Content-Type`, through `BodyReader`, in this order: a missing one is a 415 with
`Accept: application/json, application/*+json`; a list, an unparsable value or a wildcard type
with a concrete subtype is a 415 without that header; `multipart/*` without a `boundary`
parameter with a value is a 500 through the error page; an unusable charset is a 415 without the
header; a wildcard subtype without a charset parameter is a 500 (nothing was read or executed); a
concrete non-JSON type is a 415 with the header; otherwise the body is read. A suffixed JSON
family type (`application/*+json`) is only readable when it names a charset.
