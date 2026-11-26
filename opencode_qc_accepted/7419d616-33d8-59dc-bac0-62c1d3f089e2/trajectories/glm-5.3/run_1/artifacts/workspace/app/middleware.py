"""The middleware chain: the outer checks and the headers a response carries.

The request phase runs the layers in the order they are configured, the
response phase runs them back. The host check and the slash redirect sit at
the front, so the responses they produce never reach the layers behind them
and carry only the security headers. The routed pipeline sits at the back,
so its responses -- the routed ones and the technical pages alike -- pass
through the content language, the frame options and the security headers.
"""

from __future__ import annotations

from functools import partial
from typing import Callable, List

from app import db, debug, exceptions, settings, urls, wire
from app.request import Request
from app.views import resolve_dotted_path


class BaseMiddleware:
    """The contract every layer of the chain implements."""

    def process_request(self, request: Request):
        """The response the layer answers with itself, or ``None``."""
        return None

    def process_response(self, request: Request,
                         response: wire.Response) -> wire.Response:
        """The response, stamped with what the layer adds."""
        return response


class SecurityHeadersMiddleware(BaseMiddleware):
    """The security headers every response carries."""

    def process_response(self, request: Request,
                         response: wire.Response) -> wire.Response:
        for name, value in wire.SECURITY_HEADERS:
            response.headers[name] = value
        return response


class HostMiddleware(BaseMiddleware):
    """The host check, the first check a request meets.

    A host outside the allowed ones answers with the page its own failure
    renders, which never reaches the layers behind this one.
    """

    def process_request(self, request: Request):
        try:
            request.get_host()
        except exceptions.DisallowedHost as exc:
            return debug.server_error_page(
                request, exc, status=wire.HTTP_400_BAD_REQUEST)
        return None


class CommonMiddleware(BaseMiddleware):
    """The trailing slash redirect, and the length a body carries.

    A path that does not resolve but whose slashed variant does answers with
    a redirect, which never reaches the layers behind this one.
    """

    def process_request(self, request: Request):
        return append_slash_redirect(request)

    def process_response(self, request: Request,
                         response: wire.Response) -> wire.Response:
        response.headers.setdefault('Content-Length',
                                    str(len(response.body)))
        return response


class XFrameOptionsMiddleware(BaseMiddleware):
    """The frame options a routed response carries."""

    def process_response(self, request: Request,
                         response: wire.Response) -> wire.Response:
        response.headers['X-Frame-Options'] = settings.X_FRAME_OPTIONS
        return response


class LocaleMiddleware(BaseMiddleware):
    """The content language a routed response answers with.

    The language the request asked for is folded into the vary list after
    the first entry the routed response carries, and the content language is
    only set when the response does not name one.
    """

    def process_response(self, request: Request,
                         response: wire.Response) -> wire.Response:
        """Fold the language into the vary list, keeping its position."""
        vary = response.headers.get('Vary')
        entries = [entry.strip() for entry in vary.split(',')] if vary else []
        response.headers['Vary'] = wire.join_vary(
            wire.fold_vary(entries, 'Accept-Language'))
        response.headers.setdefault('Content-Language',
                                    settings.LANGUAGE_CODE)
        return response


def load_middlewares() -> List[BaseMiddleware]:
    """The configured chain, the layers in the order they are listed."""
    return [resolve_dotted_path(name)() for name in settings.MIDDLEWARE]


def append_slash_redirect(request: Request):
    """The redirect a missing trailing slash answers with, or ``None``.

    The redirect fires only when the bare path does not resolve and the
    slashed one does.
    """
    path = request.path
    if path.endswith('/'):
        return None

    slashed = path + '/'
    if urls.is_valid_path(path) or not urls.is_valid_path(slashed):
        return None

    location = slashed
    if request.query_string:
        location += '?' + request.query_string.decode('latin-1')

    response = wire.Response(b'', status=wire.HTTP_301_MOVED_PERMANENTLY,
                             content_type=wire.HTML_CONTENT_TYPE)
    response.headers['Location'] = location
    return response


class Pipeline:
    """The configured chain, run around the routed pipeline.

    The request phase runs the layers in order until one answers with a
    response of its own; the response phase runs the layers the request
    passed through, in reverse. A layer that raises in the request phase
    leaves the layers behind it untouched, which is what keeps the outer
    responses free of the routed headers.
    """

    def __init__(self, middlewares: List[BaseMiddleware]):
        self.middlewares = middlewares

    def __call__(self, request: Request, view: Callable) -> wire.Response:
        passed = []
        for middleware in self.middlewares:
            passed.append(middleware)
            response = middleware.process_request(request)
            if response is not None:
                return self.respond(request, passed, response)
        return self.respond(request, passed, view())

    def respond(self, request: Request, passed: List[BaseMiddleware],
                response: wire.Response) -> wire.Response:
        """Send the response back through the layers the request passed."""
        for middleware in reversed(passed):
            response = middleware.process_response(request, response)
        return response


def handle_request(request: Request) -> wire.Response:
    """Run a request through the chain, one database session held open for it.

    The session is committed when the route answers and rolled back when it
    fails, and closed whichever way the request ends, so no state is shared
    between requests.
    """
    view, kwargs = urls.resolve(request.path)
    pipeline = Pipeline(load_middlewares())

    if view is None:
        return pipeline(request, lambda: debug.not_found_page(request))

    session = db.new_session()
    request.session = session

    def routed() -> wire.Response:
        try:
            response = view(request, **kwargs)
        except Exception:
            session.rollback()
            raise
        session.commit()
        return response

    def error_page(exc: BaseException) -> wire.Response:
        """The technical page a failure the route did not catch renders."""
        return debug.server_error_page(request, exc)

    try:
        return pipeline(request, routed)
    except Exception as error:
        return pipeline(request, partial(error_page, error))
    finally:
        session.close()
