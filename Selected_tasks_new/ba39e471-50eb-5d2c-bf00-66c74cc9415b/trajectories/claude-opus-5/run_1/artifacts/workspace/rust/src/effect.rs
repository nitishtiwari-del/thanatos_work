//! Effects: callbacks re-run when their reactive dependencies change.
//!
//! Copyright (c) 2024, Doug Mercer. Ported from the Python implementation of
//! `signified._reactive` (BSD-3-Clause).

use pyo3::exceptions::PyTypeError;
use pyo3::prelude::*;
use pyo3::pyclass::{PyTraverseError, PyVisit};
use pyo3::types::{PyDict, PyTuple};

use crate::scheduler;
use crate::tracking::{self, DepState};

/// Engine half of `signified.Effect`.
#[pyclass(subclass, weakref, module = "signified._core", name = "Effect")]
pub struct Effect {
    callback: Option<Py<PyAny>>,
    active: bool,
    has_run: bool,
    deps: DepState,
}

impl Effect {
    pub fn is_active(&self) -> bool {
        self.active
    }

    /// Dependency bookkeeping, used while this effect is running.
    pub fn deps_mut(&mut self) -> &mut DepState {
        &mut self.deps
    }

    /// Queue a run of `effect`, as an upstream invalidation would.
    pub fn schedule(effect: &Bound<'_, PyAny>) -> PyResult<()> {
        scheduler::schedule(effect.cast::<Effect>()?)
    }

    /// Run the callback if its dependencies changed, then re-track them.
    pub fn run(effect: &Bound<'_, Effect>) -> PyResult<()> {
        let py = effect.py();
        let (has_run, committed) = {
            let state = effect.borrow();
            (state.has_run, state.deps.committed(py))
        };
        if has_run && !tracking::dependencies_changed(py, committed)? {
            return Ok(());
        }
        // Refreshing a dependency can dispose this effect through user code.
        if !effect.borrow().active {
            return Ok(());
        }
        let callback = {
            let mut state = effect.borrow_mut();
            let callback = match &state.callback {
                Some(callback) => callback.clone_ref(py),
                None => return Err(uninitialized()),
            };
            state.has_run = true;
            state.deps.start_refresh();
            callback
        };
        let result = {
            let _tracking = tracking::consumer_scope(effect.as_any());
            callback.bind(py).call0()
        };
        {
            let mut state = effect.borrow_mut();
            if state.active {
                // Subscribe to what this run read, even if it raised, so a
                // change to any of it retries the callback.
                state.deps.commit_refresh(py, effect.as_any())?;
            } else {
                state.deps.unsubscribe_all(py, effect.as_any());
            }
        }
        result?;
        // Also catches writes after a read during the first run, when
        // subscriptions did not exist yet.
        let retry = {
            let state = effect.borrow();
            state.active && state.deps.invalidated_since_read(py)?
        };
        if retry {
            scheduler::schedule(effect)?;
        }
        Ok(())
    }
}

#[pymethods]
impl Effect {
    #[new]
    #[pyo3(signature = (*_args, **_kwargs))]
    fn new(_args: &Bound<'_, PyTuple>, _kwargs: Option<&Bound<'_, PyDict>>) -> Self {
        Effect {
            callback: None,
            active: false,
            has_run: false,
            deps: DepState::default(),
        }
    }

    /// Install the callback and schedule the first run.
    ///
    /// Called by `signified.Effect.__init__`.
    fn _initialize(slf: &Bound<'_, Self>, callback: Py<PyAny>) -> PyResult<()> {
        {
            let mut state = slf.borrow_mut();
            state.callback = Some(callback);
            state.active = true;
            state.has_run = false;
        }
        scheduler::schedule(slf)
    }

    /// Schedule a run after dependency invalidation has finished.
    fn update(slf: &Bound<'_, Self>) -> PyResult<()> {
        scheduler::schedule(slf)
    }

    /// Stop this effect, including any pending run. Safe to repeat.
    fn dispose(slf: &Bound<'_, Self>) -> PyResult<()> {
        let py = slf.py();
        slf.borrow_mut().active = false;
        scheduler::discard(slf.as_ptr() as usize);
        slf.borrow_mut().deps.unsubscribe_all(py, slf.as_any());
        Ok(())
    }

    /// Whether this effect is still running on changes.
    #[getter]
    fn _active(&self) -> bool {
        self.active
    }

    /// The producers this effect currently depends on, in read order.
    #[getter]
    fn _deps(&self, py: Python<'_>) -> Vec<Py<PyAny>> {
        self.deps.deps(py)
    }

    fn __traverse__(&self, visit: PyVisit<'_>) -> Result<(), PyTraverseError> {
        visit.call(&self.callback)?;
        self.deps.traverse(&visit)
    }

    /// Break reference cycles once the collector declares this effect garbage.
    fn __clear__(&mut self) {
        self.active = false;
        self.callback = None;
        self.deps.clear();
    }

    /// Effects own a live subscription and cannot be duplicated.
    fn __copy__(&self) -> PyResult<()> {
        Err(cannot_be_copied())
    }

    /// Effects own a live subscription and cannot be duplicated.
    #[pyo3(signature = (_memo = None))]
    fn __deepcopy__(&self, _memo: Option<&Bound<'_, PyAny>>) -> PyResult<()> {
        Err(cannot_be_copied())
    }
}

fn cannot_be_copied() -> PyErr {
    PyTypeError::new_err("Effect objects cannot be copied; they own a live subscription")
}

fn uninitialized() -> PyErr {
    pyo3::exceptions::PyRuntimeError::new_err(
        "reactive state is unavailable because __init__ has not run on this object",
    )
}

