//! Constants and helpers shared across the code base, mirroring
//! `markdown.util`.

use std::collections::HashMap;

/// Elements which are invalid to wrap in a `<p>` tag, plus a few more that
/// Markdown should leave alone. Mirrors `markdown.util.BLOCK_LEVEL_ELEMENTS`.
pub const BLOCK_LEVEL_ELEMENTS: &[&str] = &[
    // Elements which are invalid to wrap in a `<p>` tag.
    // See https://w3c.github.io/html/grouping-content.html#the-p-element
    "address", "article", "aside", "blockquote", "details", "div", "dl", "fieldset", "figcaption",
    "figure", "footer", "form", "h1", "h2", "h3", "h4", "h5", "h6", "header", "hgroup", "hr",
    "main", "menu", "nav", "ol", "p", "pre", "section", "table", "ul",
    // Other elements which Markdown should not be mucking up the contents of.
    "canvas", "colgroup", "dd", "body", "dt", "group", "html", "iframe", "li", "legend", "math",
    "map", "noscript", "output", "object", "option", "progress", "script", "style", "summary",
    "tbody", "td", "textarea", "tfoot", "th", "thead", "tr", "video", "center",
];

/// "Start of Text" marker for placeholder templates.
pub const STX: char = '\u{0002}';
/// "End of Text" marker for placeholder templates.
pub const ETX: char = '\u{0003}';

/// Prefix for inline placeholder template.
pub fn inline_placeholder_prefix() -> String {
    format!("{STX}klzzwxh:")
}

/// Placeholder template for stashed inline text.
pub fn inline_placeholder(id: &str) -> String {
    format!("{}{id}{ETX}", inline_placeholder_prefix())
}

/// Placeholder template for HTML entities (`AMP_SUBSTITUTE`).
pub fn amp_substitute() -> String {
    format!("{STX}amp{ETX}")
}

/// Placeholder template for raw HTML.
pub fn html_placeholder(key: usize) -> String {
    format!("{STX}wzxhzdk:{key}{ETX}")
}

/// Placeholder template for tags.
pub fn tag_placeholder(key: usize) -> String {
    format!("{STX}hzzhzkh:{key}{ETX}")
}

/// `util.HTML_PLACEHOLDER % r'([0-9]+)'`, the raw HTML placeholder pattern.
pub const HTML_PLACEHOLDER_RE: &str = "\u{0002}wzxhzdk:([0-9]+)\u{0003}";

/// `util.INLINE_PLACEHOLDER % r'([0-9]+)'`, the inline placeholder pattern.
pub const INLINE_PLACEHOLDER_RE: &str = "\u{0002}klzzwxh:([0-9]+)\u{0003}";

/// `util.STX + "amp" + util.ETX`.
pub const AMP_SUBSTITUTE_STR: &str = "\u{0002}amp\u{0003}";

/// The characters which get the backslash escape treatment by default.
pub const ESCAPED_CHARS: &[&str] = &[
    "\\", "`", "*", "_", "{", "}", "[", "]", "(", ")", ">", "#", "+", "-", ".", "!",
];

/// `util.parseBoolValue`.
pub fn parse_bool_value(value: Option<&str>, fail_on_errors: bool, preserve_none: bool) -> Option<bool> {
    match value {
        None => {
            if preserve_none {
                None
            } else {
                Some(false)
            }
        }
        Some(value) => {
            let lower = value.to_lowercase();
            if preserve_none && lower == "none" {
                None
            } else if ["true", "yes", "y", "on", "1"].contains(&lower.as_str()) {
                Some(true)
            } else if ["false", "no", "n", "off", "0", "none"].contains(&lower.as_str()) {
                Some(false)
            } else if fail_on_errors {
                panic!("Cannot parse bool value: {value:?}")
            } else {
                None
            }
        }
    }
}

/// `util.code_escape`: HTML escape a string of code.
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

/// The kind of value stashed by [`HtmlStash`].
#[derive(Clone, Debug)]
pub enum StashedHtml {
    /// A raw HTML string (or a pre-rendered block such as fenced code).
    Text(String),
    /// An `etree` element, used by `md_in_html`.
    Element(crate::tree::Tree, crate::tree::NodeId),
}

impl StashedHtml {
    /// The string form, as `str()`/serialization produces it.
    pub fn to_text(&self) -> String {
        match self {
            StashedHtml::Text(s) => s.clone(),
            StashedHtml::Element(tree, node) => {
                crate::serializers::to_html_string(tree, *node, "html")
            }
        }
    }
}

/// This class is used for stashing HTML objects that we extract in the
/// beginning and replace with place-holders.
#[derive(Clone, Debug, Default)]
pub struct HtmlStash {
    /// For counting inline html segments.
    pub html_counter: usize,
    pub raw_html_blocks: Vec<StashedHtml>,
    pub tag_counter: usize,
}

impl HtmlStash {
    pub fn new() -> Self {
        Self::default()
    }

    /// Saves an HTML segment for later reinsertion, returning the placeholder.
    pub fn store(&mut self, html: StashedHtml) -> String {
        self.raw_html_blocks.push(html);
        let placeholder = html_placeholder(self.html_counter);
        self.html_counter += 1;
        placeholder
    }

    /// Clear the stash.
    pub fn reset(&mut self) {
        self.html_counter = 0;
        self.raw_html_blocks.clear();
    }
}

/// `util.get_installed_extensions`: the entry points in the `markdown.extensions`
/// group. Only the extensions bundled with the package are installed.
pub const INSTALLED_EXTENSIONS: &[&str] = &[
    "abbr", "admonition", "attr_list", "codehilite", "def_list", "extra", "fenced_code",
    "footnotes", "legacy_attrs", "legacy_em", "md_in_html", "meta", "nl2br", "sane_lists",
    "smarty", "tables", "toc", "wikilinks",
];

/// Convert an entity name to the text used by the `AutomailInlineProcessor`.
pub fn codepoint2name(code: u32) -> String {
    match crate::entities::codepoint2name(code) {
        Some(entity) => format!("{}{entity};", amp_substitute()),
        None => format!("{}#{code};", amp_substitute()),
    }
}

/// A map from an extension name to its configuration, as parsed from JSON.
pub type ExtensionConfigs = HashMap<String, crate::json::Json>;
