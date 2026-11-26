//! The inline patterns: backticks, escapes, links, emphasis and raw HTML.
//!
//! The order in which the processors are applied is very important: backticks
//! and escaped characters are handled first so they can preempt any other
//! pattern, then links, then inline HTML, then emphasis.

use crate::core::Markdown;
use crate::tree::{NodeId, Tree};
use fancy_regex::{Captures, Match, Regex};
use std::collections::HashMap;

/// The result of an inline pattern's `handleMatch`.
///
/// `start` and `end` delimit the region of `data` that the node replaces.
pub enum Handled {
    /// The pattern produced a node (or a stashed string).
    Node(StashValue, usize, usize),
    /// The match is not a valid region: the text is left alone and scanning
    /// resumes at the given character index.
    Skip(usize),
    /// No usable match was found at all.
    NoMatch,
}

/// A value stashed by an inline pattern.
pub enum StashValue {
    Element(NodeId),
    Str(String),
}

/// The kinds of inline pattern.
#[derive(Clone, Debug, PartialEq, Eq)]
pub enum PatternKind {
    /// `BacktickInlineProcessor`: code spans.
    Backtick,
    /// `EscapeInlineProcessor`: backslash escapes.
    Escape,
    /// `ReferenceInlineProcessor`: `[text][id]`.
    Reference,
    /// `LinkInlineProcessor`: `[text](url)`.
    Link,
    /// `ImageInlineProcessor`: `![alt](url)`.
    ImageLink,
    /// `ImageReferenceInlineProcessor`: `![alt][id]`.
    ImageReference,
    /// `ShortReferenceInlineProcessor`: `[id]`.
    ShortReference,
    /// `ShortImageReferenceInlineProcessor`: `![id]`.
    ShortImageReference,
    /// `AutolinkInlineProcessor`: `<http://example.com>`.
    Autolink,
    /// `AutomailInlineProcessor`: `<me@example.com>`.
    Automail,
    /// `SubstituteTagInlineProcessor`: hard line breaks.
    SubstituteTag,
    /// `HtmlInlineProcessor`: raw HTML and entities.
    Html,
    /// `DelimiterProcessor`: emphasis and strong.
    EmStrong,
    /// The `smarty` extension's `SubstituteTextPattern`.
    SubstituteText,
    /// The `footnotes` extension's reference pattern.
    FootnoteRef,
    /// The `wikilinks` extension's pattern.
    WikiLink,
}

/// One inline pattern: the compiled expression plus how to handle a match.
#[derive(Clone)]
pub struct InlinePattern {
    pub kind: PatternKind,
    pub re: Regex,
    /// Tags which must not be ancestors of a match for this pattern to run.
    pub ancestor_excludes: Vec<String>,
    /// The tag a `SubstituteTagInlineProcessor` creates.
    pub tag: String,
    /// The replacement a `SubstituteTextPattern` applies.
    pub substitute: Vec<SubstitutePart>,
}

/// One part of a `SubstituteTextPattern` replacement.
#[derive(Clone, Debug)]
pub enum SubstitutePart {
    /// A capture group index.
    Group(usize),
    /// Text which is stashed as raw HTML.
    Text(String),
}

/// The core regular expressions.
pub const NOIMG: &str = r"(?<!\!)";

pub fn backtick_re() -> &'static str {
    r"(?:(?<!\\)((?:\\{2})+)(?=`+)|(?<!\\)`)"
}

pub const ESCAPE_RE: &str = r"\\(.)";

pub fn link_re() -> String {
    format!("{NOIMG}\\[")
}

pub const IMAGE_LINK_RE: &str = r"\!\[";

pub fn autolink_re() -> &'static str {
    r"<((?:[Ff]|[Hh][Tt])[Tt][Pp][Ss]?://[^<>]*)>"
}

pub fn automail_re() -> &'static str {
    r"<([^<> !]+@[^@<> ]+)>"
}

pub const HTML_RE: &str = r#"(<(\/?+[a-zA-Z][^\s"'<>@]*+(?:\s+[^\s"'=<>]++(?:\s*+=\s*+(?:"[^"]*+"|'[^']*+'|[^\s"'=<>]++))?+)*+\s*+/?|!--(?:(?!<!--|-->).)*--|[?](?:(?!<[?]|[?]>).)*[?]|!\[CDATA\[(?:(?!<!\[CDATA\[|\]\]>).)*\]\])>)"#;

pub const ENTITY_RE: &str = r"(&(?:\#[0-9]+|\#x[0-9a-fA-F]+|[a-zA-Z0-9]+);)";

pub const LINE_BREAK_RE: &str = r"  \n";

/// Build the default set of inline patterns for Markdown.
pub fn build_inlinepatterns(md: &mut Markdown) -> Vec<(String, InlinePattern, f64)> {
    let compile = |pattern: &str| crate::pytext::py_compile_s(pattern);
    vec![
        (
            "backtick".to_string(),
            InlinePattern {
                kind: PatternKind::Backtick,
                re: compile(backtick_re()),
                ancestor_excludes: Vec::new(),
                tag: String::new(),
                substitute: Vec::new(),
            },
            190.0,
        ),
        (
            "escape".to_string(),
            InlinePattern {
                kind: PatternKind::Escape,
                re: compile(ESCAPE_RE),
                ancestor_excludes: Vec::new(),
                tag: String::new(),
                substitute: Vec::new(),
            },
            180.0,
        ),
        (
            "reference".to_string(),
            InlinePattern {
                kind: PatternKind::Reference,
                re: compile(&link_re()),
                ancestor_excludes: Vec::new(),
                tag: String::new(),
                substitute: Vec::new(),
            },
            170.0,
        ),
        (
            "link".to_string(),
            InlinePattern {
                kind: PatternKind::Link,
                re: compile(&link_re()),
                ancestor_excludes: Vec::new(),
                tag: String::new(),
                substitute: Vec::new(),
            },
            160.0,
        ),
        (
            "image_link".to_string(),
            InlinePattern {
                kind: PatternKind::ImageLink,
                re: compile(IMAGE_LINK_RE),
                ancestor_excludes: Vec::new(),
                tag: String::new(),
                substitute: Vec::new(),
            },
            150.0,
        ),
        (
            "image_reference".to_string(),
            InlinePattern {
                kind: PatternKind::ImageReference,
                re: compile(IMAGE_LINK_RE),
                ancestor_excludes: Vec::new(),
                tag: String::new(),
                substitute: Vec::new(),
            },
            140.0,
        ),
        (
            "short_reference".to_string(),
            InlinePattern {
                kind: PatternKind::ShortReference,
                re: compile(&link_re()),
                ancestor_excludes: Vec::new(),
                tag: String::new(),
                substitute: Vec::new(),
            },
            130.0,
        ),
        (
            "short_image_ref".to_string(),
            InlinePattern {
                kind: PatternKind::ShortImageReference,
                re: compile(IMAGE_LINK_RE),
                ancestor_excludes: Vec::new(),
                tag: String::new(),
                substitute: Vec::new(),
            },
            125.0,
        ),
        (
            "autolink".to_string(),
            InlinePattern {
                kind: PatternKind::Autolink,
                re: compile(autolink_re()),
                ancestor_excludes: Vec::new(),
                tag: String::new(),
                substitute: Vec::new(),
            },
            120.0,
        ),
        (
            "automail".to_string(),
            InlinePattern {
                kind: PatternKind::Automail,
                re: compile(automail_re()),
                ancestor_excludes: Vec::new(),
                tag: String::new(),
                substitute: Vec::new(),
            },
            110.0,
        ),
        (
            "linebreak".to_string(),
            InlinePattern {
                kind: PatternKind::SubstituteTag,
                re: compile(LINE_BREAK_RE),
                ancestor_excludes: Vec::new(),
                tag: "br".to_string(),
                substitute: Vec::new(),
            },
            100.0,
        ),
        (
            "html".to_string(),
            InlinePattern {
                kind: PatternKind::Html,
                re: compile(HTML_RE),
                ancestor_excludes: Vec::new(),
                tag: String::new(),
                substitute: Vec::new(),
            },
            90.0,
        ),
        (
            "entity".to_string(),
            InlinePattern {
                kind: PatternKind::Html,
                re: compile(ENTITY_RE),
                ancestor_excludes: Vec::new(),
                tag: String::new(),
                substitute: Vec::new(),
            },
            80.0,
        ),
        (
            "em_strong".to_string(),
            InlinePattern {
                kind: PatternKind::EmStrong,
                re: crate::delimiterprocessor::em_strong_re(md),
                ancestor_excludes: Vec::new(),
                tag: String::new(),
                substitute: Vec::new(),
            },
            60.0,
        ),
    ]
}

/// `util.dequote`: remove quotes from around a string.
fn dequote(text: &str) -> String {
    let chars: Vec<char> = text.chars().collect();
    if chars.len() >= 2
        && ((chars[0] == '"' && chars[chars.len() - 1] == '"')
            || (chars[0] == '\'' && chars[chars.len() - 1] == '\''))
    {
        text[1..text.len() - 1].to_string()
    } else {
        text.to_string()
    }
}

/// Replace inline placeholders with the values stashed for them.
///
/// `HtmlInlineProcessor.unescape` and `Pattern.unescape` both reduce a stashed
/// value to its text content.
pub fn unescape_placeholders(
    text: &str,
    stash: &HashMap<String, StashValue>,
    tree: &Tree,
    html: bool,
) -> String {
    if !text.contains('\u{0002}') {
        return text.to_string();
    }
    let re = crate::pytext::py_compile(crate::util::INLINE_PLACEHOLDER_RE);
    re.replace_all(text, |caps: &Captures<'_, str>| {
        let id = caps.get(1).map(|g| g.as_str()).unwrap_or_default();
        match stash.get(id) {
            Some(StashValue::Str(s)) => {
                if html {
                    // Ensure we don't have a placeholder inside a placeholder.
                    format!("\\{s}")
                } else {
                    s.clone()
                }
            }
            Some(StashValue::Element(node)) => {
                if html {
                    crate::serializers::to_html_string(tree, *node, "html")
                } else {
                    // An element: return its text content only.
                    tree.itertext(*node).iter().map(|t| t.s.clone()).collect()
                }
            }
            None => String::new(),
        }
    })
    .to_string()
}

/// The context an inline pattern needs to handle a match.
pub struct PatternContext<'a> {
    pub md: &'a mut Markdown,
    pub tree: &'a mut Tree,
    /// The `stashed_nodes` of the inline tree processor.
    pub stash: &'a mut HashMap<String, StashValue>,
}

impl PatternContext<'_> {
    /// `Pattern.unescape`: replace inline placeholders with the text content of
    /// the stashed values.
    pub fn unescape(&mut self, text: &str) -> String {
        let tree = &*self.tree;
        unescape_placeholders(text, self.stash, tree, false)
    }
}

/// Dispatch `handleMatch` for a pattern.
#[allow(clippy::too_many_lines)]
pub fn handle_match(
    ctx: &mut PatternContext,
    pattern: &InlinePattern,
    caps: &Captures<'_, str>,
    data: &str,
) -> Handled {
    match pattern.kind {
        PatternKind::Backtick => handle_backtick(ctx, caps, data),
        PatternKind::Escape => handle_escape(ctx, caps),
        PatternKind::Reference => handle_reference(ctx, caps, data, false),
        PatternKind::ShortReference => handle_reference(ctx, caps, data, true),
        PatternKind::Link => handle_link(ctx, caps, data, false),
        PatternKind::ImageLink => handle_link(ctx, caps, data, true),
        PatternKind::ImageReference => handle_image_reference(ctx, caps, data, false),
        PatternKind::ShortImageReference => handle_image_reference(ctx, caps, data, true),
        PatternKind::Autolink => handle_autolink(ctx, caps),
        PatternKind::Automail => handle_automail(ctx, caps),
        PatternKind::SubstituteTag => {
            let node = ctx.tree.create(&pattern.tag);
            let (start, end) = match_bounds(caps);
            Handled::Node(StashValue::Element(node), start, end)
        }
        PatternKind::Html => handle_html(ctx, caps),
        PatternKind::SubstituteText => handle_substitute_text(ctx, pattern, caps),
        PatternKind::EmStrong => crate::delimiterprocessor::handle_match(ctx, caps, data),
        PatternKind::FootnoteRef => crate::extensions::footnotes::handle_inline(ctx, caps),
        PatternKind::WikiLink => crate::extensions::wikilinks::handle_inline(ctx, caps),
    }
}

/// The start and end offsets of the whole match, as character indices.
pub fn match_bounds(caps: &Captures<'_, str>) -> (usize, usize) {
    match caps.get(0) {
        Some(m) => (
            crate::pytext::char_index(m.as_str(), m.start()),
            crate::pytext::char_index(m.as_str(), m.end()),
        ),
        None => (0, 0),
    }
}

/// `BacktickInlineProcessor.handleMatch`.
fn handle_backtick(ctx: &mut PatternContext, caps: &Captures<'_, str>, data: &str) -> Handled {
    // A run of escaped backslashes before a backtick is unescaped here.
    if let Some(group) = caps.get(1) {
        let escaped = format!("\u{0002}{}\u{0003}", '\\' as u32);
        let (start, end) = match_bounds(caps);
        return Handled::Node(
            StashValue::Str(group.as_str().replace("\\\\", &escaped)),
            start,
            end,
        );
    }
    let Some(m) = caps.get(0) else {
        return Handled::NoMatch;
    };
    let begin = crate::pytext::char_index(data, m.start());
    match find_code_spans(begin, data) {
        Some((start, end)) => {
            let node = ctx.tree.create("code");
            let content = crate::pytext::py_slice(data, start, end);
            ctx.tree
                .set_atomic_text(node, crate::util::code_escape(&content.trim()));
            Handled::Node(StashValue::Element(node), begin, end + (start - begin))
        }
        None => Handled::NoMatch,
    }
}

/// `BacktickInlineProcessor.find_code_spans`.
fn find_code_spans(start: usize, text: &str) -> Option<(usize, usize)> {
    let chars: Vec<char> = text.chars().collect();
    let last = chars.len();
    let mut start = start;

    // Get the maximum starting ticks.
    let mut max_ticks = 0;
    while start < last && chars[start] == '`' {
        max_ticks += 1;
        start += 1;
    }
    if max_ticks == 0 {
        // This is not ever expected to happen.
        return None;
    }

    let mut longest_span = 0;
    let mut end = 0;

    // Find an ending span of backticks which matches our opening.
    let mut i = start;
    while i < last {
        let mut span_length = 0;
        while i < last && chars[i] == '`' {
            span_length += 1;
            i += 1;
        }
        if span_length == 0 {
            i += 1;
            continue;
        }
        // Did we find the end?
        if max_ticks == span_length {
            return Some((start, i - span_length));
        }
        // Track the longest span of backticks we find as a fallback.
        if span_length > longest_span {
            longest_span = span_length;
            end = i;
        }
    }
    // No exact matching start and end, so adjust the start to match the largest
    // end we could calculate.
    if longest_span > 0 {
        return Some((start - (max_ticks - longest_span), end - longest_span));
    }
    // No suitable pairing could be found.
    None
}

/// `EscapeInlineProcessor.handleMatch`.
fn handle_escape(ctx: &mut PatternContext, caps: &Captures<'_, str>) -> Handled {
    let (start, end) = match_bounds(caps);
    let Some(escaped) = caps.get(1).map(|g| g.as_str()) else {
        return Handled::Skip(end);
    };
    if ctx.md.escaped_chars.contains(&escaped.to_string()) {
        let code = escaped.chars().next().map(|c| c as u32).unwrap_or(0);
        Handled::Node(
            StashValue::Str(format!("\u{0002}{code}\u{0003}")),
            start,
            end,
        )
    } else {
        // The character is not escaped: leave the text as it is and skip it.
        Handled::Skip(end)
    }
}

/// The `[Text]` part of a link: `LinkInlineProcessor.getText`.
fn get_link_text(data: &str, index: usize) -> (String, usize, bool) {
    let chars: Vec<char> = data.chars().collect();
    let mut bracket_count = 1;
    let mut text = String::new();
    let mut index = index;
    for pos in index..chars.len() {
        let c = chars[pos];
        if c == ']' {
            bracket_count -= 1;
        } else if c == '[' {
            bracket_count += 1;
        }
        index += 1;
        if bracket_count == 0 {
            break;
        }
        text.push(c);
    }
    (text, index, bracket_count == 0)
}

/// `LinkInlineProcessor.getLink`: parse the data between the parentheses of
/// `[Text]()`, allowing nested parentheses.
#[allow(clippy::too_many_lines)]
fn get_link(
    ctx: &mut PatternContext,
    data: &str,
    index: usize,
) -> (String, Option<String>, usize, bool) {
    let mut href = String::new();
    let mut title: Option<String> = None;
    let mut handled = false;
    let mut index = index;
    let chars: Vec<char> = data.chars().collect();

    let re_link = crate::pytext::py_compile_s(
        r#"\(\s*(?:(<[^<>]*>)\s*(?:('[^']*'|"[^"]*")\s*)?\))?"#,
    );
    let byte_index = crate::pytext::byte_index(data, index);
    let m = re_link.captures_from_pos(data, byte_index).ok().flatten();
    if let Some(m) = &m {
        if m.get(1).is_some() {
            // Matches `[Text](<link> "title")`.
            let group = m.get(1).map(|g| g.as_str()).unwrap_or_default();
            href = group[1..group.len() - 1].trim().to_string();
            if let Some(group) = m.get(2) {
                let group = group.as_str();
                title = Some(group[1..group.len() - 1].to_string());
            }
            index = crate::pytext::char_index(data, m.get(0).map(|g| g.end()).unwrap_or(0));
            handled = true;
        }
    }
    if !handled {
        if let Some(m) = &m {
            // Track bracket nesting and the index in the string.
            let mut bracket_count = 1;
            let mut backtrack_count = 1;
            let start_index =
                crate::pytext::char_index(data, m.get(0).map(|g| g.end()).unwrap_or(0));
            index = start_index;
            let mut last_bracket: isize = -1;

            // Primary (first found) quote tracking.
            let mut quote: Option<char> = None;
            let mut start_quote: isize = -1;
            let mut exit_quote: isize = -1;
            let mut ignore_matches = false;

            // Secondary (second found) quote tracking.
            let mut alt_quote: Option<char> = None;
            let mut start_alt_quote: isize = -1;
            let mut exit_alt_quote: isize = -1;

            // Track the last character.
            let mut last = ' ';

            let mut pos = index;
            while pos < chars.len() {
                let c = chars[pos];
                if c == '(' {
                    // Count nested `(`: don't increment the bracket count when we
                    // are sure we're in a title.
                    if !ignore_matches {
                        bracket_count += 1;
                    } else if backtrack_count > 0 {
                        backtrack_count -= 1;
                    }
                } else if c == ')' {
                    // Match nested `)` to `(`: don't decrement when we are sure
                    // we are in a title which is unclosed.
                    if (exit_quote != -1 && Some(last) == quote)
                        || (exit_alt_quote != -1 && Some(last) == alt_quote)
                    {
                        bracket_count = 0;
                    } else if !ignore_matches {
                        bracket_count -= 1;
                    } else if backtrack_count > 0 {
                        backtrack_count -= 1;
                        // We've found our backup end location if the title
                        // doesn't resolve.
                        if backtrack_count == 0 {
                            last_bracket = index as isize + 1;
                        }
                    }
                } else if c == '\'' || c == '"' {
                    // A quote has started.
                    if quote.is_none() {
                        // Assume we are now in a title: brackets are quoted, so
                        // there's no need to match them (except the final one).
                        ignore_matches = true;
                        backtrack_count = bracket_count;
                        bracket_count = 1;
                        start_quote = index as isize + 1;
                        quote = Some(c);
                    } else if c != quote.unwrap() && alt_quote.is_none() {
                        // A secondary quote, in case the first doesn't resolve.
                        start_alt_quote = index as isize + 1;
                        alt_quote = Some(c);
                    } else if Some(c) == quote {
                        // Update the primary quote match.
                        exit_quote = index as isize + 1;
                    } else if alt_quote == Some(c) {
                        // Update the secondary quote match.
                        exit_alt_quote = index as isize + 1;
                    }
                }

                index += 1;

                // The link is closed, so break out of the loop.
                if bracket_count == 0 {
                    // Get the title if we closed a title string right before the
                    // link closed.
                    if exit_quote >= 0 && Some(last) == quote {
                        href =
                            crate::pytext::py_slice(data, start_index, (start_quote - 1) as usize);
                        title = Some(crate::pytext::py_slice(
                            data,
                            start_quote as usize,
                            (exit_quote - 1) as usize,
                        ));
                    } else if exit_alt_quote >= 0 && Some(last) == alt_quote {
                        href = crate::pytext::py_slice(
                            data,
                            start_index,
                            (start_alt_quote - 1) as usize,
                        );
                        title = Some(crate::pytext::py_slice(
                            data,
                            start_alt_quote as usize,
                            (exit_alt_quote - 1) as usize,
                        ));
                    } else {
                        href = crate::pytext::py_slice(data, start_index, index - 1);
                    }
                    break;
                }

                if c != ' ' {
                    last = c;
                }
                pos += 1;
            }

            // A title string which never resolves: `[test](link"notitle")`.
            // When we enter a string we stop tracking bracket resolution in the
            // main counter, but we do keep a backup counter until we discover
            // where all brackets might resolve if the title string fails.
            if bracket_count != 0 && backtrack_count == 0 {
                href = crate::pytext::py_slice(data, start_index, (last_bracket - 1) as usize);
                index = last_bracket as usize;
                bracket_count = 0;
            }
            handled = bracket_count == 0;
        }
    }

    if let Some(t) = title {
        let cleaned = ctx.unescape(t.trim());
        let dequoted = dequote(&cleaned);
        title = Some(space_re().replace_all(&dequoted, " ").to_string());
    }
    href = ctx.unescape(&href).trim().to_string();

    (href, title, index, handled)
}

fn space_re() -> &'static Regex {
    static RE: std::sync::OnceLock<Regex> = std::sync::OnceLock::new();
    RE.get_or_init(|| crate::pytext::py_compile(r"\s"))
}

/// `LinkInlineProcessor.handleMatch`.
fn handle_link(ctx: &mut PatternContext, caps: &Captures<'_, str>, data: &str, image: bool) -> Handled {
    let start = crate::pytext::char_index(data, caps.get(0).map(|m| m.start()).unwrap_or(0));
    let index = crate::pytext::char_index(data, caps.get(0).map(|m| m.end()).unwrap_or(0));
    let (text, index, handled) = get_link_text(data, index);
    if !handled {
        return Handled::NoMatch;
    }
    let (href, title, index, handled) = get_link(ctx, data, index);
    if !handled {
        return Handled::NoMatch;
    }
    if image {
        let el = ctx.tree.create("img");
        ctx.tree.set_attr(el, "src", &href);
        if let Some(title) = &title {
            ctx.tree.set_attr(el, "title", title);
        }
        let alt = ctx.unescape(&text);
        ctx.tree.set_attr(el, "alt", &alt);
        Handled::Node(StashValue::Element(el), start, index)
    } else {
        let el = ctx.tree.create("a");
        ctx.tree.set_text(el, text);
        ctx.tree.set_attr(el, "href", &href);
        if let Some(title) = &title {
            ctx.tree.set_attr(el, "title", title);
        }
        Handled::Node(StashValue::Element(el), start, index)
    }
}

/// `ReferenceInlineProcessor.handleMatch`.
fn handle_reference(ctx: &mut PatternContext, caps: &Captures<'_, str>, data: &str, short: bool) -> Handled {
    let start = crate::pytext::char_index(data, caps.get(0).map(|m| m.start()).unwrap_or(0));
    let index = crate::pytext::char_index(data, caps.get(0).map(|m| m.end()).unwrap_or(0));
    let (text, index, handled) = get_link_text(data, index);
    if !handled {
        return Handled::NoMatch;
    }
    let (id, end, handled) = eval_id(data, index, &text, short);
    if !handled {
        return Handled::NoMatch;
    }
    // Clean up line breaks in the id.
    let id = newline_cleanup_re().replace_all(&id, " ").to_string();
    let Some((href, title)) = ctx.md.references.get(&id).cloned() else {
        // Ignore undefined references, leaving the text unchanged.
        return Handled::Skip(end);
    };
    let el = ctx.tree.create("a");
    ctx.tree.set_attr(el, "href", &href);
    if let Some(title) = &title {
        if !title.is_empty() {
            ctx.tree.set_attr(el, "title", title);
        }
    }
    ctx.tree.set_text(el, text);
    Handled::Node(StashValue::Element(el), start, end)
}

fn newline_cleanup_re() -> &'static Regex {
    static RE: std::sync::OnceLock<Regex> = std::sync::OnceLock::new();
    RE.get_or_init(|| crate::pytext::py_compile_m(r"\s+"))
}

/// `ReferenceInlineProcessor.evalId`.
fn eval_id(data: &str, index: usize, text: &str, short: bool) -> (String, usize, bool) {
    if short {
        // The short form `[ref]` uses the text as the id.
        return (text.to_lowercase(), index, true);
    }
    let re_link = crate::pytext::py_compile_s(r"\s?\[([^\]]*)\]");
    let byte_index = crate::pytext::byte_index(data, index);
    match re_link.captures_from_pos(data, byte_index).ok().flatten() {
        None => (String::new(), index, false),
        Some(m) => {
            let id = m.get(1).map(|g| g.as_str()).unwrap_or_default().to_lowercase();
            let end = crate::pytext::char_index(data, m.get(0).map(|g| g.end()).unwrap_or(0));
            let id = if id.is_empty() { text.to_lowercase() } else { id };
            (id, end, true)
        }
    }
}

/// `ImageReferenceInlineProcessor.handleMatch`.
fn handle_image_reference(
    ctx: &mut PatternContext,
    caps: &Captures<'_, str>,
    data: &str,
    short: bool,
) -> Handled {
    let start = crate::pytext::char_index(data, caps.get(0).map(|m| m.start()).unwrap_or(0));
    let index = crate::pytext::char_index(data, caps.get(0).map(|m| m.end()).unwrap_or(0));
    let (text, index, handled) = get_link_text(data, index);
    if !handled {
        return Handled::NoMatch;
    }
    let (id, end, handled) = eval_id(data, index, &text, short);
    if !handled {
        return Handled::NoMatch;
    }
    let id = newline_cleanup_re().replace_all(&id, " ").to_string();
    let Some((href, title)) = ctx.md.references.get(&id).cloned() else {
        // Ignore undefined references, leaving the text unchanged.
        return Handled::Skip(end);
    };
    let el = ctx.tree.create("img");
    ctx.tree.set_attr(el, "src", &href);
    if let Some(title) = &title {
        if !title.is_empty() {
            ctx.tree.set_attr(el, "title", title);
        }
    }
    let alt = ctx.unescape(&text);
    ctx.tree.set_attr(el, "alt", &alt);
    Handled::Node(StashValue::Element(el), start, end)
}

/// `AutolinkInlineProcessor.handleMatch`.
fn handle_autolink(ctx: &mut PatternContext, caps: &Captures<'_, str>) -> Handled {
    let el = ctx.tree.create("a");
    let href = ctx.unescape(caps.get(1).map(|g| g.as_str()).unwrap_or_default());
    ctx.tree.set_attr(el, "href", &href);
    let text = caps.get(1).map(|g| g.as_str()).unwrap_or_default().to_string();
    ctx.tree.set_atomic_text(el, text);
    let (start, end) = match_bounds(caps);
    Handled::Node(StashValue::Element(el), start, end)
}

/// `AutomailInlineProcessor.handleMatch`.
fn handle_automail(ctx: &mut PatternContext, caps: &Captures<'_, str>) -> Handled {
    let el = ctx.tree.create("a");
    let mut email = ctx
        .unescape(caps.get(1).map(|g| g.as_str()).unwrap_or_default())
        .to_string();
    if let Some(stripped) = email.strip_prefix("mailto:") {
        email = stripped.to_string();
    }

    // Each character of the email is replaced by an entity reference, so that
    // address harvesters have to work for their living.
    let letters: String = email
        .chars()
        .map(|letter| crate::util::codepoint2name(letter as u32))
        .collect();
    ctx.tree.set_atomic_text(el, letters);

    let mailto = format!("mailto:{email}");
    let amp = crate::util::amp_substitute();
    let href: String = mailto
        .chars()
        .map(|letter| format!("{amp}#{};", letter as u32))
        .collect();
    ctx.tree.set_attr(el, "href", &href);
    let (start, end) = match_bounds(caps);
    Handled::Node(StashValue::Element(el), start, end)
}

/// `HtmlInlineProcessor.handleMatch`.
fn handle_html(ctx: &mut PatternContext, caps: &Captures<'_, str>) -> Handled {
    let raw = caps.get(1).map(|g| g.as_str()).unwrap_or_default().to_string();
    let unescaped = unescape_placeholders(&raw, ctx.stash, ctx.tree, true);
    // Backslash escapes are undone, restoring the backslashes.
    let rawhtml = unescape_escapes(&unescaped);
    let placeholder = ctx
        .md
        .html_stash
        .store(crate::util::StashedHtml::Text(rawhtml));
    let (start, end) = match_bounds(caps);
    Handled::Node(StashValue::Str(placeholder), start, end)
}

/// The `UnescapeTreeprocessor`'s escape resolution: `STX`, code point, `ETX`.
pub fn unescape_escapes(text: &str) -> String {
    let re = crate::pytext::py_compile(r"\u{0002}(\d+)\u{0003}");
    re.replace_all(text, |caps: &Captures<'_, str>| {
        let code: u32 = caps
            .get(1)
            .map(|g| g.as_str())
            .unwrap_or_default()
            .parse()
            .unwrap_or(0);
        char::from_u32(code).map(String::from).unwrap_or_default()
    })
    .to_string()
}

/// `SubstituteTextPattern.handleMatch`: replace the match with text.
fn handle_substitute_text(
    ctx: &mut PatternContext,
    pattern: &InlinePattern,
    caps: &Captures<'_, str>,
) -> Handled {
    let mut result = String::new();
    for part in &pattern.substitute {
        match part {
            SubstitutePart::Group(index) => {
                if let Some(group) = caps.get(*index) {
                    result.push_str(group.as_str());
                }
            }
            SubstitutePart::Text(text) => {
                let stored = ctx
                    .md
                    .html_stash
                    .store(crate::util::StashedHtml::Text(text.clone()));
                result.push_str(&stored);
            }
        }
    }
    let (start, end) = match_bounds(caps);
    Handled::Node(StashValue::Str(result), start, end)
}

/// Build the default inline patterns registry.
pub fn build_inlinepatterns_registry(md: &mut Markdown) -> crate::registry::Registry<InlinePattern> {
    // `md.delimiters` is created here, as the original does when it registers
    // the `DelimiterProcessor`.
    let delimiters = crate::delimiterprocessor::DelimiterProcessor::new(&[("*", "strong,em", false, false)]);
    let pattern = delimiters.pattern.clone();
    md.delimiters = Some(delimiters);
    md.delimiters
        .as_mut()
        .unwrap()
        .add("_", "strong,em", true, false);
    let mut patterns: Vec<(String, InlinePattern, f64)> = build_inlinepatterns(md);
    // The `_` delimiter is added after the patterns are built, so the
    // `em_strong` pattern must be rebuilt with it.
    if let Some(delimiters) = &md.delimiters {
        let re = crate::pytext::py_compile_s(&delimiters.pattern.clone());
        for (name, pattern, priority) in patterns.iter_mut() {
            if name == "em_strong" {
                pattern.re = re.clone();
            }
            let _ = priority;
        }
    }
    let mut registry: crate::registry::Registry<InlinePattern> = crate::registry::Registry::new();
    for (name, pattern, priority) in patterns {
        registry.register(pattern, &name, priority);
    }
    registry
}
