//! Integration tests for the HTTP repository backend.
//!
//! The tests use hand written `tower::Service` implementations in place of an HTTP client, so the
//! request URIs, the request headers, and the mapping from response statuses to errors can be
//! asserted directly.

use std::{
    convert::Infallible,
    error::Error as _,
    fmt,
    future::Ready,
    sync::{Arc, Mutex},
    task::{Context, Poll},
};

use assert_matches::assert_matches;
use futures_executor::block_on;
use futures_util::io::AsyncReadExt;
use http::{HeaderMap, HeaderValue, Method, Request, Response, StatusCode, Uri};
use http_body_util::combinators::BoxBody;
use http_body_util::{BodyExt as _, Empty, Full, StreamBody};
use hyper::body::{Body, Bytes, Frame};
use tuf::error::Error;
use tuf::metadata::{MetadataPath, MetadataVersion, TargetPath};
use tuf::pouf::Pouf1;
use tuf::repository::RepositoryProvider;
use tower::{Service, ServiceExt};
use tuf_hyper::{HttpRepository, HttpRepositoryBuilder};

use pretty_assertions::assert_eq;

/// The error the mock services report when they are told to fail.
#[derive(Clone, Debug)]
struct ServiceError(String);

impl ServiceError {
    fn new(message: &str) -> Self {
        ServiceError(message.into())
    }
}

impl fmt::Display for ServiceError {
    fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
        f.write_str(&self.0)
    }
}

impl std::error::Error for ServiceError {}

/// The parts of a request that the mock services record.
#[derive(Clone, Debug)]
struct RecordedRequest {
    method: Method,
    uri: Uri,
    headers: HeaderMap,
}

impl RecordedRequest {
    fn method(&self) -> &Method {
        &self.method
    }

    fn uri(&self) -> &Uri {
        &self.uri
    }

    fn header(&self, name: &'static str) -> &HeaderValue {
        self.headers.get(name).unwrap_or_else(|| {
            panic!("no {} header in the recorded request: {:?}", name, self.headers)
        })
    }
}

/// A tower service that records the requests it serves and replies with a canned response.
///
/// The service is generic over the request body type, so it can be used with any request body the
/// repository is configured to send.
#[derive(Clone)]
struct MockService {
    requests: Arc<Mutex<Vec<RecordedRequest>>>,
    status: StatusCode,
    body: Bytes,
    fail_ready: Option<ServiceError>,
    fail_call: Option<ServiceError>,
    /// Report `Pending` on the first readiness poll before becoming ready.
    pending_once: bool,
}

impl MockService {
    /// A service that answers every request with `200 OK` and an empty body.
    fn new() -> Self {
        MockService {
            requests: Arc::new(Mutex::new(Vec::new())),
            status: StatusCode::OK,
            body: Bytes::new(),
            fail_ready: None,
            fail_call: None,
            pending_once: false,
        }
    }

    /// Serve the given status for every request.
    fn with_status(mut self, status: StatusCode) -> Self {
        self.status = status;
        self
    }

    /// Serve the given body for every request.
    fn with_body(mut self, body: impl Into<Bytes>) -> Self {
        self.body = body.into();
        self
    }

    /// A service that fails its readiness check.
    fn failing_ready(err: ServiceError) -> Self {
        MockService {
            fail_ready: Some(err),
            ..MockService::new()
        }
    }

    /// A service that fails the request.
    fn failing_call(err: ServiceError) -> Self {
        MockService {
            fail_call: Some(err),
            ..MockService::new()
        }
    }

    /// A service that is not ready on the first readiness poll.
    fn not_ready_once(mut self) -> Self {
        self.pending_once = true;
        self
    }

    /// The requests this service has served so far.
    fn requests(&self) -> Vec<RecordedRequest> {
        self.requests.lock().unwrap().clone()
    }

    /// The single request this service has served.
    fn request(&self) -> RecordedRequest {
        let requests = self.requests();
        assert_eq!(requests.len(), 1, "expected exactly one served request");
        requests.into_iter().next().unwrap()
    }
}

impl<B> Service<Request<B>> for MockService
where
    B: Body,
{
    type Response = Response<Full<Bytes>>;
    type Error = ServiceError;
    type Future = Ready<Result<Response<Full<Bytes>>, ServiceError>>;

    fn poll_ready(&mut self, cx: &mut Context<'_>) -> Poll<Result<(), Self::Error>> {
        if self.pending_once {
            self.pending_once = false;
            // Reschedule the task so that the pending readiness poll is observed by the caller
            // without stalling the executor.
            cx.waker().wake_by_ref();
            return Poll::Pending;
        }

        match self.fail_ready.clone() {
            Some(err) => Poll::Ready(Err(err)),
            None => Poll::Ready(Ok(())),
        }
    }

    fn call(&mut self, req: Request<B>) -> Self::Future {
        self.requests.lock().unwrap().push(RecordedRequest {
            method: req.method().clone(),
            uri: req.uri().clone(),
            headers: req.headers().clone(),
        });

        match self.fail_call.clone() {
            Some(err) => std::future::ready(Err(err)),
            None => {
                let response = Response::builder()
                    .status(self.status)
                    .body(Full::new(self.body.clone()))
                    .unwrap();
                std::future::ready(Ok(response))
            }
        }
    }
}

/// A tower middleware that records the requests it inspects and annotates them with a header.
#[derive(Clone)]
struct Middleware<S> {
    inner: S,
    requests: Arc<Mutex<Vec<RecordedRequest>>>
}

impl<S> Middleware<S> {
    fn new(inner: S) -> Self {
        Middleware {
            inner,
            requests: Arc::new(Mutex::new(Vec::new())),
        }
    }
}

impl<S> Service<Request<Empty<Bytes>>> for Middleware<S>
where
    S: Service<Request<Empty<Bytes>>, Response = Response<Full<Bytes>>, Error = ServiceError>
        + Clone
        + Send
        + 'static,
{
    type Response = S::Response;
    type Error = S::Error;
    type Future = tower::util::Oneshot<S, Request<Empty<Bytes>>>;

    fn poll_ready(&mut self, cx: &mut Context<'_>) -> Poll<Result<(), Self::Error>> {
        self.inner.poll_ready(cx)
    }

    fn call(&mut self, mut req: Request<Empty<Bytes>>) -> Self::Future {
        self.requests.lock().unwrap().push(RecordedRequest {
            method: req.method().clone(),
            uri: req.uri().clone(),
            headers: req.headers().clone(),
        });
        req.headers_mut()
            .insert("x-middleware", HeaderValue::from_static("applied"));
        self.inner.clone().oneshot(req)
    }
}

/// A tower service that answers with a body served one data frame at a time.
#[derive(Clone)]
struct ChunkedService {
    status: StatusCode,
    chunks: Vec<Bytes>,
}

impl Service<Request<Empty<Bytes>>> for ChunkedService {
    type Response = Response<BoxBody<Bytes, Infallible>>;
    type Error = ServiceError;
    type Future = Ready<Result<Response<BoxBody<Bytes, Infallible>>, ServiceError>>;

    fn poll_ready(&mut self, _cx: &mut Context<'_>) -> Poll<Result<(), Self::Error>> {
        Poll::Ready(Ok(()))
    }

    fn call(&mut self, _req: Request<Empty<Bytes>>) -> Self::Future {
        let frames = self
            .chunks
            .clone()
            .into_iter()
            .map(|chunk| Ok::<_, Infallible>(Frame::data(chunk)));
        let body = StreamBody::new(futures_util::stream::iter(frames)).boxed();

        let response = Response::builder()
            .status(self.status)
            .body(body)
            .unwrap();
        std::future::ready(Ok(response))
    }
}

/// Build a repository rooted at `base_uri` that answers requests through `service`.
///
/// The service may report any error type the backend can box, so services built from closures,
/// clients, and tower middleware all work.
fn repository<S, ResBody>(base_uri: &str, service: S) -> HttpRepository<S, Pouf1, Empty<Bytes>, ResBody>
where
    S: Service<Request<Empty<Bytes>>, Response = Response<ResBody>>
        + Clone
        + Send
        + 'static,
    S::Future: Send,
    S::Error: Into<Box<dyn std::error::Error + Send + Sync + 'static>>,
    ResBody: Body + Send + 'static,
    ResBody::Data: AsRef<[u8]> + Send,
    ResBody::Error: Into<Box<dyn std::error::Error + Send + Sync + 'static>>,
{
    HttpRepositoryBuilder::new(base_uri.parse().unwrap(), service).build()
}

/// Build a repository rooted at `base_uri` that answers requests through `service`, reading its
/// configuration from `configure`.
fn configured_repository<S, ResBody>(
    base_uri: &str,
    service: S,
    configure: impl FnOnce(
        HttpRepositoryBuilder<S, Pouf1, Empty<Bytes>, ResBody>,
    ) -> HttpRepositoryBuilder<S, Pouf1, Empty<Bytes>, ResBody>,
) -> HttpRepository<S, Pouf1, Empty<Bytes>, ResBody>
where
    S: Service<Request<Empty<Bytes>>, Response = Response<ResBody>>
        + Clone
        + Send
        + 'static,
    S::Future: Send,
    S::Error: Into<Box<dyn std::error::Error + Send + Sync + 'static>>,
    ResBody: Body + Send + 'static,
    ResBody::Data: AsRef<[u8]> + Send,
    ResBody::Error: Into<Box<dyn std::error::Error + Send + Sync + 'static>>,
{
    configure(HttpRepositoryBuilder::new(
        base_uri.parse().unwrap(),
        service,
    ))
    .build()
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

/// Read a stream handed out by a repository to the end.
async fn read_to_end(mut reader: Box<dyn futures_io::AsyncRead + Send + Unpin + '_>) -> Vec<u8> {
    let mut buf = Vec::new();
    reader.read_to_end(&mut buf).await.unwrap();
    buf
}

// --------------------------------------------------------------------------------------------- //
// request URIs
// --------------------------------------------------------------------------------------------- //

#[test]
fn request_uris_extend_the_base_uri_with_the_prefixes_and_components() {
    block_on(async {
        let service = MockService::new();
        let repo = configured_repository("http://example.com/one", service.clone(), |b| {
            b.metadata_prefix(vec!["meta".into()])
                .targets_prefix(vec!["targets".into()])
        });

        let meta_path = MetadataPath::new("role").unwrap();
        let reader = repo
            .fetch_metadata(&meta_path, MetadataVersion::None)
            .await
            .unwrap();
        drop(reader);

        let target_path = TargetPath::new("batty/moody").unwrap();
        let reader = repo.fetch_target(&target_path).await.unwrap();
        drop(reader);

        let requests = service.requests();
        assert_eq!(requests.len(), 2);
        assert_eq!(
            requests[0].uri().to_string(),
            "http://example.com/one/meta/role.json"
        );
        assert_eq!(
            requests[1].uri().to_string(),
            "http://example.com/one/targets/batty/moody"
        );
    });
}

#[test]
fn request_uris_drop_a_trailing_slash() {
    block_on(async {
        let service = MockService::new();
        let repo = repository("http://example.com/one/", service.clone());

        let target_path = TargetPath::new("target").unwrap();
        let reader = repo.fetch_target(&target_path).await.unwrap();
        drop(reader);

        assert_eq!(
            service.request().uri().to_string(),
            "http://example.com/one/target"
        );
    });
}

#[test]
fn request_uris_preserve_the_query_of_the_base_uri() {
    block_on(async {
        let service = MockService::new();
        let repo = repository("http://example.com/one?test=1", service.clone());

        let target_path = TargetPath::new("target").unwrap();
        let reader = repo.fetch_target(&target_path).await.unwrap();
        drop(reader);

        assert_eq!(
            service.request().uri().to_string(),
            "http://example.com/one/target?test=1"
        );
    });
}

#[test]
fn request_uris_percent_encode_path_components() {
    block_on(async {
        let service = MockService::new();
        let repo = repository("http://example.com/one", service.clone());

        let target_path = TargetPath::new("chars to encode#").unwrap();
        let reader = repo.fetch_target(&target_path).await.unwrap();
        drop(reader);

        assert_eq!(
            service.request().uri().to_string(),
            "http://example.com/one/chars%20to%20encode%23"
        );
    });
}

#[test]
fn request_uris_percent_encode_unsafe_bytes() {
    block_on(async {
        for (component, encoded) in [
            ("{}", "%7B%7D"),
            ("`", "%60"),
            ("a b#c d{e}f`g", "a%20b%23c%20d%7Be%7Df%60g"),
            ("café", "caf%C3%A9"),
            ("日本語", "%E6%97%A5%E6%9C%AC%E8%AA%9E"),
        ] {
            let service = MockService::new();
            let repo = repository("http://example.com/one", service.clone());

            let target_path = TargetPath::new(component).unwrap();
            let reader = repo.fetch_target(&target_path).await.unwrap();
            drop(reader);

            assert_eq!(
                service.request().uri().to_string(),
                format!("http://example.com/one/{}", encoded),
                "unexpected encoding for {:?}",
                component
            );
        }
    });
}

#[test]
fn request_uris_keep_safe_bytes() {
    block_on(async {
        for component in ["~!$&'()*+,;=@_-.", "[]^", "percent%20already", "a/b"] {
            let service = MockService::new();
            let repo = repository("http://example.com/one", service.clone());

            let target_path = TargetPath::new(component).unwrap();
            let reader = repo.fetch_target(&target_path).await.unwrap();
            drop(reader);

            assert_eq!(
                service.request().uri().to_string(),
                format!("http://example.com/one/{}", component),
                "unexpected encoding for {:?}",
                component
            );
        }
    });
}

#[test]
fn request_uris_keep_an_ipv6_zone_id() {
    block_on(async {
        let service = MockService::new();
        let repo = repository("http://[aaaa::aaaa:aaaa:aaaa:1234%252]:80", service.clone());

        let target_path = TargetPath::new("target").unwrap();
        let reader = repo.fetch_target(&target_path).await.unwrap();
        drop(reader);

        assert_eq!(
            service.request().uri().to_string(),
            "http://[aaaa::aaaa:aaaa:aaaa:1234%252]:80/target"
        );
    });
}

#[test]
fn versioned_metadata_asks_for_a_version_prefixed_filename() {
    block_on(async {
        let service = MockService::new();
        let repo = repository("http://example.com/one", service.clone());

        let meta_path = MetadataPath::new("targets").unwrap();
        let reader = repo
            .fetch_metadata(&meta_path, MetadataVersion::Number(12))
            .await
            .unwrap();
        drop(reader);

        assert_eq!(
            service.request().uri().to_string(),
            "http://example.com/one/12.targets.json"
        );
    });
}

#[test]
fn unversioned_metadata_asks_for_the_bare_filename() {
    block_on(async {
        let service = MockService::new();
        let repo = repository("http://example.com/one", service.clone());

        let meta_path = MetadataPath::new("targets").unwrap();
        let reader = repo
            .fetch_metadata(&meta_path, MetadataVersion::None)
            .await
            .unwrap();
        drop(reader);

        assert_eq!(
            service.request().uri().to_string(),
            "http://example.com/one/targets.json"
        );
    });
}

// --------------------------------------------------------------------------------------------- //
// request headers
// --------------------------------------------------------------------------------------------- //

#[test]
fn requests_carry_the_default_user_agent() {
    block_on(async {
        let service = MockService::new();
        let repo = repository("http://example.com/one", service.clone());

        let target_path = TargetPath::new("target").unwrap();
        let reader = repo.fetch_target(&target_path).await.unwrap();
        drop(reader);

        let request = service.request();
        assert_eq!(request.method(), &Method::GET);
        assert_eq!(request.header("user-agent"), "rust-tuf");
    });
}

#[test]
fn requests_carry_the_configured_user_agent_prefix() {
    block_on(async {
        let service = MockService::new();
        let repo = configured_repository("http://example.com/one", service.clone(), |b| {
            b.user_agent("rustup/1.4.0")
        });

        let target_path = TargetPath::new("target").unwrap();
        let reader = repo.fetch_target(&target_path).await.unwrap();
        drop(reader);

        assert_eq!(service.request().header("user-agent"), "rustup/1.4.0");
    });
}

#[test]
fn tower_middleware_sees_and_modifies_requests() {
    block_on(async {
        let service = MockService::new().with_body(b"ok".to_vec());
        let middleware = Middleware::new(service.clone());

        let repo = configured_repository("http://example.com/one", middleware.clone(), |b| {
            b.user_agent("middleware-test/1.0")
        });

        let meta_path = MetadataPath::new("role").unwrap();
        let buf = read_to_end(repo.fetch_metadata(&meta_path, MetadataVersion::None).await.unwrap())
            .await;
        assert_eq!(buf, b"ok".to_vec());

        // The middleware saw the request the repository built, and the change it made reached the
        // inner service.
        let seen = middleware.requests.lock().unwrap();
        assert_eq!(seen.len(), 1);
        assert_eq!(seen[0].header("user-agent"), "middleware-test/1.0");
        assert_eq!(seen[0].uri().to_string(), "http://example.com/one/role.json");

        let inner = service.request();
        assert_eq!(inner.header("x-middleware"), "applied");
        assert_eq!(inner.uri().to_string(), "http://example.com/one/role.json");
    });
}

#[test]
fn the_service_may_be_a_closure() {
    block_on(async {
        // `tower::service_fn` builds a service from a plain closure, and the error it reports
        // may be any type the backend can box, `String` included.
        let service = tower::service_fn(|req: Request<Empty<Bytes>>| async move {
            if req.uri().path().ends_with("missing") {
                return Err("no such resource".to_string());
            }
            Ok(Response::new(Full::new(Bytes::from_static(b"from a closure"))))
        });
        let repo = repository("http://example.com/one", service);

        let target_path = TargetPath::new("target").unwrap();
        let buf = read_to_end(repo.fetch_target(&target_path).await.unwrap()).await;
        assert_eq!(buf, b"from a closure".to_vec());
    });
}

#[test]
fn the_service_may_report_string_errors() {
    block_on(async {
        let service = tower::service_fn(|req: Request<Empty<Bytes>>| async move {
            if req.uri().path().ends_with("missing") {
                return Err("no such resource".to_string());
            }
            Ok(Response::new(Full::new(Bytes::from_static(b"from a closure"))))
        });
        let repo = repository("http://example.com/one", service);

        // The repository reports the service's own error as the source of its error.
        let target_path = TargetPath::new("missing").unwrap();
        let err = expect_err(repo.fetch_target(&target_path)).await;
        assert_eq!(
            err.to_string(),
            "repository backend error for http://example.com/one/missing"
        );
        assert_eq!(err.source().unwrap().to_string(), "no such resource");
        assert_matches!(
            err,
            Error::Repository { uri, .. } if uri == "http://example.com/one/missing"
        );
    });
}

#[test]
fn the_service_may_be_wrapped_in_tower_middleware() {
    block_on(async {
        // tower's own combinators can wrap the client, and the request they hand on still
        // carries the repository's headers and URI.
        let inner = MockService::new().with_body(b"mapped".to_vec());
        let service = inner.clone().map_request(|mut req: Request<Empty<Bytes>>| {
            req.headers_mut()
                .insert("x-mapped", HeaderValue::from_static("yes"));
            req
        });
        let repo = repository("http://example.com/one", service);

        let meta_path = MetadataPath::new("role").unwrap();
        let buf = read_to_end(repo.fetch_metadata(&meta_path, MetadataVersion::None).await.unwrap())
            .await;
        assert_eq!(buf, b"mapped".to_vec());

        let request = inner.request();
        assert_eq!(request.header("x-mapped"), "yes");
        assert_eq!(request.header("user-agent"), "rust-tuf");
        assert_eq!(request.uri().to_string(), "http://example.com/one/role.json");
    });
}

// --------------------------------------------------------------------------------------------- //
// successful fetches
// --------------------------------------------------------------------------------------------- //

#[test]
fn fetch_metadata_streams_the_response_body() {
    block_on(async {
        let body = b"streams the metadata body".to_vec();
        let service = MockService::new().with_body(body.clone());
        let repo = repository("http://example.com/one", service);

        let meta_path = MetadataPath::new("role").unwrap();
        let buf =
            read_to_end(repo.fetch_metadata(&meta_path, MetadataVersion::None).await.unwrap())
                .await;
        assert_eq!(buf, body);
    });
}

#[test]
fn fetch_target_streams_the_response_body() {
    block_on(async {
        let body = vec![0x42u8; 64 * 1024];
        let service = MockService::new().with_body(body.clone());
        let repo = repository("http://example.com/one", service);

        let target_path = TargetPath::new("large-target").unwrap();
        let buf = read_to_end(repo.fetch_target(&target_path).await.unwrap()).await;
        assert_eq!(buf, body);
    });
}

#[test]
fn fetch_streams_bodies_served_frame_by_frame() {
    block_on(async {
        let service = ChunkedService {
            status: StatusCode::OK,
            chunks: vec![
                Bytes::from_static(b"chunk one, "),
                Bytes::from_static(b"chunk two, "),
                Bytes::from_static(b"chunk three"),
            ],
        };
        let repo = repository("http://example.com/one", service);

        let target_path = TargetPath::new("chunky").unwrap();
        let buf = read_to_end(repo.fetch_target(&target_path).await.unwrap()).await;
        assert_eq!(buf, b"chunk one, chunk two, chunk three".to_vec());
    });
}

#[test]
fn fetch_streams_an_empty_body() {
    block_on(async {
        let service = MockService::new();
        let repo = repository("http://example.com/one", service);

        let target_path = TargetPath::new("empty").unwrap();
        let buf = read_to_end(repo.fetch_target(&target_path).await.unwrap()).await;
        assert!(buf.is_empty());
    });
}

// --------------------------------------------------------------------------------------------- //
// 404 responses
// --------------------------------------------------------------------------------------------- //

#[test]
fn fetch_metadata_reports_404_as_missing_metadata() {
    block_on(async {
        let service = MockService::new().with_status(StatusCode::NOT_FOUND);
        let repo = repository("http://example.com/one", service);

        let path = MetadataPath::new("role").unwrap();
        let version = MetadataVersion::Number(3);
        let err = expect_err(repo.fetch_metadata(&path, version)).await;

        assert_eq!(err.to_string(), "metadata role at version 3 not found");
        assert_matches!(
            err,
            Error::MetadataNotFound { path: p, version: v } if p == path && v == version
        );
    });
}

#[test]
fn fetch_target_reports_404_as_a_missing_target() {
    block_on(async {
        let service = MockService::new().with_status(StatusCode::NOT_FOUND);
        let repo = repository("http://example.com/one", service);

        let target_path = TargetPath::new("target").unwrap();
        let err = expect_err(repo.fetch_target(&target_path)).await;

        assert_eq!(err.to_string(), "target target not found");
        assert_matches!(err, Error::TargetNotFound(p) if p == target_path);
    });
}

// --------------------------------------------------------------------------------------------- //
// other non-200 responses
// --------------------------------------------------------------------------------------------- //

#[test]
fn fetch_metadata_reports_other_statuses_as_bad_http_status() {
    block_on(async {
        for status in [
            StatusCode::INTERNAL_SERVER_ERROR,
            StatusCode::FORBIDDEN,
            StatusCode::IM_A_TEAPOT,
            StatusCode::MOVED_PERMANENTLY,
        ] {
            let service = MockService::new().with_status(status);
            let repo = repository("http://example.com/one?test=1", service);

            let meta_path = MetadataPath::new("role").unwrap();
            let err = expect_err(repo.fetch_metadata(&meta_path, MetadataVersion::None)).await;

            assert_eq!(
                err.to_string(),
                format!(
                    "error getting http://example.com/one/role.json?test=1: request failed with status code {}",
                    status
                )
            );
            assert_matches!(
                err,
                Error::BadHttpStatus { uri, code }
                    if code == status && uri == "http://example.com/one/role.json?test=1"
            );
        }
    });
}

#[test]
fn fetch_target_reports_other_statuses_as_bad_http_status() {
    block_on(async {
        let service = MockService::new().with_status(StatusCode::INTERNAL_SERVER_ERROR);
        let repo = repository("http://example.com/one", service);

        let target_path = TargetPath::new("chars to encode#").unwrap();
        let err = expect_err(repo.fetch_target(&target_path)).await;

        assert_eq!(
            err.to_string(),
            "error getting http://example.com/one/chars%20to%20encode%23: request failed with status code 500 Internal Server Error"
        );
        assert_matches!(
            err,
            Error::BadHttpStatus { uri, code }
                if code == StatusCode::INTERNAL_SERVER_ERROR
                    && uri == "http://example.com/one/chars%20to%20encode%23"
        );
    });
}

// --------------------------------------------------------------------------------------------- //
// service failures
// --------------------------------------------------------------------------------------------- //

#[test]
fn fetch_reports_failures_from_the_readiness_check() {
    block_on(async {
        let service = MockService::failing_ready(ServiceError::new("not ready"));
        let repo = repository("http://example.com/one", service);

        let target_path = TargetPath::new("target").unwrap();
        let err = expect_err(repo.fetch_target(&target_path)).await;

        assert_eq!(
            err.to_string(),
            "repository backend error for http://example.com/one/target"
        );
        // The service's own error is the source of the reported error.
        assert_eq!(err.source().unwrap().to_string(), "not ready");
        assert_matches!(
            err,
            Error::Repository { uri, .. } if uri == "http://example.com/one/target"
        );
    });
}

#[test]
fn fetch_reports_failures_from_the_call() {
    block_on(async {
        let service = MockService::failing_call(ServiceError::new("connection refused"));
        let repo = repository("http://example.com/one", service);

        let meta_path = MetadataPath::new("role").unwrap();
        let err = expect_err(repo.fetch_metadata(&meta_path, MetadataVersion::None)).await;

        assert_eq!(
            err.to_string(),
            "repository backend error for http://example.com/one/role.json"
        );
        // The service's own error is the source of the reported error.
        assert_eq!(err.source().unwrap().to_string(), "connection refused");
        assert_matches!(
            err,
            Error::Repository { uri, .. } if uri == "http://example.com/one/role.json"
        );
    });
}

#[test]
fn fetch_waits_for_a_service_that_is_not_ready_yet() {
    block_on(async {
        let service = MockService::new().not_ready_once().with_body(b"finally".to_vec());
        let repo = repository("http://example.com/one", service);

        let target_path = TargetPath::new("target").unwrap();
        let buf = read_to_end(repo.fetch_target(&target_path).await.unwrap()).await;
        assert_eq!(buf, b"finally".to_vec());
    });
}

// --------------------------------------------------------------------------------------------- //
// the builder
// --------------------------------------------------------------------------------------------- //

#[test]
fn new_and_new_with_uri_build_equivalent_repositories() {
    block_on(async {
        let service = MockService::new().with_body(b"equivalent".to_vec());

        let a = HttpRepositoryBuilder::<_, Pouf1, Empty<Bytes>, Full<Bytes>>::new(
            "http://example.com/one".parse().unwrap(),
            service.clone(),
        )
        .build();
        let b = HttpRepositoryBuilder::<_, Pouf1, Empty<Bytes>, Full<Bytes>>::new_with_uri(
            "http://example.com/one".parse().unwrap(),
            service.clone(),
        )
        .build();

        let meta_path = MetadataPath::new("role").unwrap();
        let a_body =
            read_to_end(a.fetch_metadata(&meta_path, MetadataVersion::None).await.unwrap()).await;
        let b_body =
            read_to_end(b.fetch_metadata(&meta_path, MetadataVersion::None).await.unwrap()).await;

        assert_eq!(a_body, b_body);
        assert_eq!(a_body, b"equivalent".to_vec());
        assert_eq!(service.requests().len(), 2);
        for request in service.requests() {
            assert_eq!(request.uri().to_string(), "http://example.com/one/role.json");
        }
    });
}

#[test]
fn new_with_body_and_new_with_uri_and_body_build_equivalent_repositories() {
    block_on(async {
        let service = MockService::new().with_body(b"with body".to_vec());

        let a = HttpRepositoryBuilder::<_, Pouf1, Full<Bytes>, Full<Bytes>>::new_with_body(
            "http://example.com/one".parse().unwrap(),
            service.clone(),
        )
        .build();
        let b = HttpRepositoryBuilder::<_, Pouf1, Full<Bytes>, Full<Bytes>>::new_with_uri_and_body(
            "http://example.com/one".parse().unwrap(),
            service.clone(),
        )
        .build();

        let meta_path = MetadataPath::new("role").unwrap();
        let a_body =
            read_to_end(a.fetch_metadata(&meta_path, MetadataVersion::None).await.unwrap()).await;
        let b_body =
            read_to_end(b.fetch_metadata(&meta_path, MetadataVersion::None).await.unwrap()).await;

        assert_eq!(a_body, b_body);
        assert_eq!(a_body, b"with body".to_vec());
        assert_eq!(service.requests().len(), 2);
        for request in service.requests() {
            assert_eq!(request.uri().to_string(), "http://example.com/one/role.json");
        }
    });
}

#[test]
fn builder_setters_are_chainable_and_independent() {
    block_on(async {
        let service = MockService::new();
        let repo = configured_repository("http://example.com/one", service.clone(), |b| {
            b.user_agent("user agent")
                .metadata_prefix(vec!["meta".into()])
                .targets_prefix(vec!["files".into()])
                .min_bytes_per_second(1)
        });

        let meta_path = MetadataPath::new("role").unwrap();
        let reader = repo
            .fetch_metadata(&meta_path, MetadataVersion::None)
            .await
            .unwrap();
        drop(reader);

        let target_path = TargetPath::new("target").unwrap();
        let reader = repo.fetch_target(&target_path).await.unwrap();
        drop(reader);

        // Every setter took effect, and none of them clobbered another.
        let requests = service.requests();
        assert_eq!(requests.len(), 2);
        assert_eq!(
            requests[0].uri().to_string(),
            "http://example.com/one/meta/role.json"
        );
        assert_eq!(requests[0].header("user-agent"), "user agent");
        assert_eq!(
            requests[1].uri().to_string(),
            "http://example.com/one/files/target"
        );
        assert_eq!(requests[1].header("user-agent"), "user agent");
    });
}

#[test]
fn the_repository_works_as_a_shared_trait_object() {
    block_on(async {
        let service = MockService::new().with_body(b"boxed".to_vec());
        let repo = repository("http://example.com/one", service);

        let provider: Box<dyn RepositoryProvider<Pouf1> + Send + Sync> = Box::new(repo);

        let meta_path = MetadataPath::new("role").unwrap();
        let buf =
            read_to_end(provider.fetch_metadata(&meta_path, MetadataVersion::None).await.unwrap())
                .await;
        assert_eq!(buf, b"boxed".to_vec());
    });
}
