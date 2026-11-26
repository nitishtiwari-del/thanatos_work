from unittest import mock

from flask import render_template_string

from social_flask.context_processors import backends, login_redirect
from social_flask.models import UserSocialAuth
from social_flask.views import login_user


class TestLoginRedirect:
    def test_login_redirect_unicode_quote(self, app):
        with app.test_request_context("/", query_string={"next": "profile/sjó"}):
            assert login_redirect() == {
                "REDIRECT_FIELD_NAME": "next",
                "REDIRECT_FIELD_VALUE": "profile/sj%C3%B3",
                "REDIRECT_QUERYSTRING": "next=profile/sj%C3%B3",
            }

    def test_login_redirect_post(self, app):
        with app.test_request_context("/", method="POST", data={"next": "profile"}):
            assert login_redirect()["REDIRECT_FIELD_VALUE"] == "profile"

    def test_login_redirect_missing(self, app):
        with app.test_request_context("/"):
            assert login_redirect() == {
                "REDIRECT_FIELD_NAME": "next",
                "REDIRECT_FIELD_VALUE": None,
                "REDIRECT_QUERYSTRING": "",
            }

    def test_login_redirect_malformed_post(self, app):
        with app.test_request_context(
            "/",
            method="POST",
            data="no boundary",
            content_type="multipart/form-data",
        ):
            assert login_redirect() == {
                "REDIRECT_FIELD_NAME": "next",
                "REDIRECT_FIELD_VALUE": None,
                "REDIRECT_QUERYSTRING": "",
            }

    def test_login_redirect_in_template(self, app):
        with app.test_request_context("/", query_string={"next": "/profile"}):
            assert render_template_string("{{ REDIRECT_QUERYSTRING }}") == "next=/profile"


class TestBackends:
    def test_backends_anonymous(self, app):
        with app.test_request_context("/"):
            value = backends()["backends"]

            assert value["backends"] == ["facebook"]
            assert value["not_associated"] == ["facebook"]
            assert value["associated"] == []

    def test_backends_associated(self, app, user):
        UserSocialAuth.create_social_auth(user, "uid", "facebook")
        with app.test_request_context("/"):
            login_user(user)
            value = backends()["backends"]

            assert value["backends"] == ["facebook"]
            assert value["not_associated"] == []
            assert [association.provider for association in value["associated"]] == ["facebook"]

    def test_backends_are_lazy(self, app):
        with (
            app.test_request_context("/"),
            mock.patch("social_flask.context_processors.user_backends_data") as user_backends,
        ):
            context = backends()
            assert not user_backends.called

            context["backends"]["backends"]  # noqa: B018
            assert user_backends.called
