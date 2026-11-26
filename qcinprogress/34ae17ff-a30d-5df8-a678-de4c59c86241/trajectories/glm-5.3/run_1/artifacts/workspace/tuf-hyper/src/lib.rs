//! An HTTP repository backend for [`tuf`], built on hyper.
//!
//! The [`tuf`] crate provides the TUF client and the
//! [`tuf::repository::RepositoryProvider`] trait that a repository backend has to
//! implement. This crate provides such a backend for repositories that are served over
//! HTTP.
//!
//! The backend is generic over a [`tower::Service`] that issues the requests, so any HTTP
//! client may be used, including a hyper client wrapped in arbitrary tower middleware.
//!
//! # Example
//!
//! ```no_run
//! # use futures_executor::block_on;
//! # use std::path::PathBuf;
//! # use tuf::Result;
//! # use tuf::crypto::PublicKey;
//! # use tuf::client::{Client, Config};
//! # use tuf::metadata::{MetadataPath, MetadataVersion};
//! # use tuf::pouf::Pouf1;
//! # use tuf::repository::FileSystemRepository;
//! # use tuf_hyper::{HttpRepository, HttpRepositoryBuilder};
//! # use hyper_util::client::legacy::Client as HttpClient;
//! # use hyper_util::rt::TokioExecutor;
//! #
//! # const PUBLIC_KEY: &'static [u8] = include_bytes!("../../tuf/tests/ed25519/ed25519-1.pub");
//! #
//! # fn load_root_public_keys() -> Vec<PublicKey> {
//! #      vec![PublicKey::from_ed25519(PUBLIC_KEY).unwrap()]
//! # }
//! #
//! # fn main() -> Result<()> {
//! # block_on(async {
//! let root_public_keys = load_root_public_keys();
//! let local = FileSystemRepository::<Pouf1>::new(PathBuf::from("~/.rustup"));
//!
//! let http_client: HttpClient<_, http_body_util::Empty<hyper::body::Bytes>> =
//!     HttpClient::builder(TokioExecutor::new()).build_http();
//! let remote = HttpRepositoryBuilder::new_with_uri(
//!     "https://tuf.example.org/".parse().unwrap(),
//!     http_client,
//! )
//! .user_agent("rustup/1.4.0")
//! .build();
//!
//! let mut client = Client::with_trusted_root_keys(
//!     Config::default(),
//!     MetadataVersion::Number(1),
//!     1,
//!     &root_public_keys,
//!     local,
//!     remote,
//! ).await?;
//!
//! let _ = client.update().await?;
//! # Ok(())
//! # })
//! # }
//! ```

#![deny(missing_docs)]

mod enforce_minimum_bitrate;
mod repository;

pub use self::repository::{HttpRepository, HttpRepositoryBuilder};
