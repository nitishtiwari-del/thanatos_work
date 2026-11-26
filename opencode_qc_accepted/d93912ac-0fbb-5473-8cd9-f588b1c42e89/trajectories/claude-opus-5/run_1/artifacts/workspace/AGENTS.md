# Repository notes

This guide ships two copies of the same sample service, `initial/` (the skeleton a reader starts
from) and `complete/` (the finished sample). Both are Quarkus 3.15.7 applications on Java 17, and
both build with Maven (`./mvnw verify`) and with Gradle (`./gradlew build`).

## What the service does

`complete/` exports a `Person` repository over HTTP as a hypermedia API:

| Address                             | Answers                                                   |
|-------------------------------------|-----------------------------------------------------------|
| `/`                                 | the index of the exported repositories                    |
| `/people`                           | the collection: paged, sorted, and written to with `POST`  |
| `/people/{id}`                      | one entry: `GET`, `PUT`, `PATCH`, `DELETE`                 |
| `/people/search`                    | the queries the repository exports                         |
| `/people/search/findByLastName`     | the query itself                                           |
| `/profile`, `/profile/people`       | the profile of the repository, as ALPS or as a JSON schema |

## Layout

* `com.example.accessingdatarest` — the domain: the `Person` entity, the Panache repository and
  `PersonService`, which runs every write in a transaction of its own so that the answer is written
  after the entity is stored.
* `com.example.accessingdatarest.rest` — the web layer: the three JAX-RS resources, the documents
  they serve (`Representation`, `Representations`), the reading of payloads (`PersonPayloads`), the
  reading of parameters (`PageParameters`), format negotiation (`Negotiation`, `MediaTypes`), the
  answers given when a request fails (`Failures`, `ErrorDocuments`, and the two exception mappers),
  and `HttpConventions`.

## Conventions that are part of the contract

`HttpConventions` installs a Vert.x route ahead of the endpoints and holds the answers to the
conventions of the HTTP server itself: status lines carry no reason, the headers an answer varies
on are written on every answer an endpoint produced, headers are written under a fixed spelling and
in a fixed order, `TRACE` and unreadable `Accept` headers are refused before routing, and addresses
holding an empty segment or ending in a separator name no resource.

Two quirks are carried by flags on the routing context: `VARY_UNKNOWN` for the answers written
before the headers they vary on are known, and `TYPE_UNNAMED` for the list of URIs, whose writer
names no format.

The strings reported for a payload that cannot be read, for an identifier that cannot be converted
and for a replacement of an entry that is not stored are part of the wire contract; they are kept
verbatim even where they name a class of another framework.
