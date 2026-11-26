"""Tests for the template context processors."""

from __future__ import annotations

from unittest import mock

from social_flask.context_processors import backends, login_redirect
from social_flask.models import User, UserSocialAuth
from social_flask.views import login_user


def test_login_redirect_unicode_quote(app):
    with app.test_request_context("/", query_string={"next": "profile/sjó"}):
        result = login_redirect()
        assert result == {
            "REDIRECT_FIELD_NAME": "next",
            "REDIRECT_FIELD_VALUE": "profile/sj%C3%B3",
            "REDIRECT_QUERYSTRING": "next=profile/sj%C3%B3",
        }


def test_login_redirect_missing_value(app):
    with app.test_request_context("/"):
        result = login_redirect()
        assert result == {
            "REDIRECT_FIELD_NAME": "next",
            "REDIRECT_FIELD_VALUE": None,
            "REDIRECT_QUERYSTRING": "",
        }


def test_login_redirect_malformed_post(app):
    with app.test_request_context("/", method="POST"):
        from flask import request

        request.get_data(parse_form_data=False)
        result = login_redirect()
        assert result == {
            "REDIRECT_FIELD_NAME": "next",
            "REDIRECT_FIELD_VALUE": None,
            "REDIRECT_QUERYSTRING": "",
        }


def test_login_redirect_reads_post_form(app):
    with app.test_request_context("/", method="POST", data={"next": "profile"}):
        result = login_redirect()
        assert result == {
            "REDIRECT_FIELD_NAME": "next",
            "REDIRECT_FIELD_VALUE": "profile",
            "REDIRECT_QUERYSTRING": "next=profile",
        }


def test_backends_is_lazy(app):
    with app.test_request_context("/"):
        with mock.patch(
            "social_flask.context_processors.user_backends_data",
            return_value={"associated": [], "not_associated": ["facebook"], "backends": ["facebook"]},
        ) as user_backends_data:
            context = backends()
            assert not user_backends_data.called
            assert context["backends"]["associated"] == []
            assert user_backends_data.called


def test_backends_data(app):
    user = User.create_user("tester")
    UserSocialAuth.create_social_auth(user=user, provider="facebook", uid="uid-1")
    with app.test_request_context("/"):
        login_user(user)
        context = backends()
        data = context["backends"]
        assert [social.provider for social in data["associated"]] == ["facebook"]
        assert data["not_associated"] == []
        assert data["backends"] == ["facebook"]


def test_backends_without_user(app):
    with app.test_request_context("/"):
        context = backends()
        data = context["backends"]
        assert list(data["associated"]) == []
        assert data["not_associated"] == ["facebook"]
        assert data["backends"] == ["facebook"]
