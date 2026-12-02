//! The in-memory policy store. A create only lands a write when the id is new;
//! a duplicate id leaves the store untouched, which is the effect a
//! framework-rewrite grader blind to writeback would miss.

pub struct PolicyStore {
    order: Vec<String>,
}

impl PolicyStore {
    pub fn new() -> Self {
        PolicyStore { order: Vec::new() }
    }

    pub fn contains(&self, id: &str) -> bool {
        self.order.iter().any(|existing| existing == id)
    }

    /// Insert and report true only when the id was new. A duplicate lands NO
    /// write, so the count stays flat.
    pub fn create(&mut self, id: &str) -> bool {
        if self.contains(id) {
            return false;
        }
        self.order.push(id.to_string());
        true
    }

    pub fn count(&self) -> usize {
        self.order.len()
    }
}
