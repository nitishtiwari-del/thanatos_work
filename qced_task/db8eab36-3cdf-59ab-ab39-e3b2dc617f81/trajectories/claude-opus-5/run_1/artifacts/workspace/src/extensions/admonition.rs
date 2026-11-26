// Admonition extension for Python-Markdown
// ========================================
//
// Original code Copyright Tiago Serafim (https://www.tiagoserafim.com/).
//
// All changes Copyright The Python Markdown Project
//
// License: BSD (https://opensource.org/licenses/bsd-license.php)

//! rST-style admonitions.
//!
//! Mirrors `markdown.extensions.admonition`.

use std::sync::OnceLock;

use crate::blockparser;
use crate::blockprocessors::{self, BlockProc};
use crate::core::Md;
use crate::etree::ElementId;
use crate::extensions::RegisteredExt;
use crate::pyre::{Pattern, EOS, W};
use crate::pystr;

const CLASSNAME: &str = "admonition";
const CLASSNAME_TITLE: &str = "admonition-title";

/// Register the processor.
pub fn extend(md: &mut Md) {
    md.register_extension(RegisteredExt::Admonition);
    md.blockprocessors
        .register(BlockProc::Admonition, "admonition", 105.0);
}

fn re_admonition() -> &'static Pattern {
    static RE: OnceLock<Pattern> = OnceLock::new();
    RE.get_or_init(|| {
        Pattern::new(&format!(
            r#"(?:^|\n)!!! ?([{W}\-]+(?: +[{W}\-]+)*)(?: +"(.*?)")? *(?:\n|{EOS})"#
        ))
    })
}

fn re_spaces() -> &'static Pattern {
    static RE: OnceLock<Pattern> = OnceLock::new();
    RE.get_or_init(|| Pattern::new("  +"))
}

/// Get the sibling admonition a block of content belongs to.
///
/// Returns the sibling, the content and whatever follows it.
fn parse_content(
    md: &mut Md,
    parent: ElementId,
    block: &str,
) -> (Option<ElementId>, String, String) {
    let old_block = block.to_string();
    let mut block = block.to_string();
    let mut the_rest = String::new();

    // The block was already acquired by `test`.
    if let Some(sibling) = md.ps.admonition_sibling.take() {
        let (b, rest) = blockprocessors::detab(&block, md.ps.admonition_indent);
        md.ps.admonition_indent = 0;
        return (Some(sibling), b, rest);
    }

    let mut sibling = md.arena.last_child(parent);
    let is_admonition = sibling.is_some_and(|s| {
        md.arena.tag(s) == "div" && md.arena.get(s, "class").unwrap_or("").contains(CLASSNAME)
    });
    if !is_admonition {
        return (None, block, the_rest);
    }

    // If the last child is a list and the content is sufficiently indented to
    // be under it, then the content's sibling is in the list.
    let mut last_child = sibling.and_then(|s| md.arena.last_child(s));
    let mut indent = 0usize;
    while let Some(lc) = last_child {
        let deep = block.starts_with(&" ".repeat(md.tab_length * 2));
        if sibling.is_some() && deep && matches!(md.arena.tag(lc), "ul" | "ol" | "dl") {
            // An `li` or `dt` is expected, along with its last child.
            sibling = md.arena.last_child(lc);
            last_child = sibling.and_then(|s| md.arena.last_child(s));
            // Context has been lost, so the text's indentation level is
            // adjusted so it is evaluated correctly under the list.
            block = block[md.tab_length..].to_string();
            indent += md.tab_length;
        } else {
            last_child = None;
        }
    }

    if !block.starts_with(&" ".repeat(md.tab_length)) {
        sibling = None;
    }

    if let Some(s) = sibling {
        indent += md.tab_length;
        let (b, rest) = blockprocessors::detab(&old_block, indent);
        block = b;
        the_rest = rest;
        md.ps.admonition_sibling = Some(s);
        md.ps.admonition_indent = indent;
    }

    (sibling, block, the_rest)
}

/// `AdmonitionProcessor.test`.
pub fn test(md: &mut Md, parent: ElementId, block: &str) -> bool {
    if re_admonition().is_match(block) {
        return true;
    }
    parse_content(md, parent, block).0.is_some()
}

/// `AdmonitionProcessor.run`.
pub fn run(md: &mut Md, parent: ElementId, blocks: &mut Vec<String>) {
    let block = blocks.remove(0);
    let m = re_admonition().search(&block);

    let div;
    let the_rest;
    match &m {
        Some(m) => {
            if m.start() > 0 {
                blockparser::parse_blocks(md, parent, vec![block[..m.start()].to_string()]);
            }
            // Remove the first line.
            let (content, rest) = blockprocessors::detab(&block[m.end()..], md.tab_length);
            the_rest = rest;
            let (class, title) = class_and_title(&block, m);
            div = md.arena.sub_element(parent, "div");
            md.arena.set(div, "class", format!("{CLASSNAME} {class}"));
            if let Some(title) = title {
                let p = md.arena.sub_element(div, "p");
                md.arena.set_text(p, title);
                md.arena.set(p, "class", CLASSNAME_TITLE);
            }
            blockparser::parse_chunk(md, div, &content);
        }
        None => {
            let (sibling, content, rest) = parse_content(md, parent, &block);
            the_rest = rest;
            let Some(sibling) = sibling else {
                return;
            };
            // The sibling is a list item, whose content should be wrapped in a `p`.
            if matches!(md.arena.tag(sibling), "li" | "dd")
                && md.arena.text(sibling).is_some_and(|t| !t.is_empty())
            {
                let text = md.arena.text(sibling).unwrap_or("").to_string();
                md.arena.set_text(sibling, "");
                let p = md.arena.sub_element(sibling, "p");
                md.arena.set_text(p, text);
            }
            div = sibling;
            blockparser::parse_chunk(md, div, &content);
        }
    }

    if !the_rest.is_empty() {
        // The block contained unindented lines after the first indented line.
        blocks.insert(0, the_rest);
    }
}

fn class_and_title(block: &str, m: &crate::pyre::Match) -> (String, Option<String>) {
    let class = m.group(block, 1).unwrap_or("").to_lowercase();
    let class = re_spaces().replace_all_str(&class, " ");
    let title = match m.group(block, 2) {
        // No title was provided, so use the capitalized class name.
        None => Some(pystr::capitalize(class.split(' ').next().unwrap_or(""))),
        // An explicit blank title should not be rendered.
        Some("") => None,
        Some(t) => Some(t.to_string()),
    };
    (class, title)
}
