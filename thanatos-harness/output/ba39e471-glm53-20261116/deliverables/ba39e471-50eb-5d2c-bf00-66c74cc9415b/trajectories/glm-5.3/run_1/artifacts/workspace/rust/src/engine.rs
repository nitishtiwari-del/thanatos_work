//! The reactive engine: dependency tracking, invalidation, notification waves,
//! and the evaluation of computed values.
//!
//! Every function takes an explicit handle to the object it works on and
//! scopes its interior-mutability borrows so that no borrow is held across a
//! call back into Python. That is what keeps re-entrant evaluation safe: a
//! computation may read the node being refreshed, and that read either sees
//! consistent state or reports a cycle.

use std::thread;

use pyo3::exceptions::{PyRuntimeError, PyTypeError, PyValueError};
use pyo3::prelude::*;
use pyo3::types::{PyAny, PyBool, PyBytes, PyComplex, PyFloat, PyInt, PyNone, PyString, PyWeakrefReference};
use pyo3::PyTypeInfo;

use crate::classes::{Effect, Variable};
use crate::sched::{self, Consumer};
use crate::state::{CalcState, DepState, Kind, NodeInner, Obj};

// ---------------------------------------------------------------------------
// Object helpers
// ---------------------------------------------------------------------------

/// Identity of an object, matching what Python's `id()` returns.
pub fn object_id(obj: &Bound<'_, PyAny>) -> usize {
    obj.as_ptr() as usize
}

/// The name of an object's type, for error messages that name a class.
pub fn type_name(obj: &Bound<'_, PyAny>, fallback: &str) -> String {
    obj.get_type()
        .name()
        .ok()
        .and_then(|name| name.to_str().ok().map(str::to_string))
        .unwrap_or_else(|| fallback.to_string())
}

/// Borrow the engine state of a reactive value, or `None` for anything else.
pub fn node_ref<'py>(obj: &Bound<'py, PyAny>) -> Option<pyo3::PyRef<'py, Variable>> {
    obj.extract::<pyo3::PyRef<'py, Variable>>().ok()
}

/// Borrow the engine state of an effect, or `None` for anything else.
pub fn effect_ref<'py>(obj: &Bound<'py, PyAny>) -> Option<pyo3::PyRef<'py, Effect>> {
    obj.extract::<pyo3::PyRef<'py, Effect>>().ok()
}

/// The state of a reactive value, reporting what went wrong when it is not one.
pub fn node_of<'py>(obj: &Bound<'py, PyAny>) -> PyResult<pyo3::PyRef<'py, Variable>> {
    node_ref(obj).ok_or_else(|| {
        PyTypeError::new_err(format!(
            "expected a reactive value, got {}",
            type_name(obj, "?")
        ))
    })
}

/// Version of a reactive value, or `None` for anything else.
fn node_version(obj: &Obj, py: Python<'_>) -> Option<u64> {
    obj.bind(py)
        .extract::<pyo3::PyRef<'_, Variable>>()
        .ok()
        .map(|node| node.state.lock().common.version)
}

/// Whether a computed value was invalidated after it was last read.
fn node_notified(obj: &Obj, py: Python<'_>) -> Option<bool> {
    obj.bind(py)
        .extract::<pyo3::PyRef<'_, Variable>>()
        .ok()
        .map(|node| {
            let inner = node.state.lock();
            inner.kind.map(Kind::is_computed).unwrap_or(false) && inner.computed.notified
        })
}

/// Whether an object takes part in reactivity.
///
/// Everything the engine defines reports `_IS_REACTIVE`, and so may an
/// entirely user-defined object.
pub fn is_reactive(obj: &Bound<'_, PyAny>) -> bool {
    if obj.is_instance_of::<Variable>() {
        return true;
    }
    obj.get_type()
        .getattr("_IS_REACTIVE")
        .map(|flag| flag.is_truthy().unwrap_or(false))
        .unwrap_or(false)
}

// ---------------------------------------------------------------------------
// Value change detection
// ---------------------------------------------------------------------------

/// Whether `previous` and `current` are meaningfully different.
///
/// Builtin scalar types compare by value; anything else has to be a different
/// object to count as a change.
pub fn has_changed(py: Python<'_>, previous: &Bound<'_, PyAny>, current: &Bound<'_, PyAny>) -> bool {
    if previous.is(current) {
        return false;
    }
    let previous_type = previous.get_type();
    if !previous_type.is(&current.get_type()) {
        return true;
    }
    if previous_type.is(&PyFloat::type_object(py)) {
        let (Some(previous), Some(current)) = (
            previous.extract::<f64>().ok(),
            current.extract::<f64>().ok(),
        ) else {
            return true;
        };
        return previous != current && !(previous.is_nan() && current.is_nan());
    }
    let comparable = previous_type.is(&PyInt::type_object(py))
        || previous_type.is(&PyBool::type_object(py))
        || previous_type.is(&PyString::type_object(py))
        || previous_type.is(&PyBytes::type_object(py))
        || previous_type.is(&PyComplex::type_object(py))
        || previous_type.is(&PyNone::type_object(py));
    if comparable {
        return !previous.eq(current).unwrap_or(true);
    }
    true
}

/// Whether a stored value is readable as a plain Python object.
fn stored(inner: &NodeInner) -> Option<Obj> {
    inner.common.value.clone()
}

/// Invoke a custom `equal` callback without recording dependencies for it.
///
/// Errors propagate to the caller, which decides whether to cache them; a
/// block left open inside the callback is reported so tracking can be rewound.
pub fn call_equal(equal: &Bound<'_, PyAny>, previous: &Bound<'_, PyAny>, current: &Bound<'_, PyAny>) -> PyResult<bool> {
    let token = sched::open_untracked();
    let result = equal.call1((previous, current));
    let closed = sched::close_untracked(token);
    match closed {
        Ok(0) => {}
        Ok(_) => return Err(sched::untracked_error()),
        Err(()) => return Err(sched::unbalanced_untracked_error()),
    }
    Ok(result?.extract::<bool>()?)
}

// ---------------------------------------------------------------------------
// Dependency tracking
// ---------------------------------------------------------------------------

/// Record that a consumer read `producer`, so the read is replayed as a
/// dependency edge when the consumer commits.
pub fn track_read(py: Python<'_>, producer: &Bound<'_, PyAny>) -> PyResult<()> {
    let Some(consumer) = sched::tracking_consumer() else {
        return Ok(());
    };
    let producer_obj: Obj = producer.clone().unbind();
    if consumer.is_same(&producer_obj) {
        return Ok(());
    }
    let version = node_version(&producer_obj, py).unwrap_or(0);
    match consumer {
        Consumer::Node(obj) => {
            if let Some(node) = node_ref(obj.bind(py)) {
                node.state.lock().computed.deps.register(producer_obj, version);
            }
        }
        Consumer::Effect(obj) => {
            if let Some(effect) = effect_ref(obj.bind(py)) {
                effect.state.lock().deps.register(producer_obj, version);
            }
        }
    }
    Ok(())
}

/// Subscribe `consumer` to every producer it read during its last refresh, and
/// drop the edges to producers it no longer reads.
///
/// Runs after successful and failed runs alike, so a consumer always depends on
/// exactly what its last run read before returning or raising.
pub fn commit_refresh(py: Python<'_>, consumer: &Bound<'_, PyAny>, deps: &mut DepState) -> PyResult<()> {
    let token = deps.token;
    let mut kept = Vec::with_capacity(deps.links.len());
    let mut result = Ok(());
    for mut link in deps.links.drain(..) {
        if link.seen_token == token {
            if !link.active {
                // This dependency was already read. Subscribing must not
                // evaluate it again if the consumer's callback mutated it.
                result = result.and(add_observer(py, &link.dep, consumer));
                link.active = true;
            }
            link.version = link.read_version;
            kept.push(link);
        } else if link.active {
            remove_observer(py, &link.dep, consumer);
        }
    }
    deps.links = kept;
    result
}

/// Drop every dependency edge of `consumer`, unsubscribing from its producers.
pub fn clear_dependencies(py: Python<'_>, consumer: &Bound<'_, PyAny>, deps: &mut DepState) {
    for link in deps.links.drain(..) {
        if link.active {
            remove_observer(py, &link.dep, consumer);
        }
    }
}

/// The dependency edges of a consumer, as `(producer, version when read)`.
///
/// Taking a snapshot releases the consumer's state before any of the edges is
/// examined, which is what makes the version checks safe to run while user
/// code may be evaluating.
pub fn snapshot_links(py: Python<'_>, deps: &DepState) -> Vec<(Obj, u64)> {
    deps.links
        .iter()
        .map(|link| (link.dep.clone_ref(py), link.version))
        .collect()
}

/// Whether any producer a consumer depends on changed since its last refresh.
///
/// Computed producers are brought up to date first; that is the only thing
/// here which can evaluate user code, so the state borrow is released before
/// doing it.
pub fn dependencies_changed(py: Python<'_>, links: &[(Obj, u64)]) -> PyResult<bool> {
    for (dep, link_version) in links {
        let dep_bound = dep.bind(py);
        if let Some(node) = node_ref(dep_bound) {
            let kind = node.state.lock().kind_or_err()?;
            if kind.is_computed() {
                ensure_uptodate(py, dep_bound)?;
            }
        }
        if let Some(version) = node_version(dep, py) {
            if version != *link_version {
                return Ok(true);
            }
        }
    }
    Ok(false)
}

/// Whether a producer changed after the refresh that read it, without
/// evaluating any user code.
pub fn invalidated_since_read(py: Python<'_>, links: &[(Obj, u64)]) -> bool {
    links.iter().any(|(dep, link_version)| {
        node_version(dep, py).is_some_and(|version| version != *link_version)
            || node_notified(dep, py).unwrap_or(false)
    })
}

// ---------------------------------------------------------------------------
// Observers
// ---------------------------------------------------------------------------

/// Subscribe `observer` to a producer.
///
/// A computed producer is brought up to date first, so a subscription to it
/// starts from its current outcome and never misses a later change.
pub fn subscribe(py: Python<'_>, producer: &Bound<'_, PyAny>, observer: &Bound<'_, PyAny>) -> PyResult<()> {
    let is_computed = node_ref(producer)
        .map(|node| {
            let inner = node.state.lock();
            inner.kind.map(Kind::is_computed).unwrap_or(false)
        })
        .unwrap_or(false);
    if is_computed {
        ensure_uptodate(py, producer)?;
    }
    add_observer(py, &producer.clone().unbind(), observer)
}

/// Add `observer` to a producer's observer list.
///
/// The producer holds the observer weakly, so an observer nothing else
/// references is garbage collected and stops being notified. Adding an
/// observer that is already subscribed is a no-op, so a consumer that both
/// depends on and subscribes to the same producer is notified once.
fn add_observer(py: Python<'_>, producer: &Obj, observer: &Bound<'_, PyAny>) -> PyResult<()> {
    let node = node_ref(producer.bind(py)).ok_or_else(|| {
        PyTypeError::new_err(format!(
            "cannot subscribe to {}",
            type_name(producer.bind(py), "?")
        ))
    })?;
    // The weak reference is allocated before the state lock is taken: no
    // Python object is allocated while a state lock is held, so collection
    // can never run against a lock that `__traverse__` still needs.
    let reference = PyWeakrefReference::new(observer)?.unbind();
    let mut inner = node.state.lock();
    if slot_holds(&inner.common.observers, py, observer) {
        return Ok(());
    }
    inner.common.observers.push(Some(reference));
    Ok(())
}

/// Whether a producer's observer list already holds `observer`.
///
/// Weak references are compared by what they refer to, not by identity of the
/// weak reference objects themselves.
fn slot_holds(observers: &[Option<Py<PyWeakrefReference>>], py: Python<'_>, observer: &Bound<'_, PyAny>) -> bool {
    observers.iter().any(|slot| {
        slot.as_ref().is_some_and(|reference| {
            reference
                .bind(py)
                .upgrade()
                .is_some_and(|held| held.is(observer))
        })
    })
}

/// Remove `observer` from a producer's observer list.
///
/// Cancels the run the scheduler was holding for it, so unsubscribing before a
/// batch exits skips the observer that change would have run.
pub fn unsubscribe(py: Python<'_>, producer: &Bound<'_, PyAny>, observer: &Bound<'_, PyAny>) {
    let Some(node) = node_ref(producer) else { return };
    let mut inner = node.state.lock();
    let index = inner
        .common
        .observers
        .iter()
        .position(|slot| {
            slot.as_ref().is_some_and(|reference| {
                reference
                    .bind(py)
                    .upgrade()
                    .is_some_and(|held| held.is(observer))
            })
        });
    if let Some(index) = index {
        inner.common.observers[index] = None;
    }
    drop(inner);
    sched::discard(object_id(observer));
}

/// Remove `consumer` from a producer's observer list without touching the
/// scheduler queue; dependency sweeps use this when an edge is dropped.
fn remove_observer(py: Python<'_>, producer: &Obj, consumer: &Bound<'_, PyAny>) {
    let Some(node) = node_ref(producer.bind(py)) else { return };
    let mut inner = node.state.lock();
    let index = inner
        .common
        .observers
        .iter()
        .position(|slot| {
            slot.as_ref().is_some_and(|reference| {
                reference
                    .bind(py)
                    .upgrade()
                    .is_some_and(|held| held.is(consumer))
            })
        });
    if let Some(index) = index {
        inner.common.observers[index] = None;
    }
}

/// The live observers of a producer, pruning dead references while walking.
pub fn observer_count(py: Python<'_>, node: &pyo3::PyRef<'_, Variable>) -> usize {
    let mut inner = node.state.lock();
    let mut count = 0;
    for slot in inner.common.observers.iter_mut() {
        if slot.as_ref().is_some_and(|reference| reference.bind(py).upgrade().is_some()) {
            count += 1;
        } else {
            *slot = None;
        }
    }
    count
}

/// The live observers of a producer as objects, pruning dead references.
pub fn live_observers(py: Python<'_>, node: &pyo3::PyRef<'_, Variable>) -> Vec<Obj> {
    let mut inner = node.state.lock();
    let mut observers = Vec::new();
    for slot in inner.common.observers.iter_mut() {
        match slot {
            Some(reference) => match reference.bind(py).upgrade() {
                Some(observer) => observers.push(observer.unbind()),
                None => *slot = None,
            },
            None => {}
        }
    }
    observers
}

// ---------------------------------------------------------------------------
// Notification
// ---------------------------------------------------------------------------

/// Send this node's change notification to its observers.
///
/// Computed values and effects are told inline so invalidation keeps
/// propagating through the wave; observers registered with `subscribe()` are
/// queued for the end of the wave, so they run only once the change has fully
/// propagated and they read the values it settled on.
pub fn notify(py: Python<'_>, node: &Bound<'_, PyAny>) -> PyResult<()> {
    let Some(owner) = node_ref(node) else { return Ok(()) };
    if owner.state.lock().common.observers.is_empty() {
        return Ok(());
    }
    sched::notify_wave(py, object_id(node), || {
        let mut index = 0;
        loop {
            let observer = {
                let mut inner = owner.state.lock();
                match inner.common.observers.get(index) {
                    None => break,
                    Some(Some(reference)) => match reference.bind(py).upgrade() {
                        Some(observer) => observer,
                        None => {
                            inner.common.observers[index] = None;
                            index += 1;
                            continue;
                        }
                    },
                    Some(None) => {
                        index += 1;
                        continue;
                    }
                }
            };
            index += 1;
            if observer.is_instance_of::<Variable>() {
                node_update(py, &observer)?;
            } else if observer.is_instance_of::<Effect>() {
                crate::effect::update(py, &observer)?;
            } else {
                sched::schedule(py, object_id(&observer), observer.clone().unbind(), sched::JobKind::Observer)?;
            }
        }
        Ok(())
    })
}

/// Tell a reactive value that a producer it depends on changed.
///
/// It is invalidated once per notification wave; the first invalidation in the
/// wave forwards the notification to its own observers.
pub fn node_update(py: Python<'_>, node: &Bound<'_, PyAny>) -> PyResult<()> {
    let Some(owner) = node_ref(node) else { return Ok(()) };
    let notified = {
        let mut inner = owner.state.lock();
        invalidate(&mut inner, false)
    };
    if notified {
        notify(py, node)
    } else {
        Ok(())
    }
}

/// Invalidate a computed value's cached outcome.
///
/// A computed value is told at most once per refresh attempt, so a node that
/// failed to refresh forwards the next invalidation instead of assuming
/// observers already know.
pub fn invalidate(inner: &mut NodeInner, force: bool) -> bool {
    let target = if force { CalcState::MustRefresh } else { CalcState::Stale };
    if inner.computed.state < target {
        inner.computed.state = target;
    }
    if inner.computed.notified {
        return false;
    }
    inner.computed.notified = true;
    true
}

// ---------------------------------------------------------------------------
// Updating
// ---------------------------------------------------------------------------

/// `Variable.update()`: tell this value that something changed.
///
/// A signal notifies observers unconditionally, stamping a new version; a
/// computed value is marked stale, and only notifies when this is the first
/// invalidation of the current notification wave.
pub fn update(py: Python<'_>, node: &Bound<'_, PyAny>) -> PyResult<()> {
    let Some(owner) = node_ref(node) else { return Ok(()) };
    let kind = owner.state.lock().kind_or_err()?;
    match kind {
        Kind::Signal => signal_update(py, node),
        Kind::Computed | Kind::Binding => computed_update(py, node),
    }
}

/// `Signal.update()`: notify observers unconditionally.
fn signal_update(py: Python<'_>, node: &Bound<'_, PyAny>) -> PyResult<()> {
    stamp_version(py, node)?;
    crate::hooks::call(py, "updated", node)?;
    notify(py, node)
}

/// `Computed.update()`: mark this computed stale when a producer notifies it.
fn computed_update(py: Python<'_>, node: &Bound<'_, PyAny>) -> PyResult<()> {
    let Some(owner) = node_ref(node) else { return Ok(()) };
    let invalidated = {
        let mut inner = owner.state.lock();
        invalidate(&mut inner, false)
    };
    if invalidated {
        notify(py, node)
    } else {
        Ok(())
    }
}

/// `Computed.invalidate()`: force a full recomputation on the next read.
pub fn force_invalidate(py: Python<'_>, node: &Bound<'_, PyAny>) -> PyResult<()> {
    let Some(owner) = node_ref(node) else { return Ok(()) };
    let invalidated = {
        let mut inner = owner.state.lock();
        invalidate(&mut inner, true)
    };
    if !invalidated {
        return Ok(());
    }
    // Advance the clock so no consumer can clear the staleness on the fast path.
    sched::bump_global_version();
    notify(py, node)
}

/// Stamp this node with the next global version and return it.
fn stamp_version(_py: Python<'_>, node: &Bound<'_, PyAny>) -> PyResult<u64> {
    let owner = node_of(node)?;
    let version = sched::bump_global_version();
    owner.state.lock().common.version = version;
    Ok(version)
}

// ---------------------------------------------------------------------------
// Writing
// ---------------------------------------------------------------------------

/// `Signal.value = new_value`: store the value and notify if it changed.
///
/// Builtin scalars compare by value, a custom `equal` may veto the change, and
/// an assignment that does not change the stored value notifies nobody.
pub fn signal_write(py: Python<'_>, node: &Bound<'_, PyAny>, new_value: &Bound<'_, PyAny>) -> PyResult<()> {
    let owner = node_of(node)?;
    let kind = owner.state.lock().kind_or_err()?;
    if kind != Kind::Signal {
        // Only `Signal` owns its value; a `Computed` holds a cache that the
        // next refresh replaces, so writing through it has no setter.
        return Err(pyo3::exceptions::PyAttributeError::new_err(format!(
            "property 'value' of '{}' object has no setter",
            type_name(node, "Computed")
        )));
    }
    let (old_value, equal) = {
        let inner = owner.state.lock();
        (stored(&inner), inner.common.equal.clone())
    };
    let old_value = old_value.unwrap_or_else(|| py.None());
    let old_bound = old_value.bind(py);
    if !has_changed(py, old_bound, new_value) {
        return Ok(());
    }
    if let Some(equal) = equal {
        if !old_bound.is(new_value) && call_equal(equal.bind(py), old_bound, new_value)? {
            return Ok(());
        }
    }
    {
        let mut inner = owner.state.lock();
        inner.common.value = Some(new_value.clone().unbind());
        inner.common.version = sched::bump_global_version();
    }
    crate::hooks::call(py, "updated", node)?;
    notify(py, node)
}

// ---------------------------------------------------------------------------
// Reading
// ---------------------------------------------------------------------------

/// `Signal.value`: the exact stored value, tracked as a dependency.
pub fn signal_read<'py>(py: Python<'py>, node: &Bound<'py, PyAny>) -> PyResult<Bound<'py, PyAny>> {
    let owner = node_of(node)?;
    crate::hooks::call(py, "read", node)?;
    track_read(py, node)?;
    let value = {
        let inner = owner.state.lock();
        stored(&inner).unwrap_or_else(|| py.None())
    };
    Ok(value.into_bound(py))
}

/// `Computed.value`: recompute lazily when stale, then return the cached outcome.
pub fn computed_read<'py>(py: Python<'py>, node: &Bound<'py, PyAny>) -> PyResult<Bound<'py, PyAny>> {
    let owner = node_of(node)?;
    crate::hooks::call(py, "read", node)?;
    let uptodate = ensure_uptodate(py, node);
    // Register the read even when the refresh raises, so the reader is
    // retried once this node's dependencies change.
    let tracked = track_read(py, node);
    uptodate?;
    tracked?;
    let (value, error, traceback) = {
        let inner = owner.state.lock();
        (
            stored(&inner).unwrap_or_else(|| py.None()),
            inner.computed.error.clone(),
            inner.computed.error_traceback.clone(),
        )
    };
    if let Some(error) = error {
        return Err(raise_cached(py, &error, traceback.as_ref()));
    }
    Ok(value.into_bound(py))
}

/// Re-raise a cached outcome error with the traceback it was cached with, so
/// repeated reads do not accumulate frames.
fn raise_cached(py: Python<'_>, error: &pyo3::Py<pyo3::exceptions::PyBaseException>, traceback: Option<&Obj>) -> PyErr {
    let bound = error.bind(py);
    let stored_traceback = traceback
        .map(|traceback| traceback.bind(py).clone().into_any())
        .unwrap_or_else(|| py.None().into_bound(py));
    let _ = bound.setattr("__traceback__", stored_traceback);
    PyErr::from_value(bound.clone().into_any())
}

// ---------------------------------------------------------------------------
// Refreshing
// ---------------------------------------------------------------------------

/// Split a failed Python call into its exception and the traceback it raised with.
fn split_error(py: Python<'_>, err: &PyErr) -> (pyo3::Py<pyo3::exceptions::PyBaseException>, Obj) {
    let value = err.value(py);
    let traceback = value
        .getattr("__traceback__")
        .map(|traceback| traceback.unbind())
        .unwrap_or_else(|_| py.None());
    (value.clone().unbind(), traceback)
}

/// Bring a computed value up to date, using every fast path available.
pub fn ensure_uptodate(py: Python<'_>, node: &Bound<'_, PyAny>) -> PyResult<()> {
    let owner = node_of(node)?;
    let state = owner.state.lock().computed.state;
    if state == CalcState::Fresh {
        return Ok(());
    }
    // Any refresh attempt, successful or not, means observers must be told
    // again the next time this node is invalidated.
    owner.state.lock().computed.notified = false;
    if state == CalcState::Stale {
        let global_seen = owner.state.lock().computed.global_version_seen;
        if global_seen == sched::global_version() as i64 {
            owner.state.lock().computed.state = CalcState::Fresh;
            return Ok(());
        }
        let links = snapshot_links(py, &owner.state.lock().computed.deps);
        if !dependencies_changed(py, &links)? {
            let mut inner = owner.state.lock();
            inner.computed.state = CalcState::Fresh;
            inner.computed.global_version_seen = sched::global_version() as i64;
            return Ok(());
        }
    }
    refresh(py, node)
}

/// Evaluate a computed value's function and cache the outcome.
///
/// Dependency edges are committed whether the function returned or raised, so
/// a computed value always depends on exactly what its last evaluation read.
/// Ordinary exceptions become the cached outcome; control-flow exceptions
/// abort the evaluation and leave the next read retrying.
pub fn refresh(py: Python<'_>, node: &Bound<'_, PyAny>) -> PyResult<()> {
    let owner = node_of(node)?;
    let node_obj: Obj = node.clone().unbind();
    let kind = owner.state.lock().kind_or_err()?;

    // A binding returns to its pre-`at()` outcome when this refresh resolves
    // to the same value from the same, unchanged source.
    let restore_point = if kind == Kind::Binding {
        owner.state.lock().binding.restore_point.take()
    } else {
        None
    };

    let (forced, previous_value, had_outcome, had_error) = {
        let inner = owner.state.lock();
        if let Some(thread_id) = inner.computed.computing_thread {
            return Err(computing_error(thread_id));
        }
        (
            inner.computed.state == CalcState::MustRefresh,
            stored(&inner).unwrap_or_else(|| py.None()),
            inner.computed.state != CalcState::Uninitialized,
            inner.computed.error.is_some(),
        )
    };

    // 1) Evaluate with dependency tracking enabled.
    owner.state.lock().computed.computing_thread = Some(thread::current().id());
    owner.state.lock().computed.deps.start_refresh();
    sched::push_consumer(Consumer::Node(node_obj.clone()));
    let compute_fn = owner.state.lock().computed.compute_fn.clone();
    let result = match compute_fn {
        Some(function) => function.bind(py).call0().map(|value| value.unbind()),
        None => Err(PyRuntimeError::new_err("Computed value has no function to evaluate")),
    };
    let stray = sched::unwind_consumer(&node_obj);
    owner.state.lock().computed.computing_thread = None;
    let committed = commit_refresh(py, node, &mut owner.state.lock().computed.deps);

    let mut next_value: Option<Obj> = None;
    let mut next_error: Option<(pyo3::Py<pyo3::exceptions::PyBaseException>, Obj)> = None;
    let control_flow: Option<PyErr> = match result {
        Ok(value) => {
            next_value = Some(value);
            None
        }
        Err(err) if err.is_instance_of::<pyo3::exceptions::PyException>(py) => {
            next_error = Some(split_error(py, &err));
            None
        }
        Err(err) => {
            // Control-flow exceptions abort evaluation rather than becoming
            // cached outcomes. The next read must retry despite committed deps.
            let mut inner = owner.state.lock();
            if inner.computed.state < CalcState::MustRefresh {
                inner.computed.state = CalcState::MustRefresh;
            }
            Some(err)
        }
    };
    committed?;

    // 2) A custom equality can declare a new value unchanged, which keeps the
    //    previous object. Its reads are untracked and its errors are cached.
    let equal = owner.state.lock().common.equal.clone();
    if let Some(equal) = equal {
        if had_outcome && !had_error && next_error.is_none() && control_flow.is_none() {
            let bound_next = next_value.clone().unwrap_or_else(|| py.None());
            if !previous_value.is(&bound_next) {
                match call_equal(equal.bind(py), previous_value.bind(py), bound_next.bind(py)) {
                    Ok(equal_outcome) => {
                        if equal_outcome {
                            next_value = Some(previous_value.clone());
                        }
                    }
                    Err(err) if err.is_instance_of::<pyo3::exceptions::PyException>(py) => {
                        next_value = None;
                        next_error = Some(split_error(py, &err));
                    }
                    Err(err) => {
                        let mut inner = owner.state.lock();
                        if inner.computed.state < CalcState::MustRefresh {
                            inner.computed.state = CalcState::MustRefresh;
                        }
                        return Err(err);
                    }
                }
            }
        }
    }

    if let Some(err) = control_flow {
        return Err(err);
    }
    if stray > 0 {
        // An `untracked()` block left open inside the computation is an
        // engine-integrity failure: report it and leave the next read retrying.
        let mut inner = owner.state.lock();
        if inner.computed.state < CalcState::MustRefresh {
            inner.computed.state = CalcState::MustRefresh;
        }
        return Err(sched::untracked_error());
    }

    // 3) Cache the outcome. Every failed evaluation is a new outcome; recovery
    //    changes it even if the value equals the last successful one.
    let bound_next = next_value.clone().unwrap_or_else(|| py.None());
    let outcome_changed = !had_outcome
        || had_error
        || next_error.is_some()
        || has_changed(py, previous_value.bind(py), bound_next.bind(py));
    {
        let mut inner = owner.state.lock();
        inner.computed.error = next_error.as_ref().map(|(error, _)| error.clone());
        inner.computed.error_traceback = next_error.as_ref().map(|(_, traceback)| traceback.clone());
        inner.computed.state = CalcState::Fresh;
    }
    if outcome_changed {
        let version = {
            let mut inner = owner.state.lock();
            inner.common.value = next_value.clone();
            let version = sched::bump_global_version();
            inner.common.version = version;
            inner.computed.global_version_seen = version as i64;
            version
        };
        let _ = version;
        crate::hooks::call(py, "updated", node)?;
    } else if forced {
        let version = stamp_version(py, node)?;
        owner.state.lock().computed.global_version_seen = version as i64;
        crate::hooks::call(py, "updated", node)?;
    } else {
        owner.state.lock().computed.global_version_seen = sched::global_version() as i64;
    }

    // 4) A binding that resolved to the same value from the same, unchanged
    //    source returns to the version it had before the `at()` context.
    if let Some(restore_point) = restore_point {
        let apply = {
            let inner = owner.state.lock();
            !forced
                && inner.computed.error.is_none()
                && inner
                    .binding
                    .holder
                    .as_ref()
                    .and_then(|holder| {
                        node_ref(holder.bind(py)).and_then(|holder| holder.state.lock().common.value.clone())
                    })
                    .is_some_and(|held| held.is(&restore_point.source))
                && node_version(&restore_point.source, py) == Some(restore_point.source_version)
                && !has_changed(
                    py,
                    restore_point.value.bind(py),
                    stored(&inner).unwrap_or_else(|| py.None()).bind(py),
                )
        };
        if apply {
            let mut inner = owner.state.lock();
            inner.common.value = Some(restore_point.value.clone());
            inner.common.version = restore_point.version;
        }
    }
    Ok(())
}

/// The error reported when the value being read is already being evaluated.
fn computing_error(thread_id: std::thread::ThreadId) -> PyErr {
    if thread_id == thread::current().id() {
        PyRuntimeError::new_err("Cycle detected while evaluating Computed")
    } else {
        PyRuntimeError::new_err("Computed is being evaluated on another thread")
    }
}

// ---------------------------------------------------------------------------
// Scheduled jobs
// ---------------------------------------------------------------------------

/// What running one queued job decided about the flush.
pub enum JobOutcome {
    /// Keep going with the next job.
    Continue,
    /// Stop the flush and let this error propagate out of it.
    ///
    /// Control-flow exceptions (`KeyboardInterrupt`, `GeneratorExit`, and the
    /// like) are not failures of the job itself, so they abort the whole flush
    /// rather than being collected with the ordinary errors.
    Abort(PyErr),
}

/// Run one job from the scheduler queue.
///
/// An effect runs its function if any dependency changed; a subscribed
/// observer is called through its `update` method. Ordinary exceptions the job
/// raises are collected and the flush continues; a control-flow exception, or
/// a job that exceeded its run limit, stops the flush.
pub fn run_job(py: Python<'_>, id: usize, reference: &Py<PyWeakrefReference>, kind: sched::JobKind) -> JobOutcome {
    let Some(obj) = reference.bind(py).upgrade() else {
        // The job was garbage collected while it was queued, so there is
        // nothing to run.
        return JobOutcome::Continue;
    };
    if let Some(err) = sched::count_run(id, kind) {
        sched::record_error(err);
        return JobOutcome::Abort(sched::take_last_error());
    }
    let outcome = match kind {
        sched::JobKind::Effect => crate::effect::run(py, &obj),
        sched::JobKind::Observer => match obj.getattr("update") {
            Ok(update) => update.call0().map(|_| ()),
            Err(_) => obj.call0().map(|_| ()),
        },
    };
    match outcome {
        Ok(()) => JobOutcome::Continue,
        Err(err) if err.is_instance_of::<pyo3::exceptions::PyException>(py) => {
            sched::record_error(err);
            JobOutcome::Continue
        }
        Err(err) => JobOutcome::Abort(err),
    }
}

// ---------------------------------------------------------------------------
// Reading for the object protocol
// ---------------------------------------------------------------------------

/// The current value of a reactive value, tracked and hooked, whatever its kind.
///
/// The object protocol (`__repr__`, `__str__`, attribute and item forwarding)
/// reads the value exactly like user code does, so the reads participate in
/// dependency tracking and fire the `read` hook.
pub fn read_value<'py>(py: Python<'py>, node: &Bound<'py, PyAny>) -> PyResult<Bound<'py, PyAny>> {
    match node_ref(node).map(|node| node.state.lock().kind_or_err()) {
        Some(Ok(Kind::Signal)) => signal_read(py, node),
        Some(Ok(Kind::Computed | Kind::Binding)) => computed_read(py, node),
        Some(Err(err)) => Err(err),
        None => node_of(node).and_then(|_| signal_read(py, node)),
    }
}

// ---------------------------------------------------------------------------
// Binding
// ---------------------------------------------------------------------------

/// The source a binding currently follows, without resolving it.
pub fn binding_source<'py>(py: Python<'py>, node: &Bound<'py, PyAny>) -> PyResult<Bound<'py, PyAny>> {
    let owner = node_of(node)?;
    let holder = owner.state.lock().binding.holder.clone();
    let Some(holder) = holder else {
        return Err(PyRuntimeError::new_err("Binding has no source signal"));
    };
    let holder_node = node_of(holder.bind(py))?;
    let value = holder_node.state.lock().common.value.clone();
    Ok(value.unwrap_or_else(|| py.None()).into_bound(py))
}

/// Follow a reactive source, including its future value changes.
pub fn binding_select_source(py: Python<'_>, node: &Bound<'_, PyAny>, source: &Bound<'_, PyAny>) -> PyResult<()> {
    if source.is(node) {
        return Err(PyValueError::new_err("A Binding cannot use itself as its source"));
    }
    let owner = node_of(node)?;
    let holder = owner.state.lock().binding.holder.clone();
    let Some(holder) = holder else {
        return Err(PyRuntimeError::new_err("Binding has no source signal"));
    };
    signal_write(py, holder.bind(py), source)
}

/// `Binding.set()`: follow a reactive source, or select a private signal
/// holding a plain value.
pub fn binding_set(py: Python<'_>, node: &Bound<'_, PyAny>, source: &Bound<'_, PyAny>) -> PyResult<()> {
    if is_reactive(source) {
        return binding_select_source(py, node, source);
    }
    let owner = node_of(node)?;
    let owned = owner.state.lock().binding.owned.clone();
    let owned = match owned {
        Some(owned) => {
            signal_write(py, owned.bind(py), source)?;
            owned
        }
        None => {
            let signal = crate::ops::signal_class(py)?.call1((source,))?;
            let owned = signal.unbind();
            owner.state.lock().binding.owned = Some(owned.clone());
            owned
        }
    };
    binding_select_source(py, node, owned.bind(py))
}

/// `Binding.derive()`: build the next source from the exact pre-rebind source.
pub fn binding_derive(py: Python<'_>, node: &Bound<'_, PyAny>, build: &Bound<'_, PyAny>) -> PyResult<()> {
    let previous = binding_source(py, node)?;
    let next_source = build.call1((previous,))?;
    if !is_reactive(&next_source) {
        return Err(PyTypeError::new_err(
            "derive() must return a Signal, Computed, or Binding",
        ));
    }
    binding_set(py, node, &next_source)
}

// ---------------------------------------------------------------------------
// The `at()` contexts
// ---------------------------------------------------------------------------

/// State a `Signal.at()` context restores when it exits.
#[derive(Clone)]
pub struct SignalAtState {
    pub before: Obj,
    pub before_version: u64,
    pub entered_version: u64,
}

/// Enter a `Signal.at()` context, storing the value to restore.
///
/// A context that is already active cannot be re-entered, so the restored state
/// is never ambiguous. The context itself is entered by [at_context_enter],
/// which nested `Binding.at()` contexts also use.
pub fn signal_at_enter(py: Python<'_>, node: &Bound<'_, PyAny>, value: &Bound<'_, PyAny>) -> PyResult<SignalAtState> {
    let owner = node_of(node)?;
    let kind = owner.state.lock().kind_or_err()?;
    if kind != Kind::Signal {
        return Err(pyo3::exceptions::PyAttributeError::new_err(format!(
            "{}.at() requires a Signal",
            type_name(node, "Variable")
        )));
    }
    if owner.state.lock().at_active {
        return Err(PyRuntimeError::new_err("Signal.at() context is already active"));
    }
    let state = at_context_enter(py, node, value);
    owner.state.lock().at_active = state.is_ok();
    state
}

/// Exit a `Signal.at()` context.
pub fn signal_at_exit(py: Python<'_>, node: &Bound<'_, PyAny>, state: &SignalAtState) -> PyResult<()> {
    node_of(node)?.state.lock().at_active = false;
    at_context_exit(py, node, state)
}

/// Enter a value-and-version context on a signal.
///
/// Entering performs the same change detection as an ordinary assignment, so it
/// may leave the signal exactly as it was; if that write fails after the signal
/// changed, the previous value and version are put back before the error
/// surfaces, so the signal is never left half-swapped.
pub fn at_context_enter(py: Python<'_>, node: &Bound<'_, PyAny>, value: &Bound<'_, PyAny>) -> PyResult<SignalAtState> {
    let owner = node_of(node)?;
    let kind = owner.state.lock().kind_or_err()?;
    if kind != Kind::Signal {
        return Err(pyo3::exceptions::PyAttributeError::new_err(format!(
            "{}.at() requires a Signal",
            type_name(node, "Variable")
        )));
    }
    let (before, before_version) = {
        let inner = owner.state.lock();
        (stored(&inner).unwrap_or_else(|| py.None()), inner.common.version)
    };
    match signal_write(py, node, value) {
        Ok(()) => Ok(SignalAtState {
            entered_version: owner.state.lock().common.version,
            before,
            before_version,
        }),
        Err(entry_error) => {
            if owner.state.lock().common.version != before_version {
                if signal_write(py, node, before.bind(py)).is_err() {
                    // A failing `equal` callback must not leave the signal
                    // holding the temporary value.
                    let mut inner = owner.state.lock();
                    inner.common.value = Some(before.clone());
                    inner.common.version = before_version;
                    sched::bump_global_version();
                }
            }
            Err(entry_error)
        }
    }
}

/// Exit a value-and-version context on a signal.
///
/// The previous value is restored, along with the previous version when the
/// context did not change it, so a dependent that was not read inside the
/// context is not left needing a recompute.
pub fn at_context_exit(py: Python<'_>, node: &Bound<'_, PyAny>, state: &SignalAtState) -> PyResult<()> {
    let owner = node_of(node)?;
    let current_version = owner.state.lock().common.version;
    if current_version != state.entered_version {
        // The signal was written again inside the context, so an ordinary
        // assignment is the only correct way back.
        return signal_write(py, node, state.before.bind(py));
    }
    if state.entered_version == state.before_version {
        return Ok(());
    }
    // Versions are never reused, so `before_version` still names exactly
    // `before`. Restore both directly, advance the clock so a consumer that
    // refreshed inside the context cannot take the global fast path, and
    // notify so dependents see the restored value.
    {
        let mut inner = owner.state.lock();
        inner.common.value = Some(state.before.clone());
        inner.common.version = state.before_version;
    }
    sched::bump_global_version();
    crate::hooks::call(py, "updated", node)?;
    notify(py, node)
}

/// State a `Binding.at()` context restores when it exits.
#[derive(Clone)]
pub struct BindingAtState {
    pub restorable: bool,
    pub before: Obj,
    pub before_version: u64,
    pub source: Obj,
    pub source_version: Option<u64>,
    pub holder: Obj,
    /// The `at()` context the holder itself is inside for the duration.
    pub holder_at: SignalAtState,
}

/// Enter a `Binding.at()` context by following a temporary private signal.
///
/// The holder is put inside its own `at()` context, so the previous source and
/// version are restored the same way an ordinary `Signal.at()` restores them.
/// If entering fails, the holder's context has already put its previous source
/// back, so the binding keeps its source intact.
pub fn binding_at_enter(py: Python<'_>, node: &Bound<'_, PyAny>, value: &Bound<'_, PyAny>) -> PyResult<BindingAtState> {
    if is_reactive(value) {
        return Err(PyTypeError::new_err(
            "at() requires a plain value. Use set(source) for a reactive source.",
        ));
    }
    let owner = node_of(node)?;
    let (restorable, before, before_version, holder) = {
        let inner = owner.state.lock();
        (
            inner.computed.state == CalcState::Fresh && inner.computed.error.is_none(),
            stored(&inner).unwrap_or_else(|| py.None()),
            inner.common.version,
            inner.binding.holder.clone(),
        )
    };
    let Some(holder) = holder else {
        return Err(PyRuntimeError::new_err("Binding has no source signal"));
    };
    // The source is read without resolving it, exactly like `Binding.source`.
    let source = binding_source(py, node)?.unbind();
    let source_version = node_version(&source, py);
    let temporary = crate::ops::signal_class(py)?.call1((value,))?;
    // The holder is internal, and a binding's `at()` contexts nest, so the
    // re-entry guard belongs to the binding rather than to its holder.
    let holder_at = at_context_enter(py, holder.bind(py), &temporary)?;
    Ok(BindingAtState {
        restorable,
        before,
        before_version,
        source,
        source_version,
        holder,
        holder_at,
    })
}

/// Exit a `Binding.at()` context.
///
/// The restore point is armed before the holder's context is closed, since
/// restoring the holder can run effects that refresh this binding.
pub fn binding_at_exit(py: Python<'_>, node: &Bound<'_, PyAny>, state: &BindingAtState) -> PyResult<()> {
    let owner = node_of(node)?;
    let current_version = owner.state.lock().common.version;
    if state.restorable && current_version != state.before_version {
        owner.state.lock().binding.restore_point = Some(crate::state::RestorePoint {
            value: state.before.clone(),
            version: state.before_version,
            source: state.source.clone(),
            source_version: state.source_version.unwrap_or(0),
        });
    }
    at_context_exit(py, state.holder.bind(py), &state.holder_at)
}

// ---------------------------------------------------------------------------
// Initialization
// ---------------------------------------------------------------------------

/// `Signal.__init__`: store a value and report the node as a signal.
pub fn init_signal(node: &Bound<'_, PyAny>, value: &Bound<'_, PyAny>, equal: Option<&Bound<'_, PyAny>>, py: Python<'_>) -> PyResult<()> {
    let owner = node_of(node)?;
    {
        let mut inner = owner.state.lock();
        inner.kind = Some(Kind::Signal);
        inner.class_name = type_name(node, "Signal");
        inner.common.value = Some(value.clone().unbind());
        inner.common.equal = equal.map(|equal| equal.clone().unbind());
    }
    crate::hooks::call(py, "created", node)
}

/// `Computed.__init__`: store the function and report the node as computed.
pub fn init_computed(node: &Bound<'_, PyAny>, function: &Bound<'_, PyAny>, equal: Option<&Bound<'_, PyAny>>, py: Python<'_>) -> PyResult<()> {
    let owner = node_of(node)?;
    {
        let mut inner = owner.state.lock();
        inner.kind = Some(Kind::Computed);
        inner.class_name = type_name(node, "Computed");
        inner.computed.compute_fn = Some(function.clone().unbind());
        inner.common.equal = equal.map(|equal| equal.clone().unbind());
    }
    crate::hooks::call(py, "created", node)
}

/// `Binding.__init__`: follow a reactive source, or wrap a plain value in a
/// private signal, and read the selection through an internal holder signal.
pub fn init_binding(node: &Bound<'_, PyAny>, source: &Bound<'_, PyAny>, py: Python<'_>) -> PyResult<()> {
    let owner = node_of(node)?;
    let owned = if is_reactive(source) {
        None
    } else {
        Some(crate::ops::signal_class(py)?.call1((source,))?)
    };
    let selected = owned.as_ref().map_or(source, |owned| owned);
    let holder = crate::ops::signal_class(py)?.call1((selected,))?;
    // A binding reads its holder, then the source that holder selects;
    // the `Computed` machinery does the rest.
    let reader = crate::ops::binding_reader(py, &holder)?;
    {
        let mut inner = owner.state.lock();
        inner.kind = Some(Kind::Binding);
        inner.class_name = type_name(node, "Binding");
        inner.binding.owned = owned.map(|owned| owned.unbind());
        inner.binding.holder = Some(holder.unbind());
        inner.computed.compute_fn = Some(reader);
    }
    crate::hooks::call(py, "created", node)
}



