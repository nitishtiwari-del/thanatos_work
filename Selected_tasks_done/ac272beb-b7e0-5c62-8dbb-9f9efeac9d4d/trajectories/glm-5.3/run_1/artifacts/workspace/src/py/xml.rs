//! `xml.etree.ElementTree` for the stringtable tools.
//!
//! The parser keeps the document as ElementTree sees it (text and tails in
//! place, comments only when asked for) and reports the same errors expat
//! reports, with the same wording and line/column.  Serialisation follows
//! `ElementTree.write` byte for byte.

/// The tag expat gives comment nodes; the stringtable tools compare and skip
/// it, and the serialiser prints `<!--...-->` for it.
pub const COMMENT_TAG: &str = "#comment";

/// A parse error, formatted like `xml.etree.ElementTree.ParseError`.
#[derive(Debug, Clone)]
pub struct ParseError(pub String);

impl std::fmt::Display for ParseError {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        f.write_str(&self.0)
    }
}

/// An element: attributes in document order, text before the first child
/// and the tail after the closing tag.
#[derive(Debug, Clone, Default)]
pub struct Element {
    pub tag: String,
    pub attrib: Vec<(String, String)>,
    pub text: Option<String>,
    pub tail: Option<String>,
    pub children: Vec<Element>,
}

impl Element {
    /// `element.get(name)`.
    pub fn get(&self, name: &str) -> Option<&str> {
        self.attrib
            .iter()
            .find(|(k, _)| k == name)
            .map(|(_, v)| v.as_str())
    }

    /// `element.set(name, value)`: replace or append, keeping order.
    pub fn set(&mut self, name: &str, value: &str) {
        match self.attrib.iter_mut().find(|(k, _)| k == name) {
            Some(slot) => slot.1 = value.to_string(),
            None => self.attrib.push((name.to_string(), value.to_string())),
        }
    }

    /// `element.find(tag)`: first direct child with that tag.
    pub fn find(&self, tag: &str) -> Option<&Element> {
        self.children.iter().find(|c| c.tag == tag)
    }

    /// `element.find(tag)`, mutably.
    pub fn find_mut(&mut self, tag: &str) -> Option<&mut Element> {
        self.children.iter_mut().find(|c| c.tag == tag)
    }

    /// `element.findall(tag)`: every direct child with that tag.
    pub fn findall(&self, tag: &str) -> Vec<&Element> {
        self.children.iter().filter(|c| c.tag == tag).collect()
    }

    /// `element.findall(".//tag")`: every descendant with that tag, document
    /// order.
    pub fn findall_recursive(&self, tag: &str) -> Vec<&Element> {
        let mut out = Vec::new();
        collect_descendants(self, tag, &mut out);
        out
    }

    /// `tree.iter(tag)`: this element and its descendants in document order.
    pub fn iter(&self, tag: &str) -> Vec<&Element> {
        let mut out = Vec::new();
        collect_iter(self, tag, &mut out);
        out
    }

    /// `element.remove(child)`: removes the first child with that tag (the
    /// tools only remove elements they just looked up by tag).
    pub fn remove_first(&mut self, tag: &str) {
        if let Some(i) = self.children.iter().position(|c| c.tag == tag) {
            self.children.remove(i);
        }
    }

    /// `element.insert(0, child)`.
    /// The descendant at an index path, for tools that walk a known tree.
    pub fn at_path_mut(&mut self, path: &[usize]) -> &mut Element {
        let (first, rest) = path.split_first().expect("non-empty path");
        let node = &mut self.children[*first];
        if rest.is_empty() {
            node
        } else {
            node.at_path_mut(rest)
        }
    }

    /// The descendant at an index path, for reading.
    pub fn at_path(&self, path: &[usize]) -> &Element {
        let (first, rest) = path.split_first().expect("non-empty path");
        let node = &self.children[*first];
        if rest.is_empty() {
            node
        } else {
            node.at_path(rest)
        }
    }

    /// The index path of every descendant whose tag matches, in document order.
    pub fn findall_paths(&self, tag: &str, recursive: bool) -> Vec<Vec<usize>> {
        let mut out = Vec::new();
        self.collect_paths(tag, recursive, &mut Vec::new(), &mut out);
        out
    }

    /// Recursive worker for [`Element::findall_paths`].
    fn collect_paths(
        &self,
        tag: &str,
        recursive: bool,
        prefix: &mut Vec<usize>,
        out: &mut Vec<Vec<usize>>,
    ) {
        for (i, child) in self.children.iter().enumerate() {
            prefix.push(i);
            if child.tag == tag {
                out.push(prefix.clone());
            }
            self.children[i].collect_paths(tag, recursive, prefix, out);
            prefix.pop();
        }
        let _ = recursive;
    }

    /// Removes and returns the first child with the given tag.
    pub fn remove_tag(&mut self, tag: &str) -> Option<Element> {
        let pos = self.children.iter().position(|c| c.tag == tag)?;
        Some(self.children.remove(pos))
    }

    /// `insert(0, child)`: a child before all others, as a `list` does.
    pub fn insert_front(&mut self, child: Element) {
        self.children.insert(0, child);
    }

    /// Serialises this element and its tail.
    pub fn serialize(&self, out: &mut String) {
        if self.tag == COMMENT_TAG {
            out.push_str("<!--");
            out.push_str(&escape_cdata(self.text.as_deref().unwrap_or("")));
            out.push_str("-->");
        } else {
            out.push('<');
            out.push_str(&self.tag);
            for (k, v) in &self.attrib {
                out.push(' ');
                out.push_str(k);
                out.push_str("=\"");
                out.push_str(&escape_attrib(v));
                out.push('"');
            }
            let text = self.text.as_deref().unwrap_or("");
            if !text.is_empty() || !self.children.is_empty() {
                out.push('>');
                out.push_str(&escape_cdata(text));
                for c in &self.children {
                    c.serialize(out);
                }
                out.push_str("</");
                out.push_str(&self.tag);
                out.push('>');
            } else {
                out.push_str(" />");
            }
        }
        if let Some(tail) = &self.tail {
            out.push_str(&escape_cdata(tail));
        }
    }
}

fn collect_descendants<'a>(elem: &'a Element, tag: &str, out: &mut Vec<&'a Element>) {
    for c in &elem.children {
        if c.tag == tag {
            out.push(c);
        }
        collect_descendants(c, tag, out);
    }
}

fn collect_iter<'a>(elem: &'a Element, tag: &str, out: &mut Vec<&'a Element>) {
    if elem.tag == tag {
        out.push(elem);
    }
    for c in &elem.children {
        collect_iter(c, tag, out);
    }
}

/// `ElementTree.write(file, encoding="utf-8", xml_declaration=True)`.
pub fn write_with_declaration(root: &Element) -> String {
    let mut out = String::new();
    out.push_str("<?xml version='1.0' encoding='utf-8'?>\n");
    root.serialize(&mut out);
    out
}

/// `_escape_cdata`: `&`, `<` and `>` in character data.
fn escape_cdata(text: &str) -> String {
    let mut out = String::with_capacity(text.len());
    for c in text.chars() {
        match c {
            '&' => out.push_str("&amp;"),
            '<' => out.push_str("&lt;"),
            '>' => out.push_str("&gt;"),
            c => out.push(c),
        }
    }
    out
}

/// `_escape_attrib`: `&`, `<`, `>`, `"` and control-character references.
fn escape_attrib(text: &str) -> String {
    let mut out = String::with_capacity(text.len());
    for c in text.chars() {
        match c {
            '&' => out.push_str("&amp;"),
            '<' => out.push_str("&lt;"),
            '>' => out.push_str("&gt;"),
            '"' => out.push_str("&quot;"),
            '\r' => out.push_str("&#13;"),
            '\n' => out.push_str("&#10;"),
            '\t' => out.push_str("&#09;"),
            c => out.push(c),
        }
    }
    out
}

/// `ET.parse(file).getroot()` for a document already read as text.
///
/// `keep_comments` mirrors `TreeBuilder(insert_comments=True)`.
pub fn fromstring(text: &str, keep_comments: bool) -> Result<Element, ParseError> {
    Parser::new(text, keep_comments).parse_document()
}

struct Parser<'a> {
    bytes: &'a [u8],
    pos: usize,
    keep_comments: bool,
}

impl<'a> Parser<'a> {
    fn new(text: &'a str, keep_comments: bool) -> Self {
        Parser { bytes: text.as_bytes(), pos: 0, keep_comments }
    }

    /// Line and column (zero-based column, like expat's messages).
    fn line_col(&self, pos: usize) -> (usize, usize) {
        let mut line = 1usize;
        let mut col = 0usize;
        for &b in &self.bytes[..pos.min(self.bytes.len())] {
            if b == b'\n' {
                line += 1;
                col = 0;
            } else {
                col += 1;
            }
        }
        (line, col)
    }

    fn error(&self, message: &str, pos: usize) -> ParseError {
        let (line, col) = self.line_col(pos);
        ParseError(format!("{message}: line {line}, column {col}"))
    }

    /// Character data is anything but the byte-level control characters.
    fn skip_ws(&mut self) {
        while matches!(
            self.bytes.get(self.pos),
            Some(b' ') | Some(b'\t') | Some(b'\n') | Some(b'\r')
        )
        {
            self.pos += 1;
        }
    }

    fn peek(&self) -> Option<u8> {
        self.bytes.get(self.pos).copied()
    }

    fn starts_with(&self, s: &str) -> bool {
        self.bytes[self.pos.min(self.bytes.len())..].starts_with(s.as_bytes())
    }

    fn parse_document(&mut self) -> Result<Element, ParseError> {
        // Prolog: whitespace, declaration, comments, doctype and PIs.
        loop {
            self.skip_ws();
            if self.starts_with("<?") {
                self.skip_until("?>")?;
            } else if self.starts_with("<!--") {
                self.parse_comment()?;
            } else if self.starts_with("<!DOCTYPE") {
                self.skip_doctype()?;
            } else {
                break;
            }
        }
        match self.peek() {
            Some(b'<') => {}
            Some(_) => return Err(self.error("syntax error", self.pos)),
            None => return Err(self.error("no element found", self.pos)),
        }
        let root = self.parse_element()?;
        // Epilog: only whitespace, comments and PIs are allowed.
        loop {
            let before = self.pos;
            self.skip_ws();
            match self.peek() {
                None => break,
                Some(b'<') if self.starts_with("<!--") => {
                    self.parse_comment()?;
                }
                Some(b'<') if self.starts_with("<?") => {
                    self.skip_until("?>")?;
                }
                Some(b'<') => {
                    if self.starts_with("</") {
                        return Err(self.error("not well-formed (invalid token)", self.pos + 1));
                    }
                    return Err(self.error("junk after document element", self.pos));
                }
                Some(_) => {
                    return Err(self.error("junk after document element", before));
                }
            }
        }
        Ok(root)
    }

    fn skip_until(&mut self, close: &str) -> Result<(), ParseError> {
        match self.bytes[self.pos..].windows(close.len()).position(|w| w == close.as_bytes()) {
            Some(i) => {
                self.pos += i + close.len();
                Ok(())
            }
            None => Err(self.error("no element found", self.bytes.len())),
        }
    }

    fn parse_comment(&mut self) -> Result<(), ParseError> {
        // Only called where the input starts with "<!--".
        self.pos += 4;
        match self.bytes[self.pos..].windows(3).position(|w| w == b"-->") {
            Some(i) => {
                self.pos += i + 3;
                Ok(())
            }
            None => Err(self.error("no element found", self.bytes.len())),
        }
    }

    fn skip_doctype(&mut self) -> Result<(), ParseError> {
        // Bracket-aware skip; internal subsets in stringtables do not occur.
        let mut depth = 0usize;
        while let Some(b) = self.peek() {
            match b {
                b'[' => depth += 1,
                b']' => depth = depth.saturating_sub(1),
                b'>' if depth == 0 => {
                    self.pos += 1;
                    return Ok(());
                }
                _ => {}
            }
            self.pos += 1;
        }
        Err(self.error("no element found", self.bytes.len()))
    }

    fn parse_name(&mut self) -> Result<String, ParseError> {
        let start = self.pos;
        while let Some(b) = self.peek() {
            if is_name_byte(b) {
                self.pos += 1;
            } else {
                break;
            }
        }
        if self.pos == start {
            return Err(self.error("not well-formed (invalid token)", self.pos));
        }
        Ok(String::from_utf8_lossy(&self.bytes[start..self.pos]).into_owned())
    }

    /// Parses one element, including its closing tag and any trailing text.
    fn parse_element(&mut self) -> Result<Element, ParseError> {
        self.pos += 1; // '<'
        let tag = self.parse_name()?;
        let mut elem = Element { tag: tag.clone(), ..Default::default() };
        // Attributes.
        loop {
            let ws_start = self.pos;
            self.skip_ws();
            if self.peek() == Some(b'>') {
                self.pos += 1;
                break;
            }
            if self.starts_with("/>") {
                self.pos += 2;
                return Ok(elem);
            }
            if ws_start == self.pos {
                return Err(self.error("not well-formed (invalid token)", self.pos));
            }
            let attr_name = self.parse_name()?;
            self.skip_ws();
            if self.peek() != Some(b'=') {
                return Err(self.error("not well-formed (invalid token)", self.pos));
            }
            self.pos += 1;
            self.skip_ws();
            let quote = match self.peek() {
                Some(q @ (b'"' | b'\'')) => q,
                _ => return Err(self.error("not well-formed (invalid token)", self.pos)),
            };
            self.pos += 1;
            let value = self.parse_attribute_value(quote)?;
            match elem.attrib.iter_mut().find(|(k, _)| *k == attr_name) {
                Some(slot) => slot.1 = value,
                None => elem.attrib.push((attr_name, value)),
            }
        }
        // Content until the matching close tag.
        //
        // Character data accumulates in `pending` and is flushed into the
        // element's text or, once a child exists, into that child's tail:
        // exactly what `TreeBuilder` does with its data buffer.
        let mut pending: Option<String> = None;
        let mut last_child: Option<usize> = None;
        loop {
            let chunk_start = self.pos;
            if !self.consume_text()? {
                return Err(self.error("no element found", self.bytes.len()));
            }
            let decoded = decode_text(&self.bytes[chunk_start..self.pos], chunk_start, self)?;
            if !decoded.is_empty() {
                pending.get_or_insert_with(String::new).push_str(&decoded);
            }
            if self.peek() != Some(b'<') {
                return Err(self.error("no element found", self.bytes.len()));
            }
            if self.starts_with("<!--") {
                if self.keep_comments {
                    self.flush(&mut pending, &mut elem, &last_child);
                    let comment = self.parse_comment_body()?;
                    elem.children.push(comment);
                    last_child = Some(elem.children.len() - 1);
                } else {
                    self.parse_comment()?;
                }
                continue;
            }
            if self.starts_with("<![CDATA[") {
                self.pos += 9;
                match self.bytes[self.pos..].windows(3).position(|w| w == b"]]>") {
                    Some(i) => {
                        pending
                            .get_or_insert_with(String::new)
.push_str(&String::from_utf8_lossy(&self.bytes[self.pos..self.pos + i]));
                        self.pos += i + 3;
                    }
                    None => return Err(self.error("no element found", self.bytes.len())),
                }
                continue;
            }
            if self.starts_with("<?") {
                self.skip_until("?>")?;
                continue;
            }
            if self.starts_with("</") {
                let close_start = self.pos;
                self.pos += 2;
                let name = self.parse_name()?;
                if name != tag {
                    return Err(self.error("mismatched tag", close_start + 2));
                }
                self.skip_ws();
                if self.peek() != Some(b'>') {
                    return Err(self.error("not well-formed (invalid token)", self.pos));
                }
                self.pos += 1;
                self.flush(&mut pending, &mut elem, &last_child);
                return Ok(elem);
            }
            // A child element.
            self.flush(&mut pending, &mut elem, &last_child);
            let child = self.parse_element()?;
            elem.children.push(child);
            last_child = Some(elem.children.len() - 1);
        }
    }

    /// Moves buffered character data into the element's text or the tail of
    /// its last child, the way `TreeBuilder._flush` does.
    fn flush(&self, pending: &mut Option<String>, elem: &mut Element, last_child: &Option<usize>) {
        let text = match pending.take() {
            Some(text) if !text.is_empty() => text,
            _ => return,
        };
        match *last_child {
            Some(i) => elem.children[i].tail = Some(text),
            None => {
                if elem.text.is_none() {
                    elem.text = Some(text);
                }
            }
        }
    }

    /// A comment node, with `TreeBuilder`'s shape (text, no attributes).
    fn parse_comment_body(&mut self) -> Result<Element, ParseError> {
        self.pos += 4; // "<!--"
        match self.bytes[self.pos..].windows(3).position(|w| w == b"-->") {
            Some(i) => {
                let text =
                    String::from_utf8_lossy(&self.bytes[self.pos..self.pos + i]).into_owned();
                self.pos += i + 3;
                Ok(Element {
                    tag: COMMENT_TAG.to_string(),
                    text: Some(text),
                    ..Default::default()
                })
            }
            None => Err(self.error("no element found", self.bytes.len())),
        }
    }

    /// Consumes character data up to the next `<`; false at end of input.
    fn consume_text(&mut self) -> Result<bool, ParseError> {
        while let Some(b) = self.peek() {
            if b == b'<' {
                return Ok(true);
            }
            if b == b'&' {
                self.pos += 1;
                self.consume_reference()?;
                continue;
            }
            if b < 0x20 && b != b'\t' && b != b'\n' && b != b'\r' {
                return Err(self.error("not well-formed (invalid token)", self.pos));
            }
            self.pos += 1;
        }
        Ok(false)
    }

    /// Consumes an entity or character reference (the `&` is already eaten).
    fn consume_reference(&mut self) -> Result<(), ParseError> {
        let start = self.pos;
        if self.peek() == Some(b'#') {
            self.pos += 1;
            if matches!(self.peek(), Some(b'x') | Some(b'X')) {
                self.pos += 1;
                while matches!(
            self.peek(),
            Some(b'0'..=b'9') | Some(b'a'..=b'f') | Some(b'A'..=b'F')
        )
                {
                    self.pos += 1;
                }
            } else {
                while matches!(self.peek(), Some(b'0'..=b'9')) {
                    self.pos += 1;
                }
            }
            if self.peek() == Some(b';') && self.pos > start + 1 {
                self.pos += 1;
                return Ok(());
            }
            return Err(self.error("not well-formed (invalid token)", self.pos));
        }
        while let Some(b) = self.peek() {
            if b == b';' {
                if self.pos > start {
                    self.pos += 1;
                    return Ok(());
                }
                break;
            }
            if !is_name_byte(b) {
                break;
            }
            self.pos += 1;
        }
        Err(self.error("not well-formed (invalid token)", self.pos))
    }

    fn parse_attribute_value(&mut self, quote: u8) -> Result<String, ParseError> {
        let mut out = String::new();
        loop {
            match self.peek() {
                None => return Err(self.error("no element found", self.bytes.len())),
                Some(b) if b == quote => {
                    self.pos += 1;
                    return Ok(out);
                }
                Some(b'&') => {
                    self.pos += 1;
                    let start = self.pos;
                    self.consume_reference()?;
                    // The reference's name, without the `;` that ends it.
                    let name = String::from_utf8_lossy(&self.bytes[start..self.pos - 1]);
                    match decode_reference(&name) {
                        Some(decoded) => out.push_str(&decoded),
                        // Expat reports an undefined entity in an attribute
                        // value against the start of the document.
                        None => return Err(self.error("undefined entity", 0)),
                    }
                }
                Some(b) if b == b'<' => {
                    return Err(self.error("not well-formed (invalid token)", self.pos));
                }
                Some(b) => {
                    // Literal whitespace becomes a single space, per XML's
                    // attribute-value normalisation.
                    if b == b'\t' || b == b'\n' || b == b'\r' {
                        out.push(' ');
                        self.pos += 1;
                    } else {
                        let len = utf8_len(b);
                        out.push_str(
                            &String::from_utf8_lossy(&self.bytes[self.pos..self.pos + len]),
                        );
                        self.pos += len;
                    }
                }
            }
        }
    }
}

fn is_name_byte(b: u8) -> bool {
    b.is_ascii_alphanumeric()
        || b == b'_'
        || b == b'-'
        || b == b'.'
        || b == b':'
        || b >= 0x80
}

fn utf8_len(b: u8) -> usize {
    if b < 0x80 {
        1
    } else if b < 0xE0 {
        2
    } else if b < 0xF0 {
        3
    } else {
        4
    }
}

/// Decodes character data, resolving the predefined entities and numeric
/// references.  `start` is the offset of `bytes` in the document, for error
/// positions.
fn decode_text(bytes: &[u8], start: usize, parser: &Parser<'_>) -> Result<String, ParseError> {
    let text = String::from_utf8_lossy(bytes);
    let mut out = String::with_capacity(text.len());
    let mut rest: &str = &text;
    while let Some(i) = rest.find('&') {
        out.push_str(&rest[..i]);
        let after = &rest[i + 1..];
        let end = match after.find(';') {
            Some(end) if end > 0 => end,
            _ => return Err(parser.error("not well-formed (invalid token)", start + i + 1)),
        };
        let name = &after[..end];
        match decode_reference(name) {
            Some(s) => out.push_str(&s),
            None => {
                return Err(parser.error("undefined entity", start + i));
            }
        }
        rest = &after[end + 1..];
    }
    out.push_str(rest);
    Ok(out)
}

/// The five predefined entities and numeric references.
fn decode_reference(name: &str) -> Option<String> {
    match name {
        "amp" => Some("&".to_string()),
        "lt" => Some("<".to_string()),
        "gt" => Some(">".to_string()),
        "quot" => Some("\"".to_string()),
        "apos" => Some("'".to_string()),
        _ => {
            let body = name.strip_prefix('#')?;
            let cp = if let Some(hex) = body.strip_prefix('x').or_else(|| body.strip_prefix('X'))
            {
                u32::from_str_radix(hex, 16).ok()?
            } else {
            body.parse::<u32>().ok()?
            };
            char::from_u32(cp).map(|c| c.to_string())
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn ser(s: &str, keep_comments: bool) -> String {
        let root = fromstring(s, keep_comments).unwrap();
        write_with_declaration(&root)
    }

    #[test]
    fn round_trips_a_stringtable() {
        let src = "<?xml version=\"1.0\" encoding=\"utf-8\"?>\n<Project name=\"AFM\">\n    <Package name=\"X\">\n        <Key ID=\"STR_A\">\n            <English>a</English>\n        </Key>\n    </Package>\n</Project>\n";
        assert_eq!(
            ser(src, true),
            "<?xml version='1.0' encoding='utf-8'?>\n<Project name=\"AFM\">\n    <Package name=\"X\">\n        <Key ID=\"STR_A\">\n            <English>a</English>\n        </Key>\n    </Package>\n</Project>"
        );
    }

    #[test]
    fn keeps_comments_and_tails() {
        let out = ser("<a>t<!-- c -->u<b/></a>", true);
        assert_eq!(out, "<?xml version='1.0' encoding='utf-8'?>\n<a>t<!-- c -->u<b /></a>");
    }

    #[test]
    fn drops_comments_by_default() {
        let out = ser("<a>x<!-- c -->y</a>", false);
        assert_eq!(out, "<?xml version='1.0' encoding='utf-8'?>\n<a>xy</a>");
    }

    #[test]
    fn escapes_like_elementtree() {
        let out = ser("<a q=\"x&quot;y\">&amp;&lt;&gt;</a>", false);
        assert_eq!(
            out,
            "<?xml version='1.0' encoding='utf-8'?>\n<a q=\"x&quot;y\">&amp;&lt;&gt;</a>"
        );
    }

    #[test]
    fn reports_expat_errors() {
        assert_eq!(
            fromstring("<a><b></c></a>", false).unwrap_err().0,
            "mismatched tag: line 1, column 8"
        );
        assert_eq!(
            fromstring("not xml", false).unwrap_err().0,
            "syntax error: line 1, column 0"
        );
        assert_eq!(
            fromstring("<a>\n<b>", false).unwrap_err().0,
            "no element found: line 2, column 3"
        );
        assert_eq!(
            fromstring("<a>&</a>", false).unwrap_err().0,
            "not well-formed (invalid token): line 1, column 4"
        );
        assert_eq!(
            fromstring("<a/><b/>", false).unwrap_err().0,
            "junk after document element: line 1, column 4"
        );
        assert_eq!(
            fromstring("<a></a></b>", false).unwrap_err().0,
            "not well-formed (invalid token): line 1, column 8"
        );
        assert_eq!(
            fromstring("<a>x</a>y", false).unwrap_err().0,
            "junk after document element: line 1, column 8"
        );
    }
}
