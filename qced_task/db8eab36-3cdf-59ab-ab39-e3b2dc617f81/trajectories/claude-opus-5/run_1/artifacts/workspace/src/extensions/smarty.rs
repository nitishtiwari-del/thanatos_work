// Smarty extension for Python-Markdown
// ====================================
//
// Author: 2013, Dmitry Shachnev <mitya57@gmail.com>
//
// All changes Copyright 2013-2014 The Python Markdown Project
//
// SmartyPants license:
//
//    Copyright (c) 2003 John Gruber <https://daringfireball.net/>
//    All rights reserved.
//
//    Redistribution and use in source and binary forms, with or without
//    modification, are permitted provided that the following conditions are
//    met:
//
//    *  Redistributions of source code must retain the above copyright
//       notice, this list of conditions and the following disclaimer.
//
//    *  Redistributions in binary form must reproduce the above copyright
//       notice, this list of conditions and the following disclaimer in
//       the documentation and/or other materials provided with the
//       distribution.
//
//    *  Neither the name "SmartyPants" nor the names of its contributors
//       may be used to endorse or promote products derived from this
//       software without specific prior written permission.
//
//    This software is provided by the copyright holders and contributors "as
//    is" and any express or implied warranties, including, but not limited
//    to, the implied warranties of merchantability and fitness for a
//    particular purpose are disclaimed. In no event shall the copyright
//    owner or contributors be liable for any direct, indirect, incidental,
//    special, exemplary, or consequential damages (including, but not
//    limited to, procurement of substitute goods or services; loss of use,
//    data, or profits; or business interruption) however caused and on any
//    theory of liability, whether in contract, strict liability, or tort
//    (including negligence or otherwise) arising in any way out of the use
//    of this software, even if advised of the possibility of such damage.
//
// `smartypants.py` license:
//
//    `smartypants.py` is a derivative work of SmartyPants.
//    Copyright (c) 2004, 2007 Chad Miller <http://web.chad.org/>
//
//    Redistribution and use in source and binary forms, with or without
//    modification, are permitted provided that the following conditions are
//    met:
//
//    *  Redistributions of source code must retain the above copyright
//       notice, this list of conditions and the following disclaimer.
//
//    *  Redistributions in binary form must reproduce the above copyright
//       notice, this list of conditions and the following disclaimer in
//       the documentation and/or other materials provided with the
//       distribution.
//
//    This software is provided by the copyright holders and contributors "as
//    is" and any express or implied warranties, including, but not limited
//    to, the implied warranties of merchantability and fitness for a
//    particular purpose are disclaimed. In no event shall the copyright
//    owner or contributors be liable for any direct, indirect, incidental,
//    special, exemplary, or consequential damages (including, but not
//    limited to, procurement of substitute goods or services; loss of use,
//    data, or profits; or business interruption) however caused and on any
//    theory of liability, whether in contract, strict liability, or tort
//    (including negligence or otherwise) arising in any way out of the use
//    of this software, even if advised of the possibility of such damage.

//! Conversion of ASCII dashes, quotes and ellipses to HTML entities.
//!
//! Mirrors `markdown.extensions.smarty`. The substitutions run in a second,
//! separate inline pass with their own pattern registry.

use std::rc::Rc;

use crate::core::{Error, Md};
use crate::extensions::{config_bool, entries, unknown_key, Config};
use crate::inlinepatterns::{self, Handled, InlinePattern, Node};
use crate::pyre::{self, Pattern, S};
use crate::treeprocessors::TreeProc;
use crate::util::Registry;

/// One replacement of a matched span.
///
/// A number stands for a capture group of the pattern, text for a string that
/// gets stashed as raw HTML.
#[derive(Clone, Debug)]
pub enum Part {
    Group(usize),
    Text(String),
}

/// The pattern of a substitution and what it is replaced with.
#[derive(Clone, Debug)]
pub struct Substitution {
    pub parts: Vec<Part>,
}

/// Options of the extension.
#[derive(Clone, Debug)]
pub struct SmartyConfig {
    pub smart_quotes: bool,
    pub smart_angled_quotes: bool,
    pub smart_dashes: bool,
    pub smart_ellipses: bool,
    pub substitutions: Vec<(String, String)>,
}

impl Default for SmartyConfig {
    fn default() -> SmartyConfig {
        SmartyConfig {
            smart_quotes: true,
            smart_angled_quotes: false,
            smart_dashes: true,
            smart_ellipses: true,
            substitutions: Vec::new(),
        }
    }
}

impl SmartyConfig {
    /// Build the configuration from a JSON value.
    pub fn build(config: Option<&Config>) -> Result<SmartyConfig, Error> {
        let mut out = SmartyConfig::default();
        for (key, value) in entries(config)? {
            match key.as_str() {
                "smart_quotes" => out.smart_quotes = config_bool(&value)?,
                "smart_angled_quotes" => out.smart_angled_quotes = config_bool(&value)?,
                "smart_dashes" => out.smart_dashes = config_bool(&value)?,
                "smart_ellipses" => out.smart_ellipses = config_bool(&value)?,
                "substitutions" => {
                    out.substitutions = entries(Some(&value))?
                        .into_iter()
                        .map(|(k, v)| (k, v.to_python_str()))
                        .collect()
                }
                other => return Err(unknown_key(other)),
            }
        }
        Ok(out)
    }

    /// The replacement text of a named substitution.
    fn get(&self, key: &str) -> String {
        if let Some((_, v)) = self.substitutions.iter().find(|(k, _)| k == key) {
            return v.clone();
        }
        default_substitution(key).to_string()
    }
}

fn default_substitution(key: &str) -> &'static str {
    match key {
        "mdash" => "&mdash;",
        "ndash" => "&ndash;",
        "ellipsis" => "&hellip;",
        "left-angle-quote" => "&laquo;",
        "right-angle-quote" => "&raquo;",
        "left-single-quote" => "&lsquo;",
        "right-single-quote" => "&rsquo;",
        "left-double-quote" => "&ldquo;",
        "right-double-quote" => "&rdquo;",
        _ => "",
    }
}

/// The pattern registry of a loaded `smarty` extension.
#[derive(Clone, Debug, Default)]
pub struct SmartyState {
    pub patterns: Registry<InlinePattern>,
}

/// The patterns of the extension's own inline pass.
pub fn patterns(md: &Md) -> Rc<Vec<InlinePattern>> {
    Rc::new(
        md.ext
            .smarty
            .as_ref()
            .map(|s| s.patterns.sorted())
            .unwrap_or_default(),
    )
}

/// Characters the quote patterns treat as punctuation.
const PUNCT_CLASS: &str = r##"[!"#\$\%'()*+,-.\/:;<=>?\@\[\\\]\^_`{|}~]"##;
/// Characters a closing quote may follow.
const CLOSE_CLASS: &str = r"[^\ \t\r\n\[\{\(\-\u{2}\u{3}]";

/// Whitespace, entity or dash a quote may open after.
fn opening_quotes_base() -> String {
    format!(
        concat!(
            r"([{S}]",                 // a whitespace char
            r"|&nbsp;",                // or a non-breaking space entity
            r"|--",                    // or dashes
            r"|\u{{2013}}|\u{{2014}}", // or Unicode en and em dashes
            r"|&[mn]dash;",            // or named dash entities
            r"|&#8211;|&#8212;",       // or decimal entities
            r")"
        ),
        S = S
    )
}

fn register(md: &mut Md, pattern: &str, parts: Vec<Part>, name: &str, priority: f64) {
    let entry = InlinePattern::SubstituteText(
        Rc::new(Pattern::new(pattern)),
        Rc::new(Substitution { parts }),
    );
    if let Some(state) = &mut md.ext.smarty {
        state.patterns.register(entry, name, priority);
    }
}

fn educate_dashes(md: &mut Md, config: &SmartyConfig) {
    let mdash = config.get("mdash");
    let ndash = config.get("ndash");
    register(
        md,
        r"(?<!-)---(?!-)",
        vec![Part::Text(mdash)],
        "smarty-em-dashes",
        50.0,
    );
    register(
        md,
        r"(?<!-)--(?!-)",
        vec![Part::Text(ndash)],
        "smarty-en-dashes",
        45.0,
    );
}

fn educate_ellipses(md: &mut Md, config: &SmartyConfig) {
    let ellipsis = config.get("ellipsis");
    register(
        md,
        r"(?<!\.)\.{3}(?!\.)",
        vec![Part::Text(ellipsis)],
        "smarty-ellipses",
        10.0,
    );
}

fn educate_angled_quotes(md: &mut Md, config: &SmartyConfig) {
    let laquo = config.get("left-angle-quote");
    let raquo = config.get("right-angle-quote");
    register(
        md,
        "<<",
        vec![Part::Text(laquo)],
        "smarty-left-angle-quotes",
        40.0,
    );
    register(
        md,
        ">>",
        vec![Part::Text(raquo)],
        "smarty-right-angle-quotes",
        35.0,
    );
}

fn educate_quotes(md: &mut Md, config: &SmartyConfig) {
    let lsquo = config.get("left-single-quote");
    let rsquo = config.get("right-single-quote");
    let ldquo = config.get("left-double-quote");
    let rdquo = config.get("right-double-quote");
    let base = opening_quotes_base();
    let patterns: Vec<(String, Vec<Part>)> = vec![
        // The very first character is a quote followed by punctuation at a
        // non-word-break, so close the quotes by brute force.
        (
            format!(r"^'(?={PUNCT_CLASS}{})", pyre::NOT_B),
            vec![Part::Text(rsquo.clone())],
        ),
        (
            format!(r#"^"(?={PUNCT_CLASS}{})"#, pyre::NOT_B),
            vec![Part::Text(rdquo.clone())],
        ),
        // Double sets of quotes, as in `He said, "'Quoted' words"`.
        (
            format!(r#""'(?=[{}])"#, crate::pyre::W),
            vec![Part::Text(format!("{ldquo}{lsquo}"))],
        ),
        (
            format!(r#"'"(?=[{}])"#, crate::pyre::W),
            vec![Part::Text(format!("{lsquo}{ldquo}"))],
        ),
        (
            format!(r#"(?<={CLOSE_CLASS})'""#),
            vec![Part::Text(format!("{rsquo}{rdquo}"))],
        ),
        (
            format!(r#"(?<={CLOSE_CLASS})"'"#),
            vec![Part::Text(format!("{rdquo}{rsquo}"))],
        ),
        // Decade abbreviations such as `the '80s`.
        (
            format!(r"(?<![{}])'(?=\d{{2}}s)", crate::pyre::W),
            vec![Part::Text(rsquo.clone())],
        ),
        // Most opening single quotes.
        (
            format!(r"{base}'(?=[{}])", crate::pyre::W),
            vec![Part::Group(1), Part::Text(lsquo.clone())],
        ),
        // Single closing quotes.
        (
            format!(r"(?<={CLOSE_CLASS})'(?![{S}]|s{B}|\d)", S = S, B = pyre::B),
            vec![Part::Text(rsquo.clone())],
        ),
        (
            format!(r"'([{S}]|s{B})", S = S, B = pyre::B),
            vec![Part::Text(rsquo.clone()), Part::Group(1)],
        ),
        // All remaining single quotes are opening ones.
        ("'".to_string(), vec![Part::Text(lsquo)]),
        // Most opening double quotes.
        (
            format!(r#"{base}"(?=[{}])"#, crate::pyre::W),
            vec![Part::Group(1), Part::Text(ldquo.clone())],
        ),
        // Double closing quotes.
        (
            format!(r#""(?=[{S}])"#, S = S),
            vec![Part::Text(rdquo.clone())],
        ),
        (format!(r#"(?<={CLOSE_CLASS})""#), vec![Part::Text(rdquo)]),
        // All remaining double quotes are opening ones.
        ("\"".to_string(), vec![Part::Text(ldquo)]),
    ];
    for (ind, (pattern, parts)) in patterns.into_iter().enumerate() {
        register(
            md,
            &pattern,
            parts,
            &format!("smarty-quotes-{ind}"),
            30.0 - ind as f64,
        );
    }
}

/// Register the processors.
pub fn extend(md: &mut Md, config: &SmartyConfig) {
    md.ext.smarty = Some(SmartyState::default());
    if config.smart_ellipses {
        educate_ellipses(md, config);
    }
    if config.smart_quotes {
        educate_quotes(md, config);
    }
    if config.smart_angled_quotes {
        educate_angled_quotes(md, config);
        // Override `HTML_RE` so that tags with duplicate closing quotes are
        // not processed.
        md.inline_patterns.register(
            InlinePattern::Html(Rc::new(Pattern::new(&inlinepatterns::html_strict_re()))),
            "html",
            90.0,
        );
    }
    if config.smart_dashes {
        educate_dashes(md, config);
    }
    md.treeprocessors.register(TreeProc::Smarty, "smarty", 6.0);
    md.escaped_chars.push('"');
    md.escaped_chars.push('\'');
}

/// Replace a match with the configured text, stashing it as raw HTML.
pub fn handle_inline(md: &mut Md, sub: &Substitution, m: &pyre::Match, data: &str) -> Handled {
    let mut result = String::new();
    for part in &sub.parts {
        match part {
            Part::Group(i) => result.push_str(m.group(data, *i).unwrap_or("")),
            Part::Text(text) => result.push_str(&md.stash.store_text(text.clone())),
        }
    }
    Handled::Node(Node::Text(result), m.start(), m.end())
}
