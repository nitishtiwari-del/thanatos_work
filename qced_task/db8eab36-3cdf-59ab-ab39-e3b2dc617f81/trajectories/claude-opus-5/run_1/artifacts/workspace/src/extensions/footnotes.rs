// Footnotes Extension for Python-Markdown
// =======================================
//
// Copyright The Python Markdown Project
//
// License: BSD (https://opensource.org/licenses/bsd-license.php)

//! Footnote handling.
//!
//! Mirrors `markdown.extensions.footnotes`.

use std::rc::Rc;
use std::sync::OnceLock;

use crate::blockparser;
use crate::blockprocessors::BlockProc;
use crate::core::{Error, Md};
use crate::etree::ElementId;
use crate::extensions::{config_bool, entries, unknown_key, Config, RegisteredExt};
use crate::inlinepatterns::{Handled, InlinePattern, Node};
use crate::postprocessors::PostProc;
use crate::pyre::{self, Pattern};
use crate::pystr;
use crate::treeprocessors::TreeProc;

const FN_BACKLINK_TEXT: &str = "\u{2}zz1337820767766393qq\u{3}";
const NBSP_PLACEHOLDER: &str = "\u{2}qq3936677670287331zz\u{3}";

/// Options of the extension.
#[derive(Clone, Debug)]
pub struct FootnoteConfig {
    pub place_marker: String,
    pub unique_ids: bool,
    pub backlink_text: String,
    pub superscript_text: String,
    pub backlink_title: String,
    pub separator: String,
    pub use_definition_order: bool,
}

impl Default for FootnoteConfig {
    fn default() -> FootnoteConfig {
        FootnoteConfig {
            place_marker: "///Footnotes Go Here///".to_string(),
            unique_ids: false,
            backlink_text: "&#8617;".to_string(),
            superscript_text: "{}".to_string(),
            backlink_title: "Jump back to footnote {} in the text".to_string(),
            separator: ":".to_string(),
            use_definition_order: true,
        }
    }
}

impl FootnoteConfig {
    /// Build the configuration from a JSON value.
    pub fn build(config: Option<&Config>) -> Result<FootnoteConfig, Error> {
        let mut out = FootnoteConfig::default();
        for (key, value) in entries(config)? {
            match key.as_str() {
                "PLACE_MARKER" => out.place_marker = value.to_python_str(),
                "UNIQUE_IDS" => out.unique_ids = config_bool(&value)?,
                "BACKLINK_TEXT" => out.backlink_text = value.to_python_str(),
                "SUPERSCRIPT_TEXT" => out.superscript_text = value.to_python_str(),
                "BACKLINK_TITLE" => out.backlink_title = value.to_python_str(),
                "SEPARATOR" => out.separator = value.to_python_str(),
                "USE_DEFINITION_ORDER" => out.use_definition_order = config_bool(&value)?,
                other => return Err(unknown_key(other)),
            }
        }
        // Backward compatibility with the old `%d` placeholder.
        out.backlink_title = out.backlink_title.replace("%d", "{}");
        Ok(out)
    }
}

/// Footnotes collected while parsing.
#[derive(Clone, Debug)]
pub struct FootnoteState {
    pub config: FootnoteConfig,
    /// Reference ids in order of appearance in the document.
    pub footnote_order: Vec<String>,
    /// Definitions in definition order.
    pub footnotes: Vec<(String, String)>,
    pub unique_prefix: usize,
    pub found_refs: Vec<(String, usize)>,
    pub used_refs: Vec<String>,
}

impl FootnoteState {
    fn new(config: FootnoteConfig) -> FootnoteState {
        FootnoteState {
            config,
            footnote_order: Vec::new(),
            footnotes: Vec::new(),
            unique_prefix: 1,
            found_refs: Vec::new(),
            used_refs: Vec::new(),
        }
    }

    fn set_footnote(&mut self, id: &str, text: &str) {
        match self.footnotes.iter_mut().find(|(k, _)| k == id) {
            Some(slot) => slot.1 = text.to_string(),
            None => self.footnotes.push((id.to_string(), text.to_string())),
        }
    }

    fn index_of(&self, id: &str) -> Option<usize> {
        self.footnotes.iter().position(|(k, _)| k == id)
    }

    fn separator(&self) -> &str {
        &self.config.separator
    }

    /// Return the footnote link id, which is unique when duplicated.
    fn unique_ref(&mut self, reference: &str, found: bool) -> String {
        if !found {
            return reference.to_string();
        }
        let original = reference.to_string();
        let mut reference = reference.to_string();
        while self.used_refs.contains(&reference) {
            let sep = self.separator().to_string();
            let Some((head, rest)) = reference.split_once(&sep) else {
                break;
            };
            reference = match re_ref_id().match_str(head) {
                Some(m) => {
                    let n: usize = m.group(head, 2).unwrap_or("0").parse().unwrap_or(0);
                    format!("{}{}{}{}", m.group(head, 1).unwrap_or(""), n + 1, sep, rest)
                }
                None => format!("{head}2{sep}{rest}"),
            };
        }
        self.used_refs.push(reference.clone());
        match self.found_refs.iter_mut().find(|(k, _)| *k == original) {
            Some(slot) => slot.1 += 1,
            None => self.found_refs.push((original, 1)),
        }
        reference
    }

    fn make_footnote_id(&self, id: &str) -> String {
        if self.config.unique_ids {
            format!("fn{}{}-{}", self.separator(), self.unique_prefix, id)
        } else {
            format!("fn{}{}", self.separator(), id)
        }
    }

    fn make_footnote_ref_id(&mut self, id: &str, found: bool) -> String {
        let reference = if self.config.unique_ids {
            format!("fnref{}{}-{}", self.separator(), self.unique_prefix, id)
        } else {
            format!("fnref{}{}", self.separator(), id)
        };
        self.unique_ref(&reference, found)
    }
}

fn re_ref_id() -> &'static Pattern {
    static RE: OnceLock<Pattern> = OnceLock::new();
    RE.get_or_init(|| Pattern::new(r"(fnref)(\d+)"))
}

fn re_definition() -> &'static Pattern {
    static RE: OnceLock<Pattern> = OnceLock::new();
    RE.get_or_init(|| Pattern::new(r"(?m)^[ ]{0,3}\[\^([^\]]*)\]:[ ]*(.*)$"))
}

/// Register the processors.
pub fn extend(md: &mut Md, config: &FootnoteConfig) {
    md.register_extension(RegisteredExt::Footnotes);
    md.ext.footnotes = Some(FootnoteState::new(config.clone()));
    md.blockprocessors
        .register(BlockProc::Footnote, "footnote", 17.0);
    md.inline_patterns.register(
        // `blah blah [^1] blah`
        InlinePattern::Footnote(Rc::new(Pattern::new(r"\[\^([^\]]*)\]"))),
        "footnote",
        175.0,
    );
    // This must run before all other tree processors so they can run on the
    // contents of the footnote div.
    md.treeprocessors
        .register(TreeProc::Footnote, "footnote", 50.0);
    if !config.use_definition_order {
        // This must run after the inline tree processor so it can see the
        // reference order the inline processor collected.
        md.treeprocessors
            .register(TreeProc::FootnoteReorder, "footnote-reorder", 19.0);
    }
    md.treeprocessors
        .register(TreeProc::FootnotePost, "footnote-duplicate", 15.0);
    md.postprocessors
        .register(PostProc::Footnote, "footnote", 25.0);
}

/// Clear footnotes and prepare for a distinct document.
pub fn reset(md: &mut Md) {
    if let Some(state) = &mut md.ext.footnotes {
        state.footnote_order.clear();
        state.footnotes.clear();
        state.unique_prefix += 1;
        state.found_refs.clear();
        state.used_refs.clear();
    }
}

// ---------------------------------------------------------------- blocks

/// Find, set and remove footnote definitions.
pub fn run_block(md: &mut Md, blocks: &mut Vec<String>) -> bool {
    let block = blocks.remove(0);
    let Some(m) = re_definition().search(&block) else {
        blocks.insert(0, block);
        return false;
    };
    let id = m.group(&block, 1).unwrap_or("").to_string();
    let mut fn_blocks = vec![m.group(&block, 2).unwrap_or("").to_string()];

    // Handle the rest of the block.
    let therest = pystr::lstrip_chars(&block[m.end()..], "\n").to_string();
    match re_definition().search(&therest) {
        Some(m2) => {
            // Another footnote exists in the rest of this block, so any
            // content before it continues this footnote and may be lazily
            // indented.
            let before = pystr::rstrip_chars(&therest[..m2.start()], "\n");
            fn_blocks[0] =
                pystr::lstrip_chars(&format!("{}\n{}", fn_blocks[0], detab(before)), "\n")
                    .to_string();
            blocks.insert(0, therest[m2.start()..].to_string());
        }
        None => {
            fn_blocks[0] =
                pystr::strip_chars(&format!("{}\n{}", fn_blocks[0], detab(&therest)), "\n")
                    .to_string();
            fn_blocks.extend(detect_tabbed(blocks));
        }
    }

    let footnote = fn_blocks.join("\n\n");
    if let Some(state) = &mut md.ext.footnotes {
        state.set_footnote(&id, pystr::rstrip(&footnote));
    }

    if !pystr::strip(&block[..m.start()]).is_empty() {
        blocks.insert(
            0,
            pystr::rstrip_chars(&block[..m.start()], "\n").to_string(),
        );
    }
    true
}

/// Find indented text and remove the indent before further processing.
fn detect_tabbed(blocks: &mut Vec<String>) -> Vec<String> {
    let mut fn_blocks = Vec::new();
    while !blocks.is_empty() {
        if !blocks[0].starts_with("    ") {
            break;
        }
        let block = blocks.remove(0);
        match re_definition().search(&block) {
            Some(m) => {
                let before = pystr::rstrip_chars(&block[..m.start()], "\n");
                fn_blocks.push(detab(before));
                blocks.insert(0, block[m.start()..].to_string());
                break;
            }
            None => fn_blocks.push(detab(&block)),
        }
    }
    fn_blocks
}

/// Remove one level of indent, preserving lazily indented lines.
fn detab(block: &str) -> String {
    block
        .split('\n')
        .map(|line| line.strip_prefix("    ").unwrap_or(line))
        .collect::<Vec<&str>>()
        .join("\n")
}

// ---------------------------------------------------------------- inline

/// Build the superscript reference of a footnote marker.
pub fn handle_inline(md: &mut Md, m: &pyre::Match, data: &str) -> Handled {
    let id = m.group(data, 1).unwrap_or("").to_string();
    let Some(state) = &mut md.ext.footnotes else {
        return Handled::Rejected;
    };
    let Some(definition_index) = state.index_of(&id) else {
        return Handled::Rejected;
    };
    if !state.footnote_order.contains(&id) {
        state.footnote_order.push(id.clone());
    }
    let footnote_num = if state.config.use_definition_order {
        definition_index + 1
    } else {
        state
            .footnote_order
            .iter()
            .position(|r| *r == id)
            .expect("just pushed")
            + 1
    };
    let ref_id = state.make_footnote_ref_id(&id, true);
    let href = format!("#{}", state.make_footnote_id(&id));
    let text = state
        .config
        .superscript_text
        .replace("{}", &footnote_num.to_string());

    let sup = md.arena.element("sup");
    let a = md.arena.sub_element(sup, "a");
    md.arena.set(sup, "id", ref_id);
    md.arena.set(a, "href", href);
    md.arena.set(a, "class", "footnote-ref");
    md.arena.set_text(a, text);
    Handled::Node(Node::Element(sup), m.start(), m.end())
}

// ---------------------------------------------------------------- tree

/// Build and append the footnote div to the end of the document.
pub fn run_tree(md: &mut Md, root: ElementId) {
    let Some(div) = make_footnotes_div(md, root) else {
        return;
    };
    match find_footnotes_placeholder(md, root) {
        Some((child, parent, is_text)) => {
            let ind = md.arena.index(parent, child).unwrap_or(0);
            if is_text {
                md.arena.remove(parent, child);
                md.arena.insert(parent, ind, div);
            } else {
                md.arena.insert(parent, ind + 1, div);
                md.arena[child].tail = None;
            }
        }
        None => md.arena.append(root, div),
    }
}

/// Find the element that contains the footnote placeholder.
fn find_footnotes_placeholder(md: &Md, root: ElementId) -> Option<(ElementId, ElementId, bool)> {
    let marker = md.ext.footnotes.as_ref()?.config.place_marker.clone();
    fn finder(md: &Md, element: ElementId, marker: &str) -> Option<(ElementId, ElementId, bool)> {
        for child in md.arena.children(element) {
            if md.arena.text(child).is_some_and(|t| t.contains(marker)) {
                return Some((child, element, true));
            }
            if md.arena.tail(child).is_some_and(|t| t.contains(marker)) {
                return Some((child, element, false));
            }
            if let Some(found) = finder(md, child, marker) {
                return Some(found);
            }
        }
        None
    }
    finder(md, root, &marker)
}

/// Build the `div` of footnotes.
fn make_footnotes_div(md: &mut Md, _root: ElementId) -> Option<ElementId> {
    let state = md.ext.footnotes.as_ref()?;
    if state.footnotes.is_empty() {
        return None;
    }
    let ids: Vec<String> = state.footnotes.iter().map(|(k, _)| k.clone()).collect();

    let div = md.arena.element("div");
    md.arena.set(div, "class", "footnote");
    md.arena.sub_element(div, "hr");
    let ol = md.arena.sub_element(div, "ol");
    let surrogate_parent = md.arena.element("div");

    for (index, id) in ids.iter().enumerate() {
        let li = md.arena.sub_element(ol, "li");
        let (footnote_id, text) = {
            let state = md.ext.footnotes.as_ref().expect("checked above");
            let text = state
                .footnotes
                .iter()
                .find(|(k, _)| k == id)
                .map(|(_, v)| v.clone())
                .unwrap_or_default();
            (state.make_footnote_id(id), text)
        };
        md.arena.set(li, "id", footnote_id);
        // The footnote is parsed with a surrogate parent, as the list block
        // handlers have special logic for `li` elements.
        blockparser::parse_chunk(md, surrogate_parent, &text);
        for el in md.arena.children(surrogate_parent) {
            md.arena.append(li, el);
            md.arena.remove(surrogate_parent, el);
        }

        let (href, title) = {
            let state = md.ext.footnotes.as_mut().expect("checked above");
            let href = format!("#{}", state.make_footnote_ref_id(id, false));
            let title = state
                .config
                .backlink_title
                .replace("{}", &(index + 1).to_string());
            (href, title)
        };
        let backlink = md.arena.element("a");
        md.arena.set(backlink, "href", href);
        md.arena.set(backlink, "class", "footnote-backref");
        md.arena.set(backlink, "title", title);
        md.arena[backlink].text = Some(crate::etree::Text::plain(FN_BACKLINK_TEXT));

        if let Some(node) = md.arena.last_child(li) {
            if md.arena.tag(node) == "p" {
                let text = md.arena.text(node).unwrap_or("").to_string();
                md.arena.set_text(node, format!("{text}{NBSP_PLACEHOLDER}"));
                md.arena.append(node, backlink);
            } else {
                let p = md.arena.sub_element(li, "p");
                md.arena.append(p, backlink);
            }
        }
    }
    Some(div)
}

/// Crawl the footnote div and add missing duplicate footnotes.
pub fn run_post_tree(md: &mut Md, root: ElementId) {
    for div in md.arena.iter_tag(root, "div") {
        if md.arena.get(div, "class") == Some("footnote") {
            // Footnotes are under the first ordered list of the footnote div.
            if let Some(ol) = md.arena.iter_tag(div, "ol").first().copied() {
                handle_duplicates(md, ol);
            }
            break;
        }
    }
}

fn handle_duplicates(md: &mut Md, parent: ElementId) {
    for li in md.arena.children(parent) {
        let count = num_duplicates(md, li);
        if count > 1 {
            add_duplicates(md, li, count);
        }
    }
}

/// The number of duplicate references of a footnote.
fn num_duplicates(md: &Md, li: ElementId) -> usize {
    let Some(state) = md.ext.footnotes.as_ref() else {
        return 0;
    };
    let id = md.arena.get(li, "id").unwrap_or("");
    let Some((fnpart, rest)) = id.split_once(state.separator()) else {
        return 0;
    };
    let link_id = format!("{}ref{}{}", fnpart, state.separator(), rest);
    state
        .found_refs
        .iter()
        .find(|(k, _)| *k == link_id)
        .map(|(_, v)| *v)
        .unwrap_or(0)
}

/// Adjust the current `li` and add the duplicates `fnref2`, `fnref3` and so on.
fn add_duplicates(md: &mut Md, li: ElementId, duplicates: usize) {
    let separator = md
        .ext
        .footnotes
        .as_ref()
        .map(|s| s.separator().to_string())
        .unwrap_or_default();
    for link in md.arena.iter_tag(li, "a") {
        if md.arena.get(link, "class") != Some("footnote-backref") {
            continue;
        }
        let href = md.arena.get(link, "href").unwrap_or("").to_string();
        let Some((reference, rest)) = href.split_once(&separator) else {
            break;
        };
        let (reference, rest) = (reference.to_string(), rest.to_string());
        let mut links = Vec::new();
        for index in 2..=duplicates {
            let sib = md.arena.deep_copy(link);
            md.arena
                .set(sib, "href", format!("{reference}{index}{separator}{rest}"));
            links.push(sib);
        }
        // Add all the new duplicate links to the last child.
        if let Some(el) = md.arena.children(li).last().copied() {
            for sib in links {
                md.arena.append(el, sib);
            }
        }
        break;
    }
}

/// Reorder the list items of the footnote div by reference order.
pub fn run_reorder(md: &mut Md, root: ElementId) {
    let Some(state) = md.ext.footnotes.as_ref() else {
        return;
    };
    if state.footnotes.is_empty() {
        return;
    }
    let definition_order: Vec<String> = state.footnotes.iter().map(|(k, _)| k.clone()).collect();
    if state.footnote_order == definition_order {
        return;
    }
    for div in md.arena.iter_tag(root, "div") {
        if md.arena.get(div, "class") == Some("footnote") {
            reorder_footnotes(md, div);
            break;
        }
    }
}

fn reorder_footnotes(md: &mut Md, parent: ElementId) {
    let Some(old_list) = md.arena.iter_tag(parent, "ol").first().copied() else {
        return;
    };
    md.arena.remove(parent, old_list);
    let mut items: Vec<ElementId> = md
        .arena
        .children(old_list)
        .into_iter()
        .filter(|c| md.arena.tag(*c) == "li")
        .collect();

    let (order, total, separator) = {
        let state = md.ext.footnotes.as_ref().expect("checked by the caller");
        (
            state.footnote_order.clone(),
            state.footnotes.len(),
            state.separator().to_string(),
        )
    };
    let key = |md: &Md, li: &ElementId| -> usize {
        let id = md.arena.get(*li, "id").unwrap_or("");
        let id = id.splitn(2, separator.as_str()).last().unwrap_or("");
        order.iter().position(|r| r == id).unwrap_or(total)
    };
    items.sort_by_key(|li| key(md, li));

    let new_list = md.arena.sub_element(parent, "ol");
    for (index, item) in items.into_iter().enumerate() {
        let backlink = md
            .arena
            .iter_tag(item, "a")
            .into_iter()
            .find(|a| md.arena.get(*a, "class") == Some("footnote-backref"));
        if let Some(backlink) = backlink {
            let title = md
                .ext
                .footnotes
                .as_ref()
                .expect("checked by the caller")
                .config
                .backlink_title
                .replace("{}", &(index + 1).to_string());
            md.arena.set(backlink, "title", title);
        }
        md.arena.append(new_list, item);
    }
}

// ---------------------------------------------------------------- output

/// Replace the placeholders with HTML entities.
pub fn run_post(md: &Md, text: &str) -> String {
    let Some(state) = md.ext.footnotes.as_ref() else {
        return text.to_string();
    };
    text.replace(FN_BACKLINK_TEXT, &state.config.backlink_text)
        .replace(NBSP_PLACEHOLDER, "&#160;")
}
