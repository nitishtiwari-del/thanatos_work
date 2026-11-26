"""The public reactive classes, on top of the native engine.

The engine itself lives in the :mod:`signified._core` extension: it stores each
value's state, tracks dependencies, invalidates dependents and schedules
effects. This module defines the classes users see, which are thin subclasses of
the extension's classes: they initialize engine state in ``__init__`` and
inherit every reactive operation from it.
"""

from __future__ import annotations

from typing import Any, Callable, TypeGuard, TypeVar, overload

from . import _core
from ._types import HasValue, ReactiveValue

__all__ = ["Variable", "Signal", "Computed", "Binding", "Effect", "unref"]

_IS_REACTIVE = True
"""Marker the engine and [is_reactive][signified.is_reactive] read on the class."""


def is_reactive(obj: object) -> bool:
    """Return whether an object is a signified reactive wrapper.

    This guard narrows a plain-or-reactive [HasValue][signified.HasValue] to
    [ReactiveValue][signified.ReactiveValue] in the true branch without reading
    the wrapped value or creating a dependency.

    Args:
        obj: Value to inspect.

    Returns:
        `True` for a [Signal][signified.Signal], [Computed][signified.Computed],
        or [Binding][signified.Binding].
    """
    return getattr(type(obj), "_IS_REACTIVE", False)


def _has_changed(previous: Any, current: Any) -> bool:
    """Whether two values count as a change: see [Signal.value][signified.Signal.value].

    Exact built-in scalars compare by value; other objects by identity. Equal
    values retain the previous stored object. No user equality methods or array
    comparisons are invoked implicitly.
    """
    return _core.has_changed(previous, current)


def _coerce_to_bool(value: Any) -> bool:
    """Convert a value to bool, including ambiguous array-like values.

    Some array/series-style objects raise ``ValueError`` when coerced with
    ``bool(...)``. For those, fall back to ``value.all()`` semantics so partial
    matches are treated as unequal in comparison contexts.
    """
    return _core.coerce_to_bool(value)


class Variable[T](_core.Variable):
    """Abstract base class for reactive values.

    [Signal][signified.Signal], [Computed][signified.Computed], and
    [Binding][signified.Binding] extend this class. *You should use them directly.*

    Variable is only exposed for type hinting or subclassing purposes.
    """

    __slots__ = ()

    _IS_REACTIVE = _IS_REACTIVE

    def __init__(self, *args: object, **kwargs: object) -> None:
        """Refuse to construct a value that is not a Signal, Computed or Binding.

        The engine implements the reactive behaviour of its subclasses natively,
        so a class that reaches this constructor has none of it.
        """
        raise TypeError(
            f"{type(self).__name__} cannot be instantiated; use Signal, Computed or Binding"
        )


class Signal[T](Variable[T]):
    """Mutable state.

    `Signal` stores a value and notifies observers when that value changes.
    The `value` property is read/write:

    - reading `value` returns the exact stored value
    - assigning `value` updates the stored value and notifies observers if it changed

    Args:
        value: Value to wrap.
        equal: Optional `equal(previous, new) -> bool`. When it returns `True`,
            an assignment counts as unchanged: the previous object is kept and
            observers are not notified.

    Example:
        ```py
        >>> count = Signal(1)
        >>> doubled = count * 2
        >>> doubled.value
        2
        >>> count.value = 3
        >>> doubled.value
        6

        ```
    """

    __slots__ = ()

    def __init__(self, value: T, *, equal: Callable[[T, T], bool] | None = None) -> None:
        """Store `value` and register with the engine as a signal."""
        _core.init_signal(self, value, equal)


# An explicitly invariant TypeVar rather than PEP 695 syntax keeps `Computed[T]`
# invariant, so the operator result types cannot silently turn covariant.
T = TypeVar("T")


class Computed(Variable[T]):
    """Reactive value derived from a computation.

    `Computed` lazily re-runs its function and updates its value whenever a
    dependency changes. Dependencies are inferred automatically from which
    reactive values are read during evaluation.

    In most cases `Computed` instances should be created implicitly by using
    overloaded operators or the [computed][signified.computed] decorator rather
    than directly using the `Computed` class.

    Unlike [Signal][signified.Signal], `Computed.value` is read-only.
    Ordinary exceptions are cached like values and re-raised on reads until a
    dependency changes or `invalidate()` forces another evaluation.

    Args:
        f: Zero-argument function used to compute the current value.
        equal: Optional `equal(previous, current) -> bool`. When it returns
            `True`, a recomputed value counts as unchanged: the previous object
            is kept and dependents are not invalidated. By default, built-in
            scalars compare by value and other objects by identity. Reads inside
            `equal` are not tracked, and an exception it raises is cached like
            an exception from `f`.

    Example:
        ```py
        >>> count = Signal(2)
        >>> squared = Computed(lambda: count.value ** 2)
        >>> squared.value
        4
        >>> count.value = 5
        >>> squared.value
        25

        ```

        With `equal`, a new but equal result keeps dependents clean:

        ```py
        >>> count = Signal(2)
        >>> parity = Computed(lambda: [count.value % 2], equal=lambda a, b: a == b)
        >>> first = parity.value
        >>> count.value = 4
        >>> parity.value is first
        True

        ```
    """

    __slots__ = ()

    def __init__(self, f: Callable[[], T], *, equal: Callable[[T, T], bool] | None = None) -> None:
        """Store `f` and register with the engine as a computed value."""
        _core.init_computed(self, f, equal)


class Binding(Computed[T]):
    """A stable reactive handle whose current source can be replaced.

    Use a `Binding` when an object must keep the same public reactive identity
    while changing which `Signal`, `Computed`, or `Binding` supplies its value.
    Assigning a reactive object follows it, while assigning a plain value
    selects a private `Signal`.

    A `Binding` is an ordinary `Computed` over a `Signal` that holds the
    current source: it reads that signal, then reads the source's value.
    Rebinding therefore follows the normal contract. The switch invalidates
    the binding, and dependents recompute only if the resolved value changed
    under the usual equality policy.

    Args:
        source: A reactive source to follow, or an initial plain value managed
            by a private `Signal`.
    """

    __slots__ = ()

    def __init__(self, source: T | ReactiveValue[T]) -> None:
        """Follow `source`, or a private signal holding a plain value."""
        _core.init_binding(self, source)

    @property
    def source(self) -> ReactiveValue[T]:
        """Return the exact current source without resolving it."""
        return _core.binding_source(self)  # type: ignore[no-any-return]

    def set(self, source: HasValue[T]) -> "Binding[T]":
        """Select a plain value or follow a reactive source."""
        _core.binding_set(self, source)
        return self

    def derive(self, build: Callable[[ReactiveValue[T]], ReactiveValue[T]]) -> "Binding[T]":
        """Build and select a source from the exact pre-rebind source.

        Capturing the old source prevents the common cycle created by building
        a new computation from the `Binding` that will receive that computation.
        """
        _core.binding_derive(self, build)
        return self


class Effect(_core.Effect):
    """Run a function (for its side effects) and re-run it whenever its reactive dependencies change.

    Any reactive value read inside `fn` — via `.value` or [unref][signified.unref] — is
    automatically tracked as a dependency. The function runs once immediately on
    construction (or at batch exit), then again when dependencies change.
    Pending notifications coalesce; cascading writes may cause further runs.
    If computed dependencies refresh to unchanged outcomes, the callback is
    skipped. A new failed evaluation and recovery both count as changes.

    Warning:
        Dependencies are tracked dynamically on each run. Only values that are read on the branch executed in the last run are tracked.

        This means that if a reactive value within the function is not read, then updates to that value will not trigger the effect.

        For example: in `Effect(lambda: x.value if y.value else z.value)`, if `y.value` was truthy then only `x` and `y` will be tracked.

    The effect stays active as long as you hold a reference to this object.
    Call [Effect.dispose][signified.Effect.dispose] to stop it explicitly.

    Warning:
        The `Effect` instance **must be assigned to a variable**. If the result
        is discarded, it is immediately eligible for garbage collection and the
        effect will silently stop running:

        ```python
        Effect(lambda: print(s.value))   # GC'd immediately — never re-runs!
        e = Effect(lambda: print(s.value))  # kept alive — runs on every change
        ```

    Args:
        fn: Zero-argument callable run for its side effects.

    Example:
        ```py
        >>> seen = []
        >>> s = Signal(1)
        >>> e = Effect(lambda: seen.append(s.value))
        >>> seen
        [1]
        >>> s.value = 2
        >>> s.value = 3
        >>> seen
        [1, 2, 3]
        >>> e.dispose()
        >>> s.value = 99
        >>> seen
        [1, 2, 3]

        ```
    """

    __slots__ = ()

    def __init__(self, fn: Callable[[], None]) -> None:
        """Store `fn` and schedule the first run."""
        _core.init_effect(self, fn)


def batch() -> _core.BatchBlock:
    """Defer effects until the outermost synchronous batch exits.

    Writes are immediate and computed reads remain current. Newly created
    effects are deferred too. Nested batches combine; cascading writes may run
    an effect more than once. This is not a transaction: errors do not roll back
    writes, and ordinary reads can see intermediate state.

    One failing effect raises its exception directly; several are raised as an
    ExceptionGroup. A body exception alone is re-raised unchanged; simultaneous
    body and flush failures are grouped together.

    Example:
        ```py
        >>> s = Signal(1)
        >>> seen = []
        >>> _ = Effect(lambda: seen.append(s.value))
        >>> with batch():
        ...     s.value = 2
        ...     s.value = 3
        >>> seen
        [1, 3]

        ```
    """
    return _core.batch()


def untracked() -> _core.UntrackedBlock:
    """Read without subscribing the enclosing computation or effect.

    Nested computations still collect their own dependencies. Reads return
    current values and retain normal hooks and errors. Synchronous, single-
    thread use only; this context must not span await.

    Example:
        ```py
        >>> a = Signal(1)
        >>> b = Signal(10)
        >>> def add():
        ...     with untracked():
        ...         left = unref(a)
        ...     return left + unref(b)
        >>> c = Computed(add)
        >>> c.value
        11
        >>> a.value = 100
        >>> c.value  # `a` was read untracked, so nothing recomputes
        11
        >>> b.value = 20
        >>> c.value
        120

        ```
    """
    return _core.untracked()


# The public classes are what the engine constructs reactive results through,
# so operator results are the same classes the user sees.
_core.set_classes(Signal, Computed, Effect)


@overload
def unref[T](value: HasValue[T]) -> T: ...


@overload
def unref[T, U](value: HasValue[T] | HasValue[U]) -> T | U: ...


def unref(value: Any) -> Any:
    """Unwrap exactly one reactive boundary.

    When called inside a [Computed][signified.Computed] or [Effect][signified.Effect]
    evaluation, the reactive registers as a dependency — equivalent to reading
    `.value` directly.

    Args:
        value: Plain value or reactive value.

    Returns:
        The value inside one reactive wrapper, or the original plain value.

    Example:
        ```py
        >>> source = Signal(5)
        >>> unref(source)
        5

        ```
    """
    if not is_reactive(value):
        return value
    return value.value  # type: ignore[no-any-return]
