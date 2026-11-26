// WikiLinks Extension for Python-Markdown
// =======================================
//
// Original code Copyright Waylan Limberg (https://github.com/waylan).
//
// All changes Copyright The Python Markdown Project
//
// License: BSD (https://opensource.org/licenses/bsd-license.php)

//! Conversion of `[[WikiLinks]]` to relative links.
//!
//! Mirrors `markdown.extensions.wikilinks`.

use std::rc::Rc;
use std::sync::OnceLock;

use crate::core::{Error, Md};
use crate::extensions::{entries, unknown_key, Config};
use crate::inlinepatterns::{Handled, InlinePattern, Node};
use crate::pyre::{self, Pattern, W};
use crate::pystr;

/// Options of the extension.
#[derive(Clone, Debug)]
pub struct WikiConfig {
    pub base_url: String,
    pub end_url: String,
    pub html_class: String,
}

impl Default for WikiConfig {
    fn default() -> WikiConfig {
        WikiConfig {
            base_url: "/".to_string(),
            end_url: "/".to_string(),
            html_class: "wikilink".to_string(),
        }
    }
}

impl WikiConfig {
    /// Build the configuration from a JSON value.
    pub fn build(config: Option<&Config>) -> Result<WikiConfig, Error> {
        let mut out = WikiConfig::default();
        for (key, value) in entries(config)? {
            match key.as_str() {
                "base_url" => out.base_url = value.to_python_str(),
                "end_url" => out.end_url = value.to_python_str(),
                "html_class" => out.html_class = value.to_python_str(),
                // `build_url` takes a callable, which a JSON value cannot be.
                // The original defers the failure to the first wiki link; it
                // is reported here instead, where it can be returned as a value.
                "build_url" => {
                    return Err(Error::new(
                        "TypeError",
                        format!("'{}' object is not callable", value.type_name()),
                    ))
                }
                other => return Err(unknown_key(other)),
            }
        }
        Ok(out)
    }
}

/// Register the processor.
pub fn extend(md: &mut Md, config: &WikiConfig) {
    md.inline_patterns.register(
        InlinePattern::WikiLink(
            Rc::new(Pattern::new(&format!(r"\[\[([{W}0-9_ -]+)\]\]"))),
            Rc::new(config.clone()),
        ),
        "wikilink",
        75.0,
    );
}

fn re_clean_label() -> &'static Pattern {
    static RE: OnceLock<Pattern> = OnceLock::new();
    RE.get_or_init(|| Pattern::new(r"([ ]+_)|(_[ ]+)|([ ]+)"))
}

/// Build a URL from the label, a base and an end.
fn build_url(label: &str, base: &str, end: &str) -> String {
    let clean_label = re_clean_label().replace_all_str(label, "_");
    format!("{base}{clean_label}{end}")
}

/// Build a link from a wiki link.
pub fn handle_inline(md: &mut Md, config: &WikiConfig, m: &pyre::Match, data: &str) -> Handled {
    let group = m.group(data, 1).unwrap_or("");
    if pystr::strip(group).is_empty() {
        return Handled::Node(Node::Text(String::new()), m.start(), m.end());
    }
    let (base_url, end_url, html_class) = meta(md, config);
    let label = pystr::strip(group).to_string();
    let url = build_url(&label, &base_url, &end_url);
    let a = md.arena.element("a");
    md.arena.set_text(a, label);
    md.arena.set(a, "href", url);
    if !html_class.is_empty() {
        md.arena.set(a, "class", html_class);
    }
    Handled::Node(Node::Element(a), m.start(), m.end())
}

/// Meta-data values override the configured ones.
fn meta(md: &Md, config: &WikiConfig) -> (String, String, String) {
    let mut base_url = config.base_url.clone();
    let mut end_url = config.end_url.clone();
    let mut html_class = config.html_class.clone();
    if md.ext.meta.present {
        if let Some(v) = md.ext.meta.get("wiki_base_url").and_then(|v| v.first()) {
            base_url = v.clone();
        }
        if let Some(v) = md.ext.meta.get("wiki_end_url").and_then(|v| v.first()) {
            end_url = v.clone();
        }
        if let Some(v) = md.ext.meta.get("wiki_html_class").and_then(|v| v.first()) {
            html_class = v.clone();
        }
    }
    (base_url, end_url, html_class)
}
