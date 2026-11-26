//! Ported from `tests/test_syntax/inline/test_links.py`.

use super::super::support::{check, Case};

// TestInlineLinks

#[test]
fn inline_links_amp_in_url() {
    check(Case {
        source: "[link](http://www.freewisdom.org/this&that)",
        expected: "<p><a href=\"http://www.freewisdom.org/this&amp;that\">link</a></p>",
        ..Case::new()
    });
    check(Case {
        source: "[title](http://example.com/?a=1&amp;b=2)",
        expected: "<p><a href=\"http://example.com/?a=1&amp;b=2\">title</a></p>",
        ..Case::new()
    });
    check(Case {
        source: "[title](http://example.com/?a=1&#x26;b=2)",
        expected: "<p><a href=\"http://example.com/?a=1&#x26;b=2\">title</a></p>",
        ..Case::new()
    });
}

#[test]
fn inline_links_angle_with_mixed_title_quotes() {
    check(Case {
        source: "[Text](<http://link.com/with spaces '\"and quotes\"> 'and title') more text",
        expected: "<p><a href=\"http://link.com/with spaces '&quot;and quotes&quot;\" title=\"and title\">Text</a> more text</p>",
        ..Case::new()
    });
}

#[test]
fn inline_links_angles_and_nonsense_url() {
    check(Case {
        source: "[test nonsense](<?}]*+|&)>).",
        expected: "<p><a href=\"?}]*+|&amp;)\">test nonsense</a>.</p>",
        ..Case::new()
    });
}

#[test]
fn inline_links_mixed_title_quotes1() {
    check(Case {
        source: "[Text](http://link.com/'\"title\") more text",
        expected: "<p><a href=\"http://link.com/'\" title=\"title\">Text</a> more text</p>",
        ..Case::new()
    });
}

#[test]
fn inline_links_mixed_title_quotes2() {
    check(Case {
        source: "[Text](http://link.com/\"'title') more text",
        expected: "<p><a href=\"http://link.com/&quot;\" title=\"title\">Text</a> more text</p>",
        ..Case::new()
    });
}

#[test]
fn inline_links_mixed_title_quotes3() {
    check(Case {
        source: "[Text](http://link.com/with spaces'\"and quotes\" 'and title') more text",
        expected: "<p><a href=\"http://link.com/with spaces\" title=\"&quot;and quotes&quot; 'and title\">Text</a> more text</p>",
        ..Case::new()
    });
}

#[test]
fn inline_links_mixed_title_quotes4() {
    check(Case {
        source: "[Text](http://link.com/with spaces'\"and quotes\" 'and title\") more text",
        expected: "<p><a href=\"http://link.com/with spaces'\" title=\"and quotes&quot; 'and title\">Text</a> more text</p>",
        ..Case::new()
    });
}

#[test]
fn inline_links_mixed_title_quotes5() {
    check(Case {
        source: "[Text](http://link.com/with spaces '\"and quotes\" 'and title') more text",
        expected: "<p><a href=\"http://link.com/with spaces\" title=\"&quot;and quotes&quot; 'and title\">Text</a> more text</p>",
        ..Case::new()
    });
}

#[test]
fn inline_links_mixed_title_quotes6() {
    check(Case {
        source: "[Text](http://link.com/with spaces \"and quotes\" 'and title') more text",
        expected: "<p><a href=\"http://link.com/with spaces &quot;and quotes&quot;\" title=\"and title\">Text</a> more text</p>",
        ..Case::new()
    });
}

#[test]
fn inline_links_nested_escaped_brackets() {
    check(Case {
        source: "[Text](/url\\(test\\) \"title\").",
        expected: "<p><a href=\"/url(test)\" title=\"title\">Text</a>.</p>",
        ..Case::new()
    });
}

#[test]
fn inline_links_nested_escaped_brackets_and_angles() {
    check(Case {
        source: "[Text](</url\\(test\\)> \"title\").",
        expected: "<p><a href=\"/url(test)\" title=\"title\">Text</a>.</p>",
        ..Case::new()
    });
}

#[test]
fn inline_links_nested_round_brackets() {
    check(Case {
        source: "[Text](http://link.com/(((((((()))))))())) more text",
        expected: "<p><a href=\"http://link.com/(((((((()))))))())\">Text</a> more text</p>",
        ..Case::new()
    });
}

#[test]
fn inline_links_nested_square_brackets() {
    check(Case {
        source: "[Text[[[[[[[]]]]]]][]](http://link.com) more text",
        expected: "<p><a href=\"http://link.com\">Text[[[[[[[]]]]]]][]</a> more text</p>",
        ..Case::new()
    });
}

#[test]
fn inline_links_nested_unescaped_brackets() {
    check(Case {
        source: "[Text](/url(test) \"title\").",
        expected: "<p><a href=\"/url(test)\" title=\"title\">Text</a>.</p>",
        ..Case::new()
    });
}

#[test]
fn inline_links_nested_unescaped_brackets_and_angles() {
    check(Case {
        source: "[Text](</url(test)> \"title\").",
        expected: "<p><a href=\"/url(test)\" title=\"title\">Text</a>.</p>",
        ..Case::new()
    });
}

#[test]
fn inline_links_single_quote() {
    check(Case {
        source: "[test](link\"notitle)",
        expected: "<p><a href=\"link&quot;notitle\">test</a></p>",
        ..Case::new()
    });
}

#[test]
fn inline_links_uneven_brackets_with_titles1() {
    check(Case {
        source: "[Text](http://link.com/(\"title\") more text",
        expected: "<p><a href=\"http://link.com/(\" title=\"title\">Text</a> more text</p>",
        ..Case::new()
    });
}

#[test]
fn inline_links_uneven_brackets_with_titles2() {
    check(Case {
        source: "[Text](http://link.com/('\"title\") more text",
        expected: "<p><a href=\"http://link.com/('\" title=\"title\">Text</a> more text</p>",
        ..Case::new()
    });
}

#[test]
fn inline_links_uneven_brackets_with_titles3() {
    check(Case {
        source: "[Text](http://link.com/(\"title)\") more text",
        expected: "<p><a href=\"http://link.com/(\" title=\"title)\">Text</a> more text</p>",
        ..Case::new()
    });
}

#[test]
fn inline_links_uneven_brackets_with_titles4() {
    check(Case {
        source: "[Text](http://link.com/( \"title\") more text",
        expected: "<p><a href=\"http://link.com/(\" title=\"title\">Text</a> more text</p>",
        ..Case::new()
    });
}

#[test]
fn inline_links_uneven_brackets_with_titles5() {
    check(Case {
        source: "[Text](http://link.com/( \"title)\") more text",
        expected: "<p><a href=\"http://link.com/(\" title=\"title)\">Text</a> more text</p>",
        ..Case::new()
    });
}

// TestReferenceLinks

#[test]
fn reference_links_ref_link() {
    check(Case {
        source: "[Text]\n\n[Text]: http://example.com",
        expected: "<p><a href=\"http://example.com\">Text</a></p>",
        ..Case::new()
    });
}

#[test]
fn reference_links_ref_link_angle_brackets() {
    check(Case {
        source: "[Text]\n\n[Text]: <http://example.com>",
        expected: "<p><a href=\"http://example.com\">Text</a></p>",
        ..Case::new()
    });
}

#[test]
fn reference_links_ref_link_angle_brackets_no_space() {
    check(Case {
        source: "[Text]\n\n[Text]:<http://example.com>",
        expected: "<p><a href=\"http://example.com\">Text</a></p>",
        ..Case::new()
    });
}

#[test]
fn reference_links_ref_link_angle_brackets_title() {
    check(Case {
        source: "[Text]\n\n[Text]: <http://example.com> \"title\"",
        expected: "<p><a href=\"http://example.com\" title=\"title\">Text</a></p>",
        ..Case::new()
    });
}

#[test]
fn reference_links_ref_link_angle_brackets_title_no_space() {
    check(Case {
        source: "[Text]\n\n[Text]: <http://example.com>\"title\"",
        expected: "<p><a href=\"http://example.com&gt;&quot;title&quot;\">Text</a></p>",
        ..Case::new()
    });
}

#[test]
fn reference_links_ref_link_multi_line() {
    check(Case {
        source: "[Text]\n\n[Text]:\n    http://example.com\n    \"title\"",
        expected: "<p><a href=\"http://example.com\" title=\"title\">Text</a></p>",
        ..Case::new()
    });
}

#[test]
fn reference_links_ref_link_nested_left_bracket() {
    check(Case {
        source: "[Text[]\n\n[Text[]: http://example.com",
        expected: "<p>[Text[]</p>\n<p>[Text[]: http://example.com</p>",
        ..Case::new()
    });
}

#[test]
fn reference_links_ref_link_nested_right_bracket() {
    check(Case {
        source: "[Text]]\n\n[Text]]: http://example.com",
        expected: "<p>[Text]]</p>\n<p>[Text]]: http://example.com</p>",
        ..Case::new()
    });
}

#[test]
fn reference_links_ref_link_no_space() {
    check(Case {
        source: "[Text]\n\n[Text]:http://example.com",
        expected: "<p><a href=\"http://example.com\">Text</a></p>",
        ..Case::new()
    });
}

#[test]
fn reference_links_ref_link_override() {
    check(Case {
        source:
            "[Text]\n\n[Text]: http://example.com 'ignore'\n[Text]: https://example.com 'override'",
        expected: "<p><a href=\"https://example.com\" title=\"override\">Text</a></p>",
        ..Case::new()
    });
}

#[test]
fn reference_links_ref_link_single_quoted_title() {
    check(Case {
        source: "[Text]\n\n[Text]: http://example.com 'title'",
        expected: "<p><a href=\"http://example.com\" title=\"title\">Text</a></p>",
        ..Case::new()
    });
}

#[test]
fn reference_links_ref_link_single_quoted_title_nested_quote() {
    check(Case {
        source: "[Text]\n\n[Text]: http://example.com 'title\"'",
        expected: "<p><a href=\"http://example.com\" title=\"title&quot;\">Text</a></p>",
        ..Case::new()
    });
}

#[test]
fn reference_links_ref_link_title() {
    check(Case {
        source: "[Text]\n\n[Text]: http://example.com \"title\"",
        expected: "<p><a href=\"http://example.com\" title=\"title\">Text</a></p>",
        ..Case::new()
    });
}

#[test]
fn reference_links_ref_link_title_nested_quote() {
    check(Case {
        source: "[Text]\n\n[Text]: http://example.com \"title'\"",
        expected: "<p><a href=\"http://example.com\" title=\"title'\">Text</a></p>",
        ..Case::new()
    });
}

#[test]
fn reference_links_ref_link_title_no_blank_lines() {
    check(Case {
        source: "[Text]\n[Text]: http://example.com \"title\"\n[Text]",
        expected: "<p><a href=\"http://example.com\" title=\"title\">Text</a></p>\n<p><a href=\"http://example.com\" title=\"title\">Text</a></p>",
        ..Case::new()
    });
}

#[test]
fn reference_links_ref_link_title_no_space() {
    check(Case {
        source: "[Text]\n\n[Text]: http://example.com\"title\"",
        expected: "<p><a href=\"http://example.com&quot;title&quot;\">Text</a></p>",
        ..Case::new()
    });
}

#[test]
fn reference_links_ref_round_brackets() {
    check(Case {
        source: "[Text][1].\n\n[Text][2].\n\n  [1]: /url(test) \"title\"\n  [2]: </url(test)> \"title\"",
        expected: "<p><a href=\"/url(test)\" title=\"title\">Text</a>.</p>\n<p><a href=\"/url(test)\" title=\"title\">Text</a>.</p>",
        ..Case::new()
    });
}

#[test]
fn reference_links_reference_across_blocks() {
    check(Case {
        source: "I would like to tell you about the [code of\n\nconduct][] we are using in this project.\n\n[code of conduct]: https://github.com/Python-Markdown/markdown/blob/master/CODE_OF_CONDUCT.md",
        expected: "<p>I would like to tell you about the [code of</p>\n<p>conduct][] we are using in this project.</p>",
        ..Case::new()
    });
}

#[test]
fn reference_links_reference_newlines() {
    check(Case {
        source: "Two things:\n\n - I would like to tell you about the [code of\n   conduct][] we are using in this project.\n - Only one in fact.\n\n[code of conduct]: https://github.com/Python-Markdown/markdown/blob/master/CODE_OF_CONDUCT.md",
        expected: "<p>Two things:</p>\n<ul>\n<li>I would like to tell you about the <a href=\"https://github.com/Python-Markdown/markdown/blob/master/CODE_OF_CONDUCT.md\">code of\n   conduct</a> we are using in this project.</li>\n<li>Only one in fact.</li>\n</ul>",
        ..Case::new()
    });
}
