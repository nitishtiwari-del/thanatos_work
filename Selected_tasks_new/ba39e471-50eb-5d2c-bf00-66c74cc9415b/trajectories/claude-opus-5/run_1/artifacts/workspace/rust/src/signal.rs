//! Mutable reactive state.
//!
//! Copyright (c) 2024, Doug Mercer. Ported from the Python implementation of
//! `signified._reactive` (BSD-3-Clause).

use pyo3::exceptions::PyRuntimeError;
use pyo3::prelude::*;
use pyo3::types::{PyDict, PyTuple};

use crate::node::{self, RestorePoint, State, Variable};

/// Engine half of `signified.Signal`: a value plus change detection.
///
/// All state lives in the [`Variable`] base, so the dependency engine can
/// treat signals and computed values alike.
#[pyclass(extends = Variable, subclass, module = "signified._core", name = "Signal")]
pub struct Signal;

#[pymethods]
impl Signal {
    #[new]
    #[pyo3(signature = (*_args, **_kwargs))]
    fn new(
        _args: &Bound<'_, PyTuple>,
        _kwargs: Option<&Bound<'_, PyDict>>,
    ) -> PyClassInitializer<Self> {
        PyClassInitializer::from(Variable::uninitialized()).add_subclass(Signal)
    }

    /// Install the initial value. Called by `signified.Signal.__init__`.
    #[pyo3(signature = (value, equal = None))]
    fn _initialize(
        slf: &Bound<'_, Self>,
        value: &Bound<'_, PyAny>,
        equal: Option<Py<PyAny>>,
    ) -> PyResult<()> {
        node::init_signal(slf.as_super(), value, equal)
    }

    /// The current value.
    ///
    /// Reading returns the stored Python value. Assigning stores the new value
    /// and notifies observers if the value changed.
    #[getter]
    fn value(slf: &Bound<'_, Self>) -> PyResult<Py<PyAny>> {
        node::read_signal(slf.as_super())
    }

    #[setter]
    fn set_value(slf: &Bound<'_, Self>, value: &Bound<'_, PyAny>) -> PyResult<()> {
        node::write_signal(slf.as_super(), value)
    }

    /// Notify all observers unconditionally, without change detection.
    fn update(slf: &Bound<'_, Self>) -> PyResult<()> {
        node::signal_update(slf.as_super())
    }

    /// Force downstream recomputation. For a signal, the same as `update`.
    fn invalidate(slf: &Bound<'_, Self>) -> PyResult<()> {
        node::signal_update(slf.as_super())
    }

    /// Temporarily set the signal to `value` within a context.
    fn at(slf: &Bound<'_, Self>, value: Py<PyAny>) -> SignalAt {
        SignalAt {
            signal: slf.clone().into_any().unbind(),
            value,
            entered: false,
            before: None,
            before_version: 0,
            entered_version: 0,
        }
    }
}

/// Context manager returned by `Signal.at(...)`.
///
/// The previous value and version are restored on exit, so a dependent that
/// was not read inside the context is not left needing a recompute.
#[pyclass(module = "signified._core", name = "_SignalAt")]
pub struct SignalAt {
    signal: Py<PyAny>,
    value: Py<PyAny>,
    entered: bool,
    before: Option<Py<PyAny>>,
    before_version: u64,
    entered_version: u64,
}

#[pymethods]
impl SignalAt {
    fn __enter__(slf: &Bound<'_, Self>) -> PyResult<()> {
        let py = slf.py();
        let (signal, value) = {
            let mut state = slf.borrow_mut();
            if state.entered {
                return Err(already_active("Signal.at(...)"));
            }
            state.entered = true;
            (state.signal.clone_ref(py), state.value.clone_ref(py))
        };
        let signal = signal.bind(py).cast::<Variable>()?;
        {
            let before = signal.borrow().signal_value()?.clone_ref(py);
            let version = signal.borrow().version;
            let mut state = slf.borrow_mut();
            state.before = Some(before);
            state.before_version = version;
            state.entered_version = version;
        }
        node::write_signal(signal, value.bind(py))?;
        let version = signal.borrow().version;
        slf.borrow_mut().entered_version = version;
        Ok(())
    }

    #[pyo3(signature = (*_args))]
    fn __exit__(slf: &Bound<'_, Self>, _args: &Bound<'_, PyTuple>) -> PyResult<bool> {
        let py = slf.py();
        let (signal, before, before_version, entered_version) = {
            let state = slf.borrow();
            match &state.before {
                Some(before) => (
                    state.signal.clone_ref(py),
                    before.clone_ref(py),
                    state.before_version,
                    state.entered_version,
                ),
                // `__enter__` failed before it wrote, so nothing to restore.
                None => return Ok(false),
            }
        };
        let signal = signal.bind(py).cast::<Variable>()?;
        let version = signal.borrow().version;
        if version != entered_version {
            // The signal was written inside the context, so fall back to a
            // normal assignment of the previous value.
            node::write_signal(signal, before.bind(py))?;
        } else if entered_version != before_version {
            node::restore_signal(signal, before.bind(py), before_version)?;
        }
        Ok(false)
    }
}

/// Context manager returned by `Binding.at(...)`.
///
/// A binding read inside the context caches the temporary value under a new
/// version. On exit the binding is armed to return to the value and version
/// it had before, provided it resolves to that same value from that same,
/// unchanged source.
#[pyclass(module = "signified._core", name = "_BindingAt")]
pub struct BindingAt {
    binding: Py<PyAny>,
    holder: Py<PyAny>,
    temporary: Py<PyAny>,
    entered: bool,
    restore: Option<(Py<PyAny>, u64, Py<PyAny>, u64)>,
    holder_context: Option<Py<PyAny>>,
}

impl BindingAt {
    pub fn new(binding: Py<PyAny>, holder: Py<PyAny>, temporary: Py<PyAny>) -> Self {
        BindingAt {
            binding,
            holder,
            temporary,
            entered: false,
            restore: None,
            holder_context: None,
        }
    }
}

#[pymethods]
impl BindingAt {
    fn __enter__(slf: &Bound<'_, Self>) -> PyResult<()> {
        let py = slf.py();
        let (binding, holder, temporary) = {
            let mut state = slf.borrow_mut();
            if state.entered {
                return Err(already_active("Binding.at(...)"));
            }
            state.entered = true;
            (
                state.binding.clone_ref(py),
                state.holder.clone_ref(py),
                state.temporary.clone_ref(py),
            )
        };
        let binding = binding.bind(py).cast::<Variable>()?;
        let restore = {
            let state = binding.borrow();
            let computed = state.computed()?;
            // Only a binding with a current, successful outcome can return to it.
            let restorable = computed.state() == State::Fresh && computed.error(py).is_none();
            if restorable {
                let source = {
                    let holder = holder.bind(py).cast::<Variable>()?.borrow();
                    holder.signal_value()?.clone_ref(py)
                };
                let source_version = source
                    .bind(py)
                    .cast::<Variable>()?
                    .borrow()
                    .version;
                Some((computed.value(py), state.version, source, source_version))
            } else {
                None
            }
        };
        slf.borrow_mut().restore = restore;
        let context = holder.bind(py).call_method1("at", (temporary,))?;
        context.call_method0("__enter__")?;
        slf.borrow_mut().holder_context = Some(context.unbind());
        Ok(())
    }

    #[pyo3(signature = (*args))]
    fn __exit__(slf: &Bound<'_, Self>, args: &Bound<'_, PyTuple>) -> PyResult<bool> {
        let py = slf.py();
        let (binding, restore, context) = {
            let mut state = slf.borrow_mut();
            (
                state.binding.clone_ref(py),
                state.restore.take(),
                state.holder_context.take(),
            )
        };
        // Arm before the holder is restored, since its notification can run
        // effects that refresh this binding.
        if let Some((value, version, source, source_version)) = restore {
            let binding = binding.bind(py).cast::<Variable>()?;
            if binding.borrow().version != version {
                node::arm_restore_point(
                    binding,
                    RestorePoint {
                        value,
                        version,
                        source,
                        source_version,
                    },
                )?;
            }
        }
        if let Some(context) = context {
            context.bind(py).call_method1("__exit__", args)?;
        }
        Ok(false)
    }
}

fn already_active(what: &str) -> PyErr {
    PyRuntimeError::new_err(format!("this {what} context is already active"))
}
