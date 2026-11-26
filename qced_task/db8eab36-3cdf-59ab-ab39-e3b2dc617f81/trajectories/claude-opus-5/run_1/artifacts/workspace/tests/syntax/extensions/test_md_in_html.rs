//! Ported from `tests/test_syntax/extensions/test_md_in_html.py`.

use super::super::support::{check, Case};

// TestDefaultwMdInHTML

#[test]
fn defaultw_md_in_h_t_m_l_additional_tail_cases() {
    check(Case {
        source: "`</dev` z > q\n\n`</ab c` z\n\n`</dev/` > q\n\n`</dev/null` z > q\n\n`</ab c>` z",
        expected: "<p><code>&lt;/dev</code> z &gt; q</p>\n<p><code>&lt;/ab c</code> z</p>\n<p><code>&lt;/dev/</code> &gt; q</p>\n<p><code>&lt;/dev/null</code> z &gt; q</p>\n<p><code>&lt;/ab c&gt;</code> z</p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_adjacent_raw_blocks() {
    check(Case {
        source: "<p>A raw paragraph.</p>\n<p>A second raw paragraph.</p>",
        expected: "<p>A raw paragraph.</p>\n<p>A second raw paragraph.</p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_adjacent_raw_blocks_with_blank_lines() {
    check(Case {
        source: "<p>A raw paragraph.</p>\n\n<p>A second raw paragraph.</p>",
        expected: "<p>A raw paragraph.</p>\n\n<p>A second raw paragraph.</p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_amperstand() {
    check(Case {
        source: "AT&T & AT&amp;T",
        expected: "<p>AT&amp;T &amp; AT&amp;T</p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_auto_links_dont_break_parser() {
    check(Case {
        source: "<https://example.com>\n\n<email@example.com>",
        expected: "<p><a href=\"https://example.com\">https://example.com</a></p>\n<p><a href=\"&#109;&#97;&#105;&#108;&#116;&#111;&#58;&#101;&#109;&#97;&#105;&#108;&#64;&#101;&#120;&#97;&#109;&#112;&#108;&#101;&#46;&#99;&#111;&#109;\">&#101;&#109;&#97;&#105;&#108;&#64;&#101;&#120;&#97;&#109;&#112;&#108;&#101;&#46;&#99;&#111;&#109;</a></p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_blank_lines_in_raw() {
    check(Case {
        source: "<p>\n\n    A raw paragraph...\n\n    with many blank lines.\n\n</p>",
        expected: "<p>\n\n    A raw paragraph...\n\n    with many blank lines.\n\n</p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_bogus_comment() {
    check(Case {
        source: "<!invalid>",
        expected: "<p>&lt;!invalid&gt;</p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_bogus_comment_endtag() {
    check(Case {
        source: "</#invalid>",
        expected: "<p>&lt;/#invalid&gt;</p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_charref() {
    check(Case {
        source: "&sect;",
        expected: "<p>&sect;</p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_closed_startendtag() {
    check(Case {
        source: "<hr />",
        expected: "<hr />",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_closed_startendtag_with_attrs() {
    check(Case {
        source: "<hr id=\"foo\" class=\"bar\" />",
        expected: "<hr id=\"foo\" class=\"bar\" />",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_closed_startendtag_without_space() {
    check(Case {
        source: "<hr/>",
        expected: "<hr/>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_code_span() {
    check(Case {
        source: "`<p>code span</p>`",
        expected: "<p><code>&lt;p&gt;code span&lt;/p&gt;</code></p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_code_span_open_gt() {
    check(Case {
        source: "*bar* `<` *foo*",
        expected: "<p><em>bar</em> <code>&lt;</code> <em>foo</em></p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_comment_after_closed_inline_html() {
    check(Case {
        source: "<span>foo</span>\n<!-- comment -->",
        expected: "<p><span>foo</span></p>\n<!-- comment -->",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_comment_after_unclosed_inline_html() {
    check(Case {
        source: "<span>foo\n<!-- comment -->",
        expected: "<p><span>foo</p>\n<!-- comment -->",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_comment_after_unclosed_inline_tag_in_code_span() {
    check(Case {
        source: "Use `<b>` for bold.\n<!-- comment -->",
        expected: "<p>Use <code>&lt;b&gt;</code> for bold.</p>\n<!-- comment -->",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_comment_after_void_inline_html() {
    check(Case {
        source: "<img src=\"a.png\">\n<!-- comment -->",
        expected: "<p><img src=\"a.png\"></p>\n<!-- comment -->",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_comment_in_code_block() {
    check(Case {
        source: "    <!-- *foo* -->",
        expected: "<pre><code>&lt;!-- *foo* --&gt;\n</code></pre>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_comment_in_code_span() {
    check(Case {
        source: "`<!-- *foo* -->`",
        expected: "<p><code>&lt;!-- *foo* --&gt;</code></p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_comment_in_inline_html_after_blank_line() {
    check(Case {
        source: "<span>\n\n<!-- comment -->\n\n</span>",
        expected: "<p><span></p>\n<!-- comment -->\n\n<p></span></p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_comment_in_inline_html_own_line() {
    check(Case {
        source: "<span>\n<!-- comment -->\n</span>",
        expected: "<p><span>\n<!-- comment -->\n</span></p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_comment_in_inline_html_own_line_before_endtag() {
    check(Case {
        source: "<span>\n<!-- comment --></span>",
        expected: "<p><span>\n<!-- comment --></span></p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_comment_in_inline_html_same_line_as_start_tag() {
    check(Case {
        source: "<span><!-- comment -->\n</span>",
        expected: "<p><span><!-- comment -->\n</span></p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_comment_with_blank_line_in_inline_html() {
    check(Case {
        source: "<span>\n<!--\nmulti\n\nline\n-->\n</span>",
        expected: "<p><span></p>\n<!--\nmulti\n\nline\n-->\n<p></span></p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_entityref() {
    check(Case {
        source: "&#167;",
        expected: "<p>&#167;</p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_hr_only_end() {
    check(Case {
        source: "*emphasis1*\n</hr>\n*emphasis2*",
        expected: "<p><em>emphasis1</em>\n</hr>\n<em>emphasis2</em></p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_hr_only_start() {
    check(Case {
        source: "*emphasis1*\n<hr>\n*emphasis2*",
        expected: "<p><em>emphasis1</em></p>\n<hr>\n<p><em>emphasis2</em></p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_hr_self_close() {
    check(Case {
        source: "*emphasis1*\n<hr/>\n*emphasis2*",
        expected: "<p><em>emphasis1</em></p>\n<hr/>\n<p><em>emphasis2</em></p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_hr_start_and_end() {
    check(Case {
        source: "*emphasis1*\n<hr></hr>\n*emphasis2*",
        expected: "<p><em>emphasis1</em></p>\n<hr>\n<p></hr>\n<em>emphasis2</em></p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_hr_with_content() {
    check(Case {
        source: "*emphasis1*\n<hr>\n**content**\n</hr>\n*emphasis2*",
        expected: "<p><em>emphasis1</em></p>\n<hr>\n<p><strong>content</strong>\n</hr>\n<em>emphasis2</em></p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_inline_script_tags() {
    check(Case {
        source: "Text `<script>` more *text*.\n\n<div>\n*foo*\n</div>\n\n<div>\n\nbar\n\n</div>\n\nA new paragraph with a closing `</script>` tag.",
        expected: "<p>Text <code>&lt;script&gt;</code> more <em>text</em>.</p>\n<div>\n*foo*\n</div>\n\n<div>\n\nbar\n\n</div>\n\n<p>A new paragraph with a closing <code>&lt;/script&gt;</code> tag.</p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_invalid_comment_end() {
    check(Case {
        source: "<!-- This comment is malformed and never closes -- >\nSome content after the bad comment.",
        expected: "<p>&lt;!-- This comment is malformed and never closes -- &gt;\nSome content after the bad comment.</p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_issue_1590() {
    check(Case {
        source: "<table>\n<!--[if mso]>-->\n<td>foo</td>\n<!--<!endif]-->\n<td>bar</td>\n</table>",
        expected:
            "<table>\n<!--[if mso]>-->\n<td>foo</td>\n<!--<!endif]-->\n<td>bar</td>\n</table>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_multiline_attributes() {
    check(Case {
        source: "<div id=\"foo\"\n     class=\"bar\">\n    text\n</div>\n\n<hr class=\"foo\"\n    id=\"bar\" >",
        expected: "<div id=\"foo\"\n     class=\"bar\">\n    text\n</div>\n\n<hr class=\"foo\"\n    id=\"bar\" >",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_multiline_markdown_with_code_span() {
    check(Case {
        source: "A paragraph with a block-level\n`<p>code span</p>`, which is\nat the start of a line.",
        expected: "<p>A paragraph with a block-level\n<code>&lt;p&gt;code span&lt;/p&gt;</code>, which is\nat the start of a line.</p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_multiline_raw() {
    check(Case {
        source: "<p>\n    A raw paragraph\n    with multiple lines.\n</p>",
        expected: "<p>\n    A raw paragraph\n    with multiple lines.\n</p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_multiple_bogus_comments_no_hang() {
    check(Case {
        source: "`</` and `</`",
        expected: "<p><code>&lt;/</code> and <code>&lt;/</code></p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_multiple_raw_single_line() {
    check(Case {
        source: "<p>*foo*</p><div>*bar*</div>",
        expected: "<p>*foo*</p>\n<div>*bar*</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_multiple_raw_single_line_with_pi() {
    check(Case {
        source: "<p>*foo*</p><?php echo '>'; ?>",
        expected: "<p>*foo*</p>\n<?php echo '>'; ?>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_multiple_unclosed_comments_no_hang() {
    check(Case {
        source: "<!-- and <!--",
        expected: "<p>&lt;!-- and &lt;!--</p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_nested_charref() {
    check(Case {
        source: "<p>&sect;</p>",
        expected: "<p>&sect;</p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_nested_closed_startendtag() {
    check(Case {
        source: "<div><hr /></div>",
        expected: "<div><hr /></div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_nested_entityref() {
    check(Case {
        source: "<p>&#167;</p>",
        expected: "<p>&#167;</p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_nested_indented_raw_block() {
    check(Case {
        source: "<div>\n    <p>A raw paragraph.</p>\n</div>",
        expected: "<div>\n    <p>A raw paragraph.</p>\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_nested_inline_one_line() {
    check(Case {
        source: "<p><em>foo</em><br></p>",
        expected: "<p><em>foo</em><br></p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_nested_raw_block() {
    check(Case {
        source: "<div>\n<p>A raw paragraph.</p>\n</div>",
        expected: "<div>\n<p>A raw paragraph.</p>\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_nested_raw_blocks() {
    check(Case {
        source: "<div>\n<p>A raw paragraph.</p>\n<p>A second raw paragraph.</p>\n</div>",
        expected: "<div>\n<p>A raw paragraph.</p>\n<p>A second raw paragraph.</p>\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_nested_raw_blocks_with_blank_lines() {
    check(Case {
        source: "<div>\n\n<p>A raw paragraph.</p>\n\n<p>A second raw paragraph.</p>\n\n</div>",
        expected: "<div>\n\n<p>A raw paragraph.</p>\n\n<p>A second raw paragraph.</p>\n\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_nested_raw_one_line() {
    check(Case {
        source: "<div><p>*foo*</p></div>",
        expected: "<div><p>*foo*</p></div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_nested_startendtag() {
    check(Case {
        source: "<div><hr></div>",
        expected: "<div><hr></div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_no_hang_issue_1586() {
    check(Case {
        source: "Test `<!--[if mso]>` and `<!--[if !mso]>`",
        expected:
            "<p>Test <code>&lt;!--[if mso]&gt;</code> and <code>&lt;!--[if !mso]&gt;</code></p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_noname_tag() {
    check(Case {
        source: "<div>\n</>\n</div>",
        expected: "<div>\n</>\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_not_actually_cdata() {
    check(Case {
        source: "<![",
        expected: "<p>&lt;![</p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_attributes() {
    check(Case {
        source: "<p id=\"foo\", class=\"bar baz\", style=\"margin: 15px; line-height: 1.5; text-align: center;\">text</p>",
        expected: "<p id=\"foo\", class=\"bar baz\", style=\"margin: 15px; line-height: 1.5; text-align: center;\">text</p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_attributes_nested() {
    check(Case {
        source: "<div id=\"foo, class=\"bar\", style=\"background: #ffe7e8; border: 2px solid #e66465;\">\n    <p id=\"baz\", style=\"margin: 15px; line-height: 1.5; text-align: center;\">\n        <img scr=\"../foo.jpg\" title=\"with 'quoted' text.\" valueless_attr weirdness=\"<i>foo</i>\" />\n    </p>\n</div>",
        expected: "<div id=\"foo, class=\"bar\", style=\"background: #ffe7e8; border: 2px solid #e66465;\">\n    <p id=\"baz\", style=\"margin: 15px; line-height: 1.5; text-align: center;\">\n        <img scr=\"../foo.jpg\" title=\"with 'quoted' text.\" valueless_attr weirdness=\"<i>foo</i>\" />\n    </p>\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_block_preceded_by_markdown_code_span_with_unclosed_block_tag() {
    check(Case {
        source: "A paragraph with a block-level code span: `<div>`.\n\n<p>*not markdown*</p>\n\nThis is *markdown*",
        expected: "<p>A paragraph with a block-level code span: <code>&lt;div&gt;</code>.</p>\n<p>*not markdown*</p>\n\n<p>This is <em>markdown</em></p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_cdata_code_span() {
    check(Case {
        source: "`<![`\n\n<div>\nfoo\n</div>",
        expected: "<p><code>&lt;![</code></p>\n<div>\nfoo\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_cdata_indented() {
    check(Case {
        source: "<![CDATA[\n\n    document.write(\">\");\n\n]]>",
        expected: "<![CDATA[\n\n    document.write(\">\");\n\n]]>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_cdata_one_line() {
    check(Case {
        source: "<![CDATA[ document.write(\">\"); ]]>",
        expected: "<![CDATA[ document.write(\">\"); ]]>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_cdata_one_line_followed_by_text() {
    check(Case {
        source: "<![CDATA[ document.write(\">\"); ]]>*bar*",
        expected: "<![CDATA[ document.write(\">\"); ]]>\n<p><em>bar</em></p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_cdata_with_blank_lines() {
    check(Case {
        source: "<![CDATA[\n\ndocument.write(\">\");\n\n]]>",
        expected: "<![CDATA[\n\ndocument.write(\">\");\n\n]]>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_comment_indented() {
    check(Case {
        source: "<!--\n\n    *foo*\n\n-->",
        expected: "<!--\n\n    *foo*\n\n-->",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_comment_indented_with_tag() {
    check(Case {
        source: "<!--\n\n    <tag>\n\n-->",
        expected: "<!--\n\n    <tag>\n\n-->",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_comment_nested() {
    check(Case {
        source: "<div>\n<!-- *foo* -->\n</div>",
        expected: "<div>\n<!-- *foo* -->\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_comment_one_line() {
    check(Case {
        source: "<!-- *foo* -->",
        expected: "<!-- *foo* -->",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_comment_one_line_followed_by_html() {
    check(Case {
        source: "<!-- *foo* --><p>*bar*</p>",
        expected: "<!-- *foo* -->\n<p>*bar*</p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_comment_one_line_followed_by_text() {
    check(Case {
        source: "<!-- *foo* -->*bar*",
        expected: "<!-- *foo* -->\n<p><em>bar</em></p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_comment_one_line_with_tag() {
    check(Case {
        source: "<!-- <tag> -->",
        expected: "<!-- <tag> -->",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_comment_trailing_whitespace() {
    check(Case {
        source: "<!-- *foo* --> ",
        expected: "<!-- *foo* -->",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_comment_with_blank_lines() {
    check(Case {
        source: "<!--\n\n*foo*\n\n-->",
        expected: "<!--\n\n*foo*\n\n-->",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_comment_with_blank_lines_first_line() {
    check(Case {
        source: "<!-- *foo*\n\n-->",
        expected: "<!-- *foo*\n\n-->",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_comment_with_blank_lines_last_line() {
    check(Case {
        source: "<!--\n\n*foo* -->",
        expected: "<!--\n\n*foo* -->",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_comment_with_blank_lines_with_tag() {
    check(Case {
        source: "<!--\n\n<tag>\n\n-->",
        expected: "<!--\n\n<tag>\n\n-->",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_declaration_code_span() {
    check(Case {
        source: "`<!`\n\n<div>\nfoo\n</div>",
        expected: "<p><code>&lt;!</code></p>\n<div>\nfoo\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_declaration_one_line() {
    check(Case {
        source: "<!DOCTYPE html>",
        expected: "<!DOCTYPE html>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_declaration_one_line_followed_by_text() {
    check(Case {
        source: "<!DOCTYPE html>*bar*",
        expected: "<!DOCTYPE html>\n<p><em>bar</em></p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_empty() {
    check(Case {
        source: "<p></p>",
        expected: "<p></p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_empty_blank_line() {
    check(Case {
        source: "<p>\n\n</p>",
        expected: "<p>\n\n</p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_empty_newline() {
    check(Case {
        source: "<p>\n</p>",
        expected: "<p>\n</p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_empty_space() {
    check(Case {
        source: "<p> </p>",
        expected: "<p> </p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_html5() {
    check(Case {
        source: "<section>\n    <header>\n        <hgroup>\n            <h1>Hello :-)</h1>\n        </hgroup>\n    </header>\n    <figure>\n        <img src=\"image.png\" alt=\"\" />\n        <figcaption>Caption</figcaption>\n    </figure>\n    <footer>\n        <p>Some footer</p>\n    </footer>\n</section>",
        expected: "<section>\n    <header>\n        <hgroup>\n            <h1>Hello :-)</h1>\n        </hgroup>\n    </header>\n    <figure>\n        <img src=\"image.png\" alt=\"\" />\n        <figcaption>Caption</figcaption>\n    </figure>\n    <footer>\n        <p>Some footer</p>\n    </footer>\n</section>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_indent_four_spaces() {
    check(Case {
        source: "    <p>code block</p>",
        expected: "<pre><code>&lt;p&gt;code block&lt;/p&gt;\n</code></pre>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_indent_one_space() {
    check(Case {
        source: " <p>A *raw* paragraph.</p>",
        expected: "<p>A *raw* paragraph.</p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_indent_three_spaces() {
    check(Case {
        source: "   <p>A *raw* paragraph.</p>",
        expected: "<p>A *raw* paragraph.</p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_indent_two_spaces() {
    check(Case {
        source: "  <p>A *raw* paragraph.</p>",
        expected: "<p>A *raw* paragraph.</p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_missing_close_bracket() {
    check(Case {
        source: "<foo",
        expected: "<p>&lt;foo</p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_multiline_cdata() {
    check(Case {
        source: "<![CDATA[\ndocument.write(\">\");\n]]>",
        expected: "<![CDATA[\ndocument.write(\">\");\n]]>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_multiline_comment() {
    check(Case {
        source: "<!--\n*foo*\n-->",
        expected: "<!--\n*foo*\n-->",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_multiline_comment_first_line() {
    check(Case {
        source: "<!-- *foo*\n-->",
        expected: "<!-- *foo*\n-->",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_multiline_comment_last_line() {
    check(Case {
        source: "<!--\n*foo* -->",
        expected: "<!--\n*foo* -->",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_multiline_comment_with_tag() {
    check(Case {
        source: "<!--\n<tag>\n-->",
        expected: "<!--\n<tag>\n-->",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_multiline_declaration() {
    check(Case {
        source: "<!DOCTYPE html PUBLIC\n  \"-//W3C//DTD XHTML 1.1//EN\"\n  \"http://www.w3.org/TR/xhtml11/DTD/xhtml11.dtd\">",
        expected: "<!DOCTYPE html PUBLIC\n  \"-//W3C//DTD XHTML 1.1//EN\"\n  \"http://www.w3.org/TR/xhtml11/DTD/xhtml11.dtd\">",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_multiline_processing_instruction() {
    check(Case {
        source: "<?php\necho '>';\n?>",
        expected: "<?php\necho '>';\n?>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_multiple_p_no_end_tag() {
    check(Case {
        source: "<p>*text*'\n\n<p>more *text*",
        expected: "<p>*text*'\n\n<p>more *text*",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_nested_inline() {
    check(Case {
        source: "<div>\n    <p>\n        <span>*text*</span>\n    </p>\n</div>",
        expected: "<div>\n    <p>\n        <span>*text*</span>\n    </p>\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_nested_inline_with_blank_lines() {
    check(Case {
        source: "<div>\n\n    <p>\n\n        <span>*text*</span>\n\n    </p>\n\n</div>",
        expected: "<div>\n\n    <p>\n\n        <span>*text*</span>\n\n    </p>\n\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_nested_p_no_end_tag() {
    check(Case {
        source: "<div><p>*text*</div>",
        expected: "<div><p>*text*</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_one_line_followed_by_span() {
    check(Case {
        source: "<p>*foo*</p><span>*bar*</span>",
        expected: "<p>*foo*</p>\n<p><span><em>bar</em></span></p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_one_line_followed_by_text() {
    check(Case {
        source: "<p>*foo*</p>*bar*",
        expected: "<p>*foo*</p>\n<p><em>bar</em></p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_open_bracket_followed_by_space() {
    check(Case {
        source: "< foo",
        expected: "<p>&lt; foo</p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_open_bracket_only() {
    check(Case {
        source: "<",
        expected: "<p>&lt;</p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_p_no_end_tag() {
    check(Case {
        source: "<p>*text*",
        expected: "<p>*text*",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_p_no_end_tag_followed_by_blank_line() {
    check(Case {
        source: "<p>*raw text*'\n\nStill part of *raw* text.",
        expected: "<p>*raw text*'\n\nStill part of *raw* text.",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_paragraph() {
    check(Case {
        source: "<p>A raw paragraph.</p>",
        expected: "<p>A raw paragraph.</p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_pre_tag() {
    check(Case {
        source: "Preserve whitespace in raw html\n\n<pre>\nclass Foo():\n    bar = 'bar'\n\n    @property\n    def baz(self):\n        return self.bar\n</pre>",
        expected: "<p>Preserve whitespace in raw html</p>\n<pre>\nclass Foo():\n    bar = 'bar'\n\n    @property\n    def baz(self):\n        return self.bar\n</pre>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_pre_tag_nested_escaped_html() {
    check(Case {
        source: "<pre>\n&lt;p&gt;foo&lt;/p&gt;\n</pre>",
        expected: "<pre>\n&lt;p&gt;foo&lt;/p&gt;\n</pre>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_processing_instruction_code_span() {
    check(Case {
        source: "`<?php`\n\n<div>\nfoo\n</div>",
        expected: "<p><code>&lt;?php</code></p>\n<div>\nfoo\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_processing_instruction_indented() {
    check(Case {
        source: "<?php\n\n    echo '>';\n\n?>",
        expected: "<?php\n\n    echo '>';\n\n?>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_processing_instruction_one_line() {
    check(Case {
        source: "<?php echo '>'; ?>",
        expected: "<?php echo '>'; ?>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_processing_instruction_one_line_followed_by_text() {
    check(Case {
        source: "<?php echo '>'; ?>*bar*",
        expected: "<?php echo '>'; ?>\n<p><em>bar</em></p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_processing_instruction_with_blank_lines() {
    check(Case {
        source: "<?php\n\necho '>';\n\n?>",
        expected: "<?php\n\necho '>';\n\n?>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_skip_inline_markdown() {
    check(Case {
        source: "<p>A *raw* paragraph.</p>",
        expected: "<p>A *raw* paragraph.</p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_span() {
    check(Case {
        source: "<span>*inline*</span>",
        expected: "<p><span><em>inline</em></span></p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_surrounded_by_markdown() {
    check(Case {
        source: "Some *Markdown* text.\n\n<p>*Raw* HTML.</p>\n\nMore *Markdown* text.",
        expected: "<p>Some <em>Markdown</em> text.</p>\n<p>*Raw* HTML.</p>\n\n<p>More <em>Markdown</em> text.</p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_surrounded_by_text_without_blank_lines() {
    check(Case {
        source: "Some *Markdown* text.\n<p>*Raw* HTML.</p>\nMore *Markdown* text.",
        expected: "<p>Some <em>Markdown</em> text.</p>\n<p>*Raw* HTML.</p>\n<p>More <em>Markdown</em> text.</p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_unclosed_tag_in_code_span() {
    check(Case {
        source: "`<div`.\n\n<div>\nhello\n</div>",
        expected: "<p><code>&lt;div</code>.</p>\n<div>\nhello\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_unclosed_tag_in_code_span_space() {
    check(Case {
        source: "` <div `.\n\n<div>\nhello\n</div>",
        expected: "<p><code>&lt;div</code>.</p>\n<div>\nhello\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_uppercase() {
    check(Case {
        source: "<DIV>*foo*</DIV>",
        expected: "<DIV>*foo*</DIV>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_uppercase_multiline() {
    check(Case {
        source: "<DIV>\n*foo*\n</DIV>",
        expected: "<DIV>\n*foo*\n</DIV>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_raw_with_markdown_blocks() {
    check(Case {
        source: "<div>\n    Not a Markdown paragraph.\n\n    * Not a list item.\n    * Another non-list item.\n\n    Another non-Markdown paragraph.\n</div>",
        expected: "<div>\n    Not a Markdown paragraph.\n\n    * Not a list item.\n    * Another non-list item.\n\n    Another non-Markdown paragraph.\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_script_tags() {
    check(Case {
        source:
            "<script>\n*random stuff* <div> &amp;\n</script>\n\n<style>\n**more stuff**\n</style>",
        expected:
            "<script>\n*random stuff* <div> &amp;\n</script>\n\n<style>\n**more stuff**\n</style>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_startendtag() {
    check(Case {
        source: "<hr>",
        expected: "<hr>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_startendtag_with_attrs() {
    check(Case {
        source: "<hr id=\"foo\" class=\"bar\">",
        expected: "<hr id=\"foo\" class=\"bar\">",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_startendtag_with_space() {
    check(Case {
        source: "<hr >",
        expected: "<hr >",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_stress_comment_handling() {
    check(Case {
        source: "`</` <!-- `<!--[if mso]>` and <!-- </> and `<!--[if mso]>`\n\n<!-- and <!-- `<!--[if mso]>` and </> `</` and `<!--[if mso]>`\n\n<!-- Real comment -->\n\n`<!--[if mso]>` `</` `<!--[if mso]>` and </> <!-- and <!--\n\n</> `<!--[if mso]>` `</` <!--  and <!--  and `<!--[if mso]>`",
        expected: "<p><code>&lt;/</code> &lt;!-- <code>&lt;!--[if mso]&gt;</code> and &lt;!-- &lt;/&gt; and <code>&lt;!--[if mso]&gt;</code></p>\n<p>&lt;!-- and &lt;!-- <code>&lt;!--[if mso]&gt;</code> and &lt;/&gt; <code>&lt;/</code> and <code>&lt;!--[if mso]&gt;</code></p>\n<!-- Real comment -->\n<p><code>&lt;!--[if mso]&gt;</code> <code>&lt;/</code> <code>&lt;!--[if mso]&gt;</code> and &lt;/&gt; &lt;!-- and &lt;!--</p>\n<p>&lt;/&gt; <code>&lt;!--[if mso]&gt;</code> <code>&lt;/</code> &lt;!--  and &lt;!--  and <code>&lt;!--[if mso]&gt;</code></p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_text_links_ignored() {
    check(Case {
        source: "https://example.com\n\nemail@example.com",
        expected: "<p>https://example.com</p>\n<p>email@example.com</p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_unclosed_comment() {
    check(Case {
        source: "<!-- unclosed comment\n\n*not* a comment",
        expected: "<p>&lt;!-- unclosed comment</p>\n<p><em>not</em> a comment</p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_unclosed_endtag() {
    check(Case {
        source: "`</`\n\n<div>\n<!--[if mso]>-->\n<p>foo</p>\n<!--<!endif]-->\n</div>",
        expected: "<p><code>&lt;/</code></p>\n<div>\n<!--[if mso]>-->\n<p>foo</p>\n<!--<!endif]-->\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_unclosed_script_tag() {
    check(Case {
        source: "<script>\n*random stuff* <div> &amp;\n\nStill part of the *script* tag",
        expected: "<script>\n*random stuff* <div> &amp;\n\nStill part of the *script* tag",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_unterminated_endtag() {
    check(Case {
        source: "foo </bar\n\nbaz",
        expected: "<p>foo &lt;/bar</p>\n<p>baz</p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn defaultw_md_in_h_t_m_l_unterminated_endtag_in_code_span() {
    check(Case {
        source: "Run `cmd 2</dev/null` here.\n\nThis paragraph should not disappear.",
        expected: "<p>Run <code>cmd 2&lt;/dev/null</code> here.</p>\n<p>This paragraph should not disappear.</p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

// TestMdInHTML

#[test]
fn md_in_h_t_m_l_complex_nested_case() {
    check(Case {
        source: "<div markdown=\"1\">\n**test**\n<div>\n**test**\n<img src=\"\"/>\n<code>Test</code>\n<span>**test**</span>\n<p>Test 2</p>\n</div>\n</div>",
        expected: "<div>\n<p><strong>test</strong></p>\n<div>\n**test**\n<img src=\"\"/>\n<code>Test</code>\n<span>**test**</span>\n<p>Test 2</p>\n</div>\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_complex_nested_case_whitespace() {
    check(Case {
        source: "Text with space\t\n<div markdown=\"1\">\t\n\n <div>\n**test**\n<img src=\"\"/>\n<code>Test</code>\n<span>**test**</span>\n  <div>With whitespace</div>\n<p>Test 2</p>\n</div>\n**test**\n</div>",
        expected: "<p>Text with space </p>\n<div>\n<div>\n**test**\n<img src=\"\"/>\n<code>Test</code>\n<span>**test**</span>\n  <div>With whitespace</div>\n<p>Test 2</p>\n</div>\n<p><strong>test</strong></p>\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_empty_tags() {
    check(Case {
        source: "<div markdown=\"1\">\n<div></div>\n</div>",
        expected: "<div>\n<div></div>\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_md1_p_i_blank_lines() {
    check(Case {
        source: "<div markdown=\"1\">\n\n<?php print(\"foo\"); ?>\n\n</div>",
        expected: "<div>\n<?php print(\"foo\"); ?>\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_md1_p_i_multiline() {
    check(Case {
        source: "<div markdown=\"1\">\n<?php print(\"foo\"); ?>\n</div>",
        expected: "<div>\n<?php print(\"foo\"); ?>\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_md1_p_i_oneliner() {
    check(Case {
        source: "<div markdown=\"1\"><?php print(\"foo\"); ?></div>",
        expected: "<div>\n<?php print(\"foo\"); ?>\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_md1_code_cdata() {
    check(Case {
        source: "<div class=\"outer\" markdown=\"1\">\n\nCode: `<label><![CDATA[some stuff]]></label>`\n\n</div>\n\n<div class=\"outer\" markdown=\"1\">\n\nHTML: <label><![CDATA[some stuff]]></label>\n\n</div>",
        expected: "<div class=\"outer\">\n<p>Code: <code>&lt;label&gt;&lt;![CDATA[some stuff]]&gt;&lt;/label&gt;</code></p>\n</div>\n<div class=\"outer\">\n<p>HTML: <label><![CDATA[some stuff]]></label></p>\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_md1_code_comment() {
    check(Case {
        source: "<div class=\"outer\" markdown=\"1\">\n\nCode: `<label><!-- **comment** --></label>`\n\n</div>\n\n<div class=\"outer\" markdown=\"1\">\n\nHTML: <label><!-- **comment** --></label>\n\n</div>",
        expected: "<div class=\"outer\">\n<p>Code: <code>&lt;label&gt;&lt;!-- **comment** --&gt;&lt;/label&gt;</code></p>\n</div>\n<div class=\"outer\">\n<p>HTML: <label><!-- **comment** --></label></p>\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_md1_code_pi() {
    check(Case {
        source: "<div class=\"outer\" markdown=\"1\">\n\nCode: `<label><?php # echo '**simple**';?></label>`\n\n</div>\n\n<div class=\"outer\" markdown=\"1\">\n\nHTML: <label><?php # echo '**simple**';?></label>\n\n</div>",
        expected: "<div class=\"outer\">\n<p>Code: <code>&lt;label&gt;&lt;?php # echo '**simple**';?&gt;&lt;/label&gt;</code></p>\n</div>\n<div class=\"outer\">\n<p>HTML: <label><?php # echo '**simple**';?></label></p>\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_md1_code_span() {
    check(Case {
        source: "<div markdown=\"1\">\n`<h1>code span</h1>`\n</div>",
        expected: "<div>\n<p><code>&lt;h1&gt;code span&lt;/h1&gt;</code></p>\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_md1_code_span_oneline() {
    check(Case {
        source: "<div markdown=\"1\">`<h1>code span</h1>`</div>",
        expected: "<div>\n<p><code>&lt;h1&gt;code span&lt;/h1&gt;</code></p>\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_md1_code_span_script_tag() {
    check(Case {
        source: "<div markdown=\"1\">\n`<script>`\n</div>",
        expected: "<div>\n<p><code>&lt;script&gt;</code></p>\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_md1_code_span_unclosed() {
    check(Case {
        source: "<div markdown=\"1\">\n`<p>`\n</div>",
        expected: "<div>\n<p><code>&lt;p&gt;</code></p>\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_md1_code_void_tag() {
    check(Case {
        source: "<div class=\"outer\" markdown=\"1\">\n\nCode: `<label><input/></label>`\n\n</div>\n\n<div class=\"outer\" markdown=\"1\">\n\nHTML: <label><input/></label>\n\n</div>",
        expected: "<div class=\"outer\">\n<p>Code: <code>&lt;label&gt;&lt;input/&gt;&lt;/label&gt;</code></p>\n</div>\n<div class=\"outer\">\n<p>HTML: <label><input/></label></p>\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_md1_code_void_tag_multiline() {
    check(Case {
        source: "<div class=\"outer\" markdown=\"1\">\n\nCode: `\n<label>\n<input/>\n</label>\n`\n\n</div>\n\n<div class=\"outer\" markdown=\"1\">\n\nHTML:\n<label>\n<input/>\n</label>\n\n</div>",
        expected: "<div class=\"outer\">\n<p>Code: <code>&lt;label&gt;\n&lt;input/&gt;\n&lt;/label&gt;</code></p>\n</div>\n<div class=\"outer\">\n<p>HTML:\n<label>\n<input/>\n</label></p>\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_md1_deep_mix() {
    check(Case {
        source: "<div markdown=\"1\">\n\nA _Markdown_ paragraph before a raw child.\n\nA second Markdown paragraph\nwith two lines.\n\n<div markdown=\"1\">\n\nA *raw* child.\n\n<p markdown=\"1\">*foo*</p>\n\nRaw child tail.\n\n</div>\n\nA _Markdown_ tail to the raw child.\n\nA second tail item\nwith two lines.\n\n<p markdown=\"1\">More raw.</p>\n\n</div>",
        expected: "<div>\n<p>A <em>Markdown</em> paragraph before a raw child.</p>\n<p>A second Markdown paragraph\nwith two lines.</p>\n<div>\n<p>A <em>raw</em> child.</p>\n<p><em>foo</em></p>\n<p>Raw child tail.</p>\n</div>\n<p>A <em>Markdown</em> tail to the raw child.</p>\n<p>A second tail item\nwith two lines.</p>\n<p>More raw.</p>\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_md1_div() {
    check(Case {
        source: "<div markdown=\"1\">*foo*</div>",
        expected: "<div>\n<p><em>foo</em></p>\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_md1_div_blank_lines() {
    check(Case {
        source: "<div markdown=\"1\">\n\n*foo*\n\n</div>",
        expected: "<div>\n<p><em>foo</em></p>\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_md1_div_linebreaks() {
    check(Case {
        source: "<div markdown=\"1\">\n*foo*\n</div>",
        expected: "<div>\n<p><em>foo</em></p>\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_md1_div_multi() {
    check(Case {
        source: "<div markdown=\"1\">\n\n*foo*\n\n__bar__\n\n</div>",
        expected: "<div>\n<p><em>foo</em></p>\n<p><strong>bar</strong></p>\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_md1_div_multi_nest() {
    check(Case {
        source: "<div markdown=\"1\">\n\n<div markdown=\"1\">\n<p markdown=\"1\">*foo*</p>\n</div>\n\n</div>",
        expected: "<div>\n<div>\n<p><em>foo</em></p>\n</div>\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_md1_div_nested() {
    check(Case {
        source: "<div markdown=\"1\">\n\n<div markdown=\"1\">\n*foo*\n</div>\n\n</div>",
        expected: "<div>\n<div>\n<p><em>foo</em></p>\n</div>\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_md1_div_raw_inline() {
    check(Case {
        source: "<div markdown=\"1\">\n\n<em>foo</em>\n\n</div>",
        expected: "<div>\n<p><em>foo</em></p>\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_md1_hr_only_end() {
    check(Case {
        source: "*emphasis1*\n</hr>\n*emphasis2*",
        expected: "<p><em>emphasis1</em>\n</hr>\n<em>emphasis2</em></p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_md1_hr_only_start() {
    check(Case {
        source: "*emphasis1*\n<hr markdown=\"1\">\n*emphasis2*",
        expected: "<p><em>emphasis1</em></p>\n<hr>\n<p><em>emphasis2</em></p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_md1_hr_self_close() {
    check(Case {
        source: "*emphasis1*\n<hr markdown=\"1\" />\n*emphasis2*",
        expected: "<p><em>emphasis1</em></p>\n<hr>\n<p><em>emphasis2</em></p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_md1_hr_start_and_end() {
    check(Case {
        source: "*emphasis1*\n<hr markdown=\"1\"></hr>\n*emphasis2*",
        expected: "<p><em>emphasis1</em></p>\n<hr>\n<p></hr>\n<em>emphasis2</em></p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_md1_hr_with_content() {
    check(Case {
        source: "*emphasis1*\n<hr markdown=\"1\">\n**content**\n</hr>\n*emphasis2*",
        expected: "<p><em>emphasis1</em></p>\n<hr>\n<p><strong>content</strong>\n</hr>\n<em>emphasis2</em></p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_md1_in_tail() {
    check(Case {
        source: "<div></div><div markdown=\"1\">\nA _Markdown_ paragraph in an HTML block in tail of previous element.\n</div>",
        expected: "<div></div>\n<div>\n<p>A <em>Markdown</em> paragraph in an HTML block in tail of previous element.</p>\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_md1_intail_md1() {
    check(Case {
        source: "<div markdown=\"1\">*foo*</div><div markdown=\"1\">*bar*</div>",
        expected: "<div>\n<p><em>foo</em></p>\n</div>\n<div>\n<p><em>bar</em></p>\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_md1_mix() {
    check(Case {
        source: "<div markdown=\"1\">\nA _Markdown_ paragraph before a raw child.\n\n<p markdown=\"1\">A *raw* child.</p>\n\nA _Markdown_ tail to the raw child.\n</div>",
        expected: "<div>\n<p>A <em>Markdown</em> paragraph before a raw child.</p>\n<p>A <em>raw</em> child.</p>\n<p>A <em>Markdown</em> tail to the raw child.</p>\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_md1_nested_abbr_ref() {
    check(Case {
        source: "<div markdown=\"1\">\n*[abbr]: Abbreviation\n<div markdown=\"1\">\nabbr\n</div>\n</div>",
        expected: "<div>\n<div>\n<p><abbr title=\"Abbreviation\">abbr</abbr></p>\n</div>\n</div>",
        extensions: &["md_in_html", "abbr"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_md1_nested_comment() {
    check(Case {
        source: "<div markdown=\"1\">\nA *Markdown* paragraph.\n<!-- foobar -->\nA *Markdown* paragraph.\n</div>",
        expected: "<div>\n<p>A <em>Markdown</em> paragraph.</p>\n<!-- foobar -->\n<p>A <em>Markdown</em> paragraph.</p>\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_md1_nested_empty() {
    check(Case {
        source: "<div markdown=\"1\">\nA _Markdown_ paragraph before a raw empty tag.\n\n<img src=\"image.png\" alt=\"An image\" />\n\nA _Markdown_ tail to the raw empty tag.\n</div>",
        expected: "<div>\n<p>A <em>Markdown</em> paragraph before a raw empty tag.</p>\n<p><img src=\"image.png\" alt=\"An image\" /></p>\n<p>A <em>Markdown</em> tail to the raw empty tag.</p>\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_md1_nested_empty_block() {
    check(Case {
        source: "<div markdown=\"1\">\nA _Markdown_ paragraph before a raw empty tag.\n\n<hr />\n\nA _Markdown_ tail to the raw empty tag.\n</div>",
        expected: "<div>\n<p>A <em>Markdown</em> paragraph before a raw empty tag.</p>\n<hr />\n<p>A <em>Markdown</em> tail to the raw empty tag.</p>\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_md1_nested_footnote_ref() {
    check(Case {
        source: "<div markdown=\"1\">\n[^1]: The footnote.\n<div markdown=\"1\">\nParagraph with a footnote.[^1]\n</div>\n</div>",
        expected: "<div>\n<div>\n<p>Paragraph with a footnote.<sup id=\"fnref:1\"><a class=\"footnote-ref\" href=\"#fn:1\">1</a></sup></p>\n</div>\n</div>\n<div class=\"footnote\">\n<hr />\n<ol>\n<li id=\"fn:1\">\n<p>The footnote.&#160;<a class=\"footnote-backref\" href=\"#fnref:1\" title=\"Jump back to footnote 1 in the text\">&#8617;</a></p>\n</li>\n</ol>\n</div>",
        extensions: &["md_in_html", "footnotes"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_md1_nested_in_nomd() {
    check(Case {
        source: "<div>\n<div markdown=\"1\">*foo*</div>\n</div>",
        expected: "<div>\n<div markdown=\"1\">*foo*</div>\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_md1_nested_link_ref() {
    check(Case {
        source: "<div markdown=\"1\">\n[link]: http://example.com\n<div markdown=\"1\">\n[link][link]\n</div>\n</div>",
        expected: "<div>\n<div>\n<p><a href=\"http://example.com\">link</a></p>\n</div>\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_md1_nested_unclosed_p() {
    check(Case {
        source: "<div markdown=\"1\">\n<p markdown=\"1\">_foo_\n<p markdown=\"1\">_bar_\n</div>",
        expected: "<div>\n<p><em>foo</em>\n</p>\n<p><em>bar</em>\n</p>\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_md1_no_blank_line_before() {
    check(Case {
        source: "A _Markdown_ paragraph with no blank line after.\n<div markdown=\"1\">\nA _Markdown_ paragraph in an HTML block with no blank line before.\n</div>",
        expected: "<p>A <em>Markdown</em> paragraph with no blank line after.</p>\n<div>\n<p>A <em>Markdown</em> paragraph in an HTML block with no blank line before.</p>\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_md1_no_line_break() {
    check(Case {
        source: "A _Markdown_ paragraph with <div markdown=\"1\">no _line break_.</div>",
        expected: "<p>A <em>Markdown</em> paragraph with <div markdown=\"1\">no <em>line break</em>.</div></p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_md1_no_quotes() {
    check(Case {
        source: "<p markdown=1>*foo*</p>",
        expected: "<p><em>foo</em></p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_md1_oneliner_block() {
    check(Case {
        source: "<div class=\"outer\" markdown=\"block\"><div class=\"inner\" markdown=\"block\">*foo*</div></div>",
        expected: "<div class=\"outer\">\n<div class=\"inner\">\n<p><em>foo</em></p>\n</div>\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_md1_oneliner_block_complex_fail() {
    check(Case {
        source: "<div class=\"a\" markdown>**strong**<div class=\"b\" markdown>**strong**</div></div>",
        expected: "<div class=\"a\">\n<p><strong>strong</strong><div class=\"b\" markdown><strong>strong</strong></p>\n</div>\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_md1_oneliner_block_complex_start_tail() {
    check(Case {
        source: "<div class=\"a\" markdown><div class=\"b\" markdown>**foo**</div><div class=\"c\" markdown>*bar*</div><div class=\"d\">*not md*</div></div>",
        expected: "<div class=\"a\">\n<div class=\"b\">\n<p><strong>foo</strong></p>\n</div>\n<div class=\"c\">\n<p><em>bar</em></p>\n</div>\n<div class=\"d\">*not md*</div>\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_md1_oneliner_block_mixed() {
    check(Case {
        source: "<div class=\"a\" markdown=\"block\"><div class=\"b\" markdown=\"block\">\n\n<div class=\"c\" markdown=\"block\"><div class=\"d\" markdown=\"block\">\n*foo*\n</div></div>\n\n</div></div>",
        expected: "<div class=\"a\">\n<div class=\"b\">\n<div class=\"c\">\n<div class=\"d\">\n<p><em>foo</em></p>\n</div>\n</div>\n</div>\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_md1_oneliner_block_span() {
    check(Case {
        source: "<div class=\"outer\" markdown=\"block\"><div class=\"inner\" markdown=\"span\">*foo*</div></div>",
        expected: "<div class=\"outer\">\n<div class=\"inner\"><em>foo</em></div>\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_md1_oneliner_block_span_start() {
    check(Case {
        source: "<div class=\"outer\" markdown=\"block\"><div class=\"inner\" markdown=\"span\">\n*foo*\n</div></div>",
        expected: "<div class=\"outer\">\n<div class=\"inner\">\n<em>foo</em>\n</div>\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_md1_oneliner_block_start() {
    check(Case {
        source: "<div class=\"outer\" markdown=\"block\"><div class=\"inner\" markdown=\"block\">\n*foo*\n</div></div>",
        expected: "<div class=\"outer\">\n<div class=\"inner\">\n<p><em>foo</em></p>\n</div>\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_md1_oneliner_block_tail() {
    check(Case {
        source: "<div class=\"a\" markdown=\"block\"><div class=\"b\" markdown=\"block\">\n**foo**\n</div><div class=\"c\" markdown=\"block\"><div class=\"d\" markdown=\"block\">\n*bar*\n</div></div></div>",
        expected: "<div class=\"a\">\n<div class=\"b\">\n<p><strong>foo</strong></p>\n</div>\n<div class=\"c\">\n<div class=\"d\">\n<p><em>bar</em></p>\n</div>\n</div>\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_md1_oneliner_span_block_start() {
    check(Case {
        source: "<div class=\"outer\" markdown=\"span\"><div class=\"inner\" markdown=\"block\">\n*foo*\n</div>\n*foo*\n</div>",
        expected: "<div class=\"outer\">\n<div class=\"inner\">\n<em>foo</em>\n</div>\n\n<em>foo</em></div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_md1_orphan_endtag() {
    check(Case {
        source: "<div markdown=\"1\">\n\n_foo_\n\n</p>\n\n_bar_\n\n</div>",
        expected: "<div>\n<p><em>foo</em></p>\n</p>\n<p><em>bar</em></p>\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_md1_p_blank_lines() {
    check(Case {
        source: "<p markdown=\"1\">\n\n*foo*\n\n</p>",
        expected: "<p>\n\n<em>foo</em>\n\n</p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_md1_p_linebreaks() {
    check(Case {
        source: "<p markdown=\"1\">\n*foo*\n</p>",
        expected: "<p>\n<em>foo</em>\n</p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_md1_paragraph() {
    check(Case {
        source: "<p markdown=\"1\">*foo*</p>",
        expected: "<p><em>foo</em></p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_md1_preserve_attrs() {
    check(Case {
        source: "<div markdown=\"1\" id=\"parent\">\n\n<div markdown=\"1\" class=\"foo\">\n<p markdown=\"1\" class=\"bar baz\">*foo*</p>\n</div>\n\n</div>",
        expected: "<div id=\"parent\">\n<div class=\"foo\">\n<p class=\"bar baz\"><em>foo</em></p>\n</div>\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_md1_single_quotes() {
    check(Case {
        source: "<p markdown='1'>*foo*</p>",
        expected: "<p><em>foo</em></p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_md1_unclosed_div() {
    check(Case {
        source: "<div markdown=\"1\">\n\n_foo_\n\n<div class=\"unclosed\">\n\n_bar_\n\n</div>",
        expected: "<div>\n<p><em>foo</em></p>\n<div class=\"unclosed\">\n\n_bar_\n\n</div>\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_md1_unclosed_p() {
    check(Case {
        source: "<p markdown=\"1\">_foo_\n<p markdown=\"1\">_bar_",
        expected: "<p><em>foo</em>\n</p>\n<p><em>bar</em>\n\n</p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_md_block_after_span_nested_in_block() {
    check(Case {
        source: "<div markdown=\"block\">\n<div markdown=\"span\">*foo*</div>\n<div markdown=\"block\">*bar*</div>\n</div>",
        expected: "<div>\n<div><em>foo</em></div>\n<div>\n<p><em>bar</em></p>\n</div>\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_md_block_div() {
    check(Case {
        source: "<div markdown=\"block\">*foo*</div>",
        expected: "<div>\n<p><em>foo</em></p>\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_md_block_nested_in_span() {
    check(Case {
        source: "<div markdown=\"span\">\n<div markdown=\"block\">*foo*</div>\n</div>",
        expected: "<div>\n<div><em>foo</em></div>\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_md_block_paragraph() {
    check(Case {
        source: "<p markdown=\"block\">*foo*</p>",
        expected: "<p>\n<p><em>foo</em></p>\n</p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_md_no_value() {
    check(Case {
        source: "<p markdown>*foo*</p>",
        expected: "<p><em>foo</em></p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_md_span_div() {
    check(Case {
        source: "<div markdown=\"span\">*foo*</div>",
        expected: "<div><em>foo</em></div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_md_span_nested_in_block() {
    check(Case {
        source: "<div markdown=\"block\">\n<div markdown=\"span\">*foo*</div>\n</div>",
        expected: "<div>\n<div><em>foo</em></div>\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_md_span_paragraph() {
    check(Case {
        source: "<p markdown=\"span\">*foo*</p>",
        expected: "<p><em>foo</em></p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_no_md1_hr_with_content() {
    check(Case {
        source: "*emphasis1*\n<hr>\n**content**\n</hr>\n*emphasis2*",
        expected: "<p><em>emphasis1</em></p>\n<hr>\n<p><strong>content</strong>\n</hr>\n<em>emphasis2</em></p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_no_md1_nest() {
    check(Case {
        source: "<div markdown=\"1\">\nA _Markdown_ paragraph before a raw child.\n\n<p>A *raw* child.</p>\n\nA _Markdown_ tail to the raw child.\n</div>",
        expected: "<div>\n<p>A <em>Markdown</em> paragraph before a raw child.</p>\n<p>A *raw* child.</p>\n<p>A <em>Markdown</em> tail to the raw child.</p>\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_no_md1_paragraph() {
    check(Case {
        source: "<p>*foo*</p>",
        expected: "<p>*foo*</p>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_nomd_nested_in_md1() {
    check(Case {
        source: "<div markdown=\"1\">\n*foo*\n<div>\n*foo*\n<p>*bar*</p>\n*baz*\n</div>\n*bar*\n</div>",
        expected: "<div>\n<p><em>foo</em></p>\n<div>\n*foo*\n<p>*bar*</p>\n*baz*\n</div>\n<p><em>bar</em></p>\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_noname_tag() {
    check(Case {
        source: "<div markdown>\n</>\n</div>",
        expected: "<div>\n<p>&lt;/&gt;</p>\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_orphan_end_tag_in_raw_html() {
    check(Case {
        source: "<div markdown=\"1\">\n<div>\nTest\n\n</pre>\n\nTest\n</div>\n</div>",
        expected: "<div>\n<div>\nTest\n\n</pre>\n\nTest\n</div>\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}

#[test]
fn md_in_h_t_m_l_trailing_content_after_tag_in_md_block() {
    check(Case {
        source: "<div markdown>\n<div class=\"circle\"></div>AAAAA<div class=\"circle\"></div>\n</div>",
        expected: "<div>\n<div class=\"circle\"></div>\n<p>AAAAA<div class=\"circle\"></p>\n</div>\n</div>",
        extensions: &["md_in_html"],
        ..Case::new()
    });
}
