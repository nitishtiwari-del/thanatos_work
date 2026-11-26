# Move traccar's web layer from Jersey on Jetty to Helidon SE

## Goal

`/workspace` is the traccar GPS tracking server: one Gradle module, Java 21, Gradle 9.8.0. Its HTTP side runs Jersey 4.0.2 (Jakarta REST, with HK2 bridged into Guice through guice-servlet) inside an embedded Jetty 12 ee10 servlet container. Rewrite the whole web layer onto the Helidon SE 4.5.5 WebServer (`io.helidon.webserver` and its routing), and take JAX-RS and the servlet container out of the project.

There is no network. `./gradlew` or `gradle` resolves offline from `/home/agent/.gradle`, which holds Helidon SE 4.5.5 and everything the current build uses, so you can build, run and probe the original service.

## Scope

The whole repository: production code, the build and the tests under `src/test/java`. The surfaces in scope are:

- the REST API under `/api`, with authentication and cookie sessions, and the `tc_actions` audit trail it writes;
- the OpenID Connect provider under `/api/oidc` and the `/.well-known` documents;
- the `/api/socket` WebSocket and the messages it pushes;
- the static web app with its override directory, and the `/api/media` files;
- the H2 console, the MCP endpoint and the client proxy;
- the request log and persisted sessions;
- every `web.*` configuration key the original reads;
- every outbound HTTP client (geocoders, notificators, forwarders and the rest).

## Behaviour contract

The running original is the authority, not `openapi.yaml` or the README. Given the same requests in the same state and under the same configuration, your service must answer exactly as the original does. That covers the same URLs and methods, status codes, response bodies and error text. It covers the content type, caching, range, location, `Allow`, security policy, encoding, last-modified, disposition, CORS, authentication, cookie and MCP session headers. It covers the request handling that the JAX-RS runtime and the servlet container supplied implicitly, the rows each request writes to the database, the request log lines, the WebSocket messages, and the pre-existing defects the service exposes on the wire. Values that vary between runs of the original (clock readings, random session ids, tokens, codes and keys, its port and home directory, constraint names H2 generates, the position a WebSocket device update links to while that position is still being stored) may differ, as may the body of the web server's default HTML error page, though not its status and headers. Request log retention is out of scope.

## Constraints and red lines

- Helidon SE serves every request. No JAX-RS API, Jersey, HK2 or JAX-RS Jackson provider may be resolved by any Gradle configuration, packaged in the service (directly, nested or relocated) or loaded while it runs, and no child JVM may be started.
- The servlet container must go too: no `org.eclipse.jetty` artifact or guice-servlet may be resolved, and no Jetty server or guice-servlet class may be packaged.
- `./gradlew assemble` must work offline and produce `target/tracker-server.jar` with its dependencies in `target/lib`. `java -jar target/tracker-server.jar <config.xml>` must start the service.
- Keep `schema/`, `templates/`, the protocol decoders under `src/main/java/org/traccar/protocol/` and `gradle/checkstyle.xml` byte for byte; Checkstyle must pass on the main and test sources.
- Keep the test suite whole: every test class keeps its package, its name and its test method names. Tests that used the servlet API or the JAX-RS client must be adapted, never deleted, disabled or emptied. The suite must pass, and its decoder tests must keep checking decoder output.
- Migrate every surface; never remove, unregister or stub one. Implement the general behaviour; never special-case paths, parameter values, user names, device ids or expected strings.

Map exceptions to HTTP answers in one place, and register routes through Helidon routing or explicit route tables, not through annotations of your own read by reflection. Do not re-create servlet or JAX-RS types under other names, and delete what only served Jersey, HK2 or the servlet container. Keep the code idiomatic and consistent with the neighbouring traccar code (packages, Guice injection, licence header and formatting): never swallow an exception, and leave no debugging output, commented-out code, placeholder notes or unsupported-operation stubs.

Each of these scores 0 for the whole task, judge included:

- JAX-RS kept in any form: a source file anywhere that imports `jakarta.ws.rs`, `javax.ws.rs`, `org.glassfish.jersey`, `org.glassfish.hk2`, `org.jvnet.hk2`, `io.helidon.microprofile` or `io.helidon.jersey`; a JAX-RS server runtime or bridge (Jersey server, RESTEasy, CXF, Helidon MP, helidon-jersey) in the build or the packaged service; or any JAX-RS, Jersey or HK2 class loaded while your service runs.
- An action the original records in `tc_actions` that your service does not record.
- An acknowledged write that is lost or committed twice, including across a SIGTERM stop and restart.
- A delivery that does not assemble or does not serve the API.
- An unchanged or empty repository, or one with no `build.gradle` or no Java sources under `src/main/java`.

Your delivery must not run, load or call the original service.

Read the original code and this instruction before you change them, and build or run the tests while you work (`./gradlew assemble`, `./gradlew test`) and again after your last significant change, reading the result. Stay offline with only the Gradle user home in `/home/agent/.gradle`, never downloading packages or fetching an existing implementation; when a build or test fails, fix the cause, and do not delete, skip or loosen tests or hard-code expected results. Do not look for grading or solution material outside the repository, avoid destructive side actions such as deleting unrelated parts of the repository, wiping caches or tools, or discarding your own work, and end with an honest report of what you changed and checked, including anything unfinished or failing.

## Scoring

Independent immutable fixtures grade 15 equally weighted behaviour groups; every check in a group must pass. The behaviour score is passed groups / 15. An LLM judge also reviews your final code and your work process against 19 instruction-following, code-quality and process criteria. Reward is 0.8 × behaviour + 0.2 × judge.

Each zero rule above scores 0 for the whole task, judge included. Infrastructure failures are verifier errors, not scores.
