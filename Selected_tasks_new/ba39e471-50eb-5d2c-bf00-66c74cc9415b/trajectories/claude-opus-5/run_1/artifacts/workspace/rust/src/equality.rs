//! Change detection and custom equality callbacks.
//!
//! Copyright (c) 2024, Doug Mercer. Ported from the Python implementation of
//! `signified._reactive` (BSD-3-Clause).

use pyo3::exceptions::PyValueError;
use pyo3::ffi;
use pyo3::prelude::*;
use pyo3::types::{PyBool, PyBytes, PyComplex, PyFloat, PyInt, PyString};

use crate::tracking;

/// Report whether a stored value was replaced by a different one.
///
/// Exact built-in scalars compare by value; every other object compares by
/// identity. Equal values keep the previously stored object, and no user
/// equality method or array comparison is invoked implicitly.
pub fn has_changed(previous: &Bound<'_, PyAny>, current: &Bound<'_, PyAny>) -> PyResult<bool> {
    if previous.is(current) {
        return Ok(false);
    }
    let same_type = unsafe { ffi::Py_TYPE(previous.as_ptr()) == ffi::Py_TYPE(current.as_ptr()) };
    if !same_type {
        return Ok(true);
    }
    if previous.is_exact_instance_of::<PyFloat>() {
        let previous: f64 = previous.extract()?;
        let current: f64 = current.extract()?;
        return Ok(previous != current && !(previous.is_nan() && current.is_nan()));
    }
    if previous.is_none()
        || previous.is_exact_instance_of::<PyInt>()
        || previous.is_exact_instance_of::<PyBool>()
        || previous.is_exact_instance_of::<PyString>()
        || previous.is_exact_instance_of::<PyBytes>()
        || previous.is_exact_instance_of::<PyComplex>()
    {
        return Ok(!previous.eq(current)?);
    }
    Ok(true)
}

/// Convert a value to `bool`, including ambiguous array-like values.
///
/// Some array/series-style objects raise `ValueError` when coerced with
/// `bool(...)`. For those, fall back to `value.all()` semantics so partial
/// matches are treated as unequal in comparison contexts.
pub fn coerce_to_bool(value: &Bound<'_, PyAny>) -> PyResult<bool> {
    match value.is_truthy() {
        Ok(result) => Ok(result),
        Err(error) if error.is_instance_of::<PyValueError>(value.py()) => {
            value.call_method0("all")?.is_truthy()
        }
        Err(error) => Err(error),
    }
}

/// Call a custom equality with reads untracked, so it cannot add dependencies.
pub fn call_equal(
    equal: &Bound<'_, PyAny>,
    previous: &Bound<'_, PyAny>,
    current: &Bound<'_, PyAny>,
) -> PyResult<bool> {
    let result = {
        let _untracked = tracking::untracked_scope();
        equal.call1((previous, current))
    };
    result?.is_truthy()
}
