# TRUTH — theupdateframework/rust-tuf: hyper 0.14 → hyper 1 + `tuf-hyper` crate split

Private notes for reviewers and for the grading pipeline. Never shown to the agent.

## Provenance

| | |
|---|---|
| repository | `theupdateframework/rust-tuf` (upstream; the task is an upstream `base..gold` range, not a fork) |
| base commit | `515be8e86e7912dee8ae19b67a8100125be9f6ec` — "When updating timestamp, make sure we aren't rolling back snapshot" (2026-07-06) |
| reference (gold) commit | `2261f536eb866398c40721ad26a60afd1a3f2dc0` — "Extract HttpRepository into tuf-hyper, port to hyper 1.x" (2026-07-14) |
| pull request | 419 |
| ahead commits | exactly one; the base commit is the gold's first parent |
| diff (3-line context, `--no-renames`, `.github` excluded) | 17 files, +2180 / −850 (with rename detection: 16 files, +1963 / −633, which is what the upstream commit reports) |
| LOC | core 16152, tests 872 |

### `fix.patch` is generated with whole-file context — on purpose

`tmp/gen_patch.sh` regenerates the squashed `base..gold` diff with `git diff --binary --full-index
--no-renames -U99999` instead of `analyze_fork.py`'s default 3 lines of context. Same commits, same
pathspec, same resulting tree — only the hunk granularity differs, and the patch was verified to turn
the base tree into the gold tree byte for byte.

Reason: QC-D9 builds mutants by reverting one *hunk* of `fix.patch`. With 3 lines of context the
single upstream change to `tuf/src/client.rs` is split into two hunks — the rustdoc example rewrite
(only `//!` lines, which QC-D9 correctly skips as comment-only) and the delegation-lookup hardening
(only code). A lone revert of the hardening hunk is **behaviourally equivalent**: it restores
`trusted_delegations().get(name).unwrap()` in place of a `match` whose `None` arm returns
`Error::MetadataNotFound`, and that arm is unreachable — `Database::update_delegated_targets` inserts
the role into `trusted_delegations` on every `Ok(true)`, and its `Ok(false)` path can only be reached
when the role is already in the map (`verify_target_or_delegated_target` returns `Ok(None)` only when
`trusted_targets_version` is `Some` and equal). No behavioural test can kill that mutant, so with the
default context QC-D9 is guaranteed to report one surviving-but-equivalent mutant.

With whole-file context each gold-touched file is one atomic hunk, so QC-D9 reverts a file's entire
migration. All four candidates are then real regressions and all are killed:

| candidate hunk | effect of reverting it | killed by |
|---|---|---|
| `tuf/src/client.rs` | restores the base's `//! # use hyper::client::Client as HttpClient;` rustdoc line (and the `unwrap`) | contract check `tuf_src_mentions_no_hyper` (verified: gold has 0 case-insensitive `hyper` matches under `tuf/src/`, base has 12) |
| `tuf/src/error.rs` | brings back `Error::Hyper { err: hyper::Error }` behind `#[cfg(feature = "hyper")]` | `cargo test --no-run` fails: `tuf` no longer depends on hyper |
| `tuf/src/lib.rs` | brings back `mod util;` and drops `mod enforce_size_and_hash;` | `cargo test --no-run` fails: `util.rs` was deleted |
| `tuf/src/repository.rs` | brings back `use crate::util::SafeAsyncRead;`, `mod http;` and `check_length_and_hash` | `cargo test --no-run` fails |

All four reverts were applied locally against the gold tree to confirm the table.

## What the gold change does

1. **New workspace member `tuf-hyper`** (`Cargo.toml` gains the member; `tuf-hyper/Cargo.toml` is new).
   It holds the HTTP repository backend that used to be `tuf/src/repository/http.rs`, retyped for
   hyper 1: the client is now any `tower::Service<http::Request<B>, Response = http::Response<ResBody>>`
   (so `hyper_util::client::legacy::Client`, a plain mock or a middleware stack all work), request
   bodies default to `http_body_util::Empty<Bytes>`, response bodies default to `hyper::body::Incoming`
   and are read with `http_body_util::BodyExt::into_data_stream`. Public surface:
   `HttpRepositoryBuilder` (`new`, `new_with_uri`, `new_with_body`, `new_with_uri_and_body`,
   `user_agent`, `metadata_prefix`, `targets_prefix`, `min_bytes_per_second`, `build`) and
   `HttpRepository`, which implements `tuf::repository::RepositoryProvider<D>`.
2. **The `tuf` crate loses its HTTP client.** `hyper` and the `hyper` cargo feature (which was a
   *default* feature, `default = ["hyper", "hyper/tcp"]`) are gone from `tuf/Cargo.toml`, `http` moves
   from `0.2.4` to `1`, `data-encoding` from `2.9.0` to `2.10`, and `[features]` disappears entirely.
3. **`Error::Hyper` becomes `Error::Repository`**, a transport-agnostic variant boxing
   `dyn std::error::Error + Send + Sync + 'static` with the message
   `repository backend error for {uri}`. `tuf-hyper` maps its `Service` failures onto it.
   The commit also adds an inline unit test for the new variant's source/downcast behaviour.
4. **`tuf/src/util.rs` is split.** `SafeReader` is renamed `EnforceSizeAndHash` and moves to
   `tuf/src/enforce_size_and_hash.rs` (still `pub(crate)`, still used by `repository::Repository` to
   re-check length and hashes while streaming); the `SafeAsyncRead` extension trait disappears in
   favour of `EnforceSizeAndHash::new(reader, max_len, hashes)`; `EnforceMinimumBitrate` moves to
   `tuf-hyper/src/enforce_minimum_bitrate.rs`, where its only user now lives.
5. **Three runnable examples** are added under `tuf-hyper/examples/` (`server-tokio`, `client-tokio`,
   `client-smol`), proving the backend works with tokio *and* smol executors.
6. **Drive-by hardening in `tuf/src/client.rs`**: the `unwrap()` on the trusted-delegation lookup
   becomes a `match` returning `Error::MetadataNotFound`. As analysed above the new arm is
   unreachable, so this is not a graded behaviour; it is only mentioned here.
7. `interop-tests/Cargo.toml` follows the `data-encoding` bump.

## Environment and measured suites

Toolchain: `rust:1.90-bookworm` (digest-pinned). The crates need Rust ≥ 1.88 and edition 2024
(let-chains are used). apt packages are pinned to `snapshot.debian.org` at `20251001T000000Z`
(QC-I3), and Python 3.12 is copied in from a digest-pinned `python:3.12-slim-bookworm` because
harbor-rewardkit needs ≥ 3.12.

**No `Cargo.lock` is committed** — the repository git-ignores it. The `rust-ver` profile's crate cache
stage runs `cargo fetch --locked`, and its verifier stage runs `cargo test --no-run --offline
--locked`, both of which need a lockfile, so the `SEED_FILES` template value carries a shell fragment
that builds a manifest-only seed workspace (the three member manifests plus stub `src/lib.rs`,
`src/generate.rs` and `examples/*.rs` targets, so cargo can load every declared target) and runs
`cargo generate-lockfile` in it before the profile's own commands. In the crate-cache stage that
resolution is online (both the base and the gold manifests are seeded, so hyper 0.14 *and* hyper 1 end
up in the registry); in the verifier stage `/usr/local/cargo/config.toml` already forces
`[net] offline = true`, so it resolves from the cache that stage inherited and therefore agrees with
it. The graded cargo invocations deliberately **drop `--locked`**, because a submission has no
lockfile either.

Measured with `cargo test --workspace --lib --bins --tests --no-fail-fast`:

| | pass | fail |
|---|---|---|
| base | 184 | 0 |
| gold | 196 | 0 |
| gold + the hidden suite overlaid | 232 | 0 |

Doc tests (`cargo test --workspace --doc`) add 33 at base and 35 at gold, so the per-task notes'
`217 pass / 0 fail → 231 pass / 0 fail` is exactly `184 + 33 → 196 + 35`. Doc tests are **not** graded:
`cargo test --doc` cannot be combined with the profile's `--no-run` compile phase, and the two-phase
runner would turn a broken doc example into a zero for every group. They are declared out of scope in
the instruction.

Benchmarks do not exist in this repository; `--lib --bins --tests` is used so that the three
`tuf-hyper` examples (which need the tokio/smol dev-dependencies) are not part of the graded build.

## Hidden suite

`tests/config.json` carries six verifier-owned files. `replace_dirs` is empty on purpose: the hidden
files overlay the submission's `.rs` test files at the same paths, which leaves the binary fixtures
(`tuf/tests/ed25519/*.der`, the 596 files of go-tuf metadata and binary targets under
`interop-tests/tests/`) in place — they cannot travel through the text-only `source_files` map and are
identical at base and gold.

| hidden file | origin | tests |
|---|---|---|
| `tuf/tests/integration.rs` | gold, verbatim (identical at base) | 4 |
| `tuf/tests/simple_example.rs` | gold, verbatim (identical at base) | 2 |
| `interop-tests/tests/test.rs` | gold, verbatim (identical at base) | 8 |
| `tuf/tests/repository_error.rs` | **new**, written for this task | 6 |
| `tuf/tests/size_and_hash.rs` | **new**, written for this task | 5 |
| `tuf-hyper/tests/http_repository.rs` | **new**, written for this task | 25 |

The gold's own tests for the migrated code are `#[cfg(test)]` unit tests *inside* `tuf-hyper/src/` and
`tuf/src/`, i.e. inside the submission, where a candidate could weaken them; they are therefore not
graded directly (they still have to compile, because the graded command includes `--lib`). The three
new files port those expectations to verifier-owned integration tests that use only the public API the
instruction documents:

- `tuf-hyper/tests/http_repository.rs` drives `HttpRepositoryBuilder`/`HttpRepository` through
  caller-supplied `tower::Service` test doubles that record the request URI and headers and answer with
  a fixed status and body. No socket, no DNS, no HTTP server, no timing. It covers URI construction
  (prefixes, trailing slash, query string, percent-encoding, IPv6 zone id, versioned vs unversioned
  metadata names), the `User-Agent` default and override, middleware wrapping, body streaming,
  `404` → `MetadataNotFound`/`TargetNotFound`, other statuses → `BadHttpStatus`, `Service` readiness
  and call failures → `Error::Repository` with the original error as a downcastable source, waiting for
  readiness after a `Pending` poll, and the builder's alias constructors and chainable setters. It
  deliberately uses nothing but `tuf-hyper`'s own `[dependencies]` (a 20-line `block_on` built on
  `std::task::Wake` replaces `futures-executor`), so it cannot fail because a submission chose a
  different dev-dependency set.
- `tuf/tests/repository_error.rs` pins the public error surface: `Error::Repository`'s message, source
  and downcast behaviour and its acceptance of any `Send + Sync` error, `Error::Http` wrapping an
  `http` 1.x `http::Error`, `Error::BadHttpStatus` carrying an `http` 1.x `StatusCode`, and the
  `MetadataNotFound` / `TargetNotFound` messages.
- `tuf/tests/size_and_hash.rs` exercises the renamed `EnforceSizeAndHash` guard through the only public
  path that reaches it: a `Client` over an `EphemeralRepository` whose stored target bytes are replaced
  behind the signed description. Intact bytes read back byte for byte; tampered-but-same-length,
  longer, shorter and empty bodies all fail the read.

Nothing was excluded from the gold's test set: every deterministic test the gold ships under
`tuf/tests/` and `interop-tests/tests/` is graded, and nothing in this repository touches the network
or the clock in a way that could flake (`chrono::Utc::now()` is only used as a "start time" against
metadata that expires years out). Doc tests are the only part of `cargo test` that is not graded, for
the mechanical reason given above.

### Gates

- **Gold gate**: the whole suite passes on the gold tree — 232 pass / 0 fail.
- **Base gate**: overlaid on the base tree the `tuf` test build fails with
  `no variant named 'Repository' found for enum 'tuf::Error'`, so every behaviour group fails; the
  `migration_contract` group fails on five of its seven checks; and `absent_when` fires first anyway
  because `tuf/Cargo.toml` still declares `hyper = { version = "0.14.19", ... }`, which scores the
  untouched repository exactly `0`.

### Groups

13 equally weighted groups: 12 behaviour groups over the 50 graded integration tests, plus
`migration_contract`, which is scored statically from the submission's manifests and sources.

### `absent_when`

`dependency_files` is the base-present root `Cargo.toml` (that is what makes QC-C7/QC-I6 PASS). The
absent rules gate on files that exist at the base commit, never on the new crate:

1. no root `Cargo.toml` → absent;
2. no `.rs` file under `tuf/src/` → absent;
3. `tuf/Cargo.toml` still requires `hyper` on the `0.14` series → absent;
4. `tuf/Cargo.toml` still declares a `hyper` dependency at all → absent.

Rules 3 and 4 are what makes the `nop` agent and the QC-D7 `dependency-revert` control score `0`.

### `target_dependency`

`http-body-util` `0.1`, not `hyper` `1`. QC-O2 certifies the version migration by grepping every
`*.toml` line that mentions the dependency name and extracting `x.y[.z]` versions from those lines; for
`hyper` that set is `{"0.1"}` (from `hyper-util = { version = "0.1", ... }`, because `version = "1"`
has no minor component to match) and the check would fail even though the migration is correct. This
was verified by replaying the exact grep and regex on the gold tree. `http-body-util` 0.1 exists only
for `http-body` 1 / hyper 1, is declared exactly once, and is a hard requirement of the migrated
backend, so it certifies the same thing unambiguously. Every hyper-1 assertion proper lives in
`migration_contract` and in `absent_when`.

### `migration_contract` checks

| id | assertion |
|---|---|
| `tuf_hyper_is_workspace_member` | the root `Cargo.toml` lists `tuf-hyper` |
| `tuf_hyper_package_exists` | `tuf-hyper/Cargo.toml` declares `name = "tuf-hyper"` |
| `tuf_hyper_requires_hyper_1` | `tuf-hyper/Cargo.toml` requires `hyper` on the `1` series |
| `tuf_hyper_requires_http_body_util` | `tuf-hyper/Cargo.toml` requires `http-body-util` |
| `tuf_declares_no_hyper` | `tuf/Cargo.toml` has no `hyper` dependency and no cargo feature referencing it |
| `tuf_src_mentions_no_hyper` | no file under `tuf/src/` mentions hyper, in code or in documentation |
| `no_hyper_014_in_workspace` | no workspace manifest requires `hyper` on the `0.14` series |
| `hyper_not_vendored` | `hyper` is not taken from a `path` or `git` source |

## Pitfalls an agent will hit

- `hyper` was a **default** feature of `tuf` (`default = ["hyper", "hyper/tcp"]`). Deleting the
  dependency without deleting `[features]` leaves an unresolvable feature reference.
- hyper 1 has no client runtime: `hyper::Client` is gone. The backend has to be generic over a
  `tower::Service`; the concrete client (`hyper_util::client::legacy::Client`) belongs to the caller
  and only appears in `tuf-hyper`'s examples and dev-dependencies.
- Response bodies are no longer `hyper::Body`. `http_body_util::BodyExt::into_data_stream` plus
  `futures_util::TryStreamExt::into_async_read` is what turns a `hyper::body::Incoming` into the
  `futures_io::AsyncRead` the `RepositoryProvider` trait returns.
- `http` must move to 1.x in `tuf` as well, because `tuf::error::Error` carries `http::Error` and
  `http::StatusCode` values that `tuf-hyper` constructs from hyper 1 responses; mixing `http` 0.2 in
  `tuf` with `http` 1 in `tuf-hyper` does not compile.
- `tuf = { path = "../tuf", default-features = false }` — forgetting `default-features = false` is
  harmless only after `[features]` is gone.
- The workspace has no `Cargo.lock` and the container is offline, so `cargo` must resolve from the
  prefilled registry: only the versions listed in the instruction are present.
- `cargo build --all-targets` would also build `tuf-hyper`'s examples, which need the tokio/smol
  dev-dependencies; the graded commands use `--lib --bins --tests`.

## Expected grading outcomes

- oracle (`solution/solve.sh` applies `fix.patch`): reward `1.0`, 13/13 groups.
- nop: `0.0` via `absent_when` rule 3/4.
- QC-D7 `dependency-revert`: `0.0` (same rules).
- QC-D9: 3 of 3 selected mutants killed, as tabulated above.
- QC-D8 equivalent variant (a comment-only line prepended to each of the 11 gold-touched `.rs` files):
  `1.0` — nothing in the suite is coupled to bytes, hashes or line numbers.

## Deliverables

| ID | Deliverable | Graded by |
|---|---|---|
| D1 | Delegation resolution (simple, nested, diamond, bad signature) is unchanged | test group `delegation_resolution` |
| D2 | An end-to-end client update + target fetch is unchanged for both consistent-snapshot settings | test group `client_end_to_end` |
| D3 | Streaming size and hash enforcement is unchanged | test group `size_and_hash_enforcement` |
| D4 | go-tuf / rust-tuf key-rotation interoperability and fixture regeneration are unchanged | test group `interop_key_rotation` |
| D5 | The public `tuf::error::Error` surface is transport-agnostic and uses `http` 1.x types | test group `repository_error_surface` |
| D6 | The HTTP backend builds the same request URIs | test group `http_uri_construction` |
| D7 | The HTTP backend sends the same request headers and accepts tower middleware | test group `http_request_headers` |
| D8 | A successful fetch streams the response body through unchanged | test group `http_fetch_success` |
| D9 | `404` is reported as a missing metadata/target | test group `http_missing_resources` |
| D10 | Any other non-`200` status is reported as `BadHttpStatus` | test group `http_bad_status` |
| D11 | `Service` readiness/call failures are reported as `Error::Repository` with the original source | test group `http_client_errors` |
| D12 | The builder's constructors, setters and `RepositoryProvider` usage behave as documented | test group `http_builder_api` |
| D13 | The `tuf-hyper` workspace member exists, is on hyper 1, and `tuf` no longer references hyper | test group `migration_contract` |
