# Repository notes

A "getting started" guide with two project folders built the same way: `complete/` is the finished
sample, `initial/` the reader's skeleton. Both build with Maven and with Gradle; the wrappers in
each folder are the ones to use.

## The sample

`complete/` is a Quarkus 3.15.7 service on Java 17 that exports a `people` repository over HTTP as
hypermedia. It answers the same way the Spring Data REST version of this guide did, down to the
status lines, the header order and the body bytes, so anything that changes a response has to be
checked against that.

* `PeopleResource`, `RootResource`, `ProfileResource` — the resources, one per address family.
* `PersonRepresentations`, `ProfileRepresentations`, `Hal` — the hypermedia documents.
* `RepresentationNegotiator`, `RepresentationType` — which representation a request is answered
  with, and the media type echoed back.
* `PersonPayloads`, `JsonPatch` — reading what a client writes.
* `ExceptionMappers`, `ErrorPayload`, `ErrorRepresentations` — the failure reports.
* `RequestGateFilter`, `ResponseWireFilter` — what the HTTP layer itself decides: cross-origin
  requests, addresses with an empty segment, the header order and the empty reason phrase.

## Things that are easy to get wrong

* **The status line carries no reason phrase.** `ResponseWireFilter` clears it; without that the
  HTTP layer writes `HTTP/1.1 200 OK` instead of `HTTP/1.1 200 `.
* **Header order is part of the answer.** `ResponseWireFilter.ORDER` writes the headers it owns
  onto the HTTP response itself, because a JAX-RS response holds them in a sorted map.
* **Representations are indented** with the JSON library's own pretty printer and written as
  bytes, which is what escapes a character outside the basic multilingual plane.
* **Failure reports come in two shapes**: the one naming the status and the path, and the one
  describing the exception. A resource the repository could hold but does not is answered with a
  bare status and no body at all.
* **The JSON library and the database versions are pinned** in both build files: their messages
  appear verbatim in failure reports.
* **Column names are snake case**, set through `quarkus.hibernate-orm.physical-naming-strategy`,
  because a database error report quotes them.

## Building and running

```
cd complete && ./mvnw -B verify      # the runnable jar lands in target/, under the project name
cd complete && ./gradlew build
java -jar complete/target/accessing-data-rest-complete-0.0.1-SNAPSHOT.jar
```

`initial/` carries the same dependencies and no sample code; it is the starting point the guide
walks the reader through.
