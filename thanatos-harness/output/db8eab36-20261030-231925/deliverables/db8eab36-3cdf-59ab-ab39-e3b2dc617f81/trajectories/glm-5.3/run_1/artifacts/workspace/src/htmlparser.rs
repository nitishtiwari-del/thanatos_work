//! Extract raw HTML from text: a port of Python's `html.parser.HTMLParser`
//! with the monkey patches Python-Markdown applies to it.
//!
//! The raw HTML is stored in the `htmlStash` of the `Markdown` instance and the
//! remaining text is collected in `cleandoc`.

use crate::core::Markdown;
use crate::tree::{NodeId, Tree};
use crate::util::StashedHtml;
use fancy_regex::Regex;
use std::sync::OnceLock;

/// Elements which are parsed in RAWTEXT mode.
const CDATA_CONTENT_ELEMENTS: &[&str] = &["script", "style", "xmp", "iframe", "noembed", "noframes"];
/// Elements which are parsed in RCDATA mode.
const RCDATA_CONTENT_ELEMENTS: &[&str] = &["textarea", "title"];

fn starttagopen() -> &'static Regex {
    // Patched to sneak in `</>` so we can capture it as data.
    static RE: OnceLock<Regex> = OnceLock::new();
    RE.get_or_init(|| crate::pytext::py_compile(r"<[a-zA-Z]|</>"))
}

fn endtagopen() -> &'static Regex {
    static RE: OnceLock<Regex> = OnceLock::new();
    RE.get_or_init(|| crate::pytext::py_compile(r"</[a-zA-Z]?"))
}

fn tagfind_tolerant() -> &'static Regex {
    static RE: OnceLock<Regex> = OnceLock::new();
    RE.get_or_init(|| crate::pytext::py_compile(r"([a-zA-Z][^\t\n\r\f />]*)(?:[\t\n\r\f ]|/(?!>))*"))
}

fn attrfind_tolerant() -> &'static Regex {
    static RE: OnceLock<Regex> = OnceLock::new();
    RE.get_or_init(|| {
        crate::pytext::py_compile(
            r#"(?:(?<=['"\t\n\r\f /])[^\t\n\r\f />][^\t\n\r\f /=>]*)([\t\n\r\f ]*=[\t\n\r\f ]*('[^']*'|"[^"]*"|(?!['"])[^>\t\n\r\f ]*))?(?:[\t\n\r\f ]|/(?!>))*"#,
        )
    })
}

/// Patched so a backtick is not accepted in a tag name or attribute name.
fn locatetagend() -> &'static Regex {
    static RE: OnceLock<Regex> = OnceLock::new();
    RE.get_or_init(|| {
        crate::pytext::py_compile(
            r#"[a-zA-Z][^`\t\n\r\f />]*[\t\n\r\f /]*(?:(?<=['\"\t\n\r\f /])[^`\t\n\r\f />][^\t\n\r\f /=>]*(?:=(?:'[^']*'|\"[^\"]*\"|(?!['\"])[^>\t\n\r\f ]*))?[\t\n\r\f /]*)*>?"#,
        )
    })
}

fn commentclose() -> &'static Regex {
    static RE: OnceLock<Regex> = OnceLock::new();
    RE.get_or_init(|| crate::pytext::py_compile(r"--!?>"))
}

fn commentabruptclose() -> &'static Regex {
    static RE: OnceLock<Regex> = OnceLock::new();
    RE.get_or_init(|| crate::pytext::py_compile(r"-?>"))
}

fn piclose() -> &'static Regex {
    // Patched to only accept `?>` to close processing instructions.
    static RE: OnceLock<Regex> = OnceLock::new();
    RE.get_or_init(|| crate::pytext::py_compile(r"\?>"))
}

fn charref() -> &'static Regex {
    static RE: OnceLock<Regex> = OnceLock::new();
    RE.get_or_init(|| {
        crate::pytext::py_compile(r"&#(?:[0-9]+|[xX][0-9a-fA-F]+)[^0-9a-fA-F]")
    })
}

fn entityref() -> &'static Regex {
    // Patched to only recognize entity references with a closing semicolon.
    static RE: OnceLock<Regex> = OnceLock::new();
    RE.get_or_init(|| crate::pytext::py_compile(r"&([a-zA-Z][-.a-zA-Z0-9]*);"))
}

fn endtagfind() -> &'static Regex {
    static RE: OnceLock<Regex> = OnceLock::new();
    RE.get_or_init(|| crate::pytext::py_compile(r"</\s*([a-zA-Z][-.a-zA-Z0-9:_]*)\s*>"))
}

/// Match a blank line at the start of a block of text (two newlines), which may
/// be preceded by additional whitespace.
fn blank_line_re() -> &'static Regex {
    static RE: OnceLock<Regex> = OnceLock::new();
    RE.get_or_init(|| crate::pytext::py_compile(r"^([ ]*\n){2}"))
}

/// Match a blank line anywhere in a run of text.
fn inner_blank_line_re() -> &'static Regex {
    static RE: OnceLock<Regex> = OnceLock::new();
    RE.get_or_init(|| crate::pytext::py_compile(r"\n[ \t]*\n"))
}

/// Elements which never have an end tag and so cannot contain a comment.
const VOID_TAGS: &[&str] = &[
    "area", "base", "br", "col", "embed", "hr", "img", "input", "link", "meta", "param", "source",
    "track", "wbr",
];

/// The state of a `markdown` attribute, as `md_in_html` tracks it.
#[derive(Clone, Debug, PartialEq, Eq)]
pub enum MdState {
    Block,
    Span,
    Off,
    None,
}

/// What the parser currently considers interesting: outside RAWTEXT and RCDATA
/// mode that is `<` and `&`, inside it is the closing tag (and `&` for RCDATA).
enum Interesting {
    Normal,
    Cdata {
        elem: String,
        escapable: bool,
    },
}

/// The extractor: pulls raw HTML out of the text and replaces it with
/// placeholders.
pub struct HtmlExtractor<'md> {
    md: &'md mut Markdown,
    rawdata: String,
    lineno: usize,
    /// The offset within the current line, counted in characters as Python does.
    offset: usize,
    lasttag: String,
    interesting: Interesting,
    cdata_elem: Option<String>,
    escapable: bool,
    support_cdata: bool,
    starttag_text: Option<String>,
    /// The byte position of the start of each line, indexed by line number.
    lineno_start_cache: Vec<usize>,
    // Python-Markdown's state.
    inraw: bool,
    intail: bool,
    stack: Vec<String>,
    inline_stack: Vec<String>,
    cache: Vec<String>,
    pub cleandoc: Vec<String>,
    /// The `md_in_html` extension replaces the preprocessor with one which
    /// builds elements for the blocks which should be parsed as Markdown.
    pub md_in_html: bool,
    pub mdstack: Vec<String>,
    pub mdstate: Vec<MdState>,
    pub mdstarted: Vec<bool>,
    /// The tree of elements the `md_in_html` preprocessor builds.
    pub build: Vec<NodeId>,
    pub build_tree: Tree,
    /// The root element of the block which was just closed.
    pub closed_root: Option<NodeId>,
}

impl<'md> HtmlExtractor<'md> {
    pub fn new(md: &'md mut Markdown) -> Self {
        let mut parser = HtmlExtractor {
            md,
            rawdata: String::new(),
            lineno: 1,
            offset: 0,
            lasttag: "???".to_string(),
            interesting: Interesting::Normal,
            cdata_elem: None,
            escapable: true,
            support_cdata: true,
            starttag_text: None,
            lineno_start_cache: vec![0],
            inraw: false,
            intail: false,
            stack: Vec::new(),
            inline_stack: Vec::new(),
            cache: Vec::new(),
            cleandoc: Vec::new(),
            md_in_html: false,
            mdstack: Vec::new(),
            mdstate: Vec::new(),
            mdstarted: Vec::new(),
            build: Vec::new(),
            build_tree: Tree::new(),
            closed_root: None,
        };
        parser.reset();
        parser
    }

    fn reset(&mut self) {
        self.inraw = false;
        self.intail = false;
        self.stack = Vec::new();
        self.inline_stack = Vec::new();
        self.cache = Vec::new();
        self.cleandoc = Vec::new();
        self.lineno_start_cache = vec![0];
    }

    pub fn feed(&mut self, source: &str) {
        self.rawdata = source.to_string();
        self.goahead(false);
    }

    pub fn close(&mut self) {
        self.goahead(true);
        // Handle any unclosed tags of the Markdown blocks.
        if self.md_in_html {
            if let Some(first) = self.mdstack.first().cloned() {
                let tag = first.clone();
                self.handle_endtag(&tag);
            }
        }
        let leftover = self.rawdata.clone();
        if !leftover.is_empty() {
            // A temporary fix for https://bugs.python.org/issue41989: any
            // unprocessed data is handled as data.
            self.handle_data(&leftover);
        }
        // Handle any unclosed tags.
        if !self.cache.is_empty() {
            let stored = self.md.html_stash.store(StashedHtml::Text(self.cache.join("")));
            self.cleandoc.push(stored);
            self.cache.clear();
        }
    }

    /// The character index in `rawdata` for the start of the current line.
    fn line_offset(&mut self) -> usize {
        let lineno = self.lineno;
        while self.lineno_start_cache.len() < lineno {
            let last = self
                .lineno_start_cache
                .last()
                .copied()
                .unwrap_or(0)
                .min(self.rawdata.len());
            let lf_pos = match self.rawdata[last..].find('\n') {
                Some(offset) => last + offset,
                None => self.rawdata.len(),
            };
            self.lineno_start_cache.push(lf_pos + 1);
        }
        self.lineno_start_cache[lineno - 1]
    }

    /// Returns whether the current position is at the start of a line, allowing
    /// for up to three blank spaces at the start of the line.
    fn at_line_start(&mut self) -> bool {
        if self.offset == 0 {
            return true;
        }
        if self.offset > 3 {
            return false;
        }
        let line_offset = self.line_offset();
        let end = line_offset + crate::pytext::byte_index(&self.rawdata, self.offset);
        let prefix = &self.rawdata[line_offset..end.min(self.rawdata.len())];
        prefix.trim().is_empty()
    }

    /// The text of the end tag: extracted from the raw source when possible.
    fn get_endtag_text(&mut self, tag: &str) -> String {
        let start = self.line_offset()
            + crate::pytext::byte_index(&self.rawdata, self.offset);
        if let Ok(Some(m)) = crate::pytext::py_compile(r">")
            .find_from_pos(&self.rawdata, start)
        {
            self.rawdata[start..m.end()].to_string()
        } else {
            // Failed to extract from the raw data: assume well formed lowercase.
            format!("</{tag}>")
        }
    }

    // The parser's position bookkeeping, mirroring `_markupbase.updatepos`.
    fn updatepos(&mut self, i: usize, j: usize) -> usize {
        if i >= j {
            return j;
        }
        let nlines = self.rawdata[i..j].matches('\n').count();
        if nlines > 0 {
            self.lineno += nlines;
            let pos = self.rawdata[i..j].rfind('\n').map(|off| i + off).unwrap_or(i);
            self.offset = crate::pytext::py_len(&self.rawdata[pos + 1..j]);
        } else {
            self.offset += crate::pytext::py_len(&self.rawdata[i..j]);
        }
        j
    }

    /// The index in `rawdata` (in bytes) where the next interesting character is.
    ///
    /// The interesting set depends on whether the parser is in RAWTEXT or
    /// RCDATA mode, so the pattern is chosen first.
    fn search_interesting(&mut self, i: usize) -> Option<usize> {
        let interesting = std::mem::replace(&mut self.interesting, Interesting::Normal);
        let re = match &interesting {
            Interesting::Normal => crate::pytext::py_compile(r"[&<]"),
            Interesting::Cdata { elem, escapable } => {
                if *escapable {
                    crate::pytext::py_compile(&format!(
                        r"(?-u)&|</{}(?=[\t\n\r\f />])",
                        fancy_regex::escape(elem)
                    ))
                } else {
                    crate::pytext::py_compile(&format!(
                        r"</{}(?=[\t\n\r\f />])",
                        fancy_regex::escape(elem)
                    ))
                }
            }
        };
        self.interesting = interesting;
        re.find_from_pos(&self.rawdata, i)
            .ok()
            .flatten()
            .map(|m| m.start())
    }

    /// Feed the parser as far as reasonable.
    #[allow(clippy::too_many_lines)]
    fn goahead(&mut self, end: bool) {
        let mut i = 0usize;
        let rawdata_len = self.rawdata.len();
        while i < rawdata_len {
            let j = match self.search_interesting(i) {
                Some(j) => j,
                None => {
                    if self.cdata_elem.is_some() {
                        break;
                    }
                    rawdata_len
                }
            };
            if i < j {
                let data = self.rawdata[i..j].to_string();
                self.handle_data(&data);
            }
            i = self.updatepos(i, j);
            if i >= rawdata_len {
                break;
            }
            if self.rawdata.as_bytes().get(i).copied() == Some(b'<') {
                let is_start_tag = starttagopen()
                    .find_from_pos(&self.rawdata, i)
                    .is_ok_and(|m| m.is_some());
                let k = if is_start_tag {
                    // `<` + letter
                    self.parse_starttag(i)
                } else if self.rawdata[i..].starts_with("</") {
                    self.parse_endtag(i)
                } else if self.rawdata[i..].starts_with("<!--") {
                    self.parse_comment(i, true)
                } else if self.rawdata[i..].starts_with("<?") {
                    self.parse_pi(i)
                } else if self.rawdata[i..].starts_with("<!") {
                    self.parse_html_declaration(i)
                } else if i + 1 < rawdata_len || end {
                    self.handle_data("<");
                    Some(i + 1)
                } else {
                    None
                };
                let k = match k {
                    Some(k) => k,
                    None => {
                        if !end {
                            break;
                        }
                        // The construct is unterminated at EOF: handle what
                        // the original handles.
                        self.handle_unterminated(i, rawdata_len);
                        rawdata_len
                    }
                };
                if k == usize::MAX {
                    // Not terminated: wait for more data.
                    break;
                }
                i = self.updatepos(i, k);
            } else if self.rawdata[i..].starts_with("&#") {
                match charref().find_from_pos(&self.rawdata, i) {
                    Ok(Some(m)) => {
                        let end = m.end();
                        let name = self.rawdata[i + 2..end - 1].to_string();
                        self.handle_charref(&name);
                        let mut k = end;
                        if self.rawdata.as_bytes().get(k.wrapping_sub(1)).copied() != Some(b';') {
                            k -= 1;
                        }
                        i = self.updatepos(i, k);
                        continue;
                    }
                    _ => {
                        if self.rawdata[i..].contains(';') {
                            // Bail out by consuming `&#`.
                            let data = self.rawdata[i..i + 2].to_string();
                            self.handle_data(&data);
                            i = self.updatepos(i, i + 2);
                        }
                        break;
                    }
                }
            } else if self.rawdata.as_bytes().get(i).copied() == Some(b'&') {
                match entityref().find_from_pos(&self.rawdata, i) {
                    Ok(Some(m)) => {
                        let end = m.end();
                        let name = self.rawdata[i + 1..end - 1].to_string();
                        self.handle_entityref(&name);
                        let mut k = end;
                        if self.rawdata.as_bytes().get(k.wrapping_sub(1)).copied() != Some(b';') {
                            k -= 1;
                        }
                        i = self.updatepos(i, k);
                        continue;
                    }
                    _ => {
                        // The patched `incomplete` is the same as `entityref`,
                        // so a partial reference is never matched here.
                        if i + 1 < rawdata_len {
                            // Not the end of the buffer, and cannot be confused
                            // with some other construct.
                            self.handle_data("&");
                            i = self.updatepos(i, i + 1);
                        } else {
                            break;
                        }
                    }
                }
            }
        }
        if end && i < rawdata_len {
            let data = self.rawdata[i..rawdata_len].to_string();
            self.handle_data(&data);
            i = self.updatepos(i, rawdata_len);
        }
        self.rawdata = self.rawdata[i..].to_string();
    }

    /// Handle a construct which is unterminated at the end of the data.
    fn handle_unterminated(&mut self, i: usize, n: usize) {
        let rawdata = self.rawdata.clone();
        let _ = &rawdata;
        if starttagopen()
            .find_from_pos(&rawdata, i)
            .is_ok_and(|m| m.is_some())
        {
            // An unterminated start tag is handled as data by the caller.
        } else if rawdata[i..].starts_with("</") {
            if i + 2 == n {
                self.handle_data("</");
            } else if endtagopen()
                .find_from_pos(&rawdata, i)
                .is_ok_and(|m| m.is_some())
            {
            } else {
                // A bogus comment.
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
        } else if rawdata[i..].starts_with("<![CDATA[") && self.support_cdata {
            self.unknown_decl(&rawdata[i + 3..]);
        } else if rawdata[i..i + 9].to_lowercase() == "<!doctype" {
            self.handle_decl(&rawdata[i + 2..]);
        } else if rawdata[i..].starts_with("<!") {
            self.handle_comment(&rawdata[i + 2..]);
        } else if rawdata[i..].starts_with("<?") {
            self.handle_pi(&rawdata[i + 2..]);
        }
    }

    /// Parse HTML declarations, returning the end position or `None`.
    fn parse_html_declaration(&mut self, i: usize) -> Option<usize> {
        if self.rawdata[i..].starts_with("<!--") {
            // This case is already handled in `goahead`.
            return self.parse_comment(i, true);
        }
        if self.rawdata[i..].starts_with("<![CDATA[") && self.support_cdata {
            let j = self.rawdata.find("]]>").filter(|j| *j >= i + 9)?;
            let decl = self.rawdata[i + 3..j].to_string();
            self.unknown_decl(&decl);
            return Some(j + 3);
        }
        if self.rawdata.len() >= i + 9 && self.rawdata[i..i + 9].to_lowercase() == "<!doctype" {
            let gtpos = self.rawdata[i + 9..].find('>').map(|off| i + 9 + off)?;
            let decl = self.rawdata[i + 2..gtpos].to_string();
            self.handle_decl(&decl);
            return Some(gtpos + 1);
        }
        if self.rawdata[i..].starts_with("<![") {
            let j = self.rawdata[i + 3..].find('>').map(|off| i + 3 + off)?;
            let closing = self.rawdata.as_bytes()[j.wrapping_sub(1)];
            if closing == b']' {
                let decl = self.rawdata[i + 3..j - 1].to_string();
                self.unknown_decl(&decl);
            } else {
                let comment = self.rawdata[i + 2..j].to_string();
                self.handle_comment(&comment);
            }
            return Some(j + 1);
        }
        self.parse_bogus_comment(i)
    }

    /// Parse a comment, returning the end position or `None` if unterminated.
    fn parse_comment(&mut self, i: usize, report: bool) -> Option<usize> {
        match commentclose().find_from_pos(&self.rawdata, i + 4) {
            Ok(Some(m)) => {
                let start = m.start();
                let end = m.end();
                if report {
                    let comment = self.rawdata[i + 4..start].to_string();
                    self.handle_comment(&comment);
                }
                Some(end)
            }
            _ => match commentabruptclose().find_from_pos(&self.rawdata, i + 4) {
                Ok(Some(m)) => {
                    let start = m.start();
                    let end = m.end();
                    if report {
                        let comment = self.rawdata[i + 4..start].to_string();
                        self.handle_comment(&comment);
                    }
                    Some(end)
                }
                _ => {
                    // Python-Markdown's override: an unterminated comment is
                    // handled as data.
                    self.handle_data("<");
                    Some(i + 1)
                }
            },
        }
    }

    /// Parse a bogus comment, returning the end position or `None`.
    fn parse_bogus_comment(&mut self, i: usize) -> Option<usize> {
        let pos = self.rawdata[i + 2..].find('>').map(|off| i + 2 + off)?;
        let text = self.rawdata[i..pos].to_string();
        // The override passes through bogus comments unaltered.
        self.handle_empty_tag(&text, false);
        Some(pos + 1)
    }

    /// Parse a processing instruction, returning the end position or `None`.
    fn parse_pi(&mut self, i: usize) -> Option<usize> {
        let at_line_start = self.at_line_start();
        if !at_line_start && !self.intail {
            // This is not the beginning of a raw block, so treat it as plain
            // data and avoid consuming any tags which may follow (see #1066).
            self.handle_data("<?");
            return Some(i + 2);
        }
        let rawdata = self.rawdata.clone();
        let m = piclose().find_from_pos(&rawdata, i + 2).ok().flatten()?;
        self.handle_pi(&rawdata[i + 2..m.start()]);
        Some(m.end())
    }

    /// Check whether we have a complete start tag, returning its end position.
    fn check_for_whole_start_tag(&self, i: usize) -> Option<usize> {
        let m = locatetagend()
            .find_from_pos(&self.rawdata, i + 1)
            .ok()
            .flatten()?;
        let j = m.end();
        if self.rawdata.as_bytes().get(j.wrapping_sub(1)) != Some(&b'>') {
            return None;
        }
        Some(j)
    }

    /// Parse a start tag, returning the end position or `None`.
    #[allow(clippy::too_many_lines)]
    fn parse_starttag(&mut self, i: usize) -> Option<usize> {
        // Treat `</>` as normal data, as it is not a real tag.
        if self.rawdata[i..].starts_with("</>") {
            self.handle_data("</>");
            return Some(i + 3);
        }
        self.starttag_text = None;
        let endpos = self.check_for_whole_start_tag(i)?;
        let rawdata = self.rawdata.clone();
        self.starttag_text = Some(rawdata[i..endpos].to_string());

        // Now parse the data between `i+1` and `endpos` into a tag and attrs.
        let mut attrs: Vec<(String, Option<String>)> = Vec::new();
        let m = tagfind_tolerant().captures_from_pos(&rawdata, i + 1).ok()?;
        let m = m?;
        let k = m.get(0).map(|g| g.end()).unwrap_or(0);
        let tag = m.get(1).map(|g| g.as_str()).unwrap_or_default().to_lowercase();
        self.lasttag = tag.clone();
        let mut k = k;
        while k < endpos {
            let m = attrfind_tolerant().captures_from_pos(&rawdata, k).ok()?;
            let Some(m) = m else {
                break;
            };
            let attrname = m.get(1).map(|g| g.as_str().to_string()).unwrap_or_default();
            let rest = m.get(2).map(|g| g.as_str());
            let mut attrvalue = m.get(3).map(|g| g.as_str().to_string());
            if rest.is_none() {
                attrvalue = None;
            } else if let Some(value) = &attrvalue {
                let bytes = value.as_bytes();
                if bytes.len() >= 2
                    && ((bytes[0] == b'\'' && bytes[bytes.len() - 1] == b'\'')
                        || (bytes[0] == b'"' && bytes[bytes.len() - 1] == b'"'))
                {
                    attrvalue = Some(value[1..value.len() - 1].to_string());
                }
            }
            if let Some(value) = attrvalue {
                attrvalue = Some(crate::entities::unescape(&value));
            }
            attrs.push((attrname.to_lowercase(), attrvalue));
            k = m.get(0).map(|g| g.end()).unwrap_or(k);
        }

        let end = self.rawdata[k.min(endpos)..endpos].trim().to_string();
        if end != ">" && end != "/>" {
            let data = self.rawdata[i..endpos].to_string();
            self.handle_data(&data);
            return Some(endpos);
        }
        if end.ends_with("/>") {
            // XHTML-style empty tag: `<span attr="value" />`.
            self.handle_startendtag(&tag, &attrs);
        } else {
            // Set `cdata_mode` first so it can be overridden in
            // `handle_starttag` (see #1036).
            if CDATA_CONTENT_ELEMENTS.contains(&tag.as_str()) {
                self.set_cdata_mode(&tag, false);
            }
            self.handle_starttag(&tag, &attrs);
        }
        Some(endpos)
    }

    /// Parse an end tag, returning the end position or `None`.
    fn parse_endtag(&mut self, i: usize) -> Option<usize> {
        // Python-Markdown's override: a tag which does not start with a letter
        // is handled as data.
        let start: &[u8] = &self.rawdata.as_bytes()[i..(i + 3).min(self.rawdata.len())];
        let is_data = start.len() < 3
            || !start[start.len() - 1].is_ascii_alphabetic();
        if is_data {
            let data: String = self
                .rawdata
                .chars()
                .skip(crate::pytext::char_index(&self.rawdata, i))
                .take(2)
                .collect();
            self.handle_data(&data);
            let advance = crate::pytext::py_len(&data);
            return Some(i + advance);
        }
        let rawdata = self.rawdata.clone();
        if rawdata[i..].find('>').filter(|&j| j >= i + 2).is_none() {
            // Fast check: no `>` at all.
            return None;
        }
        if endtagopen().find_from_pos(&rawdata, i).is_ok_and(|m| m.is_none()) {
            // Not `</` + letter.
            if rawdata[i + 2..].starts_with('>') {
                // `</>` is ignored.
                return Some(i + 3);
            }
            return self.parse_bogus_comment(i);
        }
        let m = locatetagend().find_from_pos(&rawdata, i + 2).ok()?;
        let j = m.map(|m| m.end()).unwrap_or(0);
        if rawdata.as_bytes().get(j.wrapping_sub(1)) != Some(&b'>') {
            return None;
        }
        // Find the name.
        let m = tagfind_tolerant()
            .captures_from_pos(&rawdata, i + 2)
            .ok()??;
        let tag = m.get(1).map(|g| g.as_str()).unwrap_or_default().to_lowercase();
        self.handle_endtag(&tag);
        self.clear_cdata_mode();
        Some(j)
    }

    fn set_cdata_mode(&mut self, elem: &str, escapable: bool) {
        self.cdata_elem = Some(elem.to_lowercase());
        self.escapable = escapable;
        self.interesting = Interesting::Cdata {
            elem: self.cdata_elem.clone().unwrap_or_default(),
            escapable,
        };
    }

    fn clear_cdata_mode(&mut self) {
        self.interesting = Interesting::Normal;
        self.cdata_elem = None;
        self.escapable = true;
    }

    /// Whether an open inline tag is closed in the same paragraph after the
    /// comment `text`.
    fn inline_close_follows(&mut self, text: &str) -> bool {
        if self.inline_stack.is_empty() {
            return false;
        }
        let start = self.line_offset()
            + crate::pytext::byte_index(&self.rawdata, self.offset)
            + text.len();
        let following = self.rawdata[start.min(self.rawdata.len())..].to_string();
        let rest: String = inner_blank_line_re()
            .split(following.as_str())
            .next()
            .map(|part| part.map(str::to_string).unwrap_or_default())
            .unwrap_or_default();
        self.inline_stack
            .iter()
            .any(|tag| {
                crate::pytext::py_compile(&format!(r"(?i)</\s*{}\s*>", fancy_regex::escape(tag)))
                    .is_match(&rest)
                    .unwrap_or(false)
            })
    }
}

impl HtmlExtractor<'_> {
    fn handle_data(&mut self, data: &str) {
        if self.md_in_html && !self.mdstack.is_empty() {
            if self.intail && data.contains('\n') {
                self.intail = false;
            }
            if let Some(last) = self.mdstarted.last_mut() {
                *last = false;
            }
            self.build_data(data);
            return;
        }
        if self.intail && data.contains('\n') {
            self.intail = false;
        }
        if self.inraw {
            self.cache.push(data.to_string());
        } else {
            if inner_blank_line_re().is_match(data).unwrap_or(false) {
                // A blank line ends the paragraph, so open inline tags no longer
                // enclose what follows.
                self.inline_stack.clear();
            }
            self.cleandoc.push(data.to_string());
        }
    }

    /// `handle_empty_tag`: handle an empty tag (`<tag>`).
    fn handle_empty_tag(&mut self, data: &str, is_block: bool) {
        if self.md_in_html && !self.mdstack.is_empty() {
            let at_line_start = self.at_line_start();
            if at_line_start && is_block {
                let stored = self.md.html_stash.store(StashedHtml::Text(data.to_string()));
                self.handle_data(&format!("\n{stored}\n\n"));
                return;
            }
            if self.mdstate.last() == Some(&MdState::Off) {
                let stored = self.md.html_stash.store(StashedHtml::Text(data.to_string()));
                self.handle_data(&stored);
                return;
            }
            self.handle_data(data);
            return;
        }
        let mut data = data.to_string();
        if self.inraw || self.intail {
            // Append this to the existing raw block.
            self.cache.push(data);
            return;
        }
        if self.at_line_start() && is_block {
            // Handle this as a standalone raw block.
            let start = self.line_offset()
                + crate::pytext::byte_index(&self.rawdata, self.offset)
                + data.len();
            if blank_line_re()
                .is_match(&self.rawdata[start.min(self.rawdata.len())..])
                .unwrap_or(false)
            {
                // Preserve the blank line after the tag in the raw block.
                data.push('\n');
            } else {
                // More content exists after the tag.
                self.intail = true;
            }
            let item = self.cleandoc.last().cloned().unwrap_or_default();
            // If we only have one newline before the block element, add another.
            if !item.ends_with("\n\n") && item.ends_with('\n') {
                self.cleandoc.push("\n".to_string());
            }
            let stored = self
                .md
                .html_stash
                .store(StashedHtml::Text(data.clone()));
            self.cleandoc.push(stored);
            // Insert a blank line between this and the next line.
            self.cleandoc.push("\n\n".to_string());
        } else {
            self.cleandoc.push(data);
        }
    }

    fn handle_startendtag(&mut self, tag: &str, attrs: &[(String, Option<String>)]) {
        let text = self.starttag_text.clone().unwrap_or_default();
        self.handle_empty_tag(&text, self.md.is_block_level(tag));
        let _ = attrs;
    }

    fn handle_charref(&mut self, name: &str) {
        let text = format!("&#{name};");
        self.handle_empty_tag(&text, false);
    }

    fn handle_entityref(&mut self, name: &str) {
        let text = format!("&{name};");
        self.handle_empty_tag(&text, false);
    }

    fn handle_comment(&mut self, data: &str) {
        // Check whether the comment is unclosed, in which case the position
        // must be overridden.
        let text = format!("<!--{data}-->");
        // A comment inside a raw inline element is part of that inline content,
        // unless it contains a blank line.
        let is_block = inner_blank_line_re().is_match(data).unwrap_or(false)
            || !self.inline_close_follows(&text);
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
        let end = if data.starts_with("CDATA[") { "]]>" } else { "]>" };
        let text = format!("<![{data}{end}");
        self.handle_empty_tag(&text, true);
    }

    fn handle_starttag(&mut self, tag: &str, attrs: &[(String, Option<String>)]) {
        if self.md_in_html {
            self.extra_starttag(tag, attrs);
            return;
        }
        // Handle tags which should always be empty and have no closing tag.
        if tag == "hr" {
            self.handle_startendtag(tag, attrs);
            return;
        }
        let at_line_start = self.at_line_start();
        if self.md.is_block_level(tag) && (self.intail || (at_line_start && !self.inraw)) {
            // Started a new raw block: prepare the stack.
            self.inraw = true;
            self.cleandoc.push("\n".to_string());
        }
        let text = self.starttag_text.clone().unwrap_or_default();
        if self.inraw {
            self.stack.push(tag.to_string());
            self.cache.push(text);
        } else {
            self.cleandoc.push(text);
            self.open_inline_tag(tag);
            if CDATA_CONTENT_ELEMENTS.contains(&tag) || RCDATA_CONTENT_ELEMENTS.contains(&tag) {
                // A standalone tag in a code span (see #1036).
                self.clear_cdata_mode();
            }
        }
    }

    /// Track an unclosed raw inline tag so a comment inside it is not treated as
    /// a block.
    fn open_inline_tag(&mut self, tag: &str) {
        if !self.md.is_block_level(tag) && !VOID_TAGS.contains(&tag) {
            self.inline_stack.push(tag.to_string());
        }
    }

    /// Stop tracking an inline tag, and any unclosed tags opened after it.
    fn close_inline_tag(&mut self, tag: &str) {
        if self.inline_stack.iter().any(|open| open == tag) {
            while let Some(open) = self.inline_stack.pop() {
                if open == tag {
                    break;
                }
            }
        }
    }

    fn handle_endtag(&mut self, tag: &str) {
        if self.md_in_html {
            self.extra_endtag(tag);
            return;
        }
        let text = self.get_endtag_text(tag);
        let text_len = text.len();
        if self.inraw {
            self.cache.push(text);
            if self.stack.iter().any(|open| open == tag) {
                // Remove the tag from the stack.
                while let Some(open) = self.stack.pop() {
                    if open == tag {
                        break;
                    }
                }
            }
            if self.stack.is_empty() {
                // End of the raw block.
                let start =
                    self.line_offset() + crate::pytext::byte_index(&self.rawdata, self.offset);
                let following = self.rawdata[(start + text_len).min(self.rawdata.len())..].to_string();
                if blank_line_re().is_match(&following).unwrap_or(false)
                {
                    // Preserve the blank line and the end of the raw block.
                    self.cache.push("\n".to_string());
                } else {
                    // More content exists after the end tag.
                    self.intail = true;
                }
                // Reset the stack.
                self.inraw = false;
                let raw = self.cache.join("");
                let stored = self.md.html_stash.store(StashedHtml::Text(raw));
                self.cleandoc.push(stored);
                // Insert a blank line between this and the next line.
                self.cleandoc.push("\n\n".to_string());
                self.cache.clear();
            }
        } else {
            self.cleandoc.push(text);
            self.close_inline_tag(tag);
        }
    }
}

impl HtmlExtractor<'_> {
    /// The block-level tags which `md_in_html` may parse as Markdown.
    fn block_level_tags(&self, tag: &str) -> bool {
        self.md.is_block_level(tag)
            && !SPAN_TAGS.contains(&tag)
            && !RAW_TAGS.contains(&tag)
            && !EMPTY_TAGS.contains(&tag)
    }

    /// A `markdown` attribute value with the `None` values filled in, as
    /// `md_in_html` does for valueless attributes.
    fn markdown_attrs(&self, attrs: &[(String, Option<String>)]) -> Vec<(String, String)> {
        attrs
            .iter()
            .map(|(k, v)| (k.clone(), v.clone().unwrap_or_else(|| k.clone())))
            .collect()
    }

    /// The `md_in_html` `handle_starttag`.
    fn extra_starttag(&mut self, tag: &str, attrs: &[(String, Option<String>)]) {
        let attrs = self.markdown_attrs(attrs);
        let at_line_start = self.at_line_start();
        let started = self.mdstarted.last().copied().unwrap_or(false);
        if EMPTY_TAGS.contains(&tag) && (at_line_start || self.intail) {
            // A tag which should always be empty: render it as a standalone tag.
            let data = if attrs.iter().any(|(k, _)| k == "markdown") {
                let clean: Vec<(String, String)> = attrs
                    .iter()
                    .filter(|(k, _)| k != "markdown")
                    .cloned()
                    .collect();
                let element = self.build_tree.create(tag);
                for (k, v) in clean {
                    self.build_tree.set_attr(element, &k, &v);
                }
                self.md.serialize(&self.build_tree, element)
            } else {
                self.starttag_text.clone().unwrap_or_default()
            };
            self.handle_empty_tag(&data, true);
            return;
        }
        let is_block = self.md.is_block_level(tag);
        if is_block && (at_line_start || self.intail || (started && !self.mdstarted.is_empty())) {
            let state = self.extra_state(tag, &attrs);
            if self.inraw || (state == MdState::None || state == MdState::Off) && self.mdstack.is_empty() {
                // Fall back to the default behaviour.
                let clean: Vec<(String, Option<String>)> = attrs
                    .iter()
                    .filter(|(k, _)| k != "markdown")
                    .map(|(k, v)| (k.clone(), Some(v.clone())))
                    .collect();
                self.plain_starttag(tag, &clean);
                return;
            }
            if self.mdstack.contains(&"p".to_string()) && is_block {
                // Close an unclosed `p` tag.
                self.extra_endtag("p");
            }
            let state_name = match state {
                MdState::Block => "block",
                MdState::Span => "span",
                MdState::Off => "off",
                MdState::None => "none",
            };
            self.mdstate.push(state);
            self.mdstack.push(tag.to_string());
            self.mdstarted.push(true);
            let element = self.build_tree.create(tag);
            for (k, v) in &attrs {
                self.build_tree.set_attr(element, k, v);
            }
            self.build_tree.set_attr(element, "markdown", state_name);
            self.build.push(element);
            if self.build.len() == 1 {
                self.closed_root = None;
            }
            return;
        }
        // A span level tag.
        if self.inraw {
            let clean: Vec<(String, Option<String>)> = attrs
                .iter()
                .filter(|(k, _)| k != "markdown")
                .map(|(k, v)| (k.clone(), Some(v.clone())))
                .collect();
            self.plain_starttag(tag, &clean);
            return;
        }
        let text = self.starttag_text.clone().unwrap_or_default();
        if self.mdstate.last() == Some(&MdState::Off) {
            let stored = self.md.html_stash.store(StashedHtml::Text(text));
            self.handle_data(&stored);
        } else {
            self.handle_data(&text);
        }
        self.open_inline_tag(tag);
        if CDATA_CONTENT_ELEMENTS.contains(&tag) || RCDATA_CONTENT_ELEMENTS.contains(&tag) {
            // A standalone tag in a code span (see #1036).
            self.clear_cdata_mode();
        }
    }

    /// The `md_in_html` `get_state`.
    fn extra_state(&self, tag: &str, attrs: &[(String, String)]) -> MdState {
        let mut md_attr = attrs
            .iter()
            .find(|(k, _)| k == "markdown")
            .map(|(_, v)| v.clone())
            .unwrap_or_else(|| "0".to_string());
        if md_attr == "markdown" {
            // `<tag markdown>` is the same as `<tag markdown='1'>`.
            md_attr = "1".to_string();
        }
        let parent_state = self.mdstate.last().cloned().unwrap_or(MdState::None);
        if parent_state == MdState::Off
            || (parent_state == MdState::Span && md_attr != "0")
        {
            // Only use the parent state if it is more restrictive than the
            // markdown attribute.
            md_attr = match parent_state {
                MdState::Off => "off".to_string(),
                MdState::Span => "span".to_string(),
                _ => md_attr,
            };
        }
        let is_block_tag = self.block_level_tags(tag);
        let block = (md_attr == "1" && is_block_tag)
            || (md_attr == "block" && (is_block_tag || SPAN_TAGS.contains(&tag)));
        let span = (md_attr == "1" && SPAN_TAGS.contains(&tag))
            || (md_attr == "span" && (is_block_tag || SPAN_TAGS.contains(&tag)));
        if block {
            MdState::Block
        } else if span {
            MdState::Span
        } else if self.md.is_block_level(tag) {
            MdState::Off
        } else {
            MdState::None
        }
    }

    /// The plain `handle_starttag`, used by `md_in_html` for the raw fallback.
    fn plain_starttag(&mut self, tag: &str, attrs: &[(String, Option<String>)]) {
        let saved = std::mem::replace(&mut self.md_in_html, false);
        self.handle_starttag(tag, attrs);
        self.md_in_html = saved;
    }

    /// The `md_in_html` `handle_endtag`.
    #[allow(clippy::too_many_lines)]
    fn extra_endtag(&mut self, tag: &str) {
        if !self.md.is_block_level(tag) {
            // A span level tag.
            if self.inraw {
                self.plain_endtag(tag);
                return;
            }
            let text = self.get_endtag_text(tag);
            if self.mdstate.last() == Some(&MdState::Off) {
                let stored = self.md.html_stash.store(StashedHtml::Text(text));
                self.handle_data(&stored);
            } else {
                self.handle_data(&text);
            }
            self.close_inline_tag(tag);
            return;
        }
        if self.inraw {
            self.plain_endtag(tag);
            return;
        }
        if !self.mdstack.contains(&tag.to_string()) {
            // Treat an orphan closing tag as a span level tag.
            let text = self.get_endtag_text(tag);
            if self.mdstate.last() == Some(&MdState::Off) {
                let stored = self.md.html_stash.store(StashedHtml::Text(text));
                self.handle_data(&stored);
            } else {
                self.handle_data(&text);
            }
            return;
        }
        // Close the element and any unclosed children. The first element of
        // the stack is the root of this block.
        let root = self.build.first().copied();
        while !self.mdstack.is_empty() {
            let item = self.mdstack.pop().unwrap();
            self.mdstate.pop();
            self.mdstarted.pop();
            self.build.pop();
            if item == tag {
                break;
            }
        }
        self.closed_root = root;
        if self.mdstack.is_empty() {
            // The last item in the stack is closed: stash it.
            let element = self.take_build_element();
            if let Some(element) = element {
                // If there is only one newline before the block element,
                // add another.
                let item = self.cleandoc.last().cloned().unwrap_or_default();
                if !item.ends_with("\n\n") && item.ends_with('\n') {
                    self.cleandoc.push("\n".to_string());
                }
                // Flatten the Markdown blocks so that their content is parsed
                // like it would be outside them.
                self.flatten_element(element);
                let (tree, node) = self.take_tree();
                let stored = self.md.html_stash.store(StashedHtml::Element(tree, node));
                self.cleandoc.push(stored);
                self.cleandoc.push("\n\n".to_string());
                self.state_clear();
                // Check whether the element has a tail.
                let start = self.line_offset()
                    + crate::pytext::byte_index(&self.rawdata, self.offset)
                    + self.get_endtag_text(tag).len();
                if !blank_line_re()
                    .is_match(&self.rawdata[start.min(self.rawdata.len())..])
                    .unwrap_or(false)
                {
                    // More content exists after the end tag.
                    self.intail = true;
                }
            }
        }
    }

    fn state_clear(&mut self) {
        // The state of the Markdown blocks is cleared when a block is closed.
        self.mdstate.clear();
    }

    /// The root element of the block which was just closed.
    fn take_build_element(&mut self) -> Option<NodeId> {
        self.closed_root.take()
    }

    /// Take the built tree, with the root of the closed block.
    fn take_tree(&mut self) -> (Tree, NodeId) {
        let root = self.closed_root.unwrap_or(0);
        (std::mem::take(&mut self.build_tree), root)
    }

    /// Flatten the HTML structure of the Markdown blocks so that when they get
    /// parsed, the content is parsed inside the blocks as it would be outside.
    ///
    /// The children are stashed as elements and the block reduced to its text,
    /// as having real HTML elements in the tree can cause unpredictable issues
    /// for extensions.
    fn flatten_element(&mut self, element: NodeId) {
        let mut current = Some(element);
        let mut last: Vec<NodeId> = Vec::new();
        while let Some(node) = current {
            let children = self.build_tree.nodes[node].children.clone();
            for child in children {
                self.build_tree.remove(node, child);
                let mut text = self.build_tree.text_or(node);
                let mut tail = self.build_tree.tail_or(child);
                self.build_tree.set_tail_t(child, None);
                let state = self.build_tree.get_attr_or(child, "markdown", "off");

                // Add a newline to the tail if it is not just a trailing one.
                if tail != "\n" {
                    tail = format!("\n{}", tail.trim_end_matches('\n'));
                }
                // Ensure there is an empty new line between the blocks.
                if !text.ends_with("\n\n") {
                    text = format!("{}\n\n", text.trim_end_matches('\n'));
                }

                if state != "span" && state != "block" {
                    // Non-Markdown HTML is not recursively parsed for Markdown,
                    // so the markers are removed and it is stashed as is.
                    self.build_tree.del_attr(child, "markdown");
                    for descendant in self.build_tree.iter(child) {
                        self.build_tree.del_attr(descendant, "markdown");
                    }
                }

                // The child is stashed in a tree of its own.
                let mut subtree = Tree::new();
                let copy = subtree.import_subtree(&self.build_tree, child);
                let stored = self
                    .md
                    .html_stash
                    .store(StashedHtml::Element(subtree, copy));
                self.build_tree.set_text(node, format!("{text}{stored}{tail}"));
                if state == "span" || state == "block" {
                    last.push(child);
                }
            }
            current = if last.is_empty() {
                None
            } else {
                Some(last.remove(0))
            };
        }
    }

    /// `etree.TreeBuilder.data`: append text to the element being built.
    fn build_data(&mut self, data: &str) {
        if data.is_empty() {
            return;
        }
        let Some(current) = self.build.last().copied() else {
            return;
        };
        if self.build_tree.nodes[current].children.is_empty() {
            let text = self.build_tree.text_or(current);
            self.build_tree.set_text(current, format!("{text}{data}"));
        } else if let Some(child) = self.build_tree.nodes[current].children.last().copied() {
            let tail = self.build_tree.tail_or(child);
            self.build_tree.set_tail(child, format!("{tail}{data}"));
        }
    }

    fn plain_endtag(&mut self, tag: &str) {
        let saved = std::mem::replace(&mut self.md_in_html, false);
        self.handle_endtag(tag);
        self.md_in_html = saved;
    }
}

/// The tags in which the content only gets span level parsing.
const SPAN_TAGS: &[&str] = &[
    "address", "dd", "dt", "h1", "h2", "h3", "h4", "h5", "h6", "legend", "li", "p", "summary",
    "td", "th",
];

/// The tags which never get their content parsed.
const RAW_TAGS: &[&str] = &["canvas", "math", "option", "pre", "script", "style", "textarea"];

/// The tags which should always be empty.
const EMPTY_TAGS: &[&str] = &["hr"];
