// Python Markdown
//
// Copyright 2007-2023 The Python Markdown Project (v. 1.7 and later)
//
// License: BSD (see LICENSE.md for details).

//! Legacy attributes of the form `{@key=value}`.
//!
//! Mirrors `markdown.extensions.legacy_attrs`, which provides backward
//! compatibility for the `enable_attributes` keyword Markdown had before
//! version 3.0.

use std::sync::OnceLock;

use crate::core::Md;
use crate::etree::ElementId;
use crate::extensions::attr_list::sanitize_name;
use crate::pyre::Pattern;
use crate::treeprocessors::TreeProc;

/// Register the processor.
pub fn extend(md: &mut Md) {
    md.treeprocessors
        .register(TreeProc::LegacyAttrs, "legacyattrs", 15.0);
}

fn attr_re() -> &'static Pattern {
    static RE: OnceLock<Pattern> = OnceLock::new();
    // `{@id=123}`
    RE.get_or_init(|| Pattern::new(r"\{@([^\}]*)=([^\}]*)}"))
}

/// Find and set the values of attributes written as `{@key=value}`.
pub fn run(md: &mut Md, doc: ElementId) {
    for el in md.arena.iter(doc) {
        if let Some(alt) = md.arena.get(el, "alt").map(|a| a.to_string()) {
            let value = handle_attributes(md, el, &alt);
            md.arena.set(el, "alt", value);
        }
        if let Some(text) = md.arena[el].text.clone() {
            if !text.atomic && !text.value.is_empty() {
                let value = handle_attributes(md, el, &text.value);
                md.arena.set_text(el, value);
            }
        }
        if let Some(tail) = md.arena[el].tail.clone() {
            if !tail.atomic && !tail.value.is_empty() {
                let value = handle_attributes(md, el, &tail.value);
                md.arena.set_tail(el, value);
            }
        }
    }
}

/// Set the attributes an element's text defines and return the text without them.
fn handle_attributes(md: &mut Md, el: ElementId, txt: &str) -> String {
    let mut assignments = Vec::new();
    let out = attr_re().replace_all(txt, |m| {
        assignments.push((
            sanitize_name(m.group(txt, 1).unwrap_or("")),
            m.group(txt, 2).unwrap_or("").replace('\n', " "),
        ));
        // The callback assigns attributes and returns `None`, which Python
        // renders as the empty string.
        None
    });
    for (key, value) in assignments {
        md.arena.set(el, &key, value);
    }
    out
}
