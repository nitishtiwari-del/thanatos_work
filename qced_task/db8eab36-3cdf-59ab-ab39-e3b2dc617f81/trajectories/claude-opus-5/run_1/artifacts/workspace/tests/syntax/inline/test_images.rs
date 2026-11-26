//! Ported from `tests/test_syntax/inline/test_images.py`.

use super::super::support::{check, Case};

// TestAdvancedImages

#[test]
fn angle_with_mixed_title_quotes() {
    check(Case {
        source: "![Text](<http://link.com/with spaces '\"and quotes\".png> 'and title') more text",
        expected: "<p><img alt=\"Text\" src=\"http://link.com/with spaces '&quot;and quotes&quot;.png\" title=\"and title\" /> more text</p>",
        ..Case::new()
    });
}

#[test]
fn misc() {
    check(Case {
        source: "![Poster](http://humane_man.jpg \"The most humane man.\")",
        expected: "<p><img alt=\"Poster\" src=\"http://humane_man.jpg\" title=\"The most humane man.\" /></p>",
        ..Case::new()
    });
}

#[test]
fn misc_blank() {
    check(Case {
        source: "![Blank]()",
        expected: "<p><img alt=\"Blank\" src=\"\" /></p>",
        ..Case::new()
    });
}

#[test]
fn misc_img() {
    check(Case {
        source: "![Image](http://humane man.jpg)",
        expected: "<p><img alt=\"Image\" src=\"http://humane man.jpg\" /></p>",
        ..Case::new()
    });
}

#[test]
fn misc_img_title() {
    check(Case {
        source: "![Image](http://humane man.jpg \"The most humane man.\")",
        expected: "<p><img alt=\"Image\" src=\"http://humane man.jpg\" title=\"The most humane man.\" /></p>",
        ..Case::new()
    });
}

#[test]
fn misc_ref() {
    check(Case {
        source: "![Poster][]\n\n[Poster]:http://humane_man.jpg \"The most humane man.\"",
        expected: "<p><img alt=\"Poster\" src=\"http://humane_man.jpg\" title=\"The most humane man.\" /></p>",
        ..Case::new()
    });
}

#[test]
fn mixed_title_quotes1() {
    check(Case {
        source: "![Text](http://link.com/'.png\"title\") more text",
        expected:
            "<p><img alt=\"Text\" src=\"http://link.com/'.png\" title=\"title\" /> more text</p>",
        ..Case::new()
    });
}

#[test]
fn mixed_title_quotes2() {
    check(Case {
        source: "![Text](http://link.com/\".png'title') more text",
        expected: "<p><img alt=\"Text\" src=\"http://link.com/&quot;.png\" title=\"title\" /> more text</p>",
        ..Case::new()
    });
}

#[test]
fn mixed_title_quotes3() {
    check(Case {
        source: "![Text](http://link.com/with spaces.png'\"and quotes\" 'and title') more text",
        expected: "<p><img alt=\"Text\" src=\"http://link.com/with spaces.png\" title=\"&quot;and quotes&quot; 'and title\" /> more text</p>",
        ..Case::new()
    });
}

#[test]
fn mixed_title_quotes4() {
    check(Case {
        source: "![Text](http://link.com/with spaces'.png\"and quotes\" 'and title\") more text",
        expected: "<p><img alt=\"Text\" src=\"http://link.com/with spaces'.png\" title=\"and quotes&quot; 'and title\" /> more text</p>",
        ..Case::new()
    });
}

#[test]
fn mixed_title_quotes5() {
    check(Case {
        source: "![Text](http://link.com/with spaces .png'\"and quotes\" 'and title') more text",
        expected: "<p><img alt=\"Text\" src=\"http://link.com/with spaces .png\" title=\"&quot;and quotes&quot; 'and title\" /> more text</p>",
        ..Case::new()
    });
}

#[test]
fn mixed_title_quotes6() {
    check(Case {
        source: "![Text](http://link.com/with spaces \"and quotes\".png 'and title') more text",
        expected: "<p><img alt=\"Text\" src=\"http://link.com/with spaces &quot;and quotes&quot;.png\" title=\"and title\" /> more text</p>",
        ..Case::new()
    });
}

#[test]
fn nested_round_brackets() {
    check(Case {
        source: "![Text](http://link.com/(((((((()))))))()).png) more text",
        expected:
            "<p><img alt=\"Text\" src=\"http://link.com/(((((((()))))))()).png\" /> more text</p>",
        ..Case::new()
    });
}

#[test]
fn nested_square_brackets() {
    check(Case {
        source: "![Text[[[[[[[]]]]]]][]](http://link.com/image.png) more text",
        expected: "<p><img alt=\"Text[[[[[[[]]]]]]][]\" src=\"http://link.com/image.png\" /> more text</p>",
        ..Case::new()
    });
}

#[test]
fn short_ref() {
    check(Case {
        source: "![ref]\n\n[ref]: ./image.jpg",
        expected: "<p><img alt=\"ref\" src=\"./image.jpg\" /></p>",
        ..Case::new()
    });
}

#[test]
fn short_ref_in_link() {
    check(Case {
        source: "[![img ref]](http://example.com/)\n\n[img ref]: ./image.jpg",
        expected:
            "<p><a href=\"http://example.com/\"><img alt=\"img ref\" src=\"./image.jpg\" /></a></p>",
        ..Case::new()
    });
}

#[test]
fn single_quote() {
    check(Case {
        source: "![test](link\"notitle.png)",
        expected: "<p><img alt=\"test\" src=\"link&quot;notitle.png\" /></p>",
        ..Case::new()
    });
}

#[test]
fn uneven_brackets_with_titles1() {
    check(Case {
        source: "![Text](http://link.com/(.png\"title\") more text",
        expected:
            "<p><img alt=\"Text\" src=\"http://link.com/(.png\" title=\"title\" /> more text</p>",
        ..Case::new()
    });
}

#[test]
fn uneven_brackets_with_titles2() {
    check(Case {
        source: "![Text](http://link.com/('.png\"title\") more text",
        expected:
            "<p><img alt=\"Text\" src=\"http://link.com/('.png\" title=\"title\" /> more text</p>",
        ..Case::new()
    });
}

#[test]
fn uneven_brackets_with_titles3() {
    check(Case {
        source: "![Text](http://link.com/(.png\"title)\") more text",
        expected:
            "<p><img alt=\"Text\" src=\"http://link.com/(.png\" title=\"title)\" /> more text</p>",
        ..Case::new()
    });
}

#[test]
fn uneven_brackets_with_titles4() {
    check(Case {
        source: "![Text](http://link.com/(.png \"title\") more text",
        expected:
            "<p><img alt=\"Text\" src=\"http://link.com/(.png\" title=\"title\" /> more text</p>",
        ..Case::new()
    });
}

#[test]
fn uneven_brackets_with_titles5() {
    check(Case {
        source: "![Text](http://link.com/(.png \"title)\") more text",
        expected:
            "<p><img alt=\"Text\" src=\"http://link.com/(.png\" title=\"title)\" /> more text</p>",
        ..Case::new()
    });
}
