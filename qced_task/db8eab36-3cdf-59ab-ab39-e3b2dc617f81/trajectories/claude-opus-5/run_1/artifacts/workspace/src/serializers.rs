// Add x/html serialization to `Elementree`
// Taken from ElementTree 1.3 preview with slight modifications
//
// Copyright (c) 1999-2007 by Fredrik Lundh.  All rights reserved.
//
// fredrik@pythonware.com
// https://www.pythonware.com/
//
// --------------------------------------------------------------------
// The ElementTree toolkit is
//
// Copyright (c) 1999-2007 by Fredrik Lundh
//
// By obtaining, using, and/or copying this software and/or its
// associated documentation, you agree that you have read, understood,
// and will comply with the following terms and conditions:
//
// Permission to use, copy, modify, and distribute this software and
// its associated documentation for any purpose and without fee is
// hereby granted, provided that the above copyright notice appears in
// all copies, and that both that copyright notice and this permission
// notice appear in supporting documentation, and that the name of
// Secret Labs AB or the author not be used in advertising or publicity
// pertaining to distribution of the software without specific, written
// prior permission.
//
// SECRET LABS AB AND THE AUTHOR DISCLAIMS ALL WARRANTIES WITH REGARD
// TO THIS SOFTWARE, INCLUDING ALL IMPLIED WARRANTIES OF MERCHANT-
// ABILITY AND FITNESS.  IN NO EVENT SHALL SECRET LABS AB OR THE AUTHOR
// BE LIABLE FOR ANY SPECIAL, INDIRECT OR CONSEQUENTIAL DAMAGES OR ANY
// DAMAGES WHATSOEVER RESULTING FROM LOSS OF USE, DATA OR PROFITS,
// WHETHER IN AN ACTION OF CONTRACT, NEGLIGENCE OR OTHER TORTIOUS
// ACTION, ARISING OUT OF OR IN CONNECTION WITH THE USE OR PERFORMANCE
// OF THIS SOFTWARE.
// --------------------------------------------------------------------

//! The two serializers which render an element tree to a string of HTML.
//!
//! They wrap the same code with only two differences:
//!
//! 1. Empty (self-closing) tags are rendered as `<tag>` for HTML and as
//!    `<tag />` for XHTML.
//! 2. Boolean attributes are rendered as `attrname` for HTML and as
//!    `attrname="attrname"` for XHTML.

use std::sync::OnceLock;

use crate::etree::{Arena, ElementId};
use crate::pyre::Pattern;

/// Tags which `xml.etree.ElementTree` treats as empty.
pub const HTML_EMPTY: &[&str] = &[
    "area", "base", "basefont", "br", "col", "embed", "frame", "hr", "img", "input", "isindex",
    "link", "meta", "param", "source", "track", "wbr",
];

/// The output format of a serializer.
#[derive(Copy, Clone, PartialEq, Eq, Debug)]
pub enum Format {
    Html,
    Xhtml,
}

/// `markdown.serializers.RE_AMP`: an ampersand which does not start an entity.
fn re_amp() -> &'static Pattern {
    static RE: OnceLock<Pattern> = OnceLock::new();
    RE.get_or_init(|| Pattern::new(r"(?i)&(?!(?:\#[0-9]+|\#x[0-9a-f]+|[0-9a-z]+);)"))
}

/// Escape character data.
pub fn escape_cdata(text: &str) -> String {
    let mut text = text.to_string();
    if text.contains('&') {
        text = re_amp().replace_all_str(&text, "&amp;");
    }
    if text.contains('<') {
        text = text.replace('<', "&lt;");
    }
    if text.contains('>') {
        text = text.replace('>', "&gt;");
    }
    text
}

/// Escape an attribute value for XML.
pub fn escape_attrib(text: &str) -> String {
    let mut text = escape_cdata(text);
    if text.contains('"') {
        text = text.replace('"', "&quot;");
    }
    if text.contains('\n') {
        text = text.replace('\n', "&#10;");
    }
    text
}

/// Escape an attribute value for HTML.
pub fn escape_attrib_html(text: &str) -> String {
    let mut text = escape_cdata(text);
    if text.contains('"') {
        text = text.replace('"', "&quot;");
    }
    text
}

fn is_html_empty(tag: &str) -> bool {
    let lowered = tag.to_lowercase();
    HTML_EMPTY.contains(&lowered.as_str())
}

/// Serialize `element` and its children.
pub fn write_html(arena: &Arena, element: ElementId, format: Format) -> String {
    let mut out = String::new();
    serialize(&mut out, arena, element, format);
    out
}

/// Serialize element and its children to a string of HTML5.
pub fn to_html_string(arena: &Arena, element: ElementId) -> String {
    write_html(arena, element, Format::Html)
}

/// Serialize element and its children to a string of XHTML.
pub fn to_xhtml_string(arena: &Arena, element: ElementId) -> String {
    write_html(arena, element, Format::Xhtml)
}

fn serialize(out: &mut String, arena: &Arena, id: ElementId, format: Format) {
    let el = &arena[id];
    let tag = el.tag.as_str();
    out.push('<');
    out.push_str(tag);
    if !el.attrib.is_empty() {
        // `Element.items()` is sorted into lexical order before writing.
        let mut items: Vec<(&String, &String)> = el.attrib.iter().map(|(k, v)| (k, v)).collect();
        items.sort();
        for (k, v) in items {
            let v = escape_attrib_html(v);
            if *k == v && format == Format::Html {
                out.push(' ');
                out.push_str(&v);
            } else {
                out.push(' ');
                out.push_str(k);
                out.push_str("=\"");
                out.push_str(&v);
                out.push('"');
            }
        }
    }
    let empty = is_html_empty(tag);
    if format == Format::Xhtml && empty {
        out.push_str(" />");
    } else {
        out.push('>');
        if let Some(text) = &el.text {
            if !text.value.is_empty() {
                let lowered = tag.to_lowercase();
                if lowered == "script" || lowered == "style" {
                    out.push_str(&text.value);
                } else {
                    out.push_str(&escape_cdata(&text.value));
                }
            }
        }
        for child in &el.children {
            serialize(out, arena, *child, format);
        }
        if !empty {
            out.push_str("</");
            out.push_str(tag);
            out.push('>');
        }
    }
    if let Some(tail) = &el.tail {
        if !tail.value.is_empty() {
            out.push_str(&escape_cdata(&tail.value));
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn attributes_are_written_in_lexical_order() {
        let mut a = Arena::new();
        let e = a.element("img");
        a.set(e, "src", "s");
        a.set(e, "alt", "t");
        assert_eq!(to_html_string(&a, e), r#"<img alt="t" src="s">"#);
        assert_eq!(to_xhtml_string(&a, e), r#"<img alt="t" src="s" />"#);
    }

    #[test]
    fn boolean_attributes_collapse_only_in_html() {
        let mut a = Arena::new();
        let e = a.element("input");
        a.set(e, "checked", "checked");
        assert_eq!(to_html_string(&a, e), "<input checked>");
        assert_eq!(to_xhtml_string(&a, e), r#"<input checked="checked" />"#);
    }

    #[test]
    fn existing_entities_are_left_alone() {
        assert_eq!(
            escape_cdata("a & b &amp; &#10; &x"),
            "a &amp; b &amp; &#10; &amp;x"
        );
    }
}
