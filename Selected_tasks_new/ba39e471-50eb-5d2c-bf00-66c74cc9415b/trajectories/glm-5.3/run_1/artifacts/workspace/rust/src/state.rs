//! Node state for the native reactive engine: per-node bookkeeping that the
//! engine mutates while a computation is running.
//!
//! All of this state is only ever touched while the GIL is held, and every
//! borrow of a [`RefCell`] is scoped inside a single helper that never calls
//! back into Python, so re-entrant access from a running computation cannot
//! observe a half-finished mutation.

use std::sync::{Mutex, MutexGuard};
use std::thread::ThreadId;

use pyo3::exceptions::PyBaseException;
use pyo3::prelude::*;
use pyo3::types::PyWeakrefReference;

pub type Obj = Py<PyAny>;

/// Which public engine class a node represents.
#[derive(Clone, Copy, PartialEq, Eq, Debug)]
pub enum Kind {
    Signal,
    Computed,
    Binding,
}

impl Kind {
    pub fn is_computed(self) -> bool {
        matches!(self, Kind::Computed | Kind::Binding)
    }
}

/// Laziness state for a computed value, ordered so higher values mean higher
/// invalidation priority.
#[derive(Clone, Copy, PartialEq, Eq, PartialOrd, Ord, Debug)]
pub enum CalcState {
    /// Value is current; no recomputation needed.
    Fresh,
    /// May be out of date; a dep-version check can save a recompute.
    Stale,
    /// Definitely out of date; recompute unconditionally on next read.
    MustRefresh,
    /// No cached outcome yet; compute on first read.
    Uninitialized,
}

/// One dependency edge between a consumer and a producer.
///
/// Links are reused across refreshes. `seen_token` records the refresh that
/// last read this dependency, which lets commit work as a single sweep.
pub struct DepLink {
    pub dep: Obj,
    pub version: u64,
    pub read_version: u64,
    pub active: bool,
    pub seen_token: u64,
}

/// Dependency bookkeeping as mark-and-sweep over an insertion-ordered list.
///
/// Each consumer keeps its dependency edges in insertion order. Every refresh
/// bumps a token; reads stamp their edge with it; commit walks the list once,
/// subscribing to stamped edges and dropping unstamped ones.
#[derive(Default)]
pub struct DepState {
    pub links: Vec<DepLink>,
    pub token: u64,
}

impl DepState {
    pub fn start_refresh(&mut self) {
        self.token += 1;
    }

    pub fn register(&mut self, dep: Obj, dep_version: u64) {
        let token = self.token;
        match self.links.iter_mut().find(|link| link.dep.is(&dep)) {
            Some(link) => {
                link.seen_token = token;
                link.read_version = dep_version;
            }
            None => self.links.push(DepLink {
                dep,
                version: 0,
                read_version: dep_version,
                active: false,
                seen_token: token,
            }),
        }
    }

    /// Producers this consumer currently depends on, in insertion order.
    pub fn deps(&self, py: Python<'_>) -> Vec<Obj> {
        self.links.iter().map(|link| link.dep.clone_ref(py)).collect()
    }
}

/// State shared by every reactive value.
pub struct Common {
    /// The stored value; `None` is the placeholder an unevaluated computed value holds.
    pub value: Option<Obj>,
    pub equal: Option<Obj>,
    pub name: String,
    pub version: u64,
    /// Weak observer references; `None` entries are tombstones of removed or dead observers.
    pub observers: Vec<Option<Py<PyWeakrefReference>>>,
}

impl Common {
    pub fn new() -> Self {
        Self {
            value: None,
            equal: None,
            name: String::new(),
            version: 0,
            observers: Vec::new(),
        }
    }
}

/// Cached outcome of a computation, used by `Computed` and `Binding`.
pub struct ComputedState {
    pub compute_fn: Option<Obj>,
    pub state: CalcState,
    pub global_version_seen: i64,
    pub notified: bool,
    pub error: Option<Py<PyBaseException>>,
    pub error_traceback: Option<Obj>,
    pub computing_thread: Option<ThreadId>,
    pub deps: DepState,
}

impl ComputedState {
    pub fn new() -> Self {
        Self {
            compute_fn: None,
            state: CalcState::Uninitialized,
            global_version_seen: -1,
            notified: false,
            error: None,
            error_traceback: None,
            computing_thread: None,
            deps: DepState::default(),
        }
    }
}

/// The restore point a `Binding` arms while an `at()` context is active.
pub struct RestorePoint {
    pub value: Obj,
    pub version: u64,
    pub source: Obj,
    pub source_version: u64,
}

/// Extra state only a `Binding` keeps.
pub struct BindingState {
    /// Private signal created by `set()` for plain values, if any.
    pub owned: Option<Obj>,
    /// Internal signal holding the current source selection.
    pub holder: Option<Obj>,
    pub restore_point: Option<RestorePoint>,
}

impl BindingState {
    pub fn new() -> Self {
        Self {
            owned: None,
            holder: None,
            restore_point: None,
        }
    }
}

/// Everything the engine knows about one reactive value.
pub struct NodeInner {
    /// `None` until `__init__` has run for the public class.
    pub kind: Option<Kind>,
    /// Name of the public class this node was created with, for error messages.
    pub class_name: String,
    pub common: Common,
    pub computed: ComputedState,
    pub binding: BindingState,
    /// Guards against re-entering a `Signal.at()` context on the same signal.
    pub at_active: bool,
}

impl NodeInner {
    pub fn uninitialized() -> Self {
        Self {
            kind: None,
            class_name: String::new(),
            common: Common::new(),
            computed: ComputedState::new(),
            binding: BindingState::new(),
            at_active: false,
        }
    }

    pub fn kind_or_err(&self) -> PyResult<Kind> {
        self.kind.ok_or_else(|| {
            PyErr::new::<pyo3::exceptions::PyRuntimeError, _>(format!(
                "{}.__init__ must be called before its value can be used",
                self.class_name
            ))
        })
    }
}

/// Everything the engine knows about one effect.
pub struct EffectInner {
    pub initialized: bool,
    pub function: Option<Obj>,
    pub deps: DepState,
    pub active: bool,
    pub has_run: bool,
}

impl EffectInner {
    pub fn uninitialized() -> Self {
        Self {
            initialized: false,
            function: None,
            deps: DepState::default(),
            active: false,
            has_run: false,
        }
    }

    pub fn init_or_err(&self) -> PyResult<()> {
        if self.initialized {
            Ok(())
        } else {
            Err(PyErr::new::<pyo3::exceptions::PyRuntimeError, _>(
                "Effect.__init__ must be called before it can be used",
            ))
        }
    }
}

/// A node's state, as stored inside the pyclass.
///
/// The engine reads and mutates this state while holding the GIL, in short
/// scoped sections that never call back into Python; the mutex is what lets
/// the same data live in a class Python can hold from any thread. Poisoning
/// only happens if a panic strikes inside a section, and every section either
/// completes a whole update or leaves the state untouched, so the guard
/// recovers instead of spreading the failure.
pub struct NodeState(Mutex<NodeInner>);

impl NodeState {
    pub fn new(inner: NodeInner) -> Self {
        Self(Mutex::new(inner))
    }

    pub fn lock(&self) -> MutexGuard<'_, NodeInner> {
        match self.0.lock() {
            Ok(guard) => guard,
            Err(poisoned) => poisoned.into_inner(),
        }
    }
}

/// An effect's state, as stored inside the pyclass.
pub struct EffectState(Mutex<EffectInner>);

impl EffectState {
    pub fn new(inner: EffectInner) -> Self {
        Self(Mutex::new(inner))
    }

    pub fn lock(&self) -> MutexGuard<'_, EffectInner> {
        match self.0.lock() {
            Ok(guard) => guard,
            Err(poisoned) => poisoned.into_inner(),
        }
    }
}
