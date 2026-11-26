// Meta Data Extension for Python-Markdown
// =======================================
//
// Original code Copyright 2007-2008 Waylan Limberg (https://github.com/waylan).
//
// All changes Copyright 2008-2014 The Python Markdown Project
//
// License: BSD (https://opensource.org/licenses/bsd-license.php)

//! Meta-data handling.
//!
//! Mirrors `markdown.extensions.meta`.

use std::sync::OnceLock;

use crate::core::Md;
use crate::extensions::RegisteredExt;
use crate::preprocessors::Preproc;
use crate::pyre::{Pattern, S};
use crate::pystr;

/// The meta-data of the last parsed document.
///
/// `present` corresponds to the `Meta` attribute existing on the `Markdown`
/// instance, which `wikilinks` tests for with `hasattr`.
#[derive(Clone, Debug, Default)]
pub struct MetaState {
    pub present: bool,
    pub data: Vec<(String, Vec<String>)>,
}

impl MetaState {
    /// Values stored under a key.
    pub fn get(&self, key: &str) -> Option<&Vec<String>> {
        self.data.iter().find(|(k, _)| k == key).map(|(_, v)| v)
    }

    fn push(&mut self, key: &str, value: &str) {
        match self.data.iter_mut().find(|(k, _)| k == key) {
            Some(slot) => slot.1.push(value.to_string()),
            None => self.data.push((key.to_string(), vec![value.to_string()])),
        }
    }
}

/// Register the processor.
pub fn extend(md: &mut Md) {
    md.register_extension(RegisteredExt::Meta);
    md.preprocessors.register(Preproc::Meta, "meta", 27.0);
}

/// Clear the meta-data.
pub fn reset(md: &mut Md) {
    md.ext.meta.present = true;
    md.ext.meta.data.clear();
}

fn meta_re() -> &'static Pattern {
    static RE: OnceLock<Pattern> = OnceLock::new();
    RE.get_or_init(|| {
        Pattern::new(&format!(
            r"^[ ]{{0,3}}(?<key>[A-Za-z0-9_-]+):[{S}]*(?<value>.*)"
        ))
    })
}

fn meta_more_re() -> &'static Pattern {
    static RE: OnceLock<Pattern> = OnceLock::new();
    RE.get_or_init(|| Pattern::new(r"^[ ]{4,}(?<value>.*)"))
}

fn begin_re() -> &'static Pattern {
    static RE: OnceLock<Pattern> = OnceLock::new();
    RE.get_or_init(|| Pattern::new(&format!(r"^-{{3}}([{S}].*)?")))
}

fn end_re() -> &'static Pattern {
    static RE: OnceLock<Pattern> = OnceLock::new();
    RE.get_or_init(|| Pattern::new(&format!(r"^(-{{3}}|\.{{3}})([{S}].*)?")))
}

/// Parse meta-data and store it on the parser.
pub fn run(md: &mut Md, lines: Vec<String>) -> Vec<String> {
    let mut lines = std::collections::VecDeque::from(lines);
    let mut meta = MetaState {
        present: true,
        data: Vec::new(),
    };
    let mut key: Option<String> = None;
    if lines
        .front()
        .is_some_and(|l| begin_re().match_str(l).is_some())
    {
        lines.pop_front();
    }
    while let Some(line) = lines.pop_front() {
        let m1 = meta_re().match_str(&line);
        if pystr::strip(&line).is_empty() || end_re().match_str(&line).is_some() {
            // A blank line or the end of the YAML header; done.
            break;
        }
        match m1 {
            Some(m) => {
                let k =
                    pystr::strip(&m.name(&line, "key").unwrap_or("").to_lowercase()).to_string();
                let value = pystr::strip(m.name(&line, "value").unwrap_or(""));
                meta.push(&k, value);
                key = Some(k);
            }
            None => match (meta_more_re().match_str(&line), &key) {
                (Some(m2), Some(k)) => {
                    // Another line of an existing key.
                    let value = pystr::strip(m2.name(&line, "value").unwrap_or(""));
                    meta.push(k, value);
                }
                _ => {
                    // No meta-data; done.
                    lines.push_front(line);
                    break;
                }
            },
        }
    }
    md.ext.meta = meta;
    lines.into()
}
