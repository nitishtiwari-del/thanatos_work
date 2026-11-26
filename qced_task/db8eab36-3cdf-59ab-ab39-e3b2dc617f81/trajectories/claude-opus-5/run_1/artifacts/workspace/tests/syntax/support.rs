//! Helpers for the ported syntax tests.
//!
//! `markdown.test_tools.TestCase.assertMarkdownRenders` builds a parser from
//! the keyword arguments, converts the source and compares the output, then
//! compares the named attributes of the parser against their expected values.

use markdown::core::Options;
use markdown::extensions::toc::TocToken;
use markdown::json;
use markdown::Md;

/// One rendering case.
pub struct Case<'a> {
    pub source: &'a str,
    pub expected: &'a str,
    /// Extensions to load, by entry point name.
    pub extensions: &'a [&'a str],
    /// Extension configuration as a JSON object.
    pub configs: &'a str,
    /// Expected value of the `toc` attribute.
    pub toc: Option<&'a str>,
    /// Expected value of the `toc_tokens` attribute, one line per token.
    pub toc_tokens: Option<&'a str>,
    /// Expected value of the `references` attribute, one line per reference.
    pub references: Option<&'a str>,
}

impl Case<'_> {
    /// A case with no extensions and nothing but the output to check.
    pub const fn new() -> Case<'static> {
        Case {
            source: "",
            expected: "",
            extensions: &[],
            configs: "",
            toc: None,
            toc_tokens: None,
            references: None,
        }
    }
}

/// Convert the source and compare the output and the checked attributes.
pub fn check(case: Case<'_>) {
    let mut options = Options {
        extensions: case.extensions.iter().map(|e| (*e).to_string()).collect(),
        ..Options::default()
    };
    if !case.configs.is_empty() {
        let value = json::parse(case.configs).expect("the generated configuration is valid JSON");
        options.extension_configs = value
            .to_map()
            .expect("the generated configuration is an object");
    }
    let mut md = Md::new_with(&options).expect("the parser builds");
    let output = md.convert(case.source).expect("the conversion succeeds");
    assert_eq!(output, case.expected, "source: {:?}", case.source);

    if let Some(expected) = case.toc {
        assert_eq!(md.ext.toc.toc, expected, "toc for {:?}", case.source);
    }
    if let Some(expected) = case.toc_tokens {
        assert_eq!(
            render_tokens(&md.ext.toc.toc_tokens, 0).join("\n"),
            expected,
            "toc_tokens for {:?}",
            case.source
        );
    }
    if let Some(expected) = case.references {
        let mut lines: Vec<String> = md
            .references
            .iter()
            .map(|(k, (url, title))| {
                format!("{k} -> {url} | {}", title.clone().unwrap_or_default())
            })
            .collect();
        lines.sort();
        assert_eq!(
            lines.join("\n"),
            expected,
            "references for {:?}",
            case.source
        );
    }
}

fn render_tokens(tokens: &[TocToken], depth: usize) -> Vec<String> {
    let mut lines = Vec::new();
    for t in tokens {
        lines.push(format!(
            "{}level={} id={} name={} html={} label={}",
            "  ".repeat(depth),
            t.level,
            t.id,
            t.name,
            t.html,
            t.data_toc_label
        ));
        lines.extend(render_tokens(&t.children, depth + 1));
    }
    lines
}
