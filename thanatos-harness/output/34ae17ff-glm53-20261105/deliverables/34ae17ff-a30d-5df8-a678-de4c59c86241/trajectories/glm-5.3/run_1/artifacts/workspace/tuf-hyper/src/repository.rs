//! Read-only Repository implementation backed by a web server.

use futures_io::AsyncRead;
use futures_util::future::{BoxFuture, FutureExt as _};
use futures_util::stream::TryStreamExt as _;
use http::{Response, StatusCode, Uri};
use http_body_util::BodyExt as _;
use percent_encoding::utf8_percent_encode;
use std::io;
use std::marker::PhantomData;
use tower::ServiceExt as _;

use tuf::Result;
use tuf::error::Error;
use tuf::metadata::{MetadataPath, MetadataVersion, TargetPath};
use tuf::pouf::Pouf;
use tuf::repository::RepositoryProvider;

use crate::enforce_minimum_bitrate::EnforceMinimumBitrate;

/// A builder to create a repository accessible over HTTP.
pub struct HttpRepositoryBuilder<
    S,
    D,
    B = http_body_util::Empty<hyper::body::Bytes>,
    ResBody = hyper::body::Incoming,
> where
    S: tower::Service<http::Request<B>, Response = http::Response<ResBody>>,
    D: Pouf,
{
    uri: Uri,
    client: S,
    user_agent: Option<String>,
    metadata_prefix: Option<Vec<String>>,
    targets_prefix: Option<Vec<String>>,
    min_bytes_per_second: u32,
    _pouf: PhantomData<D>,
    // The body types are only type level parameters here, so the markers are function pointers:
    // that keeps a repository `Send` and `Sync` whenever its client is, without requiring anything
    // of the body types themselves.
    _body: PhantomData<fn() -> B>,
    _response_body: PhantomData<fn() -> ResBody>,
}

impl<S, D, B, ResBody> HttpRepositoryBuilder<S, D, B, ResBody>
where
    S: tower::Service<http::Request<B>, Response = http::Response<ResBody>>,
    D: Pouf,
{
    /// Create a new repository with the given `Uri` and client. The request body type `B`
    /// defaults to [`http_body_util::Empty<hyper::body::Bytes>`].
    pub fn new(uri: Uri, client: S) -> Self {
        HttpRepositoryBuilder {
            uri,
            client,
            user_agent: None,
            metadata_prefix: None,
            targets_prefix: None,
            min_bytes_per_second: 4096,
            _pouf: PhantomData,
            _body: PhantomData,
            _response_body: PhantomData,
        }
    }

    /// Create a new repository with the given `Uri` and client. The request body type `B`
    /// defaults to [`http_body_util::Empty<hyper::body::Bytes>`].
    pub fn new_with_uri(uri: Uri, client: S) -> Self {
        HttpRepositoryBuilder::new(uri, client)
    }

    /// Create a new repository with the given `Uri` and client, using `B` as the request body
    /// type. This is the same as [`HttpRepositoryBuilder::new`], but reads better when the
    /// request body type is not the default one.
    pub fn new_with_body(uri: Uri, client: S) -> Self {
        HttpRepositoryBuilder::new(uri, client)
    }

    /// Create a new repository with the given `Uri` and client, using `B` as the request body
    /// type. This is the same as [`HttpRepositoryBuilder::new_with_body`].
    pub fn new_with_uri_and_body(uri: Uri, client: S) -> Self {
        HttpRepositoryBuilder::new(uri, client)
    }

    /// Set the User-Agent prefix.
    ///
    /// Callers *should* include a custom User-Agent prefix to help maintainers of TUF repositories
    /// keep track of which client versions exist in the field.
    ///
    pub fn user_agent<T: Into<String>>(mut self, user_agent: T) -> Self {
        self.user_agent = Some(user_agent.into());
        self
    }

    /// The argument `metadata_prefix` is used to provide an alternate path where metadata is
    /// stored on the repository. If `None`, this defaults to `/`. For example, if there is a TUF
    /// repository at `https://tuf.example.com/`, but all metadata is stored at `/meta/`, then
    /// passing the arg `Some("meta".into())` would cause `root.json` to be fetched from
    /// `https://tuf.example.com/meta/root.json`.
    pub fn metadata_prefix(mut self, metadata_prefix: Vec<String>) -> Self {
        self.metadata_prefix = Some(metadata_prefix);
        self
    }

    /// The argument `targets_prefix` is used to provide an alternate path where targets is
    /// stored on the repository. If `None`, this defaults to `/`. For example, if there is a TUF
    /// repository at `https://tuf.example.com/`, but all targets are stored at `/targets/`, then
    /// passing the arg `Some("targets".into())` would cause `hello-world` to be fetched from
    /// `https://tuf.example.com/targets/hello-world`.
    pub fn targets_prefix(mut self, targets_prefix: Vec<String>) -> Self {
        self.targets_prefix = Some(targets_prefix);
        self
    }

    /// Set the minimum bytes per second for a read to be considered good.
    pub fn min_bytes_per_second(mut self, min: u32) -> Self {
        self.min_bytes_per_second = min;
        self
    }

    /// Build a `HttpRepository`.
    pub fn build(self) -> HttpRepository<S, D, B, ResBody> {
        let user_agent = match self.user_agent {
            Some(user_agent) => user_agent,
            None => "rust-tuf".into(),
        };

        HttpRepository {
            uri: self.uri,
            client: self.client,
            user_agent,
            metadata_prefix: self.metadata_prefix,
            targets_prefix: self.targets_prefix,
            min_bytes_per_second: self.min_bytes_per_second,
            _pouf: PhantomData,
            _body: PhantomData,
            _response_body: PhantomData,
        }
    }
}

/// A repository accessible over HTTP.
#[derive(Debug)]
pub struct HttpRepository<
    S,
    D,
    B = http_body_util::Empty<hyper::body::Bytes>,
    ResBody = hyper::body::Incoming,
> where
    S: tower::Service<http::Request<B>, Response = http::Response<ResBody>>,
    D: Pouf,
{
    uri: Uri,
    client: S,
    user_agent: String,
    metadata_prefix: Option<Vec<String>>,
    targets_prefix: Option<Vec<String>>,
    min_bytes_per_second: u32,
    _pouf: PhantomData<D>,
    _body: PhantomData<fn() -> B>,
    _response_body: PhantomData<fn() -> ResBody>,
}

// Configuration for urlencoding URI path elements.
// From https://url.spec.whatwg.org/#path-percent-encode-set
const URLENCODE_FRAGMENT: &percent_encoding::AsciiSet = &percent_encoding::CONTROLS
    .add(b' ')
    .add(b'"')
    .add(b'<')
    .add(b'>')
    .add(b'`');
const URLENCODE_PATH: &percent_encoding::AsciiSet =
    &URLENCODE_FRAGMENT.add(b'#').add(b'?').add(b'{').add(b'}');

fn extend_uri(uri: &Uri, prefix: &Option<Vec<String>>, components: &[String]) -> Result<Uri> {
    let uri = uri.clone();
    let mut uri_parts = uri.into_parts();

    let (path, query) = match &uri_parts.path_and_query {
        Some(path_and_query) => (path_and_query.path(), path_and_query.query()),
        None => ("", None),
    };

    let mut modified_path = path.to_owned();
    if modified_path.ends_with('/') {
        modified_path.pop();
    }

    let mut path_split = modified_path
        .split('/')
        .map(String::from)
        .collect::<Vec<_>>();
    let mut new_path_elements: Vec<&str> = vec![];

    if let Some(prefix) = prefix {
        new_path_elements.extend(prefix.iter().map(String::as_str));
    }
    new_path_elements.extend(components.iter().map(String::as_str));

    // Urlencode new items to match behavior of PathSegmentsMut.extend from
    // https://docs.rs/url/2.1.0/url/struct.PathSegmentsMut.html
    let encoded_new_path_elements = new_path_elements
        .into_iter()
        .map(|path_segment| utf8_percent_encode(path_segment, URLENCODE_PATH).collect());
    path_split.extend(encoded_new_path_elements);
    let constructed_path = path_split.join("/");

    uri_parts.path_and_query =
        match query {
            Some(query) => Some(format!("{}?{}", constructed_path, query).parse().map_err(
                |_| {
                    Error::IllegalArgument(format!(
                        "Invalid path and query: {:?}, {:?}",
                        constructed_path, query
                    ))
                },
            )?),
            None => Some(constructed_path.parse().map_err(|_| {
                Error::IllegalArgument(format!("Invalid URI path: {:?}", constructed_path))
            })?),
        };

    Uri::from_parts(uri_parts).map_err(|_| {
        Error::IllegalArgument(format!(
            "Invalid URI parts: {:?}, {:?}, {:?}",
            constructed_path, prefix, components
        ))
    })
}

/// Send a GET request for `uri` through `client`, first waiting for `client` to report that it is
/// ready to accept the request.
async fn get<S, B, ResBody>(mut client: S, uri: &Uri, user_agent: &str) -> Result<Response<ResBody>>
where
    S: tower::Service<http::Request<B>, Response = http::Response<ResBody>>,
    S::Error: Into<Box<dyn std::error::Error + Send + Sync + 'static>>,
    B: Default,
{
    let req = http::Request::builder()
        .uri(uri.clone())
        .header("User-Agent", user_agent)
        .body(B::default())
        .map_err(|err| Error::Http {
            uri: uri.to_string(),
            err,
        })?;

    client
        .ready()
        .await
        .map_err(|err| Error::Repository {
            uri: uri.to_string(),
            err: err.into(),
        })?
        .call(req)
        .await
        .map_err(|err| Error::Repository {
            uri: uri.to_string(),
            err: err.into(),
        })
}

/// Turn the body of a successful response into an `AsyncRead` that fails transfers that are slower
/// than `min_bytes_per_second`.
fn body_reader<ResBody>(
    body: ResBody,
    min_bytes_per_second: u32,
) -> Box<dyn AsyncRead + Send + Unpin>
where
    ResBody: hyper::body::Body + Send + 'static,
    ResBody::Data: AsRef<[u8]> + Send,
    ResBody::Error: Into<Box<dyn std::error::Error + Send + Sync + 'static>>,
{
    // The stream is pinned so that response bodies that are not `Unpin` are supported as well.
    let stream =
        Box::into_pin(Box::new(body.into_data_stream().map_err(io::Error::other)));

    let reader = EnforceMinimumBitrate::new(stream.into_async_read(), min_bytes_per_second);

    Box::new(reader)
}

impl<S, D, B, ResBody> RepositoryProvider<D> for HttpRepository<S, D, B, ResBody>
where
    S: tower::Service<http::Request<B>, Response = http::Response<ResBody>> + Clone + Send,
    S::Future: Send,
    S::Error: Into<Box<dyn std::error::Error + Send + Sync + 'static>>,
    B: Default + Send,
    ResBody: hyper::body::Body + Send + 'static,
    ResBody::Data: AsRef<[u8]> + Send,
    ResBody::Error: Into<Box<dyn std::error::Error + Send + Sync + 'static>>,
    D: Pouf,
{
    fn fetch_metadata<'a>(
        &'a self,
        meta_path: &MetadataPath,
        version: MetadataVersion,
    ) -> BoxFuture<'a, Result<Box<dyn AsyncRead + Send + Unpin + 'a>>> {
        let meta_path = meta_path.clone();
        let components = meta_path.components::<D>(version);
        let uri = extend_uri(&self.uri, &self.metadata_prefix, &components);
        let client = self.client.clone();
        let user_agent = self.user_agent.clone();
        let min_bytes_per_second = self.min_bytes_per_second;

        async move {
            // TODO(#278) check content length if known and fail early if the payload is too large.

            let uri = uri?;
            let resp = get(client, &uri, &user_agent).await?;

            let status = resp.status();
            if status == StatusCode::OK {
                let reader = body_reader(resp.into_body(), min_bytes_per_second);
                Ok(reader)
            } else if status == StatusCode::NOT_FOUND {
                Err(Error::MetadataNotFound {
                    path: meta_path,
                    version,
                })
            } else {
                Err(Error::BadHttpStatus {
                    uri: uri.to_string(),
                    code: status,
                })
            }
        }
        .boxed()
    }

    fn fetch_target<'a>(
        &'a self,
        target_path: &TargetPath,
    ) -> BoxFuture<'a, Result<Box<dyn AsyncRead + Send + Unpin + 'a>>> {
        let target_path = target_path.clone();
        let components = target_path.components();
        let uri = extend_uri(&self.uri, &self.targets_prefix, &components);
        let client = self.client.clone();
        let user_agent = self.user_agent.clone();
        let min_bytes_per_second = self.min_bytes_per_second;

        async move {
            // TODO(#278) check content length if known and fail early if the payload is too large.

            let uri = uri?;
            let resp = get(client, &uri, &user_agent).await?;

            let status = resp.status();
            if status == StatusCode::OK {
                let reader = body_reader(resp.into_body(), min_bytes_per_second);
                Ok(reader)
            } else if status == StatusCode::NOT_FOUND {
                Err(Error::TargetNotFound(target_path))
            } else {
                Err(Error::BadHttpStatus {
                    uri: uri.to_string(),
                    code: status,
                })
            }
        }
        .boxed()
    }
}

#[cfg(test)]
mod test {
    use super::*;

    #[test]
    fn http_repository_uri_construction() {
        let base_uri = "http://example.com/one";

        let prefix = Some(vec![String::from("prefix")]);
        let components = [
            String::from("components_one"),
            String::from("components_two"),
        ];

        let uri = base_uri.parse::<Uri>().unwrap();
        let extended_uri = extend_uri(&uri, &prefix, &components).unwrap();

        assert_eq!(
            extended_uri.to_string(),
            "http://example.com/one/prefix/components_one/components_two"
        );
    }

    #[test]
    fn http_repository_uri_construction_encoded() {
        let base_uri = "http://example.com/one";

        let prefix = Some(vec![String::from("prefix")]);
        let components = [String::from("chars to encode#?")];
        let uri = base_uri.parse::<Uri>().unwrap();
        let extended_uri = extend_uri(&uri, &prefix, &components)
            .expect("correctly generated a URI with a zone id");

        assert_eq!(
            extended_uri.to_string(),
            "http://example.com/one/prefix/chars%20to%20encode%23%3F"
        );
    }

    #[test]
    fn http_repository_uri_construction_no_components() {
        let base_uri = "http://example.com/one";

        let prefix = Some(vec![String::from("prefix")]);
        let components = [];

        let uri = base_uri.parse::<Uri>().unwrap();
        let extended_uri = extend_uri(&uri, &prefix, &components).unwrap();

        assert_eq!(extended_uri.to_string(), "http://example.com/one/prefix");
    }

    #[test]
    fn http_repository_uri_construction_no_prefix() {
        let base_uri = "http://example.com/one";

        let prefix = None;
        let components = [
            String::from("components_one"),
            String::from("components_two"),
        ];

        let uri = base_uri.parse::<Uri>().unwrap();
        let extended_uri = extend_uri(&uri, &prefix, &components).unwrap();

        assert_eq!(
            extended_uri.to_string(),
            "http://example.com/one/components_one/components_two"
        );
    }

    #[test]
    fn http_repository_uri_construction_with_query() {
        let base_uri = "http://example.com/one?test=1";

        let prefix = None;
        let components = [
            String::from("components_one"),
            String::from("components_two"),
        ];

        let uri = base_uri.parse::<Uri>().unwrap();
        let extended_uri = extend_uri(&uri, &prefix, &components).unwrap();

        assert_eq!(
            extended_uri.to_string(),
            "http://example.com/one/components_one/components_two?test=1"
        );
    }

    #[test]
    fn http_repository_uri_construction_ipv6_zoneid() {
        let base_uri = "http://[aaaa::aaaa:aaaa:aaaa:1234%252]:80";

        let prefix = Some(vec![String::from("prefix")]);
        let components = [
            String::from("componenents_one"),
            String::from("components_two"),
        ];
        let uri = base_uri.parse::<Uri>().unwrap();
        let extended_uri = extend_uri(&uri, &prefix, &components)
            .expect("correctly generated a URI with a zone id");
        assert_eq!(
            extended_uri.to_string(),
            "http://[aaaa::aaaa:aaaa:aaaa:1234%252]:80/prefix/componenents_one/components_two"
        );
    }
}
