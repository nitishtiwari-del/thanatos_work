"""Choosing the renderer a response is published through.

A ``.json`` or ``.api`` suffix outranks ``?format=``, which outranks the
``Accept`` header.
"""

from typing import Any, Iterable, Sequence

from app.wire import NotAcceptable, NotFound


class MediaType:
    """One entry of an ``Accept`` header."""

    def __init__(self, media_type: str):
        parts = media_type.split(';')
        self.full_type = parts[0].strip()
        self.main_type, _, self.sub_type = self.full_type.partition('/')
        self.params = {}
        for part in parts[1:]:
            key, _, value = part.partition('=')
            if key.strip():
                self.params[key.strip()] = value.strip()

    @property
    def precedence(self) -> int:
        """How specific this entry is; a higher number wins."""
        if self.main_type == '*':
            return 0
        if self.sub_type == '*':
            return 1
        if not self.params or list(self.params) == ['q']:
            return 2
        return 3

    def matches(self, other: 'MediaType') -> bool:
        """Say whether this entry covers ``other``."""
        for key, value in other.params.items():
            if key != 'q' and self.params.get(key, value) != value:
                return False
        if other.main_type != '*' and self.main_type != '*' \
                and other.main_type != self.main_type:
            return False
        if other.sub_type != '*' and self.sub_type != '*' \
                and other.sub_type != self.sub_type:
            return False
        return True

    def __str__(self) -> str:
        return self.full_type


def order_by_precedence(
        media_types: Iterable[str]) -> list[list[MediaType]]:
    """Group the accepted media types, the most specific group first."""
    groups: dict[int, list[MediaType]] = {0: [], 1: [], 2: [], 3: []}
    for media_type in media_types:
        parsed = MediaType(media_type)
        groups[parsed.precedence].append(parsed)
    return [groups[index] for index in (3, 2, 1, 0) if groups[index]]


class DefaultContentNegotiation:
    """Picks the renderer that answers a request."""

    def filter_renderers(self, renderers: Sequence[Any],
                         format_suffix: str) -> list[Any]:
        """Keep the renderers a named format is served by."""
        renderers = [renderer for renderer in renderers
                     if renderer.format == format_suffix]
        if not renderers:
            raise NotFound()
        return renderers

    def select_renderer(self, request: Any, renderers: Sequence[Any],
                        format_suffix: str | None = None) -> tuple[Any, str]:
        """Return the renderer a response is published through."""
        if format_suffix:
            renderers = self.filter_renderers(renderers, format_suffix)

        accepts = request.headers.get('accept', '*/*').split(',')
        for group in order_by_precedence(accepts):
            for renderer in renderers:
                offered = MediaType(renderer.media_type)
                for accepted in group:
                    if offered.matches(accepted):
                        if offered.precedence > accepted.precedence:
                            return renderer, renderer.media_type
                        return renderer, str(accepted)

        raise NotAcceptable()
