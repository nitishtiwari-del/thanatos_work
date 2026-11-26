import pytest
from flask import Flask, g
from social_core.registry import REGISTRY
from sqlalchemy import inspect
from werkzeug.exceptions import NotFound

import social_flask
from social_flask.db import Base, session
from social_flask.models import FlaskStorage
from social_flask.strategy import FlaskStrategy
from social_flask.utils import Storage, Strategy, load_strategy, psa
from social_flask.views import social_auth

EXPECTED_RULES = {
    "social.begin": "/login/<string:backend>",
    "social.complete": "/complete/<string:backend>",
    "social.disconnect": "/disconnect/<string:backend>",
    "social.disconnect_individual": "/disconnect/<string:backend>/<int:association_id>",
}


class TestVersion:
    def test_version_is_a_string(self):
        assert isinstance(social_flask.__version__, str)


class TestInitApp:
    def test_records_the_engine(self, app, engine):
        assert app.extensions["social_flask_engine"] is engine

    def test_binds_the_session(self, app, engine):  # noqa: ARG002
        assert session.get_bind() is engine

    def test_creates_the_tables(self, app, engine):  # noqa: ARG002
        tables = set(inspect(engine).get_table_names())
        assert tables == set(Base.metadata.tables)

    def test_registers_the_blueprint(self, app):
        assert app.blueprints["social"] is social_auth
        rules = {rule.endpoint: str(rule) for rule in app.url_map.iter_rules() if rule.endpoint.startswith("social.")}
        assert rules == EXPECTED_RULES

    def test_registers_the_cli_command(self, app):
        assert "clearsocial" in app.cli.commands

    def test_installs_a_default_strategy(self, app):  # noqa: ARG002
        assert isinstance(REGISTRY.default_strategy, FlaskStrategy)

    def test_url_prefix(self, engine):
        app = Flask(__name__)
        social_flask.init_app(app, engine, url_prefix="/social")
        try:
            rules = {str(rule) for rule in app.url_map.iter_rules() if rule.endpoint.startswith("social.")}
            assert "/social/login/<string:backend>" in rules
        finally:
            session.remove()


class TestConfiguredClasses:
    def test_defaults(self):
        assert Strategy is FlaskStrategy
        assert Storage is FlaskStorage


class TestLoadStrategy:
    def test_without_request(self, app):  # noqa: ARG002
        strategy = load_strategy()
        assert isinstance(strategy, FlaskStrategy)
        assert strategy.request is None
        assert strategy.storage is FlaskStorage

    def test_uses_the_ambient_request(self, app):
        with app.test_request_context("/") as ctx:
            assert load_strategy().request is ctx.request

    def test_given_request_wins(self, app):
        sentinel = object()
        with app.test_request_context("/"):
            assert load_strategy(request=sentinel).request is sentinel


class TestPsa:
    def test_publishes_strategy_and_backend(self, app):
        @psa("social.complete")
        def view(backend):
            return backend, g.social_strategy, g.strategy, g.backend

        with app.test_request_context("/login/facebook", method="POST"):
            name, strategy, mirrored, backend = view(backend="facebook")

        assert name == "facebook"
        assert strategy is mirrored
        assert backend.name == "facebook"
        assert backend.strategy is strategy
        assert backend.redirect_uri == "http://localhost/complete/facebook"

    def test_absolute_redirect_uri_is_kept(self, app):
        @psa("/complete/facebook")
        def view(backend):  # noqa: ARG001
            return g.backend

        with app.test_request_context("/login/facebook", method="POST"):
            assert view(backend="facebook").redirect_uri == "http://localhost/complete/facebook"

    def test_unknown_backend(self, app):
        @psa()
        def view(backend):  # noqa: ARG001
            return g.backend

        with app.test_request_context("/login/blabla", method="POST"), pytest.raises(NotFound):
            view(backend="blabla")
