//! Engine configuration: plugin hooks and migration diagnostics.
//!
//! Copyright (c) 2024, Doug Mercer. Ported from the Python implementation of
//! `signified` (BSD-3-Clause).

use pyo3::exceptions::PyAttributeError;
use pyo3::prelude::*;
use pyo3::sync::PyOnceLock;
use pyo3::types::PyDict;

/// Settings the engine consults on every reactive operation.
///
/// `signified.plugins` assigns `hooks` whenever a plugin is registered, and
/// `signified.migration` keeps `migration_warnings` in sync with its own flag.
#[pyclass(module = "signified._core", name = "Config")]
pub struct Config {
    /// Object whose `read`/`created`/`updated`/`named` attributes are called
    /// with the reactive value as the `value` keyword, or `None` for no hooks.
    #[pyo3(get, set)]
    hooks: Option<Py<PyAny>>,
    /// Whether `signified.migration` diagnostics are enabled.
    #[pyo3(get, set)]
    migration_warnings: bool,
}

#[pymethods]
impl Config {
    fn __repr__(&self) -> String {
        format!(
            "Config(hooks={}, migration_warnings={})",
            if self.hooks.is_some() { "<hooks>" } else { "None" },
            if self.migration_warnings { "True" } else { "False" }
        )
    }
}

static CONFIG: PyOnceLock<Py<Config>> = PyOnceLock::new();
static MIGRATION: PyOnceLock<Py<PyModule>> = PyOnceLock::new();

/// Return the process-wide configuration object.
pub fn config(py: Python<'_>) -> &Bound<'_, Config> {
    CONFIG
        .get_or_init(py, || {
            Py::new(
                py,
                Config {
                    hooks: None,
                    migration_warnings: false,
                },
            )
            .expect("failed to create the signified engine configuration")
        })
        .bind(py)
}

/// Return the registered hook object, if any plugin is active.
fn hooks(py: Python<'_>) -> Option<Py<PyAny>> {
    config(py).borrow().hooks.as_ref().map(|h| h.clone_ref(py))
}

/// Notify plugins that something happened to `value`.
///
/// Hook objects may implement any subset of the hooks; missing ones are
/// skipped. Errors raised by an implementation propagate to the caller that
/// triggered the hook.
pub fn hook(name: &str, value: &Bound<'_, PyAny>) -> PyResult<()> {
    let py = value.py();
    let Some(hooks) = hooks(py) else {
        return Ok(());
    };
    let callback = match hooks.bind(py).getattr(name) {
        Ok(callback) => callback,
        Err(error) if error.is_instance_of::<PyAttributeError>(py) => return Ok(()),
        Err(error) => return Err(error),
    };
    if callback.is_none() {
        return Ok(());
    }
    let kwargs = PyDict::new(py);
    kwargs.set_item("value", value)?;
    callback.call((), Some(&kwargs))?;
    Ok(())
}

/// Whether `signified.migration` diagnostics are enabled.
pub fn migration_warnings(py: Python<'_>) -> bool {
    config(py).borrow().migration_warnings
}

fn migration<'py>(py: Python<'py>) -> PyResult<&'py Bound<'py, PyModule>> {
    MIGRATION
        .get_or_try_init(py, || {
            PyModule::import(py, "signified.migration").map(|module| module.unbind())
        })
        .map(|module| module.bind(py))
}

/// Warn when a value stored in a `Signal` changed meaning in signified 0.6.
pub fn warn_signal_value(value: &Bound<'_, PyAny>) -> PyResult<()> {
    let py = value.py();
    migration(py)?.call_method1("_warn_signal_value", (value,))?;
    Ok(())
}

/// Warn when a `Computed` result changed meaning in signified 0.6.
pub fn warn_computed_result(owner: &Bound<'_, PyAny>, result: &Bound<'_, PyAny>) -> PyResult<()> {
    let py = owner.py();
    migration(py)?.call_method1("_warn_reactive_computed_result", (owner, result))?;
    Ok(())
}
