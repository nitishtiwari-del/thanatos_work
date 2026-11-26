"""Password validators configured by ``settings.AUTH_PASSWORD_VALIDATORS``."""

import re
from difflib import SequenceMatcher
from typing import Any, Iterable


class ValidationError(Exception):
    """A password a validator refuses."""

    def __init__(self, message: str, code: str | None = None,
                 params: dict | None = None):
        self.message = message
        self.code = code
        self.params = params or {}
        super().__init__(message)


def exceeds_maximum_length_ratio(password: str, max_similarity: float,
                                 value: str) -> bool:
    """Say whether ``value`` is far too short to resemble ``password``."""
    pwd_len = len(password)
    length_bound_similarity = max_similarity / 2 * pwd_len
    value_len = len(value)
    return pwd_len >= 10 * value_len and value_len < length_bound_similarity


class UserAttributeSimilarityValidator:
    """Refuse a password that reads like the account it belongs to."""

    DEFAULT_USER_ATTRIBUTES = ('email', 'username')
    message = 'The password is too similar to the {verbose_name}.'
    code = 'password_too_similar'

    def __init__(self, user_attributes: Iterable[str] | None = None,
                 max_similarity: float = 0.7):
        self.user_attributes = tuple(
            user_attributes or self.DEFAULT_USER_ATTRIBUTES)
        self.max_similarity = max_similarity

    def validate(self, password: str, user: Any = None) -> None:
        if not user:
            return
        password = password.lower()
        for attribute_name in self.user_attributes:
            value = getattr(user, attribute_name, None)
            if not value or not isinstance(value, str):
                continue
            value_lower = value.lower()
            value_parts = re.split(r'\W+', value_lower) + [value_lower]
            for value_part in value_parts:
                if exceeds_maximum_length_ratio(
                        password, self.max_similarity, value_part):
                    continue
                if SequenceMatcher(a=password, b=value_part).quick_ratio() \
                        >= self.max_similarity:
                    raise ValidationError(
                        self.message.format(verbose_name=attribute_name),
                        code=self.code,
                        params={'verbose_name': attribute_name},
                    )


class MinimumLengthValidator:
    """Refuse a password shorter than ``min_length`` characters."""

    message = 'This password is too short.'
    code = 'password_too_short'

    def __init__(self, min_length: int = 8):
        self.min_length = min_length

    def validate(self, password: str, user: Any = None) -> None:
        if len(password) < self.min_length:
            raise ValidationError(
                self.message, code=self.code,
                params={'min_length': self.min_length},
            )


#: Passwords common enough that an attacker tries them first.
COMMON_PASSWORDS = frozenset("""
123456 123456789 12345678 12345 1234567 1234567890 qwerty password 111111
123123 abc123 1234 password1 iloveyou 000000 qwerty123 zaq12wsx dragon
sunshine princess letmein 654321 monkey 27653 1qaz2wsx 123321 qwertyuiop
superman asdfghjkl admin welcome login passw0rd football baseball
starwars trustno1 whatever qazwsx michael shadow master jennifer jordan
hunter harley ranger buster thomas robert matthew daniel andrew joshua
charlie soccer hockey killer george sexy andrea
""".split())


class CommonPasswordValidator:
    """Refuse a password that appears on the list of common ones."""

    message = 'This password is too common.'
    code = 'password_too_common'

    def __init__(self, passwords: Iterable[str] | None = None):
        self.passwords = frozenset(
            passwords) if passwords is not None else COMMON_PASSWORDS

    def validate(self, password: str, user: Any = None) -> None:
        if password.lower().strip() in self.passwords:
            raise ValidationError(self.message, code=self.code)


class NumericPasswordValidator:
    """Refuse a password made of digits only."""

    message = 'This password is entirely numeric.'
    code = 'password_entirely_numeric'

    def validate(self, password: str, user: Any = None) -> None:
        if password.isdigit():
            raise ValidationError(self.message, code=self.code)
