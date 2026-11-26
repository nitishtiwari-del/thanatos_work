//! Ported from `tests/test_syntax/extensions/test_abbr.py`.

use super::super::support::{check, Case};

// TestAbbr

#[test]
fn abbr_bracket() {
    check(Case {
        source: "ABBR]abbr\n\n*[ABBR]abbr]: Abbreviation",
        expected: "<p><abbr title=\"Abbreviation\">ABBR]abbr</abbr></p>",
        extensions: &["abbr"],
        ..Case::new()
    });
}

#[test]
fn abbr_carrot() {
    check(Case {
        source: "ABBR^abbr\n\n*[ABBR^abbr]: Abbreviation",
        expected: "<p><abbr title=\"Abbreviation\">ABBR^abbr</abbr></p>",
        extensions: &["abbr"],
        ..Case::new()
    });
}

#[test]
fn abbr_clear() {
    check(Case {
        source: "*[abbr]: Abbreviation Definition\n*[ABBR]: Abbreviation Definition\n\nabbr ABBR\n\n*[abbr]: \"\"\n*[ABBR]: ''",
        expected: "<p>abbr ABBR</p>",
        extensions: &["abbr"],
        ..Case::new()
    });
}

#[test]
fn abbr_double_quoted() {
    check(Case {
        source: "ABBR\n\n*[ABBR]: \"Abbreviation\"",
        expected: "<p><abbr title=\"&quot;Abbreviation&quot;\">ABBR</abbr></p>",
        extensions: &["abbr"],
        ..Case::new()
    });
}

#[test]
fn abbr_empty() {
    check(Case {
        source: "*[abbr]:\nAbbreviation Definition\n\nabbr\n\n*[]: Empty\n\n*[ ]: Empty\n\n*[abbr]:\n\n*[ABBR]:\n\nTesting document text.",
        expected: "<p><abbr title=\"Abbreviation Definition\">abbr</abbr></p>\n<p>*[]: Empty</p>\n<p>*[ ]: Empty</p>\n<p>*[<abbr title=\"Abbreviation Definition\">abbr</abbr>]:</p>\n<p>*[ABBR]:</p>\n<p>Testing document text.</p>",
        extensions: &["abbr"],
        ..Case::new()
    });
}

#[test]
fn abbr_extra_space() {
    check(Case {
        source: "ABBR\n\n*[ABBR] :      Abbreviation",
        expected: "<p><abbr title=\"Abbreviation\">ABBR</abbr></p>",
        extensions: &["abbr"],
        ..Case::new()
    });
}

#[test]
fn abbr_glossary() {
    check(Case {
        source: "ABBR\nabbr\n\nHTML\nW3C",
        expected: "<p><abbr title=\"Abbreviation\">ABBR</abbr>\n<abbr title=\"Abbreviation\">abbr</abbr></p>\n<p><abbr title=\"Hyper Text Markup Language\">HTML</abbr>\n<abbr title=\"World Wide Web Consortium\">W3C</abbr></p>",
        extensions: &["abbr"],
        configs: "{\"abbr\": {\"glossary\": {\"ABBR\": \"Abbreviation\", \"abbr\": \"Abbreviation\", \"HTML\": \"Hyper Text Markup Language\", \"W3C\": \"World Wide Web Consortium\"}}}",
        ..Case::new()
    });
}

#[test]
fn abbr_glossary_override() {
    check(Case {
        source: "HTML\nW3C\n\n*[HTML]: ''\n*[W3C]: Something Else",
        expected: "<p>HTML\n<abbr title=\"Something Else\">W3C</abbr></p>",
        extensions: &["abbr"],
        configs: "{\"abbr\": {\"glossary\": {\"HTML\": \"Hyper Text Markup Language\", \"W3C\": \"World Wide Web Consortium\"}}}",
        ..Case::new()
    });
}

#[test]
fn abbr_hyphen() {
    check(Case {
        source: "ABBR-abbr\n\n*[ABBR-abbr]: Abbreviation",
        expected: "<p><abbr title=\"Abbreviation\">ABBR-abbr</abbr></p>",
        extensions: &["abbr"],
        ..Case::new()
    });
}

#[test]
fn abbr_ignore_backslash() {
    check(Case {
        source: "\\\\foo\n\n*[\\\\foo]: Not an abbreviation",
        expected: "<p>\\foo</p>\n<p>*[\\foo]: Not an abbreviation</p>",
        extensions: &["abbr"],
        ..Case::new()
    });
}

#[test]
fn abbr_ignore_unmatched_case() {
    check(Case {
        source: "ABBR abbr\n\n*[ABBR]: Abbreviation",
        expected: "<p><abbr title=\"Abbreviation\">ABBR</abbr> abbr</p>",
        extensions: &["abbr"],
        ..Case::new()
    });
}

#[test]
fn abbr_line_break() {
    check(Case {
        source: "ABBR\n\n*[ABBR]:\n    Abbreviation",
        expected: "<p><abbr title=\"Abbreviation\">ABBR</abbr></p>",
        extensions: &["abbr"],
        ..Case::new()
    });
}

#[test]
fn abbr_lower() {
    check(Case {
        source: "abbr\n\n*[abbr]: Abbreviation",
        expected: "<p><abbr title=\"Abbreviation\">abbr</abbr></p>",
        extensions: &["abbr"],
        ..Case::new()
    });
}

#[test]
fn abbr_multiple_in_tail() {
    check(Case {
        source: "*The* HTML specification\nis maintained by the W3C.\n\n*[HTML]: Hyper Text Markup Language\n*[W3C]:  World Wide Web Consortium",
        expected: "<p><em>The</em> <abbr title=\"Hyper Text Markup Language\">HTML</abbr> specification\nis maintained by the <abbr title=\"World Wide Web Consortium\">W3C</abbr>.</p>",
        extensions: &["abbr"],
        ..Case::new()
    });
}

#[test]
fn abbr_multiple_in_text() {
    check(Case {
        source: "The HTML specification\nis maintained by the W3C.\n\n*[HTML]: Hyper Text Markup Language\n*[W3C]:  World Wide Web Consortium",
        expected: "<p>The <abbr title=\"Hyper Text Markup Language\">HTML</abbr> specification\nis maintained by the <abbr title=\"World Wide Web Consortium\">W3C</abbr>.</p>",
        extensions: &["abbr"],
        ..Case::new()
    });
}

#[test]
fn abbr_multiple_nested() {
    check(Case {
        source: "The *HTML* specification\nis maintained by the *W3C*.\n\n*[HTML]: Hyper Text Markup Language\n*[W3C]:  World Wide Web Consortium",
        expected: "<p>The <em><abbr title=\"Hyper Text Markup Language\">HTML</abbr></em> specification\nis maintained by the <em><abbr title=\"World Wide Web Consortium\">W3C</abbr></em>.</p>",
        extensions: &["abbr"],
        ..Case::new()
    });
}

#[test]
fn abbr_nested() {
    check(Case {
        source: "[ABBR](/foo)\n\n_ABBR_\n\n*[ABBR]: Abbreviation",
        expected: "<p><a href=\"/foo\"><abbr title=\"Abbreviation\">ABBR</abbr></a></p>\n<p><em><abbr title=\"Abbreviation\">ABBR</abbr></em></p>",
        extensions: &["abbr"],
        ..Case::new()
    });
}

#[test]
fn abbr_no_blank_lines() {
    check(Case {
        source: "ABBR\n*[ABBR]: Abbreviation\nABBR",
        expected: "<p><abbr title=\"Abbreviation\">ABBR</abbr></p>\n<p><abbr title=\"Abbreviation\">ABBR</abbr></p>",
        extensions: &["abbr"],
        ..Case::new()
    });
}

#[test]
fn abbr_no_space() {
    check(Case {
        source: "ABBR\n\n*[ABBR]:Abbreviation",
        expected: "<p><abbr title=\"Abbreviation\">ABBR</abbr></p>",
        extensions: &["abbr"],
        ..Case::new()
    });
}

#[test]
fn abbr_override() {
    check(Case {
        source: "ABBR\n\n*[ABBR]: Ignored\n*[ABBR]: The override",
        expected: "<p><abbr title=\"The override\">ABBR</abbr></p>",
        extensions: &["abbr"],
        ..Case::new()
    });
}

#[test]
fn abbr_override_not_in_glossary() {
    check(Case {
        source: "HTML\nW3C\n\n*[HTML]: ''",
        expected: "<p>HTML\n<abbr title=\"World Wide Web Consortium\">W3C</abbr></p>",
        extensions: &["abbr"],
        configs: "{\"abbr\": {\"glossary\": {\"W3C\": \"World Wide Web Consortium\"}}}",
        ..Case::new()
    });
}

#[test]
fn abbr_partial_word() {
    check(Case {
        source: "ABBR ABBREVIATION\n\n*[ABBR]: Abbreviation",
        expected: "<p><abbr title=\"Abbreviation\">ABBR</abbr> ABBREVIATION</p>",
        extensions: &["abbr"],
        ..Case::new()
    });
}

#[test]
fn abbr_single_quoted() {
    check(Case {
        source: "ABBR\n\n*[ABBR]: 'Abbreviation'",
        expected: "<p><abbr title=\"'Abbreviation'\">ABBR</abbr></p>",
        extensions: &["abbr"],
        ..Case::new()
    });
}

#[test]
fn abbr_superset_vs_subset() {
    check(Case {
        source: "abbr, SS, and abbr-SS should have different definitions.\n\n*[abbr]: Abbreviation Definition\n*[abbr-SS]: Abbreviation Superset Definition\n*[SS]: Superset Definition",
        expected: "<p><abbr title=\"Abbreviation Definition\">abbr</abbr>, <abbr title=\"Superset Definition\">SS</abbr>, and <abbr title=\"Abbreviation Superset Definition\">abbr-SS</abbr> should have different definitions.</p>",
        extensions: &["abbr"],
        ..Case::new()
    });
}

#[test]
fn abbr_unused() {
    check(Case {
        source: "foo bar\n\n*[ABBR]: Abbreviation",
        expected: "<p>foo bar</p>",
        extensions: &["abbr"],
        ..Case::new()
    });
}

#[test]
fn abbr_upper() {
    check(Case {
        source: "ABBR\n\n*[ABBR]: Abbreviation",
        expected: "<p><abbr title=\"Abbreviation\">ABBR</abbr></p>",
        extensions: &["abbr"],
        ..Case::new()
    });
}

#[test]
fn abbr_with_attr_list() {
    check(Case {
        source: "*[abbr]: Abbreviation Definition\n\n![Image with abbr in title](abbr.png){title=\"Image with abbr in title\"}",
        expected: "<p><img alt=\"Image with abbr in title\" src=\"abbr.png\" title=\"Image with abbr in title\" /></p>",
        extensions: &["abbr", "attr_list"],
        ..Case::new()
    });
}

#[test]
fn ignore_atomic() {
    check(Case {
        source: "This <https://example.com/{YAFR}>\n\n*[YAFR]: Yet Another Feature Request",
        expected:
            "<p>This <a href=\"https://example.com/{YAFR}\">https://example.com/{YAFR}</a></p>",
        extensions: &["abbr"],
        ..Case::new()
    });
}
