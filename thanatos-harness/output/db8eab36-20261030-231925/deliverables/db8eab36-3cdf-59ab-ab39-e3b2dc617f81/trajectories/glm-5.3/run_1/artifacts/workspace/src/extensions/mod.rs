//! The extensions bundled with Markdown.

pub mod attr_list;
pub mod fenced_code;
pub mod footnotes;
pub mod md_in_html;
pub mod meta;
pub mod smarty;
pub mod toc;
pub mod wikilinks;

use crate::core::{Markdown, MarkdownError};
use crate::json::Json;
use crate::tree::{NodeId, Tree};
use std::collections::{HashMap, HashSet};

/// One entry of the table of contents.
#[derive(Clone, Debug)]
pub struct TocToken {
    pub level: usize,
    pub id: String,
    pub name: String,
    pub html: String,
    pub data_toc_label: String,
    pub children: Vec<TocToken>,
}

impl Default for TocToken {
    fn default() -> Self {
        TocToken {
            level: 0,
            id: String::new(),
            name: String::new(),
            html: String::new(),
            data_toc_label: String::new(),
            children: Vec::new(),
        }
    }
}

/// The state and configuration of the bundled extensions.
#[derive(Default)]
pub struct ExtData {
    /// The `abbr` extension: known abbreviations and their glossary.
    pub abbrs: Vec<(String, String)>,
    pub abbr_glossary: Vec<(String, String)>,
    /// The `tables` extension configuration.
    pub table_use_align_attribute: bool,
    /// Whether the `attr_list` extension is loaded: the `fenced_code`
    /// extension checks for it to decide how to handle attributes.
    pub attr_list_enabled: bool,
    /// The `fenced_code` extension configuration.
    pub fenced_lang_prefix: String,
    /// The `footnotes` extension state.
    pub footnotes: Vec<(String, String)>,
    pub footnote_order: Vec<String>,
    pub fn_place_marker: String,
    pub fn_unique_ids: bool,
    pub fn_backlink_text: String,
    pub fn_superscript_text: String,
    pub fn_backlink_title: String,
    pub fn_separator: String,
    pub fn_use_definition_order: bool,
    pub fn_unique_prefix: usize,
    pub fn_found_refs: HashMap<String, usize>,
    pub fn_used_refs: HashSet<String>,
    /// The `toc` extension state.
    pub toc_marker: String,
    pub toc_title: String,
    pub toc_title_class: String,
    pub toc_class: String,
    pub toc_anchorlink: bool,
    pub toc_anchorlink_class: String,
    pub toc_permalink: Json,
    pub toc_permalink_class: String,
    pub toc_permalink_title: String,
    pub toc_permalink_leading: bool,
    pub toc_base_level: i64,
    pub toc_separator: String,
    pub toc_depth: Json,
    /// The `meta` extension state.
    pub meta_enabled: bool,
    /// The `wikilinks` extension configuration.
    pub wikilink_base_url: String,
    pub wikilink_end_url: String,
    pub wikilink_html_class: String,
    /// The `smarty` extension configuration.
    pub smarty_quotes: bool,
    pub smarty_angled_quotes: bool,
    pub smarty_dashes: bool,
    pub smarty_ellipses: bool,
    pub smarty_substitutions: Vec<(String, String)>,
}

impl ExtData {
    /// Reset the state which the original extensions reset.
    pub fn reset(&mut self) {
        // `abbr` resets its abbreviations, restoring the glossary.
        self.abbrs = self.abbr_glossary.clone();
        // `footnotes` clears its footnotes for a new document.
        self.footnotes.clear();
        self.footnote_order.clear();
        self.fn_found_refs.clear();
        self.fn_used_refs.clear();
        self.fn_unique_prefix += 1;
    }
}

/// Fetch a configuration option for an extension, falling back to a default.
pub fn config_for(configs: &Json, ext_name: &str, default: &Json) -> Json {
    match configs {
        Json::Object(items) => {
            for (name, value) in items {
                if name == ext_name {
                    return value.clone();
                }
            }
            default.clone()
        }
        _ => default.clone(),
    }
}

/// An extension name that resolved to a known extension.
#[derive(Clone, Debug, PartialEq, Eq)]
pub enum ExtensionKind {
    Abbr,
    Admonition,
    AttrList,
    DefList,
    Extra,
    FencedCode,
    Footnotes,
    LegacyAttrs,
    LegacyEm,
    MdInHtml,
    Meta,
    Nl2Br,
    SaneLists,
    Smarty,
    Tables,
    Toc,
    Wikilinks,
}

impl ExtensionKind {
    /// The class the original logs when it loads the extension.
    fn class_name(&self) -> &'static str {
        match self {
            ExtensionKind::Abbr => "AbbrExtension",
            ExtensionKind::Admonition => "AdmonitionExtension",
            ExtensionKind::AttrList => "AttrListExtension",
            ExtensionKind::DefList => "DefListExtension",
            ExtensionKind::Extra => "ExtraExtension",
            ExtensionKind::FencedCode => "FencedCodeExtension",
            ExtensionKind::Footnotes => "FootnoteExtension",
            ExtensionKind::LegacyAttrs => "LegacyAttrExtension",
            ExtensionKind::LegacyEm => "LegacyEmExtension",
            ExtensionKind::MdInHtml => "MarkdownInHtmlExtension",
            ExtensionKind::Meta => "MetaExtension",
            ExtensionKind::Nl2Br => "Nl2BrExtension",
            ExtensionKind::SaneLists => "SaneListExtension",
            ExtensionKind::Smarty => "SmartyExtension",
            ExtensionKind::Tables => "TableExtension",
            ExtensionKind::Toc => "TocExtension",
            ExtensionKind::Wikilinks => "WikiLinkExtension",
        }
    }

    /// The module the original logs when it loads the extension.
    fn module_name(&self) -> &'static str {
        match self {
            ExtensionKind::Abbr => "markdown.extensions.abbr",
            ExtensionKind::Admonition => "markdown.extensions.admonition",
            ExtensionKind::AttrList => "markdown.extensions.attr_list",
            ExtensionKind::DefList => "markdown.extensions.def_list",
            ExtensionKind::Extra => "markdown.extensions.extra",
            ExtensionKind::FencedCode => "markdown.extensions.fenced_code",
            ExtensionKind::Footnotes => "markdown.extensions.footnotes",
            ExtensionKind::LegacyAttrs => "markdown.extensions.legacy_attrs",
            ExtensionKind::LegacyEm => "markdown.extensions.legacy_em",
            ExtensionKind::MdInHtml => "markdown.extensions.md_in_html",
            ExtensionKind::Meta => "markdown.extensions.meta",
            ExtensionKind::Nl2Br => "markdown.extensions.nl2br",
            ExtensionKind::SaneLists => "markdown.extensions.sane_lists",
            ExtensionKind::Smarty => "markdown.extensions.smarty",
            ExtensionKind::Tables => "markdown.extensions.tables",
            ExtensionKind::Toc => "markdown.extensions.toc",
            ExtensionKind::Wikilinks => "markdown.extensions.wikilinks",
        }
    }
}

/// `Markdown.build_extension`: build an extension from a string name.
///
/// The name resolves as the original resolves it: an entry point name first,
/// then a module path, optionally with a class name after a colon.
#[allow(clippy::too_many_lines)]
pub fn build_extension(
    md: &mut Markdown,
    ext_name: &str,
    config: &Json,
) -> Result<bool, MarkdownError> {
    // First try the entry points registered in the `markdown.extensions` group.
    if crate::util::INSTALLED_EXTENSIONS.contains(&ext_name) {
        if let Some(kind) = entry_point_kind(ext_name) {
            let configs = config_to_object(config, ext_name)?;
            let module = kind.module_name();
            let class = kind.class_name();
            apply_extension(md, kind, &configs)?;
            md.debug.push(format!(
                "Successfully loaded extension \"{module}.{class}\"."
            ));
            return Ok(true);
        }
    }

    // Get the class name (if provided): `path.to.module:ClassName`.
    let (module_name, class_name) = match ext_name.split_once(':') {
        Some((module, class)) => (module.to_string(), class.to_string()),
        None => (ext_name.to_string(), String::new()),
    };

    if !crate::modules::is_importable(&module_name) {
        return Err(MarkdownError::new(format!(
            "Failed loading extension \"{}\".",
            module_name
        ))
        .with_no_module(&module_name));
    }

    if !class_name.is_empty() {
        // Load the given class name from the module.
        if let Some(kind) = module_class_kind(&module_name, &class_name) {
            let configs = config_to_object(config, ext_name)?;
            let module = kind.module_name();
            let class = kind.class_name();
            apply_extension(md, kind, &configs)?;
            md.debug.push(format!(
                "Successfully loaded extension \"{module}.{class}\"."
            ));
            return Ok(true);
        }
        return Err(MarkdownError::new(format!(
            "Failed loading extension \"{ext_name}\"."
        ))
        .with_no_attribute(&module_name, &class_name, false));
    }

    // Expect a `makeExtension()` function to return the extension.
    if let Some(kind) = module_extension_kind(&module_name) {
        md.debug.push(format!(
            "Successfully imported extension module \"{module_name}\"."
        ));
        let configs = config_to_object(config, ext_name)?;
        let module = kind.module_name();
        let class = kind.class_name();
        apply_extension(md, kind, &configs)?;
        md.debug.push(format!("Successfully loaded extension \"{module}.{class}\"."));
        return Ok(true);
    }
    Err(MarkdownError::new(format!(
        "Failed loading extension \"{module_name}\"."
    ))
    .with_no_make_extension(&module_name))
}

/// Which extension an entry point name refers to.
fn entry_point_kind(name: &str) -> Option<ExtensionKind> {
    Some(match name {
        "abbr" => ExtensionKind::Abbr,
        "admonition" => ExtensionKind::Admonition,
        "attr_list" => ExtensionKind::AttrList,
        "def_list" => ExtensionKind::DefList,
        "extra" => ExtensionKind::Extra,
        "fenced_code" => ExtensionKind::FencedCode,
        "footnotes" => ExtensionKind::Footnotes,
        "legacy_attrs" => ExtensionKind::LegacyAttrs,
        "legacy_em" => ExtensionKind::LegacyEm,
        "md_in_html" => ExtensionKind::MdInHtml,
        "meta" => ExtensionKind::Meta,
        "nl2br" => ExtensionKind::Nl2Br,
        "sane_lists" => ExtensionKind::SaneLists,
        "smarty" => ExtensionKind::Smarty,
        "tables" => ExtensionKind::Tables,
        "toc" => ExtensionKind::Toc,
        "wikilinks" => ExtensionKind::Wikilinks,
        // `codehilite` needs Pygments, which is not available.
        _ => return None,
    })
}

/// Which extension a `module:Class` name refers to.
fn module_class_kind(module: &str, class: &str) -> Option<ExtensionKind> {
    let kind = match module {
        "markdown.extensions.abbr" => {
            if class != "AbbrExtension" {
                return None;
            }
            ExtensionKind::Abbr
        }
        "markdown.extensions.admonition" => {
            if class != "AdmonitionExtension" {
                return None;
            }
            ExtensionKind::Admonition
        }
        "markdown.extensions.attr_list" => {
            if class != "AttrListExtension" {
                return None;
            }
            ExtensionKind::AttrList
        }
        "markdown.extensions.def_list" => {
            if class != "DefListExtension" {
                return None;
            }
            ExtensionKind::DefList
        }
        "markdown.extensions.extra" => {
            if class != "ExtraExtension" {
                return None;
            }
            ExtensionKind::Extra
        }
        "markdown.extensions.fenced_code" => {
            if class != "FencedCodeExtension" {
                return None;
            }
            ExtensionKind::FencedCode
        }
        "markdown.extensions.footnotes" => {
            if class != "FootnoteExtension" {
                return None;
            }
            ExtensionKind::Footnotes
        }
        "markdown.extensions.legacy_attrs" => {
            if class != "LegacyAttrExtension" {
                return None;
            }
            ExtensionKind::LegacyAttrs
        }
        "markdown.extensions.legacy_em" => {
            if class != "LegacyEmExtension" {
                return None;
            }
            ExtensionKind::LegacyEm
        }
        "markdown.extensions.md_in_html" => {
            if class != "MarkdownInHtmlExtension" {
                return None;
            }
            ExtensionKind::MdInHtml
        }
        "markdown.extensions.meta" => {
            if class != "MetaExtension" {
                return None;
            }
            ExtensionKind::Meta
        }
        "markdown.extensions.nl2br" => {
            if class != "Nl2BrExtension" {
                return None;
            }
            ExtensionKind::Nl2Br
        }
        "markdown.extensions.sane_lists" => {
            if class != "SaneListExtension" {
                return None;
            }
            ExtensionKind::SaneLists
        }
        "markdown.extensions.smarty" => {
            if class != "SmartyExtension" {
                return None;
            }
            ExtensionKind::Smarty
        }
        "markdown.extensions.tables" => {
            if class != "TableExtension" {
                return None;
            }
            ExtensionKind::Tables
        }
        "markdown.extensions.toc" => {
            if class != "TocExtension" {
                return None;
            }
            ExtensionKind::Toc
        }
        "markdown.extensions.wikilinks" => {
            if class != "WikiLinkExtension" {
                return None;
            }
            ExtensionKind::Wikilinks
        }
        _ => return None,
    };
    Some(kind)
}

/// Which extension a module's `makeExtension` returns.
fn module_extension_kind(module: &str) -> Option<ExtensionKind> {
    match module {
        "markdown" => None,
        "markdown.extensions.abbr" => Some(ExtensionKind::Abbr),
        "markdown.extensions.admonition" => Some(ExtensionKind::Admonition),
        "markdown.extensions.attr_list" => Some(ExtensionKind::AttrList),
        "markdown.extensions.def_list" => Some(ExtensionKind::DefList),
        "markdown.extensions.extra" => Some(ExtensionKind::Extra),
        "markdown.extensions.fenced_code" => Some(ExtensionKind::FencedCode),
        "markdown.extensions.footnotes" => Some(ExtensionKind::Footnotes),
        "markdown.extensions.legacy_attrs" => Some(ExtensionKind::LegacyAttrs),
        "markdown.extensions.legacy_em" => Some(ExtensionKind::LegacyEm),
        "markdown.extensions.md_in_html" => Some(ExtensionKind::MdInHtml),
        "markdown.extensions.meta" => Some(ExtensionKind::Meta),
        "markdown.extensions.nl2br" => Some(ExtensionKind::Nl2Br),
        "markdown.extensions.sane_lists" => Some(ExtensionKind::SaneLists),
        "markdown.extensions.smarty" => Some(ExtensionKind::Smarty),
        "markdown.extensions.tables" => Some(ExtensionKind::Tables),
        "markdown.extensions.toc" => Some(ExtensionKind::Toc),
        "markdown.extensions.wikilinks" => Some(ExtensionKind::Wikilinks),
        _ => None,
    }
}

/// Convert an extension's configuration into the key/value pairs the extension
/// accepts, raising for unknown keys as the original does.
fn config_to_object(config: &Json, ext_name: &str) -> Result<Vec<(String, Json)>, MarkdownError> {
    match config {
        Json::Object(items) => {
            for (key, _) in items {
                if !valid_config_keys(ext_name).contains(&key.as_str()) {
                    return Err(MarkdownError::new(format!("KeyError: '{key}'")).key_error());
                }
            }
            Ok(items.clone())
        }
        Json::Null => Ok(Vec::new()),
        other => Err(MarkdownError::new(format!(
            "'{}' object is not iterable",
            other.type_name()
        ))),
    }
}

/// The configuration keys each extension accepts.
fn valid_config_keys(ext_name: &str) -> &'static [&'static str] {
    match ext_name {
        "abbr" | "markdown.extensions.abbr" => &["glossary"],
        "admonition" | "markdown.extensions.admonition" => &[],
        "attr_list" | "markdown.extensions.attr_list" => &[],
        "def_list" | "markdown.extensions.def_list" => &[],
        "extra" | "markdown.extensions.extra" => &[
            "fenced_code",
            "footnotes",
            "attr_list",
            "def_list",
            "tables",
            "abbr",
            "md_in_html",
        ],
        "fenced_code" | "markdown.extensions.fenced_code" => &["lang_prefix"],
        "footnotes" | "markdown.extensions.footnotes" => &[
            "PLACE_MARKER",
            "UNIQUE_IDS",
            "BACKLINK_TEXT",
            "SUPERSCRIPT_TEXT",
            "BACKLINK_TITLE",
            "SEPARATOR",
            "USE_DEFINITION_ORDER",
        ],
        "legacy_attrs" | "markdown.extensions.legacy_attrs" => &[],
        "legacy_em" | "markdown.extensions.legacy_em" => &[],
        "md_in_html" | "markdown.extensions.md_in_html" => &[],
        "meta" | "markdown.extensions.meta" => &[],
        "nl2br" | "markdown.extensions.nl2br" => &[],
        "sane_lists" | "markdown.extensions.sane_lists" => &[],
        "smarty" | "markdown.extensions.smarty" => &[
            "smart_quotes",
            "smart_angled_quotes",
            "smart_dashes",
            "smart_ellipses",
            "substitutions",
        ],
        "tables" | "markdown.extensions.tables" => &["use_align_attribute"],
        "toc" | "markdown.extensions.toc" => &[
            "marker",
            "title",
            "title_class",
            "toc_class",
            "anchorlink",
            "anchorlink_class",
            "permalink",
            "permalink_class",
            "permalink_title",
            "permalink_leading",
            "baselevel",
            "slugify",
            "separator",
            "toc_depth",
        ],
        "wikilinks" | "markdown.extensions.wikilinks" => &[
            "base_url",
            "end_url",
            "html_class",
            "build_url",
        ],
        _ => &[],
    }
}

impl MarkdownError {
    /// The original raises `ModuleNotFoundError`, whose message follows the
    /// `Failed loading extension` message it chains.
    fn with_no_module(self, module: &str) -> Self {
        MarkdownError {
            message: format!("ModuleNotFoundError: No module named '{module}'"),
        }
    }

    fn with_no_attribute(self, module: &str, attribute: &str, suggest: bool) -> Self {
        let suggestion = if suggest {
            match crate::modules::suggest_attribute(module, attribute) {
                Some(s) => format!(" Did you mean: '{s}'?"),
                None => String::new(),
            }
        } else {
            String::new()
        };
        MarkdownError {
            message: format!("AttributeError: module '{module}' has no attribute '{attribute}'{suggestion}"),
        }
    }

    fn with_no_make_extension(self, module: &str) -> Self {
        // The original chains the AttributeError from `module.makeExtension`
        // and prefixes it with the failed extension name.
        let suggestion = match crate::modules::suggest_attribute(module, "makeExtension") {
            Some(s) => format!(" Did you mean: '{s}'?"),
            None => String::new(),
        };
        MarkdownError {
            message: format!(
                "AttributeError: Failed to initiate extension '{module}': module '{module}' has no attribute 'makeExtension'{suggestion}"
            ),
        }
    }

    fn key_error(self) -> Self {
        self
    }
}

/// Apply an extension to a Markdown instance: `Extension.extendMarkdown`.
#[allow(clippy::too_many_lines)]
pub fn apply_extension(
    md: &mut Markdown,
    kind: ExtensionKind,
    config: &[(String, Json)],
) -> Result<(), MarkdownError> {
    match kind {
        ExtensionKind::Abbr => {
            let glossary = config
                .iter()
                .find(|(k, _)| k == "glossary")
                .map(|(_, v)| v.clone())
                .unwrap_or(Json::Object(Vec::new()));
            let mut entries: Vec<(String, String)> = Vec::new();
            if let Json::Object(items) = &glossary {
                for (k, v) in items {
                    entries.push((k.clone(), json_str(v, "")));
                }
            }
            // The glossary is merged in, without overwriting existing entries.
            for (k, v) in entries {
                if !md.ext.abbr_glossary.iter().any(|(key, _)| *key == k) {
                    md.ext.abbr_glossary.push((k, v));
                }
            }
            for (k, v) in md.ext.abbr_glossary.clone() {
                if !md.ext.abbrs.iter().any(|(key, _)| *key == k) {
                    md.ext.abbrs.push((k, v));
                }
            }
            md.treeprocessors
                .register(crate::treeprocessors::TreeKind::Abbr, "abbr", 7.0);
            md.block_processors
                .register(crate::blockparser::BlockKind::Abbr, "abbr", 16.0);
        }
        ExtensionKind::Admonition => {
            md.block_processors
                .register(crate::blockparser::BlockKind::Admonition, "admonition", 105.0);
        }
        ExtensionKind::AttrList => {
            md.ext.attr_list_enabled = true;
            md.treeprocessors
                .register(crate::treeprocessors::TreeKind::AttrList, "attr_list", 8.0);
        }
        ExtensionKind::DefList => {
            md.block_processors
                .register(crate::blockparser::BlockKind::DefListIndent, "defindent", 85.0);
            md.block_processors
                .register(crate::blockparser::BlockKind::DefList, "deflist", 25.0);
        }
        ExtensionKind::Extra => {
            // `extra` registers each of its extensions, passing the
            // configuration it was given on to them.
            let configs = Json::Object(config.to_vec());
            for name in [
                "fenced_code",
                "footnotes",
                "attr_list",
                "def_list",
                "tables",
                "abbr",
                "md_in_html",
            ] {
                let empty = Json::Object(Vec::new());
                let ext_config = config_for(&configs, name, &empty);
                let ext_name = format!("markdown.extensions.{name}");
                let object = config_to_object(&ext_config, &ext_name)?;
                let kind = module_extension_kind(&ext_name).unwrap();
                let module = kind.module_name();
                let class = kind.class_name();
                apply_extension(md, kind, &object)?;
                md.debug.push(format!(
                    "Successfully loaded extension \"{module}.{class}\"."
                ));
            }
        }
        ExtensionKind::FencedCode => {
            md.ext.fenced_lang_prefix = config
                .iter()
                .find(|(k, _)| k == "lang_prefix")
                .map(|(_, v)| json_str(v, "language-"))
                .unwrap_or_else(|| "language-".to_string());
            md.preprocessors
                .register(crate::core::PreKind::FencedCode, "fenced_code_block", 25.0);
        }
        ExtensionKind::Footnotes => {
            let get = |key: &str, default: &str| -> String {
                config
                    .iter()
                    .find(|(k, _)| k == key)
                    .map(|(_, v)| json_str(v, default))
                    .unwrap_or_else(|| default.to_string())
            };
            md.ext.fn_place_marker = get("PLACE_MARKER", "///Footnotes Go Here///");
            md.ext.fn_unique_ids = config
                .iter()
                .find(|(k, _)| k == "UNIQUE_IDS")
                .map(|(_, v)| json_bool(v, false))
                .unwrap_or(false);
            md.ext.fn_backlink_text = get("BACKLINK_TEXT", "&#8617;");
            md.ext.fn_superscript_text = get("SUPERSCRIPT_TEXT", "{}");
            let mut backlink_title = get(
                "BACKLINK_TITLE",
                "Jump back to footnote %d in the text",
            );
            // Backward compatibility with the old `%d` placeholder.
            backlink_title = backlink_title.replace("%d", "{}");
            md.ext.fn_backlink_title = backlink_title;
            md.ext.fn_separator = get("SEPARATOR", ":");
            md.ext.fn_use_definition_order = config
                .iter()
                .find(|(k, _)| k == "USE_DEFINITION_ORDER")
                .map(|(_, v)| json_bool(v, true))
                .unwrap_or(true);
            md.ext.fn_unique_prefix += 1;
            md.block_processors
                .register(crate::blockparser::BlockKind::Footnote, "footnote", 17.0);
            md.inlinepatterns.register(
                footnote_inline_pattern(),
                "footnote",
                175.0,
            );
            md.treeprocessors
                .register(crate::treeprocessors::TreeKind::Footnote, "footnote", 50.0);
            if !md.ext.fn_use_definition_order {
                md.treeprocessors.register(
                    crate::treeprocessors::TreeKind::FootnoteReorder,
                    "footnote-reorder",
                    19.0,
                );
            }
            md.treeprocessors.register(
                crate::treeprocessors::TreeKind::FootnoteDuplicate,
                "footnote-duplicate",
                15.0,
            );
            md.postprocessors
                .register(crate::core::PostKind::Footnote, "footnote", 25.0);
        }
        ExtensionKind::LegacyAttrs => {
            md.treeprocessors.register(
                crate::treeprocessors::TreeKind::LegacyAttrs,
                "legacyattrs",
                15.0,
            );
        }
        ExtensionKind::LegacyEm => {
            if let Some(delimiters) = &mut md.delimiters {
                // Replace the smart `_` delimiter with the legacy behaviour.
                delimiters.remove("_");
                delimiters.add("_", "strong,em", false, false);
                let pattern = delimiters.pattern.clone();
                let index = md
                    .inlinepatterns
                    .get_index_for_name("em_strong")
                    .unwrap_or(0);
                let mut em_strong = md.inlinepatterns.get_by_index(index).cloned().unwrap();
                em_strong.re = crate::pytext::py_compile_s(&pattern);
                md.inlinepatterns.register(em_strong, "em_strong", 60.0);
            }
        }
        ExtensionKind::MdInHtml => {
            // Replace the raw HTML preprocessor and postprocessor.
            md.preprocessors
                .register(crate::core::PreKind::HtmlBlock, "html_block", 20.0);
            md.block_processors
                .register(crate::blockparser::BlockKind::MarkdownInHtml, "markdown_block", 105.0);
            md.postprocessors
                .register(crate::core::PostKind::RawHtml, "raw_html", 30.0);
        }
        ExtensionKind::Meta => {
            md.ext.meta_enabled = true;
            md.preprocessors
                .register(crate::core::PreKind::Meta, "meta", 27.0);
        }
        ExtensionKind::Nl2Br => {
            let mut pattern = crate::inlinepatterns::InlinePattern {
                kind: crate::inlinepatterns::PatternKind::SubstituteTag,
                re: crate::pytext::py_compile_s("\n"),
                ancestor_excludes: Vec::new(),
                tag: "br".to_string(),
                substitute: Vec::new(),
            };
            pattern.tag = "br".to_string();
            md.inlinepatterns.register(pattern, "nl", 5.0);
        }
        ExtensionKind::SaneLists => {
            md.block_processors
                .register(crate::blockparser::BlockKind::SaneOList, "olist", 40.0);
            md.block_processors
                .register(crate::blockparser::BlockKind::SaneUList, "ulist", 30.0);
        }
        ExtensionKind::Smarty => {
            let get_bool = |key: &str, default: bool| -> bool {
                config
                    .iter()
                    .find(|(k, _)| k == key)
                    .map(|(_, v)| json_bool(v, default))
                    .unwrap_or(default)
            };
            md.ext.smarty_ellipses = get_bool("smart_ellipses", true);
            md.ext.smarty_quotes = get_bool("smart_quotes", true);
            md.ext.smarty_angled_quotes = get_bool("smart_angled_quotes", false);
            md.ext.smarty_dashes = get_bool("smart_dashes", true);
            md.ext.smarty_substitutions = smarty::default_substitutions();
            if let Some((_, value)) = config.iter().find(|(k, _)| k == "substitutions") {
                if let Json::Object(items) = value {
                    for (key, value) in items {
                        let replacement = json_str(value, "");
                        for entry in md.ext.smarty_substitutions.iter_mut() {
                            if entry.0 == *key {
                                entry.1 = replacement.clone();
                            }
                        }
                    }
                }
            }
            smarty::extend_markdown(md);
            // The `smarty` extension also escapes quotes.
            for c in ["\"", "'"] {
                if !md.escaped_chars.contains(&c.to_string()) {
                    md.escaped_chars.push(c.to_string());
                }
            }
        }
        ExtensionKind::Tables => {
            md.ext.table_use_align_attribute = config
                .iter()
                .find(|(k, _)| k == "use_align_attribute")
                .map(|(_, v)| json_bool(v, false))
                .unwrap_or(false);
            if !md.escaped_chars.contains(&"|".to_string()) {
                md.escaped_chars.push("|".to_string());
            }
            md.block_processors
                .register(crate::blockparser::BlockKind::Table, "table", 75.0);
        }
        ExtensionKind::Toc => {
            toc::extend_markdown(md, config);
            md.treeprocessors
                .register(crate::treeprocessors::TreeKind::Toc, "toc", 5.0);
        }
        ExtensionKind::Wikilinks => {
            let get = |key: &str, default: &str| -> String {
                config
                    .iter()
                    .find(|(k, _)| k == key)
                    .map(|(_, v)| json_str(v, default))
                    .unwrap_or_else(|| default.to_string())
            };
            md.ext.wikilink_base_url = get("base_url", "/");
            md.ext.wikilink_end_url = get("end_url", "/");
            md.ext.wikilink_html_class = get("html_class", "wikilink");
            md.inlinepatterns.register(wikilink_pattern(), "wikilink", 75.0);
        }
    }
    Ok(())
}

/// The footnote inline pattern.
fn footnote_inline_pattern() -> crate::inlinepatterns::InlinePattern {
    crate::inlinepatterns::InlinePattern {
        kind: crate::inlinepatterns::PatternKind::FootnoteRef,
        re: crate::pytext::py_compile_s(r"\[\^([^\]]*)\]"),
        ancestor_excludes: Vec::new(),
        tag: String::new(),
        substitute: Vec::new(),
    }
}

/// The wikilinks inline pattern.
fn wikilink_pattern() -> crate::inlinepatterns::InlinePattern {
    crate::inlinepatterns::InlinePattern {
        kind: crate::inlinepatterns::PatternKind::WikiLink,
        re: crate::pytext::py_compile_s(r"\[\[([\w0-9_ -]+)\]\]"),
        ancestor_excludes: Vec::new(),
        tag: String::new(),
        substitute: Vec::new(),
    }
}

/// Read a configuration value as a string.
pub fn json_str(value: &Json, default: &str) -> String {
    match value {
        Json::Str(s) => s.clone(),
        Json::Int(i) => i.to_string(),
        Json::Float(f) => f.to_string(),
        Json::Bool(b) => {
            if *b {
                "True".to_string()
            } else {
                "False".to_string()
            }
        }
        Json::Null => default.to_string(),
        Json::Array(items) => items
            .iter()
            .map(|item| json_str(item, ""))
            .collect::<Vec<String>>()
            .join(""),
        Json::Object(_) => String::new(),
    }
}

/// Read a configuration value as a boolean, as `util.parseBoolValue` does.
pub fn json_bool(value: &Json, default: bool) -> bool {
    match value {
        Json::Bool(b) => *b,
        Json::Int(i) => *i != 0,
        Json::Float(f) => *f != 0.0,
        Json::Str(s) => {
            let lower = s.to_lowercase();
            if ["true", "yes", "y", "on", "1"].contains(&lower.as_str()) {
                true
            } else if ["false", "no", "n", "off", "0", "none"].contains(&lower.as_str()) {
                false
            } else {
                default
            }
        }
        Json::Null => false,
        _ => default,
    }
}

/// The `abbr` extension's tree processor.
#[allow(clippy::too_many_lines)]
pub fn abbr_run(md: &mut Markdown, tree: &mut Tree, root: NodeId) {
    let abbrs = md.ext.abbrs.clone();
    if abbrs.is_empty() {
        // No abbreviations defined: skip running the processor.
        return;
    }
    // Build and compile the pattern, sorting the abbreviations by length.
    let mut keys: Vec<String> = abbrs.iter().map(|(k, _)| k.clone()).collect();
    keys.sort_by_key(|k| std::cmp::Reverse(crate::pytext::py_len(k)));
    let pattern = keys
        .iter()
        .map(|key| fancy_regex::escape(key).to_string())
        .collect::<Vec<String>>()
        .join("|");
    let re = crate::pytext::py_compile(&format!(r"\b(?:{pattern})\b"));
    iter_abbr_element(md, tree, root, None, &re);
    for child in tree.nodes[root].children.clone() {
        iter_abbr_element(md, tree, child, Some(root), &re);
    }
}

/// `AbbrTreeprocessor.iter_element`: wrap matches of the abbreviations in
/// `abbr` tags.
#[allow(clippy::too_many_lines)]
fn iter_abbr_element(
    md: &mut Markdown,
    tree: &mut Tree,
    element: NodeId,
    parent: Option<NodeId>,
    re: &fancy_regex::Regex,
) {
    // Recursively iterate over the elements, running the pattern on the text
    // and wrapping the matches in `abbr` tags.
    for child in tree.nodes[element].children.clone() {
        iter_abbr_element(md, tree, child, Some(element), re);
    }
    let text = tree.text(element).map(str::to_string);
    if let Some(text) = text {
        let atomic = tree.nodes[element].text.as_ref().map(|t| t.atomic).unwrap_or(false);
        if !atomic {
            let mut text = text;
            let matches: Vec<(usize, usize, String)> = re
                .find_iter(&text)
                .filter_map(|m| m.ok())
                .map(|m| {
                    (
                        crate::pytext::char_index(&text, m.start()),
                        crate::pytext::char_index(&text, m.end()),
                        m.as_str().to_string(),
                    )
                })
                .collect();
            for (start, end, matched) in matches.iter().rev() {
                if let Some((_, title)) = md.ext.abbrs.iter().find(|(k, _)| k == matched) {
                    let tail = crate::pytext::py_slice(&text, *end, crate::pytext::py_len(&text));
                    let abbr = tree.create("abbr");
                    tree.set_attr(abbr, "title", title);
                    tree.set_atomic_text(abbr, matched.clone());
                    tree.set_tail(abbr, tail);
                    tree.insert(element, 0, abbr);
                    text = crate::pytext::py_slice(&text, 0, *start);
                }
            }
            tree.set_text(element, text);
        }
    }
    if let Some(parent) = parent {
        let tail = tree.tail(element).map(str::to_string);
        if let Some(tail) = tail {
            let atomic = tree.nodes[element].tail.as_ref().map(|t| t.atomic).unwrap_or(false);
            if !atomic {
                let index = tree.index_of(parent, element) + 1;
                let mut tail = tail;
                let matches: Vec<(usize, usize, String)> = re
                    .find_iter(&tail)
                    .filter_map(|m| m.ok())
                    .map(|m| {
                        (
                            crate::pytext::char_index(&tail, m.start()),
                            crate::pytext::char_index(&tail, m.end()),
                            m.as_str().to_string(),
                        )
                    })
                    .collect();
                for (start, end, matched) in matches.iter().rev() {
                    let after = crate::pytext::py_slice(&tail, *end, crate::pytext::py_len(&tail));
                    let abbr = tree.create("abbr");
                    if let Some((_, title)) = md.ext.abbrs.iter().find(|(k, _)| k == matched) {
                        tree.set_attr(abbr, "title", title);
                    }
                    tree.set_atomic_text(abbr, matched.clone());
                    tree.set_tail(abbr, after);
                    tree.insert(parent, index, abbr);
                    tail = crate::pytext::py_slice(&tail, 0, *start);
                }
                tree.set_tail(element, tail);
            }
        }
    }
}

/// The `legacy_attrs` extension's tree processor.
pub fn legacy_attrs_run(tree: &mut Tree, root: NodeId) {
    let re = crate::pytext::py_compile(r"\{@([^\}]*)=([^\}]*)\}");
    for node in tree.iter(root) {
        if let Some(alt) = tree.get_attr(node, "alt").map(str::to_string) {
            let handled = handle_attributes(tree, node, &alt, &re);
            tree.set_attr(node, "alt", &handled);
        }
        let text = tree.text(node).map(str::to_string);
        if let Some(text) = text {
            let atomic = tree.nodes[node].text.as_ref().map(|t| t.atomic).unwrap_or(false);
            if !atomic && !text.is_empty() {
                let handled = handle_attributes(tree, node, &text, &re);
                tree.set_text(node, handled);
            }
        }
        let tail = tree.tail(node).map(str::to_string);
        if let Some(tail) = tail {
            let atomic = tree.nodes[node].tail.as_ref().map(|t| t.atomic).unwrap_or(false);
            if !atomic && !tail.is_empty() {
                let handled = handle_attributes(tree, node, &tail, &re);
                tree.set_tail(node, handled);
            }
        }
    }
}

/// `LegacyAttrs.handleAttributes`: set the attributes and return the text
/// without the definitions.
fn handle_attributes(tree: &mut Tree, node: NodeId, text: &str, re: &fancy_regex::Regex) -> String {
    re.replace_all(text, |caps: &fancy_regex::Captures<'_, str>| {
        let key = caps.get(1).map(|g| g.as_str()).unwrap_or_default();
        let value = caps
            .get(2)
            .map(|g| g.as_str())
            .unwrap_or_default()
            .replace('\n', " ");
        tree.set_attr(node, &crate::preprocessors::sanitize_name(key), &value);
        String::new()
    })
    .to_string()
}
