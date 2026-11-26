"""The request a route is handed.

The body is read before the route runs, so a handler and the models it talks
to stay plain synchronous code.
"""

from typing import Any, Iterable, Mapping, Sequence
from urllib.parse import parse_qsl, quote, urljoin

from starlette.datastructures import Headers
from starlette.requests import Request as HttpRequest

from app.datastructures import QueryParams
from app.parsers import MULTIPART, media_type_name
from app.wire import UnsupportedMediaType
from core.models import AnonymousUser


class Request:
    """What a route reads an incoming request through."""

    def __init__(self, method: str, path: str, query_string: str,
                 headers: Headers, cookies: Mapping[str, str],
                 client_host: str | None, base_url: str, body: bytes,
                 form: Sequence[tuple[str, Any]] | None,
                 parsers: Iterable[Any], path_params: Mapping[str, Any],
                 state: dict):
        self.method = method
        self.path = path
        self.query_string = query_string
        self.headers = headers
        self.COOKIES = dict(cookies)
        self.client_host = client_host
        self._base_url = base_url
        self.body = body
        self._form = form
        self.parsers = list(parsers)
        self.path_params = dict(path_params)
        self.state = state
        self.query_params = QueryParams(parse_qsl(query_string,
                                                  keep_blank_values=True))
        self.user: Any = AnonymousUser()
        self.auth: Any = None
        self.successful_authenticator: Any = None
        self.db: Any = None
        self._data: Any = None
        self._parsed = False

    @property
    def content_type(self) -> str:
        return self.headers.get('content-type', '')

    @property
    def full_path(self) -> str:
        if self.query_string:
            return f'{self.path}?{self.query_string}'
        return self.path

    @property
    def data(self) -> Any:
        """The decoded body of the request."""
        if not self._parsed:
            self._data = self._parse()
            self._parsed = True
        return self._data

    def _parse(self) -> Any:
        # An undeclared body is read as a form, the way a browser sends one.
        media_type = self.content_type or 'application/x-www-form-urlencoded'
        for parser in self.parsers:
            if parser.handles(media_type):
                return parser.parse(self.body, media_type, self._form)
        raise UnsupportedMediaType(media_type_name(media_type))

    def build_absolute_uri(self, location: str | None = None) -> str:
        """Turn a path into the absolute URI that reaches it."""
        if location is None:
            location = quote(self.path) + (
                f'?{self.query_string}' if self.query_string else '')
        return urljoin(self._base_url, location)


async def build_request(scope: Mapping[str, Any], receive: Any,
                        parsers: Iterable[Any]) -> Request:
    """Read an incoming ASGI request into a :class:`Request`."""
    http = HttpRequest(scope, receive)
    body = await http.body()
    form = None
    if media_type_name(http.headers.get('content-type', '')) == MULTIPART:
        # Only a multipart body needs reading while the loop is free.
        form = list((await http.form()).multi_items())
    return Request(
        method=http.method,
        path=scope['path'],
        query_string=scope.get('query_string', b'').decode('latin-1'),
        headers=http.headers,
        cookies=http.cookies,
        client_host=http.client.host if http.client else None,
        base_url=str(http.base_url),
        body=body,
        form=form,
        parsers=parsers,
        path_params=scope.get('path_params', {}),
        state=scope.setdefault('state', {}),
    )
