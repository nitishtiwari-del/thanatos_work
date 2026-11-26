//! The `md_in_html` extension: parse Markdown inside HTML blocks.

use crate::blockparser::BlockParser;
use crate::core::Markdown;
use crate::tree::{NodeId, Tree};
use crate::util::StashedHtml;

/// The tags in which the content only gets span level parsing.
const SPAN_TAGS: &[&str] = &[
    "address", "dd", "dt", "h1", "h2", "h3", "h4", "h5", "h6", "legend", "li", "p", "summary",
    "td", "th",
];

/// The tags which never get their content parsed.
const RAW_TAGS: &[&str] = &[
    "canvas", "math", "option", "pre", "script", "style", "textarea",
];

/// The tags which should always be empty.
const EMPTY_TAGS: &[&str] = &["hr"];

/// The state of a `markdown` attribute.
#[derive(Clone, Debug, PartialEq, Eq)]
enum MdState {
    Block,
    Span,
    Off,
    None,
}

/// `HtmlBlockPreprocessor.run` for `md_in_html`.
///
/// The extractor is run with the `md_in_html` behaviour enabled, which stashes
/// elements instead of raw text.
pub fn run_preprocessor(md: &mut Markdown, lines: Vec<String>) -> Vec<String> {
    let source = lines.join("\n");
    let mut parser = crate::htmlparser::HtmlExtractor::new(md);
    parser.md_in_html = true;
    parser.feed(&source);
    parser.close();
    let joined = parser.cleandoc.join("");
    joined.split('\n').map(|s| s.to_string()).collect()
}

/// `MarkdownInHtmlProcessor.parse_element_content`.
///
/// Recursively parse the text content of an element as Markdown. Any block
/// level elements generated from the Markdown are inserted as children of the
/// element in place of the text content. All `markdown` attributes are
/// removed, and for elements in which Markdown parsing has been disabled the
/// text is wrapped in an `AtomicString`.
#[allow(clippy::too_many_lines)]
pub fn parse_element_content(parser: &mut BlockParser, tree: &mut Tree, element: NodeId) {
    let md_attr = tree
        .get_attr(element, "markdown")
        .unwrap_or("off")
        .to_string();
    tree.del_attr(element, "markdown");

    if md_attr == "block" {
        // Parse the block element's content as Markdown.
        if let Some(text) = tree.text(element).map(str::to_string) {
            let block = text.trim_end_matches('\n');
            tree.set_text(element, "");
            let blocks: Vec<String> = block.split("\n\n").map(|s| s.to_string()).collect();
            parser.parse_blocks(
                tree,
                element,
                blocks.into_iter().collect::<std::collections::VecDeque<String>>(),
            );
        }
    } else if md_attr == "span" {
        // Span elements need to be recursively processed for block elements and
        // raw HTML, as their content is not normally accessed by block
        // processors: expand the stashed HTML under the span. The span content
        // itself is left for the inline parser.
        let block = tree.text(element).map(str::to_string).unwrap_or_default();
        tree.set_text(element, "");
        let mut child: Option<NodeId> = None;
        let mut start = 0usize;
        let re = crate::pytext::py_compile(crate::util::HTML_PLACEHOLDER_RE);
        for caps in re.captures_iter(&block) {
            let caps = match caps {
                Ok(caps) => caps,
                Err(_) => continue,
            };
            let index: usize = caps
                .get(1)
                .and_then(|g| g.as_str().parse().ok())
                .unwrap_or(0);
            let end = caps.get(0).map(|g| g.start()).unwrap_or(0);
            let end = crate::pytext::char_index(&block, end);
            let stashed = parser.md.html_stash.raw_html_blocks.get(index).cloned();
            let prefix = crate::pytext::py_slice(&block, start, end);
            match stashed {
                Some(StashedHtml::Element(el_tree, el_node)) => {
                    // Replace the placeholder with the element and process it.
                    // Content after the placeholder goes to the tail.
                    match child {
                        None => {
                            let text = tree.text_or(element);
                            tree.set_text(element, format!("{text}{prefix}"));
                        }
                        Some(child) => {
                            let tail = tree.tail_or(child);
                            tree.set_tail(child, format!("{tail}{prefix}"));
                        }
                    }
                    let node = tree.import_subtree(&el_tree, el_node);
                    tree.append(element, node);
                    parse_element_content(parser, tree, node);
                    child = Some(node);
                    if tree.tail(node).is_none() {
                        tree.set_tail(node, "");
                    }
                    if index < parser.md.html_stash.raw_html_blocks.len() {
                        parser.md.html_stash.raw_html_blocks[index] =
                            StashedHtml::Text(String::new());
                    }
                }
                _ => {
                    // Not an element: insert the content back into the element.
                    match child {
                        None => {
                            let text = tree.text_or(element);
                            tree.set_text(element, format!("{text}{prefix}"));
                        }
                        Some(child) => {
                            let tail = tree.tail_or(child);
                            tree.set_tail(child, format!("{tail}{prefix}"));
                        }
                    }
                }
            }
            start = end;
        }
        // Insert anything left after the last element.
        let rest = crate::pytext::py_slice_from(&block, start);
        match child {
            None => {
                let text = tree.text_or(element);
                tree.set_text(element, format!("{text}{rest}"));
            }
            Some(child) => {
                let tail = tree.tail_or(child);
                tree.set_tail(child, format!("{tail}{rest}"));
            }
        }
    } else {
        // Disable inline parsing for everything else.
        if tree.text(element).is_none() {
            tree.set_text(element, "");
        }
        let text = tree.text_or(element);
        tree.set_atomic_text(element, text);
        let children = tree.nodes[element].children.clone();
        for child in children {
            parse_element_content(parser, tree, child);
            if let Some(tail) = tree.tail(child).map(str::to_string) {
                if !tail.is_empty() {
                    tree.set_atomic_tail(child, tail);
                }
            }
        }
    }
}

