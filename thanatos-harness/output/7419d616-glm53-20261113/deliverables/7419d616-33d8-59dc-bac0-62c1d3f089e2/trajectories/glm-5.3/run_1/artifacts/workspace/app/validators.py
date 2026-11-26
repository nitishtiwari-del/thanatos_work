"""Password validation: the exception and the four validators.

Nothing in the request path calls them, so a five character password is
accepted by the API.
"""

from __future__ import annotations

import re
from difflib import SequenceMatcher
from typing import Any, Iterable


class ValidationError(Exception):
    """Raised when a value fails validation."""

    def __init__(self, message, code=None, params=None):
        if isinstance(message, ValidationError):
            message = message.messages
        elif isinstance(message, str):
            message = [message]
        elif isinstance(message, Iterable) and not isinstance(message, dict):
            message = list(message)
        else:
            message = [message]
        self.messages = message
        self.code = code
        self.params = params
        super().__init__(message)


def exceeds_maximum_length_ratio(password: str, max_similarity: float,
                                 value: str) -> bool:
    """Test that ``value`` is within a reasonable range of ``password``."""
    password_length = len(password)
    length_bound_similarity = max_similarity / 2 * password_length
    value_length = len(value)
    return (
        password_length >= 10 * value_length
        and value_length < length_bound_similarity
    )


class UserAttributeSimilarityValidator:
    """Validate that the password is sufficiently different from the user's
    attributes.

    Only ``user.email`` and ``user.username`` are read, so any object carrying
    those two attributes is a valid argument.
    """

    USER_ATTRIBUTES = ('email', 'username')
    max_similarity = 0.7

    def validate(self, password: str, user: Any = None) -> None:
        if not user:
            return

        password = password.lower()
        for attribute_name in self.USER_ATTRIBUTES:
            value = getattr(user, attribute_name, None)
            if not value or not isinstance(value, str):
                continue
            value_lower = value.lower()
            value_parts = re.split(r'\W+', value_lower) + [value_lower]
            for value_part in value_parts:
                if exceeds_maximum_length_ratio(
                    password, self.max_similarity, value_part
                ):
                    continue
                if (
                    SequenceMatcher(a=password, b=value_part).quick_ratio()
                    >= self.max_similarity
                ):
                    raise ValidationError(
                        'The password is too similar to the %s.' % (
                            attribute_name,),
                        code='password_too_similar',
                    )

    def get_help_text(self):
        return (
            'Your password can’t be too similar to your other personal '
            'information.'
        )


class MinimumLengthValidator:
    """Validate that the password is of a minimum length."""

    def __init__(self, min_length: int = 8):
        self.min_length = min_length

    def validate(self, password: str, user: Any = None) -> None:
        if len(password) < self.min_length:
            raise ValidationError(
                'This password is too short. It must contain at least '
                '%d characters.' % self.min_length,
                code='password_too_short',
                params={'min_length': self.min_length},
            )

    def get_help_text(self):
        return 'Your password must contain at least %d characters.' % (
            self.min_length,
        )


class CommonPasswordValidator:
    """Validate that the password is not a common password."""

    DEFAULT_PASSWORDS = (
        '1234', '12345', '123456', '1234567', '12345678', '123456789',
        '1234567890', '000000', '111111', '121212', '123123', '654321',
        '666666', '888888', 'abcdef', 'abcdefg', 'aaaaaaaa', 'abc123',
        'admin', 'admin123', 'password', 'password1', 'password12',
        'password123', 'passw0rd', 'p@ssw0rd', 'iloveyou', 'qwerty',
        'qwerty123', 'qwertyuiop', 'letmein', 'welcome', 'welcome1',
        'monkey', 'dragon', 'sunshine', 'princess', 'football', 'baseball',
        'superman', 'batman', 'trustno1', 'iloveu', 'lovely', 'whatever',
        'computer', 'internet', 'master', 'michael', 'shadow', 'jennifer',
        'jordan', 'hunter', 'hunter2', 'ranger', 'buster', 'soccer',
        'harley', 'andrew', 'tigger', 'charlie', 'robert', 'thomas',
        'hockey', 'killer', 'george', 'asshole', 'soccer1', 'summer',
        'ashley', 'bailey', 'passwOrd', 'faith', 'mercedes', 'midnight',
        'college', 'pepper', 'purple', 'ginger', 'loveyou', 'nicole',
        'chicken', 'maggie', 'diamond', 'yellow', 'secret', 'secret123',
        'starwars', 'samsung', 'google', 'amanda', 'amore', 'lovely1',
        'azerty', 'pokemon', 'snoopy', 'zxcvbn', 'asdfgh', '11111111',
        '00000000', 'qwertyui', 'zaq12wsx', '1q2w3e4r', 'qazwsx', 'freedom',
        'ninja', 'mustang', 'access', 'flower', 'hotdog', 'cheese',
        'cookie', 'lovely123', 'letmein1', 'zaq1zaq1', 'work123', 'root',
        'toor', 'guest', 'test', 'test123', 'qwe123', 'abc123456',
    )

    def __init__(self, passwords: Iterable[str] = None):
        self.passwords = set(self.DEFAULT_PASSWORDS)
        if passwords is not None:
            self.passwords = {str(password).lower() for password in passwords}

    def validate(self, password: str, user: Any = None) -> None:
        if password.lower().strip() in self.passwords:
            raise ValidationError(
                'This password is too common.', code='password_too_common'
            )

    def get_help_text(self):
        return 'Your password can’t be a commonly used password.'


class NumericPasswordValidator:
    """Validate that the password is not entirely numeric."""

    def validate(self, password: str, user: Any = None) -> None:
        if password.isdigit():
            raise ValidationError(
                'This password is entirely numeric.',
                code='password_entirely_numeric',
            )

    def get_help_text(self):
        return 'Your password can’t be entirely numeric.'
