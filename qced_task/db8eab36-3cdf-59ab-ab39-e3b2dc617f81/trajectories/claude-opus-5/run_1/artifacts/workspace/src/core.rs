// Python Markdown
//
// A Rust implementation of John Gruber's Markdown, ported from Python-Markdown.
//
// Documentation: https://python-markdown.github.io/
// GitHub: https://github.com/Python-Markdown/markdown/
//
// Started by Manfred Stienstra (http://www.dwerg.net/).
// Maintained for a few years by Yuri Takhteyev (http://www.freewisdom.org).
// Currently maintained by Waylan Limberg (https://github.com/waylan),
// Dmitry Shachnev (https://github.com/mitya57) and Isaac Muse (https://github.com/facelessuser).
//
// Copyright 2007-2023 The Python Markdown Project (v. 1.7 and later)
// Copyright 2004, 2005, 2006 Yuri Takhteyev (v. 0.2-1.6b)
// Copyright 2004 Manfred Stienstra (the original version)
//
// License: BSD (see LICENSE.md for details).

//! The parser which converts Markdown to HTML.
//!
//! The processors are kept as plain data in the five registries of [`Md`] and
//! are run by free functions that borrow the whole parser mutably. Python's
//! processors reach into their `Markdown` instance for the stash, the
//! references and the element tree, so a single owner avoids having to split
//! that state into separately borrowed pieces.

use std::collections::HashMap;
use std::rc::Rc;

use crate::blockparser;
use crate::blockprocessors::{self, BlockProc};
use crate::etree::{Arena, ElementId};
use crate::extensions::{self, ExtState, Extension, RegisteredExt};
use crate::inlinepatterns::{self, InlinePattern};
use crate::postprocessors::{self, PostProc};
use crate::preprocessors::{self, Preproc};
use crate::pystr;
use crate::serializers::{self, Format};
use crate::treeprocessors::{self, InlineState, TreeProc};
use crate::util::{self, HtmlStash, Registry};

/// Characters which get the backslash escape treatment.
const ESCAPED_CHARS: &[char] = &[
    '\\', '`', '*', '_', '{', '}', '[', ']', '(', ')', '>', '#', '+', '-', '.', '!',
];

/// A link reference: the target and an optional title.
pub type Reference = (String, Option<String>);

/// Mutable state of processors that keep data between `test` and `run` or
/// between invocations.
#[derive(Clone, Debug, Default)]
pub struct ProcState {
    /// Span of the match `HRProcessor.test` found, for its `run` to reuse.
    pub hr_match: Option<(usize, usize)>,
    /// `TableProcessor.border`.
    pub table_border: u8,
    /// `TableProcessor.separator`.
    pub table_separator: Vec<String>,
    /// `AdmonitionProcessor.current_sibling`.
    pub admonition_sibling: Option<ElementId>,
    /// `AdmonitionProcessor.content_indent`.
    pub admonition_indent: usize,
    /// `FencedBlockPreprocessor.checked_for_deps` and what it found.
    pub fenced_checked: bool,
    pub fenced_use_attr_list: bool,
    /// The emphasis parser, which `md.delimiters` also points at.
    pub delimiters: Option<inlinepatterns::DelimiterProcessor>,
}

/// A parser which converts Markdown to HTML.
pub struct Md {
    /// The number of spaces which correspond to a single tab.
    pub tab_length: usize,
    /// Characters which get the backslash escape treatment.
    pub escaped_chars: Vec<char>,
    /// HTML tags which get treated as block-level elements.
    pub block_level_elements: Vec<String>,
    /// Element used to wrap the document; later removed.
    pub doc_tag: String,
    /// Whether `doc_tag` should be removed from the output.
    pub strip_top_level_tags: bool,
    /// The output format.
    pub output_format: Format,
    /// Storage for every element of the document.
    pub arena: Arena,
    /// Link references found while parsing.
    pub references: HashMap<String, Reference>,
    /// Raw HTML extracted before parsing.
    pub stash: HtmlStash,
    pub preprocessors: Registry<Preproc>,
    pub blockprocessors: Registry<BlockProc>,
    pub inline_patterns: Registry<InlinePattern>,
    pub treeprocessors: Registry<TreeProc>,
    pub postprocessors: Registry<PostProc>,
    /// Nesting state of the block parser.
    pub state: Vec<String>,
    /// Current recursion depth of `blockparser::parse_blocks`.
    pub depth: usize,
    /// State of the inline tree processor, which inline patterns read.
    pub inline: InlineState,
    /// Extensions which asked to be reset between documents.
    pub registered_extensions: Vec<RegisteredExt>,
    /// Extension state.
    pub ext: ExtState,
    /// Processor state.
    pub ps: ProcState,
    /// Snapshot of the block processors, sorted by priority.
    sorted_block: Rc<Vec<BlockProc>>,
    /// Messages the `MARKDOWN` logger emits at debug level.
    pub debug_log: Vec<String>,
}

/// A failure that Python reports by raising.
#[derive(Clone, Debug, PartialEq, Eq)]
pub struct Error {
    /// Name of the Python exception class.
    pub kind: &'static str,
    /// The exception message.
    pub message: String,
}

impl Error {
    pub fn new(kind: &'static str, message: impl Into<String>) -> Error {
        Error {
            kind,
            message: message.into(),
        }
    }
}

impl std::fmt::Display for Error {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        write!(f, "{}: {}", self.kind, self.message)
    }
}

impl Md {
    /// Create a parser with the default set of processors.
    pub fn new() -> Md {
        Md::with_tab_length(4)
    }

    /// Create a parser whose source tabs are `tab_length` spaces wide.
    ///
    /// Several block processors bake the tab length into their patterns when
    /// they are built, so it has to be known before the registries are filled.
    pub fn with_tab_length(tab_length: usize) -> Md {
        let mut md = Md {
            tab_length,
            escaped_chars: ESCAPED_CHARS.to_vec(),
            block_level_elements: util::BLOCK_LEVEL_ELEMENTS
                .iter()
                .map(|s| s.to_string())
                .collect(),
            doc_tag: "div".to_string(),
            strip_top_level_tags: true,
            output_format: Format::Xhtml,
            arena: Arena::new(),
            references: HashMap::new(),
            stash: HtmlStash::default(),
            preprocessors: Registry::new(),
            blockprocessors: Registry::new(),
            inline_patterns: Registry::new(),
            treeprocessors: Registry::new(),
            postprocessors: Registry::new(),
            state: Vec::new(),
            depth: 0,
            inline: InlineState::default(),
            registered_extensions: Vec::new(),
            ext: ExtState::default(),
            ps: ProcState::default(),
            sorted_block: Rc::new(Vec::new()),
            debug_log: Vec::new(),
        };
        md.build_parser();
        md
    }

    /// Build the parser from its various parts.
    fn build_parser(&mut self) {
        preprocessors::build_preprocessors(self);
        blockprocessors::build_block_parser(self);
        inlinepatterns::build_inlinepatterns(self);
        treeprocessors::build_treeprocessors(self);
        postprocessors::build_postprocessors(self);
    }

    /// Load extensions and apply their configuration.
    pub fn register_extensions(&mut self, exts: &[Extension]) -> Result<(), Error> {
        for ext in exts {
            ext.extend_markdown(self)?;
            self.debug_log.push(format!(
                "Successfully loaded extension \"{}\".",
                ext.qualified_name()
            ));
        }
        Ok(())
    }

    /// Register an extension as having a resettable state.
    pub fn register_extension(&mut self, ext: RegisteredExt) {
        self.registered_extensions.push(ext);
    }

    /// Reset all state to prepare the parser for new input.
    pub fn reset(&mut self) {
        self.stash.reset();
        self.references.clear();
        if let Some(delim) = &mut self.ps.delimiters {
            delim.reset();
            if !self
                .inline_patterns
                .sorted()
                .iter()
                .any(|p| matches!(p, InlinePattern::Delimiter))
            {
                self.ps.delimiters = None;
            }
        }
        let registered = self.registered_extensions.clone();
        for ext in registered {
            extensions::reset(self, ext);
        }
    }

    /// Set the output format.
    pub fn set_output_format(&mut self, format: &str) -> Result<(), Error> {
        // `format.lower().rstrip('145')` lets `html5` and `xhtml1` name the
        // same two serializers.
        let name = pystr::rstrip_chars(&format.to_lowercase(), "145").to_string();
        self.output_format = match name.as_str() {
            "html" => Format::Html,
            "xhtml" => Format::Xhtml,
            _ => {
                return Err(Error::new(
                    "KeyError",
                    format!("'Invalid Output Format: \"{name}\". Use one of \"html\", \"xhtml\".'"),
                ))
            }
        };
        Ok(())
    }

    /// Check whether `tag` is a block level HTML tag.
    pub fn is_block_level(&self, tag: &str) -> bool {
        let lowered = pystr::rstrip_chars(&tag.to_lowercase(), "/").to_string();
        self.block_level_elements.contains(&lowered)
    }

    /// Serialize an element with the configured output format.
    pub fn serialize(&self, element: ElementId) -> String {
        serializers::write_html(&self.arena, element, self.output_format)
    }

    /// Snapshot of the block processors, sorted by priority.
    pub fn block_processors(&self) -> Rc<Vec<BlockProc>> {
        Rc::clone(&self.sorted_block)
    }

    /// Convert a Markdown string to a string in the configured output format.
    ///
    /// Parsing takes place in five steps: the preprocessors munge the input
    /// text, the block parser builds an element tree, the tree processors run
    /// against that tree, the tree is serialized and the postprocessors run
    /// against the resulting text.
    pub fn convert(&mut self, source: &str) -> Result<String, Error> {
        if pystr::strip(source).is_empty() {
            return Ok(String::new());
        }

        // Snapshot the registries now that extensions have finished changing them.
        self.sorted_block = Rc::new(self.blockprocessors.sorted());

        let mut lines: Vec<String> = source.split('\n').map(|s| s.to_string()).collect();
        for prep in self.preprocessors.sorted() {
            lines = preprocessors::run(self, &prep, lines)?;
        }

        let mut root = blockparser::parse_document(self, &lines);

        for tp in self.treeprocessors.sorted() {
            if let Some(new_root) = treeprocessors::run(self, &tp, root) {
                root = new_root;
            }
        }

        let mut output = self.serialize(root);
        if self.strip_top_level_tags {
            let open = format!("<{}>", self.doc_tag);
            let close = format!("</{}>", self.doc_tag);
            match (output.find(&open), output.rfind(&close)) {
                (Some(start), Some(end)) => {
                    let start = start + self.doc_tag.len() + 2;
                    output = pystr::strip(&output[start..end]).to_string();
                }
                _ => {
                    // An empty document serializes to a self-closing `doc_tag`.
                    output = String::new();
                }
            }
        }

        for pp in self.postprocessors.sorted() {
            output = postprocessors::run(self, &pp, &output);
        }

        Ok(pystr::strip(&output).to_string())
    }
}

impl Default for Md {
    fn default() -> Md {
        Md::new()
    }
}

/// Options accepted when building a parser.
///
/// The command line's `-n`/`--no_lazy_ol` is deliberately absent: Python's
/// `Markdown.__init__` never reads the `lazy_ol` keyword that
/// `markdownFromFile` passes it, so the option has no effect.
#[derive(Clone, Debug, Default)]
pub struct Options {
    pub extensions: Vec<String>,
    pub extension_configs: HashMap<String, extensions::Config>,
    pub output_format: Option<String>,
    pub tab_length: Option<usize>,
}

impl Md {
    /// Build a parser from the given options.
    pub fn new_with(options: &Options) -> Result<Md, Error> {
        build(options)
    }
}

/// Build a parser from command line style options.
pub fn build(options: &Options) -> Result<Md, Error> {
    let mut md = Md::with_tab_length(options.tab_length.unwrap_or(4));
    // Each extension is built and then extends the parser before the next one
    // is built, which is the order the debug messages appear in.
    for name in &options.extensions {
        let (ext, imported) =
            extensions::build_extension(name, options.extension_configs.get(name))?;
        if let Some(message) = imported {
            md.debug_log.push(message);
        }
        md.register_extensions(&[ext])?;
    }
    md.set_output_format(options.output_format.as_deref().unwrap_or("xhtml"))?;
    md.reset();
    Ok(md)
}

/// Convert a Markdown string to HTML with the given options.
pub fn markdown(text: &str, options: &Options) -> Result<String, Error> {
    let mut md = build(options)?;
    md.convert(text)
}
