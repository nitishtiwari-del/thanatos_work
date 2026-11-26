//! Ported from `tests/test_syntax/inline/test_raw_html.py`.

use super::super::support::{check, Case};

// TestRawHtml

#[test]
fn angle_brackets_in_attributes() {
    check(Case {
        source: "<span data-tip-txt=\"<kbd>Ctrl</kbd>\">Anything</span>",
        expected: "<p><span data-tip-txt=\"<kbd>Ctrl</kbd>\">Anything</span></p>",
        ..Case::new()
    });
}

#[test]
fn inline_html_angle_brackets() {
    check(Case {
        source: "<span>e<c</span>",
        expected: "<p><span>e&lt;c</span></p>",
        ..Case::new()
    });
    check(Case {
        source: "<span>e>c</span>",
        expected: "<p><span>e&gt;c</span></p>",
        ..Case::new()
    });
    check(Case {
        source: "<span>e < c</span>",
        expected: "<p><span>e &lt; c</span></p>",
        ..Case::new()
    });
    check(Case {
        source: "<span>e > c</span>",
        expected: "<p><span>e &gt; c</span></p>",
        ..Case::new()
    });
}

#[test]
fn inline_html_backslashes() {
    check(Case {
        source: "<img src=\"..\\..\\foo.png\">",
        expected: "<p><img src=\"..\\..\\foo.png\"></p>",
        ..Case::new()
    });
}

#[test]
fn markdown_nested_in_inline_comment() {
    check(Case {
        source: "Example: <!-- [**Bold link**](http://example.com) -->",
        expected:
            "<p>Example: <!-- <a href=\"http://example.com\"><strong>Bold link</strong></a> --></p>",
        ..Case::new()
    });
}

#[test]
fn noname_tag() {
    check(Case {
        source: "<span></></span>",
        expected: "<p><span>&lt;/&gt;</span></p>",
        ..Case::new()
    });
}
