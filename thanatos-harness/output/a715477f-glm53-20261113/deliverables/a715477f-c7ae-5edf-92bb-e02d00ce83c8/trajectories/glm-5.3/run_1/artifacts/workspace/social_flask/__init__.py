"""Flask integration for Python Social Auth."""

from __future__ import annotations

from importlib.metadata import PackageNotFoundError, version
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
    __version__ = version("social-auth-app-flask")
except PackageNotFoundError:
    # The package is not installed, no distribution metadata is available.
    __version__ = "0.0.0"


def init_app(app: Flask, engine: Engine, url_prefix: str = "") -> None:
    """Wire the binding into ``app``.

    Binds the shared session to ``engine``, creates the missing tables,
    registers the authentication blueprint, the exception handler, the
    template context processors and the cleanup CLI command, and installs a
    default strategy so that code paths that instantiate a backend with no
    arguments keep working.
    """
    init_social(app, engine)
    app.register_blueprint(social_auth, url_prefix=url_prefix)
    register_exception_handler(app)
    app.context_processor(backends)
    app.context_processor(login_redirect)
    register_cli(app)
    REGISTRY.default_strategy = load_strategy()


__all__ = ["__version__", "init_app"]
