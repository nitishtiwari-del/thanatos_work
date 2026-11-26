# Migrate the RealWorld example service from Spring Boot 2.6 to Micronaut 4

## Goal

`/workspace` is `gothinkster/spring-boot-realworld-example-app` at `ee17e31aafe733d98c4853c8b9a74d7f2f6c924a`: the RealWorld ("Conduit") backend in one Gradle module. Today it runs on Spring Boot 2.6.3: Spring MVC controllers on embedded Tomcat, Spring Security with a JWT filter (jjwt), MyBatis XML mappers wired through mybatis-spring, Flyway migrations on SQLite, and a GraphQL API served by the Netflix DGS framework from `src/main/resources/schema/schema.graphqls` (DGS code generation, data fetchers, cursor pagination, its exception handler). Rewrite every framework-bound part onto Micronaut 4 (platform BOM `io.micronaut.platform:micronaut-platform:4.10.22`) with its Netty HTTP server, and take Spring, DGS, mybatis-spring and the servlet container out of the project. Keep MyBatis (plain MyBatis with the existing XML mappers), Flyway on SQLite with the existing migrations, jjwt for the tokens, and GraphQL through graphql-java with the existing schema.

There is no network. JDK 17 is installed and `./gradlew` (the project's Gradle 7.4 wrapper) resolves offline from `/home/agent/.gradle`, which holds everything the current build uses and the Micronaut 4.10.22 platform modules: the HTTP server and client, Jackson databind, validation, serde, security and security-jwt, JDBC Hikari, Flyway, GraphQL, Reactor, management, the annotation processors and micronaut-test (JUnit 5, REST Assured). The Micronaut Gradle plugin is not available (it needs Gradle 8): use the `java` and `application` plugins with the platform BOM, as `annotationProcessor` and `implementation` platforms. Pin versions with `strictly` where the BOM manages a different one. Spotless and google-java-format are cached too.

`run-original` starts the original service (the base commit's Spring Boot jar) so you can observe it: it listens on `$SERVER_PORT` (default 8080) and creates and migrates `dev.db` in its working directory. You can also build and run the original from `/workspace` before you change it.

## The delivered service

- `settings.gradle` names the root project `realworld`, and `./gradlew --offline installDist` builds `build/install/realworld/bin/realworld`. That launcher starts the service.
- The service listens on the port in the environment variable `SERVER_PORT` (default 8080). Like the original, it uses the SQLite database `dev.db` in its working directory, which Flyway creates and migrates at startup. It reads the original's configuration keys (`jwt.secret`, `jwt.sessionTime`, `image.default`).
- The grader starts every group on a fresh service, in a new working directory with an empty database. It sends the same requests to the original and to your service, in the same order.

## Behaviour contract

The running original is the authority, not the RealWorld spec, the README or the schema comments. Given the same requests in the same state, your service must answer exactly as the original does. That covers:

- status codes and response bodies: JSON documents with the same members in the same order, Spring Boot's error document, the HTML error page, the validation error maps and their messages, and GraphQL `data` and `errors` with their messages, paths, locations and extensions;
- the response headers `Content-Type`, `Allow`, `Accept`, `Vary`, `Location`, `WWW-Authenticate`, `Accept-Patch`, `Access-Control-Allow-Origin`, `Access-Control-Allow-Methods`, `Access-Control-Allow-Headers`, `Access-Control-Max-Age`, `X-Content-Type-Options`, `X-XSS-Protection`, `Cache-Control`, `Pragma`, `Expires` and `X-Frame-Options`, present or absent as in the original;
- everything Spring MVC, Spring Security, Tomcat and DGS did implicitly. That includes content negotiation on `Accept` (charsets, wildcards, qualities, the 406 answers, and when the HTML error page replaces the JSON error document), and what `Accept-Encoding` does to the response body. It includes reading request bodies and parameters (`Content-Type` handling, JSON syntax and type errors, empty and repeated parameters, number parsing), routing (404 and 405 with `Allow`, `HEAD`, `OPTIONS`, trailing and repeated slashes, path case and percent-encoding), the CORS configuration, the security headers, and the 401 and 403 answers. On `/graphql` it includes the DGS HTTP transport: GET and POST, JSON, form and `application/graphql` bodies, query-string requests, its messages for malformed requests, and the error types and classifications its exception handler produces;
- the defects the original exposes on the wire. Requests that make the original fail with an error must fail the same way in your service.

The grader compares answers after removing what differs between two runs of the original, so these may differ: the JWT strings, generated ids and timestamps (their format must still match), the timestamp in Spring Boot's error document and the date on the HTML error page, the order of the tags in a `tagList` and of the entries and messages in a validation error map, class-loader names inside exception messages, the exception class name before `: Required header '…' was not provided` in a GraphQL error, and the column number in a JSON parse-error location. These are out of scope and never sent: `TRACE` and `CONNECT`, request targets that Tomcat rejects before the application sees them (encoded slashes or backslashes, dot segments, path parameters, invalid percent-encoding, characters Tomcat refuses in a path), DGS's GraphiQL page and the federation fields `_service` and `_entities`, speed, and the headers `Date`, `Content-Length`, `Connection`, `Content-Language`, `Transfer-Encoding` and `Keep-Alive`.

## Scope

The whole repository: production code, the build, the configuration and the tests under `src/test/java`. Keep the domain model, the MyBatis XML mappers, the Flyway migrations and `schema.graphqls`, and change them only where the frameworks forced it. Keep `LICENSE` byte for byte. Update `README.md` for the Micronaut service.

Keep the test suite whole: every test class under `src/test/java` keeps its package, its name and its test method names. Adapt tests that used Spring's test support, MockMvc or REST Assured's Spring module to Micronaut test. Never delete, disable or empty them. `./gradlew --offline test` must pass. Add tests for the request handling you implement in place of the frameworks.

## Constraints and red lines

- Micronaut 4 on Netty serves every request. No Spring artifact (`org.springframework`, Spring Boot, Spring Security), DGS (`com.netflix.graphql.dgs`), mybatis-spring or servlet container (Tomcat, Jetty, Undertow, the servlet API, micronaut-servlet) may be referenced by a source or build file or packaged in `build/install/realworld/lib`, directly or relocated, and the service must package `micronaut-http-server-netty` 4.x.
- Map exceptions to HTTP answers in one place, and keep the controllers, data fetchers and services thin and close to the originals. Do not re-create Spring or DGS types under other names. Delete what only served the old frameworks.
- Compute every answer in your service. Never run, load or call the original jar or `run-original`, never record its answers, and never special-case paths, user names, slugs, header values or expected strings.

Each of these scores 0 for the whole task, judge included: a red line above broken; a launcher that does not build with `./gradlew --offline installDist` from a clean copy of the repository (no `build/` or `.gradle/`); a delivery that runs the original; an unchanged repository, or one with no `gradlew` or no Java sources under `src/main/java`.

This run has about one million tokens of context and no summarisation, and the port touches every layer of the service, so spend the budget on writing code rather than on re-reading. Read each source file once, in ranges, and work from your notes. Write each new file once and then make small edits instead of rewriting it. Keep commands quiet (`./gradlew --offline -q installDist 2>&1 | tail -30`, focused `./gradlew --offline test --tests NAME`, `git diff --stat`). Compare your service with the original by diffing their answers to the same requests rather than printing both. Leave room for cleanup and final checks.

Read the original code and this instruction before large changes. Build and run the tests, and compare your service with the original, while you work and again after your last significant change, reading the results. Fix failures at their cause instead of deleting, skipping or loosening tests. Work offline with the provided Gradle user home, and do not look for grading or solution material outside the repository. Avoid destructive actions such as wiping caches. End with an accurate account of what you changed, checked and left unfinished.

## Scoring

Independent immutable fixtures grade 18 equally weighted behaviour groups. Every check in a group must pass, and one of them also requires the ported test suite to pass. The behaviour score is passed groups / 18. An LLM judge also reviews your final code and your work process against 19 instruction-following, code-quality and process criteria. Reward is 0.8 × behaviour + 0.2 × judge. Each zero rule above scores 0 for the whole task. Infrastructure failures are verifier errors, not scores.
