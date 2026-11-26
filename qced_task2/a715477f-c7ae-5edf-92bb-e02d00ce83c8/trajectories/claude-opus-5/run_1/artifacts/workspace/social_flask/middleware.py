"""Social Auth exception translation.

Handles Social Auth exceptions by providing the user with a message, logging
an error, and redirecting to some next location.

By default, the exception message itself is sent to the user and they are
redirected to the location specified in the SOCIAL_AUTH_LOGIN_ERROR_URL
setting.
"""

from __future__ import annotations

from typing import TYPE_CHECKING
from urllib.parse import quote

from flask import current_app, flash, g, redirect
from social_core.exceptions import SocialAuthBaseException
from social_core.utils import social_logger

if TYPE_CHECKING:
    from flask import Flask


def raise_exception(strategy, backend) -> bool:
    if strategy is None:
        return False
    return bool(strategy.setting("RAISE_EXCEPTIONS", current_app.debug, backend=backend))


def get_message(exception) -> str:
    return str(exception)


def get_redirect_uri(strategy, backend) -> str | None:
    if strategy is None:
        return None
    return strategy.setting("LOGIN_ERROR_URL", backend=backend)


def social_auth_exception_handler(exception):
    """Translate a Social Auth exception into a message and a redirect."""
    strategy = getattr(g, "social_strategy", None)
    backend = getattr(g, "backend", None)

    if strategy is None or raise_exception(strategy, backend) or not isinstance(exception, SocialAuthBaseException):
        raise exception

    backend_name = getattr(backend, "name", "unknown-backend")
    message = get_message(exception)
    url = get_redirect_uri(strategy, backend)

    social_logger.info(message)
    try:
        flash(message, f"social-auth {backend_name}")
    except RuntimeError:
        # There is no usable message channel, keep the message in the URL
        # instead of losing it.
        social_logger.error(message)  # noqa: TRY400
        if url:
            url += (("?" in url and "&") or "?") + f"message={quote(message)}&backend={backend_name}"

    if url:
        return redirect(url)
    raise exception


def register_exception_handler(app: Flask) -> None:
    """Register the Social Auth exception handler on the given application."""
    app.register_error_handler(SocialAuthBaseException, social_auth_exception_handler)
