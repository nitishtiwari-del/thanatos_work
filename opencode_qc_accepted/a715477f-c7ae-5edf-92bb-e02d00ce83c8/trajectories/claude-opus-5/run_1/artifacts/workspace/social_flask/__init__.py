"""Python Social Authentication, Flask integration."""

from __future__ import annotations

import importlib.metadata
from typing import TYPE_CHECKING

from social_core.registry import REGISTRY

from .clearsocial import register_cli
from .context_processors import backends, login_redirect
from .db import init_social
from .middleware import register_exception_handler
from .utils import load_strategy
from .views import social_auth

if TYPE_CHECKING:
    from flask import Flask
    from sqlalchemy import Engine

try:
    __version__ = importlib.metadata.version("social-auth-app-flask")
except importlib.metadata.PackageNotFoundError:
    # The package may be used straight from the source tree, without any
    # distribution metadata to read the version from.
    __version__ = "0.0.0"


def init_app(app: Flask, engine: Engine, url_prefix: str = "") -> None:
    """Wire Social Auth into the given application.

    Creates the missing tables on the given engine, registers the
    authentication blueprint, the exception handler, the template context
    processors and the data cleanup command.
    """
    init_social(app, engine)
    app.register_blueprint(social_auth, url_prefix=url_prefix)
    register_exception_handler(app)
    app.context_processor(backends)
    app.context_processor(login_redirect)
    register_cli(app)

    # social_core.backends.utils.load_backends() will import and instantiate
    # the authentication backend ignoring the possibility that it might
    # require more arguments. Here we set a default strategy for that case.
    REGISTRY.default_strategy = load_strategy()
