"""The base every model of the project is built on."""
from sqlalchemy import inspect as sa_inspect

from app.extensions import db
from core.exceptions import DoesNotExist, MultipleObjectsReturned
from core.queryset import Manager


class Model(db.Model):
    """A row of the database, saving, deleting and refreshing itself."""

    __abstract__ = True

    DoesNotExist = DoesNotExist
    MultipleObjectsReturned = MultipleObjectsReturned
    objects = Manager()

    def __init_subclass__(cls, **kwargs):
        super().__init_subclass__(**kwargs)

        owns_manager = False
        for _name, value in list(vars(cls).items()):
            if isinstance(value, Manager):
                owns_manager = True
                if value.model is None:
                    value.model = cls

        # A model without a manager of its own gets one, bound to it.
        if not owns_manager and not cls.__dict__.get('__abstract__'):
            manager = Manager()
            manager.model = cls
            cls.objects = manager

    def __init__(self, **kwargs):
        content_object = kwargs.pop('content_object', None)
        super().__init__(**kwargs)
        if content_object is not None:
            self.content_object = content_object

    @property
    def pk(self):
        """Return the primary key of the row."""
        mapper = self.__mapper__
        return getattr(self, mapper.primary_key[0].name, None)

    def save(self, commit=True):
        """Save the row, leaving the database untouched when it refuses it."""
        session = db.session
        session.add(self)
        try:
            if commit:
                session.commit()
            else:
                session.flush()
        except Exception:
            session.rollback()
            raise
        return self

    def delete(self):
        """Delete the row."""
        session = db.session
        session.delete(self)
        try:
            session.commit()
        except Exception:
            session.rollback()
            raise
        return 1

    def refresh_from_db(self):
        """Read the row from the database again."""
        session = db.session
        state = sa_inspect(self)

        if state.persistent:
            session.refresh(self)
            return self

        if self.pk is None:
            raise DoesNotExist('The object is not stored yet.')

        fresh = session.get(type(self), self.pk)
        if fresh is None:
            raise DoesNotExist(
                '{} matching query does not exist.'.format(type(self).__name__))

        for column in type(self).__table__.columns:
            setattr(self, column.name, getattr(fresh, column.name))
        return self

    @classmethod
    def get(cls, pk):
        """Return the row of a primary key."""
        return cls.objects.get(pk=pk)

    @classmethod
    def _default_manager(cls):
        """Return the manager the model is read through."""
        return cls.objects

    def __str__(self):
        return '{} object ({})'.format(type(self).__name__, self.pk)
