//! The `attr_list` extension: attribute lists.

use crate::core::Markdown;
use crate::tree::{NodeId, Tree};
use fancy_regex::Regex;
use std::sync::OnceLock;

const BASE_RE: &str = r"\{\:?[ ]*([^\}\n ][^\n]*)[ ]*\}";

fn header_re() -> &'static Regex {
    static RE: OnceLock<Regex> = OnceLock::new();
    RE.get_or_init(|| crate::pytext::py_compile(&format!(r"[ ]+{BASE_RE}[ ]*$")))
}

fn block_re() -> &'static Regex {
    static RE: OnceLock<Regex> = OnceLock::new();
    RE.get_or_init(|| crate::pytext::py_compile(&format!(r"\n[ ]*{BASE_RE}[ ]*$")))
}

fn inline_re() -> &'static Regex {
    static RE: OnceLock<Regex> = OnceLock::new();
    RE.get_or_init(|| crate::pytext::py_compile(&format!("^{BASE_RE}")))
}

fn is_header(tag: &str) -> bool {
    matches!(tag, "h1" | "h2" | "h3" | "h4" | "h5" | "h6")
}

/// `AttrListTreeprocessor.run`.
#[allow(clippy::too_many_lines)]
pub fn run(md: &mut Markdown, tree: &mut Tree, doc: NodeId) {
    for elem in tree.iter(doc) {
        if md.is_block_level(&tree.nodes[elem].tag) {
            // Block level: check for attributes on the last line of the text.
            let tag = tree.nodes[elem].tag.clone();
            let use_header_re = is_header(&tag) || tag == "dt" || tag == "td" || tag == "th";
            if !tree.nodes[elem].children.is_empty() && tag == "li" {
                // Special case list items: children may include a `ul` or `ol`.
                let mut pos: Option<usize> = None;
                // Find the position of the `ul` or `ol`.
                for (i, child) in tree.nodes[elem].children.iter().enumerate() {
                    if matches!(tree.nodes[*child].tag.as_str(), "ul" | "ol") {
                        pos = Some(i);
                        break;
                    }
                }
                if pos.is_none() {
                    let last = tree.nodes[elem].children.last().copied();
                    if let Some(last) = last {
                        if !tree.tail_or(last).is_empty() {
                            // Use the tail of the last child: no `ul` or `ol`.
                            let tail = tree.tail_or(last);
                            if let Some(m) = search(tag_use_header(use_header_re), &tail) {
                                let attrs = m.get(1).map(|g| g.as_str()).unwrap_or_default();
                                let m_start = m.get(0).map(|g| g.start()).unwrap_or(0);
                                let remainder = assign_attrs(tree, elem, attrs, true);
                                if !remainder.is_empty() {
                                    let new_tail = crate::pytext::py_slice(
                                        &tail,
                                        0,
                                        char_start(&tail, m_start),
                                    );
                                    tree.set_tail(last, new_tail);
                                }
                            }
                        }
                    }
                } else {
                    let pos = pos.unwrap();
                    if pos > 0 {
                        let before = tree.nodes[elem].children[pos - 1];
                        if !tree.tail_or(before).is_empty() {
                            // Use the tail of the last child before the `ul`/`ol`.
                            let tail = tree.tail_or(before);
                            let tail = tail.clone();
                            if let Some(m) = search(tag_use_header(use_header_re), &tail) {
                                let attrs = m.get(1).map(|g| g.as_str()).unwrap_or_default();
                                let m_start = m.get(0).map(|g| g.start()).unwrap_or(0);
                                let remainder = assign_attrs(tree, elem, attrs, true);
                                if !remainder.is_empty() {
                                    let new_tail = crate::pytext::py_slice(
                                        &tail,
                                        0,
                                        char_start(&tail, m_start),
                                    );
                                    tree.set_tail(before, new_tail);
                                }
                            }
                        }
                    }
                }
                continue;
            }
            if !tree.nodes[elem].children.is_empty() {
                let last = tree.nodes[elem].children.last().copied();
                if let Some(last) = last {
                    if !tree.tail_or(last).is_empty() {
                        // Has children: get the attributes from the tail of the
                        // last child.
                        let tail = tree.tail_or(last);
                        let tail = tail.clone();
                        if let Some(m) = search(tag_use_header(use_header_re), &tail) {
                            let attrs = m.get(1).map(|g| g.as_str()).unwrap_or_default();
                            let m_start = m.get(0).map(|g| g.start()).unwrap_or(0);
                            let remainder = assign_attrs(tree, elem, attrs, true);
                            if !remainder.is_empty() {
                                let new_tail = crate::pytext::py_slice(
                                    &tail,
                                    0,
                                    char_start(&tail, m_start),
                                );
                                let cleaned = if is_header(&tag) {
                                    // Clean up the trailing `#` characters.
                                    new_tail.trim_end_matches('#').trim_end().to_string()
                                } else {
                                    new_tail
                                };
                                tree.set_tail(last, cleaned);
                            }
                        }
                        continue;
                    }
                }
            }
            if let Some(text) = tree.text(elem).map(|t| t.to_string()) {
                if !text.is_empty() {
                    if let Some(m) = search(tag_use_header(use_header_re), &text) {
                        let attrs = m.get(1).map(|g| g.as_str()).unwrap_or_default();
                        let m_start = m.get(0).map(|g| g.start()).unwrap_or(0);
                        if !assign_attrs(tree, elem, attrs, true).is_empty() {
                            let new_text =
                                crate::pytext::py_slice(&text, 0, char_start(&text, m_start));
                            tree.set_text(elem, new_text);
                            if is_header(&tag) {
                                // Clean up the trailing `#` characters.
                                let cleaned = tree.text_or(elem);
                                tree.set_text(elem, cleaned.trim_end_matches('#').trim_end());
                            }
                        }
                    }
                }
            }
        } else {
            // Inline: check for attributes at the start of the tail.
            if let Some(tail) = tree.tail(elem).map(str::to_string) {
                if let Some(m) = inline_re().captures(tail.as_str()).ok().flatten() {
                    let attrs = m.get(1).map(|g| g.as_str()).unwrap_or_default();
                    let m_end = m.get(0).map(|g| g.end()).unwrap_or(0);
                    let remainder = assign_attrs(tree, elem, attrs, false);
                    let rest = crate::pytext::py_slice_from(&tail, char_start(&tail, m_end));
                    tree.set_tail(elem, format!("{rest}{remainder}"));
                }
            }
        }
    }
}

fn tag_use_header(use_header: bool) -> bool {
    use_header
}

fn search(use_header: bool, text: &str) -> Option<fancy_regex::Captures<'_, str>> {
    let re = if use_header { header_re() } else { block_re() };
    re.captures(text).ok().flatten()
}

fn char_start(text: &str, byte_start: usize) -> usize {
    crate::pytext::char_index(text, byte_start)
}

/// `assign_attrs`: assign the attributes to an element.
///
/// If the attribute string has an extra closing curly brace, the remaining text
/// is returned. The `strict` argument controls whether the attributes are
/// still assigned when there is a remaining `}`.
fn assign_attrs(
    tree: &mut Tree,
    elem: NodeId,
    attrs_string: &str,
    strict: bool,
) -> String {
    let (attrs, remainder) = crate::preprocessors::get_attrs_and_remainder(attrs_string);
    if strict && !remainder.is_empty() {
        return remainder;
    }
    for (k, v) in &attrs {
        if k == "." {
            // Add to the class.
            let cls = tree.get_attr_or(elem, "class", "");
            if !cls.is_empty() {
                tree.set_attr(elem, "class", &format!("{cls} {v}"));
            } else {
                tree.set_attr(elem, "class", v);
            }
        } else {
            // Assign the attribute.
            tree.set_attr(elem, &crate::preprocessors::sanitize_name(k), v);
        }
    }
    // The text which was over-matched is put back.
    remainder
}
