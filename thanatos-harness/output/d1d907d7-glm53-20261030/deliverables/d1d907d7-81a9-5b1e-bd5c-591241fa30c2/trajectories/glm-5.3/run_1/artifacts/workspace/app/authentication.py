"""The authenticators the API answers to."""
import json
from urllib.parse import unquote

from app.api.authentication import (AnonymousUser,  # noqa: F401  (published)
                                    BaseAuthentication,
                                    TokenAuthentication)  # noqa: F401
from app.api.messages import (INVALID_TOKEN_FORMAT,  # noqa: F401
                                USER_ACCOUNT_INACTIVE)  # noqa: F401


class CookieTokenAuthentication(BaseAuthentication):
    """Reads the ``token`` of a url encoded ``session`` cookie.

    The session cookie never authenticates a request, so the authenticator
    always returns ``None``: the API is only reachable with a token header.
    """

    def authenticate(self, request):
        self.read_token(request)
        return None

    def read_token(self, request):
        """Return the token the session cookie carries, if any."""
        token_data = request.COOKIES.get('session')
        if not token_data:
            return None

        try:
            decoded = unquote(token_data)
            token = json.loads(decoded).get('token')
        except (ValueError, AttributeError, TypeError):
            return None

        if not isinstance(token, str) or not token:
            return None
        return token

    def authenticate_header(self, request):
        return None
