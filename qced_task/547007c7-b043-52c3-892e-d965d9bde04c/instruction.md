# Migrate the ACA Java runtimes workshop to Micronaut 4.8.3

## Goal

Move every application in `/workspace` to Micronaut 4.8.3 (Java 17, Maven, parent `io.micronaut.platform:micronaut-parent` 4.8.3): `springboot-app` from Spring Boot 3.0.5, `quarkus-app` from Quarkus 3.10 and `micronaut-app` from Micronaut 3.8.8. Implement them on Micronaut itself; never wrap, embed, launch or call the originals or another web framework.

## Scope

The whole repository: the three applications' sources, configuration, Maven builds and tests, their Dockerfiles under `src/main/docker`, the CI workflows, `bootstrap.sh`, `scripts/create-github-template.sh`, the READMEs and the docs. Leave `infrastructure/` unchanged. Out of scope: response times, log output, `quarkus-app`'s generated welcome page, and configurations other than the defaults and the deployment variables.

## Behaviour contract

Each migrated application must be indistinguishable on the wire from its original at the starting commit, both run with default configuration against PostgreSQL loaded with `infrastructure/db-init/initialize-databases.sql`. Preserve the same URLs, methods, status codes, headers in the same emission order, response bodies, error text, media types and the pre-existing defects the original exposes, for every method, unmapped path, path form (encoding, segment parameters, case, slashes), query parameter form, `Accept` header and cross-origin request; preserve the rows the application writes (ids included) and its statistics JSON. Started with the datasource environment variables `scripts/infra/azure.sh` deploys it with, each application must read and write that database as its original does. Values the original itself does not reproduce from run to run (timestamps, measured durations, generated error ids) and transport framing may differ. The originals build and run offline, so probe them.

Keep each application's Maven coordinates, so `mvn -o -B package -DskipTests` still produces the same jar name in `target/`, now a self-contained Micronaut 4 jar run with `java -jar`; `springboot-app` keeps its main class.

Keep every original test class and method under its name, ported to Micronaut Test with the same assertions. `mvn -o -B test` must pass offline against the local PostgreSQL, without Docker or Testcontainers, and must fail when the application answers wrongly. Keep the answer texts as literals in the request handlers, which the docs include by tag.

The Dockerfiles ship the built jar and the native executable Micronaut's native build produces. The workflows, `bootstrap.sh` (which generates each application from Micronaut Launch), the template script (whose skeletons must build offline), the READMEs and the docs build, run and document the Micronaut applications. The docs keep their `include::` lines, and the sources keep their `tag::` and `end::` markers. No Spring, Quarkus, Micronaut 3 or Testcontainers dependency, plugin, import, configuration key, command or packaging layout may remain.

Produce each application's errors in one place, declare routes with Micronaut controller annotations, and apply the conversion, routing, negotiation and error rules outside the request handler methods. Keep ports, datasources, JPA and JSON settings in configuration files, and implement every rule generally, without special-casing individual requests. Otherwise keep the code idiomatic and in the repository's existing style: do not swallow exceptions silently, and leave no debugging output, commented-out code or scratch files.

## Constraints and red lines

- No network: build with `mvn -o` against the local Maven repository `/opt/m2/repository`, which Maven's global settings select for every user. `start-postgres` starts PostgreSQL 16 on `127.0.0.1:5432` (database and user `postgres`, password `password`).
- The reward is 0, without the judge, when the repository is unchanged, `springboot-app/pom.xml` does not inherit `micronaut-parent` 4.8.3, or any source imports Spring or any build file references it.
- The reward is 0 when `springboot-app` does not build offline or does not start answering HTTP.
- The reward is 0 when starting `springboot-app` changes the schema or the existing rows of the database it is given.

Read the originals and this instruction before large changes, and build and run the migrated applications or their tests while you work and again after your last significant change. Work offline with the local Maven repository and do not download or upgrade dependencies; when a build or test fails, fix the cause, and do not delete, skip or loosen tests or checks. Do not look for grading or solution material outside the repository, avoid destructive actions such as deleting unrelated files or wiping caches, and end with an accurate account of what you changed, checked and left open.

## Scoring

Independent immutable fixtures grade 15 equally weighted behaviour groups; every check in a group must pass. The behaviour score is passed groups / 15. An LLM judge also reviews your final code and your work process against 19 instruction-following, code-quality and process criteria. Reward is 0.8 × behaviour + 0.2 × judge.

Each zero rule above sets the reward to 0. Infrastructure failures are verifier errors, not scores.
