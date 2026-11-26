//! Fetch and verify a target from a TUF repository served over HTTP.
//!
//! ```sh
//! cargo run --example fetch_target -- \
//!     --uri https://example.com/tuf/ \
//!     --root root.json \
//!     --local ./tuf \
//!     --target hello-world
//! ```

use clap::Parser;
use http::Uri;
use http_body_util::Empty;
use hyper::body::Bytes;
use hyper_util::client::legacy::Client;
use hyper_util::rt::TokioExecutor;
use std::fs;
use std::path::PathBuf;
use tuf::client::{Client as TufClient, Config};
use tuf::metadata::{RawSignedMetadata, RootMetadata, TargetPath};
use tuf::pouf::Pouf1;
use tuf::repository::FileSystemRepository;
use tuf::{Error, Result};
use tuf_hyper::HttpRepositoryBuilder;

#[derive(Parser)]
struct Args {
    /// Base URI of the remote TUF repository.
    #[arg(long)]
    uri: String,

    /// Path to the trusted root metadata.
    #[arg(long)]
    root: PathBuf,

    /// Directory the verified metadata and targets are written to.
    #[arg(long)]
    local: PathBuf,

    /// Target to fetch.
    #[arg(long)]
    target: String,
}

#[tokio::main]
async fn main() -> Result<()> {
    let args = Args::parse();

    let uri = args
        .uri
        .parse::<Uri>()
        .map_err(|err| Error::IllegalArgument(err.to_string()))?;

    let trusted_root: RawSignedMetadata<Pouf1, RootMetadata> =
        RawSignedMetadata::new(fs::read(&args.root)?);

    let local = FileSystemRepository::<Pouf1>::new(args.local);
    let remote = HttpRepositoryBuilder::<_, Pouf1>::new(
        uri,
        Client::builder(TokioExecutor::new()).build_http::<Empty<Bytes>>(),
    )
    .user_agent(concat!("tuf-hyper/", env!("CARGO_PKG_VERSION")))
    .build();

    let mut client =
        TufClient::with_trusted_root(Config::default(), &trusted_root, local, remote).await?;

    client.update().await?;
    client
        .fetch_target_to_local(&TargetPath::new(args.target)?)
        .await
}
