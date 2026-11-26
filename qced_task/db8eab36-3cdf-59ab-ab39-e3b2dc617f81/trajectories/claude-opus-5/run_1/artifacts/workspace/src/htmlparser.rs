// Python Markdown
//
// A Rust implementation of John Gruber's Markdown, ported from Python-Markdown.
//
// Copyright 2007-2023 The Python Markdown Project (v. 1.7 and later)
//
// License: BSD (see LICENSE.md for details).

//! Extraction of raw HTML from the source text.
//!
//! Mirrors `markdown.htmlparser`, which imports a copy of
//! [`html.parser.HTMLParser`] and monkey-patches it heavily. The patches are
//! folded into the patterns below: processing instructions must close with
//! `?>`, entity references must carry a semicolon, backticks may not appear in
//! tag or attribute names, and `</>` is captured so it can be emitted as data.
//!
//! The scanner is a direct port rather than a rewrite because Python-Markdown
//! depends on its exact position bookkeeping: `HTMLExtractor` consults
//! `getpos()` and the undecoded buffer to decide whether a construct starts a
//! raw block.
//!
//! [`html.parser.HTMLParser`]: https://docs.python.org/3/library/html.parser.html

use std::sync::OnceLock;

use crate::core::Md;
use crate::etree::ElementId;
use crate::extensions::md_in_html;
use crate::html;
use crate::pyre::{self, Pattern};
use crate::pystr;
use crate::serializers::Format;

/// Elements parsed in RAWTEXT mode.
pub const CDATA_CONTENT_ELEMENTS: &[&str] =
    &["script", "style", "xmp", "iframe", "noembed", "noframes"];

/// Elements which never have an end tag and so cannot contain a comment.
pub const VOID_TAGS: &[&str] = &[
    "area", "base", "br", "col", "embed", "hr", "img", "input", "link", "meta", "param", "source",
    "track", "wbr",
];

macro_rules! pattern {
    ($name:ident, $src:expr) => {
        fn $name() -> &'static Pattern {
            static RE: OnceLock<Pattern> = OnceLock::new();
            RE.get_or_init(|| Pattern::new($src))
        }
    };
}

pattern!(interesting_normal, "[&<]");
pattern!(charref, "&#(?:[0-9]+|[xX][0-9a-fA-F]+)[^0-9a-fA-F]");
// Patched to sneak `</>` through so it can be processed as data.
pattern!(starttagopen, "<[a-zA-Z]|</>");
pattern!(endtagopen, "</[a-zA-Z]?");
// Patched to only accept `?>` to close processing instructions.
pattern!(piclose, r"\?>");
// Patched to only recognize entity references with a closing semicolon.
pattern!(entityref, r"&([a-zA-Z][-.a-zA-Z0-9]*);");
pattern!(commentclose, "--!?>");
pattern!(
    tagfind_tolerant,
    r"([a-zA-Z][^\t\n\r\f />]*)(?:[\t\n\r\f ]|/(?!>))*"
);
pattern!(
    attrfind_tolerant,
    concat!(
        r#"((?<=['"\t\n\r\f /])[^\t\n\r\f />][^\t\n\r\f /=>]*)"#,
        r#"([\t\n\r\f ]*=[\t\n\r\f ]*('[^']*'|"[^"]*"|(?!['"])[^>\t\n\r\f ]*))?"#,
        r"(?:[\t\n\r\f ]|/(?!>))*"
    )
);
// Patched to not accept a backtick in a tag name, attribute name or bare value.
pattern!(
    locatetagend,
    concat!(
        r"[a-zA-Z][^`\t\n\r\f />]*",
        r"[\t\n\r\f /]*",
        r#"(?:(?<=['"\t\n\r\f /])[^`\t\n\r\f />][^\t\n\r\f /=>]*"#,
        r#"(?:=(?:'[^']*'|"[^"]*"|(?!['"])[^>\t\n\r\f ]*))?"#,
        r"[\t\n\r\f /]*",
        r")*>?"
    )
);
// Match a blank line at the start of a block of text (two newlines), possibly
// preceded by additional whitespace.
pattern!(blank_line_re, r"^([ ]*\n){2}");
// Match a blank line anywhere in a run of text.
pattern!(inner_blank_line_re, r"\n[ \t]*\n");

/// `true` when a blank line starts the text at `pos`.
///
/// The pattern is anchored, so it is applied to the slice from `pos` the way
/// the original applies it to a slice of the undecoded buffer.
pub fn blank_line_at(text: &str, pos: usize) -> bool {
    pos <= text.len() && blank_line_re().match_str(&text[pos..]).is_some()
}

/// `true` when a blank line occurs anywhere in `text`.
pub fn has_inner_blank_line(text: &str) -> bool {
    inner_blank_line_re().is_match(text)
}

/// The part of `text` before its first blank line.
pub fn before_inner_blank_line(text: &str) -> &str {
    inner_blank_line_re().split_once(text).0
}

/// What the `interesting` pattern is in the current mode.
#[derive(Clone, Debug)]
enum Interesting {
    Normal,
    Cdata(Pattern),
}

/// Attributes of a start tag; a value of `None` is a valueless attribute.
pub type Attrs = Vec<(String, Option<String>)>;

/// Extract raw HTML from text.
///
/// The raw HTML is stored in the stash of the `Md` instance and the remaining
/// text is collected in `cleandoc`.
pub struct HtmlExtractor<'a> {
    pub md: &'a mut Md,
    rawdata: String,
    interesting: Interesting,
    cdata_elem: Option<String>,
    lineno: usize,
    offset: usize,
    starttag_text: Option<String>,

    /// Block tags that should contain no content (self closing).
    empty_tags: Vec<&'static str>,
    inraw: bool,
    intail: bool,
    /// When `inraw`, the stack of open tags.
    stack: Vec<String>,
    /// Unclosed raw inline tags in the current paragraph.
    inline_stack: Vec<String>,
    cache: Vec<String>,
    pub cleandoc: Vec<String>,
    lineno_start_cache: Vec<usize>,

    /// `md_in_html` state; `None` for the plain extractor.
    pub extra: Option<md_in_html::ExtraState>,
}

impl<'a> HtmlExtractor<'a> {
    /// Create an extractor for `md`, optionally with the `md_in_html` behaviour.
    pub fn new(md: &'a mut Md, extra: bool) -> HtmlExtractor<'a> {
        HtmlExtractor {
            md,
            rawdata: String::new(),
            interesting: Interesting::Normal,
            cdata_elem: None,
            lineno: 1,
            offset: 0,
            starttag_text: None,
            empty_tags: vec!["hr"],
            inraw: false,
            intail: false,
            stack: Vec::new(),
            inline_stack: Vec::new(),
            cache: Vec::new(),
            cleandoc: Vec::new(),
            lineno_start_cache: vec![0],
            extra: extra.then(md_in_html::ExtraState::new),
        }
    }

    /// Feed the whole document and flush any buffered data.
    pub fn run(&mut self, source: &str) {
        self.rawdata.push_str(source);
        self.goahead(false);
        self.goahead(true);
        // Handle any unclosed tags.
        if !self.cache.is_empty() {
            let html = std::mem::take(&mut self.cache).concat();
            let placeholder = self.md.stash.store_text(html);
            self.cleandoc.push(placeholder);
        }
        // `HTMLExtractorExtra.close` then closes the outermost unclosed
        // element, which closes all unclosed children with it.
        if let Some(tag) = self.extra.as_ref().and_then(|e| e.mdstack.first().cloned()) {
            self.handle_endtag(&tag);
        }
    }

    // ------------------------------------------------------------ positions

    /// Update the line number and offset for the span `i..j`.
    fn updatepos(&mut self, i: usize, j: usize) -> usize {
        if i >= j {
            return j;
        }
        let span = &self.rawdata[i..j];
        let nlines = span.matches('\n').count();
        if nlines > 0 {
            self.lineno += nlines;
            let pos = i + span.rfind('\n').expect("there is at least one newline");
            self.offset = j - (pos + 1);
        } else {
            self.offset += j - i;
        }
        j
    }

    /// Index in `rawdata` of the start of the current line.
    fn line_offset(&mut self) -> usize {
        while self.lineno_start_cache.len() < self.lineno {
            let last = *self.lineno_start_cache.last().expect("never empty");
            let lf_pos = match self.rawdata[last.min(self.rawdata.len())..].find('\n') {
                Some(i) => last + i,
                // No more newlines: use the end of the raw data as the start of
                // the line beyond the end.
                None => self.rawdata.len(),
            };
            self.lineno_start_cache.push(lf_pos + 1);
        }
        self.lineno_start_cache[self.lineno - 1]
    }

    /// Current position in `rawdata`.
    pub fn pos(&mut self) -> usize {
        self.line_offset() + self.offset
    }

    /// `true` when the current position is at the start of a line, allowing up
    /// to three leading spaces.
    pub fn at_line_start(&mut self) -> bool {
        if self.offset == 0 {
            return true;
        }
        if self.offset > 3 {
            return false;
        }
        let start = self.line_offset().min(self.rawdata.len());
        let end = (start + self.offset).min(self.rawdata.len());
        pystr::strip(&self.rawdata[start..end]).is_empty()
    }

    // ------------------------------------------------------------ cdata mode

    fn set_cdata_mode(&mut self, elem: &str) {
        let elem = elem.to_lowercase();
        self.interesting = Interesting::Cdata(Pattern::new(&format!(
            r"(?i)</{}(?=[\t\n\r\f />])",
            pyre::escape(&elem)
        )));
        self.cdata_elem = Some(elem);
    }

    /// `HTMLExtractor.clear_cdata_mode`.
    pub fn clear_cdata_mode(&mut self) {
        self.interesting = Interesting::Normal;
        self.cdata_elem = None;
    }

    fn interesting_search(&self, from: usize) -> Option<usize> {
        match &self.interesting {
            Interesting::Normal => interesting_normal().search_at(&self.rawdata, from),
            Interesting::Cdata(re) => re.search_at(&self.rawdata, from),
        }
        .map(|m| m.start())
    }

    // ------------------------------------------------------------ scanner

    /// Handle data as far as reasonable.
    #[allow(clippy::too_many_lines)]
    fn goahead(&mut self, end: bool) {
        let rawdata = self.rawdata.clone();
        let n = rawdata.len();
        let mut i = 0usize;
        while i < n {
            let j = match self.interesting_search(i) {
                Some(j) => j,
                None => {
                    if self.cdata_elem.is_some() {
                        break;
                    }
                    n
                }
            };
            if i < j {
                self.handle_data(&rawdata[i..j]);
            }
            i = self.updatepos(i, j);
            if i == n {
                break;
            }
            if rawdata[i..].starts_with('<') {
                let k = if starttagopen().match_at(&rawdata, i).is_some() {
                    self.parse_starttag(i)
                } else if rawdata[i..].starts_with("</") {
                    self.parse_endtag(i)
                } else if rawdata[i..].starts_with("<!--") {
                    self.parse_comment(i)
                } else if rawdata[i..].starts_with("<?") {
                    self.parse_pi(i)
                } else if rawdata[i..].starts_with("<!") {
                    self.parse_html_declaration(i)
                } else if i + 1 < n || end {
                    self.handle_data("<");
                    (i + 1) as isize
                } else {
                    break;
                };
                let k = if k < 0 {
                    if !end {
                        break;
                    }
                    if starttagopen().match_at(&rawdata, i).is_some() {
                        // Nothing to report.
                    } else if rawdata[i..].starts_with("</") {
                        if i + 2 == n {
                            self.handle_data("</");
                        } else if endtagopen().match_at(&rawdata, i).is_some() {
                            // Nothing to report.
                        } else {
                            self.handle_comment(&rawdata[i + 2..]);
                        }
                    } else if rawdata[i..].starts_with("<!--") {
                        let mut j = n;
                        for suffix in ["--!", "--", "-"] {
                            if rawdata[i + 4..].ends_with(suffix) {
                                j -= suffix.len();
                                break;
                            }
                        }
                        self.handle_comment(&rawdata[i + 4..j]);
                    } else if rawdata[i..].starts_with("<![CDATA[") {
                        self.unknown_decl(&rawdata[i + 3..]);
                    } else if lower_starts_with(&rawdata, i, 9, "<!doctype") {
                        self.handle_decl(&rawdata[i + 2..]);
                    } else if rawdata[i..].starts_with("<!") {
                        self.handle_comment(&rawdata[i + 2..]);
                    } else if rawdata[i..].starts_with("<?") {
                        self.handle_pi(&rawdata[i + 2..]);
                    }
                    n
                } else {
                    k as usize
                };
                i = self.updatepos(i, k);
            } else if rawdata[i..].starts_with("&#") {
                match charref().match_at(&rawdata, i) {
                    Some(m) => {
                        // The pattern ends on one character which is not part
                        // of the reference, and that character may be
                        // multi-byte, so drop it by character.
                        let text = m.as_str(&rawdata);
                        let mut chars = text.chars();
                        chars.next();
                        chars.next();
                        chars.next_back();
                        let name: String = chars.collect();
                        self.handle_charref(&name);
                        let mut k = m.end();
                        if !rawdata[k - 1..].starts_with(';') {
                            k -= 1;
                        }
                        i = self.updatepos(i, k);
                        continue;
                    }
                    None => {
                        if rawdata[i..].contains(';') {
                            // Bail by consuming `&#`.
                            self.handle_data(&rawdata[i..i + 2]);
                            i = self.updatepos(i, i + 2);
                        }
                        break;
                    }
                }
            } else if rawdata[i..].starts_with('&') {
                match entityref().match_at(&rawdata, i) {
                    Some(m) => {
                        let name = m.group(&rawdata, 1).unwrap_or("").to_string();
                        self.handle_entityref(&name);
                        i = self.updatepos(i, m.end());
                        continue;
                    }
                    // The patched `incomplete` pattern is the entity reference
                    // pattern, so the incomplete branch can never be taken.
                    None if i + 1 < n => {
                        self.handle_data("&");
                        i = self.updatepos(i, i + 1);
                    }
                    None => break,
                }
            } else {
                unreachable!("the interesting pattern only matches `<` and `&`");
            }
        }
        if end && i < n {
            self.handle_data(&rawdata[i..n]);
            i = self.updatepos(i, n);
        }
        self.rawdata = rawdata[i..].to_string();
    }

    // ------------------------------------------------------------ constructs

    /// Parse HTML declarations, returning the end or `-1` if not terminated.
    fn parse_html_declaration(&mut self, i: usize) -> isize {
        let in_block = self.at_line_start() || self.intail || self.extra_in_md();
        if in_block {
            let rawdata = self.rawdata.clone();
            if rawdata[i..].starts_with("<![") && !rawdata[i..].starts_with("<![CDATA[") {
                // Python bug `gh-77057` makes the standard library mis-handle
                // `<![` sections, so the bogus comment path is taken instead.
                let result = self.parse_bogus_comment(i);
                if result == -1 {
                    self.handle_data(&rawdata[i..i + 1]);
                    return (i + 1) as isize;
                }
                return result;
            }
            return self.base_parse_html_declaration(i);
        }
        // Not the beginning of a raw block, so treat as plain data and avoid
        // consuming any tags which may follow.
        self.handle_data("<!");
        (i + 2) as isize
    }

    fn base_parse_html_declaration(&mut self, i: usize) -> isize {
        let rawdata = self.rawdata.clone();
        if rawdata[i..].starts_with("<!--") {
            return self.parse_comment(i);
        }
        if rawdata[i..].starts_with("<![CDATA[") {
            return match rawdata[i + 9..].find("]]>") {
                Some(rel) => {
                    let j = i + 9 + rel;
                    self.unknown_decl(&rawdata[i + 3..j]);
                    (j + 3) as isize
                }
                None => -1,
            };
        }
        if lower_starts_with(&rawdata, i, 9, "<!doctype") {
            return match rawdata[i + 9..].find('>') {
                Some(rel) => {
                    let gtpos = i + 9 + rel;
                    self.handle_decl(&rawdata[i + 2..gtpos]);
                    (gtpos + 1) as isize
                }
                None => -1,
            };
        }
        if rawdata[i..].starts_with("<![") {
            return match rawdata[i + 3..].find('>') {
                Some(rel) => {
                    let j = i + 3 + rel;
                    if rawdata.as_bytes()[j - 1] == b']' {
                        self.unknown_decl(&rawdata[i + 3..j - 1]);
                    } else {
                        self.handle_comment(&rawdata[i + 2..j]);
                    }
                    (j + 1) as isize
                }
                None => -1,
            };
        }
        self.parse_bogus_comment(i)
    }

    /// Parse a comment, returning the end or `-1` if not terminated.
    fn parse_comment(&mut self, i: usize) -> isize {
        let rawdata = self.rawdata.clone();
        match commentclose().search_at(&rawdata, i + 4) {
            Some(m) => {
                self.handle_comment(&rawdata[i + 4..m.start()]);
                m.end() as isize
            }
            None => {
                self.handle_data("<");
                (i + 1) as isize
            }
        }
    }

    /// Parse a bogus comment, passing it through unaltered.
    fn parse_bogus_comment(&mut self, i: usize) -> isize {
        let rawdata = self.rawdata.clone();
        let Some(rel) = rawdata[i + 2..].find('>') else {
            return -1;
        };
        let pos = i + 2 + rel + 1;
        self.handle_empty_tag(&rawdata[i..pos], false);
        pos as isize
    }

    /// Parse a processing instruction, returning the end or `-1`.
    fn parse_pi(&mut self, i: usize) -> isize {
        if self.at_line_start() || self.intail || self.extra_in_md() {
            let rawdata = self.rawdata.clone();
            return match piclose().search_at(&rawdata, i + 2) {
                Some(m) => {
                    self.handle_pi(&rawdata[i + 2..m.start()]);
                    m.end() as isize
                }
                None => -1,
            };
        }
        // Not the beginning of a raw block, so treat as plain data.
        self.handle_data("<?");
        (i + 2) as isize
    }

    /// Check for a complete start tag, returning its end or `-1`.
    fn check_for_whole_start_tag(&self, i: usize) -> isize {
        let m = locatetagend()
            .match_at(&self.rawdata, i + 1)
            .expect("the pattern can match empty");
        let j = m.end();
        if self.rawdata.as_bytes()[j - 1] != b'>' {
            return -1;
        }
        j as isize
    }

    /// Parse a start tag, returning its end or `-1`.
    fn parse_starttag(&mut self, i: usize) -> isize {
        let rawdata = self.rawdata.clone();
        // `</>` is not a real tag, so treat it as normal data.
        if rawdata[i..].starts_with("</>") {
            self.handle_data(&rawdata[i..i + 3]);
            return (i + 3) as isize;
        }

        self.starttag_text = None;
        let endpos = self.check_for_whole_start_tag(i);
        if endpos < 0 {
            self.handle_data(&rawdata[i..i + 1]);
            return (i + 1) as isize;
        }
        let endpos = endpos as usize;
        self.starttag_text = Some(rawdata[i..endpos].to_string());

        let mut attrs: Attrs = Vec::new();
        let m = tagfind_tolerant()
            .match_at(&rawdata, i + 1)
            .expect("checked by `check_for_whole_start_tag`");
        let mut k = m.end();
        let tag = m.group(&rawdata, 1).unwrap_or("").to_lowercase();
        while k < endpos {
            let Some(m) = attrfind_tolerant().match_at(&rawdata, k) else {
                break;
            };
            let attrname = m.group(&rawdata, 1).unwrap_or("");
            let rest = m.group(&rawdata, 2);
            let mut attrvalue = m.group(&rawdata, 3).map(|v| v.to_string());
            if rest.is_none() {
                attrvalue = None;
            } else if let Some(v) = &attrvalue {
                let quoted = (v.starts_with('\'') && v.ends_with('\''))
                    || (v.starts_with('"') && v.ends_with('"'));
                if quoted && v.len() >= 2 {
                    attrvalue = Some(v[1..v.len() - 1].to_string());
                }
            }
            let attrvalue = match attrvalue {
                Some(v) if !v.is_empty() => Some(html::unescape(&v)),
                other => other,
            };
            attrs.push((attrname.to_lowercase(), attrvalue));
            k = m.end();
        }

        let endtext = pystr::strip(&rawdata[k..endpos]);
        if endtext != ">" && endtext != "/>" {
            self.handle_data(&rawdata[i..endpos]);
            return endpos as isize;
        }
        if endtext.ends_with("/>") {
            // XHTML-style empty tag: `<span attr="value" />`.
            self.handle_startendtag(&tag, attrs);
        } else {
            // The cdata mode is set first so `handle_starttag` can override it
            // when the tag turns out to be inside a code span.
            if CDATA_CONTENT_ELEMENTS.contains(&tag.as_str()) {
                self.set_cdata_mode(&tag);
            }
            self.handle_starttag(&tag, attrs);
        }
        endpos as isize
    }

    /// Parse an end tag, returning its end or `-1`.
    fn parse_endtag(&mut self, i: usize) -> isize {
        let rawdata = self.rawdata.clone();
        // Treat `</x` as data unless `x` is an ASCII letter. The original
        // looks at the third character; a byte is enough, because the first
        // byte of a multi-byte character is never an ASCII letter either.
        let third = rawdata.as_bytes().get(i + 2);
        let is_data = !third.is_some_and(u8::is_ascii_alphabetic);
        let pos = if is_data {
            -1
        } else {
            self.base_parse_endtag(i)
        };
        if pos == -1 {
            self.handle_data(&rawdata[i..i + 2]);
            return (i + 2) as isize;
        }
        pos
    }

    fn base_parse_endtag(&mut self, i: usize) -> isize {
        let rawdata = self.rawdata.clone();
        if !rawdata[i + 2..].contains('>') {
            return -1;
        }
        // The patched `endtagopen` makes the trailing letter optional, so the
        // bogus comment branch of the standard library is unreachable.
        let m = locatetagend()
            .match_at(&rawdata, i + 2)
            .expect("the pattern can match empty");
        let j = m.end();
        if rawdata.as_bytes()[j - 1] != b'>' {
            return -1;
        }
        let m = tagfind_tolerant()
            .match_at(&rawdata, i + 2)
            .expect("the caller checked for a letter");
        let tag = m.group(&rawdata, 1).unwrap_or("").to_lowercase();
        self.handle_endtag(&tag);
        self.clear_cdata_mode();
        j as isize
    }

    // ------------------------------------------------------------ handlers

    /// Full source of the current start tag.
    pub fn starttag_text(&self) -> String {
        self.starttag_text.clone().unwrap_or_default()
    }

    /// Text of the end tag at the current position.
    pub fn endtag_text(&mut self, tag: &str) -> String {
        let start = self.pos().min(self.rawdata.len());
        match self.rawdata[start..].find('>') {
            Some(rel) => self.rawdata[start..start + rel + 1].to_string(),
            // Failed to extract from the raw data; assume well formed.
            None => format!("</{tag}>"),
        }
    }

    /// `true` when the `md_in_html` extractor is inside a Markdown element.
    fn extra_in_md(&self) -> bool {
        self.extra
            .as_ref()
            .map(|e| !e.mdstack.is_empty())
            .unwrap_or(false)
    }

    fn handle_starttag(&mut self, tag: &str, attrs: Attrs) {
        if self.extra.is_some() {
            md_in_html::handle_starttag(self, tag, attrs);
            return;
        }
        self.base_handle_starttag(tag, attrs);
    }

    /// `HTMLExtractor.handle_starttag`.
    pub fn base_handle_starttag(&mut self, tag: &str, attrs: Attrs) {
        // Tags which should always be empty do not specify a closing tag.
        if self.empty_tags.contains(&tag) {
            self.handle_startendtag(tag, attrs);
            return;
        }

        if self.md.is_block_level(tag) && (self.intail || (self.at_line_start() && !self.inraw)) {
            // Started a new raw block: prepare the stack.
            self.inraw = true;
            self.cleandoc.push("\n".to_string());
        }

        let text = self.starttag_text();
        if self.inraw {
            self.stack.push(tag.to_string());
            self.cache.push(text);
        } else {
            self.cleandoc.push(text);
            self.open_inline_tag(tag);
            if CDATA_CONTENT_ELEMENTS.contains(&tag) {
                // Presumably a standalone tag in a code span.
                self.clear_cdata_mode();
            }
        }
    }

    fn handle_endtag(&mut self, tag: &str) {
        if self.extra.is_some() {
            md_in_html::handle_endtag(self, tag);
            return;
        }
        self.base_handle_endtag(tag);
    }

    /// `HTMLExtractor.handle_endtag`.
    pub fn base_handle_endtag(&mut self, tag: &str) {
        let text = self.endtag_text(tag);

        if self.inraw {
            self.cache.push(text.clone());
            if self.stack.iter().any(|t| t == tag) {
                while let Some(open) = self.stack.pop() {
                    if open == tag {
                        break;
                    }
                }
            }
            if self.stack.is_empty() {
                // End of the raw block.
                let after = self.pos() + text.len();
                if blank_line_at(&self.rawdata.clone(), after) {
                    // Preserve the blank line at the end of the raw block.
                    self.cache.push("\n".to_string());
                } else {
                    // More content exists after the end tag.
                    self.intail = true;
                }
                self.inraw = false;
                let html = std::mem::take(&mut self.cache).concat();
                let placeholder = self.md.stash.store_text(html);
                self.cleandoc.push(placeholder);
                // Insert a blank line between this and the next line.
                self.cleandoc.push("\n\n".to_string());
            }
        } else {
            self.cleandoc.push(text);
            self.close_inline_tag(tag);
        }
    }

    /// Track an unclosed raw inline tag so a comment inside it is not treated
    /// as a block.
    pub fn open_inline_tag(&mut self, tag: &str) {
        if !self.md.is_block_level(tag) && !VOID_TAGS.contains(&tag) {
            self.inline_stack.push(tag.to_string());
        }
    }

    /// Stop tracking an inline tag and any inline tags opened after it.
    pub fn close_inline_tag(&mut self, tag: &str) {
        if self.inline_stack.iter().any(|t| t == tag) {
            while let Some(open) = self.inline_stack.pop() {
                if open == tag {
                    break;
                }
            }
        }
    }

    /// `true` when an open inline tag is closed in the same paragraph after
    /// the comment `text`.
    fn inline_close_follows(&mut self, text: &str) -> bool {
        if self.inline_stack.is_empty() {
            return false;
        }
        let from = self.pos() + text.len();
        let rawdata = self.rawdata.clone();
        let rest = before_inner_blank_line(&rawdata[from.min(rawdata.len())..]);
        self.inline_stack
            .clone()
            .iter()
            .any(|tag| Pattern::new(&format!(r"(?i)</\s*{}\s*>", pyre::escape(tag))).is_match(rest))
    }

    /// `HTMLExtractor.handle_data` and the `md_in_html` override.
    pub fn handle_data(&mut self, data: &str) {
        if self.intail && data.contains('\n') {
            self.intail = false;
        }
        if self.extra.is_some() && !self.inraw && self.extra_in_md() {
            md_in_html::handle_data(self, data);
            return;
        }
        if self.inraw {
            self.cache.push(data.to_string());
        } else {
            if inner_blank_line_re().is_match(data) {
                // A blank line ends the paragraph, so open inline tags no
                // longer enclose what follows.
                self.inline_stack.clear();
            }
            self.cleandoc.push(data.to_string());
        }
    }

    /// Append an item to the clean document, used by the `md_in_html` handlers.
    pub fn push_cleandoc(&mut self, data: &str) {
        self.cleandoc.push(data.to_string());
    }

    /// Handle empty tags (`<data>`).
    pub fn handle_empty_tag(&mut self, data: &str, is_block: bool) {
        if self.extra.is_some() && !self.inraw && self.extra_in_md() {
            md_in_html::handle_empty_tag(self, data, is_block);
            return;
        }
        self.base_handle_empty_tag(data, is_block);
    }

    /// `HTMLExtractor.handle_empty_tag`.
    pub fn base_handle_empty_tag(&mut self, data: &str, is_block: bool) {
        if self.inraw || self.intail {
            // Append this to the existing raw block.
            self.cache.push(data.to_string());
        } else if self.at_line_start() && is_block {
            // Handle this as a standalone raw block.
            let mut data = data.to_string();
            let after = self.pos() + data.len();
            if blank_line_at(&self.rawdata.clone(), after) {
                // Preserve the blank line after the tag in the raw block.
                data.push('\n');
            } else {
                // More content exists after the tag.
                self.intail = true;
            }
            let item = self.cleandoc.last().cloned().unwrap_or_default();
            // If there is only one newline before a block element, add another.
            if !item.ends_with("\n\n") && item.ends_with('\n') {
                self.cleandoc.push("\n".to_string());
            }
            let placeholder = self.md.stash.store_text(data);
            self.cleandoc.push(placeholder);
            // Insert a blank line between this and the next line.
            self.cleandoc.push("\n\n".to_string());
        } else {
            self.cleandoc.push(data.to_string());
        }
    }

    fn handle_startendtag(&mut self, tag: &str, attrs: Attrs) {
        if self.extra.is_some() {
            md_in_html::handle_startendtag(self, tag, attrs);
            return;
        }
        let text = self.starttag_text();
        let is_block = self.md.is_block_level(tag);
        self.handle_empty_tag(&text, is_block);
    }

    fn handle_charref(&mut self, name: &str) {
        let data = format!("&#{name};");
        self.handle_empty_tag(&data, false);
    }

    fn handle_entityref(&mut self, name: &str) {
        let data = format!("&{name};");
        self.handle_empty_tag(&data, false);
    }

    fn handle_comment(&mut self, data: &str) {
        let text = format!("<!--{data}-->");
        // A comment inside a raw inline element is part of that inline
        // content, unless it contains a blank line.
        let is_block = inner_blank_line_re().is_match(data) || !self.inline_close_follows(&text);
        self.handle_empty_tag(&text, is_block);
    }

    fn handle_decl(&mut self, data: &str) {
        let text = format!("<!{data}>");
        self.handle_empty_tag(&text, true);
    }

    fn handle_pi(&mut self, data: &str) {
        let text = format!("<?{data}?>");
        self.handle_empty_tag(&text, true);
    }

    fn unknown_decl(&mut self, data: &str) {
        let end = if data.starts_with("CDATA[") {
            "]]>"
        } else {
            "]>"
        };
        let text = format!("<![{data}{end}");
        self.handle_empty_tag(&text, true);
    }

    /// Whether the extractor is currently inside a raw block.
    pub fn inraw(&self) -> bool {
        self.inraw
    }

    /// Whether the extractor is in the tail of a raw block.
    pub fn intail(&self) -> bool {
        self.intail
    }

    /// Mark that content follows a raw block.
    pub fn set_intail(&mut self, value: bool) {
        self.intail = value;
    }

    /// The raw source being scanned.
    pub fn rawdata(&self) -> String {
        self.rawdata.clone()
    }

    /// `true` when the tag is one of the tags that are always empty.
    pub fn is_empty_tag(&self, tag: &str) -> bool {
        self.empty_tags.contains(&tag)
    }

    /// Serialize a free-standing element the way `etree.tostring(method='html')` does.
    pub fn tostring_html(&self, element: ElementId) -> String {
        crate::serializers::write_html(&self.md.arena, element, Format::Html)
    }
}

/// `rawdata[i:i+len].lower() == needle`.
fn lower_starts_with(rawdata: &str, i: usize, len: usize, needle: &str) -> bool {
    let end = (i + len).min(rawdata.len());
    if !rawdata.is_char_boundary(end) {
        return false;
    }
    rawdata[i..end].to_lowercase() == needle
}

/// Remove HTML blocks from the text and store them for later retrieval.
pub fn extract_html(md: &mut Md, source: &str, extra: bool) -> Vec<String> {
    let cleandoc = {
        let mut parser = HtmlExtractor::new(md, extra);
        parser.run(source);
        std::mem::take(&mut parser.cleandoc)
    };
    cleandoc
        .concat()
        .split('\n')
        .map(|s| s.to_string())
        .collect()
}
