import logging
from unittest import mock

import pytest
from flask import Flask
from social_core.exceptions import AuthCanceled

import social_flask
from social_flask.db import session
from social_flask.middleware import (
    get_message,
    get_redirect_uri,
    raise_exception,
    social_auth_exception_handler,
)

COMPLETE_URL = "/complete/facebook?code=2&state=1"


class MockAuthCanceled(AuthCanceled):
    def __init__(self, *args, **kwargs) -> None:
        if not args:
            kwargs.setdefault("backend", None)
        super().__init__(*args, **kwargs)


@pytest.fixture(autouse=True)
def _auth_canceled():
    with mock.patch("social_core.backends.base.BaseAuth.request", side_effect=MockAuthCanceled):
        yield


@pytest.fixture
def app_without_messages(engine):
    """An application with no usable message channel (no secret key)."""
    app = Flask(__name__)
    app.config.update(
        TESTING=True,
        AUTHENTICATION_BACKENDS=["social_core.backends.facebook.FacebookOAuth2"],
        SOCIAL_AUTH_LOGIN_ERROR_URL="/",
        SOCIAL_AUTH_FACEBOOK_KEY="1",
        SOCIAL_AUTH_FACEBOOK_SECRET="2",
    )
    social_flask.init_app(app, engine)
    yield app
    session.remove()


class TestExceptionTranslation:
    def test_exception(self, client):
        with pytest.raises(MockAuthCanceled):
            client.get(COMPLETE_URL)

    def test_exception_debug(self, app, client):
        app.debug = True
        with pytest.raises(MockAuthCanceled):
            client.get(COMPLETE_URL)

    def test_login_error_url(self, app, client):
        app.config["SOCIAL_AUTH_LOGIN_ERROR_URL"] = "/"

        response = client.get(COMPLETE_URL)

        assert response.status_code == 302
        assert response.headers["Location"] == "/"

    def test_login_error_url_flashes_message(self, app, client):
        app.config["SOCIAL_AUTH_LOGIN_ERROR_URL"] = "/"

        client.get(COMPLETE_URL)

        with client.session_transaction() as flask_session:
            assert flask_session["_flashes"] == [
                ("social-auth facebook", "Authentication process canceled"),
            ]

    def test_logs_the_failure(self, app, client, caplog):
        app.config["SOCIAL_AUTH_LOGIN_ERROR_URL"] = "/"

        with caplog.at_level(logging.INFO, logger="social"):
            client.get(COMPLETE_URL)

        assert "Authentication process canceled" in caplog.text

    def test_message_failure(self, app_without_messages, caplog):
        """Without a message channel the message moves into the URL"""
        client = app_without_messages.test_client()

        with caplog.at_level(logging.ERROR, logger="social"):
            response = client.get(COMPLETE_URL)

        assert response.status_code == 302
        assert response.headers["Location"] == "/?message=Session%20value%20state%20missing.&backend=facebook"
        assert "Session value state missing." in caplog.text

    def test_backend_specific_login_error_url(self, app, client):
        app.config.update(
            SOCIAL_AUTH_LOGIN_ERROR_URL="/default-error",
            SOCIAL_AUTH_FACEBOOK_LOGIN_ERROR_URL="/facebook-error",
        )

        response = client.get(COMPLETE_URL)

        assert response.status_code == 302
        assert response.headers["Location"] == "/facebook-error"

    def test_backend_specific_raise_exceptions(self, app, client):
        app.config.update(
            SOCIAL_AUTH_LOGIN_ERROR_URL="/",
            SOCIAL_AUTH_RAISE_EXCEPTIONS=False,
            SOCIAL_AUTH_FACEBOOK_RAISE_EXCEPTIONS=True,
        )

        with pytest.raises(MockAuthCanceled):
            client.get(COMPLETE_URL)

    def test_non_social_exception_is_not_translated(self, app):
        with app.test_request_context("/"), pytest.raises(ValueError, match="boom"):
            social_auth_exception_handler(ValueError("boom"))


class TestExceptionHelpers:
    def test_get_message(self):
        assert get_message(MockAuthCanceled()) == "Authentication process canceled"

    def test_raise_exception_without_strategy(self, app):
        with app.app_context():
            assert raise_exception(None, None) is False

    def test_raise_exception_follows_debug(self, app):
        strategy = mock.Mock()
        strategy.setting.side_effect = lambda name, default=None, backend=None: default  # noqa: ARG005
        app.debug = True
        with app.app_context():
            assert raise_exception(strategy, None) is True

    def test_get_redirect_uri_without_strategy(self):
        assert get_redirect_uri(None, None) is None
