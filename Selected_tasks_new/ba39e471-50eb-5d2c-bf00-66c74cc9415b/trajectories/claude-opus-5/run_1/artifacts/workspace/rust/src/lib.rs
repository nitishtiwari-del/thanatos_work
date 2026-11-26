//! Native reactive engine for the `signified` Python package.
//!
//! The Python package under `src/signified` presents the public API; this
//! crate owns the reactive work: value storage, change detection, dependency
//! tracking, invalidation, notification, and effect scheduling.
//!
//! Copyright (c) 2024, Doug Mercer. Ported from the Python implementation of
//! `signified` (BSD-3-Clause).

use pyo3::prelude::*;

mod computed;
mod config;
mod effect;
mod equality;
mod node;
mod observers;
mod scheduler;
mod signal;
mod tracking;

/// Whether a computed value or effect is currently recording dependencies.
///
/// `False` outside any evaluation, including after an evaluation raised.
#[pyfunction]
fn is_tracking() -> bool {
    tracking::is_tracking()
}

/// Read without subscribing the enclosing computation or effect.
#[pyfunction]
fn untracked() -> tracking::Untracked {
    tracking::Untracked::new()
}

/// Defer effects until the outermost synchronous batch exits.
#[pyfunction]
fn batch() -> scheduler::Batch {
    scheduler::Batch::new()
}

/// Report whether a stored value was replaced by a different one.
///
/// Exact built-in scalars compare by value; other objects by identity.
#[pyfunction]
#[pyo3(name = "_has_changed")]
fn has_changed(previous: &Bound<'_, PyAny>, current: &Bound<'_, PyAny>) -> PyResult<bool> {
    equality::has_changed(previous, current)
}

/// Convert a value to `bool`, falling back to `value.all()` when ambiguous.
#[pyfunction]
#[pyo3(name = "_coerce_to_bool")]
fn coerce_to_bool(value: &Bound<'_, PyAny>) -> PyResult<bool> {
    equality::coerce_to_bool(value)
}

/// The current reactive version clock, which advances on every change.
#[pyfunction]
#[pyo3(name = "_global_version")]
fn global_version() -> u64 {
    node::global_version()
}

/// Build the context manager returned by `Binding.at(...)`.
#[pyfunction]
#[pyo3(name = "_binding_at")]
fn binding_at(binding: Py<PyAny>, holder: Py<PyAny>, temporary: Py<PyAny>) -> signal::BindingAt {
    signal::BindingAt::new(binding, holder, temporary)
}

#[pymodule]
#[pyo3(name = "_core")]
fn core(module: &Bound<'_, PyModule>) -> PyResult<()> {
    let py = module.py();
    module.add_class::<node::Variable>()?;
    module.add_class::<signal::Signal>()?;
    module.add_class::<computed::Computed>()?;
    module.add_class::<effect::Effect>()?;
    module.add_class::<config::Config>()?;
    module.add_class::<scheduler::Batch>()?;
    module.add_class::<tracking::Untracked>()?;
    module.add_class::<signal::SignalAt>()?;
    module.add_class::<signal::BindingAt>()?;
    module.add_class::<computed::ComputedState>()?;
    module.add_function(wrap_pyfunction!(is_tracking, module)?)?;
    module.add_function(wrap_pyfunction!(untracked, module)?)?;
    module.add_function(wrap_pyfunction!(batch, module)?)?;
    module.add_function(wrap_pyfunction!(has_changed, module)?)?;
    module.add_function(wrap_pyfunction!(coerce_to_bool, module)?)?;
    module.add_function(wrap_pyfunction!(global_version, module)?)?;
    module.add_function(wrap_pyfunction!(binding_at, module)?)?;
    module.add("config", config::config(py))?;
    Ok(())
}
