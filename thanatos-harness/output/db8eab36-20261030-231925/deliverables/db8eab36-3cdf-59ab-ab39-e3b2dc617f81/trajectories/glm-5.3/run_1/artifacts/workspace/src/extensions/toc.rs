//! The `toc` extension: a table of contents.

use crate::core::Markdown;
use crate::extensions::{json_bool, json_str, TocToken};
use crate::json::Json;
use crate::tree::{NodeId, Tree};
use crate::util::AMP_SUBSTITUTE_STR;
use fancy_regex::Regex;
use std::sync::OnceLock;

/// `slugify`: slugify a string to make it URL friendly.
pub fn slugify(value: &str, separator: &str, unicode: bool) -> String {
    let mut value = value.to_string();
    if !unicode {
        // Replace Extended Latin characters with ASCII, i.e. `žlutý` => `zluty`.
        value = strip_non_ascii(&crate::pytext::expandtabs(&value, 1));
    }
    let value = crate::pytext::py_compile(r"[^\w\s-]")
        .replace_all(&value, "")
        .to_string();
    let value = value.trim().to_lowercase();
    let re = crate::pytext::py_compile(&format!(
        r"[{sep}\s]+",
        sep = fancy_regex::escape(separator)
    ));
    re.replace_all(&value, separator).to_string()
}

/// Python's `unicodedata.normalize('NFKD', value)` followed by an ASCII encode.
///
/// Decomposition is applied to the characters of the value, dropping any
/// combining marks, which is what the ASCII encode with `ignore` does.
fn strip_non_ascii(value: &str) -> String {
    let mut out = String::with_capacity(value.len());
    for c in value.chars() {
        match decompose(c) {
            Some(parts) => {
                for part in parts {
                    if part.is_ascii() {
                        out.push(part);
                    }
                }
            }
            None => {
                if c.is_ascii() {
                    out.push(c);
                }
            }
        }
    }
    out
}

/// The NFKD decomposition of a character, if it decomposes.
fn decompose(c: char) -> Option<Vec<char>> {
    // Only the characters relevant to slugs are decomposed; everything else
    // which decomposes here does so into an ASCII base plus combining marks.
    let code = c as u32;
    let base = match code {
        0xC0..=0xC5 | 0x100..=0x105 => 'A',
        0xE0..=0xE5 | 0x101..=0x106 => 'a',
        0xC8..=0xCB => 'E',
        0xE8..=0xEB => 'e',
        0xCC..=0xCF => 'I',
        0xEC..=0xEF => 'i',
        0xD2..=0xD6 | 0x14C..=0x151 => 'O',
        0xF2..=0xF6 | 0x14D..=0x152 => 'o',
        0xD9..=0xDC => 'U',
        0xF9..=0xFC => 'u',
        0xDD => 'Y',
        0xFD | 0xFF => 'y',
        0xD1 => 'N',
        0xF1 => 'n',
        0xC7 => 'C',
        0xE7 => 'c',
        0xDF => 's',
        0xD8 => 'O',
        0xF8 => 'o',
        0xC6 => 'A',
        0xE6 => 'a',
        0x152 => 'O',
        0x153 => 'o',
        _ => return None,
    };
    Some(vec![base])
}

fn idcount_re() -> &'static Regex {
    static RE: OnceLock<Regex> = OnceLock::new();
    RE.get_or_init(|| crate::pytext::py_compile(r"^(.*)_([0-9]+)$"))
}

/// `unique`: ensure an id is unique, appending `_1`, `_2`... if not.
fn unique(id: &str, ids: &mut Vec<String>) -> String {
    let mut id = id.to_string();
    while ids.contains(&id) || id.is_empty() {
        match idcount_re().captures(&id) {
            Ok(Some(caps)) => {
                let base = caps.get(1).map(|g| g.as_str()).unwrap_or_default().to_string();
                let count: usize = caps
                    .get(2)
                    .map(|g| g.as_str())
                    .unwrap_or_default()
                    .parse()
                    .unwrap_or(0);
                id = format!("{base}_{}", count + 1);
            }
            _ => {
                id = format!("{id}_1");
            }
        }
    }
    ids.push(id.clone());
    id
}

/// `strip_tags`: strip HTML tags and return plain text.
fn strip_tags(text: &str) -> String {
    let mut text = text.to_string();
    // A comment could contain a tag, so strip comments first.
    loop {
        let start = text.find("<!--");
        let end = start.and_then(|start| text.find("-->").map(|end| (start, end)));
        match end {
            Some((start, end)) => {
                text = format!("{}{}", &text[..start], &text[end + 3..]);
            }
            None => break,
        }
    }
    loop {
        let start = text.find('<');
        let end = start.and_then(|start| text.find('>').map(|end| (start, end)));
        match end {
            Some((start, end)) => {
                text = format!("{}{}", &text[..start], &text[end + 1..]);
            }
            None => break,
        }
    }
    // Collapse whitespace.
    text.split_whitespace().collect::<Vec<&str>>().join(" ")
}

/// `render_inner_html`: fully render the inner html of an element as a string.
fn render_inner_html(md: &mut Markdown, tree: &Tree, node: NodeId) -> String {
    // The `UnescapeTreeprocessor` runs after `toc`, so run it here.
    let text = unescape(&md.serialize(tree, node));
    // Strip the parent tag.
    let start = match text.find('>') {
        Some(start) => start + 1,
        None => return String::new(),
    };
    let end = text.rfind('<').unwrap_or(text.len());
    let text = text[start..end].trim().to_string();
    run_postprocessors(md, &text)
}

/// `run_postprocessors`: run the postprocessors from the instance on text.
fn run_postprocessors(md: &mut Markdown, text: &str) -> String {
    let mut text = text.to_string();
    for name in md.postprocessors.names() {
        let kind = md.postprocessors.get_by_name(&name).cloned();
        if let Some(kind) = kind {
            text = crate::postprocessors::run(md, kind, &text);
        }
    }
    text.trim().to_string()
}

/// The `UnescapeTreeprocessor`'s unescape.
pub fn unescape(text: &str) -> String {
    crate::inlinepatterns::unescape_escapes(text)
}

/// `remove_fnrefs`: remove footnote references from a copy of the element.
fn remove_fnrefs(tree: &mut Tree, root: NodeId) -> NodeId {
    if tree.iter_tag(root, "sup").is_empty() {
        return root;
    }
    let copy = tree.deep_copy(root);
    // Find the parent elements which contain `sup` elements, and remove the
    // footnote references, carrying any tail text to preceding elements.
    for node in tree.iter(copy) {
        let children = tree.nodes[node].children.clone();
        if children
            .iter()
            .any(|&c| tree.nodes[c].tag == "sup")
        {
            let mut carry_text = String::new();
            for &child in children.iter().rev() {
                if tree.nodes[child].tag == "sup"
                    && tree
                        .get_attr_or(child, "id", "")
                        .starts_with("fnref")
                {
                    let tail = tree.tail_or(child);
                    carry_text = format!("{tail}{carry_text}");
                    tree.remove(node, child);
                } else if !carry_text.is_empty() {
                    let tail = tree.tail_or(child);
                    tree.set_tail(child, format!("{tail}{carry_text}"));
                    carry_text = String::new();
                }
            }
            if !carry_text.is_empty() {
                let text = tree.text_or(node);
                tree.set_text(node, format!("{text}{carry_text}"));
            }
        }
    }
    copy
}

/// `nest_toc_tokens`: given an unsorted list, return a nested one.
#[allow(clippy::too_many_lines)]
fn nest_toc_tokens(mut toc_list: Vec<TocToken>) -> Vec<TocToken> {
    let mut ordered_list: Vec<TocToken> = Vec::new();
    if toc_list.is_empty() {
        return ordered_list;
    }
    // Initialize everything by processing the first entry.
    let mut last = toc_list.remove(0);
    last.children = Vec::new();
    let mut levels = vec![last.level];
    ordered_list.push(last.clone());
    let mut parents: Vec<TocToken> = Vec::new();

    // Walk the rest, nesting the entries properly.
    while !toc_list.is_empty() {
        let mut t = toc_list.remove(0);
        let current_level = t.level;
        t.children = Vec::new();

        // Reduce the depth if the current level is less than the last level.
        if current_level < *levels.last().unwrap_or(&1) {
            levels.pop();
            // Pop the parents and levels we are less than or equal to.
            let mut to_pop = 0;
            for p in parents.iter().rev() {
                if current_level <= p.level {
                    to_pop += 1;
                } else {
                    break;
                }
            }
            if to_pop > 0 {
                levels.truncate(levels.len() - to_pop);
                parents.truncate(parents.len() - to_pop);
            }
            // Note the current level as last.
            levels.push(current_level);
        }

        // The level is the same, so append to the current parent (if any).
        if current_level == *levels.last().unwrap_or(&1) {
            if let Some(parent) = parents.last_mut() {
                parent.children.push(t.clone());
            } else {
                ordered_list.push(t.clone());
            }
        } else {
            // The current level is greater: make the last item a parent.
            ordered_list.last_mut().unwrap().children.push(t.clone());
            parents.push(last.clone());
            levels.push(current_level);
        }
        last = t;
    }
    ordered_list
}

/// The header regex: `[Hh][123456]`.
fn header_re() -> &'static Regex {
    static RE: OnceLock<Regex> = OnceLock::new();
    RE.get_or_init(|| crate::pytext::py_compile("[Hh][123456]"))
}

/// `TocExtension.extendMarkdown`.
pub fn extend_markdown(md: &mut Markdown, config: &[(String, Json)]) {
    let get_str = |key: &str, default: &str| -> String {
        config
            .iter()
            .find(|(k, _)| k == key)
            .map(|(_, v)| json_str(v, default))
            .unwrap_or_else(|| default.to_string())
    };
    md.ext.toc_marker = get_str("marker", "[TOC]");
    md.ext.toc_title = get_str("title", "");
    md.ext.toc_title_class = get_str("title_class", "toctitle");
    md.ext.toc_class = get_str("toc_class", "toc");
    md.ext.toc_anchorlink = config
        .iter()
        .find(|(k, _)| k == "anchorlink")
        .map(|(_, v)| json_bool(v, false))
        .unwrap_or(false);
    md.ext.toc_anchorlink_class = get_str("anchorlink_class", "toclink");
    md.ext.toc_permalink = config
        .iter()
        .find(|(k, _)| k == "permalink")
        .map(|(_, v)| v.clone())
        .unwrap_or(Json::Int(0));
    md.ext.toc_permalink_class = get_str("permalink_class", "headerlink");
    md.ext.toc_permalink_title = get_str("permalink_title", "Permanent link");
    md.ext.toc_permalink_leading = config
        .iter()
        .find(|(k, _)| k == "permalink_leading")
        .map(|(_, v)| json_bool(v, false))
        .unwrap_or(false);
    let baselevel = config
        .iter()
        .find(|(k, _)| k == "baselevel")
        .map(|(_, v)| v.clone())
        .unwrap_or(Json::Str("1".to_string()));
    md.ext.toc_base_level = match &baselevel {
        Json::Int(i) => *i,
        Json::Float(f) => *f as i64,
        Json::Str(s) => s.trim().parse().unwrap_or(1),
        _ => 1,
    };
    md.ext.toc_separator = get_str("separator", "-");
    md.ext.toc_depth = config
        .iter()
        .find(|(k, _)| k == "toc_depth")
        .map(|(_, v)| v.clone())
        .unwrap_or(Json::Int(6));
}

/// `TocTreeprocessor.run`.
#[allow(clippy::too_many_lines)]
pub fn run(md: &mut Markdown, tree: &mut Tree, root: NodeId) {
    // Get a list of the id attributes already in use.
    let mut used_ids: Vec<String> = Vec::new();
    for el in tree.iter(root) {
        if let Some(id) = tree.get_attr(el, "id") {
            used_ids.push(id.to_string());
        }
    }

    let mut toc_tokens: Vec<TocToken> = Vec::new();
    let elements = tree.iter(root);
    for el in elements {
        let tag = tree.nodes[el].tag.clone();
        if header_re().is_match(&tag).unwrap_or(false) {
            set_level(tree, el, md.ext.toc_base_level - 1);
            let cleaned = remove_fnrefs(tree, el);
            let innerhtml = render_inner_html(md, tree, cleaned);
            let mut name = strip_tags(&innerhtml);

            // Do not override pre-existing ids.
            if !tree.has_attr(el, "id") {
                let slug = slugify(&crate::entities::unescape(&name), &md.ext.toc_separator, false);
                let id = unique(&slug, &mut used_ids);
                tree.set_attr(el, "id", &id);
            }

            let mut data_toc_label = String::new();
            if let Some(label) = tree.get_attr(el, "data-toc-label") {
                let label = label.to_string();
                data_toc_label = run_postprocessors(md, &unescape(&label));
                // Overwrite the name with the sanitized label.
                name = escape_cdata(&strip_tags(&data_toc_label));
                tree.del_attr(el, "data-toc-label");
            }

            let level = tag_level(&tree.nodes[el].tag);
            let (toc_top, toc_bottom) = toc_depth_range(md);
            if level >= toc_top && level <= toc_bottom {
                let id = tree.get_attr_or(el, "id", "");
                toc_tokens.push(TocToken {
                    level,
                    id: unescape(&id),
                    name,
                    html: innerhtml,
                    data_toc_label,
                    children: Vec::new(),
                });
            }

            if md.ext.toc_anchorlink {
                let id = tree.get_attr_or(el, "id", "");
                let anchorlink_class = md.ext.toc_anchorlink_class.clone();
                add_anchor(tree, el, &id, &anchorlink_class);
            }
            let permalink = permalink_value(md);
            if permalink != TocPermalink::Off {
                add_permalink(md, tree, el, &tree.get_attr_or(el, "id", ""), permalink);
            }
        }
    }

    let toc_tokens = nest_toc_tokens(toc_tokens);
    let div = build_toc_div(md, tree, &toc_tokens);
    if !md.ext.toc_marker.is_empty() {
        replace_marker(tree, root, div, &md.ext.toc_marker);
    }

    // Serialize and attach to the instance.
    let mut toc = md.serialize(tree, div);
    for name in md.postprocessors.names() {
        let kind = md.postprocessors.get_by_name(&name).cloned();
        if let Some(kind) = kind {
            toc = crate::postprocessors::run(md, kind, &toc);
        }
    }
    md.toc_tokens = toc_tokens;
    md.toc = toc;
}

/// The permalink setting.
#[derive(Clone, Debug, PartialEq, Eq)]
enum TocPermalink {
    Off,
    /// The `¶` entity, used when the permalink is `True`.
    Para,
    Text(String),
}

fn permalink_value(md: &Markdown) -> TocPermalink {
    match &md.ext.toc_permalink {
        Json::Bool(true) => TocPermalink::Para,
        Json::Bool(false) => TocPermalink::Off,
        Json::Int(0) => TocPermalink::Off,
        Json::Int(_) | Json::Float(_) => TocPermalink::Off,
        Json::Str(s) if s.is_empty() => TocPermalink::Off,
        Json::Str(s) if s.to_lowercase() == "true" => TocPermalink::Para,
        Json::Str(s) if s.to_lowercase() == "false" || s.to_lowercase() == "none" => {
            TocPermalink::Off
        }
        Json::Str(s) => TocPermalink::Text(s.clone()),
        _ => TocPermalink::Off,
    }
}

/// `set_level`: adjust the header level according to the base level.
fn set_level(tree: &mut Tree, elem: NodeId, base_level: i64) {
    let current = tag_level(&tree.nodes[elem].tag);
    let level = (current as i64 + base_level).min(6).max(1);
    tree.nodes[elem].tag = format!("h{level}");
}

fn tag_level(tag: &str) -> usize {
    tag.trim_start_matches(['h', 'H'])
        .trim_end_matches(char::is_alphabetic)
        .parse()
        .unwrap_or(1)
}

fn toc_depth_range(md: &Markdown) -> (usize, usize) {
    match &md.ext.toc_depth {
        Json::Str(s) if s.contains('-') => {
            let parts: Vec<&str> = s.split('-').collect();
            (
                parts.first().and_then(|p| p.trim().parse().ok()).unwrap_or(1),
                parts.get(1).and_then(|p| p.trim().parse().ok()).unwrap_or(6),
            )
        }
        Json::Int(i) => (1, *i as usize),
        Json::Float(f) => (1, *f as usize),
        Json::Str(s) => (1, s.trim().parse().unwrap_or(6)),
        _ => (1, 6),
    }
}

/// `add_anchor`: make the header a self link.
fn add_anchor(tree: &mut Tree, c: NodeId, elem_id: &str, anchorlink_class: &str) {
    let anchor = tree.create("a");
    let text = tree.text_or(c);
    tree.set_text(anchor, text);
    tree.set_attr(anchor, "href", &format!("#{elem_id}"));
    tree.set_attr(anchor, "class", anchorlink_class);
    tree.set_text(c, "");
    let children = tree.nodes[c].children.clone();
    for child in children {
        tree.remove(c, child);
        tree.append(anchor, child);
    }
    tree.append(c, anchor);
}

/// `add_permalink`: add a Sphinx-style permalink.
fn add_permalink(
    md: &mut Markdown,
    tree: &mut Tree,
    c: NodeId,
    elem_id: &str,
    permalink: TocPermalink,
) {
    let permalink_node = tree.create("a");
    match permalink {
        TocPermalink::Para => tree.set_text(permalink_node, format!("{AMP_SUBSTITUTE_STR}para;")),
        TocPermalink::Text(text) => tree.set_text(permalink_node, text),
        TocPermalink::Off => {}
    }
    tree.set_attr(permalink_node, "href", &format!("#{elem_id}"));
    let permalink_class = md.ext.toc_permalink_class.clone();
    tree.set_attr(permalink_node, "class", &permalink_class);
    if !md.ext.toc_permalink_title.is_empty() {
        let title = md.ext.toc_permalink_title.clone();
        tree.set_attr(permalink_node, "title", &title);
    }
    if md.ext.toc_permalink_leading {
        let text = tree.text_or(c);
        tree.set_tail(permalink_node, text);
        tree.set_text(c, "");
        tree.insert(c, 0, permalink_node);
    } else {
        tree.append(c, permalink_node);
    }
}

/// `escape_cdata`.
fn escape_cdata(text: &str) -> String {
    crate::serializers::escape_cdata(text)
}

/// `replace_marker`: replace the marker with the table of contents.
fn replace_marker(tree: &mut Tree, root: NodeId, elem: NodeId, marker: &str) {
    for (p, c) in iterparent(tree, root) {
        let text = tree.itertext(c).iter().map(|t| t.s.clone()).collect::<String>();
        if text.trim().is_empty() {
            continue;
        }
        // To keep the output from screwing up the validation by putting a
        // `<div>` inside a `<p>`, the `<p>` is replaced in its entirety.
        let child_text = tree.text_or(c);
        if child_text.trim() == marker && tree.nodes[c].children.is_empty() {
            for i in 0..tree.nodes[p].children.len() {
                if tree.nodes[p].children[i] == c {
                    tree.nodes[p].children[i] = elem;
                    break;
                }
            }
        }
    }
}

/// `iterparent`: get the allowed parent and child all at once.
///
/// The marker is not allowed inside a header, as that would cause an endless
/// loop of placing a new TOC inside the previously generated TOC.
fn iterparent(tree: &Tree, node: NodeId) -> Vec<(NodeId, NodeId)> {
    let mut out = Vec::new();
    for &child in &tree.nodes[node].children {
        let tag = &tree.nodes[child].tag;
        if !header_re().is_match(tag).unwrap_or(false) && tag != "pre" && tag != "code" {
            out.push((node, child));
            out.extend(iterparent(tree, child));
        }
    }
    out
}

/// `build_toc_div`: build the div of the table of contents.
fn build_toc_div(md: &mut Markdown, tree: &mut Tree, toc_list: &[TocToken]) -> NodeId {
    let div = tree.create("div");
    let toc_class = md.ext.toc_class.clone();
    tree.set_attr(div, "class", &toc_class);

    // Add the title to the div.
    if !md.ext.toc_title.is_empty() {
        let header = tree.subelement(div, "span");
        let title_class = md.ext.toc_title_class.clone();
        if !title_class.is_empty() {
            tree.set_attr(header, "class", &title_class);
        }
        let title = md.ext.toc_title.clone();
        tree.set_text(header, title);
    }

    build_etree_ul(tree, div, toc_list);
    div
}

fn build_etree_ul(tree: &mut Tree, parent: NodeId, toc_list: &[TocToken]) {
    let ul = tree.subelement(parent, "ul");
    for item in toc_list {
        // The list item link, inserted into the toc div.
        let li = tree.subelement(ul, "li");
        let link = tree.subelement(li, "a");
        tree.set_text(link, item.name.clone());
        tree.set_attr(link, "href", &format!("#{}", item.id));
        if !item.children.is_empty() {
            build_etree_ul(tree, li, &item.children);
        }
    }
}
