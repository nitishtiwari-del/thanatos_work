// Python Markdown
//
// A Rust implementation of John Gruber's Markdown, ported from Python-Markdown.
//
// Copyright 2007-2023 The Python Markdown Project (v. 1.7 and later)
// Copyright 2004, 2005, 2006 Yuri Takhteyev (v. 0.2-1.6b)
// Copyright 2004 Manfred Stienstra (the original version)
//
// License: BSD (see LICENSE.md for details).

//! The inline processors, which turn spans of a block into elements.
//!
//! Mirrors `markdown.inlinepatterns`. Each processor gets the whole block under
//! analysis plus a match of its own pattern, and reports the element it built
//! together with the span of the block that element replaces.

use std::rc::Rc;

use crate::core::Md;
use crate::data::entities::CODEPOINT2NAME;
use crate::etree::{ElementId, Text};
use crate::extensions::{footnotes, smarty, wikilinks};
use crate::pyre::{self, Pattern};
use crate::pystr;
use crate::treeprocessors;
use crate::util;

mod delimiters;
pub use delimiters::{Delimiter, DelimiterProcessor};

/// Match not an image: a partial pattern which matches if not preceded by `!`.
pub const NOIMG: &str = r"(?<!\!)";

/// Match backtick quoted string (`` `e=f()` `` or ``` ``e=f("`")`` ```).
pub const BACKTICK_RE: &str = r"(?:(?<!\\)((?:\\{2})+)(?=`+)|(?<!\\)`)";

/// Match a backslash escaped character (`\<` or `\*`).
pub const ESCAPE_RE: &str = r"(?s)\\(.)";

/// Match start of in-line link (`[text](url)`).
pub const LINK_RE: &str = r"(?<!\!)\[";

/// Match start of in-line image link (`![alttxt](url)`).
pub const IMAGE_LINK_RE: &str = r"\!\[";

/// Match an automatic link (`<http://www.example.com>`).
pub const AUTOLINK_RE: &str = r"<((?:[Ff]|[Hh][Tt])[Tt][Pp][Ss]?://[^<>]*)>";

/// Match an automatic email link (`<me@example.com>`).
pub const AUTOMAIL_RE: &str = r"<([^<> !]+@[^@<> ]+)>";

/// Match two spaces at end of line.
pub const LINE_BREAK_RE: &str = r"  \n";

/// Match an HTML entity (`&#38;` or `&#x26;` or `&amp;`).
pub const ENTITY_RE: &str = r"(&(?:\#[0-9]+|\#x[0-9a-fA-F]+|[a-zA-Z0-9]+);)";

/// Match an HTML tag (`<...>`).
///
/// The possessive quantifiers of the Python source are kept: they stop the
/// engine from exploring a quadratic number of ways to split an attribute list.
pub const HTML_RE: &str = concat!(
    // Tag
    r#"(?s)(<(/?+[a-zA-Z][^\s"'<>@]*+(?:\s+[^\s"'=<>]++(?:\s*+=\s*+(?:"[^"]*+"|'[^']*+'|[^\s"'=<>]++))?+)*+\s*+/?|"#,
    // Comment
    r"!--(?:(?!<!--|-->).)*--|",
    // Processing instruction
    r"[?](?:(?!<[?]|[?]>).)*[?]|",
    // `CDATA`
    r"!\[CDATA\[(?:(?!<!\[CDATA\[|\]\]>).)*\]\]",
    ")>)"
);

/// The inline processors this crate provides.
#[derive(Clone, Debug)]
pub enum InlinePattern {
    Backtick(Rc<Pattern>),
    Escape(Rc<Pattern>),
    /// A full reference link or image, `[text][id]` / `![alt][id]`.
    Reference(Rc<Pattern>, RefKind),
    /// A short reference link or image, `[id]` / `![id]`.
    ShortReference(Rc<Pattern>, RefKind),
    Link(Rc<Pattern>),
    Image(Rc<Pattern>),
    Autolink(Rc<Pattern>),
    Automail(Rc<Pattern>),
    /// An element of `tag` with no children.
    SubstituteTag(Rc<Pattern>, &'static str),
    /// Raw inline HTML, stashed and replaced with a placeholder.
    Html(Rc<Pattern>),
    /// Emphasis and strong emphasis.
    Delimiter,
    Footnote(Rc<Pattern>),
    WikiLink(Rc<Pattern>, Rc<wikilinks::WikiConfig>),
    /// A `smarty` substitution.
    SubstituteText(Rc<Pattern>, Rc<smarty::Substitution>),
}

/// Whether a reference produces a link or an image.
#[derive(Copy, Clone, Debug, PartialEq, Eq)]
pub enum RefKind {
    Link,
    Image,
}

/// What a processor produced for the span it matched.
#[derive(Clone, Debug)]
pub enum Node {
    Element(ElementId),
    Text(String),
}

/// Outcome of running one inline processor against a block.
#[derive(Clone, Debug)]
pub enum Handled {
    /// A node replacing `start..end` of the block.
    Node(Node, usize, usize),
    /// Nothing to insert, but `start..end` was consumed.
    Consumed(usize, usize),
    /// The processor declined the match.
    Rejected,
}

/// Build the default set of inline patterns.
///
/// The order matters: backticks and escapes preempt every other pattern, then
/// links (auto-links before inline HTML), then inline HTML, then emphasis.
pub fn build_inlinepatterns(md: &mut Md) {
    let image_re = Rc::new(Pattern::new(IMAGE_LINK_RE));
    let reference_re = Rc::new(Pattern::new(LINK_RE));
    let registry = &mut md.inline_patterns;
    registry.register(
        InlinePattern::Backtick(Rc::new(Pattern::new(BACKTICK_RE))),
        "backtick",
        190.0,
    );
    registry.register(
        InlinePattern::Escape(Rc::new(Pattern::new(ESCAPE_RE))),
        "escape",
        180.0,
    );
    registry.register(
        InlinePattern::Reference(Rc::clone(&reference_re), RefKind::Link),
        "reference",
        170.0,
    );
    registry.register(
        InlinePattern::Link(Rc::new(Pattern::new(LINK_RE))),
        "link",
        160.0,
    );
    registry.register(
        InlinePattern::Image(Rc::clone(&image_re)),
        "image_link",
        150.0,
    );
    registry.register(
        InlinePattern::Reference(Rc::clone(&image_re), RefKind::Image),
        "image_reference",
        140.0,
    );
    registry.register(
        InlinePattern::ShortReference(Rc::clone(&reference_re), RefKind::Link),
        "short_reference",
        130.0,
    );
    registry.register(
        InlinePattern::ShortReference(Rc::clone(&image_re), RefKind::Image),
        "short_image_ref",
        125.0,
    );
    registry.register(
        InlinePattern::Autolink(Rc::new(Pattern::new(AUTOLINK_RE))),
        "autolink",
        120.0,
    );
    registry.register(
        InlinePattern::Automail(Rc::new(Pattern::new(AUTOMAIL_RE))),
        "automail",
        110.0,
    );
    registry.register(
        InlinePattern::SubstituteTag(Rc::new(Pattern::new(LINE_BREAK_RE)), "br"),
        "linebreak",
        100.0,
    );
    registry.register(
        InlinePattern::Html(Rc::new(Pattern::new(HTML_RE))),
        "html",
        90.0,
    );
    registry.register(
        InlinePattern::Html(Rc::new(Pattern::new(ENTITY_RE))),
        "entity",
        80.0,
    );
    registry.register(InlinePattern::Delimiter, "em_strong", 60.0);
    md.ps.delimiters = Some(DelimiterProcessor::new("*", "strong,em", false, false));
    if let Some(delim) = &mut md.ps.delimiters {
        delim.add("_", "strong,em", true, false);
    }
}

/// The pattern a processor searches with.
pub fn pattern_of(p: &InlinePattern, md: &Md) -> Rc<Pattern> {
    match p {
        InlinePattern::Backtick(re)
        | InlinePattern::Escape(re)
        | InlinePattern::Reference(re, _)
        | InlinePattern::ShortReference(re, _)
        | InlinePattern::Link(re)
        | InlinePattern::Image(re)
        | InlinePattern::Autolink(re)
        | InlinePattern::Automail(re)
        | InlinePattern::SubstituteTag(re, _)
        | InlinePattern::Html(re)
        | InlinePattern::Footnote(re)
        | InlinePattern::WikiLink(re, _)
        | InlinePattern::SubstituteText(re, _) => Rc::clone(re),
        InlinePattern::Delimiter => md
            .ps
            .delimiters
            .as_ref()
            .map(|d| d.pattern())
            .unwrap_or_else(|| Rc::new(Pattern::new("(?!)"))),
    }
}

/// Run one inline processor on a match of its pattern.
pub fn handle_match(md: &mut Md, p: &InlinePattern, m: &pyre::Match, data: &str) -> Handled {
    match p {
        InlinePattern::Backtick(_) => handle_backtick(md, m, data),
        InlinePattern::Escape(_) => handle_escape(md, m, data),
        InlinePattern::Reference(_, kind) => handle_reference(md, m, data, *kind, false),
        InlinePattern::ShortReference(_, kind) => handle_reference(md, m, data, *kind, true),
        InlinePattern::Link(_) => handle_link(md, m, data),
        InlinePattern::Image(_) => handle_image(md, m, data),
        InlinePattern::Autolink(_) => handle_autolink(md, m, data),
        InlinePattern::Automail(_) => handle_automail(md, m, data),
        InlinePattern::SubstituteTag(_, tag) => {
            let el = md.arena.element(tag);
            Handled::Node(Node::Element(el), m.start(), m.end())
        }
        InlinePattern::Html(_) => handle_html(md, m, data),
        InlinePattern::Delimiter => delimiters::handle_match(md, m, data),
        InlinePattern::Footnote(_) => footnotes::handle_inline(md, m, data),
        InlinePattern::WikiLink(_, config) => wikilinks::handle_inline(md, config, m, data),
        InlinePattern::SubstituteText(_, sub) => smarty::handle_inline(md, sub, m, data),
    }
}

/// Remove quotes from around a string.
pub fn dequote(string: &str) -> &str {
    if (string.starts_with('"') && string.ends_with('"') && string.len() > 1)
        || (string.starts_with('\'') && string.ends_with('\'') && string.len() > 1)
    {
        &string[1..string.len() - 1]
    } else {
        string
    }
}

// ---------------------------------------------------------------- backticks

/// Find the span of a code span starting at `start`.
fn find_code_spans(start: usize, text: &str) -> Option<(usize, usize)> {
    let bytes = text.as_bytes();
    let last = bytes.len();

    // Get the maximum starting ticks.
    let mut start = start;
    let mut max_ticks = 0usize;
    while start < last && bytes[start] == b'`' {
        max_ticks += 1;
        start += 1;
    }
    if max_ticks == 0 {
        return None;
    }

    let mut longest_span = 0usize;
    let mut end = 0usize;

    // Find an ending span of backticks that matches the opening.
    let mut i = start;
    while i < last {
        let mut span_length = 0usize;
        while i < last && bytes[i] == b'`' {
            span_length += 1;
            i += 1;
        }
        if span_length == 0 {
            i += 1;
            continue;
        }
        if max_ticks == span_length {
            return Some((start, i - span_length));
        }
        // Track the longest span of backticks as a fallback.
        if span_length > longest_span {
            longest_span = span_length;
            end = i;
        }
    }

    // No exact pairing: adjust the start to match the largest end found.
    if longest_span > 0 {
        return Some((start - (max_ticks - longest_span), end - longest_span));
    }
    None
}

fn handle_backtick(md: &mut Md, m: &pyre::Match, data: &str) -> Handled {
    if let Some(escaped) = m.group(data, 1).filter(|g| !g.is_empty()) {
        let bslash = format!("{}{}{}", util::STX, '\\' as u32, util::ETX);
        return Handled::Node(
            Node::Text(escaped.replace("\\\\", &bslash)),
            m.start(),
            m.end(),
        );
    }
    let begin = m.start();
    match find_code_spans(begin, data) {
        Some((start, end)) => {
            let el = md.arena.element("code");
            md.arena[el].text = Some(Text::atomic(util::code_escape(pystr::strip(
                &data[start..end],
            ))));
            Handled::Node(Node::Element(el), begin, end + (start - begin))
        }
        None => Handled::Rejected,
    }
}

// ---------------------------------------------------------------- escapes

fn handle_escape(md: &mut Md, m: &pyre::Match, data: &str) -> Handled {
    let char_ = m.group(data, 1).unwrap_or("");
    let c = char_.chars().next();
    match c.filter(|c| md.escaped_chars.contains(c)) {
        Some(c) => Handled::Node(
            Node::Text(format!("{}{}{}", util::STX, c as u32, util::ETX)),
            m.start(),
            m.end(),
        ),
        None => Handled::Consumed(m.start(), m.end()),
    }
}

// ---------------------------------------------------------------- links

fn re_link() -> Rc<Pattern> {
    thread_local! {
        static RE: Rc<Pattern> =
            Rc::new(Pattern::new(r#"(?s)\(\s*(?:(<[^<>]*>)\s*(?:('[^']*'|"[^"]*")\s*)?\))?"#));
    }
    RE.with(Rc::clone)
}

fn re_title_clean() -> Rc<Pattern> {
    thread_local! {
        static RE: Rc<Pattern> = Rc::new(Pattern::new(r"\s"));
    }
    RE.with(Rc::clone)
}

fn re_ref_link() -> Rc<Pattern> {
    thread_local! {
        static RE: Rc<Pattern> = Rc::new(Pattern::new(r"(?s)\s?\[([^\]]*)\]"));
    }
    RE.with(Rc::clone)
}

fn re_newline_cleanup() -> Rc<Pattern> {
    thread_local! {
        static RE: Rc<Pattern> = Rc::new(Pattern::new(r"(?m)\s+"));
    }
    RE.with(Rc::clone)
}

/// Parse the data between `()` of `[Text]()`, allowing recursive `()`.
#[allow(clippy::too_many_lines)]
fn get_link(md: &Md, data: &str, index: usize) -> (String, Option<String>, usize, bool) {
    let mut href = String::new();
    let mut title: Option<String> = None;
    let mut handled = false;
    let mut index = index;

    let m = re_link().match_at(data, index);
    match m {
        Some(ref m) if m.span(1).is_some() => {
            // Matches `[Text](<link> "title")`.
            let g1 = m.group(data, 1).unwrap_or("");
            href = pystr::strip(&g1[1..g1.len() - 1]).to_string();
            if let Some(g2) = m.group(data, 2) {
                title = Some(g2[1..g2.len() - 1].to_string());
            }
            index = m.end();
            handled = true;
        }
        Some(ref m) => {
            let bytes = data.as_bytes();
            // Track bracket nesting and index in string.
            let mut bracket_count = 1i64;
            let mut backtrack_count = 1i64;
            let start_index = m.end();
            index = start_index;
            let mut last_bracket = -1i64;

            // Primary (first found) quote tracking.
            let mut quote: Option<u8> = None;
            let mut start_quote = -1i64;
            let mut exit_quote = -1i64;
            let mut ignore_matches = false;

            // Secondary (second found) quote tracking.
            let mut alt_quote: Option<u8> = None;
            let mut start_alt_quote = -1i64;
            let mut exit_alt_quote = -1i64;

            let mut last = 0u8;

            for byte in &bytes[start_index..] {
                let c = *byte;
                if c == b'(' {
                    // Do not count nesting when certainly inside a title.
                    if !ignore_matches {
                        bracket_count += 1;
                    } else if backtrack_count > 0 {
                        backtrack_count -= 1;
                    }
                } else if c == b')' {
                    if (exit_quote != -1 && quote == Some(last))
                        || (exit_alt_quote != -1 && alt_quote == Some(last))
                    {
                        bracket_count = 0;
                    } else if !ignore_matches {
                        bracket_count -= 1;
                    } else if backtrack_count > 0 {
                        backtrack_count -= 1;
                        // The backup end location if the title does not resolve.
                        if backtrack_count == 0 {
                            last_bracket = index as i64 + 1;
                        }
                    }
                } else if c == b'\'' || c == b'"' {
                    if quote.is_none() {
                        // Assume a title has started. Brackets are quoted, so
                        // there is no need to match them except the final one.
                        ignore_matches = true;
                        backtrack_count = bracket_count;
                        bracket_count = 1;
                        start_quote = index as i64 + 1;
                        quote = Some(c);
                    } else if Some(c) != quote && alt_quote.is_none() {
                        start_alt_quote = index as i64 + 1;
                        alt_quote = Some(c);
                    } else if Some(c) == quote {
                        exit_quote = index as i64 + 1;
                    } else if alt_quote == Some(c) {
                        exit_alt_quote = index as i64 + 1;
                    }
                }

                index += 1;

                if bracket_count == 0 {
                    // Pick up the title when one closed right before the link did.
                    if exit_quote >= 0 && quote == Some(last) {
                        href = data[start_index..start_quote as usize - 1].to_string();
                        title =
                            Some(data[start_quote as usize..exit_quote as usize - 1].to_string());
                    } else if exit_alt_quote >= 0 && alt_quote == Some(last) {
                        href = data[start_index..start_alt_quote as usize - 1].to_string();
                        title = Some(
                            data[start_alt_quote as usize..exit_alt_quote as usize - 1].to_string(),
                        );
                    } else {
                        href = data[start_index..index - 1].to_string();
                    }
                    break;
                }

                if c != b' ' {
                    last = c;
                }
            }

            // For `[test](link"notitle)`: bracket resolution stops being
            // tracked in the main counter once a string is entered, but the
            // backup counter records where all brackets would resolve if the
            // title string fails to.
            if bracket_count != 0 && backtrack_count == 0 {
                href = data[start_index..last_bracket as usize - 1].to_string();
                index = last_bracket as usize;
                bracket_count = 0;
            }

            handled = bracket_count == 0;
        }
        None => {}
    }

    if let Some(t) = title {
        let unescaped = unescape(md, pystr::strip(&t));
        title = Some(re_title_clean().replace_all_str(dequote(&unescaped), " "));
    }
    let href = pystr::strip(&unescape(md, &href)).to_string();

    (href, title, index, handled)
}

fn handle_link(md: &mut Md, m: &pyre::Match, data: &str) -> Handled {
    let (text, index, handled) = get_bracketed_text(data, m.end());
    if !handled {
        return Handled::Rejected;
    }
    let (href, title, index, handled) = get_link(md, data, index);
    if !handled {
        return Handled::Rejected;
    }
    let el = md.arena.element("a");
    md.arena.set_text(el, text);
    md.arena.set(el, "href", href);
    if let Some(title) = title {
        md.arena.set(el, "title", title);
    }
    Handled::Node(Node::Element(el), m.start(), index)
}

fn handle_image(md: &mut Md, m: &pyre::Match, data: &str) -> Handled {
    let (text, index, handled) = get_bracketed_text(data, m.end());
    if !handled {
        return Handled::Rejected;
    }
    let (src, title, index, handled) = get_link(md, data, index);
    if !handled {
        return Handled::Rejected;
    }
    let el = md.arena.element("img");
    md.arena.set(el, "src", src);
    if let Some(title) = title {
        md.arena.set(el, "title", title);
    }
    let alt = unescape(md, &text);
    md.arena.set(el, "alt", alt);
    Handled::Node(Node::Element(el), m.start(), index)
}

fn handle_reference(
    md: &mut Md,
    m: &pyre::Match,
    data: &str,
    kind: RefKind,
    short: bool,
) -> Handled {
    let (text, index, handled) = get_bracketed_text(data, m.end());
    if !handled {
        return Handled::Rejected;
    }
    let (id, end) = if short {
        (text.to_lowercase(), index)
    } else {
        match re_ref_link().match_at(data, index) {
            Some(lm) => {
                let mut id = lm.group(data, 1).unwrap_or("").to_lowercase();
                if id.is_empty() {
                    id = text.to_lowercase();
                }
                (id, lm.end())
            }
            None => return Handled::Rejected,
        }
    };
    // Clean up line breaks in the id.
    let id = re_newline_cleanup().replace_all_str(&id, " ");
    let Some((href, title)) = md.references.get(&id).cloned() else {
        // Ignore undefined references, but consume the span so the pattern is
        // not retried at the same place.
        return Handled::Consumed(m.start(), end);
    };
    let el = match kind {
        RefKind::Link => {
            let el = md.arena.element("a");
            md.arena.set(el, "href", href);
            if let Some(title) = title.filter(|t| !t.is_empty()) {
                md.arena.set(el, "title", title);
            }
            md.arena.set_text(el, text);
            el
        }
        RefKind::Image => {
            let el = md.arena.element("img");
            md.arena.set(el, "src", href);
            if let Some(title) = title.filter(|t| !t.is_empty()) {
                md.arena.set(el, "title", title);
            }
            let alt = unescape(md, &text);
            md.arena.set(el, "alt", alt);
            el
        }
    };
    Handled::Node(Node::Element(el), m.start(), end)
}

// ---------------------------------------------------------------- auto links

fn handle_autolink(md: &mut Md, m: &pyre::Match, data: &str) -> Handled {
    let group = m.group(data, 1).unwrap_or("").to_string();
    let el = md.arena.element("a");
    let href = unescape(md, &group);
    md.arena.set(el, "href", href);
    md.arena[el].text = Some(Text::atomic(group));
    Handled::Node(Node::Element(el), m.start(), m.end())
}

/// Entity definition by code point, or a numeric reference when undefined.
fn codepoint2name(code: u32) -> String {
    match CODEPOINT2NAME.binary_search_by_key(&code, |e| e.0) {
        Ok(i) => format!("{}{};", util::AMP_SUBSTITUTE, CODEPOINT2NAME[i].1),
        Err(_) => format!("{}#{};", util::AMP_SUBSTITUTE, code),
    }
}

fn handle_automail(md: &mut Md, m: &pyre::Match, data: &str) -> Handled {
    let el = md.arena.element("a");
    let email = unescape(md, m.group(data, 1).unwrap_or(""));
    let email = email.strip_prefix("mailto:").unwrap_or(&email).to_string();

    let text: String = email.chars().map(|c| codepoint2name(c as u32)).collect();
    md.arena[el].text = Some(Text::atomic(text));

    let mailto: String = format!("mailto:{email}")
        .chars()
        .map(|c| format!("{}#{};", util::AMP_SUBSTITUTE, c as u32))
        .collect();
    md.arena.set(el, "href", mailto);
    Handled::Node(Node::Element(el), m.start(), m.end())
}

// ---------------------------------------------------------------- raw html

fn handle_html(md: &mut Md, m: &pyre::Match, data: &str) -> Handled {
    let raw = m.group(data, 1).unwrap_or("").to_string();
    let rawhtml = backslash_unescape(&unescape_html(md, &raw));
    let placeholder = md.stash.store_text(rawhtml);
    Handled::Node(Node::Text(placeholder), m.start(), m.end())
}

/// Replace inline placeholders with the text content of the stashed nodes.
///
/// Stands in for `Pattern.unescape`.
pub fn unescape(md: &Md, text: &str) -> String {
    let re = treeprocessors::inline_placeholder_re();
    re.replace_all(text, |m| {
        let id = m.group(text, 1).unwrap_or("");
        md.inline.stashed_nodes.get(id).map(|node| match node {
            Node::Text(s) => s.clone(),
            Node::Element(el) => md.arena.itertext(*el),
        })
    })
}

/// Replace inline placeholders with serialized HTML or backslash escapes.
///
/// Stands in for `HtmlInlineProcessor.unescape`.
fn unescape_html(md: &Md, text: &str) -> String {
    let re = treeprocessors::inline_placeholder_re();
    re.replace_all(text, |m| {
        let id = m.group(text, 1).unwrap_or("");
        md.inline.stashed_nodes.get(id).map(|node| match node {
            // Ensure there is no placeholder inside a placeholder.
            Node::Element(el) => unescape_html(md, &md.serialize(*el)),
            Node::Text(s) => format!("\\{s}"),
        })
    })
}

/// Undo the backslash escapes that `EscapeInlineProcessor` introduced.
fn backslash_unescape(text: &str) -> String {
    treeprocessors::unescape_re().replace_all(text, |m| {
        let code: u32 = m.group(text, 1).unwrap_or("0").parse().unwrap_or(0);
        char::from_u32(code).map(|c| c.to_string())
    })
}

/// Pattern source of `HTML_STRICT_RE`, used when `smarty` educates angled quotes.
pub fn html_strict_re() -> String {
    // Python's `\>` is a literal, which in this dialect `>` already is.
    format!(r"{HTML_RE}(?!>)")
}

/// The characters of `data` between `[` and its matching `]`.
///
/// This is `LinkInlineProcessor.getText`, which counts nested brackets.
pub fn get_bracketed_text(data: &str, index: usize) -> (String, usize, bool) {
    let bytes = data.as_bytes();
    let start = index;
    let mut bracket_count = 1i64;
    let mut index = index;
    for byte in &bytes[start..] {
        match byte {
            b']' => bracket_count -= 1,
            b'[' => bracket_count += 1,
            _ => {}
        }
        index += 1;
        if bracket_count == 0 {
            break;
        }
    }
    let closed = bracket_count == 0;
    let text_end = if closed { index - 1 } else { index };
    (data[start..text_end].to_string(), index, closed)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn code_span_pairing_prefers_equal_runs() {
        assert_eq!(find_code_spans(0, "``a``"), Some((2, 3)));
        assert_eq!(find_code_spans(0, "`a`"), Some((1, 2)));
        assert_eq!(find_code_spans(0, "`a"), None);
    }

    #[test]
    fn bracketed_text_counts_nesting() {
        assert_eq!(
            get_bracketed_text("[a[b]c]d", 1),
            ("a[b]c".to_string(), 7, true)
        );
        assert_eq!(get_bracketed_text("[ab", 1), ("ab".to_string(), 3, false));
    }

    #[test]
    fn dequote_needs_both_quotes() {
        assert_eq!(dequote("\"a\""), "a");
        assert_eq!(dequote("\"a"), "\"a");
        assert_eq!(dequote("\""), "\"");
    }
}
