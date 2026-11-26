"""The authenticators the routes resolve the caller with.

``TokenAuthentication`` reads the ``Authorization`` header and resolves a key
against the auth token table. ``CookieTokenAuthentication`` reads the url
encoded ``session`` cookie and resolves its token against the retired
framework's own user table, which is not part of this schema, so it can never
authenticate anybody.
"""

from __future__ import annotations

import json
from urllib.parse import unquote

from app import exceptions, query, translation
from app.exceptions import AuthenticationFailed
from core.models import Token


class BaseAuthentication:
    """The base of the authenticators the pipeline runs."""

    def authenticate(self, request):
        raise NotImplementedError('.authenticate() must be overridden.')

    def authenticate_header(self, request) -> str:
        """The ``WWW-Authenticate`` value a missing credential answers with."""
        return None


class TokenAuthentication(BaseAuthentication):
    """The ``Authorization: Token <key>`` header, one key per account."""

    keyword = 'Token'
    model = Token

    def authenticate(self, request):
        """Resolve the caller from the authorization header, if it names us."""
        auth = self.get_authorization_header(request)

        if not auth or auth[0].lower() != self.keyword.lower().encode():
            return None

        if len(auth) == 1:
            raise AuthenticationFailed(
                translation.gettext(
                    'Invalid token header. No credentials provided.'
                )
            )
        if len(auth) > 2:
            raise AuthenticationFailed(
                translation.gettext(
                    'Invalid token header. Token string should not contain '
                    'spaces.'
                )
            )

        try:
            token = auth[1].decode()
        except UnicodeError:
            raise AuthenticationFailed(
                translation.gettext(
                    'Invalid token header. Token string should not contain '
                    'invalid characters.'
                )
            )

        return self.authenticate_credentials(token, request)

    def authenticate_credentials(self, key: str, request):
        """The account the key belongs to, when its owner is active."""
        lookup = query.lookup(request.session, self.model)
        try:
            token = lookup.by(key=key).get()
        except exceptions.ObjectDoesNotExist:
            raise AuthenticationFailed(translation.gettext('Invalid token.'))

        if not token.user.is_active:
            raise AuthenticationFailed(
                translation.gettext('User inactive or deleted.')
            )

        return (token.user, token)

    def authenticate_header(self, request) -> str:
        return self.keyword

    @staticmethod
    def get_authorization_header(request) -> list:
        """The authorization header split on whitespace, as bytes."""
        auth = request.headers.get('authorization', '')
        return [
            part.encode('latin-1')
            for part in auth.split()
        ]


class FrameworkUser:
    """The retired framework's own user model, not part of this schema.

    The session cookie's token was resolved against the user table the retired
    stack kept beside this one. That table is gone with the stack, so the
    manager that would look it up is unavailable, exactly as it was when the
    account model had been swapped for the project's own.
    """

    class DoesNotExist(Exception):
        """The lookup failure the retired stack's user table raised."""

    @classmethod
    def get(cls, token: str):
        raise AttributeError(
            "Manager isn't available; 'auth.User' has been swapped for "
            "'core.User'"
        )


class CookieTokenAuthentication(BaseAuthentication):
    """The ``session`` cookie, read as an url encoded JSON document."""

    def authenticate(self, request):
        token_data = request.cookies.get('session')
        if not token_data:
            return None
        try:
            decoded_data = unquote(token_data)
            token = json.loads(decoded_data).get('token')
            if not token:
                return None
            if not isinstance(token, str):
                raise AuthenticationFailed(
                    translation.gettext('Invalid token format.'))
            user = FrameworkUser.get(token)
            if not user.is_active:
                raise AuthenticationFailed(
                    translation.gettext('User inactive or deleted.'))
            return (user, token)
        except (json.JSONDecodeError, AttributeError):
            return None
        except FrameworkUser.DoesNotExist:
            raise AuthenticationFailed(translation.gettext('Invalid token.'))
