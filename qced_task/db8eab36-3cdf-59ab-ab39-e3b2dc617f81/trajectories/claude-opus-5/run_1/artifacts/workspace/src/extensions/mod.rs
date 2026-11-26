// Python Markdown
//
// A Rust implementation of John Gruber's Markdown, ported from Python-Markdown.
//
// Copyright 2007-2023 The Python Markdown Project (v. 1.7 and later)
//
// License: BSD (see LICENSE.md for details).

//! The bundled extensions.
//!
//! Mirrors `markdown.extensions`. Each extension is a variant of [`Extension`]
//! whose `extend_markdown` registers processors on the parser; the mutable
//! state several of them keep lives in [`ExtState`] so that the processors can
//! stay plain data.

pub mod abbr;
pub mod admonition;
pub mod attr_list;
pub mod def_list;
pub mod fenced_code;
pub mod footnotes;
pub mod legacy_attrs;
pub mod legacy_em;
pub mod md_in_html;
pub mod meta;
pub mod nl2br;
pub mod sane_lists;
pub mod smarty;
pub mod tables;
pub mod toc;
pub mod wikilinks;

use std::collections::HashMap;

use crate::core::{Error, Md};
use crate::json::Json;
use crate::util::parse_bool_value;

/// Configuration of one extension, as a JSON value.
pub type Config = Json;

/// The extensions this crate provides.
#[derive(Clone, Debug)]
pub enum Extension {
    Abbr(abbr::AbbrConfig),
    Admonition,
    AttrList,
    DefList,
    /// A compilation of the extensions that imitate PHP Markdown Extra.
    Extra(Box<Config>),
    FencedCode(fenced_code::FencedConfig),
    Footnotes(Box<footnotes::FootnoteConfig>),
    LegacyAttrs,
    LegacyEm,
    MarkdownInHtml,
    Meta,
    Nl2Br,
    SaneLists,
    Smarty(smarty::SmartyConfig),
    Tables(tables::TableConfig),
    Toc(Box<toc::TocConfig>),
    WikiLinks(wikilinks::WikiConfig),
}

/// Extensions which asked to be reset between documents.
#[derive(Copy, Clone, Debug, PartialEq, Eq)]
pub enum RegisteredExt {
    Abbr,
    Admonition,
    AttrList,
    FencedCode,
    Footnotes,
    Meta,
    Tables,
    Toc,
}

/// Mutable state shared by an extension's processors.
#[derive(Clone, Debug, Default)]
pub struct ExtState {
    pub abbr: abbr::AbbrState,
    pub footnotes: Option<footnotes::FootnoteState>,
    pub smarty: Option<smarty::SmartyState>,
    pub meta: meta::MetaState,
    pub toc: toc::TocState,
    /// Whether the `codehilite` extension is loaded, which `fenced_code` asks.
    pub codehilite: bool,
    /// Whether the `attr_list` extension is loaded, which `fenced_code` asks.
    pub attr_list: bool,
}

/// The names of the extensions `extra` pulls in, in the order it lists them.
pub const EXTRA_EXTENSIONS: &[&str] = &[
    "fenced_code",
    "footnotes",
    "attr_list",
    "def_list",
    "tables",
    "abbr",
    "md_in_html",
];

/// Build an extension from its name and configuration.
///
/// Names are resolved the way the original resolves them: first as an entry
/// point of the `markdown.extensions` group, then as a dotted module path with
/// an optional `:ClassName` suffix.
pub fn build_extension(
    name: &str,
    config: Option<&Config>,
) -> Result<(Extension, Option<String>), Error> {
    if let Some(ext) = by_entry_point(name, config)? {
        return Ok((ext, None));
    }
    let (module, class) = match name.split_once(':') {
        Some((module, class)) => (module, class),
        None => (name, ""),
    };
    let resolved = crate::modules::resolve(module, class)?;
    let imported = format!("Successfully imported extension module \"{module}\".");
    let ext = by_entry_point(&resolved, config)?.ok_or_else(|| {
        Error::new(
            "RuntimeError",
            format!("Extension \"{resolved}\" is not available"),
        )
    })?;
    Ok((ext, Some(imported)))
}

fn by_entry_point(name: &str, config: Option<&Config>) -> Result<Option<Extension>, Error> {
    let ext = match name {
        "abbr" => Extension::Abbr(abbr::AbbrConfig::build(config)?),
        "admonition" => {
            no_config(config)?;
            Extension::Admonition
        }
        "attr_list" => {
            no_config(config)?;
            Extension::AttrList
        }
        "def_list" => {
            no_config(config)?;
            Extension::DefList
        }
        "extra" => Extension::Extra(Box::new(
            config.cloned().unwrap_or(Json::Object(Vec::new())),
        )),
        "fenced_code" => Extension::FencedCode(fenced_code::FencedConfig::build(config)?),
        "footnotes" => Extension::Footnotes(Box::new(footnotes::FootnoteConfig::build(config)?)),
        "legacy_attrs" => {
            no_config(config)?;
            Extension::LegacyAttrs
        }
        "legacy_em" => {
            no_config(config)?;
            Extension::LegacyEm
        }
        "md_in_html" => {
            no_config(config)?;
            Extension::MarkdownInHtml
        }
        "meta" => {
            no_config(config)?;
            Extension::Meta
        }
        "nl2br" => {
            no_config(config)?;
            Extension::Nl2Br
        }
        "sane_lists" => {
            no_config(config)?;
            Extension::SaneLists
        }
        "smarty" => Extension::Smarty(smarty::SmartyConfig::build(config)?),
        "tables" => Extension::Tables(tables::TableConfig::build(config)?),
        "toc" => Extension::Toc(Box::new(toc::TocConfig::build(config)?)),
        "wikilinks" => Extension::WikiLinks(wikilinks::WikiConfig::build(config)?),
        _ => return Ok(None),
    };
    Ok(Some(ext))
}

/// Reject configuration for an extension which defines none.
fn no_config(config: Option<&Config>) -> Result<(), Error> {
    match entries(config)?.first() {
        Some((key, _)) => Err(unknown_key(key)),
        None => Ok(()),
    }
}

/// The key/value pairs of a configuration value.
///
/// `Markdown.build_extension` starts with `dict(configs)`, so a value which is
/// not a mapping has to be an iterable of pairs. The errors are the ones
/// `dict` raises.
pub fn entries(config: Option<&Config>) -> Result<Vec<(String, Json)>, Error> {
    let Some(config) = config else {
        return Ok(Vec::new());
    };
    let elements: Vec<Json> = match config {
        Json::Object(items) => return Ok(items.clone()),
        Json::Array(items) => items.clone(),
        // Iterating a string yields its characters.
        Json::Str(s) => s.chars().map(|c| Json::Str(c.to_string())).collect(),
        other => {
            return Err(Error::new(
                "TypeError",
                format!("'{}' object is not iterable", other.type_name()),
            ))
        }
    };
    let mut out = Vec::new();
    for (index, element) in elements.iter().enumerate() {
        // Each element must itself be a sequence of exactly two items.
        let pair: Vec<Json> = match element {
            Json::Array(items) => items.clone(),
            Json::Str(s) => s.chars().map(|c| Json::Str(c.to_string())).collect(),
            // Iterating a mapping yields its keys.
            Json::Object(items) => items.iter().map(|(k, _)| Json::Str(k.clone())).collect(),
            _ => {
                return Err(Error::new(
                    "TypeError",
                    format!(
                        "cannot convert dictionary update sequence element #{index} \
                         to a sequence"
                    ),
                ))
            }
        };
        if pair.len() != 2 {
            return Err(Error::new(
                "ValueError",
                format!(
                    "dictionary update sequence element #{index} has length {}; \
                     2 is required",
                    pair.len()
                ),
            ));
        }
        out.push((pair[0].clone(), pair[1].clone()));
    }
    keyword_check(out)
}

/// Reject non-string keys, which cannot be passed as keyword arguments.
fn keyword_check(items: Vec<(Json, Json)>) -> Result<Vec<(String, Json)>, Error> {
    let mut out = Vec::new();
    for (key, value) in items {
        match key {
            Json::Str(key) => out.push((key, value)),
            _ => return Err(Error::new("TypeError", "keywords must be strings")),
        }
    }
    Ok(out)
}

/// `Extension.setConfig` for an option whose default is a `bool`.
pub fn config_bool(value: &Json) -> Result<bool, Error> {
    match value {
        Json::Str(s) => parse_bool_value(Some(s), true, false)
            .map(|v| v.unwrap_or(false))
            .map_err(|_| {
                Error::new(
                    "ValueError",
                    format!("Cannot parse bool value: {}", value.to_python_repr()),
                )
            }),
        Json::Bool(b) => Ok(*b),
        Json::Int(i) => Ok(*i != 0),
        Json::Float(f) => Ok(*f != 0.0),
        Json::Null => Ok(false),
        Json::Array(items) => Ok(!items.is_empty()),
        Json::Object(items) => Ok(!items.is_empty()),
    }
}

/// Error for an unknown configuration key.
pub fn unknown_key(key: &str) -> Error {
    Error::new("KeyError", format!("'{key}'"))
}

impl Extension {
    /// The fully qualified name of the extension class, as the debug message
    /// that reports a successful load names it.
    pub fn qualified_name(&self) -> &'static str {
        match self {
            Extension::Abbr(_) => "markdown.extensions.abbr.AbbrExtension",
            Extension::Admonition => "markdown.extensions.admonition.AdmonitionExtension",
            Extension::AttrList => "markdown.extensions.attr_list.AttrListExtension",
            Extension::DefList => "markdown.extensions.def_list.DefListExtension",
            Extension::Extra(_) => "markdown.extensions.extra.ExtraExtension",
            Extension::FencedCode(_) => "markdown.extensions.fenced_code.FencedCodeExtension",
            Extension::Footnotes(_) => "markdown.extensions.footnotes.FootnoteExtension",
            Extension::LegacyAttrs => "markdown.extensions.legacy_attrs.LegacyAttrExtension",
            Extension::LegacyEm => "markdown.extensions.legacy_em.LegacyEmExtension",
            Extension::MarkdownInHtml => "markdown.extensions.md_in_html.MarkdownInHtmlExtension",
            Extension::Meta => "markdown.extensions.meta.MetaExtension",
            Extension::Nl2Br => "markdown.extensions.nl2br.Nl2BrExtension",
            Extension::SaneLists => "markdown.extensions.sane_lists.SaneListExtension",
            Extension::Smarty(_) => "markdown.extensions.smarty.SmartyExtension",
            Extension::Tables(_) => "markdown.extensions.tables.TableExtension",
            Extension::Toc(_) => "markdown.extensions.toc.TocExtension",
            Extension::WikiLinks(_) => "markdown.extensions.wikilinks.WikiLinkExtension",
        }
    }

    /// Add the extension's processors and patterns to the parser.
    pub fn extend_markdown(&self, md: &mut Md) -> Result<(), Error> {
        match self {
            Extension::Abbr(config) => abbr::extend(md, config),
            Extension::Admonition => admonition::extend(md),
            Extension::AttrList => attr_list::extend(md),
            Extension::DefList => def_list::extend(md),
            Extension::Extra(config) => {
                // `ExtraExtension` holds its keyword arguments and passes them
                // on as the configuration of the extensions it registers.
                let sub: HashMap<String, Config> = entries(Some(config))?.into_iter().collect();
                let mut exts = Vec::new();
                for name in EXTRA_EXTENSIONS {
                    exts.push(build_extension(name, sub.get(*name))?.0);
                }
                md.register_extensions(&exts)?;
                return Ok(());
            }
            Extension::FencedCode(config) => fenced_code::extend(md, config),
            Extension::Footnotes(config) => footnotes::extend(md, config),
            Extension::LegacyAttrs => legacy_attrs::extend(md),
            Extension::LegacyEm => legacy_em::extend(md),
            Extension::MarkdownInHtml => md_in_html::extend(md),
            Extension::Meta => meta::extend(md),
            Extension::Nl2Br => nl2br::extend(md),
            Extension::SaneLists => sane_lists::extend(md),
            Extension::Smarty(config) => smarty::extend(md, config),
            Extension::Tables(config) => tables::extend(md, config),
            Extension::Toc(config) => toc::extend(md, config),
            Extension::WikiLinks(config) => wikilinks::extend(md, config),
        }
        Ok(())
    }
}

/// Reset a registered extension's state.
pub fn reset(md: &mut Md, ext: RegisteredExt) {
    match ext {
        RegisteredExt::Abbr => abbr::reset(md),
        RegisteredExt::Footnotes => footnotes::reset(md),
        RegisteredExt::Meta => meta::reset(md),
        RegisteredExt::Toc => toc::reset(md),
        // These extensions register for reset but define no `reset` method.
        RegisteredExt::Admonition
        | RegisteredExt::AttrList
        | RegisteredExt::FencedCode
        | RegisteredExt::Tables => {}
    }
}
