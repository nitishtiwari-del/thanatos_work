"""Passwords, auth token keys, base64url and reset tokens.

The formats here are the ones the rows already stored were written with, so a
password or a reset link minted by the retired stack still verifies.
"""

import base64
import binascii
import hashlib
import hmac
import os
import secrets
from datetime import datetime, timezone
from typing import Any

from app import settings
from app.utils import now


RANDOM_STRING_CHARS = ('abcdefghijklmnopqrstuvwxyz'
                       'ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789')
ALGORITHM = 'pbkdf2_sha256'
ITERATIONS = 600000
SALT_LENGTH = 22
DIGEST = 'sha256'
UNUSABLE_PASSWORD_PREFIX = '!'

TOKEN_KEY_BYTES = 20


def get_random_string(length: int,
                      allowed_chars: str = RANDOM_STRING_CHARS) -> str:
    """Return a cryptographically secure string of ``length`` characters."""
    return ''.join(secrets.choice(allowed_chars) for _ in range(length))


def make_password(password: str | None, salt: str | None = None,
                  iterations: int = ITERATIONS) -> str:
    """Hash a password into ``algorithm$iterations$salt$hash``."""
    if password is None:
        return UNUSABLE_PASSWORD_PREFIX + get_random_string(40)
    if salt is None:
        salt = get_random_string(SALT_LENGTH)
    if '$' in salt:
        raise ValueError('salt must not contain the $ separator')
    digest = hashlib.pbkdf2_hmac(
        DIGEST, password.encode(), salt.encode(), iterations)
    encoded = base64.b64encode(digest).decode('ascii').strip()
    return f'{ALGORITHM}${iterations}${salt}${encoded}'


def check_password(password: str | None, encoded: str | None) -> bool:
    """Say whether ``password`` is the one ``encoded`` was made of."""
    if not password or not encoded:
        return False
    try:
        algorithm, iterations, salt, _ = encoded.split('$', 3)
    except ValueError:
        return False
    if algorithm != ALGORITHM:
        return False
    candidate = make_password(password, salt, int(iterations))
    return constant_time_compare(candidate, encoded)


def constant_time_compare(left: str, right: str) -> bool:
    """Compare two strings without leaking where they differ."""
    return hmac.compare_digest(left.encode(), right.encode())


def generate_token_key() -> str:
    """Mint the key of an auth token: 40 lower-case hexadecimal digits."""
    return binascii.hexlify(os.urandom(TOKEN_KEY_BYTES)).decode()


def urlsafe_base64_encode(value: bytes | str) -> str:
    """Encode bytes as base64url without the ``=`` padding."""
    if isinstance(value, str):
        value = value.encode()
    return base64.urlsafe_b64encode(value).rstrip(b'\n=').decode('ascii')


def urlsafe_base64_decode(value: bytes | str) -> bytes:
    """Decode a base64url string whose ``=`` padding was stripped."""
    if isinstance(value, str):
        value = value.encode()
    return base64.urlsafe_b64decode(
        value.ljust(len(value) + len(value) % 4, b'='))


def int_to_base36(value: int) -> str:
    """Write a non-negative integer in base 36."""
    digits = '0123456789abcdefghijklmnopqrstuvwxyz'
    if value < 0:
        raise ValueError('Negative base36 conversion input.')
    if value < 36:
        return digits[value]
    written = ''
    while value != 0:
        value, index = divmod(value, 36)
        written = digits[index] + written
    return written


def base36_to_int(value: str) -> int:
    """Read an integer written in base 36."""
    if len(value) > 13:
        raise ValueError('Base36 input too large')
    return int(value, 36)


def salted_hmac(key_salt: str, value: str, secret: str | None = None) -> Any:
    """Return an HMAC keyed on a salt and the secret key."""
    if secret is None:
        secret = settings.SECRET_KEY
    key = hashlib.sha256((key_salt + secret).encode()).digest()
    return hmac.new(key, msg=str(value).encode(), digestmod=hashlib.sha256)


class PasswordResetTokenGenerator:
    """Mints and checks the token a password reset link carries."""

    key_salt = 'app.security.PasswordResetTokenGenerator'
    secret = settings.SECRET_KEY
    timeout = settings.PASSWORD_RESET_TIMEOUT

    def make_token(self, user: Any) -> str:
        """Return a token for ``user``, good until it times out."""
        return self._make_token_with_timestamp(user, self._num_seconds(now()))

    def check_token(self, user: Any, token: str | None) -> bool:
        """Say whether ``token`` was minted for ``user`` and is still valid."""
        if not (user and token):
            return False
        try:
            timestamp_b36, _ = token.split('-')
            timestamp = base36_to_int(timestamp_b36)
        except ValueError:
            return False
        minted = self._make_token_with_timestamp(user, timestamp)
        if not constant_time_compare(minted, token):
            return False
        return (self._num_seconds(now()) - timestamp) <= self.timeout

    def _make_token_with_timestamp(self, user: Any, timestamp: int) -> str:
        hashed = salted_hmac(
            self.key_salt,
            self._make_hash_value(user, timestamp),
            secret=self.secret,
        ).hexdigest()[::2]
        return f'{int_to_base36(timestamp)}-{hashed}'

    def _make_hash_value(self, user: Any, timestamp: int) -> str:
        """Mix the identity, the password and the last login into the token.

        A reset link therefore stops working as soon as the password changes.
        """
        last_login = user.last_login
        login_timestamp = '' if last_login is None else last_login.replace(
            microsecond=0, tzinfo=None)
        return f'{user.pk}{user.password}{login_timestamp}{timestamp}'

    def _num_seconds(self, moment: datetime) -> int:
        epoch = datetime(2001, 1, 1, tzinfo=timezone.utc)
        return int((moment - epoch).total_seconds())


default_token_generator = PasswordResetTokenGenerator()
