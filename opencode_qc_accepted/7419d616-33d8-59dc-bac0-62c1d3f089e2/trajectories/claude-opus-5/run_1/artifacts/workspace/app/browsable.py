"""The browsable page of the API.

A page is served with a CSRF token, so a form posted from it is accepted; the
token is handed to the middleware that writes the cookie.
"""

import json
from html import escape
from typing import Any, Mapping

from app.security import get_random_string


CSRF_TOKEN_LENGTH = 64

PAGE = """<!DOCTYPE html>
<html lang="tr">
<head>
<meta charset="utf-8">
<meta name="robots" content="NONE,NOARCHIVE">
<title>{title}</title>
</head>
<body>
<h1>{title}</h1>
{description}
<p>{method} {path}</p>
<pre>HTTP {status}
Allow: {allow}
Content-Type: application/json

{content}</pre>
<form method="post" action="{path}">
<input type="hidden" name="csrfmiddlewaretoken" value="{csrf_token}">
</form>
</body>
</html>
"""


def page_title(view: Any) -> str:
    """Name the page after the view that answers it."""
    name = type(view).__name__
    for suffix in ('ViewSet', 'View'):
        if name.endswith(suffix):
            name = name[:-len(suffix)]
    spaced = ''.join(
        f' {letter}' if letter.isupper() and index else letter
        for index, letter in enumerate(name)
    )
    return spaced.strip()


def csrf_token(request: Any) -> str:
    """Mint the CSRF token of this response and ask for its cookie."""
    token = request.state.get('csrf_token')
    if token is None:
        token = get_random_string(CSRF_TOKEN_LENGTH)
        request.state['csrf_token'] = token
    return token


def render_page(data: Any, context: Mapping[str, Any]) -> bytes:
    """Render the browsable page of a response."""
    request = context['request']
    view = context['view']
    response = context['response']
    description = type(view).__doc__ or ''
    return PAGE.format(
        title=escape(page_title(view)),
        description=f'<p>{escape(description.strip())}</p>'
        if description.strip() else '',
        method=escape(request.method),
        path=escape(request.full_path),
        status=response.status,
        allow=escape(', '.join(view.allowed_methods)),
        content=escape(json.dumps(data, ensure_ascii=False, indent=2,
                                  default=str)),
        csrf_token=escape(csrf_token(request)),
    ).encode('utf-8')
