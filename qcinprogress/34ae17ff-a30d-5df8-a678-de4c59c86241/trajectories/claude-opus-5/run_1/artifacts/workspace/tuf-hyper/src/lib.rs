//! This crate provides a read-only [TUF] repository backend that fetches metadata and targets over
//! HTTP.
//!
//! [`HttpRepository`] is generic over a [`tower::Service`] that turns an [`http::Request`] into an
//! [`http::Response`], so it works with any HTTP client, optionally wrapped in arbitrary `tower`
//! middleware.
//!
//! # Example
//!
//! ```no_run
//! # use http_body_util::Empty;
//! # use hyper::body::Bytes;
//! # use hyper_util::client::legacy::Client;
//! # use hyper_util::rt::TokioExecutor;
//! # use tuf::pouf::Pouf1;
//! # use tuf_hyper::HttpRepositoryBuilder;
//! let client = Client::builder(TokioExecutor::new()).build_http::<Empty<Bytes>>();
//!
//! let repo = HttpRepositoryBuilder::<_, Pouf1>::new(
//!     "https://static.rust-lang.org/".parse().unwrap(),
//!     client,
//! )
//! .user_agent("rustup/1.4.0")
//! .build();
//! ```
//!
//! [TUF]: https://theupdateframework.github.io/

#![deny(missing_docs)]

mod enforce_minimum_bitrate;
mod repository;

pub use crate::repository::{HttpRepository, HttpRepositoryBuilder};
