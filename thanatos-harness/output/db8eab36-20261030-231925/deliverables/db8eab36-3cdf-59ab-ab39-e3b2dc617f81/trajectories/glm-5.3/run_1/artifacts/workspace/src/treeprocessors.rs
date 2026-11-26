//! Tree processors: the inline processor, the prettify processor and the
//! unescape processor.

use crate::core::Markdown;
use crate::inlinepatterns::{self, Handled, InlinePattern, StashValue};
use crate::registry::Registry;
use crate::tree::{NodeId, Text, Tree};
use std::collections::HashMap;

/// The kinds of tree processor.
#[derive(Clone, Debug, PartialEq, Eq)]
pub enum TreeKind {
    /// The inline processor: applies inline patterns.
    Inline,
    /// The `smarty` extension's separate inline processor.
    SmartyInline,
    /// `PrettifyTreeprocessor`: add line breaks to the document.
    Prettify,
    /// `UnescapeTreeprocessor`: restore escaped characters.
    Unescape,
    /// The `abbr` extension's tree processor.
    Abbr,
    /// The `attr_list` extension's tree processor.
    AttrList,
    /// The `legacy_attrs` extension's tree processor.
    LegacyAttrs,
    /// The `footnotes` extension's tree processors.
    Footnote,
    FootnoteDuplicate,
    FootnoteReorder,
    /// The `toc` extension's tree processor.
    Toc,
}

/// Build the default tree processors for Markdown.
pub fn build_treeprocessors(md: &Markdown) -> Registry<TreeKind> {
    let mut treeprocessors: Registry<TreeKind> = Registry::new();
    treeprocessors.register(TreeKind::Inline, "inline", 20.0);
    treeprocessors.register(TreeKind::Prettify, "prettify", 10.0);
    treeprocessors.register(TreeKind::Unescape, "unescape", 0.0);
    let _ = md;
    treeprocessors
}

/// The inline tree processor: traverses the tree applying inline patterns.
pub struct InlineTreeprocessor {
    /// The stashed nodes, keyed by their placeholder id.
    pub stashed_nodes: HashMap<String, StashValue>,
    /// The tags of the ancestors of the current node.
    pub ancestors: Vec<String>,
    /// A mapping of every node to its parent.
    pub parent_map: HashMap<NodeId, NodeId>,
}

impl InlineTreeprocessor {
    pub fn new() -> Self {
        InlineTreeprocessor {
            stashed_nodes: HashMap::new(),
            ancestors: Vec::new(),
            parent_map: HashMap::new(),
        }
    }

    /// `__makePlaceholder`: generate a placeholder for a stashed node.
    fn make_placeholder(&self) -> (String, String) {
        let id = format!("{:04}", self.stashed_nodes.len());
        let placeholder = crate::util::inline_placeholder(&id);
        (id, placeholder)
    }

    /// `__findPlaceholder`: extract the id from `data` starting at `index`.
    fn find_placeholder(&self, data: &str, index: usize) -> (Option<String>, usize) {
        let re = crate::pytext::py_compile(crate::util::INLINE_PLACEHOLDER_RE);
        let byte_index = crate::pytext::byte_index(data, index);
        match re.captures_from_pos(data, byte_index) {
            Ok(Some(caps)) => {
                let id = caps
                    .get(1)
                    .map(|g| g.as_str().to_string())
                    .unwrap_or_default();
                let end = crate::pytext::char_index(data, caps.get(0).map(|m| m.end()).unwrap_or(0));
                (Some(id), end)
            }
            _ => (None, index + 1),
        }
    }

    /// `__stashNode`: add a node to the stash, returning its placeholder.
    fn stash_node(&mut self, node: StashValue) -> String {
        let (id, placeholder) = self.make_placeholder();
        self.stashed_nodes.insert(id, node);
        placeholder
    }

    /// `__handleInline`: process a string with the inline patterns.
    #[allow(clippy::too_many_lines)]
    fn handle_inline(
        &mut self,
        md: &mut Markdown,
        tree: &mut Tree,
        data: Text,
        pattern_index: usize,
    ) -> Text {
        if data.atomic {
            return data;
        }
        let mut data = data;
        let mut pattern_index = pattern_index;
        let mut start_index = 0usize;
        let count = md.inlinepatterns.len();
        while pattern_index < count {
            let pattern = md
                .inlinepatterns
                .get_by_index(pattern_index)
                .cloned()
                .unwrap_or_else(|| md.inlinepatterns.get_by_index(0).unwrap().clone());
            let (new_data, matched, new_start) =
                self.apply_pattern(md, tree, &pattern, &data, pattern_index, start_index);
            data = Text {
                s: new_data,
                atomic: false,
            };
            start_index = new_start;
            if !matched {
                pattern_index += 1;
            }
        }
        data
    }

    /// `__applyPattern`: check whether the text fits the pattern.
    #[allow(clippy::too_many_lines)]
    fn apply_pattern(
        &mut self,
        md: &mut Markdown,
        tree: &mut Tree,
        pattern: &InlinePattern,
        data: &Text,
        pattern_index: usize,
        start_index: usize,
    ) -> (String, bool, usize) {
        for exclude in &pattern.ancestor_excludes {
            if self.ancestors.contains(&exclude.to_lowercase()) {
                return (data.s.clone(), false, 0);
            }
        }

        // `handleMatch` may reject our first match, so iterate over the buffer
        // looking for matches until we can't find any more.
        let mut scan = crate::pytext::byte_index(&data.s, start_index);
        let mut found: Option<(inlinepatterns::Handled, usize, usize)> = None;
        while scan <= data.s.len() {
            let caps = match pattern.re.captures_from_pos(data.s.as_str(), scan) {
                Ok(Some(caps)) => caps,
                _ => break,
            };
            let m_end = caps.get(0).map(|m| m.end()).unwrap_or(0);
            let m_start_char = crate::pytext::char_index(&data.s, m_end.min(data.s.len()));
            let mut ctx = inlinepatterns::PatternContext {
                md,
                tree,
                stash: &mut self.stashed_nodes,
            };
            let handled = inlinepatterns::handle_match(&mut ctx, pattern, &caps, &data.s);
            match handled {
                // The bounds are the region the pattern says it replaced, which
                // is not necessarily the extent of the match.
                Handled::Node(node, start, end) => {
                    found = Some((Handled::Node(node, start, end), start, end));
                    break;
                }
                Handled::Skip(end) => {
                    found = Some((Handled::Skip(end), 0, end));
                    break;
                }
                Handled::NoMatch => {
                    // The match was rejected: keep searching past it, exactly
                    // as `finditer` resumes at the end of the rejected match.
                    scan = if m_end > scan { m_end } else { scan + 1 };
                    let _ = m_start_char;
                }
            }
        }

        let Some((handled, start, end)) = found else {
            return (data.s.clone(), false, 0);
        };

        let node = match handled {
            Handled::Node(node, ..) => Some(node),
            Handled::Skip(skip_end) => return (data.s.clone(), true, skip_end),
            Handled::NoMatch => return (data.s.clone(), false, 0),
        };

        let node = match node {
            Some(inlinepatterns::StashValue::Element(node)) => node,
            Some(inlinepatterns::StashValue::Str(text)) => {
                let placeholder = self.stash_node(inlinepatterns::StashValue::Str(text));
                let new_data = format!(
                    "{}{placeholder}{}",
                    crate::pytext::py_slice(&data.s, 0, start),
                    crate::pytext::py_slice(&data.s, end, crate::pytext::py_len(&data.s))
                );
                return (new_data, true, start + crate::pytext::py_len(&placeholder));
            }
            None => return (data.s.clone(), true, end),
        };

        // Process the node's text and tails, unless the text is atomic.
        let text_atomic = tree.nodes[node]
            .text
            .as_ref()
            .map(|t| t.atomic)
            .unwrap_or(false);
        if !text_atomic {
            let mut children = vec![node];
            children.extend(tree.nodes[node].children.clone());
            for child in children {
                if let Some(child_text) = tree.nodes[child].text.clone() {
                    if !child_text.s.is_empty() {
                        self.ancestors.push(tree.nodes[child].tag.to_lowercase());
                        let processed = self.handle_inline(md, tree, child_text, pattern_index + 1);
                        tree.set_text_t(child, Some(processed));
                        self.ancestors.pop();
                    }
                }
                if let Some(tail) = tree.nodes[child].tail.clone() {
                    if !tail.s.is_empty() {
                        let processed = self.handle_inline(md, tree, tail, pattern_index);
                        tree.set_tail_t(child, Some(processed));
                    }
                }
            }
        }

        let placeholder = self.stash_node(inlinepatterns::StashValue::Element(node));
        let new_data = format!(
            "{}{placeholder}{}",
            crate::pytext::py_slice(&data.s, 0, start),
            crate::pytext::py_slice(&data.s, end, crate::pytext::py_len(&data.s))
        );
        // Return the index just past the placeholder so the next call scans
        // only the unprocessed tail.
        (
            new_data,
            true,
            start + crate::pytext::py_len(&placeholder),
        )
    }

    /// `__processElementText`: process the placeholders in an element's text or
    /// tail.
    fn process_element_text(
        &mut self,
        md: &mut Markdown,
        tree: &mut Tree,
        node: NodeId,
        subnode: NodeId,
        is_text: bool,
    ) {
        let text = if is_text {
            tree.nodes[subnode].text.take()
        } else {
            tree.nodes[subnode].tail.take()
        };
        let child_result = self.process_placeholders(md, tree, text, subnode, is_text);

        let pos = if !is_text && node != subnode {
            tree.index_of(node, subnode) + 1
        } else {
            0
        };
        // The result is reversed first, then inserted at the same position, so
        // the elements keep their original order.
        for (new_child, _) in child_result.into_iter().rev() {
            tree.insert(node, pos, new_child);
        }
    }

    /// `__processPlaceholders`: process a string with placeholders and generate
    /// the elements it represents.
    #[allow(clippy::too_many_lines)]
    fn process_placeholders(
        &mut self,
        md: &mut Markdown,
        tree: &mut Tree,
        data: Option<Text>,
        parent: NodeId,
        is_text: bool,
    ) -> Vec<(NodeId, Vec<String>)> {
        let mut result: Vec<(NodeId, Vec<String>)> = Vec::new();

        let link_text = |tree: &mut Tree, result: &mut Vec<(NodeId, Vec<String>)>, text: &str| {
            if text.is_empty() {
                return;
            }
            if let Some((last, _)) = result.last_mut() {
                let tail = tree.tail_or(*last);
                tree.set_tail(*last, format!("{tail}{text}"));
            } else if !is_text {
                let tail = tree.tail_or(parent);
                tree.set_tail(parent, format!("{tail}{text}"));
            } else {
                let text_now = tree.text_or(parent);
                tree.set_text(parent, format!("{text_now}{text}"));
            }
        };

        let Some(data) = data else {
            return result;
        };
        if data.s.is_empty() {
            return result;
        }
        let atomic = data.atomic;
        let data = data.s;
        let prefix = crate::util::inline_placeholder_prefix();
        let mut start = 0usize;
        let mut remaining = data.clone();
        while !remaining.is_empty() {
            let byte_start = crate::pytext::byte_index(&remaining, start);
            let index = match remaining[byte_start..].find(&prefix) {
                Some(offset) => crate::pytext::char_index(&remaining, byte_start + offset),
                None => {
                    // No more placeholders: link the rest of the text.
                    let text = crate::pytext::py_slice_from(&remaining, start);
                    if atomic {
                        let _ = Text::atomic(text.clone());
                        link_text(tree, &mut result, &text);
                    } else {
                        link_text(tree, &mut result, &text);
                    }
                    break;
                }
            };
            let (id, ph_end) = self.find_placeholder(&remaining, index);
            match id.as_deref().and_then(|id| self.stashed_nodes.get(id)) {
                Some(inlinepatterns::StashValue::Str(stashed)) => {
                    if index > start {
                        let text = crate::pytext::py_slice(&remaining, start, index);
                        link_text(tree, &mut result, &text);
                    }
                    let stashed = stashed.clone();
                    link_text(tree, &mut result, &stashed);
                    start = ph_end;
                }
                Some(inlinepatterns::StashValue::Element(node)) => {
                    let node = *node;
                    if index > start {
                        let text = crate::pytext::py_slice(&remaining, start, index);
                        link_text(tree, &mut result, &text);
                    }
                    // The node may itself contain placeholders in its tails
                    // and its children's texts.
                    let mut children = vec![node];
                    children.extend(tree.nodes[node].children.clone());
                    for child in children {
                        let tail = tree.nodes[child].tail.clone();
                        if tail.map(|t| !t.s.trim().is_empty()).unwrap_or(false) {
                            self.process_element_text(md, tree, node, child, false);
                        }
                        let text = tree.nodes[child].text.clone();
                        if text.map(|t| !t.s.trim().is_empty()).unwrap_or(false) {
                            self.process_element_text(md, tree, child, child, true);
                        }
                    }
                    start = ph_end;
                    result.push((node, self.ancestors.clone()));
                }
                None => {
                    // A wrong placeholder: keep the text.
                    let end = index + crate::pytext::py_len(&prefix);
                    let text = crate::pytext::py_slice(&remaining, start, end);
                    link_text(tree, &mut result, &text);
                    start = end;
                }
            }
        }
        result
    }

    /// `__build_ancestors`: build the ancestor list for a node.
    fn build_ancestors(&self, tree: &Tree, parent: Option<NodeId>, parents: &mut Vec<String>) {
        let mut ancestors: Vec<String> = Vec::new();
        let mut current = parent;
        while let Some(node) = current {
            ancestors.push(tree.nodes[node].tag.to_lowercase());
            current = self.parent_map.get(&node).copied();
        }
        ancestors.reverse();
        parents.extend(ancestors);
    }

    /// Apply the inline patterns to a parsed Markdown tree.
    #[allow(clippy::too_many_lines)]
    pub fn run(
        &mut self,
        md: &mut Markdown,
        tree: &mut Tree,
        root: NodeId,
        extra_ancestors: &[String],
    ) {
        self.stashed_nodes.clear();

        let mut tree_parents: Vec<String> = extra_ancestors.to_vec();
        self.parent_map = tree.parent_map(root);
        let mut stack: std::collections::VecDeque<(NodeId, Vec<String>)> =
            std::collections::VecDeque::from(vec![(root, tree_parents.clone())]);
        self.build_ancestors(tree, Some(root), &mut tree_parents);

        while let Some((curr, parents)) = stack.pop_front() {
            // The stack is processed in order, like a queue.
            self.ancestors = parents;
            if curr != root {
                self.ancestors.push(tree.nodes[curr].tag.to_lowercase());
            }

            let mut insert_queue: Vec<(NodeId, Vec<(NodeId, Vec<String>)>)> = Vec::new();
            let mut index = 0usize;
            while index < tree.nodes[curr].children.len() {
                let child = tree.nodes[curr].children[index];
                let text = tree.nodes[child].text.clone();
                if let Some(text) = text {
                    if !text.s.is_empty() && !text.atomic {
                        self.ancestors.push(tree.nodes[child].tag.to_lowercase());
                        tree.set_text_t(child, None);
                        let processed =
                            self.handle_inline(md, tree, text, 0);
                        let lst = self.process_placeholders(md, tree, Some(processed), child, true);
                        for (node, _) in &lst {
                            self.parent_map.insert(*node, child);
                        }
                        for item in lst.clone() {
                            stack.push_back(item);
                        }
                        insert_queue.push((child, lst));
                        self.ancestors.pop();
                    }
                }
                if let Some(tail) = tree.nodes[child].tail.clone() {
                    if !tail.s.is_empty() {
                        let processed = self.handle_inline(md, tree, tail, 0);
                        let dummy = tree.create("d");
                        tree.set_tail_t(child, None);
                        let tail_result =
                            self.process_placeholders(md, tree, Some(processed), dummy, false);
                        let dummy_tail = tree.tail_or(dummy);
                        if !dummy_tail.is_empty() {
                            tree.set_tail(child, dummy_tail);
                        }
                        let pos = tree.index_of(curr, child) + 1;
                        for (new_child, _) in tail_result.iter().rev() {
                            self.parent_map.insert(*new_child, curr);
                            tree.insert(curr, pos, *new_child);
                        }
                    }
                }
                if !tree.nodes[child].children.is_empty() {
                    self.parent_map.insert(child, curr);
                    stack.push_back((child, self.ancestors.clone()));
                }
                index += 1;
            }

            for (element, lst) in insert_queue {
                for (i, (new_child, _)) in lst.iter().enumerate() {
                    tree.insert(element, i, *new_child);
                }
            }
        }
    }
}

/// `PrettifyTreeprocessor`: add line breaks to the document.
pub fn prettify_run(md: &mut Markdown, tree: &mut Tree, root: NodeId) {
    prettify_etree(md, tree, root);
    // Do the `<br />`s separately as they are often in the middle of inline
    // content and missed by `_prettifyETree`.
    for br in tree.iter_tag(root, "br") {
        let tail = tree.tail_or(br);
        if tail.trim().is_empty() {
            tree.set_tail(br, "\n");
        } else {
            tree.set_tail(br, format!("\n{tail}"));
        }
    }
    // Clean up the extra empty lines at the end of code blocks.
    for pre in tree.iter_tag(root, "pre") {
        if let Some(code) = tree.nodes[pre].children.first().copied() {
            if tree.nodes[code].tag == "code" && tree.nodes[code].children.is_empty() {
                if let Some(text) = tree.nodes[code].text.clone() {
                    tree.set_atomic_text(code, format!("{}\n", text.s.trim_end()));
                }
            }
        }
    }
}

fn prettify_etree(md: &mut Markdown, tree: &mut Tree, elem: NodeId) {
    let i = "\n";
    let tag = tree.nodes[elem].tag.clone();
    if md.is_block_level(&tag) && tag != "code" && tag != "pre" {
        let text_empty = tree
            .text(elem)
            .map(|t| t.trim().is_empty())
            .unwrap_or(true);
        let first_is_block = tree
            .nodes[elem]
            .children
            .first()
            .map(|&c| md.is_block_level(&tree.nodes[c].tag))
            .unwrap_or(false);
        if text_empty && !tree.nodes[elem].children.is_empty() && first_is_block {
            tree.set_text(elem, i);
        }
        for child in tree.nodes[elem].children.clone() {
            if md.is_block_level(&tree.nodes[child].tag) {
                prettify_etree(md, tree, child);
            }
        }
    }
    if tree.tail(elem).map(|t| t.trim().is_empty()).unwrap_or(true) {
        tree.set_tail(elem, i);
    }
}

/// `UnescapeTreeprocessor`: restore escaped characters.
pub fn unescape_run(tree: &mut Tree, root: NodeId) {
    for elem in tree.iter(root) {
        if let Some(text) = tree.nodes[elem].text.clone() {
            if !text.s.is_empty() && tree.nodes[elem].tag != "code" {
                let unescaped = inlinepatterns::unescape_escapes(&text.s);
                let atomic = text.atomic;
                tree.set_text_t(
                    elem,
                    Some(Text {
                        s: unescaped,
                        atomic,
                    }),
                );
            }
        }
        if let Some(tail) = tree.nodes[elem].tail.clone() {
            if !tail.s.is_empty() {
                let unescaped = inlinepatterns::unescape_escapes(&tail.s);
                let atomic = tail.atomic;
                tree.set_tail_t(
                    elem,
                    Some(Text {
                        s: unescaped,
                        atomic,
                    }),
                );
            }
        }
        let attrs = tree.nodes[elem].attrs.clone();
        for (key, value) in attrs {
            let unescaped = inlinepatterns::unescape_escapes(&value);
            tree.set_attr(elem, &key, &unescaped);
        }
    }
}

/// Run a tree processor.
#[allow(clippy::too_many_lines)]
pub fn run(
    md: &mut Markdown,
    tree: &mut Tree,
    root: NodeId,
    kind: TreeKind,
) -> Result<(), crate::core::MarkdownError> {
    match kind {
        TreeKind::Inline => {
            let mut processor = InlineTreeprocessor::new();
            processor.run(md, tree, root, &[]);
        }
        TreeKind::SmartyInline => {
            let mut processor = InlineTreeprocessor::new();
            // The smarty processor uses only the patterns the extension
            // registered, so swap the registries while it runs.
            std::mem::swap(&mut md.inlinepatterns, &mut md.smarty_patterns);
            processor.run(md, tree, root, &[]);
            std::mem::swap(&mut md.inlinepatterns, &mut md.smarty_patterns);
        }
        TreeKind::Prettify => prettify_run(md, tree, root),
        TreeKind::Unescape => unescape_run(tree, root),
        TreeKind::Abbr => crate::extensions::abbr_run(md, tree, root),
        TreeKind::AttrList => crate::extensions::attr_list::run(md, tree, root),
        TreeKind::LegacyAttrs => crate::extensions::legacy_attrs_run(tree, root),
        TreeKind::Footnote => crate::extensions::footnotes::treeprocessor_run(md, tree, root),
        TreeKind::FootnoteDuplicate => {
            crate::extensions::footnotes::duplicate_run(md, tree, root)
        }
        TreeKind::FootnoteReorder => crate::extensions::footnotes::reorder_run(md, tree, root),
        TreeKind::Toc => crate::extensions::toc::run(md, tree, root),
    }
    Ok(())
}

/// The `abbr` extension's tree processor.
pub fn abbr_tree_run(md: &mut Markdown, tree: &mut Tree, root: NodeId) {
    crate::extensions::abbr_run(md, tree, root);
}
