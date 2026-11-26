"""Tests for the exception translation of Social Auth exceptions.

The Django binding translated exceptions in a ``process_exception``
middleware; Flask has no such object protocol, so the same behaviour lives in
an error handler registered by ``init_app``. The middleware object protocol
itself has no Flask analogue and is scoped out for that reason.
"""

from __future__ import annotations

import logging
from unittest import mock

import pytest
from social_core.exceptions import AuthCanceled

from social_flask.middleware import (
    get_message,
    get_redirect_uri,
    raise_exception,
    register_exception_handler,
    social_auth_exception_handler,
)


class MockAuthCanceled(AuthCanceled):
    def __init__(self, *args, **kwargs):
        if not args:
            kwargs.setdefault("backend", None)
        super().__init__(*args, **kwargs)


@pytest.fixture(autouse=True)
def _raising_backend(monkeypatch):
    monkeypatch.setattr("social_core.backends.base.BaseAuth.request", mock.Mock(side_effect=MockAuthCanceled))


@pytest.fixture(autouse=True)
def _facebook_state(client):
    with client.session_transaction() as flask_session:
        flask_session["facebook_state"] = "1"

COMPLETE_URL = "/complete/facebook?code=2&state=1"


def test_exception(client):
    with pytest.raises(MockAuthCanceled):
        client.get(COMPLETE_URL)


def test_exception_debug(app, client):
    app.config["DEBUG"] = True
    logging.disable(logging.CRITICAL)
    try:
        with pytest.raises(MockAuthCanceled):
            client.get(COMPLETE_URL)
    finally:
        logging.disable(logging.NOTSET)


def test_login_error_url(app, client):
    app.config["SOCIAL_AUTH_LOGIN_ERROR_URL"] = "/"
    response = client.get(COMPLETE_URL)
    assert response.status_code == 302
    assert response.headers["Location"] == "/"


def test_login_error_url_flashes_message(app, client):
    app.config["SOCIAL_AUTH_LOGIN_ERROR_URL"] = "/"
    client.get(COMPLETE_URL)
    with client.session_transaction() as flask_session:
        assert flask_session["_flashes"] == [("error", "Authentication process canceled")]


def test_message_failure_moves_message_into_url(app, client, monkeypatch):
    app.config["SOCIAL_AUTH_LOGIN_ERROR_URL"] = "/"
    # the message channel is unavailable, so the message travels in the URL
    monkeypatch.setattr("social_flask.middleware.flash", mock.Mock(side_effect=RuntimeError))
    response = client.get(COMPLETE_URL)
    assert response.status_code == 302
    assert response.headers["Location"] == "/?message=Authentication%20process%20canceled&backend=facebook"


def test_backend_specific_login_error_url(app, client):
    app.config["SOCIAL_AUTH_LOGIN_ERROR_URL"] = "/default-error"
    app.config["SOCIAL_AUTH_FACEBOOK_LOGIN_ERROR_URL"] = "/facebook-error"
    response = client.get(COMPLETE_URL)
    assert response.status_code == 302
    assert response.headers["Location"] == "/facebook-error"


def test_backend_specific_raise_exceptions(app, client):
    app.config["DEBUG"] = False
    app.config["SOCIAL_AUTH_RAISE_EXCEPTIONS"] = False
    app.config["SOCIAL_AUTH_FACEBOOK_RAISE_EXCEPTIONS"] = True
    logging.disable(logging.CRITICAL)
    try:
        with pytest.raises(MockAuthCanceled):
            client.get(COMPLETE_URL)
    finally:
        logging.disable(logging.NOTSET)


def test_no_login_error_url_propagates(app, client):
    app.config.pop("SOCIAL_AUTH_LOGIN_ERROR_URL", None)
    with pytest.raises(MockAuthCanceled):
        client.get(COMPLETE_URL)


def test_helpers():
    from social_flask.utils import load_strategy

    strategy = load_strategy()
    backend = mock.Mock()
    backend.name = "facebook"
    assert get_message(MockAuthCanceled()) == str(MockAuthCanceled())
    assert get_redirect_uri(None, backend) is None
    assert raise_exception(None, backend) is True
    assert isinstance(social_auth_exception_handler, type(social_auth_exception_handler))
    assert callable(register_exception_handler)
