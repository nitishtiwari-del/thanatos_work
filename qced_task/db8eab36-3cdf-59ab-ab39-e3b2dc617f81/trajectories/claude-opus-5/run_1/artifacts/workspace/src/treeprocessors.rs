// Python Markdown
//
// A Rust implementation of John Gruber's Markdown, ported from Python-Markdown.
//
// Copyright 2007-2023 The Python Markdown Project (v. 1.7 and later)
// Copyright 2004, 2005, 2006 Yuri Takhteyev (v. 0.2-1.6b)
// Copyright 2004 Manfred Stienstra (the original version)
//
// License: BSD (see LICENSE.md for details).

//! Tree processors manipulate the tree the block processors created.
//!
//! Mirrors `markdown.treeprocessors`.

use std::collections::HashMap;
use std::rc::Rc;
use std::sync::OnceLock;

use crate::core::Md;
use crate::etree::{ElementId, Text};
use crate::extensions::{abbr, attr_list, footnotes, legacy_attrs, smarty, toc};
use crate::inlinepatterns::{self, Handled, InlinePattern, Node};
use crate::pyre::Pattern;
use crate::pystr;
use crate::util;

/// `markdown.util.INLINE_PLACEHOLDER_RE`.
pub fn inline_placeholder_re() -> &'static Pattern {
    static RE: OnceLock<Pattern> = OnceLock::new();
    RE.get_or_init(|| Pattern::new(util::INLINE_PLACEHOLDER_RE))
}

/// The pattern `UnescapeTreeprocessor` restores escaped characters with.
pub fn unescape_re() -> &'static Pattern {
    static RE: OnceLock<Pattern> = OnceLock::new();
    RE.get_or_init(|| Pattern::new("\u{2}(\\d+)\u{3}"))
}

/// State the inline tree processor keeps while it walks a tree.
///
/// Inline processors reach into it through `md.treeprocessors['inline']`, which
/// is how `Pattern.unescape` resolves placeholders back to their content.
#[derive(Clone, Debug, Default)]
pub struct InlineState {
    pub stashed_nodes: HashMap<String, Node>,
}

/// The tree processors this crate provides.
#[derive(Clone, Debug)]
pub enum TreeProc {
    /// Apply the inline patterns of `md.inlinePatterns`.
    Inline,
    /// Apply the separate pattern set `smarty` builds.
    Smarty,
    Prettify,
    Unescape,
    Abbr,
    AttrList,
    LegacyAttrs,
    Footnote,
    FootnoteReorder,
    FootnotePost,
    Toc(Rc<toc::TocConfig>),
}

/// Build the default tree processors for Markdown.
pub fn build_treeprocessors(md: &mut Md) {
    md.treeprocessors.register(TreeProc::Inline, "inline", 20.0);
    md.treeprocessors
        .register(TreeProc::Prettify, "prettify", 10.0);
    md.treeprocessors
        .register(TreeProc::Unescape, "unescape", 0.0);
}

/// Run a tree processor, returning a replacement root when it made one.
pub fn run(md: &mut Md, proc: &TreeProc, root: ElementId) -> Option<ElementId> {
    match proc {
        TreeProc::Inline => {
            let patterns = Rc::new(md.inline_patterns.sorted());
            run_inline(md, root, patterns);
            None
        }
        TreeProc::Smarty => {
            let patterns = smarty::patterns(md);
            run_inline(md, root, patterns);
            None
        }
        TreeProc::Prettify => {
            prettify(md, root);
            None
        }
        TreeProc::Unescape => {
            unescape_tree(md, root);
            None
        }
        TreeProc::Abbr => {
            abbr::run_tree(md, root);
            None
        }
        TreeProc::AttrList => {
            attr_list::run(md, root);
            None
        }
        TreeProc::LegacyAttrs => {
            legacy_attrs::run(md, root);
            None
        }
        TreeProc::Footnote => {
            footnotes::run_tree(md, root);
            None
        }
        TreeProc::FootnoteReorder => {
            footnotes::run_reorder(md, root);
            None
        }
        TreeProc::FootnotePost => {
            footnotes::run_post_tree(md, root);
            None
        }
        TreeProc::Toc(config) => {
            toc::run(md, config, root);
            None
        }
    }
}

// ---------------------------------------------------------------- inline

/// Apply inline patterns to a parsed Markdown tree.
///
/// Python also threads a list of ancestor tag names through this walk so that a
/// pattern can decline to run inside certain elements. No processor in this
/// crate sets `ANCESTOR_EXCLUDES`, and the list has no other effect on the
/// output, so it is not tracked.
pub fn run_inline(md: &mut Md, tree: ElementId, patterns: Rc<Vec<InlinePattern>>) {
    md.inline.stashed_nodes.clear();
    let mut stack = vec![tree];

    while !stack.is_empty() {
        let curr = stack.remove(0);
        let mut insert_queue: Vec<(ElementId, Vec<ElementId>)> = Vec::new();

        // Python iterates the element itself, so children inserted while a tail
        // is processed are visited by this same loop.
        let mut i = 0usize;
        while i < md.arena.len(curr) {
            let child = md.arena.children(curr)[i];

            let text = md.arena[child].text.clone();
            if let Some(text) = text.filter(|t| !t.value.is_empty() && !t.atomic) {
                md.arena[child].text = None;
                let handled = handle_inline(md, &patterns, text, 0);
                let lst = process_placeholders(md, Some(handled), child, true);
                stack.extend(lst.iter().copied());
                insert_queue.push((child, lst));
            }

            let tail = md.arena[child].tail.clone();
            if let Some(tail) = tail.filter(|t| !t.value.is_empty()) {
                let tail = handle_inline(md, &patterns, tail, 0);
                let dummy = md.arena.element("d");
                md.arena[child].tail = None;
                let mut tail_result = process_placeholders(md, Some(tail), dummy, false);
                if let Some(t) = md.arena[dummy].tail.clone() {
                    md.arena[child].tail = Some(t);
                }
                let pos = md.arena.index(curr, child).expect("child of curr") + 1;
                tail_result.reverse();
                for new_child in tail_result {
                    md.arena.insert(curr, pos, new_child);
                }
            }

            if md.arena.len(child) > 0 {
                stack.push(child);
            }
            i += 1;
        }

        for (element, lst) in insert_queue {
            for (i, new_child) in lst.into_iter().enumerate() {
                md.arena.insert(element, i, new_child);
            }
        }
    }
}

/// Process a string with the inline patterns, replacing matches by placeholders.
fn handle_inline(
    md: &mut Md,
    patterns: &Rc<Vec<InlinePattern>>,
    data: Text,
    pattern_index: usize,
) -> Text {
    if data.atomic {
        return data;
    }
    let mut data = data.value;
    let mut pattern_index = pattern_index;
    let count = patterns.len();
    let mut start_index = 0usize;
    while pattern_index < count {
        let pattern = patterns[pattern_index].clone();
        let (new_data, matched, next_index) =
            apply_pattern(md, patterns, &pattern, data, pattern_index, start_index);
        data = new_data;
        start_index = next_index;
        if !matched {
            pattern_index += 1;
        }
    }
    Text::plain(data)
}

/// Check whether the data fits the pattern and stash the node it builds.
fn apply_pattern(
    md: &mut Md,
    patterns: &Rc<Vec<InlinePattern>>,
    pattern: &InlinePattern,
    data: String,
    pattern_index: usize,
    start_index: usize,
) -> (String, bool, usize) {
    let re = inlinepatterns::pattern_of(pattern, md);

    // `handleMatch` may reject the first match, so keep looking until either a
    // match is accepted or the matches run out.
    let mut accepted: Option<(Option<Node>, usize, usize)> = None;
    for m in re.find_iter(&data, start_index) {
        match inlinepatterns::handle_match(md, pattern, &m, &data) {
            Handled::Rejected => continue,
            Handled::Consumed(start, end) => {
                accepted = Some((None, start, end));
                break;
            }
            Handled::Node(node, start, end) => {
                accepted = Some((Some(node), start, end));
                break;
            }
        }
    }

    let Some((node, start, end)) = accepted else {
        return (data, false, 0);
    };
    let Some(node) = node else {
        return (data, true, end);
    };

    if let Node::Element(el) = node {
        if !md.arena[el].text.as_ref().is_some_and(|t| t.atomic) {
            // The element and its direct children need processing too.
            let mut targets = vec![el];
            targets.extend(md.arena.children(el));
            for child in targets {
                let text = md.arena[child].text.clone();
                if let Some(text) = text.filter(|t| !t.value.is_empty()) {
                    let new = handle_inline(md, patterns, text, pattern_index + 1);
                    md.arena[child].text = Some(new);
                }
                let tail = md.arena[child].tail.clone();
                if let Some(tail) = tail.filter(|t| !t.value.is_empty()) {
                    let new = handle_inline(md, patterns, tail, pattern_index);
                    md.arena[child].tail = Some(new);
                }
            }
        }
    }

    let placeholder = stash_node(md, node);
    // Resume just past the inserted placeholder so the next call only scans the
    // unprocessed tail; rescanning from zero makes repeated patterns quadratic.
    let next = start + placeholder.len();
    (
        format!("{}{}{}", &data[..start], placeholder, &data[end..]),
        true,
        next,
    )
}

fn stash_node(md: &mut Md, node: Node) -> String {
    let id = format!("{:04}", md.inline.stashed_nodes.len());
    let placeholder = util::inline_placeholder(&id);
    md.inline.stashed_nodes.insert(id, node);
    placeholder
}

/// Extract a placeholder id from `data`, starting the search at `index`.
fn find_placeholder(data: &str, index: usize) -> (Option<String>, usize) {
    match inline_placeholder_re().search_at(data, index) {
        Some(m) => (m.group(data, 1).map(|s| s.to_string()), m.end()),
        None => (None, index + 1),
    }
}

/// Append `text` after the last result, or to the parent's text or tail.
fn link_text(md: &mut Md, result: &[ElementId], parent: ElementId, is_text: bool, text: &Text) {
    if text.value.is_empty() {
        return;
    }
    let target = result.last().copied();
    match target {
        // A concatenation in Python yields a plain `str`, losing atomicity.
        Some(last) => match &mut md.arena[last].tail {
            Some(tail) => {
                tail.value.push_str(&text.value);
                tail.atomic = false;
            }
            slot => *slot = Some(text.clone()),
        },
        None if !is_text => match &mut md.arena[parent].tail {
            Some(tail) => {
                tail.value.push_str(&text.value);
                tail.atomic = false;
            }
            slot => *slot = Some(text.clone()),
        },
        None => match &mut md.arena[parent].text {
            Some(existing) => {
                existing.value.push_str(&text.value);
                existing.atomic = false;
            }
            slot => *slot = Some(text.clone()),
        },
    }
}

/// Turn a string with placeholders back into a list of elements.
fn process_placeholders(
    md: &mut Md,
    data: Option<Text>,
    parent: ElementId,
    is_text: bool,
) -> Vec<ElementId> {
    let Some(data) = data else {
        return Vec::new();
    };
    let atomic = data.atomic;
    let data = data.value;
    let mut result: Vec<ElementId> = Vec::new();
    let mut start_index = 0usize;
    let mut done = data.is_empty();

    while !done {
        match data[start_index..]
            .find(util::INLINE_PLACEHOLDER_PREFIX)
            .map(|i| i + start_index)
        {
            Some(index) => {
                let (id, ph_end_index) = find_placeholder(&data, index);
                let node = id
                    .as_deref()
                    .and_then(|id| md.inline.stashed_nodes.get(id))
                    .cloned();
                match node {
                    Some(node) => {
                        // Python compares against zero rather than the slice
                        // start, so text before a second placeholder in the
                        // same string is kept by the `index > 0` test.
                        if index > 0 {
                            let text = Text::plain(&data[start_index..index]);
                            link_text(md, &result, parent, is_text, &text);
                        }
                        match node {
                            Node::Element(el) => {
                                let mut targets = vec![el];
                                targets.extend(md.arena.children(el));
                                for child in targets {
                                    if md.arena[child]
                                        .tail
                                        .as_ref()
                                        .is_some_and(|t| !pystr::strip(&t.value).is_empty())
                                    {
                                        process_element_text(md, el, child, false);
                                    }
                                    if md.arena[child]
                                        .text
                                        .as_ref()
                                        .is_some_and(|t| !pystr::strip(&t.value).is_empty())
                                    {
                                        process_element_text(md, child, child, true);
                                    }
                                }
                                start_index = ph_end_index;
                                result.push(el);
                            }
                            Node::Text(s) => {
                                link_text(md, &result, parent, is_text, &Text::plain(s));
                                start_index = ph_end_index;
                            }
                        }
                    }
                    None => {
                        // A placeholder prefix that is not a real placeholder.
                        let end = index + util::INLINE_PLACEHOLDER_PREFIX.len();
                        let text = Text::plain(&data[start_index..end]);
                        link_text(md, &result, parent, is_text, &text);
                        start_index = end;
                    }
                }
            }
            None => {
                let text = Text {
                    value: data[start_index..].to_string(),
                    atomic,
                };
                link_text(md, &result, parent, is_text, &text);
                done = true;
            }
        }
    }

    result
}

/// Process placeholders in the text or tail of an element popped from the stash.
fn process_element_text(md: &mut Md, node: ElementId, subnode: ElementId, is_text: bool) {
    let text = if is_text {
        md.arena[subnode].text.take()
    } else {
        md.arena[subnode].tail.take()
    };

    let child_result = process_placeholders(md, text, subnode, is_text);

    let pos = if !is_text && node != subnode {
        md.arena.index(node, subnode).map(|i| i + 1).unwrap_or(0)
    } else {
        0
    };

    for new_child in child_result.into_iter().rev() {
        md.arena.insert(node, pos, new_child);
    }
}

// ---------------------------------------------------------------- prettify

/// Add line breaks to the HTML document.
fn prettify(md: &mut Md, root: ElementId) {
    prettify_etree(md, root);
    // `br` elements are often in the middle of inline content and so are
    // missed by the recursive pass.
    for br in md.arena.iter_tag(root, "br") {
        let tail = md.arena[br].tail.clone();
        match tail.filter(|t| !pystr::strip(&t.value).is_empty()) {
            Some(t) => md.arena.set_tail(br, format!("\n{}", t.value)),
            None => md.arena.set_tail(br, "\n"),
        }
    }
    // Clean up extra empty lines at the end of code blocks.
    for pre in md.arena.iter_tag(root, "pre") {
        if md.arena.len(pre) > 0 {
            let code = md.arena.children(pre)[0];
            if md.arena.tag(code) == "code" && md.arena.len(code) == 0 {
                if let Some(text) = md.arena[code].text.clone() {
                    md.arena[code].text =
                        Some(Text::atomic(format!("{}\n", pystr::rstrip(&text.value))));
                }
            }
        }
    }
}

fn prettify_etree(md: &mut Md, elem: ElementId) {
    let tag = md.arena.tag(elem).to_string();
    if md.is_block_level(&tag) && tag != "code" && tag != "pre" {
        let empty_text = !md.arena[elem]
            .text
            .as_ref()
            .is_some_and(|t| !pystr::strip(&t.value).is_empty());
        if empty_text && md.arena.len(elem) > 0 {
            let first = md.arena.children(elem)[0];
            let first_tag = md.arena.tag(first).to_string();
            if md.is_block_level(&first_tag) {
                md.arena.set_text(elem, "\n");
            }
        }
        for child in md.arena.children(elem) {
            let child_tag = md.arena.tag(child).to_string();
            if md.is_block_level(&child_tag) {
                prettify_etree(md, child);
            }
        }
    }
    if !md.arena[elem]
        .tail
        .as_ref()
        .is_some_and(|t| !pystr::strip(&t.value).is_empty())
    {
        md.arena.set_tail(elem, "\n");
    }
}

// ---------------------------------------------------------------- unescape

/// Restore characters that `EscapeInlineProcessor` replaced with code points.
pub fn unescape(text: &str) -> String {
    unescape_re().replace_all(text, |m| {
        let code: u32 = m.group(text, 1).unwrap_or("0").parse().unwrap_or(0);
        char::from_u32(code).map(|c| c.to_string())
    })
}

fn unescape_tree(md: &mut Md, root: ElementId) {
    for elem in md.arena.iter(root) {
        if md.arena.tag(elem) != "code" {
            if let Some(text) = md.arena[elem].text.clone() {
                md.arena[elem].text = Some(Text {
                    value: unescape(&text.value),
                    atomic: text.atomic,
                });
            }
        }
        if let Some(tail) = md.arena[elem].tail.clone() {
            md.arena[elem].tail = Some(Text {
                value: unescape(&tail.value),
                atomic: tail.atomic,
            });
        }
        let attrib = md.arena[elem].attrib.clone();
        for (key, value) in attrib {
            let unescaped = unescape(&value);
            md.arena.set(elem, &key, unescaped);
        }
    }
}
