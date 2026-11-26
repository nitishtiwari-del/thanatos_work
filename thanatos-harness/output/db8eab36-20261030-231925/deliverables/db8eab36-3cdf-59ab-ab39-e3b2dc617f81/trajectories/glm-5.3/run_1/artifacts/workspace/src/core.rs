//! The `Markdown` class: a parser which converts Markdown to HTML.

use crate::blockparser::BlockParser;
use crate::inlinepatterns::InlinePattern;
use crate::registry::Registry;
use crate::tree::{NodeId, Tree};
use crate::util::{HtmlStash, ESCAPED_CHARS};
use std::collections::HashMap;

/// The kinds of preprocessor.
#[derive(Clone, Debug, PartialEq, Eq)]
pub enum PreKind {
    /// `NormalizeWhitespace`.
    NormalizeWhitespace,
    /// `HtmlBlockPreprocessor`.
    HtmlBlock,
    /// The `meta` extension's preprocessor.
    Meta,
    /// The `fenced_code` extension's preprocessor.
    FencedCode,
}

/// The kinds of postprocessor.
#[derive(Clone, Debug, PartialEq, Eq)]
pub enum PostKind {
    /// `RawHtmlPostprocessor`: restore raw HTML.
    RawHtml,
    /// `AndSubstitutePostprocessor`: restore valid entities.
    AmpSubstitute,
    /// The `footnotes` extension's postprocessor.
    Footnote,
    /// The `toc` extension's postprocessor is applied to the table of contents
    /// only, and needs no registry entry of its own.
    TocNone,
}

/// Where a fatal error came from, reported the way Python reports exceptions.
#[derive(Debug)]
pub struct MarkdownError {
    pub message: String,
}

impl MarkdownError {
    pub fn new(message: impl Into<String>) -> Self {
        MarkdownError {
            message: message.into(),
        }
    }
}

/// A parser which converts Markdown to HTML.
pub struct Markdown {
    /// The number of spaces which correspond to a single tab.
    pub tab_length: usize,
    /// List of characters which get the backslash escape treatment.
    pub escaped_chars: Vec<String>,
    /// List of HTML tags which get treated as block-level elements.
    pub block_level_elements: Vec<String>,
    /// Element used to wrap the document; removed before output.
    pub doc_tag: &'static str,
    /// Indicates whether the `doc_tag` should be removed.
    pub strip_top_level_tags: bool,
    /// The output format: `xhtml` (default) or `html`.
    pub output_format: String,
    /// A mapping of link references found in the document.
    pub references: HashMap<String, (String, Option<String>)>,
    /// The stash used for raw HTML.
    pub html_stash: HtmlStash,
    /// The emphasis/strong delimiter processor, if one is registered.
    pub delimiters: Option<crate::delimiterprocessor::DelimiterProcessor>,
    /// The inline patterns.
    pub inlinepatterns: Registry<InlinePattern>,
    /// The `smarty` extension's inline patterns, which its tree processor
    /// applies instead of the standard ones.
    pub smarty_patterns: Registry<InlinePattern>,
    /// The tree processors.
    pub treeprocessors: Registry<crate::treeprocessors::TreeKind>,
    /// The postprocessors.
    pub postprocessors: Registry<PostKind>,
    /// The preprocessors.
    pub preprocessors: Registry<PreKind>,
    /// The block processors, registered by the extensions which need them.
    pub block_processors: Registry<crate::blockparser::BlockKind>,
    /// State kept by the bundled extensions.
    pub ext: crate::extensions::ExtData,
    /// The collected table of contents, if the `toc` extension is loaded.
    pub toc: String,
    pub toc_tokens: Vec<crate::extensions::TocToken>,
    /// The document's meta-data, if the `meta` extension is loaded.
    pub meta: Vec<(String, Vec<String>)>,
    /// Debug messages collected for `--noisy`.
    pub debug: Vec<String>,
    /// The nesting depth of block parsing, used by the recursion guard.
    pub nesting_depth: usize,
}

impl Markdown {
    /// Create a new Markdown instance with the given extensions and configs.
    pub fn new(
        extensions: &[String],
        extension_configs: &crate::json::Json,
    ) -> Result<Self, MarkdownError> {
        let mut md = Markdown {
            tab_length: 4,
            escaped_chars: ESCAPED_CHARS.iter().map(|s| s.to_string()).collect(),
            block_level_elements: crate::util::BLOCK_LEVEL_ELEMENTS
                .iter()
                .map(|s| s.to_string())
                .collect(),
            doc_tag: "div",
            strip_top_level_tags: true,
            output_format: "xhtml".to_string(),
            references: HashMap::new(),
            html_stash: HtmlStash::new(),
            delimiters: None,
            inlinepatterns: Registry::new(),
            smarty_patterns: Registry::new(),
            treeprocessors: Registry::new(),
            postprocessors: Registry::new(),
            preprocessors: Registry::new(),
            block_processors: Registry::new(),
            ext: crate::extensions::ExtData::default(),
            toc: String::new(),
            toc_tokens: Vec::new(),
            meta: Vec::new(),
            debug: Vec::new(),
            nesting_depth: 0,
        };
        md.build_parser()?;
        md.register_extensions(extensions, extension_configs)?;
        md.set_output_format("xhtml")?;
        md.reset();
        Ok(md)
    }

    /// Build the parser from its various parts.
    pub fn build_parser(&mut self) -> Result<(), MarkdownError> {
        self.preprocessors = crate::preprocessors::build_preprocessors();
        crate::blockprocessors::build_block_parser(self);
        self.treeprocessors = crate::treeprocessors::build_treeprocessors(self);
        self.inlinepatterns = crate::inlinepatterns::build_inlinepatterns_registry(self);
        self.treeprocessors = crate::treeprocessors::build_treeprocessors(self);
        self.postprocessors = crate::postprocessors::build_postprocessors();
        Ok(())
    }

    /// Load a list of extensions into the instance.
    pub fn register_extensions(
        &mut self,
        extensions: &[String],
        configs: &crate::json::Json,
    ) -> Result<(), MarkdownError> {
        for ext in extensions {
            let empty = crate::json::Json::Object(Vec::new());
            let config = crate::extensions::config_for(configs, ext, &empty);
            let loaded = crate::extensions::build_extension(self, ext, &config)?;
            if !loaded {
                return Err(MarkdownError::new(format!(
                    "Failed loading extension \"{ext}\"."
                )));
            }
        }
        Ok(())
    }

    /// Set the output format for the instance.
    pub fn set_output_format(&mut self, format: &str) -> Result<(), MarkdownError> {
        // Ignore the number suffix, e.g. `html5` becomes `html`.
        let format = format.to_lowercase();
        let format = format.trim_end_matches(|c: char| matches!(c, '1' | '4' | '5'));
        if format != "html" && format != "xhtml" {
            return Err(MarkdownError::new(format!(
                "Invalid Output Format: \"{}\". Use one of \"html\", \"xhtml\".",
                format
            )));
        }
        self.output_format = format.to_string();
        Ok(())
    }

    /// Check whether the given tag is a block-level HTML tag.
    pub fn is_block_level(&self, tag: &str) -> bool {
        self.block_level_elements
            .contains(&tag.to_lowercase().trim_end_matches('/').to_string())
    }

    /// Reset all state to prepare for new input.
    pub fn reset(&mut self) {
        self.html_stash.reset();
        self.references.clear();
        if let Some(delimiters) = &mut self.delimiters {
            delimiters.reset();
        }
        self.ext.reset();
        self.toc.clear();
        self.toc_tokens.clear();
    }

    /// Convert a Markdown string to a string in the output format.
    pub fn convert(&mut self, source: &str) -> Result<String, MarkdownError> {
        // Fix up the source text.
        if source.trim().is_empty() {
            return Ok(String::new());
        }

        // Split into lines and run the line preprocessors.
        let mut lines: Vec<String> = source.split('\n').map(|s| s.to_string()).collect();
        for pre in self.preprocessors.names() {
            let kind = self.preprocessors.get_by_name(&pre).cloned();
            if let Some(kind) = kind {
                lines = crate::preprocessors::run(self, kind, lines)?;
            }
        }

        // Parse the high-level elements.
        let (mut tree, root) = {
            let empty = Registry::new();
            let block_processors = std::mem::replace(&mut self.block_processors, empty);
            let mut parser = BlockParser::new(self);
            parser.blockprocessors = block_processors;
            let parsed = parser.parse_document(&lines);
            self.block_processors = std::mem::replace(&mut parser.blockprocessors, Registry::new());
            parsed
        };

        // Run the tree processors.
        for name in self.treeprocessors.names() {
            let kind = self.treeprocessors.get_by_name(&name).cloned();
            if let Some(kind) = kind {
                crate::treeprocessors::run(self, &mut tree, root, kind)?;
            }
        }

        // Serialize, and strip the top-level tags.
        let format = self.output_format.clone();
        let mut output = crate::serializers::to_html_string(&tree, root, &format);
        if self.strip_top_level_tags {
            let doc_tag = self.doc_tag;
            let open = format!("<{doc_tag}>");
            let close = format!("</{doc_tag}>");
            match (output.find(&open), output.rfind(&close)) {
                (Some(start), Some(end)) => {
                    let inner = output[start + open.len()..end].trim().to_string();
                    output = inner;
                }
                _ => {
                    // We have an empty document.
                    if output.trim().ends_with(&format!("<{doc_tag} />")) {
                        output = String::new();
                    } else {
                        return Err(MarkdownError::new(format!(
                            "Markdown failed to strip top-level tags. Document={:?}",
                            output.trim()
                        )));
                    }
                }
            }
        }

        // Run the text postprocessors.
        for name in self.postprocessors.names() {
            let kind = self.postprocessors.get_by_name(&name).cloned();
            if let Some(kind) = kind {
                output = crate::postprocessors::run(self, kind, &output);
            }
        }

        Ok(output.trim().to_string())
    }

    /// Serialize an element with the instance's output format.
    pub fn serialize(&self, tree: &Tree, node: NodeId) -> String {
        let format = if self.output_format == "html" {
            "html"
        } else {
            "xhtml"
        };
        crate::serializers::to_html_string(tree, node, format)
    }

    /// A guard against runaway recursion, mirroring
    /// `util.nearing_recursion_limit`.
    ///
    /// The original compares the current stack depth against Python's
    /// recursion limit; only deeply nested blockquotes can nest arbitrarily
    /// deep, so the parser tracks its own depth here instead.
    pub fn nearing_recursion_limit(&self) -> bool {
        self.nesting_depth >= 830
    }
}
