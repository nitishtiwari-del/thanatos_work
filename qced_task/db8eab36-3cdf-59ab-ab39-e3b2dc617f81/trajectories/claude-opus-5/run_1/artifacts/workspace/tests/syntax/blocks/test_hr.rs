//! Ported from `tests/test_syntax/blocks/test_hr.py`.

use super::super::support::{check, Case};

// TestHorizontalRules

#[test]
fn case_2_consecutive_hr() {
    check(Case {
        source: "- - -\n- - -",
        expected: "<hr />\n<hr />",
        ..Case::new()
    });
}

#[test]
fn hr_after_emstrong() {
    check(Case {
        source: "***text***\n***",
        expected: "<p><strong><em>text</em></strong></p>\n<hr />",
        ..Case::new()
    });
}

#[test]
fn hr_after_paragraph() {
    check(Case {
        source: "A paragraph followed by an HR with no blank line.\n***",
        expected: "<p>A paragraph followed by an HR with no blank line.</p>\n<hr />",
        ..Case::new()
    });
}

#[test]
fn hr_asterisks() {
    check(Case {
        source: "***",
        expected: "<hr />",
        ..Case::new()
    });
}

#[test]
fn hr_asterisks_1_indent() {
    check(Case {
        source: " ***",
        expected: "<hr />",
        ..Case::new()
    });
}

#[test]
fn hr_asterisks_2_indent() {
    check(Case {
        source: "  ***",
        expected: "<hr />",
        ..Case::new()
    });
}

#[test]
fn hr_asterisks_3_indent() {
    check(Case {
        source: "   ***",
        expected: "<hr />",
        ..Case::new()
    });
}

#[test]
fn hr_asterisks_long() {
    check(Case {
        source: "*******",
        expected: "<hr />",
        ..Case::new()
    });
}

#[test]
fn hr_asterisks_spaces() {
    check(Case {
        source: "* * *",
        expected: "<hr />",
        ..Case::new()
    });
}

#[test]
fn hr_asterisks_spaces_1_indent() {
    check(Case {
        source: " * * *",
        expected: "<hr />",
        ..Case::new()
    });
}

#[test]
fn hr_asterisks_spaces_2_indent() {
    check(Case {
        source: "  * * *",
        expected: "<hr />",
        ..Case::new()
    });
}

#[test]
fn hr_asterisks_spaces_3_indent() {
    check(Case {
        source: "   * * *",
        expected: "<hr />",
        ..Case::new()
    });
}

#[test]
fn hr_asterisks_spaces_long() {
    check(Case {
        source: "* * * * * * *",
        expected: "<hr />",
        ..Case::new()
    });
}

#[test]
fn hr_asterisks_spaces_trailing_space() {
    check(Case {
        source: "* * * ",
        expected: "<hr />",
        ..Case::new()
    });
}

#[test]
fn hr_asterisks_trailing_space() {
    check(Case {
        source: "*** ",
        expected: "<hr />",
        ..Case::new()
    });
}

#[test]
fn hr_before_paragraph() {
    check(Case {
        source: "***\nAn HR followed by a paragraph with no blank line.",
        expected: "<hr />\n<p>An HR followed by a paragraph with no blank line.</p>",
        ..Case::new()
    });
}

#[test]
fn hr_hyphens() {
    check(Case {
        source: "---",
        expected: "<hr />",
        ..Case::new()
    });
}

#[test]
fn hr_hyphens_1_indent() {
    check(Case {
        source: " ---",
        expected: "<hr />",
        ..Case::new()
    });
}

#[test]
fn hr_hyphens_2_indent() {
    check(Case {
        source: "  ---",
        expected: "<hr />",
        ..Case::new()
    });
}

#[test]
fn hr_hyphens_3_indent() {
    check(Case {
        source: "   ---",
        expected: "<hr />",
        ..Case::new()
    });
}

#[test]
fn hr_hyphens_long() {
    check(Case {
        source: "-------",
        expected: "<hr />",
        ..Case::new()
    });
}

#[test]
fn hr_hyphens_spaces() {
    check(Case {
        source: "- - -",
        expected: "<hr />",
        ..Case::new()
    });
}

#[test]
fn hr_hyphens_spaces_1_indent() {
    check(Case {
        source: " - - -",
        expected: "<hr />",
        ..Case::new()
    });
}

#[test]
fn hr_hyphens_spaces_2_indent() {
    check(Case {
        source: "  - - -",
        expected: "<hr />",
        ..Case::new()
    });
}

#[test]
fn hr_hyphens_spaces_3_indent() {
    check(Case {
        source: "   - - -",
        expected: "<hr />",
        ..Case::new()
    });
}

#[test]
fn hr_hyphens_spaces_long() {
    check(Case {
        source: "- - - - - - -",
        expected: "<hr />",
        ..Case::new()
    });
}

#[test]
fn hr_hyphens_spaces_trailing_space() {
    check(Case {
        source: "- - - ",
        expected: "<hr />",
        ..Case::new()
    });
}

#[test]
fn hr_hyphens_trailing_space() {
    check(Case {
        source: "--- ",
        expected: "<hr />",
        ..Case::new()
    });
}

#[test]
fn hr_underscores() {
    check(Case {
        source: "___",
        expected: "<hr />",
        ..Case::new()
    });
}

#[test]
fn hr_underscores_1_indent() {
    check(Case {
        source: " ___",
        expected: "<hr />",
        ..Case::new()
    });
}

#[test]
fn hr_underscores_2_indent() {
    check(Case {
        source: "  ___",
        expected: "<hr />",
        ..Case::new()
    });
}

#[test]
fn hr_underscores_3_indent() {
    check(Case {
        source: "   ___",
        expected: "<hr />",
        ..Case::new()
    });
}

#[test]
fn hr_underscores_long() {
    check(Case {
        source: "_______",
        expected: "<hr />",
        ..Case::new()
    });
}

#[test]
fn hr_underscores_spaces() {
    check(Case {
        source: "_ _ _",
        expected: "<hr />",
        ..Case::new()
    });
}

#[test]
fn hr_underscores_spaces_1_indent() {
    check(Case {
        source: " _ _ _",
        expected: "<hr />",
        ..Case::new()
    });
}

#[test]
fn hr_underscores_spaces_2_indent() {
    check(Case {
        source: "  _ _ _",
        expected: "<hr />",
        ..Case::new()
    });
}

#[test]
fn hr_underscores_spaces_3_indent() {
    check(Case {
        source: "   _ _ _",
        expected: "<hr />",
        ..Case::new()
    });
}

#[test]
fn hr_underscores_spaces_long() {
    check(Case {
        source: "_ _ _ _ _ _ _",
        expected: "<hr />",
        ..Case::new()
    });
}

#[test]
fn hr_underscores_spaces_trailing_space() {
    check(Case {
        source: "_ _ _ ",
        expected: "<hr />",
        ..Case::new()
    });
}

#[test]
fn hr_underscores_trailing_space() {
    check(Case {
        source: "___ ",
        expected: "<hr />",
        ..Case::new()
    });
}

#[test]
fn not_hr_2_asterisks() {
    check(Case {
        source: "**",
        expected: "<p>**</p>",
        ..Case::new()
    });
}

#[test]
fn not_hr_2_asterisks_spaces() {
    check(Case {
        source: "* *",
        expected: "<ul>\n<li>*</li>\n</ul>",
        ..Case::new()
    });
}

#[test]
fn not_hr_2_hyphens() {
    check(Case {
        source: "--",
        expected: "<p>--</p>",
        ..Case::new()
    });
}

#[test]
fn not_hr_2_hyphens_spaces() {
    check(Case {
        source: "- -",
        expected: "<ul>\n<li>-</li>\n</ul>",
        ..Case::new()
    });
}

#[test]
fn not_hr_2_underscores() {
    check(Case {
        source: "__",
        expected: "<p>__</p>",
        ..Case::new()
    });
}

#[test]
fn not_hr_2_underscores_spaces() {
    check(Case {
        source: "_ _",
        expected: "<p>_ _</p>",
        ..Case::new()
    });
}

#[test]
fn not_hr_end_in_char() {
    check(Case {
        source: "--------------------------------------c",
        expected: "<p>--------------------------------------c</p>",
        ..Case::new()
    });
}
