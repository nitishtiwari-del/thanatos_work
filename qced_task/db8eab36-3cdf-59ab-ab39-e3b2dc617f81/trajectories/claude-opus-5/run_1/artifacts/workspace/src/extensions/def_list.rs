// Definition List Extension for Python-Markdown
// =============================================
//
// Original code Copyright 2008 Waylan Limberg (https://github.com/waylan)
//
// All changes Copyright 2008-2014 The Python Markdown Project
//
// License: BSD (https://opensource.org/licenses/bsd-license.php)

//! Parsing of definition lists.
//!
//! Mirrors `markdown.extensions.def_list`.

use std::rc::Rc;
use std::sync::OnceLock;

use crate::blockparser::{self, StateStack};
use crate::blockprocessors::{self, BlockProc, ListIndentProc};
use crate::core::Md;
use crate::etree::ElementId;
use crate::pyre::Pattern;
use crate::pystr;

/// Register the processors.
pub fn extend(md: &mut Md) {
    let tab = md.tab_length;
    md.blockprocessors.register(
        BlockProc::ListIndent(ListIndentProc {
            // Definition lists need to be aware of all list types.
            item_types: &["dd", "li"],
            list_types: &["dl", "ol", "ul"],
            definition: true,
            indent_re: Rc::new(Pattern::new(&format!(r"^(([ ]{{{tab}}})+)"))),
        }),
        "defindent",
        85.0,
    );
    md.blockprocessors
        .register(BlockProc::DefList, "deflist", 25.0);
}

fn re_definition() -> &'static Pattern {
    static RE: OnceLock<Pattern> = OnceLock::new();
    RE.get_or_init(|| {
        Pattern::new(&format!(
            r"(^|\n)[ ]{{0,3}}:[ ]{{1,3}}(.*?)(\n|{})",
            crate::pyre::EOS
        ))
    })
}

fn re_no_indent() -> &'static Pattern {
    static RE: OnceLock<Pattern> = OnceLock::new();
    RE.get_or_init(|| Pattern::new(r"^[ ]{0,3}[^ :]"))
}

/// `DefListProcessor.test`.
pub fn test(block: &str) -> bool {
    re_definition().is_match(block)
}

/// `DefListProcessor.run`.
pub fn run(md: &mut Md, parent: ElementId, blocks: &mut Vec<String>) -> bool {
    let raw_block = blocks.remove(0);
    let Some(m) = re_definition().search(&raw_block) else {
        blocks.insert(0, raw_block);
        return false;
    };
    let mut terms: Vec<String> = raw_block[..m.start()]
        .split('\n')
        .map(pystr::strip)
        .filter(|t| !t.is_empty())
        .map(|t| t.to_string())
        .collect();
    let block = &raw_block[m.end()..];
    let (definition, the_rest) = if re_no_indent().match_str(block).is_some() {
        (block.to_string(), None)
    } else {
        let (d, rest) = blockprocessors::detab(block, md.tab_length);
        (d, Some(rest))
    };
    let marker = m.group(&raw_block, 2).unwrap_or("");
    let definition = if definition.is_empty() {
        marker.to_string()
    } else {
        format!("{marker}\n{definition}")
    };

    let mut sibling = md.arena.last_child(parent);
    if terms.is_empty() && sibling.is_none() {
        // Not a definition item: most likely a paragraph that starts with a
        // colon at the beginning of a document or list.
        blocks.insert(0, raw_block);
        return false;
    }
    let mut state = "list";
    match sibling.filter(|s| md.arena.tag(*s) == "p") {
        Some(p) if terms.is_empty() => {
            // The previous paragraph contains the terms.
            state = "looselist";
            terms = md
                .arena
                .text(p)
                .unwrap_or("")
                .split('\n')
                .map(|t| t.to_string())
                .collect();
            md.arena.remove(parent, p);
            sibling = md.arena.last_child(parent);
        }
        _ => {}
    }

    let dl = match sibling.filter(|s| md.arena.tag(*s) == "dl") {
        Some(dl) => {
            // Another item on an existing list.
            if terms.is_empty() && md.arena.len(dl) > 0 {
                let last = md.arena.last_child(dl).expect("non-empty");
                if md.arena.tag(last) == "dd" && md.arena.len(last) > 0 {
                    state = "looselist";
                }
            }
            dl
        }
        None => md.arena.sub_element(parent, "dl"),
    };
    for term in terms {
        let dt = md.arena.sub_element(dl, "dt");
        md.arena.set_text(dt, term);
    }
    md.state.set_state(state);
    let dd = md.arena.sub_element(dl, "dd");
    blockparser::parse_blocks(md, dd, vec![definition]);
    md.state.reset_state();

    if let Some(rest) = the_rest.filter(|r| !r.is_empty()) {
        blocks.insert(0, rest);
    }
    true
}
