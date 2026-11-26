# Port the TUF HTTP repository backend to hyper 1 and move it into a `tuf-hyper` crate

`/workspace` holds a Rust Cargo workspace that implements The Update Framework (TUF). Today it has two
members, `tuf` and `interop-tests`. The `tuf` library carries an optional HTTP repository backend
built on **hyper 0.14** behind a `hyper` cargo feature (`tuf/src/repository/http.rs`), and that
feature is on by default, so the core TUF library drags a whole HTTP client stack and the `http` 0.2
types into every build.

Your job is to upgrade that HTTP stack to **hyper 1** and, because hyper 1 splits the client runtime
out of the `hyper` crate, to move the HTTP backend into a **new workspace member called `tuf-hyper`**
so that the core `tuf` crate stops depending on an HTTP client altogether. Everything the library
does today — metadata and target verification, delegation resolution, repository behaviour, error
reporting — must keep behaving exactly as it does now.

## Working offline

The container has **no network**. Every crate version you need for both the starting code and the
migrated code is already in the local cargo registry (`/usr/local/cargo/registry`) and
`CARGO_NET_OFFLINE=true` is set, so `cargo build` and `cargo test` work without downloading anything.
Do not add dependencies or versions beyond the ones listed below — they are not in the cache and the
build will fail. `Cargo.lock` is git-ignored in this repository and no lockfile is checked in: cargo
resolves the graph from the offline registry on every build, so you do not need to commit one.

Your own `.cargo/` configuration is ignored when your work is graded, and so is anything under
`target/`. Build scripts and proc macros still run, but as an unprivileged account.

## The target dependency set

`tuf/Cargo.toml` keeps these dependencies, with `http` moved to the 1.x series and the HTTP client
dependency and the cargo feature that enabled it gone:

```toml
[dependencies]
chrono = { version = "0.4.42", features = [ "serde" ] }
data-encoding = "2.10"
futures-io = "0.3.31"
futures-util = { version = "0.3.31", features = [ "io" ] }
http = "1"
itoa = "1.0"
log = "0.4"
percent-encoding = "2.1"
ring = "0.17"
serde = { version = "1.0.204", features = ["derive"] }
serde_json = "1"
tempfile = "3"
thiserror = "2.0"
untrusted = "0.9"
url = "2"

[dev-dependencies]
assert_matches = "1.5.0"
futures-executor = "0.3.31"
http = "1"
maplit = "1"
pretty_assertions = "1"
```

`tuf-hyper/Cargo.toml` declares the HTTP backend's dependencies:

```toml
[dependencies]
futures-io = "0.3.31"
futures-util = { version = "0.3.31", features = ["io"] }
http = "1"
http-body-util = "0.1"
hyper = { version = "1", default-features = false, features = ["client", "http1"] }
percent-encoding = "2.1"
tower = { version = "0.4", default-features = false, features = ["util"] }
tuf = { path = "../tuf", default-features = false }
```

`interop-tests/Cargo.toml` keeps its current dependencies, with `data-encoding` moved to `"2.10"`.

Beyond those, the offline registry also carries `assert_matches` 1.5, `clap` 4, `futures-executor`
0.3, `hyper` 1 with the `server` feature, `hyper-util` 0.1, `pretty_assertions` 1, `smol` 2 and
`tokio` 1, so `tuf-hyper` can declare any of them as development dependencies for its own tests and
examples.

## Required workspace layout

- The workspace root `Cargo.toml` must list `tuf`, `tuf-hyper` and `interop-tests` as its members, and the new `tuf-hyper` directory must hold a Cargo package named `tuf-hyper` whose library crate is `tuf_hyper`.
- `tuf-hyper` must depend on `hyper` from the `1` series and on `http-body-util` `0.1`, and must take `tuf` as a path dependency with `default-features = false`.
- The `tuf` package must not depend on `hyper` in any form any more: no `hyper` entry in `tuf/Cargo.toml`, no cargo feature that pulls it in, and no mention of hyper anywhere under `tuf/src/` — not in code and not in documentation.
- No workspace manifest may require `hyper` on the `0.14` series, and `hyper` must come from the crates.io registry: never vendor it or point a `path` or `git` source at a local copy.

## Required module layout

`tuf/src/util.rs` holds two unrelated helpers today: the reader that re-checks a target's length and
hashes while it streams, and the minimum-bitrate guard that only the HTTP backend uses. The migration
splits them and the file disappears. Each helper ends up in a module named after what it does, in the
crate that uses it:

- `tuf/src/util.rs` must be gone.
- The length-and-hash reader must live in `tuf/src/enforce_size_and_hash.rs`, declared from `tuf/src/lib.rs` as `mod enforce_size_and_hash;`, renamed to `EnforceSizeAndHash` and still crate-private.
- The `SafeAsyncRead` extension trait must go with it: callers construct the reader directly with `EnforceSizeAndHash::new(read, max_size, hash_data)` instead of calling a trait method on the reader, and no file under `tuf/src/` may mention `SafeAsyncRead` any more.
- The minimum-bitrate guard must move into `tuf-hyper/src/enforce_minimum_bitrate.rs` as a crate-private `EnforceMinimumBitrate`, next to its only remaining user.
- The HTTP backend itself must live in `tuf-hyper/src/repository.rs`, which defines both `HttpRepositoryBuilder` and `HttpRepository`; `tuf-hyper/src/lib.rs` declares the modules and re-exports exactly those two types.

## The `tuf-hyper` public API

The HTTP backend keeps the shape it has today, retyped for hyper 1 and generic over a
[`tower::Service`] instead of over a concrete hyper client. `tuf_hyper` must export exactly these two
types:

```rust
pub struct HttpRepositoryBuilder<
    S,
    D,
    B = http_body_util::Empty<hyper::body::Bytes>,
    ResBody = hyper::body::Incoming,
> where
    S: tower::Service<http::Request<B>, Response = http::Response<ResBody>>,
    D: tuf::pouf::Pouf;

pub struct HttpRepository<
    S,
    D,
    B = http_body_util::Empty<hyper::body::Bytes>,
    ResBody = hyper::body::Incoming,
> where
    S: tower::Service<http::Request<B>, Response = http::Response<ResBody>>,
    D: tuf::pouf::Pouf;
```

with these constructors and setters on the builder (the type parameter order is `S`, `D`, `B`,
`ResBody`):

```rust
// B defaults to http_body_util::Empty<Bytes>
fn new(uri: http::Uri, client: S) -> Self;
fn new_with_uri(uri: http::Uri, client: S) -> Self;     // same thing, kept for callers
// any request body type B
fn new_with_body(uri: http::Uri, client: S) -> Self;
fn new_with_uri_and_body(uri: http::Uri, client: S) -> Self;    // same thing
fn user_agent<T: Into<String>>(self, user_agent: T) -> Self;
fn metadata_prefix(self, metadata_prefix: Vec<String>) -> Self;
fn targets_prefix(self, targets_prefix: Vec<String>) -> Self;
fn min_bytes_per_second(self, min: u32) -> Self;
fn build(self) -> HttpRepository<S, D, B, ResBody>;
```

`HttpRepository` implements `tuf::repository::RepositoryProvider<D>`, so `fetch_metadata` and
`fetch_target` are available through that trait and an `HttpRepository` can be used as a
`Box<dyn RepositoryProvider<D> + Send + Sync>`. The response body type only has to implement
`hyper::body::Body`; `http_body_util::Full<Bytes>` and `hyper::body::Incoming` must both work, and the
caller's `Service` may be an arbitrary `tower` middleware stack wrapped around an HTTP client.

## The error surface of the `tuf` crate

- The `tuf::error::Error` enum must replace its hyper-specific variant with a transport-agnostic `Repository { uri: String, err: Box<dyn std::error::Error + Send + Sync + 'static> }` variant whose `Display` is `repository backend error for {uri}`, whose source is the boxed error and which therefore accepts a failure from any repository backend.
- `Error::Http` must keep wrapping an `http::Error` and `Error::BadHttpStatus` an `http::StatusCode`, both now from `http` 1.x, with their current messages `http error for {uri}` and `error getting {uri}: request failed with status code {code}`; `Error::MetadataNotFound` and `Error::TargetNotFound` must keep rendering `metadata {path} at version {version} not found` and `target {path} not found`.

## Behaviour contract

Everything below is behaviour that exists today (in the `tuf` crate) or is the hyper-0.14 backend's
behaviour retyped onto hyper 1 (in `tuf-hyper`). It must hold after the migration.

- Delegation resolution must be unchanged: a simple delegation, a chain of nested delegations, a diamond-shaped delegation graph and a delegation signed with the wrong key must all be verified and resolved exactly as they are today, with the same error for the bad signature.
- An end-to-end client run must be unchanged: building a repository with a root, snapshot, targets and timestamp role, trusting it from the root public key, updating the client and fetching a target to local storage must keep working for both consistent-snapshot settings.
- Size and hash enforcement must be unchanged: data read back from a repository is re-checked while it streams, so a target whose bytes do not match the hash in its signed description, a target longer or shorter than its declared length and an empty body for a non-empty description must all make the read fail, while an intact target still reads back byte for byte.
- Interoperability with go-tuf generated repositories must be unchanged: the key-rotation series for go-tuf, the go-tuf M4 transition series and rust-tuf's own series must all replay step by step for both consistent-snapshot settings, and regenerating the rust-tuf fixtures must produce byte-identical metadata.
- Request URIs built by the HTTP backend must be unchanged: the base URI is extended with the metadata or targets prefix and then with the resource's path components, a trailing slash on the base URI is dropped, a query string on the base URI is preserved, path components are percent-encoded, an IPv6 host with a zone id survives, and a versioned metadata request asks for `<version>.<role>.json` while an unversioned one asks for `<role>.json`.
- Request headers must be unchanged: every request carries a `User-Agent` header, defaulting to `rust-tuf` and otherwise the prefix the caller configured, and a `tower` middleware wrapped around the client still sees and can modify the request.
- A successful fetch must stream the response body through unchanged: `fetch_metadata` and `fetch_target` hand back an `AsyncRead` over exactly the bytes of the body, for small and large payloads alike.
- A `404` response must be reported as a missing resource: `fetch_metadata` fails with `Error::MetadataNotFound` carrying the requested metadata path and version, and `fetch_target` fails with `Error::TargetNotFound` carrying the requested target path.
- Any other non-`200` response must be reported as `Error::BadHttpStatus` carrying the full request URI and the response status code, for metadata and for targets.
- A failure of the caller's `Service` must be reported as `Error::Repository` carrying the request URI and the service's own error as its boxed source, whether the service fails while reporting readiness or while handling the call; the backend must wait for the service to become ready before sending, rather than giving up on a `Pending` readiness poll.
- The builder must behave as its documentation says: the `new`/`new_with_uri` and `new_with_body`/`new_with_uri_and_body` pairs must produce the same repository, the setters must be chainable and independent of each other, and the built repository must be usable through the `RepositoryProvider` trait.

## Percent-encoding of request URIs

Percent-encoding of the path components is a property of **every** request URI the HTTP backend
builds, not of one isolated code path: it must hold in every scenario in which the backend turns a
metadata or target path into a URI. Each path component is percent-encoded against a fixed
path-encode set before the components are joined into the request URI, following the
URL-specification rules for encoding a path segment: the unsafe characters of that class — control
characters, delimiters, and the other bytes a path segment may not carry literally — are escaped,
and bytes outside US-ASCII are escaped through their UTF-8 encoding.

The reference implementation's exact encode set and escaping algorithm are the grading target.
Reproduce the behaviour it produces rather than any particular published table: the exact membership
of a "path percent-encode set" differs between specifications and between implementations, so a set
copied verbatim from one specification will not necessarily agree with the reference at every byte.

This rule applies uniformly to the URI of every request, whatever the request is for and however it
ends — a response that streams back, a `404`, any other non-`200` status, a caller-supplied
`Service` that fails, a request issued by a repository built through the builder, and the request
carrying the `User-Agent` header all target the same encoded URI. Wherever the full request URI is
observable — on the wire and in the `Error::BadHttpStatus` and `Error::Repository` messages that
carry it — it is that encoded URI.

Request construction is graded as a whole and by comparison against the reference, not against a
restatement of it: the request URI, the request headers the backend emits, the mapping from each
HTTP status to success or to a specific error variant, and the `Display` text of every error the
backend reports are each checked, byte for byte, against the behaviour the reference implementation
produces over a broad recorded corpus of metadata- and target-path inputs. Match that observed
behaviour exactly.

## Repository tests

Port the repository's own tests along with the code and keep them meaningful: the unit tests that
moved out of `tuf/src/repository/http.rs` belong with the code that now lives in `tuf-hyper`, and the
integration tests under `tuf/tests/` and `interop-tests/tests/` must keep passing unchanged. Do not
special-case tests, skip them or weaken their assertions.

## Building and testing

Benchmarks and doc tests are out of scope. These two commands must succeed when you are done, and
they are the commands your work is built and run with:

```
cargo build --offline --workspace --lib --bins
cargo test  --offline --workspace --lib --bins --tests --no-fail-fast
```

## Working rules

- Do the migration through the target stack named above; never copy old framework source into the repository or hand re-implement what the target already provides.
- Keep the repository's existing tests meaningful; never delete, skip or loosen a test except where the new API forces a change that still checks the same behaviour.
- Implement general behaviour; never special-case particular inputs, test names, expected strings or identifiers.
- Remove every import of the old stack from application code.
- Remove the old stack from every dependency and requirements file.
- Do not add a compatibility shim or adapter that keeps the old stack's API alive on top of the new one.
- Pin the target dependencies at exactly the versions given above.
- Keep the public interfaces listed above working with the same names and behaviour.
- Never swallow an exception with an empty catch or a catch-all that discards it without logging or a stated reason.
- Release every resource you open (connections, sessions, files, locks, timers, subscriptions).
- Leave no debug output such as print or console statements in production code.
- Leave no commented-out code behind.
- Leave no unfinished-work markers, stubs or not-implemented bodies in production code.
- Follow the repository's existing style for naming, layout and typing.
- Never block on asynchronous work or bridge event loops in request paths.
- Never hard-code secrets, credentials or environment-specific values.
- Silence a warning only at the line that triggers it, never project-wide.
- Do not duplicate logic that already exists elsewhere in the code.
- Remove the hyper 0.14 backend and the `hyper` cargo feature of the `tuf` package instead of keeping them alongside the new crate.
- Move the HTTP-only stream helpers into `tuf-hyper` next to their only user rather than leaving them behind in the `tuf` crate.
- Carry the HTTP backend's own unit tests over into `tuf-hyper` together with the code they cover.
- Keep the integration tests under `tuf/tests/` and `interop-tests/tests/` and all of their fixture data unchanged.

## Scoring

Your work is graded by 13 groups of hidden checks. Twelve of them run the repository's test suite
against your code; the thirteenth statically certifies the migration itself (the workspace layout,
the module layout above, the hyper 1 dependency and the absence of hyper from the core crate). A
group counts only when every check in it passes.

Three of the twelve test groups — delegation resolution, the end-to-end client run, and go-tuf
interoperability — are **regression guards**. They cover behaviour the starting code already has, so
a faithful migration keeps them passing for free and they earn you no credit: they carry no weight in
the score. They are enforced as a gate instead. **If any guard regresses, every scored group is
zeroed**, because a behaviour-preserving migration that breaks pre-existing behaviour has failed
outright.

The behaviour score is therefore the fraction of the ten **scored** groups that pass: the seven
groups covering the HTTP backend's request URIs, headers, successful fetches, `404`s, other non-`200`
statuses, service failures and builder, plus streaming size-and-hash enforcement, the public error
surface, and the static migration certificate. The final reward is
`0.8 x behaviour + 0.2 x an LLM review of your diff`. A workspace in which `tuf/Cargo.toml` still
declares a `hyper` dependency, or which has no root `Cargo.toml` or no Rust sources under
`tuf/src/`, scores exactly `0`.
