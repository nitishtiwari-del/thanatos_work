// Abbreviation Extension for Python-Markdown
// ==========================================
//
// Original code Copyright 2007-2008 Waylan Limberg and Seemant Kulleen
//
// All changes Copyright 2008-2014 The Python Markdown Project
//
// License: BSD (https://opensource.org/licenses/bsd-license.php)

//! Abbreviation handling.
//!
//! Mirrors `markdown.extensions.abbr`.

use std::sync::OnceLock;

use crate::blockprocessors::BlockProc;
use crate::core::{Error, Md};
use crate::etree::{ElementId, Text};
use crate::extensions::{entries, unknown_key, Config, RegisteredExt};
use crate::pyre::{Pattern, B};
use crate::pystr;
use crate::treeprocessors::TreeProc;

/// Options of the extension.
#[derive(Clone, Debug, Default)]
pub struct AbbrConfig {
    /// A mapping from abbreviation to definition.
    pub glossary: Vec<(String, String)>,
}

impl AbbrConfig {
    /// Build the configuration from a JSON value.
    pub fn build(config: Option<&Config>) -> Result<AbbrConfig, Error> {
        let mut out = AbbrConfig::default();
        for (key, value) in entries(config)? {
            match key.as_str() {
                "glossary" => {
                    out.glossary = entries(Some(&value))?
                        .into_iter()
                        .map(|(k, v)| (k, v.to_python_str()))
                        .collect()
                }
                other => return Err(unknown_key(other)),
            }
        }
        Ok(out)
    }
}

/// Abbreviations collected while parsing, in definition order.
#[derive(Clone, Debug, Default)]
pub struct AbbrState {
    pub abbrs: Vec<(String, String)>,
    pub glossary: Vec<(String, String)>,
}

impl AbbrState {
    fn set(&mut self, key: &str, value: &str) {
        match self.abbrs.iter_mut().find(|(k, _)| k == key) {
            Some(slot) => slot.1 = value.to_string(),
            None => self.abbrs.push((key.to_string(), value.to_string())),
        }
    }

    fn remove(&mut self, key: &str) {
        self.abbrs.retain(|(k, _)| k != key);
    }

    fn get(&self, key: &str) -> Option<&str> {
        self.abbrs
            .iter()
            .find(|(k, _)| k == key)
            .map(|(_, v)| v.as_str())
    }
}

/// Register the processors.
pub fn extend(md: &mut Md, config: &AbbrConfig) {
    if !config.glossary.is_empty() {
        // Adding to the glossary leaves existing entries in place.
        let mut merged = config.glossary.clone();
        for (k, v) in &md.ext.abbr.glossary {
            match merged.iter_mut().find(|(mk, _)| mk == k) {
                Some(slot) => slot.1 = v.clone(),
                None => merged.push((k.clone(), v.clone())),
            }
        }
        md.ext.abbr.glossary = merged;
    }
    let glossary = md.ext.abbr.glossary.clone();
    for (k, v) in glossary {
        md.ext.abbr.set(&k, &v);
    }
    md.register_extension(RegisteredExt::Abbr);
    md.treeprocessors.register(TreeProc::Abbr, "abbr", 7.0);
    md.blockprocessors.register(BlockProc::Abbr, "abbr", 16.0);
}

/// Clear all previously defined abbreviations.
pub fn reset(md: &mut Md) {
    md.ext.abbr.abbrs.clear();
    if !md.ext.abbr.glossary.is_empty() {
        let glossary = md.ext.abbr.glossary.clone();
        for (k, v) in glossary {
            md.ext.abbr.set(&k, &v);
        }
    }
}

fn re_definition() -> &'static Pattern {
    static RE: OnceLock<Pattern> = OnceLock::new();
    RE.get_or_init(|| Pattern::new(r"(?m)^[*]\[(?<abbr>[^\\]*?)\][ ]?:[ ]*\n?[ ]*(?<title>.*)$"))
}

/// Find and remove all abbreviation references from the text.
pub fn run_block(md: &mut Md, blocks: &mut Vec<String>) -> bool {
    let block = blocks.remove(0);
    if let Some(m) = re_definition().search(&block) {
        let abbr = pystr::strip(m.name(&block, "abbr").unwrap_or("")).to_string();
        let title = pystr::strip(m.name(&block, "title").unwrap_or("")).to_string();
        if !title.is_empty() && !abbr.is_empty() {
            if title == "''" || title == "\"\"" {
                md.ext.abbr.remove(&abbr);
            } else {
                md.ext.abbr.set(&abbr, &title);
            }
            if !pystr::strip(&block[m.end()..]).is_empty() {
                blocks.insert(0, pystr::lstrip_chars(&block[m.end()..], "\n").to_string());
            }
            if !pystr::strip(&block[..m.start()]).is_empty() {
                blocks.insert(
                    0,
                    pystr::rstrip_chars(&block[..m.start()], "\n").to_string(),
                );
            }
            return true;
        }
    }
    blocks.insert(0, block);
    false
}

/// Step through the tree to find known abbreviations.
pub fn run_tree(md: &mut Md, root: ElementId) {
    if md.ext.abbr.abbrs.is_empty() {
        // No abbreviations defined, so skip running the processor.
        return;
    }
    // Longer abbreviations win; the sort is stable so equal lengths keep
    // definition order.
    let mut keys: Vec<String> = md.ext.abbr.abbrs.iter().map(|(k, _)| k.clone()).collect();
    keys.sort_by_key(|k| std::cmp::Reverse(k.chars().count()));
    let alternation = keys
        .iter()
        .map(|k| crate::pyre::escape(k))
        .collect::<Vec<String>>()
        .join("|");
    let re = Pattern::new(&format!("{B}(?:{alternation}){B}"));
    iter_element(md, &re, root, None);
}

fn create_element(md: &mut Md, title: &str, text: &str, tail: &str) -> ElementId {
    let abbr = md
        .arena
        .element_with("abbr", vec![("title".to_string(), title.to_string())]);
    md.arena[abbr].text = Some(Text::atomic(text));
    md.arena.set_tail(abbr, tail);
    abbr
}

/// Recursively run the pattern over text and wrap matches in `abbr` tags.
fn iter_element(md: &mut Md, re: &Pattern, el: ElementId, parent: Option<ElementId>) {
    for child in md.arena.children(el).into_iter().rev() {
        iter_element(md, re, child, Some(el));
    }
    if let Some(text) = md.arena[el].text.clone() {
        if !text.atomic && !text.value.is_empty() {
            let mut value = text.value;
            for m in re.find_iter(&value, 0).into_iter().rev() {
                let key = m.as_str(&value).to_string();
                // A glossary entry may define an empty title, which the
                // original skips.
                let title = md.ext.abbr.get(&key).unwrap_or("").to_string();
                if !title.is_empty() {
                    let tail = value[m.end()..].to_string();
                    let abbr = create_element(md, &title, &key, &tail);
                    md.arena.insert(el, 0, abbr);
                    value = value[..m.start()].to_string();
                }
            }
            md.arena.set_text(el, value);
        }
    }
    if let Some(parent) = parent {
        if let Some(tail) = md.arena[el].tail.clone() {
            if tail.value.is_empty() {
                return;
            }
            let index = md.arena.index(parent, el).map(|i| i + 1).unwrap_or(0);
            if !tail.atomic {
                let mut value = tail.value;
                for m in re.find_iter(&value, 0).into_iter().rev() {
                    let key = m.as_str(&value).to_string();
                    let title = md.ext.abbr.get(&key).unwrap_or("").to_string();
                    let rest = value[m.end()..].to_string();
                    let abbr = create_element(md, &title, &key, &rest);
                    md.arena.insert(parent, index, abbr);
                    value = value[..m.start()].to_string();
                }
                md.arena.set_tail(el, value);
            }
        }
    }
}
