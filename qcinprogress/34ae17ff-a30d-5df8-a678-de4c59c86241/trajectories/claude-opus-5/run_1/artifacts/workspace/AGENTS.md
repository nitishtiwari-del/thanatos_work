# Repository notes

## Layout

Cargo workspace with three members:

- `tuf` — the core TUF library. It has no HTTP client dependency and no cargo features.
  - `src/enforce_size_and_hash.rs` — crate-private `EnforceSizeAndHash`, an `AsyncRead` adapter that
    re-checks the declared length and hashes of untrusted data while it streams.
- `tuf-hyper` — the read-only HTTP repository backend (`HttpRepositoryBuilder`, `HttpRepository`),
  built on hyper 1. It is generic over a `tower::Service<http::Request<B>>`, so hyper 1 clients live
  in the caller's crate (hyper 1 no longer ships a client runtime).
  - `src/enforce_minimum_bitrate.rs` — crate-private `EnforceMinimumBitrate`, used only by the HTTP
    backend.
- `interop-tests` — replays go-tuf and rust-tuf generated repositories; `src/generate.rs`
  regenerates the rust-tuf fixtures, which must stay byte-identical.

Transport errors are reported through the transport-agnostic `tuf::error::Error::Repository`
variant, which boxes the backend's own error.

## Environment

- The container has **no network**; all crates are pre-populated in `/usr/local/cargo/registry` and
  `CARGO_NET_OFFLINE=true` is set. The registry index is a *subset* of crates.io, so adding a
  dependency (or a feature that pulls a new crate in) fails resolution.
- `rustfmt` and `clippy` are not installed for the active toolchain, so formatting has to be kept
  consistent by hand (`rustfmt.toml` pins `edition = "2024"`, max width 100).
- `Cargo.lock` is git-ignored and not checked in.

## Build and test

```sh
cargo build --offline --workspace --lib --bins
cargo test  --offline --workspace --lib --bins --tests --no-fail-fast
```

Benchmarks and doc tests are not part of the regular run.
