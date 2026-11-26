//! The block parser: parses Markdown blocks into an element tree.
//!
//! A wrapper that stitches the various block processors together, looping
//! through them and building the tree.

use crate::core::Markdown;
use crate::registry::Registry;
use crate::tree::{NodeId, Tree};
use std::collections::VecDeque;

/// Track the current and nested state of the parser.
///
/// Each time a state is set it is appended to the list, and each time it is
/// reset the last one is removed, so nesting is handled by the list itself.
#[derive(Clone, Debug, PartialEq, Eq)]
pub enum State {
    List,
    LooseList,
    BlockQuote,
    Detabbed,
}

/// The state a block processor keeps between calls.
///
/// Python's processors hold this on the processor instance; here it lives on
/// the parser, keyed by processor kind, which avoids aliasing the tree while
/// a processor runs.
#[derive(Clone, Debug, Default)]
pub struct ProcState {
    /// `HRProcessor` saves its match so `run` can use it.
    pub hr_match: Option<(usize, usize)>,
    /// `OListProcessor.STARTSWITH`.
    pub startswith: String,
    /// `TableProcessor` keeps its border check and separator row.
    pub table_border: Option<u8>,
    pub table_separator: Vec<String>,
    /// `AdmonitionProcessor`'s pending sibling and indent.
    pub admonition_sibling: Option<NodeId>,
    pub admonition_indent: usize,
}

/// The kinds of block processor which can be registered.
#[derive(Clone, Debug, PartialEq, Eq, Default)]
pub enum BlockKind {
    #[default]
    None,
    Empty,
    ListIndent,
    DefListIndent,
    Code,
    HashHeader,
    SetextHeader,
    Hr,
    OList,
    SaneOList,
    UList,
    SaneUList,
    BlockQuote,
    Reference,
    Paragraph,
    Abbr,
    Admonition,
    DefList,
    Table,
    Footnote,
    MarkdownInHtml,
}

/// Parse Markdown blocks into an element tree.
pub struct BlockParser<'md> {
    pub md: &'md mut Markdown,
    /// The state stack: the last entry is the current state.
    pub state: Vec<State>,
    /// Block processors, sorted by priority, mapped to their kind.
    pub blockprocessors: Registry<BlockKind>,
    /// Per-processor state, shared with the processors that need it.
    pub proc: ProcState,
}

impl<'md> BlockParser<'md> {
    pub fn new(md: &'md mut Markdown) -> Self {
        BlockParser {
            md,
            state: Vec::new(),
            blockprocessors: Registry::new(),
            proc: ProcState::default(),
        }
    }

    pub fn is_state(&self, state: State) -> bool {
        self.state.last() == Some(&state)
    }

    pub fn set_state(&mut self, state: State) {
        self.state.push(state);
    }

    pub fn reset_state(&mut self) {
        self.state.pop();
    }

    /// Parse a Markdown document, returning the root element of the tree.
    pub fn parse_document(&mut self, lines: &[String]) -> (Tree, NodeId) {
        let mut tree = Tree::new();
        let root = tree.create(self.md.doc_tag);
        self.parse_chunk(&mut tree, root, &lines.join("\n"));
        (tree, root)
    }

    /// Parse a chunk of Markdown text and attach it to the given node.
    pub fn parse_chunk(&mut self, tree: &mut Tree, parent: NodeId, text: &str) {
        let blocks: VecDeque<String> = text.split("\n\n").map(|s| s.to_string()).collect();
        self.parse_blocks(tree, parent, blocks);
    }

    /// Process blocks of Markdown text and attach them to the given node.
    pub fn parse_blocks(&mut self, tree: &mut Tree, parent: NodeId, mut blocks: VecDeque<String>) {
        while let Some(block) = blocks.front().cloned() {
            let count = self.blockprocessors.len();
            let mut handled = false;
            for index in 0..count {
                let Some(kind) = self.blockprocessors.get_by_index(index).cloned() else {
                    continue;
                };
                if crate::blockprocessors::test(self, tree, kind.clone(), parent, &block) {
                    let result =
                        crate::blockprocessors::run(self, tree, kind, parent, &mut blocks);
                    // `run` returns `True` or nothing on success and `False`
                    // to continue with the next processor.
                    if result != Some(false) {
                        handled = true;
                        break;
                    }
                }
            }
            if !handled {
                // No processor accepted the block. The paragraph processor
                // always accepts, so this cannot happen in practice; drop the
                // block rather than loop forever.
                blocks.pop_front();
            }
        }
    }
}
