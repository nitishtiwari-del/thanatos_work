"""Settings access for the Flask binding of Social Auth.

Settings are read from the Flask application configuration first and from
the process environment second. Neither requires an application context,
so the helpers can be used from storage classmethods and at import time.
"""

from __future__ import annotations

import os

from flask import current_app, has_app_context


def get_setting(name: str):
    """Return the value of ``name`` from the app config or the environment.

    Raise ``KeyError`` when the setting is configured nowhere.
    """
    if has_app_context():
        config = current_app.config
        if name in config:
            return config[name]
    if name in os.environ:
        return os.environ[name]
    raise KeyError(name)


def get_setting_default(name: str, default=None):
    """Return the value of ``name`` or ``default`` when it is missing."""
    try:
        return get_setting(name)
    except KeyError:
        return default


__all__ = ["get_setting", "get_setting_default"]
