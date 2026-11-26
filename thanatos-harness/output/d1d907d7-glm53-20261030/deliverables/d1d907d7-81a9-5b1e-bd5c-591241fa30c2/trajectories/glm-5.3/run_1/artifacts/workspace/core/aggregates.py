"""Aggregates and the grouped queries the statistics use."""
from sqlalchemy import Integer, cast, func

from core.lookups import column


def _dialect():
    """Return the name of the dialect of the engine in use."""
    try:
        from app.extensions import db
        return db.session.get_bind().dialect.name
    except Exception:
        return 'sqlite'


def _target(model, name):
    """Resolve the column or label a named expression uses."""
    return column(model, name)


class Aggregate:
    """Base of the aggregates a query may annotate a queryset with."""

    def __init__(self, field, distinct=False):
        self.field = field
        self.distinct = distinct

    def expression(self, model):
        """Return the SQLAlchemy expression of the aggregate."""
        raise NotImplementedError('expression() must be implemented')


class Count(Aggregate):
    """Counts the rows of a group."""

    def __init__(self, field, distinct=False):
        super().__init__(field, distinct=distinct)

    def expression(self, model):
        target = _target(model, self.field)
        if self.distinct:
            return func.count(func.distinct(target))
        return func.count(target)


class Avg(Aggregate):
    """Averages the rows of a group."""

    def __init__(self, field):
        super().__init__(field, distinct=False)

    def expression(self, model):
        return func.avg(_target(model, self.field))


class ExtractHour(Aggregate):
    """Extracts the hour of a timestamp, as an integer."""

    def __init__(self, field):
        super().__init__(field, distinct=False)

    def expression(self, model):
        target = _target(model, self.field)
        if _dialect() == 'sqlite':
            return cast(func.strftime('%H', target), Integer)
        return cast(func.extract('hour', target), Integer)


def queryset(query, model):
    """Wrap a query so it can group its rows into annotated values."""
    if isinstance(query, GroupingQuerySet):
        return query
    return GroupingQuerySet(query, model)


class GroupingQuerySet:
    """A query that groups its rows and annotates them with aggregates.

    Iterating it yields one dictionary per group, holding the columns
    :meth:`values` names first, then the annotated ones.
    """

    def __init__(self, query, model):
        self.model = model
        self._select = None
        self._base = None
        self._joins = []
        self._labels = {}
        self._value_fields = []
        self._annotations = []
        self._names = []
        self._order = []
        self._prepare(query)

    def _prepare(self, query):
        from core.queryset import QuerySet

        if isinstance(query, QuerySet):
            self._select = query.statement()
            self._joins = list(query.joins)
            return

        statement = getattr(query, 'statement', None)
        if statement is not None:
            self._select = statement
            return

        from sqlalchemy import select
        self._select = select(self.model)

    # Chaining
    def values(self, *fields):
        """Group the rows by ``fields``."""
        clone = self._clone()
        for field in fields:
            if field in clone._labels:
                clone._value_fields.append(field)
                continue
            clone._value_fields.append(field)
        return clone

    def annotate(self, **aggregates):
        """Add the aggregates the rows are annotated with."""
        clone = self._clone()
        for name, aggregate in aggregates.items():
            if isinstance(aggregate, Aggregate):
                clone._annotations.append((name, aggregate))
                clone._labels[name] = aggregate
                continue
            # A plain value groups the rows by itself.
            clone._labels[name] = name
            clone._value_fields.append(name)
        return clone

    def order_by(self, *fields):
        """Order the rows, ``-`` in front of a name descending."""
        clone = self._clone()
        clone._order.extend(fields)
        return clone

    def _clone(self):
        clone = GroupingQuerySet.__new__(GroupingQuerySet)
        clone.model = self.model
        clone._select = self._select
        clone._base = self._base
        clone._joins = list(self._joins)
        clone._labels = dict(self._labels)
        clone._value_fields = list(self._value_fields)
        clone._annotations = list(self._annotations)
        clone._names = list(self._names)
        clone._order = list(self._order)
        return clone

    # Building
    def _expression(self, name):
        if name in self._labels:
            labelled = self._labels[name]
            if isinstance(labelled, Aggregate):
                return labelled.expression(self.model).label(name)
            return labelled
        return column(self.model, name)

    def statement(self):
        """Return the SQLAlchemy select the queryset resolves to."""
        from sqlalchemy import select

        statement = self._select
        if not self._value_fields and not self._annotations:
            return statement

        columns = []
        group_by = []
        labels = set()
        for name in self._value_fields:
            expression = self._expression(name)
            if name not in labels:
                columns.append(expression.label(name))
                labels.add(name)
            if not isinstance(self._labels.get(name), Aggregate):
                group_by.append(expression)

        for name, aggregate in self._annotations:
            expression = aggregate.expression(self.model).label(name)
            if name not in labels:
                columns.append(expression)
                labels.add(name)

        statement = select(*columns)
        for owner, name in self._joins:
            statement = statement.join(getattr(owner, name))

        if self._select.whereclause is not None:
            statement = statement.where(self._select.whereclause)

        if group_by:
            statement = statement.group_by(*group_by)

        for name in self._order:
            descending = name.startswith('-')
            expression = self._expression(name.lstrip('-'))
            if descending:
                statement = statement.order_by(expression.desc())
            else:
                statement = statement.order_by(expression)

        return statement

    # Reading
    def count(self):
        """Return the number of rows the query reads."""
        from sqlalchemy import func, select

        statement = select(func.count()).select_from(self.model)
        if self._select.whereclause is not None:
            statement = statement.where(self._select.whereclause)
        for owner, name in self._joins:
            statement = statement.join(getattr(owner, name))

        from app.extensions import db
        return db.session.execute(statement).scalar() or 0

    def all(self):
        """Return every row of the query."""
        return list(self)

    def first(self):
        rows = list(self)
        return rows[0] if rows else None

    def __iter__(self):
        statement = self.statement()
        from app.extensions import db
        result = db.session.execute(statement)
        for row in result:
            yield dict(row._mapping)

    def __len__(self):
        return sum(1 for _ in self)

    def __getitem__(self, index):
        statement = self.statement()
        if isinstance(index, slice):
            if index.start is not None:
                statement = statement.offset(index.start)
            if index.stop is not None:
                limit = index.stop - (index.start or 0)
                statement = statement.limit(limit)
            from app.extensions import db
            return [dict(row._mapping) for row in db.session.execute(statement)]
        rows = list(self)
        return rows[index]
