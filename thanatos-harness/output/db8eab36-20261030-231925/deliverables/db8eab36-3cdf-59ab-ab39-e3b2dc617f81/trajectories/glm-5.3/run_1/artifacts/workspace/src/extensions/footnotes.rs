//! The `footnotes` extension.

use crate::core::Markdown;
use crate::inlinepatterns::{Handled, PatternContext, StashValue};
use crate::tree::{NodeId, Tree};

const FN_BACKLINK_TEXT: &str = "\u{0002}zz1337820767766393qq\u{0003}";
const NBSP_PLACEHOLDER: &str = "\u{0002}qq3936677670287331zz\u{0003}";

/// `FootnoteInlineProcessor.handleMatch`.
pub fn handle_inline(ctx: &mut PatternContext, caps: &fancy_regex::Captures<'_, str>) -> Handled {
    let id = caps.get(1).map(|g| g.as_str()).unwrap_or_default().to_string();
    if !ctx.md.ext.footnotes.iter().any(|(key, _)| *key == id) {
        // The footnote is not defined.
        return Handled::NoMatch;
    }
    ctx.md.ext.footnote_order.push(id.clone());

    let (footnote_num, _) = ctx
        .md
        .ext
        .footnotes
        .iter()
        .enumerate()
        .find(|(_, (key, _))| *key == id)
        .map(|(i, v)| (i + 1, v.clone()))
        .unwrap_or((1, (id.clone(), String::new())));
    let footnote_num = if !ctx.md.ext.fn_use_definition_order {
        // Order by reference.
        ctx.md
            .ext
            .footnote_order
            .iter()
            .position(|k| *k == id)
            .map(|p| p + 1)
            .unwrap_or(footnote_num)
    } else {
        footnote_num
    };

    let sup = ctx.tree.create("sup");
    let a = ctx.tree.subelement(sup, "a");
    let ref_id = make_footnote_ref_id(ctx.md, &id, true);
    ctx.tree.set_attr(sup, "id", &ref_id);
    let fn_id = make_footnote_id(ctx.md, &id);
    ctx.tree.set_attr(a, "href", &format!("#{fn_id}"));
    ctx.tree.set_attr(a, "class", "footnote-ref");
    let text = ctx.md.ext.fn_superscript_text.replace("{}", &footnote_num.to_string());
    ctx.tree.set_text(a, text);
    let (start, end) = crate::inlinepatterns::match_bounds(caps);
    Handled::Node(StashValue::Element(sup), start, end)
}

/// `makeFootnoteId`.
fn make_footnote_id(md: &Markdown, id: &str) -> String {
    let separator = md.ext.fn_separator.clone();
    if md.ext.fn_unique_ids {
        format!("fn{separator}{}-{id}", md.ext.fn_unique_prefix)
    } else {
        format!("fn{separator}{id}")
    }
}

/// `makeFootnoteRefId`, also registering the reference as used.
fn make_footnote_ref_id(md: &mut Markdown, id: &str, found: bool) -> String {
    let separator = md.ext.fn_separator.clone();
    let reference = if md.ext.fn_unique_ids {
        format!("fnref{separator}{}-{id}", md.ext.fn_unique_prefix)
    } else {
        format!("fnref{separator}{id}")
    };
    unique_ref(md, &reference, found)
}

/// `unique_ref`: get a unique reference when there are duplicates.
fn unique_ref(md: &mut Markdown, reference: &str, found: bool) -> String {
    if !found {
        return reference.to_string();
    }
    let separator = md.ext.fn_separator.clone();
    let mut reference = reference.to_string();
    let original = reference.clone();
    while md.ext.fn_used_refs.contains(&reference) {
        let (ref_part, rest) = match reference.rsplit_once(&separator) {
            Some((a, b)) => (a.to_string(), b.to_string()),
            None => (reference.clone(), String::new()),
        };
        // The reference id is `fnref` followed by a number.
        let digits: String = ref_part
            .chars()
            .rev()
            .take_while(|c| c.is_ascii_digit())
            .collect::<Vec<char>>()
            .into_iter()
            .rev()
            .collect();
        if !digits.is_empty() && ref_part.starts_with("fnref") {
            let number: usize = digits.parse().unwrap_or(0);
            let prefix_len = ref_part.len() - digits.len();
            reference = format!(
                "{}{}{separator}{rest}",
                &ref_part[..prefix_len],
                number + 1
            );
        } else {
            reference = format!("{ref_part}2{separator}{rest}");
        }
    }
    md.ext.fn_used_refs.insert(reference.clone());
    let count = md.ext.fn_found_refs.entry(original.clone()).or_insert(0);
    *count += 1;
    reference
}

/// `FootnoteTreeprocessor.run`: build and append the footnote div.
#[allow(clippy::too_many_lines)]
pub fn treeprocessor_run(md: &mut Markdown, tree: &mut Tree, root: NodeId) {
    let Some(div) = make_footnotes_div(md, tree) else {
        return;
    };
    match find_footnotes_placeholder(tree, root, &md.ext.fn_place_marker) {
        Some((child, parent, is_text)) => {
            let index = tree.index_of(parent, child);
            if is_text {
                tree.remove(parent, child);
                tree.insert(parent, index, div);
            } else {
                tree.insert(parent, index + 1, div);
                tree.set_tail_t(child, None);
            }
        }
        None => tree.append(root, div),
    }
}

/// `findFootnotesPlaceholder`.
fn find_footnotes_placeholder(
    tree: &Tree,
    element: NodeId,
    marker: &str,
) -> Option<(NodeId, NodeId, bool)> {
    for &child in &tree.nodes[element].children {
        if let Some(text) = tree.text(child) {
            if text.contains(marker) {
                return Some((child, element, true));
            }
        }
        if let Some(tail) = tree.tail(child) {
            if tail.contains(marker) {
                return Some((child, element, false));
            }
        }
        if let Some(found) = find_footnotes_placeholder(tree, child, marker) {
            return Some(found);
        }
    }
    None
}

/// `makeFootnotesDiv`.
#[allow(clippy::too_many_lines)]
fn make_footnotes_div(md: &mut Markdown, tree: &mut Tree) -> Option<NodeId> {
    if md.ext.footnotes.is_empty() {
        return None;
    }
    let div = tree.create("div");
    tree.set_attr(div, "class", "footnote");
    let hr = tree.subelement(div, "hr");
    let _ = hr;
    let ol = tree.subelement(div, "ol");
    let footnotes = md.ext.footnotes.clone();
    for (index, (id, _)) in footnotes.iter().enumerate() {
        let li = tree.subelement(ol, "li");
        let li_id = make_footnote_id(md, id);
        tree.set_attr(li, "id", &li_id);
        // Parse the footnote with a surrogate parent, as `li` cannot be used:
        // the list block handlers have special logic for it.
        let surrogate = tree.create("div");
        let text = id_footnote(md, id);
        let empty = crate::registry::Registry::new();
        let processors = std::mem::replace(&mut md.block_processors, empty);
        let mut parser = crate::blockparser::BlockParser::new(md);
        parser.blockprocessors = processors;
        parser.parse_chunk(tree, surrogate, &text);
        let _ = std::mem::replace(&mut parser.md.block_processors, parser.blockprocessors.clone());
        let children = tree.nodes[surrogate].children.clone();
        for child in children {
            tree.remove(surrogate, child);
            tree.append(li, child);
        }
        let backlink = tree.create("a");
        let ref_id = make_footnote_ref_id(md, id, false);
        tree.set_attr(backlink, "href", &format!("#{ref_id}"));
        tree.set_attr(backlink, "class", "footnote-backref");
        let title = md
            .ext
            .fn_backlink_title
            .replace("{}", &(index + 1).to_string());
        tree.set_attr(backlink, "title", &title);
        tree.set_text(backlink, FN_BACKLINK_TEXT);
        if let Some(node) = tree.last_child(li) {
            if tree.nodes[node].tag == "p" {
                let text = tree.text_or(node);
                tree.set_text(node, format!("{text}{NBSP_PLACEHOLDER}"));
                tree.append(node, backlink);
            } else {
                let p = tree.subelement(li, "p");
                tree.append(p, backlink);
            }
        }
    }
    Some(div)
}

/// The footnote text for an id.
fn id_footnote(md: &Markdown, id: &str) -> String {
    md.ext
        .footnotes
        .iter()
        .find(|(key, _)| key == id)
        .map(|(_, text)| text.clone())
        .unwrap_or_default()
}

/// `FootnotePostTreeprocessor.run`: add the duplicate footnote links.
pub fn duplicate_run(md: &mut Markdown, tree: &mut Tree, root: NodeId) {
    for div in tree.iter_tag(root, "div") {
        if tree.get_attr_or(div, "class", "") == "footnote" {
            // Footnotes are under the first ordered list under the div.
            if let Some(ol) = tree.iter_tag(div, "ol").first().copied() {
                handle_duplicates(md, tree, ol);
            }
            break;
        }
    }
}

/// `handle_duplicates`.
fn handle_duplicates(md: &mut Markdown, tree: &mut Tree, parent: NodeId) {
    let children = tree.nodes[parent].children.clone();
    for li in children {
        // Check the number of duplicate footnotes and insert additional links.
        let count = get_num_duplicates(md, tree, li);
        if count > 1 {
            add_duplicates(md, tree, li, count);
        }
    }
}

/// `get_num_duplicates`.
fn get_num_duplicates(md: &Markdown, tree: &Tree, li: NodeId) -> usize {
    let id = tree.get_attr_or(li, "id", "");
    let separator = md.ext.fn_separator.clone();
    let (fn_part, rest) = match id.rsplit_once(&separator) {
        Some((a, b)) => (a.to_string(), b.to_string()),
        None => (id.clone(), String::new()),
    };
    let link_id = format!("{fn_part}ref{separator}{rest}");
    md.ext.fn_found_refs.get(&link_id).copied().unwrap_or(0)
}

/// `add_duplicates`: adjust the `li` and add the duplicate links.
fn add_duplicates(md: &mut Markdown, tree: &mut Tree, li: NodeId, duplicates: usize) {
    let separator = md.ext.fn_separator.clone();
    for link in tree.iter_tag(li, "a") {
        if tree.get_attr_or(link, "class", "") == "footnote-backref" {
            // Duplicate the link for each reference, pointing to the right one.
            let href = tree.get_attr_or(link, "href", "");
            let (ref_part, rest) = match href.split_once(&separator) {
                Some((a, b)) => (a.to_string(), b.to_string()),
                None => (href.clone(), String::new()),
            };
            let mut links: Vec<NodeId> = Vec::new();
            for index in 2..=duplicates {
                let copy = tree.deep_copy(link);
                tree.set_attr(
                    copy,
                    "href",
                    &format!("{ref_part}{index}{separator}{rest}"),
                );
                links.push(copy);
            }
            // Add the new duplicate links after the last element.
            if let Some(el) = tree.last_child(li) {
                for link in links {
                    tree.append(el, link);
                }
            }
            break;
        }
    }
}

/// `FootnoteReorderingProcessor.run`.
pub fn reorder_run(md: &mut Markdown, tree: &mut Tree, root: NodeId) {
    if md.ext.footnotes.is_empty() {
        return;
    }
    let order: Vec<String> = md.ext.footnote_order.clone();
    let defined: Vec<String> = md.ext.footnotes.iter().map(|(k, _)| k.clone()).collect();
    if order != defined {
        for div in tree.iter_tag(root, "div") {
            if tree.get_attr_or(div, "class", "") == "footnote" {
                reorder_footnotes(md, tree, div);
                break;
            }
        }
    }
}

/// `reorder_footnotes`.
fn reorder_footnotes(md: &mut Markdown, tree: &mut Tree, parent: NodeId) {
    let Some(old_list) = tree.find_child(parent, "ol") else {
        return;
    };
    let items = tree.nodes[old_list].children.clone();
    tree.remove(parent, old_list);
    let separator = md.ext.fn_separator.clone();
    let mut items: Vec<NodeId> = items;
    let order = md.ext.footnote_order.clone();
    items.sort_by_key(|li| {
        let id = tree.get_attr_or(*li, "id", "");
        let id = match id.rsplit_once(&separator) {
            Some((_, rest)) => rest.to_string(),
            None => id,
        };
        order
            .iter()
            .position(|k| *k == id)
            .unwrap_or(order.len())
    });
    let new_list = tree.subelement(parent, "ol");
    for (index, item) in items.into_iter().enumerate() {
        // Fix the backlink titles for the new order.
        for link in tree.iter_tag(item, "a") {
            if tree.get_attr_or(link, "class", "") == "footnote-backref" {
                let title = md
                    .ext
                    .fn_backlink_title
                    .replace("{}", &(index + 1).to_string());
                tree.set_attr(link, "title", &title);
            }
        }
        tree.append(new_list, item);
    }
}

/// `FootnotePostprocessor.run`: replace the placeholders with HTML entities.
pub fn postprocess(md: &Markdown, text: &str) -> String {
    text.replace(FN_BACKLINK_TEXT, &md.ext.fn_backlink_text)
        .replace(NBSP_PLACEHOLDER, "&#160;")
}
