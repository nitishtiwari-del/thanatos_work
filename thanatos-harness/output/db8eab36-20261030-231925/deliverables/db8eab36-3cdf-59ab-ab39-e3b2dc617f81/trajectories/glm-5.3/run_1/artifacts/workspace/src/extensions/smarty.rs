//! The `smarty` extension: educate quotes, dashes and ellipses.

use crate::core::Markdown;
use crate::inlinepatterns::{InlinePattern, PatternKind, SubstitutePart};

/// The default substitutions.
pub fn default_substitutions() -> Vec<(String, String)> {
    vec![
        ("mdash".to_string(), "&mdash;".to_string()),
        ("ndash".to_string(), "&ndash;".to_string()),
        ("ellipsis".to_string(), "&hellip;".to_string()),
        ("left-angle-quote".to_string(), "&laquo;".to_string()),
        ("right-angle-quote".to_string(), "&raquo;".to_string()),
        ("left-single-quote".to_string(), "&lsquo;".to_string()),
        ("right-single-quote".to_string(), "&rsquo;".to_string()),
        ("left-double-quote".to_string(), "&ldquo;".to_string()),
        ("right-double-quote".to_string(), "&rdquo;".to_string()),
    ]
}

/// Register the patterns this extension needs.
///
/// The quote patterns are registered in a series, each with a descending
/// priority, exactly as the original does.
#[allow(clippy::too_many_lines)]
pub fn extend_markdown(md: &mut Markdown) {
    let sub = |key: &str| -> String {
        md.ext
            .smarty_substitutions
            .iter()
            .find(|(k, _)| k == key)
            .map(|(_, v)| v.clone())
            .unwrap_or_default()
    };
    let pattern = |re: String, replace: Vec<SubstitutePart>| -> InlinePattern {
        InlinePattern {
            kind: PatternKind::SubstituteText,
            re: crate::pytext::py_compile(&re),
            ancestor_excludes: Vec::new(),
            tag: String::new(),
            substitute: replace,
        }
    };
    let text = |key: &str| -> Vec<SubstitutePart> {
        vec![SubstitutePart::Text(sub(key))]
    };
    let group = |index: usize, key: &str| -> Vec<SubstitutePart> {
        vec![
            SubstitutePart::Group(index),
            SubstitutePart::Text(sub(key)),
        ]
    };
    let sequence = |keys: [&str; 2]| -> Vec<SubstitutePart> {
        vec![
            SubstitutePart::Text(sub(keys[0])),
            SubstitutePart::Text(sub(keys[1])),
        ]
    };

    if md.ext.smarty_ellipses {
        md.smarty_patterns.register(
            pattern(r"(?<!\.)\.{3}(?!\.)".to_string(), text("ellipsis")),
            "smarty-ellipses",
            10.0,
        );
    }
    if md.ext.smarty_quotes {
        // The character classes the quote patterns recognize.
        let punct = r##"[!"#$%'()*+,-./:;<=>?@\[\\\]^_`{|}~]"##;
        let close = r"[^\ \t\r\n\[\{\(\-\u{0002}\u{0003}]";
        let opening = r#"(?:(\s)|&nbsp;|--|–|—|&[mn]dash;|&#8211;|&#8212;)"#;

        // The patterns are registered in order, each with a descending
        // priority, exactly as the original does.
        let mut quotes: Vec<(String, Vec<SubstitutePart>)> = Vec::new();
        // Special case if the very first character is a quote followed by
        // punctuation at a non-word-break: close the quotes by brute force.
        quotes.push((format!(r"^'(?={punct}\B)"), text("right-single-quote")));
        quotes.push((
            format!(r#"^"(?={punct}\B)"#),
            text("right-double-quote"),
        ));
        // Special case for double sets of quotes, e.g.:
        // <p>He said, "'Quoted' words in a larger quote."</p>
        quotes.push((
            r#""'(?=\w)"#.to_string(),
            sequence(["left-double-quote", "left-single-quote"]),
        ));
        quotes.push((
            r#"'\"(?=\w)"#.to_string(),
            sequence(["left-single-quote", "left-double-quote"]),
        ));
        quotes.push((
            format!(r#"(?<={close})'"#),
            sequence(["right-single-quote", "right-double-quote"]),
        ));
        quotes.push((
            format!(r#"(?<={close})"'"#),
            sequence(["right-double-quote", "right-single-quote"]),
        ));
        // Special case for decade abbreviations (the '80s).
        quotes.push((r"(?<!\w)'(?=\d{2}s)".to_string(), text("right-single-quote")));
        // Get most opening double quotes.
        quotes.push((format!(r#"{opening}"(?=\w)"#), group(1, "left-double-quote")));
        // Double closing quotes.
        quotes.push((r#""(?=\s)"#.to_string(), text("right-double-quote")));
        quotes.push((format!(r#"(?<={close})""#), text("right-double-quote")));
        // Get most opening single quotes.
        quotes.push((format!(r"{opening}'(?=\w)"), group(1, "left-single-quote")));
        // Single closing quotes.
        quotes.push((
            format!(r"(?<={close})'(?!\s|s\b|\d)"),
            text("right-single-quote"),
        ));
        quotes.push((
            r"'(\s|s\b)".to_string(),
            vec![
                SubstitutePart::Text(sub("right-single-quote")),
                SubstitutePart::Group(1),
            ],
        ));
        // All remaining quotes should be opening ones.
        quotes.push((r"'".to_string(), text("left-single-quote")));
        quotes.push((r#"""#.to_string(), text("left-double-quote")));

        for (index, (re, replace)) in quotes.into_iter().enumerate() {
            md.smarty_patterns.register(
                pattern(re, replace),
                &format!("smarty-quotes-{index}"),
                30.0 - index as f64,
            );
        }
    }
    if md.ext.smarty_angled_quotes {
        md.smarty_patterns.register(
            pattern(r"\<\<".to_string(), text("left-angle-quote")),
            "smarty-left-angle-quotes",
            40.0,
        );
        // Override the HTML pattern so that it does not process tags with
        // duplicate closing quotes. This one does go into the main registry.
        md.inlinepatterns.register(
            InlinePattern {
                kind: PatternKind::Html,
                re: crate::pytext::py_compile_s(&format!(
                    "{}{}",
                    crate::inlinepatterns::HTML_RE,
                    r"(?!\>)"
                )),
                ancestor_excludes: Vec::new(),
                tag: String::new(),
                substitute: Vec::new(),
            },
            "html",
            90.0,
        );
    }
    if md.ext.smarty_dashes {
        md.smarty_patterns.register(
            pattern(r"(?<!-)---(?!-)".to_string(), text("mdash")),
            "smarty-em-dashes",
            50.0,
        );
        md.smarty_patterns.register(
            pattern(r"(?<!-)--(?!-)".to_string(), text("ndash")),
            "smarty-en-dashes",
            45.0,
        );
    }
    // The inline processor which applies these patterns is separate from the
    // standard inline processor, holding only these patterns.
    md.treeprocessors
        .register(crate::treeprocessors::TreeKind::SmartyInline, "smarty", 6.0);
}
