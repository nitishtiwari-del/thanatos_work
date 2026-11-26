"""Tests for the settings helpers of the Flask binding."""

from __future__ import annotations

import pytest

from social_flask.settings import get_setting, get_setting_default


def test_get_setting_from_app_config(app):
    with app.app_context():
        app.config["SOCIAL_AUTH_TEST_SETTING"] = "value"
        assert get_setting("SOCIAL_AUTH_TEST_SETTING") == "value"


def test_get_setting_missing_raises_key_error(app):
    with app.app_context():
        with pytest.raises(KeyError):
            get_setting("SOCIAL_AUTH_MISSING_SETTING")


def test_get_setting_without_app_context():
    with pytest.raises(KeyError):
        get_setting("SOCIAL_AUTH_MISSING_SETTING")


def test_get_setting_from_environment(monkeypatch):
    monkeypatch.setenv("SOCIAL_AUTH_FROM_ENV", "env-value")
    assert get_setting("SOCIAL_AUTH_FROM_ENV") == "env-value"


def test_get_setting_prefers_app_config_over_environment(app, monkeypatch):
    monkeypatch.setenv("SOCIAL_AUTH_BOTH", "env-value")
    with app.app_context():
        app.config["SOCIAL_AUTH_BOTH"] = "config-value"
        assert get_setting("SOCIAL_AUTH_BOTH") == "config-value"


def test_get_setting_default_returns_default():
    assert get_setting_default("SOCIAL_AUTH_MISSING_SETTING", "fallback") == "fallback"
    assert get_setting_default("SOCIAL_AUTH_MISSING_SETTING") is None


def test_get_setting_default_returns_configured_value(app):
    with app.app_context():
        app.config["SOCIAL_AUTH_PRESENT"] = "value"
        assert get_setting_default("SOCIAL_AUTH_PRESENT", "fallback") == "value"


def test_get_setting_without_app_context_is_callable():
    """The helpers are usable from code that runs outside a request."""
    assert get_setting_default("SOCIAL_AUTH_MISSING_SETTING", {}) == {}
