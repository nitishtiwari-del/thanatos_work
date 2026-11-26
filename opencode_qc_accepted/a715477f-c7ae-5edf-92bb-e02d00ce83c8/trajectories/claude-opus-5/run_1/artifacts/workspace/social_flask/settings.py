"""Settings access for Social Auth.

Settings are read from the Flask application config when an application is
available and from the process environment otherwise, so that the storage and
strategy layers keep working when social-auth-core calls them outside of any
application or request context.
"""

from __future__ import annotations

import os
from typing import Any

from flask import current_app, has_app_context


def get_setting(name: str) -> Any:
    """Return the value for the given setting name or raise KeyError."""
    if has_app_context() and name in current_app.config:
        return current_app.config[name]
    return os.environ[name]


def get_setting_default(name: str, default: Any = None) -> Any:
    """Return the value for the given setting name or the given default."""
    try:
        return get_setting(name)
    except KeyError:
        return default
