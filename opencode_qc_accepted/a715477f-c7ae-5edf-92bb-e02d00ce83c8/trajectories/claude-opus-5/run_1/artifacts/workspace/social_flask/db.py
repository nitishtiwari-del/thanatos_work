"""SQLAlchemy foundation for Social Auth.

The data layer is plain SQLAlchemy on purpose: social-auth-core calls the
storage classmethods outside of any application or request context, so the
session must not depend on one.
"""

from __future__ import annotations

from datetime import datetime, timezone
from typing import TYPE_CHECKING, Any

from sqlalchemy import event, func, inspect, select
from sqlalchemy.orm import DeclarativeBase, scoped_session, sessionmaker

if TYPE_CHECKING:
    from collections.abc import Iterator

    from flask import Flask
    from sqlalchemy import Engine, Select


#: Key under which the bound engine is recorded on ``app.extensions``.
ENGINE_EXTENSION_KEY = "social_flask_engine"


class Base(DeclarativeBase):
    """Declarative base shared by every Social Auth model."""


# Instances stay usable after a commit, mirroring the active record style
# social-auth-core expects from the storage layer.
session = scoped_session(sessionmaker(expire_on_commit=False))


def utcnow() -> datetime:
    """Return the current UTC time as a naive datetime.

    Timestamps are stored naive because SQLite has no timezone aware column
    type, and stored values have to compare consistently in and out of the
    database.
    """
    return datetime.now(timezone.utc).replace(tzinfo=None)


@event.listens_for(Base, "init", propagate=True)
def _apply_column_defaults(target: Any, args: tuple, kwargs: dict[str, Any]) -> None:
    """Fill in column defaults when an instance is built.

    SQLAlchemy only evaluates column defaults when a row is inserted, while
    the storage layer reads attributes such as ``extra_data`` on instances
    which were not persisted yet.
    """
    for attribute in inspect(type(target)).column_attrs:
        if attribute.key in kwargs:
            continue
        default = attribute.columns[0].default
        if default is None:
            continue
        if default.is_callable:
            kwargs[attribute.key] = default.arg(None)
        elif default.is_scalar:
            kwargs[attribute.key] = default.arg


class QuerySet:
    """Lazy wrapper over a select statement.

    social-auth-core and the template layer expect the storage lookups to
    return something which is only evaluated when it is read.
    """

    def __init__(self, statement: Select) -> None:
        self.statement = statement

    def __iter__(self) -> Iterator[Any]:
        return iter(session.execute(self.statement).scalars().all())

    def __len__(self) -> int:
        return self.count()

    def __getitem__(self, item):
        return list(self)[item]

    def count(self) -> int:
        return session.scalar(select(func.count()).select_from(self.statement.subquery())) or 0

    def first(self) -> Any:
        return session.execute(self.statement.limit(1)).scalars().first()

    def exists(self) -> bool:
        return self.first() is not None

    def delete(self) -> None:
        for instance in self:
            session.delete(instance)
        session.commit()


class SaveMixin:
    """Active record helpers used by social-auth-core on model instances."""

    def save(self):
        session.add(self)
        session.commit()
        return self

    def delete(self) -> None:
        session.delete(self)
        session.commit()


def init_social(app: Flask, engine: Engine) -> None:
    """Bind the shared session to the given engine and create the tables."""
    # Imported here so that the models are mapped on the metadata before the
    # schema is created, without the models importing this module in circles.
    from . import models  # noqa: F401, PLC0415

    session.remove()
    session.configure(bind=engine)
    Base.metadata.create_all(engine)
    app.extensions[ENGINE_EXTENSION_KEY] = engine
