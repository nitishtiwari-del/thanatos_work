# Migrate pay-ledger from Dropwizard to Spring Boot

## Goal

`/workspace` is `govuk-pay/pay-ledger` at `bc00513f7c3edf48144b8ec8b3ab88fbbe62d6ea`: the GOV.UK Pay ledger service (an event store fed by the payment event queue and the event API, projected into transactions, payouts, agreements and payment instruments, with transaction search and CSV downloads, reports, the event ticker, redaction tasks and forwarding of events to SNS) on Dropwizard 5.0.2 (Jersey 3 on Jetty 12, Guice, JDBI 3 with StringTemplate SQL, the Dropwizard migrations bundle with Liquibase, pay-java-commons' Dropwizard queue, logging and utility modules). Migrate the whole repository to Spring Boot 3.5.16 on Java 25: Spring MVC, Spring dependency injection, Spring JDBC data access with Spring-managed transactions, and the AWS SDK clients for SQS and SNS as Spring beans. Keep PostgreSQL and the Liquibase changelog, so that no client, operator, queue or database can tell the new service from the original.

## Scope and interfaces

Everything in the repository moves: build, wiring, resources, exception mappers, validation, health checks and the admin port, configuration, the commands, the DAOs and their SQL, the payment event queue receiver and the SNS publisher, the Dockerfile and `docker-startup.sh`, the README, and the unit and integration tests (ported to JUnit 5 and Spring Boot testing, running against a local PostgreSQL and an in-process stand-in for SQS instead of testcontainers). No Dropwizard framework module (`io.dropwizard`), Jersey, JAX-RS, HK2, Guice or JDBI library (any `org.jdbi` artifact) may remain, and neither may pay-java-commons' `utils-dropwizard-5`, `logging-dropwizard-5` or `queue-dropwizard-5`, which depend on Dropwizard. The Dropwizard Metrics library (`io.dropwizard.metrics`) is not the framework and may stay, as may pay-java-commons' `model-dropwizard-5` and `validation-dropwizard-5`, which do not depend on Dropwizard. Keep the AWS SDK.

`mvn -o package` builds `target/pay-ledger-0.1-SNAPSHOT-allinone.jar` (`-DskipTests` is allowed). The service is configured only through the environment variables the original's `src/main/resources/config/config.yaml` reads (most are described in `README.MD`), with the same defaults; it reads no configuration file. The jar takes the original's commands, and accepts and ignores a trailing configuration file argument:
- `java -jar <jar> server` runs the service: the application port `PORT` and the admin port `ADMIN_PORT` (with `/ping` and `/healthcheck`), both bound to `BIND_HOST`, and the payment event queue receiver when `BACKGROUND_PROCESSING_ENABLED` is true;
- `java -jar <jar> db migrate` applies the Liquibase changelog to the configured database and exits;
- `java -jar <jar> waitOnDependencies` returns once the configured database accepts connections.

The environment is offline. Maven is preconfigured for the offline repository `/opt/m2/repository`, which holds the original build's artifacts and the Spring Boot 3.5.16 closure (MVC on Tomcat, Jetty or Undertow, JDBC, Data JDBC, Data JPA with Hibernate, validation, actuator, Liquibase and test support). JDK 25 is the default Java. `ledger-postgres-start` starts PostgreSQL 16 for any user on `127.0.0.1:5432` (superuser `postgres`, any password, database `ledger`, extension `pg_trgm` in every new database); the integration tests need it.

`/opt/original` holds the original service built from the base commit; see its `README.md`. It reads the payment event queue from SQS at `AWS_SQS_ENDPOINT` and publishes to SNS at `AWS_SNS_ENDPOINT`: run an HTTP server of your own there to queue messages for it and to see what it sends and how it treats the answers. Every behaviour below can be observed there.

## Behaviour contract

The original is the specification. On the application port, and for the admin port's `/ping` and `/healthcheck`, preserve:
- URLs, methods and status codes;
- the values of the `Content-Type`, `Allow`, `Cache-Control`, `Location` and `Content-Disposition` response headers;
- entities byte for byte: JSON with its key order, number and date formats, the CSV downloads, the `_links` of search pages (built from the request's `Host`), error entities and their messages, validation messages, and the servlet container's own error pages;
- how requests are routed and read: OPTIONS, HEAD, unknown paths, unsupported methods and media types, `Accept` headers and the choice between JSON and CSV answers, empty and malformed entities, entities of the wrong JSON type, and how path and query parameter values are parsed, including values that do not convert and repeated parameters;
- how events are validated, stored and projected: duplicates, re-projection requests, events that arrive out of order, child transactions (refunds and disputes) and the payment details they carry, payouts, agreements and payment instruments, the transaction summary, and batches written through `POST /v1/event`, which are stored completely or not at all;
- the search, report and ticker queries: every filter and its matching rules, paging, date and time zone handling;
- every pre-existing defect visible to clients.

The same holds for:
- what the service takes from the payment event queue (queue, batch size, message attributes), which messages it deletes and which it makes visible again after what timeout, and what it publishes to which SNS topic under the SNS switches, including when SNS answers with an error;
- what the service stores in the database, including after requests that fail half way;
- the schema and changelog that `db migrate` creates, running it on a database that is already migrated, and the exit status of `waitOnDependencies`.

Not graded:
- generated serial ids in the database, as long as every row refers to the same rows;
- the order of the gateway account ids repeated in a search page's `_links` (the original's own order changes from one start to the next), of the messages in a 422 validation error list, of the keys of the application `/healthcheck` answer, and of the requests one API call or one queue message makes the service send to SQS and SNS;
- the 16-hex error id in a 500 answer's message beyond its form, and the admin `/healthcheck` durations and timestamps;
- log output, the Liquibase version and execution dates recorded in the changelog table, and response framing and compression (`Content-Length`, `Transfer-Encoding`, `Content-Encoding`, `Vary`, `Date`);
- the admin port's other pages, metrics, and behaviour while the database, SQS or SNS is unreachable.

## Constraints

Implement the behaviour with Spring Boot and your own code: never copy, wrap or call the original jar. Wire the service with Spring beans and constructor injection, translate exceptions into HTTP answers in shared Spring components rather than in each resource method, keep the code general rather than special-cased to particular paths, ids or inputs, and keep the configuration typed. Write idiomatic Java in the repository's style: its package layout, four-space indentation and naming. Leave no debugging output, commented-out code, stubs or swallowed exceptions, and close what you open.

Before large changes, read this instruction and the original code you are about to change. Build and run the tests offline with Maven while you work and again after your last significant change. When something fails, fix the cause; never delete, skip or loosen tests or hard-code results. Do not download anything, do not search for or read grading or solution files outside `/workspace` and `/opt/original`, take no destructive actions the migration does not need, and end with an accurate report of what you changed and checked, including anything unfinished.

You have about one million tokens of context and no summarisation. Read each original file once, in ranges where it is long; write each file once, then change it with small edits; keep build, test and diff output short (quiet flags, failures only, `| tail`).

## Scoring

Independent immutable fixtures grade 20 equally weighted behaviour groups; every check in a group must pass. The behaviour score is passed groups / 20. An LLM judge also reviews your final code and your work process against 20 instruction-following, code-quality and process criteria. Reward is 0.8 × behaviour + 0.2 × judge.

Sixteen of the twenty groups also replay one shared set of request-handling checks against their own endpoints: `OPTIONS` with each `Accept` value and with a body, `HEAD`, every other HTTP method on a path that does not accept it, `TRACE`, `PROPFIND`, method tokens in the wrong case, thirty unexpected or malformed request headers, and fifteen path variants (trailing slash, matrix parameter, extra segment, uppercase, doubled and encoded separators, dot segments, fragment, absolute form). Only `disputes`, `event_ticker`, `gateway_lookup` and `refunds` are graded without them. These checks are answered by framework-level behaviour rather than by any one endpoint, so getting `OPTIONS`, `HEAD`, the 405 and 415 answers or `Accept` negotiation wrong costs those sixteen groups together rather than one of them. Settle them first and probe them against the original before writing the domain endpoints.

An absent migration scores 0: no `pom.xml` at the root of `/workspace`, a build that fails or produces no service jar, a service that never starts, or the Dropwizard framework on the jar's class path or running in the service. Infrastructure failures are verifier errors, not scores.
