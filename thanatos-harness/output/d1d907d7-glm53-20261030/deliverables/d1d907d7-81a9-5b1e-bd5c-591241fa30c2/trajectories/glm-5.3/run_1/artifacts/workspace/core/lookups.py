"""The lookups a query may filter a field with.

``core.lookups`` turns the lookups of a query into SQLAlchemy clauses. It
traverses the foreign keys and many to many relations a lookup names and it
ANDs the lookups of a single query together.
"""
from sqlalchemy import and_, false, or_, true

from core.exceptions import FieldError

#: Lookups a field path may end with.
LOOKUPS = (
    'exact', 'iexact', 'contains', 'icontains', 'in', 'range', 'gt', 'gte',
    'lt', 'lte', 'isnull', 'startswith', 'istartswith', 'endswith',
    'iendswith',
)


def mapper_of(model):
    """Return the SQLAlchemy mapper of a model."""
    from sqlalchemy.orm import class_mapper
    try:
        return class_mapper(model)
    except Exception:
        return None


def columns_of(model):
    """Return the columns of a model, keyed by name."""
    mapper = mapper_of(model)
    if mapper is None:
        return {}
    return dict(mapper.columns)


def relationships_of(model):
    """Return the relationships of a model, keyed by name."""
    mapper = mapper_of(model)
    if mapper is None:
        return {}
    return {key: value for key, value in mapper.relationships.items()}


def column(model, name):
    """Resolve a column of a model, raising ``FieldError`` when unknown."""
    columns = columns_of(model)
    if name not in columns:
        raise FieldError('Cannot resolve field {!r} for model {!r}'.format(
            name, getattr(model, '__name__', model)))
    return columns[name]


def related_model(model, name):
    """Return the model a relationship of ``model`` points at."""
    relationship = relationships_of(model).get(name)
    if relationship is None:
        raise FieldError('Cannot resolve field {!r} for model {!r}'.format(
            name, getattr(model, '__name__', model)))
    return relationship.mapper.class_


def local_key(model, name):
    """Return the column ``model`` stores a many to one relation in."""
    relationship = relationships_of(model).get(name)
    if relationship is None:
        return None
    for local, _remote in relationship.local_remote_pairs or []:
        if local.table is getattr(model, '__table__', None):
            return local
    for local, _remote in relationship.synchronize_pairs or []:
        if local.table is getattr(model, '__table__', None):
            return local
    return None


def identity(value):
    """Return the primary key of a model instance, the value itself otherwise."""
    from app.extensions import db

    if value is not None and isinstance(value, db.Model):
        return value.pk
    return value


def _walk(model, parts):
    """Walk a field path, returning its steps and whether it resolved."""
    steps = []
    current = model

    for part in parts:
        # ``pk`` names the primary key of the model the path has reached.
        if part == 'pk':
            part = primary_key_of(current).name
        if part in columns_of(current):
            steps.append((current, 'column', part))
            continue
        relationships = relationships_of(current)
        if part in relationships:
            steps.append((current, 'relation', part))
            current = relationships[part].mapper.class_
            continue
        return steps, False

    return steps, True


def resolve(model, path):
    """Resolve a field path into its steps and the lookup it ends with."""
    parts = [part for part in path.split('__') if part]
    steps, found = _walk(model, parts)

    if not found and parts and parts[-1] in LOOKUPS:
        steps, found = _walk(model, parts[:-1])
        if found:
            return steps, parts[-1]

    if not found:
        raise FieldError('Cannot resolve field {!r} for model {!r}'.format(
            path, getattr(model, '__name__', model)))

    return steps, 'exact'


def _expression(model, steps):
    """Return the clause target of resolved steps and the joins they need."""
    expression = None
    joins = []

    for position, (owner, kind, name) in enumerate(steps):
        if kind == 'column':
            expression = column(owner, name)
            continue

        relation = relationships_of(owner)[name]
        key = local_key(owner, name)
        if key is not None:
            expression = key
        else:
            expression = primary_key_of(relation.mapper.class_)

        last = position == len(steps) - 1
        if key is None or not last:
            joins.append((owner, name))

    return expression, joins


def primary_key_of(model):
    """Return the primary key column of a model."""
    mapper = mapper_of(model)
    if mapper is None:
        raise FieldError('No primary key for model {!r}'.format(
            getattr(model, '__name__', model)))
    return mapper.primary_key[0]


def _escape(text):
    return str(text).replace('%', r'\%').replace('_', r'\_')


def clause(expression, lookup, value):
    """Return the SQLAlchemy clause a single lookup resolves to."""
    if lookup in ('exact', 'iexact', 'contains', 'icontains', 'startswith',
                  'istartswith', 'endswith', 'iendswith'):
        if value is None and lookup in ('exact', 'iexact'):
            return expression.is_(None)

    if lookup == 'exact':
        return expression == identity(value)
    if lookup == 'iexact':
        if value is None:
            return expression.is_(None)
        return expression.ilike(_escape(value), escape='\\')
    if lookup == 'contains':
        return expression.like('%{}%'.format(_escape(value)), escape='\\')
    if lookup == 'icontains':
        return expression.ilike('%{}%'.format(_escape(value)), escape='\\')
    if lookup == 'in':
        return _in_clause(expression, value)
    if lookup == 'range':
        low, high = value[0], value[1]
        return and_(expression >= identity(low), expression <= identity(high))
    if lookup == 'gt':
        return expression > identity(value)
    if lookup == 'gte':
        return expression >= identity(value)
    if lookup == 'lt':
        return expression < identity(value)
    if lookup == 'lte':
        return expression <= identity(value)
    if lookup == 'isnull':
        return expression.is_(None) if value else expression.isnot(None)
    if lookup == 'startswith':
        return expression.like('{}%'.format(_escape(value)), escape='\\')
    if lookup == 'istartswith':
        return expression.ilike('{}%'.format(_escape(value)), escape='\\')
    if lookup == 'endswith':
        return expression.like('%{}'.format(_escape(value)), escape='\\')
    if lookup == 'iendswith':
        return expression.ilike('%{}'.format(_escape(value)), escape='\\')

    raise FieldError('Unsupported lookup {!r}'.format(lookup))


def _in_clause(expression, value):
    if value is None:
        return false()
    if isinstance(value, (str, bytes)) or not hasattr(value, '__iter__'):
        values = [value]
    else:
        values = list(value)
    values = [identity(item) for item in values]
    if not values:
        return false()
    return expression.in_(values)


class Q:
    """A lazy bag of lookups a query ANDs, ORs or negates."""

    AND = 'AND'
    OR = 'OR'

    def __init__(self, *args, **lookups):
        self.children = []
        for arg in args:
            if isinstance(arg, Q):
                self.children.append(arg)
            elif isinstance(arg, (list, tuple)) and len(arg) == 2 \
                    and isinstance(arg[0], str):
                self.children.append((arg[0], arg[1]))
            else:
                raise TypeError('Cannot use {!r} in a query'.format(arg))
        for name, value in lookups.items():
            self.children.append((name, value))
        self.connector = self.AND
        self.negated = False

    def _combine(self, other, connector):
        if not isinstance(other, Q):
            raise TypeError('Cannot combine Q with {!r}'.format(other))
        combined = Q(self, other)
        combined.connector = connector
        return combined

    def __or__(self, other):
        return self._combine(other, self.OR)

    def __and__(self, other):
        return self._combine(other, self.AND)

    def __invert__(self):
        clone = Q(*self.children)
        clone.connector = self.connector
        clone.negated = not self.negated
        return clone

    def __repr__(self):
        return '<{} {} {}>'.format(self.connector, self.children, self.negated)

    def __eq__(self, other):
        return (isinstance(other, Q) and self.connector == other.connector
                and self.negated == other.negated
                and _same(self.children, other.children))

    def __ne__(self, other):
        return not self.__eq__(other)

    def __hash__(self):
        return id(self)


def _same(left, right):
    if len(left) != len(right):
        return False
    return all(first == second for first, second in zip(left, right))


def _child_clause(model, child):
    """Return the clause of a child of a :class:`Q`."""
    if isinstance(child, Q):
        return _q_clause(model, child)
    if isinstance(child, (list, tuple)) and len(child) == 2 \
            and isinstance(child[0], str):
        name, value = child
        steps, lookup = resolve(model, name)
        expression, _joins = _expression(model, steps)
        return clause(expression, lookup, value)
    if isinstance(child, bool):
        return true() if child else false()
    return child


def _q_clause(model, node):
    """Return the clause a :class:`Q` resolves to against ``model``."""
    clauses = [_child_clause(model, child) for child in node.children]

    if not clauses:
        return true()
    if len(clauses) == 1:
        combined = clauses[0]
    elif node.connector == Q.OR:
        combined = or_(*clauses)
    else:
        combined = and_(*clauses)

    if node.negated:
        return ~combined
    return combined


def build(target, *args, **lookups):
    """Return the clauses and joins the lookups of a query resolve to.

    Returns a two tuple of ``(clauses, joins)``, where ``joins`` lists the
    ``(model, relationship)`` pairs the lookups have to join.
    """
    clauses = []
    joins = []

    for arg in args:
        if isinstance(arg, Q):
            clauses.append(_q_clause(target, arg))
            continue
        if isinstance(arg, (list, tuple)):
            clauses.extend(arg)
            continue
        if isinstance(arg, bool):
            clauses.append(true() if arg else false())
            continue
        clauses.append(arg)

    for name, value in lookups.items():
        steps, lookup = resolve(target, name)
        expression, path_joins = _expression(target, steps)
        clauses.append(clause(expression, lookup, value))
        joins.extend(path_joins)

    return clauses, joins
