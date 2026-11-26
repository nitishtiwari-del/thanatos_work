// Python-Markdown Markdown in HTML Extension
// ==========================================
//
// An implementation of PHP Markdown Extra's parsing of Markdown syntax in
// raw HTML.
//
// Copyright The Python Markdown Project
//
// License: BSD (https://opensource.org/licenses/bsd-license.php)

//! Markdown syntax within raw HTML.
//!
//! Mirrors `markdown.extensions.md_in_html`. The HTML extractor builds real
//! elements for the parts of a raw block whose content should be parsed as
//! Markdown, stashes them, and a block processor later parses their content.

use std::sync::OnceLock;

use crate::blockparser;
use crate::blockprocessors::BlockProc;
use crate::core::Md;
use crate::etree::{ElementId, Text};
use crate::htmlparser::{blank_line_at, Attrs, HtmlExtractor};
use crate::postprocessors::PostProc;
use crate::preprocessors::Preproc;
use crate::pyre::Pattern;
use crate::pystr;
use crate::util::{self, Stashed};

/// Block-level tags whose content only gets span level parsing.
const SPAN_TAGS: &[&str] = &[
    "address", "dd", "dt", "h1", "h2", "h3", "h4", "h5", "h6", "legend", "li", "p", "summary",
    "td", "th",
];

/// Block-level tags which never get their content parsed.
const RAW_TAGS: &[&str] = &[
    "canvas", "math", "option", "pre", "script", "style", "textarea",
];

/// How the content of an element should be parsed.
#[derive(Copy, Clone, PartialEq, Eq, Debug)]
pub enum MdState {
    Block,
    Span,
    Off,
}

impl MdState {
    fn as_str(self) -> &'static str {
        match self {
            MdState::Block => "block",
            MdState::Span => "span",
            MdState::Off => "off",
        }
    }
}

/// A port of `xml.etree.ElementTree.TreeBuilder`.
#[derive(Clone, Debug, Default)]
struct TreeBuilder {
    open: Vec<ElementId>,
    last: Option<ElementId>,
    tail: bool,
    root: Option<ElementId>,
    data: Vec<String>,
}

impl TreeBuilder {
    fn flush(&mut self, md: &mut Md) {
        if self.data.is_empty() {
            return;
        }
        if let Some(last) = self.last {
            let text = self.data.concat();
            if self.tail {
                md.arena.set_tail(last, text);
            } else {
                md.arena.set_text(last, text);
            }
        }
        self.data.clear();
    }

    fn start(&mut self, md: &mut Md, tag: &str, attrs: Vec<(String, String)>) {
        self.flush(md);
        let elem = md.arena.element_with(tag, attrs);
        self.last = Some(elem);
        match self.open.last() {
            Some(parent) => md.arena.append(*parent, elem),
            None => {
                if self.root.is_none() {
                    self.root = Some(elem);
                }
            }
        }
        self.open.push(elem);
        self.tail = false;
    }

    fn data(&mut self, data: &str) {
        self.data.push(data.to_string());
    }

    fn end(&mut self, md: &mut Md) {
        self.flush(md);
        self.last = self.open.pop();
        self.tail = true;
    }

    fn close(&mut self) -> Option<ElementId> {
        self.root.take()
    }
}

/// State the `md_in_html` extractor keeps in addition to the plain one.
#[derive(Clone, Debug, Default)]
pub struct ExtraState {
    /// Tags whose content is being collected into the tree builder.
    pub mdstack: Vec<String>,
    mdstate: Vec<MdState>,
    mdstarted: Vec<bool>,
    treebuilder: TreeBuilder,
}

impl ExtraState {
    /// Fresh state.
    pub fn new() -> ExtraState {
        ExtraState::default()
    }
}

/// Register the processors.
pub fn extend(md: &mut Md) {
    // Replace the raw HTML preprocessor.
    md.preprocessors
        .register(Preproc::HtmlBlockExtra, "html_block", 20.0);
    // Add the block processor which handles the placeholders for elements.
    md.blockprocessors
        .register(BlockProc::MarkdownBlock, "markdown_block", 105.0);
    // Replace the raw HTML postprocessor.
    md.postprocessors
        .register(PostProc::MarkdownInHtmlRawHtml, "raw_html", 30.0);
}

// ---------------------------------------------------------------- extractor

fn block_level_tags(md: &Md) -> Vec<String> {
    // Read from the parser so tags registered after the extension was loaded
    // are honored.
    md.block_level_elements.clone()
}

fn is_block_tag(md: &Md, tag: &str) -> bool {
    block_level_tags(md).iter().any(|t| t == tag)
        && !SPAN_TAGS.contains(&tag)
        && !RAW_TAGS.contains(&tag)
        && tag != "hr"
}

fn is_span_or_block_tag(md: &Md, tag: &str) -> bool {
    is_block_tag(md, tag) || SPAN_TAGS.contains(&tag)
}

/// Return the state from a tag and its `markdown` attribute.
fn get_state(md: &Md, parser_state: Option<MdState>, tag: &str, md_attr: &str) -> MdState {
    // `<tag markdown>` is the same as `<tag markdown='1'>`.
    let mut md_attr = if md_attr == "markdown" { "1" } else { md_attr }.to_string();
    if let Some(parent) = parser_state {
        // Only use the parent state if it is more restrictive than the attribute.
        if parent == MdState::Off || (parent == MdState::Span && md_attr != "0") {
            md_attr = parent.as_str().to_string();
        }
    }
    if (md_attr == "1" && is_block_tag(md, tag))
        || (md_attr == "block" && is_span_or_block_tag(md, tag))
    {
        MdState::Block
    } else if (md_attr == "1" && SPAN_TAGS.contains(&tag))
        || (md_attr == "span" && is_span_or_block_tag(md, tag))
    {
        MdState::Span
    } else {
        MdState::Off
    }
}

/// Turn the parsed attributes into a map, giving valueless attributes their
/// own name as value.
fn attr_map(attrs: &Attrs) -> Vec<(String, String)> {
    let mut out: Vec<(String, String)> = Vec::new();
    for (key, value) in attrs {
        let value = value.clone().unwrap_or_else(|| key.clone());
        match out.iter_mut().find(|(k, _)| k == key) {
            Some(slot) => slot.1 = value,
            None => out.push((key.clone(), value)),
        }
    }
    out
}

/// `HTMLExtractorExtra.handle_starttag`.
pub fn handle_starttag(parser: &mut HtmlExtractor<'_>, tag: &str, attrs: Attrs) {
    // Tags that should always be empty do not specify a closing tag.
    if parser.is_empty_tag(tag) && (parser.at_line_start() || parser.intail()) {
        let data = empty_tag_text(parser, tag, &attrs);
        parser.handle_empty_tag(&data, true);
        return;
    }

    let in_md_start = parser
        .extra
        .as_ref()
        .and_then(|e| e.mdstarted.last().copied())
        .unwrap_or(false);
    let block_level = block_level_tags(parser.md).iter().any(|t| t == tag);
    if block_level && (parser.at_line_start() || parser.intail() || in_md_start) {
        let mut attrs = attr_map(&attrs);
        let parent_state = parser
            .extra
            .as_ref()
            .and_then(|e| e.mdstate.last().copied());
        let md_attr = attrs
            .iter()
            .find(|(k, _)| k == "markdown")
            .map(|(_, v)| v.clone())
            .unwrap_or_else(|| "0".to_string());
        let state = get_state(parser.md, parent_state, tag, &md_attr);
        let stack_empty = parser
            .extra
            .as_ref()
            .map(|e| e.mdstack.is_empty())
            .unwrap_or(true);
        if parser.inraw() || (state == MdState::Off && stack_empty) {
            // Fall back to the default behaviour.
            attrs.retain(|(k, _)| k != "markdown");
            let attrs: Attrs = attrs.into_iter().map(|(k, v)| (k, Some(v))).collect();
            parser.base_handle_starttag(tag, attrs);
        } else {
            let has_open_p = parser
                .extra
                .as_ref()
                .map(|e| e.mdstack.iter().any(|t| t == "p"))
                .unwrap_or(false);
            if has_open_p && block_level {
                // Close the unclosed `p` tag.
                handle_endtag(parser, "p");
            }
            attrs.retain(|(k, _)| k != "markdown");
            attrs.push(("markdown".to_string(), state.as_str().to_string()));
            let mut extra = parser.extra.take().expect("the extra extractor");
            extra.mdstate.push(state);
            extra.mdstack.push(tag.to_string());
            extra.mdstarted.push(true);
            extra.treebuilder.start(parser.md, tag, attrs);
            parser.extra = Some(extra);
        }
    } else {
        // Span level tag.
        if parser.inraw() {
            parser.base_handle_starttag(tag, attrs);
        } else {
            let text = parser.starttag_text();
            emit_span_text(parser, &text);
            parser.open_inline_tag(tag);
            if crate::htmlparser::CDATA_CONTENT_ELEMENTS.contains(&tag) {
                // Presumably a standalone tag in a code span.
                parser.clear_cdata_mode();
            }
        }
    }
}

/// Emit the source of a span level tag, stashing it when Markdown is off.
fn emit_span_text(parser: &mut HtmlExtractor<'_>, text: &str) {
    if parser
        .extra
        .as_ref()
        .and_then(|e| e.mdstate.last().copied())
        == Some(MdState::Off)
    {
        let placeholder = parser.md.stash.store_text(text);
        parser.handle_data(&placeholder);
    } else {
        parser.handle_data(text);
    }
}

/// The source text of an empty tag, rebuilt when it carries `markdown`.
fn empty_tag_text(parser: &mut HtmlExtractor<'_>, tag: &str, attrs: &Attrs) -> String {
    let mut map = attr_map(attrs);
    if map.iter().any(|(k, _)| k == "markdown") {
        map.retain(|(k, _)| k != "markdown");
        let element = parser.md.arena.element_with(tag, map);
        return parser.tostring_html(element);
    }
    parser.starttag_text()
}

/// `HTMLExtractorExtra.handle_endtag`.
pub fn handle_endtag(parser: &mut HtmlExtractor<'_>, tag: &str) {
    let block_level = block_level_tags(parser.md).iter().any(|t| t == tag);
    if !block_level {
        // Span level tag.
        if parser.inraw() {
            parser.base_handle_endtag(tag);
        } else {
            let text = parser.endtag_text(tag);
            emit_span_text(parser, &text);
            parser.close_inline_tag(tag);
        }
        return;
    }
    if parser.inraw() {
        parser.base_handle_endtag(tag);
        return;
    }
    let on_stack = parser
        .extra
        .as_ref()
        .map(|e| e.mdstack.iter().any(|t| t == tag))
        .unwrap_or(false);
    if !on_stack {
        // Treat an orphan closing tag as a span level tag.
        let text = parser.endtag_text(tag);
        emit_span_text(parser, &text);
        return;
    }

    // Close the element and any unclosed children.
    let mut extra = parser.extra.take().expect("the extra extractor");
    while let Some(item) = extra.mdstack.pop() {
        extra.mdstate.pop();
        extra.mdstarted.pop();
        extra.treebuilder.end(parser.md);
        if item == tag {
            break;
        }
    }
    let finished = extra.mdstack.is_empty();
    let element = finished.then(|| extra.treebuilder.close()).flatten();
    if finished {
        extra.treebuilder = TreeBuilder::default();
    }
    parser.extra = Some(extra);

    let Some(element) = element else {
        return;
    };

    // If there is only one newline before the block element, add another.
    let item = parser.cleandoc.last().cloned().unwrap_or_default();
    if !item.ends_with("\n\n") && item.ends_with('\n') {
        parser.push_cleandoc("\n");
    }

    flatten(parser, element);

    let placeholder = parser.md.stash.store(Stashed::Element(element));
    parser.push_cleandoc(&placeholder);
    parser.push_cleandoc("\n\n");

    // Check whether the element has a tail.
    let after = parser.pos() + parser.endtag_text(tag).len();
    if !blank_line_at(&parser.rawdata(), after) {
        // More content exists after the end tag.
        parser.set_intail(true);
    }
}

/// Flatten the HTML structure of "markdown" blocks.
///
/// Having real elements in the tree before the adjacent content is processed
/// can cause unpredictable issues for extensions, so each child is stashed and
/// replaced by its placeholder in the parent's text.
fn flatten(parser: &mut HtmlExtractor<'_>, element: ElementId) {
    let mut current = Some(element);
    let mut last: Vec<ElementId> = Vec::new();
    while let Some(cur) = current {
        for child in parser.md.arena.children(cur) {
            parser.md.arena.remove(cur, child);
            let mut text = parser
                .md
                .arena
                .text(cur)
                .map(|t| t.to_string())
                .unwrap_or_default();
            let mut tail = parser
                .md
                .arena
                .tail(child)
                .map(|t| t.to_string())
                .unwrap_or_default();
            parser.md.arena[child].tail = None;
            let state = parser
                .md
                .arena
                .get(child, "markdown")
                .unwrap_or("off")
                .to_string();

            // Add a newline to the tail unless it is just a trailing newline.
            if tail != "\n" {
                tail = format!("\n{}", pystr::rstrip_chars(&tail, "\n"));
            }
            // Ensure there is an empty line between blocks.
            if !text.ends_with("\n\n") {
                text = format!("{}\n\n", pystr::rstrip_chars(&text, "\n"));
            }

            if state == "span" || state == "block" {
                let placeholder = parser.md.stash.store(Stashed::Element(child));
                parser
                    .md
                    .arena
                    .set_text(cur, format!("{text}{placeholder}{tail}"));
                last.push(child);
            } else {
                // Non-Markdown HTML is not recursively parsed, so the markers
                // can simply be removed and the element left unflattened.
                parser.md.arena.remove_attr(child, "markdown");
                for c in parser.md.arena.iter(child) {
                    parser.md.arena.remove_attr(c, "markdown");
                }
                let placeholder = parser.md.stash.store(Stashed::Element(child));
                parser
                    .md
                    .arena
                    .set_text(cur, format!("{text}{placeholder}{tail}"));
            }
        }
        // Target the child elements that have been expanded.
        current = if last.is_empty() {
            None
        } else {
            Some(last.remove(0))
        };
    }
}

/// `HTMLExtractorExtra.handle_data`.
pub fn handle_data(parser: &mut HtmlExtractor<'_>, data: &str) {
    let mut extra = parser.extra.take().expect("the extra extractor");
    if let Some(started) = extra.mdstarted.last_mut() {
        *started = false;
    }
    extra.treebuilder.data(data);
    parser.extra = Some(extra);
}

/// `HTMLExtractorExtra.handle_empty_tag`.
pub fn handle_empty_tag(parser: &mut HtmlExtractor<'_>, data: &str, is_block: bool) {
    if parser.at_line_start() && is_block {
        let placeholder = parser.md.stash.store_text(data);
        parser.handle_data(&format!("\n{placeholder}\n\n"));
    } else if parser
        .extra
        .as_ref()
        .and_then(|e| e.mdstate.last().copied())
        == Some(MdState::Off)
    {
        let placeholder = parser.md.stash.store_text(data);
        parser.handle_data(&placeholder);
    } else {
        parser.handle_data(data);
    }
}

/// `HTMLExtractorExtra.handle_startendtag`.
pub fn handle_startendtag(parser: &mut HtmlExtractor<'_>, tag: &str, attrs: Attrs) {
    let data = if parser.is_empty_tag(tag) {
        empty_tag_text(parser, tag, &attrs)
    } else {
        parser.starttag_text()
    };
    let is_block = parser.md.is_block_level(tag);
    parser.handle_empty_tag(&data, is_block);
}

// ---------------------------------------------------------------- block

fn placeholder_re() -> &'static Pattern {
    static RE: OnceLock<Pattern> = OnceLock::new();
    RE.get_or_init(|| Pattern::new(util::HTML_PLACEHOLDER_RE))
}

/// Process Markdown inside HTML blocks which have been stored in the stash.
pub fn run_block(md: &mut Md, parent: ElementId, blocks: &mut Vec<String>) -> bool {
    let Some(m) = placeholder_re().match_str(&blocks[0]) else {
        return false;
    };
    let index: usize = match m.group(&blocks[0], 1).unwrap_or("").parse() {
        Ok(i) => i,
        Err(_) => return false,
    };
    let Some(Stashed::Element(element)) = md.stash.raw_html_blocks.get(index).cloned() else {
        return false;
    };
    let block = blocks.remove(0);
    md.arena.append(parent, element);
    parse_element_content(md, element);
    // Clean up the stash: replace the element with an empty string to avoid
    // confusing the postprocessor.
    md.stash.raw_html_blocks[index] = Stashed::Text(String::new());
    let content = block[m.end()..].to_string();
    if !content.is_empty() {
        blocks.insert(0, content);
    }
    true
}

/// Recursively parse the text content of an element as Markdown.
fn parse_element_content(md: &mut Md, element: ElementId) {
    let md_attr = md
        .arena
        .remove_attr(element, "markdown")
        .unwrap_or_else(|| "off".to_string());

    if md_attr == "block" {
        // Parse the block element's content as Markdown.
        if let Some(text) = md.arena.text(element).map(|t| t.to_string()) {
            if !text.is_empty() {
                let block = pystr::rstrip_chars(&text, "\n").to_string();
                md.arena.set_text(element, "");
                let blocks: Vec<String> = block.split("\n\n").map(|b| b.to_string()).collect();
                blockparser::parse_blocks(md, element, blocks);
            }
        }
    } else if md_attr == "span" {
        // Span elements are recursively processed for block elements and raw
        // HTML, as their content is not normally reached by block processors.
        // The span content itself awaits the inline parser.
        let block = md
            .arena
            .text(element)
            .map(|t| t.to_string())
            .unwrap_or_default();
        md.arena.set_text(element, "");
        let mut child: Option<ElementId> = None;
        let mut start = 0usize;

        for m in placeholder_re().find_iter(&block, 0) {
            let index: usize = m
                .group(&block, 1)
                .unwrap_or("")
                .parse()
                .unwrap_or(usize::MAX);
            let el = md.stash.raw_html_blocks.get(index).cloned();
            // The original advances `start` to the start of the match rather
            // than past it, so the placeholder text is kept.
            let end = m.start();
            match el {
                Some(Stashed::Element(el)) => {
                    append_slice(md, element, child, &block[start..end]);
                    md.arena.append(element, el);
                    parse_element_content(md, el);
                    child = Some(el);
                    if md.arena[el].tail.is_none() {
                        md.arena.set_tail(el, "");
                    }
                    md.stash.raw_html_blocks[index] = Stashed::Text(String::new());
                }
                _ => append_slice(md, element, child, &block[start..end]),
            }
            start = end;
        }

        append_slice(md, element, child, &block[start..]);
    } else {
        // Disable inline parsing for everything else.
        let text = md
            .arena
            .text(element)
            .map(|t| t.to_string())
            .unwrap_or_default();
        md.arena[element].text = Some(Text::atomic(text));
        for child in md.arena.children(element) {
            parse_element_content(md, child);
            if let Some(tail) = md.arena[child].tail.clone() {
                if !tail.value.is_empty() {
                    md.arena[child].tail = Some(Text::atomic(tail.value));
                }
            }
        }
    }
}

/// Append text to the element's own text, or to the tail of the last child.
fn append_slice(md: &mut Md, element: ElementId, child: Option<ElementId>, text: &str) {
    let target = child.unwrap_or(element);
    if child.is_none() {
        let existing = md.arena.text(element).unwrap_or("").to_string();
        md.arena.set_text(element, format!("{existing}{text}"));
    } else {
        let existing = md.arena.tail(target).unwrap_or("").to_string();
        md.arena.set_tail(target, format!("{existing}{text}"));
    }
}
