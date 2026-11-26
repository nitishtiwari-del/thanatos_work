"""Data structures shared by the request and serializer layers."""


class _Empty:
    """Placeholder for unset values, distinct from ``None``."""

    def __repr__(self):
        return '<empty>'


empty = _Empty()


class MultiValueDict(dict):
    """A mapping a form may repeat keys in.

    Indexing keeps the last value of a key, like the query dictionaries the
    project used before, while :meth:`getlist` returns every value.
    """

    def __init__(self, mapping=None, **kwargs):
        if mapping is None:
            mapping = {}
        super().__init__()
        self._lists = {}
        for key, values in (mapping.items() if hasattr(mapping, 'items') else mapping):
            if isinstance(values, (list, tuple)):
                self._lists[key] = list(values)
            else:
                self._lists[key] = [values]
        self._update()

    def _update(self):
        super().clear()
        for key, values in self._lists.items():
            super().__setitem__(key, values[-1] if values else None)

    def __setitem__(self, key, value):
        self._lists[key] = [value]
        super().__setitem__(key, value)

    def __delitem__(self, key):
        del self._lists[key]
        super().__delitem__(key)

    def __iter__(self):
        return iter(list(self._lists))

    def copy(self):
        clone = MultiValueDict.__new__(MultiValueDict)
        clone._lists = {key: list(values) for key, values in self._lists.items()}
        clone._update()
        return clone

    def getlist(self, key, default=None):
        values = self._lists.get(key)
        if values is None:
            return default if default is not None else []
        return list(values)

    def setlist(self, key, values):
        self._lists[key] = list(values)
        self._update()

    def items(self):
        for key in self:
            yield key, self[key]

    def keys(self):
        return list(self._lists)

    def values(self):
        for key in self:
            yield self[key]

    def update(self, *args, **kwargs):
        if args:
            other = args[0]
            if hasattr(other, 'items'):
                items = other.items()
            else:
                items = other
            for key, value in items:
                if hasattr(value, 'getlist'):
                    self.setlist(key, value.getlist(key))
                elif isinstance(value, (list, tuple)):
                    self.setlist(key, value)
                else:
                    self[key] = value
        for key, value in kwargs.items():
            self[key] = value

    def __repr__(self):
        return '<MultiValueDict: {}>'.format(
            {key: self.getlist(key) for key in self._lists})


def is_html_input(dictionary):
    """Return ``True`` when ``dictionary`` holds the fields of an HTML form."""
    return isinstance(dictionary, MultiValueDict)


def to_query_dict(dct):
    """Return ``dct`` as a :class:`MultiValueDict`."""
    if isinstance(dct, MultiValueDict):
        return dct
    return MultiValueDict([(key, value) for key, value in dct.items()])
