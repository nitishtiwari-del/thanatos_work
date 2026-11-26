"""Multi-valued mappings a request is read through."""

from typing import Any, Sequence


class MultiValueDict:
    """A mapping where a key may be given more than once.

    ``get`` answers with the last value a key was given, ``getlist`` with all
    of them.
    """

    def __init__(self, items: Sequence[tuple[str, Any]] = ()):
        self._items = list(items)

    def get(self, key: str, default: Any = None) -> Any:
        values = self.getlist(key)
        return values[-1] if values else default

    def getlist(self, key: str) -> list[Any]:
        return [value for name, value in self._items if name == key]

    def keys(self) -> list[str]:
        return list(dict.fromkeys(name for name, _ in self._items))

    def items(self) -> list[tuple[str, Any]]:
        return [(key, self.get(key)) for key in self.keys()]

    def __getitem__(self, key: str) -> Any:
        values = self.getlist(key)
        if not values:
            raise KeyError(key)
        return values[-1]

    def __contains__(self, key: str) -> bool:
        return any(name == key for name, _ in self._items)

    def __iter__(self) -> Any:
        return iter(self.keys())

    def __len__(self) -> int:
        return len(self.keys())

    def copy(self) -> 'MultiValueDict':
        return type(self)(self._items)

    def __setitem__(self, key: str, value: Any) -> None:
        self._items = [(name, held) for name, held in self._items
                       if name != key] + [(key, value)]

    def __repr__(self) -> str:
        return f'{type(self).__name__}({self._items!r})'


class QueryParams(MultiValueDict):
    """The query string of a request."""


class FormData(MultiValueDict):
    """A form body of a request."""
