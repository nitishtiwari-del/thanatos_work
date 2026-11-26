//! Effects: callbacks the engine re-runs when the values they read change.
//!
//! An effect tracks the values its function reads on each run, subscribes to
//! them through the normal producer/observer machinery, and re-runs whenever
//! any of them changes. The engine observes it weakly, so an effect nothing
//! else references stops running instead of being kept alive to run again.

use pyo3::prelude::*;

use crate::classes::Effect;
use crate::engine::{self, snapshot_links};
use crate::sched::{self, Consumer};
use crate::state::Obj;

/// The state of an effect, reporting what went wrong when it is not one.
pub fn effect_of<'py>(obj: &Bound<'py, PyAny>) -> PyResult<pyo3::PyRef<'py, Effect>> {
    engine::effect_ref(obj).ok_or_else(|| {
        pyo3::exceptions::PyTypeError::new_err(format!(
            "expected an Effect, got {}",
            engine::type_name(obj, "?")
        ))
    })
}

/// `Effect.__init__`: store the function and schedule the first run.
///
/// The first run happens at the end of the current batch, or immediately when
/// no batch is open, exactly like the scheduler of the original library.
pub fn init(py: Python<'_>, obj: &Bound<'_, PyAny>, function: &Bound<'_, PyAny>) -> PyResult<()> {
    let owner = effect_of(obj)?;
    {
        let mut inner = owner.state.lock();
        inner.initialized = true;
        inner.function = Some(function.clone().unbind());
        inner.active = true;
        inner.has_run = false;
    }
    sched::schedule(py, engine::object_id(obj), obj.clone().unbind(), sched::JobKind::Effect)
}

/// `Effect.update()`: schedule a run after dependency invalidation has finished.
pub fn update(py: Python<'_>, obj: &Bound<'_, PyAny>) -> PyResult<()> {
    sched::schedule(py, engine::object_id(obj), obj.clone().unbind(), sched::JobKind::Effect)
}

/// `Effect._run()`: run the effect now if any of its dependencies changed.
///
/// Dependencies are tracked dynamically on each run: only the values read on
/// the branch the last run took are subscribed to. An exception from the
/// function propagates to the caller, after the reads it made are committed.
pub fn run(py: Python<'_>, obj: &Bound<'_, PyAny>) -> PyResult<()> {
    let owner = effect_of(obj)?;
    let active = owner.state.lock().active;
    if !active {
        return Ok(());
    }

    // A run that already happened only repeats when something it read changed,
    // without evaluating any user code to find out.
    let has_run = owner.state.lock().has_run;
    if has_run {
        let links = snapshot_links(py, &owner.state.lock().deps);
        if !engine::dependencies_changed(py, &links)? {
            return Ok(());
        }
        // Refreshing a dependency can dispose this effect through user code.
        if !owner.state.lock().active {
            return Ok(());
        }
    }

    let obj: Obj = obj.clone().unbind();
    owner.state.lock().has_run = true;
    owner.state.lock().deps.start_refresh();
    sched::push_consumer(Consumer::Effect(obj.clone()));
    let function = owner.state.lock().function.clone();
    let outcome = match function {
        Some(function) => function.bind(py).call0().map(|_| ()),
        None => Err(pyo3::exceptions::PyRuntimeError::new_err(
            "Effect.__init__ must be called before it can be used",
        )),
    };
    let stray = sched::unwind_consumer(&obj);

    // Subscribe to what this run read, even if it raised, so a change to any
    // of it retries the callback. An effect disposed by its own callback
    // forgets its dependencies instead.
    let committed = if owner.state.lock().active {
        commit_effect(py, obj.bind(py), &owner)
    } else {
        clear_dependencies(py, obj.bind(py))?;
        Ok(())
    };
    committed?;
    if let Err(err) = outcome {
        return Err(err);
    }
    if stray > 0 {
        // An `untracked()` block the callback left open is an engine-integrity
        // failure; tracking has been wound back, so report it to the caller.
        return Err(sched::untracked_error());
    }

    // Also catches writes after a read during the first run, when
    // subscriptions did not exist yet.
    let links = snapshot_links(py, &owner.state.lock().deps);
    if owner.state.lock().active && engine::invalidated_since_read(py, &links) {
        sched::schedule(py, engine::object_id(obj.bind(py)), obj, sched::JobKind::Effect)?;
    }
    Ok(())
}

/// Subscribe the effect to every producer its last run read.
fn commit_effect<'py>(py: Python<'py>, obj: &Bound<'py, PyAny>, owner: &pyo3::PyRef<'py, Effect>) -> PyResult<()> {
    let mut deps = std::mem::take(&mut owner.state.lock().deps);
    let committed = engine::commit_refresh(py, obj, &mut deps);
    owner.state.lock().deps = deps;
    committed
}

/// `Effect.dispose()`: stop the effect, including any pending run.
///
/// Safe to repeat: disposing an already disposed effect does nothing more.
pub fn dispose(py: Python<'_>, obj: &Bound<'_, PyAny>) -> PyResult<()> {
    let owner = effect_of(obj)?;
    {
        let mut inner = owner.state.lock();
        inner.active = false;
    }
    sched::discard(engine::object_id(obj));
    clear_dependencies(py, obj)
}

/// `Effect._clear_dependencies()`: unsubscribe from every producer and forget them.
pub fn clear_dependencies(py: Python<'_>, obj: &Bound<'_, PyAny>) -> PyResult<()> {
    let owner = effect_of(obj)?;
    let mut deps = std::mem::take(&mut owner.state.lock().deps);
    engine::clear_dependencies(py, obj, &mut deps);
    Ok(())
}
