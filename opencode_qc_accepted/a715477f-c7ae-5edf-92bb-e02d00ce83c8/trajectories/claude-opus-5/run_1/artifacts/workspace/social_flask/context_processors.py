"""Template context processors"""

from __future__ import annotations

from typing import TYPE_CHECKING, Any
from urllib.parse import quote

from flask import request
from social_core.backends.utils import user_backends_data

from .settings import get_setting_default
from .utils import REDIRECT_FIELD_NAME, Storage
from .views import get_current_user

if TYPE_CHECKING:
    from collections.abc import Callable, Iterator


class LazyDict:
    """Lazy dict initialization."""

    def __init__(self, func: Callable[[], dict]) -> None:
        self._func = func
        self._wrapped: dict | None = None

    def _setup(self) -> dict:
        if self._wrapped is None:
            self._wrapped = self._func()
        return self._wrapped

    def __getitem__(self, name):
        return self._setup()[name]

    def __setitem__(self, name, value) -> None:
        self._setup()[name] = value

    def __contains__(self, name) -> bool:
        return name in self._setup()

    def __iter__(self) -> Iterator:
        return iter(self._setup())

    def __len__(self) -> int:
        return len(self._setup())

    def __eq__(self, other) -> bool:
        return self._setup() == other

    def __hash__(self) -> int:
        return id(self)

    def __repr__(self) -> str:
        return repr(self._setup())


def backends() -> dict[str, Any]:
    """
    Load Social Auth current user data to context under the key 'backends'.
    Will return the output of social_core.backends.utils.user_backends_data.
    """
    authentication_backends = get_setting_default("AUTHENTICATION_BACKENDS", [])
    return {
        "backends": LazyDict(lambda: user_backends_data(get_current_user(), authentication_backends, Storage)),
    }


def login_redirect() -> dict[str, Any]:
    """Load current redirect to context."""
    value = (request.method == "POST" and request.form.get(REDIRECT_FIELD_NAME)) or request.args.get(
        REDIRECT_FIELD_NAME
    )
    if value:
        value = quote(value)
        querystring = REDIRECT_FIELD_NAME + "=" + value
    else:
        value = None
        querystring = ""

    return {
        "REDIRECT_FIELD_NAME": REDIRECT_FIELD_NAME,
        "REDIRECT_FIELD_VALUE": value,
        "REDIRECT_QUERYSTRING": querystring,
    }
