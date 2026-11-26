//! The serializers which render an element tree to a string of HTML.
//!
//! Python-Markdown provides two serializers which differ only in how empty
//! tags and boolean attributes are rendered.

use crate::tree::{NodeId, Tree};
use fancy_regex::Regex;
use std::sync::OnceLock;

/// The tags which `xml.etree.ElementTree` renders as empty.
static HTML_EMPTY: &[&str] = &[
    "area", "base", "basefont", "br", "col", "embed", "frame", "hr", "img", "input", "isindex",
    "link", "meta", "param", "source", "track", "wbr",
];

/// `serializers.RE_AMP`: replace `&` only when it is not part of an entity.
fn re_amp() -> &'static Regex {
    static RE: OnceLock<Regex> = OnceLock::new();
    RE.get_or_init(|| {
        Regex::new(r"(?i)&(?!(?:\#[0-9]+|\#x[0-9a-f]+|[0-9a-z]+);)")
            .expect("static ampersand regex")
    })
}

/// `serializers._escape_cdata`: escape character data.
pub fn escape_cdata(text: &str) -> String {
    let mut text = text.to_string();
    if text.contains('&') {
        // Only replace `&` when not part of an entity.
        text = re_amp().replace_all(&text, "&amp;").to_string();
    }
    if text.contains('<') {
        text = text.replace('<', "&lt;");
    }
    if text.contains('>') {
        text = text.replace('>', "&gt;");
    }
    text
}

/// `serializers._escape_attrib`: escape an attribute value.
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

/// `serializers._escape_attrib_html`: escape an attribute value in HTML.
pub fn escape_attrib_html(text: &str) -> String {
    let mut text = escape_cdata(text);
    if text.contains('"') {
        text = text.replace('"', "&quot;");
    }
    text
}

/// Serialize an element and its children to a string of HTML.
pub fn to_html_string(tree: &Tree, node: NodeId, format: &str) -> String {
    let mut data: Vec<String> = Vec::new();
    serialize_html(&mut data, tree, node, format);
    data.join("")
}

fn serialize_html(write: &mut Vec<String>, tree: &Tree, node: NodeId, format: &str) {
    let element = &tree.nodes[node];
    let tag = element.tag.as_str();
    let text = element.text.as_ref().map(|t| t.s.as_str()).unwrap_or("");
    let tail = element.tail.as_ref().map(|t| t.s.as_str()).unwrap_or("");
    write.push(format!("<{tag}"));
    if !element.attrs.is_empty() {
        // Attributes are output in lexical order.
        let mut items: Vec<(&str, &str)> = element
            .attrs
            .iter()
            .map(|(k, v)| (k.as_str(), v.as_str()))
            .collect();
        items.sort_unstable();
        for (k, v) in items {
            if k == v && format == "html" {
                // Handle boolean attributes.
                write.push(format!(" {v}"));
            } else {
                write.push(format!(" {k}=\"{}\"", escape_attrib_html(v)));
            }
        }
    }
    let is_empty = format == "xhtml" && HTML_EMPTY.contains(&tag.to_lowercase().as_str());
    if is_empty {
        write.push(" />".to_string());
    } else {
        write.push(">".to_string());
        if !text.is_empty() {
            if tag.to_lowercase() == "script" || tag.to_lowercase() == "style" {
                write.push(text.to_string());
            } else {
                write.push(escape_cdata(text));
            }
        }
        for &child in &element.children {
            serialize_html(write, tree, child, format);
        }
        write.push(format!("</{tag}>"));
    }
    if !tail.is_empty() {
        write.push(escape_cdata(tail));
    }
}
