"""The managers and querysets the models are read through."""
from sqlalchemy import select
from sqlalchemy.orm import Query as sa_query  # noqa: F401  (a query answers it)
from sqlalchemy.sql.operators import ColumnOperators

import core.lookups as lookups
from core.exceptions import FieldError, MultipleObjectsReturned


class QuerySet:
    """A query over the rows of a model.

    The query is built lazily and always reads the database through the
    current session, so nothing of a queryset is cached between requests.
    """

    def __init__(self, model, statement=None, joins=None, order=None, negated=None):
        self.model = model
        self._statement = statement if statement is not None else select(model)
        self.joins = list(joins or [])
        self._order = list(order or [])
        self._negated = list(negated or [])

    # Building
    def _clone(self, statement=None, joins=None, order=None, negated=None):
        return QuerySet(
            self.model,
            statement if statement is not None else self._statement,
            joins if joins is not None else list(self.joins),
            order if order is not None else list(self._order),
            negated if negated is not None else list(self._negated),
        )

    def _join(self, joins):
        """Return the joins that are not part of the statement yet."""
        known = set()
        for owner, relation in self.joins:
            known.add((owner, relation))
        added = []
        for owner, relation in joins:
            if (owner, relation) in known:
                continue
            known.add((owner, relation))
            added.append((owner, relation))
        return self.joins + added, added

    def statement(self):
        """Return the SQLAlchemy select statement of the query."""
        statement = self._statement
        for owner, relation in self.joins:
            statement = statement.join(getattr(owner, relation))
        for clause in self._negated:
            statement = statement.where(~clause)
        if self._order:
            statement = statement.order_by(*self._order)
        return statement

    # Chaining
    def all(self):
        """Return the query of every row."""
        return self._clone()

    def filter(self, *args, **filters):
        """Return the query with the lookups added to it."""
        clauses, joins = lookups.build(self.model, *args, **filters)

        all_joins = list(self.joins)
        for join in joins:
            if join not in all_joins:
                all_joins.append(join)

        clone = self._clone(joins=all_joins)
        if clauses:
            clone._statement = clone._statement.where(*clauses)
        return clone

    def exclude(self, *args, **filters):
        """Return the query without the rows the lookups name."""
        from sqlalchemy import and_

        clauses, joins = lookups.build(self.model, *args, **filters)

        all_joins = list(self.joins)
        for join in joins:
            if join not in all_joins:
                all_joins.append(join)

        clone = self._clone(joins=all_joins)
        if clauses:
            clone._negated = self._negated + [clauses[0] if len(clauses) == 1
                                             else and_(*clauses)]
        return clone

    def order_by(self, *names):
        """Return the query ordered by ``names``, ``-`` descending."""
        clauses = []
        for name in names:
            if name.startswith('-'):
                field = name[1:]
                descending = True
            else:
                field = name
                descending = False

            try:
                steps, _lookup = lookups.resolve(self.model, field)
                expression, _joins = lookups._expression(self.model, steps)
            except FieldError:
                expression = lookups.column(self.model, field)

            clauses.append(expression.desc() if descending else expression)

        clone = self._clone()
        clone._order = self._order + clauses
        return clone

    def distinct(self, *fields):
        """Return the query without duplicated rows."""
        clone = self._clone()
        statement = self.statement()
        if fields:
            columns = [lookups.column(self.model, field) for field in fields]
            clone._statement = statement.distinct(*columns)
        else:
            clone._statement = statement.distinct()
        return clone

    def select_related(self, *fields, **kwargs):
        """Return the query, relations are loaded lazily anyway."""
        return self._clone()

    def prefetch_related(self, *fields, **kwargs):
        """Return the query, relations are loaded lazily anyway."""
        return self._clone()

    def none(self):
        """Return a query that reads no row."""
        from sqlalchemy import false

        clone = self._clone()
        clone._statement = clone._statement.where(false())
        return clone

    def using(self, *args, **kwargs):
        """Return the query, there is a single database."""
        return self._clone()

    # Reading
    def get(self, **lookups):
        """Return the single row the lookups name."""
        if not lookups:
            raise TypeError('get() needs the lookups of the row')

        rows = self.filter(**lookups)
        results = list(rows)
        if not results:
            raise self.model.DoesNotExist(
                '{} matching query does not exist.'.format(self.model.__name__))
        if len(results) > 1:
            raise MultipleObjectsReturned(
                'get() returned more than one {} -- it returned {}!'.format(
                    self.model.__name__, len(results)))
        return results[0]

    def get_or_create(self, defaults=None, **lookups):
        """Return the row the lookups name, creating it when missing."""
        rows = list(self.filter(**lookups))
        if rows:
            return rows[0], False

        fields = dict(lookups)
        fields.update(defaults or {})
        instance = self.model(**fields)
        instance.save()
        return instance, True

    def count(self):
        """Return the number of rows the query reads."""
        from sqlalchemy import func

        from app.extensions import db

        statement = self.statement()
        sub = statement.subquery()
        return db.session.execute(select(func.count()).select_from(sub)).scalar() or 0

    def exists(self):
        """Return whether the query reads a row."""
        from app.extensions import db

        statement = self.statement().limit(1)
        return db.session.execute(statement).first() is not None

    def first(self):
        """Return the first row of the query, ``None`` when empty."""
        rows = list(self[:1])
        return rows[0] if rows else None

    def last(self):
        """Return the last row of the query, ``None`` when empty."""
        rows = list(self)
        return rows[-1] if rows else None

    def values(self, *fields):
        """Return a query that groups its rows into annotated values."""
        from core.aggregates import queryset

        return queryset(self, self.model).values(*fields)

    def annotate(self, **aggregates):
        """Return a query annotated with aggregates."""
        from core.aggregates import queryset

        return queryset(self, self.model).annotate(**aggregates)

    def update(self, **values):
        """Update the rows the query reads."""
        from app.extensions import db

        values = {key: _to_column(value) for key, value in values.items()}
        query = db.session.query(self.model)
        clause = self._statement.whereclause
        if clause is not None:
            query = query.filter(clause)
        result = query.update(values, synchronize_session=False)
        db.session.commit()
        return result

    def delete(self):
        """Delete the rows the query reads."""
        from app.extensions import db

        query = db.session.query(self.model)
        clause = self._statement.whereclause
        if clause is not None:
            query = query.filter(clause)
        result = query.delete(synchronize_session=False)
        db.session.commit()
        return result

    # Iteration and indexing
    def __iter__(self):
        from app.extensions import db

        statement = self.statement()
        return iter(db.session.execute(statement).scalars())

    def __len__(self):
        return self.count()

    def __bool__(self):
        return self.exists()

    def __getitem__(self, index):
        statement = self.statement()

        if isinstance(index, slice):
            if index.start is not None:
                statement = statement.offset(index.start)
            if index.stop is not None:
                statement = statement.limit(index.stop - (index.start or 0))
            from app.extensions import db
            return list(db.session.execute(statement).scalars())
        if index < 0:
            rows = list(self)
            return rows[index]

        statement = statement.offset(index).limit(1)
        from app.extensions import db
        rows = list(db.session.execute(statement).scalars())
        if not rows:
            raise IndexError('list index out of range')
        return rows[0]

    def __repr__(self):
        return '<QuerySet of {}>'.format(self.model.__name__)

    # Everything else is the SQLAlchemy query.
    def __getattr__(self, name):
        if name.startswith('_') or not _is_query_attribute(name):
            raise AttributeError(name)

        from app.extensions import db

        statement = self.statement()
        query = db.session.query(self.model)
        clause = statement.whereclause
        if clause is not None:
            query = query.filter(clause)
        return getattr(query, name)


def _is_query_attribute(name):
    """Return whether the SQLAlchemy query answers a name."""
    return hasattr(sa_query, name)


def _to_column(value):
    """Return the value a column is written with, a row as its key."""
    if hasattr(value, '__clause_element__') or isinstance(value, ColumnOperators):
        return value
    return lookups.identity(value)


class Manager:
    """The read and write side of a model."""

    model = None

    def get_queryset(self):
        """Return the query the manager reads."""
        return QuerySet(self.model)

    def all(self):
        """Return every row of the model."""
        return self.get_queryset().all()

    def filter(self, *args, **lookups):
        """Return the rows the lookups name."""
        return self.get_queryset().filter(*args, **lookups)

    def exclude(self, *args, **lookups):
        """Return the rows the lookups do not name."""
        return self.get_queryset().exclude(*args, **lookups)

    def get(self, **lookups):
        """Return the single row the lookups name."""
        return self.get_queryset().get(**lookups)

    def first(self):
        return self.get_queryset().first()

    def last(self):
        return self.get_queryset().last()

    def count(self):
        return self.get_queryset().count()

    def exists(self, **filters):
        if filters:
            return self.filter(**filters).exists()
        return self.get_queryset().exists()

    def order_by(self, *names):
        return self.get_queryset().order_by(*names)

    def create(self, **fields):
        """Create and save a row of the model."""
        instance = self.model(**fields)
        instance.save()
        return instance

    def get_or_create(self, defaults=None, **lookups):
        return self.get_queryset().get_or_create(defaults, **lookups)

    def update(self, **values):
        return self.get_queryset().update(**values)

    def delete(self):
        return self.get_queryset().delete()

    def __getattr__(self, name):
        """Answer the queries a manager delegates, and its model's methods."""
        if name.startswith('_'):
            raise AttributeError(name)
        try:
            return getattr(self.get_queryset(), name)
        except AttributeError:
            return getattr(self.model, name)

    def __repr__(self):
        return '<Manager of {}>'.format(getattr(self.model, '__name__', self.model))
