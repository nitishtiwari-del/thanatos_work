# Repository notes (rust-tuf workspace)

## Layout
- Workspace members: `tuf`, `tuf-hyper`, `interop-tests` (root `Cargo.toml`, resolver 2).
- `tuf` = core TUF library (client, crypto, metadata, repository traits). **No HTTP client dependency at all** — `http = "1"` only.
- `tuf-hyper` = HTTP repository backend on hyper 1 + `tower::Service`, exporting exactly `HttpRepository` and `HttpRepositoryBuilder` (params `S, D, B, ResBody`; defaults `B = http_body_util::Empty<Bytes>`, `ResBody = hyper::body::Incoming`).
- Module split: `tuf/src/enforce_size_and_hash.rs` (`EnforceSizeAndHash`, crate-private) and `tuf-hyper/src/enforce_minimum_bitrate.rs` (`EnforceMinimumBitrate`); `tuf/src/util.rs` was deleted.

## Gotchas learned
- `HttpRepositoryBuilder::<_, Pouf1>::new(...)` forces the *defaults* for the trailing type params (B/ResBody), so a mock returning `Response<Full<Bytes>>` needs all 4 params or a result type annotation. Hidden tests therefore use 4-param turbofish or annotations.
- Auto traits: use `PhantomData<fn() -> B>` for body-type markers so `HttpRepository: Send + Sync` only depends on the service (allows `UnsyncBoxBody`).
- Body streaming without `Unpin`: `Box::into_pin(Box::new(body.into_data_stream().map_err(io::Error::other)))` then `.into_async_read()`.
- `S::Error: Into<Box<dyn Error + Send + Sync + 'static>>` is more permissive than `S::Error: Error` — accepts `String`, `&'static str`, `io::Error`, `Box<dyn ...>`.
- Wait for readiness with `tower::ServiceExt::ready().await` before `call` (a `Pending` poll must not give up).
- `http::StatusCode`'s `Display` is `"{code} {canonical reason}"` (e.g. `500 Internal Server Error`) — same in http 0.2 and 1.x.
- `thiserror` `#[source]` on a `Box<dyn Error + Send + Sync>` field works; the box itself is returned as the source.
- Percent-encoding set (URL path set, kept from the old code): `CONTROLS + ' ' + '"' + '<' + '>' + '`' + '#' + '?' + '{' + '}'`, applied per path component via `utf8_percent_encode`.
- `hyper::body::Incoming::channel()` is `pub(crate)` + cfg(test) — tests must use `Full`/`BoxBody`/`StreamBody` bodies.
- No git repo is present here; `Cargo.lock` is git-ignored and not checked in. Offline registry at `/usr/local/cargo/registry`, `CARGO_NET_OFFLINE=true`.
- Interop fixtures regenerate byte-identically (`interop-tests/tests/metadata/regenerate-metadata.sh`, fixed 2100-01-01 expiry).

## Test commands
```
cargo build --offline --workspace --lib --bins
cargo test  --offline --workspace --lib --bins --tests --no-fail-fast
```
Doc tests and benches are out of scope but `cargo test -p tuf-hyper` (with doctests) is also green.
