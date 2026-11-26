"""How the caller of a request is identified."""

import json
from typing import Any
from urllib.parse import unquote

from sqlalchemy import select

from app.security import make_password
from app.wire import AuthenticationFailed
from core.models import Token, User


def authenticate(session: Any, email: str,
                 password: str | None) -> User | None:
    """Return the account these credentials belong to, if any."""
    user = session.scalars(select(User).where(User.email == email)).first()
    if user is None:
        # Hash the password anyway, so that an address that is not on file
        # takes as long to answer as one that is.
        make_password(password)
        return None
    if user.check_password(password) and user.is_active:
        return user
    return None


class BaseAuthentication:
    """Reads the credentials of a request."""

    def authenticate(self, request: Any) -> tuple[Any, Any] | None:
        """Return the caller and their credentials, or None for nobody."""
        raise NotImplementedError('.authenticate() must be overridden.')

    def authenticate_header(self, request: Any) -> str | None:
        """The scheme a 401 advertises, or None to answer 403 instead."""
        return None


class TokenAuthentication(BaseAuthentication):
    """Identify the caller by the ``Token`` scheme of ``Authorization``."""

    keyword = 'Token'
    model = Token

    def authenticate(self, request: Any) -> tuple[Any, Any] | None:
        auth = request.headers.get('authorization', '').split()

        if not auth or auth[0].lower() != self.keyword.lower():
            return None

        if len(auth) == 1:
            raise AuthenticationFailed(
                'Geçersiz token başlığı. Kimlik bilgileri eksik.')
        if len(auth) > 2:
            raise AuthenticationFailed(
                "Geçersiz token başlığı. Token'da boşluk olmamalı.")

        return self.authenticate_credentials(request, auth[1])

    def authenticate_credentials(self, request: Any,
                                 key: str) -> tuple[Any, Any]:
        token = request.db.scalars(
            select(self.model).where(self.model.key == key)).first()

        if token is None:
            raise AuthenticationFailed('Geçersiz token.')
        if not token.user.is_active:
            raise AuthenticationFailed('Kullanıcı aktif değil ya da silinmiş.')

        return (token.user, token)

    def authenticate_header(self, request: Any) -> str:
        return self.keyword


class CookieTokenAuthentication(BaseAuthentication):
    """Identify the caller by the token in the ``session`` cookie."""

    def authenticate(self, request: Any) -> tuple[Any, Any] | None:
        token_data = request.COOKIES.get('session')
        if not token_data:
            return None
        try:
            decoded_data = unquote(token_data)
            token = json.loads(decoded_data).get('token')
        except (json.JSONDecodeError, AttributeError):
            return None
        if not token:
            return None
        if not isinstance(token, str):
            raise AuthenticationFailed('Geçersiz token formatı.')
        # The accounts this scheme resolves a token against were kept in the
        # retired stack's own user table, which is not part of this schema,
        # so there is nobody left for the token to belong to.
        raise AuthenticationFailed('Geçersiz token.')
