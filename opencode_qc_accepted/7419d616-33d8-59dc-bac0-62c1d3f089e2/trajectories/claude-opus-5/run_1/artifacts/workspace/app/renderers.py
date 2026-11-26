"""The renderers a response may be published through."""

from typing import Any, Mapping

from app import browsable, wire


class BaseRenderer:
    """Turns the data of a response into the bytes that go on the wire."""

    media_type: str = ''
    format: str = ''
    charset: str | None = None

    @property
    def content_type(self) -> str:
        """The ``Content-Type`` a response rendered by this is published as."""
        if self.charset is None:
            return self.media_type
        return '{}; charset={}'.format(self.media_type, self.charset)

    def render(self, data: Any, context: Mapping[str, Any]) -> bytes:
        raise NotImplementedError('.render() must be overridden.')


class JSONRenderer(BaseRenderer):
    """Publish a response as a compact JSON document."""

    media_type = 'application/json'
    format = 'json'
    charset = None

    def render(self, data: Any, context: Mapping[str, Any]) -> bytes:
        return wire.json_bytes(data)


class BrowsableAPIRenderer(BaseRenderer):
    """Publish a response as the browsable page of the API."""

    media_type = 'text/html'
    format = 'api'
    charset = 'utf-8'

    def render(self, data: Any, context: Mapping[str, Any]) -> bytes:
        return browsable.render_page(data, context)
