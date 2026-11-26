# What the reference solution does, and what the grader actually compares

This file is the author's record for the task in this directory. It is not shown to the
agent being graded. It states what the reference solution changed, how the behaviour corpus
was built and filtered, which cases were dropped and why, and which behaviours are
deliberately not compared.

## The repository and the three commits

| | commit | what it is |
|---|---|---|
| start | `7e6856dfb6cf7e049b851bc7e2ac4c9fd1411e9e` | the guide as published, on Spring Boot 3.5.8 |
| reference | `4f74b06b974fff9addb9e7d8b9d688bdc3c48046` | the same guide on Quarkus 3.15.7 — the solution `fix.patch` produces |
| preview | `cf2e7f8396e76069a9c2de4821a0984e9b948d5f` | a first, incomplete port, kept as the calibration delivery |

The fork is `Zahgon/gs-accessing-data-rest`. The preview commit is a sibling of the
reference on the same parent, so it is a genuine first attempt rather than a mutilation of
the finished one.

## What the reference solution changed

`git diff --shortstat 7e6856dfb6cf 4f74b06b974f`:

    26 files changed, 2247 insertions(+), 168 deletions(-)

26 files: 14 added, 10 modified, 2 deleted.

| | file |
|---|---|
| modified | `.github/workflows/continuous-integration-build.yml` |
| modified | `complete/build.gradle` |
| modified | `complete/pom.xml` |
| deleted | `complete/src/main/java/com/example/accessingdatarest/AccessingDataRestApplication.java` |
| added | `complete/src/main/java/com/example/accessingdatarest/AddressGuard.java` |
| added | `complete/src/main/java/com/example/accessingdatarest/Addresses.java` |
| added | `complete/src/main/java/com/example/accessingdatarest/Hal.java` |
| added | `complete/src/main/java/com/example/accessingdatarest/MediaTypes.java` |
| modified | `complete/src/main/java/com/example/accessingdatarest/Person.java` |
| modified | `complete/src/main/java/com/example/accessingdatarest/PersonRepository.java` |
| added | `complete/src/main/java/com/example/accessingdatarest/PersonResource.java` |
| added | `complete/src/main/java/com/example/accessingdatarest/Problems.java` |
| added | `complete/src/main/java/com/example/accessingdatarest/ProfileResource.java` |
| added | `complete/src/main/java/com/example/accessingdatarest/RootResource.java` |
| added | `complete/src/main/java/com/example/accessingdatarest/UnknownResourceMapper.java` |
| added | `complete/src/main/java/com/example/accessingdatarest/UnreadableIdentifierException.java` |
| added | `complete/src/main/java/com/example/accessingdatarest/UnreadableIdentifierMapper.java` |
| added | `complete/src/main/java/com/example/accessingdatarest/UnsupportedMethodMapper.java` |
| added | `complete/src/main/java/com/example/accessingdatarest/WireFormat.java` |
| added | `complete/src/main/resources/application.properties` |
| modified | `complete/src/test/java/com/example/accessingdatarest/AccessingDataRestApplicationTests.java` |
| modified | `initial/build.gradle` |
| modified | `initial/pom.xml` |
| deleted | `initial/src/main/java/com/example/accessingdatarest/AccessingDataRestApplication.java` |
| modified | `initial/src/main/resources/application.properties` |
| modified | `initial/src/test/java/com/example/accessingdatarest/AccessingDataRestApplicationTests.java` |

`solution/fix.patch` is `git diff --binary --full-index` between those two commits. It has
been applied to a fresh archive of the start commit and the result compared with an archive
of the reference commit: the trees are identical byte for byte.

### The shape of the port

Spring Data REST generates the entire HTTP surface from a repository interface. Quarkus has
no equivalent that produces the same bytes, so the reference solution writes the surface out
by hand on Quarkus REST and Hibernate ORM with Panache: `PersonResource` for the collection,
the items, the search and the method dispatch; `Hal` and `WireFormat` for the document bytes
and the serialiser defaults the old stack applied; `MediaTypes` for the negotiation table;
`Addresses` and `AddressGuard` for the address rules; `Problems` and the four mappers for the
two report shapes; `RootResource` and `ProfileResource` for the service document and the
three description documents. That is where the task's difficulty lives: every one of those
behaviours was a library default on the old stack and has to be restated deliberately on the
new one.

## Deliverables and what grades each one

| | deliverable | graded by |
|---|---|---|
| D1 | `complete/pom.xml` moved to the Quarkus 3.15.7 Maven build | all 18 groups (nothing is served if the build fails) and IF-03, IF-04 |
| D2 | `complete/build.gradle` moved to the Quarkus Gradle plugin | IF-04 |
| D3 | `complete/src/main/resources/application.properties` carrying the port, the H2 datasource and the schema strategy | all 18 groups and CQ-07 |
| D4 | `PersonResource.java` — the collection, item, search and method-dispatch surface | collection_document, item_document, item_headers, paging_parameters, sorting_parameters, creation_results, replacement_results, patch_results, removal_results, search_resource, method_dispatch; IF-01, IF-02, CQ-08, CQ-09 |
| D5 | `Hal.java` and `WireFormat.java` — the hypermedia document bytes and the serialiser defaults the old stack applied | collection_document, item_document, page_link_rendering, search_resource; CQ-06, CQ-10 |
| D6 | `MediaTypes.java` — the negotiation table, including the types that are refused and the two description types that are overridden | content_negotiation, description_documents; CQ-01 |
| D7 | `Addresses.java` and `AddressGuard.java` — literal address matching, matrix-parameter stripping, and the depth rule that chooses a report over a bare refusal | address_matching, page_link_rendering; CQ-01, CQ-02 |
| D8 | `Problems.java`, `UnknownResourceMapper.java`, `UnreadableIdentifierMapper.java`, `UnsupportedMethodMapper.java`, `UnreadableIdentifierException.java` — the two report shapes and the exception-to-response mapping | error_reports, method_dispatch, address_matching; CQ-05 |
| D9 | `ProfileResource.java` and `RootResource.java` — the service document and the three description documents | service_description, description_documents, response_envelope; IF-01 |
| D10 | `Person.java` and `PersonRepository.java` on Hibernate ORM with Panache | collection_document, item_document, creation_results; IF-02 |
| D11 | `complete/src/main/java/.../AccessingDataRestApplication.java` deleted, and no Spring artifact left in either build file | IF-03 (and the absent-migration zero in tests/config.json) |
| D12 | `initial/pom.xml`, `initial/build.gradle`, `initial/src/main/resources/application.properties`, `initial/.../AccessingDataRestApplication.java` deleted — the skeleton kept on the same dependency set and version | IF-04 |
| D13 | `.github/workflows/continuous-integration-build.yml` building and testing both folders with both build tools on Java 17, no longer delegating to the Spring-owned workflow | IF-04 |
| D14 | `complete/src/test/java/.../AccessingDataRestApplicationTests.java` kept under its present name and still exercising the application | IF-04 (both folders testable with both build tools); the grader builds with `-DskipTests`, so the class is not run by it and its name is not graded |

## How the corpus was built

`harness.py` in `.work-gs-accessing-data-rest/` generates the corpus, records an application
by raw socket, and compares two recordings under per-group aspects. Requests are sent over a
raw socket rather than through an HTTP client library so that header order, header spelling
and the exact body bytes survive to the comparison. The application is restarted once per
group, so no group can be affected by what another group wrote.

The generator emits **2350 requests** in **18 groups**, of which
**2122** are graded; the remainder are setup and teardown requests that put
the database into the state a group needs.

## The filter

A case is kept only if all of the following hold:

1. every recording of the starting application answered it;
2. two recordings of the starting application on the same architecture agree on it, under
   that group's aspects — this removes anything that is not reproducible run to run;
3. a recording of the starting application on the other processor architecture agrees as
   well — this removes anything that depends on the machine;
4. the reference solution reproduces it.

Rule 4 is what makes the task fair: a case the reference solution itself does not reproduce
is not something the instruction can reasonably demand. Rules 2 and 3 are what make it
stable. A group must keep at least 50 graded cases or the corpus is rejected.

**1878 of 2122 graded cases kept.** Dropped by reason:

| dropped | reason |
|---|---|
| 229 | the reference solution does not reproduce it |
| 14 | the starting application did not repeat itself |
| 1 | differs between architectures |

## The eighteen groups

| group | requests | graded | kept | what it covers | why a careful port still misses it |
|---|---|---|---|---|---|
| `response_envelope` | 139 | 136 | 123 | The shape of every answer on the wire: the status line, which headers are present, under which spelling, and in which order. | The starting framework writes an empty reason phrase after the status code, injects three Vary headers on most answers but suppresses them on a few, adds a clock header, and emits its headers in a fixed order unrelated to insertion. The target framework does the opposite on every count by default, and its own header map cannot carry the order. |
| `content_negotiation` | 240 | 237 | 197 | Which representation each resource agrees to produce for a requested media type, and what it answers when it will produce none. | The starting framework answers a refused type with a catalogue of what it can produce, and renders a report body only when the refused type is itself in the JSON family; the description resources echo the requested type, except for two that it overrides. None of that follows from the target framework's own negotiation, which refuses with an empty body. |
| `collection_document` | 118 | 80 | 77 | The bytes of the collection representation: which properties each row carries, in which order, and how the document is laid out. | The representation is rendered by the starting stack's own serialiser defaults: a space-padded separator before each colon, two-space indentation, a particular bracket layout, the identifier withheld from every row, and the relations in a fixed order. A hand-written serialiser reproduces the structure long before it reproduces the bytes. |
| `paging_parameters` | 112 | 84 | 82 | How the requested window of the collection is read: which rows arrive and what the window metadata says, for sound, unsound and repeated parameters. | The starting stack's window resolver silently repairs anything it cannot read, with its own defaults, its own ceiling and its own choice of which of two repeated parameters wins. Those are library defaults with no counterpart in the target stack, and an unsound value repaired differently moves every row in the answer. |
| `sorting_parameters` | 92 | 67 | 56 | The order the rows arrive in for a requested ordering, including orderings that name properties the resource will not order on. | The starting stack parses an ordering criterion with a rule of its own (a trailing token may be a direction for everything before it), drops properties it does not publish including the identifier, and leaves untouched rows whose key ties. Every part of that is library behaviour the target stack has no equivalent for. |
| `page_link_rendering` | 130 | 107 | 107 | The relations the collection offers alongside its rows, and the addresses they carry. | Which navigation relations appear depends on the starting stack's own notion of whether a window is navigable, and each address is rebuilt from the address as it was requested, keeping unrelated parameters in their original spelling and order while folding neighbouring orderings that share a direction into one parameter. |
| `item_document` | 86 | 68 | 64 | The bytes of a single entry's representation, and what is returned when the entry is not there. | An entry carries only the published properties and two relations, laid out by the starting serialiser's defaults; a missing entry answers with no body at all rather than a report, which is the opposite of what the target framework does unaided. |
| `item_headers` | 120 | 111 | 109 | What the entry resources say about themselves: the relations they advertise, the methods they admit and the patch formats they read. | The starting stack advertises relation and patch-format headers from its own repository metadata, and answers the same way whether or not the entry exists. The methods it lists, and the three patch formats, come from library defaults rather than from the resource code. |
| `creation_results` | 109 | 109 | 88 | What the collection answers when a new entry is offered to it, for payloads it accepts and payloads it refuses. | The starting stack's binder quietly ignores unknown properties, coerces mistyped ones, accepts a missing content type as JSON, and refuses a handful of shapes with a particular status; the address of the new entry is returned in a header whose presence depends on nothing the resource code states. |
| `replacement_results` | 175 | 163 | 133 | What an entry answers when it is replaced wholesale, for entries that exist and entries that do not. | Whether a replacement answers with a representation at all is decided by whether the request asked for one, and replacing an entry that is not there is reported by the persistence layer rather than as a missing address. |
| `patch_results` | 167 | 156 | 146 | What an entry answers when it is amended rather than replaced, across the amendment formats it reads. | The starting stack reads two different amendment formats on the same address, decides whether to answer with a representation from the request's preferences, and reports an amendment to an entry that is not there differently from a replacement of one. |
| `removal_results` | 96 | 71 | 66 | What an entry answers when it is removed, and what the collection looks like afterwards. | A removal answers with the representation of what was removed when the request asked for one and with nothing when it did not, and a second removal of the same entry is reported as a missing entry rather than as a conflict. |
| `search_resource` | 81 | 67 | 66 | The query resource: which rows a search returns, what the search index offers, and what the search addresses say about themselves. | The parameter is bound by the starting stack's own rules: absent means the property must be unset rather than that nothing matches, repeated values are joined into one, and the address the answer reports is the address exactly as it was requested. |
| `service_description` | 108 | 105 | 78 | The description resources: which methods they admit, what they refuse and how they report the refusal. | The description addresses are provided by the starting stack, not by the repository: they admit a different method set from every other address, refuse the rest with a status and a header list of their own, and one of them refuses an enquiry about its own methods. |
| `description_documents` | 138 | 134 | 114 | The description documents themselves: the vocabulary, the descriptor document and the schema the service publishes about its own entries. | Three different documents are generated by the starting stack from the repository's metadata, each with its own vocabulary, its own naming of the operations and its own handling of the window parameters, and which of them is returned depends on the requested type with two exceptions. |
| `address_matching` | 124 | 120 | 112 | Which addresses the service recognises at all, and whether an unrecognised one is reported or merely refused. | The starting stack matches the literal parts of an address exactly as written while decoding only the entry's own part, strips one kind of parameter from the path, and chooses between a report and a bare refusal by how deep the address is and which method asked. None of that follows from the route declarations. |
| `method_dispatch` | 110 | 106 | 79 | Which methods each address admits, what it reports when a method is not admitted, and how it treats methods the service never implements. | The admitted-method lists come from the starting stack's repository metadata and differ per address, a method the service never implements is refused with a list of everything it does implement, and one address answers a method with a failure of the entry handler rather than a refusal. |
| `error_reports` | 205 | 201 | 181 | The reports the service writes when a request cannot be served: their fields and the wording they carry. | Two different report shapes are produced by the starting stack, one describing the request and one describing the failure, each with its own field set, its own rendering of the address and messages that come from the library that failed rather than from the repository code. |

A group passes only if every kept case in it matches. The groups are independent, so a
delivery that gets the documents right but the headers wrong loses the header groups and
keeps the document groups.

## Families added when the task was hardened

Each family is appended at the end of the one group that owns it, so the identifiers the
group's earlier cases write are unchanged. No family is shared by two groups, and a group
carries at most two, which are then closely related for the reason given.

| group | family | cases | graded | kept | what the starting application does | pairing |
|---|---|---|---|---|---|---|
| `item_headers` | an unreadable statement of what the client accepts | `entry-head-unreadable-*`, `collection-head-unreadable-*`, `search-head-unreadable-*` | 42 | 42 | A `HEAD` whose `Accept` names no complete media type (`application`, `application/`, `/json`) is refused with `500` and no body, on present, missing and collection addresses. | single family |
| `page_link_rendering` | the port a client wrote in `Host` | `relations-port-*` | 39 | 39 | The port is read as a number before links are built: `example.com:08080` gives `http://example.com:8080/...`, and a port that reads as the scheme's default is left out. | single family |
| `description_documents` | equal preferences that differ in how specific they are | `descriptor-tie-*`, `vocabulary-tie-*` | 56 | 43 | When a wide type and a specific type are accepted at the same quality, the specific one decides the document, whichever is listed first. | single family |
| `replacement_results` | an unreadable identifier with an unreadable body | `replace-both-unreadable-*` | 78 | 60 | The identifier is converted before the body is read, so the conversion failure is what the client gets. | single family |
| `patch_results` | an amendment format named with a parameter | `amend-format-parameter-*`, `amend-merge-parameter-*` | 30 | 30 | `application/json-patch+json;charset=UTF-8` and the like are read as the format they name; the parameter does not change it. | Both concern how an amendment reads its content type: what format a parameterised type names, and when a type the service cannot read is refused. |
| `patch_results` | a refused format sent to a missing or unreadable address | `amend-refused-type-*` | 35 | 35 | The content type is refused before the address is resolved, so a missing or unconvertible identifier with a type the service cannot read still gets the refusal. | Paired with the parameterised format above, for the same reason. |
| `error_reports` | a refusal from a client that states no preference | `report-unstated-*` | 80 | 80 | An `Accept` holding only list separators (empty, spaces, tabs, commas) is no preference: the refused creation, replacement, amendment or lookup gets the report it would have got without the header. | single family |

## Every dropped case

Grouped by group and reason; the case identifiers are the generator's own.

### `response_envelope`

- **the reference solution does not reproduce it** (13): `response_envelope/envelope-people-1-10`, `response_envelope/envelope-people-1-9`, `response_envelope/envelope-people-10`, `response_envelope/envelope-people-9`, `response_envelope/envelope-people-search-10`, `response_envelope/envelope-people-search-9`, `response_envelope/envelope-people-search-findByLastName-name=Baggins-10`, `response_envelope/envelope-people-search-findByLastName-name=Baggins-9`, `response_envelope/envelope-profile-10`, `response_envelope/envelope-profile-9`, `response_envelope/envelope-profile-people-10`, `response_envelope/envelope-root-10`, `response_envelope/envelope-root-9`

### `content_negotiation`

- **the reference solution does not reproduce it** (40): `content_negotiation/negotiate-extra-collection-4`, `content_negotiation/negotiate-extra-description-4`, `content_negotiation/negotiate-extra-profile-4`, `content_negotiation/negotiate-extra-profile-5`, `content_negotiation/negotiate-head-description-10`, `content_negotiation/negotiate-head-profile-10`, `content_negotiation/negotiate-head-profile-12`, `content_negotiation/negotiate-head-profile-13`, `content_negotiation/negotiate-head-profile-14`, `content_negotiation/negotiate-head-profile-15`, `content_negotiation/negotiate-head-profile-9`, `content_negotiation/negotiate-people-1-10`, `content_negotiation/negotiate-people-1-14`, `content_negotiation/negotiate-people-1-21`, `content_negotiation/negotiate-people-1-9`, `content_negotiation/negotiate-people-10`, `content_negotiation/negotiate-people-14`, `content_negotiation/negotiate-people-21`, `content_negotiation/negotiate-people-9`, `content_negotiation/negotiate-people-search-10`, `content_negotiation/negotiate-people-search-14`, `content_negotiation/negotiate-people-search-21`, `content_negotiation/negotiate-people-search-9`, `content_negotiation/negotiate-people-search-findByLastName-name=Baggins-10`, `content_negotiation/negotiate-people-search-findByLastName-name=Baggins-14`, `content_negotiation/negotiate-people-search-findByLastName-name=Baggins-21`, `content_negotiation/negotiate-people-search-findByLastName-name=Baggins-9`, `content_negotiation/negotiate-profile-10`, `content_negotiation/negotiate-profile-12`, `content_negotiation/negotiate-profile-13`, `content_negotiation/negotiate-profile-14`, `content_negotiation/negotiate-profile-15`, `content_negotiation/negotiate-profile-21`, `content_negotiation/negotiate-profile-9`, `content_negotiation/negotiate-profile-people-10`, `content_negotiation/negotiate-profile-people-21`, `content_negotiation/negotiate-root-10`, `content_negotiation/negotiate-root-14`, `content_negotiation/negotiate-root-21`, `content_negotiation/negotiate-root-9`

### `collection_document`

- **the reference solution does not reproduce it** (1): `collection_document/collection-accept-10`
- **the starting application did not repeat itself** (2): `collection_document/collection-accept-14`, `collection_document/collection-accept-21`

### `paging_parameters`

- **the reference solution does not reproduce it** (2): `paging_parameters/window-15`, `paging_parameters/window-40`

### `sorting_parameters`

- **differs between architectures** (1): `sorting_parameters/order-51`
- **the reference solution does not reproduce it** (3): `sorting_parameters/order-27`, `sorting_parameters/order-39`, `sorting_parameters/order-40`
- **the starting application did not repeat itself** (7): `sorting_parameters/order-10`, `sorting_parameters/order-14`, `sorting_parameters/order-5`, `sorting_parameters/order-50`, `sorting_parameters/order-52`, `sorting_parameters/order-hal-1`, `sorting_parameters/order-json-1`

### `page_link_rendering` — nothing dropped

### `item_document`

- **the reference solution does not reproduce it** (2): `item_document/entry-accept-10`, `item_document/entry-odd-1`
- **the starting application did not repeat itself** (2): `item_document/entry-accept-14`, `item_document/entry-accept-21`

### `item_headers`

- **the reference solution does not reproduce it** (2): `item_headers/collection-head-paged`, `item_headers/collection-head-sorted`

### `creation_results`

- **the reference solution does not reproduce it** (21): `creation_results/create-accept-10`, `creation_results/create-accept-9`, `creation_results/create-array-field-accept`, `creation_results/create-array-payload-accept`, `creation_results/create-empty-string-payload-accept`, `creation_results/create-form-type-accept`, `creation_results/create-literal-null-accept`, `creation_results/create-literal-true-accept`, `creation_results/create-malformed-brace-accept`, `creation_results/create-malformed-comma-accept`, `creation_results/create-malformed-quote-accept`, `creation_results/create-nested-object-accept`, `creation_results/create-not-json-accept`, `creation_results/create-number-payload-accept`, `creation_results/create-octet-type-accept`, `creation_results/create-string-id`, `creation_results/create-string-id-accept`, `creation_results/create-string-payload-accept`, `creation_results/create-text-type-accept`, `creation_results/create-trailing-comma-accept`, `creation_results/create-xml-type-accept`

### `replacement_results`

- **the reference solution does not reproduce it** (30): `replacement_results/replace-both-unreadable-1p5-array`, `replacement_results/replace-both-unreadable-1p5-brace`, `replacement_results/replace-both-unreadable-1p5-bracket`, `replacement_results/replace-both-unreadable-1p5-empty`, `replacement_results/replace-both-unreadable-1p5-literal-null`, `replacement_results/replace-both-unreadable-1p5-malformed`, `replacement_results/replace-both-unreadable-1p5-nan`, `replacement_results/replace-both-unreadable-1p5-nested`, `replacement_results/replace-both-unreadable-1p5-notjson`, `replacement_results/replace-both-unreadable-1p5-number`, `replacement_results/replace-both-unreadable-1p5-string`, `replacement_results/replace-both-unreadable-1p5-trailing-comma`, `replacement_results/replace-both-unreadable-accept-array`, `replacement_results/replace-both-unreadable-accept-empty`, `replacement_results/replace-both-unreadable-accept-malformed`, `replacement_results/replace-both-unreadable-accept-notjson`, `replacement_results/replace-both-unreadable-accept-number`, `replacement_results/replace-both-unreadable-accept-string`, `replacement_results/replace-missing-0`, `replacement_results/replace-missing-accept-0`, `replacement_results/replace-missing-accept-1`, `replacement_results/replace-missing-accept-1000`, `replacement_results/replace-missing-accept-11`, `replacement_results/replace-missing-accept-77`, `replacement_results/replace-missing-accept-777`, `replacement_results/replace-negotiated-10`, `replacement_results/replace-negotiated-9`, `replacement_results/replace-removed-accept`, `replacement_results/replace-shape-nested`, `replacement_results/replace-shape-nested-accept`

### `patch_results`

- **the reference solution does not reproduce it** (10): `patch_results/amend-negotiated-10`, `patch_results/amend-negotiated-9`, `patch_results/amend-ops-copy`, `patch_results/amend-ops-copy-accept`, `patch_results/amend-ops-identifier-path-accept`, `patch_results/amend-ops-move`, `patch_results/amend-ops-move-accept`, `patch_results/amend-ops-test-ok-accept`, `patch_results/amend-ops-unknown-path-accept`, `patch_results/amend-shape-nested`

### `removal_results`

- **the reference solution does not reproduce it** (5): `removal_results/remove-negotiated-5`, `removal_results/remove-negotiated-6`, `removal_results/remove-negotiated-7`, `removal_results/remove-negotiated-8`, `removal_results/remove-negotiated-9`

### `search_resource`

- **the reference solution does not reproduce it** (1): `search_resource/query-matrix`

### `service_description`

- **the reference solution does not reproduce it** (27): `service_description/describe-10`, `service_description/describe-12`, `service_description/describe-13`, `service_description/describe-14`, `service_description/describe-15`, `service_description/describe-21`, `service_description/describe-9`, `service_description/describe-head-xml`, `service_description/describe-people-10`, `service_description/describe-people-21`, `service_description/describe-people-options-alps`, `service_description/refuse-delete-description-2`, `service_description/refuse-delete-description-3`, `service_description/refuse-delete-profile-2`, `service_description/refuse-delete-profile-3`, `service_description/refuse-patch-description-2`, `service_description/refuse-patch-description-3`, `service_description/refuse-patch-profile-2`, `service_description/refuse-patch-profile-3`, `service_description/refuse-post-description-2`, `service_description/refuse-post-description-3`, `service_description/refuse-post-profile-2`, `service_description/refuse-post-profile-3`, `service_description/refuse-put-description-2`, `service_description/refuse-put-description-3`, `service_description/refuse-put-profile-2`, `service_description/refuse-put-profile-3`

### `description_documents`

- **the reference solution does not reproduce it** (17): `description_documents/descriptor-extra-3`, `description_documents/descriptor-tie-5-0`, `description_documents/vocabulary-10`, `description_documents/vocabulary-9`, `description_documents/vocabulary-extra-9`, `description_documents/vocabulary-tie-0-0`, `description_documents/vocabulary-tie-0-1`, `description_documents/vocabulary-tie-1-0`, `description_documents/vocabulary-tie-1-1`, `description_documents/vocabulary-tie-2-0`, `description_documents/vocabulary-tie-2-1`, `description_documents/vocabulary-tie-3-0`, `description_documents/vocabulary-tie-3-1`, `description_documents/vocabulary-tie-4-0`, `description_documents/vocabulary-tie-4-1`, `description_documents/vocabulary-tie-5-2`, `description_documents/vocabulary-tie-5-3`
- **the starting application did not repeat itself** (3): `description_documents/descriptor-21`, `description_documents/vocabulary-14`, `description_documents/vocabulary-21`

### `address_matching`

- **the reference solution does not reproduce it** (8): `address_matching/address-49`, `address_matching/address-7`, `address_matching/address-xml-0`, `address_matching/address-xml-1`, `address_matching/address-xml-2`, `address_matching/address-xml-3`, `address_matching/address-xml-5`, `address_matching/address-xml-6`

### `method_dispatch`

- **the reference solution does not reproduce it** (27): `method_dispatch/get-lower`, `method_dispatch/link-verb`, `method_dispatch/mkcol-verb`, `method_dispatch/post-lower`, `method_dispatch/propfind-verb`, `method_dispatch/search-verb`, `method_dispatch/trace-people~56`, `method_dispatch/trace-pets`, `method_dispatch/unknown-verb-lower-people`, `method_dispatch/unknown-verb-lower-people-1`, `method_dispatch/unknown-verb-lower-people-999`, `method_dispatch/unknown-verb-lower-people-search`, `method_dispatch/unknown-verb-lower-people-search-findByLastName`, `method_dispatch/unknown-verb-lower-people-search-findByLastName-name-Baggins`, `method_dispatch/unknown-verb-lower-profile`, `method_dispatch/unknown-verb-lower-profile-people`, `method_dispatch/unknown-verb-lower-root`, `method_dispatch/unknown-verb-people`, `method_dispatch/unknown-verb-people-1`, `method_dispatch/unknown-verb-people-999`, `method_dispatch/unknown-verb-people-search`, `method_dispatch/unknown-verb-people-search-findByLastName`, `method_dispatch/unknown-verb-people-search-findByLastName-name-Baggins`, `method_dispatch/unknown-verb-profile`, `method_dispatch/unknown-verb-profile-people`, `method_dispatch/unknown-verb-root`, `method_dispatch/unlink-verb`

### `error_reports`

- **the reference solution does not reproduce it** (20): `error_reports/report-amend-array`, `error_reports/report-amend-literal-null`, `error_reports/report-amend-literal-true`, `error_reports/report-amend-not-json`, `error_reports/report-amend-number`, `error_reports/report-amend-string`, `error_reports/report-create-control-char`, `error_reports/report-create-not-json`, `error_reports/report-ops-missing-op`, `error_reports/report-ops-missing-path`, `error_reports/report-ops-object`, `error_reports/report-ops-test-fails`, `error_reports/report-ops-unknown-op`, `error_reports/report-replace-array`, `error_reports/report-replace-literal-null`, `error_reports/report-replace-literal-true`, `error_reports/report-replace-not-json`, `error_reports/report-replace-number`, `error_reports/report-replace-string`, `error_reports/report-unknown-verb`

## Behaviours deliberately not compared

Each of these is named in `instruction.md` under "What is not compared", so the agent is
told before it starts. The first five are normalised away by the comparator rather than
dropped, so the rest of each such answer is still graded. The sixth is removed by the
gold-agreement filter, which keeps no case the reference solution does not reproduce. The
last two are absent from the kept corpus altogether: no kept case carries the old stack's
error-dispatch address or a media type named after the old project.

| not compared | why |
|---|---|
| the `Date` header | a clock reading; it differs between two runs of the same application. |
| whether a body arrives chunked or with a length, and the connection headers that go with that choice | framing is chosen by the HTTP server, not by the application, and the two stacks' servers choose differently for the same body. |
| the order of the methods listed in an `Allow` header on a 405 | the old stack builds that list from an unordered set, so its order is not stable even within one run. The *membership* of the list is still compared. |
| the relative order of entries that tie on the field a request asked to sort by | the sort is not stable in the old stack, so tied rows may arrive in either order. Rows that do not tie are still compared in order. |
| the row number a newly written entry is given when the request did not name it, wherever that number appears in a `Location` header | the number is handed out in write order, so it reports how many rows preceded the request rather than anything the application decided. A number the *request itself* named is still compared, so pointing at the wrong row is still a difference. |
| a request whose request line the HTTP server itself refuses, because it carries a character the server will not read in an address, so the refusal is written by the server before any routing happens | the two stacks' HTTP servers refuse different characters and word their own refusal differently, so the gold-agreement filter drops such a case instead of normalising it. A method the service merely does not implement is *not* of this kind: it is answered and is compared, whichever layer answers it. |
| the Spring framework's own internal error-dispatch address | it is an implementation detail of the old stack's error plumbing and has no counterpart. |
| media types whose names carry the Spring project's name | the instruction forbids leaving any trace of the old project, so a faithful migration cannot answer under them; grading them would contradict the instruction. |

## The absent-migration zero

`tests/config.json` scores the whole delivery zero, before any group is considered, if
`complete/` has no build file naming `io.quarkus`, has no Java source, does not build, or
ships a jar that hands the work back to the old stack. The last check scans the built
artifact's entry list for the old stack's own class roots and for nested jars matching its
artifact names; it is worded so that Quarkus's own `quarkus-spring-*` compatibility
extensions do not trigger it, because using them is a legitimate way to do the port.

## Not graded by the behaviour corpus

`initial/`, the Gradle builds and the continuous-integration workflow are not exercised by
the behaviour corpus — only `complete/` is built and run. They are graded by the judged
criterion IF-04, which reads the delivered diff.
