//! The native reactive engine of `signified`.
//!
//! This extension module holds the state and the algorithms of reactivity:
//! version bookkeeping, dependency tracking, invalidation, notification
//! waves, and the effect scheduler. The Python classes in the package are thin
//! subclasses of [`Variable`] and [`Effect`] that initialize engine state in
//! `__init__` and delegate every reactive operation to the functions here.

use pyo3::prelude::*;
use pyo3::types::PyType;

mod classes;
mod effect;
mod engine;
mod hooks;
mod ops;
mod sched;
mod state;

use classes::{BatchBlock, Config, Effect, RxNamespace, UntrackedBlock, Variable};

/// Whether a computed value or effect is currently evaluating and recording
/// dependencies.
///
/// This is `False` outside any evaluation, and also after an evaluation raised:
/// the engine winds its tracking state back on the way out.
#[pyfunction]
fn is_tracking() -> bool {
    sched::is_tracking()
}

/// Open a region of code whose changes are applied together.
///
/// The block defers effects and subscribed observers until the outermost
/// batch exits. This is the object the public `batch()` context manager enters
/// and exits.
#[pyfunction]
fn batch(py: Python<'_>) -> PyResult<Py<BatchBlock>> {
    Py::new(py, BatchBlock::begin())
}

/// Open a region of code whose reads are not recorded as dependencies.
///
/// The block keeps reads, hooks and errors behaving normally otherwise. This
/// is the object the public `untracked()` context manager enters and exits.
#[pyfunction]
fn untracked(py: Python<'_>) -> PyResult<Py<UntrackedBlock>> {
    Py::new(py, UntrackedBlock::begin())
}

/// Whether a previous and a current value count as a change.
///
/// Builtin scalars compare by value; other objects have to be different
/// objects. No user equality methods are invoked.
#[pyfunction]
fn has_changed(previous: &Bound<'_, PyAny>, current: &Bound<'_, PyAny>) -> bool {
    engine::has_changed(previous.py(), previous, current)
}

/// Convert a value to `bool`, including ambiguous array-like values.
///
/// Some array and series objects raise `ValueError` when coerced with
/// `bool(...)`; for those, the truth of all their elements is used instead, so
/// partial matches count as true.
#[pyfunction]
fn coerce_to_bool(py: Python<'_>, value: &Bound<'_, PyAny>) -> PyResult<bool> {
    match value.is_truthy() {
        Ok(truth) => Ok(truth),
        Err(err) if err.is_instance_of::<pyo3::exceptions::PyValueError>(py) => {
            value.call_method0("all")?.is_truthy()
        }
        Err(err) => Err(err),
    }
}

/// Whether an object takes part in reactivity, without reading its value.
#[pyfunction]
fn is_reactive(obj: &Bound<'_, PyAny>) -> bool {
    engine::is_reactive(obj)
}

/// Record the public classes the engine constructs values and effects through.
#[pyfunction]
#[pyo3(signature = (signal, computed, effect))]
fn set_classes(signal: &Bound<'_, PyType>, computed: &Bound<'_, PyType>, effect: &Bound<'_, PyType>, py: Python<'_>) {
    ops::set_classes(py, signal, computed, effect)
}

/// `Signal.__init__`: store a value and report the node as a signal.
#[pyfunction]
#[pyo3(signature = (obj, value, equal=None))]
fn init_signal(obj: &Bound<'_, PyAny>, value: &Bound<'_, PyAny>, equal: Option<&Bound<'_, PyAny>>, py: Python<'_>) -> PyResult<()> {
    engine::init_signal(obj, value, equal, py)
}

/// `Computed.__init__`: store the function and report the node as computed.
#[pyfunction]
#[pyo3(signature = (obj, function, equal=None))]
fn init_computed(obj: &Bound<'_, PyAny>, function: &Bound<'_, PyAny>, equal: Option<&Bound<'_, PyAny>>, py: Python<'_>) -> PyResult<()> {
    engine::init_computed(obj, function, equal, py)
}

/// `Binding.__init__`: follow a source, or wrap a plain value in a private
/// signal, and read the selection through an internal holder signal.
#[pyfunction]
fn init_binding(obj: &Bound<'_, PyAny>, source: &Bound<'_, PyAny>, py: Python<'_>) -> PyResult<()> {
    engine::init_binding(obj, source, py)
}

/// `Effect.__init__`: store the function and schedule the first run.
#[pyfunction]
fn init_effect(obj: &Bound<'_, PyAny>, function: &Bound<'_, PyAny>, py: Python<'_>) -> PyResult<()> {
    crate::effect::init(py, obj, function)
}

/// The source a binding currently follows, without resolving it.
#[pyfunction]
fn binding_source(obj: &Bound<'_, PyAny>, py: Python<'_>) -> PyResult<Py<PyAny>> {
    Ok(engine::binding_source(py, obj)?.unbind())
}

/// Follow a reactive source, including its future value changes.
#[pyfunction]
fn binding_select_source(obj: &Bound<'_, PyAny>, source: &Bound<'_, PyAny>, py: Python<'_>) -> PyResult<()> {
    engine::binding_select_source(py, obj, source)
}

/// `Binding.set()`: follow a reactive source, or select a private signal
/// holding a plain value.
#[pyfunction]
fn binding_set(obj: &Bound<'_, PyAny>, source: &Bound<'_, PyAny>, py: Python<'_>) -> PyResult<()> {
    engine::binding_set(py, obj, source)
}

/// `Binding.derive()`: build the next source from the exact pre-rebind source.
#[pyfunction]
fn binding_derive(obj: &Bound<'_, PyAny>, build: &Bound<'_, PyAny>, py: Python<'_>) -> PyResult<()> {
    engine::binding_derive(py, obj, build)
}

/// The Python module: the engine's entry points.
#[pymodule]
fn _core(m: &Bound<'_, PyModule>) -> PyResult<()> {
    m.add_class::<Variable>()?;
    m.add_class::<Effect>()?;
    m.add_class::<RxNamespace>()?;
    m.add("config", Py::new(m.py(), Config)?)?;
    m.add_function(wrap_pyfunction!(is_tracking, m)?)?;
    m.add_function(wrap_pyfunction!(batch, m)?)?;
    m.add_function(wrap_pyfunction!(untracked, m)?)?;
    m.add_function(wrap_pyfunction!(has_changed, m)?)?;
    m.add_function(wrap_pyfunction!(coerce_to_bool, m)?)?;
    m.add_function(wrap_pyfunction!(is_reactive, m)?)?;
    m.add_function(wrap_pyfunction!(set_classes, m)?)?;
    m.add_function(wrap_pyfunction!(init_signal, m)?)?;
    m.add_function(wrap_pyfunction!(init_computed, m)?)?;
    m.add_function(wrap_pyfunction!(init_binding, m)?)?;
    m.add_function(wrap_pyfunction!(init_effect, m)?)?;
    m.add_function(wrap_pyfunction!(binding_source, m)?)?;
    m.add_function(wrap_pyfunction!(binding_select_source, m)?)?;
    m.add_function(wrap_pyfunction!(binding_set, m)?)?;
    m.add_function(wrap_pyfunction!(binding_derive, m)?)?;
    Ok(())
}
