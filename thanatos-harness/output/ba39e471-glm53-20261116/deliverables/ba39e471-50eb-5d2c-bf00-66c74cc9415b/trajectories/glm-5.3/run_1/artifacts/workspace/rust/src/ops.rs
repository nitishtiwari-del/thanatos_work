//! Object construction for the reactive engine: the registry of public
//! classes, and the small callable objects that give operator results their
//! lazy evaluation function.
//!
//! Operator results are instances of the public `Computed` class, so the
//! engine keeps a registry of the classes the Python layer defines and
//! constructs through them. The evaluation function of an operator result is a
//! native callable that resolves its reactive arguments and applies the
//! wrapped Python operation, exactly like the Python implementation's
//! `_bind_args` helpers did.

use std::sync::OnceLock;

use pyo3::exceptions::PyTypeError;
use pyo3::prelude::*;
use pyo3::types::{PyAny, PyModule, PyTuple, PyType};

use crate::state::Obj;

/// The public classes the Python layer defines on top of the engine.
static SIGNAL_CLASS: OnceLock<Py<PyType>> = OnceLock::new();
static COMPUTED_CLASS: OnceLock<Py<PyType>> = OnceLock::new();
static EFFECT_CLASS: OnceLock<Py<PyType>> = OnceLock::new();

static OPERATOR_MODULE: OnceLock<Py<PyModule>> = OnceLock::new();
static MATH_MODULE: OnceLock<Py<PyModule>> = OnceLock::new();

/// Record the public classes the engine constructs through.
pub fn set_classes(py: Python<'_>, signal: &Bound<'_, PyType>, computed: &Bound<'_, PyType>, effect: &Bound<'_, PyType>) {
    let _ = SIGNAL_CLASS.set(signal.clone().unbind());
    let _ = COMPUTED_CLASS.set(computed.clone().unbind());
    let _ = EFFECT_CLASS.set(effect.clone().unbind());
    let _ = py;
}

/// The public `Signal` class.
pub fn signal_class(py: Python<'_>) -> PyResult<Bound<'_, PyType>> {
    SIGNAL_CLASS
        .get()
        .ok_or_else(|| PyTypeError::new_err("Signal class has not been registered with the engine"))
        .map(|class| class.bind(py).clone())
}

/// The public `Computed` class.
pub fn computed_class(py: Python<'_>) -> PyResult<Bound<'_, PyType>> {
    COMPUTED_CLASS
        .get()
        .ok_or_else(|| PyTypeError::new_err("Computed class has not been registered with the engine"))
        .map(|class| class.bind(py).clone())
}

/// The public `Effect` class.
pub fn effect_class(py: Python<'_>) -> PyResult<Bound<'_, PyType>> {
    EFFECT_CLASS
        .get()
        .ok_or_else(|| PyTypeError::new_err("Effect class has not been registered with the engine"))
        .map(|class| class.bind(py).clone())
}

/// Resolve a callable from a cached module.
fn module_function<'py>(
    py: Python<'py>,
    module: &OnceLock<Py<PyModule>>,
    module_name: &str,
    name: &str,
) -> PyResult<Bound<'py, PyAny>> {
    let cached = match module.get() {
        Some(module) => module.bind(py).clone(),
        None => {
            let imported = PyModule::import(py, module_name)?;
            // Another thread may have won the race to cache the module; using
            // the winner keeps a single module object in play.
            let winner = module.get_or_init(|| imported.clone().unbind());
            winner.bind(py).clone()
        }
    };
    cached.getattr(name)
}

/// A function from Python's `operator` module, by name.
pub fn operator_function<'py>(py: Python<'py>, name: &str) -> PyResult<Bound<'py, PyAny>> {
    module_function(py, &OPERATOR_MODULE, "operator", name)
}

/// A function from Python's `math` module, by name.
pub fn math_function<'py>(py: Python<'py>, name: &str) -> PyResult<Bound<'py, PyAny>> {
    module_function(py, &MATH_MODULE, "math", name)
}

/// A builtin function, by name.
pub fn builtin_function<'py>(py: Python<'py>, name: &str) -> PyResult<Bound<'py, PyAny>> {
    let builtins = PyModule::import(py, "builtins")?;
    builtins.getattr(name)
}

// ---------------------------------------------------------------------------
// Bound callables
// ---------------------------------------------------------------------------

/// What a bound callable evaluates.
enum Shape {
    /// `function(unref(arg)...)`, with reactive arguments resolved first.
    Call {
        function: Obj,
        args: Vec<Obj>,
        kwargs: Vec<(Obj, Obj)>,
    },
    /// `unref(target)(unref(arg)...)`: calls the current value of `target`.
    CallValue { target: Obj, args: Vec<Obj>, kwargs: Vec<(Obj, Obj)> },
    /// `holder.value.value`: reads the source the holder signal selects.
    ReadHolder { holder: Obj },
    /// Applies `function` to the current value of `source` and returns that value.
    Tap { function: Obj, source: Obj },
    /// The value of `a` or `b`, depending on the truthiness of `condition`.
    Where { condition: Obj, a: Obj, b: Obj },
}

/// A callable that resolves reactive arguments and then applies an operation.
///
/// Operator results and binding readers use this as their evaluation function.
/// It is a real object participating in garbage collection, so a reference
/// cycle through one is still collected.
#[pyclass]
pub struct BoundFn {
    shape: Shape,
}

impl BoundFn {
    /// `function(*unref(args), **{name: unref(value)})`
    fn call<'py>(py: Python<'py>, function: &Bound<'py, PyAny>, args: &[Obj], kwargs: &[(Obj, Obj)]) -> PyResult<Bound<'py, PyAny>> {
        let resolved = args.iter().map(|arg| unref(py, arg)).collect::<PyResult<Vec<_>>>()?;
        let call_kwargs = if kwargs.is_empty() {
            None
        } else {
            let dict = pyo3::types::PyDict::new(py);
            for (name, value) in kwargs {
                dict.set_item(name.bind(py), unref(py, value)?)?;
            }
            Some(dict)
        };
        let arguments = PyTuple::new(py, resolved)?;
        function.call(&arguments, call_kwargs.as_ref())
    }
}

/// An argument of a bound call: reactive values are resolved, others pass through.
fn unref<'py>(py: Python<'py>, value: &Obj) -> PyResult<Bound<'py, PyAny>> {
    let bound = value.bind(py);
    if bound.is_instance_of::<crate::classes::Variable>() {
        bound.getattr("value")
    } else {
        Ok(bound.clone())
    }
}

#[pymethods]
impl BoundFn {
    #[pyo3(name = "__call__")]
    fn __call__(&self, py: Python<'_>) -> PyResult<Py<PyAny>> {
        let outcome = match &self.shape {
            Shape::Call { function, args, kwargs } => {
                BoundFn::call(py, function.bind(py), args, kwargs)?
            }
            Shape::CallValue { target, args, kwargs } => {
                let target_value = unref(py, target)?;
                let resolved = args.iter().map(|arg| unref(py, arg)).collect::<PyResult<Vec<_>>>()?;
                let call_kwargs = if kwargs.is_empty() {
                    None
                } else {
                    let dict = pyo3::types::PyDict::new(py);
                    for (name, value) in kwargs {
                        dict.set_item(name.bind(py), unref(py, value)?)?;
                    }
                    Some(dict)
                };
                let arguments = PyTuple::new(py, resolved)?;
                target_value.call(&arguments, call_kwargs.as_ref())?
            }
            Shape::ReadHolder { holder } => {
                let holder_value = unref(py, holder)?;
                unref(py, &holder_value.unbind())?
            }
            Shape::Tap { function, source } => {
                let value = unref(py, source)?;
                function.bind(py).call1((value.clone(),))?;
                value
            }
            Shape::Where { condition, a, b } => {
                let condition = unref(py, condition)?;
                if condition.is_truthy()? {
                    unref(py, a)?
                } else {
                    unref(py, b)?
                }
            }
        };
        Ok(outcome.unbind())
    }

    fn __traverse__(&self, visit: pyo3::class::PyVisit<'_>) -> Result<(), pyo3::class::PyTraverseError> {
        fn visit_obj(visit: &pyo3::class::PyVisit<'_>, obj: &Obj) -> Result<(), pyo3::class::PyTraverseError> {
            visit.call(obj)
        }
        match &self.shape {
            Shape::Call { function, args, kwargs } => {
                visit_obj(&visit, function)?;
                for arg in args {
                    visit_obj(&visit, arg)?;
                }
                for (name, value) in kwargs {
                    visit_obj(&visit, name)?;
                    visit_obj(&visit, value)?;
                }
            }
            Shape::CallValue { target, args, kwargs } => {
                visit_obj(&visit, target)?;
                for arg in args {
                    visit_obj(&visit, arg)?;
                }
                for (name, value) in kwargs {
                    visit_obj(&visit, name)?;
                    visit_obj(&visit, value)?;
                }
            }
            Shape::ReadHolder { holder } => visit_obj(&visit, holder)?,
            Shape::Tap { function, source } => {
                visit_obj(&visit, function)?;
                visit_obj(&visit, source)?;
            }
            Shape::Where { condition, a, b } => {
                visit_obj(&visit, condition)?;
                visit_obj(&visit, a)?;
                visit_obj(&visit, b)?;
            }
        }
        Ok(())
    }
}

/// Build the evaluation function of an operator result.
fn bound_call(py: Python<'_>, function: Bound<'_, PyAny>, args: Vec<Bound<'_, PyAny>>) -> PyResult<Py<PyAny>> {
    let bound = BoundFn {
        shape: Shape::Call {
            function: function.clone().unbind(),
            args: args.into_iter().map(|arg| arg.unbind()).collect(),
            kwargs: Vec::new(),
        },
    };
    Ok(Py::new(py, bound)?.into_any())
}

// ---------------------------------------------------------------------------
// Construction
// ---------------------------------------------------------------------------

/// Build a `Computed` that applies `function` to `args`, resolving reactive ones.
pub fn computed_call(py: Python<'_>, function: &Bound<'_, PyAny>, args: Vec<Bound<'_, PyAny>>) -> PyResult<Py<PyAny>> {
    let bound = bound_call(py, function.clone(), args)?;
    let computed = computed_class(py)?;
    Ok(computed.call1((bound,))?.unbind())
}

/// Build a `Computed` that applies `function` to `args` and `kwargs`.
pub fn computed_call_with_kwargs(py: Python<'_>, function: &Bound<'_, PyAny>, args: Vec<Bound<'_, PyAny>>, kwargs: Vec<(Obj, Bound<'_, PyAny>)>) -> PyResult<Py<PyAny>> {
    let bound = BoundFn {
        shape: Shape::Call {
            function: function.clone().unbind(),
            args: args.into_iter().map(|arg| arg.unbind()).collect(),
            kwargs: kwargs
                .into_iter()
                .map(|(name, value)| (name, value.clone().unbind()))
                .collect(),
        },
    };
    let bound = Py::new(py, bound)?.into_any();
    let computed = computed_class(py)?;
    Ok(computed.call1((bound,))?.unbind())
}

/// Build the evaluation function of a `Binding`, which reads the source its
/// holder signal currently selects.
pub fn binding_reader(py: Python<'_>, holder: &Bound<'_, PyAny>) -> PyResult<Py<PyAny>> {
    let bound = BoundFn {
        shape: Shape::ReadHolder { holder: holder.clone().unbind() },
    };
    Ok(Py::new(py, bound)?.into_any())
}

/// Build a `Computed` that reads `source` and applies `function` to it.
pub fn computed_map(py: Python<'_>, function: &Bound<'_, PyAny>, source: &Bound<'_, PyAny>) -> PyResult<Py<PyAny>> {
    computed_call(py, function, vec![source.clone()])
}

/// Build a `Computed` that taps the current value of `source` through `function`.
pub fn computed_tap(py: Python<'_>, function: &Bound<'_, PyAny>, source: &Bound<'_, PyAny>) -> PyResult<Py<PyAny>> {
    let bound = BoundFn {
        shape: Shape::Tap { function: function.clone().unbind(), source: source.clone().unbind() },
    };
    let bound = Py::new(py, bound)?.into_any();
    Ok(computed_class(py)?.call1((bound,))?.unbind())
}

/// Build a `Computed` that selects between `a` and `b` on the truthiness of
/// `condition`.
pub fn computed_where(py: Python<'_>, condition: &Bound<'_, PyAny>, a: &Bound<'_, PyAny>, b: &Bound<'_, PyAny>) -> PyResult<Py<PyAny>> {
    let bound = BoundFn {
        shape: Shape::Where {
            condition: condition.clone().unbind(),
            a: a.clone().unbind(),
            b: b.clone().unbind(),
        },
    };
    let bound = Py::new(py, bound)?.into_any();
    Ok(computed_class(py)?.call1((bound,))?.unbind())
}

/// Build a `Computed` that calls the current value of `target`.
pub fn computed_call_value(py: Python<'_>, target: &Bound<'_, PyAny>, args: Vec<Bound<'_, PyAny>>, kwargs: Vec<(Bound<'_, PyAny>, Bound<'_, PyAny>)>) -> PyResult<Py<PyAny>> {
    let bound = BoundFn {
        shape: Shape::CallValue {
            target: target.clone().unbind(),
            args: args.into_iter().map(|arg| arg.unbind()).collect(),
            kwargs: kwargs
                .into_iter()
                .map(|(name, value)| (name.unbind(), value.unbind()))
                .collect(),
        },
    };
    let bound = Py::new(py, bound)?.into_any();
    Ok(computed_class(py)?.call1((bound,))?.unbind())
}

/// Build an `Effect` that applies `function` to the current value of `source`.
pub fn effect_call(py: Python<'_>, function: &Bound<'_, PyAny>, source: &Bound<'_, PyAny>) -> PyResult<Py<PyAny>> {
    let bound = bound_call(py, function.clone(), vec![source.clone()])?;
    Ok(effect_class(py)?.call1((bound,))?.unbind())
}
