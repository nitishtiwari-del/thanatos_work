"""The query parameters a collection narrows on."""


class FilterParam:
    """One query parameter, active when the request carried a value."""

    def __init__(self, check, **kwargs):
        self.check = True if check is not None else False
        self.params = {k: v for k, v in kwargs.items() if v is not None}

    def is_check(self) -> bool:
        return self.check

    def get_param(self) -> dict:
        return self.params


class Search(FilterParam):
    pass


class Category(FilterParam):
    pass


class Me(FilterParam):
    pass


class Inbox(FilterParam):
    pass


class Outbox(FilterParam):
    pass


class RulesFilter:
    """The rules a collection applies, in declaration order."""

    def __init__(self, rules):
        self.rules = rules

    def get_res(self):
        """The rules that are active, in the order they were declared."""
        for rule in self.rules:
            if rule.is_check():
                yield rule

    def __iter__(self):
        return iter(list(self.get_res()))
