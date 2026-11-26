//! The `fenced_code` extension: find and extract fenced code blocks.

use crate::core::{Markdown, MarkdownError};
use crate::util::StashedHtml;
use crate::{pytext, serializers};

/// `FencedBlockPreprocessor.run`: match and store fenced code blocks.
#[allow(clippy::too_many_lines)]
pub fn run(md: &mut Markdown, lines: Vec<String>) -> Result<Vec<String>, MarkdownError> {
    let mut text = lines.join("\n");
    let mut index = 0usize;
    loop {
        let Some(caps) = crate::blockprocessors::fenced_block_re()
            .captures_from_pos(&text, index)
            .ok()
            .flatten()
        else {
            break;
        };
        let m_start = caps.get(0).map(|g| g.start()).unwrap_or(0);
        let m_end = caps.get(0).map(|g| g.end()).unwrap_or(0);
        // All offsets are byte offsets from `fancy-regex`, but the original
        // works with character offsets, so convert for slicing.
        let attrs = caps
            .name("attrs")
            .map(|g| g.as_str().to_string())
            .unwrap_or_default();
        let code = caps
            .name("code")
            .map(|g| g.as_str().to_string())
            .unwrap_or_default();

        let mut id = String::new();
        let mut classes: Vec<String> = Vec::new();
        let mut config: Vec<(String, String)> = Vec::new();
        let mut lang: Option<String> = None;
        if !attrs.is_empty() {
            let (parsed, remainder) = crate::preprocessors::get_attrs_and_remainder(&attrs);
            if !remainder.is_empty() {
                // The curly braces do not match, so the syntax is invalid: skip
                // over it to prevent an infinite loop.
                let byte = caps.name("attrs").map(|g| g.end()).unwrap_or(m_end);
                index = byte;
                continue;
            }
            let (parsed_id, parsed_classes, parsed_config) = handle_attrs(&parsed);
            id = parsed_id;
            classes = parsed_classes;
            config = parsed_config;
            if !classes.is_empty() {
                lang = Some(classes.remove(0));
            }
        } else {
            lang = caps.name("lang").map(|g| g.as_str().to_string());
            if let Some(hl_lines) = caps.name("hl_lines") {
                // Support `hl_lines` outside of `attrs` for backward compatibility.
                config.push(("hl_lines".to_string(), hl_lines.as_str().to_string()));
            }
        }

        // `codehilite` is not available, so the code is escaped and wrapped.
        let lang_prefix = md.ext.fenced_lang_prefix.clone();
        let mut id_attr = String::new();
        let mut lang_attr = String::new();
        let mut class_attr = String::new();
        let mut kv_pairs = String::new();
        if let Some(lang) = &lang {
            lang_attr = format!(
                " class=\"{}{}\"",
                lang_prefix,
                serializers::escape_attrib_html(lang)
            );
        }
        if !classes.is_empty() {
            class_attr = format!(
                " class=\"{}\"",
                serializers::escape_attrib_html(&classes.join(" "))
            );
        }
        if !id.is_empty() {
            id_attr = format!(" id=\"{}\"", serializers::escape_attrib_html(&id));
        }
        if md.ext.attr_list_enabled && !config.is_empty() {
            // Only key/value pairs are assigned to the code element, and only
            // when the `attr_list` extension is enabled and `use_pygments` was
            // not set to true.
            for (k, v) in &config {
                if k != "use_pygments" {
                    kv_pairs.push_str(&format!(
                        " {}=\"{}\"",
                        crate::preprocessors::sanitize_name(k),
                        serializers::escape_attrib_html(v)
                    ));
                }
            }
        }
        let code = escape(&code);
        let html = format!(
            "<pre{id_attr}{class_attr}><code{lang_attr}{kv_pairs}>{code}</code></pre>"
        );
        let placeholder = md.html_stash.store(StashedHtml::Text(html));
        let before = text[..m_start].to_string();
        let after = text[m_end..].to_string();
        text = format!("{before}\n{placeholder}\n{after}");
        // Continue after the replaced text in the next iteration.
        let placeholder_len = pytext::py_len(&placeholder);
        let before_len = pytext::py_len(&before);
        index = pytext::byte_index(&text, before_len + 1 + placeholder_len);
    }
    Ok(text.split('\n').map(|s| s.to_string()).collect())
}

/// `handle_attrs`: return `(id, [classes], {configs})`.
fn handle_attrs(attrs: &[(String, String)]) -> (String, Vec<String>, Vec<(String, String)>) {
    let mut id = String::new();
    let mut classes: Vec<String> = Vec::new();
    let mut configs: Vec<(String, String)> = Vec::new();
    let bool_options = ["linenums", "guess_lang", "noclasses", "use_pygments"];
    for (k, v) in attrs {
        if k == "id" {
            id = v.clone();
        } else if k == "." {
            classes.push(v.clone());
        } else if k == "hl_lines" {
            configs.push((k.clone(), v.clone()));
        } else if bool_options.contains(&k.as_str()) {
            // The options are parsed as booleans, with errors ignored.
            let value = match v.to_lowercase().as_str() {
                "true" | "yes" | "y" | "on" | "1" => "True".to_string(),
                "false" | "no" | "n" | "off" | "0" | "none" => "False".to_string(),
                _ => "None".to_string(),
            };
            configs.push((k.clone(), value));
        } else {
            configs.push((k.clone(), v.clone()));
        }
    }
    (id, classes, configs)
}

/// The basic HTML escaping the original applies to the code block.
fn escape(text: &str) -> String {
    text.replace('&', "&amp;")
        .replace('<', "&lt;")
        .replace('>', "&gt;")
        .replace('"', "&quot;")
}
