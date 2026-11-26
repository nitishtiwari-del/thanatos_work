"""The HTTP wire: status codes, error envelopes, headers and JSON bytes.

Every route answers through this module so the byte layout of a body, the
shape of an error document and the headers of a response are decided in one
place.
"""

from typing import Any, Iterable, Mapping

import json

from starlette.responses import Response as HttpResponse


HTTP_200_OK = 200
HTTP_201_CREATED = 201
HTTP_204_NO_CONTENT = 204
HTTP_301_MOVED_PERMANENTLY = 301
HTTP_400_BAD_REQUEST = 400
HTTP_401_UNAUTHORIZED = 401
HTTP_403_FORBIDDEN = 403
HTTP_404_NOT_FOUND = 404
HTTP_405_METHOD_NOT_ALLOWED = 405
HTTP_406_NOT_ACCEPTABLE = 406
HTTP_415_UNSUPPORTED_MEDIA_TYPE = 415
HTTP_500_INTERNAL_SERVER_ERROR = 500

#: Bodies stay compact and keep non-ascii characters as themselves.
JSON_SEPARATORS = (',', ':')

SAFE_METHODS = ('GET', 'HEAD', 'OPTIONS')


def error_details(detail: Any) -> Any:
    """Normalise an error detail into strings, mappings and lists."""
    if isinstance(detail, Mapping):
        return {key: error_details(value) for key, value in detail.items()}
    if isinstance(detail, (list, tuple)):
        return [error_details(value) for value in detail]
    return str(detail)


class APIException(Exception):
    """An exception a route may answer with."""

    status_code = HTTP_500_INTERNAL_SERVER_ERROR
    default_detail = 'Sunucu hatası oluştu.'

    def __init__(self, detail: Any = None):
        if detail is None:
            detail = self.default_detail
        self.detail = error_details(detail)
        self.headers: dict[str, str] = {}
        super().__init__(self.detail)


class ParseError(APIException):
    status_code = HTTP_400_BAD_REQUEST
    default_detail = 'Hatalı istek.'


class ValidationError(APIException):
    status_code = HTTP_400_BAD_REQUEST
    default_detail = 'Geçersiz girdi.'

    def __init__(self, detail: Any = None):
        if detail is None:
            detail = self.default_detail
        if not isinstance(detail, (Mapping, list, tuple)):
            detail = [detail]
        super().__init__(detail)


class AuthenticationFailed(APIException):
    status_code = HTTP_401_UNAUTHORIZED
    default_detail = 'Yanlış kimlik bilgisi.'


class NotAuthenticated(APIException):
    status_code = HTTP_401_UNAUTHORIZED
    default_detail = 'Giriş bilgileri verilmedi.'


class PermissionDenied(APIException):
    status_code = HTTP_403_FORBIDDEN
    default_detail = 'Bu işlemi yapmak için izniniz bulunmuyor.'


class NotFound(APIException):
    status_code = HTTP_404_NOT_FOUND
    default_detail = 'Bulunamadı.'


class MethodNotAllowed(APIException):
    status_code = HTTP_405_METHOD_NOT_ALLOWED
    default_detail = '"{method}" metoduna izin verilmiyor.'

    def __init__(self, method: str, detail: Any = None):
        if detail is None:
            detail = self.default_detail.format(method=method)
        super().__init__(detail)


class NotAcceptable(APIException):
    status_code = HTTP_406_NOT_ACCEPTABLE
    default_detail = ('İsteğe ait Accept başlık bilgisi yanıt verilecek '
                      'başlık bilgileri arasında değil.')


class UnsupportedMediaType(APIException):
    status_code = HTTP_415_UNSUPPORTED_MEDIA_TYPE
    default_detail = 'İstekte desteklenmeyen medya tipi: "{media_type}".'

    def __init__(self, media_type: str, detail: Any = None):
        if detail is None:
            detail = self.default_detail.format(media_type=media_type)
        super().__init__(detail)


def as_serializer_error(exc: ValidationError) -> dict:
    """Spread a validation error over the field keys it was raised for."""
    detail = exc.detail
    if isinstance(detail, Mapping):
        return {
            key: value if isinstance(value, (list, Mapping)) else [value]
            for key, value in detail.items()
        }
    return {'non_field_errors': detail}


def exception_payload(exc: APIException) -> Any:
    """Return the body an exception is published as.

    A scalar detail is named, a mapping or a list stands on its own.
    """
    if isinstance(exc.detail, (Mapping, list)):
        return exc.detail
    return {'detail': exc.detail}


class Response:
    """What a handler answers with, before it is rendered."""

    def __init__(self, data: Any = None, status: int = HTTP_200_OK,
                 headers: Mapping[str, str] | None = None):
        self.data = data
        self.status = status
        self.headers = dict(headers or {})


def json_bytes(data: Any) -> bytes:
    """Encode ``data`` as the body of a JSON response."""
    return json.dumps(
        data, ensure_ascii=False, separators=JSON_SEPARATORS,
    ).encode('utf-8')


def patch_vary_headers(headers: dict, names: Iterable[str]) -> None:
    """Fold ``names`` into the ``Vary`` header, keeping what is there."""
    existing = [item.strip() for item in headers.get('Vary', '').split(',')]
    existing = [item for item in existing if item]
    lowered = {item.lower() for item in existing}
    for name in names:
        if name.lower() not in lowered:
            existing.append(name)
            lowered.add(name.lower())
    headers['Vary'] = ', '.join(existing)


def build_response(method: str, response: Response, renderer,
                   allow: Iterable[str] | None = None,
                   vary: Iterable[str] = ('Accept',),
                   context: Mapping[str, Any] | None = None) -> HttpResponse:
    """Render a handler's answer into the response that goes on the wire."""
    headers = dict(response.headers)
    if allow is not None:
        headers['Allow'] = ', '.join(allow)
    patch_vary_headers(headers, vary)

    if response.status == HTTP_204_NO_CONTENT:
        body, media_type = b'', None
    else:
        body = renderer.render(response.data, context or {})
        media_type = renderer.content_type

    if method == 'HEAD':
        body = b''

    return HttpResponse(content=body, status_code=response.status,
                        headers=headers, media_type=media_type)
