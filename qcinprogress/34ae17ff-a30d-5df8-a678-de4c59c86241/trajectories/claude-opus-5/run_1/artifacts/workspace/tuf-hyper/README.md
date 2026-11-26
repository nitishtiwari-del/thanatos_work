# tuf-hyper

A read-only HTTP repository backend for [`tuf`](../tuf), the Rust implementation of
[The Update Framework (TUF)](https://theupdateframework.github.io/).

The backend is generic over a [`tower::Service`] that turns an [`http::Request`] into an
[`http::Response`], so it can be used with any HTTP client built on top of hyper, optionally
wrapped in arbitrary `tower` middleware.

```rust,no_run
use http_body_util::Empty;
use hyper_util::client::legacy::Client;
use hyper_util::rt::TokioExecutor;
use tuf::pouf::Pouf1;
use tuf_hyper::HttpRepositoryBuilder;

let client = Client::builder(TokioExecutor::new()).build_http::<Empty<_>>();

let repo = HttpRepositoryBuilder::<_, Pouf1>::new(
    "https://static.rust-lang.org/".parse().unwrap(),
    client,
)
.user_agent("rustup/1.4.0")
.build();
```

## License

Licensed under either of [Apache License, Version 2.0](../LICENSE-APACHE) or
[MIT license](../LICENSE-MIT) at your option.
