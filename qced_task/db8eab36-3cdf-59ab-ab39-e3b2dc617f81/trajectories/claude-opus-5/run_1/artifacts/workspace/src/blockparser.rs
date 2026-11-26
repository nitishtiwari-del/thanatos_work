// Python Markdown
//
// A Rust implementation of John Gruber's Markdown, ported from Python-Markdown.
//
// Copyright 2007-2023 The Python Markdown Project (v. 1.7 and later)
// Copyright 2004, 2005, 2006 Yuri Takhteyev (v. 0.2-1.6b)
// Copyright 2004 Manfred Stienstra (the original version)
//
// License: BSD (see LICENSE.md for details).

//! Basic parsing of Markdown blocks.
//!
//! Mirrors `markdown.blockparser`. The parser does not concern itself with
//! inline elements such as `**bold**`, but rather just catches blocks, lists,
//! quotes and so on.

use crate::blockprocessors;
use crate::core::Md;
use crate::etree::ElementId;

/// Depth of `parse_blocks` recursion at which block quotes stop nesting.
///
/// Python checks `sys.getrecursionlimit()` against the current stack depth and
/// makes `BlockQuoteProcessor` decline a block once it comes within a hundred
/// frames of the limit. With the default limit of 1000 and the three frames
/// each nesting level costs, the original stops after 297 nested block quotes,
/// which this fixed budget reproduces without depending on the real stack.
const MAX_NESTING: usize = 298;

/// Track the current and nested state of the parser.
pub trait StateStack {
    fn set_state(&mut self, state: &str);
    fn reset_state(&mut self);
    fn is_state(&self, state: &str) -> bool;
}

impl StateStack for Vec<String> {
    fn set_state(&mut self, state: &str) {
        self.push(state.to_string());
    }

    fn reset_state(&mut self) {
        self.pop();
    }

    fn is_state(&self, state: &str) -> bool {
        self.last().map(|s| s == state).unwrap_or(false)
    }
}

/// Parse a Markdown document and return the root element.
pub fn parse_document(md: &mut Md, lines: &[String]) -> ElementId {
    let root = md.arena.element(&md.doc_tag.clone());
    parse_chunk(md, root, &lines.join("\n"));
    root
}

/// Parse a chunk of Markdown text and attach it to the given node.
pub fn parse_chunk(md: &mut Md, parent: ElementId, text: &str) {
    let blocks: Vec<String> = text.split("\n\n").map(|s| s.to_string()).collect();
    parse_blocks(md, parent, blocks);
}

/// Process blocks of Markdown text and attach them to the given node.
pub fn parse_blocks(md: &mut Md, parent: ElementId, blocks: Vec<String>) {
    let mut blocks = blocks;
    let processors = md.block_processors();
    md.depth += 1;
    while !blocks.is_empty() {
        for processor in processors.iter() {
            if blockprocessors::test(md, processor, parent, &blocks[0])
                && blockprocessors::run(md, processor, parent, &mut blocks)
            {
                break;
            }
        }
    }
    md.depth -= 1;
}

/// `true` when the parser is too deeply nested to recurse further.
pub fn nearing_recursion_limit(md: &Md) -> bool {
    md.depth >= MAX_NESTING
}
