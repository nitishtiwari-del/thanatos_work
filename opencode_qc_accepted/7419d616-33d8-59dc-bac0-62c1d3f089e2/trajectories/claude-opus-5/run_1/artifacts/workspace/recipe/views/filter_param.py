"""The query parameters that narrow a collection.

A rule is active when its parameter was given at all, an empty value
included, and only then is the condition it binds built.
"""

from typing import Any, Callable, Iterator


class FilterParam:
    """One query parameter and the conditions it narrows a collection by."""

    def __init__(self, check: Any, *conditions: Callable[[], Any]):
        self.check = True if check is not None else False
        self.conditions = conditions

    def is_check(self) -> bool:
        return self.check

    def get_param(self) -> list[Any]:
        return [condition() for condition in self.conditions]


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
    """The rules of a collection that are active."""

    def __init__(self, rules: Any):
        self.rules = rules

    def get_res(self) -> Iterator[FilterParam]:
        for rule in self.rules:
            if rule.is_check():
                yield rule
