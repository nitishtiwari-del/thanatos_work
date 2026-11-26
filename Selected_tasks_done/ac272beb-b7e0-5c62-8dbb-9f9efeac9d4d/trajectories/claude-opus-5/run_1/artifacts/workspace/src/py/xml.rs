//! A small XML document model that parses and serialises the way
//! `xml.etree.ElementTree` does, including its error texts.

use std::fmt;

/// What an [`Element`] represents.
#[derive(Clone, Debug, PartialEq, Eq)]
pub enum Tag {
    /// A regular element with the given name.
    Named(String),
    /// A comment; `ElementTree` models these as elements with a callable tag,
    /// so they never compare equal to a tag name.
    Comment,
}

/// A node of the document tree.
#[derive(Clone, Debug)]
pub struct Element {
    pub tag: Tag,
    pub attrs: Vec<(String, String)>,
    pub text: Option<String>,
    pub children: Vec<Element>,
    pub tail: Option<String>,
}

impl Element {
    /// Creates an empty element with the given tag name.
    pub fn new(name: &str) -> Element {
        Element {
            tag: Tag::Named(name.to_string()),
            attrs: Vec::new(),
            text: None,
            children: Vec::new(),
            tail: None,
        }
    }

    /// The tag name, or `None` for a comment.
    pub fn name(&self) -> Option<&str> {
        match &self.tag {
            Tag::Named(n) => Some(n),
            Tag::Comment => None,
        }
    }

    /// `Element.get(key)`.
    pub fn get(&self, key: &str) -> Option<&str> {
        self.attrs
            .iter()
            .find(|(k, _)| k == key)
            .map(|(_, v)| v.as_str())
    }

    /// `Element.set(key, value)`, appending new attributes at the end.
    pub fn set(&mut self, key: &str, value: &str) {
        match self.attrs.iter_mut().find(|(k, _)| k == key) {
            Some(slot) => slot.1 = value.to_string(),
            None => self.attrs.push((key.to_string(), value.to_string())),
        }
    }

    /// `Element.find(name)`: the first direct child with that tag.
    pub fn find(&self, name: &str) -> Option<&Element> {
        self.children.iter().find(|c| c.name() == Some(name))
    }

    /// Mutable form of [`Element::find`].
    pub fn find_mut(&mut self, name: &str) -> Option<&mut Element> {
        self.children.iter_mut().find(|c| c.name() == Some(name))
    }

    /// `Element.findall(name)`: every direct child with that tag.
    pub fn findall(&self, name: &str) -> Vec<&Element> {
        self.children
            .iter()
            .filter(|c| c.name() == Some(name))
            .collect()
    }

    /// `Element.findall(".//name")`: every descendant with that tag.
    pub fn find_descendants(&self, name: &str) -> Vec<&Element> {
        let mut out = Vec::new();
        for child in &self.children {
            if child.name() == Some(name) {
                out.push(child);
            }
            out.extend(child.find_descendants(name));
        }
        out
    }

    /// `Element.iter(name)`: this element and every descendant with that tag.
    pub fn iter_tag(&self, name: &str) -> Vec<&Element> {
        let mut out = Vec::new();
        if self.name() == Some(name) {
            out.push(self);
        }
        out.extend(self.find_descendants(name));
        out
    }

    /// Removes the first direct child with the given tag.
    pub fn remove_child(&mut self, name: &str) -> bool {
        if let Some(index) = self.children.iter().position(|c| c.name() == Some(name)) {
            self.children.remove(index);
            return true;
        }
        false
    }

    /// Moves the first direct child with the given tag to the front.
    pub fn move_child_to_front(&mut self, name: &str) -> bool {
        if let Some(index) = self.children.iter().position(|c| c.name() == Some(name)) {
            let child = self.children.remove(index);
            self.children.insert(0, child);
            return true;
        }
        false
    }
}

/// A parse failure carrying the text `ElementTree.ParseError` would stringify to.
#[derive(Debug)]
pub struct ParseError {
    pub message: String,
}

impl fmt::Display for ParseError {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        f.write_str(&self.message)
    }
}

impl std::error::Error for ParseError {}

/// Parses a document from raw bytes, as `ElementTree.parse` does with a path.
pub fn parse_bytes(data: &[u8], keep_comments: bool) -> Result<Element, ParseError> {
    match std::str::from_utf8(data) {
        Ok(source) => parse(source, keep_comments),
        Err(err) => {
            let valid = &data[..err.valid_up_to()];
            let prefix = std::str::from_utf8(valid).unwrap_or("");
            let line = prefix.matches('\n').count() + 1;
            let column = match prefix.rfind('\n') {
                Some(index) => prefix[index + 1..].chars().count(),
                None => prefix.chars().count(),
            };
            Err(ParseError {
                message: format!("not well-formed (invalid token): line {line}, column {column}"),
            })
        }
    }
}

/// Parses a document, keeping comments when `keep_comments` is set, which
/// corresponds to `TreeBuilder(insert_comments=True)`.
pub fn parse(source: &str, keep_comments: bool) -> Result<Element, ParseError> {
    Parser {
        chars: source.chars().collect(),
        pos: 0,
        keep_comments,
    }
    .parse_document()
}

struct Parser {
    chars: Vec<char>,
    pos: usize,
    keep_comments: bool,
}

impl Parser {
    fn error(&self, what: &str, at: usize) -> ParseError {
        let (line, column) = self.line_column(at);
        ParseError {
            message: format!("{what}: line {line}, column {column}"),
        }
    }

    fn line_column(&self, at: usize) -> (usize, usize) {
        let mut line = 1;
        let mut column = 0;
        for c in &self.chars[..at.min(self.chars.len())] {
            if *c == '\n' {
                line += 1;
                column = 0;
            } else {
                column += 1;
            }
        }
        (line, column)
    }

    fn peek(&self) -> Option<char> {
        self.chars.get(self.pos).copied()
    }

    fn starts_with(&self, word: &str) -> bool {
        self.chars[self.pos.min(self.chars.len())..]
            .iter()
            .take(word.chars().count())
            .copied()
            .eq(word.chars())
    }

    fn parse_document(&mut self) -> Result<Element, ParseError> {
        let mut root: Option<Element> = None;
        loop {
            let start = self.pos;
            if self.pos >= self.chars.len() {
                break;
            }
            if self.starts_with("<?") {
                self.skip_until("?>", start)?;
            } else if self.starts_with("<!--") {
                self.skip_until("-->", start)?;
            } else if self.starts_with("<!") {
                self.skip_doctype(start)?;
            } else if self.peek() == Some('<') {
                if root.is_some() {
                    return Err(self.error("junk after document element", start));
                }
                root = Some(self.parse_element()?);
            } else {
                let c = self.peek().unwrap();
                if c.is_whitespace() {
                    self.pos += 1;
                } else if root.is_some() {
                    return Err(self.error("junk after document element", start));
                } else {
                    return Err(self.error("syntax error", start));
                }
            }
        }
        match root {
            Some(root) => Ok(root),
            None => Err(self.error("no element found", self.chars.len())),
        }
    }

    fn skip_until(&mut self, terminator: &str, start: usize) -> Result<(), ParseError> {
        while self.pos < self.chars.len() {
            if self.starts_with(terminator) {
                self.pos += terminator.chars().count();
                return Ok(());
            }
            self.pos += 1;
        }
        Err(self.error("unclosed token", start))
    }

    fn skip_doctype(&mut self, start: usize) -> Result<(), ParseError> {
        let mut depth = 0usize;
        while self.pos < self.chars.len() {
            match self.chars[self.pos] {
                '[' => depth += 1,
                ']' => depth = depth.saturating_sub(1),
                '>' if depth == 0 => {
                    self.pos += 1;
                    return Ok(());
                }
                _ => {}
            }
            self.pos += 1;
        }
        Err(self.error("unclosed token", start))
    }

    fn parse_element(&mut self) -> Result<Element, ParseError> {
        let start = self.pos;
        self.pos += 1; // '<'
        let name = self.parse_name(start)?;
        if name.is_empty() {
            return Err(self.error("not well-formed (invalid token)", start + 1));
        }
        let mut element = Element::new(&name);
        loop {
            self.skip_whitespace();
            match self.peek() {
                None => return Err(self.error("unclosed token", start)),
                Some('>') => {
                    self.pos += 1;
                    break;
                }
                Some('/') => {
                    if self.starts_with("/>") {
                        self.pos += 2;
                        return Ok(element);
                    }
                    return Err(self.error("not well-formed (invalid token)", self.pos));
                }
                Some(_) => {
                    let attribute_start = self.pos;
                    let key = self.parse_name(attribute_start)?;
                    if key.is_empty() {
                        return Err(self.error("not well-formed (invalid token)", attribute_start));
                    }
                    self.skip_whitespace();
                    if self.peek() != Some('=') {
                        return Err(self.error("not well-formed (invalid token)", self.pos));
                    }
                    self.pos += 1;
                    self.skip_whitespace();
                    let value = self.parse_attribute_value()?;
                    if element.attrs.iter().any(|(k, _)| *k == key) {
                        return Err(self.error("duplicate attribute", attribute_start));
                    }
                    element.attrs.push((key, value));
                }
            }
        }
        self.parse_content(&mut element)?;
        Ok(element)
    }

    fn parse_content(&mut self, element: &mut Element) -> Result<(), ParseError> {
        let mut buffer = String::new();
        loop {
            if self.pos >= self.chars.len() {
                return Err(self.error("no element found", self.chars.len()));
            }
            if self.starts_with("</") {
                let close_start = self.pos;
                self.pos += 2;
                let name = self.parse_name(close_start)?;
                self.skip_whitespace();
                if self.peek() != Some('>') {
                    return Err(self.error("not well-formed (invalid token)", self.pos));
                }
                self.pos += 1;
                if Some(name.as_str()) != element.name() {
                    return Err(self.error("mismatched tag", close_start + 2));
                }
                self.flush_text(element, &mut buffer);
                return Ok(());
            }
            if self.starts_with("<!--") {
                let comment_start = self.pos;
                self.pos += 4;
                let body_start = self.pos;
                while self.pos < self.chars.len() && !self.starts_with("-->") {
                    self.pos += 1;
                }
                if self.pos >= self.chars.len() {
                    return Err(self.error("unclosed token", comment_start));
                }
                let body: String = self.chars[body_start..self.pos].iter().collect();
                self.pos += 3;
                self.flush_text(element, &mut buffer);
                if self.keep_comments {
                    element.children.push(Element {
                        tag: Tag::Comment,
                        attrs: Vec::new(),
                        text: Some(normalise_newlines(&body)),
                        children: Vec::new(),
                        tail: None,
                    });
                }
                continue;
            }
            if self.starts_with("<![CDATA[") {
                let cdata_start = self.pos;
                self.pos += 9;
                let body_start = self.pos;
                while self.pos < self.chars.len() && !self.starts_with("]]>") {
                    self.pos += 1;
                }
                if self.pos >= self.chars.len() {
                    return Err(self.error("unclosed token", cdata_start));
                }
                buffer.push_str(&self.chars[body_start..self.pos].iter().collect::<String>());
                self.pos += 3;
                continue;
            }
            if self.starts_with("<?") {
                let pi_start = self.pos;
                self.skip_until("?>", pi_start)?;
                continue;
            }
            if self.peek() == Some('<') {
                self.flush_text(element, &mut buffer);
                let child = self.parse_element()?;
                element.children.push(child);
                continue;
            }
            if self.peek() == Some('&') {
                buffer.push_str(&self.parse_reference()?);
                continue;
            }
            let c = self.chars[self.pos];
            self.pos += 1;
            buffer.push(c);
        }
    }

    fn flush_text(&self, element: &mut Element, buffer: &mut String) {
        if buffer.is_empty() {
            return;
        }
        let text = normalise_newlines(buffer);
        buffer.clear();
        match element.children.last_mut() {
            Some(child) => {
                let tail = child.tail.get_or_insert_with(String::new);
                tail.push_str(&text);
            }
            None => {
                let slot = element.text.get_or_insert_with(String::new);
                slot.push_str(&text);
            }
        }
    }

    fn parse_reference(&mut self) -> Result<String, ParseError> {
        let start = self.pos;
        self.pos += 1;
        let mut name = String::new();
        while let Some(c) = self.peek() {
            if c == ';' {
                self.pos += 1;
                break;
            }
            if c == '<' || c.is_whitespace() {
                return Err(self.error("not well-formed (invalid token)", start));
            }
            name.push(c);
            self.pos += 1;
        }
        if let Some(digits) = name.strip_prefix("#x").or_else(|| name.strip_prefix("#X")) {
            return u32::from_str_radix(digits, 16)
                .ok()
                .and_then(char::from_u32)
                .map(|c| c.to_string())
                .ok_or_else(|| self.error("reference to invalid character number", start));
        }
        if let Some(digits) = name.strip_prefix('#') {
            return digits
                .parse::<u32>()
                .ok()
                .and_then(char::from_u32)
                .map(|c| c.to_string())
                .ok_or_else(|| self.error("reference to invalid character number", start));
        }
        match name.as_str() {
            "amp" => Ok("&".to_string()),
            "lt" => Ok("<".to_string()),
            "gt" => Ok(">".to_string()),
            "apos" => Ok("'".to_string()),
            "quot" => Ok("\"".to_string()),
            _ => Err(self.error("undefined entity", start)),
        }
    }

    fn parse_attribute_value(&mut self) -> Result<String, ParseError> {
        let start = self.pos;
        let quote = match self.peek() {
            Some(c) if c == '"' || c == '\'' => c,
            _ => return Err(self.error("not well-formed (invalid token)", start)),
        };
        self.pos += 1;
        let mut out = String::new();
        loop {
            match self.peek() {
                None => return Err(self.error("unclosed token", start)),
                Some(c) if c == quote => {
                    self.pos += 1;
                    return Ok(out);
                }
                Some('&') => out.push_str(&self.parse_reference()?),
                Some('<') => return Err(self.error("not well-formed (invalid token)", self.pos)),
                Some('\n') | Some('\t') | Some('\r') => {
                    self.pos += 1;
                    out.push(' ');
                }
                Some(c) => {
                    self.pos += 1;
                    out.push(c);
                }
            }
        }
    }

    fn parse_name(&mut self, start: usize) -> Result<String, ParseError> {
        let mut name = String::new();
        while let Some(c) = self.peek() {
            if c.is_whitespace() || c == '>' || c == '/' || c == '=' || c == '<' {
                break;
            }
            name.push(c);
            self.pos += 1;
        }
        if self.pos >= self.chars.len() {
            return Err(self.error("unclosed token", start));
        }
        Ok(name)
    }

    fn skip_whitespace(&mut self) {
        while matches!(self.peek(), Some(c) if c.is_whitespace()) {
            self.pos += 1;
        }
    }
}

fn normalise_newlines(text: &str) -> String {
    super::fs::universal_newlines(text)
}

/// Serialises a tree the way `ElementTree.write(xml_declaration=True)` does.
pub fn write_document(root: &Element) -> String {
    let mut out = String::from("<?xml version='1.0' encoding='utf-8'?>\n");
    serialize(&mut out, root);
    out
}

/// Serialises a single element and its subtree.
pub fn serialize(out: &mut String, element: &Element) {
    match &element.tag {
        Tag::Comment => {
            out.push_str("<!--");
            out.push_str(element.text.as_deref().unwrap_or(""));
            out.push_str("-->");
        }
        Tag::Named(tag) => {
            out.push('<');
            out.push_str(tag);
            for (key, value) in &element.attrs {
                out.push(' ');
                out.push_str(key);
                out.push_str("=\"");
                out.push_str(&escape_attribute(value));
                out.push('"');
            }
            let has_text = element.text.as_deref().map(|t| !t.is_empty()).unwrap_or(false);
            if has_text || !element.children.is_empty() {
                out.push('>');
                if let Some(text) = &element.text {
                    out.push_str(&escape_cdata(text));
                }
                for child in &element.children {
                    serialize(out, child);
                }
                out.push_str("</");
                out.push_str(tag);
                out.push('>');
            } else {
                out.push_str(" />");
            }
        }
    }
    if let Some(tail) = &element.tail {
        out.push_str(&escape_cdata(tail));
    }
}

fn escape_cdata(text: &str) -> String {
    text.replace('&', "&amp;")
        .replace('<', "&lt;")
        .replace('>', "&gt;")
}

fn escape_attribute(text: &str) -> String {
    text.replace('&', "&amp;")
        .replace('<', "&lt;")
        .replace('>', "&gt;")
        .replace('"', "&quot;")
        .replace('\r', "&#13;")
        .replace('\n', "&#10;")
        .replace('\t', "&#09;")
}
