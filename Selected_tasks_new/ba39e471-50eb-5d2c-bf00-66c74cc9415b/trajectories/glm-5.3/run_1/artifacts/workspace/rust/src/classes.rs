//! The Python-visible classes of the reactive engine.
//!
//! `Variable` carries the state of every reactive value — a signal, a computed
//! value, or a binding — and its methods dispatch on that kind. `Effect` holds
//! a callback and its dependencies. Both are subclassable so the public Python
//! classes can build on them, and both support weak references, which is what
//! lets the engine observe without keeping anything alive.


use pyo3::class::PyVisit;
use pyo3::exceptions::{PyAttributeError, PyTypeError};
use pyo3::prelude::*;
use pyo3::pyclass::PyTraverseError;
use pyo3::types::{PyAny, PyDict, PyModule, PyString, PyTuple, PyType};
use pyo3::PyTypeInfo;

use crate::effect;
use crate::engine;
use crate::ops;
use crate::sched;
use crate::state::{EffectInner, EffectState, Kind, NodeInner, NodeState, Obj};

// ---------------------------------------------------------------------------
// Subclass protection
// ---------------------------------------------------------------------------

/// Reject a subclass that overrides an engine-owned method.
///
/// The engine reads values and sends notifications natively, so an overriding
/// subclass would silently never be consulted; refusing the class keeps that
/// failure out of production code. Every class between the new subclass and
/// the engine base is checked, so a mixin that supplies the override is caught
/// as well. The engine base itself, and anything it derives from, may define
/// the methods — they are the implementations being protected.
fn check_subclass<'py, Base: PyTypeInfo>(cls: &Bound<'py, PyType>, names: &[&str]) -> PyResult<()> {
    let py = cls.py();
    let engine_base = Base::type_object(py);
    let mro = cls.mro();
    // The engine base is what supplies these methods, and so is everything it
    // derives from; every other class in the resolution order — the new class
    // itself, the public classes, and any mixin — must leave them alone.
    let engine_ancestry: Vec<usize> = engine_base
        .mro()
        .iter()
        .map(|entry| entry.as_ptr() as usize)
        .collect();
    let name_of = |entry: &Bound<'_, PyAny>| -> String {
        entry
            .clone()
            .cast_into::<PyType>()
            .ok()
            .and_then(|class| class.name().ok().and_then(|name| name.to_str().ok().map(str::to_string)))
            .unwrap_or_default()
    };
    for entry in mro.iter() {
        if engine_ancestry.contains(&(entry.as_ptr() as usize)) {
            continue;
        }
        let class_dict = entry.getattr("__dict__")?;
        for name in names {
            if class_dict.contains(name)? {
                return Err(PyTypeError::new_err(format!(
                    "cannot subclass {}: {} overrides {}",
                    engine_base.name()?.to_str().unwrap_or("Variable"),
                    name_of(cls.as_any()),
                    name
                )));
            }
        }
    }
    Ok(())
}

/// Chain to the next `__init_subclass__`, exactly as `super()` would have.
///
/// Python adds base classes of its own — a class with type parameters gets
/// `Generic` as an implicit base, and it is `Generic.__init_subclass__` that
/// records the parameters. Calling through `super` keeps that working while
/// this class's own check runs first.
fn chain_init_subclass<'py, Base: PyTypeInfo>(
    cls: &Bound<'py, PyType>,
    args: &Bound<'_, PyTuple>,
    kwargs: Option<&Bound<'_, PyDict>>,
) -> PyResult<()> {
    let py = cls.py();
    let super_type = Base::type_object(py);
    let super_instance = ops::builtin_function(py, "super")?.call1((super_type, cls))?;
    let next = super_instance.getattr("__init_subclass__")?;
    // The method is already bound to the class being created, so the arguments
    // it was given are forwarded as they arrived.
    next.call(args, kwargs)?;
    Ok(())
}

const VARIABLE_OVERRIDES: &[&str] = &["value", "update", "notify"];
const EFFECT_OVERRIDES: &[&str] = &["update"];

// ---------------------------------------------------------------------------
// Variable
// ---------------------------------------------------------------------------

/// Base class of every reactive value: `Signal`, `Computed` and `Binding`.
///
/// The Python layer defines those public classes on top of this one; the engine
/// state lives here and the reactive work happens in the extension.
#[pyclass(subclass, weakref)]
pub struct Variable {
    /// Engine state of this value; `kind` is unset until `__init__` runs.
    pub state: NodeState,
}

/// Helper to read the kind of a node for dispatch, reporting uninitialized
/// objects with the error the engine defines for them.
fn kind_of(node: &Bound<'_, PyAny>) -> PyResult<Kind> {
    engine::node_of(node)?.state.lock().kind_or_err()
}

#[pymethods]
impl Variable {
    /// Create the uninitialized shell of a reactive value.
    ///
    /// The public classes initialize it in `__init__`, matching how Python
    /// constructs objects; using a value before that reports which `__init__`
    /// is missing.
    #[new]
    #[pyo3(signature = (*_args, **_kwargs))]
    fn new(_args: &Bound<'_, PyTuple>, _kwargs: Option<&Bound<'_, PyDict>>) -> Self {
        Self {
            state: NodeState::new(NodeInner::uninitialized()),
        }
    }

    /// Refuse subclasses that override the engine's entry points.
    #[classmethod]
    #[pyo3(signature = (*args, **kwargs))]
    fn __init_subclass__(cls: &Bound<'_, PyType>, args: &Bound<'_, PyTuple>, kwargs: Option<&Bound<'_, PyDict>>) -> PyResult<()> {
        check_subclass::<Self>(cls, VARIABLE_OVERRIDES)?;
        chain_init_subclass::<Self>(cls, args, kwargs)
    }

    /// The current value.
    ///
    /// Reading it registers this value as a dependency of whatever is
    /// computing; writing it stores a new value and notifies observers when it
    /// changed.
    #[getter]
    fn value(slf: &Bound<'_, Self>, py: Python<'_>) -> PyResult<Py<PyAny>> {
        let node = slf.as_any();
        match kind_of(node)? {
            Kind::Signal => Ok(engine::signal_read(py, node)?.unbind()),
            Kind::Computed | Kind::Binding => Ok(engine::computed_read(py, node)?.unbind()),
        }
    }

    #[setter]
    fn set_value(slf: &Bound<'_, Self>, py: Python<'_>, value: &Bound<'_, PyAny>) -> PyResult<()> {
        let node = slf.as_any();
        match kind_of(node)? {
            Kind::Signal => engine::signal_write(py, node, value),
            Kind::Binding => engine::binding_set(py, node, value),
            Kind::Computed => Err(PyAttributeError::new_err(format!(
                "property 'value' of '{}' object has no setter",
                engine::type_name(node, "Computed")
            ))),
        }
    }

    /// Subscribe an observer to this value.
    ///
    /// Subscribing to a computed value first brings it up to date, so the
    /// subscription starts from its current outcome and misses nothing.
    fn subscribe(slf: &Bound<'_, Self>, py: Python<'_>, observer: &Bound<'_, PyAny>) -> PyResult<Py<PyAny>> {
        engine::subscribe(py, slf.as_any(), observer)?;
        Ok(slf.clone().into_any().unbind())
    }

    /// Unsubscribe an observer, cancelling any run it was waiting for.
    fn unsubscribe(slf: &Bound<'_, Self>, py: Python<'_>, observer: &Bound<'_, PyAny>) -> PyResult<()> {
        engine::unsubscribe(py, slf.as_any(), observer);
        Ok(())
    }

    /// Notify all observers by calling their update method.
    fn notify(slf: &Bound<'_, Self>, py: Python<'_>) -> PyResult<()> {
        engine::notify(py, slf.as_any())
    }

    /// Tell this value that something it depends on changed.
    ///
    /// A signal notifies unconditionally; a computed value is marked stale and
    /// notifies when this is the first invalidation of the current wave.
    fn update(slf: &Bound<'_, Self>, py: Python<'_>) -> PyResult<()> {
        engine::update(py, slf.as_any())
    }

    /// Force downstream recomputation, bypassing optimization caches.
    ///
    /// For a signal this is equivalent to `update`; for a computed value it
    /// guarantees a full re-evaluation even when tracked dependency versions
    /// appear unchanged.
    fn invalidate(slf: &Bound<'_, Self>, py: Python<'_>) -> PyResult<()> {
        let node = slf.as_any();
        match kind_of(node)? {
            Kind::Signal => engine::update(py, node),
            Kind::Computed | Kind::Binding => engine::force_invalidate(py, node),
        }
    }

    /// Refresh this value if needed before a dependent reads its version.
    fn _ensure_uptodate(slf: &Bound<'_, Self>, py: Python<'_>) -> PyResult<()> {
        let node = slf.as_any();
        match kind_of(node)? {
            Kind::Signal => Ok(()),
            Kind::Computed | Kind::Binding => engine::ensure_uptodate(py, node),
        }
    }

    /// Assign a human-readable name, used by plugins and formatted output.
    fn with_name(slf: &Bound<'_, Self>, py: Python<'_>, name: String) -> PyResult<Py<PyAny>> {
        let node = slf.as_any();
        engine::node_of(node)?.state.lock().common.name = name;
        crate::hooks::call(py, "named", node)?;
        Ok(slf.clone().into_any().unbind())
    }

    /// The number of live observers of this value.
    ///
    /// Observers that were garbage collected are not counted.
    fn _observer_count(slf: &Bound<'_, Self>, py: Python<'_>) -> PyResult<usize> {
        let node = slf.as_any();
        let owner = engine::node_of(node)?;
        Ok(engine::observer_count(py, &owner))
    }

    /// Temporarily set this value, restoring it when the context exits.
    ///
    /// A `Signal` swaps its stored value for `value`; a `Binding` follows a
    /// temporary private signal. Both restore the previous value and version,
    /// so a dependent that was not read inside the context is not left needing
    /// a recompute.
    fn at(slf: &Bound<'_, Self>, py: Python<'_>, value: &Bound<'_, PyAny>) -> PyResult<Py<PyAny>> {
        let node = slf.as_any();
        match kind_of(node)? {
            Kind::Signal => {
                let block = SignalAtBlock {
                    signal: slf.clone().into_any().unbind(),
                    value: value.clone().unbind(),
                    state: None,
                };
                Ok(Py::new(py, block)?.into_any())
            }
            Kind::Binding => {
                let block = BindingAtBlock {
                    binding: slf.clone().into_any().unbind(),
                    value: value.clone().unbind(),
                    state: None,
                };
                Ok(Py::new(py, block)?.into_any())
            }
            Kind::Computed => Err(PyAttributeError::new_err(format!(
                "'{}' object has no attribute 'at'",
                engine::type_name(node, "Computed")
            ))),
        }
    }

    /// The reactive values the last evaluation of this value depends on.
    #[getter]
    fn _deps(slf: &Bound<'_, Self>, py: Python<'_>) -> PyResult<Py<PyAny>> {
        let owner = engine::node_of(slf.as_any())?;
        let deps = {
            let inner = owner.state.lock();
            match inner.kind {
                Some(Kind::Signal) => Vec::new(),
                _ => inner.computed.deps.deps(py),
            }
        };
        Ok(PyTuple::new(py, deps)?.into_any().unbind())
    }

    /// The stored value, without change detection or tracking.
    #[getter]
    fn _value(slf: &Bound<'_, Self>, py: Python<'_>) -> PyResult<Py<PyAny>> {
        let owner = engine::node_of(slf.as_any())?;
        let value = {
            let inner = owner.state.lock();
            inner.kind_or_err()?;
            inner.common.value.clone()
        };
        Ok(value.unwrap_or_else(|| py.None()))
    }

    /// The bookkeeping version of this value.
    #[getter]
    fn _version(slf: &Bound<'_, Self>, _py: Python<'_>) -> PyResult<u64> {
        let owner = engine::node_of(slf.as_any())?;
        let version = {
            let inner = owner.state.lock();
            inner.kind_or_err()?;
            inner.common.version
        };
        Ok(version)
    }

    /// The live observers of this value.
    #[getter]
    fn _observers(slf: &Bound<'_, Self>, py: Python<'_>) -> PyResult<Py<PyAny>> {
        let owner = engine::node_of(slf.as_any())?;
        let observers = engine::live_observers(py, &owner);
        Ok(PyTuple::new(py, observers)?.into_any().unbind())
    }

    /// The human-readable name of this value.
    #[getter]
    fn _name(slf: &Bound<'_, Self>, _py: Python<'_>) -> PyResult<String> {
        let owner = engine::node_of(slf.as_any())?;
        let name = {
            let inner = owner.state.lock();
            inner.kind_or_err()?;
            inner.common.name.clone()
        };
        Ok(name)
    }

    #[setter]
    fn set_name(slf: &Bound<'_, Self>, name: Option<String>) -> PyResult<()> {
        let owner = engine::node_of(slf.as_any())?;
        let mut inner = owner.state.lock();
        inner.kind_or_err()?;
        inner.common.name = name.unwrap_or_default();
        Ok(())
    }

    /// The custom equality of this value, if one is set.
    #[getter]
    fn _equal(slf: &Bound<'_, Self>, py: Python<'_>) -> PyResult<Py<PyAny>> {
        let owner = engine::node_of(slf.as_any())?;
        let equal = {
            let inner = owner.state.lock();
            inner.kind_or_err()?;
            inner.common.equal.clone()
        };
        Ok(equal.unwrap_or_else(|| py.None()))
    }

    #[setter]
    fn set_equal(slf: &Bound<'_, Self>, equal: Option<Bound<'_, PyAny>>) -> PyResult<()> {
        let owner = engine::node_of(slf.as_any())?;
        let mut inner = owner.state.lock();
        inner.kind_or_err()?;
        inner.common.equal = equal.map(|equal| equal.unbind());
        Ok(())
    }

    fn __traverse__(&self, visit: PyVisit<'_>) -> Result<(), PyTraverseError> {
        // The engine never allocates a Python object while a state lock is
        // held, so collection cannot run while this lock is held either; the
        // references the collector needs are all reachable through it.
        let inner = self.state.lock();
        if let Some(value) = &inner.common.value {
            visit.call(value)?;
        }
        if let Some(equal) = &inner.common.equal {
            visit.call(equal)?;
        }
        for slot in &inner.common.observers {
            if let Some(reference) = slot {
                visit.call(reference)?;
            }
        }
        if let Some(function) = &inner.computed.compute_fn {
            visit.call(function)?;
        }
        if let Some(error) = &inner.computed.error {
            visit.call(error)?;
        }
        if let Some(traceback) = &inner.computed.error_traceback {
            visit.call(traceback)?;
        }
        for link in &inner.computed.deps.links {
            visit.call(&link.dep)?;
        }
        if let Some(owned) = &inner.binding.owned {
            visit.call(owned)?;
        }
        if let Some(holder) = &inner.binding.holder {
            visit.call(holder)?;
        }
        if let Some(restore_point) = &inner.binding.restore_point {
            visit.call(&restore_point.value)?;
            visit.call(&restore_point.source)?;
        }
        Ok(())
    }

    /// Access reactive helper operations on this value.
    #[getter]
    fn rx(slf: &Bound<'_, Self>, py: Python<'_>) -> PyResult<Py<PyAny>> {
        Ok(Py::new(py, RxNamespace { source: slf.clone().into_any().unbind() })?.into_any())
    }

    /// Represent the object in a way that shows the inner value.
    fn __repr__(slf: &Bound<'_, Self>, py: Python<'_>) -> PyResult<String> {
        let value = engine::read_value(py, slf.as_any())?;
        Ok(format!("<{:?}>", value))
    }

    /// Return a string of the current value.
    fn __str__(slf: &Bound<'_, Self>, py: Python<'_>) -> PyResult<String> {
        let value = engine::read_value(py, slf.as_any())?;
        Ok(value.to_string())
    }

    /// Format the variable with custom display options.
    fn __format__(slf: &Bound<'_, Self>, py: Python<'_>, format_spec: &str) -> PyResult<String> {
        let node = slf.as_any();
        if format_spec.is_empty() {
            let value = engine::read_value(py, node)?;
            return Ok(format!("<{value}>"));
        }
        let class_name = engine::type_name(node, "Variable");
        let identity = node.as_ptr() as usize;
        if format_spec == "n" {
            let name = engine::node_of(node)?.state.lock().common.name.clone();
            return Ok(if name.is_empty() {
                format!("{class_name}(id={identity})")
            } else {
                name
            });
        }
        if format_spec == "d" {
            let value = engine::read_value(py, node)?;
            let name = engine::node_of(node)?.state.lock().common.name.clone();
            let name_part = if name.is_empty() {
                String::new()
            } else {
                format!("name='{name}', ")
            };
            return Ok(format!("{class_name}({name_part}value={value:?}, id={identity})"));
        }
        let object_format = py.get_type::<PyAny>().getattr("__format__")?;
        let formatted = object_format.call1((node, format_spec))?;
        Ok(formatted.extract::<String>()?)
    }

    /// Proxy attribute access on the wrapped value.
    fn __getattr__(slf: &Bound<'_, Self>, py: Python<'_>, name: &str) -> PyResult<Py<PyAny>> {
        if name.starts_with("__") && name.ends_with("__") {
            return Err(PyAttributeError::new_err(name.to_string()));
        }
        let node = slf.as_any();
        // Reading `value` here is a tracked read, so the derived attribute
        // depends on this value exactly like the Python implementation's.
        let value = engine::read_value(py, node)?;
        if !value.hasattr(name)? {
            let class_name = engine::type_name(node, "Variable");
            return Err(PyAttributeError::new_err(format!(
                "'{class_name}' object has no attribute '{name}'"
            )));
        }
        let function = ops::builtin_function(py, "getattr")?;
        let name = PyString::new(py, name).into_any();
        Ok(ops::computed_call(py, &function, vec![node.clone(), name])?)
    }

    /// Forward an attribute write to the wrapped value and notify.
    ///
    /// Private names and the wrapper's own attributes are assigned on the
    /// wrapper. Any other name must already exist on the wrapped value; the
    /// write is applied there and observers are notified, exactly like
    /// `signal[key] = value`. Unknown names raise `AttributeError` instead of
    /// silently creating an attribute on the wrapper.
    fn __setattr__(slf: &Bound<'_, Self>, py: Python<'_>, name: &str, value: &Bound<'_, PyAny>) -> PyResult<()> {
        let node = slf.as_any();
        if name != "value" && !name.starts_with('_') && !node.get_type().hasattr(name)? {
            let kind = kind_of(node)?;
            if kind == Kind::Signal {
                let wrapped = engine::read_value(py, node)?;
                if !wrapped.hasattr(name)? {
                    let wrapped_type = engine::type_name(&wrapped, "?");
                    return Err(PyAttributeError::new_err(format!(
                        "'{wrapped_type}' object has no attribute '{name}'"
                    )));
                }
                wrapped.setattr(name, value)?;
                return engine::update(py, node);
            }
        }
        generic_setattr(py, node, name, value)
    }

    /// Set an item on the wrapped `list` or `dict` and notify observers.
    fn __setitem__(slf: &Bound<'_, Self>, py: Python<'_>, key: &Bound<'_, PyAny>, value: &Bound<'_, PyAny>) -> PyResult<()> {
        let node = slf.as_any();
        let kind = kind_of(node)?;
        if kind == Kind::Signal {
            let wrapped = engine::read_value(py, node)?;
            if is_list_or_dict(&wrapped) {
                wrapped.set_item(key, value)?;
                return engine::update(py, node);
            }
            let wrapped_type = engine::type_name(&wrapped, "?");
            return Err(PyTypeError::new_err(format!(
                "'{wrapped_type}' object does not support item assignment"
            )));
        }
        let class_name = engine::type_name(node, "Variable");
        Err(PyTypeError::new_err(format!(
            "'{class_name}' object does not support item assignment"
        )))
    }

    /// Delete an item from the wrapped `list` or `dict` and notify observers.
    fn __delitem__(slf: &Bound<'_, Self>, py: Python<'_>, key: &Bound<'_, PyAny>) -> PyResult<()> {
        let node = slf.as_any();
        let kind = kind_of(node)?;
        if kind == Kind::Signal {
            let wrapped = engine::read_value(py, node)?;
            if is_list_or_dict(&wrapped) {
                wrapped.del_item(key)?;
                return engine::update(py, node);
            }
            let wrapped_type = engine::type_name(&wrapped, "?");
            return Err(PyTypeError::new_err(format!(
                "'{wrapped_type}' object does not support item deletion"
            )));
        }
        let class_name = engine::type_name(node, "Variable");
        Err(PyTypeError::new_err(format!(
            "'{class_name}' object does not support item deletion"
        )))
    }

    /// Reactive values opt out of NumPy's ufunc dispatch.
    ///
    /// Deferring to the reflected operators gives a single reactive result
    /// instead of an object-dtype array of them; `np.sin(reactive)` raises,
    /// and `reactive.rx.map(np.sin)` is the supported spelling.
    #[classattr]
    fn __array_ufunc__() -> Option<Py<PyAny>> {
        None
    }

    /// Mark instances as taking part in reactivity.
    #[classattr]
    const _IS_REACTIVE: bool = true;

    /// Hash reactive values by identity.
    ///
    /// Defining the comparison operators fills the rich-comparison slot, which
    /// would otherwise leave the class unhashable; the hash stays the identity
    /// one so reactive values work as dictionary keys and set members.
    fn __hash__(slf: &Bound<'_, Self>) -> u64 {
        engine::object_id(slf.as_any()) as u64
    }

    /// Reactive values cannot be copied.
    ///
    /// A copy would share the engine state of the original or diverge from it
    /// in ways the engine cannot track, so `copy.copy` and `copy.deepcopy`
    /// both refuse.
    fn __copy__(slf: &Bound<'_, Self>, _py: Python<'_>) -> PyResult<Py<PyAny>> {
        let class_name = engine::type_name(slf.as_any(), "Variable");
        Err(PyTypeError::new_err(format!(
            "{class_name} cannot be copied; create a new Signal, Computed, or Binding instead"
        )))
    }

    fn __deepcopy__(slf: &Bound<'_, Self>, _py: Python<'_>, _memo: &Bound<'_, PyAny>) -> PyResult<Py<PyAny>> {
        let class_name = engine::type_name(slf.as_any(), "Variable");
        Err(PyTypeError::new_err(format!(
            "{class_name} cannot be copied; create a new Signal, Computed, or Binding instead"
        )))
    }

    /// Display this value in IPython, updating the output as it changes.
    fn _ipython_display_(slf: &Bound<'_, Self>, py: Python<'_>) -> PyResult<()> {
        let node = slf.as_any();
        // IPython calls this hook itself, so importing it here is safe.
        let display = PyModule::import(py, "IPython.display")?.getattr("display")?;
        let kwargs = PyDict::new(py);
        kwargs.set_item("display_id", true)?;
        let handle = display.call((engine::read_value(py, node)?,), Some(&kwargs))?;
        let observer_module = PyModule::import(py, "signified._ipython")?;
        let observer_class = observer_module.getattr("IPythonObserver")?;
        observer_class.call1((node, handle))?;
        Ok(())
    }
    /// Return a reactive value for the sum of this value and `other`.
    fn __add__(slf: &Bound<'_, Self>, py: Python<'_>, other: &Bound<'_, PyAny>) -> PyResult<Py<PyAny>> {
        binary_op(py, slf.as_any(), other, "add")
    }
    /// Return a reactive value for the bitwise AND of this value and `other`.
    fn __and__(slf: &Bound<'_, Self>, py: Python<'_>, other: &Bound<'_, PyAny>) -> PyResult<Py<PyAny>> {
        binary_op(py, slf.as_any(), other, "and_")
    }
    /// Return a reactive value for the floordiv of this value by `other`.
    fn __floordiv__(slf: &Bound<'_, Self>, py: Python<'_>, other: &Bound<'_, PyAny>) -> PyResult<Py<PyAny>> {
        binary_op(py, slf.as_any(), other, "floordiv")
    }
    /// Return a reactive value for the left shift of this value by `other`.
    fn __lshift__(slf: &Bound<'_, Self>, py: Python<'_>, other: &Bound<'_, PyAny>) -> PyResult<Py<PyAny>> {
        binary_op(py, slf.as_any(), other, "lshift")
    }
    /// Return a reactive value for the matrix product of this value and `other`.
    fn __matmul__(slf: &Bound<'_, Self>, py: Python<'_>, other: &Bound<'_, PyAny>) -> PyResult<Py<PyAny>> {
        binary_op(py, slf.as_any(), other, "matmul")
    }
    /// Return a reactive value for the remainder of this value by `other`.
    fn __mod__(slf: &Bound<'_, Self>, py: Python<'_>, other: &Bound<'_, PyAny>) -> PyResult<Py<PyAny>> {
        binary_op(py, slf.as_any(), other, "mod")
    }
    /// Return a reactive value for the product of this value and `other`.
    fn __mul__(slf: &Bound<'_, Self>, py: Python<'_>, other: &Bound<'_, PyAny>) -> PyResult<Py<PyAny>> {
        binary_op(py, slf.as_any(), other, "mul")
    }
    /// Return a reactive value for the bitwise OR of this value and `other`.
    fn __or__(slf: &Bound<'_, Self>, py: Python<'_>, other: &Bound<'_, PyAny>) -> PyResult<Py<PyAny>> {
        binary_op(py, slf.as_any(), other, "or_")
    }
    /// Return a reactive value for this value raised to `other`.
    ///
    /// Python passes the third `pow()` argument through this slot; raising the
    /// value is the only supported form, so a modular power is rejected.
    fn __pow__(
        slf: &Bound<'_, Self>,
        py: Python<'_>,
        other: &Bound<'_, PyAny>,
        modulo: Option<&Bound<'_, PyAny>>,
    ) -> PyResult<Py<PyAny>> {
        reject_modular_pow(slf.as_any(), modulo)?;
        binary_op(py, slf.as_any(), other, "pow")
    }
    /// Return a reactive value for the right shift of this value by `other`.
    fn __rshift__(slf: &Bound<'_, Self>, py: Python<'_>, other: &Bound<'_, PyAny>) -> PyResult<Py<PyAny>> {
        binary_op(py, slf.as_any(), other, "rshift")
    }
    /// Return a reactive value for the difference of this value and `other`.
    fn __sub__(slf: &Bound<'_, Self>, py: Python<'_>, other: &Bound<'_, PyAny>) -> PyResult<Py<PyAny>> {
        binary_op(py, slf.as_any(), other, "sub")
    }
    /// Return a reactive value for the division of this value by `other`.
    fn __truediv__(slf: &Bound<'_, Self>, py: Python<'_>, other: &Bound<'_, PyAny>) -> PyResult<Py<PyAny>> {
        binary_op(py, slf.as_any(), other, "truediv")
    }
    /// Return a reactive value for the bitwise XOR of this value and `other`.
    fn __xor__(slf: &Bound<'_, Self>, py: Python<'_>, other: &Bound<'_, PyAny>) -> PyResult<Py<PyAny>> {
        binary_op(py, slf.as_any(), other, "xor")
    }
    /// Return a reactive value for whether this value is less than `other`.
    fn __lt__(slf: &Bound<'_, Self>, py: Python<'_>, other: &Bound<'_, PyAny>) -> PyResult<Py<PyAny>> {
        binary_op(py, slf.as_any(), other, "lt")
    }
    /// Return a reactive value for whether this value is at most `other`.
    fn __le__(slf: &Bound<'_, Self>, py: Python<'_>, other: &Bound<'_, PyAny>) -> PyResult<Py<PyAny>> {
        binary_op(py, slf.as_any(), other, "le")
    }
    /// Return a reactive value for whether this value is greater than `other`.
    fn __gt__(slf: &Bound<'_, Self>, py: Python<'_>, other: &Bound<'_, PyAny>) -> PyResult<Py<PyAny>> {
        binary_op(py, slf.as_any(), other, "gt")
    }
    /// Return a reactive value for whether this value is at least `other`.
    fn __ge__(slf: &Bound<'_, Self>, py: Python<'_>, other: &Bound<'_, PyAny>) -> PyResult<Py<PyAny>> {
        binary_op(py, slf.as_any(), other, "ge")
    }
    /// Return a reactive value for the sum of `other` and this value.
    fn __radd__(slf: &Bound<'_, Self>, py: Python<'_>, other: &Bound<'_, PyAny>) -> PyResult<Py<PyAny>> {
        binary_op(py, other, slf.as_any(), "add")
    }
    /// Return a reactive value for the bitwise AND of `other` and this value.
    fn __rand__(slf: &Bound<'_, Self>, py: Python<'_>, other: &Bound<'_, PyAny>) -> PyResult<Py<PyAny>> {
        binary_op(py, other, slf.as_any(), "and_")
    }
    /// Return a reactive value for the floordiv of `other` by this value.
    fn __rfloordiv__(slf: &Bound<'_, Self>, py: Python<'_>, other: &Bound<'_, PyAny>) -> PyResult<Py<PyAny>> {
        binary_op(py, other, slf.as_any(), "floordiv")
    }
    /// Return a reactive value for the left shift of `other` by this value.
    fn __rlshift__(slf: &Bound<'_, Self>, py: Python<'_>, other: &Bound<'_, PyAny>) -> PyResult<Py<PyAny>> {
        binary_op(py, other, slf.as_any(), "lshift")
    }
    /// Return a reactive value for the matrix product of `other` and this value.
    fn __rmatmul__(slf: &Bound<'_, Self>, py: Python<'_>, other: &Bound<'_, PyAny>) -> PyResult<Py<PyAny>> {
        binary_op(py, other, slf.as_any(), "matmul")
    }
    /// Return a reactive value for the remainder of `other` by this value.
    fn __rmod__(slf: &Bound<'_, Self>, py: Python<'_>, other: &Bound<'_, PyAny>) -> PyResult<Py<PyAny>> {
        binary_op(py, other, slf.as_any(), "mod")
    }
    /// Return a reactive value for the product of `other` and this value.
    fn __rmul__(slf: &Bound<'_, Self>, py: Python<'_>, other: &Bound<'_, PyAny>) -> PyResult<Py<PyAny>> {
        binary_op(py, other, slf.as_any(), "mul")
    }
    /// Return a reactive value for the bitwise OR of `other` and this value.
    fn __ror__(slf: &Bound<'_, Self>, py: Python<'_>, other: &Bound<'_, PyAny>) -> PyResult<Py<PyAny>> {
        binary_op(py, other, slf.as_any(), "or_")
    }
    /// Return a reactive value for `other` raised to this value.
    fn __rpow__(
        slf: &Bound<'_, Self>,
        py: Python<'_>,
        other: &Bound<'_, PyAny>,
        modulo: Option<&Bound<'_, PyAny>>,
    ) -> PyResult<Py<PyAny>> {
        reject_modular_pow(slf.as_any(), modulo)?;
        binary_op(py, other, slf.as_any(), "pow")
    }
    /// Return a reactive value for the right shift of `other` by this value.
    fn __rrshift__(slf: &Bound<'_, Self>, py: Python<'_>, other: &Bound<'_, PyAny>) -> PyResult<Py<PyAny>> {
        binary_op(py, other, slf.as_any(), "rshift")
    }
    /// Return a reactive value for the difference of `other` and this value.
    fn __rsub__(slf: &Bound<'_, Self>, py: Python<'_>, other: &Bound<'_, PyAny>) -> PyResult<Py<PyAny>> {
        binary_op(py, other, slf.as_any(), "sub")
    }
    /// Return a reactive value for the division of `other` by this value.
    fn __rtruediv__(slf: &Bound<'_, Self>, py: Python<'_>, other: &Bound<'_, PyAny>) -> PyResult<Py<PyAny>> {
        binary_op(py, other, slf.as_any(), "truediv")
    }
    /// Return a reactive value for the bitwise XOR of `other` and this value.
    fn __rxor__(slf: &Bound<'_, Self>, py: Python<'_>, other: &Bound<'_, PyAny>) -> PyResult<Py<PyAny>> {
        binary_op(py, other, slf.as_any(), "xor")
    }
    /// Return a reactive value for the divmod of this value and `other`.
    fn __divmod__(slf: &Bound<'_, Self>, py: Python<'_>, other: &Bound<'_, PyAny>) -> PyResult<Py<PyAny>> {
        let function = ops::builtin_function(py, "divmod")?;
        ops::computed_call(py, &function, vec![slf.as_any().clone(), other.clone()])
    }

    /// Return a reactive value for the divmod of `other` and this value.
    fn __rdivmod__(slf: &Bound<'_, Self>, py: Python<'_>, other: &Bound<'_, PyAny>) -> PyResult<Py<PyAny>> {
        let function = ops::builtin_function(py, "divmod")?;
        ops::computed_call(py, &function, vec![other.clone(), slf.as_any().clone()])
    }

    /// Return a reactive value for the absolute value of this value.
    fn __abs__(slf: &Bound<'_, Self>, py: Python<'_>) -> PyResult<Py<PyAny>> {
        let function = ops::builtin_function(py, "abs")?;
        ops::computed_map(py, &function, slf.as_any())
    }

    /// Return a reactive value for the rounded value of this value.
    #[pyo3(signature = (ndigits = None))]
    fn __round__(slf: &Bound<'_, Self>, py: Python<'_>, ndigits: Option<Bound<'_, PyAny>>) -> PyResult<Py<PyAny>> {
        let function = ops::builtin_function(py, "round")?;
        let ndigits = ndigits.unwrap_or_else(|| py.None().into_bound(py));
        let name = PyString::new(py, "ndigits").into_any().unbind();
        ops::computed_call_with_kwargs(py, &function, vec![slf.as_any().clone()], vec![(name, ndigits)])
    }

    /// Return a reactive value for the ceiling of this value.
    fn __ceil__(slf: &Bound<'_, Self>, py: Python<'_>) -> PyResult<Py<PyAny>> {
        let function = ops::math_function(py, "ceil")?;
        ops::computed_map(py, &function, slf.as_any())
    }

    /// Return a reactive value for the floor of this value.
    fn __floor__(slf: &Bound<'_, Self>, py: Python<'_>) -> PyResult<Py<PyAny>> {
        let function = ops::math_function(py, "floor")?;
        ops::computed_map(py, &function, slf.as_any())
    }

    /// Return a reactive value for the truncated value of this value.
    fn __trunc__(slf: &Bound<'_, Self>, py: Python<'_>) -> PyResult<Py<PyAny>> {
        let function = ops::math_function(py, "trunc")?;
        ops::computed_map(py, &function, slf.as_any())
    }

    /// Return a reactive value for the bitwise inversion of this value.
    fn __invert__(slf: &Bound<'_, Self>, py: Python<'_>) -> PyResult<Py<PyAny>> {
        let function = ops::operator_function(py, "inv")?;
        ops::computed_map(py, &function, slf.as_any())
    }

    /// Return a reactive value for the negation of this value.
    fn __neg__(slf: &Bound<'_, Self>, py: Python<'_>) -> PyResult<Py<PyAny>> {
        let function = ops::operator_function(py, "neg")?;
        ops::computed_map(py, &function, slf.as_any())
    }

    /// Return a reactive value for the positive of this value.
    fn __pos__(slf: &Bound<'_, Self>, py: Python<'_>) -> PyResult<Py<PyAny>> {
        let function = ops::operator_function(py, "pos")?;
        ops::computed_map(py, &function, slf.as_any())
    }

    /// Return a reactive value for the item of this value at `key`.
    fn __getitem__(slf: &Bound<'_, Self>, py: Python<'_>, key: &Bound<'_, PyAny>) -> PyResult<Py<PyAny>> {
        let function = ops::operator_function(py, "getitem")?;
        ops::computed_call(py, &function, vec![slf.as_any().clone(), key.clone()])
    }

    /// Return a reactive value for calling this value with `args` and `kwargs`.
    #[pyo3(signature = (*args, **kwargs))]
    fn __call__(slf: &Bound<'_, Self>, py: Python<'_>, args: &Bound<'_, PyTuple>, kwargs: Option<&Bound<'_, PyDict>>) -> PyResult<Py<PyAny>> {
        let positional = args.iter().map(|arg| arg.into_any()).collect::<Vec<_>>();
        let mut call_kwargs = Vec::new();
        if let Some(kwargs) = kwargs {
            for (key, value) in kwargs.iter() {
                call_kwargs.push((key, value));
            }
        }
        ops::computed_call_value(py, slf.as_any(), positional, call_kwargs)
    }
}

/// Assign an attribute the way Python's own machinery would.
///
/// This is what lets `signal.value = x` reach the property setter and
/// `signal._name = x` reach the name setter, instead of being intercepted by
/// the forwarding logic.
fn generic_setattr(py: Python<'_>, node: &Bound<'_, PyAny>, name: &str, value: &Bound<'_, PyAny>) -> PyResult<()> {
    let name = PyString::new(py, name).into_any();
    let result = unsafe {
        pyo3::ffi::PyObject_GenericSetAttr(node.as_ptr(), name.as_ptr(), value.as_ptr())
    };
    if result != 0 {
        return Err(PyErr::fetch(py));
    }
    Ok(())
}

/// Whether a wrapped value is a `list` or a `dict`.
fn is_list_or_dict(wrapped: &Bound<'_, PyAny>) -> bool {
    wrapped.is_instance_of::<pyo3::types::PyList>() || wrapped.is_instance_of::<pyo3::types::PyDict>()
}

// ---------------------------------------------------------------------------
// Effect
// ---------------------------------------------------------------------------

/// Run a function for its side effects and re-run it whenever its reactive
/// dependencies change.
///
/// Any reactive value read inside the function is tracked automatically. The
/// effect stays active as long as something holds a reference to it; the
/// engine observes it weakly, so a discarded effect stops running.
#[pyclass(subclass, weakref)]
pub struct Effect {
    /// Engine state of this effect; unset until `__init__` runs.
    pub state: EffectState,
}

#[pymethods]
impl Effect {
    /// Create the uninitialized shell of an effect.
    #[new]
    #[pyo3(signature = (*_args, **_kwargs))]
    fn new(_args: &Bound<'_, PyTuple>, _kwargs: Option<&Bound<'_, PyDict>>) -> Self {
        Self {
            state: EffectState::new(EffectInner::uninitialized()),
        }
    }

    /// Refuse subclasses that override the engine's entry points.
    #[classmethod]
    #[pyo3(signature = (*args, **kwargs))]
    fn __init_subclass__(cls: &Bound<'_, PyType>, args: &Bound<'_, PyTuple>, kwargs: Option<&Bound<'_, PyDict>>) -> PyResult<()> {
        check_subclass::<Self>(cls, EFFECT_OVERRIDES)?;
        chain_init_subclass::<Self>(cls, args, kwargs)
    }

    /// The effect itself, which is its own owner for dependency bookkeeping.
    #[getter]
    fn _owner(slf: &Bound<'_, Self>) -> Py<PyAny> {
        slf.clone().into_any().unbind()
    }

    /// Schedule a run after dependency invalidation has finished.
    fn update(slf: &Bound<'_, Self>, py: Python<'_>) -> PyResult<()> {
        effect::update(py, slf.as_any())
    }

    /// Run the effect now if any of its dependencies changed.
    fn _run(slf: &Bound<'_, Self>, py: Python<'_>) -> PyResult<()> {
        effect::run(py, slf.as_any())
    }

    /// Stop this effect, including any pending run. Safe to repeat.
    fn dispose(slf: &Bound<'_, Self>, py: Python<'_>) -> PyResult<()> {
        effect::dispose(py, slf.as_any())
    }

    /// Unsubscribe from every dependency and forget them.
    fn _clear_dependencies(slf: &Bound<'_, Self>, py: Python<'_>) -> PyResult<()> {
        effect::clear_dependencies(py, slf.as_any())
    }

    /// The reactive values the last run of this effect depends on.
    #[getter]
    fn _deps(slf: &Bound<'_, Self>, py: Python<'_>) -> PyResult<Py<PyAny>> {
        let owner = effect::effect_of(slf.as_any())?;
        let deps = owner.state.lock().deps.deps(py);
        Ok(PyTuple::new(py, deps)?.into_any().unbind())
    }

    /// An effect is a bookkeeping object, not a value; copying one is refused.
    fn __copy__(slf: &Bound<'_, Self>, _py: Python<'_>) -> PyResult<Py<PyAny>> {
        let class_name = engine::type_name(slf.as_any(), "Effect");
        Err(PyTypeError::new_err(format!("{class_name} cannot be copied")))
    }

    fn __deepcopy__(slf: &Bound<'_, Self>, _py: Python<'_>, _memo: &Bound<'_, PyAny>) -> PyResult<Py<PyAny>> {
        let class_name = engine::type_name(slf.as_any(), "Effect");
        Err(PyTypeError::new_err(format!("{class_name} cannot be copied")))
    }

    fn __traverse__(&self, visit: PyVisit<'_>) -> Result<(), PyTraverseError> {
        let inner = self.state.lock();
        if let Some(function) = &inner.function {
            visit.call(function)?;
        }
        for link in &inner.deps.links {
            visit.call(&link.dep)?;
        }
        Ok(())
    }
}

// ---------------------------------------------------------------------------
// The reactive namespace
// ---------------------------------------------------------------------------

/// Reactive helper operations on one value.
///
/// Constructed as `value.rx`; the methods here are the spelled-out operations
/// that operators cannot express, such as `map`, `where` and `with_equal`.
#[pyclass]
pub struct RxNamespace {
    source: Obj,
}

impl RxNamespace {
    fn source<'py>(&self, py: Python<'py>) -> Bound<'py, PyAny> {
        self.source.bind(py).clone()
    }
}

#[pymethods]
impl RxNamespace {
    /// Return a reactive value for `function(source.value)`.
    fn map(&self, py: Python<'_>, function: &Bound<'_, PyAny>) -> PyResult<Py<PyAny>> {
        ops::computed_map(py, function, &self.source(py))
    }

    /// Run an effect that applies `function` to `source.value` on every change.
    fn effect(&self, py: Python<'_>, function: &Bound<'_, PyAny>) -> PyResult<Py<PyAny>> {
        ops::effect_call(py, function, &self.source(py))
    }

    /// Observe the current value with `function`, passing it through unchanged.
    fn tap(&self, py: Python<'_>, function: &Bound<'_, PyAny>) -> PyResult<Py<PyAny>> {
        ops::computed_tap(py, function, &self.source(py))
    }

    /// Set or clear the custom equality of the source value.
    fn with_equal(&self, py: Python<'_>, equal: Option<Bound<'_, PyAny>>) -> PyResult<Py<PyAny>> {
        let source = self.source(py);
        match equal {
            None => {
                let owner = engine::node_of(&source)?;
                owner.state.lock().common.equal = None;
            }
            Some(equal) if equal.is_callable() => {
                let owner = engine::node_of(&source)?;
                owner.state.lock().common.equal = Some(equal.unbind());
            }
            Some(_) => return Err(PyTypeError::new_err("equal must be callable or None")),
        }
        Ok(self.source.clone_ref(py).into_any())
    }

    /// Return a reactive value for `len(source.value)`.
    fn len(&self, py: Python<'_>) -> PyResult<Py<PyAny>> {
        let function = ops::builtin_function(py, "len")?;
        ops::computed_map(py, &function, &self.source(py))
    }

    /// Return a reactive value for identity check `source.value is other`.
    fn is_(&self, py: Python<'_>, other: &Bound<'_, PyAny>) -> PyResult<Py<PyAny>> {
        let function = ops::operator_function(py, "is_")?;
        ops::computed_call(py, &function, vec![self.source(py), other.clone()])
    }

    /// Return a reactive value for identity check `source.value is not other`.
    fn is_not(&self, py: Python<'_>, other: &Bound<'_, PyAny>) -> PyResult<Py<PyAny>> {
        let function = ops::operator_function(py, "is_not")?;
        ops::computed_call(py, &function, vec![self.source(py), other.clone()])
    }

    /// Return a reactive value for containment check `source.value in container`.
    fn in_(&self, py: Python<'_>, container: &Bound<'_, PyAny>) -> PyResult<Py<PyAny>> {
        let function = ops::operator_function(py, "contains")?;
        ops::computed_call(py, &function, vec![container.clone(), self.source(py)])
    }

    /// Return a reactive value for whether `other` is in `source.value`.
    fn contains(&self, py: Python<'_>, other: &Bound<'_, PyAny>) -> PyResult<Py<PyAny>> {
        let function = ops::operator_function(py, "contains")?;
        ops::computed_call(py, &function, vec![self.source(py), other.clone()])
    }

    /// Return a reactive value for whether `source.value == other`.
    fn eq(&self, py: Python<'_>, other: &Bound<'_, PyAny>) -> PyResult<Py<PyAny>> {
        let function = ops::operator_function(py, "eq")?;
        ops::computed_call(py, &function, vec![self.source(py), other.clone()])
    }

    /// Return a reactive value for whether `source.value != other`.
    ///
    /// Comparisons between reactive objects use identity, so this is the
    /// spelling for value inequality.
    fn ne(&self, py: Python<'_>, other: &Bound<'_, PyAny>) -> PyResult<Py<PyAny>> {
        let function = ops::operator_function(py, "ne")?;
        ops::computed_call(py, &function, vec![self.source(py), other.clone()])
    }

    /// Return a reactive value for `a` if `source.value` is truthy, else `b`.
    #[pyo3(name = "where")]
    fn where_(&self, py: Python<'_>, a: &Bound<'_, PyAny>, b: &Bound<'_, PyAny>) -> PyResult<Py<PyAny>> {
        ops::computed_where(py, &self.source(py), a, b)
    }

    /// Return a reactive value for `bool(source.value)`.
    fn as_bool(&self, py: Python<'_>) -> PyResult<Py<PyAny>> {
        let function = ops::builtin_function(py, "bool")?;
        ops::computed_map(py, &function, &self.source(py))
    }

    fn __traverse__(&self, visit: PyVisit<'_>) -> Result<(), PyTraverseError> {
        visit.call(&self.source)
    }
}

// ---------------------------------------------------------------------------
// Operators
// ---------------------------------------------------------------------------

/// A binary operation on a reactive value and anything else.
///
/// Each operation builds a `Computed` that resolves its reactive arguments and
/// applies the matching `operator` function, so the result type and error
/// behaviour come from the operands exactly as they would in Python.
fn binary_op(py: Python<'_>, left: &Bound<'_, PyAny>, right: &Bound<'_, PyAny>, name: &str) -> PyResult<Py<PyAny>> {
    let function = ops::operator_function(py, name)?;
    ops::computed_call(py, &function, vec![left.clone(), right.clone()])
}

/// Reject Python's three-argument `pow()` form.
///
/// Raising a reactive value only supports two operands, matching the Python
/// implementation's method signature.
fn reject_modular_pow(slf: &Bound<'_, PyAny>, modulo: Option<&Bound<'_, PyAny>>) -> PyResult<()> {
    match modulo {
        None => Ok(()),
        Some(modulo) if modulo.is_none() => Ok(()),
        Some(_) => Err(PyTypeError::new_err(format!(
            "{}.__pow__() takes 2 positional arguments but 3 were given",
            engine::type_name(slf, "Variable")
        ))),
    }
}


// ---------------------------------------------------------------------------
// Context managers
// ---------------------------------------------------------------------------

/// A region of code whose reads are not recorded as dependencies.
///
/// Nested computations still collect their own dependencies. A block that is
/// left open is reported by the computation that unwinds it, and a block that
/// is closed without being opened is reported at that call instead of
/// corrupting the enclosing evaluation.
#[pyclass]
pub struct UntrackedBlock {
    token: Option<u64>,
}

impl UntrackedBlock {
    /// Begin an untracked region; the block records the token that closes it.
    pub fn begin() -> Self {
        Self { token: None }
    }
}

#[pymethods]
impl UntrackedBlock {

    fn __enter__(&mut self) {
        self.token = Some(sched::open_untracked());
    }

    fn __exit__(&mut self, _exc_type: &Bound<'_, PyAny>, _exc_value: &Bound<'_, PyAny>, _traceback: &Bound<'_, PyAny>) -> PyResult<bool> {
        let token = self.token.take().ok_or_else(sched::unbalanced_untracked_error)?;
        if sched::close_untracked(token).is_err() {
            return Err(sched::unbalanced_untracked_error());
        }
        Ok(false)
    }
}

/// A region of code whose changes are applied together.
///
/// Effects and subscribed observers run once when the batch exits, so
/// intermediate states are never observed. A failure in the body and a failure
/// in the flush are raised together as a group.
#[pyclass]
pub struct BatchBlock;

impl BatchBlock {
    /// Begin a batch region.
    pub fn begin() -> Self {
        Self
    }
}

#[pymethods]
impl BatchBlock {
    fn __enter__(&self) {
        sched::enter_batch();
    }

    fn __exit__(&self, py: Python<'_>, exc_type: Option<&Bound<'_, PyAny>>, exc_value: &Bound<'_, PyAny>, _traceback: &Bound<'_, PyAny>) -> PyResult<bool> {
        sched::exit_batch();
        let flushed = sched::flush(py);
        match (exc_type, flushed) {
            (Some(_), Err(flush_error)) => {
                // Both failures belong in the group: the body's exception value
                // and whatever the deferred effects raised while flushing.
                let failures = PyTuple::new(py, [exc_value.clone(), flush_error.value(py).clone().into_any()])?.unbind();
                Err(pyo3::exceptions::PyBaseExceptionGroup::new_err((
                    "Signified batch body and effect failures",
                    failures,
                )))
            }
            (_, Err(flush_error)) => Err(flush_error),
            (_, Ok(())) => Ok(false),
        }
    }
}

/// A `Signal.at()` context: a temporary value restored on exit.
#[pyclass]
pub struct SignalAtBlock {
    signal: Obj,
    value: Obj,
    state: Option<engine::SignalAtState>,
}

#[pymethods]
impl SignalAtBlock {
    fn __enter__(&mut self, py: Python<'_>) -> PyResult<()> {
        let signal = self.signal.bind(py);
        let value = self.value.bind(py);
        self.state = Some(engine::signal_at_enter(py, signal, value)?);
        Ok(())
    }

    fn __exit__(&mut self, py: Python<'_>, _exc_type: Option<&Bound<'_, PyAny>>, _exc_value: &Bound<'_, PyAny>, _traceback: &Bound<'_, PyAny>) -> PyResult<bool> {
        if let Some(state) = self.state.take() {
            let signal = self.signal.bind(py);
            engine::signal_at_exit(py, signal, &state)?;
        }
        Ok(false)
    }

    fn __traverse__(&self, visit: PyVisit<'_>) -> Result<(), PyTraverseError> {
        visit.call(&self.signal)?;
        visit.call(&self.value)?;
        if let Some(state) = &self.state {
            visit.call(&state.before)?;
        }
        Ok(())
    }
}

/// A `Binding.at()` context: a temporary source restored on exit.
#[pyclass]
pub struct BindingAtBlock {
    binding: Obj,
    value: Obj,
    state: Option<engine::BindingAtState>,
}

#[pymethods]
impl BindingAtBlock {
    fn __enter__(&mut self, py: Python<'_>) -> PyResult<()> {
        let binding = self.binding.bind(py);
        let value = self.value.bind(py);
        self.state = Some(engine::binding_at_enter(py, binding, value)?);
        Ok(())
    }

    fn __exit__(&mut self, py: Python<'_>, _exc_type: Option<&Bound<'_, PyAny>>, _exc_value: &Bound<'_, PyAny>, _traceback: &Bound<'_, PyAny>) -> PyResult<bool> {
        if let Some(state) = self.state.take() {
            let binding = self.binding.bind(py);
            engine::binding_at_exit(py, binding, &state)?;
        }
        Ok(false)
    }

    fn __traverse__(&self, visit: PyVisit<'_>) -> Result<(), PyTraverseError> {
        visit.call(&self.binding)?;
        visit.call(&self.value)?;
        if let Some(state) = &self.state {
            visit.call(&state.before)?;
            visit.call(&state.source)?;
            visit.call(&state.holder)?;
            visit.call(&state.holder_at.before)?;
        }
        Ok(())
    }
}

// ---------------------------------------------------------------------------
// Engine configuration
// ---------------------------------------------------------------------------

/// Engine configuration.
///
/// `hooks` holds the plugin hook callers while a plugin is registered, and is
/// `None` otherwise, in which case the engine calls no hooks at all.
#[pyclass]
pub struct Config;

#[pymethods]
impl Config {
    #[getter]
    fn hooks(&self, py: Python<'_>) -> Py<PyAny> {
        crate::hooks::hooks_object(py).map(|hooks| hooks.unbind()).unwrap_or_else(|| py.None())
    }

    #[setter]
    fn set_hooks(&self, hooks: Option<Bound<'_, PyAny>>) {
        crate::hooks::set_hooks(hooks.map(|hooks| hooks.unbind()));
    }
}
