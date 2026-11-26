"""Typed interface of the native reactive engine.

The implementation lives in the Rust crate under `rust/` and is compiled into
`signified._core`. Only `signified`'s own modules should use these names; the
public API is re-exported from `signified`.
"""

from contextlib import AbstractContextManager
from typing import Any, Callable, Generic, Self, TypeVar

_T = TypeVar("_T")

class Config:
    """Settings the engine consults on every reactive operation."""

    hooks: Any | None
    """Object whose `read`/`created`/`updated`/`named` attributes are called
    with the reactive value as the `value` keyword, or `None` for no hooks."""
    migration_warnings: bool
    """Whether `signified.migration` diagnostics are enabled."""

config: Config

def is_tracking() -> bool:
    """Whether a computed value or effect is currently recording dependencies."""

def untracked() -> AbstractContextManager[None]:
    """Read without subscribing the enclosing computation or effect."""

def batch() -> AbstractContextManager[None]:
    """Defer effects until the outermost synchronous batch exits."""

def _has_changed(previous: Any, current: Any) -> bool:
    """Whether a stored value was replaced by a different one."""

def _coerce_to_bool(value: Any) -> bool:
    """Convert a value to `bool`, falling back to `value.all()` when ambiguous."""

def _global_version() -> int:
    """The current reactive version clock."""

def _binding_at(binding: Any, holder: Any, temporary: Any) -> AbstractContextManager[None]:
    """Build the context manager returned by `Binding.at(...)`."""

class _ComputedState:
    """Read-only view of a computed value's internal engine state."""

    @property
    def _deps(self) -> tuple[Variable[Any], ...]: ...
    @property
    def _state(self) -> int: ...
    @property
    def _error(self) -> BaseException | None: ...
    @property
    def _notified(self) -> bool: ...
    @property
    def _is_computing(self) -> bool: ...

class Variable(Generic[_T]):
    """Base class of every reactive value."""

    def subscribe(self, observer: Any) -> None: ...
    def unsubscribe(self, observer: Any) -> None: ...
    def notify(self) -> None: ...
    def with_name(self, name: str) -> Self: ...
    def _observer_count(self) -> int: ...
    @property
    def _value(self) -> _T: ...
    @property
    def _version(self) -> int: ...
    _name: str
    _equal: Callable[[_T, _T], bool] | None

class Signal(Variable[_T]):
    """Engine half of `signified.Signal`."""

    @property
    def value(self) -> _T: ...
    @value.setter
    def value(self, value: _T) -> None: ...
    def update(self) -> None: ...
    def invalidate(self) -> None: ...
    def at(self, value: _T) -> AbstractContextManager[None]: ...
    def _initialize(self, value: _T, equal: Callable[[_T, _T], bool] | None = None) -> None: ...

class Computed(Variable[_T]):
    """Engine half of `signified.Computed`.

    `value` is read-only here. The engine accepts an assignment only for a
    binding, which declares the setter itself.
    """

    @property
    def value(self) -> _T: ...
    def update(self) -> None: ...
    def invalidate(self) -> None: ...
    @property
    def _impl(self) -> _ComputedState: ...
    @property
    def _compute_fn(self) -> Callable[[], _T]: ...
    def _initialize(
        self,
        compute: Callable[[], _T],
        equal: Callable[[_T, _T], bool] | None = None,
        binding: bool = False,
    ) -> None: ...

class Effect:
    """Engine half of `signified.Effect`."""

    def update(self) -> None: ...
    def dispose(self) -> None: ...
    @property
    def _active(self) -> bool: ...
    @property
    def _deps(self) -> tuple[Variable[Any], ...]: ...
    def _initialize(self, callback: Callable[[], None]) -> None: ...
