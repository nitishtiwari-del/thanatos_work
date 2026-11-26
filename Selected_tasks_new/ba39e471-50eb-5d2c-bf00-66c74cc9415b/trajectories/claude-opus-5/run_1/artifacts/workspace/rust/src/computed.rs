//! Cached computations and bindings.
//!
//! Copyright (c) 2024, Doug Mercer. Ported from the Python implementation of
//! `signified._reactive` (BSD-3-Clause).

use pyo3::exceptions::PyAttributeError;
use pyo3::prelude::*;
use pyo3::types::{PyDict, PyTuple};

use crate::node::{self, Variable};

/// Engine half of `signified.Computed`: a cached, lazily refreshed value.
///
/// All state lives in the [`Variable`] base, so the dependency engine can
/// treat signals and computed values alike.
#[pyclass(extends = Variable, subclass, module = "signified._core", name = "Computed")]
pub struct Computed;

#[pymethods]
impl Computed {
    #[new]
    #[pyo3(signature = (*_args, **_kwargs))]
    fn new(
        _args: &Bound<'_, PyTuple>,
        _kwargs: Option<&Bound<'_, PyDict>>,
    ) -> PyClassInitializer<Self> {
        PyClassInitializer::from(Variable::uninitialized()).add_subclass(Computed)
    }

    /// Install the computation. Called by `signified.Computed.__init__`.
    ///
    /// `binding` marks a node that resolves a replaceable source, which adds
    /// the `Binding.at(...)` restore behaviour to its refresh.
    #[pyo3(signature = (compute, equal = None, binding = false))]
    fn _initialize(
        slf: &Bound<'_, Self>,
        compute: Py<PyAny>,
        equal: Option<Py<PyAny>>,
        binding: bool,
    ) -> PyResult<()> {
        node::init_computed(slf.as_super(), compute, equal, binding)
    }

    /// The current value, recomputed lazily when stale.
    #[getter]
    fn value(slf: &Bound<'_, Self>) -> PyResult<Py<PyAny>> {
        node::read_computed(slf.as_super())
    }

    /// Select a plain value or follow a reactive source. Bindings only.
    #[setter]
    fn set_value(slf: &Bound<'_, Self>, value: &Bound<'_, PyAny>) -> PyResult<()> {
        if !slf.as_super().borrow().computed()?.is_binding() {
            return Err(PyAttributeError::new_err(
                "property 'value' of 'Computed' object has no setter",
            ));
        }
        slf.call_method1("set", (value,))?;
        Ok(())
    }

    /// Mark this computed value stale when notified by a dependency.
    fn update(slf: &Bound<'_, Self>) -> PyResult<()> {
        node::computed_update(slf.as_super())
    }

    /// Force a full recomputation on the next `.value` read.
    fn invalidate(slf: &Bound<'_, Self>) -> PyResult<()> {
        node::computed_invalidate(slf.as_super())
    }

    /// Subscribe an observer, ensuring dependency tracking is active first.
    ///
    /// Overrides `Variable.subscribe` to guarantee that this computed value
    /// has evaluated at least once before `observer` is added. After this call
    /// it is subscribed to all of its dependencies, so any subsequent change
    /// reaches `observer`.
    fn subscribe(slf: &Bound<'_, Self>, observer: &Bound<'_, PyAny>) -> PyResult<()> {
        let variable = slf.as_super();
        node::ensure_uptodate(variable)?;
        variable.borrow_mut().observers.add(observer)
    }

    /// The zero-argument function this value is computed from.
    #[getter]
    fn _compute_fn(slf: &Bound<'_, Self>) -> PyResult<Py<PyAny>> {
        let py = slf.py();
        Ok(slf.as_super().borrow().computed()?.compute_fn(py))
    }

    /// Read-only view of the engine state, for debugging and tests.
    #[getter]
    fn _impl(slf: &Bound<'_, Self>) -> ComputedState {
        ComputedState {
            owner: slf.clone().into_any().unbind(),
        }
    }
}

/// Read-only view of a computed value's internal engine state.
#[pyclass(module = "signified._core", name = "_ComputedState")]
pub struct ComputedState {
    owner: Py<PyAny>,
}

#[pymethods]
impl ComputedState {
    /// The producers this value currently depends on, in read order.
    #[getter]
    fn _deps(&self, py: Python<'_>) -> PyResult<Vec<Py<PyAny>>> {
        let owner = self.owner.bind(py).cast::<Variable>()?.borrow();
        Ok(owner.computed()?.dependencies(py))
    }

    /// Staleness: 0 fresh, 1 stale, 2 must refresh, 3 uninitialized.
    #[getter]
    fn _state(&self, py: Python<'_>) -> PyResult<u8> {
        let owner = self.owner.bind(py).cast::<Variable>()?.borrow();
        Ok(owner.computed()?.state() as u8)
    }

    /// The cached exception, if the last evaluation failed.
    #[getter]
    fn _error(&self, py: Python<'_>) -> PyResult<Option<Py<PyAny>>> {
        let owner = self.owner.bind(py).cast::<Variable>()?.borrow();
        Ok(owner.computed()?.error(py))
    }

    /// Whether observers have already been told this value is stale.
    #[getter]
    fn _notified(&self, py: Python<'_>) -> PyResult<bool> {
        let owner = self.owner.bind(py).cast::<Variable>()?.borrow();
        Ok(owner.computed()?.is_notified())
    }

    /// Whether an evaluation is in progress.
    #[getter]
    fn _is_computing(&self, py: Python<'_>) -> PyResult<bool> {
        let owner = self.owner.bind(py).cast::<Variable>()?.borrow();
        Ok(owner.computed()?.is_computing())
    }
}
