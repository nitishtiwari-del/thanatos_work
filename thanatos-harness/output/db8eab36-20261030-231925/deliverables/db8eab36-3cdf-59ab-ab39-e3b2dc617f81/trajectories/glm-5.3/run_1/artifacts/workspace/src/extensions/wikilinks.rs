//! The `wikilinks` extension.

use crate::core::Markdown;
use crate::inlinepatterns::{Handled, PatternContext, StashValue};
use fancy_regex::Regex;
use std::sync::OnceLock;

/// `build_url`: build a URL from the label, a base and an end.
fn build_url(label: &str, base: &str, end: &str) -> String {
    let clean_label = crate::pytext::py_compile(r"([ ]+_)|(_[ ]+)|([ ]+)")
        .replace_all(label, "_")
        .to_string();
    format!("{base}{clean_label}{end}")
}

/// `WikiLinksInlineProcessor.handleMatch`.
pub fn handle_inline(ctx: &mut PatternContext, caps: &fancy_regex::Captures<'_, str>) -> Handled {
    let label = caps.get(1).map(|g| g.as_str()).unwrap_or_default().to_string();
    let node = if !label.trim().is_empty() {
        let (base_url, end_url, html_class) = get_meta(ctx.md);
        let label = label.trim().to_string();
        let url = build_url(&label, &base_url, &end_url);
        let a = ctx.tree.create("a");
        ctx.tree.set_text(a, label);
        ctx.tree.set_attr(a, "href", &url);
        if !html_class.is_empty() {
            ctx.tree.set_attr(a, "class", &html_class);
        }
        StashValue::Element(a)
    } else {
        StashValue::Str(String::new())
    };
    let (start, end) = crate::inlinepatterns::match_bounds(caps);
    Handled::Node(node, start, end)
}

/// Return the meta-data or the configuration values.
fn get_meta(md: &Markdown) -> (String, String, String) {
    let mut base_url = md.ext.wikilink_base_url.clone();
    let mut end_url = md.ext.wikilink_end_url.clone();
    let mut html_class = md.ext.wikilink_html_class.clone();
    let meta = |key: &str| -> Option<String> {
        md.meta
            .iter()
            .find(|(k, _)| *k == key)
            .and_then(|(_, values)| values.first().cloned())
    };
    if let Some(value) = meta("wiki_base_url") {
        base_url = value;
    }
    if let Some(value) = meta("wiki_end_url") {
        end_url = value;
    }
    if let Some(value) = meta("wiki_html_class") {
        html_class = value;
    }
    (base_url, end_url, html_class)
}

fn wikilink_re() -> &'static Regex {
    static RE: OnceLock<Regex> = OnceLock::new();
    RE.get_or_init(|| crate::pytext::py_compile(r"\[\[([\w0-9_ -]+)\]\]"))
}

/// Whether a label matches the wikilink pattern.
pub fn is_wikilink(text: &str) -> bool {
    wikilink_re().is_match(text).unwrap_or(false)
}
