"""The HTML page the ``api`` format serves, with a ``csrftoken`` cookie."""

from __future__ import annotations

import json
import secrets
import string
import time
from email.utils import formatdate
from http.cookies import SimpleCookie
from typing import Any

from app import wire

CSRF_COOKIE_NAME = 'csrftoken'
CSRF_COOKIE_MAX_AGE = 31449600
CSRF_TOKEN_LENGTH = 32

TEMPLATE = (
    '\n'
    '\n'
    '\n'
    '\n'
    '<!DOCTYPE html>\n'
    '<html>\n'
    '  <head>\n'
    '    <meta http-equiv="Content-Type" content="text/html;'
    ' charset=utf-8"/>\n'
    '    <meta name="robots" content="NONE,NOARCHIVE" />\n'
    '    <title>{name} – Django REST framework</title>\n'
    '    <link rel="stylesheet" type="text/css"'
    ' href="/static/rest_framework/css/bootstrap.min.css"/>\n'
    '    <link rel="stylesheet" type="text/css"'
    ' href="/static/rest_framework/css/bootstrap-tweaks.css"/>\n'
    '    <link rel="stylesheet" type="text/css"'
    ' href="/static/rest_framework/css/prettify.css"/>\n'
    '    <link rel="stylesheet" type="text/css"'
    ' href="/static/rest_framework/css/default.css"/>\n'
    '  </head>\n'
    '  <body class="">\n'
    '    <div class="wrapper">\n'
    '      <div class="navbar static navbar-default navbar-fixed-top">\n'
    '        <div class="container">\n'
    '          <span class="navbar-brand">Django REST framework</span>\n'
    '        </div>\n'
    '      </div>\n'
    '      <div class="container">\n'
    '        <div class="content-main">\n'
    '          <div class="page-header">\n'
    '            <h1>{name}</h1>\n'
    '          </div>\n'
    '          <div class="request-info" style="clear: both">\n'
    '            <pre class="prettyprint"><b>GET</b> {path}</pre>\n'
    '          </div>\n'
    '          <div class="response-info">\n'
    '            <pre class="prettyprint"><span class="meta nocode"><b>HTTP'
    ' {status} {reason}</b></span>\n'
    '<span class="meta nocode"><b>Allow:</b> {allow}</span>\n'
    '<span class="meta nocode"><b>Content-Type:</b> application/json</span>\n'
    '\n'
    '{body}</pre>\n'
    '          </div>\n'
    '        </div>\n'
    '      </div>\n'
    '    </div>\n'
    '  </body>\n'
    '</html>\n'
    ''
)


def render(document: Any, context: dict) -> str:
    """Render a document as the browsable HTML page."""
    view = context.get('view')
    request = context.get('request')
    name = view.get_view_name() if view is not None else 'Api Root'
    body = json.dumps(document, ensure_ascii=False, indent=4,
                      separators=(',', ': '))
    return TEMPLATE.format(
        name=name,
        path=request.path,
        status=200,
        reason='OK',
        allow=', '.join(view.allowed_methods) if view else '',
        body=body,
    )


def ensure_csrf_cookie(request, response) -> None:
    """Stamp the ``csrftoken`` cookie the browsable page sets.

    The cookie is always sent, the request's own token kept when it carries
    one, which renews the expiry timer the way the retired stack renewed it.
    The cookie makes the response vary on the caller's own cookie, so the
    ``Cookie`` entry is folded into the ``Vary`` list.
    """
    wire.patch_vary(response, ('Cookie',))
    token = request.cookies.get(CSRF_COOKIE_NAME)
    if token is None or len(token) != CSRF_TOKEN_LENGTH \
            or not token.isalnum():
        token = csrf_token()
    cookie = SimpleCookie()
    cookie[CSRF_COOKIE_NAME] = token
    cookie[CSRF_COOKIE_NAME]['expires'] = formatdate(
        time.time() + CSRF_COOKIE_MAX_AGE, usegmt=True)
    cookie[CSRF_COOKIE_NAME]['max-age'] = CSRF_COOKIE_MAX_AGE
    cookie[CSRF_COOKIE_NAME]['path'] = '/'
    cookie[CSRF_COOKIE_NAME]['samesite'] = 'Lax'
    # The retired stack wrote the cookie through its WSGI handler, which
    # prefixes the morsel with a header name; the ASGI server validates
    # header values, so the cookie is written without that leading space.
    response.cookies.append(cookie[CSRF_COOKIE_NAME].OutputString())


def csrf_token() -> str:
    """A fresh token, the thirty-two signs the retired stack minted."""
    alphabet = string.ascii_letters + string.digits
    return ''.join(secrets.choice(alphabet) for _ in range(CSRF_TOKEN_LENGTH))
