//! Post-processors run on the text of the entire document after it has been
//! serialized into a string.

use crate::core::{Markdown, PostKind};
use crate::registry::Registry;
use crate::util::StashedHtml;
use fancy_regex::Regex;
use std::sync::OnceLock;

/// Build the default postprocessors for Markdown.
pub fn build_postprocessors() -> Registry<PostKind> {
    let mut postprocessors: Registry<PostKind> = Registry::new();
    postprocessors.register(PostKind::RawHtml, "raw_html", 30.0);
    postprocessors.register(PostKind::AmpSubstitute, "amp_substitute", 20.0);
    postprocessors
}

/// Run a postprocessor over the serialized document.
pub fn run(md: &mut Markdown, kind: PostKind, text: &str) -> String {
    match kind {
        PostKind::RawHtml => raw_html(md, text),
        PostKind::AmpSubstitute => text.replace(crate::util::AMP_SUBSTITUTE_STR, "&"),
        PostKind::Footnote => crate::extensions::footnotes::postprocess(md, text),
        PostKind::TocNone => text.to_string(),
    }
}

/// `RawHtmlPostprocessor`: restore raw html to the document.
#[allow(clippy::too_many_lines)]
fn raw_html(md: &mut Markdown, text: &str) -> String {
    if md.html_stash.html_counter == 0 {
        return text.to_string();
    }
    let base_placeholder = format!("\u{0002}wzxhzdk:([0-9]+)\u{0003}");
    let pattern = format!("<p>{base_placeholder}</p>|{base_placeholder}");
    let re = crate::pytext::py_compile(&pattern);
    // A copy of the stash is taken because the substitution below may itself
    // store HTML.
    let stash: Vec<StashedHtml> = md.html_stash.raw_html_blocks.clone();
    let counter = md.html_stash.html_counter;
    re.replace_all(text, |caps: &fancy_regex::Captures<'_, str>| {
        // The wrapped form is the first alternative, which also captures the
        // placeholder inside a `<p>` pair.
        let (key, wrapped) = if let Some(m) = caps.get(2) {
            (m.as_str(), true)
        } else {
            (caps.get(4).map(|g| g.as_str()).unwrap_or_default(), false)
        };
        let key: usize = key.parse().unwrap_or(0);
        if key >= counter {
            return caps.get(0).map(|g| g.as_str()).unwrap_or_default().to_string();
        }
        let Some(html) = stash.get(key) else {
            return caps.get(0).map(|g| g.as_str()).unwrap_or_default().to_string();
        };
        let html = stash_to_string(md, html);
        if !wrapped || is_block_level(md, &html) {
            substitute(md, &html)
        } else {
            substitute(md, &format!("<p>{html}</p>"))
        }
    })
    .to_string()
}

/// Recursively restore the placeholders in a stashed block.
fn substitute(md: &mut Markdown, html: &str) -> String {
    let base_placeholder = format!("\u{0002}wzxhzdk:([0-9]+)\u{0003}");
    let pattern = format!("<p>{base_placeholder}</p>|{base_placeholder}");
    let re = crate::pytext::py_compile(&pattern);
    let stash: Vec<StashedHtml> = md.html_stash.raw_html_blocks.clone();
    let counter = md.html_stash.html_counter;
    re.replace_all(html, |caps: &fancy_regex::Captures<'_, str>| {
        let (key, wrapped) = if let Some(m) = caps.get(2) {
            (m.as_str(), true)
        } else {
            (caps.get(4).map(|g| g.as_str()).unwrap_or_default(), false)
        };
        let key: usize = key.parse().unwrap_or(0);
        if key >= counter {
            return caps.get(0).map(|g| g.as_str()).unwrap_or_default().to_string();
        }
        let Some(html) = stash.get(key) else {
            return caps.get(0).map(|g| g.as_str()).unwrap_or_default().to_string();
        };
        let html = stash_to_string(md, html);
        if !wrapped || is_block_level(md, &html) {
            substitute(md, &html)
        } else {
            substitute(md, &format!("<p>{html}</p>"))
        }
    })
    .to_string()
}

/// `isblocklevel`: check whether a block of HTML is block-level.
fn is_block_level(md: &Markdown, html: &str) -> bool {
    let re = crate::pytext::py_compile(r"^\<\/?([^ >]+)");
    match re.captures(html) {
        Ok(Some(caps)) => {
            let tag = caps.get(1).map(|g| g.as_str()).unwrap_or_default();
            if let Some(first) = tag.chars().next() {
                if matches!(first, '!' | '?' | '@' | '%') {
                    // Comment, PHP etc.
                    return true;
                }
            }
            md.is_block_level(tag)
        }
        _ => false,
    }
}

/// `stash_to_string`: convert a stashed object to a string.
fn stash_to_string(md: &mut Markdown, text: &StashedHtml) -> String {
    match text {
        StashedHtml::Text(text) => text.clone(),
        // The `md_in_html` extension overrides this to serialize any elements
        // still in the stash.
        StashedHtml::Element(tree, node) => {
            let format = if md.output_format == "html" {
                "html"
            } else {
                "xhtml"
            };
            crate::serializers::to_html_string(tree, *node, format)
        }
    }
}

fn re_amp() -> &'static Regex {
    static RE: OnceLock<Regex> = OnceLock::new();
    RE.get_or_init(|| {
        Regex::new(r"(?i)&(?!(?:\#[0-9]+|\#x[0-9a-f]+|[0-9a-z]+);)").expect("ampersand regex")
    })
}
