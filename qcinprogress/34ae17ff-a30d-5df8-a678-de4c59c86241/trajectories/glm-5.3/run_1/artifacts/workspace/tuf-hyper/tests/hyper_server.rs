//! Tests the HTTP repository backend against a real hyper client and server.
//!
//! These tests exercise the default response body type, [`hyper::body::Incoming`], over a real
//! HTTP/1.1 connection.

use std::{convert::Infallible, net::SocketAddr};

use futures_util::io::AsyncReadExt;
use hyper::body::{Bytes, Incoming};
use hyper::service::service_fn;
use hyper::{Request, Response, StatusCode};
use hyper_util::client::legacy::connect::HttpConnector;
use hyper_util::client::legacy::Client;
use hyper_util::rt::{TokioExecutor, TokioIo};
use http::Uri;
use http_body_util::{Empty, Full};
use tuf::error::Error;
use tuf::metadata::{MetadataPath, MetadataVersion, TargetPath};
use tuf::pouf::Pouf1;
use tuf::repository::RepositoryProvider;
use tuf_hyper::{HttpRepository, HttpRepositoryBuilder};

use assert_matches::assert_matches;
use pretty_assertions::assert_eq;

/// A file the test server serves.
#[derive(Clone, Debug)]
struct ServerFile {
    path: &'static str,
    status: StatusCode,
    body: &'static [u8],
}

impl ServerFile {
    /// A file that is served successfully.
    fn found(path: &'static str, body: &'static [u8]) -> Self {
        ServerFile {
            path,
            status: StatusCode::OK,
            body,
        }
    }
}

/// The response the test server serves when no entry matches the request path.
fn not_found() -> Response<Full<Bytes>> {
    Response::builder()
        .status(StatusCode::NOT_FOUND)
        .body(Full::default())
        .unwrap()
}

/// Serve `files` until the returned task is aborted, and return the address it listens on.
async fn start_server(files: Vec<ServerFile>) -> SocketAddr {
    let listener = tokio::net::TcpListener::bind("127.0.0.1:0").await.unwrap();
    let addr = listener.local_addr().unwrap();

    tokio::spawn(async move {
        loop {
            let stream = match listener.accept().await {
                Ok((stream, _)) => stream,
                Err(_) => break,
            };

            let files = files.clone();
            tokio::spawn(async move {
                let service = service_fn(move |req: Request<Incoming>| {
                    let path = req.uri().path().to_owned();
                    let files = files.clone();
                    async move {
                        Ok::<_, Infallible>(match files.iter().find(|file| file.path == path) {
                            Some(file) => Response::builder()
                                .status(file.status)
                                .body(Full::new(Bytes::from_static(file.body)))
                                .unwrap(),
                            None => not_found(),
                        })
                    }
                });

                // Serving the connection returns once the client closes it.
                let _ = hyper::server::conn::http1::Builder::new()
                    .serve_connection(TokioIo::new(stream), service)
                    .await;
            });
        }
    });

    addr
}

/// Build a repository backed by a real hyper client, serving from `addr`.
fn repository(
    addr: &SocketAddr,
    configure: impl FnOnce(
        HttpRepositoryBuilder<Client<HttpConnector, Empty<Bytes>>, Pouf1>,
    ) -> HttpRepositoryBuilder<Client<HttpConnector, Empty<Bytes>>, Pouf1>,
) -> HttpRepository<Client<HttpConnector, Empty<Bytes>>, Pouf1> {
    let client: Client<HttpConnector, Empty<Bytes>> =
        Client::builder(TokioExecutor::new()).build_http();

    let uri: Uri = format!("http://{}/", addr).parse().unwrap();
    configure(HttpRepositoryBuilder::new(uri, client)).build()
}

/// Read a stream handed out by a repository to the end.
async fn read_to_end(mut reader: Box<dyn futures_io::AsyncRead + Send + Unpin + '_>) -> Vec<u8> {
    let mut buf = Vec::new();
    reader.read_to_end(&mut buf).await.unwrap();
    buf
}

/// Extract the error a repository reports, or panic if the fetch succeeded.
///
/// The streams a repository hands out are not `Debug`, so `Result::unwrap_err` cannot be used.
async fn expect_err<'a>(
    fut: impl Future<Output = Result<Box<dyn futures_io::AsyncRead + Send + Unpin + 'a>, Error>>,
) -> Error {
    match fut.await {
        Ok(_) => panic!("expected the fetch to fail"),
        Err(err) => err,
    }
}

#[tokio::test]
async fn fetches_metadata_and_targets_from_a_hyper_server() {
    let files = vec![
        ServerFile::found("/metadata/1.root.json", b"the root metadata"),
        ServerFile::found("/metadata/timestamp.json", b"the timestamp metadata"),
        ServerFile::found("/targets/foo-bar", b"like tears in the rain"),
        ServerFile::found("/targets/big", &[0x42u8; 64 * 1024][..]),
    ];
    let addr = start_server(files).await;

    let repo = repository(&addr, |b| {
        b.metadata_prefix(vec!["metadata".into()])
            .targets_prefix(vec!["targets".into()])
    });

    let buf = read_to_end(
        repo.fetch_metadata(&MetadataPath::root(), MetadataVersion::Number(1))
            .await
            .unwrap(),
    )
    .await;
    assert_eq!(buf, b"the root metadata".to_vec());

    // The request for a specific version asks for the versioned filename, while the request
    // without a version asks for the bare filename.
    let timestamp = MetadataPath::timestamp();
    let buf = read_to_end(repo.fetch_metadata(&timestamp, MetadataVersion::None).await.unwrap())
        .await;
    assert_eq!(buf, b"the timestamp metadata".to_vec());

    let target_path = TargetPath::new("foo-bar").unwrap();
    let buf = read_to_end(repo.fetch_target(&target_path).await.unwrap()).await;
    assert_eq!(buf, b"like tears in the rain".to_vec());

    // Large payloads stream through unchanged as well.
    let target_path = TargetPath::new("big").unwrap();
    let buf = read_to_end(repo.fetch_target(&target_path).await.unwrap()).await;
    assert_eq!(buf, vec![0x42u8; 64 * 1024]);
}

#[tokio::test]
async fn reports_missing_resources_from_a_hyper_server() {
    let files = vec![ServerFile::found("/metadata/root.json", b"the root metadata")];
    let addr = start_server(files).await;

    let repo = repository(&addr, |b| b.metadata_prefix(vec!["metadata".into()]));

    // The server has no snapshot metadata, so the request for it ends in a 404.
    let snapshot = MetadataPath::snapshot();
    let err = expect_err(repo.fetch_metadata(&snapshot, MetadataVersion::None)).await;
    assert_eq!(err.to_string(), "metadata snapshot at version none not found");
    assert_matches!(
        err,
        Error::MetadataNotFound { path, version }
            if path == snapshot && version == MetadataVersion::None
    );

    // ... and there is no target at all.
    let target_path = TargetPath::new("missing-target").unwrap();
    let err = expect_err(repo.fetch_target(&target_path)).await;
    assert_eq!(err.to_string(), "target missing-target not found");
    assert_matches!(err, Error::TargetNotFound(path) if path == target_path);
}
