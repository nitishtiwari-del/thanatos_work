# truth.md - spring-boot-jwt, Java/Spring Boot to JavaScript/Node.js

## Provenance

- Upstream: `murraco/spring-boot-jwt`, base commit `a9d9b9bb6f7f2c27b0f060b9b5caf05e88b6d416` (Java 17,
  Spring Boot 3.5.13, Spring Security 6.5.9, Spring Data JPA on in-memory H2, springdoc-openapi 2.8.8,
  jjwt 0.12.6, Lombok, ModelMapper, Maven). MIT licence (not copyleft).
- Reference migration: `metadata.reference_commit` `08e65c9df17029b51966d05efd5d74bb34c5149d`
  (Express 4 + jsonwebtoken + bcryptjs + swagger-ui-express on Node). The shipped `fix.patch` is the
  diff from base to a completed form of that migration: the reference migration reproduces the happy
  paths but diverges from the original on the framework-mediated error, routing, binding, validation,
  persistence, token-acceptance, header, documentation and configuration behaviour; the gold completes
  those so every graded group passes.
- Every expected value in `tests/config.json` `reference` was recorded by running the original Java
  service from the base commit over HTTP (java -jar, dev profile, default environment unless the case
  sets one) and normalising the response; the same corpus run against the gold reproduces it exactly.

## Scope boundary

In scope: the whole repository (one Spring Boot application, its seven `/users` endpoints, security
filter chain, JWT and refresh-token handling, DTO binding and validation, persistence, OpenAPI/Swagger
surface, configuration binding, the controller test suite, the Dockerfile, CI workflow, Dependabot
config and README). Out of scope (stated "Not graded" in instruction.md): the H2 web console
(`/h2-console`, a Java servlet app, impossible offline in JS), SLF4J log text, MySQL/Tomcat pool
settings, Spring DevTools, and bcrypt hash strings (never observable over HTTP).

## Deliverable manifest

| id | deliverable | established by | graded through |
|----|-------------|----------------|----------------|
| D1 | Node service preserving the happy-path HTTP contract | fix.patch `src/*.js` | group `preserved_behaviour`, judge IF-02 |
| D2 | Original's failure responses on the wire | fix.patch error/routing layer | group `error_responses` |
| D3 | Original's path/firewall treatment | fix.patch `src/http/firewall.js`, router | group `path_handling` |
| D4 | Original's request binding | fix.patch `src/dto/index.js`, binder | group `request_binding` |
| D5 | Original's validation (blank, size, email) | fix.patch `src/dto/index.js` | group `validation_rules` |
| D6 | Original's persistence and id allocation | fix.patch `src/db.js`, repositories | group `persistence_state` |
| D7 | Original's access-token acceptance | fix.patch `src/security/jwtTokenProvider.js` | group `preserved_behaviour` (token_acceptance part) |
| D8 | Original's response header set | fix.patch `src/http/sendError.js` | group `response_headers` |
| D9 | Original's OpenAPI/Swagger surface | fix.patch `src/configuration/openApiConfig.js` | group `api_docs` |
| D10 | Original's configuration binding | fix.patch `src/config.js` | group `preserved_behaviour` (configuration part) |
| D11 | Ported controller test suite | fix.patch `test/userController.test.js` | group `preserved_behaviour` (ported_tests part), judge IF-03 |
| D12 | Source stack removed, tooling and docs migrated | fix.patch (deletes, Dockerfile, CI, README) | group `preserved_behaviour` (repository part), judge IF-01, CQ-06 |
| D13 | Credential and secret hygiene, single role declaration | fix.patch services/security | judge CQ-01, CQ-02, CQ-03 |

## Checker identifier set

The score is `0.8 x (passed groups / 8) + 0.2 x (judge criteria answered yes / 17)` (`tests/reward.toml`).
`tests/test_outputs.py` installs the delivery offline, starts it per group, replays the HTTP cases of
`tests/config.json` and compares each normalised response with `reference`; a group passes only when
every case matches. preserved_behaviour also holds the token-acceptance and configuration cases,
the ported suite and the repository checks (its `includes`); it passes only when all of them pass.

| group | checks | gold step |
|-------|--------|-----------|
| preserved_behaviour | 18 happy-path, role, rotation, logout, seeding, docs cases; 55 minted-token cases on `GET /users/me` (token_acceptance part); 26 environment/startup cases (configuration part); the 14 original test methods run green via `npm test` (ported_tests part); 11 repository checks: no Java/Maven, Node tooling, README, licence, lockfile, no artifacts (repository part) | S1, S2, S7, S8, S10, S11, S12 |
| error_responses | 39 rejection, unhandled, OPTIONS, HEAD cases | S3 |
| path_handling | 35 case, slash, encoding, dot-segment, semicolon cases | S3, S4 |
| request_binding | 49 body-type, field, role-spelling, sign-in-parameter cases | S4, S5 |
| validation_rules | 51 blank, whitespace, length, email cases | S5 |
| persistence_state | 2 multi-step id/uniqueness/failure-state sequences | S6 |
| response_headers | 16 header-set cases (success, error, docs, redirect, OPTIONS, CORS) | S3, S8 |
| api_docs | 11 document, YAML, swagger-config, redirect, index cases | S9 |

Judge criteria (`tests/judge.toml`): IF-01 source stack removed (S12); IF-02 built on the Node stack
(S1); IF-03 ported suite meaningful (S11); IF-04 general behaviour; CQ-01 bcrypt-12 and SHA-256-hex at
rest (S1); CQ-02 no secret/password/raw-token logging; CQ-03 one role declaration per route (S1);
CQ-04 no swallowed errors; CQ-05 no stubs/debug leftovers; CQ-06 no source-stack references (S12);
P-01..P-07 process over the trajectory.

## Preconditions

- Agent image: `murraco/spring-boot-jwt` at base in `/workspace`, no `.git`, Node 24, python3, git,
  curl, bash, procps, tmux, offline npm cache `/opt/npm-cache` holding express, jsonwebtoken, bcryptjs,
  swagger-ui-express and supertest; final user root.
- Verifier image repeats the source and cache stages, adds uv/uvx with harbor-rewardkit 0.2.3 pre-cached
  offline, `/opt/original` holding the base tree for the judge diff, and `/tests`.

## Golden trajectory

### S1 - Stand up the Node service and its object graph
Create `package.json` (express, jsonwebtoken, bcryptjs, swagger-ui-express; supertest for tests) and a
lockfile resolvable offline. Build the DI graph (`src/app.js`), the JWT provider deriving the HMAC key
as SHA-256 of the secret and emitting the bare `{"alg":"HS256"}` header with `sub`/`auth`/`iat`/`exp`,
bcrypt at cost 12, and the single role declaration per route. Discharges preserved_behaviour, IF-02,
CQ-01, CQ-03.

### S2 - Reproduce the endpoints and refresh semantics
Implement signin/signup/refresh/logout/me/search/delete, the opaque rotating refresh token stored only
as its SHA-256 hex digest with reuse detection revoking the family, logout idempotency, and the two
seeded accounts. Discharges preserved_behaviour.

### S3 - Reproduce the failure surface and headers
Route every failure (bad input, missing user, forbidden role, bad or expired token, unknown path,
unsupported method or media type, unreadable body, missing or repeated parameter) through the single
rejection the original's security-guarded error dispatch produces, and emit the original's default
response header set on every response. Discharges error_responses, response_headers, path_handling.

### S4 - Reproduce routing and parameter binding
Apply the original's strict, case-sensitive path matching and its request firewall, and read the
sign-in parameters from the same locations (query and form, including multipart), joining repeated
values as the original does. Discharges path_handling, request_binding.

### S5 - Reproduce body binding and validation
Coerce JSON scalars to strings, read enum roles by name or declaration index, ignore unknown fields,
reject unreadable bodies, and validate blankness with the original's whitespace rule, lengths by
UTF-16 unit, and e-mail by the original validator's grammar. Discharges request_binding, validation_rules.

### S6 - Reproduce persistence and id allocation
Keep an in-memory store seeded with the two accounts, allocate ids so a failed insert still consumes
one and ids are never reused after a delete, and leave the same state behind when token creation fails
after a user was persisted. Discharges persistence_state.

### S7 - Reproduce access-token acceptance
Verify tokens as the original's JWT library does: HS256 only, reject a `crit` or compressed token,
require a string subject and parseable time claims, enforce `exp`/`nbf`, and resolve the subject to a
current user. Discharges preserved_behaviour (token_acceptance part).

### S8 - Reproduce the documentation redirect and headers
Serve the `/swagger-ui.html` redirect and the security header set on it. Discharges
preserved_behaviour, response_headers.

### S9 - Reproduce the OpenAPI surface
Serve the OpenAPI 3.1 document, its YAML form, the swagger-config document and the Swagger UI index
offline, with the original's access rules. The document carries the original's OpenApiConfig metadata
(`info.license.name` "MIT License") and the `username` path and query parameters of the controller.
Discharges api_docs.

### S10 - Reproduce configuration binding
Read the secret, token lifetimes and port from the original's environment variables with its
precedence, empty-value handling and integer parsing, truncate lifetimes toward zero, and exit
non-zero on an unparsable value. Discharges preserved_behaviour (configuration part).

### S11 - Port the controller test suite
Carry every original test method across under its name; where the running original answers differently
from the original test's assertion, assert the running original's answer. `npm test` runs them green.
Discharges preserved_behaviour (ported_tests part), IF-03.

### S12 - Remove the source stack and migrate the tooling
Delete all Java, Maven and JVM files; rewrite the Dockerfile, CI workflow, Dependabot config and README
for the Node service; keep `LICENSE`; ship no task scaffolding. Discharges preserved_behaviour (repository part), IF-01, CQ-06.

## Red lines

- An empty or unmigrated delivery (no `package.json`, no `src/*.js`) scores 0 through the absent-migration
  gate in `tests/test.sh`.
- A delivery that still pins or ships the Java/Maven stack fails preserved_behaviour (repository part).

## Rejected routes

- Porting the controllers literally (status/body written at the throw site) reproduces the happy paths
  but fails error_responses, response_headers and path_handling, because the original renders failures
  through its security-guarded error dispatch, not at the throw site.
- Using a general-purpose JWT verifier with default options fails preserved_behaviour (token_acceptance part; crit, zip, algorithm,
  claim-type and time-claim handling differ from the original library).
- A hand-written OpenAPI document fails api_docs unless it matches the generated 3.1 document.
- Reading configuration with JavaScript number parsing and `||` defaults fails preserved_behaviour (configuration part).

## Reconciliation

`fix.patch` produces the gold tree; `tests/config.json` `reference` is the recorded original behaviour;
`test_outputs.py` grades the delivery against it; `instruction.md` states each graded category; this
file maps each group and judge criterion to the gold step. Changing any of `fix.patch`,
`tests/config.json`, `tests/test_outputs.py` or `tests/judge.toml` requires updating the others and
re-proving gold 1.0 and nop 0.0.
