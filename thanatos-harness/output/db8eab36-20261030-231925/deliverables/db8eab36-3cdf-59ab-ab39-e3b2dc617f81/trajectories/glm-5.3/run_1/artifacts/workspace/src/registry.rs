//! A priority sorted registry, mirroring `markdown.util.Registry`.
//!
//! Items are sorted by priority from highest to lowest. Registration order is
//! retained for equal priorities through a stable sort of the whole history.

#[derive(Clone, Debug)]
struct Entry {
    name: String,
    priority: f64,
    order: usize,
}

#[derive(Clone, Debug)]
pub struct Registry<T> {
    data: Vec<(String, T)>,
    entries: Vec<Entry>,
    sorted: bool,
    next_order: usize,
}

impl<T> Registry<T> {
    pub fn new() -> Self {
        Registry {
            data: Vec::new(),
            entries: Vec::new(),
            sorted: false,
            next_order: 0,
        }
    }

    /// Add an item with the given name and priority. Registering a name that
    /// already exists replaces the old item and re-sorts by the new priority.
    pub fn register(&mut self, item: T, name: &str, priority: f64) {
        if self.contains(name) {
            self.deregister(name, true);
        }
        self.sorted = false;
        let entry = Entry {
            name: name.to_string(),
            priority,
            order: self.next_order,
        };
        self.next_order += 1;
        self.data.push((name.to_string(), item));
        self.entries.push(entry);
    }

    pub fn contains(&self, name: &str) -> bool {
        self.data.iter().any(|(k, _)| k == name)
    }

    pub fn deregister(&mut self, name: &str, strict: bool) {
        self.sort_entries();
        if let Some(index) = self.get_index_for_name(name) {
            self.entries.remove(index);
            if let Some(pos) = self.data.iter().position(|(k, _)| k == name) {
                self.data.remove(pos);
            }
        } else if strict {
            // The original raises `ValueError`; callers in this crate never
            // deregister unknown names, so this is unreachable in practice.
            panic!("No item named \"{name}\" exists.");
        }
    }

    pub fn get_index_for_name(&self, name: &str) -> Option<usize> {
        if !self.contains(name) {
            return None;
        }
        self.sorted_entries()
            .iter()
            .position(|e| e.name == name)
    }

    fn sorted_entries(&self) -> Vec<Entry> {
        let mut entries = self.entries.clone();
        entries.sort_by(|a, b| {
            b.priority
                .partial_cmp(&a.priority)
                .unwrap_or(std::cmp::Ordering::Equal)
                .then(a.order.cmp(&b.order))
        });
        entries
    }

    fn sort_entries(&mut self) {
        if !self.sorted {
            self.entries = self.sorted_entries();
            self.sorted = true;
        }
    }

    pub fn len(&self) -> usize {
        self.entries.len()
    }

    pub fn is_empty(&self) -> bool {
        self.entries.is_empty()
    }

    pub fn get_by_name(&self, name: &str) -> Option<&T> {
        self.data.iter().find(|(k, _)| k == name).map(|(_, v)| v)
    }

    pub fn get_by_index(&self, index: usize) -> Option<&T> {
        self.entries
            .get(index)
            .and_then(|e| self.get_by_name(&e.name))
    }

    pub fn get_by_index_mut(&mut self, index: usize) -> Option<&mut T> {
        let name = self.entries.get(index).map(|e| e.name.clone());
        match name {
            Some(name) => self
                .data
                .iter_mut()
                .find(|(k, _)| *k == name)
                .map(|(_, v)| v),
            None => None,
        }
    }

    /// The items in priority order (highest first).
    pub fn items(&mut self) -> Vec<&T> {
        self.sort_entries();
        self.entries
            .iter()
            .filter_map(|e| self.get_by_name(&e.name))
            .collect()
    }

    /// The names in priority order.
    pub fn names(&mut self) -> Vec<String> {
        self.sort_entries();
        self.entries.iter().map(|e| e.name.clone()).collect()
    }
}
