//! The element tree the parser builds, modelled on `xml.etree.ElementTree`.
//!
//! Python-Markdown passes element objects around freely: it reparents them,
//! stashes them, builds parent maps and compares them by identity. Elements are
//! therefore kept in an arena and referred to by [`ElementId`], which gives the
//! same reference and identity semantics without reference counting.

use crate::pystr;

/// Handle of an element in an [`Arena`].
#[derive(Copy, Clone, PartialEq, Eq, Hash, Debug, PartialOrd, Ord)]
pub struct ElementId(usize);

/// Character data of an element.
///
/// The `atomic` flag corresponds to `markdown.util.AtomicString`: text that no
/// further inline processing should touch.
#[derive(Clone, Debug, Default, PartialEq, Eq)]
pub struct Text {
    pub value: String,
    pub atomic: bool,
}

impl Text {
    /// Plain character data.
    pub fn plain(value: impl Into<String>) -> Text {
        Text {
            value: value.into(),
            atomic: false,
        }
    }

    /// An `AtomicString`.
    pub fn atomic(value: impl Into<String>) -> Text {
        Text {
            value: value.into(),
            atomic: true,
        }
    }
}

/// One element: tag, attributes in insertion order, text, tail and children.
#[derive(Clone, Debug, Default)]
pub struct Element {
    pub tag: String,
    pub attrib: Vec<(String, String)>,
    pub text: Option<Text>,
    pub tail: Option<Text>,
    pub children: Vec<ElementId>,
}

/// Storage for all elements of a document.
#[derive(Clone, Debug, Default)]
pub struct Arena {
    nodes: Vec<Element>,
}

impl Arena {
    /// An empty arena.
    pub fn new() -> Arena {
        Arena::default()
    }

    /// Create a free-standing element, as `etree.Element(tag)` does.
    pub fn element(&mut self, tag: &str) -> ElementId {
        self.nodes.push(Element {
            tag: tag.to_string(),
            ..Element::default()
        });
        ElementId(self.nodes.len() - 1)
    }

    /// Create an element with attributes.
    pub fn element_with(&mut self, tag: &str, attrib: Vec<(String, String)>) -> ElementId {
        let id = self.element(tag);
        self[id].attrib = attrib;
        id
    }

    /// Create an element and append it to `parent`, as `etree.SubElement` does.
    pub fn sub_element(&mut self, parent: ElementId, tag: &str) -> ElementId {
        let id = self.element(tag);
        self[parent].children.push(id);
        id
    }

    /// Deep copy of `id` and all its descendants, as `copy.deepcopy` does.
    pub fn deep_copy(&mut self, id: ElementId) -> ElementId {
        let node = self[id].clone();
        let new = self.element(&node.tag);
        self[new].attrib = node.attrib;
        self[new].text = node.text;
        self[new].tail = node.tail;
        let children: Vec<ElementId> = node.children.iter().map(|c| self.deep_copy(*c)).collect();
        self[new].children = children;
        new
    }

    /// Append `child` to `parent`.
    pub fn append(&mut self, parent: ElementId, child: ElementId) {
        self[parent].children.push(child);
    }

    /// Insert `child` into `parent` at `index`, clamping like Python's `list.insert`.
    pub fn insert(&mut self, parent: ElementId, index: usize, child: ElementId) {
        let len = self[parent].children.len();
        self[parent].children.insert(index.min(len), child);
    }

    /// Remove `child` from `parent`; does nothing when it is not a child.
    pub fn remove(&mut self, parent: ElementId, child: ElementId) {
        self[parent].children.retain(|c| *c != child);
    }

    /// Children of an element.
    pub fn children(&self, id: ElementId) -> Vec<ElementId> {
        self[id].children.clone()
    }

    /// Number of children, which is what `len(element)` returns in Python.
    pub fn len(&self, id: ElementId) -> usize {
        self[id].children.len()
    }

    /// Last child, if any.
    pub fn last_child(&self, id: ElementId) -> Option<ElementId> {
        self[id].children.last().copied()
    }

    /// Position of `child` among the children of `parent`.
    pub fn index(&self, parent: ElementId, child: ElementId) -> Option<usize> {
        self[parent].children.iter().position(|c| *c == child)
    }

    /// Tag of an element.
    pub fn tag(&self, id: ElementId) -> &str {
        &self[id].tag
    }

    /// Value of an attribute.
    pub fn get(&self, id: ElementId, key: &str) -> Option<&str> {
        self[id]
            .attrib
            .iter()
            .find(|(k, _)| k == key)
            .map(|(_, v)| v.as_str())
    }

    /// Set an attribute, keeping the position of an existing key.
    pub fn set(&mut self, id: ElementId, key: &str, value: impl Into<String>) {
        let value = value.into();
        match self[id].attrib.iter_mut().find(|(k, _)| k == key) {
            Some(slot) => slot.1 = value,
            None => self[id].attrib.push((key.to_string(), value)),
        }
    }

    /// Remove an attribute and return its value.
    pub fn remove_attr(&mut self, id: ElementId, key: &str) -> Option<String> {
        let pos = self[id].attrib.iter().position(|(k, _)| k == key)?;
        Some(self[id].attrib.remove(pos).1)
    }

    /// Text of an element as a string slice.
    pub fn text(&self, id: ElementId) -> Option<&str> {
        self[id].text.as_ref().map(|t| t.value.as_str())
    }

    /// Tail of an element as a string slice.
    pub fn tail(&self, id: ElementId) -> Option<&str> {
        self[id].tail.as_ref().map(|t| t.value.as_str())
    }

    /// Set the text to plain character data.
    pub fn set_text(&mut self, id: ElementId, value: impl Into<String>) {
        self[id].text = Some(Text::plain(value));
    }

    /// Set the tail to plain character data.
    pub fn set_tail(&mut self, id: ElementId, value: impl Into<String>) {
        self[id].tail = Some(Text::plain(value));
    }

    /// Document order traversal of `id` and its descendants, like `Element.iter()`.
    pub fn iter(&self, id: ElementId) -> Vec<ElementId> {
        let mut out = Vec::new();
        self.collect_iter(id, &mut out);
        out
    }

    fn collect_iter(&self, id: ElementId, out: &mut Vec<ElementId>) {
        out.push(id);
        for child in &self[id].children {
            self.collect_iter(*child, out);
        }
    }

    /// Document order traversal restricted to elements with the given tag.
    pub fn iter_tag(&self, id: ElementId, tag: &str) -> Vec<ElementId> {
        self.iter(id)
            .into_iter()
            .filter(|e| self[*e].tag == tag)
            .collect()
    }

    /// Concatenation of all text and tails below `id`, like `Element.itertext()`.
    pub fn itertext(&self, id: ElementId) -> String {
        let mut out = String::new();
        self.collect_text(id, &mut out, false);
        out
    }

    fn collect_text(&self, id: ElementId, out: &mut String, with_tail: bool) {
        if let Some(t) = &self[id].text {
            out.push_str(&t.value);
        }
        for child in &self[id].children {
            self.collect_text(*child, out, true);
        }
        if with_tail {
            if let Some(t) = &self[id].tail {
                out.push_str(&t.value);
            }
        }
    }

    /// Map from each element below `root` to its parent, like the dictionary
    /// comprehension `{c: p for p in tree.iter() for c in p}`.
    pub fn parent_map(&self, root: ElementId) -> Vec<(ElementId, ElementId)> {
        let mut out = Vec::new();
        for parent in self.iter(root) {
            for child in &self[parent].children {
                out.push((*child, parent));
            }
        }
        out
    }
}

impl std::ops::Index<ElementId> for Arena {
    type Output = Element;
    fn index(&self, id: ElementId) -> &Element {
        &self.nodes[id.0]
    }
}

impl std::ops::IndexMut<ElementId> for Arena {
    fn index_mut(&mut self, id: ElementId) -> &mut Element {
        &mut self.nodes[id.0]
    }
}

/// `True` when the text is non-empty after stripping, which is the shape of
/// many `if not elem.text or not elem.text.strip()` tests.
pub fn has_content(text: Option<&str>) -> bool {
    text.map(|t| !pystr::strip(t).is_empty()).unwrap_or(false)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn attributes_keep_insertion_order() {
        let mut a = Arena::new();
        let e = a.element("a");
        a.set(e, "href", "x");
        a.set(e, "class", "y");
        a.set(e, "href", "z");
        assert_eq!(
            a[e].attrib,
            vec![
                ("href".to_string(), "z".to_string()),
                ("class".to_string(), "y".to_string())
            ]
        );
    }

    #[test]
    fn itertext_walks_text_and_tails() {
        let mut a = Arena::new();
        let p = a.element("p");
        a.set_text(p, "one ");
        let em = a.sub_element(p, "em");
        a.set_text(em, "two");
        a.set_tail(em, " three");
        assert_eq!(a.itertext(p), "one two three");
    }

    #[test]
    fn deep_copy_is_independent() {
        let mut a = Arena::new();
        let p = a.element("p");
        let c = a.sub_element(p, "em");
        a.set_text(c, "x");
        let q = a.deep_copy(p);
        let qc = a.children(q)[0];
        a.set_text(qc, "y");
        assert_eq!(a.text(c), Some("x"));
        assert_eq!(a.text(qc), Some("y"));
    }
}
