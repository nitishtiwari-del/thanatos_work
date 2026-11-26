//! Ported from `tests/test_syntax/inline/test_code.py`.

use super::super::support::{check, Case};

// TestCode

#[test]
fn code_comments() {
    check(Case {
        source: "Some code `<!--` that is not HTML `-->` in a paragraph.\n\nSome code `<!--`\nthat is not HTML `-->`\nin a paragraph.",
        expected: "<p>Some code <code>&lt;!--</code> that is not HTML <code>--&gt;</code> in a paragraph.</p>\n<p>Some code <code>&lt;!--</code>\nthat is not HTML <code>--&gt;</code>\nin a paragraph.</p>",
        ..Case::new()
    });
}

#[test]
fn code_html() {
    check(Case {
        source: "<p>html</p>\n\nParagraph with code: `<p>test</p>`.",
        expected:
            "<p>html</p>\n\n<p>Paragraph with code: <code>&lt;p&gt;test&lt;/p&gt;</code>.</p>",
        ..Case::new()
    });
}

#[test]
fn noname_tag() {
    check(Case {
        source: "`</>`",
        expected: "<p><code>&lt;/&gt;</code></p>",
        ..Case::new()
    });
}
