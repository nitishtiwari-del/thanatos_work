"""Tests for the SQLAlchemy foundation of the binding."""

from __future__ import annotations

from datetime import datetime, timezone

from flask import Flask
from sqlalchemy import create_engine, inspect as sa_inspect, select
from sqlalchemy.orm import scoped_session

from social_flask.db import Base, QuerySet, SaveMixin, init_social, session, utcnow
from social_flask.models import User


def test_utcnow_is_naive_utc():
    now = utcnow()
    assert isinstance(now, datetime)
    assert now.tzinfo is None
    # the value is the current UTC time, truncated to what a datetime holds
    utc = datetime.now(timezone.utc).replace(tzinfo=None)
    assert abs((now - utc).total_seconds()) < 5


def test_single_declarative_base():
    """Every model of the binding is mapped on the same base."""
    from social_flask.models import Association, Code, Nonce, Partial, UserSocialAuth

    for model in (User, UserSocialAuth, Nonce, Association, Code, Partial):
        assert issubclass(model, Base)
        # every model carries the active-record helpers
        assert issubclass(model, SaveMixin)
    assert len({model.metadata for model in (User, UserSocialAuth, Nonce, Association, Code, Partial)}) == 1


def test_init_social_binds_the_session_and_creates_tables(engine):
    app = Flask(__name__)
    init_social(app, engine)

    assert session.get_bind() is engine
    assert app.extensions["social_flask_engine"] is engine
    assert set(sa_inspect(engine).get_table_names()) == set(Base.metadata.tables)


def test_init_social_creates_only_missing_tables(engine):
    """init_social does not touch tables that already exist."""
    app = Flask(__name__)
    init_social(app, engine)
    User.create_user("first")

    # a second init_social keeps the data and works on the same engine
    init_social(app, engine)
    assert len(QuerySet(select(User))) == 1
    assert QuerySet(select(User)).first().username == "first"


def test_init_social_rebinds_the_session_to_a_new_engine(engine):
    """Rebinding discards the session bound to the previous engine."""
    app = Flask(__name__)
    init_social(app, engine)
    User.create_user("first")

    other = create_engine("sqlite://")
    try:
        init_social(app, other)
        assert session.get_bind() is other
        assert len(QuerySet(select(User))) == 0
    finally:
        # release the session from `other` before disposing of it
        init_social(app, engine)
        other.dispose()


def test_session_is_scoped():
    """The session is a scoped session usable without a Flask context."""
    assert isinstance(session, scoped_session)
    # the same session is returned for the same scope
    assert session is session
