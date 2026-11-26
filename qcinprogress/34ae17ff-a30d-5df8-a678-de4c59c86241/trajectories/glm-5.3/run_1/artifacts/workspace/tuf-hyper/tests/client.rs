//! End to end tests that drive a [`tuf::client::Client`] against an HTTP repository.
//!
//! The repositories are built with the repository builder, written to a temporary directory, and
//! served over HTTP, so the requests a real client makes and the checks it performs on the data it
//! reads back are exercised over the wire.

use std::{
    collections::HashMap,
    convert::Infallible,
    net::SocketAddr,
    path::{Path, PathBuf},
    sync::Arc,
};

use futures_util::io::{AsyncReadExt, Cursor};
use hyper::body::{Bytes, Incoming};
use hyper::service::service_fn;
use hyper::{Request, Response, StatusCode};
use hyper_util::client::legacy::connect::HttpConnector;
use hyper_util::client::legacy::Client as HttpClient;
use hyper_util::rt::{TokioExecutor, TokioIo};
use http::Uri;
use http_body_util::{Empty, Full};
use tuf::client::{Client, Config};
use tuf::crypto::{Ed25519PrivateKey, PrivateKey, PublicKey};
use tuf::metadata::TargetPath;
use tuf::pouf::Pouf1;
use tuf::repository::{EphemeralRepository, FileSystemRepository};
use tuf::repo_builder::RepoBuilder;
use tuf::Result;
use tuf_hyper::HttpRepositoryBuilder;

use pretty_assertions::assert_eq;

const TARGET_PATH: &str = "foo-bar";
const TARGET: &[u8] = b"things fade, alternatives exclude";

/// A directory to hold the generated repository, removed when the value is dropped.
struct TempDir(PathBuf);

impl TempDir {
    fn new(name: &str) -> Self {
        let path = std::env::temp_dir().join(format!("tuf-hyper-{}-{}", name, std::process::id()));
        let _ = std::fs::remove_dir_all(&path);
        TempDir(path)
    }
}

impl Drop for TempDir {
    fn drop(&mut self) {
        let _ = std::fs::remove_dir_all(&self.0);
    }
}

/// Build a repository with a root, snapshot, targets, and timestamp role into `dir`, and return
/// the public key of the root role.
async fn build_repository(dir: &Path, consistent_snapshot: bool) -> Result<PublicKey> {
    let remote = FileSystemRepository::<Pouf1>::new(dir);

    // in real life, you wouldn't want these keys on the same machine ever
    let root_key = Ed25519PrivateKey::from_pkcs8(&Ed25519PrivateKey::pkcs8()?)?;
    let snapshot_key = Ed25519PrivateKey::from_pkcs8(&Ed25519PrivateKey::pkcs8()?)?;
    let targets_key = Ed25519PrivateKey::from_pkcs8(&Ed25519PrivateKey::pkcs8()?)?;
    let timestamp_key = Ed25519PrivateKey::from_pkcs8(&Ed25519PrivateKey::pkcs8()?)?;

    RepoBuilder::create(remote)
        .trusted_root_keys(&[&root_key])
        .trusted_snapshot_keys(&[&snapshot_key])
        .trusted_targets_keys(&[&targets_key])
        .trusted_timestamp_keys(&[&timestamp_key])
        .stage_root_with_builder(|builder| builder.consistent_snapshot(consistent_snapshot))
        .unwrap()
        .add_target(TargetPath::new(TARGET_PATH)?, Cursor::new(TARGET))
        .await
        .unwrap()
        .commit()
        .await
        .unwrap();

    Ok(root_key.public().clone())
}

/// Collect the files below `dir` as `(url path, contents)` pairs.
fn collect_files(dir: &Path, url_prefix: &str, files: &mut HashMap<String, Arc<[u8]>>) {
    for entry in std::fs::read_dir(dir).unwrap() {
        let entry = entry.unwrap();
        let path = entry.path();
        let url = format!("{}/{}", url_prefix, entry.file_name().to_string_lossy());

        if path.is_dir() {
            collect_files(&path, &url, files);
        } else {
            files.insert(url, std::fs::read(&path).unwrap().into());
        }
    }
}

/// The files of the repository in `dir`, keyed by the URL they are served at.
fn repository_files(dir: &Path) -> HashMap<String, Arc<[u8]>> {
    let mut files = HashMap::new();
    collect_files(dir, "", &mut files);
    files
}

/// Replace every target in `files` with `transform(target)`.
fn with_targets(
    files: &HashMap<String, Arc<[u8]>>,
    transform: &dyn Fn(&[u8]) -> Vec<u8>,
) -> HashMap<String, Arc<[u8]>> {
    files
        .iter()
        .map(|(url, body)| {
            let body = if url.starts_with("/targets/") {
                transform(body).into()
            } else {
                body.clone()
            };
            (url.clone(), body)
        })
        .collect()
}

/// Serve `files` until the test ends, and return the address it listens on.
async fn start_server(files: HashMap<String, Arc<[u8]>>) -> SocketAddr {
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
                        let response = match files.get(&path) {
                            Some(body) => Response::builder()
                                .status(StatusCode::OK)
                                .body(Full::new(Bytes::copy_from_slice(body)))
                                .unwrap(),
                            None => Response::builder()
                                .status(StatusCode::NOT_FOUND)
                                .body(Full::default())
                                .unwrap(),
                        };
                        Ok::<_, Infallible>(response)
                    }
                });

                let _ = hyper::server::conn::http1::Builder::new()
                    .serve_connection(TokioIo::new(stream), service)
                    .await;
            });
        }
    });

    addr
}

/// Update a client that trusts `root_key` from a repository at `addr` and read back the target it
/// fetches over HTTP.
///
/// The stream a client hands out re-checks the length and the hashes of the signed description
/// while it is read, so the returned bytes are only produced if the target matches its
/// description.
async fn fetch_target_from(addr: &SocketAddr, root_key: &PublicKey) -> Result<Vec<u8>> {
    let local = EphemeralRepository::<Pouf1>::new();
    let http_client: HttpClient<HttpConnector, Empty<Bytes>> =
        HttpClient::builder(TokioExecutor::new()).build_http();
    let uri: Uri = format!("http://{}/", addr).parse().unwrap();

    let remote = HttpRepositoryBuilder::<_, Pouf1, Empty<Bytes>, Incoming>::new(uri, http_client)
        .metadata_prefix(vec!["metadata".into()])
        .targets_prefix(vec!["targets".into()])
        .user_agent("tuf-hyper-test/1.0")
        .build();

    let mut client = Client::with_trusted_root_keys(
        Config::default(),
        tuf::metadata::MetadataVersion::Number(1),
        1,
        std::slice::from_ref(root_key),
        local,
        remote,
    )
    .await?;
    client.update().await?;

    let target_path = TargetPath::new(TARGET_PATH)?;
    let mut reader = client.fetch_target(&target_path).await?;
    let mut buf = Vec::new();
    reader.read_to_end(&mut buf).await?;
    Ok(buf)
}

/// Drive a full client run against the repository in `dir`, fetching the target over HTTP.
async fn run_client(dir: &Path, root_key: &PublicKey) -> Result<Vec<u8>> {
    let addr = start_server(repository_files(dir)).await;
    fetch_target_from(&addr, root_key).await
}

/// Drive a full client run against the repository in `dir`, but with every target served through
/// `transform` instead of its real contents.
async fn run_client_with_target(
    dir: &Path,
    root_key: &PublicKey,
    transform: &dyn Fn(&[u8]) -> Vec<u8>,
) -> Result<Vec<u8>> {
    let files = with_targets(&repository_files(dir), transform);
    let addr = start_server(files).await;
    fetch_target_from(&addr, root_key).await
}

#[tokio::test]
async fn client_fetches_targets_from_an_http_repository() {
    let dir = TempDir::new("not-consistent");
    let root_key = build_repository(&dir.0, false).await.unwrap();

    let target = run_client(&dir.0, &root_key).await.unwrap();
    assert_eq!(target, TARGET);
}

#[tokio::test]
async fn client_fetches_targets_from_an_http_repository_with_consistent_snapshots() {
    let dir = TempDir::new("consistent");
    let root_key = build_repository(&dir.0, true).await.unwrap();

    let target = run_client(&dir.0, &root_key).await.unwrap();
    assert_eq!(target, TARGET);
}

#[tokio::test]
async fn client_rejects_targets_that_do_not_match_their_description() {
    let cases: Vec<(&str, Box<dyn Fn(&[u8]) -> Vec<u8>>)> = vec![
        (
            "tampered",
            Box::new(|target: &[u8]| {
                let mut tampered = target.to_vec();
                tampered[0] ^= 0xff;
                tampered
            }),
        ),
        (
            "too long",
            Box::new(|target: &[u8]| {
                let mut extended = target.to_vec();
                extended.push(0x00);
                extended
            }),
        ),
        (
            "too short",
            Box::new(|target: &[u8]| target[..target.len() - 1].to_vec()),
        ),
        ("empty", Box::new(|_| Vec::new())),
    ];

    for (label, transform) in cases {
        let dir = TempDir::new("corrupt");
        let root_key = build_repository(&dir.0, false).await.unwrap();

        let err = run_client_with_target(&dir.0, &root_key, &transform)
            .await
            .err()
            .unwrap_or_else(|| panic!("the client accepted a target whose {} case failed", label));

        assert!(
            !err.to_string().is_empty(),
            "the reported error for the {} case has no message",
            label
        );
    }
}
