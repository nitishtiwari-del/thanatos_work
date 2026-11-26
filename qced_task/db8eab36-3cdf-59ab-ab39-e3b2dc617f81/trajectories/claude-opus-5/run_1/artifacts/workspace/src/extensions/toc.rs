// Table of Contents Extension for Python-Markdown
// ===============================================
//
// Original code Copyright 2008 Jack Miller (https://codezen.org/)
//
// All changes Copyright 2008-2024 The Python Markdown Project
//
// License: BSD (https://opensource.org/licenses/bsd-license.php)

//! Table of contents support.
//!
//! Mirrors `markdown.extensions.toc`.

use std::rc::Rc;
use std::sync::OnceLock;

use crate::core::{Error, Md};
use crate::data::nfkd_ascii::NFKD_ASCII;
use crate::etree::ElementId;
use crate::extensions::{config_bool, entries, unknown_key, Config, RegisteredExt};
use crate::json::Json;
use crate::postprocessors;
use crate::pyre::{self, Pattern, W};
use crate::pystr;
use crate::treeprocessors::{self, TreeProc};
use crate::util::{parse_bool_value, AMP_SUBSTITUTE};

/// What the `permalink` option was set to.
///
/// It is either a boolean or the text of the permalink.
#[derive(Clone, Debug, PartialEq)]
pub enum Permalink {
    Off,
    On,
    Text(String),
}

/// Options of the extension.
#[derive(Clone, Debug)]
pub struct TocConfig {
    pub marker: String,
    pub title: String,
    pub title_class: String,
    pub toc_class: String,
    pub anchorlink: bool,
    pub anchorlink_class: String,
    pub permalink: Permalink,
    pub permalink_class: String,
    pub permalink_title: String,
    pub permalink_leading: bool,
    pub baselevel: String,
    pub separator: String,
    pub toc_depth: Json,
}

impl Default for TocConfig {
    fn default() -> TocConfig {
        TocConfig {
            marker: "[TOC]".to_string(),
            title: String::new(),
            title_class: "toctitle".to_string(),
            toc_class: "toc".to_string(),
            anchorlink: false,
            anchorlink_class: "toclink".to_string(),
            permalink: Permalink::Off,
            permalink_class: "headerlink".to_string(),
            permalink_title: "Permanent link".to_string(),
            permalink_leading: false,
            baselevel: "1".to_string(),
            separator: "-".to_string(),
            toc_depth: Json::Int(6),
        }
    }
}

impl TocConfig {
    /// Build the configuration from a JSON value.
    pub fn build(config: Option<&Config>) -> Result<TocConfig, Error> {
        let mut out = TocConfig::default();
        for (key, value) in entries(config)? {
            match key.as_str() {
                "marker" => out.marker = value.to_python_str(),
                "title" => out.title = value.to_python_str(),
                "title_class" => out.title_class = value.to_python_str(),
                "toc_class" => out.toc_class = value.to_python_str(),
                "anchorlink" => out.anchorlink = config_bool(&value)?,
                "anchorlink_class" => out.anchorlink_class = value.to_python_str(),
                "permalink" => {
                    // `parseBoolValue(value, False)` falls back to using the
                    // value itself as the link text.
                    out.permalink = match &value {
                        Json::Str(s) => match parse_bool_value(Some(s), false, false) {
                            Ok(Some(true)) => Permalink::On,
                            Ok(Some(false)) => Permalink::Off,
                            _ => Permalink::Text(s.clone()),
                        },
                        other => match config_bool(other)? {
                            true => Permalink::On,
                            false => Permalink::Off,
                        },
                    }
                }
                "permalink_class" => out.permalink_class = value.to_python_str(),
                "permalink_title" => out.permalink_title = value.to_python_str(),
                "permalink_leading" => out.permalink_leading = config_bool(&value)?,
                "baselevel" => out.baselevel = value.to_python_str(),
                "separator" => out.separator = value.to_python_str(),
                "toc_depth" => out.toc_depth = value.clone(),
                // `slugify` takes a callable, which a JSON value cannot be.
                // The original defers the failure to the first header; it is
                // reported here instead, where it can be returned as a value.
                "slugify" => {
                    return Err(Error::new(
                        "TypeError",
                        format!("'{}' object is not callable", value.type_name()),
                    ))
                }
                other => return Err(unknown_key(other)),
            }
        }
        Ok(out)
    }
}

/// The table of contents of the last parsed document.
#[derive(Clone, Debug, Default)]
pub struct TocState {
    pub toc: String,
    pub toc_tokens: Vec<TocToken>,
}

/// One entry of the table of contents.
#[derive(Clone, Debug)]
pub struct TocToken {
    pub level: usize,
    pub id: String,
    pub name: String,
    pub html: String,
    pub data_toc_label: String,
    pub children: Vec<TocToken>,
}

/// Register the processor.
pub fn extend(md: &mut Md, config: &TocConfig) {
    md.register_extension(RegisteredExt::Toc);
    reset(md);
    md.treeprocessors
        .register(TreeProc::Toc(Rc::new(config.clone())), "toc", 5.0);
}

/// Clear the table of contents.
pub fn reset(md: &mut Md) {
    md.ext.toc = TocState::default();
}

// ---------------------------------------------------------------- slugify

fn re_not_word_space_dash() -> &'static Pattern {
    static RE: OnceLock<Pattern> = OnceLock::new();
    RE.get_or_init(|| Pattern::new(&format!(r"[^{W}{}\-]", crate::pyre::S)))
}

/// The ASCII characters of the NFKD decomposition of a string.
fn nfkd_ascii(value: &str) -> String {
    let mut out = String::new();
    for c in value.chars() {
        if c.is_ascii() {
            out.push(c);
        } else if let Ok(i) = NFKD_ASCII.binary_search_by_key(&(c as u32), |e| e.0) {
            out.push_str(NFKD_ASCII[i].1);
        }
    }
    out
}

/// Slugify a string, to make it URL friendly.
///
/// `unicode` selects between the two functions the extension offers as the
/// `slugify` option: `slugify` folds to ASCII, `slugify_unicode` does not.
pub fn slugify(value: &str, separator: &str, unicode: bool) -> String {
    // Without `unicode`, extended Latin characters are replaced with ASCII,
    // so that `žlutý` becomes `zluty`.
    let value = if unicode {
        value.to_string()
    } else {
        nfkd_ascii(value)
    };
    let value = re_not_word_space_dash().replace_all_str(&value, "");
    let value = pystr::strip(&value).to_lowercase();
    let re = Pattern::new(&format!("[{}{}]+", pyre::escape(separator), crate::pyre::S));
    re.replace_all_str(&value, separator)
}

fn re_idcount() -> &'static Pattern {
    static RE: OnceLock<Pattern> = OnceLock::new();
    RE.get_or_init(|| Pattern::new(&format!(r"^(.*)_([0-9]+){}", crate::pyre::EOS)))
}

/// Ensure an id is unique in a set of ids, appending `_1`, `_2` and so on.
fn unique(id: &str, ids: &mut Vec<String>) -> String {
    let mut id = id.to_string();
    while ids.contains(&id) || id.is_empty() {
        id = match re_idcount().match_str(&id) {
            Some(m) => {
                let n: usize = m.group(&id, 2).unwrap_or("0").parse().unwrap_or(0);
                format!("{}_{}", m.group(&id, 1).unwrap_or(""), n + 1)
            }
            None => format!("{id}_1"),
        };
    }
    ids.push(id.clone());
    id
}

/// Strip HTML tags and return plain text; HTML entities are unaffected.
pub fn strip_tags(text: &str) -> String {
    let mut text = text.to_string();
    // A comment could contain a tag, so strip comments first.
    while let Some(start) = text.find("<!--") {
        match text[start..].find("-->") {
            Some(rel) => {
                let end = start + rel;
                text = format!("{}{}", &text[..start], &text[end + 3..]);
            }
            None => break,
        }
    }
    while let Some(start) = text.find('<') {
        match text[start..].find('>') {
            Some(rel) => {
                let end = start + rel;
                text = format!("{}{}", &text[..start], &text[end + 1..]);
            }
            None => break,
        }
    }
    // Collapse whitespace.
    pystr::split_whitespace(&text).join(" ")
}

/// Escape character data.
fn escape_cdata(text: &str) -> String {
    crate::serializers::escape_cdata(text)
}

/// Run the parser's postprocessors over a string of HTML.
fn run_postprocessors(md: &mut Md, text: &str) -> String {
    let mut text = text.to_string();
    for pp in md.postprocessors.sorted() {
        text = postprocessors::run(md, &pp, &text);
    }
    pystr::strip(&text).to_string()
}

/// Fully render the inner HTML of an element as a string.
fn render_inner_html(md: &mut Md, el: ElementId) -> String {
    // The unescape tree processor runs after this extension, so it runs here.
    let text = treeprocessors::unescape(&md.serialize(el));
    // Strip the parent tag.
    let start = match text.find('>') {
        Some(i) => i + 1,
        None => 0,
    };
    let end = text.rfind('<').unwrap_or(text.len());
    let text = pystr::strip(&text[start.min(end)..end]).to_string();
    run_postprocessors(md, &text)
}

/// Remove footnote references from a copy of the element, if any are present.
fn remove_fnrefs(md: &mut Md, root: ElementId) -> ElementId {
    // Footnote references look like `<sup id="fnref:1">...</sup>`.
    if md.arena.iter_tag(root, "sup").is_empty() {
        return root;
    }
    let root = md.arena.deep_copy(root);
    let parents: Vec<ElementId> = md
        .arena
        .iter(root)
        .into_iter()
        .filter(|e| {
            md.arena
                .children(*e)
                .iter()
                .any(|c| md.arena.tag(*c) == "sup")
        })
        .collect();
    for parent in parents {
        let mut carry_text = String::new();
        // Reversed so the tail text of a removed reference can be carried to
        // the preceding sibling.
        for child in md.arena.children(parent).into_iter().rev() {
            let is_fnref = md.arena.tag(child) == "sup"
                && md.arena.get(child, "id").unwrap_or("").starts_with("fnref");
            if is_fnref {
                let tail = md.arena.tail(child).unwrap_or("").to_string();
                carry_text = format!("{tail}{carry_text}");
                md.arena.remove(parent, child);
            } else if !carry_text.is_empty() {
                let tail = md.arena.tail(child).unwrap_or("").to_string();
                md.arena.set_tail(child, format!("{tail}{carry_text}"));
                carry_text = String::new();
            }
        }
        if !carry_text.is_empty() {
            let text = md.arena.text(parent).unwrap_or("").to_string();
            md.arena.set_text(parent, format!("{text}{carry_text}"));
        }
    }
    root
}

/// Given an unsorted list with errors and skips, return a nested one.
///
/// Python mutates the token dictionaries in place and keeps references to them
/// in `last` and `parents`; here the tokens live in a flat list and the parent
/// chain is recorded as indices into it, which the final pass turns back into
/// a tree.
fn nest_toc_tokens(toc_list: Vec<TocToken>) -> Vec<TocToken> {
    let mut flat = toc_list;
    if flat.is_empty() {
        return flat;
    }
    let mut children: Vec<Vec<usize>> = vec![Vec::new(); flat.len()];
    let mut roots: Vec<usize> = Vec::new();

    let mut last = 0usize;
    let mut levels: Vec<usize> = vec![flat[0].level];
    roots.push(0);
    let mut parents: Vec<usize> = Vec::new();

    for current in 1..flat.len() {
        let current_level = flat[current].level;

        // Reduce the depth if the current level is below the last one.
        if current_level < *levels.last().expect("never empty") {
            levels.pop();
            let mut to_pop = 0usize;
            for p in parents.iter().rev() {
                if current_level <= flat[*p].level {
                    to_pop += 1;
                } else {
                    break;
                }
            }
            levels.truncate(levels.len() - to_pop);
            parents.truncate(parents.len() - to_pop);
            levels.push(current_level);
        }

        if current_level == *levels.last().expect("never empty") {
            // The level is the same, so append to the current parent.
            match parents.last() {
                Some(parent) => children[*parent].push(current),
                None => roots.push(current),
            }
        } else {
            // The current level is deeper, so the last item becomes a parent.
            children[last].push(current);
            parents.push(last);
            levels.push(current_level);
        }
        last = current;
    }

    // Build the tree bottom up so each token can be moved into its parent.
    fn build(index: usize, flat: &mut Vec<Option<TocToken>>, children: &[Vec<usize>]) -> TocToken {
        let mut token = flat[index].take().expect("each token is used once");
        token.children = children[index]
            .iter()
            .map(|c| build(*c, flat, children))
            .collect();
        token
    }
    let mut slots: Vec<Option<TocToken>> = flat.drain(..).map(Some).collect();
    roots
        .into_iter()
        .map(|r| build(r, &mut slots, &children))
        .collect()
}

// ---------------------------------------------------------------- processor

fn header_re() -> &'static Pattern {
    static RE: OnceLock<Pattern> = OnceLock::new();
    RE.get_or_init(|| Pattern::new("[Hh][123456]"))
}

/// `TocTreeprocessor.run`.
pub fn run(md: &mut Md, config: &TocConfig, doc: ElementId) {
    let base_level = config.baselevel.parse::<i64>().unwrap_or(1) - 1;
    let (toc_top, toc_bottom) = depth_range(config);

    // Get the list of id attributes already in use.
    let mut used_ids: Vec<String> = md
        .arena
        .iter(doc)
        .into_iter()
        .filter_map(|e| md.arena.get(e, "id").map(|i| i.to_string()))
        .collect();

    let mut toc_tokens: Vec<TocToken> = Vec::new();
    for el in md.arena.iter(doc) {
        let tag = md.arena.tag(el).to_string();
        if header_re().match_str(&tag).is_none() {
            continue;
        }
        // Adjust the header level according to the base level.
        let level = (tag[1..].parse::<i64>().unwrap_or(1) + base_level).min(6);
        md.arena[el].tag = format!("h{level}");

        let copy = remove_fnrefs(md, el);
        let innerhtml = render_inner_html(md, copy);
        let mut name = strip_tags(&innerhtml);

        // Do not override pre-existing ids.
        if md.arena.get(el, "id").is_none() {
            // `slugify` is a callable option, so a JSON configuration can
            // never replace the default, which folds to ASCII.
            let slug = slugify(&crate::html::unescape(&name), &config.separator, false);
            let id = unique(&slug, &mut used_ids);
            md.arena.set(el, "id", id);
        }

        let mut data_toc_label = String::new();
        if let Some(label) = md.arena.remove_attr(el, "data-toc-label") {
            let unescaped = treeprocessors::unescape(&label);
            data_toc_label = run_postprocessors(md, &unescaped);
            // Overwrite the name with the sanitized `data-toc-label`.
            name = escape_cdata(&strip_tags(&data_toc_label));
        }

        if level >= toc_top && level <= toc_bottom {
            toc_tokens.push(TocToken {
                level: level as usize,
                id: treeprocessors::unescape(md.arena.get(el, "id").unwrap_or("")),
                name,
                html: innerhtml,
                data_toc_label,
                children: Vec::new(),
            });
        }

        if config.anchorlink {
            add_anchor(md, el, config);
        }
        if config.permalink != Permalink::Off {
            add_permalink(md, el, config);
        }
    }

    let toc_tokens = nest_toc_tokens(toc_tokens);
    let div = build_toc_div(md, config, &toc_tokens);
    if !config.marker.is_empty() {
        replace_marker(md, config, doc, div);
    }

    // Serialize and attach to the parser.
    let toc = md.serialize(div);
    let toc = run_postprocessors_no_strip(md, &toc);
    md.ext.toc.toc_tokens = toc_tokens;
    md.ext.toc.toc = toc;
}

fn run_postprocessors_no_strip(md: &mut Md, text: &str) -> String {
    let mut text = text.to_string();
    for pp in md.postprocessors.sorted() {
        text = postprocessors::run(md, &pp, &text);
    }
    text
}

/// The range of header levels the table of contents includes.
fn depth_range(config: &TocConfig) -> (i64, i64) {
    if let Json::Str(s) = &config.toc_depth {
        if s.contains('-') {
            let mut parts = s.splitn(2, '-');
            let top = parts.next().unwrap_or("1").parse().unwrap_or(1);
            let bottom = parts.next().unwrap_or("6").parse().unwrap_or(6);
            return (top, bottom);
        }
        return (1, s.parse().unwrap_or(6));
    }
    let bottom = match &config.toc_depth {
        Json::Int(i) => *i,
        Json::Float(f) => *f as i64,
        _ => 6,
    };
    (1, bottom)
}

fn add_anchor(md: &mut Md, c: ElementId, config: &TocConfig) {
    let elem_id = md.arena.get(c, "id").unwrap_or("").to_string();
    let anchor = md.arena.element("a");
    md.arena[anchor].text = md.arena[c].text.take();
    md.arena.set(anchor, "href", format!("#{elem_id}"));
    md.arena
        .set(anchor, "class", config.anchorlink_class.clone());
    md.arena.set_text(c, "");
    for elem in md.arena.children(c) {
        md.arena.append(anchor, elem);
    }
    md.arena[c].children.clear();
    md.arena.append(c, anchor);
}

fn add_permalink(md: &mut Md, c: ElementId, config: &TocConfig) {
    let elem_id = md.arena.get(c, "id").unwrap_or("").to_string();
    let permalink = md.arena.element("a");
    let text = match &config.permalink {
        Permalink::On => format!("{AMP_SUBSTITUTE}para;"),
        Permalink::Text(t) => t.clone(),
        Permalink::Off => String::new(),
    };
    md.arena.set_text(permalink, text);
    md.arena.set(permalink, "href", format!("#{elem_id}"));
    md.arena
        .set(permalink, "class", config.permalink_class.clone());
    if !config.permalink_title.is_empty() {
        md.arena
            .set(permalink, "title", config.permalink_title.clone());
    }
    if config.permalink_leading {
        md.arena[permalink].tail = md.arena[c].text.take();
        md.arena.set_text(c, "");
        md.arena.insert(c, 0, permalink);
    } else {
        md.arena.append(c, permalink);
    }
}

fn build_toc_div(md: &mut Md, config: &TocConfig, toc_list: &[TocToken]) -> ElementId {
    let div = md.arena.element("div");
    md.arena.set(div, "class", config.toc_class.clone());

    if !config.title.is_empty() {
        let header = md.arena.sub_element(div, "span");
        if !config.title_class.is_empty() {
            md.arena.set(header, "class", config.title_class.clone());
        }
        md.arena.set_text(header, config.title.clone());
    }

    build_etree_ul(md, toc_list, div);

    if md.treeprocessors.contains("prettify") {
        treeprocessors::run(md, &TreeProc::Prettify, div);
    }

    div
}

fn build_etree_ul(md: &mut Md, toc_list: &[TocToken], parent: ElementId) {
    let ul = md.arena.sub_element(parent, "ul");
    for item in toc_list {
        let li = md.arena.sub_element(ul, "li");
        let link = md.arena.sub_element(li, "a");
        md.arena.set_text(link, item.name.clone());
        md.arena.set(link, "href", format!("#{}", item.id));
        if !item.children.is_empty() {
            build_etree_ul(md, &item.children, li);
        }
    }
}

/// Replace the marker with the table of contents.
fn replace_marker(md: &mut Md, config: &TocConfig, root: ElementId, elem: ElementId) {
    for (p, c) in iter_parent(md, root) {
        let text = pystr::strip(&md.arena.itertext(c)).to_string();
        if text.is_empty() {
            continue;
        }
        // A `div` must not end up inside a `p`, so the `p` is replaced in its
        // entirety. `len(c) == 0` ensures there is only text in the `p`.
        let own_text = md.arena.text(c).unwrap_or("");
        if pystr::strip(own_text) == config.marker && md.arena.len(c) == 0 {
            if let Some(i) = md.arena.index(p, c) {
                md.arena[p].children[i] = elem;
            }
            break;
        }
    }
}

/// Parent and child pairs, skipping headers and code.
fn iter_parent(md: &Md, node: ElementId) -> Vec<(ElementId, ElementId)> {
    let mut out = Vec::new();
    collect_parent(md, node, &mut out);
    out
}

fn collect_parent(md: &Md, node: ElementId, out: &mut Vec<(ElementId, ElementId)>) {
    // The marker is not allowed inside a header, as that would cause an
    // endless loop of placing a new table of contents inside a previous one.
    for child in md.arena.children(node) {
        let tag = md.arena.tag(child);
        if header_re().match_str(tag).is_none() && tag != "pre" && tag != "code" {
            out.push((node, child));
            collect_parent(md, child, out);
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn slugify_folds_to_ascii_unless_asked_not_to() {
        assert_eq!(
            slugify("\u{17e}lut\u{fd} k\u{16f}\u{148}", "-", false),
            "zluty-kun"
        );
        assert_eq!(slugify("\u{17e}lut\u{fd}", "-", true), "\u{17e}lut\u{fd}");
        assert_eq!(slugify("Some Header!", "_", false), "some_header");
    }

    #[test]
    fn unique_appends_a_counter() {
        let mut ids = vec!["x".to_string()];
        assert_eq!(unique("x", &mut ids), "x_1");
        assert_eq!(unique("x", &mut ids), "x_2");
        assert_eq!(unique("", &mut ids), "_1");
    }

    #[test]
    fn strip_tags_removes_comments_first() {
        assert_eq!(strip_tags("a <!-- <b> --> c"), "a c");
        assert_eq!(strip_tags("a <b>c</b>  d"), "a c d");
        assert_eq!(strip_tags("5 < 6"), "5 < 6");
    }
}
