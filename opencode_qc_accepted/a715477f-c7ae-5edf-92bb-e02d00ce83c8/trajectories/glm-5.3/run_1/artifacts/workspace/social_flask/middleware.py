"""Translation of Social Auth exceptions into responses.

The exception handler registered by :func:`register_exception_handler`
replaces the ``process_exception`` middleware of the Django binding: a
:class:`~social_core.exceptions.SocialAuthBaseException` raised while a
request is served becomes a flashed message plus a redirect to the
configured login-error URL.
"""

from __future__ import annotations

from typing import TYPE_CHECKING
from urllib.parse import quote

from flask import current_app, flash, g, has_app_context, redirect

from social_core.exceptions import SocialAuthBaseException
from social_core.utils import social_logger

if TYPE_CHECKING:
    from flask import Flask
    from social_core.backends.base import BaseAuth
    from social_core.strategy import BaseStrategy


def raise_exception(strategy: BaseStrategy, backend: BaseAuth | None) -> bool:
    """Return whether the exception has to propagate to the caller."""
    if strategy is None:
        return True
    default = current_app.debug if has_app_context() else False
    return strategy.setting("RAISE_EXCEPTIONS", default, backend=backend)


def get_message(exception: SocialAuthBaseException) -> str:
    """Return the message shown to the user for ``exception``."""
    return str(exception)


def get_redirect_uri(strategy: BaseStrategy, backend: BaseAuth | None) -> str | None:
    """Return the URL the user is redirected to after a failure."""
    if strategy is None:
        return None
    return strategy.setting("LOGIN_ERROR_URL", backend=backend)


def social_auth_exception_handler(exception: SocialAuthBaseException):
    """Turn a Social Auth exception into a message and a redirect.

    The exception is re-raised when it is not a Social Auth exception, when
    there is no strategy to translate it, when raising is enabled, or when
    no login-error URL is configured.
    """
    if not isinstance(exception, SocialAuthBaseException):
        raise exception

    strategy = getattr(g, "social_strategy", None)
    backend = getattr(g, "backend", None)
    if strategy is None or raise_exception(strategy, backend):
        raise exception

    backend_name = getattr(backend, "name", "unknown-backend")
    message = get_message(exception)
    url = get_redirect_uri(strategy, backend)

    social_logger.info(message)
    try:
        flash(message, category="error")
    except RuntimeError:
        # The session is not available (no secret key configured), so keep
        # the message and the backend in the redirect URL instead.
        if url:
            url += (("?" in url and "&") or "?") + f"message={quote(message)}&backend={backend_name}"

    if url:
        return redirect(url)
    raise exception


def register_exception_handler(app: Flask) -> None:
    """Register the Social Auth exception handler on ``app``."""
    app.register_error_handler(SocialAuthBaseException, social_auth_exception_handler)


__all__ = [
    "get_message",
    "get_redirect_uri",
    "raise_exception",
    "register_exception_handler",
    "social_auth_exception_handler",
]
