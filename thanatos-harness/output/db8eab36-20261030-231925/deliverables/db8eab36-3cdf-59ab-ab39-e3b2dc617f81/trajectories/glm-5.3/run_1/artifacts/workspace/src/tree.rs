//! A minimal re-implementation of the parts of `xml.etree.ElementTree` that
//! Python-Markdown relies on.
//!
//! Elements live in an arena (`Tree`) and are referred to by index. Identity
//! comparisons in the original code (`parent_map`, `list(node).index(child)`,
//! `p[i] == c`) become index comparisons here.

/// The value of `Element.text`, `Element.tail` or a stashed inline node.
///
/// Python-Markdown distinguishes plain `str` from `util.AtomicString` (a `str`
/// subclass) so that text which must not be processed further can be marked.
#[derive(Clone, Debug, PartialEq, Eq)]
pub struct Text {
    pub s: String,
    pub atomic: bool,
}

impl Text {
    pub fn new(s: impl Into<String>) -> Self {
        Text {
            s: s.into(),
            atomic: false,
        }
    }

    pub fn atomic(s: impl Into<String>) -> Self {
        Text {
            s: s.into(),
            atomic: true,
        }
    }
}

impl From<&str> for Text {
    fn from(value: &str) -> Self {
        Text::new(value)
    }
}

impl From<String> for Text {
    fn from(value: String) -> Self {
        Text::new(value)
    }
}

impl std::fmt::Display for Text {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        f.write_str(&self.s)
    }
}

/// A single element, mirroring `xml.etree.ElementTree.Element`.
#[derive(Clone, Debug, Default)]
pub struct Element {
    pub tag: String,
    pub text: Option<Text>,
    pub tail: Option<Text>,
    /// Attributes in insertion order, as `ElementTree` keeps them.
    pub attrs: Vec<(String, String)>,
    pub children: Vec<usize>,
}

/// A handle to an element in a [`Tree`].
pub type NodeId = usize;

/// The arena holding every element of a document.
#[derive(Clone, Debug, Default)]
pub struct Tree {
    pub nodes: Vec<Element>,
}

impl Tree {
    pub fn new() -> Self {
        Tree::default()
    }

    /// Create a detached element (`etree.Element`).
    pub fn create(&mut self, tag: &str) -> NodeId {
        self.nodes.push(Element {
            tag: tag.to_string(),
            ..Default::default()
        });
        self.nodes.len() - 1
    }

    pub fn create_with_attrs(&mut self, tag: &str, attrs: &[(&str, &str)]) -> NodeId {
        let id = self.create(tag);
        for (k, v) in attrs {
            self.set_attr(id, k, v);
        }
        id
    }

    /// Create an element appended to `parent` (`etree.SubElement`).
    pub fn subelement(&mut self, parent: NodeId, tag: &str) -> NodeId {
        let child = self.create(tag);
        self.nodes[parent].children.push(child);
        child
    }

    /// Append an existing element to `parent` (`parent.append(el)`).
    pub fn append(&mut self, parent: NodeId, child: NodeId) {
        self.nodes[parent].children.push(child);
    }

    /// `parent.insert(index, child)`.
    pub fn insert(&mut self, parent: NodeId, index: usize, child: NodeId) {
        let index = index.min(self.nodes[parent].children.len());
        self.nodes[parent].children.insert(index, child);
    }

    /// `parent.remove(child)` removes the first child equal to `child`.
    pub fn remove(&mut self, parent: NodeId, child: NodeId) {
        if let Some(pos) = self.nodes[parent].children.iter().position(|&c| c == child) {
            self.nodes[parent].children.remove(pos);
        }
    }

    /// The position of `child` in `parent`'s children.
    pub fn index_of(&self, parent: NodeId, child: NodeId) -> usize {
        self.nodes[parent]
            .children
            .iter()
            .position(|&c| c == child)
            .unwrap_or(0)
    }

    /// The last child of `parent`, if any.
    pub fn last_child(&self, parent: NodeId) -> Option<NodeId> {
        self.nodes[parent].children.last().copied()
    }

    /// `elem.get(key)` / `elem.get(key, default)`.
    pub fn get_attr(&self, node: NodeId, key: &str) -> Option<&str> {
        self.nodes[node]
            .attrs
            .iter()
            .find(|(k, _)| k == key)
            .map(|(_, v)| v.as_str())
    }

    pub fn get_attr_or(&self, node: NodeId, key: &str, default: &str) -> String {
        self.get_attr(node, key).unwrap_or(default).to_string()
    }

    /// `elem.set(key, value)` replaces an existing attribute in place.
    pub fn set_attr(&mut self, node: NodeId, key: &str, value: &str) {
        let value = value.to_string();
        for (k, v) in self.nodes[node].attrs.iter_mut() {
            if k == key {
                *v = value;
                return;
            }
        }
        self.nodes[node].attrs.push((key.to_string(), value));
    }

    /// `del elem.attrib[key]`; returns whether the key existed.
    pub fn del_attr(&mut self, node: NodeId, key: &str) -> bool {
        let attrs = &mut self.nodes[node].attrs;
        if let Some(pos) = attrs.iter().position(|(k, _)| k == key) {
            attrs.remove(pos);
            true
        } else {
            false
        }
    }

    pub fn has_attr(&self, node: NodeId, key: &str) -> bool {
        self.get_attr(node, key).is_some()
    }

    pub fn text(&self, node: NodeId) -> Option<&str> {
        self.nodes[node].text.as_ref().map(|t| t.s.as_str())
    }

    pub fn text_or(&self, node: NodeId) -> String {
        self.text(node).unwrap_or("").to_string()
    }

    pub fn set_text(&mut self, node: NodeId, text: impl Into<String>) {
        self.nodes[node].text = Some(Text::new(text));
    }

    pub fn set_text_t(&mut self, node: NodeId, text: Option<Text>) {
        self.nodes[node].text = text;
    }

    pub fn set_atomic_text(&mut self, node: NodeId, text: impl Into<String>) {
        self.nodes[node].text = Some(Text::atomic(text));
    }

    pub fn tail(&self, node: NodeId) -> Option<&str> {
        self.nodes[node].tail.as_ref().map(|t| t.s.as_str())
    }

    pub fn tail_or(&self, node: NodeId) -> String {
        self.tail(node).unwrap_or("").to_string()
    }

    pub fn set_tail(&mut self, node: NodeId, tail: impl Into<String>) {
        self.nodes[node].tail = Some(Text::new(tail));
    }

    pub fn set_tail_t(&mut self, node: NodeId, tail: Option<Text>) {
        self.nodes[node].tail = tail;
    }

    pub fn set_atomic_tail(&mut self, node: NodeId, tail: impl Into<String>) {
        self.nodes[node].tail = Some(Text::atomic(tail));
    }

    /// `elem.itertext()` as an iterator over the text pieces.
    pub fn itertext(&self, node: NodeId) -> Vec<Text> {
        let mut out = Vec::new();
        if let Some(t) = &self.nodes[node].text {
            out.push(t.clone());
        }
        for &child in &self.nodes[node].children {
            out.extend(self.itertext(child));
            if let Some(t) = &self.nodes[child].tail {
                out.push(t.clone());
            }
        }
        out
    }

    /// `root.iter()`: depth-first pre-order traversal.
    pub fn iter(&self, node: NodeId) -> Vec<NodeId> {
        let mut out = vec![node];
        for &child in &self.nodes[node].children {
            out.extend(self.iter(child));
        }
        out
    }

    /// `root.iter(tag)`.
    pub fn iter_tag(&self, node: NodeId, tag: &str) -> Vec<NodeId> {
        self.iter(node)
            .into_iter()
            .filter(|&n| self.nodes[n].tag == tag)
            .collect()
    }

    /// `elem.findall(tag)` restricted to direct children.
    pub fn findall_children(&self, node: NodeId, tag: &str) -> Vec<NodeId> {
        self.nodes[node]
            .children
            .iter()
            .copied()
            .filter(|&c| self.nodes[c].tag == tag)
            .collect()
    }

    /// `elem.find(tag)` restricted to direct children.
    pub fn find_child(&self, node: NodeId, tag: &str) -> Option<NodeId> {
        self.nodes[node]
            .children
            .iter()
            .copied()
            .find(|&c| self.nodes[c].tag == tag)
    }

    /// A deep copy of `node` (and its subtree), returning the new root.
    pub fn deep_copy(&mut self, node: NodeId) -> NodeId {
        let element = self.nodes[node].clone();
        self.nodes.push(element);
        let new = self.nodes.len() - 1;
        let children = self.nodes[new].children.clone();
        self.nodes[new].children.clear();
        for child in children {
            let copy = self.deep_copy(child);
            self.nodes[new].children.push(copy);
        }
        new
    }

    /// A mapping of every descendant (including `node`) to its parent.
    pub fn parent_map(&self, node: NodeId) -> std::collections::HashMap<NodeId, NodeId> {
        let mut map = std::collections::HashMap::new();
        let mut stack = vec![node];
        while let Some(parent) = stack.pop() {
            for &child in &self.nodes[parent].children {
                map.insert(child, parent);
                stack.push(child);
            }
        }
        map
    }
}

impl Tree {
    /// Copy a subtree from another tree into this one, returning the new root.
    ///
    /// The `md_in_html` extension stashes parsed elements and later moves them
    /// into the document tree, which is this operation.
    pub fn import_subtree(&mut self, other: &Tree, node: NodeId) -> NodeId {
        let element = other.nodes[node].clone();
        self.nodes.push(element);
        let new = self.nodes.len() - 1;
        let children = self.nodes[new].children.clone();
        self.nodes[new].children.clear();
        for child in children {
            let copy = self.import_subtree(other, child);
            self.nodes[new].children.push(copy);
        }
        new
    }
}
