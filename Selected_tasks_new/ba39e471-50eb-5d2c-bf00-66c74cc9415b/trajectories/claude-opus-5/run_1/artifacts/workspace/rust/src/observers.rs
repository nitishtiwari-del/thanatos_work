//! Producer -> observer subscriptions.
//!
//! Copyright (c) 2024, Doug Mercer. Ported from the Python implementation of
//! `signified._types` (BSD-3-Clause).

use std::collections::HashMap;

use pyo3::prelude::*;
use pyo3::types::PyWeakrefReference;

use crate::effect::Effect;
use crate::node::{self, Variable};

/// One subscription edge. Observers are held weakly, exactly like the Python
/// implementation, so a producer never keeps its consumers alive.
struct Entry {
    weak: Py<PyWeakrefReference>,
    /// Address of the observer, used as the subscription key. Entries are
    /// validated against the live object before reuse, so an address recycled
    /// by a new object cannot inherit a stale subscription.
    key: usize,
}

/// Insertion-ordered set of weakly held observers.
///
/// Removed entries leave a tombstone so that a notification walk in progress
/// keeps a stable cursor; tombstones are compacted once no walk is active.
#[derive(Default)]
pub struct Observers {
    slots: Vec<Option<Entry>>,
    index: HashMap<usize, usize>,
    filled: usize,
    walking: u32,
}

impl Observers {
    /// Whether any subscription edge exists, dead referents included.
    pub fn is_empty(&self) -> bool {
        self.filled == 0
    }

    pub fn add(&mut self, observer: &Bound<'_, PyAny>) -> PyResult<()> {
        let key = observer.as_ptr() as usize;
        if let Some(&slot) = self.index.get(&key) {
            let existing = self.upgrade_slot(observer.py(), slot);
            match existing {
                Some(Some(existing)) if existing.is(observer) => return Ok(()),
                _ => self.remove_slot(slot),
            }
        }
        self.compact();
        let weak = PyWeakrefReference::new(observer)?.unbind();
        self.index.insert(key, self.slots.len());
        self.slots.push(Some(Entry { weak, key }));
        self.filled += 1;
        Ok(())
    }

    pub fn discard(&mut self, observer: &Bound<'_, PyAny>) {
        if let Some(&slot) = self.index.get(&(observer.as_ptr() as usize)) {
            self.remove_slot(slot);
        }
    }

    /// Number of observers that are still alive, dropping the rest.
    pub fn live_count(&mut self, py: Python<'_>) -> usize {
        let mut live = 0;
        for slot in 0..self.slots.len() {
            let observer = self.upgrade_slot(py, slot);
            match observer {
                Some(Some(_)) => live += 1,
                Some(None) => self.remove_slot(slot),
                None => {}
            }
        }
        live
    }

    fn upgrade_slot<'py>(&self, py: Python<'py>, slot: usize) -> Option<Option<Bound<'py, PyAny>>> {
        self.slots[slot]
            .as_ref()
            .map(|entry| entry.weak.bind(py).upgrade())
    }

    fn remove_slot(&mut self, slot: usize) {
        if let Some(entry) = self.slots[slot].take() {
            self.index.remove(&entry.key);
            self.filled -= 1;
        }
    }

    /// Drop tombstones. Only safe while no notification walk holds a cursor.
    fn compact(&mut self) {
        if self.walking > 0 || self.slots.len() == self.filled {
            return;
        }
        self.slots.retain(|slot| slot.is_some());
        self.index.clear();
        for (slot, entry) in self.slots.iter().enumerate() {
            if let Some(entry) = entry {
                self.index.insert(entry.key, slot);
            }
        }
    }
}

/// Call `update()` on every live observer of `producer`.
///
/// The walk re-reads the subscription list on every step, so observers added
/// during the wave are visited and observers removed during the wave are not.
pub fn notify_all(producer: &Bound<'_, Variable>) -> PyResult<()> {
    producer.borrow_mut().observers.walking += 1;
    let result = walk(producer);
    // A walk in progress pins the slot indices; release them even if the walk
    // failed, so later subscriptions can compact the list again.
    if let Ok(mut state) = producer.try_borrow_mut() {
        state.observers.walking -= 1;
    }
    result
}

fn walk(producer: &Bound<'_, Variable>) -> PyResult<()> {
    let py = producer.py();
    let mut slot = 0;
    loop {
        let observer = {
            let state = producer.borrow();
            if slot >= state.observers.slots.len() {
                return Ok(());
            }
            state.observers.upgrade_slot(py, slot)
        };
        match observer {
            Some(Some(observer)) => update(&observer)?,
            Some(None) => producer.borrow_mut().observers.remove_slot(slot),
            None => {}
        }
        slot += 1;
    }
}

/// Deliver one invalidation to `observer`.
///
/// Engine nodes are updated through the native path. Subclasses cannot
/// override `update`, so this is equivalent to calling the Python method.
fn update(observer: &Bound<'_, PyAny>) -> PyResult<()> {
    if let Ok(variable) = observer.cast::<Variable>() {
        return node::update(variable);
    }
    if let Ok(effect) = observer.cast::<Effect>() {
        return Effect::schedule(effect);
    }
    observer.call_method0("update").map(|_| ())
}
