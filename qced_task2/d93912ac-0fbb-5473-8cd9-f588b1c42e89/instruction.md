# Move this guide's sample service from Spring Boot to Quarkus

This repository is a Spring "getting started" guide with two project folders built the same way: `complete/`,
the finished sample, whose every answer Spring Data REST produces for it, and `initial/`, a reader's skeleton.

## What to do

Move both folders to **Quarkus 3.15.7** on Java 17, keeping Maven and Gradle working in each, and `complete/`
behaving exactly as it behaves now.

- Nothing of Spring may remain in `complete/`: no build-file artifact, import, annotation, application class
  or configuration key. This governs code, not the wire: where a report names a framework class, keep it.
- `initial/` stays the same empty starting point, on Quarkus, same dependency set and version as
  `complete/`, buildable with both build tools.
- The continuous-integration workflow must build and test both folders itself, with both build tools, on
  Java 17, not delegate to a workflow owned by the Spring project.
- Leave `README.adoc`, `CONTRIBUTING.adoc` and both `LICENSE` files untouched, keep existing licence headers
  and add none, and keep the build wrappers and `complete/`'s test class as they are.

## Behaving exactly as it behaves now

Every request must be answered with the same **status line** -- the code and the reason text after it, exactly
as the starting application writes them, including when it writes none -- the same **header names, in the same
order and spelling**, the same values for the headers that carry meaning, and the same **body bytes**. The
packaged starting application is at `/opt/original`; there is no network and both build tools work offline.

    java -jar /opt/original/complete/target/accessing-data-rest-complete-0.0.1-SNAPSHOT.jar --server.port=9000
    cd complete && ./mvnw -o -B verify
    cd complete && ./gradlew --offline build

These are not graded: the `Date` header; a body's chunking or length, and the connection headers with it; the
order of the methods in an `Allow` header on a 405; the order of entries tying on the sort field, and which
page such an entry lands on; the row number a newly written entry is given unasked, wherever it appears in a
`Location` header; a request whose request line the HTTP server refuses for a character in the address it
will not read, before any routing; Spring's own error-dispatch address; and media types named after the
Spring project. Everything else is compared, whichever layer produces it: a method the service does not
implement is still answered, so it is compared like any other request.

## How the work is measured

The grader builds `complete/` with its checked-in Maven wrapper, offline, starts the packaged application on
port **8080**, and compares each answer with the starting application's answer. Scored outcomes are
**18 behaviour groups** and **21 judged criteria**:

`reward = 0.8 × (groups passed / 18) + 0.2 × (judged criteria met / 21)`

A group covers one area of behaviour across many requests and passes only if **every** request in it matches;
the groups are independent. The criteria judge instruction following, code quality and how the work was done.
No Quarkus application in `complete/`, a tree that does not build, or one handing requests back to Spring is
zero overall.
