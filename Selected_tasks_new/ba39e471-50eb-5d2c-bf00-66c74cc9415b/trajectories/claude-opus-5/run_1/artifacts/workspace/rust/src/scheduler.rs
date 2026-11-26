//! Synchronous effect scheduling.
//!
//! All scheduler state is per-thread: a write notifies and flushes on the
//! thread that performed it, so two threads never share a queue.
//!
//! Copyright (c) 2024, Doug Mercer. Ported from the Python implementation of
//! `signified._scheduler` (BSD-3-Clause).

use std::cell::RefCell;
use std::collections::{BTreeMap, HashMap, HashSet};

use pyo3::exceptions::{PyException, PyRuntimeError};
use pyo3::prelude::*;
use pyo3::types::PyWeakrefReference;

use crate::effect::Effect;
use crate::node::{self, Variable};

/// How many times one effect may run in a single flush before the scheduler
/// decides the feedback loop will not settle.
const MAX_RUNS_PER_EFFECT: u32 = 100;

/// A queued effect. Effects are held weakly, so a pending run never keeps a
/// disposed or dropped effect alive.
struct Pending {
    key: usize,
    weak: Py<PyWeakrefReference>,
}

#[derive(Default)]
struct Scheduler {
    /// Pending effects in schedule order.
    queue: BTreeMap<u64, Pending>,
    /// Effect address -> its position in the queue.
    positions: HashMap<usize, u64>,
    next_position: u64,
    batch_depth: u32,
    notification_depth: u32,
    flushing: bool,
    /// Producers already invalidated in the current notification wave.
    notified: HashSet<usize>,
}

thread_local! {
    static SCHEDULER: RefCell<Scheduler> = RefCell::new(Scheduler::default());
}

/// Queue `effect` for execution and flush if nothing defers it.
pub fn schedule(effect: &Bound<'_, Effect>) -> PyResult<()> {
    if !effect.borrow().is_active() {
        return Ok(());
    }
    let key = effect.as_ptr() as usize;
    let weak = PyWeakrefReference::new(effect.as_any())?.unbind();
    SCHEDULER.with_borrow_mut(|scheduler| match scheduler.positions.get(&key) {
        // Replace a stale entry if an address is reused before the flush, and
        // keep the original position so schedule order is stable.
        Some(&position) => {
            if let Some(pending) = scheduler.queue.get_mut(&position) {
                pending.weak = weak;
            }
        }
        None => {
            let position = scheduler.next_position;
            scheduler.next_position += 1;
            scheduler.positions.insert(key, position);
            scheduler.queue.insert(position, Pending { key, weak });
        }
    });
    flush(effect.py())
}

/// Drop any pending run of the effect at `key`.
pub fn discard(key: usize) {
    SCHEDULER.with_borrow_mut(|scheduler| {
        if let Some(position) = scheduler.positions.remove(&key) {
            scheduler.queue.remove(&position);
        }
    });
}

fn take_next(py: Python<'_>) -> Option<(usize, Bound<'_, PyAny>)> {
    loop {
        let pending = SCHEDULER.with_borrow_mut(|scheduler| {
            let position = *scheduler.queue.keys().next()?;
            let pending = scheduler.queue.remove(&position)?;
            scheduler.positions.remove(&pending.key);
            Some(pending)
        })?;
        if let Some(effect) = pending.weak.bind(py).upgrade() {
            return Some((pending.key, effect));
        }
    }
}

/// Ends the flush it opened, even if a panic unwinds through it.
struct FlushGuard;

impl Drop for FlushGuard {
    fn drop(&mut self) {
        SCHEDULER.with_borrow_mut(|scheduler| {
            scheduler.queue.clear();
            scheduler.positions.clear();
            scheduler.flushing = false;
        });
    }
}

/// Ends the notification wave it opened, even if a panic unwinds through it.
struct WaveGuard;

impl Drop for WaveGuard {
    fn drop(&mut self) {
        SCHEDULER.with_borrow_mut(|scheduler| {
            scheduler.notification_depth -= 1;
            if scheduler.notification_depth == 0 {
                scheduler.notified.clear();
            }
        });
    }
}

/// Run pending effects until the queue drains.
///
/// Does nothing while a flush, a batch, or a notification wave is in progress;
/// whichever of those is active flushes the queue when it completes.
pub fn flush(py: Python<'_>) -> PyResult<()> {
    let start = SCHEDULER.with_borrow_mut(|scheduler| {
        if scheduler.queue.is_empty()
            || scheduler.flushing
            || scheduler.batch_depth > 0
            || scheduler.notification_depth > 0
        {
            return false;
        }
        scheduler.flushing = true;
        true
    });
    if !start {
        return Ok(());
    }
    let _flushing = FlushGuard;

    let mut errors: Vec<PyErr> = Vec::new();
    // Run counts are keyed by address so a finished effect is free to be
    // collected during the flush.
    let mut runs: HashMap<usize, u32> = HashMap::new();
    let mut aborted: Option<PyErr> = None;
    while let Some((key, effect)) = take_next(py) {
        let Ok(effect) = effect.cast::<Effect>() else {
            continue;
        };
        if !effect.borrow().is_active() {
            continue;
        }
        let count = runs.entry(key).or_insert(0);
        *count += 1;
        if *count > MAX_RUNS_PER_EFFECT {
            errors.push(PyRuntimeError::new_err(format!(
                "Effect did not settle after {MAX_RUNS_PER_EFFECT} runs"
            )));
            break;
        }
        match Effect::run(effect) {
            Ok(()) => {}
            Err(error) if error.is_instance_of::<PyException>(py) => errors.push(error),
            // Control-flow exceptions abort the flush instead of being
            // collected, leaving every effect eligible for future updates.
            Err(error) => {
                aborted = Some(error);
                break;
            }
        }
    }
    match aborted {
        Some(error) => Err(error),
        None => raise_errors(py, errors),
    }
}

/// Raise one failure directly and several as an `ExceptionGroup`.
fn raise_errors(py: Python<'_>, mut errors: Vec<PyErr>) -> PyResult<()> {
    match errors.len() {
        0 => Ok(()),
        1 => Err(errors.pop().expect("one error")),
        _ => Err(exception_group(
            py,
            "ExceptionGroup",
            "Signified effect failures",
            errors,
        )),
    }
}

/// Build an `ExceptionGroup`/`BaseExceptionGroup` around several failures.
fn exception_group(py: Python<'_>, class: &str, message: &str, errors: Vec<PyErr>) -> PyErr {
    let values: Vec<Py<PyAny>> = errors
        .into_iter()
        .map(|error| error.into_value(py).into_any())
        .collect();
    let group = py
        .import("builtins")
        .and_then(|builtins| builtins.getattr(class))
        .and_then(|group| group.call1((message, values)));
    match group {
        Ok(group) => {
            // The grouped failures already carry their own context.
            let _ = group.setattr("__suppress_context__", true);
            PyErr::from_value(group)
        }
        Err(error) => error,
    }
}

/// Invalidate a full notification wave before executing its effects.
///
/// `producer` is invalidated at most once per wave, which keeps a diamond
/// shaped graph from notifying the same observer twice.
pub fn notify(py: Python<'_>, key: usize, producer: &Bound<'_, Variable>) -> PyResult<()> {
    let proceed = SCHEDULER.with_borrow_mut(|scheduler| {
        if !scheduler.notified.insert(key) {
            return false;
        }
        scheduler.notification_depth += 1;
        true
    });
    if !proceed {
        return Ok(());
    }
    let result = {
        let _wave = WaveGuard;
        node::notify_observers(producer)
    };
    let settled = SCHEDULER.with_borrow(|scheduler| scheduler.notification_depth == 0);
    result?;
    if settled {
        flush(py)?;
    }
    Ok(())
}

/// Context manager returned by `batch()`.
#[pyclass(module = "signified._core", name = "_Batch")]
pub struct Batch {
    entered: bool,
}

impl Batch {
    pub fn new() -> Self {
        Batch { entered: false }
    }
}

#[pymethods]
impl Batch {
    fn __enter__(&mut self) -> PyResult<()> {
        if self.entered {
            return Err(PyRuntimeError::new_err(
                "this batch() context is already active",
            ));
        }
        self.entered = true;
        SCHEDULER.with_borrow_mut(|scheduler| scheduler.batch_depth += 1);
        Ok(())
    }

    #[pyo3(signature = (exc_type = None, exc_value = None, traceback = None))]
    fn __exit__(
        &mut self,
        py: Python<'_>,
        exc_type: Option<&Bound<'_, PyAny>>,
        exc_value: Option<&Bound<'_, PyAny>>,
        traceback: Option<&Bound<'_, PyAny>>,
    ) -> PyResult<bool> {
        let _ = (exc_type, traceback);
        SCHEDULER.with_borrow_mut(|scheduler| scheduler.batch_depth -= 1);
        let flushed = flush(py);
        match (exc_value, flushed) {
            // A body failure alone is re-raised unchanged by the interpreter.
            (Some(_), Ok(())) | (None, Ok(())) => Ok(false),
            (None, Err(error)) => Err(error),
            // Both the body and an effect failed: report them together.
            (Some(body), Err(flush_error)) => {
                let body = PyErr::from_value(body.clone());
                Err(exception_group(
                    py,
                    "BaseExceptionGroup",
                    "Signified batch body and effect failures",
                    vec![body, flush_error],
                ))
            }
        }
    }
}

