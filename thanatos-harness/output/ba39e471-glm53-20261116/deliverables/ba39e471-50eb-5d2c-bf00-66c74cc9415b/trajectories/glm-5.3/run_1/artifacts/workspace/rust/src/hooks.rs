//! Plugin hook dispatch.
//!
//! The engine reads `_core.config.hooks` for the object whose `created`,
//! `read`, `updated` and `named` attributes are the hook callers. When no
//! plugin is registered that attribute is `None` and no hook runs at all.

use std::sync::Mutex;

use pyo3::prelude::*;
use pyo3::types::PyDict;

use crate::state::Obj;

/// The hook caller object registered by the plugin manager, or `None`.
static HOOKS: Mutex<Option<Obj>> = Mutex::new(None);

/// Read the registered hook caller object.
pub fn hooks_object(py: Python<'_>) -> Option<Bound<'_, PyAny>> {
    HOOKS
        .lock()
        .expect("plugin hook lock poisoned")
        .as_ref()
        .map(|hooks| hooks.bind(py).clone())
}

/// Set or clear the registered hook caller object.
pub fn set_hooks(hooks: Option<Obj>) {
    *HOOKS.lock().expect("plugin hook lock poisoned") = hooks;
}

/// Call the `name` hook with `value` as its keyword argument.
///
/// A hook caller with no registered implementation is falsy, so a hook that
/// nobody implements never runs. A hooks object that does not carry the
/// attribute at all is treated the same way: the hook is simply not offered.
pub fn call(py: Python<'_>, name: &str, value: &Bound<'_, PyAny>) -> PyResult<()> {
    let Some(hooks) = hooks_object(py) else {
        return Ok(());
    };
    let Ok(caller) = hooks.getattr(name) else {
        return Ok(());
    };
    if !caller.is_truthy()? {
        return Ok(());
    }
    let kwargs = PyDict::new(py);
    kwargs.set_item("value", value)?;
    caller.call((), Some(&kwargs))?;
    Ok(())
}
