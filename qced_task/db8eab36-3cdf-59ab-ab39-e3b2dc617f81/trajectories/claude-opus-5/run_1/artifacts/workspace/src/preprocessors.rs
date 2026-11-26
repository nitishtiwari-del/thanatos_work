// Python Markdown
//
// A Rust implementation of John Gruber's Markdown, ported from Python-Markdown.
//
// Copyright 2007-2023 The Python Markdown Project (v. 1.7 and later)
// Copyright 2004, 2005, 2006 Yuri Takhteyev (v. 0.2-1.6b)
// Copyright 2004 Manfred Stienstra (the original version)
//
// License: BSD (see LICENSE.md for details).

//! Preprocessors work on source text before it is broken down into its
//! individual parts.
//!
//! Mirrors `markdown.preprocessors`.

use std::rc::Rc;
use std::sync::OnceLock;

use crate::core::{Error, Md};
use crate::extensions::fenced_code::{self, FencedConfig};
use crate::extensions::meta;
use crate::htmlparser;
use crate::pyre::Pattern;
use crate::pystr;
use crate::util;

/// The preprocessors this crate provides.
#[derive(Clone, Debug)]
pub enum Preproc {
    NormalizeWhitespace,
    /// Extract raw HTML blocks and stash them.
    HtmlBlock,
    /// Same, but creating elements for content that should be parsed as Markdown.
    HtmlBlockExtra,
    FencedCode(Rc<FencedConfig>),
    Meta,
}

/// Build and return the default set of preprocessors used by Markdown.
pub fn build_preprocessors(md: &mut Md) {
    md.preprocessors
        .register(Preproc::NormalizeWhitespace, "normalize_whitespace", 30.0);
    md.preprocessors
        .register(Preproc::HtmlBlock, "html_block", 20.0);
}

/// Run a preprocessor over the lines of the document.
pub fn run(md: &mut Md, prep: &Preproc, lines: Vec<String>) -> Result<Vec<String>, Error> {
    Ok(match prep {
        Preproc::NormalizeWhitespace => normalize_whitespace(md, &lines),
        Preproc::HtmlBlock => htmlparser::extract_html(md, &lines.join("\n"), false),
        Preproc::HtmlBlockExtra => htmlparser::extract_html(md, &lines.join("\n"), true),
        Preproc::FencedCode(config) => fenced_code::run(md, config, lines)?,
        Preproc::Meta => meta::run(md, lines),
    })
}

fn indented_blank_line() -> &'static Pattern {
    static RE: OnceLock<Pattern> = OnceLock::new();
    RE.get_or_init(|| Pattern::new(r"(?<=\n) +\n"))
}

/// Normalize whitespace for consistent parsing.
fn normalize_whitespace(md: &Md, lines: &[String]) -> Vec<String> {
    let source = lines.join("\n");
    let source = source.replace(util::STX, "").replace(util::ETX, "");
    let source = source.replace("\r\n", "\n").replace('\r', "\n") + "\n\n";
    let source = pystr::expandtabs(&source, md.tab_length);
    let source = indented_blank_line().replace_all_str(&source, "\n");
    source.split('\n').map(|s| s.to_string()).collect()
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn whitespace_only_lines_are_emptied() {
        let md = Md::new();
        let lines = vec!["a".to_string(), "   ".to_string(), "b\tc".to_string()];
        assert_eq!(
            normalize_whitespace(&md, &lines),
            vec!["a", "", "b   c", "", ""]
        );
    }
}
