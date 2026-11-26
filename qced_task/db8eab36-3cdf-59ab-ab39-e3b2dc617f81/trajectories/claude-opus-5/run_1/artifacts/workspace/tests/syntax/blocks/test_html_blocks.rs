//! Ported from `tests/test_syntax/blocks/test_html_blocks.py`.

use super::super::support::{check, Case};

// TestHTMLBlocks

#[test]
fn additional_tail_cases() {
    check(Case {
        source: "`</dev` z > q\n\n`</ab c` z\n\n`</dev/` > q\n\n`</dev/null` z > q\n\n`</ab c>` z",
        expected: "<p><code>&lt;/dev</code> z &gt; q</p>\n<p><code>&lt;/ab c</code> z</p>\n<p><code>&lt;/dev/</code> &gt; q</p>\n<p><code>&lt;/dev/null</code> z &gt; q</p>\n<p><code>&lt;/ab c&gt;</code> z</p>",
        ..Case::new()
    });
}

#[test]
fn adjacent_raw_blocks() {
    check(Case {
        source: "<p>A raw paragraph.</p>\n<p>A second raw paragraph.</p>",
        expected: "<p>A raw paragraph.</p>\n<p>A second raw paragraph.</p>",
        ..Case::new()
    });
}

#[test]
fn adjacent_raw_blocks_with_blank_lines() {
    check(Case {
        source: "<p>A raw paragraph.</p>\n\n<p>A second raw paragraph.</p>",
        expected: "<p>A raw paragraph.</p>\n\n<p>A second raw paragraph.</p>",
        ..Case::new()
    });
}

#[test]
fn amperstand() {
    check(Case {
        source: "AT&T & AT&amp;T",
        expected: "<p>AT&amp;T &amp; AT&amp;T</p>",
        ..Case::new()
    });
}

#[test]
fn auto_links_dont_break_parser() {
    check(Case {
        source: "<https://example.com>\n\n<email@example.com>",
        expected: "<p><a href=\"https://example.com\">https://example.com</a></p>\n<p><a href=\"&#109;&#97;&#105;&#108;&#116;&#111;&#58;&#101;&#109;&#97;&#105;&#108;&#64;&#101;&#120;&#97;&#109;&#112;&#108;&#101;&#46;&#99;&#111;&#109;\">&#101;&#109;&#97;&#105;&#108;&#64;&#101;&#120;&#97;&#109;&#112;&#108;&#101;&#46;&#99;&#111;&#109;</a></p>",
        ..Case::new()
    });
}

#[test]
fn blank_lines_in_raw() {
    check(Case {
        source: "<p>\n\n    A raw paragraph...\n\n    with many blank lines.\n\n</p>",
        expected: "<p>\n\n    A raw paragraph...\n\n    with many blank lines.\n\n</p>",
        ..Case::new()
    });
}

#[test]
fn bogus_comment() {
    check(Case {
        source: "<!invalid>",
        expected: "<p>&lt;!invalid&gt;</p>",
        ..Case::new()
    });
}

#[test]
fn bogus_comment_endtag() {
    check(Case {
        source: "</#invalid>",
        expected: "<p>&lt;/#invalid&gt;</p>",
        ..Case::new()
    });
}

#[test]
fn charref() {
    check(Case {
        source: "&sect;",
        expected: "<p>&sect;</p>",
        ..Case::new()
    });
}

#[test]
fn closed_startendtag() {
    check(Case {
        source: "<hr />",
        expected: "<hr />",
        ..Case::new()
    });
}

#[test]
fn closed_startendtag_with_attrs() {
    check(Case {
        source: "<hr id=\"foo\" class=\"bar\" />",
        expected: "<hr id=\"foo\" class=\"bar\" />",
        ..Case::new()
    });
}

#[test]
fn closed_startendtag_without_space() {
    check(Case {
        source: "<hr/>",
        expected: "<hr/>",
        ..Case::new()
    });
}

#[test]
fn code_span() {
    check(Case {
        source: "`<p>code span</p>`",
        expected: "<p><code>&lt;p&gt;code span&lt;/p&gt;</code></p>",
        ..Case::new()
    });
}

#[test]
fn code_span_open_gt() {
    check(Case {
        source: "*bar* `<` *foo*",
        expected: "<p><em>bar</em> <code>&lt;</code> <em>foo</em></p>",
        ..Case::new()
    });
}

#[test]
fn comment_after_closed_inline_html() {
    check(Case {
        source: "<span>foo</span>\n<!-- comment -->",
        expected: "<p><span>foo</span></p>\n<!-- comment -->",
        ..Case::new()
    });
}

#[test]
fn comment_after_unclosed_inline_html() {
    check(Case {
        source: "<span>foo\n<!-- comment -->",
        expected: "<p><span>foo</p>\n<!-- comment -->",
        ..Case::new()
    });
}

#[test]
fn comment_after_unclosed_inline_tag_in_code_span() {
    check(Case {
        source: "Use `<b>` for bold.\n<!-- comment -->",
        expected: "<p>Use <code>&lt;b&gt;</code> for bold.</p>\n<!-- comment -->",
        ..Case::new()
    });
}

#[test]
fn comment_after_void_inline_html() {
    check(Case {
        source: "<img src=\"a.png\">\n<!-- comment -->",
        expected: "<p><img src=\"a.png\"></p>\n<!-- comment -->",
        ..Case::new()
    });
}

#[test]
fn comment_in_code_block() {
    check(Case {
        source: "    <!-- *foo* -->",
        expected: "<pre><code>&lt;!-- *foo* --&gt;\n</code></pre>",
        ..Case::new()
    });
}

#[test]
fn comment_in_code_span() {
    check(Case {
        source: "`<!-- *foo* -->`",
        expected: "<p><code>&lt;!-- *foo* --&gt;</code></p>",
        ..Case::new()
    });
}

#[test]
fn comment_in_inline_html_after_blank_line() {
    check(Case {
        source: "<span>\n\n<!-- comment -->\n\n</span>",
        expected: "<p><span></p>\n<!-- comment -->\n\n<p></span></p>",
        ..Case::new()
    });
}

#[test]
fn comment_in_inline_html_own_line() {
    check(Case {
        source: "<span>\n<!-- comment -->\n</span>",
        expected: "<p><span>\n<!-- comment -->\n</span></p>",
        ..Case::new()
    });
}

#[test]
fn comment_in_inline_html_own_line_before_endtag() {
    check(Case {
        source: "<span>\n<!-- comment --></span>",
        expected: "<p><span>\n<!-- comment --></span></p>",
        ..Case::new()
    });
}

#[test]
fn comment_in_inline_html_same_line_as_start_tag() {
    check(Case {
        source: "<span><!-- comment -->\n</span>",
        expected: "<p><span><!-- comment -->\n</span></p>",
        ..Case::new()
    });
}

#[test]
fn comment_with_blank_line_in_inline_html() {
    check(Case {
        source: "<span>\n<!--\nmulti\n\nline\n-->\n</span>",
        expected: "<p><span></p>\n<!--\nmulti\n\nline\n-->\n<p></span></p>",
        ..Case::new()
    });
}

#[test]
fn entityref() {
    check(Case {
        source: "&#167;",
        expected: "<p>&#167;</p>",
        ..Case::new()
    });
}

#[test]
fn hr_only_end() {
    check(Case {
        source: "*emphasis1*\n</hr>\n*emphasis2*",
        expected: "<p><em>emphasis1</em>\n</hr>\n<em>emphasis2</em></p>",
        ..Case::new()
    });
}

#[test]
fn hr_only_start() {
    check(Case {
        source: "*emphasis1*\n<hr>\n*emphasis2*",
        expected: "<p><em>emphasis1</em></p>\n<hr>\n<p><em>emphasis2</em></p>",
        ..Case::new()
    });
}

#[test]
fn hr_self_close() {
    check(Case {
        source: "*emphasis1*\n<hr/>\n*emphasis2*",
        expected: "<p><em>emphasis1</em></p>\n<hr/>\n<p><em>emphasis2</em></p>",
        ..Case::new()
    });
}

#[test]
fn hr_start_and_end() {
    check(Case {
        source: "*emphasis1*\n<hr></hr>\n*emphasis2*",
        expected: "<p><em>emphasis1</em></p>\n<hr>\n<p></hr>\n<em>emphasis2</em></p>",
        ..Case::new()
    });
}

#[test]
fn hr_with_content() {
    check(Case {
        source: "*emphasis1*\n<hr>\n**content**\n</hr>\n*emphasis2*",
        expected: "<p><em>emphasis1</em></p>\n<hr>\n<p><strong>content</strong>\n</hr>\n<em>emphasis2</em></p>",
        ..Case::new()
    });
}

#[test]
fn inline_script_tags() {
    check(Case {
        source: "Text `<script>` more *text*.\n\n<div>\n*foo*\n</div>\n\n<div>\n\nbar\n\n</div>\n\nA new paragraph with a closing `</script>` tag.",
        expected: "<p>Text <code>&lt;script&gt;</code> more <em>text</em>.</p>\n<div>\n*foo*\n</div>\n\n<div>\n\nbar\n\n</div>\n\n<p>A new paragraph with a closing <code>&lt;/script&gt;</code> tag.</p>",
        ..Case::new()
    });
}

#[test]
fn invalid_comment_end() {
    check(Case {
        source: "<!-- This comment is malformed and never closes -- >\nSome content after the bad comment.",
        expected: "<p>&lt;!-- This comment is malformed and never closes -- &gt;\nSome content after the bad comment.</p>",
        ..Case::new()
    });
}

#[test]
fn issue_1590() {
    check(Case {
        source: "<table>\n<!--[if mso]>-->\n<td>foo</td>\n<!--<!endif]-->\n<td>bar</td>\n</table>",
        expected:
            "<table>\n<!--[if mso]>-->\n<td>foo</td>\n<!--<!endif]-->\n<td>bar</td>\n</table>",
        ..Case::new()
    });
}

#[test]
fn multiline_attributes() {
    check(Case {
        source: "<div id=\"foo\"\n     class=\"bar\">\n    text\n</div>\n\n<hr class=\"foo\"\n    id=\"bar\" >",
        expected: "<div id=\"foo\"\n     class=\"bar\">\n    text\n</div>\n\n<hr class=\"foo\"\n    id=\"bar\" >",
        ..Case::new()
    });
}

#[test]
fn multiline_markdown_with_code_span() {
    check(Case {
        source: "A paragraph with a block-level\n`<p>code span</p>`, which is\nat the start of a line.",
        expected: "<p>A paragraph with a block-level\n<code>&lt;p&gt;code span&lt;/p&gt;</code>, which is\nat the start of a line.</p>",
        ..Case::new()
    });
}

#[test]
fn multiline_raw() {
    check(Case {
        source: "<p>\n    A raw paragraph\n    with multiple lines.\n</p>",
        expected: "<p>\n    A raw paragraph\n    with multiple lines.\n</p>",
        ..Case::new()
    });
}

#[test]
fn multiple_bogus_comments_no_hang() {
    check(Case {
        source: "`</` and `</`",
        expected: "<p><code>&lt;/</code> and <code>&lt;/</code></p>",
        ..Case::new()
    });
}

#[test]
fn multiple_raw_single_line() {
    check(Case {
        source: "<p>*foo*</p><div>*bar*</div>",
        expected: "<p>*foo*</p>\n<div>*bar*</div>",
        ..Case::new()
    });
}

#[test]
fn multiple_raw_single_line_with_pi() {
    check(Case {
        source: "<p>*foo*</p><?php echo '>'; ?>",
        expected: "<p>*foo*</p>\n<?php echo '>'; ?>",
        ..Case::new()
    });
}

#[test]
fn multiple_unclosed_comments_no_hang() {
    check(Case {
        source: "<!-- and <!--",
        expected: "<p>&lt;!-- and &lt;!--</p>",
        ..Case::new()
    });
}

#[test]
fn nested_charref() {
    check(Case {
        source: "<p>&sect;</p>",
        expected: "<p>&sect;</p>",
        ..Case::new()
    });
}

#[test]
fn nested_closed_startendtag() {
    check(Case {
        source: "<div><hr /></div>",
        expected: "<div><hr /></div>",
        ..Case::new()
    });
}

#[test]
fn nested_entityref() {
    check(Case {
        source: "<p>&#167;</p>",
        expected: "<p>&#167;</p>",
        ..Case::new()
    });
}

#[test]
fn nested_indented_raw_block() {
    check(Case {
        source: "<div>\n    <p>A raw paragraph.</p>\n</div>",
        expected: "<div>\n    <p>A raw paragraph.</p>\n</div>",
        ..Case::new()
    });
}

#[test]
fn nested_inline_one_line() {
    check(Case {
        source: "<p><em>foo</em><br></p>",
        expected: "<p><em>foo</em><br></p>",
        ..Case::new()
    });
}

#[test]
fn nested_raw_block() {
    check(Case {
        source: "<div>\n<p>A raw paragraph.</p>\n</div>",
        expected: "<div>\n<p>A raw paragraph.</p>\n</div>",
        ..Case::new()
    });
}

#[test]
fn nested_raw_blocks() {
    check(Case {
        source: "<div>\n<p>A raw paragraph.</p>\n<p>A second raw paragraph.</p>\n</div>",
        expected: "<div>\n<p>A raw paragraph.</p>\n<p>A second raw paragraph.</p>\n</div>",
        ..Case::new()
    });
}

#[test]
fn nested_raw_blocks_with_blank_lines() {
    check(Case {
        source: "<div>\n\n<p>A raw paragraph.</p>\n\n<p>A second raw paragraph.</p>\n\n</div>",
        expected: "<div>\n\n<p>A raw paragraph.</p>\n\n<p>A second raw paragraph.</p>\n\n</div>",
        ..Case::new()
    });
}

#[test]
fn nested_raw_one_line() {
    check(Case {
        source: "<div><p>*foo*</p></div>",
        expected: "<div><p>*foo*</p></div>",
        ..Case::new()
    });
}

#[test]
fn nested_startendtag() {
    check(Case {
        source: "<div><hr></div>",
        expected: "<div><hr></div>",
        ..Case::new()
    });
}

#[test]
fn no_hang_issue_1586() {
    check(Case {
        source: "Test `<!--[if mso]>` and `<!--[if !mso]>`",
        expected:
            "<p>Test <code>&lt;!--[if mso]&gt;</code> and <code>&lt;!--[if !mso]&gt;</code></p>",
        ..Case::new()
    });
}

#[test]
fn noname_tag() {
    check(Case {
        source: "<div>\n</>\n</div>",
        expected: "<div>\n</>\n</div>",
        ..Case::new()
    });
}

#[test]
fn not_actually_cdata() {
    check(Case {
        source: "<![",
        expected: "<p>&lt;![</p>",
        ..Case::new()
    });
}

#[test]
fn raw_attributes() {
    check(Case {
        source: "<p id=\"foo\", class=\"bar baz\", style=\"margin: 15px; line-height: 1.5; text-align: center;\">text</p>",
        expected: "<p id=\"foo\", class=\"bar baz\", style=\"margin: 15px; line-height: 1.5; text-align: center;\">text</p>",
        ..Case::new()
    });
}

#[test]
fn raw_attributes_nested() {
    check(Case {
        source: "<div id=\"foo, class=\"bar\", style=\"background: #ffe7e8; border: 2px solid #e66465;\">\n    <p id=\"baz\", style=\"margin: 15px; line-height: 1.5; text-align: center;\">\n        <img scr=\"../foo.jpg\" title=\"with 'quoted' text.\" valueless_attr weirdness=\"<i>foo</i>\" />\n    </p>\n</div>",
        expected: "<div id=\"foo, class=\"bar\", style=\"background: #ffe7e8; border: 2px solid #e66465;\">\n    <p id=\"baz\", style=\"margin: 15px; line-height: 1.5; text-align: center;\">\n        <img scr=\"../foo.jpg\" title=\"with 'quoted' text.\" valueless_attr weirdness=\"<i>foo</i>\" />\n    </p>\n</div>",
        ..Case::new()
    });
}

#[test]
fn raw_block_preceded_by_markdown_code_span_with_unclosed_block_tag() {
    check(Case {
        source: "A paragraph with a block-level code span: `<div>`.\n\n<p>*not markdown*</p>\n\nThis is *markdown*",
        expected: "<p>A paragraph with a block-level code span: <code>&lt;div&gt;</code>.</p>\n<p>*not markdown*</p>\n\n<p>This is <em>markdown</em></p>",
        ..Case::new()
    });
}

#[test]
fn raw_cdata_code_span() {
    check(Case {
        source: "`<![`\n\n<div>\nfoo\n</div>",
        expected: "<p><code>&lt;![</code></p>\n<div>\nfoo\n</div>",
        ..Case::new()
    });
}

#[test]
fn raw_cdata_indented() {
    check(Case {
        source: "<![CDATA[\n\n    document.write(\">\");\n\n]]>",
        expected: "<![CDATA[\n\n    document.write(\">\");\n\n]]>",
        ..Case::new()
    });
}

#[test]
fn raw_cdata_one_line() {
    check(Case {
        source: "<![CDATA[ document.write(\">\"); ]]>",
        expected: "<![CDATA[ document.write(\">\"); ]]>",
        ..Case::new()
    });
}

#[test]
fn raw_cdata_one_line_followed_by_text() {
    check(Case {
        source: "<![CDATA[ document.write(\">\"); ]]>*bar*",
        expected: "<![CDATA[ document.write(\">\"); ]]>\n<p><em>bar</em></p>",
        ..Case::new()
    });
}

#[test]
fn raw_cdata_with_blank_lines() {
    check(Case {
        source: "<![CDATA[\n\ndocument.write(\">\");\n\n]]>",
        expected: "<![CDATA[\n\ndocument.write(\">\");\n\n]]>",
        ..Case::new()
    });
}

#[test]
fn raw_comment_indented() {
    check(Case {
        source: "<!--\n\n    *foo*\n\n-->",
        expected: "<!--\n\n    *foo*\n\n-->",
        ..Case::new()
    });
}

#[test]
fn raw_comment_indented_with_tag() {
    check(Case {
        source: "<!--\n\n    <tag>\n\n-->",
        expected: "<!--\n\n    <tag>\n\n-->",
        ..Case::new()
    });
}

#[test]
fn raw_comment_nested() {
    check(Case {
        source: "<div>\n<!-- *foo* -->\n</div>",
        expected: "<div>\n<!-- *foo* -->\n</div>",
        ..Case::new()
    });
}

#[test]
fn raw_comment_one_line() {
    check(Case {
        source: "<!-- *foo* -->",
        expected: "<!-- *foo* -->",
        ..Case::new()
    });
}

#[test]
fn raw_comment_one_line_followed_by_html() {
    check(Case {
        source: "<!-- *foo* --><p>*bar*</p>",
        expected: "<!-- *foo* -->\n<p>*bar*</p>",
        ..Case::new()
    });
}

#[test]
fn raw_comment_one_line_followed_by_text() {
    check(Case {
        source: "<!-- *foo* -->*bar*",
        expected: "<!-- *foo* -->\n<p><em>bar</em></p>",
        ..Case::new()
    });
}

#[test]
fn raw_comment_one_line_with_tag() {
    check(Case {
        source: "<!-- <tag> -->",
        expected: "<!-- <tag> -->",
        ..Case::new()
    });
}

#[test]
fn raw_comment_trailing_whitespace() {
    check(Case {
        source: "<!-- *foo* --> ",
        expected: "<!-- *foo* -->",
        ..Case::new()
    });
}

#[test]
fn raw_comment_with_blank_lines() {
    check(Case {
        source: "<!--\n\n*foo*\n\n-->",
        expected: "<!--\n\n*foo*\n\n-->",
        ..Case::new()
    });
}

#[test]
fn raw_comment_with_blank_lines_first_line() {
    check(Case {
        source: "<!-- *foo*\n\n-->",
        expected: "<!-- *foo*\n\n-->",
        ..Case::new()
    });
}

#[test]
fn raw_comment_with_blank_lines_last_line() {
    check(Case {
        source: "<!--\n\n*foo* -->",
        expected: "<!--\n\n*foo* -->",
        ..Case::new()
    });
}

#[test]
fn raw_comment_with_blank_lines_with_tag() {
    check(Case {
        source: "<!--\n\n<tag>\n\n-->",
        expected: "<!--\n\n<tag>\n\n-->",
        ..Case::new()
    });
}

#[test]
fn raw_declaration_code_span() {
    check(Case {
        source: "`<!`\n\n<div>\nfoo\n</div>",
        expected: "<p><code>&lt;!</code></p>\n<div>\nfoo\n</div>",
        ..Case::new()
    });
}

#[test]
fn raw_declaration_one_line() {
    check(Case {
        source: "<!DOCTYPE html>",
        expected: "<!DOCTYPE html>",
        ..Case::new()
    });
}

#[test]
fn raw_declaration_one_line_followed_by_text() {
    check(Case {
        source: "<!DOCTYPE html>*bar*",
        expected: "<!DOCTYPE html>\n<p><em>bar</em></p>",
        ..Case::new()
    });
}

#[test]
fn raw_empty() {
    check(Case {
        source: "<p></p>",
        expected: "<p></p>",
        ..Case::new()
    });
}

#[test]
fn raw_empty_blank_line() {
    check(Case {
        source: "<p>\n\n</p>",
        expected: "<p>\n\n</p>",
        ..Case::new()
    });
}

#[test]
fn raw_empty_newline() {
    check(Case {
        source: "<p>\n</p>",
        expected: "<p>\n</p>",
        ..Case::new()
    });
}

#[test]
fn raw_empty_space() {
    check(Case {
        source: "<p> </p>",
        expected: "<p> </p>",
        ..Case::new()
    });
}

#[test]
fn raw_html5() {
    check(Case {
        source: "<section>\n    <header>\n        <hgroup>\n            <h1>Hello :-)</h1>\n        </hgroup>\n    </header>\n    <figure>\n        <img src=\"image.png\" alt=\"\" />\n        <figcaption>Caption</figcaption>\n    </figure>\n    <footer>\n        <p>Some footer</p>\n    </footer>\n</section>",
        expected: "<section>\n    <header>\n        <hgroup>\n            <h1>Hello :-)</h1>\n        </hgroup>\n    </header>\n    <figure>\n        <img src=\"image.png\" alt=\"\" />\n        <figcaption>Caption</figcaption>\n    </figure>\n    <footer>\n        <p>Some footer</p>\n    </footer>\n</section>",
        ..Case::new()
    });
}

#[test]
fn raw_indent_four_spaces() {
    check(Case {
        source: "    <p>code block</p>",
        expected: "<pre><code>&lt;p&gt;code block&lt;/p&gt;\n</code></pre>",
        ..Case::new()
    });
}

#[test]
fn raw_indent_one_space() {
    check(Case {
        source: " <p>A *raw* paragraph.</p>",
        expected: "<p>A *raw* paragraph.</p>",
        ..Case::new()
    });
}

#[test]
fn raw_indent_three_spaces() {
    check(Case {
        source: "   <p>A *raw* paragraph.</p>",
        expected: "<p>A *raw* paragraph.</p>",
        ..Case::new()
    });
}

#[test]
fn raw_indent_two_spaces() {
    check(Case {
        source: "  <p>A *raw* paragraph.</p>",
        expected: "<p>A *raw* paragraph.</p>",
        ..Case::new()
    });
}

#[test]
fn raw_missing_close_bracket() {
    check(Case {
        source: "<foo",
        expected: "<p>&lt;foo</p>",
        ..Case::new()
    });
}

#[test]
fn raw_multiline_cdata() {
    check(Case {
        source: "<![CDATA[\ndocument.write(\">\");\n]]>",
        expected: "<![CDATA[\ndocument.write(\">\");\n]]>",
        ..Case::new()
    });
}

#[test]
fn raw_multiline_comment() {
    check(Case {
        source: "<!--\n*foo*\n-->",
        expected: "<!--\n*foo*\n-->",
        ..Case::new()
    });
}

#[test]
fn raw_multiline_comment_first_line() {
    check(Case {
        source: "<!-- *foo*\n-->",
        expected: "<!-- *foo*\n-->",
        ..Case::new()
    });
}

#[test]
fn raw_multiline_comment_last_line() {
    check(Case {
        source: "<!--\n*foo* -->",
        expected: "<!--\n*foo* -->",
        ..Case::new()
    });
}

#[test]
fn raw_multiline_comment_with_tag() {
    check(Case {
        source: "<!--\n<tag>\n-->",
        expected: "<!--\n<tag>\n-->",
        ..Case::new()
    });
}

#[test]
fn raw_multiline_declaration() {
    check(Case {
        source: "<!DOCTYPE html PUBLIC\n  \"-//W3C//DTD XHTML 1.1//EN\"\n  \"http://www.w3.org/TR/xhtml11/DTD/xhtml11.dtd\">",
        expected: "<!DOCTYPE html PUBLIC\n  \"-//W3C//DTD XHTML 1.1//EN\"\n  \"http://www.w3.org/TR/xhtml11/DTD/xhtml11.dtd\">",
        ..Case::new()
    });
}

#[test]
fn raw_multiline_processing_instruction() {
    check(Case {
        source: "<?php\necho '>';\n?>",
        expected: "<?php\necho '>';\n?>",
        ..Case::new()
    });
}

#[test]
fn raw_multiple_p_no_end_tag() {
    check(Case {
        source: "<p>*text*'\n\n<p>more *text*",
        expected: "<p>*text*'\n\n<p>more *text*",
        ..Case::new()
    });
}

#[test]
fn raw_nested_inline() {
    check(Case {
        source: "<div>\n    <p>\n        <span>*text*</span>\n    </p>\n</div>",
        expected: "<div>\n    <p>\n        <span>*text*</span>\n    </p>\n</div>",
        ..Case::new()
    });
}

#[test]
fn raw_nested_inline_with_blank_lines() {
    check(Case {
        source: "<div>\n\n    <p>\n\n        <span>*text*</span>\n\n    </p>\n\n</div>",
        expected: "<div>\n\n    <p>\n\n        <span>*text*</span>\n\n    </p>\n\n</div>",
        ..Case::new()
    });
}

#[test]
fn raw_nested_p_no_end_tag() {
    check(Case {
        source: "<div><p>*text*</div>",
        expected: "<div><p>*text*</div>",
        ..Case::new()
    });
}

#[test]
fn raw_one_line_followed_by_span() {
    check(Case {
        source: "<p>*foo*</p><span>*bar*</span>",
        expected: "<p>*foo*</p>\n<p><span><em>bar</em></span></p>",
        ..Case::new()
    });
}

#[test]
fn raw_one_line_followed_by_text() {
    check(Case {
        source: "<p>*foo*</p>*bar*",
        expected: "<p>*foo*</p>\n<p><em>bar</em></p>",
        ..Case::new()
    });
}

#[test]
fn raw_open_bracket_followed_by_space() {
    check(Case {
        source: "< foo",
        expected: "<p>&lt; foo</p>",
        ..Case::new()
    });
}

#[test]
fn raw_open_bracket_only() {
    check(Case {
        source: "<",
        expected: "<p>&lt;</p>",
        ..Case::new()
    });
}

#[test]
fn raw_p_no_end_tag() {
    check(Case {
        source: "<p>*text*",
        expected: "<p>*text*",
        ..Case::new()
    });
}

#[test]
fn raw_p_no_end_tag_followed_by_blank_line() {
    check(Case {
        source: "<p>*raw text*'\n\nStill part of *raw* text.",
        expected: "<p>*raw text*'\n\nStill part of *raw* text.",
        ..Case::new()
    });
}

#[test]
fn raw_paragraph() {
    check(Case {
        source: "<p>A raw paragraph.</p>",
        expected: "<p>A raw paragraph.</p>",
        ..Case::new()
    });
}

#[test]
fn raw_pre_tag() {
    check(Case {
        source: "Preserve whitespace in raw html\n\n<pre>\nclass Foo():\n    bar = 'bar'\n\n    @property\n    def baz(self):\n        return self.bar\n</pre>",
        expected: "<p>Preserve whitespace in raw html</p>\n<pre>\nclass Foo():\n    bar = 'bar'\n\n    @property\n    def baz(self):\n        return self.bar\n</pre>",
        ..Case::new()
    });
}

#[test]
fn raw_pre_tag_nested_escaped_html() {
    check(Case {
        source: "<pre>\n&lt;p&gt;foo&lt;/p&gt;\n</pre>",
        expected: "<pre>\n&lt;p&gt;foo&lt;/p&gt;\n</pre>",
        ..Case::new()
    });
}

#[test]
fn raw_processing_instruction_code_span() {
    check(Case {
        source: "`<?php`\n\n<div>\nfoo\n</div>",
        expected: "<p><code>&lt;?php</code></p>\n<div>\nfoo\n</div>",
        ..Case::new()
    });
}

#[test]
fn raw_processing_instruction_indented() {
    check(Case {
        source: "<?php\n\n    echo '>';\n\n?>",
        expected: "<?php\n\n    echo '>';\n\n?>",
        ..Case::new()
    });
}

#[test]
fn raw_processing_instruction_one_line() {
    check(Case {
        source: "<?php echo '>'; ?>",
        expected: "<?php echo '>'; ?>",
        ..Case::new()
    });
}

#[test]
fn raw_processing_instruction_one_line_followed_by_text() {
    check(Case {
        source: "<?php echo '>'; ?>*bar*",
        expected: "<?php echo '>'; ?>\n<p><em>bar</em></p>",
        ..Case::new()
    });
}

#[test]
fn raw_processing_instruction_with_blank_lines() {
    check(Case {
        source: "<?php\n\necho '>';\n\n?>",
        expected: "<?php\n\necho '>';\n\n?>",
        ..Case::new()
    });
}

#[test]
fn raw_skip_inline_markdown() {
    check(Case {
        source: "<p>A *raw* paragraph.</p>",
        expected: "<p>A *raw* paragraph.</p>",
        ..Case::new()
    });
}

#[test]
fn raw_span() {
    check(Case {
        source: "<span>*inline*</span>",
        expected: "<p><span><em>inline</em></span></p>",
        ..Case::new()
    });
}

#[test]
fn raw_surrounded_by_markdown() {
    check(Case {
        source: "Some *Markdown* text.\n\n<p>*Raw* HTML.</p>\n\nMore *Markdown* text.",
        expected: "<p>Some <em>Markdown</em> text.</p>\n<p>*Raw* HTML.</p>\n\n<p>More <em>Markdown</em> text.</p>",
        ..Case::new()
    });
}

#[test]
fn raw_surrounded_by_text_without_blank_lines() {
    check(Case {
        source: "Some *Markdown* text.\n<p>*Raw* HTML.</p>\nMore *Markdown* text.",
        expected: "<p>Some <em>Markdown</em> text.</p>\n<p>*Raw* HTML.</p>\n<p>More <em>Markdown</em> text.</p>",
        ..Case::new()
    });
}

#[test]
fn raw_unclosed_tag_in_code_span() {
    check(Case {
        source: "`<div`.\n\n<div>\nhello\n</div>",
        expected: "<p><code>&lt;div</code>.</p>\n<div>\nhello\n</div>",
        ..Case::new()
    });
}

#[test]
fn raw_unclosed_tag_in_code_span_space() {
    check(Case {
        source: "` <div `.\n\n<div>\nhello\n</div>",
        expected: "<p><code>&lt;div</code>.</p>\n<div>\nhello\n</div>",
        ..Case::new()
    });
}

#[test]
fn raw_uppercase() {
    check(Case {
        source: "<DIV>*foo*</DIV>",
        expected: "<DIV>*foo*</DIV>",
        ..Case::new()
    });
}

#[test]
fn raw_uppercase_multiline() {
    check(Case {
        source: "<DIV>\n*foo*\n</DIV>",
        expected: "<DIV>\n*foo*\n</DIV>",
        ..Case::new()
    });
}

#[test]
fn raw_with_markdown_blocks() {
    check(Case {
        source: "<div>\n    Not a Markdown paragraph.\n\n    * Not a list item.\n    * Another non-list item.\n\n    Another non-Markdown paragraph.\n</div>",
        expected: "<div>\n    Not a Markdown paragraph.\n\n    * Not a list item.\n    * Another non-list item.\n\n    Another non-Markdown paragraph.\n</div>",
        ..Case::new()
    });
}

#[test]
fn script_tags() {
    check(Case {
        source:
            "<script>\n*random stuff* <div> &amp;\n</script>\n\n<style>\n**more stuff**\n</style>",
        expected:
            "<script>\n*random stuff* <div> &amp;\n</script>\n\n<style>\n**more stuff**\n</style>",
        ..Case::new()
    });
}

#[test]
fn startendtag() {
    check(Case {
        source: "<hr>",
        expected: "<hr>",
        ..Case::new()
    });
}

#[test]
fn startendtag_with_attrs() {
    check(Case {
        source: "<hr id=\"foo\" class=\"bar\">",
        expected: "<hr id=\"foo\" class=\"bar\">",
        ..Case::new()
    });
}

#[test]
fn startendtag_with_space() {
    check(Case {
        source: "<hr >",
        expected: "<hr >",
        ..Case::new()
    });
}

#[test]
fn stress_comment_handling() {
    check(Case {
        source: "`</` <!-- `<!--[if mso]>` and <!-- </> and `<!--[if mso]>`\n\n<!-- and <!-- `<!--[if mso]>` and </> `</` and `<!--[if mso]>`\n\n<!-- Real comment -->\n\n`<!--[if mso]>` `</` `<!--[if mso]>` and </> <!-- and <!--\n\n</> `<!--[if mso]>` `</` <!--  and <!--  and `<!--[if mso]>`",
        expected: "<p><code>&lt;/</code> &lt;!-- <code>&lt;!--[if mso]&gt;</code> and &lt;!-- &lt;/&gt; and <code>&lt;!--[if mso]&gt;</code></p>\n<p>&lt;!-- and &lt;!-- <code>&lt;!--[if mso]&gt;</code> and &lt;/&gt; <code>&lt;/</code> and <code>&lt;!--[if mso]&gt;</code></p>\n<!-- Real comment -->\n<p><code>&lt;!--[if mso]&gt;</code> <code>&lt;/</code> <code>&lt;!--[if mso]&gt;</code> and &lt;/&gt; &lt;!-- and &lt;!--</p>\n<p>&lt;/&gt; <code>&lt;!--[if mso]&gt;</code> <code>&lt;/</code> &lt;!--  and &lt;!--  and <code>&lt;!--[if mso]&gt;</code></p>",
        ..Case::new()
    });
}

#[test]
fn text_links_ignored() {
    check(Case {
        source: "https://example.com\n\nemail@example.com",
        expected: "<p>https://example.com</p>\n<p>email@example.com</p>",
        ..Case::new()
    });
}

#[test]
fn unclosed_comment() {
    check(Case {
        source: "<!-- unclosed comment\n\n*not* a comment",
        expected: "<p>&lt;!-- unclosed comment</p>\n<p><em>not</em> a comment</p>",
        ..Case::new()
    });
}

#[test]
fn unclosed_endtag() {
    check(Case {
        source: "`</`\n\n<div>\n<!--[if mso]>-->\n<p>foo</p>\n<!--<!endif]-->\n</div>",
        expected: "<p><code>&lt;/</code></p>\n<div>\n<!--[if mso]>-->\n<p>foo</p>\n<!--<!endif]-->\n</div>",
        ..Case::new()
    });
}

#[test]
fn unclosed_script_tag() {
    check(Case {
        source: "<script>\n*random stuff* <div> &amp;\n\nStill part of the *script* tag",
        expected: "<script>\n*random stuff* <div> &amp;\n\nStill part of the *script* tag",
        ..Case::new()
    });
}

#[test]
fn unterminated_endtag() {
    check(Case {
        source: "foo </bar\n\nbaz",
        expected: "<p>foo &lt;/bar</p>\n<p>baz</p>",
        ..Case::new()
    });
}

#[test]
fn unterminated_endtag_in_code_span() {
    check(Case {
        source: "Run `cmd 2</dev/null` here.\n\nThis paragraph should not disappear.",
        expected: "<p>Run <code>cmd 2&lt;/dev/null</code> here.</p>\n<p>This paragraph should not disappear.</p>",
        ..Case::new()
    });
}
