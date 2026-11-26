"""Data access on the request's session.

The retired stack reached the database through its own ORM; this module holds
the SQLAlchemy equivalents of the operations the routes need, expressed as
plain selects on the declarative models.
"""

from __future__ import annotations

from typing import Any, Iterable, Sequence

from sqlalchemy import ColumnElement, delete, func, select, update
from sqlalchemy import exists as sqlalchemy_exists
from sqlalchemy.orm import Session

from app import exceptions
from app.exceptions import ObjectDoesNotExist


class Lookup:
    """The rows of one model on a session, narrowed by criteria.

    A lookup is what a related field resolves its input against and what a
    unique field checks for conflicts, so the field classes stay free of
    query syntax.
    """

    def __init__(self, model, session: Session, criteria: Sequence = ()):
        self.model = model
        self.session = session
        self.criteria = list(criteria)

    def filter(self, *criteria: ColumnElement) -> 'Lookup':
        return Lookup(self.model, self.session, self.criteria + list(criteria))

    def by(self, **values: Any) -> 'Lookup':
        """Narrow on column values, a related object matching by key."""
        return self.filter(*[
            model_column(self.model, name)
            == _key(model_column(self.model, name), value)
            for name, value in values.items()
        ])

    def order_by(self, *columns) -> 'Lookup':
        """A copy of this lookup, ordered on the columns it names."""
        clone = Lookup(self.model, self.session, self.criteria)
        clone.order = list(getattr(self, 'order', ())) + list(columns)
        return clone

    def statement(self):
        statement = select(self.model).where(*self.criteria)
        if getattr(self, 'order', ()):
            statement = statement.order_by(*self.order)
        return statement

    def select_columns(self, *columns):
        """A statement reading the named columns of the narrowed rows."""
        return select(*columns).select_from(self.model).where(*self.criteria)

    def all(self) -> list:
        return list(self.session.scalars(self.statement()))

    def __iter__(self):
        return iter(self.all())

    def __len__(self) -> int:
        return len(self.all())

    def __bool__(self) -> bool:
        return bool(self.all())

    def first(self):
        return self.session.scalar(self.statement().limit(1))

    def exists(self) -> bool:
        return bool(self.session.scalar(
            select(sqlalchemy_exists(self.model.id).where(*self.criteria))
        ))

    def count(self) -> int:
        return int(self.session.scalar(
            select(func.count()).select_from(self.model).where(*self.criteria)
        ))

    def get(self) -> Any:
        """The single row, raising the lookup failure the retired stack raised.

        A missing row raises the model's own ``DoesNotExist``, whose name and
        message the technical page renders, and a lookup that matches more than
        one row raises the model's own ``MultipleObjectsReturned``.
        """
        rows = self.all()
        if not rows:
            raise self.model.DoesNotExist(
                '%s matching query does not exist.' % _object_name(self.model)
            )
        if len(rows) > 1:
            raise self.model.MultipleObjectsReturned(
                'get() returned more than one %s -- it returned more than '
                'one row.' % _object_name(self.model)
            )
        return rows[0]

    def get_object_or_404(self) -> Any:
        """The single row, a lookup that fails becoming the routed 404.

        The detail names the model the query could not find, the way the
        retired stack worded the routed miss.
        """
        try:
            return self.get()
        except ObjectDoesNotExist:
            raise exceptions.Http404(
                'No %s matches the given query.' % _object_name(self.model)
            )


def lookup(session: Session, model, **values: Any) -> Lookup:
    """A model's rows on a session, narrowed on column values."""
    return Lookup(model, session).by(**values)


def model_column(model, name: str):
    """The column a filter name points at, the relationships included."""
    columns = model.__table__.columns
    if name in columns:
        return columns[name]
    if name == 'pk':
        return columns['id']
    raise exceptions.FieldError(
        'Cannot resolve keyword %r into field. Choices are: %s'
        % (name, ', '.join(field_names(model)))
    )


def field_names(model) -> list:
    """The names a filter may name, the relationships included."""
    names = set(model.__table__.columns.keys())
    names.update(model.__mapper__.relationships.keys())
    return sorted(names)


def _key(column, value: Any) -> Any:
    """A comparison key for a column: an object's key, else the value.

    The value is read as the column's own Python type first, so a primary
    key named in a path segment still matches the column it addresses.
    """
    if value is not None and hasattr(value, 'pk'):
        return value.pk
    return coerce(column, value)


def owner_key(user) -> Any:
    """The key an owner filter binds, the user object rather than its key.

    The filter binds the caller itself, so a caller that is not a row -- an
    anonymous one, whose key resolves to nothing -- cannot be bound and the
    request fails.
    """
    if user is None or getattr(user, 'pk', None) is None:
        raise TypeError("Field 'id' expected a number but got %r." % user)
    return user.pk


def _object_name(model) -> str:
    return model.__name__


def filter(session: Session, model, *criteria: ColumnElement) -> Lookup:
    """A model's rows on a session, narrowed by the criteria."""
    return Lookup(model, session, criteria)


def apply_filters(lookup: Lookup, kwargs: dict) -> Lookup:
    """Narrow a lookup on the retired stack's own filter names.

    The names the routes build carry the operators the retired ORM understood,
    so ``name__icontains`` narrows case insensitively and
    ``categories__id__in``
    narrows on a set of keys. A name the model does not carry raises.
    """
    criteria = []
    for name, value in kwargs.items():
        parts = name.split('__')
        column = model_column(lookup.model, parts[0])
        operator = parts[1] if len(parts) > 1 else None

        if operator is None:
            criteria.append(column == _key(column, value))
        elif operator == 'icontains':
            criteria.append(column.ilike('%%%s%%' % value))
        elif operator == 'in':
            criteria.append(column.in_([
                _key(column, entry) for entry in value
            ]))
        elif operator == 'isnull':
            criteria.append(column.is_(None) if value else column.isnot(None))
        else:
            raise exceptions.FieldError(
                'Unsupported filter %r.' % name
            )

    return lookup.filter(*criteria)


def rows(session: Session, model, *criteria: ColumnElement):
    """Every row of a model matching the criteria."""
    return session.scalars(select(model).where(*criteria))


def first_row(session: Session, model, *criteria: ColumnElement):
    return session.scalar(select(model).where(*criteria))


def get_row(session: Session, model, **values: Any):
    """The single row matching the values, raising when it is not there."""
    return lookup(session, model, **values).get()


def get_object_or_404(session: Session, model, **values: Any):
    """The single row, or the routed 404 the retired stack answered with.

    A lookup that fails becomes the routed 404, its detail naming the model
    the query could not find.
    """
    return lookup(session, model, **values).get_object_or_404()


def exists(session: Session, model, **values: Any) -> bool:
    return lookup(session, model, **values).exists()


def count(session: Session, model, *criteria: ColumnElement) -> int:
    return int(session.scalar(
        select(func.count()).select_from(model).where(*criteria)
    ))


def delete_rows(session: Session, model, *criteria: ColumnElement) -> None:
    session.execute(delete(model).where(*criteria))


def update_rows(session: Session, model, values: dict,
                *criteria: ColumnElement) -> None:
    session.execute(update(model).where(*criteria).values(**values))


def in_values(column, values: Iterable):
    """An IN criterion, the values coerced to the column's own type."""
    return column.in_([coerce(column, value) for value in values])


def coerce(column, value: Any) -> Any:
    """Read a query value as the column's Python type, when it parses.

    A value that does not name one stays as it arrived, so the comparison it
    fails to describe is the one the retired stack could not make either.
    """
    if value is None:
        return None
    try:
        python_type = column.type.python_type
    except NotImplementedError:  # pragma: no cover - exotic column types
        return value
    if python_type is None or isinstance(value, python_type):
        return value
    if isinstance(value, str):
        try:
            return python_type(value)
        except (TypeError, ValueError):
            return value
    return value
