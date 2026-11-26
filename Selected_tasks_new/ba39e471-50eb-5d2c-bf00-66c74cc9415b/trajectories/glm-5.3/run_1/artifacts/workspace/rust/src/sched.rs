//! Per-thread engine context: the version clock, the compute stack, and the
//! effect scheduler.
//!
//! The original library documented its reactive state as single-threaded; the
//! Rust engine keeps that contract per thread instead, so unrelated graphs
//! running on different threads each behave exactly as they would alone, with
//! no cross-talk through shared engine state.

use std::cell::{Cell, RefCell};
use std::collections::{HashMap, HashSet};

use pyo3::prelude::*;
use pyo3::types::PyWeakrefReference;

use crate::state::Obj;

/// Maximum number of times a single effect or subscribed observer may run
/// within one flush before the flush gives up on it.
pub const MAX_RUNS_PER_JOB: u32 = 100;

/// A consumer whose evaluation is currently recording dependencies.
#[derive(Clone)]
pub enum Consumer {
    /// A `Computed` or `Binding` value.
    Node(Obj),
    /// An `Effect`.
    Effect(Obj),
}

impl Consumer {
    pub fn is_same(&self, other: &Obj) -> bool {
        match self {
            Consumer::Node(o) => o.is(other),
            Consumer::Effect(o) => o.is(other),
        }
    }
}

/// One entry of the compute stack.
pub enum StackEntry {
    Consumer(Consumer),
    /// An untracked region, tagged with the token of the block that opened it.
    Untracked(u64),
}

/// What a queued job represents.
#[derive(Clone, Copy, PartialEq, Eq)]
pub enum JobKind {
    /// An `Effect`, which runs its body and re-checks its dependencies.
    Effect,
    /// An observer registered with `subscribe()`, which is called once the
    /// change that triggered it has fully propagated.
    Observer,
}

impl JobKind {
    fn name(self) -> &'static str {
        match self {
            JobKind::Effect => "Effect",
            JobKind::Observer => "Observer",
        }
    }
}

/// A queued job, deduplicated by object identity.
///
/// The job holds the object weakly, so a queued effect or observer that is
/// garbage collected before the flush simply does not run.
struct Job {
    id: usize,
    reference: Py<PyWeakrefReference>,
    kind: JobKind,
}

/// Per-thread scheduler state.
struct Sched {
    /// First-in-first-out queue of jobs to run.
    pending: Vec<Job>,
    /// Number of nested `batch()` contexts currently open.
    batch_depth: u32,
    /// Whether a flush is currently running.
    flushing: bool,
    /// Run counts for the current flush, keyed by object identity.
    runs: HashMap<usize, u32>,
    /// Failures collected during the current flush.
    errors: Vec<PyErr>,
}

impl Sched {
    fn new() -> Self {
        Self {
            pending: Vec::new(),
            batch_depth: 0,
            flushing: false,
            runs: HashMap::new(),
            errors: Vec::new(),
        }
    }
}

thread_local! {
    /// Module-wide reactive version clock, per thread. Versions are unique
    /// across all nodes, so a node can safely return to an earlier version
    /// when it returns to that exact value.
    static VERSION: Cell<u64> = const { Cell::new(0) };

    /// Consumers whose evaluation is in progress, plus the untracked regions
    /// opened inside those evaluations.
    static COMPUTE_STACK: RefCell<Vec<StackEntry>> = const { RefCell::new(Vec::new()) };

    static SCHED: RefCell<Sched> = RefCell::new(Sched::new());

    /// Depth of the notification wave currently running.
    static NOTIFY_DEPTH: Cell<u32> = const { Cell::new(0) };

    /// Nodes that have already notified in the current wave, by identity.
    static NOTIFIED: RefCell<HashSet<usize>> = RefCell::new(HashSet::new());

    /// Source of unique tokens for untracked regions.
    static UNTRACKED_TOKEN: Cell<u64> = const { Cell::new(0) };
}

/// Advance this thread's version clock and return the new value.
pub fn bump_global_version() -> u64 {
    VERSION.with(|v| {
        let next = v.get() + 1;
        v.set(next);
        next
    })
}

/// The current global version, without advancing it.
pub fn global_version() -> u64 {
    VERSION.with(|v| v.get())
}

/// Whether a consumer evaluation is currently recording dependencies.
pub fn is_tracking() -> bool {
    COMPUTE_STACK.with(|stack| {
        stack
            .borrow()
            .last()
            .is_some_and(|entry| matches!(entry, StackEntry::Consumer(_)))
    })
}

/// Push a consumer onto the compute stack while it evaluates.
pub fn push_consumer(consumer: Consumer) {
    COMPUTE_STACK.with(|stack| stack.borrow_mut().push(StackEntry::Consumer(consumer)));
}

/// Unwind the compute stack down to `consumer`, popping any untracked regions
/// its evaluation left open, and return how many were left open.
///
/// A leftover region means user code left an `untracked()` block open. The
/// caller reports that as a `RuntimeError`; popping the region here is what
/// winds tracking back so `_core.is_tracking()` is false afterwards.
pub fn unwind_consumer(consumer: &Obj) -> usize {
    COMPUTE_STACK.with(|stack| {
        let mut stack = stack.borrow_mut();
        let mut stray = 0;
        loop {
            match stack.last() {
                Some(StackEntry::Consumer(top)) if top.is_same(consumer) => {
                    stack.pop();
                    return stray;
                }
                Some(StackEntry::Untracked(_)) => {
                    stack.pop();
                    stray += 1;
                }
                // An unrelated consumer above means a nested evaluation is
                    // still on the stack, which cannot happen while unwinding.
                _ => return stray,
            }
        }
    })
}

/// Open an untracked region and return the token that closes it.
pub fn open_untracked() -> u64 {
    let token = UNTRACKED_TOKEN.with(|t| {
        let next = t.get() + 1;
        t.set(next);
        next
    });
    COMPUTE_STACK.with(|stack| stack.borrow_mut().push(StackEntry::Untracked(token)));
    token
}

/// Close the untracked region identified by `token`, reporting how many other
/// untracked regions were found above it and also closed.
///
/// Returns `Err` when the region cannot be closed without corrupting the
/// enclosing evaluation, in which case the stack is left untouched.
pub fn close_untracked(token: u64) -> Result<usize, ()> {
    COMPUTE_STACK.with(|stack| {
        let mut stack = stack.borrow_mut();
        let mut stray = 0;
        loop {
            match stack.last() {
                Some(StackEntry::Untracked(top)) if *top == token => {
                    stack.pop();
                    return Ok(stray);
                }
                Some(StackEntry::Untracked(_)) => {
                    stack.pop();
                    stray += 1;
                }
                _ => return Err(()),
            }
        }
    })
}

/// The consumer whose evaluation is recording dependencies, if any.
pub fn tracking_consumer() -> Option<Consumer> {
    COMPUTE_STACK.with(|stack| match stack.borrow().last() {
        Some(StackEntry::Consumer(consumer)) => Some(consumer.clone()),
        _ => None,
    })
}

/// The error reported when a computation leaves an untracked region open.
pub fn untracked_error() -> PyErr {
    PyErr::new::<pyo3::exceptions::PyRuntimeError, _>(
        "untracked() block was left open before the computation finished",
    )
}

/// The error reported when an untracked block is closed without being opened.
pub fn unbalanced_untracked_error() -> PyErr {
    PyErr::new::<pyo3::exceptions::PyRuntimeError, _>("untracked() block was closed before it was opened")
}

/// Queue a job for the next flush, deduplicating by object identity.
///
/// The queue holds the object weakly, so an effect or observer that nothing
/// else references is garbage collected instead of being run. A job replaced by
/// a later schedule of the same object is overwritten in place, keeping its
/// position, exactly like the ordered dictionary it replaces.
pub fn schedule(py: Python<'_>, id: usize, obj: Obj, kind: JobKind) -> PyResult<()> {
    let reference = pyo3::types::PyWeakrefReference::new(obj.bind(py))?.unbind();
    SCHED.with(|sched| {
        let mut sched = sched.borrow_mut();
        match sched.pending.iter_mut().find(|job| job.id == id) {
            Some(job) => {
                job.reference = reference;
                job.kind = kind;
            }
            None => sched.pending.push(Job { id, reference, kind }),
        }
    });
    flush(py)
}

/// Drop a queued job, identified by object identity.
///
/// Unsubscribing an observer or disposing an effect uses this to cancel the
/// run that was waiting for the next flush.
pub fn discard(id: usize) {
    SCHED.with(|sched| {
        let mut sched = sched.borrow_mut();
        if let Some(index) = sched.pending.iter().position(|job| job.id == id) {
            sched.pending.remove(index);
        }
    });
}

/// Run the notification wave for one node.
///
/// A node notifies at most once per wave. When the outermost wave finishes,
/// jobs queued during it run, so a subscribed observer sees the values that
/// the whole wave settled on.
pub fn notify_wave<F>(py: Python<'_>, id: usize, callback: F) -> PyResult<()>
where
    F: FnOnce() -> PyResult<()>,
{
    if NOTIFIED.with(|notified| !notified.borrow_mut().insert(id)) {
        return Ok(());
    }
    NOTIFY_DEPTH.with(|depth| depth.set(depth.get() + 1));
    let result = callback();
    let wave_finished = NOTIFY_DEPTH.with(|depth| {
        let next = depth.get() - 1;
        depth.set(next);
        next == 0
    });
    if wave_finished {
        NOTIFIED.with(|notified| notified.borrow_mut().clear());
        if let Err(err) = result {
            return Err(err);
        }
        if SCHED.with(|sched| !sched.borrow().pending.is_empty()) {
            return flush(py);
        }
        return Ok(());
    }
    result
}

/// Run the queue until it settles, bounding each job to `MAX_RUNS_PER_JOB` runs.
///
/// Called at the end of every notification wave and at every batch exit. A job
/// that keeps re-triggering itself stops the flush once it exceeds the limit;
/// whatever is still queued is dropped, so a flush that gave up cannot poison
/// later ones.
pub fn flush(py: Python<'_>) -> PyResult<()> {
    let should_run = SCHED.with(|sched| {
        let sched = sched.borrow();
        !sched.pending.is_empty()
            && !sched.flushing
            && sched.batch_depth == 0
            && NOTIFY_DEPTH.with(|depth| depth.get() == 0)
    });
    if !should_run {
        return Ok(());
    }

    SCHED.with(|sched| sched.borrow_mut().flushing = true);
    // Set when a job stopped the flush: a control-flow exception, or a job
    // that exceeded its run limit. The error propagates out of the flush and
    // the jobs still queued are dropped, so a flush that gave up cannot
    // poison later ones.
    let mut aborted: Option<PyErr> = None;
    loop {
        let job = SCHED.with(|sched| {
            let sched = sched.borrow_mut();
            sched
                .pending
                .first()
                .map(|job| (job.id, job.reference.clone_ref(py), job.kind))
        });
        let Some((id, reference, kind)) = job else { break };
        SCHED.with(|sched| sched.borrow_mut().pending.remove(0));
        match crate::engine::run_job(py, id, &reference, kind) {
            crate::engine::JobOutcome::Continue => {}
            crate::engine::JobOutcome::Abort(err) => {
                aborted = Some(err);
                break;
            }
        }
    }
    let errors = SCHED.with(|sched| {
        let mut sched = sched.borrow_mut();
        sched.pending.clear();
        sched.runs.clear();
        sched.flushing = false;
        std::mem::take(&mut sched.errors)
    });
    match aborted {
        Some(err) => Err(err),
        None => raise_errors(py, errors),
    }
}

/// Count one more run of the job identified by `id`, reporting the error to
/// record if it has exceeded the limit.
pub fn count_run(id: usize, kind: JobKind) -> Option<PyErr> {
    SCHED.with(|sched| {
        let mut sched = sched.borrow_mut();
        let count = sched.runs.entry(id).or_insert(0);
        *count += 1;
        (*count > MAX_RUNS_PER_JOB).then(|| {
            PyErr::new::<pyo3::exceptions::PyRuntimeError, _>(format!(
                "{} did not settle after {} runs",
                kind.name(),
                MAX_RUNS_PER_JOB
            ))
        })
    })
}

/// Record a failure raised by a job during the current flush.
pub fn record_error(err: PyErr) {
    SCHED.with(|sched| sched.borrow_mut().errors.push(err));
}

/// Take back the most recently recorded failure, for the caller that reports it
/// itself instead of leaving it to the end of the flush.
pub fn take_last_error() -> PyErr {
    SCHED.with(|sched| sched.borrow_mut().errors.pop().expect("a recorded error to take back"))
}

/// Raise one collected failure directly, or several as an exception group.
fn raise_errors(py: Python<'_>, mut errors: Vec<PyErr>) -> PyResult<()> {
    match errors.len() {
        0 => Ok(()),
        1 => Err(errors.remove(0)),
        _ => {
            let values = errors
                .iter()
                .map(|err| err.value(py).clone().into_any().unbind())
                .collect::<Vec<_>>();
            let group = pyo3::exceptions::PyBaseExceptionGroup::new_err((
                "Signified effect failures",
                pyo3::types::PyTuple::new(py, values)?.into_any().unbind(),
            ));
            Err(group)
        }
    }
}

/// Open a `batch()` context on this thread.
pub fn enter_batch() {
    SCHED.with(|sched| sched.borrow_mut().batch_depth += 1);
}

/// Close a `batch()` context on this thread.
pub fn exit_batch() {
    SCHED.with(|sched| {
        let mut sched = sched.borrow_mut();
        sched.batch_depth = sched.batch_depth.saturating_sub(1);
    });
}
