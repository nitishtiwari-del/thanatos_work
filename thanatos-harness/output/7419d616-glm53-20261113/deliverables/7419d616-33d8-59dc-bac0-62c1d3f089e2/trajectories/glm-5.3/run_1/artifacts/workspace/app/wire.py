"""The wire contract: response objects, JSON encoding and technical pages.

Status codes, JSON byte layout, error envelopes and headers are shared here
rather than hand-rolled per route.
"""

from __future__ import annotations

import json
from typing import Any, Iterable

HTTP_200_OK = 200
HTTP_201_CREATED = 201
HTTP_204_NO_CONTENT = 204
HTTP_301_MOVED_PERMANENTLY = 301
HTTP_400_BAD_REQUEST = 400
HTTP_401_UNAUTHORIZED = 401
HTTP_403_FORBIDDEN = 403
HTTP_404_NOT_FOUND = 404
HTTP_405_METHOD_NOT_ALLOWED = 405
HTTP_406_NOT_ACCEPTABLE = 406
HTTP_415_UNSUPPORTED_MEDIA_TYPE = 415
HTTP_500_INTERNAL_SERVER_ERROR = 500

JSON_CONTENT_TYPE = 'application/json'
HTML_CONTENT_TYPE = 'text/html; charset=utf-8'
PLAIN_HTML_CONTENT_TYPE = 'text/html'

# Security headers carried by every response.
SECURITY_HEADERS = (
    ('X-Content-Type-Options', 'nosniff'),
    ('Referrer-Policy', 'same-origin'),
    ('Cross-Origin-Opener-Policy', 'same-origin'),
)


def dumps(data: Any) -> str:
    """Render a document with the compact separators of the retired stack."""
    return json.dumps(data, separators=(',', ':'), ensure_ascii=False)


class Response:
    """A response carrying a body, headers and cookies."""

    def __init__(self, content=b'', status=HTTP_200_OK, headers=None,
                 content_type=JSON_CONTENT_TYPE, data: Any = None):
        self.body = content if isinstance(content, bytes) else content.encode()
        self.status = status
        self.content_type = content_type
        self.headers = dict(headers or {})
        self.cookies: list[str] = []
        self.data = data

    def set_cookie(self, name: str, value: str,
                   attributes: str = None) -> None:
        """Stamp a cookie, its attributes carried beside its value."""
        cookie = '%s=%s' % (name, value)
        if attributes:
            self.cookies.append('%s; %s' % (cookie, attributes))
        else:
            self.cookies.append(cookie)


def json_response(data: Any, status=HTTP_200_OK,
                  headers: dict = None) -> Response:
    return Response(dumps(data), status=status, headers=headers,
                    content_type=JSON_CONTENT_TYPE, data=data)


def detail_response(detail: Any, status: int,
                    headers: dict = None) -> Response:
    """Render a scalar detail as ``{"detail": ...}``, a mapping stands
    alone."""
    if isinstance(detail, dict):
        data = detail
    else:
        data = {'detail': detail}
    return json_response(data, status=status, headers=headers)


def no_content(headers: dict = None) -> Response:
    """A 204 carries neither a body nor a content type."""
    return Response(b'', status=HTTP_204_NO_CONTENT, headers=headers,
                    content_type=None)


def patch_vary(response: 'Response', new_headers: Iterable[str]) -> None:
    """Append the headers to the response's ``Vary``, keeping the order."""
    existing = response.headers.get('Vary')
    entries = (
        [entry.strip() for entry in existing.split(',')] if existing
        else [])
    additions = [header.strip() for header in new_headers
                 if header.strip() not in entries]
    if entries + additions:
        response.headers['Vary'] = ', '.join(entries + additions)


def join_vary(entries: Iterable[str]) -> str:
    return ', '.join(entries)


def fold_vary(entries: Iterable[str], *extra: str) -> list:
    """Fold ``extra`` into the Vary list after the first entry."""
    values = list(entries)
    for value in extra:
        if value in values:
            continue
        if values:
            values.insert(1, value)
        else:
            values.append(value)
    return values
