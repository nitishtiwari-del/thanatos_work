use assert_matches::assert_matches;
use futures_executor::block_on;
use futures_util::io::AsyncReadExt as _;
use http::header::USER_AGENT;
use http::{Request, Response, StatusCode, Uri};
use http_body_util::{Empty, Full};
use hyper::body::Bytes;
use pretty_assertions::assert_eq;
use std::future::{Ready, ready};
use std::io;
use std::sync::{Arc, Mutex};
use std::task::{Context, Poll};
use tower::{Service, ServiceExt as _};
use tuf::Error;
use tuf::metadata::{MetadataPath, MetadataVersion, TargetPath};
use tuf::pouf::Pouf1;
use tuf::repository::RepositoryProvider;
use tuf_hyper::HttpRepositoryBuilder;

/// A builder for the test services below, which all answer with a `Full<Bytes>` body.
type Builder<S> = HttpRepositoryBuilder<S, Pouf1, Empty<Bytes>, Full<Bytes>>;

type Requests = Arc<Mutex<Vec<Request<Empty<Bytes>>>>>;

/// A service that records every request it receives, and answers each one with the same status and
/// body.
#[derive(Clone)]
struct Responder {
    requests: Requests,
    status: StatusCode,
    body: &'static [u8],
}

impl Responder {
    fn new(status: StatusCode, body: &'static [u8]) -> Self {
        Responder {
            requests: Requests::default(),
            status,
            body,
        }
    }

    fn requests(&self) -> Requests {
        Arc::clone(&self.requests)
    }

    fn uris(&self) -> Vec<String> {
        self.requests
            .lock()
            .unwrap()
            .iter()
            .map(|req| req.uri().to_string())
            .collect()
    }
}

impl Service<Request<Empty<Bytes>>> for Responder {
    type Response = Response<Full<Bytes>>;
    type Error = io::Error;
    type Future = Ready<Result<Self::Response, Self::Error>>;

    fn poll_ready(&mut self, _cx: &mut Context<'_>) -> Poll<Result<(), Self::Error>> {
        Poll::Ready(Ok(()))
    }

    fn call(&mut self, req: Request<Empty<Bytes>>) -> Self::Future {
        self.requests.lock().unwrap().push(req);

        ready(Ok(Response::builder()
            .status(self.status)
            .body(Full::new(Bytes::from_static(self.body)))
            .unwrap()))
    }
}

/// A service that fails while reporting its readiness.
#[derive(Clone)]
struct NotReadyService;

impl Service<Request<Empty<Bytes>>> for NotReadyService {
    type Response = Response<Full<Bytes>>;
    type Error = io::Error;
    type Future = Ready<Result<Self::Response, Self::Error>>;

    fn poll_ready(&mut self, _cx: &mut Context<'_>) -> Poll<Result<(), Self::Error>> {
        Poll::Ready(Err(io::Error::other("readiness failed")))
    }

    fn call(&mut self, _req: Request<Empty<Bytes>>) -> Self::Future {
        unreachable!("the service never becomes ready")
    }
}

/// A service that reports itself as pending the first time its readiness is polled.
#[derive(Clone)]
struct PendingOnceService {
    inner: Responder,
    polled: bool,
}

impl Service<Request<Empty<Bytes>>> for PendingOnceService {
    type Response = Response<Full<Bytes>>;
    type Error = io::Error;
    type Future = Ready<Result<Self::Response, Self::Error>>;

    fn poll_ready(&mut self, cx: &mut Context<'_>) -> Poll<Result<(), Self::Error>> {
        if self.polled {
            self.inner.poll_ready(cx)
        } else {
            self.polled = true;
            cx.waker().wake_by_ref();
            Poll::Pending
        }
    }

    fn call(&mut self, req: Request<Empty<Bytes>>) -> Self::Future {
        self.inner.call(req)
    }
}

fn uri(uri: &str) -> Uri {
    uri.parse().unwrap()
}

fn metadata_path(path: &str) -> MetadataPath {
    MetadataPath::new(path.to_owned()).unwrap()
}

fn target_path(path: &str) -> TargetPath {
    TargetPath::new(path.to_owned()).unwrap()
}

#[test]
fn fetch_metadata_streams_the_response_body() {
    block_on(async {
        for body in [&b"wat"[..], &[0x42; 128 * 1024][..]] {
            let responder = Responder::new(StatusCode::OK, body);
            let repo = Builder::new(
                uri("http://example.com/"),
                responder.clone(),
            )
            .build();

            let mut reader = repo
                .fetch_metadata(&MetadataPath::root(), MetadataVersion::None)
                .await
                .unwrap();

            let mut buf = Vec::new();
            reader.read_to_end(&mut buf).await.unwrap();

            assert_eq!(buf, body);
            assert_eq!(responder.uris(), ["http://example.com/root.json"]);
        }
    })
}

#[test]
fn fetch_target_streams_the_response_body() {
    block_on(async {
        for body in [&b"wat"[..], &[0x42; 128 * 1024][..]] {
            let responder = Responder::new(StatusCode::OK, body);
            let repo = Builder::new(
                uri("http://example.com/"),
                responder.clone(),
            )
            .build();

            let mut reader = repo.fetch_target(&target_path("foo/bar")).await.unwrap();

            let mut buf = Vec::new();
            reader.read_to_end(&mut buf).await.unwrap();

            assert_eq!(buf, body);
            assert_eq!(responder.uris(), ["http://example.com/foo/bar"]);
        }
    })
}

#[test]
fn fetch_builds_the_request_uri_from_the_prefixes_and_the_resource_path() {
    block_on(async {
        let responder = Responder::new(StatusCode::OK, b"");
        let repo = Builder::new(
            uri("http://example.com/base/?token=1"),
            responder.clone(),
        )
        .metadata_prefix(vec!["meta".into(), "data".into()])
        .targets_prefix(vec!["targets".into()])
        .build();

        repo.fetch_metadata(&metadata_path("foo/bar"), MetadataVersion::Number(1))
            .await
            .unwrap();
        repo.fetch_metadata(&metadata_path("foo/bar"), MetadataVersion::None)
            .await
            .unwrap();
        repo.fetch_target(&target_path("chars to encode#{}`é"))
            .await
            .unwrap();

        assert_eq!(
            responder.uris(),
            [
                "http://example.com/base/meta/data/foo/1.bar.json?token=1",
                "http://example.com/base/meta/data/foo/bar.json?token=1",
                "http://example.com/base/targets/chars%20to%20encode%23%7B%7D%60%C3%A9?token=1",
            ]
        );
    })
}

#[test]
fn fetch_sends_a_user_agent_header() {
    block_on(async {
        let responder = Responder::new(StatusCode::OK, b"");

        let repo =
            Builder::new(uri("http://example.com/"), responder.clone())
                .build();
        repo.fetch_target(&target_path("foo")).await.unwrap();

        let repo =
            Builder::new(uri("http://example.com/"), responder.clone())
                .user_agent("rust-tuf/test")
                .build();
        repo.fetch_target(&target_path("foo")).await.unwrap();

        let requests = responder.requests();
        let requests = requests.lock().unwrap();
        let user_agents = requests
            .iter()
            .map(|req| req.headers().get(USER_AGENT).unwrap().to_str().unwrap())
            .collect::<Vec<_>>();

        assert_eq!(user_agents, ["rust-tuf", "rust-tuf/test"]);
    })
}

#[test]
fn fetch_passes_the_request_through_middleware() {
    block_on(async {
        let responder = Responder::new(StatusCode::OK, b"");
        let client = responder.clone().map_request(|mut req: Request<_>| {
            req.headers_mut()
                .insert("x-middleware", "visited".parse().unwrap());
            req
        });

        let repo =
            Builder::new(uri("http://example.com/"), client).build();
        repo.fetch_target(&target_path("foo")).await.unwrap();

        let requests = responder.requests();
        let requests = requests.lock().unwrap();
        let req = requests.first().unwrap();

        assert_eq!(req.uri().to_string(), "http://example.com/foo");
        assert_eq!(req.headers().get("x-middleware").unwrap(), "visited");
    })
}

#[test]
fn fetch_not_found_is_reported_as_a_missing_resource() {
    block_on(async {
        let responder = Responder::new(StatusCode::NOT_FOUND, b"");
        let repo =
            Builder::new(uri("http://example.com/"), responder).build();

        let err = repo
            .fetch_metadata(&metadata_path("foo"), MetadataVersion::Number(3))
            .await
            .err()
            .unwrap();
        assert_matches!(err, Error::MetadataNotFound { path, version } => {
            assert_eq!(path, metadata_path("foo"));
            assert_eq!(version, MetadataVersion::Number(3));
        });

        let err = repo.fetch_target(&target_path("foo")).await.err().unwrap();
        assert_matches!(err, Error::TargetNotFound(path) => {
            assert_eq!(path, target_path("foo"));
        });
    })
}

#[test]
fn fetch_other_status_is_reported_as_a_bad_http_status() {
    block_on(async {
        let responder = Responder::new(StatusCode::INTERNAL_SERVER_ERROR, b"");
        let repo = Builder::new(uri("http://example.com/"), responder)
            .metadata_prefix(vec!["meta".into()])
            .build();

        let err = repo
            .fetch_metadata(&MetadataPath::root(), MetadataVersion::None)
            .await
            .err()
            .unwrap();
        assert_matches!(err, Error::BadHttpStatus { ref uri, code } => {
            assert_eq!(uri, "http://example.com/meta/root.json");
            assert_eq!(code, StatusCode::INTERNAL_SERVER_ERROR);
        });
        assert_eq!(
            err.to_string(),
            "error getting http://example.com/meta/root.json: \
             request failed with status code 500 Internal Server Error"
        );

        let err = repo.fetch_target(&target_path("foo")).await.err().unwrap();
        assert_matches!(err, Error::BadHttpStatus { uri, code } => {
            assert_eq!(uri, "http://example.com/foo");
            assert_eq!(code, StatusCode::INTERNAL_SERVER_ERROR);
        });
    })
}

#[test]
fn fetch_reports_a_service_failure_as_a_repository_error() {
    block_on(async {
        let repo =
            Builder::new(uri("http://example.com/"), NotReadyService)
                .build();

        let err = repo.fetch_target(&target_path("foo")).await.err().unwrap();
        assert_matches!(err, Error::Repository { ref uri, ref err } => {
            assert_eq!(uri, "http://example.com/foo");
            assert_eq!(err.to_string(), "readiness failed");
        });
        assert_eq!(
            err.to_string(),
            "repository backend error for http://example.com/foo"
        );

        let failing = tower::service_fn(|_req: Request<Empty<Bytes>>| async {
            Err::<Response<Full<Bytes>>, io::Error>(io::Error::other("call failed"))
        });
        let repo =
            Builder::new(uri("http://example.com/"), failing).build();

        let err = repo
            .fetch_metadata(&MetadataPath::root(), MetadataVersion::None)
            .await
            .err()
            .unwrap();
        assert_matches!(err, Error::Repository { uri, err } => {
            assert_eq!(uri, "http://example.com/root.json");
            assert_eq!(err.to_string(), "call failed");
        });
    })
}

#[test]
fn fetch_waits_for_the_service_to_become_ready() {
    block_on(async {
        let responder = Responder::new(StatusCode::OK, b"wat");
        let repo = Builder::new(
            uri("http://example.com/"),
            PendingOnceService {
                inner: responder.clone(),
                polled: false,
            },
        )
        .build();

        let mut reader = repo.fetch_target(&target_path("foo")).await.unwrap();
        let mut buf = String::new();
        reader.read_to_string(&mut buf).await.unwrap();

        assert_eq!(buf, "wat");
        assert_eq!(responder.uris(), ["http://example.com/foo"]);
    })
}

#[test]
fn builder_constructors_are_equivalent_and_setters_are_independent() {
    block_on(async {
        let responder = Responder::new(StatusCode::OK, b"");

        let repos = [
            Builder::new(uri("http://example.com/"), responder.clone())
                .build(),
            Builder::new_with_uri(
                uri("http://example.com/"),
                responder.clone(),
            )
            .build(),
            Builder::new_with_body(
                uri("http://example.com/"),
                responder.clone(),
            )
            .build(),
            Builder::new_with_uri_and_body(
                uri("http://example.com/"),
                responder.clone(),
            )
            .build(),
        ];

        for repo in &repos {
            repo.fetch_target(&target_path("foo")).await.unwrap();
        }

        assert_eq!(responder.uris(), ["http://example.com/foo"; 4]);

        let repo =
            Builder::new(uri("http://example.com/"), responder.clone())
                .user_agent("rust-tuf/test")
                .metadata_prefix(vec!["meta".into()])
                .targets_prefix(vec!["targets".into()])
                .min_bytes_per_second(1)
                .build();

        // The repository can be used through the `RepositoryProvider` trait.
        let repo: Box<dyn RepositoryProvider<Pouf1> + Send + Sync> = Box::new(repo);

        repo.fetch_metadata(&MetadataPath::root(), MetadataVersion::None)
            .await
            .unwrap();
        repo.fetch_target(&target_path("foo")).await.unwrap();

        assert_eq!(
            responder.uris()[4..],
            [
                "http://example.com/meta/root.json",
                "http://example.com/targets/foo",
            ]
        );
    })
}

#[test]
fn fetch_from_a_hyper_server() {
    let rt = tokio::runtime::Builder::new_current_thread()
        .enable_all()
        .build()
        .unwrap();

    rt.block_on(async {
        let listener = tokio::net::TcpListener::bind("127.0.0.1:0").await.unwrap();
        let addr = listener.local_addr().unwrap();

        let server = tokio::spawn(async move {
            let (stream, _) = listener.accept().await.unwrap();

            hyper::server::conn::http1::Builder::new()
                .serve_connection(
                    hyper_util::rt::TokioIo::new(stream),
                    hyper::service::service_fn(|req: Request<hyper::body::Incoming>| async move {
                        if req.uri().path() == "/root.json" {
                            Ok::<_, io::Error>(Response::new(Full::new(Bytes::from_static(
                                b"the root",
                            ))))
                        } else {
                            Ok(Response::builder()
                                .status(StatusCode::NOT_FOUND)
                                .body(Full::default())
                                .unwrap())
                        }
                    }),
                )
                .await
                .unwrap()
        });

        let client =
            hyper_util::client::legacy::Client::builder(hyper_util::rt::TokioExecutor::new())
                .build_http::<Empty<Bytes>>();

        // The response body defaults to `hyper::body::Incoming`.
        let repo = HttpRepositoryBuilder::<_, Pouf1>::new(
            format!("http://{addr}/").parse::<Uri>().unwrap(),
            client,
        )
        .build();

        let mut reader = repo
            .fetch_metadata(&MetadataPath::root(), MetadataVersion::None)
            .await
            .unwrap();
        let mut buf = String::new();
        reader.read_to_string(&mut buf).await.unwrap();
        assert_eq!(buf, "the root");
        drop(reader);

        let err = repo
            .fetch_metadata(&MetadataPath::snapshot(), MetadataVersion::None)
            .await
            .err()
            .unwrap();
        assert_matches!(err, Error::MetadataNotFound { path, .. } => {
            assert_eq!(path, MetadataPath::snapshot());
        });

        // Close the connection so the server task can finish.
        drop(repo);
        server.await.unwrap();
    });
}
