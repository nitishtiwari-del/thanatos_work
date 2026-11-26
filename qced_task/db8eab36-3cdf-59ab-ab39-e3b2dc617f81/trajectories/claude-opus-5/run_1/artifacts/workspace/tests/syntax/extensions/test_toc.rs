//! Ported from `tests/test_syntax/extensions/test_toc.py`.

use super::super::support::{check, Case};

// TestTOC

#[test]
fn alternate_t_o_c_marker() {
    check(Case {
        source: "{{marker}}\n\n# Header 1\n\n## Header 2",
        expected: "<div class=\"toc\">\n<ul>\n<li><a href=\"#header-1\">Header 1</a><ul>\n<li><a href=\"#header-2\">Header 2</a></li>\n</ul>\n</li>\n</ul>\n</div>\n<h1 id=\"header-1\">Header 1</h1>\n<h2 id=\"header-2\">Header 2</h2>",
        extensions: &["toc"],
        configs: "{\"toc\": {\"marker\": \"{{marker}}\", \"title\": \"\", \"title_class\": \"toctitle\", \"toc_class\": \"toc\", \"anchorlink\": false, \"anchorlink_class\": \"toclink\", \"permalink\": 0, \"permalink_class\": \"headerlink\", \"permalink_title\": \"Permanent link\", \"permalink_leading\": false, \"baselevel\": \"1\", \"separator\": \"-\", \"toc_depth\": 6}}",
        ..Case::new()
    });
}

#[test]
fn anchor_link() {
    check(Case {
        source: "# Header 1\n\n## Header *2*",
        expected: "<h1 id=\"header-1\"><a class=\"toclink\" href=\"#header-1\">Header 1</a></h1>\n<h2 id=\"header-2\"><a class=\"toclink\" href=\"#header-2\">Header <em>2</em></a></h2>",
        extensions: &["toc"],
        configs: "{\"toc\": {\"marker\": \"[TOC]\", \"title\": \"\", \"title_class\": \"toctitle\", \"toc_class\": \"toc\", \"anchorlink\": true, \"anchorlink_class\": \"toclink\", \"permalink\": 0, \"permalink_class\": \"headerlink\", \"permalink_title\": \"Permanent link\", \"permalink_leading\": false, \"baselevel\": \"1\", \"separator\": \"-\", \"toc_depth\": 6}}",
        ..Case::new()
    });
}

#[test]
fn anchor_link_with_custom_class() {
    check(Case {
        source: "# Header 1\n\n## Header *2*",
        expected: "<h1 id=\"header-1\"><a class=\"custom\" href=\"#header-1\">Header 1</a></h1>\n<h2 id=\"header-2\"><a class=\"custom\" href=\"#header-2\">Header <em>2</em></a></h2>",
        extensions: &["toc"],
        configs: "{\"toc\": {\"marker\": \"[TOC]\", \"title\": \"\", \"title_class\": \"toctitle\", \"toc_class\": \"toc\", \"anchorlink\": true, \"anchorlink_class\": \"custom\", \"permalink\": 0, \"permalink_class\": \"headerlink\", \"permalink_title\": \"Permanent link\", \"permalink_leading\": false, \"baselevel\": \"1\", \"separator\": \"-\", \"toc_depth\": 6}}",
        ..Case::new()
    });
}

#[test]
fn anchor_link_with_custom_classes() {
    check(Case {
        source: "# Header 1\n\n## Header *2*",
        expected: "<h1 id=\"header-1\"><a class=\"custom1 custom2\" href=\"#header-1\">Header 1</a></h1>\n<h2 id=\"header-2\"><a class=\"custom1 custom2\" href=\"#header-2\">Header <em>2</em></a></h2>",
        extensions: &["toc"],
        configs: "{\"toc\": {\"marker\": \"[TOC]\", \"title\": \"\", \"title_class\": \"toctitle\", \"toc_class\": \"toc\", \"anchorlink\": true, \"anchorlink_class\": \"custom1 custom2\", \"permalink\": 0, \"permalink_class\": \"headerlink\", \"permalink_title\": \"Permanent link\", \"permalink_leading\": false, \"baselevel\": \"1\", \"separator\": \"-\", \"toc_depth\": 6}}",
        ..Case::new()
    });
}

#[test]
fn anchor_link_with_double_inline_code() {
    check(Case {
        source: "# This is `code` and `this` too.",
        expected: "<h1 id=\"this-is-code-and-this-too\"><a class=\"toclink\" href=\"#this-is-code-and-this-too\">This is <code>code</code> and <code>this</code> too.</a></h1>",
        extensions: &["toc"],
        configs: "{\"toc\": {\"marker\": \"[TOC]\", \"title\": \"\", \"title_class\": \"toctitle\", \"toc_class\": \"toc\", \"anchorlink\": true, \"anchorlink_class\": \"toclink\", \"permalink\": 0, \"permalink_class\": \"headerlink\", \"permalink_title\": \"Permanent link\", \"permalink_leading\": false, \"baselevel\": \"1\", \"separator\": \"-\", \"toc_depth\": 6}}",
        ..Case::new()
    });
}

#[test]
fn anchor_link_with_single_inline_code() {
    check(Case {
        source: "# This is `code`.",
        expected: "<h1 id=\"this-is-code\"><a class=\"toclink\" href=\"#this-is-code\">This is <code>code</code>.</a></h1>",
        extensions: &["toc"],
        configs: "{\"toc\": {\"marker\": \"[TOC]\", \"title\": \"\", \"title_class\": \"toctitle\", \"toc_class\": \"toc\", \"anchorlink\": true, \"anchorlink_class\": \"toclink\", \"permalink\": 0, \"permalink_class\": \"headerlink\", \"permalink_title\": \"Permanent link\", \"permalink_leading\": false, \"baselevel\": \"1\", \"separator\": \"-\", \"toc_depth\": 6}}",
        ..Case::new()
    });
}

#[test]
fn auto_link_email() {
    check(Case {
        source: "## <foo@example.org>",
        expected: "<h2 id=\"fooexampleorg\"><a href=\"&#109;&#97;&#105;&#108;&#116;&#111;&#58;&#102;&#111;&#111;&#64;&#101;&#120;&#97;&#109;&#112;&#108;&#101;&#46;&#111;&#114;&#103;\">&#102;&#111;&#111;&#64;&#101;&#120;&#97;&#109;&#112;&#108;&#101;&#46;&#111;&#114;&#103;</a></h2>",
        extensions: &["toc"],
        toc_tokens: Some("level=2 id=fooexampleorg name=&#102;&#111;&#111;&#64;&#101;&#120;&#97;&#109;&#112;&#108;&#101;&#46;&#111;&#114;&#103; html=<a href=\"&#109;&#97;&#105;&#108;&#116;&#111;&#58;&#102;&#111;&#111;&#64;&#101;&#120;&#97;&#109;&#112;&#108;&#101;&#46;&#111;&#114;&#103;\">&#102;&#111;&#111;&#64;&#101;&#120;&#97;&#109;&#112;&#108;&#101;&#46;&#111;&#114;&#103;</a> label="),
        ..Case::new()
    });
}

#[test]
fn disabled_t_o_c_marker() {
    check(Case {
        source: "[TOC]\n\n# Header 1\n\n## Header 2",
        expected: "<p>[TOC]</p>\n<h1 id=\"header-1\">Header 1</h1>\n<h2 id=\"header-2\">Header 2</h2>",
        extensions: &["toc"],
        configs: "{\"toc\": {\"marker\": \"\", \"title\": \"\", \"title_class\": \"toctitle\", \"toc_class\": \"toc\", \"anchorlink\": false, \"anchorlink_class\": \"toclink\", \"permalink\": 0, \"permalink_class\": \"headerlink\", \"permalink_title\": \"Permanent link\", \"permalink_leading\": false, \"baselevel\": \"1\", \"separator\": \"-\", \"toc_depth\": 6}}",
        toc: Some("<div class=\"toc\">\n<ul>\n<li><a href=\"#header-1\">Header 1</a><ul>\n<li><a href=\"#header-2\">Header 2</a></li>\n</ul>\n</li>\n</ul>\n</div>\n"),
        ..Case::new()
    });
}

#[test]
fn header_inline_markup() {
    check(Case {
        source: "#Some *Header* with [markup](http://example.com).",
        expected: "<h1 id=\"some-header-with-markup\">Some <em>Header</em> with <a href=\"http://example.com\">markup</a>.</h1>",
        extensions: &["toc"],
        configs: "{\"toc\": {\"marker\": \"[TOC]\", \"title\": \"\", \"title_class\": \"toctitle\", \"toc_class\": \"toc\", \"anchorlink\": false, \"anchorlink_class\": \"toclink\", \"permalink\": 0, \"permalink_class\": \"headerlink\", \"permalink_title\": \"Permanent link\", \"permalink_leading\": false, \"baselevel\": \"1\", \"separator\": \"-\", \"toc_depth\": 6}}",
        toc: Some("<div class=\"toc\">\n<ul>\n<li><a href=\"#some-header-with-markup\">Some Header with markup.</a></li>\n</ul>\n</div>\n"),
        toc_tokens: Some("level=1 id=some-header-with-markup name=Some Header with markup. html=Some <em>Header</em> with <a href=\"http://example.com\">markup</a>. label="),
        ..Case::new()
    });
}

#[test]
fn heading_remove_footnote_ref() {
    check(Case {
        source: "# Header 1[^1]\n# Header[^1] 2\n# Header *subelement*[^1] 3\n# Header[^1] double[^1] 4\n\n[^1]: footnote",
        expected: "<h1 id=\"header-1\">Header 1<sup id=\"fnref:1\"><a class=\"footnote-ref\" href=\"#fn:1\">1</a></sup></h1>\n<h1 id=\"header-2\">Header<sup id=\"fnref2:1\"><a class=\"footnote-ref\" href=\"#fn:1\">1</a></sup> 2</h1>\n<h1 id=\"header-subelement-3\">Header <em>subelement</em><sup id=\"fnref3:1\"><a class=\"footnote-ref\" href=\"#fn:1\">1</a></sup> 3</h1>\n<h1 id=\"header-double-4\">Header<sup id=\"fnref4:1\"><a class=\"footnote-ref\" href=\"#fn:1\">1</a></sup> double<sup id=\"fnref5:1\"><a class=\"footnote-ref\" href=\"#fn:1\">1</a></sup> 4</h1>\n<div class=\"footnote\">\n<hr />\n<ol>\n<li id=\"fn:1\">\n<p>footnote&#160;<a class=\"footnote-backref\" href=\"#fnref:1\" title=\"Jump back to footnote 1 in the text\">&#8617;</a><a class=\"footnote-backref\" href=\"#fnref2:1\" title=\"Jump back to footnote 1 in the text\">&#8617;</a><a class=\"footnote-backref\" href=\"#fnref3:1\" title=\"Jump back to footnote 1 in the text\">&#8617;</a><a class=\"footnote-backref\" href=\"#fnref4:1\" title=\"Jump back to footnote 1 in the text\">&#8617;</a><a class=\"footnote-backref\" href=\"#fnref5:1\" title=\"Jump back to footnote 1 in the text\">&#8617;</a></p>\n</li>\n</ol>\n</div>",
        extensions: &["toc", "footnotes"],
        configs: "{\"toc\": {\"marker\": \"[TOC]\", \"title\": \"\", \"title_class\": \"toctitle\", \"toc_class\": \"toc\", \"anchorlink\": false, \"anchorlink_class\": \"toclink\", \"permalink\": 0, \"permalink_class\": \"headerlink\", \"permalink_title\": \"Permanent link\", \"permalink_leading\": false, \"baselevel\": \"1\", \"separator\": \"-\", \"toc_depth\": 6}}",
        toc: Some("<div class=\"toc\">\n<ul>\n<li><a href=\"#header-1\">Header 1</a></li>\n<li><a href=\"#header-2\">Header 2</a></li>\n<li><a href=\"#header-subelement-3\">Header subelement 3</a></li>\n<li><a href=\"#header-double-4\">Header double 4</a></li>\n</ul>\n</div>\n"),
        toc_tokens: Some("level=1 id=header-1 name=Header 1 html=Header 1 label=\nlevel=1 id=header-2 name=Header 2 html=Header 2 label=\nlevel=1 id=header-subelement-3 name=Header subelement 3 html=Header <em>subelement</em> 3 label=\nlevel=1 id=header-double-4 name=Header double 4 html=Header double 4 label="),
        ..Case::new()
    });
}

#[test]
fn html_entities_in_t_o_c() {
    check(Case {
        source: "# Foo &amp; bar",
        expected: "<h1 id=\"foo-bar\">Foo &amp; bar</h1>",
        extensions: &["toc"],
        configs: "{\"toc\": {\"marker\": \"[TOC]\", \"title\": \"\", \"title_class\": \"toctitle\", \"toc_class\": \"toc\", \"anchorlink\": false, \"anchorlink_class\": \"toclink\", \"permalink\": 0, \"permalink_class\": \"headerlink\", \"permalink_title\": \"Permanent link\", \"permalink_leading\": false, \"baselevel\": \"1\", \"separator\": \"-\", \"toc_depth\": 6}}",
        toc: Some("<div class=\"toc\">\n<ul>\n<li><a href=\"#foo-bar\">Foo &amp; bar</a></li>\n</ul>\n</div>\n"),
        toc_tokens: Some("level=1 id=foo-bar name=Foo &amp; bar html=Foo &amp; bar label="),
        ..Case::new()
    });
}

#[test]
fn html_special_chars_in_t_o_c() {
    check(Case {
        source: "# Foo > & bar",
        expected: "<h1 id=\"foo-bar\">Foo &gt; &amp; bar</h1>",
        extensions: &["toc"],
        configs: "{\"toc\": {\"marker\": \"[TOC]\", \"title\": \"\", \"title_class\": \"toctitle\", \"toc_class\": \"toc\", \"anchorlink\": false, \"anchorlink_class\": \"toclink\", \"permalink\": 0, \"permalink_class\": \"headerlink\", \"permalink_title\": \"Permanent link\", \"permalink_leading\": false, \"baselevel\": \"1\", \"separator\": \"-\", \"toc_depth\": 6}}",
        toc: Some("<div class=\"toc\">\n<ul>\n<li><a href=\"#foo-bar\">Foo &gt; &amp; bar</a></li>\n</ul>\n</div>\n"),
        toc_tokens: Some("level=1 id=foo-bar name=Foo &gt; &amp; bar html=Foo &gt; &amp; bar label="),
        ..Case::new()
    });
}

#[test]
fn max_level() {
    check(Case {
        source: "# Header 1\n\n## Header 2\n\n### Header 3 not in TOC",
        expected: "<h1 id=\"header-1\">Header 1</h1>\n<h2 id=\"header-2\">Header 2</h2>\n<h3 id=\"header-3-not-in-toc\">Header 3 not in TOC</h3>",
        extensions: &["toc"],
        configs: "{\"toc\": {\"marker\": \"[TOC]\", \"title\": \"\", \"title_class\": \"toctitle\", \"toc_class\": \"toc\", \"anchorlink\": false, \"anchorlink_class\": \"toclink\", \"permalink\": 0, \"permalink_class\": \"headerlink\", \"permalink_title\": \"Permanent link\", \"permalink_leading\": false, \"baselevel\": \"1\", \"separator\": \"-\", \"toc_depth\": 2}}",
        toc: Some("<div class=\"toc\">\n<ul>\n<li><a href=\"#header-1\">Header 1</a><ul>\n<li><a href=\"#header-2\">Header 2</a></li>\n</ul>\n</li>\n</ul>\n</div>\n"),
        toc_tokens: Some("level=1 id=header-1 name=Header 1 html=Header 1 label=\n  level=2 id=header-2 name=Header 2 html=Header 2 label="),
        ..Case::new()
    });
}

#[test]
fn max_levelwith_base_level() {
    check(Case {
        source: "# Some Header\n\n## Next Level\n\n### Too High",
        expected: "<h2 id=\"some-header\">Some Header</h2>\n<h3 id=\"next-level\">Next Level</h3>\n<h4 id=\"too-high\">Too High</h4>",
        extensions: &["toc"],
        configs: "{\"toc\": {\"marker\": \"[TOC]\", \"title\": \"\", \"title_class\": \"toctitle\", \"toc_class\": \"toc\", \"anchorlink\": false, \"anchorlink_class\": \"toclink\", \"permalink\": 0, \"permalink_class\": \"headerlink\", \"permalink_title\": \"Permanent link\", \"permalink_leading\": false, \"baselevel\": 2, \"separator\": \"-\", \"toc_depth\": 3}}",
        toc: Some("<div class=\"toc\">\n<ul>\n<li><a href=\"#some-header\">Some Header</a><ul>\n<li><a href=\"#next-level\">Next Level</a></li>\n</ul>\n</li>\n</ul>\n</div>\n"),
        toc_tokens: Some("level=2 id=some-header name=Some Header html=Some Header label=\n  level=3 id=next-level name=Next Level html=Next Level label="),
        ..Case::new()
    });
}

#[test]
fn min_max_level() {
    check(Case {
        source: "# Header 1 not in TOC\n\n## Header 2 not in TOC\n\n### Header 3\n\n#### Header 4\n\n##### Header 5 not in TOC",
        expected: "<h1 id=\"header-1-not-in-toc\">Header 1 not in TOC</h1>\n<h2 id=\"header-2-not-in-toc\">Header 2 not in TOC</h2>\n<h3 id=\"header-3\">Header 3</h3>\n<h4 id=\"header-4\">Header 4</h4>\n<h5 id=\"header-5-not-in-toc\">Header 5 not in TOC</h5>",
        extensions: &["toc"],
        configs: "{\"toc\": {\"marker\": \"[TOC]\", \"title\": \"\", \"title_class\": \"toctitle\", \"toc_class\": \"toc\", \"anchorlink\": false, \"anchorlink_class\": \"toclink\", \"permalink\": 0, \"permalink_class\": \"headerlink\", \"permalink_title\": \"Permanent link\", \"permalink_leading\": false, \"baselevel\": \"1\", \"separator\": \"-\", \"toc_depth\": \"3-4\"}}",
        toc: Some("<div class=\"toc\">\n<ul>\n<li><a href=\"#header-3\">Header 3</a><ul>\n<li><a href=\"#header-4\">Header 4</a></li>\n</ul>\n</li>\n</ul>\n</div>\n"),
        toc_tokens: Some("level=3 id=header-3 name=Header 3 html=Header 3 label=\n  level=4 id=header-4 name=Header 4 html=Header 4 label="),
        ..Case::new()
    });
}

#[test]
fn min_max_levelwith_anchor_link() {
    check(Case {
        source: "# Header 1 not in TOC\n\n## Header 2 not in TOC\n\n### Header 3\n\n#### Header 4\n\n##### Header 5 not in TOC",
        expected: "<h1 id=\"header-1-not-in-toc\"><a class=\"toclink\" href=\"#header-1-not-in-toc\">Header 1 not in TOC</a></h1>\n<h2 id=\"header-2-not-in-toc\"><a class=\"toclink\" href=\"#header-2-not-in-toc\">Header 2 not in TOC</a></h2>\n<h3 id=\"header-3\"><a class=\"toclink\" href=\"#header-3\">Header 3</a></h3>\n<h4 id=\"header-4\"><a class=\"toclink\" href=\"#header-4\">Header 4</a></h4>\n<h5 id=\"header-5-not-in-toc\"><a class=\"toclink\" href=\"#header-5-not-in-toc\">Header 5 not in TOC</a></h5>",
        extensions: &["toc"],
        configs: "{\"toc\": {\"marker\": \"[TOC]\", \"title\": \"\", \"title_class\": \"toctitle\", \"toc_class\": \"toc\", \"anchorlink\": true, \"anchorlink_class\": \"toclink\", \"permalink\": 0, \"permalink_class\": \"headerlink\", \"permalink_title\": \"Permanent link\", \"permalink_leading\": false, \"baselevel\": \"1\", \"separator\": \"-\", \"toc_depth\": \"3-4\"}}",
        toc: Some("<div class=\"toc\">\n<ul>\n<li><a href=\"#header-3\">Header 3</a><ul>\n<li><a href=\"#header-4\">Header 4</a></li>\n</ul>\n</li>\n</ul>\n</div>\n"),
        toc_tokens: Some("level=3 id=header-3 name=Header 3 html=Header 3 label=\n  level=4 id=header-4 name=Header 4 html=Header 4 label="),
        ..Case::new()
    });
}

#[test]
fn min_max_levelwith_base_level() {
    check(Case {
        source: "# First Header\n\n## Second Level\n\n### Third Level\n\n#### Forth Level",
        expected: "<h3 id=\"first-header\">First Header</h3>\n<h4 id=\"second-level\">Second Level</h4>\n<h5 id=\"third-level\">Third Level</h5>\n<h6 id=\"forth-level\">Forth Level</h6>",
        extensions: &["toc"],
        configs: "{\"toc\": {\"marker\": \"[TOC]\", \"title\": \"\", \"title_class\": \"toctitle\", \"toc_class\": \"toc\", \"anchorlink\": false, \"anchorlink_class\": \"toclink\", \"permalink\": 0, \"permalink_class\": \"headerlink\", \"permalink_title\": \"Permanent link\", \"permalink_leading\": false, \"baselevel\": 3, \"separator\": \"-\", \"toc_depth\": \"4-5\"}}",
        toc: Some("<div class=\"toc\">\n<ul>\n<li><a href=\"#second-level\">Second Level</a><ul>\n<li><a href=\"#third-level\">Third Level</a></li>\n</ul>\n</li>\n</ul>\n</div>\n"),
        toc_tokens: Some("level=4 id=second-level name=Second Level html=Second Level label=\n  level=5 id=third-level name=Third Level html=Third Level label="),
        ..Case::new()
    });
}

#[test]
fn min_max_levelwith_permalink() {
    check(Case {
        source: "# Header 1 not in TOC\n\n## Header 2 not in TOC\n\n### Header 3\n\n#### Header 4\n\n##### Header 5 not in TOC",
        expected: "<h1 id=\"header-1-not-in-toc\">Header 1 not in TOC<a class=\"headerlink\" href=\"#header-1-not-in-toc\" title=\"Permanent link\">&para;</a></h1>\n<h2 id=\"header-2-not-in-toc\">Header 2 not in TOC<a class=\"headerlink\" href=\"#header-2-not-in-toc\" title=\"Permanent link\">&para;</a></h2>\n<h3 id=\"header-3\">Header 3<a class=\"headerlink\" href=\"#header-3\" title=\"Permanent link\">&para;</a></h3>\n<h4 id=\"header-4\">Header 4<a class=\"headerlink\" href=\"#header-4\" title=\"Permanent link\">&para;</a></h4>\n<h5 id=\"header-5-not-in-toc\">Header 5 not in TOC<a class=\"headerlink\" href=\"#header-5-not-in-toc\" title=\"Permanent link\">&para;</a></h5>",
        extensions: &["toc"],
        configs: "{\"toc\": {\"marker\": \"[TOC]\", \"title\": \"\", \"title_class\": \"toctitle\", \"toc_class\": \"toc\", \"anchorlink\": false, \"anchorlink_class\": \"toclink\", \"permalink\": true, \"permalink_class\": \"headerlink\", \"permalink_title\": \"Permanent link\", \"permalink_leading\": false, \"baselevel\": \"1\", \"separator\": \"-\", \"toc_depth\": \"3-4\"}}",
        toc: Some("<div class=\"toc\">\n<ul>\n<li><a href=\"#header-3\">Header 3</a><ul>\n<li><a href=\"#header-4\">Header 4</a></li>\n</ul>\n</li>\n</ul>\n</div>\n"),
        toc_tokens: Some("level=3 id=header-3 name=Header 3 html=Header 3 label=\n  level=4 id=header-4 name=Header 4 html=Header 4 label="),
        ..Case::new()
    });
}

#[test]
fn nl2br_compatibility() {
    check(Case {
        source: "[TOC]\ntext",
        expected: "<p>[TOC]<br />\ntext</p>",
        extensions: &["toc", "nl2br"],
        configs: "{\"toc\": {\"marker\": \"[TOC]\", \"title\": \"\", \"title_class\": \"toctitle\", \"toc_class\": \"toc\", \"anchorlink\": false, \"anchorlink_class\": \"toclink\", \"permalink\": 0, \"permalink_class\": \"headerlink\", \"permalink_title\": \"Permanent link\", \"permalink_leading\": false, \"baselevel\": \"1\", \"separator\": \"-\", \"toc_depth\": 6}}",
        ..Case::new()
    });
}

#[test]
fn no_t_o_c_marker() {
    check(Case {
        source: "# Header 1\n\n## Header 2",
        expected: "<h1 id=\"header-1\">Header 1</h1>\n<h2 id=\"header-2\">Header 2</h2>",
        extensions: &["toc"],
        configs: "{\"toc\": {\"marker\": \"[TOC]\", \"title\": \"\", \"title_class\": \"toctitle\", \"toc_class\": \"toc\", \"anchorlink\": false, \"anchorlink_class\": \"toclink\", \"permalink\": 0, \"permalink_class\": \"headerlink\", \"permalink_title\": \"Permanent link\", \"permalink_leading\": false, \"baselevel\": \"1\", \"separator\": \"-\", \"toc_depth\": 6}}",
        toc: Some("<div class=\"toc\">\n<ul>\n<li><a href=\"#header-1\">Header 1</a><ul>\n<li><a href=\"#header-2\">Header 2</a></li>\n</ul>\n</li>\n</ul>\n</div>\n"),
        ..Case::new()
    });
}

#[test]
fn permalink() {
    check(Case {
        source: "# Header",
        expected: "<h1 id=\"header\">Header<a class=\"headerlink\" href=\"#header\" title=\"Permanent link\">&para;</a></h1>",
        extensions: &["toc"],
        configs: "{\"toc\": {\"marker\": \"[TOC]\", \"title\": \"\", \"title_class\": \"toctitle\", \"toc_class\": \"toc\", \"anchorlink\": false, \"anchorlink_class\": \"toclink\", \"permalink\": true, \"permalink_class\": \"headerlink\", \"permalink_title\": \"Permanent link\", \"permalink_leading\": false, \"baselevel\": \"1\", \"separator\": \"-\", \"toc_depth\": 6}}",
        ..Case::new()
    });
}

#[test]
fn permalink_with_custom_class() {
    check(Case {
        source: "# Header",
        expected: "<h1 id=\"header\">Header<a class=\"custom\" href=\"#header\" title=\"Permanent link\">&para;</a></h1>",
        extensions: &["toc"],
        configs: "{\"toc\": {\"marker\": \"[TOC]\", \"title\": \"\", \"title_class\": \"toctitle\", \"toc_class\": \"toc\", \"anchorlink\": false, \"anchorlink_class\": \"toclink\", \"permalink\": true, \"permalink_class\": \"custom\", \"permalink_title\": \"Permanent link\", \"permalink_leading\": false, \"baselevel\": \"1\", \"separator\": \"-\", \"toc_depth\": 6}}",
        ..Case::new()
    });
}

#[test]
fn permalink_with_custom_classes() {
    check(Case {
        source: "# Header",
        expected: "<h1 id=\"header\">Header<a class=\"custom1 custom2\" href=\"#header\" title=\"Permanent link\">&para;</a></h1>",
        extensions: &["toc"],
        configs: "{\"toc\": {\"marker\": \"[TOC]\", \"title\": \"\", \"title_class\": \"toctitle\", \"toc_class\": \"toc\", \"anchorlink\": false, \"anchorlink_class\": \"toclink\", \"permalink\": true, \"permalink_class\": \"custom1 custom2\", \"permalink_title\": \"Permanent link\", \"permalink_leading\": false, \"baselevel\": \"1\", \"separator\": \"-\", \"toc_depth\": 6}}",
        ..Case::new()
    });
}

#[test]
fn permalink_with_custom_title() {
    check(Case {
        source: "# Header",
        expected: "<h1 id=\"header\">Header<a class=\"headerlink\" href=\"#header\" title=\"custom\">&para;</a></h1>",
        extensions: &["toc"],
        configs: "{\"toc\": {\"marker\": \"[TOC]\", \"title\": \"\", \"title_class\": \"toctitle\", \"toc_class\": \"toc\", \"anchorlink\": false, \"anchorlink_class\": \"toclink\", \"permalink\": true, \"permalink_class\": \"headerlink\", \"permalink_title\": \"custom\", \"permalink_leading\": false, \"baselevel\": \"1\", \"separator\": \"-\", \"toc_depth\": 6}}",
        ..Case::new()
    });
}

#[test]
fn permalink_with_double_inline_code() {
    check(Case {
        source: "# This is `code` and `this` too.",
        expected: "<h1 id=\"this-is-code-and-this-too\">This is <code>code</code> and <code>this</code> too.<a class=\"headerlink\" href=\"#this-is-code-and-this-too\" title=\"Permanent link\">&para;</a></h1>",
        extensions: &["toc"],
        configs: "{\"toc\": {\"marker\": \"[TOC]\", \"title\": \"\", \"title_class\": \"toctitle\", \"toc_class\": \"toc\", \"anchorlink\": false, \"anchorlink_class\": \"toclink\", \"permalink\": true, \"permalink_class\": \"headerlink\", \"permalink_title\": \"Permanent link\", \"permalink_leading\": false, \"baselevel\": \"1\", \"separator\": \"-\", \"toc_depth\": 6}}",
        ..Case::new()
    });
}

#[test]
fn permalink_with_empty_text() {
    check(Case {
        source: "# Header",
        expected: "<h1 id=\"header\">Header<a class=\"headerlink\" href=\"#header\" title=\"Permanent link\"></a></h1>",
        extensions: &["toc"],
        configs: "{\"toc\": {\"marker\": \"[TOC]\", \"title\": \"\", \"title_class\": \"toctitle\", \"toc_class\": \"toc\", \"anchorlink\": false, \"anchorlink_class\": \"toclink\", \"permalink\": \"\", \"permalink_class\": \"headerlink\", \"permalink_title\": \"Permanent link\", \"permalink_leading\": false, \"baselevel\": \"1\", \"separator\": \"-\", \"toc_depth\": 6}}",
        ..Case::new()
    });
}

#[test]
fn permalink_with_empty_title() {
    check(Case {
        source: "# Header",
        expected: "<h1 id=\"header\">Header<a class=\"headerlink\" href=\"#header\">&para;</a></h1>",
        extensions: &["toc"],
        configs: "{\"toc\": {\"marker\": \"[TOC]\", \"title\": \"\", \"title_class\": \"toctitle\", \"toc_class\": \"toc\", \"anchorlink\": false, \"anchorlink_class\": \"toclink\", \"permalink\": true, \"permalink_class\": \"headerlink\", \"permalink_title\": \"\", \"permalink_leading\": false, \"baselevel\": \"1\", \"separator\": \"-\", \"toc_depth\": 6}}",
        ..Case::new()
    });
}

#[test]
fn permalink_with_extended_latin_in_i_d() {
    check(Case {
        source: "# Théâtre",
        expected: "<h1 id=\"theatre\">Théâtre<a class=\"headerlink\" href=\"#theatre\" title=\"Permanent link\">&para;</a></h1>",
        extensions: &["toc"],
        configs: "{\"toc\": {\"marker\": \"[TOC]\", \"title\": \"\", \"title_class\": \"toctitle\", \"toc_class\": \"toc\", \"anchorlink\": false, \"anchorlink_class\": \"toclink\", \"permalink\": true, \"permalink_class\": \"headerlink\", \"permalink_title\": \"Permanent link\", \"permalink_leading\": false, \"baselevel\": \"1\", \"separator\": \"-\", \"toc_depth\": 6}}",
        ..Case::new()
    });
}

#[test]
fn permalink_with_single_inline_code() {
    check(Case {
        source: "# This is `code`.",
        expected: "<h1 id=\"this-is-code\">This is <code>code</code>.<a class=\"headerlink\" href=\"#this-is-code\" title=\"Permanent link\">&para;</a></h1>",
        extensions: &["toc"],
        configs: "{\"toc\": {\"marker\": \"[TOC]\", \"title\": \"\", \"title_class\": \"toctitle\", \"toc_class\": \"toc\", \"anchorlink\": false, \"anchorlink_class\": \"toclink\", \"permalink\": true, \"permalink_class\": \"headerlink\", \"permalink_title\": \"Permanent link\", \"permalink_leading\": false, \"baselevel\": \"1\", \"separator\": \"-\", \"toc_depth\": 6}}",
        ..Case::new()
    });
}

#[test]
fn raw_html_in_t_o_c() {
    check(Case {
        source: "# Foo <b>Bar</b> Baz.",
        expected: "<h1 id=\"foo-bar-baz\">Foo <b>Bar</b> Baz.</h1>",
        extensions: &["toc"],
        configs: "{\"toc\": {\"marker\": \"[TOC]\", \"title\": \"\", \"title_class\": \"toctitle\", \"toc_class\": \"toc\", \"anchorlink\": false, \"anchorlink_class\": \"toclink\", \"permalink\": 0, \"permalink_class\": \"headerlink\", \"permalink_title\": \"Permanent link\", \"permalink_leading\": false, \"baselevel\": \"1\", \"separator\": \"-\", \"toc_depth\": 6}}",
        toc: Some("<div class=\"toc\">\n<ul>\n<li><a href=\"#foo-bar-baz\">Foo Bar Baz.</a></li>\n</ul>\n</div>\n"),
        toc_tokens: Some("level=1 id=foo-bar-baz name=Foo Bar Baz. html=Foo <b>Bar</b> Baz. label="),
        ..Case::new()
    });
}

#[test]
fn t_o_c_base_level() {
    check(Case {
        source: "# Some Header\n## Next Level\n### Too High",
        expected: "<h5 id=\"some-header\">Some Header</h5>\n<h6 id=\"next-level\">Next Level</h6>\n<h6 id=\"too-high\">Too High</h6>",
        extensions: &["toc"],
        configs: "{\"toc\": {\"marker\": \"[TOC]\", \"title\": \"\", \"title_class\": \"toctitle\", \"toc_class\": \"toc\", \"anchorlink\": false, \"anchorlink_class\": \"toclink\", \"permalink\": 0, \"permalink_class\": \"headerlink\", \"permalink_title\": \"Permanent link\", \"permalink_leading\": false, \"baselevel\": 5, \"separator\": \"-\", \"toc_depth\": 6}}",
        toc: Some("<div class=\"toc\">\n<ul>\n<li><a href=\"#some-header\">Some Header</a><ul>\n<li><a href=\"#next-level\">Next Level</a></li>\n<li><a href=\"#too-high\">Too High</a></li>\n</ul>\n</li>\n</ul>\n</div>\n"),
        toc_tokens: Some("level=5 id=some-header name=Some Header html=Some Header label=\n  level=6 id=next-level name=Next Level html=Next Level label=\n  level=6 id=too-high name=Too High html=Too High label="),
        ..Case::new()
    });
}

#[test]
fn t_o_c_inline_markup_permalink() {
    check(Case {
        source: "# Code `in` hd",
        expected: "<h1 id=\"code-in-hd\">Code <code>in</code> hd<a class=\"headerlink\" href=\"#code-in-hd\" title=\"PL\">&para;</a></h1>",
        extensions: &["toc"],
        configs: "{\"toc\": {\"marker\": \"[TOC]\", \"title\": \"\", \"title_class\": \"toctitle\", \"toc_class\": \"toc\", \"anchorlink\": false, \"anchorlink_class\": \"toclink\", \"permalink\": true, \"permalink_class\": \"headerlink\", \"permalink_title\": \"PL\", \"permalink_leading\": false, \"baselevel\": \"1\", \"separator\": \"-\", \"toc_depth\": 6}}",
        ..Case::new()
    });
}

#[test]
fn t_o_c_inline_markup_permalink_leading() {
    check(Case {
        source: "# Code `in` hd",
        expected: "<h1 id=\"code-in-hd\"><a class=\"headerlink\" href=\"#code-in-hd\" title=\"PL\">&para;</a>Code <code>in</code> hd</h1>",
        extensions: &["toc"],
        configs: "{\"toc\": {\"marker\": \"[TOC]\", \"title\": \"\", \"title_class\": \"toctitle\", \"toc_class\": \"toc\", \"anchorlink\": false, \"anchorlink_class\": \"toclink\", \"permalink\": true, \"permalink_class\": \"headerlink\", \"permalink_title\": \"PL\", \"permalink_leading\": true, \"baselevel\": \"1\", \"separator\": \"-\", \"toc_depth\": 6}}",
        ..Case::new()
    });
}

#[test]
fn t_o_c_marker() {
    check(Case {
        source: "[TOC]\n\n# Header 1\n\n## Header 2",
        expected: "<div class=\"toc\">\n<ul>\n<li><a href=\"#header-1\">Header 1</a><ul>\n<li><a href=\"#header-2\">Header 2</a></li>\n</ul>\n</li>\n</ul>\n</div>\n<h1 id=\"header-1\">Header 1</h1>\n<h2 id=\"header-2\">Header 2</h2>",
        extensions: &["toc"],
        configs: "{\"toc\": {\"marker\": \"[TOC]\", \"title\": \"\", \"title_class\": \"toctitle\", \"toc_class\": \"toc\", \"anchorlink\": false, \"anchorlink_class\": \"toclink\", \"permalink\": 0, \"permalink_class\": \"headerlink\", \"permalink_title\": \"Permanent link\", \"permalink_leading\": false, \"baselevel\": \"1\", \"separator\": \"-\", \"toc_depth\": 6}}",
        ..Case::new()
    });
}

#[test]
fn t_o_c_permalink() {
    check(Case {
        source: "# Hd 1\n\n## Hd 2",
        expected: "<h1 id=\"hd-1\">Hd 1<a class=\"headerlink\" href=\"#hd-1\" title=\"PL\">&para;</a></h1>\n<h2 id=\"hd-2\">Hd 2<a class=\"headerlink\" href=\"#hd-2\" title=\"PL\">&para;</a></h2>",
        extensions: &["toc"],
        configs: "{\"toc\": {\"marker\": \"[TOC]\", \"title\": \"\", \"title_class\": \"toctitle\", \"toc_class\": \"toc\", \"anchorlink\": false, \"anchorlink_class\": \"toclink\", \"permalink\": true, \"permalink_class\": \"headerlink\", \"permalink_title\": \"PL\", \"permalink_leading\": false, \"baselevel\": \"1\", \"separator\": \"-\", \"toc_depth\": 6}}",
        ..Case::new()
    });
}

#[test]
fn t_o_c_permalink_leading() {
    check(Case {
        source: "# Hd 1\n## Hd 2",
        expected: "<h1 id=\"hd-1\"><a class=\"headerlink\" href=\"#hd-1\" title=\"PL\">&para;</a>Hd 1</h1>\n<h2 id=\"hd-2\"><a class=\"headerlink\" href=\"#hd-2\" title=\"PL\">&para;</a>Hd 2</h2>",
        extensions: &["toc"],
        configs: "{\"toc\": {\"marker\": \"[TOC]\", \"title\": \"\", \"title_class\": \"toctitle\", \"toc_class\": \"toc\", \"anchorlink\": false, \"anchorlink_class\": \"toclink\", \"permalink\": true, \"permalink_class\": \"headerlink\", \"permalink_title\": \"PL\", \"permalink_leading\": true, \"baselevel\": \"1\", \"separator\": \"-\", \"toc_depth\": 6}}",
        ..Case::new()
    });
}

#[test]
fn t_o_c_title() {
    check(Case {
        source: "# Header 1\n\n## Header 2",
        expected: "<h1 id=\"header-1\">Header 1</h1>\n<h2 id=\"header-2\">Header 2</h2>",
        extensions: &["toc"],
        configs: "{\"toc\": {\"marker\": \"[TOC]\", \"title\": \"Table of Contents\", \"title_class\": \"toctitle\", \"toc_class\": \"toc\", \"anchorlink\": false, \"anchorlink_class\": \"toclink\", \"permalink\": 0, \"permalink_class\": \"headerlink\", \"permalink_title\": \"Permanent link\", \"permalink_leading\": false, \"baselevel\": \"1\", \"separator\": \"-\", \"toc_depth\": 6}}",
        toc: Some("<div class=\"toc\"><span class=\"toctitle\">Table of Contents</span><ul>\n<li><a href=\"#header-1\">Header 1</a><ul>\n<li><a href=\"#header-2\">Header 2</a></li>\n</ul>\n</li>\n</ul>\n</div>\n"),
        ..Case::new()
    });
}

#[test]
fn t_o_c_with_custom_class() {
    check(Case {
        source: "[TOC]\n# Header",
        expected: "<div class=\"custom\">\n<ul>\n<li><a href=\"#header\">Header</a></li>\n</ul>\n</div>\n<h1 id=\"header\">Header</h1>",
        extensions: &["toc"],
        configs: "{\"toc\": {\"marker\": \"[TOC]\", \"title\": \"\", \"title_class\": \"toctitle\", \"toc_class\": \"custom\", \"anchorlink\": false, \"anchorlink_class\": \"toclink\", \"permalink\": 0, \"permalink_class\": \"headerlink\", \"permalink_title\": \"Permanent link\", \"permalink_leading\": false, \"baselevel\": \"1\", \"separator\": \"-\", \"toc_depth\": 6}}",
        ..Case::new()
    });
}

#[test]
fn t_o_c_with_custom_classes() {
    check(Case {
        source: "[TOC]\n# Header",
        expected: "<div class=\"custom1 custom2\">\n<ul>\n<li><a href=\"#header\">Header</a></li>\n</ul>\n</div>\n<h1 id=\"header\">Header</h1>",
        extensions: &["toc"],
        configs: "{\"toc\": {\"marker\": \"[TOC]\", \"title\": \"\", \"title_class\": \"toctitle\", \"toc_class\": \"custom1 custom2\", \"anchorlink\": false, \"anchorlink_class\": \"toclink\", \"permalink\": 0, \"permalink_class\": \"headerlink\", \"permalink_title\": \"Permanent link\", \"permalink_leading\": false, \"baselevel\": \"1\", \"separator\": \"-\", \"toc_depth\": 6}}",
        ..Case::new()
    });
}

#[test]
fn t_o_c_with_custom_title_class() {
    check(Case {
        source: "[TOC]\n# Header",
        expected: "<div class=\"toc\"><span class=\"tocname\">ToC</span><ul>\n<li><a href=\"#header\">Header</a></li>\n</ul>\n</div>\n<h1 id=\"header\">Header</h1>",
        extensions: &["toc"],
        configs: "{\"toc\": {\"marker\": \"[TOC]\", \"title\": \"ToC\", \"title_class\": \"tocname\", \"toc_class\": \"toc\", \"anchorlink\": false, \"anchorlink_class\": \"toclink\", \"permalink\": 0, \"permalink_class\": \"headerlink\", \"permalink_title\": \"Permanent link\", \"permalink_leading\": false, \"baselevel\": \"1\", \"separator\": \"-\", \"toc_depth\": 6}}",
        ..Case::new()
    });
}

#[test]
fn t_o_c_with_empty_title_class() {
    check(Case {
        source: "[TOC]\n# Header",
        expected: "<div class=\"toc\"><span>ToC</span><ul>\n<li><a href=\"#header\">Header</a></li>\n</ul>\n</div>\n<h1 id=\"header\">Header</h1>",
        extensions: &["toc"],
        configs: "{\"toc\": {\"marker\": \"[TOC]\", \"title\": \"ToC\", \"title_class\": \"\", \"toc_class\": \"toc\", \"anchorlink\": false, \"anchorlink_class\": \"toclink\", \"permalink\": 0, \"permalink_class\": \"headerlink\", \"permalink_title\": \"Permanent link\", \"permalink_leading\": false, \"baselevel\": \"1\", \"separator\": \"-\", \"toc_depth\": 6}}",
        ..Case::new()
    });
}

#[test]
fn toc_in_headers() {
    check(Case {
        source: "[TOC]\n#[TOC]",
        expected: "<div class=\"toc\">\n<ul>\n<li><a href=\"#toc\">[TOC]</a></li>\n</ul>\n</div>\n<h1 id=\"toc\">[TOC]</h1>",
        extensions: &["toc"],
        configs: "{\"toc\": {\"marker\": \"[TOC]\", \"title\": \"\", \"title_class\": \"toctitle\", \"toc_class\": \"toc\", \"anchorlink\": false, \"anchorlink_class\": \"toclink\", \"permalink\": 0, \"permalink_class\": \"headerlink\", \"permalink_title\": \"Permanent link\", \"permalink_leading\": false, \"baselevel\": \"1\", \"separator\": \"-\", \"toc_depth\": 6}}",
        ..Case::new()
    });
    check(Case {
        source: "#[TOC]\n[TOC]",
        expected: "<h1 id=\"toc\">[TOC]</h1>\n<div class=\"toc\">\n<ul>\n<li><a href=\"#toc\">[TOC]</a></li>\n</ul>\n</div>",
        extensions: &["toc"],
        configs: "{\"toc\": {\"marker\": \"[TOC]\", \"title\": \"\", \"title_class\": \"toctitle\", \"toc_class\": \"toc\", \"anchorlink\": false, \"anchorlink_class\": \"toclink\", \"permalink\": 0, \"permalink_class\": \"headerlink\", \"permalink_title\": \"Permanent link\", \"permalink_leading\": false, \"baselevel\": \"1\", \"separator\": \"-\", \"toc_depth\": 6}}",
        ..Case::new()
    });
    check(Case {
        source: "[TOC]\n# *[TOC]*",
        expected: "<div class=\"toc\">\n<ul>\n<li><a href=\"#toc\">[TOC]</a></li>\n</ul>\n</div>\n<h1 id=\"toc\"><em>[TOC]</em></h1>",
        extensions: &["toc"],
        configs: "{\"toc\": {\"marker\": \"[TOC]\", \"title\": \"\", \"title_class\": \"toctitle\", \"toc_class\": \"toc\", \"anchorlink\": false, \"anchorlink_class\": \"toclink\", \"permalink\": 0, \"permalink_class\": \"headerlink\", \"permalink_title\": \"Permanent link\", \"permalink_leading\": false, \"baselevel\": \"1\", \"separator\": \"-\", \"toc_depth\": 6}}",
        ..Case::new()
    });
}

#[test]
fn toc_with_attr_list() {
    check(Case {
        source: "# Header 1\n\n## Header 2 { #foo }\n\n## Header 3 { data-toc-label=\"Foo Bar\" }\n\n# Header 4 { data-toc-label=\"Foo > &amp; < Baz\" }\n\n# Header 5 { data-toc-label=\"Foo <b>Quux</b>\" }",
        expected: "<h1 id=\"header-1\">Header 1</h1>\n<h2 id=\"foo\">Header 2</h2>\n<h2 id=\"header-3\">Header 3</h2>\n<h1 id=\"header-4\">Header 4</h1>\n<h1 id=\"header-5\">Header 5</h1>",
        extensions: &["toc", "attr_list"],
        configs: "{\"toc\": {\"marker\": \"[TOC]\", \"title\": \"\", \"title_class\": \"toctitle\", \"toc_class\": \"toc\", \"anchorlink\": false, \"anchorlink_class\": \"toclink\", \"permalink\": 0, \"permalink_class\": \"headerlink\", \"permalink_title\": \"Permanent link\", \"permalink_leading\": false, \"baselevel\": \"1\", \"separator\": \"-\", \"toc_depth\": 6}}",
        toc: Some("<div class=\"toc\">\n<ul>\n<li><a href=\"#header-1\">Header 1</a><ul>\n<li><a href=\"#foo\">Header 2</a></li>\n<li><a href=\"#header-3\">Foo Bar</a></li>\n</ul>\n</li>\n<li><a href=\"#header-4\">Foo &gt; &amp; &lt; Baz</a></li>\n<li><a href=\"#header-5\">Foo Quux</a></li>\n</ul>\n</div>\n"),
        toc_tokens: Some("level=1 id=header-1 name=Header 1 html=Header 1 label=\n  level=2 id=foo name=Header 2 html=Header 2 label=\n  level=2 id=header-3 name=Foo Bar html=Header 3 label=Foo Bar\nlevel=1 id=header-4 name=Foo &gt; &amp; &lt; Baz html=Header 4 label=Foo > &amp; < Baz\nlevel=1 id=header-5 name=Foo Quux html=Header 5 label=Foo <b>Quux</b>"),
        ..Case::new()
    });
}

#[test]
fn unique_ids() {
    check(Case {
        source: "#Header\n#Header\n#Header",
        expected: "<h1 id=\"header\">Header</h1>\n<h1 id=\"header_1\">Header</h1>\n<h1 id=\"header_2\">Header</h1>",
        extensions: &["toc"],
        configs: "{\"toc\": {\"marker\": \"[TOC]\", \"title\": \"\", \"title_class\": \"toctitle\", \"toc_class\": \"toc\", \"anchorlink\": false, \"anchorlink_class\": \"toclink\", \"permalink\": 0, \"permalink_class\": \"headerlink\", \"permalink_title\": \"Permanent link\", \"permalink_leading\": false, \"baselevel\": \"1\", \"separator\": \"-\", \"toc_depth\": 6}}",
        toc: Some("<div class=\"toc\">\n<ul>\n<li><a href=\"#header\">Header</a></li>\n<li><a href=\"#header_1\">Header</a></li>\n<li><a href=\"#header_2\">Header</a></li>\n</ul>\n</div>\n"),
        toc_tokens: Some("level=1 id=header name=Header html=Header label=\nlevel=1 id=header_1 name=Header html=Header label=\nlevel=1 id=header_2 name=Header html=Header label="),
        ..Case::new()
    });
}

#[test]
fn escaped_char_in_attr_list() {
    check(Case {
        source: "# `*Foo*` { id=\"\\*Foo\\*\" }",
        expected: "<h1 id=\"*Foo*\"><code>*Foo*</code></h1>",
        extensions: &["toc", "attr_list"],
        toc: Some(
            "<div class=\"toc\">\n<ul>\n<li><a href=\"#*Foo*\">*Foo*</a></li>\n</ul>\n</div>\n",
        ),
        toc_tokens: Some("level=1 id=*Foo* name=*Foo* html=<code>*Foo*</code> label="),
        ..Case::new()
    });
}

#[test]
fn escaped_char_in_id() {
    check(Case {
        source: "# escaped\\_character",
        expected: "<h1 id=\"escaped_character\">escaped_character</h1>",
        extensions: &["toc"],
        toc: Some("<div class=\"toc\">\n<ul>\n<li><a href=\"#escaped_character\">escaped_character</a></li>\n</ul>\n</div>\n"),
        toc_tokens: Some("level=1 id=escaped_character name=escaped_character html=escaped_character label="),
        ..Case::new()
    });
}

#[test]
fn escaped_code() {
    check(Case {
        source: "[TOC]\n\n# `<test>`",
        expected: "<div class=\"toc\">\n<ul>\n<li><a href=\"#test\">&lt;test&gt;</a></li>\n</ul>\n</div>\n<h1 id=\"test\"><code>&lt;test&gt;</code></h1>",
        extensions: &["toc"],
        ..Case::new()
    });
}
