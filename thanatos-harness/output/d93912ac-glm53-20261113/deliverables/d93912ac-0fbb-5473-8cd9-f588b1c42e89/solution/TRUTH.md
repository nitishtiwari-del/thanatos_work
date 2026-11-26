# What the reference solution does, and what the grader actually compares

This file is the author's record for the task in this directory. It is not shown to the
agent being graded. It states what the reference solution changed, how the behaviour corpus
was built and filtered, which cases were dropped and why, and which behaviours are
deliberately not compared.

## The repository and the three commits

| | commit | what it is |
|---|---|---|
| start | `7e6856dfb6cf7e049b851bc7e2ac4c9fd1411e9e` | the guide as published, on Spring Boot 3.5.8 |
| reference | `4f74b06b974fff9addb9e7d8b9d688bdc3c48046` | the same guide on Quarkus 3.15.7, before the additions in "Additions that restore a measured behaviour" below |
| preview | `cf2e7f8396e76069a9c2de4821a0984e9b948d5f` | a first, incomplete port, kept as the calibration delivery |

The fork is `Zahgon/gs-accessing-data-rest`. The preview commit is a sibling of the
reference on the same parent, so it is a genuine first attempt rather than a mutilation of
the finished one.

## What the reference solution changed

The start commit `7e6856dfb6cf` against the reference tree `solution/fix.patch` produces:

    27 files changed, 2509 insertions(+), 168 deletions(-)

27 files: 15 added, 10 modified, 2 deleted.

| | file |
|---|---|
| modified | `.github/workflows/continuous-integration-build.yml` |
| modified | `complete/build.gradle` |
| modified | `complete/pom.xml` |
| deleted | `complete/src/main/java/com/example/accessingdatarest/AccessingDataRestApplication.java` |
| added | `complete/src/main/java/com/example/accessingdatarest/AddressGuard.java` |
| added | `complete/src/main/java/com/example/accessingdatarest/Addresses.java` |
| added | `complete/src/main/java/com/example/accessingdatarest/Conditions.java` |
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

`solution/fix.patch` is `git diff --binary` from the start commit to the reference tree —
commit `4f74b06b974f` plus the additions recorded under "Additions that restore a measured
behaviour". It has been applied to a fresh archive of the start commit and the result
compared with the reference tree: they are identical byte for byte.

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
| D4 | `PersonResource.java` — the collection, item, search and method-dispatch surface | collection_document, item_document, item_headers, paging_parameters, sorting_parameters, creation_results, replacement_results, patch_results, removal_results, search_resource, method_dispatch; IF-01, IF-02, CQ-08 |
| D5 | `Hal.java` and `WireFormat.java` — the hypermedia document bytes and the serialiser defaults the old stack applied | collection_document, item_document, page_link_rendering, search_resource; CQ-06 |
| D6 | `MediaTypes.java` — the negotiation table, including the types that are refused and the two description types that are overridden | content_negotiation, description_documents; CQ-01 |
| D7 | `Addresses.java` and `AddressGuard.java` — literal address matching, matrix-parameter stripping, and the depth rule that chooses a report over a bare refusal | address_matching, page_link_rendering; CQ-01, CQ-02 |
| D8 | `Problems.java`, `UnknownResourceMapper.java`, `UnreadableIdentifierMapper.java`, `UnsupportedMethodMapper.java`, `UnreadableIdentifierException.java` — the two report shapes and the exception-to-response mapping | error_reports, method_dispatch, address_matching; CQ-05 |
| D9 | `ProfileResource.java` and `RootResource.java` — the service document and the three description documents | service_description, description_documents, response_envelope; IF-01 |
| D10 | `Person.java` and `PersonRepository.java` on Hibernate ORM with Panache | collection_document, item_document, creation_results; IF-02 |
| D11 | `complete/src/main/java/.../AccessingDataRestApplication.java` deleted, and no Spring artifact left in either build file | IF-03 (and the absent-migration zero in tests/config.json) |
| D12 | `initial/pom.xml`, `initial/build.gradle`, `initial/src/main/resources/application.properties`, `initial/.../AccessingDataRestApplication.java` deleted — the skeleton kept on the same dependency set and version | IF-04 |
| D13 | `.github/workflows/continuous-integration-build.yml` building and testing both folders with both build tools on Java 17, no longer delegating to the Spring-owned workflow | IF-04 |
| D14 | `complete/src/test/java/.../AccessingDataRestApplicationTests.java` kept under its present name and still exercising the application | IF-04 (both folders testable with both build tools); the grader builds with `-Dmaven.test.skip=true`, so the class is neither compiled nor run by it and its name and content are not graded |

## How the corpus was built

`harness.py` in `.work-gs-accessing-data-rest/` generates the corpus, records an application
by raw socket, and compares two recordings under per-group aspects. Requests are sent over a
raw socket rather than through an HTTP client library so that header order, header spelling
and the exact body bytes survive to the comparison. The application is restarted once per
group, so no group can be affected by what another group wrote.

The generator emits **2732 requests** in **18 groups**, of which
**2492** are graded; the remainder are setup and teardown requests that put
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

**2280 of 2492 graded cases kept.** Dropped by reason:

| dropped | reason |
|---|---|
| 193 | the reference solution does not reproduce it |
| 15 | the starting application did not repeat itself |
| 2 | differs between architectures |
| 2 | the reference solution did not repeat itself |

## The eighteen groups

| group | requests | graded | kept | what it covers | why a careful port still misses it |
|---|---|---|---|---|---|
| `response_envelope` | 139 | 136 | 123 | The shape of every answer on the wire: the status line, which headers are present, under which spelling, and in which order. | The starting framework writes an empty reason phrase after the status code, injects three Vary headers on most answers but suppresses them on a few, adds a clock header, and emits its headers in a fixed order unrelated to insertion. The target framework does the opposite on every count by default, and its own header map cannot carry the order. |
| `content_negotiation` | 280 | 277 | 233 | Which representation each resource agrees to produce for a requested media type, and what it answers when it will produce none. | The starting framework answers a refused type with a catalogue of what it can produce, and renders a report body only when the refused type is itself in the JSON family; the description resources echo the requested type, except for two that it overrides. None of that follows from the target framework's own negotiation, which refuses with an empty body. |
| `collection_document` | 148 | 110 | 106 | The bytes of the collection representation: which properties each row carries, in which order, and how the document is laid out. | The representation is rendered by the starting stack's own serialiser defaults: a space-padded separator before each colon, two-space indentation, a particular bracket layout, the identifier withheld from every row, and the relations in a fixed order. A hand-written serialiser reproduces the structure long before it reproduces the bytes. |
| `paging_parameters` | 162 | 134 | 132 | How the requested window of the collection is read: which rows arrive and what the window metadata says, for sound, unsound and repeated parameters. | The starting stack's window resolver silently repairs anything it cannot read, with its own defaults, its own ceiling and its own choice of which of two repeated parameters wins. Those are library defaults with no counterpart in the target stack, and an unsound value repaired differently moves every row in the answer. |
| `sorting_parameters` | 152 | 115 | 104 | The order the rows arrive in for a requested ordering, including orderings that name properties the resource will not order on. | The starting stack parses an ordering criterion with a rule of its own (a trailing token may be a direction for everything before it), drops properties it does not publish including the identifier, and leaves untouched rows whose key ties. Every part of that is library behaviour the target stack has no equivalent for. |
| `page_link_rendering` | 130 | 107 | 107 | The relations the collection offers alongside its rows, and the addresses they carry. | Which navigation relations appear depends on the starting stack's own notion of whether a window is navigable, and each address is rebuilt from the address as it was requested, keeping unrelated parameters in their original spelling and order while folding neighbouring orderings that share a direction into one parameter. |
| `item_document` | 132 | 114 | 110 | The bytes of a single entry's representation, and what is returned when the entry is not there. | An entry carries only the published properties and two relations, laid out by the starting serialiser's defaults; a missing entry answers with no body at all rather than a report, which is the opposite of what the target framework does unaided. |
| `item_headers` | 120 | 111 | 109 | What the entry resources say about themselves: the relations they advertise, the methods they admit and the patch formats they read. | The starting stack advertises relation and patch-format headers from its own repository metadata, and answers the same way whether or not the entry exists. The methods it lists, and the three patch formats, come from library defaults rather than from the resource code. |
| `creation_results` | 133 | 133 | 123 | What the collection answers when a new entry is offered to it, for payloads it accepts and payloads it refuses. | The starting stack's binder quietly ignores unknown properties, coerces mistyped ones, accepts a missing content type as JSON, and refuses a handful of shapes with a particular status; the address of the new entry is returned in a header whose presence depends on nothing the resource code states. |
| `replacement_results` | 225 | 213 | 197 | What an entry answers when it is replaced wholesale, for entries that exist and entries that do not. | Whether a replacement answers with a representation at all is decided by whether the request asked for one, and replacing an entry that is not there is reported by the persistence layer rather than as a missing address. |
| `patch_results` | 167 | 156 | 149 | What an entry answers when it is amended rather than replaced, across the amendment formats it reads. | The starting stack reads two different amendment formats on the same address, decides whether to answer with a representation from the request's preferences, and reports an amendment to an entry that is not there differently from a replacement of one. |
| `removal_results` | 136 | 111 | 110 | What an entry answers when it is removed, and what the collection looks like afterwards. | A removal answers with the representation of what was removed when the request asked for one and with nothing when it did not, and a second removal of the same entry is reported as a missing entry rather than as a conflict. |
| `search_resource` | 81 | 67 | 66 | The query resource: which rows a search returns, what the search index offers, and what the search addresses say about themselves. | The parameter is bound by the starting stack's own rules: absent means the property must be unset rather than that nothing matches, repeated values are joined into one, and the address the answer reports is the address exactly as it was requested. |
| `service_description` | 150 | 147 | 125 | The description resources: which methods they admit, what they refuse and how they report the refusal. | The description addresses are provided by the starting stack, not by the repository: they admit a different method set from every other address, refuse the rest with a status and a header list of their own, and one of them refuses an enquiry about its own methods. |
| `description_documents` | 138 | 134 | 114 | The description documents themselves: the vocabulary, the descriptor document and the schema the service publishes about its own entries. | Three different documents are generated by the starting stack from the repository's metadata, each with its own vocabulary, its own naming of the operations and its own handling of the window parameters, and which of them is returned depends on the requested type with two exceptions. |
| `address_matching` | 124 | 120 | 112 | Which addresses the service recognises at all, and whether an unrecognised one is reported or merely refused. | The starting stack matches the literal parts of an address exactly as written while decoding only the entry's own part, strips one kind of parameter from the path, and chooses between a report and a bare refusal by how deep the address is and which method asked. None of that follows from the route declarations. |
| `method_dispatch` | 110 | 106 | 79 | Which methods each address admits, what it reports when a method is not admitted, and how it treats methods the service never implements. | The admitted-method lists come from the starting stack's repository metadata and differ per address, a method the service never implements is refused with a list of everything it does implement, and one address answers a method with a failure of the entry handler rather than a refusal. |
| `error_reports` | 205 | 201 | 181 | The reports the service writes when a request cannot be served: their fields and the wording they carry. | Two different report shapes are produced by the starting stack, one describing the request and one describing the failure, each with its own field set, its own rendering of the address and messages that come from the library that failed rather than from the repository code. |

A group passes only if every kept case in it matches. The groups are independent, so a
delivery that gets the documents right but the headers wrong loses the header groups and
keeps the document groups.

## Families added when the task was hardened

Each family is appended at the end of the one group that owns it, so the identifiers the
group's earlier cases write are unchanged. No family is shared by two groups, and where a
group carries more than one they are closely related for the reason given.

| group | family | cases | graded | kept | what the starting application does | pairing |
|---|---|---|---|---|---|---|
| `item_headers` | an unreadable statement of what the client accepts | `entry-head-unreadable-*`, `collection-head-unreadable-*`, `search-head-unreadable-*` | 42 | 42 | A `HEAD` whose `Accept` names no complete media type (`application`, `application/`, `/json`) is refused with `500` and no body, on present, missing and collection addresses. | single family |
| `page_link_rendering` | the port a client wrote in `Host` | `relations-port-*` | 39 | 39 | The port is read as a number before links are built: `example.com:08080` gives `http://example.com:8080/...`, and a port that reads as the scheme's default is left out. | single family |
| `description_documents` | equal preferences that differ in how specific they are | `descriptor-tie-*`, `vocabulary-tie-*` | 56 | 43 | When a wide type and a specific type are accepted at the same quality, the specific one decides the document, whichever is listed first. | single family |
| `replacement_results` | an unreadable identifier with an unreadable body | `replace-both-unreadable-*` | 78 | 66 | The identifier is converted before the body is read, so the conversion failure is what the client gets. | single family |
| `patch_results` | an amendment format named with a parameter | `amend-format-parameter-*`, `amend-merge-parameter-*` | 30 | 30 | `application/json-patch+json;charset=UTF-8` and the like are read as the format they name; the parameter does not change it. | Both concern how an amendment reads its content type: what format a parameterised type names, and when a type the service cannot read is refused. |
| `patch_results` | a refused format sent to a missing or unreadable address | `amend-refused-type-*` | 35 | 35 | The content type is refused before the address is resolved, so a missing or unconvertible identifier with a type the service cannot read still gets the refusal. | Paired with the parameterised format above, for the same reason. |
| `error_reports` | a refusal from a client that states no preference | `report-unstated-*` | 80 | 80 | An `Accept` holding only list separators (empty, spaces, tabs, commas) is no preference: the refused creation, replacement, amendment or lookup gets the report it would have got without the header. | single family |
| `paging_parameters` | a semicolon written inside the query | `window-semicolon-*`, `window-semicolon-hal-*` | 50 | 48 | The query is divided by `&` and by nothing else, so a semicolon falls inside a value: `?page=1;size=5` asks for no window and the default window is served. | single family |
| `collection_document` | a blank entry inside the statement of preference | `collection-blank-entry-*` | 14 | 14 | An entry that names no type states nothing, so `application/hal+json, , application/json` is read as the two types around the blank. | Both concern how the statement of what a client accepts is read: an entry that states nothing, and a weight that cannot be read. |
| `collection_document` | a weight that is not a number between zero and one | `collection-unreadable-quality-*` | 16 | 15 | A `q` that does not read as a number leaves the whole statement unreadable, and the answer is a bare `500` with no body and no content type — the refusal itself cannot be negotiated. | Paired with the blank entry above, for the same reason. |
| `creation_results` | a content type that names a family rather than a format | `create-family-type-*`, `create-family-type-hal-*` | 16 | 10 | `*/*` or `application/*` describes no payload: the creation fails with `500` and `Content-Type cannot contain wildcard type '*'` as the reported message. | Both concern what the declared content type of an offered entry is read as: a type that names no format, and a declaration that is blank. |
| `creation_results` | a blank content type | `create-blank-type-*`, `create-blank-type-hal-*` | 8 | 8 | A `Content-Type` that is empty or only whitespace is read as no declaration at all, which is accepted as JSON exactly as sending no header is. | Paired with the family type above, for the same reason. |
| `replacement_results` | an unreadable content type with an unreadable identifier | `replace-type-before-id-*`, `replace-type-before-id-hal-*` | 32 | 32 | The declared content type is read before the identifier in the address, so a replacement that states both unreadably is refused about the payload, not about the address. | Paired with the unreadable identifier and body above: both fix the order in which a replacement reads the parts of the request. |
| `replacement_results` | a replacement addressed to the identifier no entry carries yet | `replace-unsaved-*`, `replace-unsaved-hal-*`, `replace-unsaved-json-*` | 18 | 18 | An entry carries no identifier until the collection gives it one, so `PUT /people/0` (and `-0`, `00`, `0000`) names no entry: a new entry is created, answered `201` with the address of the generated identifier, while every other absent identifier is a `409`. | single family |
| `removal_results` | a condition on a removal | `remove-conditional-absent-*`, `remove-conditional-unreadable-*` | 16 | 16 | Whether the entry is there is settled before the condition is read, so `If-Match` on an address naming nothing is a `404` and on an unreadable identifier a `400`. | Both concern the order in which a removal reads the request: when the condition is read, and when the representation of what went is rendered. |
| `removal_results` | a removal whose caller accepts nothing the collection writes | `remove-unwritable-*`, `remove-unwritable-again-*` | 24 | 24 | The entry is removed first and the courtesy representation negotiated after, so the answer is `406` and the entry is gone: removing it again is a `404`. | Paired with the condition above, for the same reason. |
| `item_document` | an entry that is not there, asked for in a type it could not be written in | `entry-absent-unwritable-*`, `entry-absent-unwritable-plain-*` | 28 | 28 | Whether the entry is there is settled before what it could be rendered as, so a missing entry is a bare `404` whatever the caller accepts. | The two families read different parts of the same request: the address, and the statement of what the caller accepts. |
| `item_document` | an entry asked for under a statement of preference that cannot be read | `entry-blank-preference-*`, `entry-unreadable-preference-*` | 18 | 18 | A statement opening with a blank entry states nothing there and the entry is served; a weight outside zero to one leaves the statement unreadable and the answer is a bare `500`. | Paired with the missing entry above, for the same reason. |
| `content_negotiation` | what is said about a type beyond its name | `negotiate-parameters-*`, `negotiate-parameters-entry-*` | 40 | 36 | A parameter's name is lower-cased, space around it is dropped, quoting around its value is not part of the value, the last of a repeated parameter stands, one with no value is dropped, and one with an empty value leaves the statement unreadable. | single family |
| `service_description` | what is said about a type beyond its name, asked of the description | `describe-parameters-*`, `describe-parameters-people-*`, `describe-parameters-head-*` | 42 | 39 | The description addresses read a parameterised type by the same rules as every other address, and echo the type they were asked for. | single family |
| `sorting_parameters` | an ordering that ignores letter case | `sort-ignorecase-*`, `sort-ignorecase-json-*` | 48 | 48 | A statement whose last element is exactly `ignorecase` (in any letter case) orders its properties without regard to letter case; `ignorecase` anywhere else, padded with a space, or alone orders nothing differently. Rows that tie once letter case is ignored are settled as ties, and every case asks for the whole collection in one page so no such row changes pages. | single family; the comparator's tie key follows the same rule |

## Additions that restore a measured behaviour

Each section below is one addition to the reference solution beyond the reference commit.
Every one restores a behaviour of the starting application that was measured on it before
anything was written: recorded twice on this architecture, reproduced by the new reference
solution three times over the whole corpus, and kept by the same gold-agreement filter as
every other case. Each is a documented bundle addition reproducing old-app behaviour,
approved by the user on 2026-11-01.

No addition keys on a path, an identifier, a header spelling or a value a case happens to
carry: each states the general rule the starting application follows, in one place.

### S1 - A report of a failure is written in the type the caller most prefers
Measured on the starting application: Every refusal, conflict, unreadable payload and failure — `400`, `404`, `405`, `406`, `409`, `500` — is rendered in the first of `application/json`, `application/hal+json`, `application/vnd.hal+json` the request accepts, with `application/json` leading, so a caller stating `application/hal+json` is answered in it and one stating nothing is answered in JSON.
Where it lives: `MediaTypes.REPORTS` and `MediaTypes.chooseForReport`, called from `Problems.reported`, `Problems.failed` and `Problems.noSuchAddress`; every report site in `PersonResource`, `AddressGuard`, `UnknownResourceMapper`, `UnsupportedMethodMapper`, `UnreadableIdentifierMapper` and `ProfileResource` passes the stated `Accept` to them.
Drift: rendering every report in `application/json` whatever was asked for.

### S2 - A replacement reads the declared content type before the address
Measured on the starting application: `PUT /people/abc` with a content type the service cannot read is `400` about the payload, not `500` about the identifier: the body converter is chosen before the identifier is parsed.
Where it lives: `PersonResource.replace` calls `refuseUnreadable(contentType)` before `identifier(id)`.
Drift: parsing the identifier first, which turns the answer into a `500`.

### S3 - The identifier no entry carries yet names no entry
Measured on the starting application: `PUT /people/0` — and `-0`, `00`, `0000`, `-000` — creates a new entry and answers `201` with the address of the generated identifier, plus the representation when the request asked for one. Every other absent identifier is the persistence layer's `409`.
Where it lives: the branch in `PersonResource.replace` that compares the identifier the address names with the one a person carries before it is first written (read from the new, unwritten `Person` itself, not written down as a number), persists the parsed entry and answers `created` for it.
Drift: answering `409` or `204` for every absent identifier alike.

### S4 - A write carrying a condition always fails, with the condition echoed as the tag
Measured on the starting application: The entry carries no version, so `If-Match` can never be met: the answer is `412` with an empty body and an `ETag` built from the stated value by stripping every trailing quote, then every leading quote, and wrapping what is left in one pair — `W/"1"` comes back as `"W/"1"`. A replacement reads it after the payload, a removal and an amendment after the entry is looked up.
Where it lives: `Conditions.unmet`, called from `PersonResource.replace`, `amend` and `delete` at the point each reads it.
Drift: ignoring the condition (and answering `204`), or echoing the value unchanged, or reading the condition before the entry is looked up.

### S5 - The query is divided by `&` and by nothing else
Measured on the starting application: Each piece is unescaped once, `+` means a space, and the value is read as written: `?page=1;size=5`, `?page=+1`, `?page=%201` and `?size=5%20` all ask for no window, so the default window is served.
Where it lives: `PersonResource.asked` and `unescaped`, which `sortCriteria`, `firstValue` and `wholeValue` read through; `number` no longer trims what it is given.
Drift: letting the container's own parameter map read `;` as a separator, or trimming the value before reading it.

### S6 - A weight that is not a number between zero and one leaves the statement unreadable
Measured on the starting application: `application/hal+json;q=abc`, `;q=2.0`, `;q=-1` and the like are not a statement of preference at all: the answer is a bare `500` with no body and no content type, because the refusal itself cannot be negotiated. `.5`, `+1`, `1e0` and `0.5000000` are all sound.
Where it lives: `MediaTypes.Accepted.weight`, which returns no weight outside zero to one and so makes the entry unreadable, which `MediaTypes.readable` reports to `WireFormat`.
Drift: falling back to a weight of one on an unparseable value, which answers `200`.

### S7 - A statement ending in `ignorecase` orders without regard to letter case
Measured on the starting application (recorded twice on arm64 and once on amd64, identical): `?sort=firstName,ignorecase`, `?sort=lastName,desc,IGNORECASE` and every statement whose last element is exactly that word order the named properties case-insensitively; `?sort=firstName,ignorecase,desc`, `?sort=firstName,%20ignorecase`, `?sort=ignorecase` and `?sort=firstName,ignore` do not. The page links still name only the property and direction (`sort=firstName,asc`). Documented bundle addition reproducing old-app behaviour, approved by the user on 2026-11-11.
Where it lives: `PersonResource.orders`, which marks the properties of a statement whose last raw element is `ignorecase`, and `PersonResource.ordering`, which orders those by `lower(property)`.
Drift: dropping the word and ordering case-sensitively, or treating it as a property.

## Every dropped case

Grouped by group and reason; the case identifiers are the generator's own.

### `response_envelope`

- **the reference solution does not reproduce it** (13): `response_envelope/envelope-people-1-10`, `response_envelope/envelope-people-1-9`, `response_envelope/envelope-people-10`, `response_envelope/envelope-people-9`, `response_envelope/envelope-people-search-10`, `response_envelope/envelope-people-search-9`, `response_envelope/envelope-people-search-findByLastName-name=Baggins-10`, `response_envelope/envelope-people-search-findByLastName-name=Baggins-9`, `response_envelope/envelope-profile-10`, `response_envelope/envelope-profile-9`, `response_envelope/envelope-profile-people-10`, `response_envelope/envelope-root-10`, `response_envelope/envelope-root-9`

### `content_negotiation`

- **the reference solution does not reproduce it** (44): `content_negotiation/negotiate-extra-collection-4`, `content_negotiation/negotiate-extra-description-4`, `content_negotiation/negotiate-extra-profile-4`, `content_negotiation/negotiate-extra-profile-5`, `content_negotiation/negotiate-head-description-10`, `content_negotiation/negotiate-head-profile-10`, `content_negotiation/negotiate-head-profile-12`, `content_negotiation/negotiate-head-profile-13`, `content_negotiation/negotiate-head-profile-14`, `content_negotiation/negotiate-head-profile-15`, `content_negotiation/negotiate-head-profile-9`, `content_negotiation/negotiate-parameters-18`, `content_negotiation/negotiate-parameters-9`, `content_negotiation/negotiate-parameters-entry-18`, `content_negotiation/negotiate-parameters-entry-9`, `content_negotiation/negotiate-people-1-10`, `content_negotiation/negotiate-people-1-14`, `content_negotiation/negotiate-people-1-21`, `content_negotiation/negotiate-people-1-9`, `content_negotiation/negotiate-people-10`, `content_negotiation/negotiate-people-14`, `content_negotiation/negotiate-people-21`, `content_negotiation/negotiate-people-9`, `content_negotiation/negotiate-people-search-10`, `content_negotiation/negotiate-people-search-14`, `content_negotiation/negotiate-people-search-21`, `content_negotiation/negotiate-people-search-9`, `content_negotiation/negotiate-people-search-findByLastName-name=Baggins-10`, `content_negotiation/negotiate-people-search-findByLastName-name=Baggins-14`, `content_negotiation/negotiate-people-search-findByLastName-name=Baggins-21`, `content_negotiation/negotiate-people-search-findByLastName-name=Baggins-9`, `content_negotiation/negotiate-profile-10`, `content_negotiation/negotiate-profile-12`, `content_negotiation/negotiate-profile-13`, `content_negotiation/negotiate-profile-14`, `content_negotiation/negotiate-profile-15`, `content_negotiation/negotiate-profile-21`, `content_negotiation/negotiate-profile-9`, `content_negotiation/negotiate-profile-people-10`, `content_negotiation/negotiate-profile-people-21`, `content_negotiation/negotiate-root-10`, `content_negotiation/negotiate-root-14`, `content_negotiation/negotiate-root-21`, `content_negotiation/negotiate-root-9`

### `collection_document`

- **the reference solution does not reproduce it** (2): `collection_document/collection-accept-10`, `collection_document/collection-unreadable-quality-14`
- **the starting application did not repeat itself** (2): `collection_document/collection-accept-14`, `collection_document/collection-accept-21`

### `paging_parameters`

- **the starting application did not repeat itself** (2): `paging_parameters/window-semicolon-14`, `paging_parameters/window-semicolon-hal-14`

### `sorting_parameters`

- **differs between architectures** (2): `sorting_parameters/order-10`, `sorting_parameters/order-14`
- **the reference solution did not repeat itself** (2): `sorting_parameters/order-39`, `sorting_parameters/order-40`
- **the reference solution does not reproduce it** (1): `sorting_parameters/order-27`
- **the starting application did not repeat itself** (6): `sorting_parameters/order-5`, `sorting_parameters/order-50`, `sorting_parameters/order-51`, `sorting_parameters/order-52`, `sorting_parameters/order-hal-1`, `sorting_parameters/order-json-1`

### `page_link_rendering` — nothing dropped

### `item_document`

- **the reference solution does not reproduce it** (2): `item_document/entry-accept-10`, `item_document/entry-odd-1`
- **the starting application did not repeat itself** (2): `item_document/entry-accept-14`, `item_document/entry-accept-21`

### `item_headers`

- **the reference solution does not reproduce it** (2): `item_headers/collection-head-paged`, `item_headers/collection-head-sorted`

### `creation_results`

- **the reference solution does not reproduce it** (10): `creation_results/create-accept-10`, `creation_results/create-accept-9`, `creation_results/create-family-type-2`, `creation_results/create-family-type-3`, `creation_results/create-family-type-5`, `creation_results/create-family-type-hal-2`, `creation_results/create-family-type-hal-3`, `creation_results/create-family-type-hal-5`, `creation_results/create-string-id`, `creation_results/create-string-id-accept`

### `replacement_results`

- **the reference solution does not reproduce it** (16): `replacement_results/replace-both-unreadable-1p5-array`, `replacement_results/replace-both-unreadable-1p5-brace`, `replacement_results/replace-both-unreadable-1p5-bracket`, `replacement_results/replace-both-unreadable-1p5-empty`, `replacement_results/replace-both-unreadable-1p5-literal-null`, `replacement_results/replace-both-unreadable-1p5-malformed`, `replacement_results/replace-both-unreadable-1p5-nan`, `replacement_results/replace-both-unreadable-1p5-nested`, `replacement_results/replace-both-unreadable-1p5-notjson`, `replacement_results/replace-both-unreadable-1p5-number`, `replacement_results/replace-both-unreadable-1p5-string`, `replacement_results/replace-both-unreadable-1p5-trailing-comma`, `replacement_results/replace-negotiated-10`, `replacement_results/replace-negotiated-9`, `replacement_results/replace-shape-nested`, `replacement_results/replace-shape-nested-accept`

### `patch_results`

- **the reference solution does not reproduce it** (7): `patch_results/amend-negotiated-10`, `patch_results/amend-negotiated-9`, `patch_results/amend-ops-copy`, `patch_results/amend-ops-copy-accept`, `patch_results/amend-ops-move`, `patch_results/amend-ops-move-accept`, `patch_results/amend-shape-nested`

### `removal_results`

- **the reference solution does not reproduce it** (1): `removal_results/remove-negotiated-9`

### `search_resource`

- **the reference solution does not reproduce it** (1): `search_resource/query-matrix`

### `service_description`

- **the reference solution does not reproduce it** (22): `service_description/describe-10`, `service_description/describe-12`, `service_description/describe-13`, `service_description/describe-14`, `service_description/describe-15`, `service_description/describe-21`, `service_description/describe-9`, `service_description/describe-head-xml`, `service_description/describe-parameters-7`, `service_description/describe-parameters-head-7`, `service_description/describe-parameters-people-7`, `service_description/describe-people-10`, `service_description/describe-people-21`, `service_description/describe-people-options-alps`, `service_description/refuse-delete-description-3`, `service_description/refuse-delete-profile-3`, `service_description/refuse-patch-description-3`, `service_description/refuse-patch-profile-3`, `service_description/refuse-post-description-3`, `service_description/refuse-post-profile-3`, `service_description/refuse-put-description-3`, `service_description/refuse-put-profile-3`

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

## The run image and its caches

`task.toml` pins `[environment].docker_image` to
`thanatos-envs@sha256:bdbcc9b6219532c2e14b1c2b3fc0eac873db312e7e2cdf694a69964d72744160`
(linux/amd64 and linux/arm64), built from this `environment/Dockerfile`; the agent works in that
image. `tests/Dockerfile` carries the same source and cache stages byte for byte, so whatever the
agent's build resolves offline, the grader's build resolves too.

Beyond the starting and finished projects and the three extension spreads, the cache stage
resolves what a delivery written differently from the reference reaches for:

- the two build tools' own distributions (Gradle 8.7, Maven 3.6.3), fetched with retries,
  checked against their published SHA-256 sums and placed where the repository's wrappers look,
  so neither wrapper downloads anything; the last cache step asserts that the wrappers used
  only those;
- a Maven project naming no plugin version, which resolves the plugins the wrapper's Maven
  binds by default (compiler 3.1, surefire 2.12.4, jar 2.4, resources 2.6, install 2.4, clean
  2.5), and the same project under five named compiler and surefire versions, each run over the
  whole lifecycle with a unit and an integration test so the test providers resolve too;
- Gradle builds of every extension spread, and of the reference set with the starting
  application's own JSON and database library versions, each under an enforced and under a
  plain import of the target framework's platform, with a test run.

The caches live under `/opt/m2` and `/opt/gradle`, writable by any account. Nothing graded
changes: the caches only grow.
