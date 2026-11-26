# Migrate spring-boot-jwt from Java to JavaScript

`/workspace` holds **spring-boot-jwt**, a JSON Web Token authentication service written in Java on
Spring Boot 3.5.13 (Spring Security 6, Spring Data JPA on an in-memory H2 database, springdoc-openapi
2.8.8, jjwt 0.12.6, Lombok, Maven). Migrate the **whole repository** to **JavaScript on Node.js
(version 24)** so that the running service behaves, as seen over HTTP, exactly like the original, and
so that nothing of the Java or Maven stack is left behind.

Work **offline**. An npm cache is available at `/opt/npm-cache`; install only from it. Do not reach
the network. The grader starts your service with the project's start script and drives it over HTTP on
the loopback interface.

## The service

The application exposes one group of endpoints under `/users`:

| Method | Path | Who may call it |
|--------|------|-----------------|
| `POST` | `/users/signin` | anyone |
| `POST` | `/users/signup` | anyone |
| `POST` | `/users/refresh` | anyone |
| `POST` | `/users/logout` | anyone |
| `GET`  | `/users/me` | an authenticated `ROLE_ADMIN` or `ROLE_CLIENT` |
| `GET`  | `/users/{username}` | an authenticated `ROLE_ADMIN` |
| `DELETE` | `/users/{username}` | an authenticated `ROLE_ADMIN` |

plus the OpenAPI document and Swagger UI the original serves. Two demo accounts are seeded at every
start: `admin`/`admin123456` (`ROLE_ADMIN`) and `client`/`client123456` (`ROLE_CLIENT`). Access is by
a signed JWT access token sent as `Authorization: Bearer <token>`; refresh tokens are opaque, rotating
and revocable. The original source in `/workspace` is the specification for the happy paths, the token
format and lifetimes, the refresh rotation and reuse handling, and the seeded data; reproduce them.

## What the migration must preserve

Your service must be **behaviourally identical to the original over HTTP**. For any request, the
response status code, the reason-free body, the `Content-Type` (including charset spelling), the other
response headers, and any redirect target must equal what the original Java service returns for the
same request. Where the exact value is not written below, it is defined as *what the original stack
(Spring Boot 3.5.13, Spring Security 6, Spring MVC, springdoc-openapi 2.8.8, jjwt 0.12.6, Hibernate
Validator, an in-memory H2 datasource) produces for that input* under its development profile with the
default environment. The following categories are graded; reproduce the original in each:

1. **Preserved behaviour.** Every endpoint on valid input: the access/refresh token pair and its
   fields and lifetimes, the JWT header and claim set, refresh rotation with reuse detection, logout
   idempotency, role checks, user lookup, user deletion and its response, the seeded accounts, and the
   documentation redirect.
2. **Failed requests.** For every request the original rejects, or that reaches no handler or fails
   before one, answer with the original's status, `Content-Type` and body: bad credentials, validation
   failures, duplicate accounts, missing users, forbidden roles, missing or malformed or expired
   tokens, unknown paths, unsupported methods, unsupported or unacceptable media types, unreadable or
   missing bodies, and missing or repeated parameters, both anonymously and authenticated.
3. **Path handling.** Letter case, trailing slashes, repeated and encoded slashes, dot segments,
   semicolons, backslashes, percent-encoded and non-ASCII characters are treated as the original
   treats them, on the public and the protected routes.
4. **Request binding.** JSON request bodies whose fields are of other value types, that carry extra or
   duplicated fields, that are not objects, or that name roles in other spellings or forms are read (or
   refused) as the original reads them; the sign-in parameters are accepted from the same request
   locations and combined the same way.
5. **Validation.** Blank and whitespace-only values (across the whole Unicode whitespace and control
   range), length boundaries, and the set of accepted e-mail addresses match the original's constraints.
6. **Persistence.** Users and refresh tokens live in an in-memory store that starts empty except for
   the two demo accounts on every start. User id allocation across successful and failed insertions,
   the outcomes of uniqueness conflicts, and the state left behind after a request fails match the
   original.
7. **Access-token acceptance.** A token signed with the configured secret is accepted or rejected
   exactly as the original accepts or rejects it, for variations in header parameters, signing
   algorithm, claim types, time claims, compression, segment count and encoding, and for a token whose
   subject no longer exists.
8. **Response headers.** Every response carries the same headers the original sends (security, caching,
   framing, content type and charset) and none it does not, on success, rejection, documentation,
   redirect, `OPTIONS` and CORS-preflight responses (the `Date` header aside).
9. **API documentation.** The OpenAPI document at `GET /v3/api-docs`, its YAML form at
   `/v3/api-docs.yaml`, the `/v3/api-docs/swagger-config` document, the `/swagger-ui.html` redirect and
   the served Swagger UI index match the original's (the server URL aside), and the access rules on
   each match the original's.
10. **Configuration.** The service reads the same configuration from the same environment variables the
    original reads, both the placeholder names used in the original configuration (`JWT_SECRET`,
    `JWT_EXPIRE_MS`, `JWT_REFRESH_EXPIRE_MS`) and the canonical Spring names of those properties and of
    the HTTP port, with the original's precedence, empty-value handling and integer parsing; token
    lifetimes that are not whole seconds or are negative are handled as the original handles them; and
    an unparsable numeric value stops the service from starting, with a non-zero exit.

## Completeness

- The **whole repository** is migrated: every module, the public API, the build file (`Dockerfile`),
  the CI workflow and the Dependabot configuration, and the `README`. No Java source, no Maven or
  Gradle build file or wrapper, and no JVM dependency, tool or build step may remain.
- The **project test suite is ported**: every test method of the original controller test suite exists
  under its original name, runs through the project's test command, and passes against your service.
  Where the original test asserted an answer that the running original does not actually give, the
  ported test asserts the running original's answer and keeps its name.
- The package manifest and a resolved lockfile are present, and `npm ci` (or `npm install`) succeeds
  **offline** from `/opt/npm-cache`. The project start script runs the service; the test command runs
  the ported suite.
- `LICENSE` is kept unchanged. No task scaffolding (patch files, instruction or truth notes) is left in
  the repository.

## Not graded

The H2 web console (`/h2-console`) is a Java servlet application with no offline JavaScript equivalent;
the SLF4J log line text; the MySQL connector and Tomcat connection-pool settings; Spring DevTools; and
the exact bcrypt hash strings (never exposed over HTTP). You need not reproduce these.

## Scoring

- **Behaviour**: 8 equally weighted groups. Categories 2, 3, 4, 5, 6, 8 and 9 above are one group each;
  the eighth group holds categories 1, 7 and 10, the ported test suite and repository completeness.
  The behaviour score is the fraction of groups that pass.
- **LLM judge**: 17 binary rubric criteria over your diff and your run.
- **reward = 0.8 x behaviour + 0.2 x judge.**
- An unchanged or empty repository scores 0. An infrastructure failure in the verifier is a verifier
  error (ungraded), not a score of 0.

- Behaviour: passed groups / 8; each of the 8 behaviour groups weighs the same, and a group passes only when all of its checks pass.
