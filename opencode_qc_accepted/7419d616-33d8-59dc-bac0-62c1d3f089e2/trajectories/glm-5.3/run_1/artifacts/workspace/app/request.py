"""The request the routes see: the caller, the body and the parameters.

The pipeline reads the raw body and resolves the caller once, so a route
never sees the framework's own request object.
"""

from __future__ import annotations

import re
from typing import Any

from app import exceptions, parsers, settings

LEADING_SLASHES = re.compile(r'^/{2,}')


def split_domain_port(host: str):
    """The domain and the port of a host, the port empty when there is none.

    The host is split on the last colon only, so an IPv6 address keeps its
    own colons.
    """
    if host.count(':') == 1:
        domain, port = host.rsplit(':', 1)
        return domain, port
    return host, ''


def collapse_leading_slashes(path: str) -> str:
    """Collapse the leading slashes of a request path.

    The retired stack's own server collapsed them before the URL resolver saw
    the path, so ``//api/recipe/`` resolved while ``/api//recipe/`` did not.
    """
    return LEADING_SLASHES.sub('/', path)


class AnonymousUser:
    """The caller nobody authenticated, whose id resolves to nothing."""

    id = None
    pk = None
    is_active = False
    is_staff = False
    is_superuser = False
    is_authenticated = False
    is_anonymous = True

    def __str__(self) -> str:
        return 'AnonymousUser'

    def __eq__(self, other) -> bool:
        return isinstance(other, self.__class__)

    def __hash__(self) -> int:
        return 1

    def check_password(self, raw_password: str) -> bool:
        return False


class QueryParams:
    """The query string, every repeat of a name preserved."""

    def __init__(self, query_string: bytes = b''):
        from urllib.parse import parse_qsl

        self._items = []
        for name, value in parse_qsl(
            query_string.decode('utf-8', 'replace'), keep_blank_values=True
        ):
            self._items.append((name, value))

    def get(self, name: str, default: Any = None) -> Any:
        for key, value in reversed(self._items):
            if key == name:
                return value
        return default

    def getlist(self, name: str, default: Any = None) -> list:
        """Every value the name carries, or the default when it has none."""
        values = [value for key, value in self._items if key == name]
        return values if values else default

    def items(self):
        """The names and values the string carried, repeated names kept."""
        return list(self._items)

    def __contains__(self, name: str) -> bool:
        return any(key == name for key, _ in self._items)

    def __getitem__(self, name: str) -> str:
        value = self.get(name)
        if value is None:
            raise KeyError(name)
        return value


class Request:
    """The request the routes handle, carrying the resolved caller."""

    def __init__(self, scope, receive):
        self.scope = scope
        self._receive = receive
        self.method = scope['method'].upper()
        self.path = collapse_leading_slashes(scope['path'])
        self.query_string = scope.get('query_string', b'')
        self.headers = {
            key.decode('latin-1').lower(): value.decode('latin-1')
            for key, value in scope.get('headers', [])
        }
        self.query_params = QueryParams(self.query_string)
        self.session = scope.get('state', {}).get('session')
        self.user = None
        self.auth = None
        self.authenticators = []
        self.successful_authenticator = None
        self._body = None
        self._data = None

    # -- the address -------------------------------------------------------

    def get_host(self) -> str:
        """The host the request names, its domain checked, its port kept."""
        host = self.raw_host()
        domain, _ = split_domain_port(host)

        if domain and self.validate_host(domain, settings.ALLOWED_HOSTS):
            return host

        message = 'Invalid HTTP_HOST header: %r.' % host
        if domain:
            message += (' You may need to add %r to ALLOWED_HOSTS.'
                        % domain)
        else:
            message += (' The domain name provided is not valid according '
                        'to RFC 1034/1035.')
        raise exceptions.DisallowedHost(message)

    def raw_host(self) -> str:
        """The host the request names, before it is checked."""
        if 'host' in self.headers:
            return self.headers['host'].split(',')[0].strip()
        server = self.scope.get('server', ('localhost', None))
        host = str(server[0])
        if len(server) > 1 and server[1] not in (None, 80):
            host = '%s:%s' % (host, server[1])
        return host

    @staticmethod
    def validate_host(host: str, allowed_hosts) -> bool:
        """True when the host is one of the allowed hosts."""
        host = host.lower()
        for pattern in allowed_hosts:
            pattern = pattern.lower()
            if pattern == '*' or pattern == host:
                return True
            if pattern.startswith('.') and (
                    host.endswith(pattern) or host == pattern[1:]):
                return True
        return False

    @property
    def scheme(self) -> str:
        """The scheme the request arrived under."""
        return self.scope.get('scheme', 'http')

    def get_full_path(self) -> str:
        """The path with the query string the request carries."""
        query = self.query_string.decode()
        return '%s%s' % (self.path, '?%s' % query if query else '')

    def build_absolute_uri(self, path: str = None) -> str:
        """The absolute address of a path on this server."""
        if path is None:
            path = self.get_full_path()
        scheme = self.scheme
        if path.startswith('http://') or path.startswith('https://'):
            return path
        if not path.startswith('/'):
            path = '/' + path
        return '%s://%s%s' % (scheme, self.get_host(), path)

    # -- the caller --------------------------------------------------------

    @property
    def is_anonymous(self) -> bool:
        return self.user is None or isinstance(self.user, AnonymousUser)

    # -- the body ----------------------------------------------------------

    async def load_body(self) -> bytes:
        """Buffer the whole body, off the event loop's timeline."""
        if self._body is None:
            self._body = b''
            while True:
                message = await self._receive()
                if message['type'] == 'http.request':
                    self._body += message.get('body', b'')
                    if not message.get('more_body', False):
                        break
                elif message['type'] == 'http.disconnect':
                    break
        return self._body

    @property
    def body(self) -> bytes:
        return self._body if self._body is not None else b''

    @property
    def data(self):
        """The parsed body, read once per request."""
        if self._data is None:
            self._data = parsers.parse_body(self)
        return self._data

    @property
    def post_data(self):
        """The form fields of the body, as the retired stack read them.

        Only a form body carries any; anything else reads as an empty
        mapping, so a page that renders them never fails on the body.
        """
        media_type = parsers.MediaType(self.headers.get('content-type') or '')
        if media_type.is_form:
            return parsers.parse_form(self.body)
        if media_type.is_multipart:
            return parsers.parse_multipart(self.body, self.content_type)
        return {}

    # -- the cookies and meta ---------------------------------------------

    @property
    def cookies(self) -> dict:
        cookies = {}
        header = self.headers.get('cookie', '')
        for part in header.split(';'):
            name, _, value = part.strip().partition('=')
            if name:
                cookies[name] = value
        return cookies

    @property
    def content_type(self) -> str:
        """The declared media type, the retired stack's own default."""
        return self.headers.get('content-type') or 'text/plain'

    @property
    def meta(self) -> dict:
        """The request headers as the retired stack spelled them."""
        meta = {}
        for name, value in self.headers.items():
            meta['HTTP_' + name.upper().replace('-', '_')] = value
        meta['REQUEST_METHOD'] = self.method
        meta['PATH_INFO'] = self.path
        meta['QUERY_STRING'] = self.query_string.decode('utf-8', 'replace')
        meta['CONTENT_TYPE'] = self.headers.get('content-type', '')
        meta['SERVER_NAME'] = self.scope.get('server', ('',))[0]
        meta['SERVER_PORT'] = str(self.scope.get('server', ('', ''))[1])
        client = self.scope.get('client')
        if client is not None:
            meta['REMOTE_ADDR'] = client[0]
        return meta

    def authenticate(self, authenticators) -> None:
        """Run the route's authenticators in order, resolving the caller.

        The first authenticator that names a caller decides it; one that
        raises rejects the request, and one that answers nothing leaves the
        caller for the next to resolve.
        """
        self.authenticators = authenticators
        for authenticator in authenticators:
            try:
                result = authenticator.authenticate(self)
            except exceptions.APIException:
                self._not_authenticated()
                raise
            if result is not None:
                self.successful_authenticator = authenticator
                self.user, self.auth = result
                return
        self._not_authenticated()

    def _not_authenticated(self) -> None:
        self.successful_authenticator = None
        self.user = AnonymousUser()
        self.auth = None
