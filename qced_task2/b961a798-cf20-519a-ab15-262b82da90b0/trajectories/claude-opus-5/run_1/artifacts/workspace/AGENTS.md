# microservice-api-spring-boot - repository notes

A small HTTP API on **Quarkus 3.15.1** (Java 21, Maven). The repository name, the package names
(`de.jonashackt.springbootvuejs.*`) and the API are historical and must stay as they are - only the
framework underneath was migrated.

## Layout

| Path                                            | Content                                                     |
|-------------------------------------------------|-------------------------------------------------------------|
| `src/main/java/.../MicroserviceApiApplication`  | `@QuarkusMain`, switches Quarkus' URI validation off         |
| `src/main/java/.../controller/BackendController`| the endpoints below `/api`                                   |
| `src/main/java/.../domain/User`                 | the JPA entity (`users` table)                               |
| `src/main/java/.../repository/UserRepository`   | Panache repository, finders by first and last name           |
| `src/main/java/.../exception/UserNotFoundException` | answered with 404                                        |
| `src/main/java/.../web/*`                       | the HTTP layer (see below)                                   |
| `src/main/resources/application.properties`     | port 8098, credentials, realm, in-memory H2                  |
| `deployment/`                                   | Pulumi program, health check on `/actuator/health`           |
| `.github/workflows/`                            | build & publish (Paketo), manual deploy / undeploy (Pulumi)  |

## Build, run, test

```shell
mvn -o -B package -DskipTests        # offline build, Maven resolves from /opt/m2/repository
java -jar target/quarkus-app/quarkus-run.jar   # listens on 8098
mvn -o test                          # 28 tests, all @QuarkusTest
```

`JAVA_HOME=/opt/java/openjdk` has to be on the `PATH` in this environment - `java` is not on the
default `PATH`, only `mvn` is.

## The HTTP layer

`web/HttpPipeline` registers one chain of Vert.x routes on the router, all of them at the lowest
possible order so that no other route sees a request first:

1. `RequestFirewall` - rejects `TRACE` and unknown methods (400, empty), request lines the HTTP
   layer refuses (400 with the fixed error page, `Content-Type: text/html;charset=utf-8`) and
   suspicious paths (400 rendered as an error response, *without* the security headers, because the
   firewall answers before them).
2. `SecurityHeaders` - `X-Content-Type-Options`, `X-XSS-Protection: 0`, `Cache-Control`, `Pragma`,
   `Expires`, `X-Frame-Options: DENY`; no HSTS over plain HTTP.
3. `CrossOriginRequests` - `Vary` on every answer, preflights answered right away (also for the own
   origin, where they are no CORS requests at all), `Access-Control-Allow-Origin: *` for the methods
   an endpoint serves, `403 Invalid CORS request` otherwise.
4. `HttpBasicAuthentication` - credentials are read on every path (unreadable ones are challenged
   everywhere), `/api/secured` is challenged without them, realm `Realm`.
5. `ApiRoutes` - the route table; path and method matching, `OPTIONS` and `405` answers, 404 for
   unknown paths. Runs as a blocking handler, because the endpoints use the database.

`ContentNegotiation` + `MediaRange` pick the response media type from `Accept`, `Responses` writes
successful bodies, `ErrorResponses` renders every error as a JSON error document, as the error page
or without a body.

## Behaviour that is easy to break

These are the answers the API is expected to keep; `ApiBehaviourTest` guards them.

* `GET /api/hello` answers **every** method except `OPTIONS`/`TRACE`; `OPTIONS` answers
  `Allow: GET,HEAD,POST,PUT,PATCH,DELETE,OPTIONS`, a `405` reports only the declared methods
  (`Allow: GET` for `/api/user/{id}`, `Allow: POST` for the creation endpoint).
* The id of `/api/user/{id}` is converted with whitespace removed, `0x`/`#` read as hexadecimal,
  everything else as a decimal number - `01`, `+1`, ` 1`, `0x1`, `#1` all reach user 1, `1.0`,
  `1e2`, `abc` and numbers that do not fit a `long` are 400.
* Text endpoints echo the requested media type (`Accept: application/json` answers the hello text as
  `application/json`, without a charset; everything else gets `;charset=UTF-8`), JSON endpoints only
  answer JSON media types with a charset Jackson can write.
* Error responses: JSON error document `{timestamp,status,error,path}` (timestamp
  `yyyy-MM-dd'T'HH:mm:ss.SSS+00:00`), the error page when a media type that covers `text/html` is at
  least as acceptable as one that covers everything (`*/*, text/html;q=0.1` gets the document,
  `*/*;q=0.5, text/html;q=0.5` the page), and no body at all when neither is acceptable. `/error`
  itself answers 500 with `status` 999 and `error` `None` and no path.
* A request with `Content-Type: multipart/form-data` but without a boundary announces a body that
  cannot be read: it is answered with 500 once it reaches the routing, and with the error page of
  the HTTP layer when it is refused before that (the firewall, the Basic challenge).
* The limits of the HTTP layer, which `RequestFirewall` keeps because the HTTP server of Quarkus
  answers them differently (414 or 431 instead of 400): the request line and the headers together
  may be 8192 bytes, there may be 100 headers, a header needs a name - everything beyond is 400
  with the error page of the HTTP layer. The limits of the server itself are raised out of the way
  in `application.properties`. An `Accept` header may name 50 media types; a longer one cannot be
  parsed, which answers 406 without a body.
* `CONNECT` is answered with 501, every other method the API does not serve with an empty 400.
* Management endpoints: only `/actuator` and `/actuator/health` (plus `/actuator/health/{*path}`,
  which answers 404 without a body for every component). They answer
  `application/vnd.spring-boot.actuator.v3+json` by default. Nothing is served below `/q`.
* Trailing slashes, a different spelling or a file extension never reach an endpoint
  (`/api/hello/`, `/api/Hello`, `/api/hello.json` are all 404), while `/actuator/health/` is the
  health endpoint.

## Things worth knowing

* Quarkus answers request targets that `java.net.URI` cannot parse with an empty 400 before any
  route runs. `MicroserviceApiApplication` switches that off with
  `vertx.disableURIValidation=true`, so that `RequestFirewall` decides about them; the property has
  to be set before Quarkus boots, which is why the application has a `@QuarkusMain`.
* What is still answered by the HTTP layer itself, not by this code: a request line Netty cannot
  parse (a space in the target) and a missing `Host` header - both are 400 with an empty body - and
  `OPTIONS *` and `CONNECT host:port`, whose targets are no paths, so that they reach no route at
  all.
* The stages are registered with the route orders 10 to 50, early enough that nothing else answers
  first and late enough that a route registered without an order still runs before them.
* An `OPTIONS` request that ends in an error reports the methods of the HTTP layer in `Allow`,
  unless the answer is the JSON error document - see `ErrorResponses`.
* The order of the three links of `/actuator` is not stable, not even between two runs of the
  original application, so only their content is worth comparing.
* `@TestTransaction` does not cover `@BeforeEach`, so `UserRepositoryTest` fills the database inside
  the test method; that also keeps the stored entities identical to the ones the finders return.
* The tests share one application instance, so tests that count rows have to isolate themselves
  (`UserRepositoryTest` deletes all users first and rolls back afterwards).
