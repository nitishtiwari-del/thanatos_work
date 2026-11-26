//! Constants, the HTML stash and the priority registry.
//!
//! Mirrors `markdown.util`.

use crate::etree::ElementId;

/// Elements which are invalid to wrap in a `<p>` tag, plus other elements whose
/// contents Markdown should not muck up.
pub const BLOCK_LEVEL_ELEMENTS: &[&str] = &[
    "address",
    "article",
    "aside",
    "blockquote",
    "details",
    "div",
    "dl",
    "fieldset",
    "figcaption",
    "figure",
    "footer",
    "form",
    "h1",
    "h2",
    "h3",
    "h4",
    "h5",
    "h6",
    "header",
    "hgroup",
    "hr",
    "main",
    "menu",
    "nav",
    "ol",
    "p",
    "pre",
    "section",
    "table",
    "ul",
    "canvas",
    "colgroup",
    "dd",
    "body",
    "dt",
    "group",
    "html",
    "iframe",
    "li",
    "legend",
    "math",
    "map",
    "noscript",
    "output",
    "object",
    "option",
    "progress",
    "script",
    "style",
    "summary",
    "tbody",
    "td",
    "textarea",
    "tfoot",
    "th",
    "thead",
    "tr",
    "video",
    "center",
];

/// "Start of Text" marker for placeholder templates.
pub const STX: &str = "\u{2}";
/// "End of Text" marker for placeholder templates.
pub const ETX: &str = "\u{3}";
/// Prefix for inline placeholder template.
pub const INLINE_PLACEHOLDER_PREFIX: &str = "\u{2}klzzwxh:";
/// Placeholder template for HTML entities.
pub const AMP_SUBSTITUTE: &str = "\u{2}amp\u{3}";

/// `markdown.util.INLINE_PLACEHOLDER % id`.
pub fn inline_placeholder(id: &str) -> String {
    format!("{INLINE_PLACEHOLDER_PREFIX}{id}{ETX}")
}

/// `markdown.util.HTML_PLACEHOLDER % key`.
pub fn html_placeholder(key: usize) -> String {
    format!("{STX}wzxhzdk:{key}{ETX}")
}

/// `markdown.util.TAG_PLACEHOLDER % key`.
pub fn tag_placeholder(key: usize) -> String {
    format!("{STX}hzzhzkh:{key}{ETX}")
}

/// Pattern source of `markdown.util.INLINE_PLACEHOLDER_RE`.
pub const INLINE_PLACEHOLDER_RE: &str = "\u{2}klzzwxh:([0-9]+)\u{3}";

/// Pattern source of `markdown.util.HTML_PLACEHOLDER_RE`.
pub const HTML_PLACEHOLDER_RE: &str = "\u{2}wzxhzdk:([0-9]+)\u{3}";

/// A value which does not spell a boolean.
///
/// Stands for the `ValueError` the Python function raises; the caller builds
/// the message, which quotes the offending value.
#[derive(Copy, Clone, Debug, PartialEq, Eq)]
pub struct NotABool;

/// Parse a string representing a boolean value.
///
/// `Ok(None)` is Python's `None` result, which `preserve_none` asks for.
pub fn parse_bool_value(
    value: Option<&str>,
    fail_on_errors: bool,
    preserve_none: bool,
) -> Result<Option<bool>, NotABool> {
    let Some(value) = value else {
        // A missing value stands for Python's `None`, which is falsy.
        return Ok(if preserve_none { None } else { Some(false) });
    };
    let lowered = value.to_lowercase();
    if preserve_none && lowered == "none" {
        return Ok(None);
    }
    match lowered.as_str() {
        "true" | "yes" | "y" | "on" | "1" => Ok(Some(true)),
        "false" | "no" | "n" | "off" | "0" | "none" => Ok(Some(false)),
        _ if fail_on_errors => Err(NotABool),
        _ => Ok(None),
    }
}

/// HTML escape a string of code.
pub fn code_escape(text: &str) -> String {
    let mut text = text.to_string();
    if text.contains('&') {
        text = text.replace('&', "&amp;");
    }
    if text.contains('<') {
        text = text.replace('<', "&lt;");
    }
    if text.contains('>') {
        text = text.replace('>', "&gt;");
    }
    text
}

/// An item of the HTML stash: either raw text or an element to be serialized later.
#[derive(Clone, Debug)]
pub enum Stashed {
    Text(String),
    Element(ElementId),
}

/// Stashing of HTML that is extracted up front and replaced with placeholders.
#[derive(Clone, Debug, Default)]
pub struct HtmlStash {
    pub html_counter: usize,
    pub raw_html_blocks: Vec<Stashed>,
    pub tag_counter: usize,
    pub tag_data: Vec<TagData>,
}

/// Entry of `HtmlStash.tag_data`.
#[derive(Clone, Debug)]
pub struct TagData {
    pub tag: String,
    pub attrs: Vec<(String, String)>,
    pub left_index: usize,
    pub right_index: usize,
}

impl HtmlStash {
    /// Save an HTML segment and return its placeholder.
    pub fn store(&mut self, html: Stashed) -> String {
        self.raw_html_blocks.push(html);
        let placeholder = html_placeholder(self.html_counter);
        self.html_counter += 1;
        placeholder
    }

    /// Save a string and return its placeholder.
    pub fn store_text(&mut self, html: impl Into<String>) -> String {
        self.store(Stashed::Text(html.into()))
    }

    /// Clear the stash.
    pub fn reset(&mut self) {
        self.html_counter = 0;
        self.raw_html_blocks.clear();
    }

    /// Store tag data and return a placeholder.
    pub fn store_tag(
        &mut self,
        tag: &str,
        attrs: Vec<(String, String)>,
        left_index: usize,
        right_index: usize,
    ) -> String {
        self.tag_data.push(TagData {
            tag: tag.to_string(),
            attrs,
            left_index,
            right_index,
        });
        let placeholder = tag_placeholder(self.tag_counter);
        self.tag_counter += 1;
        placeholder
    }
}

/// A priority sorted registry.
///
/// Registering a name that already exists replaces the old item and re-sorts it
/// by its new priority. Iteration yields items from highest to lowest priority;
/// Python's sort is stable, so equal priorities keep registration order.
#[derive(Clone, Debug)]
pub struct Registry<T> {
    items: Vec<(String, f64, T)>,
}

impl<T> Default for Registry<T> {
    fn default() -> Registry<T> {
        Registry { items: Vec::new() }
    }
}

impl<T> Registry<T> {
    /// An empty registry.
    pub fn new() -> Registry<T> {
        Registry::default()
    }

    /// Add an item, replacing any item registered under the same name.
    pub fn register(&mut self, item: T, name: &str, priority: f64) {
        self.deregister(name);
        self.items.push((name.to_string(), priority, item));
    }

    /// Remove an item; returns whether a item of that name existed.
    pub fn deregister(&mut self, name: &str) -> bool {
        let before = self.items.len();
        self.items.retain(|(n, _, _)| n != name);
        self.items.len() != before
    }

    /// `name in registry`.
    pub fn contains(&self, name: &str) -> bool {
        self.items.iter().any(|(n, _, _)| n == name)
    }

    /// Item registered under `name`.
    pub fn get(&self, name: &str) -> Option<&T> {
        self.items
            .iter()
            .find(|(n, _, _)| n == name)
            .map(|(_, _, i)| i)
    }

    /// Mutable access to the item registered under `name`.
    pub fn get_mut(&mut self, name: &str) -> Option<&mut T> {
        self.items
            .iter_mut()
            .find(|(n, _, _)| n == name)
            .map(|(_, _, i)| i)
    }

    /// Number of registered items.
    pub fn len(&self) -> usize {
        self.items.len()
    }

    /// `true` when nothing is registered.
    pub fn is_empty(&self) -> bool {
        self.items.is_empty()
    }
}

impl<T: Clone> Registry<T> {
    /// Items from highest to lowest priority.
    pub fn sorted(&self) -> Vec<T> {
        let mut items: Vec<&(String, f64, T)> = self.items.iter().collect();
        items.sort_by(|a, b| b.1.total_cmp(&a.1));
        items.into_iter().map(|(_, _, i)| i.clone()).collect()
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn registry_sorts_by_priority_then_registration() {
        let mut r: Registry<&str> = Registry::new();
        r.register("low", "a", 1.0);
        r.register("high", "b", 10.0);
        r.register("mid1", "c", 5.0);
        r.register("mid2", "d", 5.0);
        assert_eq!(r.sorted(), vec!["high", "mid1", "mid2", "low"]);
    }

    #[test]
    fn re_registering_replaces_and_moves() {
        let mut r: Registry<&str> = Registry::new();
        r.register("one", "a", 1.0);
        r.register("two", "b", 2.0);
        r.register("one-again", "a", 3.0);
        assert_eq!(r.sorted(), vec!["one-again", "two"]);
    }

    #[test]
    fn bool_values_follow_python() {
        assert_eq!(parse_bool_value(Some("YES"), true, false), Ok(Some(true)));
        assert_eq!(parse_bool_value(Some("none"), true, true), Ok(None));
        assert_eq!(parse_bool_value(Some("none"), true, false), Ok(Some(false)));
        assert_eq!(parse_bool_value(Some("maybe"), true, false), Err(NotABool));
        assert_eq!(parse_bool_value(Some("maybe"), false, false), Ok(None));
    }
}
