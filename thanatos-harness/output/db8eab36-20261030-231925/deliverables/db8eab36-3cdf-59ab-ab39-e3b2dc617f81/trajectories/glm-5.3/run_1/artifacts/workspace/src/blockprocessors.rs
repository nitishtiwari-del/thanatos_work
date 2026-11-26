//! A block processor parses blocks of text and adds new elements to the tree.
//!
//! Blocks of text, separated from other text by blank lines, may have a
//! different syntax and produce a differently structured tree than other
//! Markdown.

use crate::blockparser::{BlockKind, BlockParser, State};
use crate::tree::{NodeId, Tree};
use fancy_regex::{Captures, Regex};
use std::collections::VecDeque;
use std::sync::OnceLock;

/// Build the default set of block processors used by Markdown.
pub fn build_block_parser(md: &mut crate::core::Markdown) {
    md.block_processors
        .register(BlockKind::Empty, "empty", 100.0);
    md.block_processors
        .register(BlockKind::ListIndent, "indent", 90.0);
    md.block_processors.register(BlockKind::Code, "code", 80.0);
    md.block_processors
        .register(BlockKind::HashHeader, "hashheader", 70.0);
    md.block_processors
        .register(BlockKind::SetextHeader, "setextheader", 60.0);
    md.block_processors.register(BlockKind::Hr, "hr", 50.0);
    md.block_processors.register(BlockKind::OList, "olist", 40.0);
    md.block_processors.register(BlockKind::UList, "ulist", 30.0);
    md.block_processors
        .register(BlockKind::BlockQuote, "quote", 20.0);
    md.block_processors
        .register(BlockKind::Reference, "reference", 15.0);
    md.block_processors
        .register(BlockKind::Paragraph, "paragraph", 10.0);
}

/// `BlockProcessor.detab`: remove a tab from the front of each line of text.
///
/// Stops at the first line which is not indented by `length` and is not blank,
/// returning the processed text and the remainder.
pub fn detab(text: &str, length: usize) -> (String, String) {
    let lines: Vec<&str> = text.split('\n').collect();
    let mut newtext: Vec<String> = Vec::new();
    for line in &lines {
        if line.starts_with(&" ".repeat(length)) {
            newtext.push(line[length..].to_string());
        } else if line.trim().is_empty() {
            newtext.push(String::new());
        } else {
            break;
        }
    }
    (
        newtext.join("\n"),
        lines[newtext.len()..].join("\n"),
    )
}

/// `BlockProcessor.looseDetab`: remove a tab from the front of lines, allowing
/// dedented lines.
pub fn loose_detab(text: &str, tab_length: usize, level: usize) -> String {
    let prefix = " ".repeat(tab_length * level);
    let lines: Vec<String> = text
        .split('\n')
        .map(|line| {
            if line.starts_with(&prefix) {
                line[tab_length * level..].to_string()
            } else {
                line.to_string()
            }
        })
        .collect();
    lines.join("\n")
}

fn last_child(tree: &Tree, parent: NodeId) -> Option<NodeId> {
    tree.last_child(parent)
}

/// A shortcut to a lazily compiled `fancy_regex`.
macro_rules! regex {
    ($name:ident, $pattern:expr) => {
        fn $name() -> &'static Regex {
            static RE: OnceLock<Regex> = OnceLock::new();
            RE.get_or_init(|| crate::pytext::py_compile($pattern))
        }
    };
}

regex!(
    hash_header_re,
    r"(?:^|\n)(?P<level>#{1,6})(?P<header>(?:\\.|[^\\])*?)#*(?:\n|$)"
);
regex!(
    setext_header_re,
    r"(?m)^.*?\n(?:=+|-+)[ ]*(\n|$)"
);
regex!(
    hr_re,
    r"(?m)^[ ]{0,3}(?=(?P<atomicgroup>(-+[ ]{0,2}){3,}|(_+[ ]{0,2}){3,}|(\*+[ ]{0,2}){3,}))(?P=atomicgroup)[ ]*$"
);
regex!(
    blockquote_re,
    r"(^|\n)[ ]{0,3}>[ ]?(.*)"
);
regex!(
    reference_re,
    r#"(?m)^[ ]{0,3}\[([^\[\]]*)\]:[ ]*(?:\n[ ]*)?([^\s]+)[ ]*(?:\n[ ]*)?((["'])(.*)\4[ ]*|\((.*)\)[ ]*)?$"#
);
regex!(
    abbr_re,
    r"(?m)^[*]\[(?P<abbr>[^\\]*?)\][ ]?:[ ]*\n?[ ]*(?P<title>.*)$"
);
regex!(
    admonition_re,
    r#"(?:^|\n)!!! ?([\w\-]+(?: +[\w\-]+)*)(?: +\"(.*?)\")? *(?:\n|$)"#
);
regex!(def_list_re, r"(^|\n)[ ]{0,3}:[ ]{1,3}(.*?)(\n|$)");
regex!(def_list_no_indent_re, r"^[ ]{0,3}[^ :]");
regex!(footnote_re, r"(?m)^[ ]{0,3}\[\^([^\]]*)\]:[ ]*(.*)$");

/// `fenced_code`'s `FENCED_BLOCK_RE`.
pub fn fenced_block_re() -> &'static Regex {
    static RE: OnceLock<Regex> = OnceLock::new();
    RE.get_or_init(|| {
        crate::pytext::py_compile(
            r#"(?xm)(?P<fence>^(?:~{3,}|`{3,}))[ ]*                          # opening fence
            ((\{(?P<attrs>[^\n]*)\})|                                # (optional {attrs} or
            (\.?(?P<lang>[\w#.+-]*)[ ]*)?                            # optional (.)lang
            (hl_lines=(?P<quot>"|')(?P<hl_lines>.*?)(?P=quot)[ ]*)?) # optional hl_lines)
            \n                                                       # newline (end of opening fence)
            (?P<code>.*?)(?<=\n)                                     # the code block
            (?P=fence)[ ]*$                                          # closing fence"#,
        )
    })
}

/// The ordered list item regex, parameterized by tab length.
fn olist_re(tab_length: usize) -> Regex {
    crate::pytext::py_compile(&format!(r"^[ ]{{0,{}}}\d+\.[ ]+(.*)", tab_length - 1))
}

fn olist_child_re(tab_length: usize) -> Regex {
    crate::pytext::py_compile(&format!(r"^[ ]{{0,{}}}((\d+.)|[*+-])[ ]+(.*)", tab_length - 1))
}

fn olist_indent_re(tab_length: usize) -> Regex {
    crate::pytext::py_compile(&format!(
        r"^[ ]{{{},{}}}((\d+.)|[*+-])[ ]+.*",
        tab_length,
        tab_length * 2 - 1
    ))
}

fn ulist_re(tab_length: usize) -> Regex {
    crate::pytext::py_compile(&format!(r"^[ ]{{0,{}}}[*+-][ ]+(.*)", tab_length - 1))
}

/// Test whether a block matches a processor.
pub fn test(parser: &mut BlockParser, tree: &Tree, kind: BlockKind, parent: NodeId, block: &str) -> bool {
    let tab_length = parser.md.tab_length;
    match kind {
        BlockKind::Empty => block.is_empty() || block.starts_with('\n'),
        BlockKind::ListIndent | BlockKind::DefListIndent => {
            let item_types: &[&str] = if kind == BlockKind::ListIndent {
                &["li"]
            } else {
                &["dd", "li"]
            };
            let list_types: &[&str] = if kind == BlockKind::ListIndent {
                &["ul", "ol"]
            } else {
                &["dl", "ol", "ul"]
            };
            let parent_tag = &tree.nodes[parent].tag;
            let mut last_is_list = false;
            if let Some(last) = last_child(tree, parent) {
                last_is_list = list_types.contains(&tree.nodes[last].tag.as_str());
            }
            block.starts_with(&" ".repeat(tab_length))
                && !parser.is_state(State::Detabbed)
                && (item_types.contains(&parent_tag.as_str()) || last_is_list)
        }
        BlockKind::Code => block.starts_with(&" ".repeat(tab_length)),
        BlockKind::HashHeader => hash_header_re().is_match(block).unwrap_or(false),
        BlockKind::SetextHeader => setext_header_re()
            .find_from_pos(block, 0)
            .map(|m| m.is_some())
            .unwrap_or(false),
        BlockKind::Hr => match hr_re().find(block) {
            Ok(Some(m)) => {
                let span = (m.start(), m.end());
                parser.proc.hr_match = Some(span);
                true
            }
            _ => false,
        },
        BlockKind::OList | BlockKind::SaneOList => {
            olist_re(tab_length).find_from_pos(block, 0).is_ok_and(|m| m.is_some())
        }
        BlockKind::UList | BlockKind::SaneUList => {
            ulist_re(tab_length).find_from_pos(block, 0).is_ok_and(|m| m.is_some())
        }
        BlockKind::BlockQuote => {
            blockquote_re().is_match(block).unwrap_or(false) && !parser.md.nearing_recursion_limit()
        }
        BlockKind::Reference | BlockKind::Footnote | BlockKind::Abbr => true,
        BlockKind::Paragraph | BlockKind::MarkdownInHtml => true,
        BlockKind::Admonition => {
            if admonition_re().is_match(block).unwrap_or(false) {
                true
            } else {
                admonition_parse_content(parser, tree, parent, block).0.is_some()
            }
        }
        BlockKind::DefList => def_list_re().is_match(block).unwrap_or(false),
        BlockKind::Table => table_test(parser, block),
        BlockKind::None => false,
    }
}

/// Run a processor on the current block.
///
/// Returns `Some(false)` where the original returns `False` to signal that the
/// block should be offered to the next processor.
#[allow(clippy::too_many_lines)]
pub fn run(
    parser: &mut BlockParser,
    tree: &mut Tree,
    kind: BlockKind,
    parent: NodeId,
    blocks: &mut VecDeque<String>,
) -> Option<bool> {
    match kind {
        BlockKind::Empty => run_empty(parser, tree, parent, blocks),
        BlockKind::ListIndent => run_list_indent(parser, tree, parent, blocks, &["li"], &["ul", "ol"], BlockKind::Code),
        BlockKind::DefListIndent => run_list_indent(parser, tree, parent, blocks, &["dd", "li"], &["dl", "ol", "ul"], BlockKind::DefList),
        BlockKind::Code => run_code(parser, tree, parent, blocks),
        BlockKind::HashHeader => run_hash_header(parser, tree, parent, blocks),
        BlockKind::SetextHeader => run_setext_header(parser, tree, parent, blocks),
        BlockKind::Hr => run_hr(parser, tree, parent, blocks),
        BlockKind::OList | BlockKind::SaneOList => {
            run_list(parser, tree, kind, parent, blocks)
        }
        BlockKind::UList | BlockKind::SaneUList => {
            run_list(parser, tree, kind, parent, blocks)
        }
        BlockKind::BlockQuote => run_blockquote(parser, tree, parent, blocks),
        BlockKind::Reference => run_reference(parser, tree, parent, blocks),
        BlockKind::Paragraph => run_paragraph(parser, tree, parent, blocks),
        BlockKind::Abbr => run_abbr(parser, tree, parent, blocks),
        BlockKind::Admonition => run_admonition(parser, tree, parent, blocks),
        BlockKind::DefList => run_def_list(parser, tree, parent, blocks),
        BlockKind::Table => run_table(parser, tree, parent, blocks),
        BlockKind::Footnote => run_footnote(parser, tree, parent, blocks),
        BlockKind::MarkdownInHtml => run_md_in_html(parser, tree, parent, blocks),
        BlockKind::None => Some(false),
    }
}

fn run_empty(
    parser: &mut BlockParser,
    tree: &mut Tree,
    parent: NodeId,
    blocks: &mut VecDeque<String>,
) -> Option<bool> {
    let block = blocks.pop_front()?;
    let mut filler = "\n\n".to_string();
    if !block.is_empty() {
        // Starts with an empty line: only replace a single line and keep the rest.
        filler = "\n".to_string();
        let the_rest = &block[1..];
        if !the_rest.is_empty() {
            blocks.push_front(the_rest.to_string());
        }
    }
    if let Some(sibling) = last_child(tree, parent) {
        if tree.nodes[sibling].tag == "pre" && tree.nodes[sibling].children.len() == 1 {
            let code = tree.nodes[sibling].children[0];
            if tree.nodes[code].tag == "code" {
                // Last block is a code block: append to preserve whitespace.
                let text = tree.text_or(code);
                tree.set_atomic_text(code, format!("{text}{filler}"));
            }
        }
    }
    None
}

fn run_code(
    parser: &mut BlockParser,
    tree: &mut Tree,
    parent: NodeId,
    blocks: &mut VecDeque<String>,
) -> Option<bool> {
    let sibling = last_child(tree, parent);
    let block = blocks.pop_front()?;
    let mut the_rest = String::new();
    if let Some(sibling) = sibling {
        if tree.nodes[sibling].tag == "pre" && tree.nodes[sibling].children.len() == 1 {
            let code = tree.nodes[sibling].children[0];
            if tree.nodes[code].tag == "code" {
                // The previous block was a code block. Blank lines do not
                // start new code blocks, so append this block to it.
                let (block, rest) = detab(&block, parser.md.tab_length);
                the_rest = rest;
                let text = tree.text_or(code);
                tree.set_atomic_text(
                    code,
                    format!("{}\n{}\n", text, crate::util::code_escape(block.trim_end())),
                );
            } else {
                new_code_block(parser, tree, parent, &block, &mut the_rest);
            }
        } else {
            new_code_block(parser, tree, parent, &block, &mut the_rest);
        }
    } else {
        new_code_block(parser, tree, parent, &block, &mut the_rest);
    }
    if !the_rest.is_empty() {
        // Unindented lines after the first indented line: parse them later.
        blocks.push_front(the_rest);
    }
    None
}

fn new_code_block(
    parser: &mut BlockParser,
    tree: &mut Tree,
    parent: NodeId,
    block: &str,
    the_rest: &mut String,
) {
    let pre = tree.subelement(parent, "pre");
    let code = tree.subelement(pre, "code");
    let (block, rest) = detab(block, parser.md.tab_length);
    *the_rest = rest;
    tree.set_atomic_text(code, format!("{}\n", crate::util::code_escape(block.trim_end())));
}

fn run_hash_header(
    parser: &mut BlockParser,
    tree: &mut Tree,
    parent: NodeId,
    blocks: &mut VecDeque<String>,
) -> Option<bool> {
    let block = blocks.pop_front()?;
    let Ok(Some(caps)) = hash_header_re().captures(&block) else {
        return None;
    };
    let m = caps.get(0).unwrap();
    let before = &block[..m.start()];
    let after = &block[m.end()..];
    if !before.is_empty() {
        parser.parse_blocks(tree, parent, VecDeque::from([before.to_string()]));
    }
    let level = caps.get(1).map(|g| g.as_str().len()).unwrap_or(0);
    let header = caps.get(2).map(|g| g.as_str()).unwrap_or_default();
    let h = tree.subelement(parent, &format!("h{level}"));
    tree.set_text(h, header.trim());
    if !after.is_empty() {
        let mut after = after.to_string();
        if parser.is_state(State::LooseList) {
            // A header as a child of a loose list with no blank line after it:
            // the following lines must be detabbed (see #1443).
            after = loose_detab(&after, parser.md.tab_length, 1);
        }
        blocks.push_front(after);
    }
    None
}

fn run_setext_header(
    parser: &mut BlockParser,
    tree: &mut Tree,
    parent: NodeId,
    blocks: &mut VecDeque<String>,
) -> Option<bool> {
    let block = blocks.pop_front()?;
    let lines: Vec<&str> = block.split('\n').collect();
    if lines.len() < 2 {
        return None;
    }
    // Determine level: `=` is 1 and `-` is 2.
    let level = if lines[1].starts_with('=') { 1 } else { 2 };
    let h = tree.subelement(parent, &format!("h{level}"));
    tree.set_text(h, lines[0].trim());
    if lines.len() > 2 {
        blocks.push_front(lines[2..].join("\n"));
    }
    None
}

fn run_hr(
    parser: &mut BlockParser,
    tree: &mut Tree,
    parent: NodeId,
    blocks: &mut VecDeque<String>,
) -> Option<bool> {
    let block = blocks.pop_front()?;
    let (start, end) = parser.proc.hr_match.unwrap_or((0, 0));
    // Lines in the block before the `hr`.
    let prelines = block[..start].trim_end_matches('\n');
    if !prelines.is_empty() {
        parser.parse_blocks(tree, parent, VecDeque::from([prelines.to_string()]));
    }
    tree.subelement(parent, "hr");
    // Lines after the `hr`.
    let postlines = block[end..].trim_start_matches('\n');
    if !postlines.is_empty() {
        blocks.push_front(postlines.to_string());
    }
    None
}

fn run_blockquote(
    parser: &mut BlockParser,
    tree: &mut Tree,
    parent: NodeId,
    blocks: &mut VecDeque<String>,
) -> Option<bool> {
    let block = blocks.pop_front()?;
    let mut block = block;
    let matched = blockquote_re().find(&block).ok().flatten();
    if let Some(m) = &matched {
        let before = &block[..m.start()];
        if !before.is_empty() {
            // Lines before the blockquote: parse them first.
            parser.parse_blocks(tree, parent, VecDeque::from([before.to_string()]));
        }
        // Remove `> ` from the beginning of each line.
        let cleaned: Vec<String> = block[m.start()..]
            .split('\n')
            .map(|line| blockquote_clean(line))
            .collect();
        block = cleaned.join("\n");
    }
    let quote = match last_child(tree, parent) {
        Some(sibling) if tree.nodes[sibling].tag == "blockquote" => sibling,
        _ => tree.subelement(parent, "blockquote"),
    };
    // Recursively parse the block with the blockquote as parent. The parser
    // state is changed so embedded blockquotes use `p` tags.
    parser.set_state(State::BlockQuote);
    parser.parse_chunk(tree, quote, &block);
    parser.reset_state();
    None
}

/// `BlockQuoteProcessor.clean`: remove `>` from the beginning of a line.
fn blockquote_clean(line: &str) -> String {
    if line.trim() == ">" {
        return String::new();
    }
    match blockquote_re().captures(line).ok().flatten() {
        Some(caps) => caps
            .get(2)
            .map(|g| g.as_str())
            .unwrap_or_default()
            .to_string(),
        None => line.to_string(),
    }
}

fn run_reference(
    parser: &mut BlockParser,
    tree: &mut Tree,
    parent: NodeId,
    blocks: &mut VecDeque<String>,
) -> Option<bool> {
    let _ = tree;
    let block = blocks.pop_front()?;
    let caps = reference_re().captures(&block).ok().flatten();
    let Some(caps) = caps else {
        blocks.push_front(block);
        return Some(false);
    };
    let end = caps.get(0).map(|m| m.end()).unwrap_or(0);
    let start = caps.get(0).map(|m| m.start()).unwrap_or(0);
    let id = caps
        .get(1)
        .map(|g| g.as_str())
        .unwrap_or_default()
        .trim()
        .to_lowercase();
    let link = caps
        .get(2)
        .map(|g| g.as_str())
        .unwrap_or_default()
        .trim_start_matches('<')
        .trim_end_matches('>')
        .to_string();
    let title = caps
        .get(5)
        .or_else(|| caps.get(6))
        .map(|g| g.as_str().to_string());
    parser.md.references.insert(id, (link, title));
    let after = &block[end..];
    if !after.trim().is_empty() {
        blocks.push_front(after.trim_start_matches('\n').to_string());
    }
    let before = &block[..start];
    if !before.trim().is_empty() {
        blocks.push_front(before.trim_end_matches('\n').to_string());
    }
    Some(true)
}

fn run_paragraph(
    parser: &mut BlockParser,
    tree: &mut Tree,
    parent: NodeId,
    blocks: &mut VecDeque<String>,
) -> Option<bool> {
    let block = blocks.pop_front()?;
    if !block.trim().is_empty() {
        if parser.is_state(State::List) {
            // The parent is a tight-list: append to a sibling's tail.
            match last_child(tree, parent) {
                Some(sibling) => {
                    let tail = tree.tail_or(sibling);
                    tree.set_tail(sibling, if tail.is_empty() {
                        format!("\n{block}")
                    } else {
                        format!("{tail}\n{block}")
                    });
                }
                None => {
                    let text = tree.text_or(parent);
                    if text.is_empty() {
                        tree.set_text(parent, block.trim_start());
                    } else {
                        tree.set_text(parent, format!("{text}\n{block}"));
                    }
                }
            }
        } else {
            let p = tree.subelement(parent, "p");
            tree.set_text(p, block.trim_start());
        }
    }
    None
}

/// `ListIndentProcessor.run`: process the children of list items.
///
/// For example:
///
/// ```text
/// * a list item
///     process this part
///
///     or this part
/// ```
#[allow(clippy::too_many_arguments)]
fn run_list_indent(
    parser: &mut BlockParser,
    tree: &mut Tree,
    parent: NodeId,
    blocks: &mut VecDeque<String>,
    item_types: &[&str],
    list_types: &[&str],
    create_kind: BlockKind,
) -> Option<bool> {
    let block = blocks.pop_front()?;
    let (level, sibling) = get_level(parser, tree, parent, &block, item_types, list_types);
    let tab_length = parser.md.tab_length;
    let block = loose_detab(&block, tab_length, level);

    parser.set_state(State::Detabbed);
    let parent_tag = tree.nodes[parent].tag.clone();
    let parent_last = last_child(tree, parent);
    let parent_last_is_list = parent_last
        .map(|c| list_types.contains(&tree.nodes[c].tag.as_str()))
        .unwrap_or(false);
    if item_types.contains(&parent_tag.as_str()) {
        // It's possible that this parent has a `ul` or `ol` child list with a
        // member, in which case that should be the parent: this catches the
        // edge case of an indented list whose first member was parsed before
        // this point (see `OListProcessor`).
        if parent_last_is_list {
            parser.parse_blocks(
                tree,
                parent_last.unwrap(),
                VecDeque::from([block]),
            );
        } else {
            // The parent is already a `li`: just parse the child block.
            parser.parse_blocks(tree, parent, VecDeque::from([block]));
        }
    } else if item_types.contains(&tree.nodes[sibling].tag.as_str()) {
        // The sibling is a `li`: use it as the parent.
        parser.parse_blocks(tree, sibling, VecDeque::from([block]));
    } else if let Some(last) = tree.nodes[sibling].children.last().copied() {
        if item_types.contains(&tree.nodes[last].tag.as_str()) {
            // The parent is a list (`ol`, `ul` or `dl`) which has children:
            // assume the last child is the parent of this block.
            if !tree.text_or(last).is_empty() {
                // The parent `li` has text, which needs to be moved to a `p`,
                // inserted at the beginning of the list in the event that
                // other children already exist, i.e. a nested sub-list.
                let p = tree.create("p");
                let text = tree.text_or(last);
                tree.set_text(p, text);
                tree.set_text(last, "");
                tree.insert(last, 0, p);
            }
            parser.parse_chunk(tree, last, &block);
        } else {
            create_item(parser, tree, create_kind, sibling, block);
        }
    } else {
        create_item(parser, tree, create_kind, sibling, block);
    }
    parser.reset_state();
    None
}

/// Create a new `li` (or `dd`, for definition lists) and parse the block with it
/// as the parent.
fn create_item(
    parser: &mut BlockParser,
    tree: &mut Tree,
    create_kind: BlockKind,
    parent: NodeId,
    block: String,
) {
    let tag = if create_kind == BlockKind::DefList {
        "dd"
    } else {
        "li"
    };
    let item = tree.subelement(parent, tag);
    parser.parse_blocks(tree, item, VecDeque::from([block]));
}

/// `ListIndentProcessor.get_level`: get the level of indentation.
fn get_level(
    parser: &mut BlockParser,
    tree: &Tree,
    parent: NodeId,
    block: &str,
    item_types: &[&str],
    list_types: &[&str],
) -> (usize, NodeId) {
    let tab_length = parser.md.tab_length;
    let mut parent = parent;
    let indent_level = count_indent(block, tab_length);
    let mut level = if parser.is_state(State::List) {
        // We're in a tight-list, so we are already at the correct parent.
        1
    } else {
        // We're in a loose-list, so we need to find the parent.
        0
    };
    // Step through the children of the tree to find the matching indent level.
    while indent_level > level {
        let child = last_child(tree, parent);
        match child {
            Some(child)
                if list_types.contains(&tree.nodes[child].tag.as_str())
                    || item_types.contains(&tree.nodes[child].tag.as_str()) =>
            {
                if list_types.contains(&tree.nodes[child].tag.as_str()) {
                    level += 1;
                }
                parent = child;
            }
            _ => {
                // No more child levels: if we're short of `indent_level`, we
                // have a code block, so stop here.
                break;
            }
        }
    }
    (level, parent)
}

/// The number of tab lengths the block starts with.
fn count_indent(block: &str, tab_length: usize) -> usize {
    let spaces = block.len() - block.trim_start_matches(' ').len();
    spaces / tab_length
}

/// `OListProcessor.run` / `UListProcessor.run`.
#[allow(clippy::too_many_lines)]
fn run_list(
    parser: &mut BlockParser,
    tree: &mut Tree,
    kind: BlockKind,
    parent: NodeId,
    blocks: &mut VecDeque<String>,
) -> Option<bool> {
    let tab_length = parser.md.tab_length;
    let block = blocks.pop_front()?;
    let (tag, lazy_ol, sibling_tags): (&str, bool, Vec<&str>) = match kind {
        BlockKind::SaneOList => ("ol", false, vec!["ol"]),
        BlockKind::SaneUList => ("ul", false, vec!["ul"]),
        BlockKind::OList => ("ol", true, vec!["ol", "ul"]),
        _ => ("ul", true, vec!["ol", "ul"]),
    };
    // Check for multiple items in one block.
    let items = get_items(parser, kind, &block);
    let sibling = last_child(tree, parent);

    let is_sibling_list = sibling
        .map(|s| sibling_tags.contains(&tree.nodes[s].tag.as_str()))
        .unwrap_or(false);
    let parent_is_list = tree.nodes[parent].tag == "ol" || tree.nodes[parent].tag == "ul";

    let lst = if is_sibling_list {
        // Previous block was a list item, so set that as the parent and make
        // sure the previous item is in a `p`.
        let sibling = sibling.unwrap();
        let last = *tree
            .nodes
            .get(sibling)
            .and_then(|n| n.children.last())
            .unwrap_or(&sibling);
        let text = tree.text_or(last);
        if !text.is_empty() {
            // Other children may exist, so the `p` has to be inserted first.
            let p = tree.create("p");
            tree.set_text(p, text);
            tree.set_text(last, "");
            tree.insert(last, 0, p);
        }
        // If the last item has a tail, the tail needs to be put in a `p`. This
        // likely only happens when a header is not followed by a blank line.
        if let Some(lch) = last_child(tree, last) {
            let tail = tree.tail_or(lch);
            if !tail.is_empty() {
                let p = tree.subelement(last, "p");
                tree.set_text(p, tail.trim_start());
                tree.set_tail(lch, "");
            }
        }
        sibling
    } else if parent_is_list {
        // This catches the edge case of a multi-item indented list whose first
        // item is in a blank parent-list item (see `ListIndentProcessor`).
        parent
    } else {
        // This is a new list, so create the parent with the appropriate tag.
        let l = tree.subelement(parent, tag);
        if !lazy_ol && parser.proc.startswith != "1" {
            let startswith = parser.proc.startswith.clone();
            tree.set_attr(l, "start", &startswith);
        }
        l
    };

    parser.set_state(State::List);
    // Loop through the items in the block, recursively parsing each with the
    // appropriate parent.
    for item in items {
        if item.starts_with(&" ".repeat(tab_length)) {
            // Item is indented: parse with the last item as the parent.
            let last = *tree
                .nodes
                .get(lst)
                .and_then(|n| n.children.last())
                .unwrap_or(&lst);
            parser.parse_blocks(tree, last, VecDeque::from([item]));
        } else {
            // New item: create a `li` and parse with it as the parent.
            let li = tree.subelement(lst, "li");
            parser.parse_blocks(tree, li, VecDeque::from([item]));
        }
    }
    parser.reset_state();
    None
}

/// `OListProcessor.get_items`: break a block into list items.
fn get_items(parser: &mut BlockParser, kind: BlockKind, block: &str) -> Vec<String> {
    let tab_length = parser.md.tab_length;
    let child_re = match kind {
        BlockKind::SaneOList => sane_olist_child_re(tab_length),
        BlockKind::SaneUList => sane_ulist_child_re(tab_length),
        _ => olist_child_re(tab_length),
    };
    let indent_re = olist_indent_re(tab_length);
    let mut items: Vec<String> = Vec::new();
    for line in block.split('\n') {
        if let Ok(Some(caps)) = child_re.captures_from_pos(line, 0) {
            // This is a new list item. Check the first item for the start index.
            if items.is_empty() && (kind == BlockKind::OList || kind == BlockKind::SaneOList) {
                // Detect the integer value of the first list item.
                let integer = caps.get(1).map(|g| g.as_str()).unwrap_or_default();
                let digits: String = integer.chars().take_while(|c| c.is_ascii_digit()).collect();
                parser.proc.startswith = digits;
            }
            // `group(3)` contains the contents of the item.
            items.push(
                caps.get(3)
                    .map(|g| g.as_str())
                    .unwrap_or_default()
                    .to_string(),
            );
        } else if indent_re.find_from_pos(line, 0).is_ok_and(|m| m.is_some()) {
            // This is an indented (possibly nested) item.
            if items
                .last()
                .map(|item| item.starts_with(&" ".repeat(tab_length)))
                .unwrap_or(false)
            {
                // Previous item was indented: append to that item.
                let last = items.pop().unwrap_or_default();
                items.push(format!("{last}\n{line}"));
            } else {
                items.push(line.to_string());
            }
        } else if let Some(last) = items.pop() {
            // Another line of the previous item: append to it.
            items.push(format!("{last}\n{line}"));
        }
    }
    items
}

fn sane_olist_child_re(tab_length: usize) -> Regex {
    crate::pytext::py_compile(&format!(r"^[ ]{{0,{}}}((\d+\.))[ ]+(.*)", tab_length - 1))
}

fn sane_ulist_child_re(tab_length: usize) -> Regex {
    crate::pytext::py_compile(&format!(r"^[ ]{{0,{}}}(([*+-]))[ ]+(.*)", tab_length - 1))
}

/// `TableProcessor.test`.
fn table_test(parser: &mut BlockParser, block: &str) -> bool {
    let rows: Vec<String> = block.split('\n').map(|row| row.trim_matches(' ').to_string()).collect();
    if rows.len() <= 1 {
        return false;
    }
    let header0 = &rows[0];
    let mut border: u8 = 0;
    if header0.starts_with('|') {
        border |= 1;
    }
    if end_border_re().find(header0).is_ok_and(|m| m.is_some()) {
        border |= 2;
    }
    let row = split_row(parser, Some(border), header0);
    let row0_len = row.len();
    let mut is_table = row0_len > 1;

    // Each row in a single column table needs at least one pipe.
    if !is_table && row0_len == 1 && border != 0 {
        for index in 1..rows.len() {
            is_table = rows[index].starts_with('|');
            if !is_table {
                is_table = end_border_re().find(&rows[index]).is_ok_and(|m| m.is_some());
            }
            if !is_table {
                break;
            }
        }
    }

    if is_table {
        let row = split_row(parser, Some(border), &rows[1]);
        let valid = row
            .iter()
            .all(|cell| cell.chars().all(|c| matches!(c, '|' | ':' | '-' | ' ')));
        is_table = row.len() == row0_len && valid;
        if is_table {
            parser.proc.table_separator = row;
        }
    }
    parser.proc.table_border = if is_table { Some(border) } else { None };
    is_table
}

regex!(table_code_pipes_re, r"(?:(\\\\)|(\\`+)|(`+)|(\\\|)|(\|))");
regex!(table_end_border_re, r"(?:(?<!\\)(?:\\\\)*\|$)");

fn end_border_re() -> &'static Regex {
    table_end_border_re()
}

/// `TableProcessor._split_row`.
fn split_row(parser: &BlockParser, border: Option<u8>, row: &str) -> Vec<String> {
    let mut row = row.to_string();
    if let Some(border) = border {
        if border != 0 {
            if row.starts_with('|') {
                row = row[1..].to_string();
            }
            if let Ok(Some(m)) = end_border_re().find(&row) {
                row = row[..m.start()].to_string();
            }
        }
    }
    split_row_cells(&row)
}

/// `TableProcessor._split`: split a row of text into a list of cells.
fn split_row_cells(row: &str) -> Vec<String> {
    let mut tics: Vec<usize> = Vec::new();
    let mut tic_points: Vec<(usize, usize, usize)> = Vec::new();
    let mut pipes: Vec<usize> = Vec::new();

    for caps in table_code_pipes_re().captures_iter(row).map(|r| r.unwrap()) {
        if let Some(group) = caps.get(2) {
            // `` \``+ ``: store the length of each tic group minus the escape.
            let group = group.as_str();
            tics.push(group.len() - 1);
            let start = caps.get(2).unwrap().start();
            let end = caps.get(2).unwrap().end();
            tic_points.push((start, end - 1, 1));
        } else if let Some(group) = caps.get(3) {
            // `` `+ ``
            let group = group.as_str();
            tics.push(group.len());
            let start = caps.get(3).unwrap().start();
            let end = caps.get(3).unwrap().end();
            tic_points.push((start, end - 1, 0));
        } else if caps.get(5).is_some() {
            pipes.push(caps.get(5).unwrap().start());
        }
    }

    // Pair up tics according to size if possible, subtracting the escape
    // length from the opening only.
    let mut tic_region: Vec<(usize, usize)> = Vec::new();
    let mut pos = 0;
    let tic_len = tics.len();
    while pos < tic_len {
        let tic_size = tics[pos].saturating_sub(tic_points[pos].2);
        if tic_size == 0 {
            pos += 1;
            continue;
        }
        match tics[pos + 1..].iter().position(|&t| t == tic_size) {
            Some(offset) => {
                let index = offset + 1;
                tic_region.push((tic_points[pos].0, tic_points[pos + index].1));
                pos += index + 1;
            }
            None => pos += 1,
        }
    }

    // Resolve pipes: check whether they are within a tic pair region.
    let mut good_pipes: Vec<usize> = Vec::new();
    for &pipe in &pipes {
        let mut throw_out = false;
        for &(start, end) in &tic_region {
            if pipe < start {
                // Pipe is not in a region.
                break;
            } else if start <= pipe && pipe <= end {
                // Pipe is within a code region: throw it out.
                throw_out = true;
                break;
            }
        }
        if !throw_out {
            good_pipes.push(pipe);
        }
    }

    // Split the row according to the table delimiters.
    let mut elements: Vec<String> = Vec::new();
    let mut pos = 0;
    for &pipe in &good_pipes {
        elements.push(row[pos..pipe].to_string());
        pos = pipe + 1;
    }
    elements.push(row[pos..].to_string());
    elements
}

/// `TableProcessor.run`.
fn run_table(
    parser: &mut BlockParser,
    tree: &mut Tree,
    parent: NodeId,
    blocks: &mut VecDeque<String>,
) -> Option<bool> {
    let block = blocks.pop_front()?;
    let lines: Vec<String> = block.split('\n').map(|s| s.to_string()).collect();
    let header = lines[0].trim_matches(' ').to_string();
    let rows: Vec<String> = if lines.len() < 3 {
        Vec::new()
    } else {
        lines[2..].to_vec()
    };

    // Get the alignment of the columns.
    let align: Vec<Option<&str>> = parser
        .proc
        .table_separator
        .iter()
        .map(|c| {
            let c = c.trim_matches(' ');
            if c.starts_with(':') && c.ends_with(':') {
                Some("center")
            } else if c.starts_with(':') {
                Some("left")
            } else if c.ends_with(':') {
                Some("right")
            } else {
                None
            }
        })
        .collect();

    // Build the table.
    let table = tree.subelement(parent, "table");
    let thead = tree.subelement(table, "thead");
    build_row(parser, tree, thead, &align, &header);
    let tbody = tree.subelement(table, "tbody");
    if rows.is_empty() {
        // Handle an empty table.
        let tr = tree.subelement(tbody, "tr");
        for _ in 0..align.len() {
            tree.subelement(tr, "td");
        }
    } else {
        for row in rows {
            build_row(parser, tree, tbody, &align, &row.trim_matches(' '));
        }
    }
    None
}

#[allow(clippy::too_many_lines)]
fn build_row(
    parser: &mut BlockParser,
    tree: &mut Tree,
    parent: NodeId,
    align: &[Option<&str>],
    row: &str,
) {
    let tr = tree.subelement(parent, "tr");
    let tag = if tree.nodes[parent].tag == "thead" {
        "th"
    } else {
        "td"
    };
    let cells = split_row(parser, parser.proc.table_border, row);
    for (i, a) in align.iter().enumerate() {
        let c = tree.subelement(tr, tag);
        let text = cells
            .get(i)
            .map(|cell| cell.trim_matches(' ').to_string())
            .unwrap_or_default();
        tree.set_text(c, text);
        if let Some(a) = a {
            if parser.md.ext.table_use_align_attribute {
                tree.set_attr(c, "align", a);
            } else {
                tree.set_attr(c, "style", &format!("text-align: {a};"));
            }
        }
    }
}

regex!(admonition_spaces_re, r"  +");

/// `AdmonitionProcessor.parse_content`: get the sibling admonition.
///
/// This can get tricky when dealing with lists.
fn admonition_parse_content(
    parser: &mut BlockParser,
    tree: &Tree,
    parent: NodeId,
    block: &str,
) -> (Option<NodeId>, String, String) {
    let tab_length = parser.md.tab_length;
    let old_block = block.to_string();

    // The block was already acquired via `test`.
    if let Some(sibling) = parser.proc.admonition_sibling {
        let indent = parser.proc.admonition_indent;
        let (block, rest) = detab(block, indent);
        parser.proc.admonition_sibling = None;
        parser.proc.admonition_indent = 0;
        return (Some(sibling), block, rest);
    }

    let mut block = block.to_string();
    let mut sibling = match last_child(tree, parent) {
        Some(sibling)
            if tree.nodes[sibling].tag == "div"
                && tree.get_attr_or(sibling, "class", "").contains("admonition") =>
        {
            Some(sibling)
        }
        _ => None,
    };
    if sibling.is_some() {
        // If the last child is a list and the content is sufficiently indented
        // to be under it, then the content's sibling is in the list.
        let mut child = sibling.and_then(|s| tree.last_child(s));
        let mut indent = 0;
        while let Some(last) = child {
            if block.starts_with(&" ".repeat(tab_length * 2))
                && matches!(tree.nodes[last].tag.as_str(), "ul" | "ol" | "dl")
            {
                // The expectation is that we'll find an `li` or `dt`; take its
                // last child as well.
                sibling = tree.last_child(last);
                child = sibling.and_then(|s| tree.last_child(s));
                // Context has been lost at this point, so the indentation level
                // must be adjusted for the text to be evaluated under the list.
                block = block[tab_length..].to_string();
                indent += tab_length;
            } else {
                child = None;
            }
        }
        if !block.starts_with(&" ".repeat(tab_length)) {
            sibling = None;
        }
        if let Some(sib) = sibling {
            indent += tab_length;
            let (block, rest) = detab(&old_block, indent);
            parser.proc.admonition_sibling = Some(sib);
            parser.proc.admonition_indent = indent;
            return (Some(sib), block, rest);
        }
    }
    (None, block, String::new())
}

/// `AdmonitionProcessor.get_class_and_title`.
fn admonition_class_and_title(m: &Captures<'_, str>) -> (String, Option<String>) {
    let klass = m
        .get(1)
        .map(|g| g.as_str())
        .unwrap_or_default()
        .to_lowercase();
    let klass = admonition_spaces_re().replace_all(&klass, " ").to_string();
    let title = match m.get(2) {
        None => {
            // No title was provided, so use the capitalized class name, e.g.
            // `!!! note` renders `<p class="admonition-title">Note</p>`.
            let first = klass.split(' ').next().unwrap_or_default().to_string();
            Some(crate::pytext::capitalize(&first))
        }
        Some(title) if title.as_str().is_empty() => {
            // An explicit blank title should not be rendered.
            None
        }
        Some(title) => Some(title.as_str().to_string()),
    };
    (klass, title)
}

/// `AdmonitionProcessor.run`.
fn run_admonition(
    parser: &mut BlockParser,
    tree: &mut Tree,
    parent: NodeId,
    blocks: &mut VecDeque<String>,
) -> Option<bool> {
    let block = blocks.pop_front()?;
    let m = admonition_re().captures(block.as_str()).ok().flatten();
    let tab_length = parser.md.tab_length;
    let (sibling, block, the_rest) = match &m {
        Some(caps) => {
            let m_start = caps.get(0).map(|g| g.start()).unwrap_or(0);
            let m_end = caps.get(0).map(|g| g.end()).unwrap_or(0);
            if m_start > 0 {
                let before = block[..m_start].to_string();
                parser.parse_blocks(tree, parent, VecDeque::from([before]));
            }
            let (block, rest) = detab(&block[m_end..], tab_length);
            (None, block, rest)
        }
        None => admonition_parse_content(parser, tree, parent, &block),
    };

    let div = match m {
        Some(m) => {
            let (klass, title) = admonition_class_and_title(&m);
            let div = tree.subelement(parent, "div");
            tree.set_attr(div, "class", &format!("admonition {klass}"));
            if let Some(title) = title {
                let p = tree.subelement(div, "p");
                tree.set_text(p, title);
                tree.set_attr(p, "class", "admonition-title");
            }
            div
        }
        None => {
            let div = sibling.expect("admonition without a sibling");
            // A list item's content should be wrapped in a `p`.
            let tag = tree.nodes[div].tag.clone();
            let text = tree.text_or(div);
            if (tag == "li" || tag == "dd") && !text.is_empty() {
                let p = tree.subelement(div, "p");
                tree.set_text(p, text);
                tree.set_text(div, "");
            }
            div
        }
    };
    parser.parse_chunk(tree, div, &block);
    if !the_rest.is_empty() {
        // Unindented lines after the first indented line: parse them later.
        blocks.push_front(the_rest);
    }
    None
}

/// `DefListProcessor.run`.
fn run_def_list(
    parser: &mut BlockParser,
    tree: &mut Tree,
    parent: NodeId,
    blocks: &mut VecDeque<String>,
) -> Option<bool> {
    let raw_block = blocks.pop_front()?;
    let m = match def_list_re().captures(&raw_block).ok().flatten() {
        Some(m) => m,
        None => {
            blocks.push_front(raw_block);
            return Some(false);
        }
    };
    let m_start = m.get(0).map(|g| g.start()).unwrap_or(0);
    let m_end = m.get(0).map(|g| g.end()).unwrap_or(0);
    let terms: Vec<String> = raw_block[..m_start]
        .split('\n')
        .map(|term| term.trim().to_string())
        .filter(|term| !term.is_empty())
        .collect();
    let block = &raw_block[m_end..];
    let no_indent = def_list_no_indent_re()
        .find_from_pos(block, 0)
        .is_ok_and(|m| m.is_some());
    let (d, the_rest) = if no_indent {
        (block.to_string(), None)
    } else {
        let (d, rest) = detab(block, parser.md.tab_length);
        (d, if rest.is_empty() { None } else { Some(rest) })
    };
    let definition = m.get(2).map(|g| g.as_str().to_string()).unwrap_or_default();
    let d = if !d.is_empty() {
        format!("{definition}\n{d}")
    } else {
        definition
    };
    let mut sibling = last_child(tree, parent);
    let mut state = State::List;
    if terms.is_empty() && sibling.is_none() {
        // Not a definition item: most likely a paragraph that starts with a
        // colon at the beginning of a document or list.
        blocks.push_front(raw_block);
        return Some(false);
    }
    let mut terms = terms;
    if terms.is_empty() && sibling.map(|s| tree.nodes[s].tag == "p").unwrap_or(false) {
        // The previous paragraph contains the terms.
        state = State::LooseList;
        let sibling_node = sibling.unwrap();
        let text = tree.text_or(sibling_node);
        terms = text.split('\n').map(|s| s.to_string()).collect();
        tree.remove(parent, sibling_node);
        sibling = last_child(tree, parent);
    }

    let dl = match sibling {
        Some(sibling) if tree.nodes[sibling].tag == "dl" => {
            // This is another item on an existing list.
            if terms.is_empty() && !tree.nodes[sibling].children.is_empty() {
                if let Some(last) = tree.last_child(sibling) {
                    if tree.nodes[last].tag == "dd" && !tree.nodes[last].children.is_empty() {
                        state = State::LooseList;
                    }
                }
            }
            sibling
        }
        _ => tree.subelement(parent, "dl"),
    };
    // Add the terms.
    for term in terms {
        let dt = tree.subelement(dl, "dt");
        tree.set_text(dt, term);
    }
    // Add the definition.
    parser.set_state(state);
    let dd = tree.subelement(dl, "dd");
    parser.parse_blocks(tree, dd, VecDeque::from([d]));
    parser.reset_state();

    if let Some(rest) = the_rest {
        if !rest.is_empty() {
            blocks.push_front(rest);
        }
    }
    None
}

/// `AbbrBlockprocessor.run`.
fn run_abbr(
    parser: &mut BlockParser,
    _tree: &mut Tree,
    _parent: NodeId,
    blocks: &mut VecDeque<String>,
) -> Option<bool> {
    let block = blocks.pop_front()?;
    let m = match abbr_re().captures(&block).ok().flatten() {
        Some(m) => m,
        None => {
            blocks.push_front(block);
            return Some(false);
        }
    };
    let abbr = m
        .name("abbr")
        .map(|g| g.as_str().trim().to_string())
        .unwrap_or_default();
    let title = m
        .name("title")
        .map(|g| g.as_str().trim().to_string())
        .unwrap_or_default();
    if !title.is_empty() && !abbr.is_empty() {
        if title == "''" || title == "\"\"" {
            if let Some(pos) = parser
                .md
                .ext
                .abbrs
                .iter()
                .position(|(key, _)| *key == abbr)
            {
                parser.md.ext.abbrs.remove(pos);
            }
        } else {
            if let Some(entry) = parser
                .md
                .ext
                .abbrs
                .iter_mut()
                .find(|(key, _)| *key == abbr)
            {
                entry.1 = title;
            } else {
                parser.md.ext.abbrs.push((abbr, title));
            }
        }
        let m_end = m.get(0).map(|g| g.end()).unwrap_or(0);
        let m_start = m.get(0).map(|g| g.start()).unwrap_or(0);
        let after = &block[m_end..];
        if !after.trim().is_empty() {
            // Any content after the match is a separate block.
            blocks.push_front(after.trim_start_matches('\n').to_string());
        }
        let before = &block[..m_start];
        if !before.trim().is_empty() {
            // Any content before the match is a separate block.
            blocks.push_front(before.trim_end_matches('\n').to_string());
        }
        return Some(true);
    }
    // No match: restore the block.
    blocks.push_front(block);
    Some(false)
}

/// `FootnoteBlockProcessor.detab`: remove one level of indent from a block,
/// preserving lazily indented blocks.
fn footnote_detab(block: &str) -> String {
    let lines: Vec<String> = block
        .split('\n')
        .map(|line| {
            if line.starts_with("    ") {
                line[4..].to_string()
            } else {
                line.to_string()
            }
        })
        .collect();
    lines.join("\n")
}

/// `FootnoteBlockProcessor.detectTabbed`: find indented text, removing the
/// indent before further processing.
fn footnote_detect_tabbed(blocks: &mut VecDeque<String>) -> Vec<String> {
    let mut fn_blocks: Vec<String> = Vec::new();
    while let Some(block) = blocks.front() {
        if block.starts_with("    ") {
            let block = blocks.pop_front().unwrap();
            // Check for new footnotes within this block and split there.
            if let Some(m) = footnote_re().captures(block.as_str()).ok().flatten() {
                // Any content before the match is a continuation of this
                // footnote, which may be lazily indented.
                let m_start = m.get(0).map(|g| g.start()).unwrap_or(0);
                fn_blocks.push(footnote_detab(&block[..m_start].trim_end_matches('\n')));
                // Everything from the match onward is handled next iteration.
                blocks.push_front(block[m_start..].to_string());
                break;
            }
            // The entire block is part of this footnote.
            fn_blocks.push(footnote_detab(&block));
        } else {
            // The end of this footnote.
            break;
        }
    }
    fn_blocks
}

/// `FootnoteBlockProcessor.run`.
fn run_footnote(
    parser: &mut BlockParser,
    _tree: &mut Tree,
    _parent: NodeId,
    blocks: &mut VecDeque<String>,
) -> Option<bool> {
    let block = blocks.pop_front()?;
    let m = match footnote_re().captures(block.as_str()).ok().flatten() {
        Some(m) => m,
        None => {
            blocks.push_front(block);
            return Some(false);
        }
    };
    let id = m.get(1).map(|g| g.as_str()).unwrap_or_default().to_string();
    let mut fn_blocks = vec![m.get(2).map(|g| g.as_str()).unwrap_or_default().to_string()];
    let m_start = m.get(0).map(|g| g.start()).unwrap_or(0);
    let m_end = m.get(0).map(|g| g.end()).unwrap_or(0);

    // Handle the rest of the block.
    let therest = block[m_end..].trim_start_matches('\n');
    match footnote_re().captures(therest).ok().flatten() {
        Some(m2) => {
            // Another footnote exists in the rest of this block. Any content
            // before the match is a continuation of this footnote, which may be
            // lazily indented.
            let m2_start = m2.get(0).map(|g| g.start()).unwrap_or(0);
            let before = therest[..m2_start].trim_end_matches('\n');
            let first = fn_blocks.pop().unwrap_or_default();
            fn_blocks.push(
                format!("{}\n{}", first, footnote_detab(before))
                    .trim_start_matches('\n')
                    .to_string(),
            );
            // Everything from the match onward is handled next iteration.
            blocks.push_front(therest[m2_start..].to_string());
        }
        None => {
            // All remaining lines of the block are a continuation of this
            // footnote, which may be lazily indented.
            let first = fn_blocks.pop().unwrap_or_default();
            fn_blocks.push(
                format!("{}\n{}", first, footnote_detab(therest))
                    .trim_matches('\n')
                    .to_string(),
            );
            // Check for child elements in the remaining blocks.
            fn_blocks.extend(footnote_detect_tabbed(blocks));
        }
    }

    let footnote = fn_blocks.join("\n\n").trim_end().to_string();
    if let Some(entry) = parser.md.ext.footnotes.iter_mut().find(|(key, _)| *key == id) {
        entry.1 = footnote;
    } else {
        parser.md.ext.footnotes.push((id, footnote));
    }

    let before = &block[..m_start];
    if !before.trim().is_empty() {
        // Any content before the match is a separate block.
        blocks.push_front(before.trim_end_matches('\n').to_string());
    }
    Some(true)
}

/// `MarkdownInHtmlProcessor.run`.
fn run_md_in_html(
    parser: &mut BlockParser,
    tree: &mut Tree,
    parent: NodeId,
    blocks: &mut VecDeque<String>,
) -> Option<bool> {
    let block = blocks.front()?.clone();
    let caps = crate::pytext::py_compile(crate::util::HTML_PLACEHOLDER_RE)
        .captures_from_pos(block.as_str(), 0)
        .ok()
        .flatten();
    let caps = match caps {
        Some(caps) if caps.get(0).map(|m| m.start()) == Some(0) => caps,
        _ => return Some(false),
    };
    let index: usize = caps
        .get(1)
        .map(|g| g.as_str())
        .unwrap_or_default()
        .parse()
        .unwrap_or(0);
    let content = block[caps.get(0).map(|m| m.end()).unwrap_or(0)..].to_string();
    let element = parser.md.html_stash.raw_html_blocks.get(index).cloned();
    if let Some(crate::util::StashedHtml::Element(el_tree, el_node)) = element {
        // We have a matched element: process it.
        let block = blocks.pop_front().unwrap_or_default();
        let node = tree.import_subtree(&el_tree, el_node);
        tree.append(parent, node);
        crate::extensions::md_in_html::parse_element_content(parser, tree, node);
        // Clean up the stash: replace the element with an empty string to avoid
        // confusing the postprocessor.
        if index < parser.md.html_stash.raw_html_blocks.len() {
            parser.md.html_stash.raw_html_blocks[index] =
                crate::util::StashedHtml::Text(String::new());
        }
        // Ensure the rest of the content gets handled.
        if !content.is_empty() {
            blocks.push_front(content);
        }
        // Confirm the match to the block parser.
        return Some(true);
    }
    Some(false)
}
