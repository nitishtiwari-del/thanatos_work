from unittest import mock

import pytest

from social_flask.models import User, UserSocialAuth
from social_flask.views import (
    SESSION_USER_KEY,
    get_current_user,
    get_session_timeout,
    login_user,
    set_session_expiry,
)

from .conftest import count


@pytest.fixture
def _mock_access_token():
    with mock.patch("social_core.backends.base.BaseAuth.request") as request:
        request.return_value.json.return_value = {"access_token": "123"}
        yield


class TestViews:
    def test_begin_view(self, client):
        response = client.post("/login/facebook")
        assert response.status_code == 302
        assert "facebook.com" in response.headers["Location"]

    def test_begin_view_unknown_backend(self, client):
        assert client.post("/login/blabla").status_code == 404

    def test_begin_view_requires_post(self, client):
        assert client.get("/login/facebook").status_code == 405

    @pytest.mark.usefixtures("_mock_access_token")
    def test_complete(self, client):
        response = client.get("/complete/facebook?code=2&state=1")

        assert response.status_code == 302
        assert response.headers["Location"] == "/accounts/profile/"
        assert count(User) == 1
        with client.session_transaction() as flask_session:
            assert flask_session[SESSION_USER_KEY] == "1"

    @pytest.mark.usefixtures("_mock_access_token")
    def test_complete_with_unusable_session_length(self, app, client):
        """An out of range session length falls back to the platform default"""
        app.config["SOCIAL_AUTH_FACEBOOK_MAX_SESSION_LENGTH"] = 10**20

        response = client.get("/complete/facebook?code=2&state=1")

        assert response.status_code == 302
        assert response.headers["Location"] == "/accounts/profile/"

    def test_complete_unknown_backend(self, client):
        assert client.get("/complete/blabla").status_code == 404

    @pytest.fixture
    def associated_user(self, app):  # noqa: ARG002
        user = User.create_user(username="test", password="pwd")  # noqa: S106
        UserSocialAuth.create_social_auth(user, "some-mock-facebook-uid", "facebook")
        return user

    def test_disconnect(self, client, login, associated_user):
        login(associated_user)

        response = client.post("/disconnect/facebook")

        assert response.status_code == 302
        assert response.headers["Location"] == "http://localhost/accounts/profile/"
        assert count(UserSocialAuth) == 0

    def test_disconnect_individual(self, client, login, associated_user):
        association_id = associated_user.social_auth[0].id
        login(associated_user)

        response = client.post(f"/disconnect/facebook/{association_id}")

        assert response.status_code == 302
        assert response.headers["Location"] == "http://localhost/accounts/profile/"
        assert count(UserSocialAuth) == 0

    def test_disconnect_individual_keeps_other_associations(self, client, login, associated_user):
        other = UserSocialAuth.create_social_auth(associated_user, "other-uid", "facebook")
        login(associated_user)

        response = client.post(f"/disconnect/facebook/{other.id}")

        assert response.status_code == 302
        assert count(UserSocialAuth) == 1

    def test_disconnect_requires_login(self, client):
        assert client.post("/disconnect/facebook").status_code == 401
        assert client.post("/disconnect/facebook/1").status_code == 401

    def test_disconnect_requires_post(self, client, login, associated_user):
        login(associated_user)
        assert client.get("/disconnect/facebook").status_code == 405
        assert client.get("/disconnect/facebook/1").status_code == 405


class TestSessionUser:
    def test_login_user_round_trip(self, app, user):
        with app.test_request_context("/"):
            login_user(user)
            assert get_current_user() == user

    def test_get_current_user_without_session(self, app):  # noqa: ARG002
        with app.test_request_context("/"):
            assert get_current_user() is None

    def test_set_session_expiry(self, app):
        with app.test_request_context("/") as ctx:
            set_session_expiry(None)
            assert ctx.session.permanent is False

            set_session_expiry(60)
            assert ctx.session.permanent is True
            assert app.permanent_session_lifetime.total_seconds() == 60


class TestGetSessionTimeout:
    """
    Ensure that the branching logic of get_session_timeout behaves as expected.
    """

    @pytest.fixture
    def social_user(self):
        social_user = mock.MagicMock()
        social_user.expiration_datetime.return_value = None
        return social_user

    @staticmethod
    def set_user_expiration(social_user, seconds) -> None:
        social_user.expiration_datetime.return_value = mock.MagicMock(
            total_seconds=mock.MagicMock(return_value=seconds),
        )

    def test_expiration_disabled_no_max(self, social_user):
        self.set_user_expiration(social_user, 60)
        assert get_session_timeout(social_user, enable_session_expiration=False) is None

    def test_expiration_disabled_with_max(self, social_user):
        assert get_session_timeout(social_user, enable_session_expiration=False, max_session_length=60) == 60

    def test_expiration_disabled_with_zero_max(self, social_user):
        assert get_session_timeout(social_user, enable_session_expiration=False, max_session_length=0) == 0

    def test_user_has_session_length_no_max(self, social_user):
        self.set_user_expiration(social_user, 60)
        assert get_session_timeout(social_user, enable_session_expiration=True) == 60

    def test_user_has_session_length_larger_max(self, social_user):
        self.set_user_expiration(social_user, 60)
        assert get_session_timeout(social_user, enable_session_expiration=True, max_session_length=90) == 60

    def test_user_has_session_length_smaller_max(self, social_user):
        self.set_user_expiration(social_user, 60)
        assert get_session_timeout(social_user, enable_session_expiration=True, max_session_length=30) == 30

    def test_user_has_no_session_length_with_max(self, social_user):
        assert get_session_timeout(social_user, enable_session_expiration=True, max_session_length=60) == 60

    def test_user_has_no_session_length_no_max(self, social_user):
        assert get_session_timeout(social_user, enable_session_expiration=True) is None
