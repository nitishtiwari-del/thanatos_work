"""The declarative base every model shares."""

from __future__ import annotations

from datetime import datetime, timezone

from sqlalchemy import BigInteger, Integer
from sqlalchemy.orm import DeclarativeBase

from app.exceptions import MultipleObjectsReturned, ObjectDoesNotExist

# SQLite does not auto increment BIGINT primary keys, so integers are
# used there.
PrimaryKey = BigInteger().with_variant(Integer(), 'sqlite')


def utcnow() -> datetime:
    """The current UTC time, aware."""
    return datetime.now(timezone.utc)


def to_utc(value) -> datetime:
    """Read a column value as an aware UTC datetime."""
    if value is None or not isinstance(value, datetime):
        return value
    if value.tzinfo is None:
        return value.replace(tzinfo=timezone.utc)
    return value


class Base(DeclarativeBase):
    """The declarative base, carrying the primary key helper every
    model shares.

    Each model also carries its own lookup failure, named the way the retired
    stack named it, so a page that renders one reads the same name.
    """

    def __init_subclass__(cls, **kwargs):
        super().__init_subclass__(**kwargs)
        for base, name in ((ObjectDoesNotExist, 'DoesNotExist'),
                           (MultipleObjectsReturned,
                            'MultipleObjectsReturned')):
            if not hasattr(cls, name):
                setattr(cls, name, type(name, (base,), {}))

    @property
    def pk(self):
        """The primary key, beside ``id`` as the retired stack spelled it."""
        return self.id

    def save(self, session):
        """Persist the row, the defaults a model sets applied before it."""
        session.add(self)
        session.flush()
        return self

    def delete(self, session):
        """Remove the row."""
        session.delete(self)
        session.flush()

    def __repr__(self) -> str:
        return '<%s %s>' % (type(self).__name__, self.pk)
