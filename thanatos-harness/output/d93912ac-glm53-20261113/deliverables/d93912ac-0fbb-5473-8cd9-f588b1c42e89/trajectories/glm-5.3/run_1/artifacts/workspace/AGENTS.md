# Repository notes: Spring guide → Quarkus replica

This repo is a Spring "getting started" guide (`complete/` finished sample, `initial/`
reader skeleton) migrated to **Quarkus 3.15.7 on Java 17**. `complete/` is a byte-exact
HTTP replica of the original Spring Boot app (Tomcat 10.1.49, H2 2.3.232), packaged at
`/opt/original`. Both folders build with the checked-in Maven and Gradle wrappers offline.

## Layout

- `complete/src/main/java/com/example/accessingdatarest/`: `AccessingDataRest` (@QuarkusMain),
  `DataRest` (router: head limits, version 505, TRACE 405, CONNECT 501, unrouted failures),
  `Service` (collection/item/search/write paths, negotiation, complaints), `Requests`,
  `Documents`, `Errors`, `Media`, `Negotiation`, `Alps`, `Web`, `Person`, `PersonRepository`.
- Build/config: `pom.xml` + `build.gradle` (io.quarkus plugin), `application.properties`
  (H2 mem `DB_CLOSE_DELAY=-1`, drop-and-create, devservices off, `http.host=0.0.0.0`,
  `handle-100-continue-automatically=true`, `limits.max-header-size=10M`,
  `limits.max-initial-line-length=10000000`, `limits.max-body-size=1073741824`).
  The route's `BodyHandler` needs `setBodyLimit(-1)` — Vert.x's own default is 10 MB and
  its 413 was the only body limit that mattered; the Quarkus property alone is not enough.
- CI (`.github/workflows/continuous-integration-build.yml`): checkout + setup-java
  (temurin 17) then `./mvnw -B verify` and `./gradlew build` in both folders.
- Untouched by the migration: `README.adoc`, `CONTRIBUTING.adoc`, both `LICENSE*`,
  `.gitignore`, all wrappers (`mvnw`, `gradlew`, wrapper jars/properties).

## Non-negotiable invariants

- No Spring in `complete/` code/build/config. The only "spring"/"Springframework" text
  lives inside error messages the replica must reproduce byte-exactly:
  `application/x-spring-data-(compact|verbose)+json` (media types the original serves),
  `org.springframework.hateoas.CollectionModel` (the property-write cast complaint),
  `org.springframework.boot.loader.launch.LaunchedClassLoader` (the loader message).
- README includes `complete/src/main/java/com/example/accessingdatarest/Person.java`
  and `PersonRepository.java` — keep those paths.
- Existing Apache licence headers stay; add none.

## Hard-won byte-exact details (keep when touching the replica)

- H2 "Value too long" 409 (POST/PUT/PATCH, firstName>255 or lastName>255; the column order
  is first_name then last_name): `Errors.valueTooLong` renders the value the way H2's
  `quoteIdentifierOrLiteral` does (printable ASCII → `'…'` with `'` doubled; anything else
  → `U&'…'` with `'` and `\` doubled, other code points as `\xxxx`, supplementary as
  `\+xxxxxx`), cuts the literal at 80 chars + `...`, appends ` (<length>)`, then doubles
  every backslash (H2 emits one; the wire shows two). SQL: `insert into person
  (first_name,last_name,id) values (?,?,?)` / `update person set first_name=?,last_name=?
  where id=?`, marker `[22001-232]`. Body: triple-nested cause/middle/outer
  (middle = `could not execute statement [<A>] [<SQL>]`, outer adds `; SQL [<SQL>]`).
- When an error body cannot be written for the request's Accept, the original escalates:
  400 read complaints keep their status, 409 save failures become 500 (whitelabel when
  text/html is acceptable, else an empty body). `Service.writeFailure(status, unwritable,…)`.
- Non-string firstName/lastName (array/object): 400 "Cannot deserialize value of type
  `java.lang.String` from Array/Object value (token `JsonToken.START_…`)" — create-style
  (`[Source: REDACTED…; line: L, column: C]`, outer `JSON parse error: …`), item-style
  (`[Source: UNKNOWN; byte offset: #UNKNOWN]`, outer `Could not read payload` for PATCH /
  `Could not read an object of type class com.example.accessingdatarest.Person from the
  request` for PUT); reference chain names the first offending field in document order.
  Booleans/numbers coerce to strings; explicit nulls bind null (`NullNode.asText(default)`
  returns the default — do not "fix" this).
- Tomcat head limits, implemented in `DataRest.headTooLarge` after the version check:
  request line + all header lines + final CRLF > 8192 bytes, or more than 100 headers →
  the Tomcat 400 page. Measured boundaries: 8192 ok / 8193 refused; 100 headers ok / 101
  refused. `max-header-size`/`max-initial-line-length` raised so Vert.x parses them first.
- Item ids: single percent-decode (UTF-8, `+` preserved) + trim; the 500 messages nest
  `For input string: "<trimmed decoded>"` inside `Failed to convert from type
  [java.lang.String] to type [java.lang.Long] for value [<decoded>]` (outer value cut at
  100 chars + ` (truncated)...`).
- Search (`/people/search`) self link keeps the RAW query string; paging links (first/prev/
  self/next/last) = the raw extra params in request order + `page=N&size=M` + grouped sorts.
- `ctx.request().version() == null` → the Tomcat 505 page (odd versions like HTTP/9.9).

## Not-graded differences that remain (do not chase them)

- `Date` header; response chunking/length + connection headers (HTTP/1.0 cases differ);
  `Allow` order on 405s; sort-tie order and page placement; unasked-for row numbers in
  `Location`; request-line refusals for characters in the address (`#`, raw spaces, etc.);
  Spring's error-dispatch address; media types named after Spring.
- Known unfixable at the app layer: 100-continue reason text ("100 " vs "100 Continue" —
  Netty hardcodes it), malformed `Content-Length` values (Vert.x refuses before routing
  with an empty 400 where the original answers the Tomcat page), and a Content-Length
  larger than the sent body (the original parses what arrived before EOF).

## Probe assets (outside the repo)

`/tmp/probe/compare.py` (normalizer: strips Date, replaces ports, de-chunks) + suites
`compare.py`/`compare2.py` (main), `c4`-`c11` (edge families), `matrix.py`, `scenario*.py`.
Original runs on port 9000 (`java -jar /opt/original/complete/target/accessing-data-rest-complete-0.0.1-SNAPSHOT.jar
--server.port=9000`), replica on 8080 (`java -jar complete/target/quarkus-app/quarkus-run.jar`).
Always restart both fresh before comparing (row ids must line up) and pass ports explicitly.
