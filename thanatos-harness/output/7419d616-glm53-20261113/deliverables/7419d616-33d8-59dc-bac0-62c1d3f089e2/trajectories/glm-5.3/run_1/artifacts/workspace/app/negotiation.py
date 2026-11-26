"""Content negotiation: the renderers offered and the way one is selected.

Two renderers are offered, JSON then the ``app.browsable`` HTML page, and the
selectors rank a ``.json``/``.api`` suffix over ``?format=`` over ``Accept``.

* An empty ``?format=`` is ignored, the last repeat wins and the match is case
  sensitive.
* An unknown format is ``404`` ``{"detail": "Bulunamadı."}`` raised before
  ``Accept`` is read and before the caller is identified.
* An unweighted ``*/*`` or no ``Accept`` header selects JSON.
* A refused renderer is ``406``.
"""

from __future__ import annotations

from typing import Any

from app import exceptions

FORMAT_QUERY_PARAM = 'format'


class MediaType:
    """A media type header, split into its type, its subtype and its params."""

    def __init__(self, media_type: str = None):
        self.orig = media_type or ''
        self.full_type, self.params = _parse_header(self.orig)
        self.main_type, _, self.sub_type = self.full_type.partition('/')

    def match(self, other: 'MediaType') -> bool:
        """Return true if this media type satisfies the one requested."""
        for key in self.params:
            if key != 'q' and other.params.get(key) != self.params[key]:
                return False
        if (self.sub_type != '*' and other.sub_type != '*'
                and other.sub_type != self.sub_type):
            return False
        if (self.main_type != '*' and other.main_type != '*'
                and other.main_type != self.main_type):
            return False
        return True

    @property
    def precedence(self) -> int:
        """How specific the media type is, from ``0`` for ``*/*`` to ``3``."""
        if self.main_type == '*':
            return 0
        if self.sub_type == '*':
            return 1
        if not self.params or list(self.params) == ['q']:
            return 2
        return 3

    def with_params(self, media_type: str) -> str:
        """A media type string, carrying the params the request asked for."""
        if not self.params:
            return media_type
        return ';'.join(
            (media_type,)
            + tuple('%s=%s' % (key, value)
                    for key, value in self.params.items())
        )


def _parse_header(value: str) -> tuple:
    full_type = value.split(';', 1)[0].strip().lower()
    params = {}
    for parameter in value.split(';')[1:]:
        name, _, param = parameter.strip().partition('=')
        if name:
            params[name.strip().lower()] = param.strip()
    return full_type, params


class Renderer:
    """A renderer, turning a document into response bytes."""

    media_type = 'application/json'
    format = 'json'
    charset = None

    def render(self, data: Any, context: dict = None) -> bytes:
        raise NotImplementedError('render() must be implemented.')

    def render_data(self, response, context: dict) -> None:
        """Write the rendered document onto the response."""
        response.body = self.render(response.data, context)
        response.content_type = self.content_type(context)

    def content_type(self, context: dict) -> str:
        """The media type the response carries."""
        return self.media_type


class JSONRenderer(Renderer):
    """The compact JSON renderer, with no charset parameter."""

    media_type = 'application/json'
    format = 'json'

    def render(self, data: Any, context: dict = None) -> bytes:
        from app import wire
        return wire.dumps(data).encode('utf-8')


class BrowsableRenderer(Renderer):
    """The HTML page the ``app.browsable`` module renders.

    The page carries the ``csrftoken`` cookie and the ``Cookie`` entry in the
    ``Vary`` list, as the retired stack's own browsable page did.
    """

    media_type = 'text/html'
    format = 'api'
    charset = 'utf-8'

    def render(self, data: Any, context: dict = None) -> bytes:
        from app import browsable
        return browsable.render(data, context).encode('utf-8')

    def content_type(self, context: dict) -> str:
        return 'text/html; charset=%s' % self.charset

    def render_data(self, response, context: dict) -> None:
        from app import browsable
        super().render_data(response, context)
        browsable.ensure_csrf_cookie(context['request'], response)


def renderers() -> list:
    """The renderers the pipeline offers, JSON first."""
    return [JSONRenderer(), BrowsableRenderer()]


def select_renderer(request, renderers: list,
                    format_suffix: str = None) -> tuple:
    """Return the ``(renderer, media type)`` pair the request is answered with.

    The selectors rank a format suffix over ``?format=`` over ``Accept``.
    """
    available = list(renderers)
    format_name = format_suffix or _format_query_param(request)

    if format_name:
        available = [renderer for renderer in available
                     if renderer.format == format_name]
        if not available:
            raise exceptions.NotFound()

    accepts = _accept_list(request)
    for media_type_set in _order_by_precedence(accepts):
        for renderer in available:
            offered = MediaType(renderer.media_type)
            for media_type in media_type_set:
                requested = MediaType(media_type)
                if offered.match(requested):
                    if offered.precedence > requested.precedence:
                        # The request asked for ``*/*``; answer with the
                        # renderer's own type, carrying the request's params.
                        return renderer, offered.with_params(
                            renderer.media_type)
                    return renderer, media_type

    raise exceptions.NotAcceptable()


def _format_query_param(request) -> str:
    """The ``format`` query parameter, the last repeat winning."""
    values = request.query_params.getlist(FORMAT_QUERY_PARAM)
    return values[-1] if values else None


def _accept_list(request) -> list:
    """The tokenized ``Accept`` header, ``*/*`` when it is not sent.

    An empty header names no media type at all, so it refuses every renderer
    the pipeline offers.
    """
    header = request.headers.get('accept')
    if header is None:
        return ['*/*']
    return [token.strip() for token in header.split(',')]


def _order_by_precedence(accepts: list) -> list:
    """Group the media types by specificity, the most specific first."""
    groups = [set() for _ in range(4)]
    for media_type in accepts:
        groups[MediaType(media_type).precedence].add(media_type)
    return [group for group in groups if group]
