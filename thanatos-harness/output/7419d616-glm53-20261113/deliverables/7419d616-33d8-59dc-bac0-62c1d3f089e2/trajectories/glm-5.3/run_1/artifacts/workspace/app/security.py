"""Password hashing, password reset tokens and URL-safe base64.

The hashing stays byte compatible with the rows already stored:
``pbkdf2_sha256$<iterations>$<salt>$<base64>`` over a SHA-256 digest, with a
22 character ``$``-free salt at 600000 iterations. A hash stored at a lower
iteration count still verifies.
"""

from __future__ import annotations

import base64
import binascii
import hashlib
import hmac
import secrets
from datetime import datetime
from typing import Any

from app import settings

PBKDF2_ITERATIONS = 600000
SALT_LENGTH = 22
ALGORITHM = 'pbkdf2_sha256'
RANDOM_STRING_CHARS = (
    'abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789'
)
KEY_SALT = 'django.contrib.auth.tokens.PasswordResetTokenGenerator'
# The retired stack's timeout, expressed in seconds.
PASSWORD_RESET_TIMEOUT = 3 * 24 * 60 * 60


def get_random_string(length: int,
                      allowed_chars: str = RANDOM_STRING_CHARS) -> str:
    return ''.join(secrets.choice(allowed_chars) for _ in range(length))


def constant_time_compare(first: Any, second: Any) -> bool:
    return hmac.compare_digest(str(first).encode(), str(second).encode())


def salted_hmac(key_salt: str, value: str, secret: str = None, *,
                algorithm: str = 'sha1'):
    if secret is None:
        secret = settings.SECRET_KEY
    hasher = getattr(hashlib, algorithm)
    key = hasher((key_salt + secret).encode()).digest()
    return hmac.new(key, msg=value.encode(), digestmod=hasher)


def urlsafe_base64_encode(value: bytes) -> str:
    """base64url with the ``=`` padding stripped, as the retired stack
    wrote it."""
    return base64.urlsafe_b64encode(value).rstrip(b'\n=').decode('ascii')


def urlsafe_base64_decode(value: str) -> bytes:
    """Decode a base64 string, restoring the ``=`` padding that was
    stripped."""
    raw = value.encode()
    try:
        padded = raw.ljust(len(raw) + len(raw) % 4, b'=')
        return base64.urlsafe_b64decode(padded)
    except (binascii.Error, LookupError) as exc:
        raise ValueError(exc)


def force_str(value) -> str:
    """Read a value as text, decoding bytes the way the retired stack did."""
    if isinstance(value, bytes):
        return value.decode('utf-8')
    return str(value)


def int_to_base36(value: int) -> str:
    """Convert a positive integer to a base 36 string."""
    alphabet = '0123456789abcdefghijklmnopqrstuvwxyz'
    if value < 0:
        raise ValueError('Negative base36 conversion input.')
    result = ''
    while value:
        value, index = divmod(value, 36)
        result = alphabet[index] + result
    return result or '0'


def base36_to_int(value: str) -> int:
    """Convert a base 36 string to an integer."""
    try:
        return int(value, 36)
    except (TypeError, ValueError):
        raise ValueError("'%s' is not a valid base36 number." % value)


class PBKDF2PasswordHasher:
    """Secure password hashing using the PBKDF2 algorithm."""

    algorithm = ALGORITHM
    iterations = PBKDF2_ITERATIONS
    digest = hashlib.sha256

    def salt(self) -> str:
        return get_random_string(SALT_LENGTH)

    def encode(self, password: str, salt: str, iterations: int = None) -> str:
        iterations = iterations or self.iterations
        digest = hashlib.pbkdf2_hmac(
            self.digest().name, password.encode(), salt.encode(), iterations
        )
        encoded = base64.b64encode(digest).decode('ascii').strip()
        return '%s$%d$%s$%s' % (self.algorithm, iterations, salt, encoded)

    def verify(self, password: str, encoded: str) -> bool:
        algorithm, iterations, salt, _ = encoded.split('$', 3)
        if algorithm != self.algorithm:
            return False
        return constant_time_compare(
            self.encode(password, salt, int(iterations)), encoded
        )

    def must_update(self, encoded: str) -> bool:
        _, iterations, _ = encoded.split('$', 2)
        return int(iterations) != self.iterations


hasher = PBKDF2PasswordHasher()


def make_password(password: str, salt: str = None) -> str:
    if password is None:
        return 'unusable_password'
    return hasher.encode(password, salt or hasher.salt())


def check_password(password: str, encoded: str) -> bool:
    if password is None or not encoded or encoded.startswith('unusable'):
        return False
    if not encoded.startswith(ALGORITHM + '$'):
        return False
    try:
        return hasher.verify(password, encoded)
    except (ValueError, TypeError):
        return False


def identify_hasher(encoded: str) -> str:
    return (encoded or '').split('$', 1)[0]


class PasswordResetTokenGenerator:
    """Strategy object used to generate and check tokens for the reset flow."""

    key_salt = KEY_SALT
    algorithm = 'sha256'

    def make_token(self, user) -> str:
        """Return a token that can be used once to reset the given
        user's password."""
        return self._make_token_with_timestamp(
            user, self._num_seconds(self._now())
        )

    def check_token(self, user, token: str) -> bool:
        """Check that a password reset token is correct for a given user."""
        if not (user and token):
            return False
        try:
            ts_b36, _ = token.split('-')
        except ValueError:
            return False
        try:
            timestamp = base36_to_int(ts_b36)
        except ValueError:
            return False

        if not constant_time_compare(
            self._make_token_with_timestamp(user, timestamp), token
        ):
            return False

        elapsed = self._num_seconds(self._now()) - timestamp
        if elapsed > PASSWORD_RESET_TIMEOUT:
            return False

        return True

    def _make_token_with_timestamp(self, user, timestamp: int) -> str:
        # The timestamp is the number of seconds since 2001-01-01, which
        # keeps the base 36 prefix at six characters until about 2069.
        ts_b36 = int_to_base36(timestamp)
        hash_string = salted_hmac(
            self.key_salt,
            self._make_hash_value(user, timestamp),
            algorithm=self.algorithm,
        ).hexdigest()[::2]
        return '%s-%s' % (ts_b36, hash_string)

    def _make_hash_value(self, user, timestamp: int) -> str:
        # Microseconds are truncated so tokens stay consistent even when the
        # database does not support them.
        login_timestamp = (
            ''
            if user.last_login is None
            else user.last_login.replace(microsecond=0, tzinfo=None)
        )
        return '%s%s%s%s%s' % (
            user.pk, user.password, login_timestamp, timestamp, user.email
        )

    def _num_seconds(self, dt: datetime) -> int:
        return int((dt - datetime(2001, 1, 1)).total_seconds())

    def _now(self) -> datetime:
        return datetime.now()


default_token_generator = PasswordResetTokenGenerator()


def authenticate(session, email: str, password: str):
    """The account the credentials name, when it may be signed in.

    The lookup is by the address the request carried, and an account that is
    not active cannot be signed in, exactly as the retired stack's own
    authenticator decided.
    """
    from sqlalchemy import select

    from core.models import User

    user = session.scalar(select(User).where(User.email == email))
    if user is None:
        return None
    if check_password(password, user.password) and user.is_active:
        return user
    return None
