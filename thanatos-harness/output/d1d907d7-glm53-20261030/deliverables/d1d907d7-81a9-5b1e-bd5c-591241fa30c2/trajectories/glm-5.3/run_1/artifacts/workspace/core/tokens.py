"""The tokens of the password reset flow."""
import base64
import hashlib
import hmac
from datetime import datetime, timezone

from core.hashers import constant_time_compare

#: A password reset link is valid for three days.
PASSWORD_RESET_TIMEOUT = 60 * 60 * 24 * 3

BASE36_ALPHABET = '0123456789abcdefghijklmnopqrstuvwxyz'

EPOCH = datetime(2001, 1, 1, tzinfo=timezone.utc)


def force_bytes(value):
    """Return ``value`` as bytes."""
    if isinstance(value, bytes):
        return value
    if isinstance(value, bytearray):
        return bytes(value)
    return str(value).encode('utf-8')


def force_str(value):
    """Return ``value`` as text."""
    if isinstance(value, str):
        return value
    if isinstance(value, bytes):
        return value.decode('utf-8')
    return str(value)


def int_to_base36(value):
    """Return the base 36 spelling of an integer."""
    value = int(value)
    if value < 0:
        raise ValueError('Negative base36 conversion value is not allowed.')

    result = []
    while value:
        value, remainder = divmod(value, 36)
        result.append(BASE36_ALPHABET[remainder])

    return ''.join(reversed(result)) or '0'


def base36_to_int(value):
    """Return the integer a base 36 string spells."""
    value = str(value)
    # Sign is handled explicitly since int(s, 36) accepts it.
    negative = value.startswith('-')
    value = value.lstrip('-')

    if len(value) > 13:
        raise ValueError('Base36 value too large to be converted.')

    result = 0
    for character in value:
        result = result * 36 + BASE36_ALPHABET.index(character.lower())

    return -result if negative else result


def urlsafe_base64_encode(data):
    """Return ``data`` base 64 encoded, without its padding."""
    encoded = base64.urlsafe_b64encode(force_bytes(data)).decode('ascii')
    return encoded.rstrip('=')


def urlsafe_base64_decode(data):
    """Return the bytes a url safe base 64 string encodes."""
    data = force_str(data)
    padding = '=' * (-len(data) % 4)
    try:
        return base64.urlsafe_b64decode(data + padding)
    except (TypeError, ValueError, base64.binascii.Error) as exc:
        raise ValueError('The given value is not base 64 encoded.') from exc


def salted_hmac(key_salt, value, secret=None, algorithm='sha1'):
    """Return the HMAC of ``value`` salted with ``key_salt``."""
    from flask import current_app

    if secret is None:
        try:
            secret = current_app.config['SECRET_KEY']
        except RuntimeError:
            secret = 's#kkb7z3ste9!7fo#__7jq*ey5+ro_$ho83b=4@ziw&!9=_h86'

    hasher = getattr(hashlib, algorithm)
    key = hasher(force_bytes(key_salt) + force_bytes(secret)).digest()
    return hmac.new(key, msg=force_bytes(value), digestmod=hasher)


def _num_seconds(now):
    """Return the number of seconds between the epoch and ``now``."""
    return int((now - EPOCH).total_seconds())


def _now():
    """Return the current moment."""
    return datetime.now(timezone.utc)


class PasswordResetTokenGenerator:
    """The tokens of the links a password reset email carries."""

    key_salt = 'django.contrib.auth.PasswordResetTokenGenerator'
    secret = None

    def make_token(self, user):
        """Return the token a password reset link for ``user`` carries."""
        return self._make_token_with_timestamp(user, _num_seconds(_now()))

    def check_token(self, user, token):
        """Return whether ``token`` resets the password of ``user``."""
        if not (user and token):
            return False

        try:
            ts_b36, _ = force_str(token).split('-')
        except ValueError:
            return False

        try:
            timestamp = base36_to_int(ts_b36)
        except ValueError:
            return False

        if not constant_time_compare(
                force_str(self._make_token_with_timestamp(user, timestamp)),
                force_str(token)):
            return False

        if _num_seconds(_now()) - timestamp > PASSWORD_RESET_TIMEOUT:
            return False

        return True

    def _make_token_with_timestamp(self, user, timestamp, secret=None):
        """Return the token of ``user`` for ``timestamp``."""
        ts_b36 = int_to_base36(timestamp)
        hash_string = salted_hmac(
            self.key_salt,
            self._make_hash_value(user, timestamp),
            secret=self._get_secret(secret),
        ).hexdigest()[::2]
        return '{}-{}'.format(ts_b36, hash_string)

    def _get_secret(self, secret=None):
        """Return the secret the tokens of a user are hashed with."""
        if secret is not None:
            return secret
        if self.secret is not None:
            return self.secret
        from flask import current_app
        try:
            return current_app.config['SECRET_KEY']
        except RuntimeError:
            return 's#kkb7z3ste9!7fo#__7jq*ey5+ro_$ho83b=4@ziw&!9=_h86'

    def _make_hash_value(self, user, timestamp):
        """Return the value the token of a user hashes."""
        login_timestamp = ''
        if user.last_login is not None:
            login_timestamp = user.last_login.replace(microsecond=0, tzinfo=None)
        return '{}{}{}{}'.format(
            user.pk, user.password, login_timestamp, timestamp)


default_token_generator = PasswordResetTokenGenerator()
