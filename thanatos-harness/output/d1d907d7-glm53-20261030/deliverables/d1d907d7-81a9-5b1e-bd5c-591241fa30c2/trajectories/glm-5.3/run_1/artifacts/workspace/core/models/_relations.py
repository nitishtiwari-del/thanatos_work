"""The collections the relations of a model are read through."""
from app.extensions import db


def related_collection(target):
    """Return the list the rows a relation points at are collected in."""

    class Collection(list):
        """The related rows of an instance."""

        def add(self, *items):
            """Add the rows to the collection."""
            for item in items:
                self._check(item)
                self.append(item)

        def _check(self, item):
            from sqlalchemy.orm import class_mapper

            if isinstance(item, db.Model):
                return True
            try:
                class_mapper(item)
            except Exception:
                raise TypeError('{!r} instance expected.'.format(type(item)))
            return True

        def remove(self, *items):
            """Remove the rows from the collection."""
            for item in items:
                super().remove(item)

        def set(self, items, **kwargs):
            """Replace the rows of the collection."""
            self.clear()
            for item in items:
                self.add(item)

        def clear(self):
            """Empty the collection."""
            while self:
                self.pop()

        def all(self):
            """Return every row of the collection."""
            return list(self)

        def exists(self, **lookups):
            """Return whether the collection reads a row."""
            return bool(self.filter(**lookups)) if lookups else bool(self)

        def filter(self, **lookups):
            """Return the rows of the collection the lookups name."""
            from core.lookups import build

            if not lookups:
                return list(self)

            clauses, _joins = build(target, **lookups)
            return [item for item in self
                    if all(clause_compare(clause, item) for clause in clauses)]

        def count(self):
            """Return the number of rows of the collection."""
            return len(self)

        def first(self):
            """Return the first row of the collection."""
            return self[0] if self else None

        def __repr__(self):
            return '<{} {}>'.format(type(self).__name__, list(self))

    return Collection


def clause_compare(clause, instance):
    """Return whether ``instance`` satisfies a compiled clause."""
    from sqlalchemy import select, true

    from app.extensions import db

    try:
        query = select(true()).where(clause).select_from(instance.__table__)
        query = query.where(instance.__mapper__.primary_key[0] == instance.pk)
        return bool(db.session.execute(query).scalar())
    except Exception:
        return False
