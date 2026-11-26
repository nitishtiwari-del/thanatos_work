//! Reactive node state and the invalidation engine.
//!
//! A node is either mutable state (a signal) or a cached computation (a
//! computed value, possibly a binding). Both share the version counter and
//! the observer list held by [`Variable`].
//!
//! Copyright (c) 2024, Doug Mercer. Ported from the Python implementation of
//! `signified._reactive` (BSD-3-Clause).

use std::sync::atomic::{AtomicU64, Ordering};
use std::thread::ThreadId;

use pyo3::exceptions::{PyAttributeError, PyException, PyRuntimeError, PyTypeError};
use pyo3::intern;
use pyo3::prelude::*;
use pyo3::pyclass::{PyTraverseError, PyVisit};
use pyo3::types::{PyDict, PyGenericAlias, PyTuple, PyType};

use crate::config;
use crate::equality;
use crate::observers::{self, Observers};
use crate::scheduler;
use crate::tracking::{self, DepState};

/// Module-wide reactive version clock.
///
/// Versions are unique across all nodes and never reused, so a node can
/// safely return to an earlier version when it returns to that exact value.
static GLOBAL_VERSION: AtomicU64 = AtomicU64::new(0);

/// A version no node can hold, used as "never seen".
const NO_VERSION: u64 = u64::MAX;

pub fn bump_global_version() -> u64 {
    GLOBAL_VERSION.fetch_add(1, Ordering::SeqCst) + 1
}

pub fn global_version() -> u64 {
    GLOBAL_VERSION.load(Ordering::SeqCst)
}

/// Staleness of a [`Node::Computed`].
///
/// Ordered so that higher values mean higher invalidation priority.
/// `Uninitialized` sits above `MustRefresh` so that normal invalidation never
/// downgrades a never-computed node to a lower-priority state.
#[derive(Clone, Copy, PartialEq, Eq, PartialOrd, Ord, Debug)]
pub enum State {
    /// Value is current; no recomputation needed.
    Fresh = 0,
    /// May be out of date; a dependency version check can save a recompute.
    Stale = 1,
    /// Definitely out of date; recompute unconditionally on the next read.
    MustRefresh = 2,
    /// No cached outcome; compute on first read.
    Uninitialized = 3,
}

/// Value and version a binding returns to when an `at()` context exits.
pub struct RestorePoint {
    pub value: Py<PyAny>,
    pub version: u64,
    pub source: Py<PyAny>,
    pub source_version: u64,
}

/// Cached computation state.
pub struct ComputedData {
    compute_fn: Py<PyAny>,
    value: Py<PyAny>,
    state: State,
    /// Thread currently evaluating this node, if any.
    computing: Option<ThreadId>,
    global_version_seen: u64,
    /// True once observers have been told this node is stale. Cleared on
    /// every refresh attempt, so a node that fails to refresh forwards the
    /// next invalidation instead of assuming observers already know.
    notified: bool,
    error: Option<Py<PyAny>>,
    error_traceback: Option<Py<PyAny>>,
    deps: DepState,
    /// Whether this node resolves a replaceable source (a `Binding`).
    binding: bool,
    restore_point: Option<RestorePoint>,
}

/// What a reactive object holds.
pub enum Node {
    /// Constructed but `__init__` has not run yet.
    Uninitialized,
    /// Mutable state.
    Signal(Py<PyAny>),
    /// A cached computation.
    Computed(Box<ComputedData>),
}

/// Base class of every reactive value.
///
/// `Signal`, `Computed`, and `Binding` extend this class. *You should use them
/// directly.* `Variable` is only exposed for type hinting or subclassing.
#[pyclass(subclass, weakref, module = "signified._core")]
pub struct Variable {
    pub version: u64,
    pub name: String,
    pub equal: Option<Py<PyAny>>,
    pub observers: Observers,
    pub node: Node,
}

impl Variable {
    /// State for an object whose `__init__` has not run yet.
    pub fn uninitialized() -> Self {
        Variable {
            version: 0,
            name: String::new(),
            equal: None,
            observers: Observers::default(),
            node: Node::Uninitialized,
        }
    }

    fn reset(&mut self, node: Node, equal: Option<Py<PyAny>>) {
        self.version = 0;
        self.name = String::new();
        self.equal = equal;
        self.observers = Observers::default();
        self.node = node;
    }

    /// Advance the shared version clock and stamp this node with it.
    fn bump_version(&mut self) -> u64 {
        self.version = bump_global_version();
        self.version
    }

    pub fn is_computed(&self) -> bool {
        matches!(self.node, Node::Computed(_))
    }

    /// Whether this node is a computed value whose observers already know it
    /// is stale.
    pub fn is_notified_computed(&self) -> bool {
        match &self.node {
            Node::Computed(computed) => computed.notified,
            _ => false,
        }
    }

    pub fn signal_value(&self) -> PyResult<&Py<PyAny>> {
        match &self.node {
            Node::Signal(value) => Ok(value),
            Node::Computed(_) => Err(PyTypeError::new_err("not a Signal")),
            Node::Uninitialized => Err(uninitialized()),
        }
    }

    fn set_signal_value(&mut self, value: Py<PyAny>) -> PyResult<()> {
        match &mut self.node {
            Node::Signal(stored) => {
                *stored = value;
                Ok(())
            }
            Node::Computed(_) => Err(PyTypeError::new_err("not a Signal")),
            Node::Uninitialized => Err(uninitialized()),
        }
    }

    pub fn computed(&self) -> PyResult<&ComputedData> {
        match &self.node {
            Node::Computed(computed) => Ok(computed),
            Node::Signal(_) => Err(PyTypeError::new_err("not a Computed")),
            Node::Uninitialized => Err(uninitialized()),
        }
    }

    pub fn computed_mut(&mut self) -> PyResult<&mut ComputedData> {
        match &mut self.node {
            Node::Computed(computed) => Ok(computed),
            Node::Signal(_) => Err(PyTypeError::new_err("not a Computed")),
            Node::Uninitialized => Err(uninitialized()),
        }
    }

    /// The stored value without reading hooks, tracking, or recomputation.
    fn cached_value(&self, py: Python<'_>) -> PyResult<Py<PyAny>> {
        match &self.node {
            Node::Signal(value) => Ok(value.clone_ref(py)),
            Node::Computed(computed) => Ok(computed.value.clone_ref(py)),
            Node::Uninitialized => Err(uninitialized()),
        }
    }
}

impl ComputedData {
    fn new(compute_fn: Py<PyAny>, value: Py<PyAny>, binding: bool) -> Self {
        ComputedData {
            compute_fn,
            value,
            state: State::Uninitialized,
            computing: None,
            global_version_seen: NO_VERSION,
            notified: false,
            error: None,
            error_traceback: None,
            deps: DepState::default(),
            binding,
            restore_point: None,
        }
    }

    /// Mark stale and report whether observers still need to be notified.
    ///
    /// `force` upgrades the state to `MustRefresh`, bypassing the dependency
    /// version check on the next read even if versions look unchanged.
    /// Observers are notified at most once per refresh attempt.
    fn invalidate(&mut self, force: bool) -> bool {
        let target = if force {
            State::MustRefresh
        } else {
            State::Stale
        };
        self.state = self.state.max(target);
        if self.notified {
            return false;
        }
        self.notified = true;
        true
    }

    fn require_refresh(&mut self) {
        self.state = self.state.max(State::MustRefresh);
    }

    pub fn state(&self) -> State {
        self.state
    }

    pub fn value(&self, py: Python<'_>) -> Py<PyAny> {
        self.value.clone_ref(py)
    }

    pub fn is_binding(&self) -> bool {
        self.binding
    }

    pub fn error(&self, py: Python<'_>) -> Option<Py<PyAny>> {
        self.error.as_ref().map(|error| error.clone_ref(py))
    }

    pub fn is_notified(&self) -> bool {
        self.notified
    }

    pub fn is_computing(&self) -> bool {
        self.computing.is_some()
    }

    pub fn dependencies(&self, py: Python<'_>) -> Vec<Py<PyAny>> {
        self.deps.deps(py)
    }

    /// Dependency bookkeeping, used while this value is evaluating.
    pub fn deps_mut(&mut self) -> &mut DepState {
        &mut self.deps
    }

    pub fn compute_fn(&self, py: Python<'_>) -> Py<PyAny> {
        self.compute_fn.clone_ref(py)
    }

    /// Visit every object held strongly by this computation, for the GC.
    ///
    /// A computation commonly refers back to its own node (a bound method or
    /// a closure over it), so these edges have to be visible to the cycle
    /// collector.
    fn traverse(&self, visit: &PyVisit<'_>) -> Result<(), PyTraverseError> {
        visit.call(&self.compute_fn)?;
        visit.call(&self.value)?;
        visit.call(&self.error)?;
        visit.call(&self.error_traceback)?;
        if let Some(restore) = &self.restore_point {
            visit.call(&restore.value)?;
            visit.call(&restore.source)?;
        }
        self.deps.traverse(visit)
    }
}

fn uninitialized() -> PyErr {
    PyRuntimeError::new_err(
        "reactive state is unavailable because __init__ has not run on this object",
    )
}

#[pymethods]
impl Variable {
    #[new]
    #[pyo3(signature = (*_args, **_kwargs))]
    fn new(_args: &Bound<'_, PyTuple>, _kwargs: Option<&Bound<'_, PyDict>>) -> PyResult<Self> {
        Err(PyTypeError::new_err(
            "Variable is an abstract base class; instantiate Signal, Computed or Binding instead",
        ))
    }

    /// Subscribe an observer to this variable.
    ///
    /// Observers are held weakly and are notified by a call to their
    /// `update()` method.
    fn subscribe(slf: &Bound<'_, Self>, observer: &Bound<'_, PyAny>) -> PyResult<()> {
        slf.borrow_mut().observers.add(observer)
    }

    /// Unsubscribe an observer from this variable.
    fn unsubscribe(slf: &Bound<'_, Self>, observer: &Bound<'_, PyAny>) {
        slf.borrow_mut().observers.discard(observer);
    }

    /// Notify all observers by calling their `update` method.
    fn notify(slf: &Bound<'_, Self>) -> PyResult<()> {
        notify(slf)
    }

    /// Number of live observers: dependent computed values plus subscribers.
    fn _observer_count(slf: &Bound<'_, Self>) -> usize {
        let py = slf.py();
        slf.borrow_mut().observers.live_count(py)
    }

    /// Assign a human-readable name used by plugins and formatted output.
    fn with_name(slf: &Bound<'_, Self>, name: String) -> PyResult<Py<PyAny>> {
        slf.borrow_mut().name = name;
        config::hook("named", slf.as_any())?;
        Ok(slf.clone().into_any().unbind())
    }

    #[getter]
    fn _name(&self) -> &str {
        &self.name
    }

    #[setter(_name)]
    fn set_private_name(&mut self, name: String) {
        self.name = name;
    }

    /// Version stamp of the last change to this node.
    #[getter]
    fn _version(&self) -> u64 {
        self.version
    }

    /// Custom `equal(previous, current)` callback, if any.
    #[getter]
    fn _equal(&self, py: Python<'_>) -> Option<Py<PyAny>> {
        self.equal.as_ref().map(|equal| equal.clone_ref(py))
    }

    #[setter(_equal)]
    fn set_private_equal(&mut self, equal: Option<Py<PyAny>>) {
        self.equal = equal;
    }

    /// The stored value, without hooks, tracking, or recomputation.
    #[getter]
    fn _value(&self, py: Python<'_>) -> PyResult<Py<PyAny>> {
        self.cached_value(py)
    }

    /// Reactive values are nodes in a shared graph and cannot be duplicated.
    fn __copy__(slf: &Bound<'_, Self>) -> PyResult<()> {
        Err(cannot_be_copied(slf))
    }

    /// Reactive values are nodes in a shared graph and cannot be duplicated.
    #[pyo3(signature = (_memo = None))]
    fn __deepcopy__(slf: &Bound<'_, Self>, _memo: Option<&Bound<'_, PyAny>>) -> PyResult<()> {
        Err(cannot_be_copied(slf))
    }

    fn __traverse__(&self, visit: PyVisit<'_>) -> Result<(), PyTraverseError> {
        visit.call(&self.equal)?;
        match &self.node {
            Node::Signal(value) => visit.call(value),
            Node::Computed(computed) => computed.traverse(&visit),
            Node::Uninitialized => Ok(()),
        }
    }

    /// Break reference cycles once the collector declares this node garbage.
    fn __clear__(&mut self) {
        self.equal = None;
        self.node = Node::Uninitialized;
    }

    #[classmethod]
    fn __class_getitem__(
        cls: &Bound<'_, PyType>,
        item: &Bound<'_, PyAny>,
    ) -> PyResult<Py<PyGenericAlias>> {
        PyGenericAlias::new(cls.py(), cls.as_any(), item).map(|alias| alias.unbind())
    }
}

fn cannot_be_copied(object: &Bound<'_, PyAny>) -> PyErr {
    PyTypeError::new_err(format!(
        "{} objects cannot be copied; they are nodes in a shared reactive graph",
        object.get_type().name().map_or_else(
            |_| "reactive".to_string(),
            |name| name.to_string_lossy().into_owned()
        )
    ))
}

/// Install signal state on a freshly constructed object.
pub fn init_signal(
    node: &Bound<'_, Variable>,
    value: &Bound<'_, PyAny>,
    equal: Option<Py<PyAny>>,
) -> PyResult<()> {
    let py = node.py();
    if config::migration_warnings(py) && warns_on_value(node)? {
        config::warn_signal_value(value)?;
    }
    node.borrow_mut()
        .reset(Node::Signal(value.clone().unbind()), equal);
    config::hook("created", node.as_any())
}

/// Install computed state on a freshly constructed object.
pub fn init_computed(
    node: &Bound<'_, Variable>,
    compute_fn: Py<PyAny>,
    equal: Option<Py<PyAny>>,
    binding: bool,
) -> PyResult<()> {
    let py = node.py();
    // Placeholder; the state machine guarantees a refresh before any read.
    let placeholder = py.None();
    node.borrow_mut().reset(
        Node::Computed(Box::new(ComputedData::new(compute_fn, placeholder, binding))),
        equal,
    );
    config::hook("created", node.as_any())
}

/// Whether this class asks for migration diagnostics on stored values.
///
/// Internal signals that deliberately store reactive objects opt out by
/// setting `_WARN_ON_VALUE = False`.
fn warns_on_value(node: &Bound<'_, Variable>) -> PyResult<bool> {
    let py = node.py();
    match node.get_type().getattr(intern!(py, "_WARN_ON_VALUE")) {
        Ok(flag) => flag.is_truthy(),
        Err(error) if error.is_instance_of::<PyAttributeError>(py) => Ok(true),
        Err(error) => Err(error),
    }
}

/// Subscribe `observer` to `producer` without refreshing the producer.
pub fn subscribe(producer: &Bound<'_, PyAny>, observer: &Bound<'_, PyAny>) -> PyResult<()> {
    producer
        .cast::<Variable>()?
        .borrow_mut()
        .observers
        .add(observer)
}

/// Unsubscribe `observer` from `producer`.
pub fn unsubscribe(producer: &Bound<'_, PyAny>, observer: &Bound<'_, PyAny>) {
    if let Ok(producer) = producer.cast::<Variable>() {
        if let Ok(mut state) = producer.try_borrow_mut() {
            state.observers.discard(observer);
        }
    }
}

/// Invalidate a full notification wave, then execute its effects.
pub fn notify(node: &Bound<'_, Variable>) -> PyResult<()> {
    if node.borrow().observers.is_empty() {
        return Ok(());
    }
    scheduler::notify(node.py(), node.as_ptr() as usize, node)
}

/// Deliver one invalidation to a node observing an upstream change.
pub fn update(node: &Bound<'_, Variable>) -> PyResult<()> {
    if node.borrow().is_computed() {
        computed_update(node)
    } else {
        signal_update(node)
    }
}

/// Read a signal: run hooks, record the dependency, return the stored value.
pub fn read_signal(node: &Bound<'_, Variable>) -> PyResult<Py<PyAny>> {
    config::hook("read", node.as_any())?;
    tracking::track_read(node)?;
    let py = node.py();
    node.borrow().signal_value().map(|value| value.clone_ref(py))
}

/// Assign a signal, notifying observers when the stored value changed.
pub fn write_signal(node: &Bound<'_, Variable>, value: &Bound<'_, PyAny>) -> PyResult<()> {
    let py = node.py();
    if config::migration_warnings(py) && warns_on_value(node)? {
        config::warn_signal_value(value)?;
    }
    let (previous, equal) = {
        let state = node.borrow();
        (
            state.signal_value()?.clone_ref(py),
            state.equal.as_ref().map(|equal| equal.clone_ref(py)),
        )
    };
    if !equality::has_changed(previous.bind(py), value)? {
        return Ok(());
    }
    if let Some(equal) = equal {
        if equality::call_equal(equal.bind(py), previous.bind(py), value)? {
            return Ok(());
        }
    }
    {
        let mut state = node.borrow_mut();
        state.set_signal_value(value.clone().unbind())?;
        state.bump_version();
    }
    config::hook("updated", node.as_any())?;
    notify(node)
}

/// Notify observers unconditionally, without change detection.
pub fn signal_update(node: &Bound<'_, Variable>) -> PyResult<()> {
    {
        let mut state = node.borrow_mut();
        state.signal_value()?;
        state.bump_version();
    }
    config::hook("updated", node.as_any())?;
    notify(node)
}

/// Return a signal to a value and version it held before an `at()` context.
///
/// Versions are never reused, so the previous version still names exactly the
/// previous value. The global clock advances anyway, so a consumer that
/// refreshed inside the context cannot take the global fast path.
pub fn restore_signal(
    node: &Bound<'_, Variable>,
    value: &Bound<'_, PyAny>,
    version: u64,
) -> PyResult<()> {
    {
        let mut state = node.borrow_mut();
        state.set_signal_value(value.clone().unbind())?;
        state.version = version;
    }
    bump_global_version();
    config::hook("updated", node.as_any())?;
    notify(node)
}

/// Read a computed value, recomputing lazily when stale.
pub fn read_computed(node: &Bound<'_, Variable>) -> PyResult<Py<PyAny>> {
    let py = node.py();
    config::hook("read", node.as_any())?;
    let refreshed = ensure_uptodate(node);
    // Register the read even when the refresh raises, so the reader is
    // retried once this node's dependencies change.
    let tracked = tracking::track_read(node);
    refreshed?;
    tracked?;
    let (error, traceback, value) = {
        let state = node.borrow();
        let computed = state.computed()?;
        (
            computed.error.as_ref().map(|error| error.clone_ref(py)),
            computed
                .error_traceback
                .as_ref()
                .map(|traceback| traceback.clone_ref(py)),
            computed.value.clone_ref(py),
        )
    };
    match error {
        Some(error) => Err(reraise(py, error, traceback)),
        None => Ok(value),
    }
}

/// Re-raise a cached exception with its original traceback.
///
/// Resetting the traceback on every read keeps repeated reads from
/// accumulating frames.
fn reraise(py: Python<'_>, error: Py<PyAny>, traceback: Option<Py<PyAny>>) -> PyErr {
    let error = error.into_bound(py);
    let traceback = traceback.unwrap_or_else(|| py.None());
    match error.call_method1(intern!(py, "with_traceback"), (traceback,)) {
        Ok(error) => PyErr::from_value(error),
        Err(error) => error,
    }
}

/// Mark a computed value stale, and notify observers the first time.
pub fn computed_update(node: &Bound<'_, Variable>) -> PyResult<()> {
    let notify_observers = node.borrow_mut().computed_mut()?.invalidate(false);
    if notify_observers {
        notify(node)?;
    }
    Ok(())
}

/// Force a full recomputation on the next read, even if versions are unchanged.
pub fn computed_invalidate(node: &Bound<'_, Variable>) -> PyResult<()> {
    if !node.borrow_mut().computed_mut()?.invalidate(true) {
        return Ok(());
    }
    bump_global_version();
    notify(node)
}

/// Refresh this node if needed before a dependent reads its version.
///
/// Signals are always current, so this is a no-op for them.
pub fn ensure_uptodate(node: &Bound<'_, Variable>) -> PyResult<()> {
    enum Next {
        Done,
        Refresh,
        CheckDependencies(Vec<(Py<PyAny>, u64)>),
    }
    let py = node.py();
    let next = {
        let mut state = node.borrow_mut();
        match &mut state.node {
            Node::Signal(_) => return Ok(()),
            Node::Uninitialized => return Err(uninitialized()),
            Node::Computed(computed) => {
                // Fast path 1: already fresh.
                if computed.state == State::Fresh {
                    Next::Done
                } else {
                    // Any refresh attempt, successful or not, means observers
                    // must be told again the next time this node is invalidated.
                    computed.notified = false;
                    if computed.state == State::Stale {
                        if computed.global_version_seen == global_version() {
                            // Fast path 2: the graph has not changed since this
                            // node last became current, so the stale mark can be
                            // cleared without scanning dependencies.
                            computed.state = State::Fresh;
                            Next::Done
                        } else {
                            Next::CheckDependencies(computed.deps.committed(py))
                        }
                    } else {
                        Next::Refresh
                    }
                }
            }
        }
    };
    match next {
        Next::Done => Ok(()),
        Next::Refresh => refresh(node),
        // Fast path 3: stale, but no dependency version changed.
        Next::CheckDependencies(committed) => {
            if tracking::dependencies_changed(py, committed)? {
                refresh(node)
            } else {
                let mut state = node.borrow_mut();
                let computed = state.computed_mut()?;
                computed.state = State::Fresh;
                computed.global_version_seen = global_version();
                Ok(())
            }
        }
    }
}

/// State captured before an evaluation, needed to classify its outcome.
struct Evaluation {
    forced: bool,
    previous: Py<PyAny>,
    had_outcome: bool,
    had_error: bool,
    compute_fn: Py<PyAny>,
    restore_point: Option<RestorePoint>,
}

/// Re-evaluate a computed value and cache its outcome.
fn refresh(node: &Bound<'_, Variable>) -> PyResult<()> {
    let py = node.py();
    let evaluation = {
        let mut state = node.borrow_mut();
        let computed = state.computed_mut()?;
        if let Some(thread) = computed.computing {
            return Err(if thread == std::thread::current().id() {
                PyRuntimeError::new_err("Cycle detected while evaluating Computed")
            } else {
                PyRuntimeError::new_err("Computed is being evaluated on another thread")
            });
        }
        let evaluation = Evaluation {
            forced: computed.state == State::MustRefresh,
            previous: computed.value.clone_ref(py),
            had_outcome: computed.state != State::Uninitialized,
            had_error: computed.error.is_some(),
            compute_fn: computed.compute_fn.clone_ref(py),
            restore_point: computed.restore_point.take(),
        };
        computed.computing = Some(std::thread::current().id());
        computed.deps.start_refresh();
        evaluation
    };

    // 1) Evaluate with dependency tracking enabled.
    let outcome = {
        let _tracking = tracking::consumer_scope(node.as_any());
        let mut outcome = evaluation.compute_fn.bind(py).call0();
        if let Ok(value) = &outcome {
            if config::migration_warnings(py) {
                if let Err(error) = config::warn_computed_result(node.as_any(), value) {
                    outcome = Err(error);
                }
            }
        }
        outcome
    };

    // 2) Subscribe to what this run read, even if it raised.
    {
        let mut state = node.borrow_mut();
        let computed = state.computed_mut()?;
        computed.computing = None;
        computed.deps.commit_refresh(py, node.as_any())?;
    }

    let (next_value, next_error) = match outcome {
        Ok(value) => (Some(value.unbind()), None),
        Err(error) if error.is_instance_of::<PyException>(py) => (None, Some(error)),
        Err(error) => {
            // Control-flow exceptions abort evaluation rather than becoming
            // cached outcomes. The next read must retry despite committed deps.
            node.borrow_mut().computed_mut()?.require_refresh();
            return Err(error);
        }
    };

    // 3) A custom equality can declare a new value unchanged, which keeps the
    // previous object. Its reads are untracked and its errors are cached.
    let equal = node
        .borrow()
        .equal
        .as_ref()
        .map(|equal| equal.clone_ref(py));
    let mut next_value = next_value;
    let mut next_error = next_error;
    if let (Some(equal), Some(value)) = (equal, next_value.as_ref()) {
        let comparable = evaluation.had_outcome && !evaluation.had_error;
        if comparable && !evaluation.previous.bind(py).is(value.bind(py)) {
            match equality::call_equal(equal.bind(py), evaluation.previous.bind(py), value.bind(py))
            {
                Ok(true) => next_value = Some(evaluation.previous.clone_ref(py)),
                Ok(false) => {}
                Err(error) if error.is_instance_of::<PyException>(py) => {
                    next_value = None;
                    next_error = Some(error);
                }
                Err(error) => {
                    node.borrow_mut().computed_mut()?.require_refresh();
                    return Err(error);
                }
            }
        }
    }

    // 4) Cache the outcome. Every failed evaluation is a new outcome;
    // recovery changes it even if the value equals the last successful one.
    // Keep the original traceback so repeated reads do not accumulate frames.
    let error_value = next_error.map(|error| error.into_value(py).into_any());
    let error_traceback = match &error_value {
        Some(error) => Some(error.bind(py).getattr(intern!(py, "__traceback__"))?.unbind()),
        None => None,
    };
    let value = next_value.unwrap_or_else(|| py.None());
    let outcome_changed = !evaluation.had_outcome
        || evaluation.had_error
        || error_value.is_some()
        || equality::has_changed(evaluation.previous.bind(py), value.bind(py))?;

    let updated = {
        let mut state = node.borrow_mut();
        let computed = state.computed_mut()?;
        computed.error = error_value;
        computed.error_traceback = error_traceback;
        computed.state = State::Fresh;
        if outcome_changed {
            computed.value = value;
        } else if !evaluation.forced {
            computed.global_version_seen = global_version();
        }
        let updated = outcome_changed || evaluation.forced;
        if updated {
            let version = state.bump_version();
            state.computed_mut()?.global_version_seen = version;
        }
        updated
    };
    if updated {
        config::hook("updated", node.as_any())?;
    }

    // 5) A binding that was read inside `at()` returns to its pre-context
    // outcome when it resolves to that same value from that same source.
    if let Some(restore_point) = evaluation.restore_point {
        let failed = node.borrow().computed()?.error.is_some();
        if !evaluation.forced && !failed {
            apply_restore_point(node, restore_point)?;
        }
    }
    Ok(())
}

/// Return a binding to the value and version it had before an `at()` context.
fn apply_restore_point(node: &Bound<'_, Variable>, restore: RestorePoint) -> PyResult<()> {
    let py = node.py();
    let holder = node.getattr(intern!(py, "_holder"))?;
    let source = {
        let holder = holder.cast::<Variable>()?.borrow();
        holder.signal_value()?.clone_ref(py)
    };
    if !source.bind(py).is(restore.source.bind(py)) {
        return Ok(());
    }
    let source_version = restore
        .source
        .bind(py)
        .cast::<Variable>()?
        .borrow()
        .version;
    if source_version != restore.source_version {
        return Ok(());
    }
    let current = node.borrow().computed()?.value.clone_ref(py);
    if equality::has_changed(restore.value.bind(py), current.bind(py))? {
        return Ok(());
    }
    let mut state = node.borrow_mut();
    state.computed_mut()?.value = restore.value;
    state.version = restore.version;
    Ok(())
}

/// Arm the restore point a binding uses when its `at()` context exits.
pub fn arm_restore_point(node: &Bound<'_, Variable>, restore: RestorePoint) -> PyResult<()> {
    node.borrow_mut().computed_mut()?.restore_point = Some(restore);
    Ok(())
}

/// Notify every observer of `producer`; used by the scheduler.
pub fn notify_observers(producer: &Bound<'_, Variable>) -> PyResult<()> {
    observers::notify_all(producer)
}
