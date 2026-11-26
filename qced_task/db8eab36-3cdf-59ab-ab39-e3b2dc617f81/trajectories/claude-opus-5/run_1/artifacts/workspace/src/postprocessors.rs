// Python Markdown
//
// A Rust implementation of John Gruber's Markdown, ported from Python-Markdown.
//
// Copyright 2007-2023 The Python Markdown Project (v. 1.7 and later)
// Copyright 2004, 2005, 2006 Yuri Takhteyev (v. 0.2-1.6b)
// Copyright 2004 Manfred Stienstra (the original version)
//
// License: BSD (see LICENSE.md for details).

//! Post-processors run on the text of the document after serialization.
//!
//! Mirrors `markdown.postprocessors`.

use std::sync::OnceLock;

use crate::core::Md;
use crate::extensions::footnotes;
use crate::pyre::Pattern;
use crate::util::{self, Stashed};

/// The post-processors this crate provides.
#[derive(Clone, Debug)]
pub enum PostProc {
    /// Restore raw HTML to the document.
    RawHtml,
    /// Same, but able to serialize elements still in the stash.
    MarkdownInHtmlRawHtml,
    AmpSubstitute,
    Footnote,
}

/// Build the default post-processors for Markdown.
pub fn build_postprocessors(md: &mut Md) {
    md.postprocessors
        .register(PostProc::RawHtml, "raw_html", 30.0);
    md.postprocessors
        .register(PostProc::AmpSubstitute, "amp_substitute", 20.0);
}

/// Run a post-processor over the serialized document.
pub fn run(md: &mut Md, proc: &PostProc, text: &str) -> String {
    match proc {
        PostProc::RawHtml => raw_html(md, text, false),
        PostProc::MarkdownInHtmlRawHtml => raw_html(md, text, true),
        PostProc::AmpSubstitute => text.replace(util::AMP_SUBSTITUTE, "&"),
        PostProc::Footnote => footnotes::run_post(md, text),
    }
}

fn block_level_re() -> &'static Pattern {
    static RE: OnceLock<Pattern> = OnceLock::new();
    RE.get_or_init(|| Pattern::new(r"^</?([^ >]+)"))
}

fn placeholder_re() -> &'static Pattern {
    static RE: OnceLock<Pattern> = OnceLock::new();
    RE.get_or_init(|| {
        Pattern::new(&format!(
            "<p>{}</p>|{}",
            util::HTML_PLACEHOLDER_RE,
            util::HTML_PLACEHOLDER_RE
        ))
    })
}

/// Check whether a block of HTML is block-level.
fn is_block_level(md: &Md, html: &str) -> bool {
    match block_level_re().match_str(html) {
        Some(m) => {
            let name = m.group(html, 1).unwrap_or("");
            match name.chars().next() {
                // Comment, PHP and the like.
                Some('!' | '?' | '@' | '%') => true,
                _ => md.is_block_level(name),
            }
        }
        None => false,
    }
}

/// Convert a stashed object to a string.
fn stash_to_string(md: &Md, item: &Stashed, serialize_elements: bool) -> String {
    match item {
        Stashed::Text(s) => s.clone(),
        // Only the `md_in_html` variant of this processor is ever handed an
        // element, since that extension is what puts elements in the stash.
        Stashed::Element(el) => {
            if serialize_elements {
                md.serialize(*el)
            } else {
                String::new()
            }
        }
    }
}

/// Iterate over the HTML stash and restore the HTML.
fn raw_html(md: &Md, text: &str, serialize_elements: bool) -> String {
    if md.stash.html_counter == 0 {
        return text.to_string();
    }
    substitute(md, text, serialize_elements)
}

fn substitute(md: &Md, text: &str, serialize_elements: bool) -> String {
    placeholder_re().replace_all(text, |m| {
        let (key, wrapped) = match m.group(text, 1) {
            Some(key) if !key.is_empty() => (key, true),
            _ => (m.group(text, 2).unwrap_or(""), false),
        };
        let key: usize = key.parse().unwrap_or(usize::MAX);
        if key >= md.stash.html_counter {
            return Some(m.as_str(text).to_string());
        }
        let html = stash_to_string(md, &md.stash.raw_html_blocks[key], serialize_elements);
        if !wrapped || is_block_level(md, &html) {
            Some(substitute(md, &html, serialize_elements))
        } else {
            Some(substitute(
                md,
                &format!("<p>{html}</p>"),
                serialize_elements,
            ))
        }
    })
}
