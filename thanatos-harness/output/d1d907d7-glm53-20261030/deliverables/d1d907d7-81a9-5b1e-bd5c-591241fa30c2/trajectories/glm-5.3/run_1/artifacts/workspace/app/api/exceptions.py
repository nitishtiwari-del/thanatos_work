"""Exceptions the API answers with."""
from app.api import status
from app.i18n import gettext


class APIException(Exception):
    """Base class of every exception the API renders as a response."""

    status_code = status.HTTP_500_INTERNAL_SERVER_ERROR
    default_detail = 'A server error occurred.'
    default_code = 'error'
    auth_header = None

    def __init__(self, detail=None, status_code=None):
        if detail is None:
            detail = gettext(self.default_detail)
        self.detail = detail
        if status_code is not None:
            self.status_code = status_code
        super().__init__(str(detail))

    def __str__(self):
        return str(self.detail)

    def get_body(self):
        """Return the body rendered for this exception."""
        if isinstance(self.detail, (list, dict)):
            return self.detail
        return {'detail': self.detail}

    def get_headers(self):
        """Return the headers rendered for this exception."""
        if self.auth_header:
            return {'WWW-Authenticate': self.auth_header}
        return {}


class ParseError(APIException):
    status_code = status.HTTP_400_BAD_REQUEST
    default_detail = 'Malformed request.'
    default_code = 'parse_error'


class UnsupportedMediaType(APIException):
    status_code = status.HTTP_415_UNSUPPORTED_MEDIA_TYPE
    default_detail = 'Unsupported media type "{media_type}" in request.'
    default_code = 'unsupported_media_type'

    def __init__(self, media_type, detail=None, status_code=None):
        if detail is None:
            detail = gettext(self.default_detail).format(media_type=media_type)
        self.media_type = media_type
        super().__init__(detail, status_code)


class ValidationError(APIException):
    status_code = status.HTTP_400_BAD_REQUEST
    default_detail = 'Invalid input.'
    default_code = 'invalid'

    def __init__(self, detail=None, status_code=None):
        if detail is None:
            detail = gettext(self.default_detail)
        if isinstance(detail, tuple):
            detail = list(detail)
        elif not isinstance(detail, (list, dict)):
            detail = [detail]
        super().__init__(detail, status_code)


class AuthenticationFailed(APIException):
    status_code = status.HTTP_401_UNAUTHORIZED
    default_detail = 'Incorrect authentication credentials.'
    default_code = 'authentication_failed'


class NotAuthenticated(APIException):
    status_code = status.HTTP_401_UNAUTHORIZED
    default_detail = 'Authentication credentials were not provided.'
    default_code = 'not_authenticated'


class PermissionDenied(APIException):
    status_code = status.HTTP_403_FORBIDDEN
    default_detail = 'You do not have permission to perform this action.'
    default_code = 'permission_denied'


class NotFound(APIException):
    status_code = status.HTTP_404_NOT_FOUND
    default_detail = 'Not found.'
    default_code = 'not_found'


class MethodNotAllowed(APIException):
    status_code = status.HTTP_405_METHOD_NOT_ALLOWED
    default_detail = 'Method "{method}" not allowed.'
    default_code = 'method_not_allowed'

    def __init__(self, method, detail=None, status_code=None):
        if detail is None:
            detail = gettext(self.default_detail).format(method=method)
        self.method = method
        super().__init__(detail, status_code)


class NotAcceptable(APIException):
    status_code = status.HTTP_406_NOT_ACCEPTABLE
    default_detail = 'Could not satisfy the request Accept header.'
    default_code = 'not_acceptable'

    def __init__(self, detail=None, status_code=None, available_renderers=None):
        self.available_renderers = available_renderers
        super().__init__(detail, status_code)


class Throttled(APIException):
    status_code = status.HTTP_429_TOO_MANY_REQUESTS
    default_detail = 'Request was throttled.'
    default_code = 'throttled'
