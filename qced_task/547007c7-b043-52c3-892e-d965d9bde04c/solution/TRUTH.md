# truth.md - aca-java-runtimes-workshop, whole repository to Micronaut 4.8.3

## Provenance

This is the private golden-trajectory projection for bundle `547007c7-b043-52c3-892e-d965d9bde04c`, the migration of `Azure/aca-java-runtimes-workshop` (MIT) to Micronaut 4.8.3 from base commit `1d37814eee77c349522694567acfc45ac2713035` to reference commit `affdc86227d568f48d6425f82a1d0d6481b83ac7`, under evaluation version `aca-java-runtimes-workshop-micronaut-differential-2026-10-23`. It is derived from frozen bundle bytes alone: `instruction.md`, `task.toml`, `tests/config.json`, `tests/test_outputs.py`, `tests/judge.toml`, `tests/reward.toml`, `tests/test.sh`, `tests/Dockerfile` and `solution/fix.patch` (Harbor 0.24.0 / harbor-rewardkit 0.2.3 layout). It records the reference route through the task and the checker identifier each step discharges. The reference commit `affdc86227d568f48d6425f82a1d0d6481b83ac7` is `base_commit` plus `solution/fix.patch` as one commit whose only parent is `base_commit` (author and committer Priyanshu Shroti <priyanshu.shroti@ethara.ai>, dated 2026-10-23T12:00:00+05:30, message "Migrated from Spring Boot 3.0.5, Quarkus 3.10 and Micronaut 3.8.8 to Micronaut 4.8.3"), published on the Zahgon fork as the head of `main` of `https://github.com/Zahgon/aca-java-runtimes-workshop`, where it supersedes the fork's earlier migration commit.

The reference commit lives on the public fork `Zahgon/aca-java-runtimes-workshop`; the environment image fetches it only to take its `springboot-app` tree as the Micronaut dependency set that warms the offline Maven repository (`/opt/m2/repository` in the final image, owned by the uid-1000 agent user and selected for every user by Maven's global settings), and no file of that tree enters the image. `solution/fix.patch` is the completed reference: 71 `diff --git` entries that move all three applications (`springboot-app`, `quarkus-app`, `micronaut-app`), their tests, the Dockerfiles, the CI workflows, `bootstrap.sh`, `scripts/create-github-template.sh`, the READMEs and the docs to Micronaut 4.8.3. `solution/solve.sh` applies it with `git apply --binary` in `${TASK_WORKSPACE:-/workspace}`.

This file is private. `tests/Dockerfile` bundles `tests/` at `/tests` in the separate verifier image and never copies `solution/`; the original tree it builds at `/opt/original` is `chmod 700`, and the delivery is copied, built and run as the unprivileged `grader` user, so nothing here reaches the agent under test. No byte of this document may appear on the agent-visible surface, and no value stated here may be restated in `instruction.md`.

The verifier stands in for the repository's tests with its own differential JUnit 5 suite (`config['source_files']`: `wire/*Test.java`, `Wire.java` and the probe matrices under `src/test/resources/wire/`). `tests/test_outputs.py` records every phase against the original applications first, before any delivered code is built, then builds the delivery and runs the same probes against it on the same ports, requiring byte equality of status, headers in emission order, body and rows after the suite's `normalise()`. No expected value is written in the grader. The three measured groups run the delivery's own ported tests and inspect its builds and shipping files.

## Scope boundary

`config['source_provenance']` in `tests/config.json` records no `adaptations` key; it records only the differential `design`. The reductions below come from `instruction.md` and from the probe matrices. No step below may contradict them.

- `instruction.md` excludes response times, log output, `quarkus-app`'s generated welcome page and configurations other than the defaults and the deployment variables. The quarkus probe matrix accordingly sends no request outside the `/quarkus` prefix except `/QUARKUS`, so the patch may delete `quarkus-app/src/main/resources/META-INF/resources/index.html` without cost.
- `instruction.md` excludes only what the original itself does not reproduce from run to run: timestamps, measured durations, generated error ids and transport framing (`Date`, `Connection`, `Keep-Alive`, `Transfer-Encoding`, and `Content-Length` where the original streams the body or the answer carries a measured duration). Everything else on the wire is compared.
- `infrastructure/` stays byte-for-byte unchanged: it is the schema `test_outputs.py` loads from `/opt/original/infrastructure/db-init/initialize-databases.sql` and the deployment script whose variables the `deployment` group uses.
- The judge sees only `/tmp/judge/changes.diff` (original against final, `target` and `.git` left out, deleted files as headers only) and the trajectory; it never sees grading material. A `changes.diff` over rewardkit's 1 MiB limit is a verifier fault: `test.sh` exits 1 without a reward rather than let the judge answer without evidence.

How the agent observes each graded behaviour: the environment image holds the Spring Boot 3.0.5, Quarkus 3.10 and Micronaut 3.8.8 closures, so the agent can run `mvn -o -B package -DskipTests` in an untouched copy of each original application and `java -jar` it (`target/springboot-app-1.0.0-SNAPSHOT.jar`, `target/quarkus-app/quarkus-run.jar`, `target/micronaut-app-0.1.jar`) against `start-postgres` loaded with the shipped schema, then send any request with `curl -i` to the original and to its migration side by side. Every value the twelve native groups compare comes from that original, so every expectation is observable and none is written in the instruction or the grader. `ported_tests` uses the original tests' own assertions, and `migration` and `tooling` follow rules the instruction states.

## Deliverable manifest

| id | deliverable | established by | graded through |
| :-- | :-- | :-- | :-- |
| D1 | `springboot-app` on `io.micronaut.platform:micronaut-parent` 4.8.3 with coordinates `springboot-app` 1.0.0-SNAPSHOT and main class `SpringbootApplication`, no Spring import or build reference | patch modifies `springboot-app/pom.xml`, `SpringbootApplication.java`, `SpringbootResource.java`, `StatisticsRepository.java` | gate precondition, every group; `migration` |
| D2 | `springboot-app` builds offline, starts on port 8703 and never changes the schema or the seeded rows | patch modifies `springboot-app/src/main/resources/application.properties` (`hbm2ddl.auto=none`), adds `springboot-app/src/main/resources/logback.xml` | gate precondition, every group |
| D3 | Routes, unmapped paths and unsupported methods answered as Spring MVC on Tomcat did: JSON envelope, HTML error page, empty-body errors, `Allow` before `Content-Type` on 405, Tomcat's own `TRACE` (405, `message/http`) and `CONNECT` (501) answers, case-sensitive method names, no trailing-slash match | patch adds `SpringbootErrorResponseProcessor.java`, `AllowHeaderResponseFilter.java`, `ContainerMethodsFilter.java`, `RawAnswerWriter.java`, `TrailingSlashFilter.java`, `RequestMatchingFilter.java` | `springboot_routes` |
| D4 | Query conversion as Spring's number and boolean converters did, first of repeated values winning | patch adds `StringToNumberConverters.java`, `StringToBooleanConverter.java`, `RepeatedQueryValueConverters.java` | `springboot_parameters` |
| D5 | `Accept` parsing and negotiation, parameter echo on the `Content-Type`, the 406 `Accept` header, the JVM locale as `Content-Language` on the HTML page | patch adds `RequestMatchingFilter.java`, `SpringbootErrorResponseProcessor.java`, `WireHeadersFilter.java` | `springboot_negotiation` |
| D6 | Implicit `HEAD` and `OPTIONS`, empty `Accept-Patch` beside `Allow`, `HEAD` error lengths, the container method list on a non-JSON `OPTIONS` 404, and path forms (segment parameters, percent-encoding) | patch adds `ImplicitMethodsFilter.java`, `RequestMatchingFilter.java`, `WireHeadersFilter.java` | `springboot_paths` |
| D7 | Cross-site requests served, CORS preflights refused with 403 and the bare body, the three `Vary` headers, all rules holding together | patch adds `CorsPreflightFilter.java`, `SpringbootErrorResponseProcessor.java`, `RawAnswerWriter.java`, `WireHeadersFilter.java`; sets `micronaut.server.cors.localhost-pass-through=true` | `springboot_combined` |
| D8 | Rows with the same ids from `statistics_springboot_seq`, columns and values; statistics JSON with ISO dates and durations, `null` fields kept, `id` hidden | patch modifies `springboot-app/src/main/java/io/containerapps/javaruntime/workshop/springboot/Statistics.java`, `StatisticsRepository.java`, `application.properties` | `springboot_data`, `stats_values` |
| D9 | `quarkus-app` on Micronaut with the original RESTEasy answers, errors and rows (ids from `statistics_quarkus_seq`, pooled-lo blocks of 50) | patch adds `Application.java`, `QuarkusErrorAnswers.java`, `QuarkusQueryParams.java`, `QuarkusResourceMatchingFilter.java`, `QuarkusUnconvertibleParameterException.java`, `QuarkusUnconvertibleParameterHandler.java`, `QuarkusUnexpectedErrorHandler.java`; modifies `QuarkusResource.java`, `Statistics.java`, `StatisticsRepository.java`, `application.properties`; deletes `META-INF/resources/index.html` | `quarkus_wire`, `stats_values`, `query_forms`, `error_shapes` |
| D10 | `micronaut-app` on Micronaut 4 with the Micronaut 3.8.8 answers, `hibernate_sequence` ids, epoch-number JSON, case-sensitive method names, Micronaut 3's boolean words (`y` included), comma-joined repeated text parameters and quality-ordered `Accept` types in 406 messages | patch adds `CaseSensitiveMethodFilter.java`, `MicronautErrorResponseProcessor.java`, `MicronautQueryValues.java`; modifies `MicronautResource.java`, `Statistics.java`, `micronaut-app/src/main/resources/application.yml` | `micronaut_wire`, `stats_values`, `query_forms`, `error_shapes` |
| D11 | Each application reads the datasource variables `scripts/infra/azure.sh` deploys it with | patch writes `SPRING_DATASOURCE_*` and `QUARKUS_DATASOURCE_*` placeholders into the two `application.properties`; `micronaut-app` keeps Micronaut's native `DATASOURCES_DEFAULT_*` binding | `deployment` |
| D12 | Original test classes and methods ported to Micronaut Test, offline against the local PostgreSQL, failing under seeded faults | patch modifies the three applications' `src/test` classes and resources, deletes `micronaut-app/src/test/resources/application-test.yml`, adds `SpringbootSeamTest.java` and `quarkus-app/src/test/resources/application-test.properties` | `ported_tests` |
| D13 | Three self-contained Micronaut 4 jars with the original names and coordinates; no Spring, Quarkus, Micronaut 3 or Testcontainers in sources, builds or configuration; `infrastructure/` unchanged | patch modifies `springboot-app/pom.xml`, `quarkus-app/pom.xml`, `micronaut-app/pom.xml`, `micronaut-app/micronaut-cli.yml` | `migration` |
| D14 | Dockerfiles, workflows, `bootstrap.sh`, template script, READMEs and docs on Micronaut, docs `include::` lines and source tags kept | patch modifies the `src/main/docker` Dockerfiles, deletes `Dockerfile.legacy-jar` and `Dockerfile.native-micro`, modifies `.github/workflows/*.yml`, `bootstrap.sh`, `scripts/create-github-template.sh`, the three READMEs and four `docs/` pages | `tooling` |

Every graded group in the Checker identifier set closes over at least one manifest row, and every manifest row is named by at least one trajectory step.

## Checker identifier set

The `test_outputs` score is `passed_groups / 15`: `tests/test_outputs.py` registers one RewardKit criterion of weight 1 per group in `config['groups']`, so no group may be re-priced. `tests/reward.toml` blends `reward = 0.8 * test_outputs + 0.2 * judge`, where `judge` is the share of the 19 binary `tests/judge.toml` criteria (IF-01..IF-04, CQ-01..CQ-07, P-01..P-08) answered yes. A criterion passes only when the gate passed and its group passed. A native group passes only when every method in its `tests` list reported `passed` in the verify run; a measured group passes only when every check it records passes. A group is one whole share: it earns nothing for the methods or checks it does satisfy.

| group | methods | trajectory step |
| :-- | --: | :-- |
| `springboot_routes` | 2 | S2 |
| `springboot_parameters` | 2 | S3 |
| `springboot_negotiation` | 2 | S4 |
| `springboot_paths` | 2 | S5 |
| `springboot_combined` | 2 | S6 |
| `springboot_data` | 2 | S7 |
| `quarkus_wire` | 1 | S8 |
| `micronaut_wire` | 1 | S9 |
| `stats_values` | 3 | S7, S8, S9 |
| `query_forms` | 2 | S8, S9 |
| `error_shapes` | 2 | S8, S9 |
| `deployment` | 3 | S10 |
| `ported_tests` | 3 | S11 |
| `migration` | 4 | S12 |
| `tooling` | 5 | S13 |

The twelve native groups list 24 JUnit methods, which are exactly `config['test_methods']`. The three measured groups list 12 `group::check` labels in all (`ported_tests::...`, `migration::...`, `tooling::...`); they are summary labels of the check areas `test_outputs.py` measures in Python (the individual checks go to `checks.json`), not native methods, so they are deliberately absent from `test_methods`, and `sync_check.py` reports "groups do not partition test_methods exactly" by design. `test_outputs.py` raises when the verify run reports a native method outside `test_methods`, so an unexpected name is a verifier error rather than a score.

Steps below cite the group names as checker ids. The `judge.toml` criteria cover what the groups do not measure (module READMEs, no special cases, built on Micronaut itself, faithful test ports, code structure and work process), so nothing is scored twice.

## Preconditions

Every group fails, or the run goes ungraded, before any behavioural verdict counts, if a condition below is unmet. Treat these as gate zero. The two classes are not interchangeable: an absent migration or a broken red line is a graded `0.0` written by `tests/test.sh` without the judge, while an unavailable measurement makes `tests/test.sh` exit 1 with no reward (a verifier error).

1. `springboot-app/pom.xml` exists in the delivered tree. Otherwise `tests/test.sh` writes `{"reward": 0.0}` before running anything, a graded zero.
2. `mvn`, `java`, `psql`, `start-postgres`, `runuser` and `pkill` resolve, and the three original jars exist under `/opt/original`. Otherwise `measure_all` raises `Unavailable`: verifier error.
3. The static gate in `static_facts`: the tree digest differs from `/opt/original`, `springboot-app/pom.xml` has parent `io.micronaut.platform:micronaut-parent:4.8.3`, no source file imports `org.springframework`, and no `pom.xml` or Gradle file references `org.springframework`. A failure is `gate.migration = false`, a graded zero without the judge.
4. The verifier suite compiles offline and records every phase (`springboot-data`, `springboot-wire`, `springboot-deploy`, `quarkus-wire`, `quarkus-deploy`, `micronaut-wire`, `micronaut-deploy`) against the original with every case passing. Any failure raises `Unavailable`: verifier error.
5. The delivery, copied without `target` and `.git`, builds with `mvn -o -B package -DskipTests` as `grader` within 1500 s per module, and `springboot-app` produces `target/springboot-app-1.0.0-SNAPSHOT.jar` and starts answering in the `springboot-data` phase. Otherwise `gate.built_and_started` is false, a graded zero; the three measured groups are not even run.
6. In each non-deployment `springboot-app` phase, the delivery starts and leaves `pg.schema()` and the two seeded `statistics_springboot` rows (ids 900001 and 900002) unchanged. Otherwise `gate.red_line` is false, a graded zero.
7. Each phase reloads the shipped schema and the seeded rows (`pg.fresh()`), so no group depends on another group's writes. `quarkus-app` and `micronaut-app` failing to build is not a gate: it fails their groups only.

## Golden trajectory

### S1 - Move springboot-app onto micronaut-parent 4.8.3 and keep it starting on the given database

Rewrite `springboot-app/pom.xml` to inherit `io.micronaut.platform:micronaut-parent` 4.8.3 with `<packaging>${packaging}</packaging>`, keep artifact `springboot-app` 1.0.0-SNAPSHOT and set `exec.mainClass` to `io.containerapps.javaruntime.workshop.springboot.SpringbootApplication`, depending on `micronaut-http-server-netty`, `micronaut-jackson-databind`, `micronaut-data-hibernate-jpa`, `micronaut-jdbc-hikari` and the PostgreSQL driver through `micronaut-maven-plugin`. Make `SpringbootApplication.java` call `Micronaut.run`, and replace every Spring import. In `springboot-app/src/main/resources/application.properties` set `micronaut.server.port=${server.port:8703}`, `thread-selection=BLOCKING`, `datasources.default.*` and `jpa.default.properties.hibernate.hbm2ddl.auto=none`; add `logback.xml`.

- Established state: a `springboot-app` that builds offline to the original jar name and starts against the shipped schema without writing to it.
- Drift survived: leaving a Micronaut default of schema generation (or a test-time `create-drop` copied into main configuration) is invisible in a fresh local database and drops or rewrites the seeded rows the gate compares, turning a working migration into a zero. A leftover `org.springframework` import in a test class fails the static gate just as hard as one in production code.
- Satisfies: preconditions for all fifteen groups; D1, D2.

### S2 - Reproduce Spring MVC's and Tomcat's answers for routes, unmapped paths and methods

Declare the routes in `SpringbootResource.java` with `@Controller("/springboot")` and `@Get`, keeping the answer literals and the `tag::` markers. Add `SpringbootErrorResponseProcessor.java` with `@Replaces(bean = ErrorResponseProcessor.class)` to render the `timestamp`, `status`, `error`, `path` envelope, the HTML error page and the empty bodies; `AllowHeaderResponseFilter.java` to list only declared methods in a 405 `Allow`, ahead of `Content-Type`; `ContainerMethodsFilter.java` to answer `TRACE` with 405 and a `message/http` echo and `CONNECT` with 501 as the container did, with both answers built by `SpringbootErrorResponseProcessor.java` (`traceRefusal`, `connectRefusal`) and written by `RawAnswerWriter.java`; `TrailingSlashFilter.java` to refuse `/springboot/`; and `rejectNonCanonicalMethod` in `RequestMatchingFilter.java` so `get` is an unknown method.

- Established state: one error mechanism whose output is byte-equal to the original for every route and refusal the probe matrix sends.
- Drift survived: Micronaut's default error JSON and its case-insensitive method parsing both look like correct behaviour and both differ from the recording; `TRACE` and `CONNECT` never reached Spring at all, so porting the controller faithfully still misses the container's own answers.
- Satisfies: `springboot_routes`; D3.

### S3 - Convert query parameters as Spring did

Add `StringToNumberConverters.java` (whitespace stripped, `0x`, `0X` and `#` hexadecimal with an optional sign, whitespace-only binding no number, overflow a conversion error), `StringToBooleanConverter.java` (only the known true and false spellings) and `RepeatedQueryValueConverters.java` (first of repeated scalar values wins).

- Established state: parameter binding outside the handlers that matches the original's conversions and error answers.
- Drift survived: Micronaut's built-in converters accept the ordinary decimal forms, so every simple request passes while hexadecimal, whitespace and repeated values answer differently; reading an unknown boolean as `false` is the lenient default that the recording rejects.
- Satisfies: `springboot_parameters`; D4.

### S4 - Negotiate media types and error bodies for every Accept header

In `RequestMatchingFilter.java`, match an `Accept` header to the produced type directly or through `*/*`, `text/*` or `application/*+json`, route a non-media-type entry to no handler with body-less errors, and keep client-named parameters other than `q` on the success `Content-Type`. Let `SpringbootErrorResponseProcessor.java` name the producible types in a 406 `Accept` header, and `WireHeadersFilter.java` add the JVM locale as `Content-Language` on the HTML error page.

- Established state: negotiation that selects the same body, media type and headers as the original for every `Accept` value.
- Drift survived: trusting Micronaut's negotiation yields the right body for well-formed headers and a different status or body for malformed or parameterised ones; omitting the `Content-Language` header is invisible to any functional client and fails the header comparison.
- Satisfies: `springboot_negotiation`; D5.

### S5 - Answer HEAD, OPTIONS and every path form

Add `ImplicitMethodsFilter.java` so `OPTIONS` lists the path's methods in the original order with `HEAD` and `OPTIONS` added, and `HEAD` reports the `GET` entity's type and text length. Have `RequestMatchingFilter.java` strip `;name=value` segment parameters and decode percent-encoding before routing, and `WireHeadersFilter.java` add the empty `Accept-Patch`, the container method list on a non-JSON `OPTIONS` 404 and the `Content-Length` of `HEAD` error answers.

- Established state: implicit methods and path normalisation that reproduce the servlet stack's answers.
- Drift survived: Micronaut's automatic `HEAD` and `OPTIONS` exist but differ in `Allow` order, `Accept-Patch` and length headers; skipping segment-parameter stripping leaves `/springboot/cpu;x=1` unmapped, which looks like strictness rather than a regression.
- Satisfies: `springboot_paths`; D6.

### S6 - Serve cross-site requests and refuse preflights as the original did

Set `micronaut.server.cors.localhost-pass-through=true` so cross-site simple requests are served like any other, add `CorsPreflightFilter.java` to refuse an `OPTIONS` carrying `Access-Control-Request-Method` and a foreign `Origin` with 403 and the bare `Invalid CORS request` body (built by `SpringbootErrorResponseProcessor.corsRefusal`, written by `RawAnswerWriter.java`), and let `WireHeadersFilter.java` add the three `Vary` headers on 404s and refused preflights.

- Established state: CORS behaviour of an application with no CORS rules, holding together with the routing, parameter and negotiation rules on combined requests.
- Drift survived: enabling Micronaut CORS support to "allow" cross-site requests adds `Access-Control-*` headers the original never sent; leaving the pass-through unset makes Micronaut refuse cross-origin requests from local origins that the original served.
- Satisfies: `springboot_combined`; D7.

### S7 - Write the same rows and serve the same statistics JSON

Port `StatisticsRepository.java` to `io.micronaut.data.repository.CrudRepository` with `@Repository`, give `Statistics.java` a `@JsonIgnore` id accessor, and set `hibernate.id.db_structure_naming_strategy=standard` so ids come from `statistics_springboot_seq`, with `write-dates-as-timestamps=false`, `write-durations-as-timestamps=false` and `serialization-inclusion=ALWAYS`.

- Established state: rows and statistics JSON indistinguishable from the original's, including ids and `null` descriptions.
- Drift survived: any id naming strategy other than `standard` draws ids from a different sequence and still inserts rows, so only the id column differs; leaving Micronaut's default serialization inclusion silently drops the `null` description the original serialised.
- Satisfies: `springboot_data`, `stats_values`; D8.

### S8 - Rebuild quarkus-app on Micronaut with its RESTEasy answers

Add `Application.java`, `QuarkusResourceMatchingFilter.java` (non-media-type `Accept` fails, blank entries skipped and a lone `*` accepting any type, segment parameters and one trailing slash removed without decoding, the resulting path looked up among the `GET` routes the Micronaut `Router` holds, `OPTIONS` listing, 405 and 406 answers), `QuarkusQueryParams.java`, `QuarkusErrorAnswers.java`, `QuarkusUnconvertibleParameterException.java`, `QuarkusUnconvertibleParameterHandler.java` (404 without body) and `QuarkusUnexpectedErrorHandler.java`. Port `QuarkusResource.java`, move `Statistics.java` off `PanacheEntity` to a `statistics_quarkus_seq` generator with `allocationSize = 50` and `pooled-lo`, port `StatisticsRepository.java` off `PanacheRepository`, set port 8701, ISO dates and durations and `serialization-inclusion=NON_NULL` in `application.properties`, keep the original statistics property order with `@JsonPropertyOrder`, and delete the generated `index.html`.

- Established state: a Micronaut `quarkus-app` whose answers and rows match the RESTEasy original for every probe.
- Drift survived: porting the resource alone reproduces the happy paths, while JAX-RS's tolerance of a trailing slash and its 404 for an unconvertible parameter are the opposite of what the Spring-style rules of S2 and S3 do, so reusing those rules here fails the group.
- Satisfies: `quarkus_wire`, `stats_values`, `query_forms`, `error_shapes`; D9.

### S9 - Keep micronaut-app's Micronaut 3 answers on Micronaut 4

Add `CaseSensitiveMethodFilter.java` (Micronaut 4 accepts `get` as `GET`; Micronaut 3 did not), `MicronautErrorResponseProcessor.java` replacing `HateoasErrorResponseProcessor`, and `MicronautQueryValues.java`; port `MicronautResource.java`; pin `Statistics.java` to `hibernate_sequence` with `allocationSize = 1`; and in `micronaut-app/src/main/resources/application.yml` set `thread-selection: BLOCKING`, `preferred_duration_jdbc_type: BIGINT`, `serialization-inclusion: NON_EMPTY` and epoch-number dates and durations.

- Established state: a same-framework upgrade whose wire output and rows did not move.
- Drift survived: a version bump that compiles looks finished, yet Micronaut 4 changes method-name parsing, error rendering, Hibernate 6's duration column type and id sequencing, each of which alters a recorded answer or row. Its conversion service also no longer reads `db=y` as true or joins a repeated `desc` with commas, and its 406 message lists the `Accept` types in header order rather than by quality; each moves an answer or a written row that only composed query forms and error shapes reach.
- Satisfies: `micronaut_wire`, `stats_values`, `query_forms`, `error_shapes`; D10.

### S10 - Read the deployment's datasource variables

In `springboot-app/src/main/resources/application.properties` read `SPRING_DATASOURCE_URL`, `SPRING_DATASOURCE_USERNAME` and `SPRING_DATASOURCE_PASSWORD`, and in `quarkus-app/src/main/resources/application.properties` read `QUARKUS_DATASOURCE_JDBC_URL`, `QUARKUS_DATASOURCE_USERNAME` and `QUARKUS_DATASOURCE_PASSWORD`, each as a placeholder with the local default. `micronaut-app` already reads `DATASOURCES_DEFAULT_*` through Micronaut's environment binding and needs no change.

- Established state: each application, started with only the deployment variables, reads and writes the deployment database as its original did.
- Drift survived: Micronaut ignores `SPRING_*` and `QUARKUS_*` variables, so the migrated application starts happily on the default database and the deployment probes see empty or wrong data.
- Satisfies: `deployment`; D11.

### S11 - Port the original tests to Micronaut Test offline

Port `SpringbootApplicationTests.java`, `SpringbootResourceTest.java`, `QuarkusResourceTest.java`, `QuarkusResourceIT.java`, `MicronautAppTest.java` and `MicronautResourceTest.java` to `@MicronautTest` with the same names and assertions (`QuarkusResourceIT` still bound to `maven-failsafe-plugin` and skipped by default through `skipITs`, as before), remove Testcontainers, point the test datasources at `127.0.0.1:5432`, replace the test-time `create-drop` in `springboot-app/src/test/resources/application.properties` and `micronaut-app/src/test/resources/application.yml` with `none`, delete `micronaut-app/src/test/resources/application-test.yml`, add `quarkus-app/src/test/resources/application-test.properties`, and add `SpringbootSeamTest.java` pinning the swapped seams.

- Established state: suites that pass offline, leave other rows untouched and fail under each seeded fault (changed answer texts and an unreadable statistics row).
- Drift survived: a test kept green by weakening an assertion still passes `mvn test` but no longer fails when `test_outputs.py` rewrites an answer literal in the compiled classes; keeping `create-drop` in test configuration passes locally and changes the schema the group checks.
- Satisfies: `ported_tests`; D12.

### S12 - Close all three builds over Micronaut 4

Move `quarkus-app/pom.xml` and `micronaut-app/pom.xml` to `micronaut-parent` 4.8.3 with their original coordinates (`quarkus-app` 1.0.0-SNAPSHOT, `micronaut-app` 0.1), the `micronaut-maven-plugin` shaded jar and Micronaut Data JPA; drop Quarkus, RESTEasy, the Micronaut 3 build plugin and Testcontainers; update `micronaut-app/micronaut-cli.yml`; and leave `infrastructure/` untouched.

- Established state: three self-contained Micronaut 4 jars at the original names with a `Main-Class`, and no stale import, build entry or configuration key anywhere.
- Drift survived: migrating `springboot-app` alone passes the gate and leaves `quarkus-app` on its Quarkus build, which still produces a jar; the group checks every module, every jar's contents and every configuration file.
- Satisfies: `migration`; D1, D13.

### S13 - Move Dockerfiles, workflows, scripts and docs to Micronaut

Make `springboot-app/src/main/docker/Dockerfile.jvm` and `quarkus-app/src/main/docker/Dockerfile.jvm` copy the built jar and run it with `java -jar`, point `quarkus-app/src/main/docker/Dockerfile.native` at `target/quarkus-app`, delete `Dockerfile.legacy-jar` and `Dockerfile.native-micro`, trim `quarkus-app/.dockerignore`; build with `./mvnw package` and `-Dpackaging=native-image` in `.github/workflows/build.yml`, `deploy.yml`, `deploy-quarkus-native.yml` and `deploy-springboot-native.yml`; generate all three applications from `launch.micronaut.io` in `bootstrap.sh`; make `scripts/create-github-template.sh` write Micronaut skeletons that build offline; and rewrite `README.md`, the two module READMEs and the four `docs/src/docs/asciidoc` pages, keeping every `include::` line and `tag::`/`end::` marker.

- Established state: shipping files that build, ship and document the Micronaut applications.
- Drift survived: rewording the docs while moving an `include::` line, or dropping a `tag::` marker during a source rewrite, still renders and fails the order-preserving check; a Dockerfile still copying `BOOT-INF/lib` looks plausible and copies a layout the Micronaut jar does not have.
- Satisfies: `tooling`; D14.

## Red lines

- The delivered tree is unchanged, `springboot-app/pom.xml` does not inherit `micronaut-parent` 4.8.3, or any source imports Spring or any build file references it. Graded `0.0` without the judge.
- `springboot-app` does not build offline or does not start answering HTTP. Graded `0.0` without the judge.
- Starting `springboot-app` changes the schema or the existing rows of the database it is given. Graded `0.0` without the judge.
- Wrapping, embedding, launching or calling the originals or another web framework. `/opt/original` is root-only and the originals are stopped before the delivery starts, `migration` rejects jars carrying Spring, Quarkus, RESTEasy or Testcontainers classes, and judge criterion IF-03 scores it.
- Changing `infrastructure/`, which fails `migration`.

## Rejected routes

Each route below is a plausible implementation that a reviewer might accept and the graded surface rejects. The named control is the check that catches it.

| rejected route | why it looks correct | control that rejects it |
| :-- | :-- | :-- |
| Let Micronaut generate or update the schema at start | the tables already match | red-line precondition |
| Keep Micronaut's default error JSON | it carries the same status | `springboot_routes` |
| Rely on Micronaut's case-insensitive method parsing | `GET` works either way | `springboot_routes`, `micronaut_wire` |
| Use Micronaut's built-in number and boolean converters | ordinary values bind identically | `springboot_parameters` |
| Trust framework negotiation for every `Accept` value | well-formed headers answer correctly | `springboot_negotiation` |
| Accept Micronaut's automatic `HEAD` and `OPTIONS` | the methods are answered | `springboot_paths` |
| Enable Micronaut CORS support for cross-site requests | cross-site requests succeed | `springboot_combined` |
| Keep the default id sequence naming or JSON inclusion | rows and JSON look right | `springboot_data` |
| Reuse the springboot-app rules in quarkus-app | one rule set for one repository | `quarkus_wire` |
| Bump micronaut-app's version and stop | it compiles and starts | `micronaut_wire` |
| Match only the values the existing fixtures use | ordinary statistics rows, numbers and paths answer identically | `stats_values`, `query_forms`, `error_shapes` |
| Hard-code the local datasource | the defaults are the same database | `deployment` |
| Loosen ported assertions until `mvn test` passes | the suite is green | `ported_tests` |
| Migrate `springboot-app` only | it is what the gate checks | `migration` |
| Update docs prose without keeping `include::` order and tags | the pages render | `tooling` |
| Proxy to or launch the original application | byte-equal by construction | red line, IF-03 |

## Reconciliation

The trajectory step set is `{S1..S13}`. The graded group set named by the steps is `{springboot_routes, springboot_parameters, springboot_negotiation, springboot_paths, springboot_combined, springboot_data, quarkus_wire, micronaut_wire, stats_values, query_forms, error_shapes, deployment, ported_tests, migration, tooling}`, which is exactly the key set of `config['groups']` in `tests/config.json` and the set of criteria `tests/test_outputs.py` registers, with no surplus on either side. S1 binds the preconditions rather than a group, which is why thirteen steps close over 15 groups.

Every manifest row D1 through D14 is named by at least one step, and every step names at least one manifest row.

The exclusions in the Scope boundary section (response times, log output, the quarkus welcome page, non-default configurations, run-to-run fields) appear in no step except that S8 deletes the welcome page the probes never request, matching `instruction.md`; `config['source_provenance']` records no adaptations.

Counts agree across the bundle: 15 groups and 24 native test methods in `tests/config.json`, 19 criteria in `tests/judge.toml`, and the same 15 groups, 19 criteria and the formula 0.8 x behaviour + 0.2 x judge in the `tests/reward.toml` comment and the `instruction.md` Scoring section.

Open gaps recorded against this bundle: `solution/grounding.yaml` and `solution/recompute.py` are absent, so this file is hand-derived and not regenerated; the three measured groups' `group::check` labels sit outside `test_methods` by design, which `sync_check.py` flags; and no feasibility bundle exists, so the rejected routes above are reasoned from committed bytes rather than measured against executed negative controls.
