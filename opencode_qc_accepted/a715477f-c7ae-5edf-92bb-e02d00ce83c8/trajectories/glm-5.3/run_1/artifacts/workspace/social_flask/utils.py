"""Helpers to load the strategy, storage and backend"""

from __future__ import annotations

from functools import wraps

from flask import current_app, g, has_request_context, request as current_request
from social_core.exceptions import MissingBackend
from social_core.utils import get_strategy, module_member, setting_name
from werkzeug.exceptions import NotFound

from .settings import get_setting_default

REDIRECT_FIELD_NAME = "next"

STRATEGY = get_setting_default(setting_name("STRATEGY"), "social_flask.strategy.FlaskStrategy")
STORAGE = get_setting_default(setting_name("STORAGE"), "social_flask.models.FlaskStorage")

Strategy = module_member(STRATEGY)
Storage = module_member(STORAGE)


def load_strategy(request=None):
    """Load the configured strategy.

    When no request is given and a request context is active, the ambient
    Flask request is used; outside a request context the strategy is built
    without one.
    """
    if request is None and has_request_context():
        request = current_request
    return get_strategy(STRATEGY, STORAGE, request)


def load_backend(strategy, name, redirect_uri):
    return strategy.get_backend(name, redirect_uri=redirect_uri)


def psa(redirect_uri=None, load_strategy=load_strategy):
    def decorator(func):
        @wraps(func)
        def wrapper(backend, *args, **kwargs):
            uri = redirect_uri
            if uri and not uri.startswith("/"):
                uri = current_app.url_for(redirect_uri, backend=backend)
            g.social_strategy = load_strategy()
            # backward compatibility in attribute name, only if not already
            # defined
            if "strategy" not in g:
                g.strategy = g.social_strategy

            try:
                g.backend = load_backend(g.social_strategy, backend, redirect_uri=uri)
            except MissingBackend as error:
                msg = f"Backend not found: {error}"
                raise NotFound(msg) from error
            return func(backend, *args, **kwargs)

        return wrapper

    return decorator


__all__ = [
    "REDIRECT_FIELD_NAME",
    "Storage",
    "Strategy",
    "load_backend",
    "load_strategy",
    "psa",
]
