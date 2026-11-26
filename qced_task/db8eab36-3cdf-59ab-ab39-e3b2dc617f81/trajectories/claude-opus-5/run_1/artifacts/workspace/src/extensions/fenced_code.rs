// Fenced Code Extension for Python Markdown
// =========================================
//
// Original code Copyright 2007-2008 Waylan Limberg (https://github.com/waylan).
//
// All changes Copyright 2008-2014 The Python Markdown Project
//
// License: BSD (https://opensource.org/licenses/bsd-license.php)

//! Fenced code blocks.
//!
//! Mirrors `markdown.extensions.fenced_code`. Syntax highlighting is not
//! provided, so the `codehilite` branch of the original is never taken and the
//! `use_pygments` key is only read to decide whether key/value pairs land on
//! the `code` element.

use std::rc::Rc;
use std::sync::OnceLock;

use crate::core::{Error, Md};
use crate::extensions::attr_list::{get_attrs_and_remainder, sanitize_name};
use crate::extensions::{entries, unknown_key, Config, RegisteredExt};
use crate::preprocessors::Preproc;
use crate::pyre::{Pattern, W};
use crate::serializers::escape_attrib_html;
use crate::util::parse_bool_value;

/// Options of the extension.
#[derive(Clone, Debug)]
pub struct FencedConfig {
    /// Prefix prepended to the language.
    pub lang_prefix: String,
}

impl Default for FencedConfig {
    fn default() -> FencedConfig {
        FencedConfig {
            lang_prefix: "language-".to_string(),
        }
    }
}

impl FencedConfig {
    /// Build the configuration from a JSON value.
    pub fn build(config: Option<&Config>) -> Result<FencedConfig, Error> {
        let mut out = FencedConfig::default();
        for (key, value) in entries(config)? {
            match key.as_str() {
                "lang_prefix" => out.lang_prefix = value.to_python_str(),
                other => return Err(unknown_key(other)),
            }
        }
        Ok(out)
    }
}

/// Register the processor.
pub fn extend(md: &mut Md, config: &FencedConfig) {
    md.register_extension(RegisteredExt::FencedCode);
    md.preprocessors.register(
        Preproc::FencedCode(Rc::new(config.clone())),
        "fenced_code_block",
        25.0,
    );
}

fn fenced_block_re() -> &'static Pattern {
    static RE: OnceLock<Pattern> = OnceLock::new();
    RE.get_or_init(|| {
        Pattern::new(&format!(
            concat!(
                r"(?ms)",
                r"(?<fence>^(?:~{{3,}}|`{{3,}}))[ ]*", // opening fence
                r"((\{{(?<attrs>[^\n]*)\}})|",         // (optional {attrs} or
                r"(\.?(?<lang>[{W}#.+-]*)[ ]*)?",      // optional (.)lang
                r#"(hl_lines=(?<quot>"|')(?<hl_lines>.*?)\k<quot>[ ]*)?)"#, // optional hl_lines)
                r"\n",                                 // end of the opening fence
                r"(?<code>.*?)(?<=\n)",                // the code block
                r"\k<fence>[ ]*$"                      // closing fence
            ),
            W = W
        ))
    })
}

/// Options a fenced block's attribute list can carry.
///
/// `use_pygments` is the only key with a meaning here; everything else becomes
/// a key/value attribute on the `code` element when `attr_list` is loaded.
#[derive(Clone, Debug, Default)]
struct BlockConfig {
    use_pygments: Option<bool>,
    pairs: Vec<(String, String)>,
}

impl BlockConfig {
    fn is_empty(&self) -> bool {
        self.use_pygments.is_none() && self.pairs.is_empty()
    }
}

/// Match and store fenced code blocks in the HTML stash.
pub fn run(md: &mut Md, config: &FencedConfig, lines: Vec<String>) -> Result<Vec<String>, Error> {
    let mut text = lines.join("\n");
    let mut index = 0usize;
    while let Some(m) = fenced_block_re().search_at(&text, index) {
        let mut lang: Option<String> = None;
        let mut id = String::new();
        let mut classes: Vec<String> = Vec::new();
        let mut block_config = BlockConfig::default();

        match m.name(&text, "attrs") {
            Some(attrs_text) => {
                let (attrs, remainder) = get_attrs_and_remainder(attrs_text);
                if !remainder.is_empty() {
                    // The curly braces do not match, so the syntax is invalid.
                    // Skip over it explicitly to prevent an infinite loop.
                    index = m.name_span("attrs").expect("matched").1;
                    continue;
                }
                let handled = handle_attrs(&attrs);
                id = handled.0;
                classes = handled.1;
                block_config = handled.2;
                if !classes.is_empty() {
                    lang = Some(classes.remove(0));
                }
            }
            None => {
                if let Some(l) = m.name(&text, "lang").filter(|l| !l.is_empty()) {
                    lang = Some(l.to_string());
                }
                // `hl_lines` outside of the attribute list is accepted for
                // backward compatibility but only matters for highlighting.
            }
        }

        let mut id_attr = String::new();
        let mut lang_attr = String::new();
        let mut class_attr = String::new();
        let mut kv_pairs = String::new();
        if let Some(lang) = &lang {
            lang_attr = format!(
                " class=\"{}{}\"",
                config.lang_prefix,
                escape_attrib_html(lang)
            );
        }
        if !classes.is_empty() {
            class_attr = format!(" class=\"{}\"", escape_attrib_html(&classes.join(" ")));
        }
        if !id.is_empty() {
            id_attr = format!(" id=\"{}\"", escape_attrib_html(&id));
        }
        if md.ext.attr_list
            && !block_config.is_empty()
            && !block_config.use_pygments.unwrap_or(false)
        {
            // Key/value pairs only land on the `code` element when the
            // `attr_list` extension is loaded, pairs were defined on the block,
            // and `use_pygments` was not set to `True`. The `use_pygments` key
            // itself is omitted from the output.
            kv_pairs = block_config
                .pairs
                .iter()
                .map(|(k, v)| format!(" {}=\"{}\"", sanitize_name(k), escape_attrib_html(v)))
                .collect();
        }
        let code = escape(m.name(&text, "code").unwrap_or(""));
        let code =
            format!("<pre{id_attr}{class_attr}><code{lang_attr}{kv_pairs}>{code}</code></pre>");

        let placeholder = md.stash.store_text(code);
        text = format!(
            "{}\n{}\n{}",
            &text[..m.start()],
            placeholder,
            &text[m.end()..]
        );
        // Continue from after the replaced text in the next iteration.
        index = m.start() + 1 + placeholder.len();
    }
    Ok(text.split('\n').map(|s| s.to_string()).collect())
}

/// Sort an attribute list into an id, classes and configuration options.
fn handle_attrs(attrs: &[(String, String)]) -> (String, Vec<String>, BlockConfig) {
    let mut id = String::new();
    let mut classes = Vec::new();
    let mut config = BlockConfig::default();
    for (k, v) in attrs {
        match k.as_str() {
            "id" => id = v.clone(),
            "." => classes.push(v.clone()),
            // `hl_lines` is a highlighting option, which is not supported, but
            // it still counts as a configuration key.
            "hl_lines" => config.pairs.push((k.clone(), v.clone())),
            "use_pygments" => {
                config.use_pygments = parse_bool_value(Some(v), false, true).unwrap_or(None)
            }
            "linenums" | "guess_lang" | "noclasses" => {
                let parsed = parse_bool_value(Some(v), false, true).unwrap_or(None);
                config.pairs.push((
                    k.clone(),
                    match parsed {
                        Some(true) => "True".to_string(),
                        Some(false) => "False".to_string(),
                        None => "None".to_string(),
                    },
                ));
            }
            _ => config.pairs.push((k.clone(), v.clone())),
        }
    }
    (id, classes, config)
}

/// Basic HTML escaping.
fn escape(txt: &str) -> String {
    txt.replace('&', "&amp;")
        .replace('<', "&lt;")
        .replace('>', "&gt;")
        .replace('"', "&quot;")
}
