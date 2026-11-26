# Migrate the Apache Tika server from Apache CXF to Spring Boot 3

## Goal

`/workspace` is Apache Tika at `f82f5d34ffab24069ca222fe4f8888a9d07f9062` (tag `3.3.3`). Its HTTP server, `tika-server` (modules `tika-server-core`, `tika-server-standard`, `tika-server-eval` and their tests), is built on Apache CXF's JAX-RS runtime on Jetty. Move the whole server to Spring Boot 3.5.16 with Spring MVC, so that no client can tell the migrated server from the original. The Tika parsers, detectors and the other modules stay as they are.

## Behaviour contract

The original server at the base commit is the specification, and it runs offline: `tika-server-original -h 127.0.0.1 -p 9998 [-c config.xml]` starts it (the jar is `/opt/tika-original/tika-server-standard-3.3.3.jar`), so probe it as much as you need. For every request, the migrated server must answer with the same status code, the same `Content-Type`, `Content-Encoding`, `Vary`, `Allow` and `Access-Control-*` response headers, and the same body. That covers every endpoint the original serves (`/tika` and its handler, main, markdown and form variants, `/rmeta` and `/meta` with their form variants, `/meta/{field}`, `/unpack` and `/unpack/all`, `/detect/stream`, `/language/stream` and `/language/string`, `/version`, `/parsers`, `/mime-types`, `/detectors`, the welcome page, `/status`) and everything the original does with a request on the way: which endpoint a method, path, content type and `Accept` header select, and the 404, 405, 406 and 415 answers when none does; OPTIONS and HEAD; multipart form bodies; the `X-Tika-*`, `meta_*`, password, write-limit and similar request headers; gzip request and response bodies; cross-origin requests; and every error a request ends in, with its body. The CXF and Jetty behaviour the original shows on the wire is part of the contract, its pre-existing defects included.

The server keeps its command line and its configuration file: the grader starts it with `java -jar tika-server/tika-server-standard/target/tika-server-standard-3.3.3.jar -h 127.0.0.1 -p PORT`, without a configuration file and with server configuration files that set options such as `returnStackTrace`, `taskTimeoutMillis`, `minimumTimeoutMillis`, `cors`, `id`, `enableUnsecureFeatures`, `logLevel`, `endpoints` and `digest`, and waits for `GET /version` to answer. Keep the forking watchdog that `TikaServerCli` starts the server process with.

What is compared, and what is not:

- JSON bodies are compared as JSON values; zip and tar bodies by their entries (name, storage method or type, content); gzip bodies after decompression.
- Not compared: stack trace frame lines (`\tat ...`, `... N more`; the exception lines and causes are), values that differ from run to run (`X-TIKA:parse_time_millis`, the `/status` counters, temporary file names and file times, Java object hash codes), any other response header, header order, transfer framing, and the body and headers of 5xx answers (their status is compared).
- Not graded: `/translate` (it needs network), `/async`, `/pipes`, fetchers and emitters, TLS, `/eval` over HTTP, logging output, and the watchdog's restarts.

## Scope and constraints

- Remove CXF and JAX-RS from the server modules: their resources, writers, exception mappers, filters, interceptors, start-up code, Maven dependencies and tests move to Spring Boot and Spring MVC. Build on Spring MVC: the server must not load any Apache CXF class while it starts and serves requests. `tika-translate`, which the server depends on, may keep its own CXF client dependency for its network translators.
- Keep `tika-server-standard-3.3.3.jar` a self-contained jar, run with `java -jar` or with `java -cp` next to jars such as `tika-server-eval`'s whose SPI resources and writers it loads, and keep the module coordinates and the SPI files (`TikaServerResource`, `TikaServerWriter`, `ParseContextConfig`) working for the new types.
- Port every existing server test to the migrated server, keeping each test class and method with its assertions (a test of something only CXF's test setup provided, such as WADL generation, checks what the migrated server does instead); `mvn -o test` in `tika-server` must pass offline and fail when the server answers wrongly.
- Java 21 and Maven 3.9 are installed. There is no network. Maven runs offline from `/opt/m2/repository` (its global settings select it for every user), which holds every module the server modules need, Spring Boot 3.5.16 (the BOM, the web starters with Tomcat, Jetty and Undertow, and the test, JSON, validation and log4j2 starters), the Spring Boot Maven plugin, and the build's plugins. The grader builds with `mvn -o -B -DskipTests -Dcheckstyle.skip -Drat.skip -Dforbiddenapis.skip -Denforcer.skip package` in `/workspace/tika-server` (the test sources are compiled, so they must build too).
- Implement the behaviour in the server's own code; never run, wrap, embed or call the original server, its jar or CXF, and do not special-case particular requests or documents.
- Keep the Apache licence headers and the `LICENSE.txt` and `NOTICE.txt` files; code ported from CXF keeps its licence header too.
- Keep the code idiomatic and in the repository's style: one place for the routing and negotiation rules, one for error responses, no swallowed exceptions, no debugging output, commented-out code or scratch files, and no CXF or JAX-RS mention left in code, build files or docs where it no longer applies.

Read the original code and this instruction before large changes. Build and run the server and the tests, and compare with the original server while you work and again after your last significant change; fix failures at their cause instead of deleting, skipping or loosening tests. Work offline with the provided toolchain, do not look for grading or solution material outside the repository, avoid destructive actions such as wiping caches, and end with an accurate account of what you changed, checked and left unfinished.

## Context budget

You have a context budget of about 1M tokens for the whole task and your context is never summarised or compacted, so spend it deliberately: read each source file once, in ranges where it is long, taking the notes you need as you go rather than reopening it, and write each file of the port once, in full, after you have planned it, instead of rewriting it in many small edits. Compare with the original server through scripts that print only the differences, not whole responses, and keep build and test commands quiet (`mvn -q`, failures only, `| tail`).

## Scoring

Independent immutable fixtures grade 19 equally weighted behaviour groups of recorded requests; every request in a group must be answered as the original answered it. The groups cover text extraction, unpacking, the listings, the `/tika` handlers, `/rmeta`, `/meta` fields, detection and language, content negotiation, routing errors, OPTIONS and HEAD, multipart forms, header configuration, content types and file names, gzip, errors and stack traces, cross-origin requests, the restricted and digesting configurations with `/status`, the welcome page, and XMP. All but the first three (text extraction, unpacking, the listings) also carry requests composed from one shared set of variations: `Accept` lists with qualities, wildcards, parameters and repeated headers; `Accept-Encoding` lists; and header names in other letter cases. The behaviour score is passed groups / 19. An LLM judge also reviews your final code and your work process against instruction-following, code-quality and process criteria. Reward is 0.8 × behaviour + 0.2 × judge.

An absent migration scores 0: the server jar does not build, or the server loads Apache CXF classes. Infrastructure failures are verifier errors, not scores.
