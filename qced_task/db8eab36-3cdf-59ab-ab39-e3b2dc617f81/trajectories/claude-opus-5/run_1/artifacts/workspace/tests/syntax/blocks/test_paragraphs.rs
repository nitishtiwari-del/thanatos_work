//! Ported from `tests/test_syntax/blocks/test_paragraphs.py`.

use super::super::support::{check, Case};

// TestParagraphBlocks

#[test]
fn case_2_paragraphs_long_line() {
    check(Case {
        source: "A very long long long long long long long long long long long long long long long long long long long long long long long long long long long long long long long long paragraph on 1 line.\n\nA new long long long long long long long long long long long long long long long long paragraph on 1 line.",
        expected: "<p>A very long long long long long long long long long long long long long long long long long long long long long long long long long long long long long long long long paragraph on 1 line.</p>\n<p>A new long long long long long long long long long long long long long long long long paragraph on 1 line.</p>",
        ..Case::new()
    });
}

#[test]
fn blank_line_before_paragraph() {
    check(Case {
        source: "\nA paragraph preceded by a blank line.",
        expected: "<p>A paragraph preceded by a blank line.</p>",
        ..Case::new()
    });
}

#[test]
fn consecutive_multiline_paragraphs() {
    check(Case {
        source: "Paragraph 1, line 1.\nParagraph 1, line 2.\n\nParagraph 2, line 1.\nParagraph 2, line 2.",
        expected: "<p>Paragraph 1, line 1.\nParagraph 1, line 2.</p>\n<p>Paragraph 2, line 1.\nParagraph 2, line 2.</p>",
        ..Case::new()
    });
}

#[test]
fn consecutive_paragraphs() {
    check(Case {
        source: "Paragraph 1.\n\nParagraph 2.",
        expected: "<p>Paragraph 1.</p>\n<p>Paragraph 2.</p>",
        ..Case::new()
    });
}

#[test]
fn consecutive_paragraphs_space() {
    check(Case {
        source: "Paragraph followed by a line with a space only.\n\nParagraph after a line with a space only.",
        expected: "<p>Paragraph followed by a line with a space only.</p>\n<p>Paragraph after a line with a space only.</p>",
        ..Case::new()
    });
}

#[test]
fn consecutive_paragraphs_tab() {
    check(Case {
        source: "Paragraph followed by a line with a tab only.\n\nParagraph after a line with a tab only.",
        expected: "<p>Paragraph followed by a line with a tab only.</p>\n<p>Paragraph after a line with a tab only.</p>",
        ..Case::new()
    });
}

#[test]
fn multiline_paragraph() {
    check(Case {
        source: "This is a paragraph\non multiple lines\nwith hard returns.",
        expected: "<p>This is a paragraph\non multiple lines\nwith hard returns.</p>",
        ..Case::new()
    });
}

#[test]
fn paragraph_2_leading_spaces() {
    check(Case {
        source: "  A paragraph with 2 leading spaces.",
        expected: "<p>A paragraph with 2 leading spaces.</p>",
        ..Case::new()
    });
}

#[test]
fn paragraph_3_leading_spaces() {
    check(Case {
        source: "   A paragraph with 3 leading spaces.",
        expected: "<p>A paragraph with 3 leading spaces.</p>",
        ..Case::new()
    });
}

#[test]
fn paragraph_leading_space() {
    check(Case {
        source: " A paragraph with 1 leading space.",
        expected: "<p>A paragraph with 1 leading space.</p>",
        ..Case::new()
    });
}

#[test]
fn paragraph_long_line() {
    check(Case {
        source: "A very long long long long long long long long long long long long long long long long long long long long long long long long long long long long long long long long paragraph on 1 line.",
        expected: "<p>A very long long long long long long long long long long long long long long long long long long long long long long long long long long long long long long long long paragraph on 1 line.</p>",
        ..Case::new()
    });
}

#[test]
fn paragraph_trailing_leading_space() {
    check(Case {
        source: " A paragraph with 1 trailing and 1 leading space. ",
        expected: "<p>A paragraph with 1 trailing and 1 leading space. </p>",
        ..Case::new()
    });
}

#[test]
fn paragraph_trailing_tab() {
    check(Case {
        source: "A paragraph with 1 trailing tab.\t",
        expected: "<p>A paragraph with 1 trailing tab.    </p>",
        ..Case::new()
    });
}

#[test]
fn paragraphs_c_r() {
    check(Case {
        source: "Paragraph 1, line 1.\rParagraph 1, line 2.\r\rParagraph 2, line 1.\rParagraph 2, line 2.\r",
        expected: "<p>Paragraph 1, line 1.\nParagraph 1, line 2.</p>\n<p>Paragraph 2, line 1.\nParagraph 2, line 2.</p>",
        ..Case::new()
    });
}

#[test]
fn paragraphs_c_r_l_f() {
    check(Case {
        source: "Paragraph 1, line 1.\r\nParagraph 1, line 2.\r\n\r\nParagraph 2, line 1.\r\nParagraph 2, line 2.\r\n",
        expected: "<p>Paragraph 1, line 1.\nParagraph 1, line 2.</p>\n<p>Paragraph 2, line 1.\nParagraph 2, line 2.</p>",
        ..Case::new()
    });
}

#[test]
fn paragraphs_l_f() {
    check(Case {
        source: "Paragraph 1, line 1.\nParagraph 1, line 2.\n\nParagraph 2, line 1.\nParagraph 2, line 2.\n",
        expected: "<p>Paragraph 1, line 1.\nParagraph 1, line 2.</p>\n<p>Paragraph 2, line 1.\nParagraph 2, line 2.</p>",
        ..Case::new()
    });
}

#[test]
fn paragraphs_no_list() {
    check(Case {
        source: "Paragraph:\n* no list\n\nParagraph\n * no list\n\nParagraph:\n  * no list\n\nParagraph:\n   * no list",
        expected: "<p>Paragraph:\n* no list</p>\n<p>Paragraph\n * no list</p>\n<p>Paragraph:\n  * no list</p>\n<p>Paragraph:\n   * no list</p>",
        ..Case::new()
    });
}

#[test]
fn simple_paragraph() {
    check(Case {
        source: "A simple paragraph.",
        expected: "<p>A simple paragraph.</p>",
        ..Case::new()
    });
}
