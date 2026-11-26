"""The parameters a request filters a collection with."""


class FilterParam:
    """A single parameter a request filters a collection with."""

    def __init__(self, check, **kwargs):
        self.check = True if check is not None else False
        self.params = {key: value for key, value in kwargs.items()
                       if value is not None}

    def is_check(self):
        """Return whether the request sent the parameter."""
        return self.check

    def get_param(self):
        """Return the lookups the parameter filters the collection with."""
        return self.params


class Search(FilterParam):
    """The ``search`` parameter of a request."""


class Category(FilterParam):
    """The ``category`` parameter of a request."""


class Me(FilterParam):
    """The ``me`` parameter of a request."""


class Inbox(FilterParam):
    """The ``inbox`` parameter of a request."""


class Outbox(FilterParam):
    """The ``outbox`` parameter of a request."""


class RulesFilter:
    """The parameters of a request, the ones it sent first."""

    def __init__(self, rules):
        self.rules = rules

    def get_res(self):
        """Yield the parameters the request sent."""
        for rule in self.rules:
            if rule.is_check():
                yield rule
