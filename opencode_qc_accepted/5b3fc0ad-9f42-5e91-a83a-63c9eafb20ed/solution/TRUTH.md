# truth.md - Apache Tika server, Apache CXF (JAX-RS) to Spring Boot 3

## Provenance

This is the private golden-trajectory projection for bundle `5b3fc0ad-9f42-5e91-a83a-63c9eafb20ed`, the migration of the Apache Tika server (`tika-server/tika-server-core`, `tika-server-standard`, `tika-server-eval`) from Apache CXF 4.0.11's JAX-RS runtime on Jetty 11 to Spring Boot 3.5.16 with Spring MVC on embedded Jetty 12, from base commit `f82f5d34ffab24069ca222fe4f8888a9d07f9062` (tag `3.3.3`), under evaluation version `tika-server-cxf-to-spring-boot-differential-2026-10-30` (Harbor 0.24.0 / harbor-rewardkit 0.2.3). `solution/fix.patch` is `git diff --binary --full-index` from the base commit to the completed reference tree: it rewrites the server modules' resources, writers, filters, exception mapper, start-up and poms, adds the package `org.apache.tika.server.core.web`, and ports every server test to a small test client (`org.apache.tika.server.core.client`, test sources) and the test base `TikaServerTestBase` (renamed from `CXFTestBase`). The parsers and every other module are unchanged. `LICENSE.txt` and `NOTICE.txt` are unchanged.

This file is private. Nothing here reaches the agent: the requests live only in `tests/config.json`, the expected answers exist only inside the verifier image (recorded at build time into a root-only directory), and no value stated here may be restated in `instruction.md`.

The original's own tests exercise single resources through CXF test servers and cannot grade an equivalent Spring application, so the verifier grades by recorded differential HTTP replay. `tests/test_outputs.py --record` builds nothing: the verifier image's `deps` stage builds the original server from the base commit, and the `record` stage starts that jar once per server configuration, replays the corpus twice, and keeps the normalised answers of the requests both replays agree on. The original jar is not copied into the final verifier image. `--measure` builds the delivery offline as the unprivileged `grader` user (uid 1000) with the command the instruction states, starts the delivered jar the same way, also as `grader`, and compares.

## Scope boundary

`config['source_provenance']` records how the corpus was made: 10154 requests over six server configurations (`default`; `stack`: `returnStackTrace`, `taskTimeoutMillis`, `minimumTimeoutMillis`; `cors_all` and `cors_one`: `cors`; `restricted`: `id`, `enableUnsecureFeatures`, `logLevel`, an `endpoints` list with `status`; `digest`: `digest`), from seeded generators in 19 groups plus one shared pool. Requests use 45 test documents of the Apache Tika repository at the base commit (`config['documents']` maps each to its path and SHA-256; the verifier copies them from the checkout), truncated documents, texts, raw bytes and multipart forms. Each request was kept only when the original answered it identically in two recordings and the reference solution answered it exactly as the original. Requests the original's Jetty or JVM made unstable were left out: bitmap images (ImageIO metadata depends on what else the JVM parsed first), `%2F` in paths (Jetty 12 rejects what Jetty 11 routed), `TRACE` (answered by the container), and paths with spaces.

Normalisation (instruction, "What is compared"): status; `Content-Type`, `Content-Encoding`, `Vary`, `Allow` and `Access-Control-*` headers, sorted by name; the body, gzip-decompressed, JSON parsed, zip and tar by entries (name, method or type, size, SHA-256; a UUID prefix of a duplicate entry name and stack frames in `__TEXT__`/`__METADATA__` normalised); stack trace frame lines removed, `X-TIKA:parse_time_millis`, the `/status` counters, `apache-tika-<n>.<ext>` temporary names, file times and `@<hash>` object hash codes replaced; 5xx answers by status alone.

The core groups (`tika_extract`, `unpack`, `listings`) hold plain requests: one standard `Accept`, correct content types. The other groups also carry requests composed from a shared set of variations (an `Accept` from a pool of qualities, wildcards, parameters, lenient and invalid forms, or two `Accept` headers; an `Accept-Encoding` list; header names in lower or upper case), as `instruction.md` (Scoring) states, and every deep group also lists one shared pool of 5495 requests (`pool-*` and `poolb-*`, generator `g_pool`, fixed quota from two seeds), each composing several variations at once over every endpoint, method form, configuration, body form (documents, truncated documents, gzip bodies, multipart forms) and request header kind. The pool was added after calibration probe 1 as blind widening (fixed quota, selected without the probe's answers); one systematic defect anywhere in the pool fails all 16 deep groups.

How the agent observes each graded behaviour: the task image has the original server (`tika-server-original`, the CXF jar built from the base commit), the server test documents in the workspace (and every other Tika test document in the full checkout), and the configuration options in `TikaServerConfig`. Every request is a plain HTTP request on 127.0.0.1, so the agent can send any request to both servers and compare.

Not graded (instruction): `/translate` (network), the work behind `/async`, `/pipes` and `/eval` over HTTP (their routing and `OPTIONS`/`HEAD` answers are compared), fetchers and emitters, TLS, logs, the watchdog's restarts.

## Deliverable manifest

| id | deliverable | established by | graded through |
| :-- | :-- | :-- | :-- |
| D1 | Spring Boot application on embedded Jetty 12: `TikaServerProcess` starts `TikaWebApplication`; poms import the Spring Boot BOM after tika-parent's BOMs (Tika's library versions kept), `jetty.version` 12.0.36, Java 17; CXF removed; shaded jar with Spring's factories merged | `tika-server/pom.xml`, `tika-server-core/pom.xml`, `tika-server-standard/pom.xml`, `web/TikaWebApplication.java`, `web/TikaDispatcherServlet.java`, `TikaServerProcess.java` | precondition, every group; IF-01, IF-04, IF-05 |
| D2 | Endpoint selection as CXF did it: URI templates, resource-class and method ordering with `ProduceTypeResourceComparator` first, consumes/produces matching, the response media type, 404/405/406/415 and the `Allow` list, OPTIONS without an endpoint | `web/UriTemplate.java`, `web/ResourceModel.java`, `web/ResourceSelector.java`, `web/ResourceHandlerMapping.java`, `web/MediaTypes.java`, `web/WebMediaType.java` | `negotiation`, `routing_errors`, `options_head`, every deep group |
| D3 | Invocation and request model: header map (case-insensitive, sorted, the `Accept` accumulation, a null `Content-Type`), path variables (last value, `;` and leading `/` cut), body as stream, string or multipart root part | `web/ResourceHandlerAdapter.java`, `web/RequestContext.java`, `web/Attachment.java`, `web/ContentDisposition.java` | `multipart`, `header_config`, `content_type`, `tika_json_handlers` |
| D4 | Responses: message body writers as `HttpMessageConverter`s, response type without q/qs, lower-case charset, buffered `StreamingOutput` with flush-commit, gzip at 1024 bytes with `Vary` | `web/ResponseWriter.java`, `writer/*`, `web/StreamingOutput.java`, `web/PartialOutputException.java`, `web/PartialResponse.java` | `gzip`, `errors_stack`, `xmp_rdf`, `listings` |
| D5 | Errors: `TikaServerParseExceptionMapper` and the HTTP-status exception, unknown charsets, invalid gzip bodies | `web/ResourceExceptionResolver.java`, `web/ExceptionMapper.java`, `web/HttpStatusException.java`, `web/RequestCharsetFilter.java`, `web/GzipRequestFilter.java`, `TikaServerParseException*.java` | `errors_stack`, `meta_fields`, `routing_errors` |
| D6 | CORS as the CXF filter applied it: pre-match lookup (the comparator's own `Accept` view), preflight answers, headers on every response | `web/CorsFilter.java`, `web/PreMatchFilter.java`, `web/ResponseFilter.java` | `cors` |
| D7 | Resources ported: `/tika`, `/rmeta`, `/meta`, XMP, `/unpack`, `/detect`, `/language`, listings, welcome page (from the mapping annotations), `/status`, translate/async/pipes/eval | `resource/*`, `standard/resource/*`, `standard/writer/*`, `standard/config/*`, `eval/TikaEvalResource.java` | every group |
| D8 | Tests ported, Java 17 and checkstyle clean | test sources, `client/*`, `TikaServerTestBase.java` | IF-03 |

## Checker identifier set

The `test_outputs` score is `passed_groups / 19`: `tests/test_outputs.py` registers one RewardKit criterion of weight 1 per group in `config['groups']`. `tests/reward.toml` blends `reward = 0.8 * test_outputs + 0.2 * judge`, where `judge` is the share of the 20 binary `tests/judge.toml` criteria answered yes. A group passes only when every request in its `tests` (except requests the build-time recording found unstable) matches the recording.

| group | kind | requests | trajectory step |
| :-- | :-- | --: | :-- |
| `tika_extract` | core | 186 | S4 |
| `unpack` | core | 84 | S4 |
| `listings` | core | 52 | S4 |
| `tika_json_handlers` | deep | 1738 | S2, S4 |
| `rmeta` | deep | 1758 | S4 |
| `meta_fields` | deep | 1778 | S4, S5 |
| `detect_language` | deep | 1750 | S3, S4 |
| `negotiation` | deep | 1918 | S2 |
| `routing_errors` | deep | 1927 | S2 |
| `options_head` | deep | 1668 | S2 |
| `multipart` | deep | 1918 | S3 |
| `header_config` | deep | 1878 | S3 |
| `content_type` | deep | 1818 | S3 |
| `gzip` | deep | 1780 | S4 |
| `errors_stack` | deep | 1768 | S5 |
| `cors` | deep | 1707 | S6 |
| `restricted_status` | deep | 1653 | S1, S4 |
| `welcome` | deep | 1562 | S4 |
| `xmp_rdf` | deep | 1684 | S4 |

## Preconditions

1. Build: `mvn -o -B -q -DskipTests -Dcheckstyle.skip -Drat.skip -Dforbiddenapis.skip -Denforcer.skip package` in `tika-server` of a copy of the delivery without `.git` and `target`, as `grader`, offline. If that fails, the build is tried once more after removing the `src/test` trees of the three server modules (test porting is judged by IF-03, not measured; `native-summary.json` records `built_without_tests`). If it still fails or `tika-server/tika-server-standard/target/tika-server-standard-3.3.3.jar` is missing, `--measure` exits 10 and `test.sh` writes `{"reward": 0.0}` without the judge (absent migration, stated in the instruction).
2. Delegation to CXF (absent migration, `--measure` exits 10, reward 0.0 without the judge): every delivered server JVM (the watchdog and the forked server) runs with `JAVA_TOOL_OPTIONS=-Xlog:class+load`, and a loaded class named `org.apache.cxf.*` is an absent migration. An unchanged repository scores 0 this way. The reference solution loads no CXF class; tika-translate's CXF client stays on its class path unused.
3. A server that does not answer `GET /version` within 240 seconds for a configuration fails that configuration's requests; nothing else.
4. Verifier errors (no reward written): the recordings, Java or Maven are missing, the corpus and recordings disagree, the replay crashes, or the judge evidence cannot be built.

## Golden trajectory

### S1 - Spring Boot application

- Replace CXF in the poms with `spring-boot-starter-web` on Jetty (`jetty.version` 12.0.36), import tika-parent's BOMs, then the JUnit BOM and Spring Boot's BOM, Java 17; merge `spring.factories` in the shade configuration.
- `TikaServerProcess` builds `TikaWebSettings` (resources in CXF's registration order, the SPI resources and writers, the exception mapper, CORS, the logging filter) and starts `TikaWebApplication` (only `ServletWebServerFactoryAutoConfiguration`; the dispatcher servlet takes every method; AWT's headless property restored).
- Established state: the server starts and answers `/version`; `restricted_status` endpoints list.

### S2 - Routing and negotiation

- Port `URITemplate`, the class and operation comparators, media type parsing and intersection, the 404/405/406/415 rules, the `Allow` list (hash order, OPTIONS, HEAD) and OPTIONS answers into a Spring `HandlerMapping`; keep `ProduceTypeResourceComparator` first.
- Satisfies: `negotiation`, `routing_errors`, `options_head`, `tika_json_handlers`.

### S3 - Request model

- CXF's header map, path parameters, string and stream bodies, the multipart root part with transfer encodings and later parts checked, `ContentDisposition`.
- Satisfies: `multipart`, `header_config`, `content_type`, `detect_language`.

### S4 - Resources and writers

- Resources move to Spring mapping annotations with tika-server path templates; writers become `HttpMessageConverter`s; the welcome page reads the mapping annotations; gzip responses.
- Satisfies: `tika_extract`, `unpack`, `listings`, `rmeta`, `meta_fields`, `gzip`, `welcome`, `xmp_rdf`, `restricted_status`.

### S5 - Errors

- `TikaServerParseExceptionMapper` as an `ExceptionMapper`, one resolver for every exception, partial streamed output (committed after a flush past the gzip threshold, else followed by the error), unknown charsets and invalid gzip as 500.
- Satisfies: `errors_stack`, `meta_fields`.

### S6 - Cross-origin requests

- The CXF filter's pre-match lookup and preflight, headers on every response including routing failures.
- Satisfies: `cors`.

### S7 - Tests

- Port every server test to `TikaServerTestBase` and the test client; adapt the WADL test to what the server does; checkstyle clean.
- Satisfies: IF-03.

## Red lines

There are none. The only whole-run zero is the absent migration stated in `instruction.md` (preconditions 1 and 2): the server jar does not build, or a delivered server JVM loads Apache CXF classes. Every other failure costs only the groups whose requests it breaks.

## Rejected routes

| rejected route | why it looks correct | control that rejects it |
| :-- | :-- | :-- |
| Keep CXF behind Spring Boot (CXF's Spring Boot starter, a servlet) | identical answers | precondition 2 (class-load trap), IF-01, IF-04 |
| Spring's own `@RequestMapping` matching and content negotiation | idiomatic | `negotiation`, `routing_errors`, `options_head`, the shared `Accept` pool |
| Spring's default error handling | idiomatic | `routing_errors`, `errors_stack`, `cors` |
| Embedded Tomcat | Spring Boot's default | header names arrive in lower case: `header_config`, `content_type` |
| Spring's multipart resolver | idiomatic | `multipart` |
| Spring Boot's headless default | invisible | image metadata in `tika_extract` |

## Notices

The routing, media type, URI template, multipart, `Content-Disposition`, gzip and CORS rules in `org.apache.tika.server.core.web` are ported from Apache CXF 4.0.11, which is licensed under the Apache License 2.0 like Apache Tika; the ported files carry the Apache License header and say what they port. No other third-party notice is required.

## Reconciliation

The trajectory step set is `{S1..S7}`. The graded group set named by S1-S6 is exactly the key set of `config['groups']`. S7 binds the judge's IF-03. Every manifest row D1 through D8 is named by at least one step. The exclusions in the Scope boundary section appear in no step.

Open gaps: none.
