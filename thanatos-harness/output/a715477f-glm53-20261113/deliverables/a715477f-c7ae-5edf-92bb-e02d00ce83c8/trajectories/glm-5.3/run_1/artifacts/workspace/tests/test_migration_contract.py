"""Tests for the migration contract: packaging, the target stack and the schema.

The schema is created from the SQLAlchemy metadata instead of a shipped
migrations package, and it keeps the table and column shape of the Django
binding so an existing database keeps fitting the ported models.
"""

from __future__ import annotations

import tomllib
from pathlib import Path

import pytest
from social_core.strategy import BaseStrategy, BaseTemplateStrategy
from sqlalchemy import inspect as sa_inspect

from social_flask import __version__
from social_flask.db import Base

ROOT = Path(__file__).parent.parent
PYPROJECT = tomllib.loads((ROOT / "pyproject.toml").read_text())

EXPECTED_SCHEMA = {
    "social_auth_user": ["id", "username", "email", "password", "is_active", "first_name", "last_name"],
    "social_auth_usersocialauth": [
        "id",
        "user_id",
        "provider",
        "uid",
        "extra_data",
        "created",
        "modified",
    ],
    "social_auth_nonce": ["id", "server_url", "timestamp", "salt"],
    "social_auth_association": ["id", "server_url", "handle", "secret", "issued", "lifetime", "assoc_type"],
    "social_auth_code": ["id", "email", "code", "verified", "timestamp"],
    "social_auth_partial": ["id", "token", "next_step", "backend", "data", "timestamp"],
}


def test_no_django_imports():
    """No module of the binding or of the test suite may use the old stack."""
    old_stack = ("import django", "from django", "DJANGO_SETTINGS_MODULE")
    for path in sorted(ROOT.rglob("*.py")):
        if any(part in path.parts for part in (".venv", ".tox")) or path.name == Path(__file__).name:
            # this file states the requirement itself
            continue
        content = path.read_text()
        for marker in old_stack:
            assert marker not in content, path
    assert not (ROOT / "social_django").exists()
    assert not (ROOT / "manage.py").exists()
    assert not (ROOT / "tests" / "settings.py").exists()
    assert not (ROOT / "tests" / "urls.py").exists()


def test_dependencies():
    dependencies = PYPROJECT["project"]["dependencies"]
    assert "Flask>=3.0" in dependencies
    assert "SQLAlchemy>=2.0" in dependencies
    assert "blinker" in dependencies
    assert "social-auth-core>=5.0.0,<6.0.0" in dependencies
    assert not any("Django" in dependency for dependency in dependencies)
    assert not any("asgiref" in dependency for dependency in dependencies)
    assert "Framework :: Flask" in PYPROJECT["project"]["classifiers"]
    assert not any("Django" in classifier for classifier in PYPROJECT["project"]["classifiers"])
    assert PYPROJECT["project"]["name"] == "social-auth-app-flask"


def test_django_stubs_are_not_dev_dependencies():
    dev = PYPROJECT["project"]["optional-dependencies"]["dev"]
    assert not any("django" in dependency.lower() for dependency in dev)
    assert not any("django" in dependency.lower() for dependency in PYPROJECT["dependency-groups"]["dev"])
    assert "mypy_django_plugin" not in (ROOT / "pyproject.toml").read_text()


def test_package_data():
    assert PYPROJECT["tool"]["setuptools"]["packages"] == ["social_flask"]
    package_data = PYPROJECT["tool"]["setuptools"]["package-data"]["social_flask"]
    assert "py.typed" in package_data
    assert any("templates" in entry for entry in package_data)


def test_pytest_configured():
    assert PYPROJECT["tool"]["pytest"]["ini_options"]["testpaths"] == ["tests"]


def test_version_is_a_string():
    assert isinstance(__version__, str)
    assert __version__


@pytest.mark.usefixtures("app")
def test_init_app_records_engine(app, engine):
    assert app.extensions["social_flask_engine"] is engine


@pytest.mark.usefixtures("app")
def test_init_app_creates_tables(app, engine):
    inspector = sa_inspect(engine)
    assert set(inspector.get_table_names()) == set(EXPECTED_SCHEMA)


@pytest.mark.usefixtures("app")
def test_stored_schema_shape(engine):
    inspector = sa_inspect(engine)
    for table, columns in EXPECTED_SCHEMA.items():
        assert [column["name"] for column in inspector.get_columns(table)] == columns


@pytest.mark.usefixtures("app")
def test_column_lengths(engine):
    inspector = sa_inspect(engine)

    def column_type(table, name):
        return next(column["type"] for column in inspector.get_columns(table) if column["name"] == name)

    assert getattr(column_type("social_auth_user", "username"), "length") == 150
    assert getattr(column_type("social_auth_user", "email"), "length") == 254
    assert getattr(column_type("social_auth_user", "password"), "length") == 128
    assert getattr(column_type("social_auth_user", "first_name"), "length") == 150
    assert getattr(column_type("social_auth_user", "last_name"), "length") == 150
    assert getattr(column_type("social_auth_nonce", "server_url"), "length") == 255
    assert getattr(column_type("social_auth_nonce", "salt"), "length") == 65
    assert getattr(column_type("social_auth_association", "server_url"), "length") == 255
    assert getattr(column_type("social_auth_association", "handle"), "length") == 255
    assert getattr(column_type("social_auth_association", "secret"), "length") == 255
    assert getattr(column_type("social_auth_association", "assoc_type"), "length") == 64
    assert getattr(column_type("social_auth_code", "email"), "length") == 254
    assert getattr(column_type("social_auth_code", "code"), "length") == 32
    assert getattr(column_type("social_auth_partial", "token"), "length") == 32
    assert getattr(column_type("social_auth_partial", "backend"), "length") == 32


@pytest.mark.usefixtures("app")
def test_unique_constraints(engine):
    inspector = sa_inspect(engine)
    uniques = {table: {tuple(c["column_names"]) for c in inspector.get_unique_constraints(table)} for table in EXPECTED_SCHEMA}
    assert uniques["social_auth_usersocialauth"] == {("provider", "uid")}
    assert uniques["social_auth_nonce"] == {("server_url", "timestamp", "salt")}
    assert uniques["social_auth_association"] == {("server_url", "handle")}
    assert uniques["social_auth_code"] == {("email", "code")}
    assert uniques["social_auth_partial"] == set()


@pytest.mark.usefixtures("app")
def test_foreign_key_cascades(engine):
    inspector = sa_inspect(engine)
    foreign_keys = inspector.get_foreign_keys("social_auth_usersocialauth")
    assert len(foreign_keys) == 1
    fk = foreign_keys[0]
    assert fk["referred_table"] == "social_auth_user"
    assert fk["constrained_columns"] == ["user_id"]
    assert fk["referred_columns"] == ["id"]
    assert fk["options"].get("ondelete") == "CASCADE"


@pytest.mark.usefixtures("app")
def test_single_metadata():
    tables = {table.metadata for table in Base.metadata.tables.values()}
    assert len(tables) == 1


def test_templates_ship_in_package():
    template = ROOT / "social_flask" / "templates" / "social_flask" / "partial_pipeline_external_resume.html"
    assert template.is_file()
    from social_flask.strategy import RESUME_CONFIRMATION_TEMPLATE

    assert RESUME_CONFIRMATION_TEMPLATE == "social_flask/partial_pipeline_external_resume.html"


def test_clearsocial_cli_registered(app):
    assert any(command.name == "clearsocial" for command in app.cli.commands.values())


def test_version_matches_distribution():
    """The version is the one the distribution declares, if it is installed."""
    from importlib.metadata import PackageNotFoundError, version

    from social_flask import __version__

    try:
        assert __version__ == version("social-auth-app-flask")
    except PackageNotFoundError:
        # Not installed: the placeholder has to stay a plain string.
        assert isinstance(__version__, str)


def test_storage_and_strategy_classes_exist():
    from social_flask.strategy import FlaskStrategy, FlaskTemplateStrategy

    assert issubclass(FlaskStrategy, BaseStrategy)
    assert issubclass(FlaskTemplateStrategy, BaseTemplateStrategy)
    assert FlaskStrategy.DEFAULT_TEMPLATE_STRATEGY is FlaskTemplateStrategy


def test_public_surface():
    """Every name the rest of the code base relies on exists with its shape."""
    import inspect

    from social_flask import clearsocial, context_processors, db, middleware, models, settings, utils, views

    # package root
    assert inspect.signature(clearsocial.clearsocial).parameters["age_days"].default == 14
    assert inspect.signature(context_processors.login_redirect)
    assert callable(middleware.register_exception_handler)

    # settings
    assert "name" in inspect.signature(settings.get_setting).parameters
    assert "default" in inspect.signature(settings.get_setting_default).parameters

    # data layer
    assert issubclass(db.Base, db.DeclarativeBase)
    assert hasattr(db, "session") and hasattr(db, "utcnow") and callable(db.init_social)
    assert issubclass(db.QuerySet, object)
    queryset_api = {"__iter__", "__len__", "__getitem__", "count", "first", "exists", "delete"}
    assert queryset_api <= set(dir(db.QuerySet))
    assert {"save", "delete"} <= set(dir(db.SaveMixin))

    # storage mixins and their classmethod surface
    user_storage_api = {
        "changed",
        "set_extra_data",
        "allowed_to_disconnect",
        "disconnect",
        "username_field",
        "user_exists",
        "get_username",
        "create_user",
        "filter_users",
        "filter_active_users",
        "get_user",
        "get_users_by_email",
        "get_social_auth",
        "get_social_auth_for_user",
        "create_social_auth",
    }
    assert user_storage_api <= set(dir(models.UserSocialAuth))
    assert user_storage_api <= set(dir(models.FlaskUserMixin))
    assert {"use", "get", "delete"} <= set(dir(models.Nonce))
    assert {"store", "get", "remove"} <= set(dir(models.Association))
    assert {"get_code"} <= set(dir(models.Code))
    assert {"load", "destroy"} <= set(dir(models.Partial))
    assert models.FlaskStorage.user is models.UserSocialAuth
    assert models.FlaskStorage.nonce is models.Nonce
    assert models.FlaskStorage.association is models.Association
    assert models.FlaskStorage.code is models.Code
    assert models.FlaskStorage.partial is models.Partial
    assert callable(models.FlaskStorage.is_integrity_error)

    # default user model
    assert models.User.USERNAME_FIELD == "username"
    assert models.User.EMAIL_FIELD == "email"
    assert models.User.__tablename__ == "social_auth_user"
    assert callable(models.User.create_user)
    assert models.AbstractUserSocialAuth.__abstract__ is True

    # strategy and utils
    from social_flask.strategy import FlaskStrategy

    assert "storage" in inspect.signature(FlaskStrategy.__init__).parameters
    assert "request" in inspect.signature(FlaskStrategy.__init__).parameters
    assert utils.REDIRECT_FIELD_NAME == "next"
    assert utils.Strategy is FlaskStrategy
    assert utils.Storage is models.FlaskStorage
    assert callable(utils.load_strategy)
    assert callable(utils.load_backend)
    assert callable(utils.psa)

    # views
    assert views.SESSION_USER_KEY == "_user_id"
    assert views.social_auth.name == "social"
    for name in ("login_user", "get_current_user", "set_session_expiry", "get_session_timeout"):
        assert callable(getattr(views, name))
    assert views.DEFAULT_SESSION_TIMEOUT is None

    # middleware helpers
    for name in ("raise_exception", "get_message", "get_redirect_uri", "social_auth_exception_handler"):
        assert callable(getattr(middleware, name))
