"""Exceptions of the query layer."""
from sqlalchemy.orm.exc import NoResultFound


class FieldError(Exception):
    """Raised when a query names a field the model does not have."""


class ObjectDoesNotExist(NoResultFound):
    """Raised when a query finds no row."""


class DoesNotExist(ObjectDoesNotExist):
    """Raised when a query for a single object finds no row."""


class MultipleObjectsReturned(Exception):
    """Raised when a query for a single object finds several rows."""


class ImproperlyConfigured(Exception):
    """Raised when the project is misconfigured."""


class PermissionDenied(Exception):
    """Raised when a request is not permitted."""


class Http404(Exception):
    """Raised when a requested object does not exist."""


__all__ = [
    'FieldError', 'ObjectDoesNotExist', 'DoesNotExist', 'MultipleObjectsReturned',
    'ImproperlyConfigured', 'PermissionDenied', 'Http404', 'NoResultFound',
]
