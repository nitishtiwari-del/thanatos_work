"""Body parsing: the raw request body read into a document.

Mutating routes read and validate the body themselves, so a bad request is
``400`` with a field-keyed body, never a framework shaped ``422``.

* ``application/json`` bodies are decoded, malformed JSON carrying the
  decoder's own message prefixed ``JSON parse error - ``.
* An empty body decodes to an empty mapping, whatever the media type.
* An urlencoded or multipart body is read as a form, a repeated field
  collapsing into a list.
* ``text/plain`` or any other unknown media type is ``415``.
"""

from __future__ import annotations

import json
from typing import Any
from urllib.parse import parse_qsl

from python_multipart.multipart import FormParser as MultipartFormParser

from app import exceptions

JSON_MEDIA_TYPE = 'application/json'
JSON_MEDIA_SUFFIX = '+json'
FORM_MEDIA_TYPE = 'application/x-www-form-urlencoded'
MULTIPART_MEDIA_TYPE = 'multipart/form-data'


class MediaType:
    """A media type header, split into its type and its parameters."""

    def __init__(self, content_type: str = None):
        self.full_type = ''
        if content_type:
            self.full_type = content_type.split(';', 1)[0].strip().lower()

    @property
    def is_json(self) -> bool:
        return (self.full_type == JSON_MEDIA_TYPE
                or self.full_type.endswith(JSON_MEDIA_SUFFIX))

    @property
    def is_form(self) -> bool:
        return self.full_type == FORM_MEDIA_TYPE

    @property
    def is_multipart(self) -> bool:
        return self.full_type == MULTIPART_MEDIA_TYPE

    @property
    def declared(self) -> bool:
        return bool(self.full_type)


class UploadedFile:
    """A file read out of a multipart body, carrying its name and content."""

    def __init__(self, name: str, content: bytes):
        self.name = name
        self.content = content
        self.size = len(content)

    def read(self) -> bytes:
        return self.content

    def seek(self, position: int) -> None:
        return None


class FormDocument(dict):
    """A parsed form, holding every value a repeated field carried."""

    def get(self, name: str, default: Any = None) -> Any:
        values = super().get(name)
        if not values:
            return default
        return values[-1]

    def getlist(self, name: str) -> list:
        return list(super().get(name, []))

    def copy(self) -> 'FormDocument':
        clone = FormDocument(self)
        return clone


class BaseParser:
    """A media type the routes accept."""

    media_type = None

    def parse(self, body: bytes):
        raise NotImplementedError('parse() must be implemented.')


class JSONParser(BaseParser):
    media_type = JSON_MEDIA_TYPE

    def parse(self, body: bytes):
        return parse_json(body)


class FormParser(BaseParser):
    media_type = FORM_MEDIA_TYPE

    def parse(self, body: bytes):
        return parse_form(body)


class MultiPartParser(BaseParser):
    media_type = MULTIPART_MEDIA_TYPE

    def parse(self, body: bytes):
        return parse_multipart(body, 'multipart/form-data')


def parse_body(request) -> Any:
    """Read the raw body of a request into a document.

    Raises :class:`~app.exceptions.ParseError` for malformed JSON and
    :class:`~app.exceptions.UnsupportedMediaType` for an unknown media type.
    """
    content_type = request.headers.get('content-type') or ''
    media_type = MediaType(content_type)

    if media_type.is_json:
        return parse_json(request.body)

    if media_type.is_form:
        return parse_form(request.body)

    if media_type.is_multipart:
        return parse_multipart(request.body, content_type)

    raise exceptions.UnsupportedMediaType(request.content_type)


def parse_json(body: bytes) -> Any:
    """Decode a JSON body, an empty document decoding to ``{}``."""
    if not body:
        return {}
    try:
        document = json.loads(body.decode('utf-8'))
    except UnicodeDecodeError as exc:
        raise exceptions.ParseError('JSON parse error - %s' % exc)
    except ValueError as exc:
        raise exceptions.ParseError('JSON parse error - %s' % exc)
    return document


def parse_form(body: bytes) -> FormDocument:
    """Read an urlencoded body, a repeated field collapsing into a list."""
    document = FormDocument()
    for name, value in parse_qsl(body.decode('utf-8'), keep_blank_values=True):
        document.setdefault(name, []).append(value)
    return document


def parse_multipart(body: bytes, content_type: str) -> FormDocument:
    """Read a multipart body, a file carried as an uploaded file."""
    document = FormDocument()

    def on_field(field):
        document.setdefault(
            field.field_name.decode('latin-1'), []
        ).append(field.value.decode('utf-8'))

    def on_file(file):
        name = file.file_name.decode('utf-8') if file.file_name else ''
        document.setdefault(
            file.field_name.decode('latin-1'), []
        ).append(UploadedFile(name, file.file.getvalue()))

    parser = MultipartFormParser(content_type, on_field, on_file)
    parser.write(body)
    parser.finalize()
    return document
