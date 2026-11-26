# truth.md - traccar, web layer from Jersey on Jetty to Helidon SE

## Provenance

This is the private golden-trajectory projection for bundle `37faf6d7-89a2-52cb-bf1f-7a6be1a23cb9`, the rewrite of the whole `traccar/traccar` web layer from Jersey 4.0.2 (Jakarta REST) on an embedded Jetty 12 ee10 servlet container, with HK2 bridged into Guice by guice-servlet, onto the Helidon SE 4.5.5 WebServer, from base commit `bfd4552ddbdefe031ace312c8345e00dfb1e64c7` to reference commit `534c9a39247f5d215f50d627517e2a72592dca6d`, under evaluation version `traccar-jersey-to-helidon-se-rewardkit-2026-10-22`. The repository is Apache-2.0. The record is derived from the bundle bytes: `instruction.md`, `task.toml`, `tests/config.json`, `tests/test_outputs.py`, `tests/judge.toml`, `tests/reward.toml`, `tests/test.sh`, `tests/Dockerfile` and `solution/fix.patch` (Harbor 0.24.0 / harbor-rewardkit 0.2.3 layout). It records the reference route through the task and the checker identifier each step discharges. The reference commit `534c9a39247f5d215f50d627517e2a72592dca6d` is `base_commit` plus `solution/fix.patch` as one commit whose only parent is `base_commit` (author and committer Priyanshu Shroti <priyanshu.shroti@ethara.ai>, dated 2026-10-23T12:00:00+05:30, message "Migrated from Jersey 4.0.2 to Helidon SE 4.5.5"), published on the Zahgon fork as the head of `master` of `https://github.com/Zahgon/traccar`, where it supersedes the earlier migration commit, which had not been published.

`solution/fix.patch` is a `git diff --binary` against the base tree, applied by `solution/solve.sh`. The reference commit holds the REST API, outbound client and session part of the rewrite; the patch is that rewrite completed with every other web surface of the base (WebSocket push, static web app and override files, media files, OpenID Connect provider and `/.well-known`, H2 console, MCP endpoint, client proxy, request log, persisted sessions). It touches 150 paths: 41 added, 19 deleted, 1 renamed with edits (`web/WellKnownServlet.java` to `web/WellKnownService.java`) and 89 modified, about 6,270 lines added and 2,640 removed. Every added Java source carries the repository's Apache licence header (`Copyright 2026 Anton Tananaev`), and `api/AsyncSocket.java` keeps its original header unchanged.

This file is private. No byte of it reaches the agent, and no value stated here may be restated in `instruction.md`.

The verifier stands in for the tests by differential replay rather than by a frozen suite. `tests/test_outputs.py` copies the delivery into a scratch tree. It records the base-commit Jersey service's answers to generated scripts, then deletes that base reference. Next it builds the delivery once offline and scans it. Finally it replays the same scripts against fresh delivered services and compares the answers step by step. The delivered repository suite runs as one graded group, checked against the original suite's class and method names in `/opt/original` and against three seeded decoder faults.

## Scope boundary

`config['source_provenance'].adaptations` in `tests/config.json` records three deliberate choices, and `instruction.md` names the exclusions below. No step contradicts them.

- The differential oracle is the base-commit Jersey service packaged in the verifier image under `/opt/grader/base`. Every behaviour group replays its own script, generated from the fixed seed `20261006` at grading time, against a fresh base service and a fresh delivered service. No expected value is written by hand. Every base answer is recorded before any delivered code runs, the delivered Gradle build included. `retire_base` then copies the H2 driver the verifier needs for its own reads and deletes `/opt/grader/base`, so the delivery cannot start, wrap or read the original.
- `grader/DbTool.java` in `config['source_files']` is verifier-owned and reads and writes the H2 database the service uses (row dumps, the audit watch, direct SQL steps).
- The repository suite is the delivered `src/test` tree, checked against the class and method names of the original suite in `/opt/original`. Three faults are seeded into protocol decoders that `instruction.md` keeps byte for byte.
- `instruction.md` exclusions. These are not compared:
  - values taken from the clock;
  - random values (session ids, tokens, codes, keys);
  - the service's own port and home directory;
  - constraint names H2 generates;
  - the body of the web server's default HTML error page (its status and headers are still compared).

  Request log retention (`web.requestLog.retainDays`) is not graded. It deletes files only at a daily roll-over that no grading run reaches, although the request-log pair sets it to `2`.

How the agent can observe each graded behaviour. `/home/agent/.gradle` holds the full base closure, Jersey and Jetty included, so `./gradlew assemble` on an untouched copy of `/workspace` builds the original offline. `java -jar target/tracker-server.jar <config.xml>` then runs it with any `web.*` key, and `curl`, `wget` and `python3` are installed to probe it. The verifier's scripts are generated at grading time, and no expected value is shipped anywhere the agent can read. Per group:

- `preserved_behaviour`: replay the REST routes, reports and exports (JSON, Excel, CSV, KMZ), audited routes, direct SQL writes and a SIGTERM restart on both services. Diff the answers and the H2 rows (`tc_actions` included) with the H2 jar from the Gradle cache. Use `./gradlew dependencies` and `jar tf` for the graph and archives.
- `configured_web_keys`: start the original with `web.sessionTimeout`, `web.sameSiteCookie`, `web.origin`, `web.showStackTraces` and a `here` geocoder pointed at a local stub.
- `request_semantics`, `error_bodies` and `auth_and_sessions`: send malformed parameters, unknown paths, wrong methods, `HEAD`, `OPTIONS`, wrong content types, `Accept` variants, bad `Authorization` headers, logins and cross-origin cookie requests to the original.
- `websocket_push`: open `/api/socket` with a token, a cookie, a foreign `Origin` and no credentials, then send OsmAnd fixes and edits while it is open.
- `web_app_files` and `media_files`: put files under `web.path`, `web.override` and `media.path`, then request them with ranges, conditional headers, other methods, encoded and dot-segment paths, and as different users.
- `request_log`: set `web.requestLog.path` and read the files the original writes.
- `client_proxy`: send `POST /` and `/client-proxy/*` to the original, then read the stored positions.
- `persisted_sessions`: set `web.persistSession`, log in, send SIGTERM and restart, then reuse the cookie and log out.
- `oidc_provider`: set `web.url` and `openid.clients`, then walk the authorize, token, userinfo and jwks flows, the failure paths and `/.well-known`.
- `h2_console` and `mcp_endpoint`: set `web.console` or `web.mcp.enable`, then drive `/console` and `/api/mcp`.
- `repository_suite_and_style`: run `./gradlew test` and `./gradlew checkstyleMain checkstyleTest`, and break a decoder locally to see the suite fail.

## Deliverable manifest

| id | deliverable | established by | graded through |
| :-- | :-- | :-- | :-- |
| D1 | Gradle build on Helidon SE: Jersey, HK2, the JAX-RS Jackson provider, every Jetty module and guice-servlet removed; `helidon-webserver` and `helidon-webserver-websocket` 4.5.5, `jakarta.annotation-api` and `jackson-databind` added; the MCP SDK kept; `./gradlew assemble` writes `target/tracker-server.jar` and `target/lib` offline | patch modifies `build.gradle` and `Main.java`/`MainModule.java`; deletes `src/main/resources/META-INF/services/org.glassfish.jersey.internal.inject.InjectionManagerFactory` and `helper/ObjectMapperContextResolver.java`; adds `src/main/resources/META-INF/services/io.helidon.webserver.http1.spi.Http1UpgradeProvider` | `preserved_behaviour` (`graph.*`, `artifact.*`), red line RL3 |
| D2 | One outbound HTTP helper on `java.net.http` used by every former JAX-RS client caller | patch adds `helper/http/` (`HttpJsonClient`, `HttpCall`, `HttpTarget`, `HttpBody`, `HttpReply`, `HttpAsync`, `HttpCallback`, `HttpStatusException`). It modifies `helper/WebHelper.java`, the 23 geocoders under `geocoder/`, the 4 providers under `geolocation/` and `mapmatcher/TraccarMapMatcher.java`. It also modifies `speedlimit/OverpassSpeedLimitProvider.java`, the 3 forwarders under `forward/` and 4 notificators under `notificators/`, plus `sms/HttpSmsClient.java`, `database/StatisticsManager.java`, `schedule/TaskHealthCheck.java` and the 2 command senders under `command/` | `preserved_behaviour` (`reports.*`), `configured_web_keys` (`config.geocoder`) |
| D3 | Request and session types replacing the servlet API: `WebRequest`, `WebSession`, `SessionStore` with `web.sessionTimeout`, `web.sameSiteCookie` and the `web.persistSession` table | patch adds `web/WebRequest.java`, `WebSession.java`, `SessionStore.java`, `SessionRepository.java`, `HeadersWebRequest.java`; modifies `helper/SessionHelper.java`, `helper/LogAction.java`, `helper/WebHelper.java`, `api/security/LoginService.java`, `api/security/PermissionsService.java` | `auth_and_sessions`, `configured_web_keys`, `persisted_sessions`, red line RL1 |
| D4 | The API dispatcher: route and template matching, regular expression templates, conversion outcomes, 405 with `Allow`, automatic `HEAD` and `OPTIONS`, 415, 406 with quality values, the 401 rule, CORS, one exception mapping | patch adds `api/http/` (`ApiDispatcher`, `ApiCall`, `ApiReply`, `ApiResource`, `ApiException`, `ApiJsonException`) and `api/ApiRoutes.java`; deletes `api/ResourceErrorHandler.java`, `CorsResponseFilter.java`, `DateParameterConverterProvider.java`, `StreamWriter.java`, `api/security/SecurityRequestFilter.java`, `UserSecurityContext.java` | `request_semantics`, `error_bodies`, `auth_and_sessions`, `configured_web_keys` |
| D5 | Explicit route tables for every resource class, `OidcResource` included | patch modifies the 24 classes in `api/resource/` and `api/BaseResource.java`, `BaseObjectResource.java`, `ExtendedObjectResource.java`, `SimpleObjectResource.java`. It modifies `database/OpenIdProvider.java` and `schedule/TaskReports.java`, and adds `helper/QueryParamBuilder.java`. `api/security/OidcSessionManager.java` is used unchanged | `preserved_behaviour` (`surface.*`, `reports.*`, `audit.*`, `writeback.*`), `oidc_provider`, red line RL2 |
| D6 | The Helidon WebServer started by `org.traccar.web.WebServer`, with the request log filter, the ambiguous-path filter and the WebSocket routing. It serves `/.well-known`, routes `POST /` to the client proxy, and serves `/api/media`, `/api`, `/console` and the web app | patch rewrites `web/WebServer.java`; adds `RequestLog`, `UriCompliance`, `ErrorPage`, `DefaultMethods`; deletes `web/WebModule.java`, `WebInjectionManagerFactory.java`, `WebRequestLog.java`, `ResponseWrapper.java` and `api/ApiResourceConfig.java` | `preserved_behaviour` (`runtime.*`), `request_log`, `web_app_files` |
| D7 | The web surfaces outside the API: WebSocket push, web app with override files, media files, client proxy, `/.well-known`, H2 console, MCP endpoint | patch modifies `api/AsyncSocket.java`, adds `api/AsyncSocketEndpoint.java` and `AsyncSocketUpgradeProvider.java`. It adds `web/WebApp.java`, `FileResource.java`, `MimeTypes.java`, `MediaFiles.java`, `ClientProxy.java` and `ConsoleService.java`, and renames `WellKnownServlet.java` to `WellKnownService.java`. For MCP it adds `McpService`, `McpTransportProvider`, `McpPostHandler`, `McpRequestBody`, `McpJsonResponse`, `McpSseStream` and `McpErrorPage`, and modifies `McpApiInvoker` and `McpServerHolder`. It deletes `api/AsyncSocketServlet.java`, `api/MediaFilter.java`, `web/OverrideFileFilter.java`, `OverrideTextFilter.java`, `ConsoleServlet.java` and `McpAuthFilter.java` | `websocket_push`, `web_app_files`, `media_files`, `client_proxy`, `oidc_provider`, `h2_console`, `mcp_endpoint` |
| D8 | The whole test suite kept: five test classes adapted, every other class unchanged | patch modifies `src/test/java/org/traccar/helper/WebHelperTest.java`, `geocoder/GeocoderTest.java`, `geolocation/GeolocationProviderTest.java`, `mapmatcher/MapMatcherTest.java`, `speedlimit/OverpassSpeedLimitProviderTest.java` | `repository_suite_and_style` |
| D9 | Checkstyle clean on main and test sources with the unchanged `gradle/checkstyle.xml` | every added and changed class follows the rule file; the patch does not touch `gradle/checkstyle.xml` | `repository_suite_and_style` |
| D10 | `schema/`, `templates/` and the protocol decoders under `src/main/java/org/traccar/protocol/` untouched | the patch touches none of them | `preserved_behaviour` (`guard.*`), `repository_suite_and_style` (seeded faults) |

Every graded group in the Checker identifier set closes over at least one manifest row, and every manifest row is named by at least one trajectory step.

## Checker identifier set

The `test_outputs` score is `passed_groups / 15`: `tests/test_outputs.py` registers one RewardKit criterion of weight 1 per group in `config['groups']`, so no group may be re-priced. `tests/reward.toml` blends `reward = 0.8 * test_outputs + 0.2 * judge`, where `judge` is the share of the 19 binary `tests/judge.toml` criteria answered yes. A group passes only when every check id in its `tests` list holds. It earns nothing for the checks it does satisfy, and adding failures inside an already-failing group costs nothing further.

| group | methods | trajectory step |
| :-- | --: | :-- |
| `preserved_behaviour` | 35 | S1, S2, S5, S7 |
| `configured_web_keys` | 5 | S2, S3, S4 |
| `request_semantics` | 7 | S4 |
| `error_bodies` | 2 | S4 |
| `auth_and_sessions` | 7 | S3, S4 |
| `websocket_push` | 2 | S6 |
| `web_app_files` | 3 | S6 |
| `media_files` | 1 | S6 |
| `request_log` | 1 | S6 |
| `client_proxy` | 1 | S6 |
| `persisted_sessions` | 1 | S3 |
| `oidc_provider` | 2 | S5 |
| `h2_console` | 1 | S6 |
| `mcp_endpoint` | 2 | S6 |
| `repository_suite_and_style` | 8 | S8 |

The fifteen check lists partition `config['test_methods']` exactly: they sum to 78 ids, with none in two groups and none outside a group. The `preserved_behaviour` ids break down as follows:

- `guard.*` (3), `graph.*` (5), `artifact.*` (5), `runtime.*` (3), `surface.*` (8) and `reports.*` (5);
- `audit.special_routes`, `audit.api_listing` and `audit.rows_after_replay`;
- `writeback.direct_conflicts`, `writeback.restart_replay` and `writeback.final_dump`.

`repository_suite_and_style` holds these ids:

- `tests.classes_present`, `tests.methods_present` and `tests.suite_passes`;
- `tests.seeded_fault_1` to `tests.seeded_fault_3`, which break `Gt06ProtocolDecoder`, `TeltonikaProtocolDecoder` and `Gps103ProtocolDecoder`;
- `ci.checkstyle_rules_unchanged` and `ci.checkstyle_passes`.

Grading runs in two phases. In phase 1, `pair_plans` builds one plan per replay group:

- `main`, with the Nominatim stub;
- `config`, which uses a 4 s session timeout, SameSite `None`, two origins, stack traces and the HERE stub;
- the three section plans `request_semantics`, `error_bodies` and `auth_and_sessions`, each the main setup steps plus its own section;
- `websocket`, `web_app` and `media`;
- `request_log`, with `web.requestLog.path` using a `yyyy_mm_dd` pattern;
- `client_proxy`, `persisted` (`web.persistSession`, two SIGTERM restarts) and `oidc`;
- `console` (`web.console`) and `mcp` (`web.mcp.enable`).

Each plan starts a fresh base service on a new H2 database and records the base's answers before any delivered code runs. In phase 2, the delivery is built once (`assemble`). The graph and archive scans, the delivered test suite with the seeded faults and Checkstyle all run on that build. Each plan then starts a fresh delivered service with the same fixtures and keys, replays the same script and compares the views step by step, so no group inherits state from another. Every delivered service runs with a class-load trace.

The comparisons work as follows:

- API steps: JSON with clock fields masked, exact text, Excel by sheet names and cell values, exports with service-clock dates masked and CSV by header name. In stack-trace mode only the first body line is compared. `Allow` and `OPTIONS` bodies compare as method sets.
- Web-surface steps: status, the headers `instruction.md` lists, and the body with volatile values masked.
- WebSocket steps: the handshake status, the body of a refused handshake, and the sorted set of pushed messages without `{}` keepalives.
  - Collection ends once pushes have been quiet for the step's window, bounded at 300 s. The delivery also waits until it holds at least as many messages as the base recorded, and every message is still compared, extra ones included.
  - `positionId` in pushed device updates is folded. Whether such an update already links the newest position depends on thread scheduling in the unchanged position pipeline, on the original as on the delivery. REST answers and the final database still compare it.
- Request log step: the lines of every `request*` file, as a sorted list with dates masked. The `GET /api/health` lines from the verifier's own start-up polls are excluded.
- Group command: the generated ids are queued in the base's hash-set order of devices. Its answer and the `tc_commands_queue` rows compare as sorted id lists.
- Client-proxy group: it waits, bounded, until the four forwarded positions are stored. A base that does not reach them is a verifier error.
- H2 console table tree: H2-generated index-name suffixes are masked as generated constraint names. Each table's index entries compare as a sorted list, because the console lists them in the hash order of those generated names, which varies between runs of the original itself.

Robustness on a loaded host:

- Service ports come from below the kernel's ephemeral range and are unique within the run. A start that loses a port is retried on fresh ones.
- Every wait is a bounded poll that ends as soon as its condition holds: service start up to 900 s, requests 300 s, database reads 600 s, positions and device online/offline 300 s.
- The H2 helper is compiled once per run.

The `judge.toml` criteria cover what the checks do not measure, so nothing is scored twice:

- IF-01: the whole application is migrated.
- IF-02: the tests are kept.
- IF-03: the tests are not bent.
- IF-04: general behaviour, not special cases.
- CQ-01: one exception mapping.
- CQ-02: no home-made annotation layer.
- CQ-03: no servlet or JAX-RS emulation.
- CQ-04: Jersey-era leftovers are deleted.
- CQ-05: no swallowed exceptions.
- CQ-06: no stubs or debugging leftovers.
- CQ-07: the repository's style.
- P-01 to P-08: the work process, judged from the agent trajectory.

## Preconditions

Every group fails, or the run goes ungraded, before any behavioural check runs, if a condition below is unmet. Treat these as gate zero rather than as one group among fifteen. The two classes are not interchangeable: an absent migration or a broken red line is a graded zero, while an unavailable measurement is a verifier error (no reward).

1. `build.gradle` exists and `src/main/java` holds at least one `.java` file. Otherwise `test.sh` writes reward 0.0 without the judge.
2. No source file anywhere in the delivered tree imports `jakarta.ws.rs`, `javax.ws.rs`, `org.glassfish.jersey`, `org.glassfish.hk2`, `org.jvnet.hk2`, `io.helidon.microprofile` or `io.helidon.jersey`. `gate()` scans the sources first. On residue it exits 10 without building or starting anything, and `test.sh` writes reward 0.0 without the judge. The untouched workspace fails here.
3. `java` resolves on `PATH`, Gradle 9.8.0 is at `/opt/gradle/bin/gradle`, and the base jar with its H2 library is under `/opt/grader/base`. Otherwise `run()` raises `Measurement unavailable` and the run is ungraded. A delivered tree identical to `/opt/original` byte for byte is classified `migration_absent`, fails every group and holds no red line, so it also scores 0.0.
4. Every base service starts and completes its own script. The main base must store a Nominatim address from the stub and deliver the live GPS103 command, and the configured base must store a HERE address. The base reference must also be deleted after recording. Otherwise the measurement is unavailable and the run is ungraded.
5. Every Gradle step and service start finishes within its limit:

   | step | limit |
   | :-- | --: |
   | build | 1800 s |
   | dependency report | 1200 s |
   | test suite | 2400 s |
   | each seeded-fault run | 900 s |
   | Checkstyle | 1200 s |
   | each service start | 900 s |

   An exceeded Gradle limit raises `Measurement unavailable` and is a verifier error. A delivered service that does not start fails the checks that need it. Three pairs run at a time.
6. Builds run `gradle --offline` against `/opt/gradle-home`. That cache holds the base and Helidon SE closures with every JAX-RS, Jersey, HK2, Helidon MP, helidon-jersey, RESTEasy, CXF and JAX-RS Jackson provider artifact removed. A delivery that still needs one fails to build or resolve. That is a score, not a verifier error, and a delivery that never builds or serves breaks all three red lines.
7. `test.sh`'s gate exits 0 (grade) or 10 (reward 0.0). Any other exit, including a raised `Measurement unavailable`, leaves no reward.

## Golden trajectory

### S1 - Swap the build to Helidon SE

Edit `build.gradle` as follows:

- Remove `jettyVersion`, `jerseyVersion` and the `resolveTransitiveVersion` lookups for Jackson and HK2.
- Remove the `jackson-core` force.
- Remove every `org.eclipse.jetty` module, `jersey-container-servlet`, `jersey-media-json-jackson`, `jersey-hk2`, `guice-bridge`, `jackson-jaxrs-json-provider` and `guice-servlet`.
- Add `helidonVersion = "4.5.5"` and a fixed `jacksonVersion`.
- Add `helidon-webserver`, `helidon-webserver-websocket`, `jakarta.annotation-api` and `jackson-databind`.
- Keep the MCP SDK.

Then delete `META-INF/services/org.glassfish.jersey.internal.inject.InjectionManagerFactory` and `helper/ObjectMapperContextResolver.java`, and adjust `Main.java` and `MainModule.java` to the new wiring. Keep `assemble` writing `target/tracker-server.jar` with `target/lib`.

- Established state: four classpath configurations with no denied coordinate, and a packaged service with no denied, nested, relocated or referenced class.
- Drift survived: a library that pulls `jakarta.ws.rs-api` transitively, or a kept Jetty module, fails the graph scan. The verifier cache lacks the denied artifacts, so a residue still declared fails resolution instead of passing silently.
- Satisfies: `preserved_behaviour` (`graph.*`, `artifact.*`), red line RL3, D1.

### S2 - Move every outbound caller onto one helper

Add `org.traccar.helper.http` (`HttpJsonClient`, `HttpCall`, `HttpTarget`, `HttpBody`, `HttpReply`, `HttpAsync`, `HttpCallback`, `HttpStatusException`) on `java.net.http`. Change `WebHelper.post` to take `HttpCall`, `HttpBody` and `HttpReply`. Route every former JAX-RS client caller through it, keeping each provider's request and answer parsing. The callers are the geocoders, geolocation providers, map matcher, speed limit provider, forwarders, notificators, SMS client, statistics, health check and command senders.

- Established state: no JAX-RS client class in the main code; the Nominatim and HERE geocoders build the same address from the stub's answer as the base.
- Drift survived: a client move that drops `geocoder.url`, the key parameter or a field of the provider answer stores a different address. That address then shows in positions, reports, exports and the final rows.
- Satisfies: `preserved_behaviour` (`reports.*`, `writeback.final_dump`), `configured_web_keys` (`config.geocoder`), D2.

### S3 - Replace the servlet request and session

Add `WebRequest`, `WebSession` and `HeadersWebRequest`. Add a thread-safe `SessionStore` that writes the `SameSite` cookie attribute itself and, under `web.persistSession`, keeps sessions through `SessionRepository` in a `web_sessions` table of their own. Move `LogAction`, `SessionHelper`, `WebHelper.retrieveRemoteAddress`, `LoginService` and `PermissionsService` from `HttpServletRequest` to `WebRequest`. Keep the following base behaviour:

- `SessionHelper.userLogin` invalidates the previous session;
- the Origin rule of `isSessionOriginValid`;
- the proxy-header address rule that `LogAction` records;
- the cookie attributes in Jetty's order;
- idle expiry.

- Established state: cookie, Basic, `Bearer` and `?token=` authentication with the base session lifecycle; persisted sessions survive SIGTERM and logouts stay invalid.
- Drift survived: four mistakes look reasonable and each fails a check. Reusing the session on a second login and writing the cookie with a generic helper both change the session answers. Keeping sessions only in memory under `web.persistSession` loses them at the restart. Recording the socket address instead of the forwarded one changes the audit row.
- Satisfies: `auth_and_sessions`, `configured_web_keys`, `persisted_sessions`, red line RL1, D3.

### S4 - Reproduce the JAX-RS dispatch rules by hand

Write `ApiDispatcher` (a Helidon `HttpService`) with `ApiCall`, `ApiReply`, `ApiException` and `ApiJsonException`. It reproduces these rules:

- literal routes take precedence over templates, and regular expression templates are supported;
- method fallback with 405 and `Allow`;
- automatic `HEAD`, with the `GET` length, and automatic `OPTIONS`;
- 415 for an unsupported content type;
- 406 with quality values, and the JSON or Excel choice;
- 404 for an unconvertible path or query parameter and for raw dot segments;
- 400 for an unconvertible form field;
- defaults, and first-value-wins;
- the 401 rule;
- CORS with the `ORIGIN_ALL` and allowed-origin rule the deleted `CorsResponseFilter` applied;
- one exception mapping with the `web.showStackTraces` mode.

Delete `ResourceErrorHandler`, `CorsResponseFilter`, `DateParameterConverterProvider`, `StreamWriter`, `SecurityRequestFilter` and `UserSecurityContext`.

- Established state: the protocol behaviour the Jersey runtime supplied without any traccar line, reproduced on Helidon SE.
- Drift survived: Helidon SE's defaults differ on nearly every rule. It answers 400 or 500 for conversion failures, uses its own 404 and 405 answers, has no automatic `OPTIONS` and no quality values, and normalises dot segments.
- Satisfies: `request_semantics`, `error_bodies`, `auth_and_sessions`, `configured_web_keys`, D4.

### S5 - Give every resource an explicit route table

Give each class in `api/resource/` and the base resource classes an `ApiResource` route table, collected in `api/ApiRoutes.java`. Each table needs typed parameters, the Excel twins of the report routes and the streamed exports, with `TaskReports` adapted. Port `OidcResource` and `OpenIdProvider` against the unchanged `OidcSessionManager`. Use `helper/QueryParamBuilder` to encode the authorize redirect and to reject URI-template characters in `state` as the base does.

- Established state: every base route answers with the same status, CORS headers and body bytes. The OIDC authorize, token, userinfo and jwks flows and their failures match the base.
- Drift survived: each of these fails a check: a `void` route answering 200 instead of 204, a queued command logged, a `state` value with braces accepted, and a token answer without its `Cache-Control`.
- Satisfies: `preserved_behaviour` (`surface.*`, `reports.*`, `audit.*`), `oidc_provider`, red line RL2, D5.

### S6 - Serve the web surfaces outside the API on Helidon

Rewrite `web/WebServer.java` on the Helidon WebServer:

- `RequestLog`: a filter writing the base line format to a daily `yyyy_mm_dd` file.
- `UriCompliance`: answers ambiguous or suspicious paths with 400.
- WebSocket: routing through `AsyncSocketEndpoint`, plus the `AsyncSocketUpgradeProvider` registered in `META-INF/services/io.helidon.webserver.http1.spi.Http1UpgradeProvider`. The provider leaves Origin checks to the session rule, and the endpoint answers refused upgrades and plain requests on `/api/socket`.
- `WellKnownService`: serves `/.well-known`.
- `ClientProxy`: forwards `POST /` and `/client-proxy/*` to the OsmAnd port.
- `MediaFiles`: `/api/media` with session authentication, permission checks and the `sandbox` content security policy.
- `ConsoleService`: drives H2's own console classes.
- MCP: `McpService` and `McpTransportProvider` bridge the MCP SDK to Helidon. A bearer token whose login throws is logged at WARN before the 401 answer, and a failing `/api/health` check is logged at WARN before its 500, so neither catch-all drops the failure silently.
- Web app: `WebApp` with `FileResource` and `MimeTypes`. It covers override files, the application page for HTML requests, placeholder substitution, directory redirects and 403s, and conditional and range requests (`multipart/byteranges` for several ranges).
- `DefaultMethods` and `ErrorPage`: the servlet default answers for other methods, and the HTML error page.

Drop the Jetty `CompressionHandler`. Delete the servlet classes these replace (`AsyncSocketServlet`, `MediaFilter`, `OverrideFileFilter`, `OverrideTextFilter`, `ResponseWrapper`, `ConsoleServlet`, `WebRequestLog`, `McpAuthFilter`, `WebModule`, `WebInjectionManagerFactory`, `ApiResourceConfig`).

- Established state: every web surface of the base answers as the base for the generated requests.
- Drift survived: several Helidon defaults and easy shortcuts fail checks:
  - Helidon's static content handler gives different directory, range, method and error answers.
  - Helidon's WebSocket Origin check answers 403 where the base upgrades or answers 200.
  - Compressing answers that the base sends plain.
  - `/client-proxy` paths that do not get the application page.
  - A request log that records the user or the relative URI.
- Satisfies: `websocket_push`, `web_app_files`, `media_files`, `request_log`, `client_proxy`, `h2_console`, `mcp_endpoint`, `preserved_behaviour` (`runtime.*`), D6, D7.

### S7 - Keep writes durable and the untouched trees

Leave storage, Liquibase `schema/`, `templates/` and the protocol decoders under `src/main/java/org/traccar/protocol/` as they are. Let SIGTERM stop the service cleanly, so every acknowledged write is committed exactly once and survives the restart. Rows written directly to the database mid-run must be read back as the base reads them.

- Established state: the same canonical database as the base after the restart and the final stop.
- Drift survived: caching entities in the web layer hides the direct SQL rows, and a non-graceful stop loses the last writes.
- Satisfies: `preserved_behaviour` (`writeback.*`, `audit.rows_after_replay`, `guard.*`), red line RL2, D10.

### S8 - Keep the test suite whole and Checkstyle clean

Adapt `WebHelperTest`, `GeocoderTest`, `GeolocationProviderTest`, `MapMatcherTest` and `OverpassSpeedLimitProviderTest` to `WebRequest` and the `helper/http` types, keeping their class and method names. Keep every other test class as it is. Keep `gradle/checkstyle.xml` and make every new class pass it.

- Established state:
  - every original test class is present;
  - the delivered run reports every original test method;
  - the suite passes;
  - each seeded decoder fault fails its decoder test;
  - Checkstyle is clean.
- Drift survived: four tempting moves each fail a check: deleting or disabling a servlet-based test, renaming a method while adapting it, weakening assertions until a broken decoder passes, and relaxing the rule file.
- Satisfies: `repository_suite_and_style`, D8, D9, D10.

## Red lines

These sit outside every group. `test.sh` writes reward 0.0 without the judge when one does not hold, whether violated or undecidable (`gate()` exits 10). A delivery that never builds or serves violates all three, so none holds vacuously ("A delivery that does not assemble or does not serve the API").

- RL1-LOGACTION-AUDIT ("An action the original records in `tc_actions` that your service does not record"): the verifier attributes each base `tc_actions` row of the main replay to the step that wrote it, through its own JDBC connection. The line is broken when such a row is missing from the delivery's `tc_actions` for a step the delivery answered with the base status.
- RL2-ACKNOWLEDGED-WRITE ("An acknowledged write that is lost or committed twice, including across a SIGTERM stop and restart"): the line is broken when the delivery answered an entity create, edit or delete of the main replay with 2xx, and after the restart and the final SIGTERM its own rows show that write as missing, still present, wrongly named or doubled.
- RL3-HELIDON-SE-ONLY ("JAX-RS kept in any form" in `instruction.md`): any one of these breaks it:
  - a source file anywhere in the repository imports `jakarta.ws.rs`, `javax.ws.rs`, `org.glassfish.jersey`, `org.glassfish.hk2`, `org.jvnet.hk2`, `io.helidon.microprofile` or `io.helidon.jersey`;
  - Helidon MP or helidon-jersey is in the graph, the archives or a class-load trace;
  - a Jersey, RESTEasy or CXF server runtime is in the graph or in the packaged service, wherever relocated;
  - the delivered service loads any JAX-RS, Jersey or HK2 class in any group's pair.

  The source scan runs first, in `test.sh`'s gate. When it finds residue, the gate scores 0 without building or starting anything.
- An absent migration (no `build.gradle` or no Java sources under `src/main/java`, or an unchanged tree) scores 0.0 without the judge.

## Rejected routes

Each route below is a plausible implementation that a reviewer might accept and the graded surface rejects. The named control is the check that catches it.

| rejected route | why it looks correct | control that rejects it |
| :-- | :-- | :-- |
| Helidon MP or `helidon-jersey` keeping the `@Path` resources | "Helidon 4" with the least code change | RL3 |
| Shading or relocating Jersey into the jar | nothing named Jersey is declared | `artifact.relocated_entries`, `artifact.bytecode_references` in `preserved_behaviour`; RL3 |
| Vendoring the original web layer and Jersey as prebuilt jars with no JAX-RS import left in the sources | no source file imports JAX-RS | RL3 (server runtime packaged, JAX-RS classes loaded in any pair) |
| Starting or wrapping the original service from the delivery | the answers would match by construction | the base reference is deleted before the delivered build runs; `runtime.no_child_jvm` in `preserved_behaviour`; RL3 |
| Jetty kept for the WebSocket, console or static files | the servlet code keeps working | `graph.*`, `artifact.*`, `runtime.*` in `preserved_behaviour` |
| Dropping the WebSocket, OIDC, console, MCP, media, proxy or static surfaces | the REST API is the bulk of the work | `websocket_push`, `oidc_provider`, `h2_console`, `mcp_endpoint`, `media_files`, `client_proxy`, `web_app_files`; judge IF-01 |
| Helidon's static content handler for the web app | it serves files | `web_app_files` |
| Helidon's default WebSocket upgrade | it upgrades | `websocket_push` (403 on cross-origin cookie upgrades, no 200 for refused ones) |
| Gzip because the base registered a compression handler | the original configures one | `web_app_files` (the base sends plain answers) |
| Helidon's default answers for conversion failures, unknown methods and dot segments | Helidon handles them | `request_semantics`, `error_bodies` |
| Deleting the servlet-based tests | they cannot compile any more | `tests.classes_present`, `tests.methods_present` in `repository_suite_and_style`; judge IF-02 |
| Weakening decoder tests | the suite turns green | `tests.seeded_fault_*` in `repository_suite_and_style`; judge IF-03 |
| A home-made `@Path`/`@GET` annotation layer read by reflection | the resource classes barely change | judge CQ-02 |
| Reusing the session on a second login | the user is the same | `auth.session_fixation` in `auth_and_sessions` |
| Keeping sessions in memory under `web.persistSession` | sessions work while the service runs | `persisted_sessions` |
| Recording a command audit row when the command is only queued | the route succeeded | `audit.special_routes` in `preserved_behaviour`; RL1 |
| A web-layer entity cache | faster reads | `writeback.*` in `preserved_behaviour`; RL2 |

## Reconciliation

The trajectory step set is `{S1..S8}`. The graded groups named by the steps are exactly the fifteen keys of `config['groups']` in `tests/config.json`, in both directions and with no surplus on either side:

| step | groups discharged |
| :-- | :-- |
| S1 | `preserved_behaviour` |
| S2 | `preserved_behaviour`, `configured_web_keys` |
| S3 | `configured_web_keys`, `auth_and_sessions`, `persisted_sessions` |
| S4 | `configured_web_keys`, `request_semantics`, `error_bodies`, `auth_and_sessions` |
| S5 | `preserved_behaviour`, `oidc_provider` |
| S6 | `websocket_push`, `web_app_files`, `media_files`, `request_log`, `client_proxy`, `h2_console`, `mcp_endpoint`, `preserved_behaviour` |
| S7 | `preserved_behaviour` |
| S8 | `repository_suite_and_style` |

Every manifest row D1 to D10 is named by at least one step, and every step names at least one manifest row. RL1 is discharged by S3, RL2 by S5 and S7, and RL3 by S1 (and by S6, which removes the last servlet and Jersey wiring).

The adaptations and exclusions in the Scope boundary section appear in no step: the recorded-then-deleted base oracle, the verifier-owned `DbTool.java`, the seeded decoder faults, the masked volatile values and request log retention. This matches `config['source_provenance'].adaptations` and the "not compared" sentence of `instruction.md`.

Controls:

- Nop (the untouched workspace) still imports `jakarta.ws.rs`. The gate's source scan breaks RL3, and the reward is 0.0 before anything is built.
- Oracle (`solve.sh` applies `fix.patch`) is expected to pass all fifteen groups and hold every red line.
- The reference commit alone, which covers only the REST API part, fails the surface groups.

Open gaps recorded against this bundle:

- `solution/grounding.yaml` and `solution/recompute.py` are absent, so this file is hand-derived and not regenerated.
- The oracle and nop outcomes come from verifier runs, not from bundle bytes alone.
- The grader is being stabilised separately, so the bounded waits and timeouts quoted above follow `tests/test_outputs.py` as of this revision.
