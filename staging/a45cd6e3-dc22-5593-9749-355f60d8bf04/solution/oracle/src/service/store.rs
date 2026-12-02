//! The axum state store. The create checks for a duplicate BEFORE inserting,
//! so a 409 lands no write and the count stays flat, matching the Rocket source.
//! An axum handler that inserted first and inspected the result afterwards would
//! land a write the source never lands.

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
