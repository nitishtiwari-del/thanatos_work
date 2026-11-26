"""SQLAlchemy foundation for the Flask binding of Social Auth.

Everything in this module is plain SQLAlchemy: :data:`session` is a
``scoped_session`` that does not require a Flask application or request
context, so ``social_core.storage`` classmethods keep working when they
are called from outside a request.
"""

from __future__ import annotations

from datetime import datetime, timezone
from typing import TYPE_CHECKING, Any

from sqlalchemy import func, inspect as sa_inspect, select
from sqlalchemy.orm import DeclarativeBase, scoped_session, sessionmaker

if TYPE_CHECKING:
    from sqlalchemy import Engine
    from sqlalchemy.orm import Session
    from sqlalchemy.sql import Select

    from flask import Flask


class Base(DeclarativeBase):
    """The single declarative base every model of the binding is mapped on."""


session: scoped_session[Session] = scoped_session(sessionmaker(expire_on_commit=False))


def utcnow() -> datetime:
    """Current UTC time as a naive datetime.

    Timestamps are stored without a timezone so that they compare
    consistently in and out of the database, also on SQLite.
    """
    return datetime.now(timezone.utc).replace(tzinfo=None)


class QuerySet:
    """Lazy wrapper over a SQLAlchemy ``Select``.

    It mimics the slice of the Django ``QuerySet`` API that
    ``social_core`` relies on: iteration, ``len()``, indexing, ``count()``,
    ``first()``, ``exists()`` and ``delete()``.
    """

    def __init__(self, statement: Select) -> None:
        self.statement = statement

    def __iter__(self):
        return iter(session.scalars(self.statement))

    def __len__(self) -> int:
        return self.count()

    def __getitem__(self, key):
        return list(self)[key]

    def count(self) -> int:
        return session.scalar(select(func.count()).select_from(self.statement.subquery()))

    def first(self):
        return session.scalars(self.statement).first()

    def exists(self) -> bool:
        return session.scalars(self.statement.limit(1)).first() is not None

    def delete(self) -> None:
        for instance in self:
            session.delete(instance)
        session.commit()


class SaveMixin:
    """Active-record helpers called on model instances."""

    def save(self):
        session.add(self)
        session.commit()
        return self

    def delete(self) -> None:
        session.delete(self)
        session.commit()


def primary_key_column(model: type) -> Any:
    """Return the single primary key column of a mapped model."""
    primary_keys = list(sa_inspect(model).primary_key)
    if len(primary_keys) != 1:
        msg = "A single column primary key is required"
        raise TypeError(msg)
    return primary_keys[0]


def primary_key_field(model: type) -> str:
    """Return the attribute name of the single primary key of ``model``."""
    mapper = sa_inspect(model)
    return mapper.get_property_by_column(primary_key_column(model)).key


def primary_key_value(instance: Any) -> Any:
    """Return the primary key value of a mapped instance."""
    mapper = sa_inspect(instance).mapper
    return mapper.primary_key_from_instance(instance)[0]


def init_social(app: Flask, engine: Engine) -> None:
    """Bind :data:`session` to ``engine`` and create the missing tables.

    The scoped session is discarded before rebinding, so that a session
    created for a previous engine is never reused against the new one.
    """
    session.remove()
    session.configure(bind=engine)
    Base.metadata.create_all(engine)
    app.extensions["social_flask_engine"] = engine


__all__ = [
    "Base",
    "QuerySet",
    "SaveMixin",
    "init_social",
    "primary_key_column",
    "primary_key_field",
    "primary_key_value",
    "session",
    "utcnow",
]
