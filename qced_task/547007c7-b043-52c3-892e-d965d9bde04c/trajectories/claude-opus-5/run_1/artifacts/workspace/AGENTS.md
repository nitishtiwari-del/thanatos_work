# Azure Container Apps and Java Runtimes Workshop

Three microservices that consume CPU and memory, store their statistics in PostgreSQL and are
deployed to Azure Container Apps. All three run on **Micronaut 4.8.3** (Java 17, Maven), they keep
the names, ports, URLs and wire behaviour they had when each of them used a different runtime:

| module           | port | path         | coordinates                                                         |
|------------------|------|--------------|---------------------------------------------------------------------|
| `quarkus-app`    | 8701 | `/quarkus`   | `io.containerapps.javaruntime.workshop:quarkus-app:1.0.0-SNAPSHOT`  |
| `micronaut-app`  | 8702 | `/micronaut` | `io.containerapps.javaruntime.workshop.micronaut:micronaut-app:0.1` |
| `springboot-app` | 8703 | `/springboot`| `io.containerapps.javaruntime.workshop:springboot-app:1.0.0-SNAPSHOT` |

`docs/` holds the workshop (Asciidoctor), `infrastructure/` the PostgreSQL compose file and the
schema, `scripts/` the Azure and JMeter tooling, `.github/workflows/` the CI/CD pipelines.

## Building and running

Everything builds offline against the local Maven repository:

```shell
cd <module> && mvn -o -B package -DskipTests   # target/<artifactId>-<version>.jar, run with java -jar
cd <module> && mvn -o -B test                  # needs PostgreSQL on 127.0.0.1:5432
mvn -o -B package -Dpackaging=native-image     # target/<artifactId> native executable
```

The tests and the applications need the PostgreSQL of `infrastructure/postgres.yaml` (database and
user `postgres`, password `password`) loaded with `infrastructure/db-init/initialize-databases.sql`.
The applications never touch the schema (`hbm2ddl.auto=none`); the test configurations use `update`
so a missing table does not fail a test run.

## Wire behaviour

Each application answers exactly like the runtime it was migrated from, including its defects, so
the differences between the three are deliberate. The rules live outside the resource methods:

* `<App>ErrorResponses` (an `ErrorResponseProcessor` replacing the Micronaut default) builds **all**
  the error responses of an application: the body (Spring's error attributes or error page, the
  server page of `quarkus-app`, the JSON of `micronaut-app`), the `Allow`, `Accept`, `Vary` and
  `Connection` headers, and the answer to an `OPTIONS` request.
* `SpringMvcFilter` and `JaxRsFilter` are pre-matching server filters (`@PreMatching`) translating
  the path (decoding and segment parameters), negotiating the media types on compatibility and
  rejecting what the application does not route at all.
* Conversion is registered in `TypeConverterRegistrar` beans: lenient numbers for `micronaut-app`,
  Spring's booleans and first-value-wins for `springboot-app`, `Boolean.parseBoolean` for
  `quarkus-app`, whose query parameters are bound by `QueryParameterBinder` (JAX-RS semantics:
  default when absent, `null` when empty, not found when unconvertible).
* Ports, datasources, JPA and JSON settings stay in `application.properties`/`application.yml`,
  including the id generation (`hibernate.id.db_structure_naming_strategy` and the pooled optimizer)
  that reproduces the identifiers each application used to write.

Deployment overrides the datasource with the variables `scripts/infra/azure.sh` passes:
`SPRING_DATASOURCE_*`, `QUARKUS_DATASOURCE_*` and `DATASOURCES_DEFAULT_*`.

Known differences from the original runtimes, all in framing or out of scope: the welcome page
`quarkus-app` used to generate at `/` is gone, a path with a duplicated leading slash is not
normalised, `micronaut-app` no longer answers `/micronaut//` and the `Content-Length`/
`Transfer-Encoding` of a response may differ.

## Documentation

`docs` includes the sources by tag (`tag::adoc...[]` markers in the resources, tests and
configuration files). Never drop those markers; `mvn -o -B process-resources` in `docs/` rebuilds
`docs/target/generated-docs/index.html`, which is the only output where `{project-root}` resolves.
