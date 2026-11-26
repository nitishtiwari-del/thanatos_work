"""The media types a request body may be declared as."""

import json
from typing import Any, Sequence
from urllib.parse import parse_qsl

from app.datastructures import FormData
from app.wire import ParseError


URLENCODED = 'application/x-www-form-urlencoded'
MULTIPART = 'multipart/form-data'

FORM_MEDIA_TYPES = (URLENCODED, MULTIPART)


def media_type_name(media_type: str) -> str:
    """Return a media type without its parameters."""
    return media_type.split(';')[0].strip().lower()


def is_form_media_type(media_type: str) -> bool:
    """Say whether a body declared as ``media_type`` is a form."""
    return media_type_name(media_type) in FORM_MEDIA_TYPES


class BaseParser:
    """Decodes a request body of one media type."""

    media_type: str = ''

    @classmethod
    def handles(cls, media_type: str) -> bool:
        return media_type_name(media_type) == cls.media_type

    def parse(self, body: bytes, media_type: str,
              form: Sequence[tuple[str, Any]] | None) -> Any:
        raise NotImplementedError('.parse() must be overridden.')


class JSONParser(BaseParser):
    """Decode a JSON body."""

    media_type = 'application/json'

    def parse(self, body: bytes, media_type: str,
              form: Sequence[tuple[str, Any]] | None) -> Any:
        if not body.strip():
            return {}
        try:
            decoded = json.loads(body.decode('utf-8'))
        except ValueError as exc:
            raise ParseError(f'JSON parse error - {exc}')
        # An empty document and an explicit null both read as no fields.
        return {} if decoded is None else decoded


class FormParser(BaseParser):
    """Read an urlencoded form body."""

    media_type = URLENCODED

    def parse(self, body: bytes, media_type: str,
              form: Sequence[tuple[str, Any]] | None) -> FormData:
        if form is not None:
            return FormData(form)
        return FormData(parse_qsl(body.decode('utf-8'),
                                  keep_blank_values=True))


class MultiPartParser(BaseParser):
    """Read a multipart form body, uploaded files included."""

    media_type = MULTIPART

    def parse(self, body: bytes, media_type: str,
              form: Sequence[tuple[str, Any]] | None) -> FormData:
        return FormData(form or [])
