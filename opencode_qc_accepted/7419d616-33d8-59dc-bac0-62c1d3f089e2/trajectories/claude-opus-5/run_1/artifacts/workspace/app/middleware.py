"""The request pipeline: hosts, slashes, headers and the page of a failure.

The layers are listed outermost first in ``settings.MIDDLEWARE``.  A response
produced by an outer layer carries only the headers that layer and the ones
above it stamp, which is why a refused host and a slash redirect answer
without the headers of a routed response.
"""

import traceback
from html import escape
from typing import Any, Callable, Mapping
from urllib.parse import quote

from starlette.datastructures import Headers, MutableHeaders
from starlette.responses import Response as HttpResponse

from app import settings, wire


#: Says whether a path reaches a route.
Resolver = Callable[[str], bool]

HTML_CONTENT_TYPE = 'text/html; charset=utf-8'

PAGE = """<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="robots" content="NONE,NOARCHIVE">
<title>{title}</title>
</head>
<body>
<h1>{heading}</h1>
<p>Request Method: {method}</p>
<p>Request URL: {url}</p>
{body}
</body>
</html>
"""


def split_domain_port(host: str) -> str:
    """Return the domain half of a ``Host`` header."""
    host = host.lower().strip()
    if host.endswith(']'):
        return host
    if host.count(':') == 1:
        host = host.rsplit(':', 1)[0]
    return host.rstrip('.')


def is_same_domain(host: str, pattern: str) -> bool:
    """Say whether a host is covered by an allowed pattern."""
    if not pattern:
        return False
    pattern = pattern.lower().strip()
    return (
        pattern[0] == '.' and (host.endswith(pattern)
                               or host == pattern[1:])
    ) or pattern == host


def validate_host(host: str, allowed_hosts: Any) -> bool:
    """Say whether a host is one this site answers as."""
    return any(pattern == '*' or is_same_domain(host, pattern)
               for pattern in allowed_hosts)


def html_page(scope: Mapping[str, Any], status: int, title: str,
              heading: str, body: str) -> HttpResponse:
    """Render one of the technical pages."""
    path = scope.get('path', '')
    query = scope.get('query_string', b'').decode('latin-1')
    url = quote(path) + (f'?{query}' if query else '')
    content = PAGE.format(
        title=escape(title),
        heading=escape(heading),
        method=escape(scope.get('method', '')),
        url=escape(url),
        body=body,
    )
    return HttpResponse(content=content, status_code=status,
                        media_type=HTML_CONTENT_TYPE)


def technical_404_response(scope: Mapping[str, Any]) -> HttpResponse:
    """The page an unrouted path answers with."""
    path = scope.get('path', '')
    body = (
        '<p>Using the routes defined in <code>{}</code>, '
        'the path <code>{}</code> did not match any of them.</p>'.format(
            escape(settings.ROOT_ROUTES), escape(path.lstrip('/')))
    )
    return html_page(scope, wire.HTTP_404_NOT_FOUND,
                     f'Page not found at {path}', 'Page not found (404)',
                     body)


def technical_500_response(scope: Mapping[str, Any],
                           exc: BaseException) -> HttpResponse:
    """The page a route that raised answers with."""
    body = '<p>{}: {}</p>'.format(escape(type(exc).__name__), escape(str(exc)))
    if settings.DEBUG:
        written = ''.join(traceback.format_exception(
            type(exc), exc, exc.__traceback__))
        body += f'<pre>{escape(written)}</pre>'
    return html_page(scope, wire.HTTP_500_INTERNAL_SERVER_ERROR,
                     f'{type(exc).__name__} at {scope.get("path", "")}',
                     'Server Error (500)', body)


def bad_request_response(scope: Mapping[str, Any],
                         host: str) -> HttpResponse:
    """The page a refused host answers with."""
    body = ('<p>You may need to add <code>{}</code> to '
            '<code>ALLOWED_HOSTS</code>.</p>'.format(escape(host)))
    return html_page(scope, wire.HTTP_400_BAD_REQUEST,
                     f'Invalid HTTP_HOST header: {host}',
                     'Bad Request (400)', body)


class Middleware:
    """One layer of the request pipeline."""

    def __init__(self, app: Any, resolver: Resolver | None = None):
        self.app = app
        self.resolver = resolver

    async def __call__(self, scope: Mapping[str, Any], receive: Any,
                       send: Any) -> None:
        raise NotImplementedError('.__call__() must be overridden.')


class HeaderMiddleware(Middleware):
    """A layer that stamps headers on whatever answer comes back."""

    async def __call__(self, scope: Mapping[str, Any], receive: Any,
                       send: Any) -> None:
        if scope['type'] != 'http':
            await self.app(scope, receive, send)
            return

        async def send_with_headers(message: Mapping[str, Any]) -> None:
            if message['type'] == 'http.response.start':
                self.add_headers(scope, MutableHeaders(scope=message))
            await send(message)

        await self.app(scope, receive, send_with_headers)

    def add_headers(self, scope: Mapping[str, Any],
                    headers: MutableHeaders) -> None:
        raise NotImplementedError('.add_headers() must be overridden.')


class SecurityMiddleware(HeaderMiddleware):
    """Stamp the security headers every response carries."""

    def add_headers(self, scope: Mapping[str, Any],
                    headers: MutableHeaders) -> None:
        if settings.SECURE_CONTENT_TYPE_NOSNIFF:
            headers.setdefault('X-Content-Type-Options', 'nosniff')
        if settings.SECURE_REFERRER_POLICY:
            headers.setdefault('Referrer-Policy',
                               settings.SECURE_REFERRER_POLICY)
        if settings.SECURE_CROSS_ORIGIN_OPENER_POLICY:
            headers.setdefault('Cross-Origin-Opener-Policy',
                               settings.SECURE_CROSS_ORIGIN_OPENER_POLICY)


class CommonMiddleware(Middleware):
    """Refuse a host this site does not answer as, and append a slash."""

    async def __call__(self, scope: Mapping[str, Any], receive: Any,
                       send: Any) -> None:
        if scope['type'] != 'http':
            await self.app(scope, receive, send)
            return

        host = split_domain_port(Headers(scope=scope).get('host', ''))
        if not validate_host(host, settings.ALLOWED_HOSTS):
            await bad_request_response(scope, host)(scope, receive, send)
            return

        if self.should_redirect_with_slash(scope):
            response = self.redirect_with_slash(scope)
            await response(scope, receive, send)
            return

        await self.app(scope, receive, send)

    def should_redirect_with_slash(self, scope: Mapping[str, Any]) -> bool:
        """Say whether the slashed path is the one that answers."""
        path = scope.get('path', '')
        if not settings.APPEND_SLASH or path.endswith('/'):
            return False
        if self.resolver is None:
            return False
        return not self.resolver(path) and self.resolver(f'{path}/')

    def redirect_with_slash(self, scope: Mapping[str, Any]) -> HttpResponse:
        """Point the caller at the slashed path, query string and all."""
        query = scope.get('query_string', b'').decode('latin-1')
        location = quote(scope.get('path', '')) + '/'
        if query:
            location = f'{location}?{query}'
        return HttpResponse(status_code=wire.HTTP_301_MOVED_PERMANENTLY,
                            headers={'Location': location})


class CsrfViewMiddleware(HeaderMiddleware):
    """Write the CSRF cookie a browsable page was rendered with."""

    async def __call__(self, scope: Mapping[str, Any], receive: Any,
                       send: Any) -> None:
        if scope['type'] == 'http':
            scope.setdefault('state', {})
        await super().__call__(scope, receive, send)

    def add_headers(self, scope: Mapping[str, Any],
                    headers: MutableHeaders) -> None:
        token = scope.get('state', {}).get('csrf_token')
        if token is None:
            return
        headers.append(
            'Set-Cookie',
            '{}={}; Path=/; SameSite=Lax'.format(
                settings.CSRF_COOKIE_NAME, token),
        )
        patch_vary_headers(headers, ('Cookie',))


class XFrameOptionsMiddleware(HeaderMiddleware):
    """Say how this site may be framed."""

    def add_headers(self, scope: Mapping[str, Any],
                    headers: MutableHeaders) -> None:
        headers.setdefault('X-Frame-Options', settings.X_FRAME_OPTIONS)


class LocaleMiddleware(HeaderMiddleware):
    """Name the language a response is written in."""

    def add_headers(self, scope: Mapping[str, Any],
                    headers: MutableHeaders) -> None:
        patch_vary_headers(headers, ('Accept-Language',))
        headers.setdefault('Content-Language', settings.LANGUAGE_CODE)


class RouteExceptionMiddleware(Middleware):
    """Answer a request that raised with the technical page of the failure."""

    async def __call__(self, scope: Mapping[str, Any], receive: Any,
                       send: Any) -> None:
        if scope['type'] != 'http':
            await self.app(scope, receive, send)
            return

        started = False

        async def send_once_started(message: Mapping[str, Any]) -> None:
            nonlocal started
            if message['type'] == 'http.response.start':
                started = True
            await send(message)

        try:
            await self.app(scope, receive, send_once_started)
        except Exception as exc:
            if started:
                raise
            await technical_500_response(scope, exc)(scope, receive, send)


def patch_vary_headers(headers: MutableHeaders, names: Any) -> None:
    """Fold names into the ``Vary`` header of a response."""
    patched = {'Vary': headers.get('Vary', '')}
    wire.patch_vary_headers(patched, names)
    headers['Vary'] = patched['Vary']


async def not_found(scope: Mapping[str, Any], receive: Any,
                    send: Any) -> None:
    """Answer a path that reaches no route."""
    await technical_404_response(scope)(scope, receive, send)
