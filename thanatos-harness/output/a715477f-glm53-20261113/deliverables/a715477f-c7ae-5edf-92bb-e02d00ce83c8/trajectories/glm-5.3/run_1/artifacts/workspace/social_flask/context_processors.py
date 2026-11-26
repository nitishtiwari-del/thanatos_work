"""Template context processors for Social Auth"""

from __future__ import annotations

from typing import Any
from urllib.parse import quote

from flask import request
from social_core.backends.utils import user_backends_data
from werkzeug.exceptions import BadRequest

from .settings import get_setting_default
from .utils import REDIRECT_FIELD_NAME, Storage
from .views import get_current_user


class LazyDict(dict):
    """Dict that populates itself from a factory on first access."""

    def __init__(self, factory) -> None:
        super().__init__()
        self._factory = factory
        self._loaded = False

    def _load(self) -> None:
        if not self._loaded:
            self._loaded = True
            self.update(self._factory())

    def __getitem__(self, name):
        self._load()
        return super().__getitem__(name)

    def __setitem__(self, name, value) -> None:
        self._load()
        super().__setitem__(name, value)

    def __delitem__(self, name) -> None:
        self._load()
        super().__delitem__(name)

    def __iter__(self):
        self._load()
        return super().__iter__()

    def __len__(self) -> int:
        self._load()
        return super().__len__()

    def __contains__(self, name) -> bool:
        self._load()
        return super().__contains__(name)

    def __eq__(self, other: object) -> bool:
        self._load()
        return super().__eq__(other)

    def __repr__(self) -> str:
        self._load()
        return super().__repr__()

    def get(self, name, default=None):
        self._load()
        return super().get(name, default)

    def setdefault(self, name, default=None):
        self._load()
        return super().setdefault(name, default)

    def pop(self, name, *args):
        self._load()
        return super().pop(name, *args)

    def update(self, *args, **kwargs) -> None:  # type: ignore[override]
        self._load()
        super().update(*args, **kwargs)

    def keys(self):
        self._load()
        return super().keys()

    def values(self):
        self._load()
        return super().values()

    def items(self):
        self._load()
        return super().items()

    def clear(self) -> None:
        self._load()
        super().clear()


def backends() -> dict[str, Any]:
    """
    Load Social Auth current user data to context under the key 'backends'.
    Will return the output of social_core.backends.utils.user_backends_data,
    evaluated only when a template reads it.
    """
    return {
        "backends": LazyDict(
            lambda: user_backends_data(
                get_current_user(),
                get_setting_default("AUTHENTICATION_BACKENDS", []),
                Storage,
            )
        )
    }


def login_redirect() -> dict[str, Any]:
    """Load current redirect to context."""
    try:
        value = (request.method == "POST" and request.form.get(REDIRECT_FIELD_NAME)) or request.args.get(
            REDIRECT_FIELD_NAME
        )
    except BadRequest:
        # request POST may be malformed
        value = None
    if value:
        value = quote(value)
        querystring = REDIRECT_FIELD_NAME + "=" + value
    else:
        querystring = ""

    return {
        "REDIRECT_FIELD_NAME": REDIRECT_FIELD_NAME,
        "REDIRECT_FIELD_VALUE": value,
        "REDIRECT_QUERYSTRING": querystring,
    }


__all__ = ["LazyDict", "backends", "login_redirect"]
