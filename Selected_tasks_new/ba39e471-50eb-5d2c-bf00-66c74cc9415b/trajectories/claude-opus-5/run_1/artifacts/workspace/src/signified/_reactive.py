"""Reactive value classes for :mod:`signified`.

The reactive engine itself — value storage, change detection, dependency
tracking, invalidation, notification, and effect scheduling — lives in the
native extension module `signified._core`. The classes here present the
public, fully typed API and delegate the reactive work to it.

Because the engine reads values and sends notifications natively, a subclass
must not replace `value`, `update`, or `notify` (or, for an effect, `update`).
Such a subclass raises `TypeError` when it is created.
"""

from __future__ import annotations

from contextlib import AbstractContextManager
from typing import TYPE_CHECKING, Any, Callable, Self, TypeGuard, TypeVar, cast, overload

from . import _core
from ._mixin import _ReactiveMixIn
from ._types import HasValue, ReactiveValue

__all__ = ["Variable", "Signal", "Computed", "Binding", "Effect"]


# `Signal.__setattr__` is a Python-level method, so it costs a call on every
# assignment to a Signal. Internal writes bypass it.
_setattr = object.__setattr__

# Change detection, exposed for tests and for callers that need the same rule.
_has_changed = _core._has_changed
_coerce_to_bool = _core._coerce_to_bool


@overload
def is_reactive[T](obj: HasValue[T]) -> TypeGuard[ReactiveValue[T]]: ...


@overload
def is_reactive[T, U](obj: HasValue[T] | HasValue[U]) -> TypeGuard[ReactiveValue[T] | ReactiveValue[U]]: ...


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


def untracked() -> AbstractContextManager[None]:
    """Read without subscribing the enclosing computation or effect.

    Nested computations still collect their own dependencies. Reads return
    current values and retain normal hooks and errors. Synchronous, single-
    thread use only; this context must not span await.
    """
    return _core.untracked()


# Members the engine implements natively, which a subclass must not replace.
_ENGINE_MEMBERS = ("value", "update", "notify")
_EFFECT_ENGINE_MEMBERS = ("update",)

# Classes that are part of the engine, and are therefore allowed to define
# those members.
_ENGINE_CLASSES: frozenset[type] = frozenset(
    {object, _ReactiveMixIn, _core.Variable, _core.Signal, _core.Computed, _core.Effect}
)


def _reject_engine_overrides(cls: type, names: tuple[str, ...]) -> None:
    """Raise `TypeError` if `cls` or one of its mixins replaces an engine member."""
    for klass in cls.__mro__:
        if klass in _ENGINE_CLASSES:
            continue
        for name in names:
            if name in klass.__dict__:
                raise TypeError(
                    f"{cls.__name__} overrides {name}, which the signified engine implements "
                    "natively. Subscribe to the reactive value instead of replacing it."
                )


class Variable[T](_core.Variable[T], _ReactiveMixIn[T]):
    """Base class for reactive values.

    [Signal][signified.Signal], [Computed][signified.Computed], and
    [Binding][signified.Binding] extend this class. *You should use them directly.*

    Variable is only exposed for type hinting or subclassing purposes.
    Instantiating it, or a subclass of it that is not one of those three
    reactive classes, raises `TypeError`.
    """

    __slots__ = ()

    def __init_subclass__(cls, **kwargs: Any) -> None:
        """Reject subclasses that replace a natively implemented member."""
        super().__init_subclass__(**kwargs)
        _reject_engine_overrides(cls, _ENGINE_MEMBERS)

    def __repr__(self) -> str:
        """Represent the object in a way that shows the inner value."""
        return f"<{self.value!r}>"

    def _ipython_display_(self) -> None:
        # IPython calls this hook itself, so IPython is importable whenever it runs.
        from IPython.display import display  # pyright: ignore[reportMissingImports]

        from ._ipython import IPythonObserver

        handle = display(self.value, display_id=True)
        assert handle is not None
        IPythonObserver(self, handle)

    def with_name(self, name: str) -> Self:
        """Assign a human-readable name to this reactive value.

        The name is used by plugins (e.g. for debugging or tracing) and appears
        in formatted output. It does not affect the value or reactivity.

        Args:
            name: A label for this value.

        Returns:
            `self`, to allow method chaining.
        """
        super().with_name(name)
        return self

    def __format__(self, format_spec: str) -> str:
        """Format the variable with custom display options.

        Format options:
        :n  - just the name (or type+id if unnamed)
        :d  - full debug info
        empty - just the value in brackets (default)
        """
        if not format_spec:  # Default - just show value in brackets
            return f"<{self.value}>"
        if format_spec == "n":  # Name only
            return self._name if self._name else f"{type(self).__name__}(id={id(self)})"
        if format_spec == "d":  # Debug
            name_part = f"name='{self._name}', " if self._name else ""
            return f"{type(self).__name__}({name_part}value={self.value!r}, id={id(self)})"
        return super().__format__(format_spec)  # Handles other format specs


class Signal[T](_core.Signal[T], Variable[T]):
    """Mutable state.

    `Signal` stores a value and notifies observers when that value changes.
    The `value` property is read/write:

    - reading `value` returns the exact stored value
    - assigning `value` updates the stored value and notifies observers if it changed


    Args:
        value: Value to wrap.
        equal: Optional `equal(previous, new) -> bool`. When it returns `True`,
            an assignment counts as unchanged: the previous object is kept and
            observers are not notified. See also
            [rx.with_equal][signified._mixin._ReactiveNamespace.with_equal].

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
    _WARN_ON_VALUE = True

    def __init__(self, value: T, *, equal: Callable[[T, T], bool] | None = None) -> None:
        """Store `value` and install the optional custom equality."""
        self._initialize(value, equal)

    def __setattr__(self, name: str, value: Any) -> None:
        """Forward a public attribute write to the wrapped object and notify.

        Private names and `Signal`'s own attributes (such as `value`) are
        assigned on the wrapper. Any other name must already exist on the
        wrapped object; the write is applied there and observers are notified,
        exactly like `signal[key] = value`. Unknown names raise `AttributeError`
        instead of silently creating an attribute on the wrapper.

        Only `Signal` forwards writes, because only a `Signal` owns its value.
        A [Computed][signified.Computed] holds a cache that the next refresh
        replaces, so writing through it would mutate state it does not own.

        Args:
            name: The attribute name to assign.
            value: The value to assign.

        Raises:
            AttributeError: If the wrapped object has no attribute `name`.

        Example:
            ```py
            >>> class Person:
            ...     def __init__(self, name: str):
            ...         self.name = name
            ...     def greet(self) -> str:
            ...         return f"Hi, I'm {self.name}!"
            >>> s = Signal(Person("Alice"))
            >>> result = s.greet()
            >>> result.value
            "Hi, I'm Alice!"
            >>> s.name = "Bob"
            >>> result.value
            "Hi, I'm Bob!"

            ```
        """
        # Names defined on the wrapper's class (including subclasses) stay on
        # the wrapper; `value` reaches its property setter this way.
        if name == "value" or name[:1] == "_" or hasattr(type(self), name):
            _setattr(self, name, value)
            return
        wrapped = self._value
        if not hasattr(wrapped, name):
            raise AttributeError(f"'{type(wrapped).__name__}' object has no attribute '{name}'")
        setattr(wrapped, name, value)
        self.update()

    def __setitem__(self, key: Any, value: Any) -> None:
        """Set an item on the wrapped `list` or `dict` and notify observers.

        Assigning through the `Signal` rather than through `signal.value` is
        what notifies dependents: in-place mutation of the wrapped object is not
        observed on its own. Only `Signal` forwards item assignment, because
        only a `Signal` owns its value; a [Computed][signified.Computed] holds
        a cache that the next refresh replaces.

        Args:
            key: The key to change.
            value: The value to set it to.

        Raises:
            TypeError: If the wrapped value is not a `list` or `dict`.

        Example:
            ```py
            >>> s = Signal([1, 2, 3])
            >>> result = computed(sum)(s)
            >>> result.value
            6
            >>> s[1] = 4
            >>> result.value
            8

            ```
        """
        wrapped = self._value
        if not isinstance(wrapped, (list, dict)):
            raise TypeError(f"'{type(wrapped).__name__}' object does not support item assignment")
        wrapped[key] = value
        self.update()

    def __delitem__(self, key: Any) -> None:
        """Delete an item from the wrapped `list` or `dict` and notify observers.

        The mirror of [__setitem__][signified.Signal.__setitem__], and subject to
        the same rule: deleting through the `Signal` is what notifies dependents,
        and only a `Signal` forwards item deletion.

        Args:
            key: The key to delete.

        Raises:
            TypeError: If the wrapped value is not a `list` or `dict`.

        Example:
            ```py
            >>> s = Signal([1, 2, 3])
            >>> result = computed(sum)(s)
            >>> result.value
            6
            >>> del s[1]
            >>> result.value
            4

            ```
        """
        wrapped = self._value
        if not isinstance(wrapped, (list, dict)):
            raise TypeError(f"'{type(wrapped).__name__}' object does not support item deletion")
        del wrapped[key]
        self.update()

    def at(self, value: T) -> AbstractContextManager[None]:
        """Temporarily set the signal to a given value within a context.

        Restores the previous value when the context exits, even if an exception
        is raised.

        The previous version is restored along with the previous value, so a
        dependent that was not read inside the context is not left needing a
        recompute. Dependents read inside the context recompute as usual. If
        the signal is written inside the context, the restore falls back to a
        plain assignment of the previous value.

        Entering the returned context more than once raises `RuntimeError`.

        Args:
            value: The temporary value.

        Example:
            ```py
            >>> s = Signal(1)
            >>> with s.at(99):
            ...     print(s.value)
            99
            >>> s.value
            1

            ```
        """
        return super().at(value)


class _BindingSource[T](Signal[ReactiveValue[T]]):
    """Internal source selection; storing reactive objects here is intentional."""

    __slots__ = ()
    _WARN_ON_VALUE = False


# We intentionally use a `TypeVar` here rather than PEP 695 syntax to ensure
# that Computed[T] is explicitly invariant.
#
# With inferred variance (PEP 695), internal refactors can make `Computed`
# covariant in the type checker. That, in turn, causes several operator
# overloads on `_ReactiveMixIn` to be flagged as overlapping. Keeping variance
# explicit here avoids these subtle, brittle regressions.
T = TypeVar("T")


class Computed(_core.Computed[T], Variable[T]):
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
            an exception from `f`. See also
            [rx.with_equal][signified._mixin._ReactiveNamespace.with_equal].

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
        """Store the computation and install the optional custom equality."""
        self._initialize(f, equal, False)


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

    __slots__ = ("_owned", "_holder")

    if TYPE_CHECKING:
        # The engine owns this descriptor: reading resolves the current source,
        # and assigning calls `set`. Only its type is declared here, so the
        # native implementation stays in place at runtime.
        @property
        def value(self) -> T: ...
        @value.setter
        def value(self, source: HasValue[T]) -> None: ...

    def __init__(self, source: T | ReactiveValue[T]) -> None:
        """Follow a reactive `source`, or a private `Signal` holding a plain value."""
        self._owned: Signal[T] | None
        if is_reactive(source):
            self._owned = None
        else:
            source = self._owned = Signal(cast(T, source))
        self._holder: Signal[ReactiveValue[T]] = _BindingSource(cast(ReactiveValue[T], source))
        self._initialize(self._read_source, None, True)

    def _read_source(self) -> T:
        return self._holder.value.value

    @property
    def source(self) -> ReactiveValue[T]:
        """Return the exact current source without resolving it."""
        return self._holder._value

    def _select_source(self, source: ReactiveValue[T]) -> Self:
        """Follow `source`, including its future value changes."""
        if source is self:
            raise ValueError("A Binding cannot use itself as its source")
        # Sources compare by identity, so re-selecting the current source is a no-op.
        self._holder.value = source
        return self

    def set(self, source: HasValue[T]) -> Self:
        """Select a plain value or follow a reactive source."""
        if is_reactive(source):
            return self._select_source(source)

        value = cast(T, source)
        owned = self._owned
        if owned is None:
            owned = Signal(value)
            self._owned = owned
        else:
            owned.value = value

        return self._select_source(owned)

    def derive(self, build: Callable[[ReactiveValue[T]], ReactiveValue[T]]) -> Self:
        """Build and select a source from the exact pre-rebind source.

        Capturing the old source prevents the common cycle created by building
        a new computation from the `Binding` that will receive that computation.
        """
        previous = self.source
        next_source = build(previous)
        if not is_reactive(next_source):
            raise TypeError("derive() must return a Signal, Computed, or Binding")
        return self.set(next_source)

    def at(self, value: T) -> AbstractContextManager[None]:
        """Temporarily follow a private `Signal` holding `value`.

        The previous source is restored when the context exits, even if an
        exception is raised. Like [Signal.at][signified.Signal.at], a dependent
        that did not read the binding inside the context is not left needing a
        recompute. Entering the returned context more than once raises
        `RuntimeError`.

        Args:
            value: The temporary plain value.
        """
        if is_reactive(value):
            raise TypeError("at() requires a plain value. Use set(source) for a reactive source.")
        return _core._binding_at(self, self._holder, Signal(value))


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

    def __init_subclass__(cls, **kwargs: Any) -> None:
        """Reject subclasses that replace a natively implemented member."""
        super().__init_subclass__(**kwargs)
        _reject_engine_overrides(cls, _EFFECT_ENGINE_MEMBERS)

    def __init__(self, fn: Callable[[], None]) -> None:
        """Store the callback and schedule its first run."""
        self._initialize(fn)
