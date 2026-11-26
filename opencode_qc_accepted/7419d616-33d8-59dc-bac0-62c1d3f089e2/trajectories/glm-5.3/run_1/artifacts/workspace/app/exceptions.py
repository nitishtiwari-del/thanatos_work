"""The exception hierarchy the request pipeline raises and renders.

Every exception carries the status and the detail the retired stack's
exception handler produced, and the detail is translated the same way.
"""

from __future__ import annotations

from typing import Any

from app import translation


class ErrorDetail(str):
    """A message the pipeline rendered, carrying the code that raised it."""

    def __new__(cls, string: str, code: str = None):
        self = super().__new__(cls, string)
        self.code = code
        return self

    def __repr__(self) -> str:
        return 'ErrorDetail(string=%r, code=%r)' % (str(self), self.code)

    def __hash__(self) -> int:
        return hash(str(self))


def _error_details(data: Any, code: str = None) -> Any:
    """Descend into the detail structure, wrapping every message."""
    if isinstance(data, (list, tuple)):
        return [_error_details(item, code) for item in data]
    if isinstance(data, dict):
        return {key: _error_details(value, code)
                for key, value in data.items()}
    return ErrorDetail(str(data), getattr(data, 'code', code))


class APIException(Exception):
    """The base of the exceptions the pipeline renders as a response."""

    status_code = 500
    default_detail = 'A server error occurred.'
    default_code = 'error'

    def __init__(self, detail: Any = None, code: str = None):
        if detail is None:
            detail = translation.gettext(self.default_detail)
        if code is None:
            code = self.default_code
        self.detail = _error_details(detail, code)
        self.code = code
        super().__init__(str(self.detail))

    def __str__(self) -> str:
        return str(self.detail)

    @property
    def message(self) -> Any:
        return self.detail


class ValidationError(APIException):
    """The failure a read or a validation raises, answered as a 400.

    A validation failure may collect many errors together, so the detail is
    always a list when it is not a mapping of field names onto messages.
    """

    status_code = 400
    default_detail = 'Invalid input.'
    default_code = 'invalid'

    def __init__(self, detail: Any = None, code: str = None):
        if detail is None:
            detail = self.default_detail
        if not isinstance(detail, (dict, list, tuple)):
            detail = [detail]
        super().__init__(detail, code)


class ParseError(APIException):
    status_code = 400
    default_detail = 'Malformed request.'
    default_code = 'parse_error'


class AuthenticationFailed(APIException):
    status_code = 401
    default_detail = 'Incorrect authentication credentials.'
    default_code = 'authentication_failed'


class NotAuthenticated(APIException):
    status_code = 401
    default_detail = 'Authentication credentials were not provided.'
    default_code = 'not_authenticated'


class PermissionDenied(APIException):
    status_code = 403
    default_detail = 'You do not have permission to perform this action.'
    default_code = 'permission_denied'


class NotFound(APIException):
    status_code = 404
    default_detail = 'Not found.'
    default_code = 'not_found'


class MethodNotAllowed(APIException):
    status_code = 405
    default_detail = 'Method "{method}" not allowed.'
    default_code = 'method_not_allowed'

    def __init__(self, method: str, detail: Any = None):
        detail = detail or translation.format_message(
            translation.gettext(self.default_detail), method=method
        )
        super().__init__(detail)
        self.method = method


class NotAcceptable(APIException):
    status_code = 406
    default_detail = 'Could not satisfy the request Accept header.'
    default_code = 'not_acceptable'


class UnsupportedMediaType(APIException):
    status_code = 415
    default_detail = 'Unsupported media type "{media_type}" in request.'
    default_code = 'unsupported_media_type'

    def __init__(self, media_type: str, detail: Any = None):
        detail = detail or translation.format_message(
            translation.gettext(self.default_detail), media_type=media_type
        )
        super().__init__(detail)
        self.media_type = media_type


class Http404(Exception):
    """The not-found marker a lookup raises for a routed response."""

    def __init__(self, message: str = None):
        self.message = message
        super().__init__(message)


class ObjectDoesNotExist(Exception):
    """The base of the lookup failures the models raise."""

    def __init__(self, message: str = None):
        self.message = message or 'Matching query does not exist.'
        super().__init__(self.message)


class MultipleObjectsReturned(Exception):
    """Raised when a single-row lookup matches more than one row."""

    def __init__(self, message: str = None):
        self.message = message or 'Matching query returned more than one row.'
        super().__init__(self.message)


class ImproperlyConfigured(Exception):
    """Raised when a declared field is not present on its model."""


class FieldError(Exception):
    """Raised when a query names a column the model does not carry."""


class DisallowedHost(Exception):
    """Raised when the request names a host outside the allowed list."""
