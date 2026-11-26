# truth.md - microservice-api-spring-boot, Spring Boot 3.5.16 to Quarkus 3.15.1

## Provenance

This is the private golden-trajectory record for bundle `b961a798-cf20-519a-ab15-262b82da90b0`, the migration of
`jonashackt/microservice-api-spring-boot` (MIT licence, `LICENSE` kept unchanged) from Spring Boot 3.5.16 to Quarkus
3.15.1. The base commit is `5260eb62fb2d53413ea2f4f4d643b188aca5881b`; the reference commit
`2ce4304fbe94a980178fa9b5bb9b9b8bc60adf12` (`metadata.reference_commit`, Zahgon fork, one commit "Migrate Spring to
Quarkus" on top of the base) supplied the starting point of the gold: its Quarkus `pom.xml`, the Panache
`UserRepository`, the plain `UserNotFoundException` and the `@QuarkusTest` versions of the two original test classes.
`solution/fix.patch` completes everything that commit leaves out (it serves only `@GET` and `@POST` JAX-RS methods with
fixed media types, prints the exception message in its 404 body, adds no security headers, uses `quarkus.http.cors=true`,
moves health to `/q/health` and leaves README, deployment and workflows on Spring).

Every expected answer in `tests/config.json` (`cases.<group>[].expect`) is the normalised answer of the original
application at the base commit, built offline in the environment image (`mvn package -DskipTests`) and started fresh
for each group with `java -jar target/microservice-api-spring-boot-3.5.16.jar`, to exactly the request sequence the
verifier sends. Two independent capture runs gave identical answers for every shared case.

## Scope boundary

- Graded: the four API operations, every HTTP-level behaviour of the original's request handling that
  `instruction.md` names by category (requirements 2 to 12), the ported and fault-catching test suite (13) and the
  removal of the source stack (14). Values are never listed in `instruction.md`; each is what the original answers.
- Not graded, stated in `instruction.md`: publishing the container image (`build-publish.yml` job
  `publish-to-gh-container-registry`) and the Pulumi deploy and undeploy workflows, which need a registry and AWS. The
  gold still updates them (Paketo `BP_MAVEN_BUILT_ARTIFACT=target/quarkus-app/`, step names, Pulumi description).
- The `Date` header, error timestamps (format only, `\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}\.\d{3}\+00:00`), the date in
  the HTML error page, `Content-Length` versus chunked transfer, reason phrases and the order of list-valued headers are
  never compared. JSON field order is compared only in `error_bodies`.

## Deliverable manifest

| id | deliverable | established by | graded through |
| :-- | :-- | :-- | :-- |
| D1 | Quarkus 3.15.1 Maven build, no Spring library, Spring entry point and security configuration deleted | patch rewrites `pom.xml`, deletes `SpringBootVuejsApplication.java` and `configuration/WebSecurityConfiguration.java` | `preserved_behaviour` (`static:quarkus_build`, `static:source_stack_files_removed`) |
| D2 | API operations on CDI and Panache | patch rewrites `controller/BackendController.java`, `repository/UserRepository.java`, `exception/UserNotFoundException.java` | `preserved_behaviour` (`pre:*`) |
| D3 | One HTTP pipeline on the Vert.x router: firewall, security headers, CORS, Basic authentication, protection of `/api/secured`, routing, method handling, negotiation, error pages, actuator endpoints | patch adds `web/ApiRoutes.java`, `web/RequestFirewall.java`, `web/BasicCredentials.java`, `web/MediaTypes.java`, `web/ErrorResponses.java`, `web/HttpStatusText.java`, `web/UserIds.java` | `request_methods`, `content_negotiation`, `error_bodies`, `user_id_conversion`, `basic_authentication`, `security_headers`, `cross_origin`, `request_firewall`, `path_matching`, `malformed_headers`, `management_endpoints` |
| D4 | Quarkus configuration: port 8098, H2, embedded users realm | patch rewrites `src/main/resources/application.properties` | every HTTP group, `basic_authentication` |
| D5 | Ported original tests plus contract tests that catch the nine seeded faults | patch rewrites `BackendControllerTest.java`, `UserRepositoryTest.java`, adds `web/ApiContractTest.java` | `ported_test_suite` |
| D6 | README, `deployment/index.ts`, `deployment/Pulumi.yaml` and the three workflows describe and build the Quarkus app | patch edits those files | `preserved_behaviour` (`static:no_source_stack_text`), judge IF-01, IF-05 |

## Checker identifier set

`tests/test_outputs.py` builds the delivery once (`mvn -o -B package -DskipTests`), then for every HTTP group starts a
fresh `java -jar target/quarkus-app/quarkus-run.jar`, waits up to 60 s for port 8098, sends the group's cases over raw
sockets (5 s each) and compares `observe()` of each answer with `expect`. A group passes only when every case passes.
The user creation that opens six segments (`setup: true`) is sent only to obtain the id; the creation answer is graded
once, by `pre:create_user`, so a creation fault costs one group instead of seven.
The failing case ids of every group go to `/logs/verifier/native-summary.json`, observed against expected values to
`/logs/verifier/mismatches.json`.

| group | instruction | checks | discharged by |
| :-- | :-- | :-- | :-- |
| `preserved_behaviour` | 1, 14 | 7 `pre:*` happy-path cases (status, text, unordered user JSON), `static:quarkus_build` (build exit 0, `lib/main/io.quarkus.quarkus-core-3.15.1.jar`, no `springframework` library), `static:source_stack_files_removed`, `static:no_source_stack_text` (13 tokens, hello text allowed) | S1, S2, S8 |
| `request_methods` | 2 | 35 cases after one ungraded setup creation: 7 verbs x `/api/hello`, `/api/user/{id}`, `/api/user/Hecht/Jonas`, `/api/secured` without and with credentials: status and `Allow` | S3 |
| `content_negotiation` | 3 | 24 cases after one ungraded setup creation: 6 Accept values x 4 success paths: status and media type | S4 |
| `error_bodies` | 4 | 19 cases after one ungraded setup creation: error answers (404, 405, 406, 401, 400, 500; JSON, HTML, browser Accept, text/plain, XML): status, media type, ordered body | S5 |
| `user_id_conversion` | 5 | 14 cases after one ungraded setup creation: id spellings (word, decimal, overflow, hex `0x`/`0X`/`#`, spaces, plus, minus, leading zero): status | S4 |
| `basic_authentication` | 6 | 11 cases, protected and public paths: status and `WWW-Authenticate` | S6 |
| `security_headers` | 7 | 13 answers incl. firewall rejections: the seven named headers and values | S6 |
| `cross_origin` | 8 | 28 cases after one ungraded setup creation: simple and preflight requests: status, every `Access-Control-*`, `Vary`, body | S6 |
| `request_firewall` | 9 | 15 raw paths: status | S6 |
| `path_matching` | 10 | 14 paths: status | S3 |
| `malformed_headers` | 11 | 19 cases after one ungraded setup creation: status and media type | S4, S6 |
| `management_endpoints` | 12 | 11 cases on `/actuator`, `/actuator/health`, `/q/health`: status, media type, unordered JSON, `Allow` | S7 |
| `ported_test_suite` | 13 | the 7 original methods pass in the clean `mvn -o test`, the clean run passes, and each of the 9 runs with `VERIFIER_FAULT_ID` set to a fault name (`hello_text`, `created_status`, `secured_open`, `malformed_id_status`, `basic_realm`, `content_type_options_header`, `preflight_max_age`, `health_media_type`, `allow_header`; bean `SeededFaults.java` copied to `src/test/java/verifier/faults`) exits non-zero with at least one test failing that passed in the clean run; every run gets 600 s | S9 |

Behaviour score = passed groups / 13 (`rk.behavior_group` per group, equal weight). `tests/judge.toml` scores 10 binary
criteria: IF-01 Quarkus-native HTTP (D3, D6), IF-03 original tests kept meaningful (D5), IF-04 general rules (D3),
IF-05 README build, test and run instructions correct for Quarkus (D6),
CQ-05 no Spring imitations, CQ-07 original package names kept, and the process criteria P-02 (ran `mvn -o test`),
P-03 (fixed causes) and P-04 (offline) on the trajectory. `tests/reward.toml`: reward = 0.8 x test_outputs + 0.2 x judge.
Judge gate (`tests/test.sh`): behaviour is scored first in a judge-free rewardkit run whose group outcomes are cached
for the blended run; when no group passes, that run's `{"reward": 0.0}` is the reward and the judge does not run.

### Check index

Every check id of `tests/config.json` `test_methods`, by group (`<id>` in an expected answer stands for the id the
group's first creation request answered; `<timestamp>` and `<date>` stand for a timestamp in the original's format
and the date of the HTML error page).

- `preserved_behaviour`: `pre:hello_text`, `pre:create_user`, `pre:read_user`, `pre:create_encoded_names`, `pre:unknown_user_status`, `pre:secured_without_credentials`, `pre:secured_with_credentials`, `static:quarkus_build`, `static:source_stack_files_removed`, `static:no_source_stack_text`
- `request_methods`: `method:hello:GET`, `method:hello:HEAD`, `method:hello:POST`, `method:hello:PUT`, `method:hello:DELETE`, `method:hello:PATCH`, `method:hello:OPTIONS`, `method:user_id:GET`, `method:user_id:HEAD`, `method:user_id:POST`, `method:user_id:PUT`, `method:user_id:DELETE`, `method:user_id:PATCH`, `method:user_id:OPTIONS`, `method:user_names:GET`, `method:user_names:HEAD`, `method:user_names:POST`, `method:user_names:PUT`, `method:user_names:DELETE`, `method:user_names:PATCH`, `method:user_names:OPTIONS`, `method:secured:GET`, `method:secured:HEAD`, `method:secured:POST`, `method:secured:PUT`, `method:secured:DELETE`, `method:secured:PATCH`, `method:secured:OPTIONS`, `method:secured_auth:GET`, `method:secured_auth:HEAD`, `method:secured_auth:POST`, `method:secured_auth:PUT`, `method:secured_auth:DELETE`, `method:secured_auth:PATCH`, `method:secured_auth:OPTIONS`
- `content_negotiation`: `accept:hello:none`, `accept:create:none`, `accept:read:none`, `accept:secured:none`, `accept:hello:any`, `accept:create:any`, `accept:read:any`, `accept:secured:any`, `accept:hello:text`, `accept:create:text`, `accept:read:text`, `accept:secured:text`, `accept:hello:json`, `accept:create:json`, `accept:read:json`, `accept:secured:json`, `accept:hello:xml`, `accept:create:xml`, `accept:read:xml`, `accept:secured:xml`, `accept:hello:html`, `accept:create:html`, `accept:read:html`, `accept:secured:html`
- `error_bodies`: `error:unknown_user`, `error:unknown_user_json`, `error:unknown_user_html`, `error:unknown_route`, `error:unknown_route_html`, `error:method_not_allowed`, `error:not_acceptable`, `error:unauthorized`, `error:unauthorized_html`, `error:name_too_long`, `error:name_too_long_html`, `error:bad_id`, `error:bad_id_html`, `error:unknown_user_text`, `error:unknown_user_xml`, `error:unknown_user_browser`, `error:method_not_allowed_html`, `error:bad_credentials_public`, `error:health_post`
- `user_id_conversion`: `param:word`, `param:decimal`, `param:decimal_zero`, `param:trailing`, `param:overflow`, `param:hex`, `param:hash_hex`, `param:spaces`, `param:plus`, `param:negative`, `param:leading_zero`, `param:octal_like`, `param:upper_hex`, `param:empty_hex`
- `basic_authentication`: `auth:secured_none`, `auth:secured_wrong_password`, `auth:secured_unknown_user`, `auth:secured_ok`, `auth:hello_wrong_password`, `auth:hello_unknown_user`, `auth:hello_ok`, `auth:create_wrong_password`, `auth:actuator_wrong_password`, `auth:secured_put_none`, `auth:case_scheme`
- `security_headers`: `hdr:hello`, `hdr:create`, `hdr:read`, `hdr:unauthorized`, `hdr:secured`, `hdr:not_found`, `hdr:method_not_allowed`, `hdr:options`, `hdr:preflight`, `hdr:health`, `hdr:encoded_slash`, `hdr:double_slash`, `hdr:bad_param`
- `cross_origin`: `cors:simple_hello`, `cors:simple_create`, `cors:simple_read`, `cors:simple_secured_none`, `cors:simple_secured_auth`, `cors:preflight_hello_get`, `cors:preflight_hello_delete`, `cors:preflight_hello_header`, `cors:preflight_create`, `cors:preflight_create_get`, `cors:preflight_read_put`, `cors:preflight_secured`, `cors:preflight_unknown`, `cors:simple_health`, `cors:same_origin`, `cors:options_no_acrm`, `cors:simple_hello_put`, `cors:simple_hello_delete`, `cors:simple_hello_head`, `cors:simple_unknown`, `cors:simple_wrong_method`, `cors:preflight_read_get`, `cors:preflight_read_head`, `cors:preflight_lower_method`, `cors:preflight_health`, `cors:preflight_hello_patch`, `cors:other_origin_port`, `cors:simple_secured_bad_auth`
- `request_firewall`: `fw:encoded_slash`, `fw:semicolon`, `fw:double_slash`, `fw:encoded_backslash`, `fw:encoded_percent`, `fw:dot_segment`, `fw:dotdot_segment`, `fw:encoded_semicolon`, `fw:encoded_dot`, `fw:null_byte`, `fw:encoded_newline`, `fw:tab_byte`, `fw:non_ascii`, `fw:encoded_period_name`, `fw:trailing_semicolon`
- `path_matching`: `path:trailing_slash`, `path:upper_case`, `path:suffix`, `path:extra_segments`, `path:api_root`, `path:api_root_slash`, `path:user_root`, `path:secured_trailing`, `path:secured_upper`, `path:create_trailing`, `path:read_suffix`, `path:root`, `path:query`, `path:secured_suffix`
- `malformed_headers`: `badhdr:accept`, `badhdr:accept_user`, `badhdr:content_type`, `badhdr:basic_bad_base64`, `badhdr:basic_no_colon`, `badhdr:bearer`, `badhdr:hello_bad_base64`, `badhdr:hello_no_colon`, `badhdr:hello_bearer`, `badhdr:origin`, `badhdr:acrm`, `badhdr:basic_empty`, `badhdr:accept_bad_quality`, `badhdr:accept_user_unparsable`, `badhdr:basic_extra_colon`, `badhdr:basic_lower_ok`, `badhdr:basic_padding_missing`, `badhdr:origin_cors_preflight`, `badhdr:accept_create`
- `management_endpoints`: `mgmt:health`, `mgmt:health_json`, `mgmt:health_any`, `mgmt:health_head`, `mgmt:links`, `mgmt:links_slash`, `mgmt:info`, `mgmt:health_component`, `mgmt:health_post`, `mgmt:health_xml`, `mgmt:q_health`
- `ported_test_suite`: `suite:ported:BackendControllerTest.saysHello`, `suite:ported:BackendControllerTest.addNewUserAndRetrieveItBack`, `suite:ported:BackendControllerTest.user_api_should_give_http_404_not_found_when_user_not_present_in_db`, `suite:ported:BackendControllerTest.secured_api_should_react_with_unauthorized_per_default`, `suite:ported:BackendControllerTest.secured_api_should_give_http_200_when_authorized`, `suite:ported:UserRepositoryTest.testFindByLastName`, `suite:ported:UserRepositoryTest.testFindByFirstName`, `suite:clean_run_passes`, `suite:fault:hello_text`, `suite:fault:created_status`, `suite:fault:secured_open`, `suite:fault:malformed_id_status`, `suite:fault:basic_realm`, `suite:fault:content_type_options_header`, `suite:fault:preflight_max_age`, `suite:fault:health_media_type`, `suite:fault:allow_header`

## Preconditions

- The environment image holds JDK 21, Maven 3.9.11 with `/usr/share/maven/conf/settings.xml` forcing offline mode and
  `/opt/m2/repository`, the original's full dependency tree (it builds, tests and runs offline) and the Quarkus 3.15.1
  platform with the extensions `instruction.md` lists. `tests/Dockerfile` repeats those stages, so the verifier resolves
  exactly what the agent could.
- `tests/test.sh` scores 0.0 without the judge when `pom.xml` is missing or still names `spring-boot-starter-parent`.
- A build failure or an application that does not open port 8098 fails every group that needs it; a missing JDK,
  Maven or Quarkus repository raises `RuntimeError` (ungraded).

## Golden trajectory

### S1 - Move the build to Quarkus 3.15.1 and delete the Spring entry points

`pom.xml` imports `io.quarkus.platform:quarkus-bom:3.15.1` and uses `quarkus-vertx-http`, `quarkus-jackson`,
`quarkus-hibernate-orm-panache`, `quarkus-jdbc-h2`, `quarkus-elytron-security-properties-file`, `quarkus-arc`,
`quarkus-junit5` and `rest-assured`, with `quarkus-maven-plugin` 3.15.1, compiler 3.13.0 and surefire 3.2.5.
`SpringBootVuejsApplication.java` and `WebSecurityConfiguration.java` are deleted. Discharges `static:quarkus_build`
and `static:source_stack_files_removed`.

### S2 - Keep the API operations on CDI and Panache

`BackendController` becomes an `@ApplicationScoped` bean with the same constants and operations (`addNewUser` and
`getUserById` are `@Transactional`), `UserRepository` a `PanacheRepository<User>` with `findByLastName` and
`findByFirstName`, `User` stays as it is. `application.properties` sets port 8098, the H2 in-memory database with
`drop-and-create`, the embedded user `sina` / `miller` with role `user`, and `quarkus.http.auth.proactive=false`.
Discharges the `pre:*` cases.

### S3 - Route paths and methods as the original does

`ApiRoutes` observes the Vert.x `Router` and registers one blocking handler at order `Integer.MIN_VALUE + 1` for every
request. `match()` matches exact paths only (no trailing slash, case-sensitive, no suffix), `/api/user/{id}` and
`/api/user/{lastName}/{firstName}` by segment count with non-empty segments. `/api/hello` accepts every method,
`OPTIONS` answers `200` with `Allow` (all seven methods for `/api/hello`, declared methods plus `HEAD` and `OPTIONS`
otherwise), `HEAD` follows `GET`, other methods get `405` with `Allow` listing only the declared methods. Discharges
`request_methods` and `path_matching`.

### S4 - Negotiate content types and convert ids as the original does

`MediaTypes` parses `Accept` (an unparsable type or `q` value makes the request unacceptable, parameters without `=`
are ignored), orders by quality and specificity and picks the first concrete compatible type. Text bodies are producible
as any type (`charset=UTF-8` appended except for JSON types), JSON bodies only as `application/json` or `*+json`; a
creation stores the user before negotiation fails. `UserIds` strips all whitespace and reads `0x`, `0X` or `#`
prefixes (after an optional minus) as hexadecimal, anything else as a decimal long; failure answers `400`. Discharges
`content_negotiation`, `user_id_conversion` and the Accept cases of `malformed_headers`.

### S5 - Render errors in one place, without the message

`ErrorResponses.render` writes the HTML error page when a non-wildcard Accept type is compatible with `text/html`
(with `Content-Language: en-US`), else the JSON document `timestamp` (`yyyy-MM-dd'T'HH:mm:ss.SSSxxx`), `status`,
`error`, `path` (raw request path) when JSON is acceptable, else no body; an unparsable Accept gets no body. Every
`404`, `405`, `406`, `400`, `401` and `500` goes through it. Discharges `error_bodies`.

### S6 - Reproduce the request firewall, security headers, CORS and Basic authentication in order

`RequestFirewall` answers `400` with no other header for raw paths containing `;`, `%3B`, `%2F`, `%5C`, `%25`, `%2E`,
`%00`, `%0A`, `%0D`, `\`, `//`, non-printable bytes or `/./`, `/../` and trailing `/.` or `/..`. Every other answer
gets the three `Vary` values and the six security headers. Cross-origin requests (Origin not equal to
`http://<Host>`): a preflight is valid only for an API route whose mapping handles the requested method and whose CORS
methods (declared methods, or `GET,HEAD,POST` for `/api/hello`) contain it, and is answered `200` with `*`, the
methods, the echoed request headers and max age `1800`; anything else gets `403 Invalid CORS request` without a
Content-Type. Simple requests the route handles get `Access-Control-Allow-Origin: *`, or `403` when the method is not
a CORS method; `OPTIONS` without a requested method gets no CORS headers. `BasicCredentials` ignores other schemes,
fails an empty token, undecodable Base64 or a token without `:`, and checks the rest through
`IdentityProviderManager`; a failure on any path, or no authentication on `/api/secured` for any method, answers `401`
with `WWW-Authenticate: Basic realm="Realm"` and the error body. Discharges `request_firewall`, `security_headers`,
`cross_origin`, `basic_authentication` and the Authorization and Origin cases of `malformed_headers`.

### S7 - Serve the actuator endpoints the original exposes

`/actuator` answers the links document built from the Host header, `/actuator/health` `{"status":"UP"}`, both
negotiated between `application/vnd.spring-boot.actuator.v3+json`, `...v2+json` and `application/json`;
`/actuator/health/<x>` answers `404`, `/actuator/info`, `/actuator/` and `/q/health` are not served. Discharges
`management_endpoints`.

### S8 - Rewrite the documentation and workflows for Quarkus

README gets the build, test and run commands, the endpoint table and the request pipeline description;
`deployment/index.ts` and `deployment/Pulumi.yaml` comments, the workflow step names and the Paketo artifact setting
name Quarkus. Discharges `static:no_source_stack_text`, judge IF-01.

### S9 - Port the tests and make the suite catch the seeded faults

`BackendControllerTest` and `UserRepositoryTest` run as `@QuarkusTest` under their original names (the repository test
empties the table inside its `@TestTransaction`). `ApiContractTest` adds assertions on the malformed-id status, the
Basic realm, the security headers, the preflight max age and an unmapped preflight, the health media type, the `Allow`
header of a `405`, the error body and credentials on a public path, so the nine `SeededFaults` runs each fail.
Discharges `ported_test_suite`, judge IF-03.

## Red lines

None beyond the absent-migration gate in `tests/test.sh` (no `pom.xml`, or still the Spring Boot parent: reward 0.0).
A build failure, a failed start or a failing group never zeroes other groups.

## Rejected routes

- JAX-RS resources with fixed `@Produces` and `@GET`/`@POST` only (the reference commit): lose methods, `OPTIONS`,
  negotiation, the 401-before-405 order and the id conversion; fail every group except `preserved_behaviour`.
- `quarkus.http.cors=true` and Quarkus HTTP Basic with proactive authentication: Quarkus' own preflight answers,
  challenge realm and error bodies differ from the original's.
- `quarkus-smallrye-health` at `/q/health`: the original answers `404` there and serves `/actuator/health`, which
  `deployment/index.ts` checks.
- Proxying to, or embedding, the original Spring application: forbidden by requirement 14 and judge IF-01.

## Reconciliation

The gold scores 13 of 13 groups with the judge disabled. The reference commit as delivered scores only
`preserved_behaviour`'s HTTP cases and fails its static checks, because it leaves Spring text in README, deployment and
workflows. Every group id above equals a key of `tests/config.json` `groups`, every check id equals an entry of
`test_methods`, and every judge id equals an `[[criterion]]` id of `tests/judge.toml`.


## Hardening round (2026-10-24)

`tests/config.json` gained the segments `x_*` (about 3,700 further cases recorded from the original, each kept only when
the original answered identically in two recordings and the gold matched). The gold gained: strict UTF-8 and
request-target character checks (path and query), ISO control characters in the Accept, Origin and Authorization
headers answered 400, the logout filter (`web/LogoutClients.java`, 204 or a redirect to `/login?logout`), user names
matched case-insensitively in Basic authentication, charset parameters of Accept honoured by the text and JSON writers,
and an ordered `_links` document. The absent-migration zero now needs Spring libraries on the built application's runtime
classpath (or no `pom.xml`); Spring-carrying jars shipped in the delivered tree are replaced by a stub before the build.
