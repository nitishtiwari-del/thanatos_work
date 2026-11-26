"""Contracts that come from running the reactive engine natively."""

import copy
import gc
import threading
import weakref

import pytest

from signified import Binding, Computed, Effect, Signal, Variable, _core, untracked
from signified.plugins import PluginManager, hookimpl


@pytest.fixture(autouse=True)
def no_hooks(monkeypatch):
    """Keep each test from leaking a registered hook object into the next."""
    monkeypatch.setattr(_core.config, "hooks", None)


def test_core_is_a_compiled_extension():
    assert _core.__file__.endswith((".so", ".pyd"))


def test_is_tracking_reports_whether_dependencies_are_recorded():
    assert _core.is_tracking() is False

    seen = []
    derived = Computed(lambda: seen.append(_core.is_tracking()) or 1)
    assert derived.value == 1

    watcher = Effect(lambda: seen.append(_core.is_tracking()))
    try:
        assert seen == [True, True]
    finally:
        watcher.dispose()

    with untracked():
        assert _core.is_tracking() is False
    assert _core.is_tracking() is False


def test_is_tracking_is_restored_after_a_failed_evaluation():
    failing = Computed(lambda: 1 / 0)
    with pytest.raises(ZeroDivisionError):
        _ = failing.value
    assert _core.is_tracking() is False


def test_registering_a_plugin_points_the_engine_at_its_hooks():
    created = []

    class Recorder:
        @hookimpl
        def created(self, *, value):
            created.append(value)

    manager = PluginManager()
    plugin = Recorder()
    assert _core.config.hooks is None

    manager.register(plugin)
    assert _core.config.hooks is manager.hook
    source = Signal(1)
    assert created == [source]

    manager.unregister(plugin)
    assert _core.config.hooks is None
    Signal(2)
    assert created == [source]


def test_observer_count_counts_dependents_and_live_subscribers():
    class Watcher:
        def update(self) -> None:
            pass

    source = Signal(1)
    assert source._observer_count() == 0

    derived = Computed(lambda: source.value * 2)
    assert derived.value == 2
    assert source._observer_count() == 1

    watcher = Watcher()
    source.subscribe(watcher)
    assert source._observer_count() == 2

    source.unsubscribe(watcher)
    del derived
    assert source._observer_count() == 0


@pytest.mark.parametrize("duplicate", [copy.copy, copy.deepcopy])
@pytest.mark.parametrize("make", [lambda: Signal(1), lambda: Computed(lambda: 1), lambda: Binding(1)])
def test_reactive_values_cannot_be_copied(make, duplicate):
    with pytest.raises(TypeError, match="cannot be copied"):
        duplicate(make())


@pytest.mark.parametrize("duplicate", [copy.copy, copy.deepcopy])
def test_effects_cannot_be_copied(duplicate):
    watcher = Effect(lambda: None)
    try:
        with pytest.raises(TypeError):
            duplicate(watcher)
    finally:
        watcher.dispose()


@pytest.mark.parametrize("base", [Signal, Computed, Binding])
@pytest.mark.parametrize("name", ["value", "update", "notify"])
def test_subclasses_cannot_override_engine_members(base, name):
    with pytest.raises(TypeError, match=f"overrides {name}"):
        type("Custom", (base,), {name: property(lambda self: None)})


def test_a_mixin_cannot_override_engine_members_either():
    class Mixin:
        def notify(self) -> None:
            pass

    with pytest.raises(TypeError, match="overrides notify"):
        type("Custom", (Mixin, Signal), {})


def test_effect_subclasses_cannot_override_update():
    with pytest.raises(TypeError, match="overrides update"):
        type("Custom", (Effect,), {"update": lambda self: None})


def test_subclasses_may_still_add_behaviour():
    class Named(Signal):
        def describe(self) -> str:
            return f"{type(self).__name__}={self.value}"

    assert Named(3).describe() == "Named=3"


def test_variable_cannot_be_instantiated_directly():
    with pytest.raises(TypeError, match="Signal, Computed or Binding"):
        Variable()


def test_a_variable_subclass_without_an_engine_class_cannot_be_instantiated():
    class Custom(Variable):
        pass

    with pytest.raises(TypeError, match="Signal, Computed or Binding"):
        Custom()


def test_uninitialized_signal_rejects_reads_and_writes_until_init_runs():
    signal = Signal.__new__(Signal)

    with pytest.raises(RuntimeError, match="__init__"):
        _ = signal.value
    with pytest.raises(RuntimeError, match="__init__"):
        signal.value = 1

    Signal.__init__(signal, 5)
    assert signal.value == 5
    signal.value = 6
    assert signal.value == 6


@pytest.mark.parametrize("make", [Signal, Binding])
def test_an_at_context_cannot_be_entered_twice(make):
    frame = make(1)
    context = frame.at(2)

    with context:
        with pytest.raises(RuntimeError, match="already active"):
            with context:
                pass

    assert frame.value == 1


def test_reading_a_computed_evaluating_on_another_thread_raises():
    entered = threading.Event()
    release = threading.Event()

    def compute():
        entered.set()
        release.wait(5)
        return 1

    derived = Computed(compute)
    worker = threading.Thread(target=lambda: derived.value)
    worker.start()
    try:
        assert entered.wait(5)
        with pytest.raises(RuntimeError, match="another thread"):
            _ = derived.value
    finally:
        release.set()
        worker.join()
    assert derived.value == 1


def test_a_cycle_on_one_thread_is_still_reported_as_a_cycle():
    binding = Binding(1)
    binding.set(Computed(lambda: binding.value + 1))

    with pytest.raises(RuntimeError, match="Cycle detected"):
        _ = binding.value


def test_concurrent_graphs_stay_consistent():
    failures = []

    def build_and_drive(offset: int) -> None:
        try:
            for _ in range(50):
                source = Signal(offset)
                doubled = Computed(lambda: source.value * 2)
                seen = []
                watcher = Effect(lambda: seen.append(doubled.value))
                for value in range(5):
                    source.value = value
                assert seen == [offset * 2, 0, 2, 4, 6, 8]
                watcher.dispose()
        except AssertionError as error:  # pragma: no cover - only on a failure
            failures.append(error)

    threads = [threading.Thread(target=build_and_drive, args=(index,)) for index in range(1, 5)]
    for thread in threads:
        thread.start()
    for thread in threads:
        thread.join()
    assert failures == []


def test_a_shared_graph_survives_concurrent_reads_and_writes():
    shared = Signal(0)
    mirror = Computed(lambda: shared.value * 3)
    failures = []

    def read() -> None:
        try:
            for _ in range(500):
                assert mirror.value % 3 == 0
        except (AssertionError, RuntimeError) as error:  # pragma: no cover
            failures.append(error)

    def write() -> None:
        for value in range(500):
            shared.value = value

    threads = [threading.Thread(target=read) for _ in range(3)]
    threads += [threading.Thread(target=write) for _ in range(3)]
    for thread in threads:
        thread.start()
    for thread in threads:
        thread.join()
    assert failures == []
    assert mirror.value == shared.value * 3


def test_reactive_cycles_are_collectable():
    # A binding's computation is a bound method of the binding itself.
    binding = Binding(Signal(1))
    reference = weakref.ref(binding)
    assert binding.value == 1

    del binding
    gc.collect()
    assert reference() is None
