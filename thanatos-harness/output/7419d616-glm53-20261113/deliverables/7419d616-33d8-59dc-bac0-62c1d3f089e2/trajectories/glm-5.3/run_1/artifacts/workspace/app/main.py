"""The ASGI application.

The pipeline a request runs through is the one the retired stack ran it
through: the outer host and slash checks, then the routed dispatch with one
database session held open for the request. The handlers are synchronous, so
they run off the event loop, in a thread pool.
"""

from __future__ import annotations

from starlette.concurrency import run_in_threadpool
from starlette.types import Receive, Scope, Send

from app import middleware, wire
from app.request import Request


def build_headers(response, head: bool) -> list:
    """The headers the ASGI layer sends, the content type first."""
    headers = []
    if response.content_type:
        headers.append(
            (b'Content-Type', response.content_type.encode('latin-1'))
        )
    for name, value in response.headers.items():
        headers.append((name.encode('latin-1'), str(value).encode('latin-1')))
    for value in response.cookies:
        headers.append((b'Set-Cookie', value.encode('latin-1')))
    if head:
        headers = [(name, value) for name, value in headers
                   if name != b'Content-Length']
    elif (response.status != wire.HTTP_204_NO_CONTENT
            and b'Content-Length' not in {name for name, _ in headers}):
        # A length the server always carries, so the body is not chunked.
        headers.append((b'Content-Length', str(len(response.body)).encode()))
    return headers


async def send_response(response, scope: Scope, send: Send) -> None:
    """Send a response; a ``HEAD`` answers with the status and no body."""
    head = scope['method'].upper() == 'HEAD'
    headers = build_headers(response, head)
    body = b'' if head else response.body

    await send({
        'type': 'http.response.start',
        'status': response.status,
        'headers': headers,
    })
    await send({'type': 'http.response.body', 'body': body})


def create_app():
    """The ASGI application."""

    async def asgi_app(scope: Scope, receive: Receive, send: Send) -> None:
        if scope['type'] != 'http':
            raise ValueError('Only the http scope is handled.')

        request = Request(scope, receive)
        await request.load_body()

        response = await run_in_threadpool(middleware.handle_request, request)
        await send_response(response, scope, send)

    return asgi_app


app = create_app()
application = app
