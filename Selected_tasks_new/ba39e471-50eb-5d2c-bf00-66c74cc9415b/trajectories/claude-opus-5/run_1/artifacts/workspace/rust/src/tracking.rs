//! Automatic dependency tracking for computed values and effects.
//!
//! Copyright (c) 2024, Doug Mercer. Ported from the Python implementation of
//! `signified._reactive` (BSD-3-Clause).

use std::cell::RefCell;
use std::collections::HashMap;

use pyo3::prelude::*;
use pyo3::pyclass::{PyTraverseError, PyVisit};

use crate::effect::Effect;
use crate::node::{self, Variable};

thread_local! {
    /// Consumers currently evaluating on this thread, innermost last.
    ///
    /// A read is attributed to the entry on top of the stack, so dependency
    /// subscriptions can be reconciled when the evaluation commits. `None`
    /// marks an `untracked()` region, in which reads are not attributed.
    /// The stack is per-thread, so one thread's evaluation never collects
    /// reads performed by another.
    static COMPUTE_STACK: RefCell<Vec<Option<Py<PyAny>>>> = const { RefCell::new(Vec::new()) };
}

/// Leaves the tracking region it opened, even if a panic unwinds through it.
#[must_use]
pub struct Scope;

impl Drop for Scope {
    fn drop(&mut self) {
        pop();
    }
}

/// Attribute reads to `consumer` until the returned scope is dropped.
pub fn consumer_scope(consumer: &Bound<'_, PyAny>) -> Scope {
    push_consumer(consumer);
    Scope
}

/// Stop attributing reads until the returned scope is dropped.
pub fn untracked_scope() -> Scope {
    push_untracked();
    Scope
}

/// Start attributing reads to `consumer`.
fn push_consumer(consumer: &Bound<'_, PyAny>) {
    COMPUTE_STACK.with_borrow_mut(|stack| stack.push(Some(consumer.clone().unbind())));
}

/// Start a region whose reads are not attributed to any consumer.
pub fn push_untracked() {
    COMPUTE_STACK.with_borrow_mut(|stack| stack.push(None));
}

/// Leave the innermost tracking region.
pub fn pop() {
    COMPUTE_STACK.with_borrow_mut(|stack| {
        stack.pop();
    });
}

/// Whether a computed value or effect is currently recording dependencies.
pub fn is_tracking() -> bool {
    COMPUTE_STACK.with_borrow(|stack| matches!(stack.last(), Some(Some(_))))
}

fn current_consumer(py: Python<'_>) -> Option<Py<PyAny>> {
    COMPUTE_STACK.with_borrow(|stack| {
        stack
            .last()
            .and_then(|entry| entry.as_ref().map(|consumer| consumer.clone_ref(py)))
    })
}

/// Register `producer` as a dependency of the consumer currently evaluating.
pub fn track_read(producer: &Bound<'_, Variable>) -> PyResult<()> {
    let py = producer.py();
    let Some(consumer) = current_consumer(py) else {
        // Reads outside an evaluation do not participate in dependency tracking.
        return Ok(());
    };
    let consumer = consumer.bind(py);
    if consumer.is(producer) {
        // Ignore self-reads to avoid self-dependency loops.
        return Ok(());
    }
    let version = producer.borrow().version;
    if let Ok(owner) = consumer.cast::<Variable>() {
        owner
            .borrow_mut()
            .computed_mut()?
            .deps_mut()
            .register(producer.as_any(), version);
    } else if let Ok(effect) = consumer.cast::<Effect>() {
        effect
            .borrow_mut()
            .deps_mut()
            .register(producer.as_any(), version);
    }
    Ok(())
}

/// A version that no node can ever have, used before an edge is committed.
const NO_VERSION: u64 = u64::MAX;

/// One edge between a consumer and one producer dependency.
///
/// Edges are reused across evaluations. `seen_token` records the evaluation
/// that last read the dependency, which lets a commit work as a single sweep.
struct Link {
    dep: Py<PyAny>,
    /// Producer version this consumer last committed to.
    version: u64,
    /// Producer version observed by the evaluation in progress.
    read_version: u64,
    /// Whether this consumer is subscribed to the producer.
    active: bool,
    seen_token: u64,
}

/// Dependency bookkeeping as mark-and-sweep over one ordered edge list.
///
/// Each consumer keeps its edges in read order, plus an index keyed by the
/// address of the producer. Every evaluation bumps a token, reads stamp their
/// edge with it, and [`DepState::commit_refresh`] walks the list once,
/// subscribing to stamped edges and dropping the rest. The index is safe to
/// key on an address because an edge holds its producer strongly.
#[derive(Default)]
pub struct DepState {
    links: Vec<Link>,
    index: HashMap<usize, usize>,
    token: u64,
}

impl DepState {
    /// Begin a new evaluation; reads after this stamp their edge.
    pub fn start_refresh(&mut self) {
        self.token += 1;
    }

    pub fn register(&mut self, dep: &Bound<'_, PyAny>, version: u64) {
        let key = dep.as_ptr() as usize;
        match self.index.get(&key) {
            Some(&position) => {
                let link = &mut self.links[position];
                link.seen_token = self.token;
                link.read_version = version;
            }
            None => {
                self.index.insert(key, self.links.len());
                self.links.push(Link {
                    dep: dep.clone().unbind(),
                    version: NO_VERSION,
                    read_version: version,
                    active: false,
                    seen_token: self.token,
                });
            }
        }
    }

    /// The producers this consumer currently depends on, in read order.
    pub fn deps(&self, py: Python<'_>) -> Vec<Py<PyAny>> {
        self.links
            .iter()
            .map(|link| link.dep.clone_ref(py))
            .collect()
    }

    /// The producers and the versions this consumer committed to.
    pub fn committed(&self, py: Python<'_>) -> Vec<(Py<PyAny>, u64)> {
        self.links
            .iter()
            .map(|link| (link.dep.clone_ref(py), link.version))
            .collect()
    }

    /// Subscribe to every dependency read this run and drop the rest.
    ///
    /// This runs after successful and failed runs alike, so a consumer always
    /// depends on exactly what its last run read before returning or raising.
    pub fn commit_refresh(
        &mut self,
        py: Python<'_>,
        subscriber: &Bound<'_, PyAny>,
    ) -> PyResult<()> {
        let token = self.token;
        let mut result = Ok(());
        let mut kept = Vec::with_capacity(self.links.len());
        for mut link in self.links.drain(..) {
            if link.seen_token == token {
                if !link.active {
                    // This dependency was already read. Subscribing must not
                    // evaluate it again if the callback subsequently mutated it.
                    let subscribed = node::subscribe(link.dep.bind(py), subscriber);
                    if subscribed.is_err() {
                        if result.is_ok() {
                            result = subscribed;
                        }
                    } else {
                        link.active = true;
                    }
                }
                link.version = link.read_version;
                kept.push(link);
            } else if link.active {
                node::unsubscribe(link.dep.bind(py), subscriber);
            }
        }
        self.reindex(kept);
        result
    }

    /// Check for consumer writes without evaluating user computations.
    ///
    /// Every edge was read this run, and a read clears a computed's notified
    /// flag, so a set flag means it was invalidated afterwards.
    pub fn invalidated_since_read(&self, py: Python<'_>) -> PyResult<bool> {
        for link in &self.links {
            let dep = link.dep.bind(py).cast::<Variable>()?.borrow();
            if link.version != dep.version || dep.is_notified_computed() {
                return Ok(true);
            }
        }
        Ok(false)
    }

    /// Forget every edge without unsubscribing.
    pub fn clear(&mut self) {
        self.links.clear();
        self.index.clear();
    }

    /// Visit the producers held strongly by this consumer, for the GC.
    pub fn traverse(&self, visit: &PyVisit<'_>) -> Result<(), PyTraverseError> {
        for link in &self.links {
            visit.call(&link.dep)?;
        }
        Ok(())
    }

    /// Unsubscribe from every producer and forget every edge.
    pub fn unsubscribe_all(&mut self, py: Python<'_>, subscriber: &Bound<'_, PyAny>) {
        for link in self.links.drain(..) {
            if link.active {
                node::unsubscribe(link.dep.bind(py), subscriber);
            }
        }
        self.index.clear();
    }

    fn reindex(&mut self, links: Vec<Link>) {
        self.index.clear();
        for (position, link) in links.iter().enumerate() {
            self.index.insert(link.dep.as_ptr() as usize, position);
        }
        self.links = links;
    }
}

/// Refresh stale computed dependencies, then report whether any version moved.
///
/// Takes a snapshot of the committed edges because refreshing a dependency
/// runs user code, which must not happen while the consumer is borrowed.
pub fn dependencies_changed(py: Python<'_>, committed: Vec<(Py<PyAny>, u64)>) -> PyResult<bool> {
    for (dep, version) in committed {
        let dep = dep.bind(py).cast::<Variable>()?;
        node::ensure_uptodate(dep)?;
        if version != dep.borrow().version {
            return Ok(true);
        }
    }
    Ok(false)
}

/// Context manager returned by `untracked()`.
#[pyclass(module = "signified._core", name = "_Untracked")]
pub struct Untracked {
    entered: bool,
}

impl Untracked {
    pub fn new() -> Self {
        Untracked { entered: false }
    }
}

#[pymethods]
impl Untracked {
    fn __enter__(&mut self) -> PyResult<()> {
        if self.entered {
            return Err(pyo3::exceptions::PyRuntimeError::new_err(
                "this untracked() context is already active",
            ));
        }
        self.entered = true;
        push_untracked();
        Ok(())
    }

    #[pyo3(signature = (*_args))]
    fn __exit__(&mut self, _args: &Bound<'_, pyo3::types::PyTuple>) -> bool {
        pop();
        false
    }
}
