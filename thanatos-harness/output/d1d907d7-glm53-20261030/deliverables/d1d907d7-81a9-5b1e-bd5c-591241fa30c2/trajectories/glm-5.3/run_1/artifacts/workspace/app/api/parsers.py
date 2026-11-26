"""Parsers turn the body of a request into the data the views work with."""
import json

from app.api.exceptions import ParseError


class BaseParser:
    """Base of every parser, subclasses set :attr:`media_type`."""

    media_type = None

    def parse(self, stream, media_type=None, parser_context=None):
        raise NotImplementedError('parse() must be implemented')


class JSONParser(BaseParser):
    """Parses a JSON encoded body."""

    media_type = 'application/json'

    def parse(self, stream, media_type=None, parser_context=None):
        try:
            return json.loads(stream)
        except ValueError as exc:
            raise ParseError('JSON parse error - {}'.format(exc))


class FormParser(BaseParser):
    """Parses an url encoded form body."""

    media_type = 'application/x-www-form-urlencoded'

    def parse(self, stream, media_type=None, parser_context=None):
        from app.api.datastructures import MultiValueDict

        pairs = []
        for key, value in stream.items():
            pairs.append((key, value))
        return MultiValueDict(pairs)


class MultiPartParser(BaseParser):
    """Parses a multipart form body, files included."""

    media_type = 'multipart/form-data'

    def parse(self, stream, media_type=None, parser_context=None):
        data, files = stream
        return data, files
