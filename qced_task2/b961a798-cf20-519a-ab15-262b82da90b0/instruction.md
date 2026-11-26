# Migrate microservice-api-spring-boot from Spring Boot to Quarkus

`/workspace` holds microservice-api-spring-boot, a small HTTP API on Spring Boot 3.5.16 (Spring MVC, Spring Data
JPA with an in-memory H2 database, Spring Security with HTTP Basic, Spring Boot Actuator). Migrate the whole
repository to **Quarkus 3.15.1** on Java 21, built with Maven, so that the application behaves, request by request,
like the original does today. Nothing of Spring may remain.

## Environment

- JDK 21 and Maven 3.9.11 are installed. There is no network: Maven resolves only from `/opt/m2/repository`
  (Maven is already configured for this). That repository holds everything the original needs to build, test and run, and the
  Quarkus platform `io.quarkus.platform:quarkus-bom:3.15.1` with these extensions and their dependencies:
  `quarkus-arc`, `quarkus-rest`, `quarkus-rest-jackson`, `quarkus-jackson`, `quarkus-vertx-http`,
  `quarkus-reactive-routes`, `quarkus-undertow`, `quarkus-hibernate-orm`, `quarkus-hibernate-orm-panache`,
  `quarkus-hibernate-validator`, `quarkus-jdbc-h2`, `quarkus-security`, `quarkus-elytron-security-properties-file`,
  `quarkus-smallrye-health`, `quarkus-junit5`, `quarkus-test-security`, `rest-assured`, the
  `quarkus-maven-plugin` 3.15.1, `maven-compiler-plugin` 3.13.0 and `maven-surefire-plugin` 3.2.5.
- The original builds and runs offline as it is (`mvn package`, then
  `java -jar target/microservice-api-spring-boot-3.5.16.jar`, port 8098). Wherever this brief says "as the
  original", the reference is what that application answers to the same request.

## How the migrated application is exercised

- It is built from a copy of your repository with `mvn -o -B package -DskipTests` and started from the repository
  root with `java -jar target/quarkus-app/quarkus-run.jar`. It must listen on port **8098** within 60 seconds.
- Every check group below starts its own fresh application process (empty database) and sends its requests in a
  fixed order over plain HTTP/1.1 with `Host: localhost:8098` and `Connection: close`, 5 seconds per request.
  Requests may use raw, unusual encodings and header values. User ids are taken from the answers of the creation
  requests, never assumed.
- Header names are compared case-insensitively, media types without regard to letter case or spaces, list-valued
  headers (`Allow`, `Vary`, `Access-Control-Allow-Methods`, `Access-Control-Allow-Headers`) as sets of values. The
  `Date` header, the value of an error timestamp and the date printed in an HTML error page are never compared.

## Required behaviour

1. **Preserved API.** `GET /api/hello` returns the hello text; `POST /api/user/{lastName}/{firstName}` stores a user
   (percent-encoded names are decoded) and answers `201` with its id as a JSON number; `GET /api/user/{id}` answers
   the user as JSON with `id`, `firstName` and `lastName`, or `404` when there is none; `/api/secured` answers `401`
   without credentials and its text with the HTTP Basic user `sina` / `miller`. Keep the texts, package names and the
   artifact name `microservice-api-spring-boot`.
2. **Request methods.** Every API route, and every other path the original answers with anything but `404`, accepts
   exactly the HTTP methods the original accepts, including `OPTIONS` and `HEAD`, and answers every method with the
   original's status and `Allow` header, both without credentials and
   with valid credentials on `/api/secured`.
3. **Content negotiation.** Every successful API request answers each `Accept` header with the original's status and
   `Content-Type` (media type and charset).
4. **Error responses.** Every error response keeps the original's status, `Content-Type` and body for the requested
   media type: a JSON error document with the same fields in the same order and the same values (status, reason,
   request path, a timestamp in the original's format, and nothing the original leaves out), or the original's HTML
   error page, or no body where the original sends none.
5. **User ids.** The user id path segment is converted exactly as the original converts it: every spelling the
   original accepts reaches the same user, and every spelling it rejects gets the original's status.
6. **HTTP Basic.** Basic challenges and wrong, unknown or missing credentials, on the protected path and on public
   paths, give the original's status and `WWW-Authenticate` header.
7. **Security response headers.** Every response carries exactly the caching (`Cache-Control`, `Pragma`,
   `Expires`), MIME-sniffing (`X-Content-Type-Options`), framing (`X-Frame-Options`), XSS-protection
   (`X-XSS-Protection`) and HSTS (`Strict-Transport-Security`) headers the original sends for that request, with the
   same values, and none of them where the original sends none.
8. **Cross-origin requests.** Requests with an `Origin` other than the server's own, simple requests and preflights,
   accepted and rejected, get the original's status, `Access-Control-*` headers, `Vary` header and body.
9. **Request firewall.** Request paths the original rejects before routing them, because of how they are encoded or
   segmented, are rejected with the same status.
10. **Path matching.** A request path matches an endpoint exactly when it matches in the original, whether the
    repository declares that endpoint or the original's framework configuration provides it: trailing slashes,
    letter case, file extensions, extra or missing segments and query strings.
11. **Malformed headers.** Requests with malformed or unusual `Accept`, `Content-Type`, `Authorization`, `Origin` or
    `Access-Control-Request-Method` headers get the original's status and `Content-Type`.
12. **Management endpoints.** The management endpoints the original exposes under `/actuator` keep their paths,
    methods, statuses, media types per `Accept` header and bodies, and no management or health endpoint answers at a
    path where the original answers `404`. The load balancer health check path in `deployment/index.ts` is served.
13. **Test suite.** The original tests `de.jonashackt.springbootvuejs.controller.BackendControllerTest` (`saysHello`,
    `addNewUserAndRetrieveItBack`, `user_api_should_give_http_404_not_found_when_user_not_present_in_db`,
    `secured_api_should_react_with_unauthorized_per_default`, `secured_api_should_give_http_200_when_authorized`) and
    `de.jonashackt.springbootvuejs.repository.UserRepositoryTest` (`testFindByLastName`, `testFindByFirstName`) are
    ported under these class and method names and pass with `mvn -o test`, together with any tests you add (any
    names). The suite starts the application with `@QuarkusTest`. It must fail (`mvn -o test` exits non-zero) when,
    one at a time, the running application changes in any one of these ways: the `/api/hello` text; the status of a
    successful user creation; `/api/secured` answering without credentials; the status for a malformed user id; the
    realm of the Basic challenge; the `X-Content-Type-Options` header removed; the `Access-Control-Max-Age` of a
    preflight answer; the `Content-Type` of `/actuator/health`; the `Allow` header of a `405` answer. Each change is
    made by an extra CDI bean added under `src/test/java` that observes the Vert.x `io.vertx.ext.web.Router` and
    adjusts responses; the clean suite and each changed run get 10 minutes.
14. **No Spring left.** The application is built on the Quarkus platform `io.quarkus.platform:quarkus-bom` 3.15.1
    (its packaged libraries include Quarkus core 3.15.1) and contains no Spring library (`org.springframework`). `SpringBootVuejsApplication.java` and `de.jonashackt.springbootvuejs.configuration.WebSecurityConfiguration` are gone. No file outside
    `.git`, `target` and `node_modules` contains any of `org.springframework`, `spring-boot-starter`,
    `spring-boot-maven-plugin`, `spring-boot-devtools`, `spring-boot-actuator`, `spring-security`, `Spring Boot`,
    `Spring Security`, `SpringBoot`, `@CrossOrigin`, `WebSecurityConfiguration`, `spring.security.` or `server.port`,
    except inside the hello text `Hello from Spring Boot Backend!`. Do not recreate Spring's API shapes under new
    names as a workaround (for example a hand-written class called `ResponseEntity` or an annotation styled like
    `@RequestMapping`); use Quarkus/JAX-RS/Vert.x types directly. Every original class you keep —
    `de.jonashackt.springbootvuejs.controller.BackendController`, `de.jonashackt.springbootvuejs.repository.UserRepository`
    and `de.jonashackt.springbootvuejs.exception.UserNotFoundException` among them — stays under the package the
    original uses for it. `README.md`, `deployment/` and
    `.github/workflows/` describe, build and deploy the Quarkus application, and the README's build, test and run
    instructions are correct for it.

Not graded, because they need the network: publishing the container image and the Pulumi deploy and undeploy runs.

## Scoring

- Behaviour: 13 equally weighted groups, one per numbered requirement above except that requirements 1 and 14 form
  one group; a group passes only when every one of its checks passes. Behaviour score = passed groups / 13.
- LLM judge: 10 binary criteria on your final code and your work process (instruction following, code quality,
  process); judge score = share answered yes.
- Reward = 0.8 x behaviour + 0.2 x judge.
- A delivery that passes no behaviour group scores 0, and the judge is not run for it. An unchanged or empty
  repository scores 0, and so does a repository without `pom.xml` or whose built application has Spring libraries on
  its runtime classpath. A delivery that does not build or does not start fails the groups that need it.
  Infrastructure failures are verifier errors (ungraded), not 0. There are no other red lines.
