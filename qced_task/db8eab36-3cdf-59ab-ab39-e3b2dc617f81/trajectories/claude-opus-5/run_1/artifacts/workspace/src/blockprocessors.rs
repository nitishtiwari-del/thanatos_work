// Python Markdown
//
// A Rust implementation of John Gruber's Markdown, ported from Python-Markdown.
//
// Copyright 2007-2023 The Python Markdown Project (v. 1.7 and later)
// Copyright 2004, 2005, 2006 Yuri Takhteyev (v. 0.2-1.6b)
// Copyright 2004 Manfred Stienstra (the original version)
//
// License: BSD (see LICENSE.md for details).

//! Block processors parse blocks of text and add new elements to the tree.
//!
//! Mirrors `markdown.blockprocessors`.

use std::rc::Rc;
use std::sync::OnceLock;

use crate::blockparser::{self, StateStack};
use crate::core::Md;
use crate::etree::{ElementId, Text};
use crate::extensions::{abbr, admonition, def_list, footnotes, md_in_html, tables};
use crate::pyre::{Pattern, EOS, S};
use crate::pystr;
use crate::util;

/// Tags a [`ListIndentProc`] treats as list items and as lists.
#[derive(Clone, Debug)]
pub struct ListIndentProc {
    pub item_types: &'static [&'static str],
    pub list_types: &'static [&'static str],
    /// `true` for the definition list variant, whose `create_item` makes a `dd`.
    pub definition: bool,
    pub indent_re: Rc<Pattern>,
}

/// Configuration of an ordered or unordered list processor.
#[derive(Clone, Debug)]
pub struct ListProc {
    pub tag: &'static str,
    pub sibling_tags: &'static [&'static str],
    pub lazy_ol: bool,
    pub re: Rc<Pattern>,
    pub child_re: Rc<Pattern>,
    pub indent_re: Rc<Pattern>,
}

/// The block processors this crate provides.
#[derive(Clone, Debug)]
pub enum BlockProc {
    Empty,
    ListIndent(ListIndentProc),
    Code,
    HashHeader,
    SetextHeader,
    Hr,
    List(ListProc),
    BlockQuote,
    Reference,
    Paragraph,
    Abbr,
    Admonition,
    DefList,
    Footnote,
    Table(Rc<tables::TableConfig>),
    MarkdownBlock,
}

/// Build the default block parser used by Markdown.
pub fn build_block_parser(md: &mut Md) {
    let tab = md.tab_length;
    let registry = &mut md.blockprocessors;
    registry.register(BlockProc::Empty, "empty", 100.0);
    registry.register(
        BlockProc::ListIndent(ListIndentProc {
            item_types: &["li"],
            list_types: &["ul", "ol"],
            definition: false,
            indent_re: Rc::new(Pattern::new(&format!(r"^(([ ]{{{tab}}})+)"))),
        }),
        "indent",
        90.0,
    );
    registry.register(BlockProc::Code, "code", 80.0);
    registry.register(BlockProc::HashHeader, "hashheader", 70.0);
    registry.register(BlockProc::SetextHeader, "setextheader", 60.0);
    registry.register(BlockProc::Hr, "hr", 50.0);
    registry.register(BlockProc::List(olist_proc(tab, false)), "olist", 40.0);
    registry.register(BlockProc::List(ulist_proc(tab, false)), "ulist", 30.0);
    registry.register(BlockProc::BlockQuote, "quote", 20.0);
    registry.register(BlockProc::Reference, "reference", 15.0);
    registry.register(BlockProc::Paragraph, "paragraph", 10.0);
}

/// The ordered list processor, in its plain or `sane_lists` form.
pub fn olist_proc(tab: usize, sane: bool) -> ListProc {
    ListProc {
        tag: "ol",
        sibling_tags: if sane { &["ol"] } else { &["ol", "ul"] },
        lazy_ol: !sane,
        re: Rc::new(Pattern::new(&format!(
            r"^[ ]{{0,{}}}\d+\.[ ]+(.*)",
            tab - 1
        ))),
        child_re: Rc::new(Pattern::new(&if sane {
            format!(r"^[ ]{{0,{}}}((\d+\.))[ ]+(.*)", tab - 1)
        } else {
            format!(r"^[ ]{{0,{}}}((\d+\.)|[*+-])[ ]+(.*)", tab - 1)
        })),
        indent_re: Rc::new(Pattern::new(&format!(
            r"^[ ]{{{},{}}}((\d+\.)|[*+-])[ ]+.*",
            tab,
            tab * 2 - 1
        ))),
    }
}

/// The unordered list processor, in its plain or `sane_lists` form.
pub fn ulist_proc(tab: usize, sane: bool) -> ListProc {
    ListProc {
        tag: "ul",
        sibling_tags: if sane { &["ul"] } else { &["ol", "ul"] },
        lazy_ol: true,
        re: Rc::new(Pattern::new(&format!(
            r"^[ ]{{0,{}}}[*+-][ ]+(.*)",
            tab - 1
        ))),
        child_re: Rc::new(Pattern::new(&if sane {
            format!(r"^[ ]{{0,{}}}(([*+-]))[ ]+(.*)", tab - 1)
        } else {
            format!(r"^[ ]{{0,{}}}((\d+\.)|[*+-])[ ]+(.*)", tab - 1)
        })),
        indent_re: Rc::new(Pattern::new(&format!(
            r"^[ ]{{{},{}}}((\d+\.)|[*+-])[ ]+.*",
            tab,
            tab * 2 - 1
        ))),
    }
}

/// Remove a tab from the front of each line of the given text.
///
/// Returns the dedented lines and the lines that follow the first line which
/// was neither indented nor blank.
pub fn detab(text: &str, length: usize) -> (String, String) {
    let indent = " ".repeat(length);
    let lines: Vec<&str> = text.split('\n').collect();
    let mut newtext: Vec<&str> = Vec::new();
    for line in &lines {
        if let Some(rest) = line.strip_prefix(indent.as_str()) {
            newtext.push(rest);
        } else if pystr::strip(line).is_empty() {
            newtext.push("");
        } else {
            break;
        }
    }
    let taken = newtext.len();
    (newtext.join("\n"), lines[taken..].join("\n"))
}

/// Remove a tab from the front of lines, allowing dedented lines.
pub fn loose_detab(text: &str, tab_length: usize, level: usize) -> String {
    let indent = " ".repeat(tab_length * level);
    text.split('\n')
        .map(|line| line.strip_prefix(indent.as_str()).unwrap_or(line))
        .collect::<Vec<&str>>()
        .join("\n")
}

fn re_hashheader() -> &'static Pattern {
    static RE: OnceLock<Pattern> = OnceLock::new();
    RE.get_or_init(|| {
        Pattern::new(&format!(
            r"(?:^|\n)(?<level>#{{1,6}})(?<header>(?:\\.|[^\\])*?)#*(?:\n|{EOS})"
        ))
    })
}

fn re_setextheader() -> &'static Pattern {
    static RE: OnceLock<Pattern> = OnceLock::new();
    RE.get_or_init(|| Pattern::new(r"(?m)^.*?\n(?:=+|-+)[ ]*(\n|$)"))
}

fn re_hr() -> &'static Pattern {
    static RE: OnceLock<Pattern> = OnceLock::new();
    RE.get_or_init(|| {
        Pattern::new(
            r"(?m)^[ ]{0,3}(?=(?<atomicgroup>(-+[ ]{0,2}){3,}|(_+[ ]{0,2}){3,}|(\*+[ ]{0,2}){3,}))\k<atomicgroup>[ ]*$",
        )
    })
}

fn re_blockquote() -> &'static Pattern {
    static RE: OnceLock<Pattern> = OnceLock::new();
    RE.get_or_init(|| Pattern::new(r"(^|\n)[ ]{0,3}>[ ]?(.*)"))
}

fn re_reference() -> &'static Pattern {
    static RE: OnceLock<Pattern> = OnceLock::new();
    RE.get_or_init(|| {
        Pattern::new(&format!(
            r#"(?m)^[ ]{{0,3}}\[([^\[\]]*)\]:[ ]*(?:\n[ ]*)?([^{S}]+)[ ]*(?:\n[ ]*)?((["'])(.*)\4[ ]*|\((.*)\)[ ]*)?$"#
        ))
    })
}

fn re_integer() -> &'static Pattern {
    static RE: OnceLock<Pattern> = OnceLock::new();
    RE.get_or_init(|| Pattern::new(r"(\d+)"))
}

/// Test whether a block should be handled by the given processor.
pub fn test(md: &mut Md, proc: &BlockProc, parent: ElementId, block: &str) -> bool {
    let tab = md.tab_length;
    match proc {
        BlockProc::Empty => block.is_empty() || block.starts_with('\n'),
        BlockProc::ListIndent(p) => {
            block.starts_with(&" ".repeat(tab))
                && !md.state.is_state("detabbed")
                && (p.item_types.contains(&md.arena.tag(parent))
                    || md
                        .arena
                        .last_child(parent)
                        .map(|last| p.list_types.contains(&md.arena.tag(last)))
                        .unwrap_or(false))
        }
        BlockProc::Code => block.starts_with(&" ".repeat(tab)),
        BlockProc::HashHeader => re_hashheader().is_match(block),
        BlockProc::SetextHeader => re_setextheader().match_str(block).is_some(),
        BlockProc::Hr => match re_hr().search(block) {
            Some(m) => {
                // Saved for `run`, exactly as the Python processor stashes the
                // match object on the instance.
                md.ps.hr_match = Some((m.start(), m.end()));
                true
            }
            None => false,
        },
        BlockProc::List(p) => p.re.match_str(block).is_some(),
        BlockProc::BlockQuote => {
            re_blockquote().is_match(block) && !blockparser::nearing_recursion_limit(md)
        }
        BlockProc::Reference | BlockProc::Paragraph => true,
        BlockProc::Abbr => true,
        BlockProc::Admonition => admonition::test(md, parent, block),
        BlockProc::DefList => def_list::test(block),
        BlockProc::Footnote => true,
        BlockProc::Table(_) => tables::test(md, block),
        BlockProc::MarkdownBlock => true,
    }
}

/// Run a processor. Returns `false` when the processor declined the block,
/// which is Python's `run` returning `False`.
pub fn run(md: &mut Md, proc: &BlockProc, parent: ElementId, blocks: &mut Vec<String>) -> bool {
    match proc {
        BlockProc::Empty => run_empty(md, parent, blocks),
        BlockProc::ListIndent(p) => run_list_indent(md, p, parent, blocks),
        BlockProc::Code => run_code(md, parent, blocks),
        BlockProc::HashHeader => run_hash_header(md, parent, blocks),
        BlockProc::SetextHeader => run_setext_header(md, parent, blocks),
        BlockProc::Hr => run_hr(md, parent, blocks),
        BlockProc::List(p) => run_list(md, p, parent, blocks),
        BlockProc::BlockQuote => run_block_quote(md, parent, blocks),
        BlockProc::Reference => return run_reference(md, blocks),
        BlockProc::Paragraph => run_paragraph(md, parent, blocks),
        BlockProc::Abbr => return abbr::run_block(md, blocks),
        BlockProc::Admonition => admonition::run(md, parent, blocks),
        BlockProc::DefList => return def_list::run(md, parent, blocks),
        BlockProc::Footnote => return footnotes::run_block(md, blocks),
        BlockProc::Table(config) => tables::run(md, config, parent, blocks),
        BlockProc::MarkdownBlock => return md_in_html::run_block(md, parent, blocks),
    }
    true
}

fn run_empty(md: &mut Md, parent: ElementId, blocks: &mut Vec<String>) {
    let block = blocks.remove(0);
    let mut filler = "\n\n";
    if !block.is_empty() {
        // Starts with an empty line; only replace that single line.
        filler = "\n";
        let the_rest = &block[1..];
        if !the_rest.is_empty() {
            blocks.insert(0, the_rest.to_string());
        }
    }
    if let Some(sibling) = md.arena.last_child(parent) {
        if md.arena.tag(sibling) == "pre" && md.arena.len(sibling) > 0 {
            let code = md.arena.children(sibling)[0];
            if md.arena.tag(code) == "code" {
                let text = md.arena.text(code).unwrap_or("").to_string();
                md.arena[code].text = Some(Text::atomic(format!("{text}{filler}")));
            }
        }
    }
}

fn run_list_indent(
    md: &mut Md,
    proc: &ListIndentProc,
    parent: ElementId,
    blocks: &mut Vec<String>,
) {
    let block = blocks.remove(0);
    let (level, sibling) = get_level(md, proc, parent, &block);
    let block = loose_detab(&block, md.tab_length, level);

    md.state.set_state("detabbed");
    let parent_is_item = proc.item_types.contains(&md.arena.tag(parent));
    if parent_is_item {
        // The parent may have a list child whose first member was parsed
        // earlier; that list should be the parent in that case.
        let last = md.arena.last_child(parent);
        match last.filter(|l| proc.list_types.contains(&md.arena.tag(*l))) {
            Some(last) => blockparser::parse_blocks(md, last, vec![block]),
            None => blockparser::parse_blocks(md, parent, vec![block]),
        }
    } else if proc.item_types.contains(&md.arena.tag(sibling)) {
        blockparser::parse_blocks(md, sibling, vec![block]);
    } else if md
        .arena
        .last_child(sibling)
        .map(|last| proc.item_types.contains(&md.arena.tag(last)))
        .unwrap_or(false)
    {
        // The parent is a list which has children; assume the last item is the
        // parent of this block.
        let last = md.arena.last_child(sibling).expect("checked above");
        if md.arena.text(last).is_some_and(|t| !t.is_empty()) {
            // Text on the item needs to move into a `p`, inserted first in case
            // other children already exist.
            let p = md.arena.element("p");
            md.arena[p].text = md.arena[last].text.take();
            md.arena.set_text(last, "");
            md.arena.insert(last, 0, p);
        }
        blockparser::parse_chunk(md, last, &block);
    } else {
        create_item(md, proc, sibling, &block);
    }
    md.state.reset_state();
}

fn create_item(md: &mut Md, proc: &ListIndentProc, parent: ElementId, block: &str) {
    let tag = if proc.definition { "dd" } else { "li" };
    let item = md.arena.sub_element(parent, tag);
    blockparser::parse_blocks(md, item, vec![block.to_string()]);
}

/// Get the level of indentation based on the list level.
fn get_level(md: &Md, proc: &ListIndentProc, parent: ElementId, block: &str) -> (usize, ElementId) {
    let indent_level = match proc.indent_re.match_str(block) {
        Some(m) => m.group(block, 1).unwrap_or("").len() / md.tab_length,
        None => 0,
    };
    // In a tight list the correct parent has already been reached.
    let mut level = if md.state.is_state("list") { 1 } else { 0 };
    let mut parent = parent;
    while indent_level > level {
        match md.arena.last_child(parent) {
            Some(child)
                if proc.list_types.contains(&md.arena.tag(child))
                    || proc.item_types.contains(&md.arena.tag(child)) =>
            {
                if proc.list_types.contains(&md.arena.tag(child)) {
                    level += 1;
                }
                parent = child;
            }
            // No more child levels. If we are short of `indent_level`, this is
            // a code block, so stop here.
            _ => break,
        }
    }
    (level, parent)
}

fn run_code(md: &mut Md, parent: ElementId, blocks: &mut Vec<String>) {
    let sibling = md.arena.last_child(parent);
    let block = blocks.remove(0);
    let existing = sibling.and_then(|s| {
        if md.arena.tag(s) == "pre" && md.arena.len(s) > 0 {
            let code = md.arena.children(s)[0];
            (md.arena.tag(code) == "code").then_some(code)
        } else {
            None
        }
    });
    let the_rest;
    match existing {
        Some(code) => {
            // Blank lines do not start new code blocks, so append to the
            // previous one, adding back the line breaks the split removed.
            let (block, rest) = detab(&block, md.tab_length);
            the_rest = rest;
            let text = md.arena.text(code).unwrap_or("").to_string();
            md.arena[code].text = Some(Text::atomic(format!(
                "{text}\n{}\n",
                util::code_escape(pystr::rstrip(&block))
            )));
        }
        None => {
            let pre = md.arena.sub_element(parent, "pre");
            let code = md.arena.sub_element(pre, "code");
            let (block, rest) = detab(&block, md.tab_length);
            the_rest = rest;
            md.arena[code].text = Some(Text::atomic(format!(
                "{}\n",
                util::code_escape(pystr::rstrip(&block))
            )));
        }
    }
    if !the_rest.is_empty() {
        blocks.insert(0, the_rest);
    }
}

fn run_hash_header(md: &mut Md, parent: ElementId, blocks: &mut Vec<String>) {
    let block = blocks.remove(0);
    let Some(m) = re_hashheader().search(&block) else {
        return;
    };
    let before = &block[..m.start()];
    let after = &block[m.end()..];
    if !before.is_empty() {
        blockparser::parse_blocks(md, parent, vec![before.to_string()]);
    }
    let level = m.name(&block, "level").unwrap_or("").len();
    let header = m.name(&block, "header").unwrap_or("");
    let h = md.arena.sub_element(parent, &format!("h{level}"));
    md.arena.set_text(h, pystr::strip(header));
    if !after.is_empty() {
        // A header can be the child of a loose list with no blank line after
        // it; the following lines then need detabbing for correct parsing.
        let after = if md.state.is_state("looselist") {
            loose_detab(after, md.tab_length, 1)
        } else {
            after.to_string()
        };
        blocks.insert(0, after);
    }
}

fn run_setext_header(md: &mut Md, parent: ElementId, blocks: &mut Vec<String>) {
    let block = blocks.remove(0);
    let lines: Vec<&str> = block.split('\n').collect();
    let level = if lines[1].starts_with('=') { 1 } else { 2 };
    let h = md.arena.sub_element(parent, &format!("h{level}"));
    md.arena.set_text(h, pystr::strip(lines[0]));
    if lines.len() > 2 {
        blocks.insert(0, lines[2..].join("\n"));
    }
}

fn run_hr(md: &mut Md, parent: ElementId, blocks: &mut Vec<String>) {
    let block = blocks.remove(0);
    let (start, end) = md.ps.hr_match.expect("`test` stored the match");
    let prelines = pystr::rstrip_chars(&block[..start], "\n");
    if !prelines.is_empty() {
        blockparser::parse_blocks(md, parent, vec![prelines.to_string()]);
    }
    md.arena.sub_element(parent, "hr");
    let postlines = pystr::lstrip_chars(&block[end..], "\n");
    if !postlines.is_empty() {
        blocks.insert(0, postlines.to_string());
    }
}

fn run_list(md: &mut Md, proc: &ListProc, parent: ElementId, blocks: &mut Vec<String>) {
    let block = blocks.remove(0);
    let (mut items, startswith) = get_items(md, proc, &block);
    let sibling = md.arena.last_child(parent);

    let list;
    match sibling.filter(|s| proc.sibling_tags.contains(&md.arena.tag(*s))) {
        Some(sibling) => {
            list = sibling;
            if let Some(last) = md.arena.last_child(list) {
                // Make sure the previous item is in a `p`: if the item has
                // text then it is not.
                if md.arena.text(last).is_some_and(|t| !t.is_empty()) {
                    let p = md.arena.element("p");
                    md.arena[p].text = md.arena[last].text.take();
                    md.arena.set_text(last, "");
                    md.arena.insert(last, 0, p);
                }
                // A tail on the last item needs to go into a `p` too, which
                // happens when a header is not followed by a blank line.
                if let Some(lch) = md.arena.last_child(last) {
                    if md.arena.tail(lch).is_some_and(|t| !t.is_empty()) {
                        let tail = md.arena.tail(lch).unwrap_or("").to_string();
                        let p = md.arena.sub_element(last, "p");
                        md.arena.set_text(p, pystr::lstrip(&tail));
                        md.arena.set_tail(lch, "");
                    }
                }
            }
            // The first block is parsed differently as it gets wrapped in a `p`.
            let li = md.arena.sub_element(list, "li");
            md.state.set_state("looselist");
            let first = items.remove(0);
            blockparser::parse_blocks(md, li, vec![first]);
            md.state.reset_state();
        }
        None if matches!(md.arena.tag(parent), "ol" | "ul") => {
            // Catches a multi-item indented list whose first item is in a blank
            // parent list item.
            list = parent;
        }
        None => {
            list = md.arena.sub_element(parent, proc.tag);
            if !proc.lazy_ol && startswith != "1" {
                md.arena.set(list, "start", startswith);
            }
        }
    }

    md.state.set_state("list");
    let indent = " ".repeat(md.tab_length);
    for item in items {
        if item.starts_with(&indent) {
            // The item is indented; parse it with the last item as parent.
            if let Some(last) = md.arena.last_child(list) {
                blockparser::parse_blocks(md, last, vec![item]);
            }
        } else {
            let li = md.arena.sub_element(list, "li");
            blockparser::parse_blocks(md, li, vec![item]);
        }
    }
    md.state.reset_state();
}

/// Break a block into list items, also reporting the first item's number.
fn get_items(md: &Md, proc: &ListProc, block: &str) -> (Vec<String>, String) {
    let mut items: Vec<String> = Vec::new();
    let mut startswith = "1".to_string();
    let indent = " ".repeat(md.tab_length);
    for line in block.split('\n') {
        if let Some(m) = proc.child_re.match_str(line) {
            if items.is_empty() && proc.tag == "ol" {
                let marker = m.group(line, 1).unwrap_or("");
                if let Some(int) = re_integer().match_str(marker) {
                    startswith = int.as_str(marker).to_string();
                }
            }
            items.push(m.group(line, 3).unwrap_or("").to_string());
        } else if proc.indent_re.match_str(line).is_some() {
            // An indented, possibly nested item.
            match items.last_mut() {
                Some(last) if last.starts_with(&indent) => {
                    last.push('\n');
                    last.push_str(line);
                }
                _ => items.push(line.to_string()),
            }
        } else if let Some(last) = items.last_mut() {
            // Another line of the previous item.
            last.push('\n');
            last.push_str(line);
        }
    }
    (items, startswith)
}

fn run_block_quote(md: &mut Md, parent: ElementId, blocks: &mut Vec<String>) {
    let mut block = blocks.remove(0);
    if let Some(m) = re_blockquote().search(&block) {
        let before = block[..m.start()].to_string();
        // Pass lines before the block quote in recursively for parsing first.
        blockparser::parse_blocks(md, parent, vec![before]);
        block = block[m.start()..]
            .split('\n')
            .map(clean_quote)
            .collect::<Vec<String>>()
            .join("\n");
    }
    let sibling = md.arena.last_child(parent);
    let quote = match sibling.filter(|s| md.arena.tag(*s) == "blockquote") {
        Some(sibling) => sibling,
        None => md.arena.sub_element(parent, "blockquote"),
    };
    // Change the parser state so block quotes embedded in lists use `p` tags.
    md.state.set_state("blockquote");
    blockparser::parse_chunk(md, quote, &block);
    md.state.reset_state();
}

/// Remove `>` from the beginning of a line.
fn clean_quote(line: &str) -> String {
    if pystr::strip(line) == ">" {
        return String::new();
    }
    match re_blockquote().match_str(line) {
        Some(m) => m.group(line, 2).unwrap_or("").to_string(),
        None => line.to_string(),
    }
}

fn run_reference(md: &mut Md, blocks: &mut Vec<String>) -> bool {
    let block = blocks.remove(0);
    let Some(m) = re_reference().search(&block) else {
        blocks.insert(0, block);
        return false;
    };
    let id = pystr::strip(m.group(&block, 1).unwrap_or("")).to_lowercase();
    let link = pystr::rstrip_chars(
        pystr::lstrip_chars(m.group(&block, 2).unwrap_or(""), "<"),
        ">",
    )
    .to_string();
    let title = m
        .group(&block, 5)
        .or_else(|| m.group(&block, 6))
        .map(|t| t.to_string());
    md.references.insert(id, (link, title));
    if !pystr::strip(&block[m.end()..]).is_empty() {
        blocks.insert(0, pystr::lstrip_chars(&block[m.end()..], "\n").to_string());
    }
    if !pystr::strip(&block[..m.start()]).is_empty() {
        blocks.insert(
            0,
            pystr::rstrip_chars(&block[..m.start()], "\n").to_string(),
        );
    }
    true
}

fn run_paragraph(md: &mut Md, parent: ElementId, blocks: &mut Vec<String>) {
    let block = blocks.remove(0);
    if pystr::strip(&block).is_empty() {
        return;
    }
    if md.state.is_state("list") {
        // The parent is a tight list. Check for children, which happens in a
        // tight list when a header is not followed by a blank line.
        match md.arena.last_child(parent) {
            Some(sibling) => {
                let tail = md.arena.tail(sibling).unwrap_or("").to_string();
                if !tail.is_empty() {
                    md.arena.set_tail(sibling, format!("{tail}\n{block}"));
                } else {
                    md.arena.set_tail(sibling, format!("\n{block}"));
                }
            }
            None => {
                let text = md.arena.text(parent).unwrap_or("").to_string();
                if !text.is_empty() {
                    md.arena.set_text(parent, format!("{text}\n{block}"));
                } else {
                    md.arena.set_text(parent, pystr::lstrip(&block));
                }
            }
        }
    } else {
        let p = md.arena.sub_element(parent, "p");
        md.arena.set_text(p, pystr::lstrip(&block));
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn detab_stops_at_the_first_unindented_line() {
        let (text, rest) = detab("    a\n\n    b\nc\n    d", 4);
        assert_eq!(text, "a\n\nb");
        assert_eq!(rest, "c\n    d");
    }

    #[test]
    fn loose_detab_keeps_dedented_lines() {
        assert_eq!(loose_detab("    a\nb\n    c", 4, 1), "a\nb\nc");
    }
}
